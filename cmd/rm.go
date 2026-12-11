package cmd

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/output"
	"github.com/marcellovictorino/pill/internal/registry"
)

func newRmCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "rm <name>",
		Short: "Remove a model: its entry, Pi registration, and its GGUF when unused",
		Long: `Remove a model from models.toml, the generated models.ini and Pi. The GGUF,
and its drafter if it has one, are deleted too, unless another entry (a
different context size, say) still uses the same file. A downloaded GGUF that was never registered can be removed by
its name as shown in 'pill ls'.

Removing something that is already gone is a no-op, not an error.`,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeModels(modelSources{registered: true}),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.load(); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()
			return runRm(ctx, a, args[0])
		},
	}
}

func runRm(ctx context.Context, a *App, arg string) error {
	var doc output.Obj
	var help []string
	var entry config.Model
	removedRegistered := false
	// The whole read-change-write runs under the state lock, so a benchmark
	// finishing at the same moment cannot put the entry back.
	_, applied, err := a.reg.UpdateApply(ctx, func(snap *snapshot) error {
		name := arg
		if _, ok := snap.Models.Find(name); !ok {
			if e, ok := a.reg.Catalog.Resolve(arg); ok {
				name = e.Name
			}
		}
		m, registered := snap.Models.Find(name)
		if !registered {
			d, removed, err := rmPulledFile(a, snap, arg)
			doc = d
			if err == nil && !removed {
				return registry.ErrNothingToDo // nothing to write or regenerate
			}
			return err
		}
		entry = *m

		// Free the router's hold on the model before its file goes away.
		if a.rt.Healthy(ctx) {
			if err := a.requireOwnRouter(ctx); err != nil {
				return err
			}
			if loaded, _ := a.rt.Loaded(ctx); contains(loaded, entry.Name) {
				if _, err := a.rt.UnloadAll(ctx); err != nil {
					return output.Fail([]string{"pill stop"}, "cannot unload %s: %v", entry.Name, err)
				}
			}
		}

		snap.Models.Remove(entry.Name)
		delete(snap.Results.Models, entry.Name)

		fileStatus, freed := "kept (still used by "+usersOf(snap, entry.File)+")", int64(0)
		if users := usersOf(snap, entry.File); users == "" {
			var err error
			if fileStatus, freed, err = removeGGUF(a, snap, entry.File); err != nil {
				return err
			}
		}
		// Each shard goes with the model unless another entry still uses it: two
		// builds can share one large shard.
		partStatus, partsFreed, err := removeShards(a, snap, entry, usersOf(snap, entry.File) == "")
		if err != nil {
			return err
		}
		freed += partsFreed
		draftStatus := ""
		if entry.Draft != nil {
			draftStatus = "kept (still used by " + usersOf(snap, entry.Draft.File) + ")"
			if usersOf(snap, entry.Draft.File) == "" {
				status, size, err := removeGGUF(a, snap, entry.Draft.File)
				if err != nil {
					return err
				}
				draftStatus, freed = status, freed+size
			}
		}

		if a.settings.Default == entry.Name {
			if err := config.SetDefault(a.paths, ""); err != nil {
				return output.Fail(nil, "%v", err)
			}
			help = append(help, "the default model was removed; choose another: pill default <name>")
		}
		doc = output.Obj{}.Set("model", entry.Name).Set("status", "removed").Set("file", fileStatus)
		if partStatus != "" {
			doc = doc.Set("parts", partStatus)
		}
		if draftStatus != "" {
			doc = doc.Set("draft", draftStatus)
		}
		if freed > 0 {
			doc = doc.Set("freed", humanBytes(freed))
		}
		removedRegistered = true
		return nil
	})
	if err != nil {
		return wrapState(err)
	}
	if removedRegistered {
		if a.rt.Healthy(ctx) {
			if _, err := a.ensureRouter(ctx, applied); err != nil {
				return err
			}
		}
	}
	if len(help) > 0 {
		doc = doc.Set("help", help)
	}
	a.printer.Emit(doc)
	return nil
}

