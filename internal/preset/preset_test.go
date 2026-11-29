package preset

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marcellovictorino/pill/internal/config"
)

// -update rewrites the golden files: go test ./internal/preset -update
var update = flag.Bool("update", false, "rewrite golden files")

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs from golden (run with -update to accept)\n--- got ---\n%s--- want ---\n%s", name, got, want)
	}
}

var gemma = config.Model{
	Name: "gemma4-26b-iq4xs-64k", File: "gemma-4-26B-A4B-it-UD-IQ4_XS.gguf", Ctx: 65536,
	Preset: map[string]any{"temp": 1.0, "top-p": 0.95, "top-k": int64(64), "min-p": 0.0},
}

func TestRenderGolden(t *testing.T) {
	second := config.Model{
		Name: "gemma4-26b-iq4xs-32k", File: "gemma-4-26B-A4B-it-UD-IQ4_XS.gguf", Ctx: 32768,
		Preset: map[string]any{"temp": 1.0, "zeta": true, "alpha": "x"},
	}
	golden(t, "models.ini.golden", Render([]config.Model{gemma, second}, "/home/u/.pill/models"))
}

func TestRenderEmpty(t *testing.T) {
	golden(t, "empty.ini.golden", Render(nil, "/m"))
}

func TestSectionHashTracksSettings(t *testing.T) {
	a := SectionHash(gemma, "/m")
	if a != SectionHash(gemma, "/m") {
		t.Error("hash must be stable")
	}
	changed := gemma
	changed.Ctx = 32768
	if a == SectionHash(changed, "/m") {
		t.Error("changing the context must change the hash")
	}
	if a == SectionHash(gemma, "/other") {
		t.Error("changing the models dir must change the hash")
	}
}

func TestFloatsKeepDecimalPoint(t *testing.T) {
	if got := formatValue(1.0); got != "1.0" {
		t.Errorf("got %s", got)
	}
	if got := formatValue(0.95); got != "0.95" {
		t.Errorf("got %s", got)
	}
}

// A model may carry a smaller conversation cache than the shared q8_0 header
// (4-bit cache at 64k for Qwen3.8 27B). llama-server lets a model section
// override [*], so the keys must land inside that model's section and leave
// the header, and every other model, on q8_0.
func TestPerModelCacheTypeOverridesHeader(t *testing.T) {
	q4 := config.Model{
		Name: "qwen3-8-27b-iq3xxs-dflash2-q4kv-64k", File: "q.gguf", Ctx: 65536,
		Preset: map[string]any{"cache-type-k": "q4_0", "cache-type-v": "q4_0"},
	}
	ini := Render([]config.Model{gemma, q4}, "/m")
	hdr, rest, _ := strings.Cut(ini, "\n["+gemma.Name+"]")
	if !strings.Contains(hdr, "cache-type-k = q8_0\ncache-type-v = q8_0\n") {
		t.Errorf("shared header must stay q8_0:\n%s", hdr)
	}
	gemmaSec, q4Sec, _ := strings.Cut(rest, "\n["+q4.Name+"]")
	if strings.Contains(gemmaSec, "cache-type") {
		t.Errorf("other models must not get cache keys:\n%s", gemmaSec)
	}
	if !strings.Contains(q4Sec, "cache-type-k = q4_0\ncache-type-v = q4_0\n") {
		t.Errorf("model section lacks its cache keys:\n%s", q4Sec)
	}
}
