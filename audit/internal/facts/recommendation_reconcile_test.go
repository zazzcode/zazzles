package facts

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// residualFixture is a synthetic project with two controllers, alpha and beta, that both pin a
// shared child, chip. Beta also pins its own affected child, dent. Kilo, when present, pins chip
// as well; echo, when present, is a second shared child that alpha and beta both declare.
type residualFixture struct {
	alpha map[string]string            // dependencies of alpha 1.1.0, the only alpha release
	beta  map[string]map[string]string // beta releases
	kilo  bool                         // kilo pins chip at 1.0.0
	kiloR map[string]string            // dependencies of kilo 1.1.0, nil for no newer release
	echo  string                       // the locked alpha selector of echo; "" for no echo
	pin   bool                         // the manifest pins alpha, so its upgrade is a selected change
	lone  bool                         // lima pins its own affected child, lone, out of every change's reach
	twin  bool                         // kilo also declares chip a second time, locked at kilo/chip 0.9.0
	fox   bool                         // echo pins its own affected child, fox, at 1.0.0
	echoR map[string]map[string]string // echo releases, by version, when they are not all terminal
}

func (f residualFixture) build() (Graph, model.Project, *candidateEvidence) {
	node := func(name string) Node { return Node{Location: name, Name: name, Version: "1.0.0", Public: true} }
	root := func(name string) Edge {
		return Edge{Manifest: "package.json", To: name, Name: name, Range: "^1.0.0", Kind: "prod"}
	}
	dep := func(from, to, selector string) Edge {
		return Edge{From: from, To: to, Name: to, Range: selector, Kind: "prod"}
	}
	graph := Graph{Nodes: map[string]Node{"alpha": node("alpha"), "beta": node("beta"), "chip": node("chip"), "dent": node("dent")},
		Edges: []Edge{root("alpha"), root("beta"), dep("alpha", "chip", "1.0.0"), dep("beta", "chip", "1.0.0"), dep("beta", "dent", "1.0.0")}}
	if f.pin {
		graph.Edges[0].Range = "1.0.0"
	}
	project := round3Project(flaggedProject("alpha", "1.0.0", "<=1.0.0"), flaggedProject("chip", "1.0.0", "<=1.0.0"),
		flaggedProject("dent", "1.0.0", "<=1.0.0"))
	betaReleases := map[string]Release{}
	for version, deps := range f.beta {
		betaReleases[version] = release(deps)
	}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"alpha": available(map[string]Release{"1.1.0": release(f.alpha)}),
		"beta":  available(betaReleases),
		"chip":  available(map[string]Release{"1.1.0": release(nil), "1.2.0": release(nil)}),
		"dent":  available(map[string]Release{"1.1.0": release(nil)}),
	}}
	if f.kilo {
		graph.Nodes["kilo"] = node("kilo")
		graph.Edges = append(graph.Edges, root("kilo"), dep("kilo", "chip", "1.0.0"))
		releases := map[string]Release{}
		if f.kiloR != nil {
			releases["1.1.0"] = release(f.kiloR)
		}
		evidence.packages["kilo"] = available(releases)
	}
	if f.echo != "" {
		graph.Nodes["echo"] = node("echo")
		graph.Edges = append(graph.Edges, dep("alpha", "echo", f.echo), dep("beta", "echo", "^1.0.0"))
		project = round3Project(project, flaggedProject("echo", "1.0.0", "<=1.0.0"))
		evidence.packages["echo"] = available(map[string]Release{"1.1.0": release(nil), "1.2.0": release(nil),
			"1.3.0": release(nil), "2.0.0": release(nil)})
		if f.echoR != nil {
			releases := map[string]Release{}
			for version, deps := range f.echoR {
				releases[version] = release(deps)
			}
			evidence.packages["echo"] = available(releases)
		}
		if f.fox {
			graph.Nodes["fox"] = node("fox")
			graph.Edges = append(graph.Edges, dep("echo", "fox", "1.0.0"))
			project = round3Project(project, flaggedProject("fox", "1.0.0", "<=1.0.0"))
			evidence.packages["fox"] = available(map[string]Release{"1.1.0": release(nil)})
		}
	}
	if f.lone {
		graph.Nodes["lima"], graph.Nodes["lone"] = node("lima"), node("lone")
		graph.Edges = append(graph.Edges, root("lima"), dep("lima", "lone", "1.0.0"))
		project = round3Project(project, flaggedProject("lone", "1.0.0", "<=1.0.0"))
		evidence.packages["lima"] = available(map[string]Release{})
		evidence.packages["lone"] = available(map[string]Release{"1.1.0": release(nil)})
	}
	if f.twin {
		twin := node("chip")
		twin.Location, twin.Version = "kilo/chip", "0.9.0"
		graph.Nodes["kilo/chip"] = twin
		edge := dep("kilo", "kilo/chip", "0.9.0")
		edge.Name = "chip"
		graph.Edges = append(graph.Edges, edge)
		project = round3Project(project, flaggedProject("chip", "0.9.0", "<=1.0.0"))
	}
	return graph, project, evidence
}

// reconcileRun evaluates a fixture the way evaluateCandidates does and keeps the recommendations
// as they were before the plan was consolidated.
type reconcileRun struct {
	recs   []Recommendation
	before []byte
	plan   *ConsolidatedPlan
	pure   *ConsolidatedPlan
	result ProjectCandidates
	search *planSearch
}

