package facts

import (
	"slices"
	"testing"
	"time"
)

// R2: a projected minimum alternative keeps its kind when its projection cannot be selected.
func TestProjectionMinimumAlternativeKeepsKind(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	copies := Assess(graph, project, "all", nil, caretMatch)
	s, locked, gaps := explainSearch(graph, project, copies, "all", evidence, projectionPolicy())
	affected, uncertain := splitCopies(locked)
	search := coordinatedSearch{candidateSearch: s, root: s.graph.roots[0], gaps: gaps, affected: affected, uncertain: uncertain, budget: recommendationBudget}
	search.indexMembers()
	minimum := projectedResult{projectionCandidate{version: "1.1.0", distance: 0, minimum: true},
		Recommendation{Status: candidateFound, Coverage: "partial", projection: &Projection{Introduces: []Introduced{{Name: "bad", Version: "1.0.0"}}}}}
	partial := projectedResult{projectionCandidate{version: "1.0.5", distance: 0, minimum: true},
		Recommendation{Status: unknown, Coverage: unknown, projection: &Projection{Partial: true}}}
	selected := Recommendation{Actions: []RecommendationAction{{Target: "2.0.0"}}}
	for _, alt := range search.projectedAlternatives(selected, []projectedResult{minimum, partial}, nil, 1, 1) {
		if alt.Kind != "minimum" {
			t.Errorf("projected minimum %s became %q (%s)", alt.Target, alt.Kind, alt.Reason)
		}
	}
}

// R3: a fresh copy of an affected version locked elsewhere, out of the controller's scope, is
// an introduced version, and such a projection is never selected.
func TestProjectionIntroducesFreshCopyOfLockedVersion(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	graph.Nodes["node_modules/other"] = Node{Location: "node_modules/other", Name: "other", Version: "1.0.0", Public: true}
	graph.Nodes["node_modules/other/node_modules/qs"] = Node{Location: "node_modules/other/node_modules/qs", Name: "qs", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "node_modules/other", Name: "other", Range: "^1.0.0", Kind: "prod"},
		Edge{From: "node_modules/other", To: "node_modules/other/node_modules/qs", Name: "qs", Range: "^1.0.0", Kind: "prod"})
	lib := flaggedProject("qs", "1.0.0", "1.0.0")
	project.Libraries = append(project.Libraries, lib.Libraries...)
	setRelease(evidence, "other", "1.0.0", deps("qs", "^1.0.0"))
	setRelease(evidence, "qs", "1.0.0", deps())
	setRelease(evidence, "runner", "2.0.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0", "qs", "^1.0.0"))
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	if rec.Projection != nil {
		t.Fatalf("a projection that installs qs 1.0.0 afresh was selected: %+v", rec.Projection)
	}
	trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
	if !slices.ContainsFunc(trial.projection.Introduces, func(i Introduced) bool { return i.Name == "qs" && i.Version == "1.0.0" }) {
		t.Fatalf("introduces does not list the fresh qs 1.0.0: %+v", trial.projection.Introduces)
	}
}

