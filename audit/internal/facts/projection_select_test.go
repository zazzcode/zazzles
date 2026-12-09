package facts

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// selectionFixture adds a second affected child, lib2, beneath the runner: refreshable in its
// locked range when lib2Range is ^1.0.0, pinned when it is 1.0.0.
func selectionFixture(t *testing.T, lib2Range string) (Graph, model.Project, *projectionEvidence) {
	graph, project, evidence := loadProjection(t, "drops-child")
	graph.Nodes["node_modules/lib2"] = Node{Location: "node_modules/lib2", Name: "lib2", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{From: runnerLoc, To: "node_modules/lib2", Name: "lib2", Range: lib2Range, Kind: "prod"})
	lib2 := flaggedProject("lib2", "1.0.0", "1.0.0")
	project.Libraries = append(project.Libraries, lib2.Libraries...)
	setRelease(evidence, "lib2", "1.0.0", deps())
	setRelease(evidence, "lib2", "1.0.1", deps())
	setRelease(evidence, "runner", "1.0.0", deps("oldhttp", "^1.0.0", "helper", "^1.0.0", "lib2", lib2Range))
	setRelease(evidence, "runner", "1.1.0", deps("oldhttp", "^1.0.0", "helper", "^1.0.0", "lib2", lib2Range))
	return graph, project, evidence
}

// AC7: selection between evidenced and projected targets.
func TestProjectionSelection(t *testing.T) {
	t.Run("evidenced target kept when the projection clears no more", func(t *testing.T) {
		graph, project, evidence := selectionFixture(t, "^1.0.0")
		setRelease(evidence, "runner", "2.0.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0", "lib2", "1.0.0"))
		rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
		trial, ok := trialFor(rec, "2.0.0")
		if rec.Projection != nil || rec.Status != candidateFound || len(rec.Covered) != 1 || !ok || !trial.Projected || trial.Covered != 1 {
			t.Fatalf("evidenced target was not kept: %+v", rec)
		}
		if slices.ContainsFunc(rec.Alternatives, func(a RecommendationAlternative) bool { return a.Projected && a.Kind == "full_coverage" }) {
			t.Fatalf("a projection that clears no more is not a full-coverage alternative: %+v", rec.Alternatives)
		}
	})
	t.Run("projected target on the same line replaces one that clears fewer", func(t *testing.T) {
		graph, project, evidence := selectionFixture(t, "^1.0.0")
		setRelease(evidence, "runner", "1.1.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0", "lib2", "^1.0.0"))
		rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
		if rec.Projection == nil || rec.Actions[0].Target != "1.1.0" || len(rec.Covered) != 2 || rec.MinimumKnown {
			t.Fatalf("projected target did not replace the evidenced one: %+v", rec)
		}
	})
	t.Run("evidenced compatible target kept over a breaking projection that clears more", func(t *testing.T) {
		graph, project, evidence := selectionFixture(t, "^1.0.0")
		graph.Nodes["node_modules/lib3"] = Node{Location: "node_modules/lib3", Name: "lib3", Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{From: runnerLoc, To: "node_modules/lib3", Name: "lib3", Range: "^1.0.0", Kind: "prod"})
		lib3 := flaggedProject("lib3", "1.0.0", "1.0.0")
		project.Libraries = append(project.Libraries, lib3.Libraries...)
		setRelease(evidence, "lib3", "1.0.0", deps())
		setRelease(evidence, "lib3", "1.0.1", deps())
		for _, version := range []string{"1.0.0", "1.1.0"} {
			setRelease(evidence, "runner", version, deps("oldhttp", "^1.0.0", "helper", "^1.0.0", "lib2", "^1.0.0", "lib3", "^1.0.0"))
		}
		setRelease(evidence, "runner", "2.0.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0", "lib2", "^1.0.0", "lib3", "^1.0.0"))
		rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
		trial, _ := trialFor(rec, "2.0.0")
		if rec.Projection != nil || len(rec.Covered) != 2 || !trial.Projected || trial.Covered != 3 {
			t.Fatalf("breaking projection replaced the evidenced compatible target: %+v", rec)
		}
		i := slices.IndexFunc(rec.Alternatives, func(a RecommendationAlternative) bool { return a.Target == "2.0.0" })
		if i < 0 || rec.Alternatives[i].Kind != "full_coverage" || !rec.Alternatives[i].Projected || rec.Alternatives[i].Covered != 3 {
			t.Fatalf("full-coverage alternative: %+v", rec.Alternatives)
		}
	})
	t.Run("nearest later line selected over the newest of five", func(t *testing.T) {
		graph, project, evidence := selectionFixture(t, "1.0.0")
		for _, version := range []string{"2.0.0", "3.0.0", "4.0.0", "5.0.0"} {
			setRelease(evidence, "runner", version, deps("newhttp", "^1.0.0", "helper", "^1.1.0", "lib2", "1.0.0"))
		}
		setRelease(evidence, "runner", "6.0.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0"))
		rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
		if rec.Projection == nil || rec.Actions[0].Target != "2.0.0" || len(rec.Covered) != 1 {
			t.Fatalf("the nearest later line was not selected: %+v", rec.Actions)
		}
		i := slices.IndexFunc(rec.Alternatives, func(a RecommendationAlternative) bool { return a.Target == "6.0.0" })
		if i < 0 || rec.Alternatives[i].Kind != "full_coverage" || !rec.Alternatives[i].Projected || rec.Alternatives[i].Covered != 2 {
			t.Fatalf("newest line is not the full-coverage alternative: %+v", rec.Alternatives)
		}
	})
	t.Run("breaking projection that clears more is the full-coverage alternative", func(t *testing.T) {
		graph, project, evidence := selectionFixture(t, "1.0.0")
		setRelease(evidence, "runner", "1.1.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0", "lib2", "1.0.0"))
		setRelease(evidence, "runner", "2.0.0", deps("newhttp", "^1.0.0", "helper", "^1.1.0"))
		rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
		if rec.Projection == nil || rec.Actions[0].Target != "1.1.0" || len(rec.Covered) != 1 {
			t.Fatalf("the compatible projection was not selected: %+v", rec)
		}
		i := slices.IndexFunc(rec.Alternatives, func(a RecommendationAlternative) bool { return a.Target == "2.0.0" })
		if i < 0 || rec.Alternatives[i].Kind != "full_coverage" || !rec.Alternatives[i].Projected || rec.Alternatives[i].Covered != 2 {
			t.Fatalf("full-coverage alternative: %+v", rec.Alternatives)
		}
	})
}

