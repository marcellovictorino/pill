package bench

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// realPath resolves links: macOS temp folders sit behind /var -> /private/var.
func realPath(t *testing.T, path string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

// Intent (maintainer, 5 Dec 2026): Tier 2 runs in a short folder with no
// timestamp, emptied before each run and moved into the run's folder after
// it. Pi shows the model its working folder; a model that copied the long
// timestamped one into its write calls got one character wrong and built a
// complete program in a sibling folder, which scored 0/22.
func TestTier2BuildsInAShortWorkspaceKeptWithTheRun(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	short := filepath.Join(r.Router.Paths.Root, "ws", "t2")
	if err := os.MkdirAll(r.Router.Paths.Root, 0o755); err != nil {
		t.Fatal(err)
	}
	builtIn := filepath.Join(r.Router.Paths.Root, "built-in.txt")
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", "pwd -P > '"+builtIn+"'; "+refSolution(t))

	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(builtIn)
	if strings.TrimSpace(string(got)) != filepath.Join(realPath(t, r.Router.Paths.Root), "ws", "t2") {
		t.Errorf("Pi built in %q, want <pill home>/ws/t2", strings.TrimSpace(string(got)))
	}
	if rr := res.Runs[0]; rr.Tier2Score != 22 || rr.Tier2EmptyReason != "" {
		t.Errorf("score %d/%d, empty reason %q: the files Pi wrote there must be scored", rr.Tier2Score, rr.Tier2Total, rr.Tier2EmptyReason)
	}
	kept := filepath.Join(dir, "run-1", "tier2-workspace")
	for _, name := range []string{"engine.mjs", "cli.mjs", "verify.mjs"} {
		if _, err := os.Stat(filepath.Join(kept, name)); err != nil {
			t.Errorf("%s was not kept with the run: %v", name, err)
		}
	}
	if _, err := os.Stat(short); err == nil {
		t.Errorf("%s still exists after the run", short)
	}
}

// Intent (same source): the shared folder is emptied before each run. Without
// that, the program an earlier run left there would be scored for a model that
// wrote nothing.
func TestTier2NeverScoresAnEarlierRunsFiles(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	short := filepath.Join(r.Router.Paths.Root, "ws", "t2")
	if err := os.MkdirAll(short, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"engine.mjs", "cli.mjs"} { // a full-marks program left behind
		data, err := os.ReadFile(filepath.Join("testdata", "ttt_ref", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(short, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// The fake Pi writes no file in this run.
	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	rr := res.Runs[0]
	if res.Passed || rr.Tier2Score != 0 || rr.Tier2Total != 22 {
		t.Errorf("score %d/%d, passed %v: a run that wrote nothing must score 0/22", rr.Tier2Score, rr.Tier2Total, res.Passed)
	}
	if _, err := os.Stat(filepath.Join(dir, "run-1", "tier2-workspace", "engine.mjs")); err == nil {
		t.Error("the earlier run's engine.mjs was kept as this run's work")
	}
}

// Intent (maintainer, 5 Dec 2026): when a run leaves no engine.mjs, the result
// names why, from the transcript. All nine 0/22 results on record were empty
// workspaces, and the score alone could not tell a program built in the wrong
// folder from a model that never called a tool.
//
// The transcripts are Tier 2 runs saved by pill on a 24 GB Mac between 23 Nov
// and 4 Dec 2026 (the home folder's name replaced). What each one shows was
// counted from the file with a separate script.
func TestEmptyWorkspaceNamesTheReason(t *testing.T) {
	cases := []struct {
		file, shows, want string
	}{
		// Qwen3.6 35B: 36 tool calls; its four write and edit calls name
		// engine.mjs and cli.mjs under ".../qwen3-3-6-..." while the workspace
		// is ".../qwen3-6-...". Streamed pieces, per-turn copies of the
		// messages and tool progress events are left out of this file.
		{"writes-outside-workspace.jsonl", "two files written to a miscopied folder", "2 file(s) written outside the workspace"},
		// K2-Horizon: the stream stops inside its first tool call.
		{"tool-call-never-completed.jsonl", "a stream that stops inside a tool call", "a tool call never completed"},
		// Qwen4 35B: one message of 25,512 characters of reasoning that ends
		// with stop reason "length". Streamed pieces are left out.
		{"reasons-until-the-output-limit.jsonl", "reasoning until the output limit", "no tool call made (the reply stopped at the output limit)"},
		// Pi-adapted Qwen3.8: the model writes its answer as chat text until it
		// is stopped. The first 150 of 6,928 events; the rest go on the same way.
		{"answers-in-text-without-a-tool.jsonl", "an answer written as text", "no tool call made"},
	}
	for _, c := range cases {
		if got := emptyReason(readTranscript(filepath.Join("testdata", "transcripts", c.file))); got != c.want {
			t.Errorf("%s: reason = %q, want %q", c.shows, got, c.want)
		}
	}
	// A transcript that cannot be read gives "no tool call made" as well, so
	// the case that expects it has to show its text was read.
	if !readTranscript(filepath.Join("testdata", "transcripts", "answers-in-text-without-a-tool.jsonl")).Spoke {
		t.Error("answers-in-text-without-a-tool.jsonl: the model's text was not read")
	}
}

// Intent (same source): the reason reaches the recorded result, under the key
// the changelog names, and the reason a person reads; the score stays 0/22.
func TestRunRecordsWhyTheWorkspaceWasEmpty(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	// The fake Pi makes three read calls in Tier 2 and writes no file.
	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	rr := res.Runs[0]
	var saved struct {
		Runs []map[string]any `json:"runs"`
	}
	data, err := os.ReadFile(filepath.Join(dir, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &saved); err != nil || len(saved.Runs) != 1 {
		t.Fatalf("result.json: %v, %d run(s)", err, len(saved.Runs))
	}
	if got, want := saved.Runs[0]["tier2_empty_reason"], "none of the 3 tool call(s) wrote it"; got != want {
		t.Errorf("result.json tier2_empty_reason = %v, want %q", got, want)
	}
	if want := "tier 2 score 0/22: no engine.mjs, none of the 3 tool call(s) wrote it"; rr.Reason != want {
		t.Errorf("reason = %q, want %q", rr.Reason, want)
	}
}
