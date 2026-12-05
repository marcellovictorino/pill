package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/registry"
	"github.com/marcellovictorino/pill/internal/router"
)

// routerStatus is what ensureRouter did.
type routerStatus struct {
	Started   bool // a new process was launched
	Restarted bool // an older router was replaced because models.ini changed
	Stale     bool // router runs with an older models.ini but could not be restarted
}

// syncAndEnsureRouter regenerates models.ini and Pi's provider, then makes
// sure a router answering the current models.ini is running.
func (a *App) syncAndEnsureRouter(ctx context.Context) (routerStatus, error) {
	var st routerStatus
	_, applied, err := a.reg.Refresh(ctx)
	if err != nil {
		return st, wrapState(err)
	}
	return a.ensureRouter(ctx, applied)
}

func (a *App) ensureRouter(ctx context.Context, applied registry.Applied) (routerStatus, error) {
	var st routerStatus
	rt := a.rt
	// Best effort: a log that cannot be trimmed must not stop the router.
	_, _ = rt.TrimLog()
	if rt.Healthy(ctx) {
		if err := a.requireRouterBinary(); err != nil {
			return st, err
		}
		if !a.routerStale(ctx, applied) && !a.serviceOutdated(ctx) {
			return st, nil
		}
		loaded, _ := rt.Loaded(ctx)
		if len(loaded) > 0 {
			st.Stale = true // never kill a model somebody may be using
			return st, nil
		}
		if err := a.stopRouterProcess(ctx); err != nil {
			st.Stale = true
			return st, nil
		}
		st.Restarted = true
	}
	started, err := a.startRouterProcess(ctx, applied.IniHash)
	if err != nil {
		return st, output.Fail([]string{"check the log: " + a.paths.ServerLog(), "run `pill doctor`"}, "%v", err)
	}
	st.Started = started
	return st, nil
}

// restartRouterHelp is the fix for a router running from a removed
// llama-server: it works the same for a detached router and the service.
const restartRouterHelp = "restart the router: pill stop --all, then pill serve"

// removedBinaryMsg explains a router whose llama-server file is gone.
func removedBinaryMsg(path string) string {
	return fmt.Sprintf("the router is running from %s, which no longer exists (llama.cpp was upgraded or removed), so every model load fails", path)
}

// requireRouterBinary refuses to use a router whose llama-server file was
// removed: it can no longer start any model, and each load would only time
// out. It does not restart the router itself, since a model may be in use.
func (a *App) requireRouterBinary() error {
	if path, gone := a.rt.RemovedBinary(); gone {
		return output.Fail([]string{restartRouterHelp}, "%s", removedBinaryMsg(path))
	}
	return nil
}

// routerStale reports whether the running router was started before the
// current models.ini. A router pill started (detached, or through launchd and
// recorded afterwards) knows the fingerprint of the file it read. For any
// other router the model list is compared in both directions: a model the
// router lacks, or one it still offers that is no longer defined.
func (a *App) routerStale(ctx context.Context, applied registry.Applied) bool {
	// A router started with --models-dir serves every GGUF in the folder, scanned or not.
	if a.rt.StartedWithModelsDir() {
		return true
	}
	if h := a.rt.ReadIniHash(); h != "" {
		return h != applied.IniHash
	}
	models, err := a.rt.Models(ctx)
	if err != nil {
		return false
	}
	have := map[string]bool{}
	for _, m := range models {
		have[m.ID] = true
	}
	want := map[string]bool{}
	for _, id := range applied.Served {
		want[id] = true
		if !have[id] {
			return true
		}
	}
	for id := range have {
		if !want[id] {
			return true
		}
	}
	return false
}

// wrapState turns a failure from registry.Update into a pill error: pill's own
// errors pass through, anything else (the lock timing out, a file error) gets
// a short explanation.
func wrapState(err error) error {
	var e *output.Error
	if errors.As(err, &e) {
		return err
	}
	return output.Fail(nil, "%v", err)
}

// requireOwnRouter refuses to go on when the configured port is answered by a
// llama-server that pill did not start: unloading its models or stopping it
// would disrupt somebody else's server.
func (a *App) requireOwnRouter(ctx context.Context) error {
	// Ask the operating system who holds the port, whatever /health says: a
	// server that is busy or recovering still belongs to somebody else.
	if p, ok := a.rt.Find(); ok && !p.Owned {
		return output.Fail([]string{"stop that server yourself, or give pill another port with PILL_PORT"},
			"port %d is served by a llama-server that pill did not start (pid %d); pill will not touch it", a.settings.Port, p.PID)
	}
	return nil
}

