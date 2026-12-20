// Package bench measures whether a model is good enough to be Pi's default on
// this machine, and ranks the results.
//
// Tier 1 asks: can it serve an agent-sized request quickly without starving
// the machine, and can it drive Pi through a tool call? Tier 2 asks: can it
// build a small, spec-driven program on its own within a time cap, judged by
// a hidden verifier script?
package bench

import (
	"context"
	_ "embed" // enables //go:embed for the task files below
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/pi"
	"github.com/marcellovictorino/pill/internal/router"
	"github.com/marcellovictorino/pill/internal/sysinfo"
)

// The Tier 2 task and its verifier are compiled into the binary. The
// verifier is written into the workspace only after the agent has finished,
// so the agent never sees what it will be judged on.
var (
	//go:embed tasks/tictactoe.md
	tictactoePrompt string
	//go:embed tasks/verify.mjs
	verifyScript []byte
)

// Runner holds everything a benchmark needs from the outside world.
type Runner struct {
	Router *router.Router
	Sys    sysinfo.Info
	PiBin  string
	Node   string // node executable, "node" by default
	HTTP   *http.Client
	Env    config.Environment
	Lock   *Lock // when set, records each agent's process group for crash cleanup

	// PersonalSource, when set, makes this a personal run: Pi gets a copy of
	// this folder (the user's own Pi setup) and runs online, and nothing is
	// judged pass or fail. SetupHash is filled in by the run.
	PersonalSource string
	SetupHash      string

	// Variant, when set, names a rule from Variants appended to Pi's system prompt for the Tier 2
	// build. The setup stays bare, but like a personal run the result is informational and can
	// never count as the baseline.
	Variant string

	// Tier2Only skips Tier 1 and builds the Tier 2 task on every run, so a model whose Tier 1
	// failed can still be measured. Like a variant it is informational and can never pass.
	Tier2Only bool

	// Wall reads the wall clock; nil means time.Now. A test moves it ahead to
	// stand in for a Mac that slept.
	Wall func() time.Time

	SampleInterval  time.Duration // how often memory/GPU is sampled (5s)
	PromptFunctions int           // size of the agent-sized prompt (number of functions listed)
	Log             func(format string, args ...any)
}

// Variants are the named prompt rules a run can append to Pi's system prompt.
var Variants = map[string]string{
	"no-tests": "Write no tests and do not use TDD; check your work once, then stop.",
}

// informational reports whether this run is kept out of the gate: personal, variant and Tier 2 only runs are not baselines.
func (r *Runner) informational() bool {
	return r.PersonalSource != "" || r.Variant != "" || r.Tier2Only
}

// Plan describes one `pill bench run`.
type Plan struct {
	Model      config.Model
	Runs       int
	Thresholds config.Thresholds
	Dir        string // result directory, created by Run
}

// DefaultThresholds are the gate values from the design (all are flags).
// The free-memory floor is 5%, not 10%: free memory below 10% is normal while
// someone uses the Mac during a run, so only a fall below 5% fails a run.
func DefaultThresholds() config.Thresholds {
	return config.Thresholds{Tier1MaxSeconds: 300, MinFreePct: 5, Tier2MaxMinutes: strictTier2Minutes}
}

// FlagThresholds are the defaults the commands offer. A zero Tier2MaxMinutes
// means "the cap for the model's thinking mode" (see Tier2Minutes).
func FlagThresholds() config.Thresholds {
	th := DefaultThresholds()
	th.Tier2MaxMinutes = 0
	return th
}

// Thinking models reason before they write, so they get a longer Tier 2 cap
// (and a larger output budget, see pi.MaxTokens). Without that, a model that
// reasons until the budget is spent never writes the files and scores 0.
const (
	thinkingTier2Minutes = 30.0
	strictTier2Minutes   = 15.0
)

// Tier2Minutes is the Tier 2 cap for a model: the flag when set, otherwise the
// cap for its thinking mode.
func Tier2Minutes(m config.Model, flag float64) float64 {
	switch {
	case flag > 0:
		return flag
	case m.Reasoning:
		return thinkingTier2Minutes
	default:
		return strictTier2Minutes
	}
}

