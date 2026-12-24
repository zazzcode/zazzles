package enrich

import (
	"context"
	"io"
	"net/http"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestReadAliases(t *testing.T) {
	const cve, pysec = "CVE-2025-45768", "PYSEC-2025-183"
	const last = `"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"last_affected":"2.10.1"}]}]`
	own := func(aliases, affected string) string {
		return `{"id":"` + cve + `","aliases":[` + aliases + `],"affected":[` + affected + `]}`
	}
	alias := func(name, more string) string {
		return `{"id":"` + pysec + `","aliases":["` + cve + `"]` + more + `,"affected":[{"package":{"name":"` + name + `","ecosystem":"PyPI"},` + last + `}]}`
	}
	fixed := func(introduced, end string) string {
		return `{"package":{"name":"pyjwt","ecosystem":"PyPI"},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"` + introduced + `"},{"fixed":"` + end + `"}]}]}`
	}
	for _, tc := range []struct {
		name, version, own, alias string
		asked, read, entries      int
	}{
		{"range in the alias", "2.1.0", own(`"`+pysec+`"`, ""), alias("pyjwt", ""), 2, 1, 1},
		{"other spelling of the name", "2.1.0", own(`"`+pysec+`"`, ""), alias("PyJWT", ""), 2, 1, 1},
		{"alias for another package", "2.1.0", own(`"`+pysec+`"`, ""), alias("other", ""), 2, 1, 0},
		{"withdrawn alias", "2.1.0", own(`"`+pysec+`"`, ""), alias("pyjwt", `,"withdrawn":"2026-01-01T00:00:00Z"`), 2, 0, 0},
		{"alias Audit cannot look up", "2.1.0", own(`"MAL-2025-1","`+pysec+`"`, ""), alias("pyjwt", ""), 1, 0, 0},
		{"alias not in OSV", "2.1.0", own(`"`+pysec+`"`, ""), "", 2, 1, 0},
		{"fixed release, version in two parts", "2.1", own(`"`+pysec+`"`, fixed("0", "2.15")), alias("pyjwt", ""), 1, 0, 1},
		{"fixed release of another line", "2.1", own(`"`+pysec+`"`, fixed("3.0", "3.1")), alias("pyjwt", ""), 2, 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var asked []string
			client := newClient("dev", "", roundTripFunc(func(req *http.Request) (*http.Response, error) {
				id := path.Base(req.URL.Path)
				asked = append(asked, id)
				body, status := tc.own, http.StatusOK
				if id == pysec {
					body = tc.alias
				}
				if body == "" {
					status = http.StatusNotFound
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			}))
			f := model.Findings{Projects: []model.Project{{Ecosystem: "python", Libraries: []model.Library{{Name: "pyjwt", Version: tc.version,
				Advisories: []model.Advisory{{IDs: []string{cve}, Source: "pip-audit"}}}}}}}
			Apply(context.Background(), &f, NewCache(nil, time.Now, client, CacheOptions{Workers: 1}), []Source{OSV})
			got := f.Projects[0].Libraries[0].Advisories[0].Enrichment.OSV
			if len(asked) != tc.asked || len(got.AliasRecords) != tc.read || len(got.Affected) != tc.entries {
				t.Fatalf("asked %v, OSV evidence %+v", asked, got)
			}
			if tc.read == 1 && tc.entries > 0 && !slices.ContainsFunc(got.Affected, func(a model.OSVAffected) bool { return a.Record == pysec }) {
				t.Fatalf("no entry names the alias: %+v", got.Affected)
			}
		})
	}
	// The tool can name a malware record that the preferred record does not list.
	if _, readable := AliasIDs(cve, []string{cve, "MAL-2025-1"}, nil); readable {
		t.Fatal("the tool's MAL record counts as read")
	}
	// An offline run whose cache lacks the alias adds nothing.
	store := openTestStore(t, t.TempDir(), time.Now, time.Hour)
	client := newClient("dev", "", roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if path.Base(req.URL.Path) == pysec {
			return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(own(`"`+pysec+`"`, "")))}, nil
	}))
	for _, offline := range []bool{false, true} {
		f := model.Findings{Projects: []model.Project{{Ecosystem: "python", Libraries: []model.Library{{Name: "pyjwt", Version: "2.1.0",
			Advisories: []model.Advisory{{IDs: []string{cve}, Source: "pip-audit"}}}}}}}
		Apply(context.Background(), &f, NewCache(store, time.Now, client, CacheOptions{Offline: offline}), []Source{OSV})
		if got := f.Projects[0].Libraries[0].Advisories[0].Enrichment.OSV; got == nil || got.AliasRecords != nil || offline && f.AdvisoryDetails != DetailsPartial {
			t.Fatalf("offline %t: %+v, details %s", offline, got, f.AdvisoryDetails)
		}
	}
	// A partial npm bound still names the fixed release.
	entries := []model.OSVAffected{{Ranges: []model.OSVRange{{Type: "ECOSYSTEM", Events: []model.OSVRangeEvent{{Introduced: "13.0"}, {Fixed: "14.2.30"}}}}}}
	if !namesFixedRelease("npm", "13.4.19", entries) || namesFixedRelease("npm", "12.3.0", entries) {
		t.Fatal("npm fixed release misread")
	}
}

// The details come from the record that the advisory's link names, when that is one of its IDs.
func TestShownRecordIsLookedUp(t *testing.T) {
	ids := []string{"CVE-2026-0001", "GHSA-2222-2222-2222", "GHSA-9999-9999-9999"}
	for url, want := range map[string]string{"": ids[1], model.GitHubAdvisoryURL + ids[2]: ids[2]} {
		f := model.Findings{Projects: []model.Project{{Ecosystem: "yarn", Libraries: []model.Library{{Name: "left", Version: "1.2.1",
			Advisories: []model.Advisory{{IDs: ids, URL: url}}}}}}}
		if rows := targets(&f); len(rows) != 1 || rows[0].osvID != want {
			t.Errorf("link %q: looked up %+v, want %s", url, rows[0].osvID, want)
		}
	}
}
