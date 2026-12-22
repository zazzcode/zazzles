package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// roleSection is the page's section of one comparison role.
func roleSection(t *testing.T, page, role string) string {
	t.Helper()
	_, rest, found := strings.Cut(page, `<section data-role="`+role+`"`)
	if !found {
		t.Fatalf("the page has no %s section", role)
	}
	section, _, _ := strings.Cut(rest, "</section>")
	return section
}

// attrText maps each value of a data attribute to the text that follows its element's opening
// tag, both unescaped.
func attrText(section, name string) map[string]string {
	out := map[string]string{}
	for _, m := range regexp.MustCompile(` `+name+`="([^"]*)"[^>]*>([^<]*)<`).FindAllStringSubmatch(section, -1) {
		out[html.UnescapeString(m[1])] = html.UnescapeString(m[2])
	}
	return out
}

// trackRows lists the page's advisory tracking rows in page order as "project key status
// strength".
func trackRows(section string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`<tr data-track="([^"]*)" data-status="([^"]*)" data-strength="([^"]*)">`).FindAllStringSubmatch(section, -1) {
		out = append(out, html.UnescapeString(m[1]+" "+m[2]+" "+m[3]))
	}
	return out
}

func strengthCell(s *string) string {
	if s == nil {
		return "—"
	}
	return *s
}

// checkParity checks that one comparison's page section shows the values of its JSON object.
func checkParity(t *testing.T, v evidence.ComparisonView, section string) {
	t.Helper()
	if !strings.Contains(section, `data-claim="`+v.Claim.Value+`"`) || strings.Count(section, "data-claim-reason=") != len(v.Claim.Reasons) {
		t.Errorf("%s claim differs from %s %v", v.Role, v.Claim.Value, v.Claim.Reasons)
	}
	for _, r := range v.Claim.Reasons {
		if !strings.Contains(section, `data-claim-reason="`+r+`"`) {
			t.Errorf("%s lacks claim reason %s", v.Role, r)
		}
	}
	associations := attrText(section, "data-association")
	w := v.Associations.Whole
	for name, want := range map[string]int{"whole.cleared": w.Cleared, "whole.remaining": w.Remaining, "whole.new": w.New, "whole.inconclusive": w.Inconclusive} {
		if associations[name] != strconv.Itoa(want) {
			t.Errorf("%s %s = %q, JSON %d", v.Role, name, associations[name], want)
		}
	}
	if s := v.Associations.Selected; (s != nil) != (associations["selected.cleared"] != "") || s != nil && associations["selected.cleared"] != strconv.Itoa(s.Cleared) {
		t.Errorf("%s selected = %v, JSON %+v", v.Role, associations["selected.cleared"], s)
	}
	basis := attrText(section, "data-basis")
	for name, n := range v.BasisCounts.Counts {
		if basis[name] != strconv.Itoa(n) {
			t.Errorf("%s basis %s = %q, JSON %d", v.Role, name, basis[name], n)
		}
	}
	var want []string
	notBound := 0
	for _, a := range v.Tracking.Advisories {
		want = append(want, a.Project+" "+a.Key+" "+a.Status+" "+strengthCell(a.Strength))
		if slices.Contains(a.Reasons, "binding_not_bound") {
			notBound++
		}
	}
	got := trackRows(section)
	if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))) {
		t.Errorf("%s tracking rows = %v, JSON %v", v.Role, got, want)
	}
	order := []string{"open", "partially_remediated", "new", "unverified", "remediated"}
	if !slices.IsSortedFunc(got, func(a, b string) int {
		return slices.Index(order, strings.Fields(a)[2]) - slices.Index(order, strings.Fields(b)[2])
	}) {
		t.Errorf("%s tracking order = %v", v.Role, got)
	}
	if n := strings.Count(section, "data-binding-not-bound"); n != notBound {
		t.Errorf("%s shows binding_not_bound %d times, JSON %d", v.Role, n, notBound)
	}
	libraries := regexp.MustCompile(`<tr data-library="([^"]*)" data-status="([^"]*)" data-strength="([^"]*)">`).FindAllStringSubmatch(section, -1)
	if len(libraries) != len(v.Tracking.Libraries) {
		t.Errorf("%s shows %d libraries, JSON %d", v.Role, len(libraries), len(v.Tracking.Libraries))
	}
	for _, l := range v.Tracking.Libraries {
		row := `<tr data-library="` + l.Project + " " + l.Ecosystem + " " + l.Package + `" data-status="` + l.Status + `" data-strength="` + strengthCell(l.Strength) + `">`
		if !strings.Contains(html.UnescapeString(section), row) {
			t.Errorf("%s lacks library row %s", v.Role, row)
		}
	}
	units := attrText(section, "data-unit")
	if strings.Count(section, "<tr data-unit=") != len(v.Units) {
		t.Errorf("%s shows %d units, JSON %d", v.Role, strings.Count(section, "<tr data-unit="), len(v.Units))
	}
	for _, u := range v.Units {
		if !strings.Contains(section, `data-unit="`+u.BeforeUnit.ID+`" data-result="`+u.UnitResult+`"`) {
			t.Errorf("%s unit %s is not %s: %q", v.Role, u.BeforeUnit.ID, u.UnitResult, units[u.BeforeUnit.ID])
		}
	}
	for _, g := range v.Inconclusive {
		if !strings.Contains(section, fmt.Sprintf(`data-inconclusive="%s" data-count="%d"`, g.Reason, g.Count)) {
			t.Errorf("%s lacks inconclusive group %s %d", v.Role, g.Reason, g.Count)
		}
	}
	for name, n := range map[string]int{"data-same-lock=": len(v.SourceDisagreement.Rows), "data-need=": len(v.Needs), "data-lock=": len(v.Sides.Before.Locks) + len(v.Sides.After.Locks)} {
		if got := strings.Count(section, name); got != n {
			t.Errorf("%s shows %d %s rows, JSON %d", v.Role, got, name, n)
		}
	}
	categories := attrText(section, "data-category")
	for _, pd := range v.GraphDelta {
		tables := map[string]map[string]evidence.Category{}
		if pd.AdvisoryUnits != nil {
			tables["advisory_units"] = pd.AdvisoryUnits.Categories
		}
		if pd.WholeLock != nil {
			tables["whole_lock"] = pd.WholeLock.Categories
		}
		for table, source := range tables {
			for name, c := range source {
				if key := pd.Project + " " + table + " " + name; categories[key] != strconv.Itoa(c.Count) {
					t.Errorf("%s category %s = %q, JSON %d", v.Role, key, categories[key], c.Count)
				}
			}
		}
	}
	for _, id := range []string{v.ComparisonID, v.Sides.Before.SideID, v.Sides.After.SideID} {
		if !strings.Contains(section, id) {
			t.Errorf("%s lacks %s", v.Role, id)
		}
	}
}

