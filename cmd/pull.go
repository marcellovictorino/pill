package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/hf"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/registry"
	"github.com/marcellovictorino/pill/internal/scan"
)

func newPullCmd(a *App) *cobra.Command {
	var ctxSize int
	var allow bool
	c := &cobra.Command{
		Use:   "pull <name>",
		Short: "Download, scan and register a model from Hugging Face",
		Long: `Download a GGUF into the models directory. <name> is a catalog name
(gemma4-26b, gemma4-26b-q3kxl-64k) or a Hugging Face reference:
hf.co/owner/repo:Q4_K_M, or owner/repo/file.gguf.

Downloads resume after an interruption and are verified against Hugging
Face's sha256. Gated repos need HF_TOKEN in the environment (it is never
stored). A model is registered once all its files pass the scans.

A split GGUF (a model in several parts) is downloaded whole: every part is
checked against Hugging Face's sha256 and scanned like a single file.

Every GGUF is scanned with gguf-radar. A remote scan runs first and downloads
nothing for a flagged file; a full scan of the downloaded file follows, and a
flagged file is deleted. A MALICIOUS file is blocked with no override. A
SUSPICIOUS file is blocked until a person reads the findings and allows it with
--allow-suspicious. If the scan cannot finish, the file stays blocked until
'pill scan' succeeds. A clean verdict means safe to run, based on the latest
safety checks.`,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeModels(modelSources{catalog: true, registered: true}),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.load(); err != nil {
				return err
			}
			a.allowSuspicious = allow
			return runPull(cmd.Context(), a, args[0], ctxSize)
		},
	}
	c.Flags().IntVar(&ctxSize, "ctx", 0, "context size in tokens (affects the registered name)")
	c.Flags().BoolVar(&allow, "allow-suspicious", false, "use a SUSPICIOUS file after reading its findings (never applies to MALICIOUS)")
	return c
}

func runPull(ctx context.Context, a *App, arg string, ctxSize int) error {
	snap, err := a.reg.Load()
	if err != nil {
		return output.Fail(nil, "%v", err)
	}
	m, err := a.reg.Resolve(snap, arg, ctxSize)
	if err != nil {
		return output.Fail([]string{"see the built-in models: pill catalog", "or use a Hugging Face reference: pill pull hf.co/owner/repo:Q4_K_M"}, "%v", err)
	}
	// A reference with a folder (owner/repo/sub/model.gguf) names an exact
	// remote file; the model entry only keeps the local name.
	file, status, sum, err := a.pullModel(ctx, snap, m, remotePathOf(arg))
	if err != nil {
		var scanErr *output.Error
		if cur, loadErr := a.reg.Load(); loadErr == nil && errors.As(err, &scanErr) {
			if file, state := a.reg.Blocked(cur, m); file != "" {
				scanErr.Help = append(scanErr.Help, recoveryHints(state, arg, ctxSize)...)
			}
		}
		return err
	}
	registered := false
	var defaultName string
	var setDefault bool
	_, applied, err := a.reg.UpdateApply(ctx, func(s *snapshot) error {
		var resolveErr error
		m, resolveErr = a.reg.Resolve(s, arg, ctxSize)
		if resolveErr != nil {
			return resolveErr
		}
		existing, exists := s.Models.Find(m.Name)
		if exists {
			m = *existing
		}
		if blocked, state := a.reg.Blocked(s, m); blocked != "" {
			scanErr := a.blockedFile(s, m.Name, blocked, state)
			scanErr.Help = append(scanErr.Help, recoveryHints(state, arg, ctxSize)...)
			return scanErr
		}
		if a.reg.FileSize(m) == 0 {
			return output.Fail(recoveryHints(config.ScanUnscanned, arg, ctxSize), "the files for %s are incomplete", m.Name)
		}
		// A models.toml entry with no verdict, or one left a candidate (a copied
		// models.toml, an interrupted benchmark), still has to be registered; a stored
		// verdict (passed or failed) stays as it is.
		// The stored state decides, not the derived one: a failed verdict whose
		// settings or file changed later still reads as a candidate, and pull must
		// not turn it back into unverified.
		rec := s.Results.Get(m.Name)
		registered = exists && rec != nil && rec.State != "" && rec.State != config.StateCandidate
		if registered {
			return registry.ErrNothingToDo
		}
		if !exists {
			s.Models.Upsert(m)
		}
		registerEntry(a, s, m)
		return nil
	})
	if err != nil {
		return wrapState(err)
	}
	snap, err = a.reg.Update(ctx, func(s *snapshot) error {
		settings, loadErr := config.Load(a.paths)
		if loadErr != nil {
			return loadErr
		}
		defaultName = settings.Default
		for _, model := range a.reg.PiModels(s) {
			if defaultName == "" && model.ID == m.Name {
				if err := config.SetDefault(a.paths, m.Name); err != nil {
					return err
				}
				defaultName, setDefault = m.Name, true
			}
		}
		return registry.ErrNothingToDo
	})
	if err != nil {
		return wrapState(err)
	}
	if !registered && a.rt.Healthy(ctx) {
		if _, err := a.ensureRouter(ctx, applied); err != nil {
			return err
		}
	}
	if registered && status == "already present" {
		status = "already registered"
	}
	defaultOutput := orDash(defaultName)
	if setDefault {
		defaultOutput = "set"
	}
	doc := output.Obj{}.
		Set("file", file.Name()).
		Set("status", status).
		Set("size", humanBytes(file.Size)).
		Set("sha256", orDash(sum))
	if res, err := config.LoadResults(a.paths); err == nil {
		if rec := res.Scans[file.Name()]; rec != nil {
			doc = doc.Set("scan", strings.ToLower(rec.Verdict))
		}
	}
	if m.Draft != nil {
		doc = doc.Set("draft", m.Draft.File)
	}
	help := []string{"test it on this Mac: pill bench run " + m.Name}
	if defaultName == m.Name {
		help = append([]string{"open Pi on it: pill"}, help...)
	} else if config.OfferedToPi(a.reg.State(snap, m)) {
		help = append([]string{"make it the default: pill default " + m.Name}, help...)
	}
	a.printer.Emit(doc.Set("model", m.Name).Set("state", a.reg.State(snap, m)).Set("default", defaultOutput).Set("help", help))
	return nil
}

