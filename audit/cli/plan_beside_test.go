package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// exploitedCatalog answers the request for the list of known-exploited advisories with one entry, and
// counts the requests.
func exploitedCatalog(asked *int) (*http.Response, error) {
	*asked++
	return releaseReply([]byte(`{"title":"CISA Catalog of Known Exploited Vulnerabilities","catalogVersion":"2026.01.01","dateReleased":"2026-01-01T00:00:00.0000Z","count":1,` +
		`"vulnerabilities":[{"cveID":"CVE-2026-0001","dateAdded":"2026-01-01","requiredAction":"Update.","dueDate":"2026-02-01","knownRansomwareCampaignUse":"Unknown"}]}`))
}

// planOfReport ingests the fixture with a changed npm report and gives its one project of the plan. The
// report is changed before the fixture is read, and the lockfile and manifest with it.
func planOfReport(t *testing.T, sources string, advisories adviceTransport, change func(manifest, lock, report map[string]any)) remediationplan.Project {
	t.Helper()
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	env.advisoryTransport = advisories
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
	expect(t, 0, env, "ingest", "--target", target, "--npm-all", filepath.Join(target, "all.json"), "--npm-prod", filepath.Join(target, "prod.json"),
		"--out", out, "--sources", sources, "--remediation-facts", "--min-release-age=0")
	expect(t, 0, env, "query", "validate", "--bundle", out)
	p := savedPlan(t, out).Projects[0]
	if p.Beside == nil {
		t.Fatalf("nothing stands beside the plan: %+v", p.Open)
	}
	return p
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
				return releaseReply([]byte(`{"id":"` + path.Base(r.URL.Path) + `","aliases":[` + tc.aliases + `],"modified":"2026-01-01T00:00:00Z","summary":"s","details":"d","affected":[]}`))
			}, func(_, _, report map[string]any) {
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
			})
			if got := p.Beside.Exploited; asked != tc.requests || got.List != tc.list || len(got.Entries) != tc.entries {
				t.Errorf("%d requests, list %s with %d entries, want %d, %s and %d", asked, got.List, len(got.Entries), tc.requests, tc.list, tc.entries)
			}
		})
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
					return releaseReply([]byte(`{"id":"` + id + `","aliases":["CVE-2026-0001"],"modified":"2026-01-01T00:00:00Z","summary":"s","details":"d","affected":[]}`))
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
