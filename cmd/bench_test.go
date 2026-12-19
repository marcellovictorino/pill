package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/marcellovictorino/pill/internal/bench"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/pi"
	"github.com/marcellovictorino/pill/internal/sysinfo"
)

func needNode(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed; Tier 2 verification needs it")
	}
}

// solveTier2 makes the fake Pi write a correct tic-tac-toe solution.
func solveTier2(t *testing.T) {
	t.Helper()
	abs, err := filepath.Abs("../internal/bench/testdata/ttt_ref")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", "cp '"+abs+"'/*.mjs .")
}

func TestBenchRunPassesAndPromotes(t *testing.T) {
	needNode(t)
	e := newEnv(t)
	solveTier2(t)
	// Intent (maintainer): Tier 2 is judged on at least five runs by default,
	// and one run in five may miss. The fake Pi leaves run 2's Tier 2 unsolved.
	counter := filepath.Join(t.TempDir(), "tier2-runs")
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", "n=$(cat '"+counter+"' 2>/dev/null || echo 0); n=$((n+1)); echo $n > '"+counter+"'; "+
		"[ $n -eq 2 ] || { "+os.Getenv("PILL_FAKE_PI_TIER2_SCRIPT")+"; }")
	e.gguf(gemmaFile)
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)

	r := e.run("bench", "run", "gemma4-26b-iq4xs-64k").ok(t)
	for _, want := range []string{"result: passed", "state: passed", "runs: 5", "runs_passed: 4", "tier1: pass", "tier2: 0/22", "min_free_pct: 40", "tok_per_s: 42", "dir: $TMP/pill/benchmark/"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in:\n%s", want, r.out)
		}
	}
	if !strings.Contains(r.out, "help[1]: make it the default") {
		t.Errorf("a passed model should suggest becoming the default:\n%s", r.out)
	}

	// Promoted: the "(unverified)" marker is gone from Pi's display name.
	prov, _, _ := pi.ReadProvider(e.piModels())
	if strings.Contains(string(prov), "(unverified)") || !strings.Contains(string(prov), "gemma4-26b-iq4xs-64k") {
		t.Errorf("provider after pass: %s", prov)
	}
	if ls := e.run("ls").ok(t); !strings.Contains(ls.out, "gemma4-26b-iq4xs-64k,passed,") {
		t.Errorf("ls:\n%s", ls.out)
	}
	// The benchmark does not leave the router running a model for no reason.
	e.run("default", "gemma4-26b-iq4xs-64k").ok(t)

	sum := e.run("bench", "summary").ok(t)
	if !strings.Contains(sum.out, "ranking[1]{rank,model,result,t1,t2,t2_min,min_free_pct,swap_mb,tok_s,runs,llama_cpp,date}:") ||
		!strings.Contains(sum.out, "1,gemma4-26b-iq4xs-64k,pass,pass,") {
		t.Errorf("summary:\n%s", sum.out)
	}
}

func TestBenchOneRunFreesTheModelBetweenRunsAndGivesTheSameVerdict(t *testing.T) {
	needNode(t)
	e := newEnv(t)
	solveTier2(t)
	// Intent (maintainer): a benchmark series frees the machine between runs, so a
	// job queue that reserves it per command lets small tasks in, and the verdict
	// is the one a single five-run command gives: the fake Pi leaves the last
	// run's Tier 2 unsolved, so only the five runs judged together pass.
	counter := filepath.Join(t.TempDir(), "tier2-runs")
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", "n=$(cat '"+counter+"' 2>/dev/null || echo 0); n=$((n+1)); echo $n > '"+counter+"'; "+
		"[ $n -eq 5 ] || { "+os.Getenv("PILL_FAKE_PI_TIER2_SCRIPT")+"; }")
	e.gguf(gemmaFile)
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)

	// After the first command the series moves to an older name, so the later
	// ones can only continue it by finding it, as commands minutes apart do.
	series := filepath.Join(e.dir, "pill", "benchmark", "20000101T000000Z-gemma4-26b-iq4xs-64k")
	for i := 1; i <= 4; i++ {
		r := e.run("bench", "run", "gemma4-26b-iq4xs-64k", "--one-run").ok(t)
		if i == 1 {
			first, _ := filepath.Glob(filepath.Join(e.dir, "pill", "benchmark", "*"))
			if len(first) != 1 {
				t.Fatalf("want one series folder, got %v", first)
			}
			if err := os.Rename(first[0], series); err != nil {
				t.Fatal(err)
			}
		} else if !strings.Contains(r.out, "dir: "+e.norm(series)) {
			t.Fatalf("command %d did not continue the series in %s:\n%s", i, series, r.out)
		}
		for _, want := range []string{"result: unfinished", "runs: 5", "runs_done: " + strconv.Itoa(i), "run " + strconv.Itoa(i+1) + " of 5"} {
			if !strings.Contains(r.out, want) {
				t.Fatalf("command %d: missing %q in:\n%s\n%s", i, want, r.out, r.err)
			}
		}
		if ps := e.run("ps").ok(t); !strings.Contains(ps.out, "loaded: none") {
			t.Fatalf("command %d left a model loaded between runs:\n%s", i, ps.out)
		}
		if ls := e.run("ls").ok(t); !strings.Contains(ls.out, "gemma4-26b-iq4xs-64k,unverified,") {
			t.Fatalf("command %d recorded a verdict before the last run:\n%s", i, ls.out)
		}
	}

	r := e.run("bench", "run", "gemma4-26b-iq4xs-64k", "--one-run").ok(t)
	for _, want := range []string{"result: passed", "state: passed", "runs: 5", "runs_passed: 4", "tier2: 0/22"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in:\n%s", want, r.out)
		}
	}
	if ps := e.run("ps").ok(t); !strings.Contains(ps.out, "loaded: none") {
		t.Errorf("the last command left a model loaded:\n%s", ps.out)
	}
	// One series, one record: the five runs live beside its result.json, as one
	// command would have left them.
	results, _ := filepath.Glob(filepath.Join(e.dir, "pill", "benchmark", "*", "result.json"))
	if len(results) != 1 || filepath.Dir(results[0]) != series {
		t.Fatalf("want one result.json, in %s, got %v", series, results)
	}
	runs, _ := filepath.Glob(filepath.Join(e.dir, "pill", "benchmark", "*", "run-*"))
	for i := 1; i <= 5; i++ {
		if _, err := os.Stat(filepath.Join(series, "run-"+strconv.Itoa(i))); err != nil {
			t.Errorf("run-%d is not in %s", i, series)
		}
	}
	if len(runs) != 5 {
		t.Errorf("want five run folders, got %v", runs)
	}
	if left, _ := filepath.Glob(filepath.Join(e.dir, "pill", "benchmark", "*", "series.json")); len(left) != 0 {
		t.Errorf("a finished series left %v", left)
	}
}

func TestBenchRunUsesThrowawayPiDirAndNoSession(t *testing.T) {
	e := newEnv(t)
	e.gguf(gemmaFile)
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)
	e.run("bench", "run", "gemma4-26b-iq4xs-64k")
	log, _ := os.ReadFile(e.fakes.PiLog)
	text := string(log)
	if !strings.Contains(text, "--model pill/gemma4-26b-iq4xs-64k ") || !strings.Contains(text, "--no-session") ||
		!strings.Contains(text, "--no-extensions") {
		t.Errorf("bench Pi invocation:\n%s", text)
	}
	if strings.Contains(text, "dir="+filepath.Join(e.dir, "piagent")+" ") {
		t.Error("bench must never run Pi against the user's agent dir")
	}
}

// Intent (maintainer, 5 Dec 2026): the Mac must not go to sleep on idle while
// a benchmark runs, and the hold ends with the benchmark. pill held no sleep
// assertion, so a benchmark left running overnight stalled with the Mac.
func TestBenchRunKeepsTheMacAwakeUntilItEnds(t *testing.T) {
	// Every kind of benchmark run is left to run for a long time.
	kinds := []struct {
		name string
		args []string
	}{
		{"baseline", nil},
		{"personal", []string{"--personal"}},
		{"prompt variant", []string{"--prompt-variant", "no-tests"}},
	}
	for _, kind := range kinds {
		t.Run(kind.name, func(t *testing.T) {
			e := newEnv(t)
			e.gguf(gemmaFile)
			e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)
			writeUserPiSetup(t, filepath.Join(e.dir, "piagent"))
			// In place of the model's Tier 2 work, the fake Pi notes whether the
			// program that keeps the Mac awake is alive at that moment.
			during := filepath.Join(e.dir, "awake-during-tier2")
			t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT",
				`pid=$(sed -n 's/^pid=\([0-9]*\) .*/\1/p' "$PILL_FAKE_CAFFEINATE_LOG") && kill -0 "$pid" && : > '`+during+`'`)
			e.run(append([]string{"bench", "run", "gemma4-26b-iq4xs-64k"}, kind.args...)...)

			log, _ := os.ReadFile(e.fakes.AwakeLog)
			rest, found := strings.CutPrefix(strings.TrimSpace(string(log)), "pid=")
			pidText, args, _ := strings.Cut(rest, " args=")
			pid, err := strconv.Atoi(pidText)
			if !found || err != nil {
				t.Fatalf("caffeinate was not started once: %q", log)
			}
			// -i holds off idle sleep; -w ties it to pill's own process (this test binary).
			if want := "-i -w " + strconv.Itoa(os.Getpid()); args != want {
				t.Errorf("caffeinate arguments = %q, want %q", args, want)
			}
			if _, err := os.Stat(during); err != nil {
				t.Error("the Mac was not kept awake while Tier 2 ran")
			}
			if syscall.Kill(pid, 0) == nil {
				t.Error("caffeinate is still running after the benchmark ended")
			}
		})
	}
}

