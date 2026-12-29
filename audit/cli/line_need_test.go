package cli

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A plan's action waits for the new runtime when today's version is not enough. A line counts as its
// newest release, an exact release as itself and a floor as its lowest release. Python has no such links.
func TestLinkAgainstTheKindOfTheVersion(t *testing.T) {
	for _, r := range []struct{ ecosystem, runtime, exact, line, floor, evaluated, below, inLine, above string }{
		{"npm", "node", "18.5.0", "18", "18.0.0", "24.x", ">=16", ">=18.12.0", ">=20"},
		{"php", "php", "8.2.5", "8.2", "8.2.0", "8.4.x", ">=8.1", ">=8.2.12", ">=8.3"},
	} {
		for _, tc := range []struct {
			need, basis, current string
			enough               bool
		}{
			{r.below, "exact", r.exact, true}, {r.below, "line", r.line, true}, {r.below, "floor", r.floor, true},
			{r.inLine, "exact", r.exact, false}, {r.inLine, "line", r.line, true}, {r.inLine, "floor", r.floor, false},
			{r.above, "exact", r.exact, false}, {r.above, "line", r.line, false}, {r.above, "floor", r.floor, false},
		} {
			t.Run(r.runtime+"/"+tc.basis+" needs "+tc.need, func(t *testing.T) {
				candidates := &facts.ProjectCandidates{
					Recommendations: &[]facts.Recommendation{{ReleaseEvidence: []facts.RecommendationRelease{{Package: "zz/kind", Version: "1.3.0", Engines: map[string]string{r.runtime: tc.need}}}}},
					Runtime:         &facts.RuntimeBaseline{Runtime: r.runtime, Current: tc.current, CurrentBasis: tc.basis, Recommended: r.evaluated, Evaluated: r.evaluated},
					Plan:            &facts.ConsolidatedPlan{Actions: []facts.PlanAction{{RecommendationAction: facts.RecommendationAction{Action: "range-refresh", Package: "zz/kind", Target: "1.3.0"}}}}}
				bundle{Manifest: manifest{Projects: make([]projectRun, 1)}, candidates: &candidateEvidence{}}.attachRuntime(0, model.Project{Dir: ".", Ecosystem: r.ecosystem}, candidates)
				actions := candidates.Plan.Actions
				if len(actions) != 2 || (actions[1].Prerequisite == "") != tc.enough || actions[1].PrerequisiteReason != "" {
					t.Errorf("%+v, want enough: %t", actions, tc.enough)
				}
			})
		}
	}
}

// A line is compared at its newest release, so a line that ends never moves to itself.
func TestLineNeverMovesToItself(t *testing.T) {
	for _, tc := range []struct {
		first, current, basis string
		above                 bool
	}{
		{"24.0.0", "24", "line", false}, {"26.0.0", "24", "line", true}, {"24.0.0", "22.9.0", "exact", true}, {"24.0.0", "24.1.0", "exact", false},
	} {
		if got := (runtimeBinding{tc.current, "", tc.basis}).compare(model.CompareVersions)(tc.first, tc.current) > 0; got != tc.above {
			t.Errorf("%s above %s %s: %t", tc.first, tc.basis, tc.current, got)
		}
	}
}

// What a locked package needs of today's runtime follows the same rule, in the first list and in the
// one for the runtime that the plan was evaluated on.
func TestImpactOfALine(t *testing.T) {
	for _, r := range []struct {
		runtime, line, target, inLine, above string
		rules                                rangeRules
	}{
		{"node", "24", "24.x", ">=24.5.0", ">=26", nodeRanges},
		{"php", "8.4", "8.4.x", ">=8.4.12", ">=8.6", phpRanges},
	} {
		needs := []facts.RuntimeImpact{{Package: "zz-in", Requires: r.inLine}, {Package: "zz-above", Requires: r.above}}
		base := &facts.RuntimeBaseline{Runtime: r.runtime, Current: r.line, CurrentBasis: "line", Recommended: r.target, Evaluated: r.line}
		lines := impactLines(base, freshness.Choice{}, false)
		rows := impactOn(needs, lines[len(lines)-1], r.rules)
		if len(rows) != 1 || rows[0].Package != "zz-above" || rows[0].Line != r.line || rows[0].Reason != "requires_newer" {
			t.Errorf("%s: %+v", r.runtime, rows)
		}
		base.Impact = []facts.RuntimeImpact{{Package: "zz-in", Requires: r.inLine, Line: r.line}, {Package: "zz-above", Requires: r.above, Line: r.line}}
		if rows := evaluatedImpact(base); len(rows) != 1 || rows[0].Package != "zz-above" {
			t.Errorf("%s, evaluated: %+v", r.runtime, rows)
		}
	}
}
