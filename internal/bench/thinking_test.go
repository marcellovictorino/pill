package bench

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// piThinkingLevels are the values Pi 1.8.0 accepts for --thinking besides "off"
// (from `pi --help`).
var piThinkingLevels = []string{"minimal", "low", "medium", "high", "xhigh", "max"}

// thinkingArgs returns the --thinking value of every Pi launch the fake logged.
func thinkingArgs(t *testing.T) []string {
	t.Helper()
	log, err := os.ReadFile(os.Getenv("PILL_FAKE_PI_LOG"))
	if err != nil {
		t.Fatal(err)
	}
	// One record per launch; the Tier 2 prompt at its end spans many lines.
	var out []string
	for _, launch := range strings.Split(string(log), "dir=")[1:] {
		_, after, found := strings.Cut(launch, " --thinking ")
		if !found {
			t.Fatalf("Pi was started without --thinking: %s", launch)
		}
		out = append(out, strings.Fields(after)[0])
	}
	return out
}

// Intent (maintainer, 5 Dec 2026): a model registered as thinking is
// benchmarked with thinking on, because that is how it is then used. pill used
// to start Pi with a fixed "--thinking off", which made Pi switch the model's
// reasoning off on every request.
func TestBenchmarkStartsPiWithTheRegisteredThinking(t *testing.T) {
	t.Run("registered as thinking", func(t *testing.T) {
		r, model, dir := newRunner(t)
		model.Reasoning = true
		if _, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir}); err != nil {
			t.Fatal(err)
		}
		got := thinkingArgs(t)
		if len(got) != 2 { // the Tier 1 tool turn and the Tier 2 build
			t.Fatalf("Pi launches = %v, want 2", got)
		}
		for _, level := range got {
			if !slices.Contains(piThinkingLevels, level) {
				t.Errorf("--thinking %s: a model registered as thinking must run with one of %v", level, piThinkingLevels)
			}
		}
	})
	t.Run("registered with thinking off", func(t *testing.T) {
		r, model, dir := newRunner(t)
		if _, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir}); err != nil {
			t.Fatal(err)
		}
		if got := thinkingArgs(t); !slices.Equal(got, []string{"off", "off"}) {
			t.Errorf("--thinking values = %v, want off for both launches", got)
		}
	})
}

// Intent (maintainer, 5 Dec 2026): each Tier 2 run records how much the model
// reasoned, and warns when that contradicts the registration: models
// registered with thinking off were found reasoning all along, and models
// registered with thinking on had been silenced. The warning is information
// only, so a run with full marks still passes.
func TestRunWarnsWhenReasoningContradictsTheRegistration(t *testing.T) {
	needNode(t)
	cases := []struct {
		name      string
		reasoning bool   // the registration
		behaviour string // PILL_FAKE_PI_REASONS: "" obeys Pi's switch
		reasons   bool
		warning   string
	}{
		{"thinking on and it reasons", true, "", true, ""},
		{"thinking off and it does not reason", false, "", false, ""},
		{"thinking off but it reasons anyway", false, "always", true, "m1 is registered with thinking off (reasoning = false) but reasoned in Tier 2"},
		{"thinking on but it never reasons", true, "never", false, "m1 is registered with thinking on (reasoning = true) but did not reason in Tier 2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, model, dir := newRunner(t)
			model.Reasoning = c.reasoning
			t.Setenv("PILL_FAKE_PI_REASONS", c.behaviour)
			t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", refSolution(t))
			var logged []string
			r.Log = func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) }
			res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
			if err != nil {
				t.Fatal(err)
			}
			rr := res.Runs[0]
			if (rr.Tier2ReasoningChars > 0) != c.reasons {
				t.Errorf("tier2_reasoning_chars = %d, want reasoning %v", rr.Tier2ReasoningChars, c.reasons)
			}
			printed := slices.ContainsFunc(logged, func(line string) bool { return strings.HasPrefix(line, "warning: ") })
			if c.warning == "" {
				if rr.Tier2ThinkingWarning != "" || printed {
					t.Errorf("unexpected warning: recorded %q, printed %v", rr.Tier2ThinkingWarning, printed)
				}
			} else {
				if !strings.HasPrefix(rr.Tier2ThinkingWarning, c.warning) {
					t.Errorf("warning = %q, want it to start with %q", rr.Tier2ThinkingWarning, c.warning)
				}
				if !slices.Contains(logged, "warning: "+rr.Tier2ThinkingWarning) {
					t.Errorf("the recorded warning was not printed: %q", logged)
				}
			}
			if !res.Passed || rr.Tier2Score != 22 {
				t.Errorf("a warning must not change the verdict: passed=%v score=%d reason=%q", res.Passed, rr.Tier2Score, rr.Reason)
			}
		})
	}
}

// The transcripts are Tier 2 runs of gpt-oss-20b on a 24 GB Mac, saved by pill
// on 5 Dec 2026 (the home folder's name replaced). Expected numbers were
// counted from the files with a separate script.
func TestTranscriptReasoningIsCounted(t *testing.T) {
	// Effort medium, finished: three assistant messages reasoned 1,759, 12 and
	// 2,458 characters, around two write calls. The streamed pieces are left
	// out of this file; each finished message carries its reasoning whole.
	done := readTranscript(filepath.Join("testdata", "transcripts", "reasons-then-builds.jsonl"))
	if done.ReasoningChars != 4229 || done.ToolCalls != 2 || !done.Spoke {
		t.Errorf("finished run: reasoning=%d tools=%d spoke=%v, want 4229, 2, true", done.ReasoningChars, done.ToolCalls, done.Spoke)
	}
	if !strings.HasPrefix(done.Answer, "Created `engine.mjs` with full Tic") {
		t.Errorf("finished run: answer = %q", done.Answer)
	}

	// Effort high, stopped from outside while it was reasoning: two finished
	// messages (169 and 140 characters), then 934 characters streamed in a
	// third message that never ended.
	cut := readTranscript(filepath.Join("testdata", "transcripts", "cut-off-while-reasoning.jsonl"))
	if cut.ReasoningChars != 169+140+934 || cut.ToolCalls != 2 || cut.Answer != "" {
		t.Errorf("cut-off run: reasoning=%d tools=%d answer=%q, want 1243, 2 and no answer", cut.ReasoningChars, cut.ToolCalls, cut.Answer)
	}
}
