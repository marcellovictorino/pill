package catalog

import (
	"os"
	"testing"
)

// mustLoad reads the built-in catalog. Only the invariants below use it: a
// test that pins what the built-in catalog currently holds breaks on every
// valid addition, so the other tests use fixtureCatalog.
func mustLoad(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// fixtureCatalog reads testdata/fixture.toml through the parser the built-in
// catalog uses.
func fixtureCatalog(t *testing.T) *Catalog {
	t.Helper()
	data, err := os.ReadFile("testdata/fixture.toml")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(string(data))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Intent (maintainer): the built-in catalog is a Hugging Face reference list. It
// must load, and every model must name its repository and at least one file.
func TestEmbeddedCatalogLoadsAndNamesEveryReference(t *testing.T) {
	c := mustLoad(t)
	for _, f := range c.Families {
		if f.Source != "huggingface" {
			t.Errorf("%s: source %q, want huggingface", f.PublicID(), f.Source)
		}
		if f.Repo == "" || len(f.Variants) == 0 {
			t.Errorf("%s has no repository or no variant", f.PublicID())
		}
	}
}

func TestNaming(t *testing.T) {
	if got := NameFor("gemma4-26b", "UD-IQ4_XS", 65536); got != "gemma4-26b-iq4xs-64k" {
		t.Errorf("got %s", got)
	}
	if got := NameFor("gemma4-26b", "UD-Q3_K_XL", 65536); got != "gemma4-26b-q3kxl-64k" {
		t.Errorf("got %s", got)
	}
}

// 8192 and 9000 are different context sizes and must make different names, or
// registering the second would silently replace the first.
func TestCtxLabelKeepsExactCounts(t *testing.T) {
	if CtxLabel(8192) != "8k" || CtxLabel(65536) != "64k" {
		t.Errorf("multiples of 1024 keep the short form: %s %s", CtxLabel(8192), CtxLabel(65536))
	}
	if CtxLabel(9000) == CtxLabel(8192) || CtxLabel(9000) != "9000tok" {
		t.Errorf("9000 collapsed into %s", CtxLabel(9000))
	}
	if NameFor("m", "Q4_K_M", 9000) == NameFor("m", "Q4_K_M", 8192) {
		t.Error("different contexts must produce different names")
	}
}

// Intent: a name resolves to its file and context: the short ID and the long
// name both work, a full name keeps the file and takes another context, and an
// unknown name resolves to nothing.
func TestResolve(t *testing.T) {
	c := fixtureCatalog(t)
	cases := []struct {
		in       string
		wantName string
		wantFile string
		wantCtx  int
		ok       bool
	}{
		{"wide", "wide-model-iq4xs-64k", "wide-IQ4_XS.gguf", 65536, true},
		{"wide-model-iq4xs-64k", "wide-model-iq4xs-64k", "wide-IQ4_XS.gguf", 65536, true},
		{"wide-model-q3kxl-64k", "wide-model-q3kxl-64k", "wide-Q3_K_XL.gguf", 65536, true},
		{"wide-model-iq4xs-32k", "wide-model-iq4xs-32k", "wide-IQ4_XS.gguf", 32768, true},
		{"wide-model-iq4xs-9000tok", "wide-model-iq4xs-9000tok", "wide-IQ4_XS.gguf", 9000, true}, // an exact count round-trips
		{"wide-model-bogus-64k", "", "", 0, false},
		{"other", "", "", 0, false},
	}
	for _, tc := range cases {
		e, ok := c.Resolve(tc.in)
		if ok != tc.ok {
			t.Errorf("%s: ok=%v, want %v", tc.in, ok, tc.ok)
			continue
		}
		if ok && (e.Name != tc.wantName || e.Variant.File != tc.wantFile || e.Ctx != tc.wantCtx) {
			t.Errorf("%s: got %+v", tc.in, e)
		}
	}
}

func TestResolveWithCtxRenames(t *testing.T) {
	c := fixtureCatalog(t)
	e, ok := c.ResolveWithCtx("wide", 32768)
	if !ok || e.Name != "wide-model-iq4xs-32k" || e.Ctx != 32768 {
		t.Errorf("got %+v", e)
	}
}

func TestFindByFile(t *testing.T) {
	c := fixtureCatalog(t)
	if e, ok := c.FindByFile("wide-Q3_K_XL.gguf"); !ok || e.Name != "wide-model-q3kxl-64k" {
		t.Errorf("got %+v %v", e, ok)
	}
	if _, ok := c.FindByFile("nope.gguf"); ok {
		t.Error("unexpected match")
	}
}

func TestShortQuantIgnoresCaseOfThePrefix(t *testing.T) {
	for _, q := range []string{"UD-IQ4_XS", "ud-iq4_xs", "IQ4_XS", "iq4_xs"} {
		if got := ShortQuant(q); got != "iq4xs" {
			t.Errorf("ShortQuant(%q) = %q", q, got)
		}
	}
	c := fixtureCatalog(t)
	e, ok := c.FindByRepoQuant("o/wide", "ud-iq4_xs")
	if !ok || e.Ctx != 65536 || e.Name != "wide-model-iq4xs-64k" {
		t.Errorf("a lowercase reference must find the catalog entry: %+v %v", e, ok)
	}
}

// Intent (maintainer): short readable IDs, with the real source kept in the
// catalog file. Every model needs an ID, and one ID + quant + context must name
// exactly one record, or two rows of `pill catalog` would be indistinguishable.
// Every ID must also resolve to its own model, so a typed ID always works.
func TestEveryModelHasAShortIDAndTheKeyIsUnique(t *testing.T) {
	c := mustLoad(t)
	seen := map[string]string{}
	add := func(id, quant string, ctx int, what string) {
		key := id + "|" + ShortQuant(quant) + "|" + CtxLabel(ctx)
		if id == "" || quant == "" {
			t.Errorf("%s has no id or quant", what)
		}
		// The widest human table line (the heading, beside a 23 character
		// Tier 3 cell and a 7 character Tier 1 word) is 88 characters with a
		// 17 character ID.
		if len(id) > MaxIDLen {
			t.Errorf("%s: id %q is longer than %d characters and would wrap the list", what, id, MaxIDLen)
		}
		if prev, dup := seen[key]; dup {
			t.Errorf("%s and %s share the key %s", what, prev, key)
		}
		seen[key] = what
	}
	for _, f := range c.Families {
		for _, v := range f.Variants {
			add(f.PublicID(), v.Quant, v.Ctx, f.Name+" "+v.Quant)
		}
		if e, ok := c.Resolve(f.PublicID()); !ok || e.Family.PublicID() != f.PublicID() {
			t.Errorf("the ID %s does not resolve to its own model", f.PublicID())
		}
	}
	for _, tr := range c.Tried {
		add(tr.ID, tr.Quant, tr.Ctx, tr.Name)
	}
}

// Intent (maintainer): the Tier 3 column has a fixed task order, so every task a
// record names must have a place in it.
func TestEveryTier3TaskHasAPlaceInTheColumn(t *testing.T) {
	known := map[string]bool{}
	for _, g := range Tier3Order {
		for _, task := range g {
			known[task] = true
		}
	}
	c := mustLoad(t)
	check := func(ms []Measurement) {
		for _, m := range ms {
			for _, t3 := range m.Tier3 {
				if !known[t3.Task] {
					t.Errorf("Tier 3 task %q is not in Tier3Order", t3.Task)
				}
			}
		}
	}
	for _, f := range c.Families {
		for _, v := range f.Variants {
			check(v.Measurements)
		}
	}
	for _, tr := range c.Tried {
		check(tr.Measurements)
	}
}

// Intent (maintainer): the QUANT column is the bit width; the exact quant only
// where two files of one model share a bit width (a model with IQ3_S and Q3_K_XL
// has two 3-bit files, so both show their exact quant).
func TestQuantLabel(t *testing.T) {
	c := fixtureCatalog(t)
	for _, tc := range []struct{ id, quant, want string }{
		{"wide", "UD-IQ4_XS", "Q4"},
		{"wide", "UD-IQ3_S", "IQ3S"},
		{"wide", "UD-Q3_K_XL", "Q3KXL"},
		{"tried-model", "Q8_0", "Q8"},
	} {
		if got := c.QuantLabel(tc.id, tc.quant); got != tc.want {
			t.Errorf("%s %s: %s, want %s", tc.id, tc.quant, got, tc.want)
		}
	}
}

// Intent (maintainer): commands take the short ID, id:quant when an ID has two
// files, and the long names keep working as aliases. A tried-only model has no
// download, so neither its ID nor its quant resolves.
func TestResolveShortIDs(t *testing.T) {
	c := fixtureCatalog(t)
	for _, tc := range []struct{ in, wantName string }{
		{"wide", "wide-model-iq4xs-64k"},
		{"wide-model", "wide-model-iq4xs-64k"},
		{"wide:iq3s", "wide-model-iq3s-64k"},
		{"wide:q3kxl", "wide-model-q3kxl-64k"},
		{"wide:UD-Q3_K_XL", "wide-model-q3kxl-64k"},
	} {
		if e, ok := c.Resolve(tc.in); !ok || e.Name != tc.wantName {
			t.Errorf("%s: %+v %v, want %s", tc.in, e, ok, tc.wantName)
		}
	}
	for _, bad := range []string{"wide:q8", "tried-model", "tried-model:q8", "nope:q4"} {
		if _, ok := c.Resolve(bad); ok {
			t.Errorf("%s must not resolve (tried-only or unknown)", bad)
		}
	}
}