// NewRunner fills in defaults for the optional fields.
func NewRunner(rt *router.Router, sys sysinfo.Info, piBin string, env config.Environment) *Runner {
	node := os.Getenv("PILL_NODE")
	if node == "" {
		node = "node"
	}
	return &Runner{
		Router: rt, Sys: sys, PiBin: piBin, Node: node, Env: env,
		HTTP:            &http.Client{}, // per-request deadlines come from contexts
		SampleInterval:  5 * time.Second,
		PromptFunctions: 130, // about 8K tokens with Gemma's tokenizer (measured: 300 functions = 18K)
		Log:             func(string, ...any) {},
	}
}

// Run executes the plan and writes result.json (plus transcripts and
// workspaces) under plan.Dir. The model must already be in the router's
// models.ini and the router must be running.
func (r *Runner) Run(ctx context.Context, p Plan) (config.Result, error) {
	p.Thresholds = ResolveThresholds(p.Model, p.Thresholds)
	res := r.newResult(p)
	if err := os.MkdirAll(p.Dir, 0o755); err != nil {
		return res, err
	}
	for i := 1; i <= p.Runs; i++ {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		r.Log("run %d of %d", i, p.Runs)
		rr, err := r.runOnce(ctx, p, i)
		if err != nil {
			return res, err
		}
		res.Runs = append(res.Runs, rr)
	}
	return r.finish(p, res)
}

// ResolveThresholds fills in the Tier 2 cap for the model's thinking mode
// when the flag left it at 0, as every recorded result has it.
func ResolveThresholds(m config.Model, th config.Thresholds) config.Thresholds {
	th.Tier2MaxMinutes = Tier2Minutes(m, th.Tier2MaxMinutes)
	return th
}

func (r *Runner) newResult(p Plan) config.Result {
	return config.Result{
		ID: filepath.Base(p.Dir), Model: p.Model.Name, Time: time.Now().UTC(),
		Env: r.Env, Thresholds: p.Thresholds,
	}
}

// finish judges the runs together and writes result.json under p.Dir.
func (r *Runner) finish(p Plan, res config.Result) (config.Result, error) {
	res.Passed = !r.informational() && gatePassed(res.Runs, p.Thresholds)
	var record any = res
	if r.PersonalSource != "" { // every persisted personal record carries the marker
		record = config.PersonalResult{Result: res, Personal: true, SetupHash: r.SetupHash}
	}
	if r.Variant != "" {
		record = config.VariantResult{Result: res, Variant: r.Variant}
	}
	data, _ := json.MarshalIndent(record, "", "  ")
	if err := config.WriteFileAtomic(filepath.Join(p.Dir, "result.json"), append(data, '\n'), 0o644); err != nil {
		return res, err
	}
	return res, nil
}

