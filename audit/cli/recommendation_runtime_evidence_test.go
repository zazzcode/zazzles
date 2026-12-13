package cli

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestRuntimeImpactReasons: the reason rules on one row, for Node.js ranges and Composer
// constraints, on the current bound value and on a move target.
func TestRuntimeImpactReasons(t *testing.T) {
	for _, tc := range []struct {
		name, requires, reason string
		at                     impactLine
		rules                  rangeRules
	}{
		{"node floor later patch", "^18.20.0 || >=20", "requires_newer_patch", impactLine{"18.0.0", "18", true}, nodeRanges},
		{"node pin later patch", ">=22.12.0", "requires_newer_patch", impactLine{"22.11.0", "22", true}, nodeRanges},
		{"node exclusive partial", ">18.19 <19 || >=20", "requires_newer_patch", impactLine{"18.19.1", "18", true}, nodeRanges},
		{"node hyphen", "18.20.0 - 18.30.0", "requires_newer_patch", impactLine{"18.0.0", "18", true}, nodeRanges},
		{"node newer line", ">=26", "requires_newer", impactLine{"18.0.0", "18", true}, nodeRanges},
		{"node older patches only", ">=24.0.0 <24.10.0", "excludes_line", impactLine{"24.11.1", "24", true}, nodeRanges},
		{"node upper bound", ">=14 <20", "excludes_line", impactLine{"24.11.1", "24", true}, nodeRanges},
		{"node move target", ">=24.15.0 <24.20.0", "excludes_line", impactLine{lineCeiling("24.x"), "24", false}, nodeRanges},
		{"php pin later patch", "^8.1.30 || ^8.3", "requires_newer_patch", impactLine{"8.1.27", "8.1", true}, phpRanges},
		{"php newer line", ">=8.3", "requires_newer", impactLine{"8.1.27", "8.1", true}, phpRanges},
		{"php upper bound", ">=7.4 <8.1", "excludes_line", impactLine{"8.1.27", "8.1", true}, phpRanges},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := impactOn([]facts.RuntimeImpact{{Package: "p", Requires: tc.requires}}, tc.at, tc.rules)
			if len(rows) != 1 || rows[0].Line != tc.at.line || rows[0].Reason != tc.reason {
				t.Errorf("impact %+v, want line %s, reason %s", rows, tc.at.line, tc.reason)
			}
		})
	}
}

// TestLinkPrerequisiteCases: each prerequisite case of one package action against the current
// runtime, with the reason a link carries.
func TestLinkPrerequisiteCases(t *testing.T) {
	type link struct{ basis, prerequisite, reason string }
	runtimeLink := link{"runtime", "runtime-upgrade", ""}
	unknownCurrent := link{"runtime", "runtime-upgrade", "current_runtime_unknown"}
	unknownRelease := link{"runtime", "runtime-upgrade", "release_requirement_unknown"}
	nodeFloor := &facts.RuntimeBaseline{Runtime: "node", Current: "18.0.0", CurrentBasis: "floor", Evaluated: "24.x"}
	nodeUnbound := &facts.RuntimeBaseline{Runtime: "node", CurrentBasis: "unbound", Evaluated: "24.x"}
	phpPin := &facts.RuntimeBaseline{Runtime: "php", Current: "8.1.27", CurrentBasis: "exact", Evaluated: "8.3.x"}
	// Python's current actions were judged on the current environment, so they never link.
	python := &facts.RuntimeBaseline{Runtime: "python", Current: "3.9.0", Evaluated: "3.12.x"}
	for _, tc := range []struct {
		name    string
		base    *facts.RuntimeBaseline
		target  string
		engines map[string]string // nil: no release evidence for the target
		want    link
	}{
		{"admitted on the current line", nodeFloor, "1.0.1", map[string]string{"node": ">=16"}, link{}},
		{"admitted only on the evaluated line", nodeFloor, "2.0.0", map[string]string{"node": ">=20"}, runtimeLink},
		{"floor matched as its bound value", nodeFloor, "2.0.0", map[string]string{"node": "^18.20.0 || >=20"}, runtimeLink},
		{"no runtime requirement", nodeFloor, "1.0.1", map[string]string{}, link{}},
		{"no release evidence", nodeFloor, "1.0.1", nil, unknownRelease},
		{"requirement not matched", nodeFloor, "1.0.1", map[string]string{"node": "not a range"}, unknownRelease},
		{"no target", nodeFloor, "", nil, link{}},
		{"unknown current, requirement", nodeUnbound, "1.0.1", map[string]string{"node": ">=16"}, unknownCurrent},
		{"unknown current, no requirement", nodeUnbound, "1.0.1", map[string]string{}, link{}},
		{"unknown current, no release evidence", nodeUnbound, "1.0.1", nil, unknownCurrent},
		{"unknown current, no target", nodeUnbound, "", nil, unknownCurrent},
		{"composer admitted", phpPin, "1.0.1", map[string]string{"php": ">=8.1"}, link{}},
		{"composer evaluated line only", phpPin, "1.1.0", map[string]string{"php": "^8.2"}, runtimeLink},
		{"composer no release evidence", phpPin, "1.1.0", nil, unknownRelease},
		{"python no release evidence", python, "1.1.0", nil, link{}},
		{"python requirement", python, "1.1.0", map[string]string{"python": ">=3.12"}, link{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidates := &facts.ProjectCandidates{Recommendations: &[]facts.Recommendation{},
				Plan: &facts.ConsolidatedPlan{Actions: []facts.PlanAction{{RecommendationAction: facts.RecommendationAction{
					Action: "range-refresh", Package: "zz", Target: tc.target}}}}}
			if tc.engines != nil {
				*candidates.Recommendations = append(*candidates.Recommendations, facts.Recommendation{
					ReleaseEvidence: []facts.RecommendationRelease{{Package: "zz", Version: tc.target, Engines: tc.engines}}})
			}
			linkPrerequisites(tc.base, nil, candidates)
			action := candidates.Plan.Actions[0]
			if got := (link{action.Basis, action.Prerequisite, action.PrerequisiteReason}); got != tc.want {
				t.Errorf("%+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestLifecycleEvidenceUnavailable: a lifecycle object that cannot be derived on the bundle's
// schedule leaves conflicts and observed empty and says so in the baseline's limits, instead of
// reading as "no conflicts".
func TestLifecycleEvidenceUnavailable(t *testing.T) {
	var b bundle
	b.Manifest.RuntimeLifecycle = &lifecycle.Raw{AssessedAt: "2026-12-12T00:00:00Z",
		Schedule: lifecycle.ScheduleRef{ID: "another-snapshot", SHA256: "00"},
		Declarations: []model.RuntimeDeclaration{{ID: "d1", Project: ".", Runtime: "node", Source: "runtime_evidence",
			Environment: "observed:production", Declaration: "22.11.0", Normalized: []string{"22"}}}}
	base := &facts.RuntimeBaseline{Runtime: "node", Conflicts: []facts.RuntimeConflict{}, Observed: []facts.RuntimeObserved{}}
	b.attachLifecycle(base, ".")
	if base.Conflicts == nil || len(base.Conflicts) != 0 || base.Observed == nil || len(base.Observed) != 0 ||
		!slices.Equal(base.Limits, []string{"runtime_lifecycle_unavailable"}) {
		t.Errorf("baseline: conflicts %+v observed %+v limits %v", base.Conflicts, base.Observed, base.Limits)
	}
}