// Intent (same source): a benchmark the Mac slept through is reported as
// interrupted by the sleep, with nothing recorded, not as a failed model.
func TestBenchRunErrorNamesTheSleep(t *testing.T) {
	err := benchRunError(context.Background(), bench.SleptError{Asleep: 72 * time.Minute})
	var out *output.Error
	if !errors.As(err, &out) {
		t.Fatalf("err = %v, want an output error", err)
	}
	if out.Msg != "interrupted: the Mac slept for 1h12m0s during the benchmark" || out.Code != output.ExitFailure {
		t.Errorf("error = %q (exit %d)", out.Msg, out.Code)
	}
	if !slices.Contains(out.Help, "nothing was recorded; run the benchmark again") {
		t.Errorf("help = %q, want it to say nothing was recorded", out.Help)
	}
}

// Intent (maintainer, 5 Dec 2026): day-to-day use matches what was measured. The
// benchmark gave a thinking model 32,768 output tokens while Pi's own provider
// kept the registered 8,192, so the model that passed was not the one Pi ran.
func TestPiProviderCarriesTheBenchmarkOutputBudget(t *testing.T) {
	e := newEnv(t)
	e.register() // gemma4-26b at 64k: the catalog registers it as a thinking model

	maxTokens := func(path string) int {
		t.Helper()
		prov, _, err := pi.ReadProvider(path)
		if err != nil || prov == nil {
			t.Fatalf("no pill provider in %s: %v", path, err)
		}
		var p struct {
			Models []struct {
				ID        string `json:"id"`
				MaxTokens int    `json:"maxTokens"`
			} `json:"models"`
		}
		if err := json.Unmarshal(prov, &p); err != nil || len(p.Models) != 1 || p.Models[0].ID != "gemma4-26b-iq4xs-64k" {
			t.Fatalf("provider in %s: %s (%v)", path, prov, err)
		}
		return p.Models[0].MaxTokens
	}
	daily := maxTokens(e.piModels()) // read first: a failed benchmark takes the model out of Pi
	e.run("bench", "run", "gemma4-26b-iq4xs-64k")
	runs, _ := filepath.Glob(filepath.Join(e.dir, "pill", "benchmark", "*", "run-1", "pi-agent", "models.json"))
	if len(runs) != 1 {
		t.Fatalf("benchmark Pi folders: %v", runs)
	}
	// 32,768: the thinking budget, which fits in half of the 65,536-token window.
	if measured := maxTokens(runs[0]); daily != 32768 || measured != 32768 {
		t.Errorf("maxTokens: Pi's provider %d, the benchmark's %d; want 32768 for both", daily, measured)
	}
}

