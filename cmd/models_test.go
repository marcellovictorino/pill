package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/marcellovictorino/pill/internal/catalog"
	"github.com/marcellovictorino/pill/internal/pi"
	"github.com/marcellovictorino/pill/internal/testutil"
)

const gemmaRepo = "unsloth/gemma-4-26B-A4B-it-GGUF"

func gemmaHub(t *testing.T) *testutil.Hub {
	t.Helper()
	return testutil.NewHub(t, map[string]map[string][]byte{
		gemmaRepo: {
			gemmaFile:                            []byte("pretend-this-is-13GB-of-IQ4_XS"),
			"gemma-4-26B-A4B-it-UD-Q3_K_XL.gguf": []byte("pretend-q3"),
			"mmproj-F16.gguf":                    []byte("vision"),
		},
		"o/r": {"r-Q4_K_M.gguf": []byte("tiny-model-bytes"), "r-Q8_0.gguf": []byte("tiny-q8")},
	})
}

// Intent (maintainer): the golden files keep the built-in catalog's real output
// on the two Macs its records cover. A changed record or column shows as a
// reviewed diff; the counts and orders are checked on the fixture below.
func TestCatalogGoldenOnTheMacsTheRecordsCover(t *testing.T) {
	e := newEnv(t)
	golden(t, "catalog", e.run("catalog", "--format", "agent").ok(t).out)
}

func TestCatalogGoldenOn16GBM2Pro(t *testing.T) {
	e := newEnv(t)
	e.sys.RAM, e.sys.Chip = 16<<30, "Apple M2 Pro"
	golden(t, "catalog_16gb_m2pro", e.run("catalog", "--format", "agent").ok(t).out)
}

// Intent (maintainer): the list is per device, from measurements on that exact
// chip and memory, with explicit empty and unverified states. On the fixture,
// alpha fits 16 GB and passes on the 16 GB M2 Pro, and gamma needs 32 GB.
func TestCatalogRecommendsPerDevice(t *testing.T) {
	e := newEnv(t)
	e.useFixtureCatalog("fixture-catalog.toml")

	// An 8 GB Mac: no fixture model fits, so none is offered for download and
	// the footer says how many were left out. Nothing measured is shown.
	e.sys.RAM, e.sys.Chip = 8<<30, "Apple M2 Pro"
	r := e.run("catalog", "--format", "agent").ok(t)
	for _, want := range []string{"models[0]", "catalog models that need more memory than this Mac has: 3", "no catalog model fits"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("8 GB output lacks %q:\n%s", want, r.out)
		}
	}

	// Same memory as the tested Mac but another chip: its results are not
	// borrowed. The models that fit list with dashes, and the 32 GB one is counted.
	e.sys.RAM, e.sys.Chip = 16<<30, "Apple M3 Max"
	r = e.run("catalog", "--format", "agent").ok(t)
	if !strings.Contains(r.out, "models[2]") || !strings.Contains(r.out, `alpha,Q4,64k,"-","-","-","-","-","-","hf.co/o/alpha:UD-Q4_K_M"`) || strings.Contains(r.out, "22/22") || strings.Contains(r.out, "FAIL") {
		t.Errorf("another chip must show dashes, not the M2 Pro results:\n%s", r.out)
	}
	if !strings.Contains(r.out, "catalog models that need more memory than this Mac has: 1") {
		t.Errorf("the 32 GB model is counted in the footer:\n%s", r.out)
	}

	// Detection failed: explicit state, nothing measured, still exit 0.
	e.sys.Chip, e.sys.ChipErr = "", errors.New("no sysctl")
	r = e.run("catalog", "--format", "agent").ok(t)
	if !strings.Contains(r.out, "chip: unknown") || strings.Contains(r.out, "22/22") || !strings.Contains(r.out, "could not detect") {
		t.Errorf("failed detection must be explicit and measure nothing:\n%s", r.out)
	}
}

