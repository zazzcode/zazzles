package evidence

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// reasonsFile is the comparator's reason constants, read as source so that a constant added
// without a decision fails the completeness test.
const reasonsFile = "../compare/reasons.go"

// reasonValues evaluates every string constant of a Go source file, concatenations of other
// constants of the file included.
func reasonValues(t *testing.T, src string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), reasonsFile, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	exprs := map[string]ast.Expr{}
	var names []string
	for _, decl := range f.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		for _, spec := range g.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, name := range vs.Names {
				exprs[name.Name] = vs.Values[i]
				names = append(names, name.Name)
			}
		}
	}
	var eval func(e ast.Expr) string
	eval = func(e ast.Expr) string {
		switch x := e.(type) {
		case *ast.BasicLit:
			s, err := strconv.Unquote(x.Value)
			if err != nil {
				t.Fatal(err)
			}
			return s
		case *ast.Ident:
			v, ok := exprs[x.Name]
			if !ok {
				t.Fatalf("constant %s is not declared in %s", x.Name, reasonsFile)
			}
			return eval(v)
		case *ast.BinaryExpr:
			if x.Op != token.ADD {
				t.Fatalf("unsupported operator %s", x.Op)
			}
			return eval(x.X) + eval(x.Y)
		case *ast.ParenExpr:
			return eval(x.X)
		}
		t.Fatalf("unsupported constant expression %T", e)
		return ""
	}
	var out []string
	for _, name := range names {
		out = append(out, eval(exprs[name]))
	}
	return out
}

// inconclusiveNeedTable is the expected need of each inconclusive reason: reason,
// evidence_needed, next_step.
var inconclusiveNeedTable = [][3]string{
	{"binding_unbound", "comparison_context_capture", "Audit both states with one --comparison-context declaration"},
	{"binding_bound_with_reasons", "comparison_context_capture", "Audit both states with one --comparison-context declaration"},
	{"binding_conflict", "comparison_context_capture", "Audit both states with one --comparison-context declaration"},
	{"detection_not_comparable", "comparable_detection", "Re-audit both states with the same scope, passes and detector"},
	{"feed_omission_same_version", "frozen_feed_replay", "Audit both states against one frozen feed fixture"},
	{"predicate_changed", "frozen_feed_replay", "Audit both states against one frozen feed fixture"},
	{"predicate_unavailable", "frozen_feed_replay", "Audit both states against one frozen feed fixture"},
	{"predicate_unsupported", "supported_advisory_range", "Inspect the linked run-evidence disagreement"},
	{"predicate_contradicts_detector", "source_reconciliation", "Compare the detector record with the linked range"},
	{"detector_version_changed", "same_detector_version", "Re-audit one state with the other's detector version"},
	{"prerelease_successor", "stable_successor_or_frozen_feed", "Choose a stable successor, or replay on a frozen feed"},
	{"ambiguous_lineage", "copy_lineage_evidence", "Inspect the row's before and after sets"},
	{"ambiguous_replacement", "copy_lineage_evidence", "Inspect the row's before and after sets"},
	{"baseline_incomplete", "complete_lock_graph", "Resolve the listed graph gaps on that side"},
	{"after_graph_incomplete", "complete_lock_graph", "Resolve the listed graph gaps on that side"},
	{"before_unit_unknown", "unit_status", "Resolve the copy's unknown reason"},
	{"after_unit_unknown", "unit_status", "Resolve the copy's unknown reason"},
	{"audit_python_differs", "audit_on_application_python", "Run pip-audit on the application's Python in both states, and audit them again"},
	{"pin_dropped_by_marker", "pin_removed", "Remove the pin that only its marker leaves out, and audit again"},
	{"environment_changed", "runtime_only_step", "Audit right after the runtime change, with the same packages, settings and --comparison-context lineage, and pass that folder as --parent"},
	{"environment_unobserved", "environment_capture", "Capture runtime and platform on both sides"},
	{"first_step_incomplete", "runtime_only_step", "Audit right after the runtime change, with the same packages, settings and --comparison-context lineage, and pass that folder as --parent"},
	{"first_step_detector_changed", "runtime_only_step", "Audit right after the runtime change, with the same packages, settings and --comparison-context lineage, and pass that folder as --parent"},
	{"first_step_scope_changed", "runtime_only_step", "Audit right after the runtime change, with the same packages, settings and --comparison-context lineage, and pass that folder as --parent"},
	{"first_step_packages_changed", "runtime_only_step", "Audit right after the runtime change, with the same packages, settings and --comparison-context lineage, and pass that folder as --parent"},
	{"first_step_advisories_changed", "runtime_only_step", "Audit right after the runtime change, with the same packages, settings and --comparison-context lineage, and pass that folder as --parent"},
	{"discovery_incomplete", "complete_discovery", "Make every directory of the target readable, and audit each state again"},
	{"second_step_not_cleared", "second_step_clear", "Inspect the advisory in the immediate comparison"},
	{"replaced_or_provided", "provider_evidence", "Inspect the providing package"},
	{"publisher_check_incomplete", "publisher_check", "Run both sides with --publisher-advisories until the package is checked"},
	{"alias_conflict", "alias_evidence", "Inspect the linked advisory IDs"},
	{"identity_ambiguous", "alias_evidence", "Inspect the linked advisory IDs"},
}

