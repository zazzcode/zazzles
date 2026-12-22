package facts

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// linkedMember is the workspace member that the linked-member fixtures declare from, and its
// linked node.
const (
	linkedMember     = "packages/common"
	linkedMemberNode = "importer:" + linkedMember
)

// linkMember declares each edge from the workspace member packages/common, which another
// member, packages/server, links, and repeats each declaration on the member's linked node, as
// npm, pnpm and Yarn record it. It returns the member's root edges and their repeats.
func linkMember(graph *Graph, declared ...Edge) (roots, repeats []Edge) {
	graph.Nodes[linkedMemberNode] = Node{Location: linkedMemberNode, Member: linkedMember}
	graph.Edges = append(graph.Edges,
		Edge{Manifest: "packages/server/package.json", To: linkedMemberNode, Name: "common", Range: "workspace:*", Kind: "prod"})
	for _, edge := range declared {
		root := Edge{Manifest: linkedMember + "/package.json", To: edge.To, Name: edge.Name, Range: edge.Range, Kind: edge.Kind}
		repeat := Edge{From: linkedMemberNode, To: edge.To, Name: edge.Name, Range: edge.Range, Kind: edge.Kind}
		graph.Edges = append(graph.Edges, root, repeat)
		roots, repeats = append(roots, root), append(repeats, repeat)
	}
	return roots, repeats
}

// withoutRoot drops the project manifest's declaration of to, which a member then declares.
func withoutRoot(graph *Graph, to string) {
	graph.Edges = slices.DeleteFunc(graph.Edges, func(edge Edge) bool { return edge.Manifest == "package.json" && edge.To == to })
}

