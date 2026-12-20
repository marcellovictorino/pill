package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marcellovictorino/pill/internal/config"
)

// Intent (maintainer, 19 Dec 2026): `pill bench run --tier2-only` measures a model whose Tier 1
// failed, and it can never move the model's state. Nothing is written to results.json, and the
// result sits in its own folder rather than in benchmark/, which `pill bench summary` ranks.
func TestTier2OnlyRunRecordsNoVerdict(t *testing.T) {
	e := newEnv(t)
	e.gguf(gemmaFile)
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)
	t.Setenv("PILL_FAKE_PI_TIER1", "wrong") // Tier 1 would fail here; the run must not reach it
	resultsPath := filepath.Join(e.dir, "pill", "results.json")
	resultsBefore := readFile(t, resultsPath)

	r := e.run("bench", "run", "gemma4-26b-iq4xs-64k", "--tier2-only", "--runs", "1").ok(t)
	if !strings.Contains(r.out, "tier 2 only") {
		t.Errorf("the command did not report a Tier 2 only run:\n%s", r.out)
	}
	if ls := e.run("ls").ok(t); !strings.Contains(ls.out, "gemma4-26b-iq4xs-64k,unverified,") {
		t.Errorf("a Tier 2 only run changed the model's state:\n%s", ls.out)
	}
	if got := readFile(t, resultsPath); got != resultsBefore {
		t.Errorf("a Tier 2 only run changed results.json:\n%s", got)
	}
	if piLog := readFile(t, e.fakes.PiLog); strings.Contains(piLog, "facts.txt") {
		t.Errorf("Tier 1's Pi tool turn ran in a Tier 2 only run:\n%s", piLog)
	}
	if series, _ := filepath.Glob(filepath.Join(e.dir, "pill", "benchmark", "*")); len(series) != 0 {
		t.Errorf("a Tier 2 only run landed in benchmark/, where summary ranks it: %v", series)
	}

	results, _ := filepath.Glob(filepath.Join(e.dir, "pill", "tier2-only", "*", "result.json"))
	if len(results) != 1 {
		t.Fatalf("want one Tier 2 only result, got %v", results)
	}
	data, err := os.ReadFile(results[0])
	if err != nil {
		t.Fatal(err)
	}
	var res config.Result
	if err := json.Unmarshal(data, &res); err != nil {
		t.Fatal(err)
	}
	if res.Passed || len(res.Runs) != 1 || res.Runs[0].Passed {
		t.Errorf("a Tier 2 only run must not pass: %+v", res)
	}
	if res.Runs[0].Reason != "" {
		t.Errorf("a Tier 2 only run is not judged, so it records no failure reason: %q", res.Runs[0].Reason)
	}
	if len(res.Runs[0].Tier1Checks) != 0 || !res.Runs[0].Tier2Ran {
		t.Errorf("Tier 1 must be skipped and Tier 2 must run: %+v", res.Runs[0])
	}
}

// Tier 2 only results must never sit where a commit could pick them up.
func TestTier2OnlyRunRefusesAGitWorkTree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	e := newEnv(t)
	e.gguf(gemmaFile)
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)
	if out, err := exec.Command("git", "-C", e.dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	e.run("bench", "run", "gemma4-26b-iq4xs-64k", "--tier2-only", "--runs", "1").fails(t, 1, "inside a git work tree")
	if _, err := os.Stat(filepath.Join(e.dir, "pill", "tier2-only")); err == nil {
		t.Error("nothing may be written inside the work tree")
	}
}
