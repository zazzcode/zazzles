package evidence

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestEvidenceFeedIdentity(t *testing.T) {
	accepted := []Pass{{Scope: "all", Exit: 1, SHA256: "all-digest"}, {Scope: "prod", Exit: 1, SHA256: "prod-digest"}}
	enrichment := &model.Enrichment{
		Status: model.SourceStatus{OSV: "fetched", NVD: "fetched", KEV: "fetched", EPSS: "fetched"},
		KEV:    []model.KEVEntry{{CVE: "CVE-1", CatalogVersion: "2026.11.01"}},
		NVD:    []model.NVDDetail{{CVE: "CVE-1", LastModified: "2026-10-01T00:00:00Z"}, {CVE: "CVE-2", LastModified: "2026-11-02T00:00:00Z"}},
	}
	in := runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("GHSA-1", enrichment)))}, accepted)
	in.Findings.AdvisoryDetails = "enabled"
	in.Findings.Run.Options.Sources = []string{"osv", "nvd", "kev", "epss"}
	e, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ source, identity, snapshot, reason string }{
		{"detector", "npm-registry-advisories", "<nil>", "live_source"},
		{"kev", "kev-catalog", "2026.11.01", "<nil>"},
		{"nvd", "nvd-api", "2026-11-02T00:00:00Z", "<nil>"},
		{"osv", "osv-api", "<nil>", "live_source"},
		{"epss", "epss-api", "<nil>", "live_source"},
	} {
		r := row(t, e, ".", "all", tc.source)
		if r.Feed.Identity != tc.identity || deref(r.Feed.Snapshot) != tc.snapshot || deref(r.Feed.SnapshotReason) != tc.reason {
			t.Errorf("%s feed = %s %s %s", tc.source, r.Feed.Identity, deref(r.Feed.Snapshot), deref(r.Feed.SnapshotReason))
		}
		if r.Acquired == nil || r.Acquired.To != "2026-11-29T12:00:00Z" || r.Acquired.Basis != "upper_bound_bundle_written" || r.Acquired.From != nil {
			t.Errorf("%s acquired = %+v", tc.source, r.Acquired)
		}
		if tc.source == "detector" {
			if deref(r.ResponseSHA256) != "all-digest" || deref(r.ResponseGranularity) != "pass" {
				t.Errorf("detector response = %s %s", deref(r.ResponseSHA256), deref(r.ResponseGranularity))
			}
		} else if r.ResponseSHA256 != nil || len(r.Gaps) != 1 || r.Gaps[0] != "response_not_captured" {
			t.Errorf("%s response = %s gaps %v", tc.source, deref(r.ResponseSHA256), r.Gaps)
		}
	}
	if !strings.Contains(strings.Join(e.Limits, " "), "response_not_captured:kev") {
		t.Errorf("limits %v lack response_not_captured:kev", e.Limits)
	}

	t.Run("frozen fixture", func(t *testing.T) {
		in := in
		run := *in.Run
		run.Capture = &Capture{InputsStable: true, FeedFixtureSHA256: "fixture-digest"}
		in.Run = &run
		e, _ := Build(in)
		if r := row(t, e, ".", "prod", "detector"); deref(r.Feed.Snapshot) != "fixture-digest" || r.Feed.SnapshotReason != nil {
			t.Errorf("frozen detector feed = %+v", r.Feed)
		}
	})
	t.Run("cache window", func(t *testing.T) {
		in := in
		run := *in.Run
		age := int64(3600)
		run.Cache = &model.RunCache{Sources: []model.RunCacheSource{{Name: "osv", Hits: 2, OldestHitAgeS: &age}}}
		in.Run = &run
		e, _ := Build(in)
		r := row(t, e, ".", "all", "osv")
		if r.Acquired == nil || deref(r.Acquired.From) != "2026-11-29T11:00:00Z" || r.Acquired.Basis != "cache_window" {
			t.Errorf("cached osv acquired = %+v", r.Acquired)
		}
		if r := row(t, e, ".", "all", "nvd"); r.Acquired.Basis != "upper_bound_bundle_written" {
			t.Errorf("uncached nvd acquired = %+v", r.Acquired)
		}
	})
	t.Run("external mode", func(t *testing.T) {
		in := in
		run := *in.Run
		run.Mode = "external"
		in.Run = &run
		e, _ := Build(in)
		r := row(t, e, ".", "all", "detector")
		if r.Acquired != nil || !strings.Contains(strings.Join(r.Gaps, " "), "supplied_output") {
			t.Errorf("external detector acquired %+v gaps %v", r.Acquired, r.Gaps)
		}
	})
}

