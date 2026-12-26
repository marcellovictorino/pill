package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/marcellovictorino/pill/internal/catalog"
	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/sysinfo"
	"github.com/marcellovictorino/pill/internal/testutil"
)

// -update rewrites golden files: go test ./cmd -update
var update = flag.Bool("update", false, "rewrite golden files")

func TestMain(m *testing.M) {
	testutil.MaybeRunFake() // acts as fake llama-server / pi / launchctl when invoked under those names
	if os.Getenv("PILL_TEST_AS_PILL") != "" {
		os.Exit(executeAsProcess()) // lets a test run pill as a real process, to send it signals
	}
	os.Exit(m.Run())
}

// executeAsProcess is Execute with the stand-in system readings that newEnv gives
// in-process runs. sysinfo.New() reads the real Mac and reports "unsupported" on
// Linux, which made a benchmark run as its own process stop before Tier 2.
func executeAsProcess() int {
	deps := Deps{
		Out: os.Stdout, Err: os.Stderr, In: os.Stdin,
		StdoutTTY: output.IsTerminal(os.Stdout),
		StdinTTY:  output.IsTerminal(os.Stdin),
		Sys:       newFakeSys(),
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	return Run(ctx, deps, os.Args[1:])
}

func newFakeSys() *sysinfo.Fake {
	return &sysinfo.Fake{RAM: 24 << 30, Chip: "Apple M4", RSS: 12 << 30, OS: "27.0", Samples: []sysinfo.Sample{{FreePct: 40, Pressure: 1, GPUUtilPct: -1, GPUMemBytes: 15 << 30}}}
}

// env is an isolated pill installation: every path pill uses lives under one
// temp dir, so tests can never touch the real ~/.pill, ~/.config or ~/.pi.
type env struct {
	t     *testing.T
	dir   string
	port  int
	fakes testutil.Fakes
	sys   *sysinfo.Fake
	// catalog is nil for the built-in catalog; useFixtureCatalog sets it.
	catalog *catalog.Catalog
}

// useFixtureCatalog makes this env's pill read cmd/testdata/<name> instead of
// the built-in catalog, so an expectation about counts or order is fixed by the
// fixture, not by the next model someone adds.
func (e *env) useFixtureCatalog(name string) {
	e.t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		e.t.Fatal(err)
	}
	c, err := catalog.Parse(string(data))
	if err != nil {
		e.t.Fatal(err)
	}
	e.catalog = c
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r // macOS temp dirs sit behind a /var -> /private/var symlink
	}
	e := &env{t: t, dir: dir, port: testutil.FreePort(t), fakes: testutil.InstallFakes(t),
		sys: newFakeSys()}
	t.Setenv("HOME", filepath.Join(dir, "home"))
	t.Setenv("PILL_HOME", filepath.Join(dir, "pill"))
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(dir, "piagent"))
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("PILL_PORT", strconv.Itoa(e.port))
	t.Setenv("PILL_LAUNCH_AGENTS_DIR", filepath.Join(dir, "LaunchAgents"))
	t.Setenv("NO_COLOR", "1")
	t.Cleanup(func() { e.run("stop", "--all") })
	return e
}

func (e *env) modelsDir() string { return filepath.Join(e.dir, "pill", "models") }
func (e *env) piModels() string  { return filepath.Join(e.dir, "piagent", "models.json") }

// gguf creates a fake model file (a few bytes are enough: the fake router never reads it)
// that gguf-radar has already cleared, as pill pull would have left it.
func (e *env) gguf(name string) {
	e.t.Helper()
	e.unscannedGguf(name)
	e.setScan(name, "CLEAN")
}

// unscannedGguf creates a model file with no gguf-radar verdict, like one copied in by hand.
func (e *env) unscannedGguf(name string) {
	e.t.Helper()
	if err := os.MkdirAll(e.modelsDir(), 0o755); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.modelsDir(), name), []byte("GGUF-fake-"+name), 0o644); err != nil {
		e.t.Fatal(err)
	}
}

