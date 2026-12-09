package facts

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const vdOwnerLoc = "node_modules/vd-owner"

func vdCopy(name string) string { return vdOwnerLoc + "/node_modules/" + name }

// vendoredWorld is an npm project whose package vd-owner 1.0.0 vendors two affected copies,
// vd-x and vd-y (affected at 1.0.0, clear at 1.1.0). Each controller is declared ^1.0.0 at
// 1.0.0 and depends on vd-owner.
type vendoredWorld struct {
	graph    Graph
	project  model.Project
	evidence *projectionEvidence
}

func newVendoredWorld(controllers ...string) *vendoredWorld {
	w := &vendoredWorld{graph: Graph{Nodes: map[string]Node{}}, project: model.Project{Dir: ".", Ecosystem: "npm", Status: "audited"},
		evidence: newProjectionEvidence(map[string]ReleaseSnapshot{})}
	bundled := true
	w.graph.Nodes[vdOwnerLoc] = Node{Location: vdOwnerLoc, Name: "vd-owner", Version: "1.0.0", Public: true}
	setRelease(w.evidence, "vd-owner", "1.0.0", Release{Dependencies: map[string]string{"vd-x": "1.0.0", "vd-y": "1.0.0"},
		Bundled: []string{"vd-x", "vd-y"}})
	for _, name := range []string{"vd-x", "vd-y"} {
		location := vdCopy(name)
		w.graph.Nodes[location] = Node{Location: location, Name: name, Version: "1.0.0", Bundled: &bundled, BundleOwner: vdOwnerLoc}
		w.graph.Edges = append(w.graph.Edges, Edge{From: vdOwnerLoc, To: location, Name: name, Range: "1.0.0", Kind: "prod"})
		w.project.Libraries = append(w.project.Libraries, flaggedProject(name, "1.0.0", "<=1.0.0").Libraries...)
		setRelease(w.evidence, name, "1.0.0", Release{})
		setRelease(w.evidence, name, "1.1.0", Release{})
	}
	for _, name := range controllers {
		w.controller(name, "^1.0.0")
	}
	return w
}

// controller declares a controller whose installed release depends on vd-owner with the selector.
func (w *vendoredWorld) controller(name, ownerRange string) {
	location := "node_modules/" + name
	w.graph.Nodes[location] = Node{Location: location, Name: name, Version: "1.0.0", Public: true}
	w.graph.Edges = append(w.graph.Edges, Edge{Manifest: "package.json", To: location, Name: name, Range: "^1.0.0", Kind: "prod"},
		Edge{From: location, To: vdOwnerLoc, Name: "vd-owner", Range: ownerRange, Kind: "prod"})
	setRelease(w.evidence, name, "1.0.0", deps("vd-owner", ownerRange))
}

// ownerRelease publishes a vd-owner release vendoring vd-x and vd-y.
func (w *vendoredWorld) ownerRelease(version string) {
	setRelease(w.evidence, "vd-owner", version, Release{Dependencies: map[string]string{"vd-x": "1.1.0", "vd-y": "1.1.0"},
		Bundled: []string{"vd-x", "vd-y"}})
}

// affectOwner makes vd-owner 1.0.0 itself affected, fixed in 1.1.0.
func (w *vendoredWorld) affectOwner() {
	w.project.Libraries = append(w.project.Libraries, flaggedProject("vd-owner", "1.0.0", "<=1.0.0").Libraries...)
	w.ownerRelease("1.1.0")
}

// archive saves a complete, root-verified archive of a vd-owner release vendoring the versions.
func (w *vendoredWorld) archive(version, x, y string) {
	if w.evidence.archives == nil {
		w.evidence.archives = map[string]ArchiveSnapshot{}
	}
	w.evidence.archives["vd-owner@"+version] = ArchiveSnapshot{Complete: true, RootVerified: true, Integrity: "sha512-vd",
		Packages: []ArchivePackage{{Path: "package/node_modules/vd-x", Name: "vd-x", Version: x, Terminal: true},
			{Path: "package/node_modules/vd-y", Name: "vd-y", Version: y, Terminal: true}}}
}

func (w *vendoredWorld) evaluate() ProjectCandidates {
	return evaluateProjection(w.graph, w.project, w.evidence, projectionPolicy())
}