// hostileDocument is a comparison evidence document with markup in every free-text field a
// bundle can carry.
func hostileDocument() evidence.ComparisonEvidence {
	h := hostileMarkup
	hp := &h
	v := evidence.ComparisonView{Role: evidence.RolePair, ComparisonID: "x-" + h, Status: "partial", Binding: compare.Binding{Status: "bound"},
		Sides: evidence.Sides{Before: evidence.SideView{SideID: "s-" + h, TargetRevision: hp, Locks: []evidence.LockView{{Project: h, Path: h}}},
			After: evidence.SideView{SideID: "s-after", ExcludedLocks: []evidence.ExcludedLock{{Owner: h, Path: h}}, OpenQualifications: []string{h}}},
		GraphDelta: []evidence.ProjectDelta{{Project: h, WholeLock: &evidence.WholeLock{Basis: "placement",
			Categories: map[string]evidence.Category{"added": {Count: 1, Examples: []string{h}}}}}},
		Units: []evidence.UnitResult{{Project: h, BeforeUnit: evidence.UnitRef{ID: "c-1", Name: h, Version: h, Scope: "prod"}, UnitResult: "unchanged_affected",
			Advisories: []evidence.UnitAdvisory{{ID: h, Key: h, Aliases: []string{h}, Outcome: "remaining", RowID: "r-" + h}}, RuntimeFloorReason: hp}},
		Inconclusive: []evidence.InconclusiveGroup{{Reason: h, Count: 1, RowIDs: []string{h}, EvidenceNeeded: h, NextStep: h}},
		Claim:        evidence.ClearanceClaim{Value: "partial", Scope: h, Reasons: []string{h}, Statement: hp},
		Needs:        []evidence.Need{{Need: h, Status: h, Owner: h, Reason: h}},
		Tracking: evidence.Tracking{Advisories: []evidence.AdvisoryTrack{{Project: h, Key: h, Package: h, Ecosystem: h, IDs: []string{h}, Aliases: []string{h},
			Status: "open", Reasons: []string{h, "binding_not_bound"}, RowIDs: []string{h}}},
			Libraries: []evidence.LibraryTrack{{Project: h, Package: h, VersionsBefore: []string{h}, Status: "open",
				Advisories: []evidence.LibraryAdvisory{{Key: h, Status: "open"}}}}}}
	return evidence.ComparisonEvidence{Schema: evidence.ComparisonSchema, Kind: "pair", Algorithm: evidence.ComparisonAlgorithm,
		Comparisons: []evidence.ComparisonView{v}, Limits: []string{h}}
}

