package facts

import (
	"fmt"
	"testing"
)

// Rule: the intermediate search is bounded in depth and budget, so controller releases are still tried.
func TestBoundedIntermediateSearchTriesControllerReleases(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	owner := map[string]string{"one": "1.0.0", "two": "1.0.0"}
	cleared := map[string]string{"one": "1.1.0", "two": "1.1.0"}
	for i := 0; i < 10; i++ {
		name := fmt.Sprintf("mid%02d", i)
		graph.Nodes[name] = Node{Location: name, Name: name, Version: "1.0.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{From: "owner", To: name, Name: name, Range: "1.0.0", Kind: "prod"},
			Edge{From: name, To: "one", Name: "one", Range: ">=1.0.0", Kind: "prod"})
		owner[name], cleared[name] = "1.0.0", "1.0.0"
		releases := map[string]Release{}
		for j := 1; j <= 4; j++ {
			releases[fmt.Sprintf("1.0.%d", j)] = release(map[string]string{"one": "1.0.0"})
		}
		evidence.packages[name] = available(releases)
	}
	evidence.packages["owner"] = available(map[string]Release{"1.0.1": release(owner), "1.1.0": release(cleared)})
	budget := recommendationBudget
	recommendationBudget = 4000
	t.Cleanup(func() { recommendationBudget = budget })
	result := recommendFixture(graph, project, evidence)
	if result.Status != candidateFound || len(result.Evaluated) < 2 {
		t.Fatalf("controller releases were not reached: %+v", result)
	}
}

// Rule: a lower release covering less is a "minimum" alternative only when the recommended target is higher.
func TestMinimumAlternative(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	evidence.packages["owner"].Releases["1.0.1"] = release(map[string]string{"one": "1.1.0", "two": "1.0.0"})
	result := recommendFixture(graph, project, evidence)
	if result.Status != candidateFound || len(result.Alternatives) == 0 || result.Alternatives[0].Kind != "minimum" ||
		result.Alternatives[0].Target != "1.0.1" || result.Actions[0].Target != "1.1.0" || result.Alternatives[0].Covered != 1 {
		t.Fatalf("minimum alternative missing: %+v", result)
	}
	graph = directCandidateGraph(">=1.0.0")
	project = flaggedProject("example", "1.0.0", "<1.0.2")
	evidence = &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.2": release(nil), "1.1.0": release(nil)}),
	}}
	result = recommendFixture(graph, project, evidence)
	for _, alternative := range result.Alternatives {
		if alternative.Kind == "minimum" {
			t.Fatalf("minimum alternative duplicated the target: %+v", result)
		}
	}
}

// Rule: a runtime-incompatible release that clears the controller's advisories is reported as a runtime option.
func TestRuntimeOption(t *testing.T) {
	graph := directCandidateGraph("1.0.0")
	node := graph.Nodes["example"]
	node.Environment = map[string]string{"node": "18.0.0"}
	graph.Nodes["example"] = node
	project := flaggedProject("example", "1.0.0", "<1.0.2")
	needs := release(nil)
	needs.Engines = map[string]string{"node": ">=20.0.0"}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.2": needs}),
	}}
	result := recommendFixture(graph, project, evidence)
	if result.Status == candidateFound || result.RuntimeOption == nil || result.RuntimeOption.Target != "1.0.2" ||
		result.RuntimeOption.Engines["node"] != ">=20.0.0" {
		t.Fatalf("runtime option missing: %+v", result)
	}
}

// Rule: a runtime option exists only when the controller is itself an affected member.
func TestRuntimeOptionNeedsMemberController(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	owner := graph.Nodes["owner"]
	owner.Environment = map[string]string{"node": "18.0.0"}
	graph.Nodes["owner"] = owner
	needs := release(map[string]string{"one": "1.1.0", "two": "1.1.0"})
	needs.Engines = map[string]string{"node": ">=20.0.0"}
	evidence.packages["owner"] = available(map[string]Release{"1.1.0": needs})
	if result := recommendFixture(graph, project, evidence); result.RuntimeOption != nil {
		t.Fatalf("non-member controller offered a runtime option: %+v", result.RuntimeOption)
	}
}