// linkedMemberFixture is pinnedChildFixture declared by a workspace member, packages/common,
// that another member links: the member's node repeats its manifest declaration of owner.
func linkedMemberFixture() (Graph, Edge, Edge) {
	graph, _, _ := pinnedChildFixture()
	withoutRoot(&graph, "owner")
	roots, repeats := linkMember(&graph, Edge{To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"})
	return graph, roots[0], repeats[0]
}

// A linked member's repeat of its manifest declaration is no parent selector: the parent
// upgrade edits the member's manifest, as for any root declaration.
func TestNextStepsLinkedMemberParent(t *testing.T) {
	graph, root, _ := linkedMemberFixture()
	_, project, evidence := pinnedChildFixture()
	got := nextSteps(t, graph, project, evidence, "range_excludes")["one"]
	blocking := Edge{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"}
	want := []RecommendationStep{
		{Action: "parent-upgrade", Package: "owner", Location: "owner", Current: "1.0.0", Target: "1.1.0", Selectors: []Edge{root}, Reason: "admits_1.0.2"},
		{Action: "override", Package: "one", Location: "one", Target: "1.1.0", Selectors: []Edge{blocking}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("steps = %+v, want %+v", got, want)
	}
}

// A linked member's direct dependency is changed by a manifest edit alone: its repeat on the
// member's node needs no override.
func TestNextStepsLinkedMemberDirect(t *testing.T) {
	graph, root, _ := linkedMemberFixture()
	_, _, evidence := pinnedChildFixture()
	project := flaggedProject("owner", "1.0.0", "<1.1.0")
	got := nextSteps(t, graph, project, evidence, "range_excludes")["owner"]
	want := []RecommendationStep{{Action: "manifest-edit", Package: "owner", Location: "owner", Target: "1.2.0", Selectors: []Edge{root}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("steps = %+v, want %+v", got, want)
	}
}

// The repeat is recognized only beside the member's own declaration of the same name, range,
// kind and target.
func TestMemberRedeclaration(t *testing.T) {
	graph, root, repeat := linkedMemberFixture()
	s := &candidateSearch{graph: indexGraph(graph)}
	if !s.memberRedeclaration(repeat, []Edge{root, repeat}) {
		t.Fatal("the member's repeat was not recognized")
	}
	for name, change := range map[string]func(*Edge){
		"range":  func(e *Edge) { e.Range = "1.0.1" },
		"kind":   func(e *Edge) { e.Kind = "optional" },
		"target": func(e *Edge) { e.To = "owner-other" },
	} {
		other := root
		change(&other)
		if s.memberRedeclaration(repeat, []Edge{other, repeat}) {
			t.Fatalf("a repeat whose member declaration differs in %s was recognized", name)
		}
	}
	if s.memberRedeclaration(repeat, []Edge{repeat}) {
		t.Fatal("a repeat without the member's own declaration was recognized")
	}
	parent := Edge{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"}
	if s.memberRedeclaration(parent, []Edge{{Manifest: "package.json", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"}, parent}) {
		t.Fatal("a registry package's edge was taken for a member's")
	}
}

// A joint trial whose member is declared by a linked workspace member edits that member's
// manifest once: the repeat on the member's node is the same declaration, not a parent range
// that excludes the member's target.
func TestJointLinkedMemberParent(t *testing.T) {
	graph, project, evidence := loadRecommendationFixture(t, "joint", "shared-copy")
	withoutRoot(&graph, frameLoc)
	roots, _ := linkMember(&graph, Edge{To: frameLoc, Name: "frame", Range: "^1.0.0", Kind: "prod"})
	result := evaluateProjection(graph, project, evidence, projectionPolicy())
	if len(result.Joint) != 1 || result.Joint[0].Status != candidateFound {
		t.Fatalf("joint entries: %+v", result.Joint)
	}
	joint := result.Joint[0]
	for _, location := range []string{frameLoc, kitLoc} {
		i := slices.IndexFunc(joint.Actions, func(a RecommendationAction) bool { return a.Location == location && a.Target == "2.0.0" })
		if i < 0 {
			t.Fatalf("no joint action moves %s: %+v", location, joint.Actions)
		}
		if edits := joint.Actions[i].ManifestEdits; len(edits) != 1 || edits[0].To != location {
			t.Fatalf("member action %s edits %+v", location, edits)
		}
	}
	i := slices.IndexFunc(joint.Actions, func(a RecommendationAction) bool { return a.Location == frameLoc })
	if !reflect.DeepEqual(joint.Actions[i].ManifestEdits, roots) {
		t.Fatalf("frame edits %+v, want the member's declaration %+v", joint.Actions[i].ManifestEdits, roots)
	}
	checkPartition(t, result)
}

// linkedMemberResidualFixture is a copy, one, that a linked workspace member pins beside its
// parent owner, and that kilo, with no newer release, pins too: one stays remaining, with a
// manifest-edit step for the member's pin and a parent-upgrade step for owner.
func linkedMemberResidualFixture() (Graph, *candidateEvidence) {
	graph, _, evidence := pinnedChildFixture()
	withoutRoot(&graph, "owner")
	linkMember(&graph, Edge{To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"},
		Edge{To: "one", Name: "one", Range: "1.0.0", Kind: "prod"})
	graph.Nodes["kilo"] = Node{Location: "kilo", Name: "kilo", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "kilo", Name: "kilo", Range: "^1.0.0", Kind: "prod"},
		Edge{From: "kilo", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"})
	evidence.packages["kilo"] = available(map[string]Release{})
	return graph, evidence
}

// Rule: a step's remaining selectors never name a linked member's repeat of its own
// declaration; the member's manifest declaration stands for both.
func TestConsolidatedResidualLinkedMemberRemaining(t *testing.T) {
	graph, evidence := linkedMemberResidualFixture()
	_, project, _ := pinnedChildFixture()
	run := runReconcile(t, graph, project, evidence, round3Policy())
	one, ok := remainingAt(run.plan, "one")
	if !ok {
		t.Fatalf("one not remaining: %+v", run.plan)
	}
	seen := map[string]bool{}
	for _, step := range one.NextSteps {
		if !chainStep(step) {
			continue
		}
		seen[step.Action] = true
		if len(step.RemainingSelectors) == 0 {
			t.Fatalf("%s step leaves no selector, though kilo still pins one: %+v", step.Action, step)
		}
		for _, edge := range step.RemainingSelectors {
			if strings.HasPrefix(edge.From, "importer:") {
				t.Fatalf("%s step names the member's repeat as remaining: %+v", step.Action, step.RemainingSelectors)
			}
		}
	}
	if !seen["manifest-edit"] || !seen[parentUpgrade] {
		t.Fatalf("steps = %+v, want a manifest-edit and a parent-upgrade", one.NextSteps)
	}
}

// Rule: a grandparent step for a parent that a linked workspace member also pins edits the
// member's declaration; the repeat on the member's node is no second holder of the parent and
// no selector that makes the step unexecutable.
func TestGrandparentStepLinkedMemberParent(t *testing.T) {
	round3TightBudget(t)
	graph, project, evidence := round3GrandFixture(false)
	roots, _ := linkMember(&graph, Edge{To: "parentpkg", Name: "parentpkg", Range: "1.0.0", Kind: "prod"})
	result := round3For(t, round3All(graph, project, evidence, round3Policy()), "rootctl")
	i := slices.IndexFunc(result.Remaining, func(c RecommendationCopy) bool { return c.Location == "leaf" })
	if i < 0 {
		t.Fatalf("plan = %+v", result)
	}
	for _, step := range result.Remaining[i].NextSteps {
		if step.Package == "grand" {
			if !reflect.DeepEqual(step.Selectors, roots) {
				t.Fatalf("grandparent step selectors %+v, want the member's declaration %+v", step.Selectors, roots)
			}
			return
		}
	}
	t.Fatalf("no grandparent step: %+v", result.Remaining[i].NextSteps)
}
