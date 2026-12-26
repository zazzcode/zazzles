package evidence

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// renumberedSide is drift_test.go's single(): package.json > vuln@1.0.0 and clean@1.0.0, with
// vuln reporting one advisory titled "Prototype pollution".
func renumberedSide(name, id string) *compare.Side {
	g := &facts.Graph{Nodes: map[string]facts.Node{}, WorkspaceMembers: []string{"."}}
	for _, n := range []string{"vuln", "clean"} {
		loc := "node_modules/" + n
		g.Nodes[loc] = facts.Node{Location: loc, Name: n, Version: "1.0.0", Ecosystem: "npm", Scope: "prod", Public: true}
		g.Edges = append(g.Edges, facts.Edge{To: loc, Name: n, Kind: "prod", Range: "*", Manifest: "package.json"})
	}
	a := compare.Advisory{IDs: []string{id}, Severity: "high", Affected: "<1.1.0", Source: "npm", Title: "Prototype pollution"}
	p := compare.Project{Dir: ".", Ecosystem: "npm", Status: "audited", Members: []string{"."}, Tool: "npm", ToolVersion: "12.2.0",
		Lock: &compare.Evidence{Path: "raw/projects/0/package-lock.json", SHA256: strings.Repeat("a", 64)}, LockTarget: "package-lock.json",
		Passes:     []compare.Pass{{Scope: "all", Exit: 1, SHA256: strings.Repeat("b", 64)}, {Scope: "prod", Exit: 1, SHA256: strings.Repeat("c", 64)}},
		ReleaseAge: `{"declared":{}}`, Graph: g, EdgesAvailable: true,
		Records:  []compare.Record{{Name: "vuln", Version: "1.0.0", Scope: "prod", Advisories: []compare.Advisory{a}}},
		Findings: compare.Evidence{Path: "findings.json", SHA256: strings.Repeat("d", 64)}}
	s := &compare.Side{Provenance: compare.ProvenanceManifest, Scope: "all", Evaluator: 10, Projects: []compare.Project{p}, RunSHA256: compare.Sum([]byte(name))}
	s.Evidence = []compare.Evidence{{Path: "lock/.", SHA256: compare.Sum([]byte(name + "."))}}
	s.ID = compare.SideID(s.Provenance, s.RunSHA256, s.Evidence)
	s.Capture = &compare.Capture{Schema: compare.ContextSchema, Kind: "capture", Declared: compare.Context{Lineage: "lineage-1",
		BaselineRevision: "rev-1", ProjectRoots: []string{"."}}, Observed: compare.Observed{InputsStable: true}}
	return s
}