// P2: Composer: the selector of a package the release drops no longer constrains the projection.
func TestProjectionComposerDroppedSelector(t *testing.T) {
	graph := Graph{Nodes: map[string]Node{
		"vendor/acme/runner":  {Location: "vendor/acme/runner", Name: "acme/runner", Version: "1.0.0", Public: true, Ecosystem: "php"},
		"vendor/acme/mid":     {Location: "vendor/acme/mid", Name: "acme/mid", Version: "1.0.0", Public: true, Ecosystem: "php"},
		"vendor/acme/helper":  {Location: "vendor/acme/helper", Name: "acme/helper", Version: "1.2.0", Public: true, Ecosystem: "php"},
		"vendor/acme/oldhttp": {Location: "vendor/acme/oldhttp", Name: "acme/oldhttp", Version: "1.0.0", Public: true, Ecosystem: "php"},
	}, Edges: []Edge{
		{Manifest: "composer.json", To: "vendor/acme/runner", Name: "acme/runner", Range: "^1.0", Kind: "prod"},
		{From: "vendor/acme/runner", To: "vendor/acme/mid", Name: "acme/mid", Range: "^1.0", Kind: "prod"},
		{From: "vendor/acme/runner", To: "vendor/acme/oldhttp", Name: "acme/oldhttp", Range: "^1.0", Kind: "prod"},
		{From: "vendor/acme/mid", To: "vendor/acme/helper", Name: "acme/helper", Range: "^1.0", Kind: "prod"},
	}}
	project := flaggedProject("acme/oldhttp", "1.0.0", "1.0.0")
	project.Ecosystem = "php"
	e := newProjectionEvidence(map[string]ReleaseSnapshot{})
	setRelease(e, "acme/runner", "1.0.0", deps("acme/mid", "^1.0", "acme/oldhttp", "^1.0"))
	setRelease(e, "acme/runner", "2.0.0", deps("acme/helper", "^2.0"))
	setRelease(e, "acme/mid", "1.0.0", deps("acme/helper", "^1.0"))
	setRelease(e, "acme/helper", "1.2.0", deps())
	setRelease(e, "acme/helper", "2.1.0", deps())
	setRelease(e, "acme/oldhttp", "1.0.0", deps())
	trial := projectedTrialFor(t, graph, project, e, composerPolicy(), "vendor/acme/runner", "2.0.0")
	got := trial.projection.Packages["acme/helper"]
	if trial.projection.Stop != "" || len(got) != 1 || got[0].Version != "2.1.0" {
		t.Fatalf("stop %q on %q, helper %+v", trial.projection.Stop, trial.projection.Trigger, got)
	}
}

// P3: a dependency the release bundles is vendored content and is not expanded.
func TestProjectionSkipsBundledDependencies(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	setRelease(evidence, "runner", "2.0.0", Release{Dependencies: map[string]string{"newhttp": "^1.0.0", "helper": "^1.1.0"}, Bundled: []string{"newhttp"}})
	trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
	p := trial.projection
	if p.Stop != "" || len(p.Packages["newhttp"]) != 0 || len(p.Packages["tinyutil"]) != 0 || p.Fetched != 0 || !slices.Equal(p.Vendored, []string{"newhttp"}) {
		t.Fatalf("bundled dependency was expanded: %+v", p)
	}
}

// S6: a copy the projected tree keeps only because a fresh package reuses it is judged by the
// member rule on that package's selector, so it is refreshed in range, or gets next steps.
func TestProjectionCopyKeptByFreshPackage(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	graph.Nodes["node_modules/kid"] = Node{Location: "node_modules/kid", Name: "kid", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{From: runnerLoc, To: "node_modules/kid", Name: "kid", Range: "1.0.0", Kind: "prod"})
	lib := flaggedProject("kid", "1.0.0", "1.0.0")
	project.Libraries = append(project.Libraries, lib.Libraries...)
	setRelease(evidence, "kid", "1.0.0", deps())
	setRelease(evidence, "kid", "1.1.0", deps())
	setRelease(evidence, "runner", "1.0.0", deps("oldhttp", "^1.0.0", "helper", "^1.0.0", "kid", "1.0.0"))
	setRelease(evidence, "runner", "1.1.0", deps("oldhttp", "^1.0.0", "helper", "^1.0.0", "kid", "1.0.0"))
	setRelease(evidence, "newhttp", "1.2.0", deps("tinyutil", "^2.0.0", "kid", "^1.0.0"))
	trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
	entry, ok := copyEntry(trial.Covered, "node_modules/kid")
	if !ok || entry.Target != "1.1.0" || len(entry.Selectors) != 1 || entry.Selectors[0].Range != "^1.0.0" {
		t.Fatalf("kept copy was not judged on the fresh package's selector: covered %+v remaining %+v", trial.Covered, trial.Remaining)
	}
	// Pinned by the fresh package, it stays and its steps are searched.
	setRelease(evidence, "newhttp", "1.2.0", deps("tinyutil", "^2.0.0", "kid", "1.0.0"))
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	entry, ok = copyEntry(rec.Remaining, "node_modules/kid")
	if rec.Projection == nil || !ok || len(entry.NextSteps) == 0 {
		t.Fatalf("kept copy got no next steps: %+v", rec.Remaining)
	}
}

