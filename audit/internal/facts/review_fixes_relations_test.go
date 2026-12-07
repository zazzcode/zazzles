package facts

import (
	"slices"
	"testing"
)

// Rule: Composer rejects a candidate that an unchanged locked package's `conflict` entry matches.
func TestComposerReverseConflicts(t *testing.T) {
	policy := composerPolicy()
	orm := Node{Location: "doctrine/orm", Name: "doctrine/orm", Version: "2.15.0", Public: true}
	graph := Graph{Nodes: map[string]Node{
		orm.Location: orm,
		"doctrine/doctrine-bundle": {Location: "doctrine/doctrine-bundle", Name: "doctrine/doctrine-bundle", Version: "2.10.0",
			Conflicts: map[string]string{"doctrine/orm": ">=3.0"}},
	}}
	s := &candidateSearch{graph: indexGraph(graph), policy: &policy, match: policy.Match, snapshots: map[string]ReleaseSnapshot{}}
	for version, want := range map[string]string{"3.1.0": "ineligible", "2.16.0": "eligible"} {
		status, reason := s.eligibilityAt(orm, version, Release{})
		if status != want || (want == "ineligible") != (reason == "conflicting_dependency") {
			t.Fatalf("candidate %s: %s %s", version, status, reason)
		}
	}
	if status, _ := s.eligibilityAt(orm, "", Release{}); status != "eligible" {
		t.Fatalf("version-less eligibility applied a reverse conflict: %s", status)
	}
	graph.Nodes["doctrine/doctrine-bundle"] = Node{Location: "doctrine/doctrine-bundle", Name: "doctrine/doctrine-bundle", Version: "2.10.0",
		Conflicts: map[string]string{"doctrine/orm": "not a constraint"}}
	s.graph = indexGraph(graph)
	if status, reason := s.eligibilityAt(orm, "3.1.0", Release{}); status != unknown || reason != "conflict_selector_unknown" {
		t.Fatalf("unparseable conflict: %s %s", status, reason)
	}
}

// Rule: an optional peer a new release adds is checked against the installed copy the dependent resolves to.
func TestOptionalPeerInstalledCopy(t *testing.T) {
	build := func(reactVersion string) (Graph, *candidateEvidence) {
		graph, _, evidence := peerFixture(map[string]string{"react": ">=18.0.0"}, []string{"react"})
		if reactVersion != "" {
			graph.Nodes["node_modules/react"] = Node{Location: "node_modules/react", Name: "react", Version: reactVersion, Public: true}
		}
		return graph, evidence
	}
	_, project, _ := peerFixture(nil, nil)
	t.Run("excluded installed copy holds", func(t *testing.T) {
		graph, evidence := build("17.0.0")
		for _, node := range []string{"owner", "one", "two"} {
			n := graph.Nodes[node]
			n.Location = "node_modules/" + node
			graph.Nodes["node_modules/"+node] = n
			delete(graph.Nodes, node)
		}
		for i := range graph.Edges {
			for _, field := range []*string{&graph.Edges[i].From, &graph.Edges[i].To} {
				if *field != "" {
					*field = "node_modules/" + *field
				}
			}
		}
		found := recommendFixture(graph, project, evidence)
		if found.Status == candidateFound || len(found.Evaluated) < 2 || !slices.Contains(found.Evaluated[1].Held, "peer_incompatible") {
			t.Fatalf("installed optional peer at an excluded version did not hold: %+v", found)
		}
	})
	t.Run("no installed copy is skipped", func(t *testing.T) {
		graph, evidence := build("")
		if found := recommendFixture(graph, project, evidence); found.Status != candidateFound {
			t.Fatalf("uninstalled optional peer held the plan: %+v", found)
		}
	})
}

// Rule: the name index lists each package's locked locations in sorted order.
func TestGraphNameIndex(t *testing.T) {
	graph := Graph{Nodes: map[string]Node{
		"b/node_modules/x": {Name: "x"}, "a/node_modules/x": {Name: "x"}, "x": {Name: "x"}, "y": {Name: "y"},
	}}
	got := indexGraph(graph).byName["x"]
	if len(got) != 3 || got[0] != "a/node_modules/x" || got[1] != "b/node_modules/x" || got[2] != "x" {
		t.Fatalf("byName not sorted: %v", got)
	}
}