// vendoredCase builds one row of the outcome table.
type vendoredCase struct {
	name    string
	build   func() *vendoredWorld
	outcome string
	reason  string // the reason on the group's remaining or covered entries
	covered bool
	route   VendoredRoute
	step    string // the action of the one next step on each remaining entry, "" for none
}

func vendoredCases() []vendoredCase {
	return []vendoredCase{
		{name: "owner removed", build: func() *vendoredWorld {
			w := newVendoredWorld("vd-tool")
			setRelease(w.evidence, "vd-tool", "2.0.0", deps())
			return w
		}, outcome: "owner_removed", reason: "vendored_owner_removed", covered: true},
		{name: "owner updated, verified", build: func() *vendoredWorld {
			w := newVendoredWorld("vd-tool")
			setRelease(w.evidence, "vd-tool", "2.0.0", deps("vd-owner", "^2.0.0"))
			w.ownerRelease("2.0.0")
			w.archive("2.0.0", "1.1.0", "1.1.0")
			return w
		}, outcome: "owner_updated_verified", reason: "verified_archive", covered: true},
		{name: "direct owner, verified", build: func() *vendoredWorld {
			w := newVendoredWorld()
			w.graph.Edges = append(w.graph.Edges, Edge{Manifest: "package.json", To: vdOwnerLoc, Name: "vd-owner", Range: "^1.0.0", Kind: "prod"})
			w.ownerRelease("1.1.0")
			w.archive("1.1.0", "1.1.0", "1.1.0")
			return w
		}, outcome: "owner_updated_verified", reason: "verified_archive", covered: true},
		{name: "owner updated, unverified", build: func() *vendoredWorld {
			w := newVendoredWorld("vd-tool")
			setRelease(w.evidence, "vd-tool", "2.0.0", deps("vd-owner", "^2.0.0"))
			w.ownerRelease("2.0.0")
			return w
		}, outcome: "owner_updated_unverified", reason: "vendored_owner_update_unverified", step: "owner-upgrade",
			route: VendoredRoute{Kind: "controller-upgrade", Controller: "vd-tool", Target: "2.0.0", Outcome: "owner_updated_unverified",
				Reason: "vendored_owner_update_unverified"}},
		{name: "owner overridden", build: func() *vendoredWorld {
			w := newVendoredWorld()
			w.controller("vd-tool", "1.0.0")
			w.affectOwner()
			return w
		}, outcome: "owner_overridden", reason: "vendored_owner_override_unverified", step: "owner-override",
			route: VendoredRoute{Kind: "owner-override", Package: "vd-owner", Target: "1.1.0", Reason: "vendored_owner_override_unverified"}},
		{name: "owner kept", build: func() *vendoredWorld {
			w := newVendoredWorld("vd-tool")
			setRelease(w.evidence, "vd-tool", "2.0.0", deps("vd-owner", "^1.0.0"))
			return w
		}, outcome: "owner_kept", reason: "vendored_owner_kept",
			route: VendoredRoute{Kind: "replace-controller", Controller: "vd-tool", Reason: "vendored_owner_kept"}},
		{name: "no later release", build: func() *vendoredWorld { return newVendoredWorld("vd-tool") },
			outcome: "no_later_release", reason: "vendored_no_route",
			route: VendoredRoute{Kind: "replace-controller", Controller: "vd-tool", Reason: "vendored_no_route"}},
		{name: "shared owner, combined", build: func() *vendoredWorld {
			w := newVendoredWorld("vd-kit", "vd-tool")
			setRelease(w.evidence, "vd-tool", "2.0.0", deps())
			return w
		}, outcome: "no_later_release", reason: "vendored_no_route",
			route: VendoredRoute{Kind: "replace-controller", Controller: "vd-kit", Reason: "vendored_no_route"}},
		{name: "unknown, projection stopped", build: func() *vendoredWorld {
			w := newVendoredWorld("vd-tool")
			setRelease(w.evidence, "vd-tool", "2.0.0", deps("vd-owner", "^2.0.0", "vd-missing", "^1.0.0"))
			w.ownerRelease("2.0.0")
			return w
		}, outcome: "unknown", reason: "projection_metadata_incomplete",
			route: VendoredRoute{Kind: "none", Reason: "projection_metadata_incomplete"}},
	}
}

