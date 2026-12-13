package freshness

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

const advisoryRegistry = `{"name":"minimatch","versions":{"11.0.8":{"dependencies":{}}}}`

func advisoryPage(vulns, token string) string {
	if token != "" {
		token = `,"next_page_token":"` + token + `"`
	}
	return `{"vulns":[` + vulns + `]` + token + `}`
}

func registryTransport(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(advisoryRegistry))}, nil
}

func advisoryTransport(t *testing.T, osv func(page string) (int, string), seen *[]string) stubTransport {
	return func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "https://api.osv.dev/v1/query" || req.Method != http.MethodPost {
			t.Fatalf("unexpected request %s %s", req.Method, req.URL)
		}
		var query struct {
			Package struct{ Name, Ecosystem string }
			Token   string `json:"page_token"`
		}
		data, _ := io.ReadAll(req.Body)
		if json.Unmarshal(data, &query) != nil || query.Package.Name != "minimatch" || query.Package.Ecosystem != "npm" {
			t.Fatalf("unexpected query %s", data)
		}
		*seen = append(*seen, query.Token)
		status, body := osv(query.Token)
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
}

func TestCandidateAdvisoriesPagesAndFilters(t *testing.T) {
	const first = `{"id":"GHSA-2","affected":[
		{"package":{"name":"minimatch","ecosystem":"npm"},"ranges":[
			{"type":"GIT","repo":"https://example.test/r","events":[{"introduced":"0"},{"fixed":"abc"}]},
			{"type":"SEMVER","events":[{"introduced":"11.0.6"},{"last_affected":"11.0.9"}]}]},
		{"package":{"name":"other","ecosystem":"npm"},"versions":["1.0.0"]}]},
		{"id":"GHSA-gone","withdrawn":"2026-01-01T00:00:00Z","affected":[{"package":{"name":"minimatch","ecosystem":"npm"},"versions":["11.0.8"]}]}`
	const second = `{"id":"GHSA-1","affected":[{"package":{"name":"minimatch","ecosystem":"npm"},"versions":["9.0.0"]}]},
		{"id":"GHSA-unrelated","affected":[{"package":{"name":"minimatch","ecosystem":"PyPI"},"versions":["1"]}]}`
	var seen []string
	store := testStore(t, t.TempDir(), candidateNow, time.Hour)
	client := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), store)
	client.CheckAdvisories(advisoryTransport(t, func(token string) (int, string) {
		if token == "" {
			return 200, advisoryPage(first, "next")
		}
		return 200, advisoryPage(second, "")
	}, &seen))
	pkg := client.Package(t.Context(), "minimatch", true)
	if !pkg.AdvisoriesChecked || pkg.AdvisoryReason != "" || len(seen) != 2 || seen[0] != "" || seen[1] != "next" {
		t.Fatalf("unexpected advisory evidence %+v, pages %v", pkg, seen)
	}
	if len(pkg.Advisories) != 2 || pkg.Advisories[0].ID != "GHSA-1" || pkg.Advisories[1].ID != "GHSA-2" {
		t.Fatalf("withdrawn or unrelated advisories kept: %+v", pkg.Advisories)
	}
	affected := pkg.Advisories[1].Affected
	if len(affected) != 1 || len(affected[0].Ranges) != 2 || affected[0].Ranges[0].Type != "GIT" ||
		affected[0].Ranges[1].Events[1].LastAffected != "11.0.9" || affected[0].Ranges[0].Repo != "" {
		t.Fatalf("affected entry was not reduced to the package: %+v", affected)
	}
	snapshot := client.Snapshot()
	data, err := EncodeCandidateSnapshot(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeCandidateSnapshot(data); err != nil {
		t.Fatalf("advisory evidence does not replay: %v", err)
	}
	// A current shared-cache hit reuses the advisory pages without another OSV request.
	cached := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), store)
	cached.CheckAdvisories(advisoryTransport(t, nil, &seen))
	if again := cached.Package(t.Context(), "minimatch", true); len(again.Advisories) != 2 || !again.AdvisoriesChecked {
		t.Fatalf("cached advisories lost: %+v", again)
	}
}

