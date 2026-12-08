package enrich

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestComposerEnrichment(t *testing.T) {
	const pksa = "PKSA-aaaa-bbbb-cccc"
	const ghsa = "GHSA-f82v-jwr5-mffw"
	const events = `[{"introduced":"6.4.0"},{"fixed":"6.4.15"}]`
	for _, tc := range []struct {
		name, ecosystem, pkg, version, events, want, status string
		notFound, offline, unsupportedID                    bool
	}{
		{"exact", "Packagist", "Symfony/Http-Kernel", "v6.4.14", events, "6.4.15", fetched, false, false, false},
		{"wrong package", "Packagist", "symfony/cache", "v6.4.14", events, "", fetched, false, false, false},
		{"wrong ecosystem", "packagist", "symfony/http-kernel", "v6.4.14", events, "", fetched, false, false, false},
		{"wrong release line", "Packagist", "symfony/http-kernel", "v6.3.14", events, "", fetched, false, false, false},
		{"unknown ordering", "Packagist", "symfony/http-kernel", "dev-main", events, "", fetched, false, false, false},
		{"range with a malformed closing event", "Packagist", "symfony/http-kernel", "v6.4.14", `[{"introduced":"6.4.0"},{"fixed":"6.4.15","last_affected":"6.4.14"}]`, "", fetched, false, false, false},
		{"range with a bound but no fixed event", "Packagist", "symfony/http-kernel", "v6.4.14", `[{"introduced":"6.4.0"},{"limit":"6.4.15"}]`, "", fetched, false, false, false},
		{"fixed version still listed as affected", "Packagist", "symfony/http-kernel", "v6.4.14", events, "", fetched, false, false, false},
		{"missing", "", "", "v6.4.14", events, "", notFound, true, false, false},
		{"offline", "", "", "v6.4.14", events, "", "", false, true, false},
		{"unrecognized identifiers", "", "", "v6.4.14", events, "", notApplicable, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids := []string{pksa, "symfony/http-kernel/opaque.yml", ghsa}
			if tc.unsupportedID {
				ids = []string{"local-id", "GO-2024-1234", "GHSA-f82v-jwr5-mffw/private"}
			}
			library := model.Library{Name: "symfony/http-kernel", Version: tc.version,
				Fix:        model.Fix{Change: "unknown", Source: "tool", Unresolved: []string{ids[0]}},
				Advisories: []model.Advisory{{IDs: ids, Source: "composer", Severity: "unknown", Affected: ">=6.4.0,<6.4.15"}}}
			f := model.Findings{Projects: []model.Project{{Ecosystem: "php", Libraries: []model.Library{library}}}}
			called := 0
			client := newClient("dev", "", roundTripFunc(func(r *http.Request) (*http.Response, error) {
				called++
				if r.URL.String() != "https://api.osv.dev/v1/vulns/"+ghsa || r.Method != "GET" || r.Body != nil {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				versions := "[]"
				if tc.name == "fixed version still listed as affected" {
					versions = `["v6.4.15"]`
				}
				code, body := http.StatusOK, fmt.Sprintf(`{"id":%q,"affected":[{"package":{"ecosystem":%q,"name":%q},"versions":%s,"ranges":[{"type":"ECOSYSTEM","events":%s}]}]}`, ghsa, tc.ecosystem, tc.pkg, versions, tc.events)
				if tc.notFound {
					code, body = http.StatusNotFound, "{}"
				}
				return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
			}))
			if tc.offline {
				Clear(&f)
			} else {
				Apply(context.Background(), &f, NewCache(nil, time.Now, client, CacheOptions{}), []Source{OSV})
			}
			got := f.Projects[0].Libraries[0]
			if got.Fix.Target != tc.want || got.Fix.Available != (tc.want != "") ||
				got.Fix.Available == (len(got.Fix.Unresolved) != 0) || got.Advisories[0].Affected != library.Advisories[0].Affected {
				t.Fatalf("unexpected fix: %+v", got)
			}
			wantCalls := 1
			if tc.offline || tc.unsupportedID {
				wantCalls = 0
			}
			ad := got.Advisories[0]
			if called != wantCalls || !tc.offline && ad.Enrichment.Status.OSV != tc.status {
				t.Fatalf("requests=%d, advisory=%+v", called, ad)
			}
			if tc.want != "" && (got.Fix.Source != "osv" || got.Fix.Change != "patch" ||
				len(ad.Enrichment.OSV.Affected) != 1 || ad.Enrichment.OSV.Affected[0].Ranges[0].Events[0].Introduced != "6.4.0") {
				t.Fatalf("fix provenance: %+v", got)
			}
			if tc.name == "wrong package" || tc.name == "wrong ecosystem" {
				if len(ad.Enrichment.OSV.Affected) != 0 {
					t.Fatalf("attached unmatched package evidence: %+v", ad.Enrichment.OSV.Affected)
				}
			}
		})
	}
}
