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
// gate's own limits. The limits are read from bench.DefaultThresholds (Tier 1
// seconds, free-memory floor, Tier 2 minutes), so changing the gate moves this
// test too. Swap growth is not a gate limit: catalog.verdict fails a record over
// MaxSwapMB, and TestSwapPastTheCapIsNotAPass holds that rule.
//
// A pass over a limit is allowed only with an inline exception that gives a
// reason and a review date. Once that date has passed the test logs a warning
// instead of failing, so an overdue review never turns every branch's CI red on
// its own; run with -v to see it.
//
// Tier 2 time and the memory reading are judged only on a record that passed
// both tiers: a Tier 2 failure already is not a pass.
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

	// tier2Cap is the cap the model's current registration gets: a thinking
	// model gets the longer one. Older records may have run under another gate
	// (their gate field says which); the cap here is the current one, not the one the run was under.
	// A Tried entry has no thinking field, so it is read from its name and is
	// lenient when the name says nothing.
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
			check(tr.ID+" "+tr.Quant, !strings.Contains(strings.ReplaceAll(tr.Name, "thinking-off", "thinking off"), "thinking off"), m)
		}
	}
}