// Intent (maintainer): on a 16 GB Mac, where nothing passes, `pill catalog`
// shows the best that was tried there, closest to a pass first, one row per
// model with its short ID, and never offers a tried model as a download. On the
// fixture, the two passes lead, then tried-b (21/22) ranks above beta (20/22).
func TestCatalogShowsWhatWasTriedOnThisMac(t *testing.T) {
	e := newEnv(t)
	e.useFixtureCatalog("fixture-catalog.toml")
	e.sys.RAM, e.sys.Chip = 16<<30, "Apple M2 Pro"
	r := e.run("catalog", "--format", "agent").ok(t)
	i21, i20 := strings.Index(r.out, "tried-b,Q4,64k"), strings.Index(r.out, "beta,Q3,64k")
	if i21 < 0 || i20 < 0 || i21 > i20 || !strings.Contains(r.out, "21/22") {
		t.Errorf("tried models must be ordered by Tier 2 score:\n%s", r.out)
	}
	// Tier 3 headline: groups go 90, Python (80+60)/2 = 70, Kanban 70, landing
	// pages (50+60+70)/3 = 60; their mean is 72.5, which rounds up to 73. Per task
	// the mean would be 69, so the group weighting is what reads 73.
	if !strings.Contains(r.out, `"73 90|80|60|70(50,60,70)"`) {
		t.Errorf("Tier 3 must read headline go|clean|insight|kanban(nursery,mars,tax):\n%s", r.out)
	}
	// An offered model that failed here shows even when it ranks below the closest five.
	if !strings.Contains(r.out, `beta,Q3,64k,pass (31s),20/22 4.5m,"-",12,9%,FAIL,"hf.co/o/beta:UD-Q3_K_M"`) {
		t.Errorf("the failed offered model must show its 16 GB result:\n%s", r.out)
	}
	// Agents get the source of an offered model; a tried model has none to give.
	if !strings.Contains(r.out, "hf.co/o/alpha:UD-Q4_K_M") {
		t.Errorf("an offered row must carry its Hugging Face reference:\n%s", r.out)
	}
	// Two passes, the closest five failed runs (one of them offered), and one
	// tried result beyond the cap that the footer counts.
	if !strings.Contains(r.out, "models[7]") || !strings.Contains(r.out, "1 more tried results are in the catalog records") {
		t.Errorf("seven rows and a note on the rest:\n%s", r.out)
	}
}

// Intent (maintainer): no wrapped lines. Every row of the human list stays under
// 90 characters on the Macs the records cover, and the default is marked *.
func TestCatalogHumanRowsFitUnder90Characters(t *testing.T) {
	for _, dev := range []struct {
		chip string
		gb   int64
	}{{"Apple M4", 24}, {"Apple M2 Pro", 16}} {
		e := newEnv(t)
		e.sys.RAM, e.sys.Chip = dev.gb<<30, dev.chip
		r := e.run("catalog", "--format", "human").ok(t)
		for _, line := range strings.Split(r.out, "\n") {
			if strings.HasPrefix(line, "hint:") {
				continue // hints are sentences, not rows
			}
			if len([]rune(line)) >= 90 {
				t.Errorf("%s: a %d character line would wrap:\n%s", dev.chip, len([]rune(line)), line)
			}
		}
		for _, head := range []string{"ID", "QUANT", "CTX", "TIER 1", "TIER 2", "TIER 3", "TPS", "FREE"} {
			if !strings.Contains(r.out, head) {
				t.Errorf("%s: no %s column:\n%s", dev.chip, head, r.out)
			}
		}
		if strings.Contains(r.out, "REASON") || strings.Contains(r.out, "NOTE") {
			t.Errorf("%s: no reason or note column:\n%s", dev.chip, r.out)
		}
	}
}

