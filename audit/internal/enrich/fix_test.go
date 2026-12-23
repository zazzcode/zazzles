package enrich

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func unresolvedLibrary() model.Library {
	return model.Library{Name: "test/package", Version: "1.2.0",
		Advisories: []model.Advisory{
			{IDs: []string{"GHSA-f82v-jwr5-mffw"}, Severity: "high", Source: "github"},
			{IDs: []string{"CVE-2025-29927"}, Severity: "moderate", Source: "github"},
		},
		Fix: model.Fix{Available: true, Package: "test/package", Target: "1.2.0", Source: "tool",
			Unresolved: []string{"CVE-2025-29927", "GHSA-f82v-jwr5-mffw"}},
	}
}

func syntheticProduct() nvdProduct {
	return nvdProduct{
		Package: "test/package", Collection: "https://packagist.org",
		Versions: []nvdVersion{{Version: "1.0.0", LessThan: "1.5.0", Status: "affected"}},
	}
}

func TestFixFromAdvisorySources(t *testing.T) {
	const capturedFix = "CVE-2026-69153"
	record, status := readNVD(captured(t, "nvd", capturedFix), capturedFix)
	if status.state != fetched {
		t.Fatal(status)
	}
	if d := record.detail("npm", "postcss", "8.5.18"); d.FixedRelease == nil || d.FixedRelease.Version != "8.5.19" {
		t.Fatalf("failed to retain the captured named package's exact fix: %+v", d.FixedRelease)
	}
	if d := record.detail("npm", "postcss", "8.5.19"); d.FixedRelease != nil {
		t.Fatalf("retained a fix for a release outside the affected interval: %+v", d.FixedRelease)
	}

	l := unresolvedLibrary()
	osv := &osvRecord{}
	if err := json.Unmarshal([]byte(`{"id":"GHSA-f82v-jwr5-mffw","affected":[{"package":{"name":"test/package","ecosystem":"Packagist"},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"1.4.0"}]}]}]}`), osv); err != nil {
		t.Fatal(err)
	}
	_, upgrade := osv.detail("Packagist", l.Name, l.Version)
	rows := []*advisoryTarget{{library: &l, advisory: &l.Advisories[0], fix: upgrade, fixSource: "osv"}}
	fillFixes(rows)
	if l.Fix.Target != "1.4.0" || l.Fix.Source != "osv" || l.Fix.Change != "minor" ||
		!slices.Equal(l.Fix.Unresolved, []string{"CVE-2025-29927"}) || l.ToolFix == nil || l.ToolFix.Target != "1.2.0" {
		t.Fatalf("incorrect OSV fix: %+v", l.Fix)
	}
	for _, tc := range []struct {
		name, description, pkg, version, want string
	}{
		{"exact", "The vulnerability is fixed in version 1.5.0.", "test/package", "1.2.0", "1.5.0"},
		{"patch link", "See the patch at https://example.com/version/1.5.0.", "test/package", "1.2.0", ""},
		{"range only", "Versions prior to 1.5.0 are affected.", "test/package", "1.2.0", ""},
		{"longer version", "The vulnerability is fixed in version 1.5.0.1.", "test/package", "1.2.0", ""},
		{"ambiguity", "The vulnerability is fixed in version 1.5.0 and 1.6.0.", "test/package", "1.2.0", ""},
		{"other package", "The vulnerability is fixed in version 1.5.0.", "other/package", "1.2.0", ""},
		{"other release line", "The vulnerability is fixed in version 1.5.0.", "test/package", "2.2.0", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &nvdRecord{ID: "CVE-2025-29927", Descriptions: []localized{{Language: "en", Value: tc.description}}}
			r.Affected = append(r.Affected, struct {
				Source string       `json:"source"`
				Data   []nvdProduct `json:"affectedData"`
			}{Source: "test-provider", Data: []nvdProduct{syntheticProduct()}})
			d := r.detail("Packagist", tc.pkg, tc.version)
			if tc.want == "" {
				if d.FixedRelease != nil {
					t.Fatalf("accepted insufficient evidence: %+v", d.FixedRelease)
				}
			} else if d.FixedRelease == nil || d.FixedRelease.Version != tc.want || d.FixedRelease.SourceField != descriptionField {
				t.Fatalf("missing exact evidence: %+v", d.FixedRelease)
			}
		})
	}
	// A Composer project takes no fix from NVD, whoever reported the advisory.
	row := &advisoryTarget{ecosystem: "npm", library: &l, advisory: &l.Advisories[1], cves: []string{"CVE-2025-29927"}}
	row.advisory.Enrichment = &model.Enrichment{}
	r := &nvdRecord{ID: "CVE-2025-29927", Descriptions: []localized{{Language: "en", Value: "The vulnerability is fixed in version 1.5.0."}}}
	r.Affected = append(r.Affected, struct {
		Source string       `json:"source"`
		Data   []nvdProduct `json:"affectedData"`
	}{Source: "test-provider", Data: []nvdProduct{syntheticProduct()}})
	r.Affected[0].Data[0].Collection = "https://registry.npmjs.org"
	other := r.Affected[0].Data[0]
	other.Package = "other/package"
	r.Affected[0].Data = append(r.Affected[0].Data, other)
	r.Descriptions[0].Value = "Package other/package is affected. The issue is fixed in version 1.5.0."
	if d := r.detail("npm", l.Name, l.Version); d.FixedRelease != nil {
		t.Fatal("accepted prose attributed to a different affected product")
	}
	r.Affected[0].Data = r.Affected[0].Data[:1]
	r.Descriptions[0].Value = "The vulnerability is fixed in version 1.5.0."
	row.applyCVE(&model.Findings{}, []Source{NVD}, map[string]result[*nvdRecord]{"CVE-2025-29927": {r, success}},
		"", nil, lookupStatus{state: skipped}, nil)
	php := *row
	php.ecosystem, php.fix = "Packagist", ""
	r.Affected[0].Data[0].Collection = "https://packagist.org"
	php.applyCVE(&model.Findings{}, []Source{NVD}, map[string]result[*nvdRecord]{"CVE-2025-29927": {r, success}},
		"", nil, lookupStatus{state: skipped}, nil)
	if php.fix != "" {
		t.Fatal("a Composer project took a fix from NVD")
	}
	fillFixes([]*advisoryTarget{row})
	if l.Fix.Target != "1.5.0" || l.Fix.Source != "nvd" || len(l.Fix.Unresolved) != 0 {
		t.Fatalf("incorrect NVD fallback: %+v", l.Fix)
	}
	row.fix, row.fixSource = "1.4.0", "osv"
	row.applyCVE(&model.Findings{}, []Source{NVD}, map[string]result[*nvdRecord]{"CVE-2025-29927": {r, success}},
		"", nil, lookupStatus{state: skipped}, nil)
	if row.fixSource != "osv" || row.fix != "1.4.0" {
		t.Fatal("NVD overrode the same advisory's OSV fix")
	}
}