// AC8: unmet peers are listed and do not hold; a peer whose provider is changed holds.
func TestProjectionPeers(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	graph.Nodes["node_modules/framework"] = Node{Location: "node_modules/framework", Name: "framework", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "node_modules/framework", Name: "framework", Range: "1.0.0", Kind: "prod"})
	rel := deps("tinyutil", "^2.0.0")
	rel.PeerDependencies = map[string]string{"framework": "^2.0.0", "absent": "^1.0.0", "optional": "^1.0.0"}
	rel.OptionalPeers = []string{"optional"}
	setRelease(evidence, "newhttp", "1.2.0", rel)
	trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
	want := []string{"newhttp 1.2.0 → absent ^1.0.0 (not installed)", "newhttp 1.2.0 → framework ^2.0.0 (installed 1.0.0)"}
	if trial.Status != candidateFound || !slices.Equal(trial.projection.UnmetPeers, want) || !slices.Equal(trial.Actions[0].UnmetPeers, want) {
		t.Fatalf("unmet peers: %+v", trial)
	}
	rec := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), runnerLoc)
	if rec.Projection == nil || !slices.Equal(rec.Projection.UnmetPeers, want) {
		t.Fatalf("selected projection lost its unmet peers: %+v", rec.Projection)
	}
	rel.PeerDependencies = map[string]string{"tinyutil": "^1.0.0"}
	setRelease(evidence, "newhttp", "1.2.0", rel)
	assertStopped(t, projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0"), projectionPeerHold)
}

