package freshness

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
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
