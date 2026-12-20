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

// runTier2OnlyBench is `pill bench run <name> --tier2-only`: Tier 2 on every run, with Tier 1 set
// aside. Like a variant run it is informational and cannot reach the gate: it never records a
// verdict, never writes a benchmark result to results.json and never registers or removes a
// model, so its result can never make a model pass or fail.
func runTier2OnlyBench(ctx context.Context, a *App, arg string, runs int, th config.Thresholds) error {
	lock, err := bench.Acquire(a.paths.BenchLock())
	if errors.Is(err, bench.ErrBusy) {
		return output.Fail([]string{"wait for it to finish, then run this again"}, "%v", err)
	} else if err != nil {
		return output.Fail(nil, "%v", err)
	}
	defer lock.Release()
	defer a.keepAwake()()

	if inGitWorkTree(a.paths.Tier2OnlyDir()) {
		return output.Fail([]string{"unset PILL_HOME or point it outside every repository"},
			"refusing to write Tier 2 only results inside a git work tree: %s", a.paths.Tier2OnlyDir())
	}
	snap, err := a.reg.Load()
	if err != nil {
		return output.Fail(nil, "%v", err)
	}
	m, ok := snap.Models.Find(arg)
	if !ok {
		return output.Fail([]string{"register it first: pill bench run " + arg}, "%s is not registered", arg)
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
	runner.Tier2Only = true

	stamp := time.Now().UTC().Format("20060102T150405Z")
	plan := bench.Plan{Model: *m, Runs: runs, Thresholds: th, Dir: filepath.Join(a.paths.Tier2OnlyDir(), stamp+"-"+m.Name)}
	a.printer.Progress("tier 2 only benchmark of %s (%d run(s), tier 1 skipped); results in %s", m.Name, runs, plan.Dir)
	res, err := runner.Run(ctx, plan)
	if err != nil {
		return benchRunError(ctx, err)
	}
	t2 := 0
	for _, rr := range res.Runs {
		if rr.Tier2Ran && rr.Tier2Total > 0 && rr.Tier2Score == rr.Tier2Total {
			t2++
		}
	}
	a.printer.Emit(output.Obj{}.Set("model", m.Name).Set("result", "tier 2 only (informational, tier 1 skipped)").
		Set("runs", len(res.Runs)).Set("t2_full_marks", fmt.Sprintf("%d/%d", t2, len(res.Runs))).Set("dir", plan.Dir).
		Set("help", []string{"tier 1 was skipped, so this is not a pass of the ladder and nothing reached results.json"}))
	return nil
}