// Intent (maintainer): side by side, a model's Tier 1 time and Tier 2 time are
// the point of the table ("it took 48 seconds ... almost 5 minutes"), read as
// "pass (29s)", and a failed run must not read as a pass. alpha passes both
// tiers, so it carries ✓; tried-c's Tier 1 failed, so it reads fail and carries
// the ✗. The rule that a run over the 4 GB swap cap gets no mark is tested on its
// own in device_test.go.
func TestCatalogShowsTimesAndVerdict(t *testing.T) {
	e := newEnv(t)
	e.useFixtureCatalog("fixture-catalog.toml")
	e.sys.RAM, e.sys.Chip = 16<<30, "Apple M2 Pro"
	human := e.run("catalog", "--format", "human").ok(t).out
	var alpha string
	for _, line := range strings.Split(human, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "alpha✓") {
			alpha = line
		}
	}
	if !regexp.MustCompile(`pass \d+s`).MatchString(alpha) || !regexp.MustCompile(`22/22 \d+(\.\d+)?m`).MatchString(alpha) {
		t.Errorf("Tier 1 and Tier 2 times must show on the row:\n%s", human)
	}
	if !strings.Contains(alpha, "✓") || strings.Contains(alpha, "✗") {
		t.Errorf("a row that passes both tiers carries ✓ and no ✗:\n%s", alpha)
	}
	for _, line := range strings.Split(human, "\n") {
		if strings.Contains(line, "✗") != strings.Contains(line, " fail ") {
			t.Errorf("the ✗ belongs on exactly the rows marked fail:\n%s", line)
		}
	}
	if !strings.Contains(human, "alpha✓") || !strings.Contains(human, "tried-c✗") || !strings.Contains(human, "fail 144s") {
		t.Errorf("a pass carries ✓, and a run whose Tier 1 failed carries ✗:\n%s", human)
	}
	agent := e.run("catalog", "--format", "agent").ok(t).out
	alphaAgentRow := ""
	for _, line := range strings.Split(agent, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "alpha,Q4,64k,") {
			alphaAgentRow = strings.TrimSpace(line)
		}
	}
	if !regexp.MustCompile(`^alpha,Q4,64k,pass \(\d+s\),22/22 \d+(\.\d+)?m,.*,ok,`).MatchString(alphaAgentRow) {
		t.Errorf("agents get the times and a verdict word on the alpha row:\n%s", alphaAgentRow)
	}
	for _, out := range []string{human, agent} {
		if strings.Contains(out, "relax") || strings.Contains(out, "~") {
			t.Errorf("no relaxed verdict, in either format:\n%s", out)
		}
	}
}

// Intent (maintainer): the catalog reads "more polished. Like it presents a
// report, without underscore": the facts above the table say Memory and
// "24GB RAM", not ram_gb: 24. Agents keep their field names.
func TestCatalogReadsAsAReport(t *testing.T) {
	e := newEnv(t)
	human := e.run("catalog", "--format", "human").ok(t).out
	if !strings.HasPrefix(human, "Chip    Apple M4\nMemory  24GB RAM\n\n") || strings.Contains(human, "_") {
		t.Errorf("the report opens with Chip and Memory and has no underscores:\n%s", human)
	}
	agent := e.run("catalog", "--format", "agent").ok(t).out
	if !strings.Contains(agent, "chip: Apple M4\nram_gb: 24\n") {
		t.Errorf("agents keep chip and ram_gb:\n%s", agent)
	}
}

// Intent (maintainer): "The format human should be the default. If it's better
// for an agent, add that format agent." The test env's stdout is a pipe, so
// the bare command proves human wins even when piped; --format agent and the
// older --format toon still give TOON; other commands keep their piped TOON.
func TestCatalogDefaultsToHumanEvenWhenPiped(t *testing.T) {
	e := newEnv(t)
	bare := e.run("catalog").ok(t).out
	if !strings.Contains(bare, "ID ") || !strings.Contains(bare, "TIER 1") || strings.Contains(bare, "models[") {
		t.Errorf("a bare, piped pill catalog must print the table:\n%s", bare)
	}
	for _, f := range []string{"agent", "toon"} {
		if out := e.run("catalog", "--format", f).ok(t).out; !strings.Contains(out, "models[") || !strings.Contains(out, "]{id,") {
			t.Errorf("--format %s must give TOON:\n%s", f, out)
		}
	}
	if out := e.run("ls").ok(t).out; strings.Contains(out, "NAME") {
		t.Errorf("other commands keep TOON when piped:\n%s", out)
	}
}

