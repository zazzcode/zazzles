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
	// An affected locked copy that satisfies the selector is kept. Audit 13.06 projects the
	// release, which reuses the kept copy through the alias: it is not resolved afresh to a new
	// version, so it stays at its location and the member rule judges it on the reused route.
	graph, project, evidence := parentCandidateFixture()
	evidence.packages["owner"] = available(map[string]Release{
		"1.0.1": release(map[string]string{"one": "1.1.0", "twoalias": "npm:two@>=1.0.0"}),
	})
	evidence.packages["two"] = available(map[string]Release{"1.0.0": release(nil), "1.1.0": release(nil)})
	found := recommendFixture(graph, project, evidence)
	i := slices.IndexFunc(found.Covered, func(c RecommendationCopy) bool { return c.Location == "two" })
	if found.Status != candidateFound || found.Projection == nil || i < 0 || found.Covered[i].Reason == replacedByTarget ||
		len(found.Covered[i].Selectors) != 1 || found.Covered[i].Selectors[0].Name != "twoalias" {
		t.Fatalf("kept copy was not reused on the projected tree: %+v", found)
	}
}
