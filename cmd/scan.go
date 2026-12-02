package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/hf"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/registry"
	"github.com/marcellovictorino/pill/internal/scan"
)

// radar finds gguf-radar, or fails with the one command that installs it.
func (a *App) radar() (scan.Tool, error) {
	tool, err := scan.Locate()
	if err != nil {
		return scan.Tool{}, output.Fail([]string{"install it: " + scan.InstallHint, "Homebrew installs of pill bring it along"},
			"gguf-radar is not installed; pill scans every model with it before use and will not pull without it")
	}
	return tool, nil
}

// scanFile runs a full local scan of one GGUF and builds its record. knownSum is the
// sha256 already computed for the file ("" to hash it here). A scan that cannot finish
// gives an ERROR record, never a clean one.
func (a *App) scanFile(ctx context.Context, tool scan.Tool, path, knownSum string) (*config.ScanRecord, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, output.Fail(nil, "%v", err)
	}
	sum := knownSum
	if sum == "" {
		a.printer.Progress("hashing %s...", filepath.Base(path))
		if sum, err = hf.HashFile(path); err != nil {
			return nil, output.Fail(nil, "%v", err)
		}
	}
	a.printer.Progress("scanning %s with gguf-radar...", filepath.Base(path))
	rep, err := tool.Run(ctx, path)
	if ctx.Err() != nil {
		return nil, output.Fail([]string{"run the same command again"}, "interrupted")
	}
	if err != nil {
		rep = scan.Report{Verdict: scan.VerdictError, Error: err.Error()}
	}
	if rep.Version == "" {
		rep.Version, _ = tool.Version(ctx)
	}
	rec := &config.ScanRecord{Verdict: rep.Verdict, Radar: rep.Version, SHA256: sum, Size: st.Size(), Time: time.Now().UTC()}
	for _, f := range rep.Findings {
		rec.Findings = append(rec.Findings, f.String())
	}
	if rep.Verdict == scan.VerdictError {
		rec.Findings = []string{rep.Error}
	}
	rec.Allowed = rep.Verdict == scan.VerdictSuspicious && a.allowSuspicious
	return rec, nil
}

// ensureCleared is the scan before a model's next use: any of m's files gguf-radar has not
// cleared (no verdict, an unfinished scan, or a flagged verdict from an older gguf-radar)
// gets a full scan now. It fails with the block message when a file is still blocked
// afterwards, and returns the snapshot with the new verdicts.
func (a *App) ensureCleared(ctx context.Context, m config.Model) (*snapshot, error) {
	snap, err := a.reg.Load()
	if err != nil {
		return nil, output.Fail(nil, "%v", err)
	}
	files := []string{m.File}
	if m.Draft != nil {
		files = append(files, m.Draft.File)
	}
	var tool scan.Tool
	located := false
	for _, f := range files {
		path := filepath.Join(a.settings.ModelsDir, f)
		st, err := os.Stat(path)
		if err != nil || config.ScanUsable(config.ScanState(snap.Results.Scans[f], st.Size())) {
			continue
		}
		if !located {
			if tool, err = a.radar(); err != nil {
				return nil, err
			}
			located = true
		}
		prev := snap.Results.Scans[f]
		rec, err := a.verdictFor(ctx, tool, path, "", prev, st.Size(), false)
		if err != nil {
			return nil, err
		}
		if rec == prev {
			continue
		}
		if err := a.reg.UpdateResults(ctx, func(res *config.Results) error {
			res.Scans[f] = rec
			return nil
		}); err != nil {
			return nil, wrapState(err)
		}
	}
	if snap, err = a.reg.Load(); err != nil {
		return nil, output.Fail(nil, "%v", err)
	}
	if file, state := a.reg.Blocked(snap, m); file != "" {
		return nil, a.blockedFile(snap, m.Name, file, state)
	}
	return snap, nil
}

// flagged describes a file gguf-radar blocked, for the message and the report to paste.
type flagged struct {
	File, Repo, Path string
	Rec              *config.ScanRecord
	Action           string // what pill did: "was not downloaded", "was deleted", "is blocked"
	Retry            string // the command that allows a SUSPICIOUS file
}