// Intent (maintainer): the default is marked in the list, by its short ID, with
// an * to its left ("I think that is common practice"), and the IDs still
// line up under the heading.
func TestCatalogMarksTheDefault(t *testing.T) {
	e := newEnv(t)
	e.useFixtureCatalog("fixture-catalog.toml")
	e.sys.RAM, e.sys.Chip = 16<<30, "Apple M2 Pro"
	e.gguf("alpha-Q4.gguf")
	e.run("add", "alpha", "--unverified").ok(t)
	e.run("default", "alpha").ok(t)
	r := e.run("catalog", "--format", "human").ok(t)
	if !strings.Contains(r.out, "\n*alpha✓ ") || !strings.Contains(r.out, "\n ID ") || !strings.Contains(r.out, "\n slow-model✓ ") {
		t.Errorf("the default must carry a * to its left, aligned with the other IDs:\n%s", r.out)
	}
	if r := e.run("catalog", "--format", "agent").ok(t); !strings.Contains(r.out, "default: alpha\n") {
		t.Errorf("agents get a default field:\n%s", r.out)
	}
}

// MiniCPM's files, as the catalog records them.
const (
	minicpmRepo  = "AtomicChat/MiniCPM-V-4.7-35B-A3B-GGUF"
	minicpmFile  = "MiniCPM-V-4.7-35B-A3B-AD-IQ2_XS-IQ2_XXS.gguf"
	dsparkRepo   = "openbmb/MiniCPM-V-4.7-35B-A3B-DSpark-gguf"
	dsparkDrafts = "dspark-MiniCPM-V-4_7-35B-A3B-Q8_0.gguf"
)

// Intent: the champion is a catalog reference with short commands. Its short
// name pulls the exact recorded files from the recorded repositories, and the
// binary only ever held the references. Since the maintainer adopted MiniCPM
// with the DSpark drafter as the default, those files are the weights and the
// drafter, served with the settings the overnight batch measured
// (evals/reports/llama-cpp-overnight-batch.md): 7 tokens ahead, the drafter on
// the GPU, 64k context.
func TestChampionShortNamePullsRecordedFile(t *testing.T) {
	e := newEnv(t)
	hub := testutil.NewHub(t, map[string]map[string][]byte{
		minicpmRepo: {minicpmFile: []byte("pretend-champion-weights")},
		dsparkRepo:  {dsparkDrafts: []byte("pretend-drafter")},
	})
	r := e.run("pull", "minicpm").ok(t)
	if !strings.Contains(r.out, "status: downloaded") || !strings.Contains(r.out, "file: "+minicpmFile) || !strings.Contains(r.out, "draft: "+dsparkDrafts) {
		t.Errorf("pull:\n%s", r.out)
	}
	if hub.Hits("/resolve/") != 2 {
		t.Errorf("two downloads expected (weights and drafter), got %d", hub.Hits("/resolve/"))
	}
	add := e.run("add", "minicpm", "--unverified").ok(t)
	if !strings.Contains(add.out, "model: minicpm-v4-7-dspark-adiq2xsiq2xxs-64k") {
		t.Errorf("add:\n%s", add.out)
	}
	ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini"))
	want := "[minicpm-v4-7-dspark-adiq2xsiq2xxs-64k]\n" +
		"model = " + filepath.Join(e.modelsDir(), minicpmFile) + "\n" +
		"c = 65536\n" +
		"spec-draft-model = " + filepath.Join(e.modelsDir(), dsparkDrafts) + "\n" +
		"spec-draft-n-max = 7\n" +
		"spec-draft-ngl = 99\n" +
		"spec-type = draft-dspark\n"
	if !strings.Contains(string(ini), want) {
		t.Errorf("models.ini must serve the measured DSpark settings:\n%s", ini)
	}
	// The drafter belongs to the model: it is not a stray download.
	if ls := e.run("ls").ok(t).out; strings.Contains(ls, "pulled") {
		t.Errorf("the drafter must not be listed as an unused file:\n%s", ls)
	}
}

// Intent (maintainer): MiniCPM without the drafter stays selectable, under its
// old name and with its old settings, so existing registrations and results
// keep applying to it.
func TestBareMiniCPMStaysSelectable(t *testing.T) {
	e := newEnv(t)
	e.gguf(minicpmFile)
	e.run("add", "minicpm-base", "--unverified").ok(t)
	ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini"))
	want := "[minicpm-v4-7-adiq2xsiq2xxs-64k]\nmodel = " + filepath.Join(e.modelsDir(), minicpmFile) + "\nc = 65536\n"
	if !strings.HasSuffix(string(ini), want) {
		t.Errorf("the bare model is served alone, with no drafter settings:\n%s", ini)
	}
}

