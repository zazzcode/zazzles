package enrich

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func captured(t *testing.T, kind, name string) response {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../testdata/enrich", kind, name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return response{status: 200, body: data}
}

func TestOSVReader(t *testing.T) {
	for _, kind := range []string{"osv"} {
		entries, err := filepath.Glob(filepath.Join("../../testdata/enrich", kind, "*.json"))
		if err != nil || len(entries) == 0 {
			t.Fatal("missing captured responses")
		}
		for _, entry := range entries {
			id := strings.TrimSuffix(filepath.Base(entry), ".json")
			_, status := readOSV(captured(t, kind, id), id)
			if status.state != fetched {
				t.Errorf("%s: %v", id, status)
			}
		}
	}
	const id = "GHSA-35jh-r3h4-6jhm"
	r, state := readOSV(captured(t, "osv", id), id)
	if state.state != fetched {
		t.Fatal(state)
	}
	d, fix := r.detail("npm", "lodash", "4.17.15")
	if d.Mechanism == nil || d.Mechanism.SourceField != "details" || len(d.CWE) == 0 || len(d.CVSS) == 0 ||
		len(d.Affected) == 0 || len(osvAliasIDs(r)) == 0 || fix == "" || len(d.AffectedSymbols) != 0 {
		t.Fatalf("incomplete OSV evidence: %+v", d)
	}
	for _, affected := range d.Affected {
		if affected.Package != "lodash" {
			t.Fatalf("unrelated package: %s", affected.Package)
		}
	}
	const goID = "GO-2021-0053"
	r, state = readOSV(captured(t, "osv", goID), goID)
	if state.state != fetched {
		t.Fatal(state)
	}
	if d, _ := r.detail("Go", "github.com/gogo/protobuf", "1.3.1"); len(d.AffectedSymbols) == 0 || d.AffectedSymbols[0].SourceField != "affected[].ecosystem_specific.imports[].symbols" ||
		!slices.ContainsFunc(d.References, func(r model.Reference) bool { return r.Type == "FIX" }) {
		t.Fatalf("missing symbol provenance: %+v", d.AffectedSymbols)
	}
	if _, st := readOSV(response{status: 404}, id); st.state != notFound {
		t.Fatal(st)
	}
}

func TestNVDReader(t *testing.T) {
	entries, err := filepath.Glob("../../testdata/enrich/nvd/*.json")
	if err != nil || len(entries) == 0 {
		t.Fatal("missing captured responses")
	}
	for _, path := range entries {
		id := strings.TrimSuffix(filepath.Base(path), ".json")
		_, state := readNVD(captured(t, "nvd", id), id)
		want := fetched
		if id == "CVE-2099-99999" {
			want = notFound
		}
		if state.state != want {
			t.Errorf("%s: %v", id, state)
		}
	}
	const id = "CVE-2025-48068"
	r, state := readNVD(captured(t, "nvd", id), id)
	if state.state != fetched {
		t.Fatal(state)
	}
	d := r.detail("npm", "next", "15.0.0")
	if d.URL != model.NVDURL(id) || d.Mechanism == nil || d.Mechanism.SourceField != descriptionField ||
		d.AnalysisStatus == "" || d.Published == "" || d.LastModified == "" || len(d.References) == 0 {
		t.Fatalf("missing NVD metadata: %+v", d)
	}
	for _, version := range []string{"3.1", "4.0"} {
		if !slices.ContainsFunc(d.CVSS, func(s model.CVSSScore) bool {
			return s.Version == version && s.BaseScore != nil && s.Vector != "" && s.Severity != "" && s.Source != ""
		}) {
			t.Errorf("missing CVSS %s", version)
		}
	}
	if _, st := readNVD(captured(t, "nvd", id), "CVE-2026-39823"); st.state != failed {
		t.Fatal(st)
	}
	if _, st := readNVD(response{status: 404}, id); st.state != notFound {
		t.Fatal(st)
	}
}

func TestAffectedSymbolEvidence(t *testing.T) {
	const id = "CVE-2026-39823"
	r, st := readNVD(captured(t, "nvd", id), id)
	if st.state != fetched {
		t.Fatal(st)
	}
	if d := r.detail("go", "html/template", "1.26.2"); len(d.AffectedSymbols) != 3 ||
		d.AffectedSymbols[0].Provider != "security@golang.org" || d.AffectedSymbols[0].SourceField != "affected[].affectedData[].programRoutines[].name" {
		t.Fatalf("missing applicable structured evidence: %+v", d.AffectedSymbols)
	}
	for _, pair := range [][2]string{{"text/template", "1.26.2"}, {"html/template", "1.26.3"}} {
		if d := r.detail("go", pair[0], pair[1]); len(d.AffectedSymbols) != 0 {
			t.Fatalf("included inapplicable symbol: %+v", d)
		}
	}
	for _, a := range r.Affected {
		for i := range a.Data {
			a.Data[i].Routines = nil
		}
	}
	r.Descriptions = []localized{{Language: "en", Value: "The affected function is Template.Execute."}}
	d := r.detail("go", "html/template", "1.26.2")
	if len(d.AffectedSymbols) != 1 || d.AffectedSymbols[0].Name != "Template.Execute" || d.AffectedSymbols[0].SourceField != descriptionField {
		t.Fatalf("missing explicit prose evidence: %+v", d)
	}
	r.Descriptions[0].Value = "The affected function Template.Execute or Template.Parse."
	if d := r.detail("go", "html/template", "1.26.2"); len(d.AffectedSymbols) != 0 {
		t.Fatalf("accepted ambiguous name: %+v", d)
	}
}

