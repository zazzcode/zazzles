package usage_test

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/run"
	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

// removalFixture is the check script of one invented application: the lock facts of its
// dependencies, every reference form it declares, and the dependencies expected not-found.
type removalFixture struct {
	Root  string `json:"root"`
	Facts map[string]struct {
		Bins          []string `json:"bins"`
		HasBin        bool     `json:"has_bin"`
		BinsUnknown   bool     `json:"bins_unknown"`
		InstallScript bool     `json:"install_script"`
		Peer          bool     `json:"peer"`
	} `json:"facts"`
	References []struct {
		Dependency string `json:"dependency"`
		Form       string `json:"form"`
		File       string `json:"file"`
		Text       string `json:"text"`
	} `json:"references"`
	NotFound []string `json:"not_found"`
}

var declaringKeys = []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies"}

// manifests reads every package.json of a tree outside skipped directories.
func manifests(t *testing.T, dir string) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && run.SkippedDir(entry.Name()) {
			return filepath.SkipDir
		}
		if entry.Name() != "package.json" {
			return nil
		}
		var doc map[string]any
		data, err := os.ReadFile(name)
		if err == nil {
			err = json.Unmarshal(data, &doc)
		}
		out[name] = doc
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func declaredNames(docs map[string]map[string]any) []string {
	names := map[string]bool{}
	for _, doc := range docs {
		for _, key := range declaringKeys {
			section, _ := doc[key].(map[string]any)
			for name := range section {
				names[name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(names))
}

// TestUsageRemovalBreaksNothing removes every not-found dependency of each fixture
// application from its manifests and runs the fixture's check: every declared reference form
// still names a dependency some manifest declares, and its text is in its file.
func TestUsageRemovalBreaksNothing(t *testing.T) {
	base := filepath.Join("..", "..", "testdata", "usage", "removal")
	removed := 0
	for _, app := range []string{"webshop", "monorepo", "tooling"} {
		t.Run(app, func(t *testing.T) {
			var fixture removalFixture
			data, err := os.ReadFile(filepath.Join(base, app+".json"))
			if err != nil || json.Unmarshal(data, &fixture) != nil {
				t.Fatalf("check script: %v", err)
			}
			source := filepath.Join(base, app)
			declared := declaredNames(manifests(t, source))
			var deps []Dependency
			for _, name := range declared {
				f := fixture.Facts[name]
				deps = append(deps, Dependency{Name: name, Bins: f.Bins, HasBin: f.HasBin || len(f.Bins) > 0,
					BinsKnown: !f.BinsUnknown, InstallScript: f.InstallScript, Peer: f.Peer})
			}
			res := Scan(os.DirFS(source), Request{Root: fixture.Root, SkipDir: run.SkippedDir, Dependencies: deps, Declared: declared})
			if !res.Complete || len(res.Categories) != len(Categories) {
				t.Fatalf("scan complete %v, categories %v", res.Complete, res.Categories)
			}
			var notFound []string
			for name, r := range res.Dependencies {
				if r.Status == StatusNotFound {
					notFound = append(notFound, name)
				}
			}
			slices.Sort(notFound)
			if !slices.Equal(notFound, fixture.NotFound) {
				t.Errorf("not-found %v, want %v", notFound, fixture.NotFound)
			}
			// Remove every not-found dependency from a copy of the tree's manifests.
			copyDir := t.TempDir()
			if err := os.CopyFS(copyDir, os.DirFS(source)); err != nil {
				t.Fatal(err)
			}
			docs := manifests(t, copyDir)
			for name, doc := range docs {
				for _, key := range declaringKeys {
					if section, ok := doc[key].(map[string]any); ok {
						for _, gone := range notFound {
							delete(section, gone)
						}
					}
				}
				out, _ := json.MarshalIndent(doc, "", "  ")
				if err := os.WriteFile(name, out, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			// The check script: every reference form still resolves.
			after := declaredNames(manifests(t, copyDir))
			for _, ref := range fixture.References {
				content, err := os.ReadFile(filepath.Join(copyDir, filepath.FromSlash(ref.File)))
				if err != nil || !strings.Contains(string(content), ref.Text) {
					t.Errorf("%s: %s no longer holds %q", ref.Form, ref.File, ref.Text)
				}
				if !slices.Contains(after, ref.Dependency) {
					t.Errorf("breakage: %s (%s in %s) was removed with status %s", ref.Dependency, ref.Form, ref.File,
						res.Dependencies[ref.Dependency].Status)
				}
			}
			t.Logf("%s: %d declared, %d removed %v", app, len(declared), len(notFound), notFound)
			removed += len(notFound)
		})
	}
	if removed == 0 {
		t.Fatal("no dependency was removed: the experiment is no evidence")
	}
}
