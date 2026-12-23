package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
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
	put(t, filepath.Join(repo, "package.json"), []byte(manifest))
	put(t, filepath.Join(repo, "package-lock.json"), []byte(lock))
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
	if err := json.Unmarshal(get(t, "../../audit/testdata/compare/contexts/npm.json"), &context); err != nil {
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
func leafLock(direct bool, copies map[string]string) (manifest, lock string) {
	host := func(location string) string {
		return fmt.Sprintf(`%q:{"version":"1.0.0","dependencies":{"leaf":"*"}}`, location)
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

// The lock need not show every installed copy, so nothing here is ever cleared.
func TestOutcomeExplainsUnpairedCopies(t *testing.T) {
	const shared, belowV, hostB = "node_modules/leaf", "node_modules/v/node_modules/a/node_modules/leaf", "node_modules/b/node_modules/leaf"
	version := func(v string) string { return fmt.Sprintf(`{"version":%q}`, v) }
	for _, tt := range []struct {
		name, affected, hostB, reported string
		state, locked, reason           string
		advisories                      []string // in the changed capture, as "source ID range"; the same one by default
	}{
		{"none in the range", "<2.0.0", "2.1.0", "", "inconclusive", "none", "Several copies. None of the versions listed here is in the affected range listed here.", nil},
		{"one still reported", "<2.0.0", "1.5.0", hostB, "findings_present", "some", "Several copies. A version listed here is in the affected range listed here, or the changed capture still reports this advisory.", nil},
		{"one in the range but not reported", "<2.0.0", "1.5.0", "", "inconclusive", "some", "Several copies. A version listed here is in the affected range listed here, or the changed capture still reports this advisory.", nil},
		{"unreadable range", "<2.0.0 || newest", "2.1.0", "", "inconclusive", "unknown", "Several copies. The lock file does not show whether a copy is affected by this advisory.", nil},
		{"same title under another ID", "<2.0.0", "2.1.0", hostB, "findings_present", "unknown", "Several copies. The lock file does not show whether a copy is affected by this advisory.",
			[]string{"1002 GHSA-bbbb-bbbb-bbbb >=2.1.0 <2.1.5"}},
		{"two advisories share its IDs", "<2.0.0", "2.1.0", hostB, "findings_present", "unknown", "Several copies. The lock file does not show whether a copy is affected by this advisory.",
			[]string{"1001 GHSA-bbbb-bbbb-bbbb >=2.1.0 <2.1.5", "1002 GHSA-aaaa-aaaa-aaaa >=2.1.0 <2.1.5"}},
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
			report := func(advisories []string, nodes ...string) string {
				if len(nodes) == 0 {
					return `{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"total":0}}}`
				}
				places, _ := json.Marshal(nodes)
				var via, part []string
				for _, advisory := range advisories {
					part = strings.SplitN(advisory, " ", 3)
					via = append(via, fmt.Sprintf(`{"source":%s,"name":"leaf","dependency":"leaf","title":"Synthetic advisory","url":"https://github.com/advisories/%s","severity":"high","range":%q}`, part[0], part[1], part[2]))
				}
				return fmt.Sprintf(`{"auditReportVersion":2,"vulnerabilities":{"leaf":{"name":"leaf","severity":"high","range":%q,"isDirect":false,"effects":[],"nodes":%s,"via":[%s],"fixAvailable":true}},"metadata":{"vulnerabilities":{"high":1,"total":1}}}`, part[2], places, strings.Join(via, ","))
			}
			first := []string{"1001 GHSA-aaaa-aaaa-aaaa " + tt.affected}
			advisories := tt.advisories
			if advisories == nil {
				advisories = first
			}
			manifest, lock := leafLock(true, map[string]string{shared: version("1.0.0"), belowV: version("1.0.1")})
			before := captureOutcomeLock(t, dir, repo, "", "before", manifest, lock, report(first, shared, belowV))
			manifest, lock = leafLock(false, map[string]string{shared: version("2.0.0"), hostB: version(tt.hostB), "node_modules/c/node_modules/leaf": version("2.2.0")})
			var nodes []string
			if tt.reported != "" {
				nodes = append(nodes, tt.reported)
			}
			after := captureOutcomeLock(t, dir, repo, before.Revision, "after", manifest, lock, report(advisories, nodes...))
			got, err := outcome(repo, put(t, filepath.Join(dir, "before.json"), before), put(t, filepath.Join(dir, "after.json"), after))
			if err != nil {
				t.Fatal(err)
			}
			if got.State != tt.state || got.Original != 2 || got.Cleared != 0 || got.Packages[0].Cleared != 0 || got.Complete {
				t.Fatalf("state %s, cleared %d of %d", got.State, got.Cleared, got.Original)
			}
			want := []string{"2.0.0", tt.hostB, "2.2.0"}
			slices.Sort(want)
			if len(got.UnpairedCopies) != 1 {
				t.Fatalf("unpaired = %+v", got.UnpairedCopies)
			}
			item := got.UnpairedCopies[0]
			if item.Project != "npm:." || item.Name != "leaf" || item.CopiesBefore != 2 || item.CopiesAfter != 3 || item.AffectedRange != tt.affected ||
				!slices.Equal(item.VersionsAfter, want) || item.LockedAffected != tt.locked || item.Reason != tt.reason ||
				!slices.ContainsFunc(got.Comparison.Parts[0].Targets, func(o comparison.TargetResult) bool { return o.RowID == item.RowID }) {
				t.Fatalf("unpaired = %+v", item)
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
