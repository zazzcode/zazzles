package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/plansteps"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// exploitedCatalog answers the request for the list of known-exploited advisories with one entry, and
// counts the requests.
func exploitedCatalog(asked *int) (*http.Response, error) {
	*asked++
	return releaseReply([]byte(`{"title":"CISA Catalog of Known Exploited Vulnerabilities","catalogVersion":"2026.01.01","dateReleased":"2026-01-01T00:00:00.0000Z","count":1,` +
		`"vulnerabilities":[{"cveID":"CVE-2026-0001","dateAdded":"2026-01-01","requiredAction":"Update.","dueDate":"2026-02-01","knownRansomwareCampaignUse":"Unknown"}]}`))
}

// planOfReport gives the one project of the plan of recordOfReport.
func planOfReport(t *testing.T, sources string, advisories adviceTransport, change func(manifest, lock, report map[string]any)) remediationplan.Project {
	t.Helper()
	return recordOfReport(t, sources, advisories, change).Projects[0]
}

// recordOfReport ingests the fixture with a changed npm report. The report is changed before the fixture
// is read, and the lockfile and manifest with it.
func recordOfReport(t *testing.T, sources string, advisories adviceTransport, change func(manifest, lock, report map[string]any), flags ...string) remediationplan.Record {
	t.Helper()
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	env.advisoryTransport = advisories
	env.advisoryWait = func(context.Context, time.Duration) error { return nil }
	files := map[string]map[string]any{"package.json": {}, "package-lock.json": {}, "all.json": {}}
	for name, into := range files {
		if err := json.Unmarshal(get(t, filepath.Join(target, name)), &into); err != nil {
			t.Fatal(err)
		}
	}
	change(files["package.json"], files["package-lock.json"], files["all.json"])
	files["prod.json"] = files["all.json"]
	for name, value := range files {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(target, name), data)
	}
	out := filepath.Join(dir, "out")
	expect(t, 0, env, append([]string{"ingest", "--target", target, "--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"),
		"--out", out, "--sources", sources, "--remediation-facts", "--min-release-age=0"}, flags...)...)
	expect(t, 0, env, "query", "validate", "--bundle", out)
	r := savedPlan(t, out)
	if p := r.Projects[0]; p.Beside == nil {
		t.Fatalf("nothing stands beside the plan: %+v", p.Open)
	}
	return r
}

// advisoriesOfGitHub gives the three advisories of the report the IDs by which OSV is asked.
func advisoriesOfGitHub(t *testing.T) func(_, _, report map[string]any) {
	return func(_, _, report map[string]any) {
		n := 0
		for _, v := range report["vulnerabilities"].(map[string]any) {
			for _, via := range v.(map[string]any)["via"].([]any) {
				if advisory, ok := via.(map[string]any); ok {
					n++
					advisory["url"] = fmt.Sprintf("https://github.com/advisories/GHSA-2222-3333-444%d", 1+n)
				}
			}
		}
		if n != 3 {
			t.Fatalf("the report has %d advisories", n)
		}
	}
}

// osvRecord is OSV's answer for the advisory that a request names.
func osvRecord(r *http.Request, aliases string) (*http.Response, error) {
	return releaseReply([]byte(`{"id":"` + path.Base(r.URL.Path) + `","aliases":[` + aliases + `],"modified":"2026-01-01T00:00:00Z","summary":"s","details":"d","affected":[]}`))
}

