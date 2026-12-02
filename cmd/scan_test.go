package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/testutil"
)

// Intent (captain, PILL-181 plan): every GGUF pill uses is scanned with
// gguf-radar on Hugging Face before download and in full after; a flagged file
// is blocked; the message tells the person to report the model to Hugging Face.
// A fake gguf-radar (internal/testutil/radar.go) stands in for the real one.

const scanRepo = "a/x"

func scanHub(t *testing.T, content string) *testutil.Hub {
	t.Helper()
	return testutil.NewHub(t, map[string]map[string][]byte{scanRepo: {"model-Q4_K_M.gguf": []byte(content)}})
}

func (e *env) results() *config.Results {
	e.t.Helper()
	p, err := config.Resolve()
	if err != nil {
		e.t.Fatal(err)
	}
	res, err := config.LoadResults(p)
	if err != nil {
		e.t.Fatal(err)
	}
	return res
}

func (e *env) radarTargets() []string {
	e.t.Helper()
	data, _ := os.ReadFile(e.fakes.RadarLog)
	return strings.Fields(string(data))
}

func (r result) has(t *testing.T, want string) {
	t.Helper()
	if !strings.Contains(r.out+r.err, want) {
		t.Errorf("output lacks %q:\n%s%s", want, r.out, r.err)
	}
}

func (e *env) onDisk(name string) bool {
	_, err := os.Stat(filepath.Join(e.modelsDir(), name))
	return err == nil
}

func TestPullScansOnHuggingFaceThenInFullAndRecordsTheVerdict(t *testing.T) {
	e := newEnv(t)
	hub := scanHub(t, "clean-weights")
	r := e.run("pull", "a/x/model-Q4_K_M.gguf").ok(t)
	if !strings.Contains(r.out, "scan: clean") {
		t.Errorf("pull must report the verdict:\n%s", r.out)
	}
	targets := e.radarTargets()
	if len(targets) != 2 || !strings.HasPrefix(targets[0], hub.URL+"/a/x/blob/main/") || targets[1] != filepath.Join(e.modelsDir(), "model-Q4_K_M.gguf") {
		t.Errorf("want a remote scan, then a full scan of the downloaded file; got %v", targets)
	}
	sum := sha256.Sum256([]byte("clean-weights"))
	rec := e.results().Scans["model-Q4_K_M.gguf"]
	if rec == nil || rec.Verdict != "CLEAN" || rec.Radar != "0.1.7" || rec.SHA256 != hex.EncodeToString(sum[:]) || rec.Size != int64(len("clean-weights")) {
		t.Errorf("results.json must record verdict, gguf-radar version and sha256 of the scanned bytes: %+v", rec)
	}
}

func TestPullDownloadsNothingWhenTheRemoteScanFlagsIt(t *testing.T) {
	e := newEnv(t)
	hub := scanHub(t, "weights")
	t.Setenv("PILL_FAKE_RADAR_REMOTE", "MALICIOUS")
	r := e.run("pull", "a/x/model-Q4_K_M.gguf")
	r.fails(t, 1, "gguf-radar found MALICIOUS")
	if hub.Hits("/resolve/") != 0 || e.onDisk("model-Q4_K_M.gguf") {
		t.Errorf("a flagged file must not be downloaded (resolve hits: %d)", hub.Hits("/resolve/"))
	}
	// The agent output carries the same content as the human one: error, findings, help, report.
	for _, want := range []string{"error: ", "findings[", "[CRITICAL] conditional_remote_payload_download", "help[1]: ", "no override",
		"Report the repository > Other", "safety@huggingface.co", "report: ", "repository: https://huggingface.co/a/x", "verdict: MALICIOUS", "gguf-radar: 0.1.7"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("agent output lacks %q:\n%s", want, r.out)
		}
	}
	// MALICIOUS has no override.
	e.run("pull", "a/x/model-Q4_K_M.gguf", "--allow-suspicious").fails(t, 1, "no override")
	if hub.Hits("/resolve/") != 0 {
		t.Error("--allow-suspicious must not download a MALICIOUS file")
	}
}

func TestPullDeletesAFileTheFullScanFlags(t *testing.T) {
	e := newEnv(t)
	scanHub(t, "weights RADAR:MALICIOUS")
	e.run("pull", "a/x/model-Q4_K_M.gguf").fails(t, 1, "was deleted")
	if e.onDisk("model-Q4_K_M.gguf") {
		t.Error("the file pill just downloaded must be deleted")
	}
	if res := e.results(); res.Scans["model-Q4_K_M.gguf"] != nil || len(res.Files) != 0 {
		t.Errorf("a deleted file leaves no record: %+v", res)
	}
}

