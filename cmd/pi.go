package cmd

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/marcellovictorino/pill/internal/bench"
	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/pi"
)

func newPiCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "pi [pi args...]",
		Short: "Open Pi on the default local model (same as running pill)",
		Long: `Open the Pi coding agent on the default local model.

Everything after "pill pi" is passed to Pi unchanged. pill adds
"--model pill/<default>" and a --thinking that follows the model's
registration: a level for a model registered as thinking (reasoning = true in
models.toml), "off" for any other. Your own --model or --thinking wins.`,
		// Pass every argument through, including flags cobra would otherwise reject.
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return launchPi(cmd.Context(), a, args)
		},
	}
}

// launchPi makes sure the router is up, then replaces this process with Pi.
func launchPi(ctx context.Context, a *App, userArgs []string) error {
	if err := a.load(); err != nil {
		return err
	}
	name := a.settings.Default
	if name == "" {
		return output.Fail([]string{
			"register a model: pill add gemma4-26b-iq4xs-64k --unverified",
			"then choose it: pill default gemma4-26b-iq4xs-64k",
		}, "no default model set")
	}
	snap, err := a.reg.Load()
	if err != nil {
		return output.Fail(nil, "%v", err)
	}
	m, ok := snap.Models.Find(name)
	if !ok {
		return output.Fail([]string{"pill add " + name + " --unverified", "or pick another: pill default <name>"}, "default model %s is not in models.toml", name)
	}
	if a.reg.FileSize(*m) == 0 {
		return output.Fail([]string{"download it: pill pull " + name, "or copy the GGUF into " + a.settings.ModelsDir}, "the file for %s (%s) is missing", name, a.reg.MissingFile(*m))
	}
	// pill run never starts a model whose files gguf-radar has not cleared: unscanned
	// files are scanned now, flagged ones stay blocked.
	if snap, err = a.ensureCleared(ctx, *m); err != nil {
		return err
	}
	switch state := a.reg.State(snap, *m); {
	case state == config.StateFailed:
		return output.Fail([]string{"pill default <other-model>", "pill add " + name + " --unverified to override"}, "default model %s failed its benchmark", name)
	case !config.OfferedToPi(state):
		return output.Fail([]string{"pill default <other-model>", "pill add " + name + " --unverified"}, "default model %s is not registered with Pi", name)
	}
	bin, err := pi.Binary()
	if err != nil {
		return output.Fail([]string{"install it: brew install pi-coding-agent"}, "%v", err)
	}

	if bench.Held(a.paths.BenchLock()) {
		return output.Fail([]string{"wait for the benchmark to finish"}, "another pill benchmark is running; starting Pi now would load a second model")
	}
	if a.rt.Healthy(ctx) {
		if loaded, _ := a.rt.Loaded(ctx); len(loaded) > 0 && !slices.Contains(loaded, name) {
			return output.Fail([]string{"free it first: pill stop"}, "the router is serving %s; starting Pi on %s would load a second model", strings.Join(loaded, ", "), name)
		}
	}
	_, applied, err := a.reg.Refresh(ctx)
	if err != nil {
		return wrapState(err)
	}
	startCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	a.printer.Progress("starting the router on port %d if needed...", a.settings.Port)
	st, err := a.ensureRouter(startCtx, applied)
	if err != nil {
		return err
	}
	if st.Stale {
		a.printer.Progress("note: the router predates your latest model changes; run `pill stop --all` to apply them")
	}
	return output.Fail(nil, "cannot start pi: %v", pi.Exec(bin, pi.Args(name, thinksByDefault(snap, *m, userArgs), userArgs)))
}

// thinksByDefault reports whether the model Pi is about to run is registered
// as thinking: the caller's own --model when it names one of pill's models,
// otherwise the default model. A model pill does not know keeps thinking off.
func thinksByDefault(snap *snapshot, def config.Model, userArgs []string) bool {
	own := pi.UserModel(userArgs)
	if own == "" {
		return def.Reasoning
	}
	// Pi accepts "provider/id" with an optional ":<thinking>" suffix.
	id, _, _ := strings.Cut(strings.TrimPrefix(own, pi.ProviderKey+"/"), ":")
	m, ok := snap.Models.Find(id)
	return ok && m.Reasoning
}