func TestKEVReader(t *testing.T) {
	version, entries, state := readKEV(captured(t, "kev", "catalog"))
	e := entries["CVE-2021-44228"]
	if state.state != fetched || !e.Listed || version == "" || e.CatalogVersion != version ||
		e.DateAdded == "" || e.DueDate == "" || e.RequiredAction == "" || e.RansomwareUse == "" ||
		entries["CVE-2099-99999"].Listed {
		t.Fatalf("incomplete KEV evidence: %+v, %v", e, state)
	}
}

func TestEPSSReader(t *testing.T) {
	scores, state := readEPSS(captured(t, "epss", "batch-1"))
	a := scores["CVE-2025-29927"]
	if state.state != fetched || a.Score <= 0 || a.Percentile <= 0 || a.Date == "" {
		t.Fatalf("incomplete EPSS evidence: %+v, %v", a, state)
	}
	var ids []string
	for i := range 207 {
		ids = append(ids, fmt.Sprintf("CVE-2099-%04d", 1000+i))
	}
	var mu sync.Mutex
	var received []string
	c := newClient("dev", "", roundTripFunc(func(r *http.Request) (*http.Response, error) {
		batch := strings.Split(r.URL.Query().Get("cve"), ",")
		if len(batch) > 100 {
			t.Errorf("sent %d CVEs in one request", len(batch))
		}
		mu.Lock()
		received = append(received, batch...)
		mu.Unlock()
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"OK","status-code":200,"data":[]}`))}, nil
	}))
	cache := NewCache(nil, time.Now, c, CacheOptions{})
	result := fetchEPSS(context.Background(), cache, ids)
	slices.Sort(received)
	if len(result) != len(ids) || !slices.Equal(received, ids) {
		t.Fatal("EPSS did not request each CVE exactly once")
	}
}

func TestOSVCVSS4Ordering(t *testing.T) {
	const id = "GHSA-2464-fhr4-w9xw"
	record, status := readOSV(captured(t, "osv", id), id)
	if status.state != fetched {
		t.Fatal(status)
	}
	detail, _ := record.detail("npm", "next", "15.0.0")
	var score *float64
	for _, item := range detail.CVSS {
		if item.Version == "4.0" {
			score = item.BaseScore
		}
	}
	if score == nil || *score <= 0 || *score > 10 {
		t.Fatalf("valid OSV 4.0 vector was not scored: %+v", detail.CVSS)
	}
	f := model.Findings{Projects: []model.Project{{Libraries: []model.Library{
		{Advisories: []model.Advisory{{IDs: []string{id}, Severity: "high", Enrichment: &model.Enrichment{OSV: detail}}}},
	}}}}
	model.RankFindings(&f)
	a := f.Projects[0].Libraries[0].Advisories[0]
	if a.Ordering == nil || a.Ordering.Source != "osv_cvss_4.0" || *a.Ordering.Score != *score {
		t.Fatalf("OSV CVSS 4.0 score did not reach ordering: %+v", a.Ordering)
	}
	// FIRST's base vector with the most severe metric values is 10.0.
	vector := "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:H/VI:H/VA:H/SC:H/SI:H/SA:H"
	if base, ok := baseScore(vector + "/E:U"); !ok || base != 10 {
		t.Fatalf("threat metric affected the base score: %v, %v", base, ok)
	}
}

func TestOSVExplicitFunction(t *testing.T) {
	const id = "GHSA-f82v-jwr5-mffw"
	r := response{status: 200, body: []byte(`{
		"id":"GHSA-f82v-jwr5-mffw",
		"details":"The affected function Example.method() is used by the package.",
		"affected":[{"package":{"name":"sample","ecosystem":"npm"},
			"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.2.0"}]}]}]
	}`)}
	data, status := readOSV(r, id)
	if status.state != fetched {
		t.Fatal(status)
	}
	got, _ := data.detail("npm", "sample", "1.1.0")
	want := []model.AffectedSymbol{{Name: "Example.method", SourceField: "details"}}
	if !slices.Equal(got.AffectedSymbols, want) {
		t.Fatalf("lost explicit source evidence: %+v", got.AffectedSymbols)
	}
	got, _ = data.detail("npm", "sample", "1.2.0")
	if len(got.AffectedSymbols) != 0 {
		t.Fatal("accepted a name outside the affected version line")
	}
}

// AC12: a Yarn project's advisories are looked up in OSV's npm ecosystem, as pnpm's are.
func TestEnrichYarn(t *testing.T) {
	f := &model.Findings{Projects: []model.Project{
		{Ecosystem: "yarn", Libraries: []model.Library{{Name: "minimist", Version: "1.2.5",
			Advisories: []model.Advisory{{IDs: []string{"CVE-2021-44906", "GHSA-xvch-5gv4-984h"}}}}}},
		{Ecosystem: "pnpm", Libraries: []model.Library{{Name: "minimist", Version: "1.2.5",
			Advisories: []model.Advisory{{IDs: []string{"GHSA-xvch-5gv4-984h"}}}}}},
	}}
	rows := targets(f)
	if len(rows) != 2 {
		t.Fatalf("targets %d", len(rows))
	}
	for _, row := range rows {
		if row.ecosystem != "npm" || row.osvID != "GHSA-xvch-5gv4-984h" {
			t.Errorf("target %+v", *row)
		}
	}
}
