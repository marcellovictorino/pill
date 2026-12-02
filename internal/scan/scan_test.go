package scan

import (
	"encoding/json"
	"os"
	"testing"
)

func load(t *testing.T) rawReport {
	t.Helper()
	data, err := os.ReadFile("testdata/real-clean-report.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw rawReport
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

// Intent (PILL-181): a real gguf-radar 0.1.7 report on a clean file carries an INFO note;
// INFO never affects the verdict or the findings pill shows.
func TestInfoNotesNeverCountAsFindings(t *testing.T) {
	rep := summarise(load(t))
	if rep.Verdict != VerdictClean || rep.Version != "0.1.7" || len(rep.Findings) != 0 {
		t.Errorf("want CLEAN 0.1.7 with no findings, got %+v", rep)
	}
}

// Intent: a file the scanner left out was never checked, so it cannot be reported as clean.
func TestAFileLeftUnscannedIsNeverClean(t *testing.T) {
	raw := load(t)
	raw.Results[0].NotScanned = []json.RawMessage{json.RawMessage(`"part-2.gguf"`)}
	if rep := summarise(raw); rep.Verdict != VerdictError {
		t.Errorf("want ERROR, got %+v", rep)
	}
}

// Intent: an unknown verdict word must block, not pass.
func TestAnUnknownVerdictIsAnError(t *testing.T) {
	raw := load(t)
	raw.Results[0].Verdict = "PROBABLY FINE"
	if rep := summarise(raw); rep.Verdict != VerdictError {
		t.Errorf("want ERROR, got %+v", rep)
	}
}

func TestFlaggedFindingsKeepSeverityAndCategory(t *testing.T) {
	raw := load(t)
	raw.Results[0].Verdict = "MALICIOUS"
	raw.Results[0].Files[0].TemplateFindings = append(raw.Results[0].Files[0].TemplateFindings,
		Finding{Severity: "CRITICAL", Category: "conditional_pipe_to_interpreter", Description: "piped into a shell"})
	rep := summarise(raw)
	if !rep.Flagged() || len(rep.Findings) != 1 || rep.Findings[0].String() != "[CRITICAL] conditional_pipe_to_interpreter: piped into a shell" {
		t.Errorf("got %+v", rep)
	}
}