// npm names an advisory by its GHSA ID, and the CVE by which the list of known-exploited advisories is
// asked comes from OSV. Without that answer nobody asks the list, and the record does not say it was read.
func TestExploitedListIsReadOnlyWhenItAnswered(t *testing.T) {
	const listed, unlisted, none = `"CVE-2026-0001"`, `"CVE-2026-0002"`, ``
	for _, tc := range []struct {
		name, sources string
		osv           int
		aliases       string
		requests      int
		list          string
		entries       int
	}{
		{"OSV answers", "osv,kev", 200, listed, 1, "read", 3},
		{"OSV answers, and the list has none", "osv,kev", 200, unlisted, 1, "read", 0},
		{"OSV answers, and names no CVE", "osv,kev", 200, none, 0, "read", 0},
		{"OSV fails", "osv,kev", 400, listed, 0, "not_read", 0},
		{"OSV has no record", "osv,kev", 404, listed, 0, "not_read", 0},
		{"OSV fails, and the list is not selected", "osv", 400, listed, 0, "not_read", 0},
		{"OSV answers, and the list is not selected", "osv", 200, listed, 0, "not_read", 0},
		{"OSV names no CVE, and the list is not selected", "osv", 200, none, 0, "not_read", 0},
		{"OSV is not selected", "kev", 200, listed, 0, "not_read", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked := 0
			p := planOfReport(t, tc.sources, func(r *http.Request) (*http.Response, error) {
				if r.URL.Host == "www.cisa.gov" {
					return exploitedCatalog(&asked)
				}
				if tc.osv != 200 {
					return &http.Response{StatusCode: tc.osv, Body: http.NoBody}, nil
				}
				return osvRecord(r, tc.aliases)
			}, advisoriesOfGitHub(t))
			if got := p.Beside.Exploited; asked != tc.requests || got.List != tc.list || len(got.Entries) != tc.entries {
				t.Errorf("%d requests, list %s with %d entries, want %d, %s and %d", asked, got.List, len(got.Entries), tc.requests, tc.list, tc.entries)
			}
		})
	}
}

// A "not found" is saved in the shared cache like an answer, and an offline run calls both "cached". The
// list counts as read only where a catalog and the records were read, whatever the word is.
func TestSavedNotFoundIsNoAnswer(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name         string
		osv, catalog int
		aliases      string
		list         string
		entries      int
	}{
		{"there is no catalog", 200, 404, `"CVE-2026-0001"`, "not_read", 0},
		{"a catalog that lists them", 200, 200, `"CVE-2026-0001"`, "read", 3},
		{"a catalog that lists none of them", 200, 200, `"CVE-2026-0002"`, "read", 0},
		{"there is no record", 404, 200, ``, "not_read", 0},
		{"records that name no CVE", 200, 200, ``, "read", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := t.TempDir()
			for i, flags := range [][]string{nil, {"--offline"}, nil} {
				var asked atomic.Int32
				r := recordOfReport(t, "osv,kev", func(r *http.Request) (*http.Response, error) {
					asked.Add(1)
					switch status := map[bool]int{true: tc.catalog, false: tc.osv}[r.URL.Host == "www.cisa.gov"]; {
					case status != 200:
						return &http.Response{StatusCode: status, Body: http.NoBody}, nil
					case r.URL.Host == "www.cisa.gov":
						return exploitedCatalog(new(int))
					}
					return osvRecord(r, tc.aliases)
				}, advisoriesOfGitHub(t), append(flags, "--cache-dir", cache)...)
				if (asked.Load() == 0) != (i == 1) {
					t.Errorf("run %d: %d requests; only the offline run reads the cache", i+1, asked.Load())
				}
				if got := r.Projects[0].Beside.Exploited; got.List != tc.list || len(got.Entries) != tc.entries {
					t.Errorf("run %d: list %s with %d entries, want %s and %d; the sources are %+v", i+1, got.List, len(got.Entries), tc.list, tc.entries, r.Run.Sources)
				}
			}
		})
	}
}