// blockedError is the message for a flagged or unreadable file: an error line, the
// findings, hints that say how to report the model to Hugging Face, and a report to paste.
func blockedError(f flagged) *output.Error {
	rec := f.Rec
	where := f.File
	if f.Repo != "" {
		where += " from " + f.Repo
	}
	if rec.Verdict != scan.VerdictMalicious && rec.Verdict != scan.VerdictSuspicious {
		return &output.Error{Code: output.ExitFailure, Findings: rec.Findings,
			Msg:  fmt.Sprintf("gguf-radar could not finish scanning %s; it stays blocked until pill scan succeeds", where),
			Help: []string{"scan it again: pill scan " + f.File}}
	}
	var help []string
	if rec.Verdict == scan.VerdictMalicious {
		help = append(help, "pill will not use this file and there is no override")
	} else {
		help = append(help, "read the findings; if you still trust this file, allow it: "+f.Retry)
	}
	help = append(help, reportHints(f.Repo)...)
	return &output.Error{Code: output.ExitFailure, Findings: rec.Findings, Help: help, Report: reportText(f),
		Msg: fmt.Sprintf("gguf-radar found %s %s, so %s %s; a CLEAN verdict means no known attack was found, not that a model is safe",
			rec.Verdict, where, f.File, f.Action)}
}

func reportHints(repo string) []string {
	var h []string
	if repo != "" {
		h = append(h, "report it to Hugging Face: open https://huggingface.co/"+repo+", then the ⋯ menu > Report the repository > Other (this opens a public discussion and needs an account)")
	}
	return append(h, "or email safety@huggingface.co")
}

// reportText is the text to paste into the Hugging Face report: enough for them
// to find the file and repeat the scan.
func reportText(f flagged) string {
	var b strings.Builder
	if f.Repo != "" {
		fmt.Fprintf(&b, "repository: https://huggingface.co/%s\n", f.Repo)
	}
	path := f.Path
	if path == "" {
		path = f.File
	}
	fmt.Fprintf(&b, "file: %s\n", path)
	if f.Repo != "" {
		b.WriteString("revision: main\n") // pill always downloads the main branch
	}
	fmt.Fprintf(&b, "sha256: %s\nverdict: %s\ngguf-radar: %s\nfindings:\n", orDash(f.Rec.SHA256), f.Rec.Verdict, orDash(f.Rec.Radar))
	for _, line := range f.Rec.Findings {
		fmt.Fprintf(&b, "- %s\n", line)
	}
	return strings.TrimRight(b.String(), "\n")
}

// blockedFile builds the message for a recorded, blocked file (pill run, bench).
func (a *App) blockedFile(snap *snapshot, model, file, state string) *output.Error {
	info := snap.Results.Files[file]
	rec := snap.Results.Scans[file]
	if rec == nil || state == config.ScanUnscanned {
		return output.Fail([]string{"check it now: pill scan " + model, "a file pill has not scanned stays blocked but is never deleted"},
			"%s (%s) has not been scanned by gguf-radar, so pill will not use it", model, file)
	}
	return blockedError(flagged{File: file, Repo: info.Repo, Path: info.Path, Rec: rec, Action: "is blocked",
		Retry: "pill scan " + model + " --allow-suspicious"})
}

func newScanCmd(a *App) *cobra.Command {
	var allow, rescan bool
	c := &cobra.Command{
		Use:   "scan [model]",
		Short: "Scan GGUF files with gguf-radar and record the verdicts",
		Long: `Run a full gguf-radar scan on a model's GGUF and its drafter, or on every
GGUF in the models directory when no model is named, and record each verdict.

pill pull scans what it downloads. Use this for files pill did not just
download: they stay blocked, never deleted, until a scan clears them. A file
that already has a clean or allowed verdict is skipped unless you pass --rescan;
a blocked file is scanned again when gguf-radar has been updated.

A MALICIOUS file stays blocked with no override. A SUSPICIOUS file stays blocked
until you have read its findings and rerun with --allow-suspicious, which
needs a model name so you allow one file at a time. A clean
verdict means no known attack was found, not that a model is safe.`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: a.completeModels(modelSources{registered: true}),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.load(); err != nil {
				return err
			}
			arg := ""
			if len(args) == 1 {
				arg = args[0]
			}
			if allow && arg == "" {
				return output.Usage([]string{"read the findings first: pill scan <model>", "then allow that one model: pill scan <model> --allow-suspicious"},
					"--allow-suspicious needs a model name: you allow one file at a time, after reading its findings")
			}
			a.allowSuspicious = allow
			return runScan(cmd.Context(), a, arg, rescan)
		},
	}
	c.Flags().BoolVar(&allow, "allow-suspicious", false, "use a SUSPICIOUS file after reading its findings (never applies to MALICIOUS)")
	c.Flags().BoolVar(&rescan, "rescan", false, "scan again even when a standing verdict exists")
	return c
}