func TestSuspiciousFileIsBlockedUntilAPersonAllowsIt(t *testing.T) {
	e := newEnv(t)
	scanHub(t, "weights RADAR:SUSPICIOUS")
	r := e.run("pull", "a/x/model-Q4_K_M.gguf")
	r.fails(t, 1, "--allow-suspicious")
	if !strings.Contains(r.out, "safety@huggingface.co") || e.onDisk("model-Q4_K_M.gguf") {
		t.Errorf("a suspicious message asks for a report too, and the file is deleted:\n%s", r.out)
	}
	e.run("pull", "a/x/model-Q4_K_M.gguf", "--allow-suspicious").ok(t)
	if rec := e.results().Scans["model-Q4_K_M.gguf"]; rec == nil || rec.Verdict != "SUSPICIOUS" || !rec.Allowed {
		t.Errorf("the person's choice is recorded: %+v", rec)
	}
	e.run("add", "a/x/model-Q4_K_M.gguf", "--unverified").ok(t)
	if ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini")); !strings.Contains(string(ini), "model-Q4_K_M.gguf") {
		t.Errorf("an allowed file is served:\n%s", ini)
	}
}

func TestPullFallsBackToTheFullScanWhenTheRemoteScanCannotRun(t *testing.T) {
	e := newEnv(t)
	scanHub(t, "weights")
	t.Setenv("PILL_FAKE_RADAR_REMOTE", "unreachable")
	e.run("pull", "a/x/model-Q4_K_M.gguf").ok(t)
	if rec := e.results().Scans["model-Q4_K_M.gguf"]; rec == nil || rec.Verdict != "CLEAN" {
		t.Errorf("the full scan decides: %+v", rec)
	}
}

func TestFailedFullScanKeepsTheFileBlockedUntilPillScanSucceeds(t *testing.T) {
	e := newEnv(t)
	scanHub(t, "weights")
	t.Setenv("PILL_FAKE_RADAR_LOCAL", "crash")
	e.run("pull", "a/x/model-Q4_K_M.gguf").fails(t, 1, "stays blocked until pill scan succeeds")
	if !e.onDisk("model-Q4_K_M.gguf") {
		t.Error("an unfinished scan says nothing against the file: it is kept")
	}
	e.run("add", "a/x/model-Q4_K_M.gguf", "--unverified").fails(t, 1, "stays blocked until pill scan succeeds")
	if ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini")); strings.Contains(string(ini), "model-Q4_K_M.gguf") {
		t.Errorf("a blocked file must stay out of models.ini:\n%s", ini)
	}
	t.Setenv("PILL_FAKE_RADAR_LOCAL", "")
	e.run("scan", "a/x/model-Q4_K_M.gguf").ok(t)
	if rec := e.results().Scans["model-Q4_K_M.gguf"]; rec == nil || rec.Verdict != "CLEAN" {
		t.Fatalf("pill scan must record the cleared verdict itself: %+v", rec)
	}
	e.run("add", "a/x/model-Q4_K_M.gguf", "--unverified").ok(t)
	if ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini")); !strings.Contains(string(ini), "model-Q4_K_M.gguf") {
		t.Errorf("a clean scan releases the model:\n%s", ini)
	}
}

func TestPullRefusesWithoutGgufRadar(t *testing.T) {
	e := newEnv(t)
	hub := scanHub(t, "weights")
	t.Setenv("PILL_GGUF_RADAR", "")
	t.Setenv("PATH", t.TempDir())
	e.run("pull", "a/x/model-Q4_K_M.gguf").fails(t, 1, "pipx install gguf-radar")
	if len(hub.Requests) != 0 {
		t.Errorf("pull must refuse before any network call: %v", hub.Requests)
	}
	e.run("doctor").ok(t).has(t, "pipx install gguf-radar")
}

// Intent (PILL-181 plan, item 4): a file with no verdict gets its full scan before its next
// use, and is never deleted; a flagged one is refused, not registered.
func TestAddScansAnUnscannedFileBeforeRegisteringIt(t *testing.T) {
	e := newEnv(t)
	e.unscannedGguf(gemmaFile)
	e.run("ls").ok(t).has(t, "blocked (unscanned)")
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").ok(t)
	if rec := e.results().Scans[gemmaFile]; rec == nil || rec.Verdict != "CLEAN" {
		t.Errorf("add must scan the file first: %+v", rec)
	}
	if ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini")); !strings.Contains(string(ini), gemmaFile) {
		t.Errorf("a cleared file is served:\n%s", ini)
	}
	if prov, _ := os.ReadFile(e.piModels()); !strings.Contains(string(prov), "gemma4-26b-iq4xs-64k") {
		t.Errorf("a cleared file is offered to Pi:\n%s", prov)
	}
}