// runOnce is one cold-start run: unload, Tier 1, and Tier 2 if Tier 1 passed.
func (r *Runner) runOnce(ctx context.Context, p Plan, n int) (config.RunResult, error) {
	var rr config.RunResult
	th := p.Thresholds
	sw := r.stopwatch() // the whole run, to notice a Mac that slept
	dir := filepath.Join(p.Dir, fmt.Sprintf("run-%d", n))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return rr, err
	}
	// Start cold every run so load time counts, and so a previous run's cached
	// state cannot flatter the model.
	if _, err := r.Router.UnloadAll(ctx); err != nil {
		return rr, fmt.Errorf("unload before run: %w", err)
	}
	agentDir := filepath.Join(dir, "pi-agent")
	piModel := pi.ForModel(p.Model)
	if r.PersonalSource != "" {
		hash, err := preparePersonalAgentDir(r.PersonalSource, agentDir, r.Router.Settings.Port, piModel)
		if err != nil {
			return rr, fmt.Errorf("copy your Pi setup: %w", err)
		}
		r.SetupHash = hash
	} else if err := pi.WriteBenchAgentDir(agentDir, r.Router.Settings.Port, piModel); err != nil {
		return rr, err
	}

	sampler := StartSampler(ctx, r.Sys, r.SampleInterval)
	defer sampler.Stop()

	if !r.Tier2Only {
		// --- Tier 1a: agent-sized request ---
		r.Log("tier 1: agent-sized request (cold start)")
		chat := r.agentRequest(ctx, p.Model, time.Duration(th.Tier1MaxSeconds*3*float64(time.Second)))
		if ctx.Err() != nil {
			return rr, ctx.Err()
		}
		rr.Tier1Seconds, rr.PromptTokens, rr.GenTokens = chat.Seconds, chat.PromptTokens, chat.GenTokens
		// Speed is informational, measured on the warm model only if it answered.
		decodeErr := ""
		decodeTok := 0
		if chat.Err == nil {
			r.Log("tier 1: decode speed (%d tokens)", decodeTokens)
			var err error
			rr.GenTokPerSec, decodeTok, err = r.decodeSpeed(ctx, p.Model, time.Duration(th.Tier1MaxSeconds*float64(time.Second)))
			if err != nil {
				decodeErr = err.Error()
			}
			if ctx.Err() != nil {
				return rr, ctx.Err()
			}
		}
		reqOK := chat.Err == nil && chat.Seconds <= th.Tier1MaxSeconds
		detail := fmt.Sprintf("%.1fs for ~%d prompt tokens (limit %.0fs)", chat.Seconds, chat.PromptTokens, th.Tier1MaxSeconds)
		if chat.Err != nil {
			detail = chat.Err.Error()
		}
		rr.Tier1Checks = append(rr.Tier1Checks, config.Check{Name: "agent-sized request within time limit", Pass: reqOK, Detail: detail})
		rr.Tier1Checks = append(rr.Tier1Checks, config.Check{Name: "agent-sized request answered correctly (informational)", Pass: chat.Correct, Detail: chat.Reply})
		chatErr := ""
		if chat.Err != nil {
			chatErr = chat.Err.Error()
		}
		saveJSON(filepath.Join(dir, "tier1-chat.json"), map[string]any{
			"seconds": chat.Seconds, "prompt_tokens": chat.PromptTokens, "gen_tokens": chat.GenTokens,
			"reply": chat.Reply, "correct": chat.Correct, "error": chatErr,
			"decode_tok_per_sec": rr.GenTokPerSec, "decode_tokens": decodeTok, "decode_error": decodeErr,
		})

		// --- Tier 1b: a real Pi turn that needs a tool call ---
		token := randomToken()
		ws1 := filepath.Join(dir, "tier1-workspace")
		_ = os.MkdirAll(ws1, 0o755)
		_ = os.WriteFile(filepath.Join(ws1, "facts.txt"), []byte(token+"\n"), 0o644)
		r.Log("tier 1: Pi tool-calling turn")
		turn := r.runPi(ctx, 10*time.Minute, ws1, agentDir, p.Model,
			"Read the file facts.txt with your tools and reply with only the exact code it contains.", dir, "tier1", "")
		if ctx.Err() != nil {
			return rr, ctx.Err()
		}
		rr.Tier1ToolSeconds = turn.Duration.Seconds()
		toolOK := turn.Err == nil && !turn.TimedOut && turn.ToolCalls >= 1 && contains(turn.Answer, token)
		toolDetail := fmt.Sprintf("%d tool call(s), answer %q", turn.ToolCalls, truncate(turn.Answer, 60))
		switch {
		case turn.TimedOut:
			toolDetail = "timed out"
		case turn.Err != nil:
			toolDetail = turn.Err.Error()
		}
		rr.Tier1Checks = append(rr.Tier1Checks, config.Check{Name: "Pi tool-calling turn returns the right answer", Pass: toolOK, Detail: toolDetail})

		// Memory is judged over everything Tier 1 did.
		st1 := sampler.Stats()
		memOK := st1.Samples > 0 && st1.MinFreePct >= th.MinFreePct
		memDetail := fmt.Sprintf("minimum %.0f%% free (limit %.0f%%)", st1.MinFreePct, th.MinFreePct)
		if st1.Samples == 0 {
			memDetail = "no memory samples could be taken"
		}
		rr.Tier1Checks = append(rr.Tier1Checks, config.Check{Name: "free memory stayed above the limit", Pass: memOK, Detail: memDetail})
		rr.Tier1Pass = reqOK && toolOK && memOK
		if err := sw.slept(); err != nil {
			return rr, err
		}
	}

	// --- Tier 2: build the embedded task ---
	// A personal or variant run is informational, so Tier 2 runs whatever Tier 1 showed.
	if rr.Tier1Pass || r.informational() {
		r.Log("tier 2: building the task (cap %.0f min)", th.Tier2MaxMinutes)
		if err := r.tier2(ctx, p, dir, agentDir, &rr); err != nil {
			return rr, err
		}
	}
	// Checked once everything is measured, so a sleep during the build or the
	// scoring stops the run from being recorded.
	if err := sw.slept(); err != nil {
		return rr, err
	}

	stats := sampler.Stop()
	rr.MinFreePct, rr.SwapGrowthMB, rr.GPUBusyMin = stats.MinFreePct, stats.SwapGrowthMB, stats.GPUBusyMin
	saveJSON(filepath.Join(dir, "samples.json"), stats)
	if !r.informational() { // a personal or variant run is never judged
		rr.Passed, rr.Reason = verdict(rr, th, stats)
	}
	return rr, nil
}

