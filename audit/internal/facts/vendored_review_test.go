package facts

import (
	"slices"
	"testing"
)

// Review R1: vd-tool 2.0.0 moves vd-owner to ^2.0.0 but also depends on vd-mid, which needs
// vd-owner 1.0.0 exactly. A clear archive of vd-owner 2.0.0 does not clear the vendored copies:
// the locked owner release stays installed on another path, and the trial record, the
// controller outcome and the group agree.
func TestVendoredOwnerKeptOnAnotherPath(t *testing.T) {
	w := newVendoredWorld("vd-tool")
	setRelease(w.evidence, "vd-tool", "2.0.0", deps("vd-owner", "^2.0.0", "vd-mid", "^1.0.0"))
	setRelease(w.evidence, "vd-mid", "1.0.0", deps("vd-owner", "1.0.0"))
	w.ownerRelease("2.0.0")
	w.archive("2.0.0", "1.1.0", "1.1.0")
	result := w.evaluate()
	for _, location := range []string{vdCopy("vd-x"), vdCopy("vd-y")} {
		if slices.Contains(result.Plan.Covered, location) {
			t.Fatalf("%s covered although vd-mid keeps vd-owner 1.0.0: %v", location, result.Plan.Covered)
		}
		for _, rec := range *result.Recommendations {
			if slices.ContainsFunc(rec.Covered, func(c RecommendationCopy) bool { return c.Location == location }) {
				t.Fatalf("recommendation %s covers %s", rec.Controller.Name, location)
			}
		}
	}
	g := vendoredGroupAt(t, result, vdOwnerLoc)
	if g.Outcome != controllerOutcome(g, "vd-tool") || g.Outcome != "owner_kept" {
		t.Fatalf("group %s, controller %s: %+v", g.Outcome, controllerOutcome(g, "vd-tool"), g)
	}
	checkPartition(t, result)
}

// Review R1, the removal path: a projected tree that installs the owner afresh at a new release
// and again at its locked release keeps the owner; it neither removes nor updates it.
func TestVendoredOwnerGoneKeepsLockedRelease(t *testing.T) {
	w := newVendoredWorld("vd-tool")
	setRelease(w.evidence, "vd-tool", "2.0.0", deps())
	copies := Assess(w.graph, w.project, "all", nil, projectionPolicy().Match)
	s, locked, gaps := explainSearch(w.graph, w.project, copies, "all", w.evidence, projectionPolicy())
	affected, uncertain := splitCopies(locked)
	root := s.graph.roots[slices.IndexFunc(s.graph.roots, func(e Edge) bool { return e.To == "node_modules/vd-tool" })]
	search := &coordinatedSearch{candidateSearch: s, root: root, gaps: gaps, affected: affected, uncertain: uncertain, budget: recommendationBudget}
	search.indexMembers()
	changed := map[string]releaseChoice{root.To: {version: "2.0.0", release: deps()}}
	for _, packages := range [][]ProjectedPackage{
		{{Name: "vd-owner", Version: "2.0.0"}, {Name: "vd-owner", Version: "1.0.0"}},
		{{Name: "vd-owner", Version: "1.0.0", Location: vdOwnerLoc, Reused: true}, {Name: "vd-owner", Version: "2.0.0"}},
	} {
		search.projections = map[string]*Projection{root.To: {Controller: root.To, Target: "2.0.0", Packages: map[string][]ProjectedPackage{"vd-owner": packages}}}
		if state := search.ownerGone(vdOwnerLoc, nil, changed); state.state != ownerKept {
			t.Fatalf("%+v: owner state %+v, want kept", packages, state)
		}
		entry, _, outcome := search.vendoredMember(affected[0], nil, nil, changed)
		if outcome == clears {
			t.Fatalf("%+v: vendored copy cleared: %+v", packages, entry)
		}
	}
}

// Review P1: when the archive shows every open copy affected at the route's release, the group's
// route in the companion is none with affected_release.
func TestVendoredAllAffectedRoute(t *testing.T) {
	for _, tc := range []struct {
		name    string
		build   func() *vendoredWorld
		version string
	}{
		{name: "upgrade", build: vendoredCases()[3].build, version: "2.0.0"},
		{name: "override", build: vendoredCases()[4].build, version: "1.1.0"},
	} {
		w := tc.build()
		w.archive(tc.version, "1.0.0", "1.0.0")
		g := vendoredGroupAt(t, w.evaluate(), vdOwnerLoc)
		if g.Route != (VendoredRoute{Kind: "none", Reason: "affected_release"}) {
			t.Errorf("%s: route %+v, want none with affected_release", tc.name, g.Route)
		}
	}
}

