package bench

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/router"
	"github.com/marcellovictorino/pill/internal/sysinfo"
	"github.com/marcellovictorino/pill/internal/testutil"
)

func TestMain(m *testing.M) {
	testutil.MaybeRunFake()
	os.Exit(m.Run())
}

func TestAgentPromptIsDeterministicAndSized(t *testing.T) {
	p1, want1 := agentPrompt(300)
	p2, want2 := agentPrompt(300)
	if p1 != p2 || want1 != want2 {
		t.Fatal("the prompt must be deterministic")
	}
	// Roughly 3.5 characters per token: the prompt should be tens of thousands of characters.
	if len(p1) < 20000 || len(p1) > 60000 {
		t.Errorf("prompt is %d characters", len(p1))
	}
	if !strings.Contains(p1, "Question: what does Compute0180(2) return?") || want1 <= 0 {
		t.Errorf("question/answer wrong (want %d)", want1)
	}
}

func TestReadTranscript(t *testing.T) {
	dir := t.TempDir()
	events := filepath.Join(dir, "events.jsonl")
	body := `{"type":"session"}
{"type":"tool_execution_start","toolName":"bash"}
{"type":"message_end","message":{"role":"assistant","content":[{"type":"toolCall","name":"bash"}]}}
{"type":"tool_execution_start","toolName":"read"}
{"type":"message_end","message":{"role":"user","content":"ignore me"}}
{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":" PILL-1234 "}]}}
`
	_ = os.WriteFile(events, []byte(body), 0o644)
	if got := readTranscript(events); got.Answer != "PILL-1234" || got.ToolCalls != 2 {
		t.Errorf("answer=%q tools=%d", got.Answer, got.ToolCalls)
	}

	plain := filepath.Join(dir, "plain.txt")
	_ = os.WriteFile(plain, []byte("just text\n"), 0o644)
	if got := readTranscript(plain); got.Answer != "just text" || got.ToolCalls != 0 {
		t.Errorf("plain: answer=%q tools=%d", got.Answer, got.ToolCalls)
	}
	if got := readTranscript(filepath.Join(dir, "missing")); got.Answer != "" || got.ToolCalls != 0 {
		t.Errorf("missing file: %q %d", got.Answer, got.ToolCalls)
	}
}

func TestReadTranscriptCountsRepeatedCalls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.jsonl")
	call := `{"type":"tool_execution_start","toolName":"bash","args":{"command":"node cli.mjs 1 2"}}` + "\n"
	other := `{"type":"tool_execution_start","toolName":"bash","args":{"command":"ls"}}` + "\n"
	_ = os.WriteFile(path, []byte(call+call+other+call+call+call+other), 0o644)
	if got := readTranscript(path); got.ToolCalls != 7 || got.Repeats != 3 {
		t.Errorf("tools=%d repeats=%d, want 7 and 3", got.ToolCalls, got.Repeats)
	}
}

func TestVerdictNamesAStuckAgent(t *testing.T) {
	rr := config.RunResult{Tier1Pass: true, Tier2Ran: true, Tier2TimedOut: true, Tier2Repeats: 290, Tier2Score: 22, Tier2Total: 22}
	ok, reason := verdict(rr, DefaultThresholds(), Stats{Samples: 3, MinFreePct: 40})
	if ok || !strings.Contains(reason, "repeated the same tool call 290 times") {
		t.Errorf("ok=%v reason=%q", ok, reason)
	}
}

// The overall verdict decides the top group: a 22/22 run that failed on memory
// must not outrank a run that passed.
func TestSummarizeRanksOverallVerdictFirst(t *testing.T) {
	day := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	results := []config.Result{
		result("dipped-then-failed", day, "11429", false, run(true, 22, 300, 9)),
		result("passed-with-less-headroom", day, "11429", true, run(true, 22, 300, 6)),
	}
	rows := Summarize(results, false, "11429", nil)
	if rows[0].Model != "passed-with-less-headroom" || rows[1].Model != "dipped-then-failed" {
		t.Errorf("order = %s, %s", rows[0].Model, rows[1].Model)
	}
}

