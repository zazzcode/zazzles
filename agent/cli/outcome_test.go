package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/comparison"
	"github.com/zazzcode/zazzles/agent/internal/intake"
	audit "github.com/zazzcode/zazzles/audit/cli"
)

type reportedCurrentAssociation struct {
	Key          string `json:"key"`
	ProjectID    string `json:"project_id"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Location     string `json:"location"`
	PackageScope string `json:"package_scope"`
	CopyID       string `json:"copy_id"`
	AdvisoryID   string `json:"advisory_id"`
	Transition   struct {
		Outcome     string `json:"outcome"`
		RowID       string `json:"row_id"`
		AdvisoryKey string `json:"advisory_key"`
		MatchBasis  string `json:"match_basis"`
	} `json:"transition"`
}

func TestOutcomeSeparatesRepairsAndControls(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	before := capture("1.0.0", true)
	after := capture("1.1.0", false)
	left := put(t, filepath.Join(dir, "before.json"), before)
	right := put(t, filepath.Join(dir, "after.json"), after)
	check := func(file, state string, count int) {
		t.Helper()
		result, err := execute([]string{"outcome", repo, left, file}, nil)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			State               string
			Cleared             int
			Current             int
			Complete            *bool
			CurrentAssociations []reportedCurrentAssociation `json:"current_associations"`
			Packages            []struct {
				Name          string
				Before, After []string
			}
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if got.State != state || got.Cleared != count || got.Current != 1-count || got.Complete == nil || *got.Complete || len(got.Packages) != 1 {
			t.Fatal(string(raw))
		}
		if got.CurrentAssociations == nil || len(got.CurrentAssociations) != got.Current {
			t.Fatalf("current associations = %+v, count %d", got.CurrentAssociations, got.Current)
		}
		if got.Current == 1 && (got.CurrentAssociations[0].Transition.Outcome != "remaining" || got.CurrentAssociations[0].Transition.RowID == "") {
			t.Fatalf("unchanged association = %+v", got.CurrentAssociations[0])
		}
		row := got.Packages[0]
		if row.Name != "leaf" || len(row.Before) != 1 || row.Before[0] != "1.0.0" || len(row.After) != 1 || row.After[0] != []string{"1.0.0", "1.1.0"}[count] {
			t.Fatal(row)
		}
	}
	check(left, "unchanged_control", 0)
	check(right, "observed_zero", 1)
	after.Tree = before.Tree
	if _, err := execute([]string{"outcome", repo, left, put(t, right, after)}, nil); err == nil {
		t.Fatal("accepted mismatched commit")
	}
}

func TestOutcomeListsMovedCopyAndReplacementAdvisory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	frozenFixture(t, dir, repo)
	const retained, removed, introduced = "GHSA-aaaa-aaaa-aaaa", "GHSA-bbbb-bbbb-bbbb", "GHSA-cccc-cccc-cccc"
	before := captureOutcomeCopy(t, dir, repo, "", "node_modules/leaf", "1.0.0", retained, removed)
	after := captureOutcomeCopy(t, dir, repo, before.Revision, "node_modules/host/node_modules/leaf", "1.1.0", retained, introduced)
	base, err := qualify(repo, before, before.Revision)
	if err != nil {
		t.Fatal(err)
	}
	left := put(t, filepath.Join(dir, "moved-before.json"), before)
	right := put(t, filepath.Join(dir, "moved-after.json"), after)
	result, err := execute([]string{"outcome", repo, left, right}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		State               string
		Complete            bool
		Cleared             int
		Comparison          comparison.Result
		CurrentAssociations []reportedCurrentAssociation `json:"current_associations"`
	}
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.State != "findings_present" || got.Cleared != 1 || got.Complete || len(got.CurrentAssociations) != 2 {
		t.Fatalf("moved-copy outcome = %+v", got)
	}
	for i, item := range got.CurrentAssociations {
		id, status := []string{retained, introduced}[i], []string{"remaining", "new"}[i]
		if item.Key != "copy|npm:.|"+item.CopyID+"|"+id || slices.Contains(base.Keys, item.Key) || item.CopyID == base.Associations[0].CopyID ||
			item.ProjectID != "npm:." || item.Name != "leaf" || item.Version != "1.1.0" || item.Location != "node_modules/host/node_modules/leaf" ||
			item.PackageScope != "prod" || item.AdvisoryID != id || item.Transition.AdvisoryKey != id+"@npm/leaf" ||
			item.Transition.Outcome != status || item.Transition.MatchBasis != "lineage" || !strings.HasPrefix(item.Transition.RowID, "r-") {
			t.Fatalf("current %d = %+v", i, item)
		}
	}
	if len(got.Comparison.Parts) != 1 || len(got.Comparison.Parts[0].Targets) != 2 || len(got.Comparison.Cleared) != 1 ||
		!strings.HasSuffix(got.Comparison.Cleared[0], "|"+removed) || !slices.ContainsFunc(got.Comparison.Parts[0].Targets, func(target comparison.TargetResult) bool {
		return target.Outcome == "remaining" && strings.HasSuffix(target.Key, "|"+retained) && target.RowID == got.CurrentAssociations[0].Transition.RowID
	}) {
		t.Fatalf("baseline verdicts do not reconcile with current keys: %+v", got.Comparison.Parts)
	}
}

func captureOutcomeCopy(t *testing.T, dir, repo, baseline, location, version string, ids ...string) intake.Request {
	t.Helper()
	deps := `"host":"1.0.0"`
	if baseline == "" {
		deps += `,"leaf":"1.0.0"`
	}
	manifest := `{"name":"app","dependencies":{` + deps + `}}`
	lock := fmt.Sprintf(`{"name":"app","lockfileVersion":3,"packages":{"":%s,"node_modules/host":{"version":"1.0.0","dependencies":{"leaf":"*"}},%q:{"version":%q}}}`, manifest, location, version)
	var advisories []string
	for _, id := range ids {
		constraint := "<2.0.0"
		if id == "GHSA-bbbb-bbbb-bbbb" {
			constraint = "<1.1.0"
		}
		advisories = append(advisories, fmt.Sprintf(`{"source":%d,"name":"leaf","dependency":"leaf","title":%q,"url":%q,"severity":"high","range":%q}`,
			1000+int(id[5]), id, "https://github.com/advisories/"+id, constraint))
	}
	report := fmt.Sprintf(`{"auditReportVersion":2,"vulnerabilities":{"leaf":{"name":"leaf","severity":"high","range":"<2.0.0","isDirect":%t,"effects":[],"nodes":[%q],"via":[%s],"fixAvailable":true}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`,
		baseline == "", location, strings.Join(advisories, ","))
	return captureOutcomeLock(t, dir, repo, baseline, version, manifest, lock, report)
}

// captureOutcomeLock commits one manifest and lock and captures them with the given npm report.
func captureOutcomeLock(t *testing.T, dir, repo, baseline, version, manifest, lock, report string) intake.Request {
	t.Helper()
	return captureOutcomeFiles(t, dir, repo, baseline, version, "npm", map[string]string{"package.json": manifest, "package-lock.json": lock}, report)
}

// captureOutcomeFiles commits the files and captures them with the given report of npm or pnpm.
func captureOutcomeFiles(t *testing.T, dir, repo, baseline, version, manager string, files map[string]string, report string) intake.Request {
	t.Helper()
	for name, data := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, name)), 0700); err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(repo, name), []byte(data))
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = repo
		body, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, body)
		}
		return strings.TrimSpace(string(body))
	}
	git("add", ".")
	git("commit", "-qm", version)
	revision := git("rev-parse", "HEAD")
	if baseline == "" {
		baseline = revision
	}
	t.Setenv("FAKE_AUDIT_CODE", "1")
	if strings.Contains(report, `"total":0`) {
		t.Setenv("FAKE_AUDIT_CODE", "0")
	}
	feed := pin(t, filepath.Join(dir, "feed"))
	var receipts []map[string]string
	for _, scope := range []string{"all", "prod"} {
		response := pin(t, put(t, filepath.Join(dir, scope+".json"), []byte(report)))
		request := pin(t, put(t, filepath.Join(dir, scope+".request"), []byte(scope+" "+version)))
		receipts = append(receipts, map[string]string{"request_sha256": request, "response_sha256": response, "fixture_sha256": feed})
	}
	var context map[string]any
	if err := json.Unmarshal(get(t, "../../audit/testdata/compare/contexts/"+manager+".json"), &context); err != nil {
		t.Fatal(err)
	}
	context["baseline_revision"] = baseline
	context["evidence_origin"] = map[string]any{"class": "frozen_fixture", "feed_fixture": "fixture", "feed_fixture_sha256": feed, "feed_fixture_file": "feed", "receipts": receipts}
	decl := put(t, filepath.Join(dir, "ctx.json"), context)
	bundle := filepath.Join(dir, "moved-capture-"+version)
	var out bytes.Buffer
	if code := audit.Run([]string{"run", "--target", repo, "--out", bundle, "--offline", "--no-input", "--no-cache", "--comparison-context", decl}, audit.Env{}, &out, &out); code != 0 {
		t.Fatalf("audit exit %d: %s", code, out.String())
	}
	r, err := inventory(repo, revision, bundle)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// leafLock installs leaf at the given places. The application needs the hosts a, b and c, which
// need leaf: directly at first, with a second a below v, and through w afterwards. That changes
// every route to leaf, so Audit cannot pair the old copies with the new ones.
func leafLock(direct bool, copies map[string]string, extra string) (manifest, lock string) {
	host := func(location string) string {
		return fmt.Sprintf(`%q:{"version":"1.0.0","dependencies":{"leaf":"*"%s}}`, location, extra)
	}
	hosts := `{"a":"1.0.0","b":"1.0.0","c":"1.0.0"}`
	manifest = `{"name":"app","dependencies":{"w":"1.0.0"}}`
	packages := []string{host("node_modules/a"), host("node_modules/b"), host("node_modules/c")}
	if direct {
		manifest = `{"name":"app","dependencies":{"a":"1.0.0","b":"1.0.0","c":"1.0.0","v":"1.0.0"}}`
		packages = append(packages, `"node_modules/v":{"version":"1.0.0","dependencies":{"a":"1.0.0"}}`, host("node_modules/v/node_modules/a"))
	} else {
		packages = append(packages, `"node_modules/w":{"version":"1.0.0","dependencies":`+hosts+`}`)
	}
	packages = append(packages, `"":`+manifest)
	for location, entry := range copies {
		packages = append(packages, fmt.Sprintf(`%q:%s`, location, entry))
	}
	return manifest, `{"name":"app","lockfileVersion":3,"packages":{` + strings.Join(packages, ",") + `}}`
}

func TestOutcomeClearsSeveralCopiesWhenNoneIsAffected(t *testing.T) {
	const shared, belowV, hostB = "node_modules/leaf", "node_modules/v/node_modules/a/node_modules/leaf", "node_modules/b/node_modules/leaf"
	version := func(v string) string { return fmt.Sprintf(`{"version":%q}`, v) }
	twoBefore := map[string]string{shared: version("1.0.0"), belowV: version("1.0.1")}
	fixed := map[string]string{shared: version("2.0.0"), hostB: version("2.1.0"), "node_modules/c/node_modules/leaf": version("2.2.0")}
	with := func(location, entry string) map[string]string {
		copies := maps.Clone(fixed)
		copies[location] = entry
		return copies
	}
	linked := with("node_modules/other", `{"resolved":"vendor/leaf","link":true}`)
	linked["vendor/leaf"] = version("1.5.0")
	renamed := with("node_modules/other", `{"resolved":"dist","link":true}`)
	renamed["dist"] = `{"name":"other","version":"1.5.0"}`
	bundled := with("node_modules/host", `{"version":"1.0.0","bundleDependencies":["mid"],"dependencies":{"mid":"*"}}`)
	bundled["node_modules/host/node_modules/mid"] = `{"version":"1.0.0","inBundle":true,"dependencies":{"leaf":"*"}}`
	bundled["node_modules/host/node_modules/leaf"] = `{"version":"1.5.0","inBundle":true}`
	tests := []struct {
		name            string
		affected        string
		after           map[string]string
		extra           string
		folder          string // the manifest in dist
		reported        string
		state           string
		cleared, copies int
	}{
		{name: "none affected", affected: "<2.0.0", after: fixed, state: "observed_zero", cleared: 2, copies: 2},
		{name: "one still reported", affected: "<2.0.0", after: with(hostB, version("1.5.0")), reported: hostB, state: "findings_present"},
		{name: "one in the range but not reported", affected: "<2.0.0", after: with(hostB, version("1.5.0")), state: "inconclusive"},
		{name: "unreadable range", affected: "<2.0.0 || newest", after: fixed, state: "inconclusive"},
		{name: "prerelease copy", affected: "<2.0.0", after: with(hostB, version("2.0.0-rc.1")), state: "inconclusive"},
		{name: "copy without a version", affected: "<2.0.0", after: with(hostB, `{"resolved":"git+https://example.invalid/leaf.git"}`), state: "inconclusive"},
		{name: "copy from a Git host's archive", affected: "<2.0.0", after: with(hostB, `{"version":"2.1.0","resolved":"https://codeload.github.com/acme/leaf/tar.gz/0123456789012345678901234567890123456789"}`), state: "inconclusive"},
		{name: "directory linked under another name", affected: "<2.0.0", after: linked, state: "inconclusive"},
		{name: "directory whose manifest names the package", affected: "<2.0.0", after: renamed, folder: `{"name":"leaf","version":"1.5.0"}`, state: "inconclusive"},
		{name: "directory whose manifest names another package", affected: "<2.0.0", after: renamed, folder: `{"name":"other"}`, state: "observed_zero", cleared: 2, copies: 2},
		{name: "directory without a manifest", affected: "<2.0.0", after: renamed, state: "inconclusive"},
		{name: "copy bundled in another package", affected: "<2.0.0", after: bundled, state: "inconclusive"},
		{name: "archive from no registry", affected: "<2.0.0", after: with("node_modules/host", `{"version":"1.0.0","resolved":"file:host-1.0.0.tgz"}`), state: "inconclusive"},
		{name: "incomplete dependency graph", affected: "<2.0.0", after: fixed, extra: `,"lost":"*"`, state: "refused"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			repo := filepath.Join(dir, "project")
			if err := os.Mkdir(repo, 0700); err != nil {
				t.Fatal(err)
			}
			frozenFixture(t, dir, repo)
			report := func(nodes ...string) string {
				if len(nodes) == 0 {
					return `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`
				}
				places, _ := json.Marshal(nodes)
				return fmt.Sprintf(`{"auditReportVersion":2,"vulnerabilities":{"leaf":{"name":"leaf","severity":"high","range":%q,"isDirect":false,"effects":[],"nodes":%s,"via":[{"source":1001,"name":"leaf","dependency":"leaf","title":"Synthetic advisory","url":"https://github.com/advisories/GHSA-aaaa-aaaa-aaaa","severity":"high","range":%q}],"fixAvailable":true}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`, tt.affected, places, tt.affected)
			}
			manifest, lock := leafLock(true, twoBefore, "")
			before := captureOutcomeLock(t, dir, repo, "", "before", manifest, lock, report(shared, belowV))
			manifest, lock = leafLock(false, tt.after, tt.extra)
			if tt.folder != "" {
				if err := os.Mkdir(filepath.Join(repo, "dist"), 0700); err != nil {
					t.Fatal(err)
				}
				put(t, filepath.Join(repo, "dist", "package.json"), []byte(tt.folder))
			}
			var nodes []string
			if tt.reported != "" {
				nodes = append(nodes, tt.reported)
			}
			after := captureOutcomeLock(t, dir, repo, before.Revision, "after", manifest, lock, report(nodes...))
			got, err := outcome(repo, put(t, filepath.Join(dir, "before.json"), before), put(t, filepath.Join(dir, "after.json"), after))
			if tt.state == "refused" {
				if err == nil || !strings.Contains(err.Error(), "coverage held") {
					t.Fatalf("an incomplete capture gave %+v, %v", got, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.State != tt.state || got.Original != 2 || got.Cleared != tt.cleared || len(got.SeveralCopiesCleared) != tt.copies || got.Complete {
				t.Fatalf("state %s, cleared %d of %d, several %+v, transitions %+v", got.State, got.Cleared, got.Original, got.SeveralCopiesCleared, got.Comparison.WholeTransitions)
			}
			// The comparison, and with it every signed check, keeps Audit's answer.
			if len(got.Comparison.Cleared) != 0 || got.Comparison.WholeTransitions.Inconclusive != 1 || got.Comparison.Qualified {
				t.Fatalf("comparison changed: %+v", got.Comparison)
			}
			for _, item := range got.SeveralCopiesCleared {
				if item.Reason != "several copies, none affected" || !slices.Equal(item.After, []string{"2.0.0", "2.1.0", "2.2.0"}) ||
					!slices.Equal(item.Affected, []string{tt.affected}) || len(item.RowIDs) != 1 {
					t.Fatalf("clear = %+v", item)
				}
			}
			if tt.cleared != 0 && got.Packages[0].Cleared != tt.cleared {
				t.Fatalf("package row = %+v", got.Packages[0])
			}
			// Without the production pass the changed capture is refused before any comparison.
			after.Bundles = after.Bundles[:1]
			if _, err := outcome(repo, filepath.Join(dir, "before.json"), put(t, filepath.Join(dir, "one-scope.json"), after)); err == nil {
				t.Fatal("accepted a capture without the production scope")
			}
		})
	}
}

// The locks below follow what pnpm 12.23.0 writes for a folder and for a bundled copy.
func TestOutcomeSeveralCopiesInPNPM(t *testing.T) {
	const real = `{"name":"leaf","version":"1.5.0"}`
	// The importer needs roots; a, b and c need the given versions of leaf. The hosts are direct
	// at first and below w afterwards, so Audit cannot pair the old copy with one of the new.
	files := func(roots string, leaf []string, more string) map[string]string {
		deps, importer, packages, snapshots := []string{}, "", more, ""
		for _, name := range strings.Fields(roots) {
			deps = append(deps, fmt.Sprintf(`%q:"1.0.0"`, name))
			importer += fmt.Sprintf("      %s:\n        specifier: 1.0.0\n        version: 1.0.0\n", name)
		}
		entry := func(key, needs string) {
			packages += fmt.Sprintf("  %s:\n    resolution: {integrity: sha512-x}\n", key)
			snapshots += fmt.Sprintf("  %s:\n    dependencies:\n%s", key, needs)
		}
		hosts := ""
		for i, version := range leaf {
			host := string(rune('a' + i))
			hosts += fmt.Sprintf("      %s: 1.0.0\n", host)
			entry(host+"@1.0.0", "      leaf: "+version+"\n")
			if slices.Contains(leaf[:i], version) {
				continue
			}
			packages += fmt.Sprintf("  leaf@%s:\n    resolution: {integrity: sha512-x}\n", version)
			snapshots += fmt.Sprintf("  leaf@%s: {}\n", version)
		}
		if roots == "w" {
			entry("w@1.0.0", hosts)
		}
		return map[string]string{
			"package.json":   `{"name":"app","dependencies":{` + strings.Join(deps, ",") + `}}`,
			"pnpm-lock.yaml": "lockfileVersion: '9.0'\n\nimporters:\n\n  .:\n    dependencies:\n" + importer + "\npackages:\n\n" + packages + "\nsnapshots:\n\n" + snapshots,
		}
	}
	// other adds the root dependency other, which pnpm locks as the given version.
	other := func(f map[string]string, specifier, version, snapshot string) {
		f["package.json"] = strings.Replace(f["package.json"], `"w"`, fmt.Sprintf(`"other":%q,"w"`, specifier), 1)
		lock := strings.Replace(f["pnpm-lock.yaml"], "      w:\n", fmt.Sprintf("      other:\n        specifier: %s\n        version: %s\n      w:\n", specifier, version), 1)
		f["pnpm-lock.yaml"] = lock + snapshot
	}
	const host = "  h@1.0.0:\n    resolution: {integrity: sha512-x}\n"
	bundle := func(value string) map[string]string {
		return files("w", []string{"2.0.0", "2.1.0", "2.2.0"}, host+"    bundledDependencies:"+value+"\n")
	}
	plain := func() map[string]string { return files("w", []string{"2.0.0", "2.1.0", "2.2.0"}, "") }
	folder := plain()
	other(folder, "file:./dist", "leaf@file:dist", "  leaf@file:dist: {}\n")
	folder["pnpm-lock.yaml"] = strings.Replace(folder["pnpm-lock.yaml"], "packages:\n\n", "packages:\n\n  leaf@file:dist:\n    resolution: {directory: dist, type: directory}\n\n", 1)
	folder["dist/package.json"] = real
	link := plain()
	other(link, "link:./dist", "link:dist", "")
	link["dist/package.json"] = real
	member := plain()
	other(member, "link:./packages/x", "link:packages/x", "")
	member["packages/x/package.json"] = real
	member["pnpm-workspace.yaml"] = "packages:\n  - packages/*\n"
	member["pnpm-lock.yaml"] = strings.Replace(member["pnpm-lock.yaml"], "\npackages:", "\n  packages/x: {}\n\npackages:", 1)
	for _, tt := range []struct {
		name  string
		after map[string]string
		state string
	}{
		{"none affected", plain(), "observed_zero"},
		{"folder whose manifest names the package", folder, "refused"},
		{"linked folder whose manifest names the package", link, "refused"},
		{"workspace member linked under another name", member, "inconclusive"},
		{"copy bundled in another package", bundle("\n      - leaf"), "inconclusive"},
		{"copy bundled for another bundled package", bundle("\n      - mid"), "inconclusive"},
		{"every dependency bundled", bundle(" true"), "inconclusive"},
		{"nothing bundled", bundle(" false"), "observed_zero"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			repo := filepath.Join(dir, "project")
			if err := os.Mkdir(repo, 0700); err != nil {
				t.Fatal(err)
			}
			frozenFixture(t, dir, repo)
			if err := os.Rename(filepath.Join(dir, "bin", "npm"), filepath.Join(dir, "bin", "pnpm")); err != nil {
				t.Fatal(err)
			}
			before := captureOutcomeFiles(t, dir, repo, "", "before", "pnpm", files("a b", []string{"1.0.0", "1.0.0"}, ""),
				`{"advisories":{"1001":{"id":1001,"github_advisory_id":"GHSA-aaaa-aaaa-aaaa","module_name":"leaf","title":"Synthetic advisory","url":"https://github.com/advisories/GHSA-aaaa-aaaa-aaaa","severity":"high","vulnerable_versions":"<2.0.0","findings":[{"version":"1.0.0","paths":[".>a>leaf",".>b>leaf"]}]}},"metadata":{"vulnerabilities":{"high":1}}}`)
			after := captureOutcomeFiles(t, dir, repo, before.Revision, "after", "pnpm", tt.after, `{"advisories":{},"metadata":{"vulnerabilities":{"total":0,"high":0}}}`)
			got, err := outcome(repo, put(t, filepath.Join(dir, "before.json"), before), put(t, filepath.Join(dir, "after.json"), after))
			if tt.state == "refused" {
				if err == nil || !strings.Contains(err.Error(), "installed copy evidence is partial (unsupported_") {
					t.Fatalf("an incomplete capture gave state %s, cleared %d, %v", got.State, got.Cleared, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := 0
			if tt.state == "observed_zero" {
				want = 1
			}
			if got.State != tt.state || got.Original != 1 || got.Cleared != want || len(got.SeveralCopiesCleared) != want {
				t.Fatalf("state %s, cleared %d of %d, several %+v, transitions %+v", got.State, got.Cleared, got.Original, got.SeveralCopiesCleared, got.Comparison.WholeTransitions)
			}
		})
	}
}

// yarn.lock names neither the package in a local directory nor a bundled copy, so no Yarn capture
// shows that it has every copy.
func TestOutcomeSeveralCopiesStayUndecidedForYarn(t *testing.T) {
	entry := func(name, version, specs, needs string) string {
		if needs != "" {
			needs = "  dependencies:\n" + needs
		}
		return fmt.Sprintf("%s:\n  version %q\n  resolved \"https://registry.yarnpkg.com/%s/-/%s-%s.tgz#0123456789012345678901234567890123456789\"\n%s\n", specs, version, name, name, version, needs)
	}
	osv := func(hosts string, versions ...string) []byte {
		var packages []string
		for _, host := range strings.Fields(hosts) {
			packages = append(packages, fmt.Sprintf(`{"package":{"name":%q,"version":"1.0.0","ecosystem":"npm"}}`, host))
		}
		for _, version := range versions {
			found := ""
			if version[0] == '1' {
				found = `,"groups":[{"ids":["GHSA-aaaa-aaaa-aaaa"],"aliases":["GHSA-aaaa-aaaa-aaaa"],"max_severity":"7.5"}],"vulnerabilities":[{"id":"GHSA-aaaa-aaaa-aaaa","summary":"Synthetic advisory","affected":[{"package":{"ecosystem":"npm","name":"leaf"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"2.0.0"}]}]}]}]`
			}
			packages = append(packages, fmt.Sprintf(`{"package":{"name":"leaf","version":%q,"ecosystem":"npm"}%s}`, version, found))
		}
		return []byte(`{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[` + strings.Join(packages, ",") + `]}]}`)
	}
	for name, local := range map[string]bool{"registry copies only": false, "folder whose manifest is not in the commit": true} {
		t.Run(name, func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			repo := filepath.Join(dir, "project")
			if err := os.MkdirAll(filepath.Join(repo, "dist"), 0700); err != nil {
				t.Fatal(err)
			}
			commit, capture := yarnJourneyFixture(t, dir, repo)
			const head, w = "# yarn lockfile v1\n\n\n", "    a \"^1.0.0\"\n    b \"^1.0.0\"\n"
			hosts := entry("a", "1.0.0", "a@^1.0.0", "    leaf \">=1.0.0\"\n") + entry("b", "1.0.0", "b@^1.0.0", "    leaf \">=1.0.1\"\n")
			commit(map[string][]byte{
				"package.json": []byte(`{"name":"app","private":true,"dependencies":{"w":"^1.0.0"}}`),
				"yarn.lock":    []byte(head + hosts + entry("leaf", "1.0.1", `"leaf@>=1.0.0", "leaf@>=1.0.1"`, "") + entry("w", "1.0.0", "w@^1.0.0", w)),
			})
			before := capture(osv("a b w", "1.0.1"), 1)
			extra, lock := "", head+hosts+entry("leaf", "2.0.0", `"leaf@>=1.0.0"`, "")+entry("leaf", "2.1.0", `"leaf@>=1.0.1"`, "")
			if local {
				extra = `,"other":"file:./dist"`
				lock += "\"other@file:./dist\":\n  version \"1.5.0\"\n"
			}
			commit(map[string][]byte{
				"package.json": []byte(`{"name":"app","private":true,"dependencies":{"a":"^1.0.0","b":"^1.0.0"` + extra + `}}`),
				"yarn.lock":    []byte(lock), ".gitignore": []byte("dist/package.json\n"),
				"dist/index.js": {}, "dist/package.json": []byte(`{"name":"leaf","version":"1.5.0"}`),
			})
			after := capture(osv("a b", "2.0.0", "2.1.0"), 0)
			got, err := outcome(repo, put(t, filepath.Join(dir, "before.json"), before), put(t, filepath.Join(dir, "after.json"), after))
			if err != nil {
				t.Fatal(err)
			}
			if got.State != "inconclusive" || got.Cleared != 0 || len(got.SeveralCopiesCleared) != 0 {
				t.Fatalf("state %s, cleared %d of %d, several %+v", got.State, got.Cleared, got.Original, got.SeveralCopiesCleared)
			}
		})
	}
}

func TestOutcomeRejectsLostAdvisoryAsRepair(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	first := capture("1.0.0", true)
	put(t, filepath.Join(repo, "readme"), []byte("unrelated"))
	last := capture("1.0.0", false)
	got, err := outcome(repo, put(t, filepath.Join(dir, "before.json"), first), put(t, filepath.Join(dir, "after.json"), last))
	if err != nil || got.State != "unchanged_control" {
		t.Fatalf("same lock %q %v", got.State, err)
	}
}

func TestAffectedCopyCounts(t *testing.T) {
	items := []intake.Association{
		{ProjectID: "a", CopyID: "first", PackageScope: "prod", AdvisoryID: "a"},
		{ProjectID: "a", CopyID: "first", PackageScope: "prod", AdvisoryID: "b"},
		{ProjectID: "b", CopyID: "first", PackageScope: "dev", AdvisoryID: "c"},
		{ProjectID: "b", CopyID: "other", PackageScope: "unknown", AdvisoryID: "d"},
	}
	got := countCopies(items)
	if got.All != 3 || got.Production != 1 || got.Unknown != 1 {
		t.Fatal(got)
	}
}

func TestAffectedVersionStillPresent(t *testing.T) {
	items := []intake.Association{{ProjectID: "a", Name: "lib", Version: "1"}}
	original := intake.Versions{"a": {"lib": {"1"}}}
	for _, trial := range []intake.Versions{{}, {"a": {"lib": {"1", "2"}}}} {
		if changedVersions(items, original, trial) {
			t.Fatal(trial)
		}
	}
}