func buildView(t *testing.T, before, after *compare.Side) ComparisonView {
	t.Helper()
	pair, err := compare.Bind(before, after, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err := compare.Compare(pair)
	if err != nil {
		t.Fatal(err)
	}
	res, err := compare.Render(d)
	if err != nil {
		t.Fatal(err)
	}
	v, err := BuildComparison(ComparisonInput{Role: RolePair, Pair: pair, Delta: d, Result: res})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// TestComparisonEvidenceTrackingIdentity is the in-memory identity_ambiguous case: A and B
// share a title on one package, so neither is joined, cleared or new.
func TestComparisonEvidenceTrackingIdentity(t *testing.T) {
	v := buildView(t, renumberedSide("title-before", "GHSA-aaaa-aaaa-aaaa"), renumberedSide("title-after", "GHSA-bbbb-bbbb-bbbb"))
	if len(v.Tracking.Advisories) != 2 {
		t.Fatalf("advisories = %+v", v.Tracking.Advisories)
	}
	for _, a := range v.Tracking.Advisories {
		if a.Status != trackUnverified || !slices.Contains(a.Reasons, compare.ReasonIdentityAmbiguous) || a.Strength != nil ||
			a.Outcomes.Inconclusive != a.RowsTotal || a.RowsTotal == 0 {
			t.Errorf("%s = %+v", a.Key, a)
		}
	}
	if l := v.Tracking.Libraries; len(l) != 1 || l[0].Package != "vuln" || l[0].Status != trackUnverified || l[0].Strength != nil {
		t.Errorf("libraries = %+v", l)
	}
}

func TestComparisonEvidenceTrackingRules(t *testing.T) {
	for _, tc := range []struct {
		name     string
		in       trackFacts
		status   string
		reasons  []string
		strength string
	}{
		{"new only after", trackFacts{outcomes: compare.Transitions{New: 1}, unitsAfter: 1}, trackNew, nil, ""},
		{"new beside a remaining copy is open", trackFacts{outcomes: compare.Transitions{New: 1, Remaining: 1}, unitsBefore: 1}, trackOpen, nil, ""},
		{"cleared and remaining", trackFacts{outcomes: compare.Transitions{Cleared: 1, Remaining: 1}, unitsBefore: 2,
			bases: []string{"anchor+common_predicate"}}, trackPartial, []string{"remaining_units"}, strengthTwoSided},
		{"cleared and new", trackFacts{outcomes: compare.Transitions{Cleared: 1, New: 1}, unitsBefore: 1,
			bases: []string{"anchor+frozen_source"}}, trackPartial, []string{"new_units"}, strengthFrozen},
		{"inconclusive", trackFacts{outcomes: compare.Transitions{Cleared: 1, Inconclusive: 1}, unitsBefore: 2,
			bases: []string{"route_removed"}, mapped: []string{"prerelease_successor"}}, trackUnverified, []string{"prerelease_successor"}, strengthRemoval},
		{"unknown units", trackFacts{outcomes: compare.Transitions{Cleared: 1}, unitsBefore: 1, unknown: [2]int{0, 1},
			bases: []string{"anchor+before_predicate"}}, trackUnverified, []string{"units_unknown"}, strengthLiveFeed},
		{"project absent before", trackFacts{absent: compare.ReasonProjectAbsentBefore, unitsAfter: 1}, trackUnverified,
			[]string{"project_absent_before"}, ""},
		{"no row", trackFacts{unitsBefore: 1}, trackUnverified, []string{"no_comparator_row"}, ""},
		{"weakest basis wins", trackFacts{outcomes: compare.Transitions{Cleared: 3}, unitsBefore: 3,
			bases: []string{"anchor+frozen_source", "anchor+before_predicate", "route_removed"}}, trackRemediated, nil, strengthLiveFeed},
		{"a removal on a frozen pair", trackFacts{outcomes: compare.Transitions{Cleared: 1}, unitsBefore: 1, frozen: true,
			bases: []string{"record_removed"}}, trackRemediated, nil, strengthFrozen},
		{"an unbound clear", trackFacts{outcomes: compare.Transitions{Cleared: 1}, unitsBefore: 1, unbound: true,
			bases: []string{"anchor+before_predicate"}}, trackRemediated, []string{"binding_not_bound"}, strengthLiveFeed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, reasons, strength := trackStatus(tc.in)
			if tc.reasons == nil {
				tc.reasons = []string{}
			}
			got := ""
			if strength != nil {
				got = *strength
			}
			if status != tc.status || !slices.Equal(reasons, tc.reasons) || got != tc.strength {
				t.Errorf("got %s %v %q, want %s %v %q", status, reasons, got, tc.status, tc.reasons, tc.strength)
			}
		})
	}
	for _, tc := range []struct {
		name     string
		statuses []string
		cleared  bool
		unknown  bool
		want     string
	}{
		{"every advisory new", []string{trackNew, trackNew}, false, false, trackNew},
		{"open beside a remediated advisory", []string{trackOpen, trackRemediated}, true, false, trackPartial},
		{"open and new without a clear", []string{trackOpen, trackNew}, false, false, trackOpen},
		{"unverified", []string{trackRemediated, trackUnverified}, true, false, trackUnverified},
		{"unknown units", []string{trackRemediated}, true, true, trackUnverified},
		{"all remediated", []string{trackRemediated, trackRemediated}, true, false, trackRemediated},
	} {
		if got := libraryStatus(tc.statuses, tc.cleared, tc.unknown); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestComparisonEvidenceLibraryQuery(t *testing.T) {
	entry := func(eco, pkg string) LibraryTrack {
		return LibraryTrack{Project: eco + ":.", Ecosystem: eco, Package: pkg}
	}
	for _, tc := range []struct {
		query   string
		name    string
		eco     string
		entry   LibraryTrack
		matched bool
	}{
		{"@scope/pkg@npm", "@scope/pkg", "npm", entry("npm", "@scope/pkg"), true},
		{"@scope/pkg", "@scope/pkg", "", entry("npm", "@scope/pkg"), true},
		{"@scope/pkg@2.0.0", "@scope/pkg@2.0.0", "", entry("npm", "@scope/pkg"), false},
		{"lib@pnpm", "lib", "pnpm", entry("npm", "lib"), false},
		{"lib@pnpm", "lib", "pnpm", entry("pnpm", "lib"), true},
		{"Django_REST.framework@python", "Django_REST.framework", "python", entry("python", "django-rest-framework"), true},
		{"django-rest-framework", "django-rest-framework", "", entry("python", "Django_Rest_Framework"), true},
		{"Lib", "Lib", "", entry("npm", "lib"), false},
		{"lib@yarn", "lib", "yarn", entry("yarn", "lib"), true},
		{"acme/lib@composer", "acme/lib", "composer", entry("composer", "acme/lib"), true},
		{"acme/lib@php", "acme/lib", "php", entry("php", "acme/lib"), true},
		// Not audited or not known, so the text after @ belongs to the name.
		{"lib@jvm", "lib@jvm", "", entry("jvm", "lib"), false},
		{"lib@bun", "lib@bun", "", entry("bun", "lib"), false},
		{"lib@zz-unknown", "lib@zz-unknown", "", entry("npm", "lib"), false},
		{"lib@", "lib@", "", entry("npm", "lib"), false},
	} {
		name, eco := parseLibraryQuery(tc.query)
		if name != tc.name || eco != tc.eco {
			t.Errorf("%s: parsed %q %q", tc.query, name, eco)
		}
		if got := libraryMatches(tc.entry, name, eco); got != tc.matched {
			t.Errorf("%s against %+v: %v", tc.query, tc.entry, got)
		}
	}
}

func TestComparisonEvidenceLookupErrors(t *testing.T) {
	v := buildView(t, renumberedSide("title-before", "GHSA-aaaa-aaaa-aaaa"), renumberedSide("title-after", "GHSA-bbbb-bbbb-bbbb"))
	doc := NewComparisonEvidence("pair", []ComparisonView{v}, nil, nil)
	if _, err := Lookup(doc, "GHSA-9999-9999-9999", ""); !errors.Is(err, ErrUnknownAdvisory) {
		t.Errorf("unknown advisory: %v", err)
	}
	if _, err := Lookup(doc, "CVE-2026-0009", ""); !errors.Is(err, ErrAliasesNotEnriched) {
		t.Errorf("unenriched CVE: %v", err)
	}
	if _, err := Lookup(doc, "", "nope"); !errors.Is(err, ErrUnknownLibrary) {
		t.Errorf("unknown library: %v", err)
	}
	l, err := Lookup(doc, "ghsa-aaaa-aaaa-aaaa", "")
	if err != nil || len(l.Comparisons) != 1 || len(l.Comparisons[0].Advisories) != 1 || l.Comparisons[0].Advisories[0].MatchedBy != matchedByID ||
		l.AliasCoverage != coverageComplete {
		t.Fatalf("lookup = %+v, %v", l, err)
	}
	// A new advisory has no baseline unit; an inconclusive renumbering lists its rows.
	if rows := l.Comparisons[0].Rows; len(rows) != 0 {
		t.Errorf("rows = %+v", rows)
	}
}
