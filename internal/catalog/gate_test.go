package catalog_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/marcellovictorino/pill/internal/bench"
	"github.com/marcellovictorino/pill/internal/catalog"
	"github.com/marcellovictorino/pill/internal/config"
)

// Intent: the AGENTS.md benchmark ladder says a model passes only under the
// gate's own limits, and roborev (jobs 3054 and 3134) found the first version
// checked only Tier 1 seconds and the memory floor. Every limit now comes from
// code: bench.DefaultThresholds (Tier 1 seconds, free-memory floor, Tier 2
// minutes) and catalog.MaxSwapMB, so changing the gate moves this test too.
//
// A pass over a limit is allowed only with an inline exception that gives a
// reason and a review date. Once that date has passed the test logs a warning
// instead of failing, so an overdue review never turns every branch's CI red on
// its own; run with -v to see it.
//
// Swap growth and Tier 2 time are judged only on a record that passed both
// tiers: a Tier 2 failure already is not a pass, whatever its swap.
//
// A pass of both tiers with no free-memory reading fails: bench.verdict rejects
// a run with no samples, so such a record did not come from the gate. It needs
// the same exception as any other breach.
func TestAPassingRecordMeetsTheDefaultGateByItsOwnNumbers(t *testing.T) {
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	th := bench.DefaultThresholds()
	today := time.Now().Format("2006-01-02")

	// tier2Cap is the cap the run was under: a thinking model gets the longer
	// one. A Tried entry does not record thinking, so it gets the longer cap
	// and a run is only flagged when it is over even that.
	check := func(name string, thinking bool, m catalog.Measurement) {
		if m.Tier1 != "pass" {
			return
		}
		id := name + " (" + m.Chip + ", " + m.Date + ")"
		tier2Cap := bench.Tier2Minutes(config.Model{Reasoning: thinking}, 0)
		var breaches []string
		if m.Tier1Seconds > th.Tier1MaxSeconds {
			breaches = append(breaches, fmt.Sprintf("tier1 at %.0f s, over the %.0f s limit", m.Tier1Seconds, th.Tier1MaxSeconds))
		}
		if m.Tier2 == "pass" && m.Tier2Minutes > tier2Cap {
			breaches = append(breaches, fmt.Sprintf("tier2 at %.1f min, over the %.0f min cap", m.Tier2Minutes, tier2Cap))
		}
		if m.Tier2 == "pass" && m.SwapMB != nil && *m.SwapMB > catalog.MaxSwapMB {
			breaches = append(breaches, fmt.Sprintf("swap growth %.0f MB, over the %d MB limit", *m.SwapMB, catalog.MaxSwapMB))
		}
		switch {
		case m.MinFreePct == nil:
			if m.Tier2 == "pass" {
				breaches = append(breaches, "no free-memory reading")
			}
		case *m.MinFreePct < th.MinFreePct:
			breaches = append(breaches, fmt.Sprintf("%.0f%% free, below the %.0f%% floor", *m.MinFreePct, th.MinFreePct))
		}
		if len(breaches) == 0 {
			return
		}
		what := strings.Join(breaches, "; ")
		if m.ExceptionReason == "" || m.ExceptionReview == "" {
			t.Errorf("%s: pass with %s, and no exception_reason and exception_review", id, what)
			return
		}
		review, err := time.Parse("2006-01-02", m.ExceptionReview)
		if err != nil {
			t.Errorf("%s: exception_review %q is not a YYYY-MM-DD date", id, m.ExceptionReview)
			return
		}
		if today > review.Format("2006-01-02") {
			t.Logf("WARNING %s: the exception for %s expired on %s; re-run the gate or mark the record failed", id, what, m.ExceptionReview)
		}
	}
	for _, f := range c.Families {
		for _, v := range f.Variants {
			for _, m := range v.Measurements {
				check(f.PublicID()+" "+v.Quant, f.Reasoning, m)
			}
		}
	}
	for _, tr := range c.Tried {
		for _, m := range tr.Measurements {
			check(tr.ID+" "+tr.Quant, true, m)
		}
	}
}
