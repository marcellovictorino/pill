package bench

import (
	"context"
	"fmt"
	"time"
)

const (
	// sleepTolerance is how far the wall clock may run ahead of the monotonic
	// one before a run counts as slept through. Clock corrections stay well
	// under it.
	sleepTolerance = time.Minute
	// capCheck is the longest a time cap goes unchecked: what a run can
	// outlive its cap by once the Mac wakes up.
	capCheck = time.Second
)

// SleptError ends a benchmark the Mac slept through. The model stopped with
// the Mac, so the run's times and score say nothing about it.
type SleptError struct{ Asleep time.Duration }

func (e SleptError) Error() string {
	return fmt.Sprintf("interrupted: the Mac slept for %s during the benchmark", e.Asleep.Round(time.Second))
}

// stopwatch times a stage on two clocks. Go's monotonic clock, which
// time.Since reads, stops while a Mac sleeps; the wall clock does not. The
// difference between the two is the time spent asleep.
type stopwatch struct {
	start time.Time // carries the monotonic reading
	wall  func() time.Time
	wall0 time.Time // the wall clock at the start
}

func (r *Runner) stopwatch() stopwatch {
	wall := r.Wall
	if wall == nil {
		wall = time.Now
	}
	// time.Now carries a monotonic reading, and Sub prefers it when both times
	// have one. Round(0) strips it from the baseline, so every Sub against it
	// compares wall clocks.
	return stopwatch{start: time.Now(), wall: wall, wall0: wall().Round(0)}
}

// read returns the time that passed on the clock, sleep included, and how much
// of it the Mac was asleep. A wall clock that was set back never makes the
// elapsed time shorter than the time awake.
func (s stopwatch) read() (elapsed, asleep time.Duration) {
	awake := time.Since(s.start)
	elapsed = max(s.wall().Sub(s.wall0), awake)
	return elapsed, elapsed - awake
}

// slept returns a SleptError when the Mac slept for longer than the tolerance
// since the stopwatch started.
func (s stopwatch) slept() error {
	if _, asleep := s.read(); asleep > sleepTolerance {
		return SleptError{Asleep: asleep}
	}
	return nil
}

// expired blocks until limit has passed on the clock and reports true, or
// until ctx ends and reports false. One timer for the whole limit would stop
// with a sleeping Mac, so it reads the clock again at least every capCheck.
func (s stopwatch) expired(ctx context.Context, limit time.Duration) bool {
	for {
		elapsed, _ := s.read()
		if elapsed >= limit {
			return true
		}
		t := time.NewTimer(min(limit-elapsed, capCheck))
		select {
		case <-ctx.Done():
			t.Stop()
			return false
		case <-t.C:
		}
	}
}
