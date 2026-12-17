package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/testutil"
)

// Intent (captain, PILL-262 plan, part catalog-split-gguf): pill pull downloads every part
// of a split GGUF and checks each part's sha256; the gguf-radar gate scans every part;
// pill ls shows the parts as one model; pill rm removes every part but keeps one that
// another registration still uses (the IQ3_XXS and IQ3_S builds share one n-gram table).
// The catalog's qwen4-xxs-mtp entry is the real split model: its second part lives in the
// repository's ngram/ folder and llama-server finds it under the -00002-of-00002 name.

const (
	splitRepo    = "ISTA-DASLab/Qwen4-35B-A3B-GSQ-RCO-GGUF"
	splitFirst   = "Qwen4-35B-A3B-GSQ-RCO-IQ3_XXS-00001-of-00002.gguf"
	splitLinkXXS = "Qwen4-35B-A3B-GSQ-RCO-IQ3_XXS-00002-of-00002.gguf"
	splitLinkS   = "Qwen4-35B-A3B-GSQ-RCO-IQ3_S-00002-of-00002.gguf"
	splitNgram   = "Qwen4-35B-A3B-ngram-BF16.gguf"
	splitModel   = "qwen4-gsq-mtp-iq3xxs-64k"
)

func splitHub(t *testing.T, ngram string) *testutil.Hub {
	t.Helper()
	return testutil.NewHub(t, map[string]map[string][]byte{splitRepo: {
		splitFirst:            []byte("first shard with the mtp head"),
		"ngram/" + splitNgram: []byte(ngram),
	}})
}

func TestPullDownloadsEverySplitPartChecksItsSha256AndScansIt(t *testing.T) {
	e := newEnv(t)
	hub := splitHub(t, "ngram table")
	e.run("pull", "qwen4-xxs-mtp").ok(t)

	for _, name := range []string{splitFirst, splitNgram} {
		if !e.onDisk(name) {
			t.Errorf("%s is not in the models directory", name)
		}
	}
	if dest, err := os.Readlink(filepath.Join(e.modelsDir(), splitLinkXXS)); err != nil || dest != splitNgram {
		t.Errorf("llama-server looks for part 2 by its -00002-of-00002 name, which must link to the stored table: %q, %v", dest, err)
	}
	res := e.results()
	sum := sha256.Sum256([]byte("ngram table"))
	if got := res.Files[splitNgram].SHA256; got != hex.EncodeToString(sum[:]) {
		t.Errorf("part 2's sha256 is recorded from the verified download: %q", got)
	}
	for _, name := range []string{splitFirst, splitNgram} {
		if rec := res.Scans[name]; rec == nil || rec.Verdict != "CLEAN" {
			t.Errorf("%s must carry a full-scan verdict: %+v", name, rec)
		}
	}
	// A remote scan before each download and a full scan after, part by part.
	dir := e.modelsDir()
	wantTargets := []string{hub.URL + "/" + splitRepo + "/blob/main/" + splitFirst, filepath.Join(dir, splitFirst),
		hub.URL + "/" + splitRepo + "/blob/main/ngram/" + splitNgram, filepath.Join(dir, splitNgram)}
	if got := e.radarTargets(); strings.Join(got, "\n") != strings.Join(wantTargets, "\n") {
		t.Errorf("want a remote then a full scan of each part, in order:\n got %v\nwant %v", got, wantTargets)
	}
	if hub.Hits("/resolve/") != 2 {
		t.Errorf("each part downloads once, got %d", hub.Hits("/resolve/"))
	}
}

func TestPullBlocksTheWholeModelWhenOnlyTheSecondPartIsFlagged(t *testing.T) {
	e := newEnv(t)
	splitHub(t, "ngram table RADAR:MALICIOUS")
	e.run("pull", "qwen4-xxs-mtp").fails(t, 1, "gguf-radar found MALICIOUS "+splitNgram)
	if e.onDisk(splitNgram) {
		t.Error("the flagged part must be deleted")
	}
}

// Intent: the gate reads every part. With the first part clean and only the second flagged,
// a model whose files are all in place stays blocked, and out of the router.
func TestAFlaggedSecondPartBlocksARegisteredSplitModel(t *testing.T) {
	e := newEnv(t)
	e.gguf(splitFirst)
	e.unscannedGguf(splitNgram)
	if err := os.Symlink(splitNgram, filepath.Join(e.modelsDir(), splitLinkXXS)); err != nil {
		t.Fatal(err)
	}
	e.setScan(splitNgram, "MALICIOUS")
	e.run("add", "qwen4-xxs-mtp", "--unverified").fails(t, 1, "gguf-radar found MALICIOUS")
	if ini, _ := os.ReadFile(filepath.Join(e.dir, "pill", "models.ini")); strings.Contains(string(ini), splitFirst) {
		t.Errorf("a model with a flagged part stays out of the router:\n%s", ini)
	}
}

