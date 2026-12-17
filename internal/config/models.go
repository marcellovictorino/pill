package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"

	"github.com/BurntSushi/toml"
)

// Model is one entry in models.toml: a named way to serve a GGUF file.
// One GGUF can back several entries with different context sizes.
type Model struct {
	Name      string `toml:"name"`
	Repo      string `toml:"repo,omitempty"`  // Hugging Face repo, so another Mac can download it
	File      string `toml:"file"`            // GGUF file name inside the models dir
	Quant     string `toml:"quant,omitempty"` // informational
	Ctx       int    `toml:"ctx"`             // llama-server context size in tokens
	Reasoning bool   `toml:"reasoning"`
	MaxTokens int    `toml:"max_tokens"`
	// AlwaysThinks marks a model that cannot switch thinking off (gpt-oss), so
	// Tier 1 gives it MaxTokens, not a short reply budget, to answer after reasoning.
	AlwaysThinks bool `toml:"always_thinks,omitempty"`
	// Draft is the speculative-decoding drafter served beside the model, or
	// nil. Its GGUF lives in the models dir like the model's own.
	Draft *Draft `toml:"draft,omitempty"`
	// Parts names the shards after the first when they do not follow the
	// "-00002-of-00003.gguf" naming from File. Without it, pill derives them
	// from that naming.
	Parts []Part `toml:"part,omitempty"`
	// Preset holds extra llama-server options (sampling etc.), written as-is
	// into the generated models.ini section.
	Preset map[string]any `toml:"preset,omitempty"`
}

// Draft is a drafter GGUF: a small model that proposes tokens for the main
// one to check. Repo is where pill downloads it from.
type Draft struct {
	Repo string `toml:"repo,omitempty"`
	File string `toml:"file"`
}

// Part is a shard of a split GGUF that is not named after the first one.
// Path is where it lives in the repository. llama-server finds later shards
// by name beside the first, so As is the name it must have there: pill stores
// the file once under its own name and links As to it, which lets two builds
// share one large shard.
type Part struct {
	Path string `toml:"path"`
	As   string `toml:"as,omitempty"`
}

// SplitPart is one resolved shard after the first.
type SplitPart struct {
	File string // the file in the models dir that holds the bytes
	Path string // its path in the repository; "" means beside the first shard
	Link string // the name llama-server looks for, when it differs from File
}

// shardName matches the first shard of a split GGUF.
var shardName = regexp.MustCompile(`^(.*)-00001-of-(\d{5})\.gguf$`)

// SplitParts lists the shards after the first: the declared Parts, else the
// siblings the file name implies. A single-file model has none.
func (m Model) SplitParts() []SplitPart {
	var out []SplitPart
	if len(m.Parts) > 0 {
		for _, p := range m.Parts {
			sp := SplitPart{File: path.Base(p.Path), Path: p.Path}
			if p.As != "" && p.As != sp.File {
				sp.Link = p.As
			}
			out = append(out, sp)
		}
		return out
	}
	sub := shardName.FindStringSubmatch(m.File)
	if sub == nil {
		return nil
	}
	n, _ := strconv.Atoi(sub[2])
	for i := 2; i <= n; i++ {
		out = append(out, SplitPart{File: fmt.Sprintf("%s-%05d-of-%s.gguf", sub[1], i, sub[2])})
	}
	return out
}

// Files lists every file the model needs scanned and kept: the GGUF, its
// shards and its drafter.
func (m Model) Files() []string {
	files := []string{m.File}
	for _, p := range m.SplitParts() {
		files = append(files, p.File)
	}
	if m.Draft != nil {
		files = append(files, m.Draft.File)
	}
	return files
}

// ModelsFile is the on-disk shape of models.toml ([[model]] tables).
type ModelsFile struct {
	Models []Model `toml:"model"`
}

// Find returns the entry called name.
func (m *ModelsFile) Find(name string) (*Model, bool) {
	for i := range m.Models {
		if m.Models[i].Name == name {
			return &m.Models[i], true
		}
	}
	return nil, false
}

// Upsert adds or replaces an entry and keeps the list sorted by name so the
// file diffs cleanly in dotfiles.
func (m *ModelsFile) Upsert(model Model) {
	if cur, ok := m.Find(model.Name); ok {
		*cur = model
	} else {
		m.Models = append(m.Models, model)
	}
	sort.Slice(m.Models, func(i, j int) bool { return m.Models[i].Name < m.Models[j].Name })
}

// Remove deletes an entry and reports whether it existed.
func (m *ModelsFile) Remove(name string) bool {
	for i := range m.Models {
		if m.Models[i].Name == name {
			m.Models = append(m.Models[:i], m.Models[i+1:]...)
			return true
		}
	}
	return false
}

// LoadModels reads models.toml; a missing file is an empty list.
func LoadModels(p Paths) (*ModelsFile, error) {
	var mf ModelsFile
	if _, err := toml.DecodeFile(p.ModelsToml(), &mf); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read %s: %w", p.ModelsToml(), err)
	}
	return &mf, nil
}

const modelsHeader = "# Models pill should serve. Managed by `pill pull`, `pill add`, `pill rm` and `pill sync`;\n# hand edits are fine, but comments are not preserved when pill rewrites it.\n\n"

// SaveModels writes models.toml atomically.
func SaveModels(p Paths, mf *ModelsFile) error {
	var buf bytes.Buffer
	buf.WriteString(modelsHeader)
	if err := toml.NewEncoder(&buf).Encode(mf); err != nil {
		return err
	}
	// Leave the file alone when nothing changes (it may be a symlink into a
	// dotfiles repository), and do not create an empty one.
	cur, err := os.ReadFile(p.ModelsToml())
	if err == nil && bytes.Equal(cur, buf.Bytes()) {
		return nil
	}
	if errors.Is(err, fs.ErrNotExist) && len(mf.Models) == 0 {
		return nil
	}
	return WriteFileAtomic(p.ModelsToml(), buf.Bytes(), 0o644)
}

// FileExists reports whether path is an existing regular file.
func FileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}