func vendoredGroupAt(t *testing.T, result ProjectCandidates, owner string) VendoredGroup {
	t.Helper()
	for _, g := range result.Vendored {
		if g.Owner.Location == owner {
			return g
		}
	}
	t.Fatalf("no vendored group for %s: %+v", owner, result.Vendored)
	return VendoredGroup{}
}

func controllerOutcome(g VendoredGroup, name string) string {
	for _, c := range g.Controllers {
		if c.Name == name {
			return c.Outcome
		}
	}
	return ""
}

// AC1: vendored affected copies are grouped by owner with the controller chain.
func TestVendoredGroups(t *testing.T) {
	graph, project, evidence := loadRecommendationFixture(t, "vendored", "one-owner")
	result := evaluateProjection(graph, project, evidence, projectionPolicy())
	if len(result.Vendored) != 1 {
		t.Fatalf("vendored groups: %+v", result.Vendored)
	}
	g := result.Vendored[0]
	if g.Owner.Name != "vd-owner" || g.Owner.Version != "3.0.0" || g.Owner.Location != vdOwnerLoc || g.Owner.Copy != "" {
		t.Fatalf("owner: %+v", g.Owner)
	}
	if g.Copies != 3 || len(g.CopyIDs) != 3 || g.More != 0 || g.WorstBand != "critical" {
		t.Fatalf("group copies: %+v", g)
	}
	if len(g.Controllers) != 1 || g.Controllers[0].Name != "vd-plugin" || g.Controllers[0].Manifest != "package.json" ||
		!slices.Equal(g.Controllers[0].Chain, []string{"vd-plugin", "vd-owner"}) || g.Controllers[0].Outcome != "no_later_release" {
		t.Fatalf("controllers: %+v", g.Controllers)
	}
	if g.Outcome != "no_later_release" || g.Route != (VendoredRoute{Kind: "replace-controller", Controller: "vd-plugin", Reason: "vendored_no_route"}) {
		t.Fatalf("outcome %s route %+v", g.Outcome, g.Route)
	}
	for _, name := range []string{"vd-a", "vd-b", "vd-c"} {
		entry, ok := copyEntry(result.Plan.Remaining, vdCopy(name))
		if !ok || entry.Reason != "vendored_no_route" || len(entry.NextSteps) != 0 {
			t.Fatalf("%s remaining: %+v", name, entry)
		}
	}
	checkPartition(t, result)
	checkCompanionSchema(t, result)
}

// AC2: each outcome of the table is produced by its condition.
func TestVendoredOutcomes(t *testing.T) {
	for _, tc := range vendoredCases() {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.build().evaluate()
			g := vendoredGroupAt(t, result, vdOwnerLoc)
			if g.Outcome != tc.outcome {
				t.Fatalf("outcome %s, want %s: %+v", g.Outcome, tc.outcome, g)
			}
			if tc.route.Kind != "" && g.Route != tc.route {
				t.Fatalf("route %+v, want %+v", g.Route, tc.route)
			}
			for _, name := range []string{"vd-x", "vd-y"} {
				location := vdCopy(name)
				covered := slices.Contains(result.Plan.Covered, location)
				if covered != tc.covered {
					t.Fatalf("%s covered %v, want %v: remaining %+v", name, covered, tc.covered, result.Plan.Remaining)
				}
				if tc.covered {
					continue
				}
				entry, _ := copyEntry(result.Plan.Remaining, location)
				if entry.Reason != tc.reason {
					t.Fatalf("%s reason %s, want %s", name, entry.Reason, tc.reason)
				}
				if tc.step == "" && len(entry.NextSteps) != 0 || tc.step != "" && (len(entry.NextSteps) != 1 || entry.NextSteps[0].Action != tc.step) {
					t.Fatalf("%s steps %+v, want %q", name, entry.NextSteps, tc.step)
				}
			}
			if tc.covered {
				rec := (*result.Recommendations)[0]
				if !slices.ContainsFunc(rec.Covered, func(c RecommendationCopy) bool { return c.Location == vdCopy("vd-x") && c.Reason == tc.reason }) {
					t.Fatalf("covered reason: %+v", rec.Covered)
				}
			}
			checkPartition(t, result)
			checkCompanionSchema(t, result)
		})
	}
}

