package facts

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// round3Steps runs the next-step search and the change annotation for every affected copy.
func round3Steps(t *testing.T, graph Graph, project model.Project, evidence *candidateEvidence, reason string, policy VersionPolicy) map[string][]RecommendationStep {
	t.Helper()
	copies := Assess(graph, project, "all", nil, policy.Match)
	index := indexGraph(graph)
	packages, _ := indexFindings(graph, project.Libraries)
	search := &coordinatedSearch{candidateSearch: &candidateSearch{
		graph: index, reach: index.reachability(), scope: candidateScope("all"),
		source: evidence, match: policy.Match, packages: packages, policy: &policy,
		snapshots: make(map[string]ReleaseSnapshot), archives: make(map[archiveKey]ArchiveSnapshot),
	}}
	var rec Recommendation
	for _, copy := range copies.Copies {
		if copy.Status == "affected" && copy.Record != nil {
			rec.Remaining = append(rec.Remaining, RecommendationCopy{Location: copy.Location, Record: copy.Record,
				Name: copy.Name, Version: copy.Version, Reason: reason})
		}
	}
	search.addNextSteps(&rec)
	search.annotateChanges(&rec)
	steps := make(map[string][]RecommendationStep)
	for _, copy := range rec.Remaining {
		steps[copy.Location] = copy.NextSteps
	}
	return steps
}

func round3All(graph Graph, project model.Project, evidence *candidateEvidence, policy VersionPolicy) []Recommendation {
	copies := Assess(graph, project, "all", nil, policy.Match)
	return *EvaluateRecommendations(graph, project, copies, "all", evidence, policy).Recommendations
}

func round3For(t *testing.T, recs []Recommendation, controller string) Recommendation {
	t.Helper()
	i := slices.IndexFunc(recs, func(r Recommendation) bool { return r.Controller.To == controller })
	if i < 0 {
		t.Fatalf("no recommendation for %s: %+v", controller, recs)
	}
	return recs[i]
}

func round3Policy() VersionPolicy {
	policy := fixturePolicy()
	policy.Match = caretMatch
	return policy
}

func round3Deprecated(r Release) Release {
	yes := true
	r.Deprecated = &yes
	return r
}

func round3Project(libs ...model.Project) model.Project {
	out := libs[0]
	for _, p := range libs[1:] {
		out.Libraries = append(out.Libraries, p.Libraries...)
	}
	return out
}

// Rule: a parent step never names a parent release a captured advisory covers.
func TestRound3ParentStepSkipsAffectedParentRelease(t *testing.T) {
	graph, project, evidence := pinnedChildFixture()
	evidence.packages["owner"] = available(map[string]Release{
		"2.0.0": release(map[string]string{"one": ">=1.0.2"}),
		"2.1.0": release(map[string]string{"one": ">=1.0.2"}),
	})
	snapshot := evidence.packages["owner"]
	snapshot.Advisories = []PackageAdvisory{{ID: "GHSA-parent-range", Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "owner",
		Ranges: []model.OSVRange{{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "2.0.0"}, {LastAffected: "2.0.0"}}}}}}}}
	snapshot.AdvisoriesComplete = true
	evidence.packages["owner"] = snapshot
	got := round3Steps(t, graph, project, evidence, "range_excludes", fixturePolicy())["one"]
	if len(got) != 2 || got[0].Action != "parent-upgrade" || got[0].Package != "owner" || got[0].Target != "2.1.0" || got[1].Action != "override" {
		t.Fatalf("steps = %+v, want parent-upgrade to 2.1.0 then override", got)
	}
}