// recoveryHints says how to clear a file that is still on disk but blocked. It
// offers scan-then-add only when a scan can still clear the file: a flagged
// file has its own way out (--allow-suspicious, or none for MALICIOUS).
func recoveryHints(state, arg string, ctxSize int) []string {
	if state != config.ScanUnscanned && state != config.ScanFailed {
		return nil
	}
	add := "pill add " + arg
	if ctxSize > 0 {
		add += fmt.Sprintf(" --ctx %d", ctxSize)
	}
	return []string{"scan it: pill scan " + arg, "then register it: " + add}
}

// remotePathOf returns the exact path inside the repository that a reference
// such as owner/repo/sub/model.gguf names ("" for anything else).
func remotePathOf(arg string) string {
	if !hf.LooksLikeRef(arg) {
		return ""
	}
	ref, err := hf.ParseRef(arg)
	if err != nil {
		return ""
	}
	return ref.File
}

// pullModel downloads the GGUF for m, the rest of a split GGUF and its drafter,
// if it has one (each only when it is not already present), and records where
// they came from. Every file goes through pullFile, so each shard is checked
// against Hugging Face's sha256 and scanned by gguf-radar like the first.
// It never registers the model. remote, when not empty, is the exact path of
// the model's file inside the repository.
func (a *App) pullModel(ctx context.Context, snap *snapshot, m config.Model, remote string) (hf.File, string, string, error) {
	if m.Repo == "" {
		return hf.File{}, "", "", output.Fail([]string{"use a catalog name or a Hugging Face reference"}, "%s has no known download source", m.Name)
	}
	ref := hf.Ref{Repo: m.Repo, Quant: m.Quant}
	if m.File != "" {
		ref = hf.Ref{Repo: m.Repo, File: m.File}
	}
	if remote != "" {
		ref.File = remote
	}
	if m.Draft != nil && m.Draft.Repo == "" {
		return hf.File{}, "", "", output.Fail([]string{"copy " + m.Draft.File + " into " + a.settings.ModelsDir}, "%s has no known download source for its drafter", m.Name)
	}
	if err := a.checkShardsListed(ctx, m, ref); err != nil {
		return hf.File{}, "", "", err
	}
	file, status, sum, err := a.pullFile(ctx, snap, ref, m.Quant)
	if err != nil {
		return file, status, sum, err
	}
	if file, err = a.pullShards(ctx, snap, m, file); err != nil {
		return hf.File{}, "", "", err
	}
	if m.Draft == nil {
		return file, status, sum, nil
	}
	// The drafter is part of the model: without it the router cannot load it.
	if _, _, _, err := a.pullFile(ctx, snap, hf.Ref{Repo: m.Draft.Repo, File: m.Draft.File}, ""); err != nil {
		return hf.File{}, "", "", err
	}
	return file, status, sum, nil
}

