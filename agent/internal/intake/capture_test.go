package intake

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestCopierIgnoresTargetRelativeLocks: an npm project under a top-level raw/ directory gives a
// target-relative project.lockfile raw/package-lock.json, and its workspace member's own lock
// an excluded_locks entry under raw/. Intake copies only bundle files; a bound raw/ file that is
// missing still fails; the inline runtime_lifecycle and runtime_schedules objects add no file.
func TestCopierIgnoresTargetRelativeLocks(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "fixture")
	files := map[string]string{
		"raw/package.json":                  `{"name":"zz-raw","version":"1.0.0","workspaces":["apps/legacy"]}`,
		"raw/package-lock.json":             `{"name":"zz-raw","version":"1.0.0","lockfileVersion":3,"requires":true,"packages":{"":{"name":"zz-raw","version":"1.0.0","workspaces":["apps/legacy"]},"apps/legacy":{"name":"zz-legacy","version":"1.0.0"},"node_modules/zz-legacy":{"resolved":"apps/legacy","link":true}}}`,
		"raw/apps/legacy/package.json":      `{"name":"zz-legacy","version":"1.0.0"}`,
		"raw/apps/legacy/package-lock.json": `{"name":"zz-legacy","version":"1.0.0","lockfileVersion":3,"requires":true,"packages":{"":{"name":"zz-legacy","version":"1.0.0"}}}`,
	}
	for name, contents := range files {
		file := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fakeNPM(t, `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`, 0, "")
	out := filepath.Join(base, "saved")
	// The excluded member lock leaves project coverage incomplete: exit 3.
	bundle := auditCapture(t, repo, out, 3)

	run := fixtureFile(t, filepath.Join(out, manifestPath))
	var m struct {
		Projects []struct {
			Project struct {
				Lockfile evidence `json:"lockfile"`
			} `json:"project"`
		} `json:"projects"`
		Excluded []evidence `json:"excluded_locks"`
	}
	if err := json.Unmarshal(run, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Projects) != 1 || m.Projects[0].Project.Lockfile.Path != "raw/package-lock.json" ||
		len(m.Excluded) != 1 || m.Excluded[0].Path != "raw/apps/legacy/package-lock.json" || m.Excluded[0].SHA256 == "" {
		t.Fatalf("fixture premise: projects %+v, excluded_locks %+v", m.Projects, m.Excluded)
	}
	if _, err := os.Stat(filepath.Join(out, "raw", "package-lock.json")); err == nil {
		t.Fatal("fixture premise: the bundle holds raw/package-lock.json")
	}

	if _, err := loadCapture(bundle); err != nil {
		t.Fatalf("intake refused a bundle of a target with a raw/ project: %v", err)
	}
	var wire any
	if err := json.Unmarshal(run, &wire); err != nil {
		t.Fatal(err)
	}
	refs := map[string]string{}
	if err := gatherRefs(wire, refs); err != nil {
		t.Fatal(err)
	}
	for name := range refs {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(name))); err != nil {
			t.Errorf("copied reference %s is not a bundle file", name)
		}
	}
	if !slices.ContainsFunc(slices.Collect(maps.Keys(refs)), func(name string) bool { return strings.HasPrefix(name, "raw/projects/") }) {
		t.Errorf("bound raw files not copied: %v", slices.Sorted(maps.Keys(refs)))
	}

	// The inline lifecycle objects add no reference.
	var doc map[string]any
	if err := json.Unmarshal(run, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["runtime_lifecycle"] == nil || doc["runtime_schedules"] == nil {
		t.Fatal("fixture premise: no inline lifecycle objects")
	}
	delete(doc, "runtime_lifecycle")
	delete(doc, "runtime_schedules")
	without := map[string]string{}
	if err := gatherRefs(doc, without); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(refs, without) {
		t.Errorf("inline lifecycle objects add references: %v vs %v", slices.Sorted(maps.Keys(refs)), slices.Sorted(maps.Keys(without)))
	}

	// A bound raw/ file elsewhere still has to be present.
	var missing string
	for name := range refs {
		if strings.HasPrefix(name, "raw/projects/") {
			missing = name
			break
		}
	}
	if err := os.Remove(filepath.Join(out, filepath.FromSlash(missing))); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCapture(bundle); err == nil || !strings.Contains(err.Error(), filepath.FromSlash(missing)) {
		t.Fatalf("missing bound %s accepted: %v", missing, err)
	}
}