func runReconcile(t *testing.T, graph Graph, project model.Project, evidence *candidateEvidence, policy VersionPolicy) reconcileRun {
	t.Helper()
	copies := Assess(graph, project, "all", nil, policy.Match)
	index := indexGraph(graph)
	packages, _ := indexFindings(graph, project.Libraries)
	search := &candidateSearch{graph: index, reach: index.reachability(), scope: candidateScope("all"), source: evidence,
		match: policy.Match, packages: packages, policy: &policy, snapshots: map[string]ReleaseSnapshot{},
		archives: map[archiveKey]ArchiveSnapshot{}, osv: candidateOSV(project), exactFixes: candidateExactFixes(project)}
	gaps := search.edgeGaps(project)
	locked := slices.Clone(copies.Copies)
	slices.SortFunc(locked, func(a, b Copy) int { return compareStrings(a.Location, b.Location) })
	run := reconcileRun{recs: search.recommendations(project, locked, gaps)}
	run.before = mustJSON(t, run.recs)
	run.pure = consolidatePlan(cloneRecs(t, run.recs), nil)
	affected, uncertain := splitCopies(locked)
	run.search = &planSearch{search: search, affected: affected, uncertain: uncertain, gaps: gaps}
	run.plan = consolidatePlan(run.recs, run.search)
	run.result = EvaluateRecommendations(graph, project, copies, "all", evidence, policy)
	return run
}