func TestSamplerStats(t *testing.T) {
	sys := &sysinfo.Fake{Samples: []sysinfo.Sample{
		{FreePct: 50, SwapUsedBytes: 1e9, Pressure: 1, GPUUtilPct: 0},
		{FreePct: 22, SwapUsedBytes: 1.5e9, Pressure: 2, GPUUtilPct: 80},
		{FreePct: 35, SwapUsedBytes: 2e9, Pressure: 1, GPUUtilPct: 60},
	}}
	s := StartSampler(context.Background(), sys, time.Hour) // the timer never fires: only the explicit samples count
	st := s.Stop()
	s.Stop() // idempotent
	if st.Samples != 2 {
		t.Fatalf("samples = %d", st.Samples)
	}
	if st.MinFreePct != 22 || st.MaxPressure != 2 || st.SwapGrowthMB != 500 {
		t.Errorf("stats = %+v", st)
	}
	if st.GPUBusyMin != time.Hour.Minutes() { // one busy sample at a one-hour interval
		t.Errorf("gpu busy = %v", st.GPUBusyMin)
	}
}

func TestVerdict(t *testing.T) {
	th := DefaultThresholds()
	ok := Stats{Samples: 2, MinFreePct: 40}
	good := config.RunResult{Tier1Pass: true, Tier2Ran: true, Tier2Score: 22, Tier2Total: 22}
	if pass, why := verdict(good, th, ok); !pass || why != "" {
		t.Errorf("good run: %v %q", pass, why)
	}
	// Intent (maintainer): slow but accurate models must not be thrown away.
	// Tier 1 allows 300 s, and full marks at the Tier 2 cap pass.
	if th.Tier1MaxSeconds != 300 {
		t.Errorf("Tier 1 limit is %v s, want 300", th.Tier1MaxSeconds)
	}
	slow := config.RunResult{Tier1Pass: true, Tier2Ran: true, Tier2TimedOut: true, Tier2Score: 22, Tier2Total: 22}
	if pass, why := verdict(slow, th, ok); !pass || why != "" {
		t.Errorf("full marks at the cap: %v %q", pass, why)
	}
	cases := []struct {
		name  string
		rr    config.RunResult
		stats Stats
		want  string
	}{
		{"tier 1 failed", config.RunResult{Tier1Checks: []config.Check{{Name: "agent-sized request within time limit", Detail: "90s"}}}, ok, "tier 1: agent-sized request within time limit: 90s"},
		{"timeout with a partial score", config.RunResult{Tier1Pass: true, Tier2Ran: true, Tier2TimedOut: true, Tier2Score: 20, Tier2Total: 22}, ok, "hit the 15-minute cap"},
		{"timeout in a tool-call loop", config.RunResult{Tier1Pass: true, Tier2Ran: true, Tier2TimedOut: true, Tier2Repeats: 12, Tier2Score: 22, Tier2Total: 22}, ok, "repeated the same tool call"},
		{"partial score", config.RunResult{Tier1Pass: true, Tier2Ran: true, Tier2Score: 20, Tier2Total: 22}, ok, "score 20/22"},
		{"no total", config.RunResult{Tier1Pass: true, Tier2Ran: true}, ok, "score 0/0"},
		{"memory", good, Stats{Samples: 2, MinFreePct: 4}, "free memory dipped to 4%"},
	}
	for _, c := range cases {
		pass, why := verdict(c.rr, th, c.stats)
		if pass || !strings.Contains(why, c.want) {
			t.Errorf("%s: pass=%v reason=%q, want %q", c.name, pass, why, c.want)
		}
	}
}

func result(model string, when time.Time, build string, passed bool, runs ...config.RunResult) config.Result {
	return config.Result{Model: model, Time: when, Passed: passed, Runs: runs,
		Env: config.Environment{LlamaCpp: "0.6.0 (build " + build + ", commit abc)"}}
}

func run(t1 bool, score int, secs, free float64) config.RunResult {
	return config.RunResult{Tier1Pass: t1, Tier2Ran: t1, Tier2Score: score, Tier2Total: 22, Tier2Seconds: secs, MinFreePct: free, GenTokPerSec: 20, SwapGrowthMB: 10}
}