func TestLsShowsSplitPartsAsOneModel(t *testing.T) {
	e := newEnv(t)
	splitHub(t, "ngram table")
	e.run("pull", "qwen4-xxs-mtp").ok(t)

	rows := func() []string {
		var out []string
		for _, l := range strings.Split(e.run("ls").ok(t).out, "\n") {
			if strings.Contains(strings.ToLower(l), "qwen4") || strings.Contains(l, "ngram") {
				out = append(out, strings.TrimSpace(l))
			}
		}
		return out
	}
	want := splitModel + ",unverified,"
	if got := rows(); len(got) != 1 || !strings.HasPrefix(got[0], want) {
		t.Errorf("a pulled split model is one row, got %q", got)
	}
	e.run("add", "qwen4-xxs-mtp", "--unverified").ok(t)
	if got := rows(); len(got) != 1 || !strings.HasPrefix(got[0], splitModel+",unverified,") {
		t.Errorf("a registered split model is one row, got %q", got)
	}
}

// addSharingBuild registers a second build (IQ3_S) whose part 2 is the same n-gram table.
func (e *env) addSharingBuild(t *testing.T) {
	t.Helper()
	e.unscannedGguf("Qwen4-35B-A3B-GSQ-RCO-IQ3_S-00001-of-00002.gguf")
	e.setScan("Qwen4-35B-A3B-GSQ-RCO-IQ3_S-00001-of-00002.gguf", "CLEAN")
	if err := os.Symlink(splitNgram, filepath.Join(e.modelsDir(), splitLinkS)); err != nil {
		t.Fatal(err)
	}
	p, err := config.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	mf, err := config.LoadModels(p)
	if err != nil {
		t.Fatal(err)
	}
	mf.Upsert(config.Model{Name: "qwen4-gsq-iq3s-high-64k", Repo: splitRepo, File: "Qwen4-35B-A3B-GSQ-RCO-IQ3_S-00001-of-00002.gguf",
		Ctx: 65536, MaxTokens: 8192, Parts: []config.Part{{Path: "ngram/" + splitNgram, As: splitLinkS}}})
	if err := config.SaveModels(p, mf); err != nil {
		t.Fatal(err)
	}
}

func TestRmRemovesEveryPartButKeepsOneAnotherBuildUses(t *testing.T) {
	e := newEnv(t)
	splitHub(t, "ngram table")
	e.run("pull", "qwen4-xxs-mtp").ok(t)
	e.run("add", "qwen4-xxs-mtp", "--unverified").ok(t)
	e.addSharingBuild(t)

	r := e.run("rm", splitModel).ok(t)
	r.has(t, "kept "+splitNgram)
	if e.onDisk(splitFirst) || e.onDisk(splitLinkXXS) {
		t.Error("the model's own first part and its link go with it")
	}
	if !e.onDisk(splitNgram) || !e.onDisk(splitLinkS) {
		t.Error("the n-gram table stays while the IQ3_S build still uses it")
	}

	e.run("rm", "qwen4-gsq-iq3s-high-64k").ok(t)
	if e.onDisk(splitNgram) {
		t.Error("the last build to use the n-gram table takes it with it")
	}
	if _, ok := e.results().Files[splitNgram]; ok {
		t.Error("the download record goes with the file")
	}
}

func TestRmOfAPulledSplitModelRemovesItsParts(t *testing.T) {
	e := newEnv(t)
	splitHub(t, "ngram table")
	e.run("pull", "qwen4-xxs-mtp").ok(t)
	e.run("rm", splitModel).ok(t)
	for _, name := range []string{splitFirst, splitNgram, splitLinkXXS} {
		if _, err := os.Lstat(filepath.Join(e.modelsDir(), name)); err == nil {
			t.Errorf("%s is still there", name)
		}
	}
}

// Intent: a split GGUF whose shards follow the usual -0000N-of-0000M naming downloads whole
// from a quantisation reference, with no catalog entry; a repository that lacks a shard
// fails before the first (large) one is downloaded.
func TestPullByQuantisationFetchesEveryNamedShard(t *testing.T) {
	e := newEnv(t)
	hub := testutil.NewHub(t, map[string]map[string][]byte{
		"a/x": {"m-Q6_K-00001-of-00002.gguf": []byte("one"), "m-Q6_K-00002-of-00002.gguf": []byte("two")},
		"a/y": {"m-Q6_K-00001-of-00002.gguf": []byte("one")},
	})
	e.run("pull", "hf.co/a/y:Q6_K").fails(t, 1, "m-Q6_K-00002-of-00002.gguf is part of m-Q6_K-00001-of-00002.gguf but is not in the repository")
	if hub.Hits("/resolve/") != 0 {
		t.Error("nothing downloads when a shard is missing")
	}
	e.run("pull", "hf.co/a/x:Q6_K").ok(t)
	for _, name := range []string{"m-Q6_K-00001-of-00002.gguf", "m-Q6_K-00002-of-00002.gguf"} {
		if rec := e.results().Scans[name]; rec == nil || rec.Verdict != "CLEAN" {
			t.Errorf("%s is scanned: %+v", name, rec)
		}
	}
}