// pullShards downloads the shards after the first and gives each the name
// llama-server looks for. The returned file is first with its size grown to
// the whole model's.
func (a *App) pullShards(ctx context.Context, snap *snapshot, m config.Model, first hf.File) (hf.File, error) {
	if m.File == "" {
		m.File = first.Name()
	}
	for _, p := range m.SplitParts() {
		remote := p.Path
		if remote == "" {
			remote = path.Join(path.Dir(first.Path), p.File)
		}
		part, _, _, err := a.pullFile(ctx, snap, hf.Ref{Repo: m.Repo, File: remote}, "")
		if err != nil {
			return hf.File{}, err
		}
		if err := linkShard(a.settings.ModelsDir, p); err != nil {
			return hf.File{}, output.Fail(nil, "%v", err)
		}
		first.Size += part.Size
	}
	return first, nil
}

// checkShardsListed fails before any download when a split GGUF whose shards are
// named after the first is missing one in the repository, instead of after the
// first (large) shard has arrived.
func (a *App) checkShardsListed(ctx context.Context, m config.Model, ref hf.Ref) error {
	if len(m.Parts) > 0 || (m.File != "" && len(m.SplitParts()) == 0) {
		return nil
	}
	files, err := hf.NewClient().ListFiles(ctx, m.Repo)
	if err != nil {
		return hfFailure(err)
	}
	first, err := hf.FindFile(files, ref)
	if err != nil {
		return output.Fail([]string{"check the name on https://huggingface.co/" + m.Repo}, "%v", err)
	}
	if m.File == "" { // a quantisation reference: the shard names come from the file it found
		m.File = first.Name()
	}
	have := map[string]bool{}
	for _, f := range files {
		have[f.Path] = true
	}
	for _, p := range m.SplitParts() {
		if want := path.Join(path.Dir(first.Path), p.File); !have[want] {
			return output.Fail([]string{"check the files on https://huggingface.co/" + m.Repo}, "%s is part of %s but is not in the repository", want, m.File)
		}
	}
	return nil
}

// linkShard makes the name llama-server expects for a shard stored under another
// name. A link is relative, so moving the models directory keeps it working.
func linkShard(dir string, p config.SplitPart) error {
	if p.Link == "" {
		return nil
	}
	link := filepath.Join(dir, p.Link)
	if cur, err := os.Readlink(link); err == nil {
		if cur == p.File {
			return nil
		}
		return fmt.Errorf("%s already links to %s, not %s; pill will not change it", link, cur, p.File)
	}
	if _, err := os.Lstat(link); err == nil {
		return fmt.Errorf("%s exists and is not a link to %s; pill will not overwrite it", link, p.File)
	}
	return os.Symlink(p.File, link)
}