// Intent: llama-server cannot load the DSpark setup without its drafter, so
// registering it with only the weights present says which file is missing.
func TestDraftedModelNeedsItsDrafter(t *testing.T) {
	e := newEnv(t)
	e.gguf(minicpmFile)
	e.run("add", "minicpm", "--unverified").fails(t, 1, dsparkDrafts+" is not in")
}

func TestLsEmptyThenPopulated(t *testing.T) {
	e := newEnv(t)
	r := e.run("ls").ok(t)
	golden(t, "ls_empty", r.out)

	e.gguf(gemmaFile)
	e.gguf("gemma-4-26B-A4B-it-UD-Q3_K_XL.gguf")
	if r := e.run("ls").ok(t); !strings.Contains(r.out, "gemma4-26b-iq4xs-64k,pulled,") {
		t.Errorf("unregistered files should be pulled:\n%s", r.out)
	}
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)
	e.run("default", "gemma4-26b-iq4xs-64k").ok(t)
	r = e.run("ls").ok(t)
	golden(t, "ls", r.out)
}

func TestLsShowsMissingDeclaredModels(t *testing.T) {
	e := newEnv(t)
	e.register()
	if err := os.Remove(filepath.Join(e.modelsDir(), gemmaFile)); err != nil {
		t.Fatal(err)
	}
	if r := e.run("ls").ok(t); !strings.Contains(r.out, "gemma4-26b-iq4xs-64k,missing,n/a,yes") {
		t.Errorf("a declared model without its file is missing:\n%s", r.out)
	}
}

func TestPullCatalogModelThenAdd(t *testing.T) {
	e := newEnv(t)
	hub := gemmaHub(t)

	r := e.run("pull", "gemma4-26b").ok(t)
	if !strings.Contains(r.out, "status: downloaded") || !strings.Contains(r.out, "file: "+gemmaFile) {
		t.Errorf("pull:\n%s", r.out)
	}
	if !strings.Contains(r.out, "state: unverified") {
		t.Errorf("pull must register the model:\n%s", r.out)
	}
	if _, err := os.Stat(filepath.Join(e.modelsDir(), gemmaFile)); err != nil {
		t.Fatal("file missing after pull")
	}
	if _, err := os.Stat(filepath.Join(e.dir, "pill", "config", "models.toml")); err != nil {
		t.Errorf("pull must register the model: %v", err)
	}

	again := e.run("pull", "gemma4-26b").ok(t)
	if !strings.Contains(again.out, "status: already registered") {
		t.Errorf("second pull:\n%s", again.out)
	}
	if hub.Hits("/resolve/") != 1 {
		t.Errorf("the file was downloaded %d times", hub.Hits("/resolve/"))
	}

	e.run("add", "gemma4-26b", "--unverified").ok(t)
	if r := e.run("ls").ok(t); !strings.Contains(r.out, "gemma4-26b-iq4xs-64k,unverified") {
		t.Errorf("ls after add:\n%s", r.out)
	}
}

func TestPullHuggingFaceReferenceThenAddWithContext(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	r := e.run("pull", "hf.co/o/r:Q4_K_M").ok(t)
	if !strings.Contains(r.out, "file: r-Q4_K_M.gguf") {
		t.Errorf("pull:\n%s", r.out)
	}
	add := e.run("add", "hf.co/o/r:Q4_K_M", "--unverified", "--ctx", "8192").ok(t)
	if !strings.Contains(add.out, "model: r-q4km-8k") || !strings.Contains(add.out, "ctx: 8192") {
		t.Errorf("add by reference:\n%s", add.out)
	}
	e.run("pull", "o/r/r-Q8_0.gguf").ok(t) // the file form
	if _, err := os.Stat(filepath.Join(e.modelsDir(), "r-Q8_0.gguf")); err != nil {
		t.Error("file-form pull missing")
	}
}