// The states of a source are those that Audit saved for the advisories, with and without recommendations. A
// failed lookup is not called fetched, and a list that nobody asked has no answer.
func TestSourcesHaveTheSavedStates(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name           string
		osv            int
		cached         bool // an online run filled the cache, and the run is offline
		osvIs, catalog []string
	}{
		{"both answer", 200, false, []string{"fetched"}, []string{"fetched"}},
		{"OSV fails", 500, false, []string{"unavailable (failed)"}, []string{"not_applicable"}},
		{"OSV has no record", 404, false, []string{"unavailable (not_found)"}, []string{"not_applicable"}},
		{"both answered from the cache", 200, true, []string{"cached"}, []string{"cached"}},
		{"the cache has no record", 404, true, []string{"cached"}, []string{"not_applicable"}},
		{"the cache has nothing", 500, true, []string{}, []string{}},
	} {
		for _, recommendations := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, recommendations %v", tc.name, recommendations), func(t *testing.T) {
				cache, asked := t.TempDir(), 0
				run := func(flags ...string) remediationplan.Record {
					return recordOfReport(t, "osv,kev", func(r *http.Request) (*http.Response, error) {
						if r.URL.Host == "www.cisa.gov" {
							return exploitedCatalog(&asked)
						}
						if tc.osv != 200 {
							return &http.Response{StatusCode: tc.osv, Body: http.NoBody}, nil
						}
						return osvRecord(r, `"CVE-2026-0001"`)
					}, advisoriesOfGitHub(t), append(flags, "--cache-dir", cache, fmt.Sprintf("--remediation-facts=%v", recommendations))...)
				}
				r := run()
				if tc.cached {
					r = run("--offline")
				}
				want := []remediationplan.AdvisorySource{{Name: "CISA KEV", Statuses: tc.catalog}, {Name: "OSV", Statuses: tc.osvIs}}
				if !reflect.DeepEqual(r.Run.Sources, want) || (asked == 0) != (tc.osv != 200) {
					t.Errorf("%+v after %d requests for the list, want %+v", r.Run.Sources, asked, want)
				}
			})
		}
	}
}

// The names and the words of the sources are those that Audit saves with its recommendations. An
// advisory without a saved state adds none.
func TestSourcesAreNamedAsInTheRecommendations(t *testing.T) {
	f := model.Findings{Run: &model.RunRecord{Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{Sources: []string{"osv", "nvd", "kev", "epss"}}}}}
	project := model.Project{Dir: "app"}
	for _, state := range []string{"skipped", "fetched", "failed", "not_applicable", "cached", "not_found"} {
		project.Libraries = append(project.Libraries, model.Library{Name: state, Advisories: []model.Advisory{
			{Enrichment: &model.Enrichment{Status: model.SourceStatus{OSV: state, NVD: state, KEV: state, EPSS: state}}}}})
	}
	var saved facts.ProjectCandidates
	recordCandidateSources(&saved, project, f.Run)
	var want []remediationplan.AdvisorySource
	for _, s := range saved.AdvisorySources {
		want = append(want, remediationplan.AdvisorySource{Name: s.Name, Statuses: strings.Split(s.Status, ", ")})
	}
	project.Libraries = append(project.Libraries, model.Library{Name: "nobody asked", Advisories: []model.Advisory{{}}})
	f.Projects = []model.Project{project}
	if got := plansteps.RunOf(f, "").Sources; len(want) != 4 || !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, want %+v", got, want)
	}
}

// A project of which one lockfile could not be audited keeps the findings of the other one. Nobody then
// says that all installed versions were compared.
func TestChecksOfAProjectThatFailedInPart(t *testing.T) {
	fakeTools(t)
	root := t.TempDir()
	target, out := filepath.Join(root, "target"), filepath.Join(root, "out")
	put(t, filepath.Join(target, "uv.lock"), fixture(t, "osv-scanner/uv", "uv.lock"))
	put(t, filepath.Join(target, "poetry.lock"), fixture(t, "osv-scanner/poetry", "poetry.lock"))
	put(t, filepath.Join(root, "uv.json"), fixture(t, "osv-scanner/uv", "audit.json"))
	put(t, filepath.Join(root, "bad.json"), []byte("{bad"))
	expect(t, 3, testEnv(), "ingest", "--target", target, "--out", out, "--osv-python", ".::uv.lock="+filepath.Join(root, "uv.json"),
		"--osv-python", ".::poetry.lock="+filepath.Join(root, "bad.json"))
	got := savedPlan(t, out).Projects[0].Beside.Checks
	if got.Done[0] != "Installed versions were compared with the advisories." ||
		got.NotDone[0] != "That every installed version was compared: a part of this project's audit failed." {
		t.Errorf("%+v", got)
	}
}