// removeShards deletes m's shards that no remaining entry uses and, when the
// first file went too (withFirst), the links that stood in for them. It
// reports what happened to them as one status.
func removeShards(a *App, snap *snapshot, m config.Model, withFirst bool) (string, int64, error) {
	var gone, kept []string
	var freed int64
	for _, p := range m.SplitParts() {
		// Only a link pill made (to this shard) is pill's to remove.
		if link := filepath.Join(a.settings.ModelsDir, p.Link); p.Link != "" && withFirst {
			if dest, err := os.Readlink(link); err == nil && dest == p.File {
				if err := os.Remove(link); err != nil {
					return "", 0, output.Fail(nil, "cannot delete %s: %v", link, err)
				}
			}
		}
		if users := usersOf(snap, p.File); users != "" {
			kept = append(kept, p.File+" (still used by "+users+")")
			continue
		}
		_, size, err := removeGGUF(a, snap, p.File)
		if err != nil {
			return "", 0, err
		}
		gone = append(gone, p.File)
		freed += size
	}
	switch {
	case len(kept) > 0:
		return "kept " + strings.Join(kept, ", "), freed, nil
	case len(gone) > 0:
		return "deleted", freed, nil
	}
	return "", 0, nil
}

// rmPulledFile handles a name that is not registered: either a downloaded
// GGUF with no entry (delete it) or nothing at all (a no-op).
func rmPulledFile(a *App, snap *snapshot, arg string) (doc output.Obj, removed bool, err error) {
	for _, row := range a.reg.Rows(snap) {
		if row.State != "pulled" || row.Name != arg {
			continue
		}
		path := filepath.Join(a.settings.ModelsDir, row.File)
		var freed int64
		if st, err := os.Stat(path); err == nil {
			freed = st.Size()
		}
		if err := os.Remove(path); err != nil {
			return nil, false, output.Fail(nil, "cannot delete %s: %v", path, err)
		}
		delete(snap.Results.Files, row.File)
		delete(snap.Results.Scans, row.File)
		doc := output.Obj{}.Set("model", arg).Set("status", "removed").Set("file", "deleted")
		if pulled := a.reg.PulledModel(row.File); len(pulled.SplitParts()) > 0 {
			status, size, err := removeShards(a, snap, pulled, true)
			if err != nil {
				return nil, false, err
			}
			doc, freed = doc.Set("parts", status), freed+size
		}
		return doc.Set("freed", humanBytes(freed)), true, nil
	}
	return output.Obj{}.Set("model", arg).Set("status", "not found (nothing to remove)").
		Set("help", []string{"list what exists: pill ls"}), false, nil
}

// removeGGUF deletes one file from the models dir and its download record,
// and reports what happened and how many bytes it freed.
func removeGGUF(a *App, snap *snapshot, file string) (string, int64, error) {
	path := filepath.Join(a.settings.ModelsDir, file)
	var size int64
	if st, err := os.Stat(path); err == nil {
		size = st.Size()
	}
	status := "deleted"
	switch err := os.Remove(path); {
	case err == nil:
	case os.IsNotExist(err):
		status, size = "not on disk", 0
	default:
		return "", 0, output.Fail(nil, "cannot delete %s: %v", path, err)
	}
	_ = os.Remove(path + ".partial")
	delete(snap.Results.Files, file)
	delete(snap.Results.Scans, file)
	return status, size, nil
}

// usersOf names the other entries that use file, as their GGUF or their
// drafter ("" when none).
func usersOf(snap *snapshot, file string) string {
	var names []string
	for _, m := range snap.Models.Models {
		if m.File == file || (m.Draft != nil && m.Draft.File == file) || slices.Contains(m.Files(), file) {
			names = append(names, m.Name)
		}
	}
	return strings.Join(names, ", ")
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