func TestPullErrors(t *testing.T) {
	e := newEnv(t)
	hub := gemmaHub(t)
	e.run("pull", "nonexistent-model").fails(t, 1, "unknown model")
	e.run("pull", "hf.co/o/r:Q9_9").fails(t, 1, "no GGUF for quantisation")
	hub.Status = 401
	r := e.run("pull", "gemma4-26b").fails(t, 1, "HTTP 401")
	if !strings.Contains(r.out, "HF_TOKEN") {
		t.Errorf("auth failures should mention HF_TOKEN:\n%s", r.out)
	}
	hub.Status = 0
	t.Setenv("HF_TOKEN", "secret-token")
	e.run("pull", "gemma4-26b").ok(t)
	if hub.LastAuth != "Bearer secret-token" {
		t.Errorf("HF_TOKEN not forwarded: %q", hub.LastAuth)
	}
	if cfg, _ := os.ReadFile(filepath.Join(e.dir, "pill", "results.json")); strings.Contains(string(cfg), "secret-token") {
		t.Error("HF_TOKEN must never be stored")
	}
}

func TestRmDeletesFileOnlyWhenUnused(t *testing.T) {
	e := newEnv(t)
	e.register()
	e.run("add", "gemma4-26b", "--unverified", "--ctx", "32768").ok(t) // second entry, same file
	file := filepath.Join(e.modelsDir(), gemmaFile)

	r := e.run("rm", "gemma4-26b-iq4xs-32k").ok(t)
	if !strings.Contains(r.out, "status: removed") || !strings.Contains(r.out, "file: kept (still used by gemma4-26b-iq4xs-64k)") {
		t.Errorf("first rm:\n%s", r.out)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal("the shared GGUF must survive while another entry uses it")
	}

	r = e.run("rm", "gemma4-26b-iq4xs-64k").ok(t)
	if !strings.Contains(r.out, "file: deleted") || !strings.Contains(r.out, "help[1]: the default model was removed") {
		t.Errorf("second rm:\n%s", r.out)
	}
	if _, err := os.Stat(file); err == nil {
		t.Error("the GGUF should be deleted with its last entry")
	}
	if prov, _, _ := pi.ReadProvider(e.piModels()); prov != nil {
		t.Errorf("pill's provider should be gone with its last model: %s", prov)
	}
	ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini"))
	if strings.Contains(string(ini), "gemma4") {
		t.Errorf("models.ini still lists a removed model:\n%s", ini)
	}

	again := e.run("rm", "gemma4-26b-iq4xs-64k").ok(t) // idempotent
	if !strings.Contains(again.out, "status: not found") {
		t.Errorf("repeat rm:\n%s", again.out)
	}
}

// Intent: a drafter is part of its model, so removing the last model that
// uses it removes the drafter too, while the bare model sharing the weights
// keeps them.
func TestRmDeletesTheDrafterWithItsLastUser(t *testing.T) {
	e := newEnv(t)
	e.gguf(minicpmFile)
	e.gguf(dsparkDrafts)
	e.run("add", "minicpm", "--unverified").ok(t)
	e.run("add", "minicpm-base", "--unverified").ok(t)

	r := e.run("rm", "minicpm-v4-7-dspark-adiq2xsiq2xxs-64k").ok(t)
	if !strings.Contains(r.out, "file: kept (still used by minicpm-v4-7-adiq2xsiq2xxs-64k)") || !strings.Contains(r.out, "draft: deleted") {
		t.Errorf("rm:\n%s", r.out)
	}
	if _, err := os.Stat(filepath.Join(e.modelsDir(), dsparkDrafts)); err == nil {
		t.Error("the drafter must go with the last model that uses it")
	}
	if _, err := os.Stat(filepath.Join(e.modelsDir(), minicpmFile)); err != nil {
		t.Error("the weights must stay while the bare model uses them")
	}
}

func TestRmUnloadsLoadedModelAndRefreshesRouter(t *testing.T) {
	e := newEnv(t)
	e.register()
	e.run("serve").ok(t)
	e.chat("gemma4-26b-iq4xs-64k")
	e.run("rm", "gemma4-26b-iq4xs-64k").ok(t)
	if body := e.get("/v1/models"); strings.Contains(body, "gemma4") {
		t.Errorf("router still lists the removed model: %s", body)
	}
}

