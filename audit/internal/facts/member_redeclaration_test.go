package facts

import (
	"reflect"
	"testing"
)

// linkedMemberFixture is pinnedChildFixture declared by a workspace member, packages/common,
// that another member links: the member's node repeats its manifest declaration of owner.
func linkedMemberFixture() (Graph, Edge, Edge) {
	graph, _, _ := pinnedChildFixture()
	root := Edge{Manifest: "packages/common/package.json", To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"}
	repeat := Edge{From: "importer:packages/common", To: "owner", Name: "owner", Range: "1.0.0", Kind: "prod"}
	graph.Nodes["importer:packages/common"] = Node{Location: "importer:packages/common", Member: "packages/common"}
	graph.Edges = []Edge{
		root,
		{Manifest: "packages/server/package.json", To: "importer:packages/common", Name: "common", Range: "workspace:*", Kind: "prod"},
		repeat,
		{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"},
	}
	return graph, root, repeat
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

// The repeat is recognized only beside the member's own declaration of the same range.
func TestMemberRedeclaration(t *testing.T) {
	graph, root, repeat := linkedMemberFixture()
	s := &candidateSearch{graph: indexGraph(graph)}
	if !s.memberRedeclaration(repeat, []Edge{root, repeat}) {
		t.Fatal("the member's repeat was not recognized")
	}
	other := root
	other.Range = "1.0.1"
	if s.memberRedeclaration(repeat, []Edge{other, repeat}) || s.memberRedeclaration(repeat, []Edge{repeat}) {
		t.Fatal("a repeat without the member's own declaration was recognized")
	}
	parent := Edge{From: "owner", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"}
	if s.memberRedeclaration(parent, []Edge{{Manifest: "package.json", To: "one", Name: "one", Range: "1.0.0", Kind: "prod"}, parent}) {
		t.Fatal("a registry package's edge was taken for a member's")
	}
}