// setScan records a gguf-radar verdict for a file already in the models directory.
func (e *env) setScan(name, verdict string) { e.setScanWith(name, verdict, "0.1.7") }

// setScanWith is setScan for a verdict given by a particular gguf-radar version.
func (e *env) setScanWith(name, verdict, radar string) {
	e.t.Helper()
	p, err := config.Resolve()
	if err != nil {
		e.t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(e.modelsDir(), name))
	if err != nil {
		e.t.Fatal(err)
	}
	res, err := config.LoadResults(p)
	if err != nil {
		e.t.Fatal(err)
	}
	res.Scans[name] = &config.ScanRecord{Verdict: verdict, Radar: radar, SHA256: "feedface"}
	res.Scans[name].Stamp(st)
	if err := config.SaveResults(p, res); err != nil {
		e.t.Fatal(err)
	}
}

const gemmaFile = "gemma-4-26B-A4B-it-UD-IQ4_XS.gguf"

// result is the outcome of one pill invocation.
type result struct {
	out, err string
	code     int
}

func (e *env) invoke(tty bool, args ...string) result {
	e.t.Helper()
	var out, errOut bytes.Buffer
	deps := Deps{Out: &out, Err: &errOut, StdoutTTY: tty, Sys: e.sys, Catalog: e.catalog}
	code := Run(context.Background(), deps, args)
	return result{out: e.norm(out.String()), err: e.norm(errOut.String()), code: code}
}

// invokeAtTerminal runs pill as a person at a terminal who types input at the
// one question pill can ask (demoting a model).
func (e *env) invokeAtTerminal(input string, args ...string) result {
	e.t.Helper()
	var out, errOut bytes.Buffer
	deps := Deps{Out: &out, Err: &errOut, In: strings.NewReader(input), StdoutTTY: true, StdinTTY: true, Sys: e.sys, Catalog: e.catalog}
	code := Run(context.Background(), deps, args)
	return result{out: e.norm(out.String()), err: e.norm(errOut.String()), code: code}
}

// run invokes pill as an agent would: stdout is not a terminal, so output is TOON.
func (e *env) run(args ...string) result { return e.invoke(false, args...) }

// norm replaces machine-specific values so golden files are portable.
func (e *env) norm(s string) string {
	s = strings.ReplaceAll(s, e.fakes.Dir, "$FAKES") // fakes live in their own temp dir
	s = strings.ReplaceAll(s, e.dir, "$TMP")
	return strings.ReplaceAll(s, strconv.Itoa(e.port), "$PORT")
}

func (r result) ok(t *testing.T) result {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("exit code %d\nstdout:\n%s\nstderr:\n%s", r.code, r.out, r.err)
	}
	return r
}

func (r result) fails(t *testing.T, code int, contains string) result {
	t.Helper()
	if r.code != code || !strings.Contains(r.out+r.err, contains) {
		t.Fatalf("want exit %d containing %q, got exit %d\nstdout:\n%s\nstderr:\n%s", code, contains, r.code, r.out, r.err)
	}
	return r
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run `go test ./cmd -update` to create it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs from golden (run `go test ./cmd -update` to accept)\n--- got ---\n%s--- want ---\n%s", name, got, want)
	}
}

// get fetches a path from the fake router.
func (e *env) get(path string) string {
	e.t.Helper()
	resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(e.port) + path)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return buf.String()
}

// chat sends a chat completion to the fake router, which marks the model loaded.
func (e *env) chat(model string) {
	e.t.Helper()
	body, _ := json.Marshal(map[string]any{"model": model})
	resp, err := http.Post("http://127.0.0.1:"+strconv.Itoa(e.port)+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		e.t.Fatal(err)
	}
	_ = resp.Body.Close()
}

// register sets up the usual starting point: the Gemma GGUF present, registered and default.
func (e *env) register() {
	e.t.Helper()
	e.gguf(gemmaFile)
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(e.t)
	e.run("default", "gemma4-26b-iq4xs-64k").ok(e.t)
}