// largeSides is TestComparePlannerPacket's large-cardinality pair: 400 projects of six copies,
// each clearing advisory A on p0 and keeping advisory B on p1, bound on one frozen feed.
func largeSides() (*compare.Side, *compare.Side) {
	side := func(name, version string, withA bool) *compare.Side {
		s := &compare.Side{Provenance: compare.ProvenanceManifest, Scope: "all", Evaluator: 10, RunSHA256: compare.Sum([]byte(name))}
		for i := range 400 {
			dir := fmt.Sprintf("svc/%03d", i)
			g := &facts.Graph{Nodes: map[string]facts.Node{}, WorkspaceMembers: []string{"."}}
			for j := range 6 {
				loc, pkg, v := fmt.Sprintf("node_modules/p%d", j), fmt.Sprintf("p%d", j), "1.0.0"
				if j == 0 {
					v = version
				}
				g.Nodes[loc] = facts.Node{Location: loc, Name: pkg, Version: v, Ecosystem: "npm", Scope: "prod", Public: true}
				g.Edges = append(g.Edges, facts.Edge{To: loc, Name: pkg, Kind: "prod", Range: "*", Manifest: "package.json"})
			}
			records := []compare.Record{{Name: "p1", Version: "1.0.0", Scope: "prod", Advisories: []compare.Advisory{{IDs: []string{"GHSA-bbbb"}, Severity: "low", Affected: "<9.0.0", Source: "npm"}}}}
			if withA {
				records = append(records, compare.Record{Name: "p0", Version: "1.0.0", Scope: "prod",
					Advisories: []compare.Advisory{{IDs: []string{"GHSA-aaaa"}, Severity: "high", Affected: "<1.1.0", Source: "npm"}}})
			}
			s.Projects = append(s.Projects, compare.Project{Dir: dir, Ecosystem: "npm", Status: "audited", Members: []string{"."}, Tool: "npm", ToolVersion: "12.2.0",
				Lock: &compare.Evidence{Path: "raw/projects/0/package-lock.json", SHA256: strings.Repeat("a", 64)}, LockTarget: "package-lock.json",
				Passes:     []compare.Pass{{Scope: "all", Exit: 1, SHA256: strings.Repeat("b", 64)}, {Scope: "prod", Exit: 1, SHA256: strings.Repeat("c", 64)}},
				ReleaseAge: `{"declared":{}}`, Graph: g, EdgesAvailable: true, Records: records,
				Findings: compare.Evidence{Path: "findings.json", SHA256: strings.Repeat("d", 64)}})
			s.Evidence = append(s.Evidence, compare.Evidence{Path: "lock/" + dir, SHA256: compare.Sum([]byte(name + dir))})
		}
		s.ID = compare.SideID(s.Provenance, s.RunSHA256, s.Evidence)
		fixture := strings.Repeat("f", 64)
		s.Capture = &compare.Capture{Schema: compare.ContextSchema, Kind: "capture", Declared: compare.Context{Lineage: "lineage-1", BaselineRevision: "rev-1",
			ProjectRoots: []string{"."}, EvidenceOrigin: compare.ContextOrigin{Class: "frozen_fixture", FeedFixture: "feed-1", FeedFixtureSHA: fixture}},
			Observed: compare.Observed{InputsStable: true, FeedFixtureSHA256: fixture}}
		for _, p := range s.Projects {
			for _, pass := range p.Passes {
				s.Capture.Declared.EvidenceOrigin.Receipts = append(s.Capture.Declared.EvidenceOrigin.Receipts,
					compare.ContextReceipt{RequestSHA256: strings.Repeat("e", 64), ResponseSHA256: pass.SHA256, FixtureSHA256: fixture})
			}
		}
		return s
	}
	return side("large-before", "1.0.0", true), side("large-after", "1.1.0", false)
}