// Rule: a deprecated release is never a controller target; the installed one stays assessable.
func TestRound3DeprecatedNeverTarget(t *testing.T) {
	t.Run("controller search skips the deprecated release", func(t *testing.T) {
		graph := directCandidateGraph("1.0.0")
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{
			"1.0.2": round3Deprecated(release(nil)), "1.0.3": release(nil),
		})}}
		result := recommendFixture(graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence)
		if result.Status != candidateFound || result.Actions[0].Target != "1.0.3" {
			t.Fatalf("target = %+v, want 1.0.3", result.Actions)
		}
		// The newest clearing release being deprecated leaves the older one.
		evidence.packages["example"] = available(map[string]Release{"1.0.2": release(nil), "1.0.3": round3Deprecated(release(nil))})
		result = recommendFixture(graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence)
		if result.Status != candidateFound || result.Actions[0].Target != "1.0.2" {
			t.Fatalf("target = %+v, want 1.0.2", result.Actions)
		}
	})
	t.Run("only deprecated releases clear gives replace", func(t *testing.T) {
		graph := directCandidateGraph("1.0.0")
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{
			"1.0.2": round3Deprecated(release(nil)), "1.0.3": release(nil),
		})}}
		// 1.0.3 is affected too, so the deprecated 1.0.2 is the only clearing release.
		evidence.packages["example"] = available(map[string]Release{"1.0.1": release(nil), "1.0.2": round3Deprecated(release(nil))})
		got := round3Steps(t, graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence, "range_excludes", fixturePolicy())["example"]
		if len(got) != 1 || got[0].Action != "replace" || got[0].Reason != "no_clearing_release_deprecated" || got[0].Target != "" {
			t.Fatalf("steps = %+v, want replace with no_clearing_release_deprecated", got)
		}
	})
	t.Run("deprecated installed release stays eligible", func(t *testing.T) {
		graph := directCandidateGraph("1.0.0")
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{
			"1.0.0": round3Deprecated(release(nil)), "1.0.2": release(nil),
		})}}
		result := recommendFixture(graph, flaggedProject("example", "1.0.0", "<1.0.2"), evidence)
		if result.Status != candidateFound || result.Eligibility != "eligible" || result.InstalledDeprecated == nil || !*result.InstalledDeprecated {
			t.Fatalf("installed deprecation made the controller ineligible: %+v", result)
		}
	})
}

