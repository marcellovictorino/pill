package bench

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// wallAheadInTier2 is a wall clock that runs ahead by d from the moment Pi
// starts on Tier 2 (its second launch in the fake's log): a Mac that slept for
// d while the model was building the task.
func wallAheadInTier2(d time.Duration) func() time.Time {
	log := os.Getenv("PILL_FAKE_PI_LOG")
	return func() time.Time {
		now := time.Now()
		if data, _ := os.ReadFile(log); bytes.Count(data, []byte("dir=")) >= 2 {
			return now.Add(d)
		}
		return now
	}
}

// Intent (maintainer, 5 Dec 2026): the Tier 2 cap is protection against a
// stuck run, so it has to keep counting while the Mac sleeps, and a run the
// Mac slept through is interrupted instead of scored. On the night of 4 Dec a
// run took 76 minutes on the clock while pill counted 231 seconds: a gap of 72
// minutes, the 30-minute cap never fired, and the run was scored.
func TestRunTheMacSleptThroughIsStoppedAndNotScored(t *testing.T) {
	r, model, dir := newRunner(t)
	t.Setenv("PILL_FAKE_PI_TIER2_SLEEP", "60") // still building when the Mac "wakes"
	r.Wall = wallAheadInTier2(72 * time.Minute)

	start := time.Now()
	_, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})

	var slept SleptError
	if !errors.As(err, &slept) {
		t.Fatalf("err = %v, want a SleptError", err)
	}
	if got, want := err.Error(), "interrupted: the Mac slept for 1h12m0s during the benchmark"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
	// The 15-minute cap passed on the wall clock, so Pi must be stopped at the
	// next look at the clock, not after its 60 seconds of work.
	if took := time.Since(start); took > 30*time.Second {
		t.Errorf("the run took %s: Pi was not stopped when the wall clock passed the cap", took.Round(time.Second))
	}
	if _, err := os.Stat(filepath.Join(dir, "result.json")); err == nil {
		t.Error("a run the Mac slept through must not be recorded")
	}
}

// Intent (same source): Tier 2's recorded time is the time on the clock. A
// gap under the one-minute tolerance is not a sleep worth interrupting for,
// but it still counts in the run's time.
func TestShortClockGapIsScoredAndCounted(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", refSolution(t))
	r.Wall = wallAheadInTier2(40 * time.Second)

	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})
	if err != nil {
		t.Fatalf("a 40-second gap must not interrupt the run: %v", err)
	}
	rr := res.Runs[0]
	if !res.Passed || rr.Tier2Score != 22 {
		t.Errorf("the run must be scored: passed=%v score=%d/%d reason=%q", res.Passed, rr.Tier2Score, rr.Tier2Total, rr.Reason)
	}
	// The fake Pi builds in well under 20 seconds, so 40 to 60 is the gap plus the build.
	if rr.Tier2Seconds < 40 || rr.Tier2Seconds > 60 {
		t.Errorf("tier2_seconds = %.1f, want the 40-second gap included (40 to 60)", rr.Tier2Seconds)
	}
	if _, err := os.Stat(filepath.Join(dir, "result.json")); err != nil {
		t.Errorf("result.json: %v", err)
	}
}

// Intent (same source): the cap is a limit on the clock, whoever ends the run.
// A Mac that wakes up past the cap can find Pi finishing on its own before pill
// next looks at the clock; that run still took longer than its cap.
func TestRunThatEndsOnItsOwnPastTheCapExceededIt(t *testing.T) {
	r, model, dir := newRunner(t)
	// The wall clock runs 40 seconds ahead from the last thing Pi does before
	// it answers and exits, so pill's watch on the cap has no time to stop it.
	finishing := filepath.Join(t.TempDir(), "pi-is-finishing")
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", ": > '"+finishing+"'")
	r.Wall = func() time.Time {
		if _, err := os.Stat(finishing); err == nil {
			return time.Now().Add(40 * time.Second)
		}
		return time.Now()
	}
	th := DefaultThresholds()
	th.Tier2MaxMinutes = 0.5

	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: th, Dir: dir})
	if err != nil {
		t.Fatalf("a 40-second gap must not interrupt the run: %v", err)
	}
	rr := res.Runs[0]
	if got := readTranscript(filepath.Join(dir, "run-1", "tier2-pi.jsonl")).Answer; got != "done" {
		t.Fatalf("Pi's answer = %q: it has to end on its own for this test", got)
	}
	if !rr.Tier2TimedOut {
		t.Errorf("tier2_timed_out = false for a run of %.1f s against a 30-second cap", rr.Tier2Seconds)
	}
	if rr.Tier2Seconds < 40 || rr.Tier2Seconds > 50 {
		t.Errorf("tier2_seconds = %.1f, want the 40-second gap included (40 to 50)", rr.Tier2Seconds)
	}
}