func TestSummarizeRanking(t *testing.T) {
	day := func(n int) time.Time { return time.Date(2026, 10, n, 12, 0, 0, 0, time.UTC) }
	results := []config.Result{
		result("failed-t1", day(1), "11429", false, run(false, 0, 0, 30)),
		result("t1-only", day(1), "11429", false, run(true, 15, 300, 50)),
		result("slow-pass", day(1), "11429", true, run(true, 22, 600, 40)),
		result("fast-pass", day(1), "11429", true, run(true, 22, 300, 40)),
		result("roomy-pass", day(1), "11429", true, run(true, 22, 900, 60)),
		result("old-then-new", day(1), "11000", false, run(false, 0, 0, 10)),
		result("old-then-new", day(2), "11429", true, run(true, 22, 400, 40)), // latest wins
	}
	rows := Summarize(results, false, "11429", nil)
	var got []string
	for _, r := range rows {
		got = append(got, r.Model)
	}
	want := "roomy-pass,fast-pass,old-then-new,slow-pass,t1-only,failed-t1"
	if strings.Join(got, ",") != want {
		t.Errorf("order = %s, want %s", strings.Join(got, ","), want)
	}
	if rows[0].Rank != 1 || rows[5].Rank != 6 || rows[0].Tier2Score != "22/22" || rows[5].Tier2Score != "-" || rows[5].Tier1 != "fail" {
		t.Errorf("rows = %+v", rows)
	}
	if all := Summarize(results, true, "11429", nil); len(all) != 7 {
		t.Errorf("--all should keep every result, got %d", len(all))
	}
	if only := Summarize(results, false, "11429", func(m string) bool { return m == "t1-only" }); len(only) != 1 {
		t.Errorf("keep filter ignored: %d", len(only))
	}
	if rows := Summarize(results, true, "11500", nil); !rows[0].OlderBuild {
		t.Error("a result from another llama.cpp build must be flagged")
	}
}

func TestLoadResultsReadsResultFiles(t *testing.T) {
	dir := t.TempDir()
	for i, name := range []string{"a", "b"} {
		d := filepath.Join(dir, "2026-"+name)
		_ = os.MkdirAll(d, 0o755)
		data, _ := json.Marshal(result(name, time.Date(2026, 10, 1+i, 0, 0, 0, 0, time.UTC), "1", true))
		_ = os.WriteFile(filepath.Join(d, "result.json"), data, 0o644)
	}
	_ = os.MkdirAll(filepath.Join(dir, "broken"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "broken", "result.json"), []byte("{nope"), 0o644)
	results, err := LoadResults(dir)
	if err != nil || len(results) != 2 || results[0].Model != "a" {
		t.Errorf("results = %+v, %v", results, err)
	}
}

// newRunner wires a Runner to the fake llama-server and fake pi.
func newRunner(t *testing.T) (*Runner, config.Model, string) {
	t.Helper()
	fakes := testutil.InstallFakes(t)
	root := t.TempDir()
	paths := config.Paths{ConfigDir: filepath.Join(root, "config"), Root: root}
	settings := config.Settings{Port: testutil.FreePort(t), IdleSeconds: 900, ModelsDir: filepath.Join(root, "models")}
	if err := os.WriteFile(paths.ModelsIni(), []byte("[*]\n\n[m1]\nmodel = /x.gguf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rt := router.New(paths, settings)
	if _, err := rt.Start(context.Background(), "h"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = rt.Stop(context.Background()) })

	sys := &sysinfo.Fake{RAM: 24 << 30, Samples: []sysinfo.Sample{{FreePct: 40, Pressure: 1, GPUUtilPct: 50}}}
	r := NewRunner(rt, sys, fakes.Pi, config.Environment{LlamaCpp: "9.9.9 (build 999)", Pill: "test"})
	r.SampleInterval = time.Hour
	r.PromptFunctions = 20
	return r, config.Model{Name: "m1", Ctx: 8192, MaxTokens: 2048}, filepath.Join(root, "bench")
}

func needNode(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed; Tier 2 verification needs it")
	}
}

func refSolution(t *testing.T) string { return solutionFrom(t, "testdata/ttt_ref") }

// solutionFrom is a shell command that copies a reference solution into the
// workspace, standing in for the model writing it.
func solutionFrom(t *testing.T, dir string) string {
	t.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	return "cp '" + abs + "'/*.mjs ."
}