func TestBenchRunFailsTier1AndRemovesFromPi(t *testing.T) {
	e := newEnv(t)
	t.Setenv("PILL_FAKE_PI_TIER1", "wrong")
	e.register()
	r := e.run("bench", "run", "gemma4-26b-iq4xs-64k")
	if r.code != 1 {
		t.Fatalf("a failed gate must exit 1, got %d:\n%s", r.code, r.out)
	}
	for _, want := range []string{"result: failed", "state: failed", "tier2: skipped (tier 1 failed)", "reason: ", "the default model failed"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in:\n%s", want, r.out)
		}
	}
	if prov, _, _ := pi.ReadProvider(e.piModels()); prov != nil {
		t.Errorf("a failed model must not stay in Pi: %s", prov)
	}
	ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini"))
	if !strings.Contains(string(ini), "[gemma4-26b-iq4xs-64k]") {
		t.Error("a failed model stays in models.ini")
	}
	e.run("default", "gemma4-26b-iq4xs-64k").fails(t, 1, "failed its benchmark")
	e.run().fails(t, 1, "failed its benchmark") // pill itself refuses to launch it

	// The escape hatch: an explicit override puts it back as unverified.
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)
	if ls := e.run("ls").ok(t); !strings.Contains(ls.out, "gemma4-26b-iq4xs-64k,unverified,") {
		t.Errorf("ls after override:\n%s", ls.out)
	}
}