// Rule: the root declaration change reports its size and a refactor on a major; refreshes never do.
func TestRound3ChangeSizeAndRefactor(t *testing.T) {
	t.Run("root action major and 0.x minor", func(t *testing.T) {
		for _, tc := range []struct{ from, fixed, target, size string }{
			{"1.0.0", "<2.0.0", "2.0.0", "major"},
			{"0.1.0", "<0.2.0", "0.2.0", "major"},
			{"1.0.0", "<1.1.0", "1.1.0", "minor"},
		} {
			graph := directCandidateGraph(tc.from)
			node := graph.Nodes["example"]
			node.Version = tc.from
			graph.Nodes["example"] = node
			evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{tc.target: release(nil)})}}
			result := recommendFixture(graph, flaggedProject("example", tc.from, tc.fixed), evidence)
			action := result.Actions[0]
			if result.Status != candidateFound || action.ChangeSize != tc.size || action.RefactorRequired != (tc.size == "major") {
				t.Fatalf("%s->%s: %+v", tc.from, tc.target, action)
			}
		}
	})
	t.Run("child-refresh keeps size without refactor", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		project = flaggedProject("one", "1.0.0", "<2.0.0")
		evidence.packages["one"] = available(map[string]Release{"2.0.0": release(nil)})
		evidence.packages["owner"] = available(map[string]Release{"1.0.1": release(map[string]string{"one": ">=1.0.0", "two": "1.0.0"})})
		// owner itself is affected so the plan moves it, and the child is refreshed inside the new range.
		project.Libraries = append(project.Libraries, flaggedProject("owner", "1.0.0", "<1.0.1").Libraries...)
		result := recommendFixture(graph, project, evidence)
		i := slices.IndexFunc(result.Actions, func(a RecommendationAction) bool { return a.Action == "child-refresh" })
		if result.Status != candidateFound || i < 0 {
			t.Fatalf("no child-refresh: %+v", result)
		}
		refresh := result.Actions[i]
		if refresh.ChangeSize != "major" || refresh.RefactorRequired {
			t.Fatalf("child-refresh = %+v", refresh)
		}
		if root := result.Actions[0]; root.ChangeSize != "patch" || root.RefactorRequired {
			t.Fatalf("root = %+v", root)
		}
	})
	t.Run("next steps", func(t *testing.T) {
		// refresh crossing a major: never a refactor.
		graph := directCandidateGraph(">=1.0.0")
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{"2.0.0": release(nil)})}}
		step := round3Steps(t, graph, flaggedProject("example", "1.0.0", "<2.0.0"), evidence, "range_excludes", fixturePolicy())["example"]
		if len(step) != 1 || step[0].Action != "refresh" || step[0].Current != "1.0.0" || step[0].ChangeSize != "major" || step[0].RefactorRequired {
			t.Fatalf("refresh = %+v", step)
		}
		// manifest-edit crossing a major.
		graph = directCandidateGraph("1.0.0")
		step = round3Steps(t, graph, flaggedProject("example", "1.0.0", "<2.0.0"), evidence, "range_excludes", fixturePolicy())["example"]
		if len(step) != 1 || step[0].Action != "manifest-edit" || step[0].ChangeSize != "major" || !step[0].RefactorRequired {
			t.Fatalf("manifest-edit = %+v", step)
		}
		// a minor manifest-edit is not a refactor.
		evidence.packages["example"] = available(map[string]Release{"1.1.0": release(nil)})
		step = round3Steps(t, graph, flaggedProject("example", "1.0.0", "<1.1.0"), evidence, "range_excludes", fixturePolicy())["example"]
		if len(step) != 1 || step[0].ChangeSize != "minor" || step[0].RefactorRequired {
			t.Fatalf("minor manifest-edit = %+v", step)
		}
		// override and parent-upgrade crossing a major.
		g, p, e := pinnedChildFixture()
		p = flaggedProject("one", "1.0.0", "<2.0.0")
		e.packages["one"] = available(map[string]Release{"2.0.0": release(nil)})
		e.packages["owner"] = available(map[string]Release{"2.0.0": release(map[string]string{"one": ">=2.0.0"})})
		got := round3Steps(t, g, p, e, "range_excludes", fixturePolicy())["one"]
		if len(got) != 2 || got[0].Action != "parent-upgrade" || got[0].Current != "1.0.0" || got[0].Target != "2.0.0" ||
			got[0].ChangeSize != "major" || !got[0].RefactorRequired ||
			got[1].Action != "override" || got[1].Current != "1.0.0" || got[1].ChangeSize != "major" || !got[1].RefactorRequired {
			t.Fatalf("parent steps = %+v", got)
		}
		// upgrade-blocked crossing a major.
		g = directCandidateGraph("1.0.0")
		needs := release(nil)
		needs.Engines = map[string]string{"ext-xml": "*"}
		e = &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{"2.0.0": needs})}}
		got = round3Steps(t, g, flaggedProject("example", "1.0.0", "<2.0.0"), e, "affected_release", fixturePolicy())["example"]
		if len(got) != 1 || got[0].Action != "upgrade-blocked" || got[0].ChangeSize != "major" || !got[0].RefactorRequired {
			t.Fatalf("upgrade-blocked = %+v", got)
		}
	})
}

// Rule: peers a plan's installed release needs, and an installed copy does not satisfy, are listed.
func TestRound3UnmetPeers(t *testing.T) {
	for _, installed := range []string{"8.1.0", "9.2.0"} {
		graph, project, evidence := resolutionFixture("^1.0.0")
		graph.Nodes["sharedpeer"] = Node{Location: "sharedpeer", Name: "sharedpeer", Version: installed, Public: true}
		graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "sharedpeer", Name: "sharedpeer", Range: installed, Kind: "prod"})
		expected := release(nil)
		expected.PeerDependencies = map[string]string{"sharedpeer": "^9.0.0"}
		evidence.packages["extra"] = available(map[string]Release{"1.2.0": expected})
		result := round3For(t, round3All(graph, project, evidence, round3Policy()), "owner")
		i := slices.IndexFunc(result.Actions, func(a RecommendationAction) bool { return a.Action == dependencyResolution && a.Package == "extra" })
		if result.Status != candidateFound || i < 0 {
			t.Fatalf("installed=%s: no resolution action: %+v", installed, result)
		}
		got := result.Actions[i].UnmetPeers
		if installed == "8.1.0" {
			if !reflect.DeepEqual(got, []string{"extra 1.2.0 → sharedpeer ^9.0.0 (installed 8.1.0)"}) {
				t.Fatalf("unmet peers = %q", got)
			}
		} else if len(got) != 0 {
			t.Fatalf("satisfied peer listed: %q", got)
		}
	}
}

