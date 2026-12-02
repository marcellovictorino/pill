package cmd

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/marcellovictorino/pill/internal/bench"
	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/pi"
)

// runVariantBench is `pill bench run <name> --prompt-variant <v>`: a bare run with a named rule
// appended to Pi's system prompt for Tier 2. Like a personal run it is informational and cannot
// reach the gate: it never records a verdict, never writes results.json and never registers or
// removes a model, so a variant can never count as the baseline.
func runVariantBench(ctx context.Context, a *App, arg, variant string, runs int, th config.Thresholds) error {
	if _, ok := bench.Variants[variant]; !ok {
		return output.Usage([]string{"known variants: no-tests"}, "unknown prompt variant %q", variant)
	}
	lock, err := bench.Acquire(a.paths.BenchLock())
	if errors.Is(err, bench.ErrBusy) {
		return output.Fail([]string{"wait for it to finish, then run this again"}, "%v", err)
	} else if err != nil {
		return output.Fail(nil, "%v", err)
	}
	defer lock.Release()

	if inGitWorkTree(a.paths.VariantDir()) {
		return output.Fail([]string{"unset PILL_HOME or point it outside every repository"},
			"refusing to write variant results inside a git work tree: %s", a.paths.VariantDir())
	}
	snap, err := a.reg.Load()
	if err != nil {
		return output.Fail(nil, "%v", err)
	}
	m, ok := snap.Models.Find(arg)
	if !ok {
		return output.Fail([]string{"run it bare first: pill bench run " + arg}, "%s is not registered; a variant run compares against a bare one", arg)
	}
	if a.reg.FileSize(*m) == 0 {
		return output.Fail([]string{"download it first: pill bench run " + m.Name}, "%s is not on disk", m.Name)
	}
	if _, err = a.ensureCleared(ctx, *m); err != nil {
		return err
	}
	piBin, err := pi.Binary()
	if err != nil {
		return output.Fail([]string{"install Pi: brew install pi-coding-agent"}, "%v", err)
	}
	if _, err := lookNode(); err != nil {
		return output.Fail([]string{"Node ships with Pi: brew install pi-coding-agent"}, "%v", err)
	}
	snap, applied, err := a.reg.RefreshRouter(ctx)
	if err != nil {
		return output.Fail(nil, "%v", err)
	}
	if m, ok = snap.Models.Find(arg); !ok {
		return output.Fail(nil, "%s was removed while the benchmark was being prepared", arg)
	}
	if err := a.startBenchRouter(ctx, applied); err != nil {
		return err
	}
	runner := a.newBenchRunner(piBin, lock)
	runner.Variant = variant

	stamp := time.Now().UTC().Format("20060102T150405Z")
	plan := bench.Plan{Model: *m, Runs: runs, Thresholds: th, Dir: filepath.Join(a.paths.VariantBenchmarkDir(), stamp+"-"+variant+"-"+m.Name)}
	a.printer.Progress("variant %q benchmark of %s (%d run(s)); results in %s", variant, m.Name, runs, plan.Dir)
	res, err := runner.Run(ctx, plan)
	if err != nil {
		if ctx.Err() != nil {
			return output.Fail([]string{"nothing was recorded; run the benchmark again"}, "interrupted")
		}
		return output.Fail(nil, "%v", err)
	}
	if err := config.AppendVariant(a.paths, config.VariantResult{Result: res, Variant: variant}); err != nil {
		return output.Fail([]string{"the full result is in " + plan.Dir}, "%v", err)
	}
	t2 := 0
	for _, rr := range res.Runs {
		if rr.Tier2Ran && rr.Tier2Total > 0 && rr.Tier2Score == rr.Tier2Total {
			t2++
		}
	}
	a.printer.Emit(output.Obj{}.Set("model", m.Name).Set("variant", variant).Set("result", "variant (informational)").
		Set("runs", len(res.Runs)).Set("t2_full_marks", fmt.Sprintf("%d/%d", t2, len(res.Runs))).Set("dir", plan.Dir).
		Set("help", []string{"compare with the baseline run of the same model; a variant result is not a baseline and never reaches results.json"}))
	return nil
}