func TestEnrichmentKeepsToolFacts(t *testing.T) {
	a := model.Advisory{IDs: []string{"CVE-2025-29927", "npm-advisory:123"},
		Severity: "high", Title: "Tool title", Source: "github", Patched: ">=1.5.0"}
	f := model.Findings{Projects: []model.Project{{Ecosystem: "npm", Libraries: []model.Library{
		{Name: "next", Version: "15.0.0", Advisories: []model.Advisory{a}},
		{Name: "private", Version: "1.0.0", Advisories: []model.Advisory{{IDs: []string{"npm-advisory:777"}, Severity: "low", Source: "github"}}},
	}}}}
	nvd := captured(t, "nvd", a.IDs[0])
	c := newClient("dev", "", roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Query().Get("cveIds") != a.IDs[0] {
			t.Fatal("unexpected lookup")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(nvd.body)))}, nil
	}))
	cache := NewCache(nil, time.Now, c, CacheOptions{})
	Apply(context.Background(), &f, cache, []Source{NVD})
	got := f.Projects[0].Libraries[0].Advisories[0]
	if got.Enrichment == nil || len(got.Enrichment.NVD) != 1 || got.Ordering == nil || got.Ordering.Score == nil ||
		*got.Ordering.Score != 9.1 && *got.Ordering.Score != 9.8 {
		t.Fatalf("missing separately attributed NVD score: %+v", got)
	}
	unknown := f.Projects[0].Libraries[1].Advisories[0].Enrichment
	if unknown.Status.NVD != notApplicable || unknown.Status.OSV != notApplicable {
		t.Fatalf("unexpected statuses: %+v", unknown)
	}
	got.Enrichment, got.Ordering = nil, nil
	if !reflect.DeepEqual(got, a) {
		t.Fatalf("tool advisory changed: %+v", got)
	}
}
