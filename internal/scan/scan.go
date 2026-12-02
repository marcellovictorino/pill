// Package scan runs gguf-radar, the scanner pill uses to check every GGUF for
// hidden attacks (a malicious chat template, bytes appended after the last
// tensor, abnormal weight blocks) before a model can be used.
//
// A clean verdict means no known attack was found, not that a model is safe.
package scan

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Verdicts gguf-radar reports. Anything else counts as VerdictError.
const (
	VerdictClean      = "CLEAN"
	VerdictSuspicious = "SUSPICIOUS"
	VerdictMalicious  = "MALICIOUS"
	VerdictError      = "ERROR" // the scan could not read the file; it says nothing about the file
)

// InstallHint is the one command that installs gguf-radar outside Homebrew.
const InstallHint = "pipx install gguf-radar"

// Tool is a located gguf-radar executable.
type Tool struct {
	Path   string
	Source string // "bundled", "PATH" or "PILL_GGUF_RADAR"
}

// ErrNotFound means no gguf-radar could be located.
var ErrNotFound = errors.New("gguf-radar not found")

// Locate finds gguf-radar: the copy the Homebrew formula installs next to pill
// (libexec/bin) first, then PATH. PILL_GGUF_RADAR overrides both (tests).
func Locate() (Tool, error) {
	if p := os.Getenv("PILL_GGUF_RADAR"); p != "" {
		return Tool{Path: p, Source: "PILL_GGUF_RADAR"}, nil
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		// <prefix>/bin/pill -> <prefix>/libexec/bin/gguf-radar
		p := filepath.Join(filepath.Dir(exe), "..", "libexec", "bin", "gguf-radar")
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() && st.Mode()&0o111 != 0 {
			return Tool{Path: filepath.Clean(p), Source: "bundled"}, nil
		}
	}
	if p, err := exec.LookPath("gguf-radar"); err == nil {
		return Tool{Path: p, Source: "PATH"}, nil
	}
	return Tool{}, ErrNotFound
}

// Version returns gguf-radar's version number ("0.1.7").
func (t Tool) Version(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, t.Path, "--version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("gguf-radar --version: %w", err)
	}
	f := strings.Fields(string(out))
	if len(f) == 0 {
		return "", errors.New("gguf-radar --version printed nothing")
	}
	return f[len(f)-1], nil
}

// Finding is one thing gguf-radar reported about a file.
type Finding struct {
	Severity    string `json:"severity"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description"`
}

func (f Finding) String() string {
	if f.Category == "" {
		return "[" + f.Severity + "] " + f.Description
	}
	return "[" + f.Severity + "] " + f.Category + ": " + f.Description
}

// Report is the outcome of one scan of one file.
type Report struct {
	Verdict  string
	Version  string
	Findings []Finding
	Error    string // why the scan could not read the file (Verdict is VerdictError)
}

// Flagged reports whether the verdict blocks the file.
func (r Report) Flagged() bool {
	return r.Verdict == VerdictMalicious || r.Verdict == VerdictSuspicious
}

type rawReport struct {
	Version string `json:"version"`
	Results []struct {
		Verdict string  `json:"verdict"`
		Error   *string `json:"error"`
		Files   []struct {
			Verdict          string            `json:"verdict"`
			Error            *string           `json:"error"`
			TemplateFindings []Finding         `json:"template_findings"`
			Anomalies        []json.RawMessage `json:"anomalies"`
		} `json:"files"`
		NotScanned []json.RawMessage `json:"files_not_scanned"`
	} `json:"results"`
}

// Run scans target (a local path or a Hugging Face file address) and
// summarises the JSON report. gguf-radar exits non-zero for a flagged file, so
// the exit status is not an error: only unreadable output is. INFO notes never
// change the verdict and are left out of the findings.
func (t Tool) Run(ctx context.Context, target string) (Report, error) {
	cmd := exec.CommandContext(ctx, t.Path, "scan", "--json", "-", "--no-color", target)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return Report{}, ctx.Err()
	}
	var raw rawReport
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" && runErr != nil {
			msg = runErr.Error()
		}
		return Report{}, fmt.Errorf("gguf-radar gave no readable report: %s", firstLine(msg))
	}
	return summarise(raw), nil
}

func summarise(raw rawReport) Report {
	rep := Report{Version: raw.Version, Verdict: VerdictError}
	if len(raw.Results) == 0 {
		rep.Error = "gguf-radar scanned nothing"
		return rep
	}
	res := raw.Results[0]
	rep.Verdict = normalise(res.Verdict)
	if res.Error != nil {
		rep.Verdict, rep.Error = VerdictError, *res.Error
	}
	for _, f := range res.Files {
		if f.Error != nil && rep.Error == "" {
			rep.Error = *f.Error
		}
		for _, tf := range f.TemplateFindings {
			if !strings.EqualFold(tf.Severity, "INFO") {
				rep.Findings = append(rep.Findings, tf)
			}
		}
		for _, a := range f.Anomalies {
			rep.Findings = append(rep.Findings, Finding{Severity: "WARN", Description: anomalyText(a)})
		}
	}
	// A file the tool left out was never checked: it cannot count as clean.
	if len(res.NotScanned) > 0 && rep.Verdict == VerdictClean {
		rep.Verdict, rep.Error = VerdictError, "gguf-radar left a file unscanned"
	}
	if rep.Verdict == VerdictError && rep.Error == "" {
		rep.Error = "gguf-radar could not read the file"
	}
	return rep
}

func normalise(v string) string {
	switch v = strings.ToUpper(strings.TrimSpace(v)); v {
	case VerdictClean, VerdictSuspicious, VerdictMalicious:
		return v
	}
	return VerdictError
}

// anomalyText renders an anomaly entry, which gguf-radar writes as a string or
// as an object with a description.
func anomalyText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var o map[string]any
	if json.Unmarshal(raw, &o) == nil {
		for _, k := range []string{"description", "message", "detail", "kind", "type"} {
			if v, ok := o[k].(string); ok && v != "" {
				return v
			}
		}
	}
	return string(raw)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	if line == "" {
		return "no output"
	}
	return line
}
