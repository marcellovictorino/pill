package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/marcellovictorino/pill/internal/bench"
	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/pi"
	"github.com/marcellovictorino/pill/internal/preset"
	"github.com/marcellovictorino/pill/internal/registry"
	"github.com/marcellovictorino/pill/internal/sysinfo"
	"github.com/marcellovictorino/pill/internal/version"
)

func newBenchCmd(a *App) *cobra.Command {
	c := &cobra.Command{
		Use:   "bench",
		Short: "Benchmark models on this machine and rank the results",
		Long: `Benchmark models on this machine. A model that passes is marked "passed" and
registered with Pi; one that fails is marked "failed" and never reaches Pi.

Use 'pill bench run <name>' to measure and 'pill bench summary' to compare.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	c.AddCommand(newBenchRunCmd(a), newBenchSummaryCmd(a))
	return c
}

func newBenchRunCmd(a *App) *cobra.Command {
	th := bench.FlagThresholds()
	var runs, ctxSize int
	var personal, oneRun, tier2Only bool
	var variant string
	c := &cobra.Command{
		Use:   "run <name>",
		Short: "Run Tier 1 and Tier 2 on a model and apply the gate",
		Long: `Benchmark a model through the router, from a cold start.

Tier 1: an agent-sized request (~8K tokens) must finish within the time limit
without free memory dropping below the limit, and Pi must complete a
tool-calling turn correctly. Tier 2 (only if Tier 1 passed): Pi must build a
small spec-driven program, which a hidden verifier script then scores; a pass
needs the full score within the time cap. A model passes when every run passes
Tier 1 and the memory limit, and Tier 2 passes in at least 80% of runs (4 of
the default 5; with fewer runs, every run).

<name> is a catalog name, a registered model, or a Hugging Face reference; the
GGUF is downloaded if missing. Results are saved under ~/.pill/benchmark.
This takes a while: five runs by default, each up to ~25 minutes (~40 with
thinking on).

While it runs, pill keeps the Mac from going to sleep on idle. The time cap
and the recorded times count on the clock, so a run the Mac still slept
through (a closed lid) is interrupted and nothing is recorded.

--personal runs the same tasks with a copy of your own Pi setup (skills,
AGENTS.md, extensions, online; Hindsight and session history left out), to show
whether that setup helps or is noise. It is informational: no pass or fail, no
change to the model's state or to what Pi lists, and nothing is added to
results.json. The model must already be registered and downloaded. Results are
saved in ~/.pill/personal/results.json; compare them with
'pill bench summary --personal'. Never commit or catalogue them.

--prompt-variant <name> runs the bare benchmark with a named rule appended to
Pi's system prompt for Tier 2 (no-tests: "Write no tests and do not use TDD;
check your work once, then stop."). It is informational like --personal: no
pass or fail, nothing added to results.json, the model must already be
registered and downloaded, and results are saved in
~/.pill/variants/results.json. Compare with a bare run of the same model.

--tier2-only skips Tier 1 and builds the Tier 2 task on every run, to measure a
model whose Tier 1 failed. It is informational like --personal: no pass or fail,
no change to the model's state or to what Pi lists, and no benchmark result is
added to results.json (a GGUF that needs a scan is still scanned and recorded).
Results are saved in ~/.pill/tier2-only; compare them with the
model's recorded results in 'pill catalog'. Give --runs 1 for a single build.

--one-run takes the series one run per command: each command runs the next
cold-start run and exits, and the command that runs the last one judges them
all together and records the verdict, the same result as one command would
give. Each command unloads the model when it ends, so a job queue that
reserves the machine per command lets other work in between runs. A series resumes only with the same model
settings, --runs, limits and software versions; otherwise a new one starts.`,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeModels(modelSources{catalog: true, registered: true}),
		RunE: func(cmd *cobra.Command, args []string) error {
			if runs < 1 {
				return output.Usage([]string{"--runs must be 1 or more"}, "--runs %d is not valid", runs)
			}
			if err := a.load(); err != nil {
				return err
			}
			if variant != "" && personal {
				return output.Usage([]string{"use one of them"}, "--prompt-variant and --personal cannot be combined")
			}
			if oneRun && (variant != "" || personal) {
				return output.Usage([]string{"run the series in one command"}, "--one-run applies to the bare benchmark only")
			}
			if tier2Only && (variant != "" || personal || oneRun) {
				return output.Usage([]string{"use one of them"}, "--tier2-only cannot be combined with --prompt-variant, --personal or --one-run")
			}
			if tier2Only {
				return runTier2OnlyBench(cmd.Context(), a, args[0], runs, th)
			}
			if variant != "" {
				return runVariantBench(cmd.Context(), a, args[0], variant, runs, th)
			}
			if personal {
				return runPersonalBench(cmd.Context(), a, args[0], runs, th)
			}
			return runBench(cmd.Context(), a, args[0], ctxSize, runs, oneRun, th)
		},
	}
	c.Flags().IntVar(&runs, "runs", bench.DefaultRuns, "number of cold-start runs; Tier 2 must pass in at least 80% of them")
	c.Flags().IntVar(&ctxSize, "ctx", 0, "context size when benchmarking a model that is not registered yet")
	c.Flags().BoolVar(&oneRun, "one-run", false, "run only the next run of the series and exit; repeat the command until it gives the verdict")
	c.Flags().BoolVar(&personal, "personal", false, "run with a copy of your own Pi setup; informational, kept apart from results.json")
	c.Flags().StringVar(&variant, "prompt-variant", "", "append a named rule to Pi's system prompt for Tier 2 (no-tests); informational, kept apart from results.json")
	c.Flags().BoolVar(&tier2Only, "tier2-only", false, "skip Tier 1 and build the Tier 2 task on each run; informational, kept apart from results.json")
	c.Flags().Float64Var(&th.Tier1MaxSeconds, "tier1-max-seconds", th.Tier1MaxSeconds, "Tier 1: time limit for the agent-sized request")
	c.Flags().Float64Var(&th.MinFreePct, "min-free-pct", th.MinFreePct, "Tier 1: free memory must stay at or above this percentage")
	c.Flags().Float64Var(&th.Tier2MaxMinutes, "tier2-max-minutes", th.Tier2MaxMinutes, "Tier 2: time cap for building the task in minutes; 0 uses 15 for models with thinking off and 30 for models with thinking on")
	return c
}

// benchOutcome is what one benchmark run decided. With --one-run, Done is
// false until the series' last run: Res then holds the runs so far, and no
// verdict was recorded.
type benchOutcome struct {
	Model config.Model
	Res   config.Result
	State string
	Dir   string
	Note  string
	Done  bool
}

// benchModel pulls (when needed), registers and benchmarks one model and
// records the verdict. It prints nothing: runBench and `pill sync --bench`
// decide how to report.
func (a *App) benchModel(ctx context.Context, arg string, ctxSize, runs int, oneRun bool, th config.Thresholds) (*benchOutcome, error) {
	// One benchmark at a time: a second one would load another model into the
	// router and disturb the first one's measurements.
	lock, err := bench.Acquire(a.paths.BenchLock())
	if errors.Is(err, bench.ErrBusy) {
		return nil, output.Fail([]string{"wait for it to finish, then run this again"}, "%v", err)
	} else if err != nil {
		return nil, output.Fail(nil, "%v", err)
	}
	defer lock.Release()
	defer a.keepAwake()()
	snap, err := a.reg.Load()
	if err != nil {
		return nil, output.Fail(nil, "%v", err)
	}
	m, err := a.reg.Resolve(snap, arg, ctxSize)
	if err != nil {
		return nil, output.Fail([]string{"see the built-in models: pill catalog"}, "%v", err)
	}
	if a.reg.FileSize(m) == 0 { // pull if needed
		if m.Repo == "" {
			return nil, output.Fail([]string{"copy the GGUF into " + a.settings.ModelsDir}, "%s is not on disk and has no download source", m.Name)
		}
		file, _, _, err := a.pullModel(ctx, snap, m, remotePathOf(arg))
		if err != nil {
			return nil, err
		}
		m.File = file.Name()
	}
	if snap, err = a.ensureCleared(ctx, m); err != nil { // scans what the pull did not
		return nil, err
	}
	piBin, err := pi.Binary()
	if err != nil {
		return nil, output.Fail([]string{"install Pi: brew install pi-coding-agent"}, "%v", err)
	}
	if _, err := lookNode(); err != nil {
		return nil, output.Fail([]string{"Node ships with Pi: brew install pi-coding-agent"}, "%v", err)
	}

	prevState, applied, err := a.registerCandidate(ctx, snap, m, arg)
	if err != nil {
		return nil, err
	}
	if err := a.startBenchRouter(ctx, applied); err != nil {
		return nil, err
	}
	runner := a.newBenchRunner(piBin, lock)

	stamp := time.Now().UTC().Format("20060102T150405Z")
	plan := bench.Plan{Model: m, Runs: runs, Thresholds: th, Dir: filepath.Join(a.paths.BenchmarkDir(), stamp+"-"+m.Name)}
	if oneRun {
		return a.benchNext(ctx, runner, plan, prevState)
	}
	a.printer.Progress("benchmarking %s (%d run(s)); results in %s", m.Name, runs, plan.Dir)
	res, err := runner.Run(ctx, plan)
	if err != nil {
		return nil, benchRunError(ctx, err)
	}

	state, note, err := a.recordVerdict(ctx, m, res, plan.Dir, prevState)
	if err != nil {
		return nil, err
	}

	return &benchOutcome{Model: m, Res: res, State: state, Dir: plan.Dir, Note: note, Done: true}, nil
}

// benchNext runs the next run of the model's unfinished series, or starts one.
// A series resumes only if it measures the same thing: same model settings,
// run count, limits and software versions.
func (a *App) benchNext(ctx context.Context, runner *bench.Runner, plan bench.Plan, prevState string) (*benchOutcome, error) {
	m := plan.Model
	if dir, s, ok := bench.LatestSeries(a.paths.BenchmarkDir(), m.Name); ok {
		if s.Measures(plan, runner.Env) {
			plan.Dir = dir
		} else {
			a.printer.Progress("note: starting a new series; the unfinished one in %s was run with other settings", dir)
		}
	}
	a.printer.Progress("benchmarking %s one run at a time (%d run(s)); results in %s", m.Name, plan.Runs, plan.Dir)
	res, done, err := runner.RunNext(ctx, plan)
	if err != nil {
		return nil, benchRunError(ctx, err)
	}
	// Free the memory when the command ends, as its reservation in a job queue
	// does, even when the verdict cannot be recorded: the next run starts cold
	// anyway.
	defer func() {
		if _, err := a.rt.UnloadAll(ctx); err != nil {
			a.printer.Progress("note: cannot unload %s after the run: %v", m.Name, err)
		}
	}()
	out := &benchOutcome{Model: m, Res: res, State: prevState, Dir: plan.Dir, Done: done}
	if done {
		if out.State, out.Note, err = a.recordVerdict(ctx, m, res, plan.Dir, prevState); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// keepAwake holds off idle sleep until the returned release is called, so a
// benchmark left to run does not stall with a sleeping Mac. The benchmark runs
// without it too, so a failure is a note.
func (a *App) keepAwake() (release func()) {
	release, err := bench.KeepAwake()
	if err != nil {
		a.printer.Progress("note: cannot keep the Mac awake (%v); if it sleeps, the benchmark is interrupted", err)
	}
	return release
}

// benchRunError is what the user is told when a benchmark did not finish. A
// run that was interrupted, by the user or by the Mac going to sleep, records
// nothing.
func benchRunError(ctx context.Context, err error) error {
	again := "nothing was recorded; run the benchmark again"
	var slept bench.SleptError
	switch {
	case errors.As(err, &slept):
		return output.Fail([]string{again, "keep the Mac awake while it runs: closing the lid puts it to sleep"}, "%v", err)
	case ctx.Err() != nil:
		return output.Fail([]string{again}, "interrupted")
	}
	return output.Fail(nil, "%v", err)
}

// startBenchRouter benchmarks through the main router: it frees whatever the
// router has loaded, then makes sure it knows the candidate. It never unloads
// a server pill did not start.
func (a *App) startBenchRouter(ctx context.Context, applied registry.Applied) error {
	if err := a.requireOwnRouter(ctx); err != nil {
		return err
	}
	if a.rt.Healthy(ctx) {
		if _, err := a.rt.UnloadAll(ctx); err != nil {
			return output.Fail([]string{"pill stop --all"}, "cannot unload the router's current model: %v", err)
		}
	}
	_, err := a.ensureRouter(ctx, applied)
	return err
}

// newBenchRunner records what the benchmark runs on, so results stay comparable.
func (a *App) newBenchRunner(piBin string, lock *bench.Lock) *bench.Runner {
	ramBytes, _ := a.deps.Sys.TotalRAMBytes()
	env := config.Environment{
		LlamaCpp: a.llamaVersion(), Pill: version.Version, MacOS: a.deps.Sys.OSVersion(), RAMGB: sysinfo.RAMGB(ramBytes),
	}
	env.Pi, _ = pi.Version(piBin)
	runner := bench.NewRunner(a.rt, a.deps.Sys, piBin, env)
	runner.Lock = lock
	runner.Log = func(format string, args ...any) { a.printer.Progress(format, args...) }
	return runner
}

// registerCandidate writes the candidate into models.toml and models.ini as
// unverified, and returns its previous state. It does not reach Pi unless it
// was already registered there.
func (a *App) registerCandidate(ctx context.Context, snap *snapshot, m config.Model, arg string) (prevState string, applied registry.Applied, err error) {
	loaded, hadEntry := snap.Models.Find(m.Name)
	var loadedCopy config.Model
	if hadEntry {
		loadedCopy = *loaded
	}
	_, applied, err = a.reg.UpdateApply(ctx, func(s *snapshot) error {
		// Resolving, and maybe downloading, took a while. Register the
		// candidate only if its entry is still what Resolve saw: otherwise a
		// concurrent rm would be undone, or an add overwritten.
		cur, has := s.Models.Find(m.Name)
		if has != hadEntry || (has && !sameModel(*cur, loadedCopy)) {
			return output.Fail([]string{"run the benchmark again: pill bench run " + arg}, "%s was changed while the benchmark was being prepared", m.Name)
		}
		s.Models.Upsert(m)
		s.Results.Ensure(m.Name)
		prevState = a.reg.State(s, m)
		return nil
	})
	if err != nil {
		return "", applied, wrapState(err)
	}
	return prevState, applied, nil
}

// recordVerdict stores a finished benchmark's result and returns the model's
// resulting state, plus a note when the verdict did not change it.
func (a *App) recordVerdict(ctx context.Context, m config.Model, res config.Result, dir, prevState string) (state, note string, err error) {
	// The latest result decides the state. The prompt (if any) comes first,
	// outside the state lock, because it waits for a person.
	demote := true
	if !res.Passed && prevState == config.StatePassed {
		demote = a.confirmDemotion(m.Name)
	}
	_, applied, err := a.reg.UpdateApply(ctx, func(s *snapshot) error {
		// The benchmark ran for minutes. Judge the entry as it is now: if it was
		// removed or redefined meanwhile (pill rm, pill add --ctx), the verdict
		// belongs to something that no longer exists, and writing it back would
		// resurrect or overwrite the other command's change.
		cur, ok := s.Models.Find(m.Name)
		switch {
		case !ok:
			return output.Fail([]string{"the full result is in " + dir}, "%s was removed while it was being benchmarked; its verdict was not recorded", m.Name)
		case !sameModel(*cur, m):
			return output.Fail([]string{"the full result is in " + dir, "benchmark it again: pill bench run " + m.Name}, "%s was changed while it was being benchmarked; its verdict was not recorded", m.Name)
		}
		st := s.Results.Ensure(m.Name)
		st.Latest = &res
		st.PresetHash = preset.SectionHash(m, a.settings.ModelsDir)
		st.GGUFSize = a.reg.FileSize(m)
		if res.Passed {
			st.State = config.Next(st.State, config.EventPass)
		} else if !demote {
			note = "kept as passed: demotion declined"
		} else {
			st.State = config.Next(st.State, config.EventFail)
		}
		state = st.State
		return nil
	})
	if err != nil {
		return "", "", wrapState(err)
	}
	if a.rt.Healthy(ctx) {
		if _, err := a.ensureRouter(ctx, applied); err != nil {
			return "", "", err
		}
	}
	return state, note, nil
}

func runBench(ctx context.Context, a *App, arg string, ctxSize, runs int, oneRun bool, th config.Thresholds) error {
	out, err := a.benchModel(ctx, arg, ctxSize, runs, oneRun, th)
	if err != nil {
		return err
	}
	if !out.Done {
		a.printer.Emit(seriesDoc(out.Res, runs, out.Dir))
		return nil
	}
	res, m := out.Res, out.Model
	doc := benchDoc(res, out.State, out.Dir, out.Note)
	var help []string
	switch {
	case res.Passed && a.settings.Default != m.Name:
		help = append(help, "make it the default: pill default "+m.Name)
	case !res.Passed && a.settings.Default == m.Name:
		help = append(help, "the default model failed: choose another with pill default <name>")
	}
	help = append(help, "compare models: pill bench summary")
	a.printer.Emit(doc.Set("help", help))
	if !res.Passed {
		return output.ExitWith(output.ExitFailure) // scripts can branch: bench run x && pill default x
	}
	return nil
}

// benchDoc renders a result for the terminal or an agent.
func benchDoc(res config.Result, state, dir, note string) output.Obj {
	verdict := "failed"
	if res.Passed {
		verdict = "passed"
	}
	passed := 0
	for _, r := range res.Runs {
		if r.Passed {
			passed++
		}
	}
	doc := output.Obj{}.Set("model", res.Model).Set("result", verdict).Set("state", state).
		Set("runs", len(res.Runs)).Set("runs_passed", passed)
	var t1Secs, t2Secs, minFree, swap, tok float64
	t1, t2ran := true, false
	score, total, reasoning, reason, warning := -1, 0, 0, "", ""
	for _, r := range res.Runs {
		t1 = t1 && r.Tier1Pass
		t1Secs = max(t1Secs, r.Tier1Seconds)
		if r.Tier2Ran {
			if !t2ran || r.Tier2ReasoningChars < reasoning {
				reasoning = r.Tier2ReasoningChars // the run that reasoned least
			}
			t2ran = true
			if score < 0 || r.Tier2Score < score {
				score, total = r.Tier2Score, r.Tier2Total
			}
			t2Secs = max(t2Secs, r.Tier2Seconds)
		}
		if reason == "" {
			reason = r.Reason
		}
		if warning == "" {
			warning = r.Tier2ThinkingWarning
		}
		if minFree == 0 || r.MinFreePct < minFree {
			minFree = r.MinFreePct
		}
		swap = max(swap, r.SwapGrowthMB)
		tok += r.GenTokPerSec
	}
	doc = doc.Set("tier1", fmt.Sprintf("%s (%.0fs)", passFail(t1), t1Secs))
	if t2ran {
		doc = doc.Set("tier2", fmt.Sprintf("%d/%d in %.1f min", score, total, t2Secs/60)).Set("tier2_reasoning_chars", reasoning)
	} else {
		doc = doc.Set("tier2", "skipped (tier 1 failed)")
	}
	doc = doc.Set("min_free_pct", int(minFree)).Set("swap_growth_mb", int(swap))
	if len(res.Runs) > 0 {
		doc = doc.Set("tok_per_s", int(tok/float64(len(res.Runs))))
	}
	if reason != "" {
		doc = doc.Set("reason", reason)
	}
	if warning != "" {
		doc = doc.Set("warning", warning)
	}
	if note != "" {
		doc = doc.Set("note", note)
	}
	return doc.Set("dir", dir)
}

// seriesDoc reports a --one-run series that still has runs to go. Nothing is
// judged yet, so it shows only how many runs are done and passed.
func seriesDoc(res config.Result, runs int, dir string) output.Obj {
	passed := 0
	for _, r := range res.Runs {
		if r.Passed {
			passed++
		}
	}
	return output.Obj{}.Set("model", res.Model).Set("result", "unfinished").
		Set("runs", runs).Set("runs_done", len(res.Runs)).Set("runs_passed", passed).Set("dir", dir).
		Set("help", []string{fmt.Sprintf("run the same command again for run %d of %d; the last one records the verdict", len(res.Runs)+1, runs)})
}

func passFail(ok bool) string {
	if ok {
		return "pass"
	}
	return "fail"
}

// confirmDemotion asks before a previously passed model is demoted. Only a
// person at a terminal is asked; agents and pipes never see a prompt, so the
// demotion just happens (and is reported).
func (a *App) confirmDemotion(name string) bool {
	if !a.deps.StdinTTY || !a.printer.TTY || !a.printer.Human {
		return true
	}
	fmt.Fprintf(a.deps.Err, "%s passed before but failed this time. Demote it to failed and remove it from Pi? [y/N] ", name)
	line, _ := bufio.NewReader(a.deps.In).ReadString('\n')
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "y")
}

func newBenchSummaryCmd(a *App) *cobra.Command {
	var all, personal bool
	c := &cobra.Command{
		Use:   "summary",
		Short: "Ranked benchmark results for this machine",
		Long: `Rank benchmarked models: passed both tiers first, then Tier 1 only, then
failed; within a group by Tier 2 score, minimum free memory, then Tier 2 time.
By default each registered model shows its latest result; --all shows every
result ever recorded, including removed models.

A * after the llama.cpp build means the result was measured on a different
build than the one installed now.

--personal shows the results of 'pill bench run <name> --personal' (your own
Pi setup) beside each model's latest bare result. They are informational: there
is no pass or fail, and they are never part of the ranking above.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.load(); err != nil {
				return err
			}
			if personal {
				return personalSummary(a)
			}
			snap, err := a.reg.Load()
			if err != nil {
				return output.Fail(nil, "%v", err)
			}
			results, err := bench.LoadResults(a.paths.BenchmarkDir())
			if err != nil {
				return output.Fail(nil, "%v", err)
			}
			current := bench.BuildOf(a.llamaVersion())
			var keep func(string) bool
			if !all {
				keep = func(model string) bool { _, ok := snap.Models.Find(model); return ok }
			}
			rows := bench.Summarize(results, all, current, keep)
			table := make([]output.Obj, 0, len(rows))
			stale := false
			for _, r := range rows {
				build := r.Build
				if r.OlderBuild {
					build += "*"
					stale = true
				}
				table = append(table, output.Obj{}.
					Set("rank", r.Rank).Set("model", r.Model).Set("result", passFail(r.Passed)).Set("t1", r.Tier1).
					Set("t2", r.Tier2Score).Set("t2_min", fmt.Sprintf("%.1f", r.Tier2Secs/60)).
					Set("min_free_pct", int(r.MinFreePct)).Set("swap_mb", int(r.SwapGrowthM)).
					Set("tok_s", int(r.TokPerSec)).Set("runs", r.Runs).
					Set("llama_cpp", orDash(build)).Set("date", r.Date))
			}
			var help []string
			switch {
			case len(rows) == 0:
				help = append(help, "benchmark a model: pill bench run <name>")
			case stale:
				help = append(help, "* benched on a different llama.cpp build than the installed "+current+"; re-run pill bench run <name> to refresh")
			}
			a.printer.Emit(output.Obj{}.Set("ranking", table).Set("help", help))
			return nil
		},
	}
	c.Flags().BoolVar(&all, "all", false, "show every recorded result, not just the latest per model")
	c.Flags().BoolVar(&personal, "personal", false, "show personal results (your own Pi setup) beside the bare baseline")
	return c
}

// llamaVersion returns llama-server's version string ("" if unavailable).
func (a *App) llamaVersion() string {
	bin, err := a.routerBinary()
	if err != nil {
		return ""
	}
	v := llamaVersion(bin)
	if strings.HasPrefix(v, "(") {
		return ""
	}
	return v
}

// olderBuildNotes maps model name to a warning for results measured on a
// different llama.cpp build than the one installed now. A llama.cpp upgrade
// does not invalidate a pass, but it is worth knowing.
func (a *App) olderBuildNotes(snap *snapshot) map[string]string {
	current := bench.BuildOf(a.llamaVersion())
	notes := map[string]string{}
	if current == "" {
		return notes
	}
	for name, st := range snap.Results.Models {
		if st.Latest == nil {
			continue
		}
		if b := bench.BuildOf(st.Latest.Env.LlamaCpp); b != "" && b != current {
			notes[name] = "benched on older llama.cpp (build " + b + ", now " + current + ")"
		}
	}
	return notes
}