func TestComparisonEvidenceParityAndDisclosure(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	base := auditFixture(t, "npm/base", "npm")
	fix := auditFixture(t, "npm/fix-one", "npm")
	claims := "npm/evidence-claims/"

	t.Run("pairs", func(t *testing.T) {
		for _, tc := range []struct{ name, before, after, beforeContext, afterContext string }{
			{"fix-one", "npm/base", "npm/fix-one", "npm", "npm"},
			{"feed-drop", "npm/base", "npm/feed-drop", "npm", "npm"},
			{"partial repair", "npm/evidence-partial-repair/before", "npm/evidence-partial-repair/after", "npm", "npm"},
			{"moves", "npm/evidence-moves/before", "npm/evidence-moves/after", "npm", "npm"},
			{"unbound clear", claims + "fix/before", claims + "fix/after", "", ""},
			{"unknown units", claims + "unknown/before", claims + "unknown/after", "npm", "npm"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				before, after := auditFixture(t, tc.before, tc.beforeContext), auditFixture(t, tc.after, tc.afterContext)
				if tc.name == "unknown units" {
					before = auditFixture(t, tc.before, tc.beforeContext, "--scope", "prod")
					after = auditFixture(t, tc.after, tc.afterContext, "--scope", "prod")
				}
				e, _ := compareEvidence(t, before, after)
				page := expect(t, 0, testEnv(), compareArgs(before, after, "--format", "html")...).stdout
				if !strings.HasPrefix(page, "<!doctype html>") || !strings.Contains(page, `data-kind="pair"`) {
					t.Fatalf("not a page: %q", truncateText(page, 200))
				}
				checkParity(t, e.Comparisons[0], roleSection(t, page, "pair"))
				if tc.name == "unbound clear" && !strings.Contains(page, "data-binding-not-bound") {
					t.Error("the status cell does not show binding_not_bound")
				}
			})
		}
	})

	t.Run("chain", func(t *testing.T) {
		before := auditFixture(t, "npm/evidence-chain/before", "npm")
		parent := auditFixture(t, "npm/evidence-chain/parent", "npm")
		after := auditFixture(t, "npm/evidence-chain/after", "npm")
		e, _ := chainEvidence(t, before, parent, after)
		page := expect(t, 0, testEnv(), compareArgs(before, after, "--parent", parent, "--format", "html")...).stdout
		for _, v := range e.Comparisons {
			checkParity(t, v, roleSection(t, page, v.Role))
		}
		if !strings.Contains(page, `data-kind="chain"`) || strings.Index(page, `data-role="parent_step"`) > strings.Index(page, `data-role="immediate"`) ||
			strings.Index(page, `data-role="immediate"`) > strings.Index(page, `data-role="full_stack"`) {
			t.Error("the chain roles are not three sections in order")
		}
		// The lookup page shows the JSON lookup's values, per role.
		var l evidence.TrackingLookup
		data := expect(t, 0, testEnv(), compareArgs(before, after, "--parent", parent, "--format", "evidence", "--advisory", "GHSA-pppp-pppp-pppp")...).stdout
		if err := json.Unmarshal([]byte(data), &l); err != nil {
			t.Fatal(err)
		}
		lookupPage := expect(t, 0, testEnv(), compareArgs(before, after, "--parent", parent, "--format", "html", "--advisory", "GHSA-pppp-pppp-pppp")...).stdout
		for _, c := range l.Comparisons {
			section := roleSection(t, lookupPage, c.Role)
			var want []string
			for _, a := range c.Advisories {
				want = append(want, a.Project+" "+a.Key+" "+a.Status+" "+strengthCell(a.Strength))
				if !strings.Contains(html.UnescapeString(section), `data-matched-by="`+a.Project+" "+a.Key+`">`+a.MatchedBy+"<") {
					t.Errorf("%s lookup lacks matched_by %s", c.Role, a.MatchedBy)
				}
			}
			if got := trackRows(section); !slices.Equal(got, want) || !strings.Contains(section, `data-claim="`+c.Claim.Value+`"`) {
				t.Errorf("%s lookup page = %v, JSON %v %s", c.Role, got, want, c.Claim.Value)
			}
		}
		if !strings.Contains(lookupPage, `data-query="advisory">GHSA-pppp-pppp-pppp<`) || !strings.Contains(lookupPage, `data-alias-coverage="`+l.AliasCoverage+`"`) {
			t.Error("the lookup page does not echo the query and alias coverage")
		}
	})

	t.Run("determinism and disclosure", func(t *testing.T) {
		page := expect(t, 0, testEnv(), compareArgs(base, fix, "--format", "html")...).stdout
		moved := filepath.Join(t.TempDir(), "elsewhere")
		copyTree(t, fix, moved)
		if again := expect(t, 0, testEnv(), compareArgs(base, moved, "--format", "html")...).stdout; again != page {
			t.Error("relocated bundles changed the page bytes")
		}
		for _, dir := range []string{base, fix, moved} {
			if strings.Contains(page, filepath.Dir(dir)) || strings.Contains(page, dir) {
				t.Errorf("the page discloses a host path: %s", dir)
			}
		}
		for _, banned := range []string{"<script", "http://", "https://"} {
			if strings.Contains(page, banned) {
				t.Errorf("the page holds %q", banned)
			}
		}
	})

	t.Run("hostile text is escaped", func(t *testing.T) {
		doc := hostileDocument()
		page, err := report.ComparisonHTML(doc, "audit compare --before BEFORE --after AFTER --format evidence")
		if err != nil {
			t.Fatal(err)
		}
		l := evidence.TrackingLookup{Schema: evidence.ComparisonSchema, Kind: "tracking", Query: evidence.TrackingQuery{Advisory: &doc.Comparisons[0].Tracking.Advisories[0].IDs[0]},
			AliasCoverage: "complete", Comparisons: []evidence.TrackingComparison{{Role: "pair", Claim: doc.Comparisons[0].Claim,
				Advisories: []evidence.AdvisoryMatch{{AdvisoryTrack: doc.Comparisons[0].Tracking.Advisories[0], MatchedBy: "id"}},
				Libraries:  doc.Comparisons[0].Tracking.Libraries, Units: doc.Comparisons[0].Units}}}
		lookupPage, err := report.LookupHTML(l, "audit compare --before BEFORE --after AFTER --format evidence --advisory ID")
		if err != nil {
			t.Fatal(err)
		}
		for name, view := range map[string][]byte{"page": page, "lookup": lookupPage} {
			if strings.Contains(string(view), hostileMarkup) || strings.Count(string(view), "&lt;script&gt;") < 5 {
				t.Errorf("%s does not escape hostile text", name)
			}
		}
	})

	t.Run("large planner packet", func(t *testing.T) {
		start := time.Now()
		before, after := largeSides()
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
		v, err := evidence.BuildComparison(evidence.ComparisonInput{Role: evidence.RolePair, Pair: pair, Delta: d, Result: res})
		if err != nil {
			t.Fatal(err)
		}
		doc := evidence.NewComparisonEvidence("pair", []evidence.ComparisonView{v}, nil, nil)
		data, err := evidence.MarshalComparison(doc)
		if err != nil || len(data) > evidence.ComparisonLimit {
			t.Fatalf("evidence: %d bytes, %v", len(data), err)
		}
		built := time.Since(start)
		retrieve := "audit compare --before BEFORE --after AFTER --format evidence"
		page, err := report.ComparisonHTML(doc, retrieve)
		if err != nil || len(page) > report.ComparisonHTMLLimit {
			t.Fatalf("page: %d bytes, %v", len(page), err)
		}
		rendered := time.Since(start) - built
		serial(t)
		defer func(limit int) { report.ComparisonHTMLLimit = limit }(report.ComparisonHTMLLimit)
		report.ComparisonHTMLLimit = 1 << 30
		collapsed, err := report.ComparisonHTML(doc, retrieve)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("large planner packet: %d units, %d tracking entries; evidence %d bytes, built in %v; page %d bytes (%d with collapsed remainders), rendered in %v",
			len(v.Units), len(v.Tracking.Advisories), len(data), built, len(page), len(collapsed), rendered)
		if w := v.Associations.Whole; w.Cleared != 400 || w.Remaining != 400 || len(v.Units) != 800 || v.Claim.Value != "partial" {
			t.Errorf("large: %+v, %d units, claim %s", w, len(v.Units), v.Claim.Value)
		}
		// With collapsed remainders the page passes 1.2 MB, so the remainders are dropped, with
		// counts and the retrieval command; a page that still cannot fit fails.
		if len(collapsed) <= len(page) || strings.Contains(string(collapsed), "data-omitted=") || !strings.Contains(string(page), `data-omitted="770"`) ||
			!strings.Contains(string(page), "the full list: <code>"+retrieve+"</code>") {
			t.Errorf("the large page did not drop its remainders: %d and %d bytes", len(page), len(collapsed))
		}
		report.ComparisonHTMLLimit = 1000
		if out, err := report.ComparisonHTML(doc, ""); !errors.Is(err, report.ErrComparisonHTMLLimit) || out != nil {
			t.Errorf("oversize page: %d bytes, %v", len(out), err)
		}
		got := expect(t, 3, testEnv(), compareArgs(base, fix, "--format", "html")...)
		if got.stdout != "" || !strings.Contains(got.stderr, `"comparison_evidence_limit"`) {
			t.Errorf("oversize command: stdout %q stderr %q", truncateText(got.stdout, 80), got.stderr)
		}
	})
}