func TestEvidenceNativeRecords(t *testing.T) {
	read := func(name string) []byte {
		data, err := os.ReadFile("../../testdata/evidence/units/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	forged := bytes.Replace(read("npm/all.json"), []byte(`"total": 8`), []byte(`"total": 9`), 1)
	composer := npmProject("audited", "")
	composer.Ecosystem, composer.Tool = "php", model.Tool{Name: "composer", Version: "2.11.3"}
	pnpmProject := npmProject("audited", "")
	pnpmProject.Ecosystem, pnpmProject.Tool = "pnpm", model.Tool{Name: "pnpm", Version: "11.25.0"}
	for _, tc := range []struct {
		name           string
		project        model.Project
		all            []byte
		unit           string
		value          string
		reason         string
		reconciliation string
	}{
		{"npm advisory and derived entries", npmProject("audited", ""), read("npm/all.json"), "vulnerable_packages", "8", "<nil>", "4+4"},
		{"npm forged total", npmProject("audited", ""), forged, "vulnerable_packages", "9", "native_total_mismatch", "4+4"},
		{"pnpm", pnpmProject, read("pnpm/all.json"), "advisories", "2", "native_unit_unreconciled", "<nil>"},
		{"composer", composer, []byte(`{"advisories":{}}`), "<nil>", "<nil>", "native_total_absent", "<nil>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := runInput([]model.Project{tc.project}, []Pass{{Scope: "all", Exit: 1}, {Scope: "prod", Exit: 1}})
			in.RawPass = func(project int, scope string) ([]byte, error) {
				if project != 0 || scope != "all" {
					t.Errorf("read pass %d %s, want the all pass", project, scope)
				}
				return tc.all, nil
			}
			e, err := Build(in)
			if err != nil {
				t.Fatal(err)
			}
			n := e.Exposure.Native[0]
			value, reconciliation := "<nil>", "<nil>"
			if n.Value != nil {
				value = strconv.Itoa(*n.Value)
			}
			if r := n.Reconciliation; r != nil {
				reconciliation = strconv.Itoa(r.AdvisoryEntries) + "+" + strconv.Itoa(r.DerivedEntries)
			}
			if deref(n.Unit) != tc.unit || value != tc.value || deref(n.Reason) != tc.reason || reconciliation != tc.reconciliation {
				t.Errorf("native = unit %s value %s reason %s reconciliation %s", deref(n.Unit), value, deref(n.Reason), reconciliation)
			}
		})
	}
}

// copyAt is an affected npm copy with the given dependents and paths.
func copyAt(location string, dependents int, paths int) facts.Copy {
	c := facts.Copy{ID: "id-" + location, Location: location, Name: "x", Version: "1.0.0", Scope: "prod", Status: "affected",
		AdvisoryIDs: []string{"npm-advisory:1"}}
	for i := range dependents {
		c.Dependents = append(c.Dependents, facts.Edge{From: "node_modules/p" + string(rune('a'+i)), To: location, Name: "x", Range: "^1.0.0"})
	}
	for i := range paths {
		c.Paths = append(c.Paths, facts.Route{Manifest: "package.json", Name: "r" + string(rune('a'+i)), Range: "1.0.0", Kind: "prod"})
	}
	return c
}

func TestEvidenceLocations(t *testing.T) {
	project := npmProject("audited", "", library("x", "prod", model.Advisory{IDs: []string{"GHSA-x", "npm-advisory:1"}, Severity: "high", Source: "npm"}))
	native := copyAt("node_modules/n", 1, 1)
	native.Status, native.Reason, native.AdvisoryIDs = "unknown", "unmatched_advisory", nil
	outside := copyAt("node_modules/o", 1, 1)
	outside.Status, outside.Reason = "unknown", "out_of_scope"
	clear := copyAt("node_modules/c", 1, 1)
	clear.Status = "clear"
	in := runInput([]model.Project{project}, []Pass{{Scope: "all", Exit: 1}, {Scope: "prod", Exit: 1}})
	in.Copies = []facts.ProjectCopies{{Dir: ".", Ecosystem: "npm", Status: "computed", Complete: true,
		Copies: []facts.Copy{clear, copyAt("node_modules/many", 7, 6), native, outside}}}
	// Every parent but pg has a graph node, so pg is named by its location and sorts first.
	graph := facts.Graph{Nodes: map[string]facts.Node{}}
	for _, name := range []string{"pa", "pb", "pc", "pd", "pe", "pf"} {
		graph.Nodes["node_modules/"+name] = facts.Node{Name: name, Version: "2.0.0"}
	}
	in.Graph = func(int) *facts.Graph { return &graph }
	e, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	rows := e.Locations.Rows
	if len(rows) != 2 {
		t.Fatalf("rows %+v, want the affected copy and the native-report copy", rows)
	}
	many, unmatched := rows[0], rows[1]
	if many.RootsTotal != 6 || len(many.Roots) != 5 || many.ParentsTotal != 7 || len(many.Parents) != 5 {
		t.Errorf("caps: roots %d/%d parents %d/%d", len(many.Roots), many.RootsTotal, len(many.Parents), many.ParentsTotal)
	}
	if p := many.Parents[0]; p.Name != "node_modules/pg" || p.Version != nil {
		t.Errorf("parent without a graph node %+v", p)
	}
	if p := many.Parents[1]; p.Name != "pa" || deref(p.Version) != "2.0.0" || deref(p.Range) != "^1.0.0" {
		t.Errorf("parent %+v, want pa 2.0.0 from the graph", p)
	}
	if len(many.Advisories) != 1 || many.Advisories[0] != "GHSA-x" || many.Origin != "lockfile" {
		t.Errorf("advisories %v origin %s", many.Advisories, many.Origin)
	}
	if unmatched.Origin != "native_report" || unmatched.Status != "unknown" {
		t.Errorf("unmatched advisory row %+v", unmatched)
	}
}

func TestEvidenceFileCap(t *testing.T) {
	project := npmProject("audited", "", library("x", "prod", advisory("npm-advisory:1", nil)))
	in := runInput([]model.Project{project}, []Pass{{Scope: "all", Exit: 1}, {Scope: "prod", Exit: 1}})
	var copies []facts.Copy
	for i := range locationCap {
		copies = append(copies, copyAt("node_modules/"+strings.Repeat("deep/node_modules/", 40)+strconv.Itoa(i)+string(rune('a'+i%26))+strings.Repeat("x", i%7), 5, 5))
	}
	in.Copies = []facts.ProjectCopies{{Dir: ".", Ecosystem: "npm", Status: "computed", Copies: copies}}
	e, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > FileLimit || !bytes.HasSuffix(data, []byte("}\n")) || bytes.Count(data, []byte("\n")) != 1 {
		t.Fatalf("%d bytes, want at most %d with one trailing LF", len(data), FileLimit)
	}
	if !bytes.Contains(data, []byte(`"section_cut:locations"`)) || bytes.Contains(data, []byte(`"locations_omitted":0,"cut":0`)) || !bytes.Contains(data, []byte(`"complete":false`)) {
		t.Error("the cut is not counted and limited")
	}
}

// Sections that are never cut can exceed the cap alone: Fit then refuses with evidence_limit
// and returns no bytes, so no writer publishes an oversized file.
func TestEvidenceLimit(t *testing.T) {
	e, err := Build(runInput([]model.Project{npmProject("audited", "")}))
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("x", 10_000)
	for i := range 300 {
		e.Sources = append(e.Sources, SourceRow{Project: long + strconv.Itoa(i), Scope: "all", Source: "detector", Role: "detector", State: "matches", Gaps: []string{}})
	}
	e.Locations.Rows = append(e.Locations.Rows, Location{Project: ".", Package: long, Roots: []Root{}, Parents: []Parent{}, Advisories: []string{}})
	_, data, err := Fit(e)
	if !errors.Is(err, ErrLimit) || err.Error() != "evidence_limit" || data != nil {
		t.Fatalf("Fit = %d bytes, %v; want no bytes and evidence_limit", len(data), err)
	}
	if data, err := Marshal(e); !errors.Is(err, ErrLimit) || data != nil {
		t.Fatalf("Marshal = %d bytes, %v; want no bytes and evidence_limit", len(data), err)
	}
}

func TestEvidenceCutOrder(t *testing.T) {
	e, err := Build(runInput([]model.Project{npmProject("audited", "")}))
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("x", 10_000)
	for range 50 {
		e.Locations.Rows = append(e.Locations.Rows, Location{Project: ".", Package: long, Roots: []Root{}, Parents: []Parent{}, Advisories: []string{}})
	}
	for range 300 {
		e.Disagreements = append(e.Disagreements, Disagreement{Project: ".", Package: long, Claims: []Claim{}, State: "open"})
	}
	e.Graph.InconsistentEdges = []InconsistentEdge{{Project: ".", Name: long}}
	data, err := Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var cut Evidence
	if err := json.Unmarshal(data, &cut); err != nil {
		t.Fatal(err)
	}
	if len(data) > FileLimit || cut.Complete {
		t.Fatalf("%d bytes, complete %v", len(data), cut.Complete)
	}
	// Locations go first and whole; disagreements are cut only as far as needed; graph stays.
	if len(cut.Locations.Rows) != 0 || cut.Locations.Cut != 50 || cut.DisagreementsCut == 0 || len(cut.Disagreements)+cut.DisagreementsCut != 300 ||
		len(cut.Disagreements) == 0 || cut.Graph.Cut != 0 || len(cut.Graph.InconsistentEdges) != 1 {
		t.Errorf("cuts: locations %d/%d disagreements %d/%d graph %d/%d", len(cut.Locations.Rows), cut.Locations.Cut,
			len(cut.Disagreements), cut.DisagreementsCut, len(cut.Graph.InconsistentEdges), cut.Graph.Cut)
	}
	limits := strings.Join(cut.Limits, " ")
	if !strings.Contains(limits, "section_cut:locations") || !strings.Contains(limits, "section_cut:disagreements") || strings.Contains(limits, "section_cut:graph") {
		t.Errorf("limits %v", cut.Limits)
	}
}

// What was answered counts in a run that is offline for the rest, and a project that was never
// looked up is not partly checked.
func TestPublisherRow(t *testing.T) {
	gap := func(ecosystem, reason string) model.PublisherNotChecked {
		return model.PublisherNotChecked{Ecosystem: ecosystem, Package: "x", Reason: reason}
	}
	for _, tc := range []struct {
		name, status, state string
		checked             int
		open                []model.PublisherNotChecked
		want                string
	}{
		{"nothing cached", "audited", "offline", 0, []model.PublisherNotChecked{gap("npm", "offline")}, "missing_input"},
		{"private packages only", "audited", "nothing_to_ask", 0, []model.PublisherNotChecked{{Project: ".", Ecosystem: "npm", Package: "x", Reason: "not_public"}}, "missing_input"},
		{"some cached", "audited", "offline", 1, []model.PublisherNotChecked{gap("npm", "offline")}, "partial"},
		{"only another ecosystem open", "audited", "offline", 1, []model.PublisherNotChecked{gap("php", "offline")}, "no_matches"},
		{"no lockfile", "no_lockfile", "partial", 1, []model.PublisherNotChecked{{Project: ".", Ecosystem: "npm", Reason: "project_not_audited"}}, "missing_input"},
	} {
		in := runInput([]model.Project{npmProject(tc.status, "")})
		in.Findings.PublisherAdvisories = &model.PublisherAdvisories{State: tc.state, PackagesChecked: tc.checked, NotChecked: tc.open}
		e, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := row(t, e, ".", "all", "publisher").State; got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}
