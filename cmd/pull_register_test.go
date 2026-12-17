package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/pi"
)

func TestCleanPullRegistersAndSetsFirstDefault(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	r := e.run("pull", "gemma4-26b").ok(t)
	if !strings.Contains(r.out, "state: unverified") || !strings.Contains(r.out, "default: set") {
		t.Fatalf("pull did not report registration and default:\n%s", r.out)
	}
	ini, err := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini"))
	if err != nil || !strings.Contains(string(ini), "[gemma4-26b-iq4xs-64k]") {
		t.Fatalf("model not offered to router: %s (%v)", ini, err)
	}
	provider, _, err := pi.ReadProvider(e.piModels())
	if err != nil || provider == nil || !strings.Contains(string(provider), "gemma4-26b-iq4xs-64k") {
		t.Fatalf("model not offered to Pi: %s (%v)", provider, err)
	}
}

func TestCleanPullCanLaunchPiWithoutBenchmark(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	e.run("pull", "gemma4-26b").ok(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), "PILL_TEST_AS_PILL=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pill: %v\n%s", err, out)
	}
	if got := readOrEmpty(e.fakes.PiLog); !strings.Contains(got, "--model pill/gemma4-26b-iq4xs-64k") {
		t.Fatalf("Pi did not receive the pulled model: %s", got)
	}
}

func TestPullHonoursContextAndRepeatDoesNotRewrite(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	r := e.run("pull", "gemma4-26b", "--ctx", "32768").ok(t)
	if !strings.Contains(r.out, "model: gemma4-26b-iq4xs-32k") {
		t.Fatalf("pull ignored the context: %s", r.out)
	}
	if !strings.Contains(r.out, "pill bench run gemma4-26b-iq4xs-32k") {
		t.Fatalf("the benchmark hint must name the registered variant, not the 64k default:\n%s", r.out)
	}
	paths := []string{filepath.Join(e.dir, "pill", "config", "models.toml"), filepath.Join(e.dir, "pill", "results.json"), filepath.Join(e.dir, "pill", "models.ini"), e.piModels()}
	before := make([]os.FileInfo, len(paths))
	for i, path := range paths {
		var err error
		before[i], err = os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	r = e.run("pull", "gemma4-26b", "--ctx", "32768").ok(t)
	if !strings.Contains(r.out, "status: already registered") {
		t.Fatalf("repeat pull: %s", r.out)
	}
	for i, path := range paths {
		after, err := os.Stat(path)
		if err != nil || !os.SameFile(before[i], after) || !before[i].ModTime().Equal(after.ModTime()) {
			t.Fatalf("repeat pull rewrote %s: %v", path, err)
		}
	}
}

func TestPullRefreshesAnExistingRouterWithoutStartingOne(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	e.run("pull", "gemma4-26b").ok(t)
	if r := e.run("ps").ok(t); !strings.Contains(r.out, "router: down") {
		t.Fatalf("pull started a router: %s", r.out)
	}
	e.run("serve").ok(t)
	e.run("pull", "gemma4-26b", "--ctx", "32768").ok(t)
	if body := e.get("/v1/models"); !strings.Contains(body, "gemma4-26b-iq4xs-32k") {
		t.Fatalf("running router did not pick up pulled model: %s", body)
	}
}

func TestPullKeepsExistingDefault(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	e.run("pull", "gemma4-26b").ok(t)
	r := e.run("pull", "o/r/r-Q8_0.gguf").ok(t)
	if !strings.Contains(r.out, "default: gemma4-26b-iq4xs-64k") {
		t.Fatalf("second pull changed the default: %s", r.out)
	}
	if got := e.run("default").ok(t); !strings.Contains(got.out, "default: gemma4-26b-iq4xs-64k") {
		t.Fatalf("default after second pull: %s", got.out)
	}
}

func TestBlockedPullDoesNotRegister(t *testing.T) {
	e := newEnv(t)
	scanHub(t, "weights RADAR:MALICIOUS")
	r := e.run("pull", "a/x/model-Q4_K_M.gguf").fails(t, 1, "MALICIOUS")
	if strings.Contains(r.out, "pill add") {
		t.Fatalf("a MALICIOUS file has no override, so pull must not suggest pill add:\n%s", r.out)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "pill", "config", "models.toml")); !os.IsNotExist(err) {
		t.Fatalf("blocked model must not be registered: %v", err)
	}
}

func TestPullKeepsFailedVerdictAndAddRequiresOverride(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	e.run("pull", "gemma4-26b").ok(t)
	paths, err := config.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	results := e.results()
	results.Models["gemma4-26b-iq4xs-64k"].State = config.StateFailed
	if err := config.SaveResults(paths, results); err != nil {
		t.Fatal(err)
	}
	r := e.run("pull", "gemma4-26b").ok(t)
	if !strings.Contains(r.out, "state: failed") || !strings.Contains(r.out, "status: already registered") {
		t.Fatalf("pull changed the failed verdict: %s", r.out)
	}
	e.run("add", "gemma4-26b").fails(t, 1, "failed its benchmark")
	e.run("add", "gemma4-26b", "--unverified").ok(t)
	if got := e.results().Models["gemma4-26b-iq4xs-64k"].State; got != config.StateUnverified {
		t.Fatalf("override state = %s", got)
	}
}

func TestAddCleanCopiedFileWithoutBenchmarkFlag(t *testing.T) {
	e := newEnv(t)
	e.gguf(gemmaFile)
	r := e.run("add", "gemma4-26b").ok(t)
	if !strings.Contains(r.out, "state: unverified") {
		t.Fatalf("clean copied model should be offered without a benchmark: %s", r.out)
	}
}

func TestPullRegistersAnEntryLeftAsCandidate(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	e.run("pull", "gemma4-26b").ok(t)
	paths, err := config.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	results := e.results()
	results.Models["gemma4-26b-iq4xs-64k"].State = config.StateCandidate
	if err := config.SaveResults(paths, results); err != nil {
		t.Fatal(err)
	}
	r := e.run("pull", "gemma4-26b").ok(t)
	if !strings.Contains(r.out, "state: unverified") || strings.Contains(r.out, "already registered") {
		t.Fatalf("a candidate entry must be registered by pull so it can run:\n%s", r.out)
	}
}

func TestPullOfAMaliciousFileOnDiskSuggestsNoOverride(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	e.run("pull", "gemma4-26b").ok(t)
	e.setScan(gemmaFile, "MALICIOUS")
	r := e.run("pull", "gemma4-26b").fails(t, 1, "MALICIOUS")
	if strings.Contains(r.out, "pill add") {
		t.Fatalf("a MALICIOUS file has no override, so pull must not suggest pill add:\n%s", r.out)
	}
}

func TestPullKeepsAFailedVerdictWhoseFileChangedSinceTheBenchmark(t *testing.T) {
	e := newEnv(t)
	gemmaHub(t)
	e.run("pull", "gemma4-26b").ok(t)
	paths, err := config.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	results := e.results()
	st := results.Models["gemma4-26b-iq4xs-64k"]
	st.State, st.GGUFSize = config.StateFailed, 1 // judged on a different file: reads as a candidate
	if err := config.SaveResults(paths, results); err != nil {
		t.Fatal(err)
	}
	e.run("pull", "gemma4-26b").ok(t)
	if got := e.results().Models["gemma4-26b-iq4xs-64k"].State; got != config.StateFailed {
		t.Fatalf("pull turned a failed verdict into %s", got)
	}
}