// tier2 lets Pi build the task, then writes the hidden verifier next to the
// result and runs it with node. It returns an error only for a run that was
// cancelled and must not be scored.
func (r *Runner) tier2(ctx context.Context, p Plan, dir, agentDir string, rr *config.RunResult) error {
	rr.Tier2Ran = true
	// Pi builds in a short folder that is the same for every run, emptied
	// first; what it built is kept with the run afterwards.
	ws := r.Router.Paths.BenchWorkspace()
	if !filepath.IsAbs(ws) {
		return fmt.Errorf("the Tier 2 workspace %q is not an absolute path", ws)
	}
	if err := os.RemoveAll(ws); err != nil {
		return fmt.Errorf("empty the Tier 2 workspace: %w", err)
	}
	defer r.keepWorkspace(ws, filepath.Join(dir, "tier2-workspace"))
	cap := time.Duration(p.Thresholds.Tier2MaxMinutes * float64(time.Minute))
	run := r.runPi(ctx, cap, ws, agentDir, p.Model, tictactoePrompt, dir, "tier2", Variants[r.Variant])
	rr.Tier2Seconds = run.Duration.Seconds()
	rr.Tier2TimedOut = run.TimedOut
	rr.Tier2Repeats = run.Repeats
	rr.Tier2ReasoningChars = run.ReasoningChars
	if rr.Tier2ThinkingWarning = thinkingWarning(p.Model, run.transcript); rr.Tier2ThinkingWarning != "" {
		r.Log("warning: %s", rr.Tier2ThinkingWarning)
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	if _, err := os.Stat(filepath.Join(ws, "engine.mjs")); err != nil {
		rr.Tier2EmptyReason = emptyReason(run.transcript)
		r.Log("tier 2: no engine.mjs to score: %s", rr.Tier2EmptyReason)
	}
	if err := os.WriteFile(filepath.Join(ws, "verify.mjs"), verifyScript, 0o644); err != nil {
		rr.Tier2Checks = []config.Check{{Name: "verifier", Pass: false, Detail: err.Error()}}
		return nil
	}
	vctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(vctx, r.Node, "verify.mjs")
	cmd.Dir = ws
	out, err := cmd.Output()
	var report struct {
		Score  int            `json:"score"`
		Total  int            `json:"total"`
		Checks []config.Check `json:"checks"`
	}
	if jerr := json.Unmarshal(lastLine(out), &report); jerr != nil {
		detail := "verifier produced no result"
		if err != nil {
			detail = err.Error()
		}
		rr.Tier2Checks = []config.Check{{Name: "verifier", Pass: false, Detail: detail}}
		return nil
	}
	rr.Tier2Score, rr.Tier2Total, rr.Tier2Checks = report.Score, report.Total, report.Checks
	_ = os.WriteFile(filepath.Join(dir, "tier2-verify.json"), out, 0o644)
	return nil
}

// keepWorkspace moves what Pi built from the shared workspace into the run's
// own folder. Both are in pill's home, so a rename does it; a copy covers a
// benchmark folder that was moved to another volume.
func (r *Runner) keepWorkspace(ws, kept string) {
	if _, err := os.Stat(ws); err != nil {
		return // Pi never started: nothing was built
	}
	err := os.Rename(ws, kept)
	if err != nil {
		if err = os.CopyFS(kept, os.DirFS(ws)); err == nil {
			err = os.RemoveAll(ws)
		}
	}
	if err != nil {
		r.Log("note: the Tier 2 workspace was left in %s: %v", ws, err)
	}
}

// emptyReason says, from the transcript, why a Tier 2 run left no engine.mjs.
// Every such run scores 0, but a program built in the wrong folder, a call cut
// off mid-way and a model that never called a tool are different findings.
func emptyReason(t transcript) string {
	switch {
	case len(t.Outside) > 0:
		return fmt.Sprintf("%d file(s) written outside the workspace", len(t.Outside))
	case t.OpenToolCall:
		return "a tool call never completed"
	case t.ToolCalls == 0 && t.HitOutputLimit:
		return "no tool call made (the reply stopped at the output limit)"
	case t.ToolCalls == 0:
		return "no tool call made"
	}
	return fmt.Sprintf("none of the %d tool call(s) wrote it", t.ToolCalls)
}

// thinkingWarning names a Tier 2 run whose reasoning did not match the model's
// registration: registered with thinking off but it reasoned, or registered
// with thinking on but it did not. The registration decides the budget, the cap
// and what Pi asks of the model, so a mismatch means the run measured something
// other than what the registration says. It never changes the verdict.
func thinkingWarning(m config.Model, t transcript) string {
	switch {
	case !m.Reasoning && t.ReasoningChars > 0:
		return fmt.Sprintf("%s is registered with thinking off (reasoning = false) but reasoned in Tier 2 (%d characters)", m.Name, t.ReasoningChars)
	case m.Reasoning && t.ReasoningChars == 0 && t.Spoke:
		return fmt.Sprintf("%s is registered with thinking on (reasoning = true) but did not reason in Tier 2", m.Name)
	}
	return ""
}

// Tier 2 must pass in at least 4 of every 5 runs (80%). A strict every-run rule
// failed models on one stray miss: of 59 three-run sessions in the catalog, 20
// passed 2 of 3. DefaultRuns is 5 because 80% cannot be told apart from 100%
// with fewer runs: below five, 80% means every run.
const (
	DefaultRuns  = 5
	tier2PassNum = 4
	tier2PassDen = 5
)

// gatePassed applies the gate across runs: every run must pass Tier 1 and keep
// free memory above the limit, and Tier 2 must pass in at least 80% of runs.
func gatePassed(runs []config.RunResult, th config.Thresholds) bool {
	if len(runs) == 0 {
		return false
	}
	passed := 0
	for _, rr := range runs {
		switch {
		case rr.Passed:
			passed++
		case !rr.Tier1Pass || rr.MinFreePct < th.MinFreePct:
			return false
		}
	}
	return passed*tier2PassDen >= len(runs)*tier2PassNum
}

// verdict applies the gate to one run: Tier 1 passed, Tier 2 full score (a run
// stopped by the cap with full marks and no tool-call loop counts, and its time
// shows it), and memory never dipped below the limit during the whole run.
func verdict(rr config.RunResult, th config.Thresholds, stats Stats) (bool, string) {
	empty := ""
	if rr.Tier2EmptyReason != "" {
		empty = ": no engine.mjs, " + rr.Tier2EmptyReason
	}
	switch {
	case !rr.Tier1Pass:
		for _, c := range rr.Tier1Checks {
			if !c.Pass && c.Name != "agent-sized request answered correctly (informational)" {
				return false, "tier 1: " + c.Name + ": " + c.Detail
			}
		}
		return false, "tier 1 failed"
	case rr.Tier2TimedOut && rr.Tier2Repeats >= 10:
		return false, fmt.Sprintf("tier 2 hit the %.0f-minute cap: the agent repeated the same tool call %d times in a row (score %d/%d)",
			th.Tier2MaxMinutes, rr.Tier2Repeats, rr.Tier2Score, rr.Tier2Total) + empty
	case rr.Tier2TimedOut && rr.Tier2Score != rr.Tier2Total:
		return false, fmt.Sprintf("tier 2 hit the %.0f-minute cap (score %d/%d)", th.Tier2MaxMinutes, rr.Tier2Score, rr.Tier2Total) + empty
	case rr.Tier2Total == 0 || rr.Tier2Score != rr.Tier2Total:
		return false, fmt.Sprintf("tier 2 score %d/%d", rr.Tier2Score, rr.Tier2Total) + empty
	case stats.Samples == 0 || stats.MinFreePct < th.MinFreePct:
		return false, fmt.Sprintf("free memory dipped to %.0f%% (limit %.0f%%)", stats.MinFreePct, th.MinFreePct)
	}
	return true, ""
}