func runScan(ctx context.Context, a *App, arg string, rescan bool) error {
	tool, err := a.radar()
	if err != nil {
		return err
	}
	snap, err := a.reg.Load()
	if err != nil {
		return output.Fail(nil, "%v", err)
	}
	files, err := a.filesToScan(snap, arg)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		a.printer.Emit(output.Obj{}.Set("scanned", []output.Obj{}).Set("help", []string{"download one: pill pull gemma4-26b"}))
		return nil
	}

	var rows []output.Obj
	var firstBad *output.Error
	for _, file := range files {
		path := filepath.Join(a.settings.ModelsDir, file)
		st, err := os.Stat(path)
		if err != nil {
			return output.Fail(nil, "%v", err)
		}
		prev := snap.Results.Scans[file]
		rec, err := a.verdictFor(ctx, tool, path, "", prev, st.Size(), rescan)
		if err != nil {
			return err
		}
		action := "scanned"
		if prev != nil && rec.Time.Equal(prev.Time) && rec.SHA256 == prev.SHA256 {
			action = "kept"
		}
		if rec != prev {
			if err := a.reg.UpdateResults(ctx, func(res *config.Results) error {
				res.Scans[file] = rec
				return nil
			}); err != nil {
				return wrapState(err)
			}
			snap.Results.Scans[file] = rec
		}
		state := config.ScanState(rec, st.Size())
		rows = append(rows, scanRow(file, state, rec, action))
		if !config.ScanUsable(state) && firstBad == nil {
			firstBad = blockedError(flagged{File: file, Repo: snap.Results.Files[file].Repo, Path: snap.Results.Files[file].Path, Rec: rec,
				Action: "is blocked", Retry: "pill scan " + file + " --allow-suspicious"})
		}
	}

	// A verdict changes what the router and Pi may offer.
	_, applied, err := a.reg.UpdateApply(ctx, func(*snapshot) error { return registry.ErrNoChange })
	if err != nil {
		return wrapState(err)
	}
	var help []string
	if a.rt.Healthy(ctx) {
		st, err := a.ensureRouter(ctx, applied)
		if err != nil {
			return err
		}
		// A router with a model loaded keeps serving its old models.ini, so a model this scan
		// just blocked may still answer until the router restarts.
		if st.Stale {
			help = append(help, "the running router still has the old model list, so a model blocked just now may still be served: pill stop --all")
		}
	}
	version, _ := tool.Version(ctx)
	a.printer.Emit(output.Obj{}.Set("gguf_radar", version).Set("files", rows).Set("help", help))
	if firstBad != nil {
		return firstBad
	}
	return nil
}

func scanRow(file, state string, rec *config.ScanRecord, action string) output.Obj {
	return output.Obj{}.Set("file", file).Set("scan", state).Set("verdict", rec.Verdict).Set("action", action)
}

// filesToScan lists the GGUF files to scan: those of the named model (its GGUF and
// drafter), or every GGUF in the models directory.
func (a *App) filesToScan(snap *snapshot, arg string) ([]string, error) {
	if arg == "" {
		entries, _ := os.ReadDir(a.settings.ModelsDir)
		var files []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".gguf") {
				files = append(files, e.Name())
			}
		}
		sort.Strings(files)
		return files, nil
	}
	m, err := a.reg.Resolve(snap, arg, 0)
	if err != nil {
		return nil, output.Fail([]string{"list what is here: pill ls"}, "%v", err)
	}
	files := []string{m.File}
	if m.Draft != nil {
		files = append(files, m.Draft.File)
	}
	for _, f := range files {
		if f == "" || !config.FileExists(filepath.Join(a.settings.ModelsDir, f)) {
			return nil, output.Fail([]string{"download it: pill pull " + arg}, "%s is not in %s", f, a.settings.ModelsDir)
		}
	}
	return files, nil
}