// serviceWant is the command the LaunchAgent should run with the current
// settings; it is what `pill service install` writes into the plist.
func (a *App) serviceWant() []string {
	bin, err := router.LlamaServer()
	if err != nil {
		return nil
	}
	return append([]string{bin}, a.rt.Args()...)
}

// installedPort is the port the installed LaunchAgent's router listens on
// (0 when none is installed or the plist has no --port).
func (a *App) installedPort() int {
	cmd := a.svc.InstalledCommand()
	for i := 0; i+1 < len(cmd); i++ {
		if cmd[i] == "--port" {
			n, _ := strconv.Atoi(cmd[i+1])
			return n
		}
	}
	return 0
}

// serviceBelongsToCurrentHome reports whether the installed LaunchAgent uses
// this pill home's generated models.ini. The label and plist path are shared
// by every home, so this check prevents PILL_HOME from taking over another
// home's service.
func (a *App) serviceBelongsToCurrentHome() bool {
	cmd := a.svc.InstalledCommand()
	for i := 0; i+1 < len(cmd); i++ {
		if cmd[i] == "--models-preset" {
			return cmd[i+1] == a.paths.ModelsIni()
		}
	}
	return false
}

// serviceServesPort reports whether the loaded LaunchAgent belongs to this
// pill home and serves the configured port. A service for another home is
// somebody else's business: stopping or replacing it would disrupt that
// router, even if its port happens to match.
func (a *App) serviceServesPort(ctx context.Context) bool {
	return a.serviceBelongsToCurrentHome() && a.svc.Loaded(ctx) && a.installedPort() == a.settings.Port
}

// serviceOutdated reports whether the router on this port is the service and
// its saved command no longer matches the settings (idle time, models
// directory), so it needs the plist rewritten even if models.ini is current.
func (a *App) serviceOutdated(ctx context.Context) bool {
	return a.serviceServesPort(ctx) && a.serviceCommandStale()
}

// requireCurrentHomeService refuses an explicit service command when the
// shared LaunchAgent belongs to another pill home. Ordinary commands ignore
// it and use a detached router instead.
func (a *App) requireCurrentHomeService() error {
	if a.svc.Installed() && !a.serviceBelongsToCurrentHome() {
		return output.Fail([]string{"use the pill home that installed it, or leave it running while this home uses a detached router"},
			"the installed LaunchAgent belongs to another pill home; pill will not replace or remove it")
	}
	return nil
}

// serviceCommandStale reports whether the installed plist's arguments differ
// from what the current settings would write. Its llama-server path may
// differ: an existing, executable plist binary counts as current (see serviceBinary).
func (a *App) serviceCommandStale() bool {
	have, want := a.svc.InstalledCommand(), a.serviceWant()
	if len(have) == 0 || len(want) == 0 {
		return !slices.Equal(have, want)
	}
	return !slices.Equal(have[1:], want[1:]) || have[0] != a.serviceBinary(have[0], want[0])
}

// routerBinary is the llama-server this home's router runs: the one its
// installed LaunchAgent keeps (see serviceBinary), otherwise the one
// router.LlamaServer picks. Everything that reports or records the build
// (bench, doctor) asks here so it names the build that actually served.
func (a *App) routerBinary() (string, error) {
	bin, err := router.LlamaServer()
	if a.svc.Installed() && a.serviceBelongsToCurrentHome() {
		if cmd := a.svc.InstalledCommand(); len(cmd) > 0 {
			if kept := a.serviceBinary(cmd[0], ""); kept != "" {
				return kept, nil
			}
		}
	}
	return bin, err
}

// serviceBinary is the llama-server a rewritten or compared LaunchAgent should
// use. A maintainer may have pointed the plist at a newer build than the one
// on PATH (pill service install with PILL_LLAMA_SERVER); pill keeps it while
// that file exists and is executable instead of reverting it to PATH, and
// falls back to the wanted binary when it is gone or cannot run. An explicit
// PILL_LLAMA_SERVER always wins.
func (a *App) serviceBinary(installed, want string) string {
	if os.Getenv("PILL_LLAMA_SERVER") == "" && installed != "" {
		if st, err := os.Stat(installed); err == nil && st.Mode().IsRegular() && st.Mode()&0o111 != 0 {
			return installed
		}
	}
	return want
}