func TestRmPulledOnlyFile(t *testing.T) {
	e := newEnv(t)
	e.gguf(gemmaFile)
	r := e.run("rm", "gemma4-26b-iq4xs-64k").ok(t)
	if !strings.Contains(r.out, "status: removed") || !strings.Contains(r.out, "file: deleted") {
		t.Errorf("rm of a pulled file:\n%s", r.out)
	}
	if _, err := os.Stat(filepath.Join(e.modelsDir(), gemmaFile)); err == nil {
		t.Error("pulled file not deleted")
	}
}

// Intent (maintainer): a slow model with full marks reads as a pass. With Tier 1
// allowed up to 300 s and full marks at the Tier 2 cap counting, slow-model reads
// pass (157s), 22/22 30m and carries the ✓: the minutes column is what shows it
// is slow. alpha stays listed above it, being faster.
func TestCatalogShowsASlowFullMarkRunAsAPass(t *testing.T) {
	e := newEnv(t)
	e.useFixtureCatalog("fixture-catalog.toml")
	e.sys.RAM, e.sys.Chip = 16<<30, "Apple M2 Pro"
	human := e.run("catalog", "--format", "human").ok(t).out
	var row string
	alpha, slow := -1, -1
	for i, line := range strings.Split(human, "\n") {
		if strings.Contains(line, "slow-model") {
			row, slow = line, i
		}
		if strings.HasPrefix(strings.TrimSpace(line), "alpha✓") {
			alpha = i
		}
	}
	if !strings.Contains(row, "slow-model✓") || !strings.Contains(row, "pass 157s") || !strings.Contains(row, "22/22 30m") || strings.Contains(row, "✗") {
		t.Errorf("a slow model with full marks reads as a pass:\n%s", human)
	}
	if alpha < 0 || slow < alpha {
		t.Errorf("the faster alpha is listed before the slower model:\n%s", human)
	}
	agent := e.run("catalog", "--format", "agent").ok(t).out
	if !strings.Contains(agent, `slow-model,Q3,32k,pass (157s),22/22 30m,"-",6.5,15%,ok,"-"`) {
		t.Errorf("agents read the same pass:\n%s", agent)
	}
}

// Intent (maintainer, 16 Dec): the headline must read apart from the per-task
// medians, in colour on a terminal. It weighs each kind of work a quarter, so
// alpha's medians 90|80|60|70(50,60,70) read 73; a per-task mean would read 69.
func TestCatalogTier3HeadlineIsColouredAndWeightedByGroup(t *testing.T) {
	e := newEnv(t)
	e.useFixtureCatalog("fixture-catalog.toml")
	e.sys.RAM, e.sys.Chip = 16<<30, "Apple M2 Pro"
	t.Setenv("NO_COLOR", "") // a person's terminal with colour on
	out := e.invoke(true, "catalog").ok(t).out
	var row string
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "alpha") {
			row = line
		}
	}
	if want := "\x1b[1;36m73\x1b[0m 90|80|60|70(50,60,70)"; !strings.Contains(row, want) {
		t.Errorf("the headline reads 73 in bold cyan before plain per-task scores:\n got %q\nwant it to contain %q", row, want)
	}
}

// Intent (maintainer, 16 Dec): the headline weighs every Tier 3 task, so a task
// added to the column must also join one of the headline's groups.
func TestEveryTier3TaskCountsInTheHeadline(t *testing.T) {
	inGroup := map[string]bool{}
	for _, g := range tier3Groups {
		for _, task := range g {
			inGroup[task] = true
		}
	}
	shown := 0
	for _, g := range catalog.Tier3Order {
		for _, task := range g {
			shown++
			if !inGroup[task] {
				t.Errorf("Tier 3 task %q is shown but not weighed in the headline", task)
			}
		}
	}
	if shown != len(inGroup) {
		t.Errorf("the headline weighs %d tasks, the column shows %d", len(inGroup), shown)
	}
}
