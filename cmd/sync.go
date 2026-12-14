package cmd

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/marcellovictorino/pill/internal/bench"
	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/output"
)

func newSyncCmd(a *App) *cobra.Command {
	var doBench bool
	th := bench.FlagThresholds()
	c := &cobra.Command{
		Use:   "sync",
		Short: "Download the models declared in models.toml that are missing here",
		Long: `Bring a new machine up to date with ~/.config/pill/models.toml (the file you
keep in dotfiles). Every declared model whose GGUF is missing is downloaded and
registered as unverified, so it is usable at once but still labelled as not
proven on this Mac.

With --bench, every declared model that is still a candidate or unverified is then
benchmarked (see 'pill bench run'); this takes about 25 minutes each, or about 40 for a model with thinking on.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.load(); err != nil {
				return err
			}
			return runSync(cmd.Context(), a, doBench, th)
		},
	}
	c.Flags().BoolVar(&doBench, "bench", false, "benchmark the models that are still candidate or unverified afterwards")
	return c
}

func runSync(ctx context.Context, a *App, doBench bool, th config.Thresholds) error {
	snap, err := a.reg.Load()
	if err != nil {
		return output.Fail(nil, "%v", err)
	}
	if len(snap.Models.Models) == 0 {
		a.printer.Emit(output.Obj{}.Set("declared", 0).Set("pulled", []string{}).
			Set("help", []string{"nothing is declared in " + a.paths.ModelsToml() + "; add one: pill add <name> --unverified"}))
		return nil
	}

	// Step 1: download what is missing. Each download records its source in
	// the manifest on its own, under the state lock.
	var rows []output.Obj
	var failed []string
	var blocked []string
	var firstBlock error                  // the first model gguf-radar blocked: its message is printed after the table
	pulled := map[string]string{}         // model name -> downloaded file
	declared := map[string]config.Model{} // model name -> the declaration that was downloaded
	for _, m := range append([]config.Model(nil), snap.Models.Models...) {
		if a.reg.FileSize(m) > 0 {
			// Present already: a file pill has not cleared is scanned before it is registered.
			if _, err := a.radar(); err != nil {
				return err // without gguf-radar nothing can be scanned
			}
			if _, err := a.ensureCleared(ctx, m); err != nil {
				if firstBlock == nil {
					firstBlock = err
				}
				rows = append(rows, output.Obj{}.Set("model", m.Name).Set("status", "blocked by gguf-radar").Set("size", "n/a"))
				blocked = append(blocked, m.Name)
			}
			continue
		}
		if m.Repo == "" {
			rows = append(rows, output.Obj{}.Set("model", m.Name).Set("status", "skipped: no download source").Set("size", "n/a"))
			failed = append(failed, m.Name)
			continue
		}
		file, status, _, err := a.pullModel(ctx, snap, m, "")
		if err != nil {
			return err
		}
		pulled[m.Name] = file.Name()
		declared[m.Name] = m
		rows = append(rows, output.Obj{}.Set("model", m.Name).Set("status", status).Set("size", humanBytes(file.Size)))
	}

	// Step 2: register every declared model whose file is now present, not
	// only the ones just downloaded. Two declarations can share one GGUF (the
	// same weights at two context sizes), and a GGUF can have been copied in
	// by hand; neither has a results.json entry yet. Existing entries keep
	// their benchmark decisions.
	snap, applied, err := a.reg.UpdateApply(ctx, func(s *snapshot) error {
		for i := range s.Models.Models {
			m := &s.Models.Models[i]
			if file, ok := pulled[m.Name]; ok && sameModel(*m, declared[m.Name]) {
				m.File = file // the local name, even if the declaration had a nested path
			} else if ok {
				delete(pulled, m.Name) // changed while it downloaded: leave the newer entry as it is
			}
			if a.reg.FileSize(*m) == 0 {
				continue
			}
			// A new entry is usable at once, labelled unverified; a fresh
			// download is a fresh start for a failed one.
			if _, justPulled := pulled[m.Name]; justPulled || s.Results.Get(m.Name) == nil {
				registerEntry(a, s, *m)
			}
		}
		return nil
	})
	if err != nil {
		return wrapState(err)
	}
	if a.rt.Healthy(ctx) { // refresh a running router; never start one for sync
		if _, err := a.ensureRouter(ctx, applied); err != nil {
			return err
		}
	}

	doc := output.Obj{}.Set("declared", len(snap.Models.Models)).Set("pulled", rows)
	var help []string
	if len(blocked) > 0 {
		help = append(help, "blocked until gguf-radar clears them: "+joinIDs(blocked)+" (see pill scan)")
	}
	if len(failed) > 0 {
		help = append(help, "copy the GGUF into "+a.settings.ModelsDir+" for: "+joinIDs(failed))
	}

	var benched []output.Obj
	allPassed := true
	if doBench {
		for _, m := range snap.Models.Models {
			if state := a.reg.State(snap, m); contains(blocked, m.Name) || a.reg.FileSize(m) == 0 || (state != config.StateCandidate && state != config.StateUnverified) {
				continue
			}
			out, err := a.benchModel(ctx, m.Name, 0, 1, false, th)
			if err != nil {
				return err
			}
			if !out.Res.Passed {
				allPassed = false
			}
			benched = append(benched, output.Obj{}.Set("model", m.Name).Set("result", map[bool]string{true: "passed", false: "failed"}[out.Res.Passed]).
				Set("state", out.State).Set("dir", out.Dir))
		}
		doc = doc.Set("benchmarked", benched)
	}
	switch {
	case len(pulled) == 0 && len(failed) == 0 && !doBench:
		help = append(help, "everything declared is already here; prove unverified models with: pill sync --bench")
	case !doBench:
		help = append(help, "prove them on this Mac: pill bench run <name> (or pill sync --bench)")
	}
	a.printer.Emit(doc.Set("help", help))
	if !allPassed {
		return output.ExitWith(output.ExitFailure)
	}
	if firstBlock != nil {
		return firstBlock // after the table: the findings and the report to paste
	}
	if len(failed) > 0 {
		return output.ExitWith(output.ExitFailure)
	}
	return nil
}