// AC10: the bounds of projection.
func TestProjectionBounds(t *testing.T) {
	t.Run("expanded versions", func(t *testing.T) {
		graph, project, evidence := loadProjection(t, "drops-child")
		chain(evidence, "newhttp", 3000)
		start := time.Now()
		trial := projectedTrialFor(t, graph, project, evidence, projectionPolicy(), runnerLoc, "2.0.0")
		t.Logf("3,000-version chain projected in %v", time.Since(start))
		if trial.projection.Stop != projectionLimit || trial.projection.Expanded != projectionVersions+1 {
			t.Fatalf("3,000-version tree: %+v", trial.projection)
		}
	})
	t.Run("lookup allowance", func(t *testing.T) {
		graph, project, evidence := loadProjection(t, "drops-child")
		evidence.allowance = NewProjectionAllowanceOf(0, ProjectionTimeAllowance, time.Now)
		result := evaluateProjection(graph, project, evidence, projectionPolicy())
		rec := recommendationFor(t, result, runnerLoc)
		trial, _ := trialFor(rec, "2.0.0")
		if !slices.Contains(trial.Held, projectionIncomplete) || !slices.Equal(result.Limits, []string{ProjectionLookups}) ||
			evidence.allowance.Used() != 0 || result.ProjectionLookups != 1 || evidence.stops["tinyutil"] != ProjectionLookups {
			t.Fatalf("lookup allowance: %+v limits %v lookups %d", trial, result.Limits, result.ProjectionLookups)
		}
		// The capture keeps its own lookups: the one-level resolution search still read newhttp
		// through Releases, and the projection read tinyutil only through its own allowance.
		if !slices.Contains(evidence.requests, "newhttp") || slices.Contains(evidence.requests, "tinyutil") {
			t.Fatalf("capture and projection lookups were not kept apart: %v", evidence.requests)
		}
	})
	t.Run("wall time", func(t *testing.T) {
		graph, project, evidence := loadProjection(t, "drops-child")
		now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
		setRelease(evidence, "tinyutil", "2.1.0", deps("zlast", "^1.0.0"))
		setRelease(evidence, "zlast", "1.0.0", deps())
		evidence.allowance = NewProjectionAllowance(func() time.Time { return now })
		evidence.advance = func() { now = now.Add(ProjectionTimeAllowance + time.Second) }
		result := evaluateProjection(graph, project, evidence, projectionPolicy())
		trial, _ := trialFor(recommendationFor(t, result, runnerLoc), "2.0.0")
		if !slices.Contains(trial.Held, projectionLimit) || !slices.Equal(result.Limits, []string{ProjectionTime}) {
			t.Fatalf("wall time: %+v limits %v", trial, result.Limits)
		}
	})
	t.Run("prefetch concurrency and determinism", func(t *testing.T) {
		run := func(workers int) ([]byte, *projectionEvidence) {
			saved := projectionWorkers
			projectionWorkers = workers
			defer func() { projectionWorkers = saved }()
			graph, project, evidence := loadProjection(t, "drops-child")
			wide := map[string]string{"helper": "^1.1.0", "newhttp": "^1.0.0"}
			for i := 0; i < 24; i++ {
				name := "wide-" + itoa(i)
				wide[name] = "^1.0.0"
				setRelease(evidence, name, "1.0.0", deps())
			}
			setRelease(evidence, "runner", "2.0.0", Release{Dependencies: wide})
			data, err := json.Marshal(evaluateProjection(graph, project, evidence, projectionPolicy()))
			if err != nil {
				t.Fatal(err)
			}
			return data, evidence
		}
		one, _ := run(1)
		four, evidence := run(4)
		if string(one) != string(four) {
			t.Fatal("projection with four workers differs from projection with one")
		}
		if evidence.maxFlight.Load() > 4 || evidence.prefetched.Load() == 0 {
			t.Fatalf("prefetches in flight: max %d, total %d", evidence.maxFlight.Load(), evidence.prefetched.Load())
		}
	})
	t.Run("memoized projection fetches nothing", func(t *testing.T) {
		graph, project, evidence := loadProjection(t, "drops-child")
		copies := Assess(graph, project, "all", nil, caretMatch)
		s, locked, gaps := explainSearch(graph, project, copies, "all", evidence, projectionPolicy())
		affected, uncertain := splitCopies(locked)
		search := coordinatedSearch{candidateSearch: s, root: s.graph.roots[0], gaps: gaps, affected: affected, uncertain: uncertain, budget: recommendationBudget}
		search.indexMembers()
		release := s.snapshot(s.graph.nodes[runnerLoc]).Releases["2.0.0"]
		first := search.project("2.0.0", release)
		lookups := len(evidence.lookups)
		if second := search.project("2.0.0", release); second != first || len(evidence.lookups) != lookups || lookups != 2 {
			t.Fatalf("repeated projection fetched again: %d then %d", lookups, len(evidence.lookups))
		}
		// The whole evaluation looks each projected package up once; newhttp was already read by
		// the one-level resolution search, so the projection reads it from the search's cache.
		evidence.lookups = nil
		evaluateProjection(graph, project, evidence, projectionPolicy())
		if !slices.Equal(evidence.lookups, []string{"tinyutil"}) {
			t.Fatalf("evaluation lookups: %v", evidence.lookups)
		}
	})
}