func TestCandidateAdvisoryFailuresDoNotFailTheSearch(t *testing.T) {
	var seen []string
	for name, run := range map[string]struct {
		offline bool
		osv     func(string) (int, string)
		reason  string
	}{
		"offline":     {offline: true, reason: "advisories_offline"},
		"unavailable": {osv: func(string) (int, string) { return 503, "" }, reason: "advisories_unavailable"},
		"malformed":   {osv: func(string) (int, string) { return 200, "{" }, reason: "advisories_unavailable"},
		"oversized": {osv: func(string) (int, string) {
			return 200, `{"vulns":[],"pad":"` + strings.Repeat("x", advisoryPageBytes) + `"}`
		}, reason: "advisories_limit"},
		"endless pages": {osv: func(string) (int, string) { return 200, advisoryPage("", "again") }, reason: "advisories_limit"},
	} {
		t.Run(name, func(t *testing.T) {
			seen = nil
			client := NewCandidateClient(candidateNow, false, stubTransport(registryTransport))
			client.CheckAdvisories(advisoryTransport(t, run.osv, &seen))
			if run.offline {
				// Seed the shared cache so the registry document itself is available offline.
				store := testStore(t, t.TempDir(), candidateNow, time.Hour)
				warm := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), store)
				warm.Package(t.Context(), "minimatch", true)
				client = sharedCandidateClient(candidateNow, true, stubTransport(registryTransport), store)
				client.CheckAdvisories(advisoryTransport(t, nil, &seen))
			}
			pkg := client.Package(t.Context(), "minimatch", true)
			if pkg.Releases == nil || pkg.AdvisoriesChecked || pkg.Advisories != nil || pkg.AdvisoryReason != run.reason {
				t.Fatalf("%s: unexpected record %+v", name, pkg)
			}
			if data, err := EncodeCandidateSnapshot(client.Snapshot()); err != nil {
				t.Fatal(err)
			} else if _, err := DecodeCandidateSnapshot(data); err != nil {
				t.Fatalf("reason does not replay: %v", err)
			}
		})
	}
}

func TestCandidateAdvisoriesAreOptIn(t *testing.T) {
	client := NewCandidateClient(candidateNow, false, stubTransport(registryTransport))
	if pkg := client.Package(t.Context(), "minimatch", true); pkg.AdvisoriesChecked || pkg.AdvisoryReason != "" || false {
		t.Fatalf("advisories fetched without opt-in: %+v", pkg)
	}
}

func TestCandidateAdvisoryPageBodies(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		checked    bool
	}{
		{"null", `null`, false},
		{"error envelope", `{"code":13,"message":"internal error"}`, false},
		{"error with page field", `{"error":{"message":"internal error"},"vulns":[]}`, false},
		{"broken JSON", `{`, false},
		{"array", `[]`, false},
		{"unknown fields only", `{"metadata":true}`, false},
		{"null vulnerabilities", `{"vulns":null}`, false},
		{"wrong vulnerability list type", `{"vulns":{}}`, false},
		{"null advisory", `{"vulns":[null]}`, false},
		{"advisory without ID", `{"vulns":[{}]}`, false},
		{"advisory without affected evidence", `{"vulns":[{"id":"OSV-example"}]}`, false},
		{"null affected evidence", `{"vulns":[{"id":"OSV-example","affected":null}]}`, false},
		{"empty affected evidence", `{"vulns":[{"id":"OSV-example","affected":[]}]}`, false},
		{"null affected entry", `{"vulns":[{"id":"OSV-example","affected":[null]}]}`, false},
		{"empty affected entry", `{"vulns":[{"id":"OSV-example","affected":[{}]}]}`, false},
		{"null affected range", `{"vulns":[{"id":"OSV-example","affected":[{"ranges":[null]}]}]}`, false},
		{"empty affected range", `{"vulns":[{"id":"OSV-example","affected":[{"ranges":[{}]}]}]}`, false},
		{"blank affected range type", `{"vulns":[{"id":"OSV-example","affected":[{"ranges":[{"type":" "}]}]}]}`, false},
		{"blank affected package name", `{"vulns":[{"id":"OSV-example","affected":[{"package":{"name":" ","ecosystem":"npm"}}]}]}`, false},
		{"blank affected package ecosystem", `{"vulns":[{"id":"OSV-example","affected":[{"package":{"name":"other","ecosystem":" "}}]}]}`, false},
		{"null token", `{"next_page_token":null}`, false},
		{"wrong token type", `{"next_page_token":1}`, false},
		{"empty object", " \n{}\t", true},
		{"empty vulnerabilities", `{"vulns":[]}`, true},
		{"additive metadata", `{"vulns":[],"metadata":{"revision":1}}`, true},
		{"withdrawn advisory", `{"vulns":[{"id":"OSV-example","withdrawn":"2026-01-01T00:00:00Z"}]}`, true},
		{"unrelated affected package", advisoryPage(`{"id":"OSV-example","affected":[{"package":{"name":"other","ecosystem":"npm"},"versions":["1.0.0"]}]}`, ""), true},
		{"package-less Git range", advisoryPage(`{"id":"OSV-example","affected":[{"ranges":[{"type":"GIT","repo":"https://example.test/r","events":[{"introduced":"0"}]}]}]}`, ""), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var seen []string
			client := NewCandidateClient(candidateNow, false, stubTransport(registryTransport))
			client.CheckAdvisories(advisoryTransport(t, func(string) (int, string) { return 200, tc.body }, &seen))
			pkg := client.Package(t.Context(), "minimatch", true)
			wantReason := "advisories_unavailable"
			if tc.checked {
				wantReason = ""
			}
			if pkg.AdvisoriesChecked != tc.checked || pkg.Advisories != nil || pkg.AdvisoryReason != wantReason || len(seen) != 1 {
				t.Fatalf("checked=%t advisories=%v reason=%q requests=%d, want checked=%t and reason=%q with one request",
					pkg.AdvisoriesChecked, pkg.Advisories, pkg.AdvisoryReason, len(seen), tc.checked, wantReason)
			}
		})
	}
}

