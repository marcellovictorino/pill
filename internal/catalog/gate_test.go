package catalog_test

import (
	"testing"
	"time"

	"github.com/marcellovictorino/pill/internal/bench"
	"github.com/marcellovictorino/pill/internal/catalog"
)

// Intent: the AGENTS.md benchmark ladder says a model passes only under the
// gate's own limits. The limits come from bench.DefaultThresholds, so changing
// the gate moves this test too.
//
// A pass under the free-memory floor is allowed only with an inline exception
// that gives a reason and a review date. Once that date has passed the test
// logs a warning instead of failing, so an overdue review never turns every
// branch's CI red on its own; run with -v to see it.
func TestAPassingRecordMeetsTheDefaultGateByItsOwnNumbers(t *testing.T) {
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	th := bench.DefaultThresholds()
	today := time.Now().Format("2006-01-02")

	check := func(name string, m catalog.Measurement) {
		if m.Tier1 != "pass" {
			return
		}
		id := name + " (" + m.Chip + ", " + m.Date + ")"
		if m.Tier1Seconds > th.Tier1MaxSeconds {
			t.Errorf("%s: tier1 pass at %.0f s, over the %.0f s limit", id, m.Tier1Seconds, th.Tier1MaxSeconds)
		}
		if m.MinFreePct == nil || *m.MinFreePct >= th.MinFreePct {
			return
		}
		if m.ExceptionReason == "" || m.ExceptionReview == "" {
			t.Errorf("%s: tier1 pass with %.0f%% free, below the %.0f%% floor, and no exception_reason and exception_review", id, *m.MinFreePct, th.MinFreePct)
			return
		}
		review, err := time.Parse("2006-01-02", m.ExceptionReview)
		if err != nil {
			t.Errorf("%s: exception_review %q is not a YYYY-MM-DD date", id, m.ExceptionReview)
			return
		}
		if today > review.Format("2006-01-02") {
			t.Logf("WARNING %s: the exception for %.0f%% free memory expired on %s; re-run the gate or mark the record failed", id, *m.MinFreePct, m.ExceptionReview)
		}
	}
	for _, f := range c.Families {
		for _, v := range f.Variants {
			for _, m := range v.Measurements {
				check(f.PublicID()+" "+v.Quant, m)
			}
		}
	}
	for _, tr := range c.Tried {
		for _, m := range tr.Measurements {
			check(tr.ID+" "+tr.Quant, m)
		}
	}
}