func TestRunnerFullPass(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", refSolution(t))
	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 2, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Passed || len(res.Runs) != 2 {
		t.Fatalf("result = %+v", res)
	}
	rr := res.Runs[0]
	if !rr.Tier1Pass || !rr.Tier2Ran || rr.Tier2Score != 22 || rr.Tier2Total != 22 || rr.MinFreePct != 40 || rr.GenTokPerSec != 42.5 {
		t.Errorf("run = %+v", rr)
	}
	for _, f := range []string{"result.json", "run-1/tier1-pi.jsonl", "run-1/tier2-pi.jsonl", "run-2/tier2-workspace/engine.mjs", "run-1/tier2-verify.json", "run-1/pi-agent/models.json", "run-1/samples.json"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	// The throwaway agent dir holds only the pill provider.
	data, _ := os.ReadFile(filepath.Join(dir, "run-1/pi-agent/models.json"))
	if !strings.Contains(string(data), `"pill"`) || strings.Contains(string(data), "unverified") {
		t.Errorf("bench agent dir:\n%s", data)
	}
}

// A correct engine may return its state with the properties in any order; the
// verifier must judge structure, not JSON.stringify's key order.
func TestVerifierIgnoresObjectPropertyOrder(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", solutionFrom(t, "testdata/ttt_ref_reordered"))
	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	rr := res.Runs[0]
	if !res.Passed || rr.Tier2Score != 22 || rr.Tier2Total != 22 {
		t.Fatalf("a correct solution with reordered properties scored %d/%d: %+v", rr.Tier2Score, rr.Tier2Total, rr.Tier2Checks)
	}
}

func TestVerifierStillRejectsWrongStructure(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	// A state with an extra property is not the specified shape.
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", solutionFrom(t, "testdata/ttt_ref")+` && sed -i.bak 's/turn: "X", winner: null }; }/turn: "X", winner: null, extra: 1 }; }/' engine.mjs`)
	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if res.Passed || res.Runs[0].Tier2Score == res.Runs[0].Tier2Total {
		t.Errorf("an extra property must fail the shape check: %+v", res.Runs[0].Tier2Checks)
	}
}

func TestVerifierRejectsASparseLegalMoves(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	// The "legalMoves" check expects [1,2,3,5,6,7] (X plays 4, O plays 0, X
	// plays 8). Return it with a hole at index 1: Array.every would skip the
	// hole, so only an index-by-index comparison rejects it.
	script := solutionFrom(t, "testdata/ttt_ref") + ` && sed -i.bak 's/export function legalMoves/function legalMovesOrig/' engine.mjs && ` +
		`printf '%s\n' 'export function legalMoves(s) { const r = legalMovesOrig(s); if (r.length === 6) delete r[1]; return r; }' >> engine.mjs`
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", script)
	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range res.Runs[0].Tier2Checks {
		if c.Name == "legalMoves" {
			if c.Pass {
				t.Errorf("a hole in legalMoves must fail the legalMoves check: %+v", res.Runs[0].Tier2Checks)
			}
			return
		}
	}
	t.Errorf("no legalMoves check in %+v", res.Runs[0].Tier2Checks)
}

func TestRunnerFailsTier1WhenPiGivesWrongAnswer(t *testing.T) {
	r, model, dir := newRunner(t)
	t.Setenv("PILL_FAKE_PI_TIER1", "wrong")
	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	rr := res.Runs[0]
	if res.Passed || rr.Tier1Pass || rr.Tier2Ran || !strings.Contains(rr.Reason, "Pi tool-calling turn") {
		t.Errorf("run = %+v", rr)
	}
}

func TestRunnerFailsTier1WithoutToolCall(t *testing.T) {
	r, model, dir := newRunner(t)
	t.Setenv("PILL_FAKE_PI_TIER1", "notool")
	res, _ := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if res.Passed || res.Runs[0].Tier1Pass {
		t.Errorf("an answer without a tool call must not pass Tier 1: %+v", res.Runs[0])
	}
}

func TestRunnerFailsOnLowMemoryAndSlowRequest(t *testing.T) {
	r, model, dir := newRunner(t)
	r.Sys = &sysinfo.Fake{Samples: []sysinfo.Sample{{FreePct: 4, Pressure: 4, GPUUtilPct: -1}}}
	res, _ := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if res.Passed || !strings.Contains(res.Runs[0].Reason, "free memory") {
		t.Errorf("low memory: %+v", res.Runs[0])
	}

	r, model, dir = newRunner(t)
	th := DefaultThresholds()
	th.Tier1MaxSeconds = 0.0000001
	res, _ = r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: th, Dir: dir})
	if res.Passed || !strings.Contains(res.Runs[0].Reason, "within time limit") {
		t.Errorf("slow request: %+v", res.Runs[0])
	}
}