// pullFile downloads one GGUF named by ref (when it is not already present)
// and records where it came from. quant is the quantisation to record.
func (a *App) pullFile(ctx context.Context, snap *snapshot, ref hf.Ref, quant string) (hf.File, string, string, error) {
	repo := ref.Repo
	// Refuse before any network call: a model must never be pulled unscanned.
	tool, err := a.radar()
	if err != nil {
		return hf.File{}, "", "", err
	}
	client := hf.NewClient()
	a.printer.Progress("looking up %s on Hugging Face...", repo)
	files, err := client.ListFiles(ctx, repo)
	if err != nil {
		return hf.File{}, "", "", hfFailure(err)
	}
	file, err := hf.FindFile(files, ref)
	if err != nil {
		return hf.File{}, "", "", output.Fail([]string{"check the name on https://huggingface.co/" + repo}, "%v", err)
	}

	// Files live in one flat directory under their base name, so two
	// repositories can offer the same name. Never reuse or overwrite a file
	// that came from somewhere else: that would register one repository's
	// bytes as another's, or replace weights an existing model is using.
	// Hold a per-file lock from the check to the record: otherwise two pulls of
	// the same name from different repositories could both pass the check and
	// the second would rename over the first's bytes.
	unlockFile, err := config.LockFileName(ctx, a.paths, file.Name())
	if err != nil {
		return hf.File{}, "", "", output.Fail(nil, "%v", err)
	}
	defer unlockFile()
	// Read what is recorded now, not what was loaded before the lock.
	current, err := config.LoadResults(a.paths)
	if err != nil {
		return hf.File{}, "", "", output.Fail(nil, "%v", err)
	}
	dest := filepath.Join(a.settings.ModelsDir, file.Name())
	rec, recorded := current.Files[file.Name()]
	if recorded && rec.Repo != "" && !strings.EqualFold(rec.Repo, repo) {
		return hf.File{}, "", "", nameClash(a, file.Name(), repo, rec.Repo)
	}
	// The same repository can hold two folders with one file name.
	if recorded && rec.Path != "" && rec.Path != file.Path {
		return hf.File{}, "", "", nameClash(a, file.Name(), repo, repo+"/"+rec.Path)
	}
	status, sum := "downloaded", ""
	st, statErr := os.Stat(dest)
	switch {
	case statErr == nil && st.Size() == file.Size:
		status, sum = "already present", file.SHA256 // size matches; pull does not re-hash 13 GB on every run
		if !recorded && file.SHA256 != "" {
			// A file nobody recorded (copied in by hand): prove it is this one once.
			a.printer.Progress("checking %s against Hugging Face's sha256...", file.Name())
			if local, err := hf.HashFile(dest); err != nil {
				return hf.File{}, "", "", output.Fail(nil, "%v", err)
			} else if !strings.EqualFold(local, file.SHA256) {
				return hf.File{}, "", "", nameClash(a, file.Name(), repo, "an unknown source")
			}
		}
	case statErr == nil && !recorded:
		// Same name, different size, and pill never downloaded it: do not guess.
		return hf.File{}, "", "", nameClash(a, file.Name(), repo, "an unknown source")
	default:
		// Remote scan first: it reads a few MB over HTTP ranges, so a flagged file is never
		// downloaded. If it cannot run, the full scan after the download decides.
		if err := a.remoteScan(ctx, tool, client, repo, file); err != nil {
			return hf.File{}, "", "", err
		}
		a.printer.Progress("downloading %s (%s)", file.Name(), humanBytes(file.Size))
		var err error
		sum, err = client.Download(ctx, repo, file, a.settings.ModelsDir, a.downloadProgress(file.Name()))
		if err != nil {
			return hf.File{}, "", "", hfFailure(err)
		}
	}
	// Full scan of the bytes on disk. A file pill just downloaded that is flagged is deleted;
	// any other file is only blocked, since pill did not put it there.
	hashed := ""
	if status == "downloaded" {
		hashed = sum // Download verified it; for an existing file the scan hashes the bytes itself
	}
	destInfo, err := os.Stat(dest)
	if err != nil {
		return hf.File{}, "", "", output.Fail(nil, "%v", err)
	}
	scanRec, scanErr := a.verdictFor(ctx, tool, dest, hashed, current.Scans[file.Name()], destInfo, false)
	if scanErr != nil {
		return hf.File{}, "", "", scanErr
	}
	blocked := !config.ScanUsable(config.ScanState(scanRec, destInfo))
	if blocked && status == "downloaded" && scanRec.Verdict != scan.VerdictError {
		if err := os.Remove(dest); err != nil {
			return hf.File{}, "", "", output.Fail(nil, "cannot delete %s: %v", dest, err)
		}
		return hf.File{}, "", "", blockedError(flagged{File: file.Name(), Repo: repo, Path: file.Path, Rec: scanRec, Action: "was deleted",
			Retry: "pill pull " + repo + "/" + file.Path + " --allow-suspicious"})
	}
	// Record where the file came from, against the current state on disk.
	err = a.reg.UpdateResults(ctx, func(res *config.Results) error {
		cur, ok := res.Files[file.Name()]
		if ok && cur.Repo != "" && !strings.EqualFold(cur.Repo, repo) {
			return nameClash(a, file.Name(), repo, cur.Repo)
		}
		if ok && cur.Path != "" && cur.Path != file.Path {
			return nameClash(a, file.Name(), repo, repo+"/"+cur.Path)
		}
		// A quantisation is only worth recording when it is one: a model made
		// from a bare file name carries the file stem in its Quant field.
		if strings.EqualFold(quant, strings.TrimSuffix(file.Name(), filepath.Ext(file.Name()))) {
			quant = ""
		}
		if quant == "" && ok && strings.EqualFold(cur.Repo, repo) {
			quant = cur.Quant // pulling by file name must not forget a known quantisation
		}
		res.Files[file.Name()] = config.FileInfo{Repo: repo, Path: file.Path, Quant: quant, Size: file.Size, SHA256: sum}
		res.Scans[file.Name()] = scanRec
		return nil
	})
	if err != nil {
		return hf.File{}, "", "", err
	}
	if cur, err := config.LoadResults(a.paths); err == nil {
		snap.Results.Files[file.Name()] = cur.Files[file.Name()] // keep the caller's snapshot in step
		snap.Results.Scans[file.Name()] = cur.Scans[file.Name()]
	}
	if blocked {
		return hf.File{}, "", "", blockedError(flagged{File: file.Name(), Repo: repo, Path: file.Path, Rec: scanRec, Action: "is blocked",
			Retry: "pill pull " + repo + "/" + file.Path + " --allow-suspicious"})
	}
	return file, status, sum, nil
}

