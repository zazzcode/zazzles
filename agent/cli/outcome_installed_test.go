package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/installed"
)

// The lock pairs badly on purpose: two old copies of leaf, three new ones. An install of the
// changed commit settles that, or shows what the lock hides.
func TestOutcomeUsesInstalledPackages(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	frozenFixture(t, dir, repo)
	version := func(v string) string { return fmt.Sprintf(`{"version":%q}`, v) }
	const shared, belowV = "node_modules/leaf", "node_modules/v/node_modules/a/node_modules/leaf"
	manifest, lock := leafLock(true, map[string]string{shared: version("1.0.0"), belowV: version("1.0.1")})
	before := captureOutcomeLock(t, dir, repo, "", "before", manifest, lock, fmt.Sprintf(`{"auditReportVersion":2,"vulnerabilities":{"leaf":{"name":"leaf","severity":"high","range":"<2.0.0","isDirect":false,"effects":[],"nodes":[%q,%q],"via":[{"source":1001,"name":"leaf","dependency":"leaf","title":"Synthetic advisory","url":"https://github.com/advisories/GHSA-aaaa-aaaa-aaaa","severity":"high","range":"<2.0.0"}],"fixAvailable":true}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`, shared, belowV))
	copies := map[string]string{shared: "2.0.0", "node_modules/b/node_modules/leaf": "2.1.0", "node_modules/c/node_modules/leaf": "2.2.0"}
	locked := map[string]string{}
	for location, v := range copies {
		locked[location] = version(v)
	}
	manifest, lock = leafLock(false, locked)
	after := captureOutcomeLock(t, dir, repo, before.Revision, "after", manifest, lock, `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`)
	left, right := put(t, filepath.Join(dir, "before.json"), before), put(t, filepath.Join(dir, "after.json"), after)

	install := maps.Clone(copies)
	for _, name := range []string{"a", "b", "c", "w"} {
		install["node_modules/"+name] = "1.0.0"
	}
	add := func(location, v string) {
		t.Helper()
		at := filepath.Join(repo, location)
		if err := os.MkdirAll(at, 0700); err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(at, "package.json"), []byte(fmt.Sprintf(`{"name":%q,"version":%q}`, filepath.Base(location), v)))
	}
	for location, v := range install {
		add(location, v)
	}
	statement := put(t, filepath.Join(dir, "install.json"), installed.Statement{Project: "npm:.", Platform: "linux/arm64", Runtime: "node 26", Command: "npm ci", Scripts: "off"})
	list := func() string {
		t.Helper()
		l, err := execute([]string{"installed", repo, after.Revision, repo, statement}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return put(t, filepath.Join(dir, "installed.json"), l)
	}
	run := func(lists ...string) observation {
		t.Helper()
		got, err := execute(append([]string{"outcome", repo, left, right}, lists...), nil)
		if err != nil {
			t.Fatal(err)
		}
		return got.(observation)
	}

	plain := run()
	if plain.State != "inconclusive" || plain.Cleared != 0 || len(plain.UnpairedCopies) != 1 {
		t.Fatalf("without a list: %s, %d cleared, %+v", plain.State, plain.Cleared, plain.UnpairedCopies)
	}
	data, err := json.Marshal(plain)
	if err != nil || strings.Contains(string(data), "installed") {
		t.Fatalf("a run without a list speaks of one: %v", err)
	}

	clean := run(list())
	if clean.State != "observed_zero" || clean.Cleared != 2 || clean.Packages[0].Cleared != 2 || clean.Complete || len(clean.UnpairedCopies) != 0 || len(clean.ClearedByInstalled) != 2 {
		t.Fatalf("complete list: %s, %d cleared, %+v, %+v", clean.State, clean.Cleared, clean.UnpairedCopies, clean.ClearedByInstalled)
	}
	if item := clean.ClearedByInstalled[0]; item.Name != "leaf" || strings.Join(item.Versions, " ") != "2.0.0 2.1.0 2.2.0" || strings.Join(item.Ranges, " ") != "<2.0.0" || item.Platform != "linux/arm64" {
		t.Fatalf("cleared by %+v", item)
	}
	if !reflect.DeepEqual(clean.Comparison, plain.Comparison) {
		t.Fatal("the list changed the comparison")
	}

	// Copies that nobody can judge: named, and no clean result.
	const hidden = "node_modules/w/dist/vendor/leaf"
	add(hidden, "")
	unknown := run(list())
	if unknown.State != "inconclusive" || unknown.Cleared != 0 || len(unknown.InstalledUnknown) != 1 || unknown.InstalledUnknown[0].Path != hidden ||
		len(unknown.UnpairedCopies) != 1 || !strings.Contains(unknown.UnpairedCopies[0].InstalledReason, hidden) {
		t.Fatalf("copy without a version: %s, %+v, %+v", unknown.State, unknown.InstalledUnknown, unknown.UnpairedCopies)
	}

	add(hidden, "1.5.0")
	affected := run(list())
	if affected.State != "findings_present" || affected.Cleared != 0 || len(affected.InstalledAffected) != 1 || affected.InstalledAffected[0].Path != hidden || affected.InstalledAffected[0].Range != "<2.0.0" {
		t.Fatalf("hidden affected copy: %s, %+v", affected.State, affected.InstalledAffected)
	}

	file := list()
	for name, args := range map[string][]string{
		"two lists for one project": {left, right, file, file},
		"list of another commit":    {left, left, file},
	} {
		if _, err := execute(append([]string{"outcome", repo}, args...), nil); err == nil {
			t.Errorf("accepted %s", name)
		}
	}

	// The same lock in a later commit, whose capture reports the advisory's title under another ID.
	if err := os.RemoveAll(filepath.Join(repo, "node_modules/w/dist")); err != nil {
		t.Fatal(err)
	}
	after = captureOutcomeLock(t, dir, repo, before.Revision, "later", manifest, lock, `{"auditReportVersion":2,"vulnerabilities":{"leaf":{"name":"leaf","severity":"high","range":">=2.1.0 <2.1.5","isDirect":false,"effects":[],"nodes":["node_modules/b/node_modules/leaf"],"via":[{"source":1002,"name":"leaf","dependency":"leaf","title":"Synthetic advisory","url":"https://github.com/advisories/GHSA-bbbb-bbbb-bbbb","severity":"high","range":">=2.1.0 <2.1.5"}],"fixAvailable":true}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`)
	right = put(t, filepath.Join(dir, "later.json"), after)
	if _, err := execute([]string{"outcome", repo, left, right, file}, nil); err == nil {
		t.Error("accepted the list of another commit with the same lockfile")
	}
	doubt := run(list())
	if doubt.State != "findings_present" || doubt.Cleared != 0 || len(doubt.ClearedByInstalled) != 0 || len(doubt.UnpairedCopies) != 1 ||
		!strings.Contains(doubt.UnpairedCopies[0].InstalledReason, "does not rule this advisory out") {
		t.Fatalf("advisory without a clear match: %s, %d cleared, %+v", doubt.State, doubt.Cleared, doubt.UnpairedCopies)
	}
}