// AC2: two controllers, one of which keeps the owner in every release while the other's next
// major drops it, take the owner_kept route; an override-set member that moves the owner gives
// the group owner_overridden ahead of replace.
func TestVendoredCombinedOutcome(t *testing.T) {
	keep := func(pin string) *vendoredWorld {
		w := newVendoredWorld()
		w.controller("vd-keep", pin)
		w.controller("vd-watch", pin)
		setRelease(w.evidence, "vd-keep", "2.0.0", deps("vd-owner", pin))
		setRelease(w.evidence, "vd-watch", "2.0.0", deps())
		return w
	}
	result := keep("^1.0.0").evaluate()
	g := vendoredGroupAt(t, result, vdOwnerLoc)
	if g.Outcome != "owner_kept" || g.Route != (VendoredRoute{Kind: "replace-controller", Controller: "vd-keep", Reason: "vendored_owner_kept"}) {
		t.Fatalf("combined: %s %+v", g.Outcome, g.Route)
	}
	if controllerOutcome(g, "vd-keep") != "owner_kept" || controllerOutcome(g, "vd-watch") != "shared_owner" {
		t.Fatalf("controller outcomes: %+v", g.Controllers)
	}
	if len(result.Joint) == 0 || result.Joint[0].Status == candidateFound {
		t.Fatalf("the pair was not tried as a joint set, or the joint cleared a kept owner: %+v", result.Joint)
	}

	w := keep("1.0.0")
	w.affectOwner()
	result = w.evaluate()
	g = vendoredGroupAt(t, result, vdOwnerLoc)
	if g.Outcome != "owner_overridden" || g.Route.Kind != "owner-override" || g.Route.Package != "vd-owner" || g.Route.Target != "1.1.0" {
		t.Fatalf("override ahead of replace: %s %+v", g.Outcome, g.Route)
	}
	if g.Owner.Copy == "" {
		t.Fatalf("affected owner has no copy ID: %+v", g.Owner)
	}

	// Two controllers that both drop the owner are evaluated as a joint set, which covers it.
	w = newVendoredWorld("vd-kit", "vd-tool")
	setRelease(w.evidence, "vd-kit", "2.0.0", deps())
	setRelease(w.evidence, "vd-tool", "2.0.0", deps())
	result = w.evaluate()
	g = vendoredGroupAt(t, result, vdOwnerLoc)
	if !slices.Contains(result.Plan.Covered, vdCopy("vd-x")) || g.Outcome != "owner_removed" || len(result.Plan.Joint) != 1 {
		t.Fatalf("joint set did not cover the group: %+v plan %+v", g, result.Plan)
	}
	checkPartition(t, result)
}

// AC3: owner_removed covers through the controller's picked action and makes that release the
// target; an unverified owner upgrade or override never covers and names the step with verify.
func TestVendoredCoverageRules(t *testing.T) {
	cases := vendoredCases()
	removed := cases[0].build().evaluate()
	rec := (*removed.Recommendations)[0]
	if rec.Status != candidateFound || len(rec.Actions) == 0 || rec.Actions[0].Target != "2.0.0" {
		t.Fatalf("owner removal is not the target: %+v", rec)
	}
	if !slices.ContainsFunc(removed.Plan.Actions, func(a PlanAction) bool { return a.Package == "vd-tool" && a.Target == "2.0.0" }) {
		t.Fatalf("plan has no controller action: %+v", removed.Plan.Actions)
	}
	upgrade := cases[3].build().evaluate()
	entry, _ := copyEntry(upgrade.Plan.Remaining, vdCopy("vd-x"))
	step := entry.NextSteps[0]
	if step.Package != "vd-tool" || step.Target != "2.0.0" || step.Owner == nil || *step.Owner != (StepOwner{Name: "vd-owner", Version: "2.0.0"}) ||
		step.Verify != "inspect-artifacts" || step.Reason != "vendored_owner_update_unverified" {
		t.Fatalf("owner-upgrade step: %+v", step)
	}
	override := cases[4].build().evaluate()
	entry, _ = copyEntry(override.Plan.Remaining, vdCopy("vd-x"))
	step = entry.NextSteps[0]
	if step.Package != "vd-owner" || step.Target != "1.1.0" || step.Verify != "inspect-artifacts" || step.Owner != nil {
		t.Fatalf("owner-override step: %+v", step)
	}
	for _, result := range []ProjectCandidates{upgrade, override} {
		if slices.Contains(result.Plan.Covered, vdCopy("vd-x")) {
			t.Fatal("an unverified owner move covered a vendored copy")
		}
	}
}

