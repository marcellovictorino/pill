package testutil

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Fake gguf-radar. It speaks the part of the real CLI that pill uses
// (--version, and scan --json - --no-color <target>) and prints a report in the
// real JSON shape. What it finds is decided by the test:
//
//   - a local file is MALICIOUS, SUSPICIOUS or ERROR when its bytes contain
//     "RADAR:MALICIOUS", "RADAR:SUSPICIOUS" or "RADAR:ERROR", and CLEAN otherwise;
//   - a Hugging Face address gets the verdict in PILL_FAKE_RADAR_REMOTE (CLEAN
//     when unset), or fails to read when it is "unreachable";
//   - PILL_FAKE_RADAR_LOCAL=crash makes local scans print no report;
//   - PILL_FAKE_RADAR_VERSION sets the version, so a test can "update" it;
//   - every scan target is appended to PILL_FAKE_RADAR_LOG.
func runFakeRadar(args []string) {
	version := os.Getenv("PILL_FAKE_RADAR_VERSION")
	if version == "" {
		version = "0.1.7"
	}
	if len(args) > 0 && args[0] == "--version" {
		fmt.Printf("gguf-radar %s\n", version)
		return
	}
	target := args[len(args)-1]
	if log := os.Getenv("PILL_FAKE_RADAR_LOG"); log != "" {
		if f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			_, _ = fmt.Fprintln(f, target)
			_ = f.Close()
		}
	}

	verdict, errMsg := "CLEAN", ""
	if strings.HasPrefix(target, "http") {
		verdict = os.Getenv("PILL_FAKE_RADAR_REMOTE")
		if verdict == "" {
			verdict = "CLEAN"
		}
		if verdict == "unreachable" {
			verdict, errMsg = "ERROR", "HTTP 416 reading the file"
		}
	} else {
		if os.Getenv("PILL_FAKE_RADAR_LOCAL") == "crash" {
			fmt.Fprintln(os.Stderr, "Traceback: the fake gguf-radar crashed")
			os.Exit(3)
		}
		data, err := os.ReadFile(target)
		if err != nil {
			verdict, errMsg = "ERROR", err.Error()
		}
		for _, v := range []string{"MALICIOUS", "SUSPICIOUS", "ERROR"} {
			if strings.Contains(string(data), "RADAR:"+v) {
				verdict = v
			}
		}
		if verdict == "ERROR" && errMsg == "" {
			errMsg = "could not parse the GGUF header"
		}
	}

	findings := []map[string]any{{"severity": "INFO", "category": "conditional_logic_bomb", "description": "a note that never changes the verdict"}}
	switch verdict {
	case "MALICIOUS":
		findings = append(findings, map[string]any{"severity": "CRITICAL", "category": "conditional_remote_payload_download",
			"description": "Command that downloads a file from another host in template: 'iwr h'"})
	case "SUSPICIOUS":
		findings = append(findings, map[string]any{"severity": "MEDIUM", "category": "conditional_hardcoded_url",
			"description": "Hardcoded external URL embedded in template: 'http://198.51.100.7/a'"})
	}
	var errField any
	if errMsg != "" {
		errField = errMsg
	}
	report := map[string]any{
		"tool": "gguf-radar", "version": version, "targets_scanned": 1,
		"results": []map[string]any{{
			"target": target, "verdict": verdict, "error": errField, "files_not_scanned": []any{},
			"files": []map[string]any{{"target": target, "verdict": verdict, "error": errField, "template_findings": findings, "anomalies": []any{}}},
		}},
	}
	_ = json.NewEncoder(os.Stdout).Encode(report)
	switch verdict {
	case "MALICIOUS":
		os.Exit(2)
	case "SUSPICIOUS":
		os.Exit(1)
	}
}