// A package that is installed under an alias stays open, and is on the list. Its state does not depend on
// the name that the report gives it.
func TestExploitedPackageStaysOpenUnderItsAlias(t *testing.T) {
	const pkg, alias, id = "zazzles-fixture-stuck", "zz-alias", "GHSA-2222-3333-4444"
	for _, reported := range []string{pkg, alias} {
		t.Run(reported, func(t *testing.T) {
			asked := 0
			p := planOfReport(t, "osv,kev", func(r *http.Request) (*http.Response, error) {
				switch {
				case r.URL.Host == "www.cisa.gov":
					return exploitedCatalog(&asked)
				case strings.HasSuffix(r.URL.Path, id):
					return osvRecord(r, `"CVE-2026-0001"`)
				}
				return noAdvisoryLookup(r)
			}, func(manifest, lock, report map[string]any) {
				const wanted = "npm:" + pkg + "@1.0.0"
				packages := lock["packages"].(map[string]any)
				manifest["dependencies"].(map[string]any)[alias] = wanted
				packages[""].(map[string]any)["dependencies"].(map[string]any)[alias] = wanted
				packages["node_modules/"+alias] = map[string]any{"name": pkg, "version": "1.0.0", "resolved": "https://registry.npmjs.org/" + pkg + "/-/" + pkg + "-1.0.0.tgz"}
				report["vulnerabilities"].(map[string]any)[reported] = map[string]any{"name": reported, "isDirect": true, "severity": "critical", "range": "*",
					"nodes": []string{"node_modules/" + alias}, "fixAvailable": false, "via": []any{map[string]any{"source": 900, "name": reported, "title": "Stuck",
						"severity": "critical", "range": "*", "url": "https://github.com/advisories/" + id}}}
			})
			entries := p.Beside.Exploited.Entries
			if len(entries) != 1 || entries[0].ID != id || entries[0].Package != reported || entries[0].At[0].State != remediationplan.ExploitedOpen {
				t.Errorf("exploited: %+v", entries)
			}
			open := p.Beside.StaysOpen
			if len(open) != 1 || open[0].Severity != "critical" || len(open[0].Advisories) != 1 || open[0].Advisories[0].ID != id {
				t.Errorf("stays open: %+v", open)
			}
			if rows := p.Beside.Severity; rows[0].Critical != 1 || rows[len(rows)-1].Critical != 1 || rows[0].Unknown != 0 {
				t.Errorf("severity: %+v", rows)
			}
		})
	}
}

// A record that cannot be read costs the page, and the notice says so. It does not say that the file has
// another content.
func TestUnreadRecordIsSaid(t *testing.T) {
	stage := t.TempDir()
	if err := os.Mkdir(filepath.Join(stage, planName), 0o755); err != nil {
		t.Fatal(err)
	}
	notice, err := writePlanPage(stage)
	if err != nil || !strings.HasPrefix(notice, "plan page: not written: ") || strings.Contains(notice, "JSON") {
		t.Errorf("%q, %v", notice, err)
	}
}

// One folder can hold projects of two ecosystems, each with its own copies.
func TestCopiesAreThoseOfTheEcosystem(t *testing.T) {
	projects := []facts.ProjectCopies{{Dir: "app", Ecosystem: "one", Copies: []facts.Copy{{Name: "a"}}}, {Dir: "app", Ecosystem: "two", Copies: []facts.Copy{{Name: "b"}}},
		{Dir: "other", Ecosystem: "two", Copies: []facts.Copy{{Name: "c"}}}}
	for ecosystem, want := range map[string]string{"one": "a", "two": "b"} {
		if got := (planProject{Dir: "app", Ecosystem: ecosystem}).copies(projects); len(got) != 1 || got[0].Name != want {
			t.Errorf("%s: %+v, want %s", ecosystem, got, want)
		}
	}
	if got := (planProject{Dir: "app", Ecosystem: "three"}).copies(projects); got != nil {
		t.Errorf("a project without copies: %+v", got)
	}
}