// AC4: archive evidence settles an owner upgrade and an owner override.
func TestVendoredArchiveVerification(t *testing.T) {
	upgrade := func() *vendoredWorld { return vendoredCases()[3].build() }
	override := func() *vendoredWorld { return vendoredCases()[4].build() }
	for _, tc := range []struct {
		name    string
		build   func() *vendoredWorld
		version string
		archive func(w *vendoredWorld, version string)
		covered bool
		x, y    string // reasons of vd-x and vd-y when remaining
	}{
		{name: "upgrade clear", build: upgrade, version: "2.0.0", archive: func(w *vendoredWorld, v string) { w.archive(v, "1.1.0", "1.1.0") }, covered: true},
		{name: "upgrade affected", build: upgrade, version: "2.0.0", archive: func(w *vendoredWorld, v string) { w.archive(v, "1.0.0", "1.1.0") },
			x: "affected_release"},
		{name: "upgrade incomplete", build: upgrade, version: "2.0.0", archive: func(w *vendoredWorld, v string) {
			w.archive(v, "1.1.0", "1.1.0")
			snapshot := w.evidence.archives["vd-owner@"+v]
			snapshot.Complete = false
			w.evidence.archives["vd-owner@"+v] = snapshot
		}, x: "vendored_owner_update_unverified", y: "vendored_owner_update_unverified"},
		{name: "override clear", build: override, version: "1.1.0", archive: func(w *vendoredWorld, v string) { w.archive(v, "1.1.0", "1.1.0") },
			x: "verified_archive", y: "verified_archive"},
		{name: "override affected", build: override, version: "1.1.0", archive: func(w *vendoredWorld, v string) { w.archive(v, "1.0.0", "1.1.0") },
			x: "affected_release", y: "verified_archive"},
		{name: "override incomplete", build: override, version: "1.1.0", archive: func(w *vendoredWorld, v string) {
			w.archive(v, "1.1.0", "1.1.0")
			snapshot := w.evidence.archives["vd-owner@"+v]
			snapshot.RootVerified = false
			w.evidence.archives["vd-owner@"+v] = snapshot
		}, x: "vendored_owner_override_unverified", y: "vendored_owner_override_unverified"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := tc.build()
			tc.archive(w, tc.version)
			result := w.evaluate()
			for name, want := range map[string]string{"vd-x": tc.x, "vd-y": tc.y} {
				location := vdCopy(name)
				if want == "" {
					if !slices.Contains(result.Plan.Covered, location) {
						t.Fatalf("%s not covered: %+v", name, result.Plan.Remaining)
					}
					continue
				}
				entry, ok := copyEntry(result.Plan.Remaining, location)
				if !ok || entry.Reason != want {
					t.Fatalf("%s: %+v, want reason %s", name, entry, want)
				}
				for _, step := range entry.NextSteps {
					if want == "verified_archive" && (step.Action != "owner-override" || step.Verify != "") {
						t.Fatalf("verified override step: %+v", step)
					}
					if want == "affected_release" {
						t.Fatalf("an affected vendored version names a step: %+v", step)
					}
				}
			}
			checkPartition(t, result)
		})
	}
}

// AC5: no override or refresh step and no plan move is ever produced for a vendored copy; an
// override of the owner's own copy is allowed.
func TestVendoredNeverOverridden(t *testing.T) {
	ownerOverride := false
	for _, tc := range vendoredCases() {
		result := tc.build().evaluate()
		vendored := func(location string) bool { return strings.HasPrefix(location, vdOwnerLoc+"/") }
		check := func(entries []RecommendationCopy) {
			for _, entry := range entries {
				for _, step := range entry.NextSteps {
					if vendored(entry.Location) && (step.Action == "override" || step.Action == "refresh") {
						t.Errorf("%s: %s step for vendored %s", tc.name, step.Action, entry.Location)
					}
					if entry.Location == vdOwnerLoc && step.Action == "override" {
						ownerOverride = true
					}
				}
			}
		}
		check(result.Plan.Remaining)
		for _, rec := range *result.Recommendations {
			check(rec.Remaining)
		}
		for _, a := range result.Plan.Actions {
			if vendored(a.Location) {
				t.Errorf("%s: plan action %s at vendored %s", tc.name, a.Action, a.Location)
			}
		}
	}
	if !ownerOverride {
		t.Fatal("no fixture overrides the owner's own copy")
	}
}