func round3BecomesFixture(aTwo map[string]string) (Graph, model.Project, *candidateEvidence) {
	graph := Graph{Nodes: map[string]Node{
		"a":     {Location: "a", Name: "a", Version: "1.0.0", Public: true},
		"b":     {Location: "b", Name: "b", Version: "1.0.0", Public: true},
		"c-old": {Location: "c-old", Name: "c", Version: "1.0.0", Public: true},
		"c-new": {Location: "c-new", Name: "c", Version: "1.1.0", Public: true},
	}, Edges: []Edge{
		{Manifest: "package.json", To: "a", Name: "a", Range: "1.0.0", Kind: "prod"},
		{Manifest: "package.json", To: "b", Name: "b", Range: "1.0.0", Kind: "prod"},
		{From: "a", To: "c-old", Name: "c", Range: "1.0.0", Kind: "prod"},
		{From: "b", To: "c-new", Name: "c", Range: "1.1.0", Kind: "prod"},
	}}
	project := round3Project(flaggedProject("a", "1.0.0", "<2.0.0"), flaggedProject("c", "1.0.0", "<=1.1.0"), flaggedProject("c", "1.1.0", "<=1.1.0"))
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"a": available(map[string]Release{"2.0.0": release(aTwo)}),
		"b": available(map[string]Release{"1.0.1": release(map[string]string{"c": "1.1.0"})}),
		"c": available(map[string]Release{"1.0.0": release(nil), "1.1.0": release(nil)}),
	}}
	return graph, project, evidence
}

// Rule: a selector a changed release re-declares resolves to a still-affected locked copy.
func TestRound3BecomesLockedCopy(t *testing.T) {
	graph, project, evidence := round3BecomesFixture(map[string]string{"c": "1.1.0"})
	recs := round3All(graph, project, evidence, fixturePolicy())
	a := round3For(t, recs, "a")
	i := slices.IndexFunc(a.Remaining, func(c RecommendationCopy) bool { return c.Location == "c-old" })
	if a.Status != candidateFound || a.Actions[0].Target != "2.0.0" || i < 0 {
		t.Fatalf("a = %+v", a)
	}
	entry := a.Remaining[i]
	if entry.Reason != "becomes_locked_copy" || entry.Target != "1.1.0" || entry.Becomes != "c-new" || len(entry.NextSteps) != 0 {
		t.Fatalf("entry = %+v", entry)
	}
	plan := consolidatePlan(recs, nil)
	j := slices.IndexFunc(plan.Remaining, func(c RecommendationCopy) bool { return c.Location == "c-old" })
	if j < 0 || plan.Remaining[j].Becomes != "c-new" || plan.Remaining[j].Reason != "becomes_locked_copy" {
		t.Fatalf("plan.Remaining lost the becomes entry: %+v", plan.Remaining)
	}
	// An unchanged selector (the same pin) is not a reuse of another copy.
	graph, project, evidence = round3BecomesFixture(map[string]string{"c": "1.0.0"})
	a = round3For(t, round3All(graph, project, evidence, fixturePolicy()), "a")
	for _, copy := range append(slices.Clone(a.Remaining), a.Covered...) {
		if copy.Becomes != "" || copy.Reason == "becomes_locked_copy" {
			t.Fatalf("unchanged route set Becomes: %+v", copy)
		}
	}
}

func round3TightBudget(t *testing.T) {
	budget := recommendationBudget
	t.Cleanup(func() { recommendationBudget = budget })
	recommendationBudget = 600
}

