package bench

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/marcellovictorino/pill/internal/config"
)

// A series is a benchmark taken one run per command (pill bench run
// --one-run), so a job queue that reserves the machine per command lets other
// work in between runs. The runs done so far wait in series.json; the last run
// replaces it with result.json, the same record Run writes.
const seriesFile = "series.json"

// Series is an unfinished one-run-per-command benchmark.
type Series struct {
	Model  config.Model  `json:"model"`
	Runs   int           `json:"runs"`
	Result config.Result `json:"result"` // Passed is not judged until the last run
}

// Measures reports whether the series measures what p would on env: the same
// model settings, run count, limits and software versions. Only then may its
// runs be judged with p's.
func (s Series) Measures(p Plan, env config.Environment) bool {
	// Compared as JSON because that is how the series was saved: a preset
	// number read from models.toml is an int64, but a float64 once read back.
	saved, err1 := json.Marshal(s.Model)
	cur, err2 := json.Marshal(p.Model)
	return err1 == nil && err2 == nil && string(saved) == string(cur) &&
		s.Runs == p.Runs && s.Result.Env == env && s.Result.Thresholds == ResolveThresholds(p.Model, p.Thresholds)
}

// LatestSeries finds the newest unfinished series of the named model under
// benchDir. Directory names start with a UTC timestamp, so the last in name
// order is the newest.
func LatestSeries(benchDir, model string) (dir string, s Series, ok bool) {
	paths, _ := filepath.Glob(filepath.Join(benchDir, "*", seriesFile))
	sort.Sort(sort.Reverse(sort.StringSlice(paths)))
	for _, p := range paths {
		var cur Series
		data, err := os.ReadFile(p)
		if err != nil || json.Unmarshal(data, &cur) != nil || cur.Result.Model != model {
			continue
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(p), "result.json")); err == nil {
			continue // finished; only the cleanup failed
		}
		return filepath.Dir(p), cur, true
	}
	return "", Series{}, false
}

// RunNext runs the next run of the series in p.Dir, starting the series when
// p.Dir holds none. done reports that it was the last run: the series is then
// judged and written to result.json exactly as Run would have written it.
func (r *Runner) RunNext(ctx context.Context, p Plan) (res config.Result, done bool, err error) {
	if r.informational() {
		return res, false, errors.New("a personal or variant benchmark cannot run one run per command")
	}
	p.Thresholds = ResolveThresholds(p.Model, p.Thresholds)
	path := filepath.Join(p.Dir, seriesFile)
	var s Series
	if data, err := os.ReadFile(path); err == nil {
		// Into a fresh Series: decoding into one that shares p.Model's preset
		// map would rewrite the model's own settings.
		if err := json.Unmarshal(data, &s); err != nil {
			return res, false, fmt.Errorf("read %s: %w", path, err)
		}
		s.Result.ID = filepath.Base(p.Dir) // the folder's name now, should it have moved
	} else if !errors.Is(err, fs.ErrNotExist) {
		return res, false, err
	} else if err := os.MkdirAll(p.Dir, 0o755); err != nil {
		return res, false, err
	} else {
		s = Series{Model: p.Model, Runs: p.Runs, Result: r.newResult(p)}
	}
	n := len(s.Result.Runs) + 1
	// A run cut short (interrupted, or the Mac slept) left its folder behind
	// unrecorded; the run starts again from scratch.
	if err := os.RemoveAll(filepath.Join(p.Dir, fmt.Sprintf("run-%d", n))); err != nil {
		return s.Result, false, err
	}
	r.Log("run %d of %d", n, s.Runs)
	rr, err := r.runOnce(ctx, p, n)
	if err != nil {
		return s.Result, false, err
	}
	s.Result.Runs = append(s.Result.Runs, rr)
	if len(s.Result.Runs) < s.Runs {
		data, _ := json.MarshalIndent(s, "", "  ")
		return s.Result, false, config.WriteFileAtomic(path, append(data, '\n'), 0o644)
	}
	if res, err = r.finish(p, s.Result); err != nil {
		return res, false, err
	}
	return res, true, os.Remove(path)
}
