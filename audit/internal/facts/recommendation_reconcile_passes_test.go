package facts

import (
	"reflect"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// refreshChain is the residual fixture where chip is covered by a refresh the consolidated
// graph appends, and so is each child below it: every link is a copy locked at 1.0.0 under the
// one above, whose refresh installs a 1.2.0 that declares the next link at >=1.1.0. Each
// appended refresh routes the graph through a release that declares the next link, so n links
// need n+1 builds of the consolidated graph: the last one only confirms the routes.
func refreshChain(links ...string) (Graph, model.Project, *candidateEvidence) {
	f := residualFixture{alpha: map[string]string{"chip": ">=1.1.0"}, beta: map[string]map[string]string{
		"1.1.0": {"chip": ">=1.1.0", "dent": ">=1.1.0"}}}
	graph, project, evidence := f.build()
	chain := append([]string{"chip"}, links...)
	for i, name := range chain {
		next := map[string]string{}
		if i+1 < len(chain) {
			child := chain[i+1]
			graph.Nodes[child] = Node{Location: child, Name: child, Version: "1.0.0", Public: true}
			graph.Edges = append(graph.Edges, Edge{From: name, To: child, Name: child, Range: "1.0.0", Kind: "prod"})
			project = round3Project(project, flaggedProject(child, "1.0.0", "<=1.0.0"))
			next[child] = ">=1.1.0"
		}
		evidence.packages[name] = available(map[string]Release{"1.1.0": release(nil), "1.2.0": release(next)})
	}
	return graph, project, evidence
}

// Rule: the consolidated graph is built at most maxGraphPasses times. A plan that settles on the
// last allowed build keeps its judgments; one that needs another is held with consolidated_limit
// at every copy a change reaches, and no appended refresh is kept.
func TestConsolidatedGraphBuildBound(t *testing.T) {
	for _, tc := range []struct {
		name  string
		links []string // the copies below chip
		held  bool
	}{
		{name: "two builds", links: nil},
		{name: "exactly three builds", links: []string{"gem"}},
		{name: "a fourth build", links: []string{"gem", "hat"}, held: true},
		{name: "a fifth build", links: []string{"gem", "hat", "ink"}, held: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph, project, evidence := refreshChain(tc.links...)
			run := runReconcile(t, graph, project, evidence, round3Policy())
			plan := run.plan
			chain := append([]string{"chip"}, tc.links...)
			checkCoverage(t, plan, append([]string{"alpha", "dent"}, chain...)...)
			for _, location := range chain {
				entry, remaining := remainingAt(plan, location)
				covered := slices.Contains(plan.Covered, location)
				refreshed := slices.ContainsFunc(plan.Actions, func(a PlanAction) bool {
					return a.Location == location && a.Action == "child-refresh" && a.Target == "1.1.0" && a.ResolvesTo == "1.2.0"
				})
				reconciled := slices.ContainsFunc(plan.Reconciled, func(r PlanReconciliation) bool { return r.Location == location })
				switch {
				case tc.held && (!remaining || entry.Hold != holdLimit || len(entry.NextSteps) != 0 || covered || refreshed || reconciled):
					t.Errorf("%s = %+v, covered %v, refreshed %v, reconciled %v; want held with %s", location, entry, covered, refreshed, reconciled, holdLimit)
				case !tc.held && (remaining || !covered || !refreshed || !reconciled):
					t.Errorf("%s: remaining %v, covered %v, refreshed %v, reconciled %v; want covered by an appended refresh", location, remaining, covered, refreshed, reconciled)
				}
			}
			if tc.held && len(plan.Reconciled) != 0 {
				t.Errorf("reconciled = %+v", plan.Reconciled)
			}
			if !reflect.DeepEqual(run.result.Plan, plan) {
				t.Errorf("evaluateCandidates plan differs from the fixture run")
			}
		})
	}
}