// remoteScan scans a file on Hugging Face before it is downloaded. It fails only for a
// flagged file; a scan that cannot run (offline, gated, an unsupported layout) is skipped.
func (a *App) remoteScan(ctx context.Context, tool scan.Tool, client *hf.Client, repo string, file hf.File) error {
	a.printer.Progress("scanning %s on Hugging Face before downloading...", file.Name())
	rep, err := tool.Run(ctx, client.BlobURL(repo, file.Path))
	if ctx.Err() != nil {
		return output.Fail([]string{"run the same command again"}, "interrupted")
	}
	if err != nil || !rep.Flagged() {
		return nil
	}
	if rep.Verdict == scan.VerdictSuspicious && a.allowSuspicious {
		return nil // the full scan after the download records the choice
	}
	rec := &config.ScanRecord{Verdict: rep.Verdict, Radar: rep.Version, SHA256: file.SHA256}
	for _, f := range rep.Findings {
		rec.Findings = append(rec.Findings, f.String())
	}
	return blockedError(flagged{File: file.Name(), Repo: repo, Path: file.Path, Rec: rec, Action: "was not downloaded",
		Retry: "pill pull " + repo + "/" + file.Path + " --allow-suspicious"})
}

// verdictFor returns the verdict for the file at path, the one rule pull, pill scan and
// the scan before use share. A standing verdict is reused when the file is already usable
// or was flagged by the installed gguf-radar (scanning again would give the same answer);
// anything else, or fresh true, gets a full scan. A verdict stands only for the bytes it
// was given, so a fresh download (knownSum is its sha256) must match it. A person's allow
// carries over to a new scan of the same bytes that is still SUSPICIOUS.
func (a *App) verdictFor(ctx context.Context, tool scan.Tool, path, knownSum string, prev *config.ScanRecord, fi os.FileInfo, fresh bool) (*config.ScanRecord, error) {
	version, err := tool.Version(ctx)
	if err != nil {
		return nil, output.Fail(nil, "%v", err)
	}
	state := config.ScanState(prev, fi)
	if knownSum != "" && prev != nil && prev.SHA256 != knownSum {
		state = config.ScanUnscanned
	}
	switch {
	case fresh:
	case config.ScanUsable(state):
		return prev, nil
	case (state == config.ScanMalicious || state == config.ScanSuspicious) && prev.Radar == version:
		if state == config.ScanSuspicious && a.allowSuspicious {
			allowed := *prev
			allowed.Allowed = true
			return &allowed, nil
		}
		return prev, nil
	}
	rec, err := a.scanFile(ctx, tool, path, knownSum)
	if err != nil {
		return nil, err
	}
	if prev != nil && prev.Allowed && rec.Verdict == scan.VerdictSuspicious && prev.SHA256 == rec.SHA256 {
		rec.Allowed = true
	}
	return rec, nil
}

// nameClash reports a file-name collision between repositories.
func nameClash(a *App, name, wantRepo, haveFrom string) error {
	return output.Fail([]string{
		"remove the existing file first if you no longer need it: pill rm <name>",
		"or download it under a different name from the Hugging Face page",
	}, "%s in %s is from %s, not %s; pill will not reuse or overwrite it", name, a.settings.ModelsDir, haveFrom, wantRepo)
}

// hfFailure turns download errors into pill errors with a useful next step.
func hfFailure(err error) error {
	var auth *hf.AuthError
	switch {
	case errors.As(err, &auth):
		return output.Fail([]string{
			"gated or private repo? set HF_TOKEN in your environment (pill never stores it)",
			"check the repo name on https://huggingface.co",
		}, "%v", err)
	case hf.IsChecksumError(err):
		return output.Fail([]string{"run the same pill pull again to retry from scratch"}, "%v", err)
	}
	return output.Fail([]string{"check your network connection and run the same command again; downloads resume"}, "%v", err)
}