// Audit paired and cleared everything, and the install still holds an affected copy.
func TestOutcomeReportsHiddenCopyBesidePairedOnes(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	left, after := put(t, filepath.Join(dir, "before.json"), capture("1.0.0", true)), capture("1.1.0", false)
	right := put(t, filepath.Join(dir, "after.json"), after)
	for location, version := range map[string]string{"node_modules/leaf": "1.1.0", "node_modules/leaf/dist/leaf": "1.0.0"} {
		if err := os.MkdirAll(filepath.Join(repo, location), 0700); err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(repo, location, "package.json"), []byte(fmt.Sprintf(`{"name":"leaf","version":%q}`, version)))
	}
	run := func() observation {
		t.Helper()
		list, err := installed.Read(repo, after.Revision, repo, installed.Statement{Project: "npm:.", Platform: "linux/arm64", Runtime: "node 26", Command: "npm ci", Scripts: "off"})
		if err != nil {
			t.Fatal(err)
		}
		got, err := outcome(repo, left, right, put(t, filepath.Join(dir, "installed.json"), list))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := run()
	if got.State != "findings_present" || got.Cleared != 1 || got.Current != 0 || len(got.InstalledAffected) != 1 || got.InstalledAffected[0].Path != "node_modules/leaf/dist/leaf" {
		t.Fatalf("%s, %d cleared, %+v", got.State, got.Cleared, got.InstalledAffected)
	}

	// A copy that nobody can judge takes the clean result away, not what Audit cleared.
	put(t, filepath.Join(repo, "node_modules/leaf/dist/leaf/package.json"), []byte(`{"name":"leaf"}`))
	if got := run(); got.State != "inconclusive" || got.Cleared != 1 || len(got.InstalledUnknown) != 1 || len(got.InstalledAffected) != 0 {
		t.Fatalf("copy without a version: %s, %d cleared, %+v", got.State, got.Cleared, got.InstalledUnknown)
	}

	// Neither does a list that does not show the whole install.
	if err := os.RemoveAll(filepath.Join(repo, "node_modules/leaf/dist")); err != nil {
		t.Fatal(err)
	}
	if got := run(); got.State != "observed_zero" {
		t.Fatalf("complete list: %s", got.State)
	}
	if err := os.Symlink(dir, filepath.Join(repo, "node_modules/away")); err != nil {
		t.Fatal(err)
	}
	if got := run(); got.State != "inconclusive" || got.Cleared != 1 || len(got.InstalledIncomplete["npm:."]) != 1 {
		t.Fatalf("incomplete list: %s, %d cleared, %v", got.State, got.Cleared, got.InstalledIncomplete)
	}
}