// startRouterProcess brings the router up: through launchd when the service
// is installed, otherwise as a detached process.
func (a *App) startRouterProcess(ctx context.Context, iniHash string) (bool, error) {
	if !a.serviceBelongsToCurrentHome() {
		return a.rt.Start(ctx, iniHash)
	}
	bin, err := a.routerBinary()
	if err != nil {
		return false, err
	}
	// Whatever is on the port and does not answer /health blocks both a start
	// and a replacement: launchd could not bind the port.
	if a.rt.PortBusy() && !a.rt.Healthy(ctx) {
		return false, fmt.Errorf("port %d is in use by another process that does not answer /health", a.settings.Port)
	}
	before, hadBefore := a.rt.Find()
	// The saved definition fixes the port and paths. If settings changed since
	// `pill service install` (config.toml, PILL_PORT), launchd would keep
	// starting a router on the old port while pill waits on the new one:
	// rewrite and reload the job first.
	if a.serviceCommandStale() {
		if err := a.requireIdleServiceRouter(ctx); err != nil {
			return false, err
		}
		if _, err := a.svc.Install(ctx, bin, a.rt.Args(), launchPath(bin)); err != nil {
			return false, err
		}
	} else if err := a.svc.Start(ctx, false); err != nil {
		return false, err
	}
	if err := a.rt.WaitHealthy(ctx); err != nil {
		return false, err
	}
	// Record the fingerprint only for a process that really started from this
	// models.ini: launchd may have kept an older one running.
	if after, ok := a.rt.Find(); ok && (!hadBefore || after.PID != before.PID) {
		a.rt.RecordStart(iniHash)
	}
	return true, nil
}

// requireIdleServiceRouter refuses to replace the installed LaunchAgent while
// its router (on the port saved in the plist, which may differ from the
// current one) may be in use: a model is loaded, or the router is there but
// does not answer, so that it cannot be shown to be idle.
func (a *App) requireIdleServiceRouter(ctx context.Context) error {
	port := a.installedPort()
	if port == 0 || !a.svc.Loaded(ctx) {
		return nil
	}
	old := router.New(a.paths, config.Settings{Port: port, IdleSeconds: a.settings.IdleSeconds, ModelsDir: a.settings.ModelsDir})
	if !old.Healthy(ctx) {
		if old.PortBusy() {
			return output.Fail([]string{fmt.Sprintf("stop it first: PILL_PORT=%d pill stop --all", port)},
				"the installed service's router on port %d does not answer /health, so pill cannot tell whether it is in use; not replacing it", port)
		}
		return nil // nothing is running there
	}
	loaded, err := old.Loaded(ctx)
	if err != nil {
		return output.Fail([]string{fmt.Sprintf("stop it first: PILL_PORT=%d pill stop --all", port)},
			"cannot tell whether the installed service's router on port %d is in use: %v", port, err)
	}
	if len(loaded) > 0 {
		return output.Fail([]string{fmt.Sprintf("free it first: PILL_PORT=%d pill stop", port)},
			"the installed service's router on port %d has %s loaded; not replacing it while it may be in use", port, joinIDs(loaded))
	}
	return nil
}

func (a *App) stopRouterProcess(ctx context.Context) error {
	_, err := a.stopRouter(ctx)
	return err
}

// routerMode says how the router is supervised: "service" (launchd) or
// "detached" (started by `pill serve`).
func (a *App) routerMode(ctx context.Context) string {
	if a.serviceServesPort(ctx) {
		return "service"
	}
	return "detached"
}

func joinIDs(ids []string) string {
	if len(ids) == 0 {
		return "none"
	}
	return strings.Join(ids, ", ")
}

// humanBytes formats a size in decimal units (1 GB = 10^9 bytes), matching
// Hugging Face and the catalog so the same file never shows two sizes.
func humanBytes(n int64) string {
	const kb, mb, gb = 1e3, 1e6, 1e9
	switch f := float64(n); {
	case f >= gb:
		return fmt.Sprintf("%.1f GB", f/gb)
	case f >= mb:
		return fmt.Sprintf("%.0f MB", f/mb)
	case f >= kb:
		return fmt.Sprintf("%.0f KB", f/kb)
	}
	return fmt.Sprintf("%d B", n)
}
