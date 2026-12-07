package facts

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func packageAdvisoryFixture(advisories ...PackageAdvisory) (Graph, model.Project, *candidateEvidence) {
	graph := directCandidateGraph(">=11.0.0")
	node := graph.Nodes["example"]
	node.Version = "11.0.5"
	graph.Nodes["example"] = node
	project := flaggedProject("example", "11.0.5", "<11.0.6")
	releases := map[string]Release{}
	for _, version := range []string{"11.0.6", "11.0.7", "11.0.8", "11.0.9", "11.0.10"} {
		releases[version] = release(nil)
	}
	snapshot := available(releases)
	snapshot.Advisories, snapshot.AdvisoriesComplete = advisories, true
	return graph, project, &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": snapshot}}
}

func published(id string, ranges ...model.OSVRange) PackageAdvisory {
	return PackageAdvisory{ID: id, Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "example", Ranges: ranges}}}
}

// A release inside any advisory published for the package is never named, even when no
// installed copy was in that advisory's range.
func TestPublishedAdvisoriesRejectProposedRelease(t *testing.T) {
	semver := model.OSVRange{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "11.0.6"}, {LastAffected: "11.0.9"}}}
	git := model.OSVRange{Type: "GIT", Repo: "https://example.test/r", Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "abc123"}}}
	graph, project, evidence := packageAdvisoryFixture(published("GHSA-package-level", git, semver))
	copies := Assess(graph, project, "all", nil, candidateMatch)
	result := EvaluateRecommendations(graph, project, copies, "all", evidence, fixturePolicy())
	first := result.Assessments[0].Results[0]
	if first.Status != candidateFound || first.Target != "11.0.10" || !first.MinimumKnown {
		t.Fatalf("target ignored the package-level advisory: %+v", first)
	}

	search := &candidateSearch{
		graph: indexGraph(graph), source: evidence, policy: new(fixturePolicy()), match: candidateMatch,
		snapshots: map[string]ReleaseSnapshot{},
	}
	for version, want := range map[string]string{"11.0.8": rejected, "11.0.9": rejected, "11.0.10": clears} {
		// The bare-name call is the one the recommendation planner makes.
		status, _ := search.proposedAdvisories(Node{Name: "example"}, version)
		if status != want {
			t.Errorf("%s: status %s, want %s", version, status, want)
		}
	}
}

// An entry with only commit ranges describes no releases, so the verdict stays unknown.
func TestPublishedAdvisoryWithoutReleaseRangeStaysUnknown(t *testing.T) {
	git := model.OSVRange{Type: "GIT", Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "abc123"}}}
	graph, project, evidence := packageAdvisoryFixture(published("GHSA-git-only", git))
	copies := Assess(graph, project, "all", nil, candidateMatch)
	result := EvaluateRecommendations(graph, project, copies, "all", evidence, fixturePolicy())
	first := result.Assessments[0].Results[0]
	if first.Target == "11.0.6" && first.Status == candidateFound && first.MinimumKnown {
		t.Fatalf("commit-only advisory was treated as cleared: %+v", first)
	}
}

// Merging twice, or merging an entry the installed advisories already carry, adds nothing.
func TestPublishedAdvisoriesMergeOnce(t *testing.T) {
	semver := model.OSVRange{Type: "SEMVER", Events: []model.OSVRangeEvent{{Introduced: "11.0.6"}, {LastAffected: "11.0.9"}}}
	advisory := published("GHSA-1", semver)
	s := &candidateSearch{policy: new(fixturePolicy()), osv: map[string][]model.OSVAffected{"example": {advisory.Affected[0]}}}
	s.mergeAdvisories("example", ReleaseSnapshot{Advisories: []PackageAdvisory{advisory}})
	s.mergeAdvisories("example", ReleaseSnapshot{Advisories: []PackageAdvisory{advisory}})
	if len(s.osv["example"]) != 1 {
		t.Fatalf("duplicate advisory entries: %+v", s.osv["example"])
	}
}