func inconclusiveRow(id string, reasons ...string) *compare.Row {
	return &compare.Row{Kind: compare.KindAdvisory, ID: id, Outcome: compare.OutcomeInconclusive, Reasons: reasons}
}

func TestComparisonEvidenceInconclusiveNeeds(t *testing.T) {
	if len(inconclusiveNeeds) != len(inconclusiveNeedTable) {
		t.Errorf("%d mapped reasons, the table maps %d", len(inconclusiveNeeds), len(inconclusiveNeedTable))
	}
	for _, want := range inconclusiveNeedTable {
		t.Run(want[0], func(t *testing.T) {
			// Each reason beside an annotation: the annotation is never a group.
			groups, total := inconclusiveGroups([]*compare.Row{inconclusiveRow("r-1", want[0], compare.ReasonSuccessorOutsideBeforePredicate)})
			if total != 1 || len(groups) != 1 {
				t.Fatalf("groups = %+v total %d", groups, total)
			}
			g := groups[0]
			if g.Reason != want[0] || g.EvidenceNeeded != want[1] || g.NextStep != want[2] || g.Count != 1 || g.NonAdditive {
				t.Errorf("group = %+v, want %v", g, want)
			}
		})
	}
	t.Run("a row with two reasons counts in both groups once in the total", func(t *testing.T) {
		rows := []*compare.Row{
			inconclusiveRow("r-1", compare.ReasonAmbiguousLineage, compare.ReasonAmbiguousReplacement),
			inconclusiveRow("r-2", compare.ReasonAmbiguousLineage),
			{Kind: compare.KindAdvisory, ID: "r-3", Outcome: compare.OutcomeCleared, Reasons: []string{compare.ReasonRouteRemoved}},
		}
		groups, total := inconclusiveGroups(rows)
		if total != 2 || len(groups) != 2 {
			t.Fatalf("groups = %+v total %d", groups, total)
		}
		if groups[0].Reason != "ambiguous_lineage" || groups[0].Count != 2 || !groups[0].NonAdditive ||
			groups[1].Reason != "ambiguous_replacement" || groups[1].Count != 1 || !groups[1].NonAdditive {
			t.Errorf("groups = %+v", groups)
		}
	})
	t.Run("annotations alone are unmapped", func(t *testing.T) {
		groups, _ := inconclusiveGroups([]*compare.Row{inconclusiveRow("r-1", compare.ReasonSeverityUnknown, compare.ReasonReachLost+"apps/a")})
		if len(groups) != 1 || groups[0].Reason != unmappedReason {
			t.Errorf("groups = %+v", groups)
		}
	})
	t.Run("every reason constant has a decision", func(t *testing.T) {
		src, err := os.ReadFile(reasonsFile)
		if err != nil {
			t.Fatal(err)
		}
		values := reasonValues(t, string(src))
		if len(values) < len(inconclusiveNeedTable) {
			t.Fatalf("read %d constants", len(values))
		}
		if undecided := undecidedReasons(values); len(undecided) != 0 {
			t.Errorf("reasons without a decision: %v", undecided)
		}
		for _, want := range inconclusiveNeedTable {
			if !slices.Contains(values, want[0]) {
				t.Errorf("mapped reason %s is not a comparator constant", want[0])
			}
		}
		for _, a := range annotationReasons {
			if !slices.Contains(values, a) {
				t.Errorf("annotation %s is not a comparator constant", a)
			}
		}
		// A test build with an injected constant: a new reason without a decision fails.
		injected := string(src) + "\nconst ReasonInjectedForTest = \"injected_for_test\"\n"
		if undecided := undecidedReasons(reasonValues(t, injected)); !slices.Equal(undecided, []string{"injected_for_test"}) {
			t.Errorf("injected constant: undecided = %v", undecided)
		}
	})
}

