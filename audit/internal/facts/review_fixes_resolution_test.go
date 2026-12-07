package facts

import (
	"slices"
	"testing"
)

func lockedCopyFixture(lockedVersion string) (Graph, Recommendation) {
	graph, project, evidence := parentCandidateFixture()
	evidence.packages["owner"] = available(map[string]Release{
		"1.0.1": release(map[string]string{"one": "1.1.0", "twoalias": "npm:two@>=1.0.5"}),
	})
	evidence.packages["two"] = available(map[string]Release{
		"1.0.0": release(nil), "1.1.0": release(nil), "1.2.0": release(nil),
	})
	if lockedVersion != "" {
		graph.Nodes["other/two"] = Node{Location: "other/two", Name: "two", Version: lockedVersion, Public: true}
	}
	return graph, recommendFixture(graph, project, evidence)
}

// Rule: a dependency resolved afresh reuses a locked copy that satisfies the selector; otherwise the highest admitted release.
func TestResolvedMemberReusesLockedCopy(t *testing.T) {
	_, kept := lockedCopyFixture("1.1.0")
	if i := slices.IndexFunc(kept.Covered, func(c RecommendationCopy) bool { return c.Location == "two" }); i < 0 || kept.Covered[i].Target != "1.1.0" {
		t.Fatalf("locked copy was not expected: %+v", kept)
	}
	_, fresh := lockedCopyFixture("")
	if i := slices.IndexFunc(fresh.Covered, func(c RecommendationCopy) bool { return c.Location == "two" }); i < 0 || fresh.Covered[i].Target != "1.2.0" {
		t.Fatalf("highest admitted release was not expected: %+v", fresh)
	}
	// An affected locked copy that satisfies the selector is kept, so it is not covered.
	graph, project, evidence := parentCandidateFixture()
	evidence.packages["owner"] = available(map[string]Release{
		"1.0.1": release(map[string]string{"one": "1.1.0", "twoalias": "npm:two@>=1.0.0"}),
	})
	evidence.packages["two"] = available(map[string]Release{"1.0.0": release(nil), "1.1.0": release(nil)})
	found := recommendFixture(graph, project, evidence)
	if slices.ContainsFunc(found.Covered, func(c RecommendationCopy) bool { return c.Location == "two" }) {
		t.Fatalf("affected locked copy was covered: %+v", found)
	}
	// The kept copy installs nothing new, so it stays remaining without holding the plan that
	// clears the other copies.
	if found.Status != candidateFound || !slices.ContainsFunc(found.Remaining, func(c RecommendationCopy) bool { return c.Location == "two" }) {
		t.Fatalf("affected kept copy held the plan or left no remaining entry: %+v", found)
	}
}