func TestRunnerTier2PartialScoreAndTimeout(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	// The fake model writes nothing: the verifier scores 0 of 22.
	res, _ := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	rr := res.Runs[0]
	if res.Passed || !rr.Tier1Pass || rr.Tier2Score != 0 || rr.Tier2Total != 22 || !strings.Contains(rr.Reason, "tier 2 score 0/22") {
		t.Errorf("empty workspace: %+v", rr)
	}

	// A model that never finishes is killed at the cap, and the cap fails the run.
	r, model, dir = newRunner(t)
	t.Setenv("PILL_FAKE_PI_TIER2_SLEEP", "30")
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", refSolution(t))
	th := DefaultThresholds()
	th.Tier2MaxMinutes = 0.03 // about two seconds
	start := time.Now()
	res, _ = r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: th, Dir: dir})
	rr = res.Runs[0]
	if res.Passed || !rr.Tier2TimedOut || !strings.Contains(rr.Reason, "cap") {
		t.Errorf("timeout: %+v", rr)
	}
	if time.Since(start) > 25*time.Second {
		t.Error("the Pi process was not killed at the cap")
	}
}

// Intent (maintainer, 19 Dec 2026): `pill bench run --tier2-only` measures a model whose Tier 1
// failed. Tier 1 is set aside, Tier 2 still builds the task, and the run can never pass.
func TestRunnerTier2OnlySkipsTier1AndNeverPasses(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	r.Tier2Only = true
	t.Setenv("PILL_FAKE_PI_TIER1", "wrong") // a Tier 1 that ran would fail here
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", refSolution(t))
	var chats atomic.Int32 // Tier 1's agent request is the only chat completion the runner sends itself
	r.HTTP = &http.Client{Transport: onChatRequest{next: http.DefaultTransport, fn: func() { chats.Add(1) }}}
	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	rr := res.Runs[0]
	if n := chats.Load(); n != 0 {
		t.Errorf("Tier 1's agent request was sent %d time(s) in a Tier 2 only run", n)
	}
	piLog, err := os.ReadFile(os.Getenv("PILL_FAKE_PI_LOG"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(piLog), "facts.txt") {
		t.Errorf("Tier 1's Pi tool turn (facts.txt) ran in a Tier 2 only run:\n%s", piLog)
	}
	if res.Passed || rr.Passed {
		t.Errorf("a Tier 2 only run must never pass: %+v", rr)
	}
	if rr.Reason != "" {
		t.Errorf("a Tier 2 only run is not judged, so it records no failure reason: %q", rr.Reason)
	}
	if len(rr.Tier1Checks) != 0 {
		t.Errorf("Tier 1 must be skipped, got checks %+v", rr.Tier1Checks)
	}
	if !rr.Tier2Ran || rr.Tier2Total == 0 || rr.Tier2Score != rr.Tier2Total {
		t.Errorf("Tier 2 must build the task and score it in full: %+v", rr)
	}
}

func TestRunnerStopsWhenCancelled(t *testing.T) {
	r, model, dir := newRunner(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Run(ctx, Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir}); err == nil {
		t.Error("a cancelled context must stop the benchmark")
	}
}

// gpt-oss cannot switch thinking off, so its reasoning used the whole 64-token
// Tier 1 reply and the answer never came. Marked models get their own budget.
func TestAlwaysThinksModelGetsItsMaxTokensForTheTier1Reply(t *testing.T) {
	t.Setenv("PILL_FAKE_REASONING_TOKENS", "200")
	r, model, _ := newRunner(t)
	timeout := time.Minute

	plain := r.agentRequest(context.Background(), model, timeout)
	if plain.Err == nil || !strings.Contains(plain.Err.Error(), "spent all 64 tokens on reasoning") {
		t.Errorf("unmarked model should fail naming reasoning at 64 tokens, got %v", plain.Err)
	}

	model.AlwaysThinks = true
	marked := r.agentRequest(context.Background(), model, timeout)
	if marked.Err != nil {
		t.Errorf("marked model should answer within max_tokens %d: %v", model.MaxTokens, marked.Err)
	}
}

func TestReplyBudget(t *testing.T) {
	cases := []struct {
		m    config.Model
		want int
	}{
		{config.Model{MaxTokens: 8192}, 64},
		{config.Model{MaxTokens: 8192, AlwaysThinks: true}, 8192},
		{config.Model{MaxTokens: 32, AlwaysThinks: true}, 64},
	}
	for _, c := range cases {
		if got := replyBudget(c.m); got != c.want {
			t.Errorf("replyBudget(%+v) = %d, want %d", c.m, got, c.want)
		}
	}
}

// Thinking models reason before they write, so they get a longer cap; the 15-minute cap stays for
// models with thinking off (captain, 4 Dec 2026). Their output budget is pi.MaxTokens.
func TestTier2CapFollowsThinkingMode(t *testing.T) {
	strict := config.Model{Name: "strict", Ctx: 65536, MaxTokens: 8192}
	thinking := config.Model{Name: "thinking", Ctx: 131072, Reasoning: true}

	caps := []struct {
		name  string
		model config.Model
		flag  float64
		want  float64
	}{
		{"thinking off uses the 15-minute cap", strict, 0, 15},
		{"thinking on uses the 30-minute cap", thinking, 0, 30},
		{"an explicit flag wins for thinking on", thinking, 20, 20},
	}
	for _, c := range caps {
		if got := Tier2Minutes(c.model, c.flag); got != c.want {
			t.Errorf("%s: Tier2Minutes = %v, want %v", c.name, got, c.want)
		}
	}
}

// Qwen4's template answers HTTP 500 to enable_thinking=false beside a
// reasoning_effort other than "off", so a registration that sets an effort in
// its preset can pass Tier 1's direct requests only if they switch the effort
// off too.
func TestThinkingOffKwargsSatisfiesATemplateThatRejectsAConflictingEffort(t *testing.T) {
	effort := func(level string) map[string]any {
		return map[string]any{"chat-template-kwargs": `{"enable_thinking":true,"reasoning_effort":"` + level + `"}`}
	}
	cases := []struct {
		name string
		m    config.Model
		want map[string]any
	}{
		{"no preset", config.Model{}, map[string]any{"enable_thinking": false}},
		{"switch only", config.Model{Preset: map[string]any{"chat-template-kwargs": `{"enable_thinking":true}`}}, map[string]any{"enable_thinking": false}},
		{"effort in preset", config.Model{Preset: effort("xhigh")}, map[string]any{"enable_thinking": false, "reasoning_effort": "off"}},
		{"always thinks keeps its effort", config.Model{AlwaysThinks: true, Preset: effort("high")}, map[string]any{"enable_thinking": false}},
	}
	for _, c := range cases {
		got := thinkingOffKwargs(c.m)
		if len(got) != len(c.want) || got["enable_thinking"] != c.want["enable_thinking"] || got["reasoning_effort"] != c.want["reasoning_effort"] {
			t.Errorf("%s: kwargs = %v, want %v", c.name, got, c.want)
		}
	}
}

// Intent (maintainer): Tier 2 needs at least five runs and a pass rate of 80%
// or more, so one stray miss in five no longer fails a model; Tier 1 and the
// memory floor still hold in every run.
func TestGateNeedsTier2InFourOfFiveRuns(t *testing.T) {
	th := DefaultThresholds()
	th.Tier2MaxMinutes = thinkingTier2Minutes
	judged := func(runs ...config.RunResult) []config.RunResult {
		for i := range runs {
			runs[i].Passed, runs[i].Reason = verdict(runs[i], th, Stats{Samples: 2, MinFreePct: runs[i].MinFreePct})
		}
		return runs
	}
	atCap := func(score int) config.RunResult {
		rr := run(true, score, 1800, 18)
		rr.Tier2TimedOut = true
		return rr
	}
	cases := []struct {
		name string
		runs []config.RunResult
		want bool
	}{
		// ZAYA1.5-8B-Diffusion Q8_0 with thinking on, 13 Dec: 21, 22, 22, 21, 18, every run at the 30-minute cap.
		{"2 of 5", judged(atCap(21), atCap(22), atCap(22), atCap(21), atCap(18)), false},
		{"4 of 5", judged(run(true, 22, 300, 30), run(true, 17, 400, 30), run(true, 22, 350, 30), run(true, 22, 320, 30), run(true, 22, 310, 30)), true},
		{"5 of 5", judged(run(true, 22, 300, 30), run(true, 22, 400, 30), run(true, 22, 350, 30), run(true, 22, 320, 30), run(true, 22, 310, 30)), true},
		{"tier 1 failed once", judged(run(true, 22, 300, 30), run(false, 0, 0, 30), run(true, 22, 350, 30), run(true, 22, 320, 30), run(true, 22, 310, 30)), false},
		{"memory dipped in the run that missed", judged(run(true, 22, 300, 30), run(true, 21, 400, 4), run(true, 22, 350, 30), run(true, 22, 320, 30), run(true, 22, 310, 30)), false},
		// The default's 6 Dec sweep: 17, 22, 22. With three runs, 80% means every run.
		{"2 of 3", judged(run(true, 17, 300, 30), run(true, 22, 400, 30), run(true, 22, 350, 30)), false},
	}
	for _, c := range cases {
		if got := gatePassed(c.runs, th); got != c.want {
			t.Errorf("%s: passed=%v, want %v", c.name, got, c.want)
		}
	}
}