// Review S3: a group none of whose controllers was projected is unknown with bundle_unverified.
func TestVendoredUnknownWithoutProjection(t *testing.T) {
	w := newVendoredWorld("vd-tool")
	setRelease(w.evidence, "vd-tool", "2.0.0", Release{DependencyReason: "metadata_incomplete"})
	g := vendoredGroupAt(t, w.evaluate(), vdOwnerLoc)
	if g.Outcome != "unknown" || g.Route != (VendoredRoute{Kind: "none", Reason: "bundle_unverified"}) {
		t.Fatalf("group %s route %+v", g.Outcome, g.Route)
	}
}

// Review Q1: a controller step never names a release at or below the plan's target for the
// controller, nor one whose projection keeps the owner.
func TestVendoredControllerStepGuard(t *testing.T) {
	w := newVendoredWorld("vd-tool")
	setRelease(w.evidence, "vd-tool", "2.0.0", deps())
	setRelease(w.evidence, "vd-tool", "3.0.0", deps())
	p, _, plan := planOf(t, w.graph, w.project, w.evidence, projectionPolicy())
	root := p.search.graph.roots[slices.IndexFunc(p.search.graph.roots, func(e Edge) bool { return e.To == "node_modules/vd-tool" })]
	plan.Actions = append(plan.Actions, PlanAction{RecommendationAction: RecommendationAction{Action: parentUpgrade, Package: "vd-tool",
		Location: root.To, Current: "1.0.0", Target: "2.0.0"}})
	c := &vendoredController{VendoredController: VendoredController{Manifest: root.Manifest, Name: "vd-tool", Outcome: outcomeRemoved}, root: root, owner: vdOwnerLoc}
	for _, target := range []string{"1.5.0", "2.0.0"} {
		c.Target = target
		if step := p.controllerStep(c, plan); step != nil {
			t.Errorf("step to %s at or below the plan's 2.0.0: %+v", target, step)
		}
	}
	c.Target = "3.0.0"
	if step := p.controllerStep(c, plan); step == nil || step.Target != "3.0.0" || step.Current != "2.0.0" {
		t.Fatalf("step above the plan's target: %+v", step)
	}
	if p.search.projectionMemo == nil {
		p.search.projectionMemo = map[string]*Projection{}
	}
	p.search.projectionMemo[root.To+"\x00"+"3.0.0"] = &Projection{Controller: root.To, Target: "3.0.0",
		Packages: map[string][]ProjectedPackage{"vd-owner": {{Name: "vd-owner", Version: "1.0.0", Location: vdOwnerLoc, Reused: true}}}}
	if step := p.controllerStep(c, plan); step != nil {
		t.Fatalf("step to a release whose projection keeps the owner: %+v", step)
	}
}

// Standards: the one route ranking the evaluator's owner override and the digest's pick share.
func TestStepRank(t *testing.T) {
	partial := RecommendationStep{Action: "parent-upgrade", Target: "2.0.0", RemainingSelectors: []Edge{{Name: "x"}}}
	for _, tc := range []struct {
		step               RecommendationStep
		declared, vendored bool
		want               int
	}{
		{RecommendationStep{Action: "refresh", Target: "1.0.1", ResolvesStatus: clears}, false, false, RankRefresh},
		{RecommendationStep{Action: "refresh", Target: "1.0.1", ResolvesStatus: clears}, false, true, RankNone},
		{RecommendationStep{Action: "parent-upgrade", Target: "1.1.0"}, true, false, RankParent},
		{RecommendationStep{Action: "parent-upgrade", Target: "1.1.0"}, false, false, RankNone},
		{RecommendationStep{Action: "override", Target: "1.1.0"}, false, false, RankOverride},
		{RecommendationStep{Action: "manifest-edit", Target: "2.0.0", ChangeSize: "major"}, true, false, RankParentBreaking},
		{RecommendationStep{Action: "override", Target: "2.0.0", RefactorRequired: true}, false, false, RankOverrideBreaking},
		{RecommendationStep{Action: "override", Target: "2.0.0"}, false, true, RankNone},
		{RecommendationStep{Action: "replace"}, false, false, RankReplace},
		{RecommendationStep{Action: "upgrade-blocked"}, false, false, RankBlocked},
		{RecommendationStep{Action: stepOwnerOverride, Target: "2.0.0"}, false, true, RankNone},
		{partial, true, false, RankNone},
	} {
		if got := StepRank(tc.step, tc.declared, tc.vendored); got != tc.want {
			t.Errorf("%+v declared %v vendored %v: rank %d, want %d", tc.step, tc.declared, tc.vendored, got, tc.want)
		}
	}
}
