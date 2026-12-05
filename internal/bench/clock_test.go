package bench

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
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