func compareStrings(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func cloneRecs(t *testing.T, recs []Recommendation) []Recommendation {
	t.Helper()
	out := make([]Recommendation, len(recs))
	for i, r := range recs {
		var c Recommendation
		if err := json.Unmarshal(mustJSON(t, r), &c); err != nil {
			t.Fatal(err)
		}
		c.changed, c.resolved = r.changed, r.resolved
		out[i] = c
	}
	return out
}

func remainingAt(plan *ConsolidatedPlan, location string) (RecommendationCopy, bool) {
	i := slices.IndexFunc(plan.Remaining, func(c RecommendationCopy) bool { return c.Location == location })
	if i < 0 {
		return RecommendationCopy{}, false
	}
	return plan.Remaining[i], true
}

// checkNoStaleSteps asserts the plan invariant: a remaining step for a package and location a
// plan action moves names a higher target and starts from the plan's target.
func checkNoStaleSteps(t *testing.T, plan *ConsolidatedPlan) {
	t.Helper()
	moved := map[pkgLocation]string{}
	for _, a := range plan.Actions {
		if a.Target != "" {
			moved[pkgLocation{a.Package, a.Location}] = a.Target
		}
	}
	for _, entry := range plan.Remaining {
		for _, step := range entry.NextSteps {
			target, ok := moved[pkgLocation{step.Package, step.Location}]
			if !ok || step.Target == "" {
				continue
			}
			if model.CompareVersions(step.Target, target) <= 0 || step.Current != target {
				t.Errorf("%s: step %s %s %s→%s against plan target %s", entry.Location, step.Action, step.Package, step.Current, step.Target, target)
			}
		}
	}
}

func chipEdge(from string) Edge {
	return Edge{From: from, To: "chip", Name: "chip", Range: "1.0.0", Kind: "prod"}
}

// AC1: a remaining copy behind two changed controllers is given steps on the graph both
// controllers' selected releases produce.
func TestConsolidatedResidualUsesSelectedGraph(t *testing.T) {
	// The reconciliation alone: with the joint pass, the higher case's alpha and beta 1.1.0
	// clear chip together (TestJointConsolidation).
	jointEnabled = false
	t.Cleanup(func() { jointEnabled = true })
	chipFix := map[string]string{"chip": ">=1.1.0"}
	for _, tc := range []struct {
		name  string
		f     residualFixture
		beta  string // the expected beta step target, "" for none
		from  string // its expected current release
		after []Edge // its expected remaining selectors
	}{
		{name: "below", f: residualFixture{alpha: chipFix, kilo: true, beta: map[string]map[string]string{
			"1.1.0": {"chip": ">=1.1.0", "dent": "1.0.0"}, "1.2.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}}},
		{name: "equal", f: residualFixture{alpha: chipFix, kilo: true, beta: map[string]map[string]string{
			"1.1.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}}},
		{name: "higher", f: residualFixture{alpha: chipFix, beta: map[string]map[string]string{
			"1.0.5": {"chip": "1.0.0", "dent": ">=1.1.0"}, "1.1.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}},
			beta: "1.1.0", from: "1.0.5"},
		{name: "two parents with one movable", f: residualFixture{alpha: chipFix, kilo: true, beta: map[string]map[string]string{
			"1.0.5": {"chip": "1.0.0", "dent": ">=1.1.0"}, "1.1.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}},
			beta: "1.1.0", from: "1.0.5", after: []Edge{chipEdge("kilo")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph, project, evidence := tc.f.build()
			run := runReconcile(t, graph, project, evidence, round3Policy())
			plan := run.plan
			if len(plan.Recommendations) != 2 {
				t.Fatalf("picked = %v", plan.Recommendations)
			}
			chip, ok := remainingAt(plan, "chip")
			if !ok || chip.Hold != "" {
				t.Fatalf("chip not remaining: %+v", plan.Remaining)
			}
			checkNoStaleSteps(t, plan)
			var beta *RecommendationStep
			for i, step := range chip.NextSteps {
				if step.Package == "alpha" {
					t.Errorf("step names alpha, which the plan already moves: %+v", step)
				}
				if step.Package == "beta" {
					beta = &chip.NextSteps[i]
				}
			}
			switch {
			case tc.beta == "" && beta != nil:
				t.Fatalf("stale beta step written: %+v", *beta)
			case tc.beta != "" && beta == nil:
				t.Fatalf("higher beta step missing: %+v", chip.NextSteps)
			case beta != nil && (beta.Target != tc.beta || beta.Current != tc.from || !reflect.DeepEqual(beta.RemainingSelectors, tc.after)):
				t.Fatalf("beta step = %+v", *beta)
			}
			// The individual recommendations keep their own steps, judged on their own graphs.
			alpha := round3For(t, run.recs, "alpha")
			i := slices.IndexFunc(alpha.Remaining, func(c RecommendationCopy) bool { return c.Location == "chip" })
			if i < 0 || !slices.ContainsFunc(alpha.Remaining[i].NextSteps, func(s RecommendationStep) bool { return s.Package == "beta" && s.Current == "1.0.0" }) {
				t.Fatalf("alpha's own chip steps changed: %+v", alpha.Remaining)
			}
			if !reflect.DeepEqual(run.result.Plan, plan) {
				t.Fatalf("evaluateCandidates plan differs from the fixture run:\n%+v\n%+v", run.result.Plan, plan)
			}
		})
	}
}

// checkCoverage asserts that every affected location is in exactly one of covered and remaining.
func checkCoverage(t *testing.T, plan *ConsolidatedPlan, locations ...string) {
	t.Helper()
	if !slices.IsSorted(plan.Covered) {
		t.Errorf("covered not sorted: %v", plan.Covered)
	}
	for _, location := range locations {
		_, remaining := remainingAt(plan, location)
		if covered := slices.Contains(plan.Covered, location); covered == remaining {
			t.Errorf("%s: covered=%v remaining=%v", location, covered, remaining)
		}
	}
}

// AC2: the six rows of the member rule on the consolidated graph.
func TestConsolidatedResidualPreservesCoverage(t *testing.T) {
	chipFix := map[string]string{"chip": ">=1.1.0"}
	below := residualFixture{alpha: chipFix, kilo: true, beta: map[string]map[string]string{
		"1.1.0": {"chip": ">=1.1.0", "dent": "1.0.0"}, "1.2.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}}
	echoBeta := func(selector string) map[string]map[string]string {
		return map[string]map[string]string{"1.2.0": {"chip": ">=1.1.0", "dent": ">=1.1.0", "echo": selector}}
	}
	echoAlpha := map[string]string{"chip": ">=1.1.0", "echo": "^1.0.0"}
	type want struct {
		location string
		covered  bool
		change   string // the plan.reconciled change, "" for none
		reason   string
		target   string // the plan action's target at the location, "" for none
		movedBy  bool   // every selector is a changed release, so moved_by names the first ID
	}
	// resolvedAlpha makes alpha's recommendation one chosen with resolution: its selected release
	// declares zulu, which no locked route admits and no evidence describes.
	resolvedAlpha := func(recs []Recommendation) {
		for i := range recs {
			if recs[i].Controller.To == "alpha" {
				recs[i].resolved = true
				recs[i].changed = maps.Clone(recs[i].changed)
				choice := recs[i].changed["alpha"]
				choice.release = release(map[string]string{"chip": ">=1.1.0", "zulu": "^1.0.0"})
				recs[i].changed["alpha"] = choice
			}
		}
	}
	for _, tc := range []struct {
		name   string
		f      residualFixture
		want   []want
		tweak  func([]Recommendation)
		routes map[string]string // the release the consolidated graph routes each location through
	}{
		{name: "covered stays", f: below, want: []want{{location: "dent", covered: true, target: "1.1.0"}}},
		// alpha excludes echo 1.0.0 too: a range that admits it would keep it (selected_again).
		{name: "covered retargeted", f: residualFixture{alpha: map[string]string{"chip": ">=1.1.0", "echo": "^1.1.0"}, kilo: true, echo: "1.0.0", beta: echoBeta(">=1.2.0")},
			want:   []want{{location: "echo", covered: true, change: "retargeted", reason: "requires_child_resolution", target: "1.3.0"}},
			routes: map[string]string{"echo": "1.3.0"}},
		{name: "covered by removal beside a resolved pick", f: residualFixture{alpha: chipFix, pin: true, beta: map[string]map[string]string{
			"1.1.0": {"chip": ">=1.1.0"}}}, tweak: resolvedAlpha,
			want: []want{{location: "dent", covered: true}}},
		{name: "covered uncovered", f: residualFixture{alpha: echoAlpha, kilo: true, echo: "1.0.0", beta: echoBeta("^2.0.0")},
			want: []want{{location: "echo", change: "uncovered", reason: "range_excludes"}}},
		// The refresh installs resolves_to 1.3.0, which pins fox; its target 1.1.0 declares nothing.
		{name: "refresh routed through resolves_to", f: residualFixture{alpha: echoAlpha, kilo: true, echo: "1.0.0", fox: true,
			beta: echoBeta("^1.0.0"), echoR: map[string]map[string]string{"1.1.0": {}, "1.2.0": {}, "1.3.0": {"fox": "1.0.0"}}},
			want: []want{{location: "echo", covered: true, target: "1.1.0"}, {location: "fox"}}},
		// The uncovered refresh is no longer installed, so echo 1.0.0 still pins fox.
		{name: "uncovered refresh no longer routed", f: residualFixture{alpha: echoAlpha, kilo: true, echo: "1.0.0", fox: true,
			beta: echoBeta("^2.0.0")},
			want: []want{{location: "echo", change: "uncovered", reason: "range_excludes"}, {location: "fox"}}},
		{name: "remaining covered by removal", f: residualFixture{alpha: map[string]string{}, pin: true, beta: map[string]map[string]string{
			"1.1.0": {"dent": ">=1.1.0"}}},
			want: []want{{location: "chip", covered: true, change: "covered", reason: "route_removed"}}},
		{name: "remaining covered with a child refresh", f: residualFixture{alpha: chipFix, beta: map[string]map[string]string{
			"1.1.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}},
			want: []want{{location: "chip", covered: true, change: "covered", reason: "requires_child_resolution", target: "1.1.0", movedBy: true}}},
		{name: "remaining stays through another parent", f: below, want: []want{{location: "chip"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph, project, evidence := tc.f.build()
			run := runReconcile(t, graph, project, evidence, round3Policy())
			plan := run.plan
			if tc.tweak != nil {
				recs := cloneRecs(t, run.recs)
				tc.tweak(recs)
				run.pure = consolidatePlan(cloneRecs(t, recs), nil)
				if !slices.Contains(run.pure.Covered, "dent") {
					t.Fatalf("fixture: beta does not cover dent by removal: %+v", run.pure)
				}
				plan = consolidatePlan(recs, run.search)
			}
			for location, version := range tc.routes {
				recs := cloneRecs(t, run.recs)
				picked, _, _ := pickCoverage(recs)
				r := run.search.reconcile(consolidatePlan(cloneRecs(t, recs), nil), recs, picked)
				if got := r.routed[location].version; got != version {
					t.Fatalf("%s is routed through %q, want %q", location, got, version)
				}
			}
			ids := []string{round3For(t, run.recs, "alpha").ID, round3For(t, run.recs, "beta").ID}
			slices.Sort(ids)
			locations := []string{"alpha", "chip", "dent"}
			if tc.f.echo != "" {
				locations = append(locations, "echo")
			}
			if tc.f.fox {
				locations = append(locations, "fox")
			}
			checkCoverage(t, plan, locations...)
			if plan.CoveredCopies != nil {
				t.Errorf("covered_copies is written by the companion, not the evaluator: %v", plan.CoveredCopies)
			}
			for _, w := range tc.want {
				if got := slices.Contains(plan.Covered, w.location); got != w.covered {
					t.Fatalf("%s covered = %v, want %v; plan = %+v", w.location, got, w.covered, plan)
				}
				i := slices.IndexFunc(plan.Reconciled, func(r PlanReconciliation) bool { return r.Location == w.location })
				switch {
				case w.change == "" && i >= 0:
					t.Fatalf("%s reconciled unexpectedly: %+v", w.location, plan.Reconciled[i])
				case w.change != "" && i < 0:
					t.Fatalf("%s not reconciled: %+v", w.location, plan.Reconciled)
				case i >= 0:
					got := plan.Reconciled[i]
					movedBy := ""
					if w.movedBy {
						movedBy = ids[0]
					}
					if got.Change != w.change || got.Reason != w.reason || !reflect.DeepEqual(got.Recommendations, ids) || got.Name != w.location ||
						got.MovedBy != movedBy {
						t.Fatalf("%s reconciled = %+v, want %s %s %v", w.location, got, w.change, w.reason, ids)
					}
				}
				j := slices.IndexFunc(plan.Actions, func(a PlanAction) bool { return a.Location == w.location && a.Target != "" })
				switch {
				case w.target == "" && j >= 0:
					t.Fatalf("%s keeps a plan action: %+v", w.location, plan.Actions[j])
				case w.target != "" && (j < 0 || plan.Actions[j].Target != w.target):
					t.Fatalf("%s plan action target, want %s: %+v", w.location, w.target, plan.Actions)
				case w.change != "" && j >= 0 && !reflect.DeepEqual(plan.Actions[j].Recommendations, ids):
					t.Fatalf("%s action recommendations = %v", w.location, plan.Actions[j].Recommendations)
				}
				if w.change == "covered" && j >= 0 && j != len(plan.Actions)-1 {
					t.Fatalf("appended child-refresh is not after the existing actions: %+v", plan.Actions)
				}
			}
			// The plan actions that existed keep their order.
			var kept []string
			for _, a := range plan.Actions {
				if slices.ContainsFunc(run.pure.Actions, func(p PlanAction) bool { return p.Location == a.Location && p.Action == a.Action }) {
					kept = append(kept, a.Location)
				}
			}
			var pure []string
			for _, a := range run.pure.Actions {
				if slices.Contains(kept, a.Location) {
					pure = append(pure, a.Location)
				}
			}
			if !reflect.DeepEqual(kept, pure) || !reflect.DeepEqual(plan.Recommendations, run.pure.Recommendations) {
				t.Fatalf("picked or action order changed: %v vs %v", kept, pure)
			}
		})
	}
}

// AC3: each hold is produced by its cause and leaves the copy with its individual reason, no
// step and no new coverage, while a copy no selected change reaches keeps its own steps.
func TestConsolidatedResidualHolds(t *testing.T) {
	below := residualFixture{alpha: map[string]string{"chip": ">=1.1.0"}, kilo: true, lone: true, beta: map[string]map[string]string{
		"1.1.0": {"chip": ">=1.1.0", "dent": "1.0.0"}, "1.2.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}}
	twin := below
	twin.twin = true
	betaChange := func(recs []Recommendation, location string, choice releaseChoice) {
		for i := range recs {
			if recs[i].Controller.To == "beta" {
				recs[i].changed = maps.Clone(recs[i].changed)
				recs[i].changed[location] = choice
			}
		}
	}
	for _, tc := range []struct {
		name   string
		f      residualFixture
		cause  func(t *testing.T, recs []Recommendation)
		held   map[string]string
		limit  bool // the step allowance is spent at once, so the project reasons name the hold
		exact  bool // the step allowance is exactly what chip's search uses: no hold
		budget int  // the visit allowance of the consolidated graph, 0 to keep it
	}{
		{name: "graph unknown", f: below, held: map[string]string{"chip": holdGraphUnknown},
			cause: func(t *testing.T, recs []Recommendation) {
				// Beta's selected release no longer has dependency evidence once combined.
				unknownDeps := release(nil)
				unknownDeps.DependencyReason = "release_dependencies_unknown"
				betaChange(recs, "beta", releaseChoice{"1.2.0", unknownDeps})
			}},
		{name: "conflict", f: below, held: map[string]string{"chip": holdConflict},
			cause: func(t *testing.T, recs []Recommendation) {
				betaChange(recs, "alpha", releaseChoice{"1.0.9", release(map[string]string{"chip": ">=1.1.0"})})
			}},
		{name: "visit limit", f: below, held: map[string]string{"chip": holdLimit}, budget: 3},
		{name: "step limit", f: below, held: map[string]string{"chip": holdLimit}, limit: true},
		{name: "step search ending on the last visit", f: below, exact: true},
		{name: "identity ambiguous", f: twin, held: map[string]string{"chip": holdIdentity, "kilo/chip": holdIdentity},
			cause: func(t *testing.T, recs []Recommendation) {
				betaChange(recs, "kilo", releaseChoice{"1.1.0", release(map[string]string{"chip": ">=1.1.0"})})
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph, project, evidence := tc.f.build()
			run := runReconcile(t, graph, project, evidence, round3Policy())
			recs := cloneRecs(t, run.recs)
			if tc.cause != nil {
				tc.cause(t, recs)
			}
			if tc.budget != 0 {
				budget := recommendationBudget
				t.Cleanup(func() { recommendationBudget = budget })
				recommendationBudget = tc.budget
			}
			if tc.limit || tc.exact {
				visits := consolidatedStepVisits
				t.Cleanup(func() { consolidatedStepVisits = visits })
				// Chip's search scans its two releases and no parent release: one visit per pick.
				consolidatedStepVisits = 0
				if tc.exact {
					consolidatedStepVisits = 1
				}
			}
			pure := consolidatePlan(cloneRecs(t, recs), nil)
			plan := consolidatePlan(recs, run.search)
			if tc.exact {
				got, _ := remainingAt(plan, "chip")
				want, _ := remainingAt(run.plan, "chip")
				if got.Hold != "" || len(want.NextSteps) == 0 || !reflect.DeepEqual(got, want) {
					t.Fatalf("chip = %+v, want %+v", got, want)
				}
			}
			if !reflect.DeepEqual(plan.Covered, pure.Covered) || len(plan.Reconciled) != 0 && !tc.limit {
				t.Fatalf("hold changed coverage: %v vs %v, reconciled %+v", plan.Covered, pure.Covered, plan.Reconciled)
			}
			for location, hold := range tc.held {
				got, ok := remainingAt(plan, location)
				before, _ := remainingAt(pure, location)
				if !ok || got.Hold != hold || got.Reason != before.Reason || len(got.NextSteps) != 0 {
					t.Fatalf("%s = %+v, want hold %s and reason %s", location, got, hold, before.Reason)
				}
			}
			// Lone is reached by no selected change: it keeps its individual entry and steps. Its
			// override step marks no selector, so a spent marking allowance does not hold it.
			lone, _ := remainingAt(plan, "lone")
			before, _ := remainingAt(pure, "lone")
			if lone.Hold != "" || len(before.NextSteps) == 0 || !reflect.DeepEqual(lone, before) {
				t.Fatalf("lone = %+v, want %+v", lone, before)
			}
			if tc.limit {
				result := EvaluateRecommendations(graph, project, Assess(graph, project, "all", nil, caretMatch), "all", evidence, round3Policy())
				if !slices.Contains(result.Reasons, holdLimit) {
					t.Fatalf("project reasons = %v", result.Reasons)
				}
			}
		})
	}
}

// vendoredFixture has a copy vendored inside owner and an unrelated affected root, solo, whose
// recommendation is always picked.
func vendoredFixture(verified bool) (Graph, model.Project, *candidateEvidence) {
	const owner = "node_modules/owner"
	const child = owner + "/node_modules/example"
	bundled := true
	graph := Graph{Nodes: map[string]Node{
		owner:             {Location: owner, Name: "owner", Version: "1.0.0", Public: true},
		child:             {Location: child, Name: "example", Version: "1.0.0", Bundled: &bundled, BundleOwner: owner},
		"node_modules/so": {Location: "node_modules/so", Name: "solo", Version: "1.0.0", Public: true},
	}, Edges: []Edge{
		{Manifest: "package.json", To: owner, Name: "owner", Range: ">=1.0.0", Kind: "prod"},
		{From: owner, To: child, Name: "example", Range: "1.0.0", Kind: "prod"},
		{Manifest: "package.json", To: "node_modules/so", Name: "solo", Range: "^1.0.0", Kind: "prod"},
	}}
	project := round3Project(flaggedProject("example", "1.0.0", "1.0.0"), flaggedProject("solo", "1.0.0", "<=1.0.0"))
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"owner": available(map[string]Release{"1.0.2": release(map[string]string{"example": "1.0.1"})}),
		"solo":  available(map[string]Release{"1.1.0": release(nil)}),
	}}
	if verified {
		evidence.archives = map[string]ArchiveSnapshot{"owner@1.0.2": {Complete: true, RootVerified: true, Integrity: "verified-fixed",
			Packages: []ArchivePackage{{Path: "package/node_modules/example", Name: "example", Version: "1.0.1", Terminal: true}}}}
	}
	return graph, project, evidence
}

// AC4: reconciliation never changes the recommendations, the picks or the order of the plan
// actions that existed, and it is deterministic.
func TestConsolidatedResidualLeavesRecommendations(t *testing.T) {
	chipFix := map[string]string{"chip": ">=1.1.0"}
	type fixture func() (Graph, model.Project, *candidateEvidence)
	residual := func(f residualFixture) fixture { return f.build }
	for _, tc := range []struct {
		name  string
		build fixture
		keep  []string // locations whose plan entry must equal the unreconciled plan's
	}{
		{name: "stale steps", build: residual(residualFixture{alpha: chipFix, kilo: true, lone: true, beta: map[string]map[string]string{
			"1.1.0": {"chip": ">=1.1.0", "dent": "1.0.0"}, "1.2.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}})},
		{name: "child refresh appended", build: residual(residualFixture{alpha: chipFix, beta: map[string]map[string]string{
			"1.1.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}})},
		{name: "retargeted", build: residual(residualFixture{alpha: map[string]string{"chip": ">=1.1.0", "echo": "^1.0.0"}, kilo: true,
			echo: "1.0.0", beta: map[string]map[string]string{"1.2.0": {"chip": ">=1.1.0", "dent": ">=1.1.0", "echo": ">=1.2.0"}}})},
		{name: "becomes locked copy", build: func() (Graph, model.Project, *candidateEvidence) {
			return round3BecomesFixture(map[string]string{"c": "1.1.0"})
		}, keep: []string{"c-old"}},
		{name: "vendored remaining", build: func() (Graph, model.Project, *candidateEvidence) { return vendoredFixture(false) },
			keep: []string{"node_modules/owner/node_modules/example"}},
		{name: "vendored covered", build: func() (Graph, model.Project, *candidateEvidence) { return vendoredFixture(true) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := round3Policy()
			if tc.name == "becomes locked copy" {
				policy = fixturePolicy()
			}
			graph, project, evidence := tc.build()
			run := runReconcile(t, graph, project, evidence, policy)
			if after := mustJSON(t, run.recs); string(after) != string(run.before) {
				t.Fatalf("reconciliation changed the recommendations:\n%s\n%s", run.before, after)
			}
			if got := mustJSON(t, *run.result.Recommendations); string(got) != string(run.before) {
				t.Fatalf("evaluated recommendations differ from an unreconciled build:\n%s\n%s", run.before, got)
			}
			if !reflect.DeepEqual(run.plan.Recommendations, run.pure.Recommendations) || len(run.plan.Recommendations) == 0 {
				t.Fatalf("picks changed: %v vs %v", run.plan.Recommendations, run.pure.Recommendations)
			}
			var order []string
			for _, a := range run.pure.Actions {
				if slices.ContainsFunc(run.plan.Actions, func(p PlanAction) bool { return p.Action == a.Action && p.Location == a.Location }) {
					order = append(order, a.Action+" "+a.Location)
				}
			}
			for i, a := range run.plan.Actions[:len(order)] {
				if a.Action+" "+a.Location != order[i] {
					t.Fatalf("pre-existing action order changed: %+v vs %v", run.plan.Actions, order)
				}
			}
			for _, location := range tc.keep {
				got, _ := remainingAt(run.plan, location)
				want, ok := remainingAt(run.pure, location)
				if !ok || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s = %+v, want %+v", location, got, want)
				}
			}
			if tc.name == "vendored covered" && !slices.Contains(run.plan.Covered, "node_modules/owner/node_modules/example") {
				t.Fatalf("vendored copy lost its coverage: %+v", run.plan)
			}
			again := runReconcile(t, graph, project, evidence, policy)
			if string(mustJSON(t, again.plan)) != string(mustJSON(t, run.plan)) {
				t.Fatal("two runs differ")
			}
		})
	}
}

// composerNames renames a fixture's packages into Composer vendor names.
func composerNames(graph Graph, project model.Project, evidence *candidateEvidence) (Graph, model.Project, *candidateEvidence) {
	name := func(n string) string { return "acme/" + n }
	nodes := map[string]Node{}
	for location, node := range graph.Nodes {
		node.Name, node.Ecosystem = name(node.Name), "composer"
		nodes[location] = node
	}
	graph.Nodes = nodes
	edges := slices.Clone(graph.Edges)
	for i := range edges {
		edges[i].Name = name(edges[i].Name)
		if edges[i].Manifest != "" {
			edges[i].Manifest = "composer.json"
		}
	}
	graph.Edges = edges
	project.Ecosystem = "composer"
	project.Libraries = slices.Clone(project.Libraries)
	for i := range project.Libraries {
		project.Libraries[i].Name = name(project.Libraries[i].Name)
	}
	packages := map[string]ReleaseSnapshot{}
	for n, snapshot := range evidence.packages {
		releases := map[string]Release{}
		for version, r := range snapshot.Releases {
			deps := map[string]string{}
			for dep, selector := range r.Dependencies {
				deps[name(dep)] = selector
			}
			releases[version] = release(deps)
		}
		packages[name(n)] = available(releases)
	}
	return graph, project, &candidateEvidence{packages: packages}
}

// AC5: a Composer project with a shared controller path goes through the same reconciliation.
func TestConsolidatedResidualComposer(t *testing.T) {
	f := residualFixture{alpha: map[string]string{"chip": ">=1.1.0"}, kilo: true, beta: map[string]map[string]string{
		"1.1.0": {"chip": ">=1.1.0", "dent": "1.0.0"}, "1.2.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}}
	graph, project, evidence := composerNames(f.build())
	run := runReconcile(t, graph, project, evidence, composerPolicy())
	betaStep := func(s RecommendationStep) bool { return s.Action == parentUpgrade && s.Package == "acme/beta" }
	before, ok := remainingAt(run.pure, "chip")
	if !ok || !slices.ContainsFunc(before.NextSteps, betaStep) || len(run.pure.Recommendations) != 2 {
		t.Fatalf("fixture lacks the stale step: %+v", run.pure)
	}
	chip, ok := remainingAt(run.plan, "chip")
	if !ok || slices.ContainsFunc(chip.NextSteps, betaStep) || len(chip.NextSteps) == 0 {
		t.Fatalf("chip = %+v", chip)
	}
	for _, step := range chip.NextSteps {
		if step.Action == "override" {
			t.Fatalf("Composer has no override: %+v", chip.NextSteps)
		}
	}
	checkNoStaleSteps(t, run.plan)
}

// pinnedByParentFixture is a project whose manifest pins chip, which kilo, with no newer release,
// pins too. With lima, an unrelated controller whose upgrade clears its own child, lone, the plan
// picks one recommendation; without it, nothing is picked.
func pinnedByParentFixture(lima bool) (Graph, model.Project, *candidateEvidence) {
	node := func(name string) Node { return Node{Location: name, Name: name, Version: "1.0.0", Public: true} }
	root := func(name, selector string) Edge {
		return Edge{Manifest: "package.json", To: name, Name: name, Range: selector, Kind: "prod"}
	}
	graph := Graph{Nodes: map[string]Node{"chip": node("chip"), "kilo": node("kilo")},
		Edges: []Edge{root("chip", "1.0.0"), root("kilo", "^1.0.0"), chipEdge("kilo")}}
	project := flaggedProject("chip", "1.0.0", "<=1.0.0")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"chip": available(map[string]Release{"1.1.0": release(nil)}),
		"kilo": available(map[string]Release{}),
	}}
	if lima {
		graph.Nodes["lima"], graph.Nodes["lone"] = node("lima"), node("lone")
		graph.Edges = append(graph.Edges, root("lima", "1.0.0"),
			Edge{From: "lima", To: "lone", Name: "lone", Range: "1.0.0", Kind: "prod"})
		project = round3Project(project, flaggedProject("lone", "1.0.0", "<=1.0.0"))
		evidence.packages["lima"] = available(map[string]Release{"1.1.0": release(map[string]string{"lone": ">=1.1.0"})})
		evidence.packages["lone"] = available(map[string]Release{"1.1.0": release(nil)})
	}
	return graph, project, evidence
}

// A manifest-edit step for a copy that a parent still pins carries that parent's selector as
// remaining, whether or not the plan picks a recommendation: with nothing picked the consolidated
// graph is the locked graph, and the step alone still does not clear the copy.
func TestConsolidatedResidualMarksStepsWithNothingPicked(t *testing.T) {
	for _, tc := range []struct {
		name     string
		lima     bool
		composer bool
		pnpm     bool
		picked   int
	}{
		{name: "npm, one picked", lima: true, picked: 1},
		{name: "npm, nothing picked"},
		{name: "pnpm, nothing picked", pnpm: true},
		{name: "composer, nothing picked", composer: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph, project, evidence := pinnedByParentFixture(tc.lima)
			policy, parent := round3Policy(), chipEdge("kilo")
			if tc.composer {
				graph, project, evidence = composerNames(graph, project, evidence)
				policy, parent.Name = composerPolicy(), "acme/chip"
			}
			if tc.pnpm {
				project.Ecosystem = "pnpm"
				for location, node := range graph.Nodes {
					node.Ecosystem = "pnpm"
					graph.Nodes[location] = node
				}
			}
			run := runReconcile(t, graph, project, evidence, policy)
			if len(run.plan.Recommendations) != tc.picked {
				t.Fatalf("picked = %v", run.plan.Recommendations)
			}
			chip, ok := remainingAt(run.plan, "chip")
			if !ok {
				t.Fatalf("chip not remaining: %+v", run.plan)
			}
			i := slices.IndexFunc(chip.NextSteps, func(s RecommendationStep) bool { return s.Action == "manifest-edit" })
			if i < 0 {
				t.Fatalf("no manifest-edit step: %+v", chip.NextSteps)
			}
			step := chip.NextSteps[i]
			if !reflect.DeepEqual(step.RemainingSelectors, []Edge{parent}) {
				t.Fatalf("manifest-edit remaining selectors = %+v, want the parent's pin %+v", step.RemainingSelectors, parent)
			}
			if rank := StepRank(step, true, false); rank != RankNone {
				t.Fatalf("manifest-edit step ranks %d as a route that clears the copy", rank)
			}
			if !reflect.DeepEqual(run.result.Plan, run.plan) {
				t.Fatalf("evaluateCandidates plan differs from the fixture run:\n%+v\n%+v", run.result.Plan, run.plan)
			}
		})
	}
}

// A copy judged after the plan's marking allowance is spent is held with consolidated_limit, as
// every other spent allowance holds a copy: it keeps its own reason, has no step that could
// rank as clearing it, and the project reasons name the hold. An allowance that covers the
// marking keeps the marked steps.
func TestConsolidatedResidualHoldsStepsPastMarkingAllowance(t *testing.T) {
	for _, tc := range []struct {
		name     string
		lima     bool
		composer bool
		pnpm     bool
	}{
		{name: "npm, one picked", lima: true},
		{name: "npm, nothing picked"},
		{name: "pnpm, nothing picked", pnpm: true},
		{name: "composer, nothing picked", composer: true},
	} {
		for _, spent := range []bool{true, false} {
			name := tc.name + ", allowance covers the marking"
			if spent {
				name = tc.name + ", allowance spent"
			}
			t.Run(name, func(t *testing.T) {
				visits := consolidatedStepVisits
				t.Cleanup(func() { consolidatedStepVisits = visits })
				// Marking chip scans its one release: one visit.
				consolidatedStepVisits = 1
				if spent {
					consolidatedStepVisits = 0
				}
				graph, project, evidence := pinnedByParentFixture(tc.lima)
				policy := round3Policy()
				if tc.composer {
					graph, project, evidence = composerNames(graph, project, evidence)
					policy = composerPolicy()
				}
				if tc.pnpm {
					project.Ecosystem = "pnpm"
					for location, node := range graph.Nodes {
						node.Ecosystem = "pnpm"
						graph.Nodes[location] = node
					}
				}
				run := runReconcile(t, graph, project, evidence, policy)
				chip, ok := remainingAt(run.plan, "chip")
				before, _ := remainingAt(run.pure, "chip")
				if !ok || len(before.NextSteps) == 0 {
					t.Fatalf("chip = %+v, individual entry %+v", chip, before)
				}
				// The manifest edit alone never clears chip, which kilo pins too.
				for _, step := range chip.NextSteps {
					if rank := StepRank(step, true, false); step.Action == "manifest-edit" && rank != RankNone {
						t.Fatalf("manifest-edit step ranks %d as a route that clears the copy: %+v", rank, chip.NextSteps)
					}
				}
				if !reflect.DeepEqual(run.result.Plan, run.plan) {
					t.Fatalf("evaluateCandidates plan differs from the fixture run:\n%+v\n%+v", run.result.Plan, run.plan)
				}
				limited := slices.Contains(run.result.Reasons, holdLimit)
				if !spent {
					if chip.Hold != "" || len(chip.NextSteps) == 0 || limited {
						t.Fatalf("chip = %+v, project reasons %v; want marked steps and no hold", chip, run.result.Reasons)
					}
					return
				}
				if chip.Hold != holdLimit || chip.Reason != before.Reason || len(chip.NextSteps) != 0 || !limited {
					t.Fatalf("chip = %+v, project reasons %v; want hold %s, reason %s and no step", chip, run.result.Reasons, holdLimit, before.Reason)
				}
			})
		}
	}
}

// The marking allowance is shared by the plan: with enough for one copy, the first copy in
// location order is marked and the next one with a parent or manifest step is held.
func TestConsolidatedResidualSharesMarkingAllowance(t *testing.T) {
	visits := consolidatedStepVisits
	t.Cleanup(func() { consolidatedStepVisits = visits })
	consolidatedStepVisits = 1
	graph, project, evidence := pinnedByParentFixture(false)
	graph.Nodes["dart"] = Node{Location: "dart", Name: "dart", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges,
		Edge{Manifest: "package.json", To: "dart", Name: "dart", Range: "1.0.0", Kind: "prod"},
		Edge{From: "kilo", To: "dart", Name: "dart", Range: "1.0.0", Kind: "prod"})
	project = round3Project(project, flaggedProject("dart", "1.0.0", "<=1.0.0"))
	evidence.packages["dart"] = available(map[string]Release{"1.1.0": release(nil)})
	run := runReconcile(t, graph, project, evidence, round3Policy())
	chip, okChip := remainingAt(run.plan, "chip")
	dart, okDart := remainingAt(run.plan, "dart")
	before, _ := remainingAt(run.pure, "dart")
	if !okChip || !okDart || len(before.NextSteps) == 0 {
		t.Fatalf("chip = %+v, dart = %+v, dart individual entry %+v", chip, dart, before)
	}
	if chip.Hold != "" || len(chip.NextSteps) == 0 {
		t.Fatalf("chip = %+v; want marked steps and no hold", chip)
	}
	for _, step := range chip.NextSteps {
		if rank := StepRank(step, true, false); step.Action == "manifest-edit" && rank != RankNone {
			t.Fatalf("chip manifest-edit step ranks %d: %+v", rank, chip.NextSteps)
		}
	}
	if dart.Hold != holdLimit || dart.Reason != before.Reason || len(dart.NextSteps) != 0 ||
		!slices.Contains(run.result.Reasons, holdLimit) {
		t.Fatalf("dart = %+v, project reasons %v; want hold %s and no step", dart, run.result.Reasons, holdLimit)
	}
}