// P1: a spent allowance reports itself without charging.
func TestProjectionAllowanceSpent(t *testing.T) {
	now := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	a := NewProjectionAllowanceOf(1, time.Minute, func() time.Time { return now })
	if a.Spent() {
		t.Fatal("a fresh allowance is spent")
	}
	if a.Take() != "" || !a.Spent() || a.Used() != 1 {
		t.Fatal("an allowance of one lookup is not spent after one")
	}
	b := NewProjectionAllowanceOf(10, time.Minute, func() time.Time { return now })
	b.Take()
	now = now.Add(2 * time.Minute)
	if !b.Spent() || b.Used() != 1 {
		t.Fatal("an allowance past its time is not spent")
	}
}

// R1: explaining a release replays the trial the evaluator recorded for it, projected or not,
// so a digest alternative's clears and leaves equal the companion's trial.
func TestExplainControllerTrialFollowsRecord(t *testing.T) {
	graph, project, evidence := selectionFixture(t, "1.0.0")
	setRelease(evidence, "runner", "1.1.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0", "lib2", "1.0.0"))
	setRelease(evidence, "runner", "2.0.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0"))
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	copies := Assess(graph, project, "all", nil, caretMatch)
	projected := 0
	for _, trial := range rec.Evaluated {
		if trial.Target == "" {
			continue
		}
		explained, ok := ExplainControllerTrial(graph, project, copies, "all", evidence, projectionPolicy(), runnerLoc, trial.Target, trial.Projected)
		if !ok || explained.Status != trial.Status || len(explained.Covered) != trial.Covered ||
			trial.Remaining != nil && len(explained.Remaining) != *trial.Remaining {
			t.Errorf("%s (projected %v): explained %s covered %d remaining %d, recorded %+v", trial.Target, trial.Projected,
				explained.Status, len(explained.Covered), len(explained.Remaining), trial)
		}
		if trial.Projected {
			projected++
		}
	}
	if projected < 2 {
		t.Fatalf("fixture projects %d releases", projected)
	}
}

// An alternative for a release whose trial is projected states the projected trial's figures.
func TestProjectionAlternativeFollowsProjectedTrial(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	copies := Assess(graph, project, "all", nil, caretMatch)
	s, locked, gaps := explainSearch(graph, project, copies, "all", evidence, projectionPolicy())
	affected, uncertain := splitCopies(locked)
	search := coordinatedSearch{candidateSearch: s, root: s.graph.roots[0], gaps: gaps, affected: affected, uncertain: uncertain, budget: recommendationBudget}
	search.indexMembers()
	item := Recommendation{Status: candidateFound, Actions: []RecommendationAction{{Target: "1.1.0"}},
		Covered:      []RecommendationCopy{{Location: "a"}, {Location: "b"}, {Location: "c"}},
		Alternatives: []RecommendationAlternative{{Kind: "minimum", Target: "1.0.5", ChangeSize: "patch", Coverage: "partial", Covered: 5, Reason: "requires_resolution"}}}
	projected := projectedResult{projectionCandidate{version: "1.0.5", distance: 0, minimum: true},
		Recommendation{Status: unknown, Coverage: unknown, Reason: projectionIncomplete, Covered: []RecommendationCopy{}, projection: &Projection{Stop: projectionIncomplete}}}
	got := search.selectProjection(item, []projectedResult{projected})
	i := slices.IndexFunc(got.Alternatives, func(a RecommendationAlternative) bool { return a.Target == "1.0.5" })
	if i < 0 || got.Alternatives[i].Kind != "minimum" || got.Alternatives[i].Covered != 0 || got.Alternatives[i].Coverage != unknown ||
		got.Alternatives[i].Reason != projectionIncomplete {
		t.Fatalf("minimum alternative does not state its projected trial: %+v", got.Alternatives)
	}
}