func TestComparisonEvidenceUnitResults(t *testing.T) {
	adv := func(outcomes ...string) []UnitAdvisory {
		var out []UnitAdvisory
		for _, o := range outcomes {
			out = append(out, UnitAdvisory{Outcome: o})
		}
		return out
	}
	for _, tc := range []struct {
		name      string
		outcomes  []string
		successor bool
		want      string
	}{
		{"every advisory cleared", []string{"cleared", "cleared"}, true, unitFullyCleared},
		{"one cleared, two remaining", []string{"cleared", "remaining", "remaining"}, true, unitPartiallyCleared},
		{"cleared beside a new advisory on the successor", []string{"cleared", "new"}, true, unitPartiallyCleared},
		{"a removal clear", []string{"cleared"}, false, unitRemoved},
		{"nothing cleared", []string{"remaining"}, true, unitUnchangedAffected},
		{"remaining beside inconclusive, nothing cleared", []string{"remaining", "inconclusive"}, true, unitUnchangedAffected},
		{"only inconclusive", []string{"inconclusive"}, true, unitInconclusive},
		{"inconclusive beside a new advisory", []string{"inconclusive", "new"}, true, unitInconclusive},
		{"a clear beside an inconclusive advisory", []string{"cleared", "inconclusive"}, true, unitInconclusive},
		{"a clear beside remaining and inconclusive", []string{"cleared", "remaining", "inconclusive"}, true, unitPartiallyCleared},
	} {
		if got := unitResult(adv(tc.outcomes...), tc.successor); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

// partialRepairPair is the partial-repair field note in memory: lib 2.1.0 moves to 2.4.0, X1
// clears and X2 and X3 remain.
func partialRepairPair(t *testing.T) (*compare.Pair, *compare.Delta, *compare.Result) {
	t.Helper()
	advisory := func(id, affected string) compare.Advisory {
		return compare.Advisory{IDs: []string{id}, Severity: "high", Affected: affected, Source: "npm"}
	}
	side := func(name, version string, advisories ...compare.Advisory) *compare.Side {
		g := &facts.Graph{Nodes: map[string]facts.Node{"node_modules/lib": {Location: "node_modules/lib", Name: "lib", Version: version,
			Ecosystem: "npm", Scope: "prod", Public: true}},
			Edges: []facts.Edge{{To: "node_modules/lib", Name: "lib", Kind: "prod", Range: "^2.1.0", Manifest: "package.json"}}}
		p := compare.Project{Dir: ".", Ecosystem: "npm", Status: "audited", Members: []string{"."}, Tool: "npm", ToolVersion: "12.2.0",
			Lock: &compare.Evidence{Path: "raw/lock", SHA256: compare.Sum([]byte(name))}, LockTarget: "package-lock.json",
			Passes:     []compare.Pass{{Scope: "all", Exit: 1, SHA256: compare.Sum([]byte(name + "pass"))}, {Scope: "prod", Exit: 1, SHA256: compare.Sum([]byte(name + "pass"))}},
			ReleaseAge: `{}`, Graph: g, EdgesAvailable: true,
			Records: []compare.Record{{Name: "lib", Version: version, Scope: "prod", Advisories: advisories}}}
		s := &compare.Side{ID: "s-" + name, Provenance: compare.ProvenanceManifest, Scope: "all", Evaluator: 10, RunSHA256: compare.Sum([]byte(name)),
			Projects: []compare.Project{p}}
		return s
	}
	x1, x2, x3 := advisory("GHSA-xxx1", "<2.3.0"), advisory("GHSA-xxx2", "<3.0.0"), advisory("GHSA-xxx3", ">=2.0.0 <4.0.0")
	pair, err := compare.Bind(side("before", "2.1.0", x1, x2, x3), side("after", "2.4.0", x2, x3), nil, nil)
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
	return pair, d, res
}

func TestComparisonEvidencePartialRepairRuntimeFloor(t *testing.T) {
	pair, d, res := partialRepairPair(t)
	after := ComparisonSide{Findings: model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm", Tool: model.Tool{Name: "npm"}}},
		Run: &model.RunRecord{Tools: []model.RunTool{{Name: "npm", Runtime: &model.RunRuntime{Name: "node", Version: "20.11.0"}}}}}}
	in := ComparisonInput{Role: RolePair, Pair: pair, Delta: d, Result: res, After: after}

	v, err := BuildComparison(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Units) != 1 || v.Units[0].UnitResult != unitPartiallyCleared || v.Units[0].RuntimeFloor != nil ||
		v.Units[0].RuntimeFloorReason == nil || *v.Units[0].RuntimeFloorReason != floorUnavailable {
		t.Fatalf("without remediation facts: %+v", v.Units)
	}

	recs := []facts.Recommendation{{Controller: facts.Edge{To: "node_modules/lib", Name: "lib"},
		RuntimeOption: &facts.RecommendationRuntimeOption{Target: "3.0.0", Engines: map[string]string{"node": ">=22"}}}}
	in.After.Candidates = []facts.ProjectCandidates{{Dir: ".", Ecosystem: "npm", Recommendations: &recs,
		Runtime: &facts.RuntimeBaseline{Runtime: "node", Current: ">=20", CurrentSource: "engines"}}}
	v, err = BuildComparison(in)
	if err != nil {
		t.Fatal(err)
	}
	f := v.Units[0].RuntimeFloor
	if f == nil || v.Units[0].RuntimeFloorReason != nil || f.CandidateEngines["node"] != ">=22" || f.Compatibility != "not_inferred" ||
		f.DeclaredRuntime == nil || f.DeclaredRuntime.Value != ">=20" || f.DeclaredRuntime.Source != "engines" ||
		f.ObservedRuntime == nil || *f.ObservedRuntime != "node 20.11.0" {
		t.Errorf("runtime floor = %+v", f)
	}
}

func TestComparisonEvidenceSizeCuts(t *testing.T) {
	pair, d, res := partialRepairPair(t)
	v, err := BuildComparison(ComparisonInput{Role: RolePair, Pair: pair, Delta: d, Result: res})
	if err != nil {
		t.Fatal(err)
	}
	doc := NewComparisonEvidence("pair", []ComparisonView{v}, nil, nil)
	full, err := MarshalComparison(doc)
	if err != nil {
		t.Fatal(err)
	}
	defer func(limit int) { ComparisonLimit = limit }(ComparisonLimit)

	// Just under the full size: examples go first, and the units stay.
	ComparisonLimit = len(full) - 1
	cut, data, err := fitComparison(doc)
	if err != nil || len(data) > ComparisonLimit {
		t.Fatalf("fit: %d bytes, %v", len(data), err)
	}
	if !slices.Contains(cut.Limits, "section_cut:examples") || len(cut.Comparisons[0].Units) != 1 || cut.Complete {
		t.Errorf("examples cut: limits %v, units %d", cut.Limits, len(cut.Comparisons[0].Units))
	}
	if c := cut.Comparisons[0].GraphDelta[0].WholeLock.Categories["replaced"]; c.Count != 1 || len(c.Examples) != 0 {
		t.Errorf("a cut example changed its count: %+v", c)
	}

	// Without room for the unit, units go, with their count, and the claim stays.
	withoutUnits := v
	withoutUnits.Units = []UnitResult{}
	base, _ := MarshalComparison(NewComparisonEvidence("pair", []ComparisonView{withoutUnits}, nil, nil))
	ComparisonLimit = len(base) + 40
	cut, _, err = fitComparison(doc)
	if err != nil || len(cut.Comparisons[0].Units) != 0 || cut.Comparisons[0].UnitsCut != 1 || !slices.Contains(cut.Limits, "section_cut:units") ||
		cut.Comparisons[0].Claim.Value != v.Claim.Value {
		t.Errorf("units cut: %v %+v", err, cut.Limits)
	}

	// A document that cannot fit fails and prints nothing.
	ComparisonLimit = 100
	if data, err := MarshalComparison(doc); !errors.Is(err, ErrComparisonLimit) || data != nil {
		t.Errorf("oversize: %d bytes, %v", len(data), err)
	}
	if len(v.Tracking.Advisories) != 3 || len(v.Tracking.Libraries) != 1 || !strings.Contains(string(full), `"advisories_cut":0`) {
		t.Errorf("tracking = %+v", v.Tracking)
	}

	// Without room for any unit or tracking entry, tracking entries go last, with their counts.
	bare := withoutUnits
	bare.Tracking.Advisories, bare.Tracking.Libraries = []AdvisoryTrack{}, []LibraryTrack{}
	ComparisonLimit = len(full)
	base, _ = MarshalComparison(NewComparisonEvidence("pair", []ComparisonView{bare}, nil, nil))
	ComparisonLimit = len(base) + 40
	cut, _, err = fitComparison(doc)
	if ct := cut.Comparisons[0].Tracking; err != nil || len(ct.Advisories) != 0 || ct.AdvisoriesCut != 3 || ct.LibrariesCut != 1 ||
		!slices.Contains(cut.Limits, "section_cut:tracking") || cut.Comparisons[0].UnitsCut != 1 {
		t.Errorf("tracking cut: %v %+v %+v", err, cut.Limits, ct)
	}
}