func TestCandidateAdvisoryInvalidPageCache(t *testing.T) {
	const invalid = `{"code":13,"message":"internal error"}`
	const valid = `{"vulns":[]}`
	for _, tc := range []struct {
		name         string
		seed, warm   bool
		wantRequests int
	}{
		{"demand", false, false, 1},
		{"demand with invalid cache", true, false, 1},
		{"warming", false, true, 2},
		{"warming with invalid cache", true, true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := testStore(t, t.TempDir(), candidateNow, time.Hour)
			request, origin := string(advisoryPayload("npm", "minimatch", "")), cachedir.Origin(osvQuery)
			rel := "advisories/osv/" + cachedir.Key("query", request) + ".json"
			if tc.seed {
				store.Put(rel, cachedir.Entry{Source: cachedir.OSV, Request: request, Origin: origin,
					FetchedAt: candidateNow, Status: http.StatusOK, Body: []byte(invalid)})
			}
			var seen []string
			client := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), store)
			client.CheckAdvisories(advisoryTransport(t, func(string) (int, string) { return 200, invalid }, &seen))
			if tc.warm {
				client.WarmAdvisories(t.Context(), "npm", "minimatch")
				if client.limits.advisories != advisoryTotalBytes || len(client.Snapshot().Packages) != 0 {
					t.Fatal("warming changed the advisory budget or snapshot")
				}
			}
			pkg := client.Package(t.Context(), "minimatch", true)
			if pkg.AdvisoriesChecked || pkg.AdvisoryReason != "advisories_unavailable" || len(seen) != tc.wantRequests {
				t.Fatalf("checked=%t reason=%q requests=%d, want unavailable and %d requests",
					pkg.AdvisoriesChecked, pkg.AdvisoryReason, len(seen), tc.wantRequests)
			}
			if _, ok := store.Get(cachedir.OSV, rel, request, origin, nil); ok != tc.seed {
				t.Fatalf("invalid page cache present=%t, seeded=%t", ok, tc.seed)
			}
			if stat := store.Stats([]string{cachedir.OSV})[0]; stat.Hits != 0 {
				t.Fatalf("invalid page counted as a cache hit: %+v", stat)
			}
			wantBytes := int64(len(invalid))
			if tc.seed {
				wantBytes += int64(len(invalid))
			}
			if spent := advisoryTotalBytes - client.limits.advisories; spent != wantBytes {
				t.Fatalf("charged %d bytes, want %d", spent, wantBytes)
			}
			refresh := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), store)
			refresh.CheckAdvisories(advisoryTransport(t, func(string) (int, string) { return 200, valid }, &seen))
			if tc.warm {
				refresh.WarmAdvisories(t.Context(), "npm", "minimatch")
			}
			if pkg := refresh.Package(t.Context(), "minimatch", true); !pkg.AdvisoriesChecked || pkg.AdvisoryReason != "" || len(seen) != tc.wantRequests+1 {
				t.Fatalf("valid refresh left checked=%t reason=%q requests=%d", pkg.AdvisoriesChecked, pkg.AdvisoryReason, len(seen))
			}
			cached := sharedCandidateClient(candidateNow, false, stubTransport(registryTransport), store)
			cached.CheckAdvisories(advisoryTransport(t, nil, &seen))
			if pkg := cached.Package(t.Context(), "minimatch", true); !pkg.AdvisoriesChecked || pkg.AdvisoryReason != "" {
				t.Fatalf("refreshed advisory page missing from cache: %+v", pkg)
			}
		})
	}
}

func TestCandidateAdvisoryInvalidLaterPage(t *testing.T) {
	const advisory = `{"id":"OSV-example","affected":[{"package":{"name":"minimatch","ecosystem":"npm"},"versions":["11.0.8"]}]}`
	var seen []string
	client := NewCandidateClient(candidateNow, false, stubTransport(registryTransport))
	client.CheckAdvisories(advisoryTransport(t, func(token string) (int, string) {
		if token == "" {
			return 200, advisoryPage(advisory, "next")
		}
		return 200, `null`
	}, &seen))
	client.Package(t.Context(), "minimatch", true)
	if len(seen) != 2 || seen[1] != "next" {
		t.Fatalf("unexpected pages %v", seen)
	}
	data, err := EncodeCandidateSnapshot(client.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := DecodeCandidateSnapshot(data)
	if err != nil {
		t.Fatal(err)
	}
	pkg := snapshot.Packages["minimatch"]
	if pkg.Releases == nil || pkg.AdvisoriesChecked || pkg.Advisories != nil || pkg.AdvisoryReason != "advisories_unavailable" {
		t.Fatalf("later page failure did not replay as unavailable: %+v", pkg)
	}
}