func round3GrandFixture(extraPin bool) (Graph, model.Project, *candidateEvidence) {
	node := func(name string) Node { return Node{Location: name, Name: name, Version: "1.0.0", Public: true} }
	graph := Graph{Nodes: map[string]Node{"rootctl": node("rootctl"), "grand": node("grand"), "parentpkg": node("parentpkg"), "leaf": node("leaf")},
		Edges: []Edge{
			{Manifest: "package.json", To: "rootctl", Name: "rootctl", Range: "1.0.0", Kind: "prod"},
			{From: "rootctl", To: "grand", Name: "grand", Range: "^1.0.0 || ^2.0.0", Kind: "prod"},
			{From: "grand", To: "parentpkg", Name: "parentpkg", Range: "1.0.0", Kind: "prod"},
			{From: "parentpkg", To: "leaf", Name: "leaf", Range: "1.0.0", Kind: "prod"},
		}}
	if extraPin {
		graph.Nodes["holder"] = node("holder")
		graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "holder", Name: "holder", Range: "1.0.0", Kind: "prod"},
			Edge{From: "holder", To: "parentpkg", Name: "parentpkg", Range: "1.0.0", Kind: "prod"})
	}
	project := round3Project(flaggedProject("rootctl", "1.0.0", "<2.0.0"), flaggedProject("leaf", "1.0.0", "<2.0.0"))
	// The lock already holds grand at 1.0.0 under a range that admits 2.0.0, and rootctl 2.0.0 repeats that range,
	// so the package manager keeps the locked copy (a widened range is re-resolved, not retained).
	// Many older grand releases spend the planner's per-release share of the budget before it
	// reaches grand 2.0.0 (the next-step search has its own budget), which leaves leaf remaining.
	grandReleases := map[string]Release{"2.0.0": release(map[string]string{"parentpkg": "2.0.0"})}
	for i := 1; i <= 80; i++ {
		grandReleases[fmt.Sprintf("1.0.%d", i)] = release(map[string]string{"parentpkg": "1.0.0"})
	}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"rootctl":   available(map[string]Release{"2.0.0": release(map[string]string{"grand": "^1.0.0 || ^2.0.0"})}),
		"grand":     available(grandReleases),
		"parentpkg": available(map[string]Release{"2.0.0": release(map[string]string{"leaf": "^2.0.0"})}),
		"leaf":      available(map[string]Release{"2.0.0": release(nil)}),
	}}
	return graph, project, evidence
}

// Rule: when a second package pins the parent's parent, a grandparent refresh is not named.
func TestRound3GrandparentStep(t *testing.T) {
	round3TightBudget(t)
	graph, project, evidence := round3GrandFixture(false)
	result := round3For(t, round3All(graph, project, evidence, round3Policy()), "rootctl")
	i := slices.IndexFunc(result.Remaining, func(c RecommendationCopy) bool { return c.Location == "leaf" })
	if result.Status != candidateFound || result.Actions[0].Target != "2.0.0" || i < 0 {
		t.Fatalf("plan = %+v", result)
	}
	steps := result.Remaining[i].NextSteps
	if len(steps) != 2 {
		t.Fatalf("steps = %+v", steps)
	}
	g := steps[0]
	if g.Action != "parent-upgrade" || g.Package != "grand" || g.Target != "2.0.0" || g.Current != "1.0.0" ||
		g.Reason != "admits_parentpkg 2.0.0" || !reflect.DeepEqual(g.Through, []string{"parentpkg 2.0.0", "leaf 2.0.0"}) || len(g.Selectors) != 0 {
		t.Fatalf("grandparent step = %+v", g)
	}
	if steps[1].Action != "override" || steps[1].Package != "leaf" {
		t.Fatalf("second step = %+v", steps[1])
	}
}

func TestRound3GrandparentStepNeedsSingleOwner(t *testing.T) {
	round3TightBudget(t)
	graph, project, evidence := round3GrandFixture(true)
	result := round3For(t, round3All(graph, project, evidence, round3Policy()), "rootctl")
	i := slices.IndexFunc(result.Remaining, func(c RecommendationCopy) bool { return c.Location == "leaf" })
	if i < 0 {
		t.Fatalf("plan = %+v", result)
	}
	for _, step := range result.Remaining[i].NextSteps {
		if step.Package == "grand" {
			t.Fatalf("grandparent step despite a second holder: %+v", result.Remaining[i].NextSteps)
		}
	}
	if steps := result.Remaining[i].NextSteps; len(steps) != 1 || steps[0].Action != "override" {
		t.Fatalf("steps = %+v, want the override alone", steps)
	}
}