// A failed model whose settings change afterwards goes back to candidate:
// hidden from Pi, and every command agrees, including pill itself.
func TestBenchFailedThenSettingsChangedIsCandidate(t *testing.T) {
	e := newEnv(t)
	t.Setenv("PILL_FAKE_PI_TIER1", "wrong")
	e.register()
	e.run("bench", "run", "gemma4-26b-iq4xs-64k").fails(t, 1, "state: failed")

	// A hand edit to the model's settings: the failed verdict no longer applies.
	toml := filepath.Join(e.dir, "pill", "config", "models.toml")
	data, _ := os.ReadFile(toml)
	if err := os.WriteFile(toml, []byte(strings.Replace(string(data), "temp = 1.0", "temp = 0.8", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	e.run("sync").ok(t)

	if ls := e.run("ls").ok(t); !strings.Contains(ls.out, "gemma4-26b-iq4xs-64k,candidate,") {
		t.Errorf("ls after settings change:\n%s", ls.out)
	}
	if prov, _, _ := pi.ReadProvider(e.piModels()); prov != nil {
		t.Errorf("a candidate must not reach Pi: %s", prov)
	}
	e.run("default", "gemma4-26b-iq4xs-64k").fails(t, 1, "not registered with Pi")
	launched := false
	orig := pi.ExecFunc
	pi.ExecFunc = func(string, []string, []string) error { launched = true; return nil }
	defer func() { pi.ExecFunc = orig }()
	e.run().fails(t, 1, "not registered with Pi")
	if launched {
		t.Error("pill launched Pi on a model Pi does not list")
	}

	// The explicit override still offers it to Pi.
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)
	if ls := e.run("ls").ok(t); !strings.Contains(ls.out, "gemma4-26b-iq4xs-64k,unverified,") {
		t.Errorf("ls after override:\n%s", ls.out)
	}
	e.run("default", "gemma4-26b-iq4xs-64k").ok(t)
}

// Intent (maintainer): the gate's free-memory floor is 5%, not 10%. Free
// memory below 10% is normal while someone uses the Mac, so only a fall below
// 5% fails a run. Thresholds stay flags.
func TestBenchRunLowMemoryFailsGate(t *testing.T) {
	needNode(t)
	e := newEnv(t)
	solveTier2(t)
	e.gguf(gemmaFile)
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)

	e.sys.Samples = []sysinfo.Sample{{FreePct: 4, Pressure: 4, GPUUtilPct: -1}}
	r := e.run("bench", "run", "gemma4-26b-iq4xs-64k")
	if r.code != 1 || !strings.Contains(r.out, "free memory stayed above the limit") {
		t.Errorf("4%% free at the default floor: exit %d:\n%s", r.code, r.out)
	}

	e.sys.Samples = []sysinfo.Sample{{FreePct: 6, Pressure: 4, GPUUtilPct: -1}}
	r = e.run("bench", "run", "gemma4-26b-iq4xs-64k", "--runs", "1")
	if r.code != 0 || !strings.Contains(r.out, "result: passed") {
		t.Errorf("6%% free failed the default floor: exit %d:\n%s", r.code, r.out)
	}
	r = e.run("bench", "run", "gemma4-26b-iq4xs-64k", "--min-free-pct", "10")
	if r.code != 1 || !strings.Contains(r.out, "free memory stayed above the limit") {
		t.Errorf("flag ignored: exit %d:\n%s", r.code, r.out)
	}
}

func TestBenchRunTier2ScoreAndCap(t *testing.T) {
	needNode(t)
	e := newEnv(t)
	e.gguf(gemmaFile)
	r := e.run("bench", "run", "gemma4-26b-iq4xs-64k") // not registered yet: bench registers it as unverified
	// The fake Pi makes three read calls and writes no file, and the reason says so.
	if r.code != 1 || !strings.Contains(r.out, "tier2: 0/22") ||
		!strings.Contains(r.out, `reason: "tier 2 score 0/22: no engine.mjs, none of the 3 tool call(s) wrote it"`) {
		t.Errorf("exit %d:\n%s", r.code, r.out)
	}
	// It was registered as unverified for the benchmark but never offered to Pi.
	if prov, _, _ := pi.ReadProvider(e.piModels()); prov != nil {
		t.Errorf("a failed candidate must not reach Pi: %s", prov)
	}

	t.Setenv("PILL_FAKE_PI_TIER2_SLEEP", "30")
	r = e.run("bench", "run", "gemma4-26b-iq4xs-64k", "--tier2-max-minutes", "0.03")
	if !strings.Contains(r.out, "cap") {
		t.Errorf("cap not reported:\n%s", r.out)
	}
}

func TestBenchRunPullsMissingModelFirst(t *testing.T) {
	needNode(t)
	e := newEnv(t)
	hub := gemmaHub(t)
	solveTier2(t)
	r := e.run("bench", "run", "gemma4-26b", "--runs", "2").ok(t)
	if hub.Hits("/resolve/") != 1 || !strings.Contains(r.out, "runs: 2") || !strings.Contains(r.out, "result: passed") {
		t.Errorf("hub hits=%d:\n%s", hub.Hits("/resolve/"), r.out)
	}
}

func TestBenchRunValidatesArguments(t *testing.T) {
	e := newEnv(t)
	e.run("bench", "run", "x", "--runs", "0").fails(t, 2, "--runs 0 is not valid")
	e.run("bench", "run").fails(t, 2, "accepts 1 arg")
	e.run("bench", "run", "no-such-model").fails(t, 1, "unknown model")
}

func TestLaterFailureDemotesPassedModelWithoutPromptInAgentMode(t *testing.T) {
	needNode(t)
	e := newEnv(t)
	solveTier2(t)
	e.gguf(gemmaFile)
	e.run("bench", "run", "gemma4-26b-iq4xs-64k").ok(t)

	t.Setenv("PILL_FAKE_PI_TIER1", "wrong")
	r := e.run("bench", "run", "gemma4-26b-iq4xs-64k")
	if r.code != 1 || !strings.Contains(r.out, "state: failed") {
		t.Errorf("exit %d:\n%s", r.code, r.out)
	}
	if prov, _, _ := pi.ReadProvider(e.piModels()); prov != nil {
		t.Errorf("demoted model still in Pi: %s", prov)
	}
}

func TestSummaryEmptyAndFlags(t *testing.T) {
	e := newEnv(t)
	r := e.run("bench", "summary").ok(t)
	golden(t, "summary_empty", r.out)
	e.run("bench", "summary", "--all").ok(t)
	e.run("bench", "summary", "--bogus").fails(t, 2, "unknown flag")
}

func TestSummaryFlagsOlderLlamaBuild(t *testing.T) {
	needNode(t)
	e := newEnv(t)
	solveTier2(t)
	e.gguf(gemmaFile)
	e.run("bench", "run", "gemma4-26b-iq4xs-64k").ok(t)

	// Pretend llama.cpp was upgraded after the benchmark ran.
	t.Setenv("PILL_FAKE_LLAMA_BUILD", "1000")
	if s := e.run("bench", "summary").ok(t); !strings.Contains(s.out, ",999*,") || !strings.Contains(s.out, "help[1]: * benched on a different llama.cpp build") {
		t.Errorf("summary should flag the older build:\n%s", s.out)
	}
	if ls := e.run("ls").ok(t); !strings.Contains(ls.out, "note") || !strings.Contains(ls.out, "benched on older llama.cpp (build 999, now 1000)") {
		t.Errorf("ls should flag the older build:\n%s", ls.out)
	}
	if d := e.run("doctor").ok(t); !strings.Contains(d.out, "bench-freshness,warn") {
		t.Errorf("doctor should flag the older build:\n%s", d.out)
	}
}

// Declining the demotion keeps the registration, but the benchmark still
// failed, so `pill bench run x && ...` must stop.
func TestBenchRunExitsNonZeroWhenDemotionIsDeclined(t *testing.T) {
	needNode(t)
	e := newEnv(t)
	solveTier2(t)
	e.gguf(gemmaFile)
	e.run("bench", "run", "gemma4-26b-iq4xs-64k").ok(t)

	t.Setenv("PILL_FAKE_PI_TIER1", "wrong")
	r := e.invokeAtTerminal("n\n", "bench", "run", "gemma4-26b-iq4xs-64k")
	if r.code != 1 || !strings.Contains(r.out, "kept as passed") {
		t.Fatalf("exit %d:\n%s\n%s", r.code, r.out, r.err)
	}
	if ls := e.run("ls").ok(t); !strings.Contains(ls.out, "gemma4-26b-iq4xs-64k,passed,") {
		t.Errorf("a declined demotion keeps the model passed:\n%s", ls.out)
	}
}