// AC13: a residual beneath a selected projected controller gets steps judged on the projected
// tree, with no consolidated_graph_unknown hold.
func TestProjectionConsolidatedResidual(t *testing.T) {
	graph, project, evidence := loadProjection(t, "drops-child")
	graph.Nodes["node_modules/deep"] = Node{Location: "node_modules/deep", Name: "deep", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{From: "node_modules/helper", To: "node_modules/deep", Name: "deep", Range: "1.0.0", Kind: "prod"})
	deep := flaggedProject("deep", "1.0.0", "1.0.0")
	project.Libraries = append(project.Libraries, deep.Libraries...)
	setRelease(evidence, "deep", "1.0.0", deps())
	setRelease(evidence, "deep", "1.1.0", deps())
	result := evaluateProjection(graph, project, evidence, projectionPolicy())
	rec := recommendationFor(t, result, runnerLoc)
	if rec.Projection == nil || !slices.Contains(result.Plan.Recommendations, rec.ID) {
		t.Fatalf("projected recommendation was not picked: %+v", rec)
	}
	entry, ok := copyEntry(result.Plan.Remaining, "node_modules/deep")
	if !ok || entry.Hold != "" || len(entry.NextSteps) == 0 {
		t.Fatalf("residual beneath the projected controller: %+v", result.Plan.Remaining)
	}
	if !slices.Contains(result.Plan.Covered, "node_modules/oldhttp") {
		t.Fatalf("projected removal is not covered by the plan: %+v", result.Plan)
	}

	// A shared copy the runner pins, which the projection drops from the runner's tree while
	// another declared dependency still selects it in range, gets the refresh the consolidated
	// graph gives it through that selector.
	graph, project, evidence = loadProjection(t, "drops-child")
	graph.Nodes["node_modules/shared"] = Node{Location: "node_modules/shared", Name: "shared", Version: "1.0.0", Public: true}
	graph.Nodes["node_modules/other"] = Node{Location: "node_modules/other", Name: "other", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges,
		Edge{From: runnerLoc, To: "node_modules/shared", Name: "shared", Range: "1.0.0", Kind: "prod"},
		Edge{Manifest: "package.json", To: "node_modules/other", Name: "other", Range: "1.0.0", Kind: "prod"},
		Edge{From: "node_modules/other", To: "node_modules/shared", Name: "shared", Range: "^1.0.0", Kind: "prod"})
	graph.Nodes["node_modules/old2"] = Node{Location: "node_modules/old2", Name: "old2", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{From: runnerLoc, To: "node_modules/old2", Name: "old2", Range: "^1.0.0", Kind: "prod"})
	for _, name := range []string{"shared", "old2"} {
		lib := flaggedProject(name, "1.0.0", "1.0.0")
		project.Libraries = append(project.Libraries, lib.Libraries...)
	}
	setRelease(evidence, "old2", "1.0.0", deps())
	setRelease(evidence, "shared", "1.0.0", deps())
	setRelease(evidence, "shared", "1.0.1", deps())
	setRelease(evidence, "other", "1.0.0", deps("shared", "^1.0.0"))
	setRelease(evidence, "runner", "1.0.0", deps("oldhttp", "^1.0.0", "old2", "^1.0.0", "helper", "^1.0.0", "shared", "1.0.0"))
	setRelease(evidence, "runner", "1.1.0", deps("oldhttp", "^1.0.0", "old2", "^1.0.0", "helper", "^1.0.0", "shared", "1.0.0"))
	result = evaluateProjection(graph, project, evidence, projectionPolicy())
	if rec := recommendationFor(t, result, runnerLoc); rec.Projection == nil {
		t.Fatalf("runner is not projected: %+v", rec)
	}
	if !slices.Contains(result.Plan.Covered, "node_modules/shared") || !slices.Contains(result.Plan.Covered, "node_modules/oldhttp") {
		t.Fatalf("shared copy lost its refresh on the consolidated graph: covered %v remaining %+v", result.Plan.Covered, result.Plan.Remaining)
	}
}

// A controller for which nothing is projected produces the same recommendation as without
// projection.
func TestProjectionUnprojectedControllerUnchanged(t *testing.T) {
	build := func() (Graph, model.Project, *projectionEvidence) {
		graph, project, evidence := loadProjection(t, "drops-child")
		graph.Nodes["node_modules/plain"] = Node{Location: "node_modules/plain", Name: "plain", Version: "1.0.0", Public: true}
		graph.Nodes["node_modules/leaf"] = Node{Location: "node_modules/leaf", Name: "leaf", Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "node_modules/plain", Name: "plain", Range: "^1.0.0", Kind: "prod"},
			Edge{From: "node_modules/plain", To: "node_modules/leaf", Name: "leaf", Range: "1.0.0", Kind: "prod"})
		leaf := flaggedProject("leaf", "1.0.0", "1.0.0")
		project.Libraries = append(project.Libraries, leaf.Libraries...)
		setRelease(evidence, "plain", "1.0.0", deps("leaf", "1.0.0"))
		setRelease(evidence, "plain", "1.1.0", deps("leaf", "1.0.1"))
		setRelease(evidence, "leaf", "1.0.0", deps())
		setRelease(evidence, "leaf", "1.0.1", deps())
		return graph, project, evidence
	}
	graph, project, evidence := build()
	with := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), "node_modules/plain")
	projectionEnabled = false
	defer func() { projectionEnabled = true }()
	graph, project, evidence = build()
	without := recommendationFor(t, evaluateProjection(graph, project, evidence, projectionPolicy()), "node_modules/plain")
	a, _ := json.Marshal(with)
	b, _ := json.Marshal(without)
	if string(a) != string(b) || slices.ContainsFunc(with.Evaluated, func(t RecommendationTrial) bool { return t.Projected }) {
		t.Fatalf("unprojected controller changed:\n%s\n%s", a, b)
	}
}