// The clocks injected in this file cannot show which clock an ordinary run
// reads. time.Now carries a monotonic reading, which stops while a Mac sleeps
// and which Sub uses whenever both times carry one, so the stopwatch's
// baseline must not carry it: with it, every time in this file's intent
// silently becomes time awake again.
func TestStopwatchBaselineIsAWallClockReading(t *testing.T) {
	sw := (&Runner{}).stopwatch()
	if sw.wall0 != sw.wall0.Round(0) { // == on time.Time also compares the monotonic reading
		t.Error("the stopwatch's baseline carries a monotonic reading: elapsed times would leave out sleep")
	}
}

// onChatRequest runs fn when a chat completion passes through the client: the
// moment Tier 1's agent-sized request is on its way to the model.
type onChatRequest struct {
	next http.RoundTripper
	fn   func()
}

func (o onChatRequest) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.HasSuffix(req.URL.Path, "/chat/completions") {
		o.fn()
	}
	return o.next.RoundTrip(req)
}

// Intent (same source): Tier 1's time limit for the agent-sized request is a
// limit on the clock as well. A short sleep does not interrupt the run, so it
// has to count in tier1_seconds and against the limit, or a request that took
// longer than the limit passes.
func TestTier1RequestIsTimedOnTheClock(t *testing.T) {
	r, model, dir := newRunner(t)
	// The wall clock runs 40 seconds ahead from the moment the request leaves:
	// a Mac that slept that long while the model was answering.
	var asleep atomic.Bool
	next := r.HTTP.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	r.HTTP = &http.Client{Transport: onChatRequest{next: next, fn: func() { asleep.Store(true) }}}
	r.Wall = func() time.Time {
		if asleep.Load() {
			return time.Now().Add(40 * time.Second)
		}
		return time.Now()
	}
	th := DefaultThresholds()
	th.Tier1MaxSeconds = 30

	res, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: th, Dir: dir})
	if err != nil {
		t.Fatalf("a 40-second gap must not interrupt the run: %v", err)
	}
	rr := res.Runs[0]
	// The fake model answers at once, so 40 to 50 is the gap plus the request.
	if rr.Tier1Seconds < 40 || rr.Tier1Seconds > 50 {
		t.Errorf("tier1_seconds = %.1f, want the 40-second gap included (40 to 50)", rr.Tier1Seconds)
	}
	if rr.Tier1Pass || res.Passed {
		t.Errorf("a request that took %.1f s on the clock passed the 30-second limit", rr.Tier1Seconds)
	}
}

// Intent (same source): a run the Mac slept through is not recorded, wherever
// in the run it slept. The check used to come before the build was scored, so
// a sleep during the scoring left a recorded run.
func TestSleepWhileTheBuildIsScoredIsNotRecorded(t *testing.T) {
	needNode(t)
	r, model, dir := newRunner(t)
	// The build leaves a marker when it is loaded, which only the verifier
	// does: from then on the wall clock runs 72 minutes ahead.
	scoring := filepath.Join(t.TempDir(), "scoring-started")
	t.Setenv("PILL_FAKE_PI_TIER2_SCRIPT", refSolution(t)+
		`; echo 'import { writeFileSync } from "node:fs"; writeFileSync("`+scoring+`", "");' >> engine.mjs`)
	r.Wall = func() time.Time {
		if _, err := os.Stat(scoring); err == nil {
			return time.Now().Add(72 * time.Minute)
		}
		return time.Now()
	}

	_, err := r.Run(context.Background(), Plan{Model: model, Runs: 1, Thresholds: DefaultThresholds(), Dir: dir})

	var slept SleptError
	if !errors.As(err, &slept) {
		t.Fatalf("err = %v, want a SleptError", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "result.json")); err == nil {
		t.Error("a run the Mac slept through must not be recorded")
	}
}