func TestAddRefusesAFlaggedFileAndKeepsItOnDisk(t *testing.T) {
	e := newEnv(t)
	e.unscannedGguf(gemmaFile)
	if err := os.WriteFile(filepath.Join(e.modelsDir(), gemmaFile), []byte("RADAR:SUSPICIOUS"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").fails(t, 1, "gguf-radar found SUSPICIOUS")
	if !e.onDisk(gemmaFile) {
		t.Error("pill did not download this file, so it must never delete it")
	}
	e.run("ls").ok(t).has(t, "blocked (suspicious)")
}

// pill and pill pi refuse a flagged model before starting anything.
func TestPiRefusesAModelWhoseFileIsFlagged(t *testing.T) {
	e := newEnv(t)
	e.register()
	e.setScan(gemmaFile, "SUSPICIOUS")
	e.run("pi").fails(t, 1, "gguf-radar found SUSPICIOUS")
}

// pill pi scans a registered model whose file has no verdict, then starts Pi.
func TestPiScansAnUnscannedModelThenStartsIt(t *testing.T) {
	e := newEnv(t)
	e.register()
	res := e.results()
	delete(res.Scans, gemmaFile)
	p, _ := config.Resolve()
	if err := config.SaveResults(p, res); err != nil {
		t.Fatal(err)
	}
	self, _ := os.Executable()
	cmd := exec.Command(self, "pi") // pill replaces itself with Pi, so it runs as its own process
	cmd.Env = append(os.Environ(), "PILL_TEST_AS_PILL=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pill pi: %v\n%s", err, out)
	}
	if rec := e.results().Scans[gemmaFile]; rec == nil || rec.Verdict != "CLEAN" {
		t.Errorf("pill pi must scan first: %+v", rec)
	}
	if !strings.Contains(readOrEmpty(e.fakes.PiLog), "--model pill/gemma4-26b-iq4xs-64k") {
		t.Errorf("Pi was not started:\n%s", readOrEmpty(e.fakes.PiLog))
	}
}

func TestScanKeepsAMaliciousFileOnDiskButBlocked(t *testing.T) {
	e := newEnv(t)
	e.unscannedGguf(gemmaFile)
	if err := os.WriteFile(filepath.Join(e.modelsDir(), gemmaFile), []byte("RADAR:MALICIOUS"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.run("scan", gemmaFile).fails(t, 1, "gguf-radar found MALICIOUS")
	if !e.onDisk(gemmaFile) {
		t.Error("pill did not download this file, so it must never delete it")
	}
	e.run("scan", gemmaFile, "--allow-suspicious").fails(t, 1, "no override")
	if rec := e.results().Scans[gemmaFile]; rec == nil || rec.Allowed {
		t.Errorf("MALICIOUS can never be allowed: %+v", rec)
	}
}

// Intent (PILL-181 plan, item 5): blocked files are scanned again when
// gguf-radar updates, and not before, since the same tool gives the same answer.
func TestFlaggedFileIsScannedAgainOnlyAfterGgufRadarUpdates(t *testing.T) {
	e := newEnv(t)
	e.unscannedGguf(gemmaFile)
	e.setScanWith(gemmaFile, "SUSPICIOUS", "0.1.7")
	e.run("scan", gemmaFile).fails(t, 1, "gguf-radar found SUSPICIOUS")
	if n := len(e.radarTargets()); n != 0 {
		t.Errorf("the same gguf-radar version would give the same answer; scanned %d times", n)
	}
	t.Setenv("PILL_FAKE_RADAR_VERSION", "0.2.0")
	e.run("scan", gemmaFile).ok(t)
	if rec := e.results().Scans[gemmaFile]; rec == nil || rec.Verdict != "CLEAN" || rec.Radar != "0.2.0" {
		t.Errorf("an updated gguf-radar clears the file: %+v", rec)
	}
}

// Intent: the drafter is part of the model, so a flagged drafter blocks the model even
// when its weights are clean.
func TestAFlaggedDrafterBlocksTheModel(t *testing.T) {
	e := newEnv(t)
	e.gguf(minicpmFile)
	e.unscannedGguf(dsparkDrafts)
	if err := os.WriteFile(filepath.Join(e.modelsDir(), dsparkDrafts), []byte("RADAR:MALICIOUS"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.run("add", "minicpm", "--unverified").fails(t, 1, "gguf-radar found MALICIOUS")
	if ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini")); strings.Contains(string(ini), minicpmFile) {
		t.Errorf("the model must stay out of the router:\n%s", ini)
	}
}

func TestPullScansTheDrafterToo(t *testing.T) {
	e := newEnv(t)
	testutil.NewHub(t, map[string]map[string][]byte{
		minicpmRepo: {minicpmFile: []byte("weights")},
		dsparkRepo:  {dsparkDrafts: []byte("drafter RADAR:MALICIOUS")},
	})
	e.run("pull", "minicpm").fails(t, 1, "gguf-radar found MALICIOUS "+dsparkDrafts+" from "+dsparkRepo)
	if e.onDisk(dsparkDrafts) {
		t.Error("a flagged drafter is deleted")
	}
}

// Intent: a stored verdict describes the bytes that were scanned. A file deleted by hand and
// downloaded again with the same size but other content must be scanned in full.
func TestADownloadWithOtherBytesOfTheSameSizeIsScannedAgain(t *testing.T) {
	e := newEnv(t)
	hub := scanHub(t, "AAAAAAAAAAAAAAAA")
	e.run("pull", "a/x/model-Q4_K_M.gguf").ok(t)
	if err := os.Remove(filepath.Join(e.modelsDir(), "model-Q4_K_M.gguf")); err != nil {
		t.Fatal(err)
	}
	hub.Repos[scanRepo]["model-Q4_K_M.gguf"] = []byte("RADAR:MALICIOUS!")
	e.run("pull", "a/x/model-Q4_K_M.gguf").fails(t, 1, "gguf-radar found MALICIOUS")
	if e.onDisk("model-Q4_K_M.gguf") {
		t.Error("the new, flagged bytes must be deleted")
	}
}

// Intent (review decision): a cleared file replaced in place by other bytes of the same size
// is not trusted on its old verdict; hashing on every launch is too slow for multi-GB files,
// so the record keeps size, mtime and inode and the file is scanned again when they differ.
func TestACleanFileReplacedBySameSizeBytesIsScannedBeforeUse(t *testing.T) {
	e := newEnv(t)
	e.gguf(gemmaFile)
	path := filepath.Join(e.modelsDir(), gemmaFile)
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	flagged := append([]byte("RADAR:MALICIOUS"), make([]byte, len(old)-len("RADAR:MALICIOUS"))...)
	if len(flagged) != len(old) {
		t.Fatalf("test setup: sizes differ %d vs %d", len(flagged), len(old))
	}
	if err := os.WriteFile(path, flagged, 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	e.run("add", "gemma4-26b-iq4xs-64k", "--unverified").fails(t, 1, "gguf-radar found MALICIOUS")
	if rec := e.results().Scans[gemmaFile]; rec == nil || rec.Verdict != "MALICIOUS" {
		t.Errorf("the replacement must be scanned and recorded: %+v", rec)
	}
}

// Intent (review): --allow-suspicious without a model name would allow every flagged file in
// the folder after showing one file's findings; a person allows one file after reading it.
func TestAllowSuspiciousNeedsAModelName(t *testing.T) {
	e := newEnv(t)
	e.unscannedGguf(gemmaFile)
	e.run("scan", "--allow-suspicious").fails(t, 2, "needs a model name")
}

// Intent (review): a person's allow survives a rescan of the same bytes that is still SUSPICIOUS.
func TestAnAllowSurvivesARescanOfTheSameBytes(t *testing.T) {
	e := newEnv(t)
	e.unscannedGguf(gemmaFile)
	content := []byte("RADAR:SUSPICIOUS")
	if err := os.WriteFile(filepath.Join(e.modelsDir(), gemmaFile), content, 0o644); err != nil {
		t.Fatal(err)
	}
	e.run("scan", gemmaFile, "--allow-suspicious").ok(t)
	t.Setenv("PILL_FAKE_RADAR_VERSION", "0.2.0")
	e.run("scan", gemmaFile, "--rescan").ok(t)
	if rec := e.results().Scans[gemmaFile]; rec == nil || rec.Radar != "0.2.0" || !rec.Allowed {
		t.Errorf("the rescan must keep the person's allow: %+v", rec)
	}
}

// Intent (review): a router holding a model keeps its old models.ini, so pill scan says so
// when it blocks a model that router may still serve.
func TestScanSaysWhenARunningRouterStillServesABlockedModel(t *testing.T) {
	e := newEnv(t)
	e.register()
	e.run("serve").ok(t)
	e.chat("gemma4-26b-iq4xs-64k")
	if err := os.WriteFile(filepath.Join(e.modelsDir(), gemmaFile), []byte("RADAR:MALICIOUS"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.run("scan", gemmaFile).fails(t, 1, "pill stop --all")
}

// Intent (review): the report names a revision only when it names a repository.
func TestReportOmitsTheRevisionForAFileWithNoKnownRepository(t *testing.T) {
	e := newEnv(t)
	e.unscannedGguf(gemmaFile)
	if err := os.WriteFile(filepath.Join(e.modelsDir(), gemmaFile), []byte("RADAR:MALICIOUS"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := e.run("scan", gemmaFile)
	r.fails(t, 1, "report: ")
	if strings.Contains(r.out, "revision:") || strings.Contains(r.out, "repository:") {
		t.Errorf("no repository is known:\n%s", r.out)
	}
}
