package facts

import (
	"fmt"
	"slices"
	"testing"
)

// Rule: a copy no changed release declares any more leaves the install (removed_by_target); it
// is never left as requires_resolution when every changed release's metadata is complete.
func TestCopyRemovedByTarget(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	graph.Nodes["fresh"] = Node{Location: "fresh", Name: "fresh", Version: "0.9.0", Public: true}
	evidence.packages["fresh"] = available(map[string]Release{"1.0.0": release(nil)})
	evidence.packages["owner"] = available(map[string]Release{
		"1.1.0": release(map[string]string{"one": "1.1.0", "fresh": "1.0.0"}),
	})
	result := recommendFixture(graph, project, evidence)
	removed := slices.IndexFunc(result.Covered, func(copy RecommendationCopy) bool { return copy.Location == "two" })
	if result.Status != candidateFound || removed < 0 || result.Covered[removed].Reason != "removed_by_target" ||
		result.Covered[removed].Target != "" || slices.ContainsFunc(result.Remaining, func(copy RecommendationCopy) bool { return copy.Location == "two" }) {
		t.Fatalf("dropped copy not covered as removed_by_target: %+v", result)
	}
	s := &coordinatedSearch{candidateSearch: &candidateSearch{policy: &VersionPolicy{}, match: candidateMatch}}
	copy := Copy{Name: "two", Location: "two"}
	complete := map[string]releaseChoice{"owner": {"1.1.0", release(map[string]string{"one": "1.1.0"})}}
	if !s.droppedByChanged(copy, complete, nil) {
		t.Fatal("complete metadata without the package should drop the copy")
	}
	declared := map[string]releaseChoice{"owner": {"1.1.0", release(map[string]string{"two": "1.1.0"})}}
	incomplete := map[string]releaseChoice{"owner": {"1.1.0", Release{DependencyReason: "unavailable"}}}
	if s.droppedByChanged(copy, declared, nil) || s.droppedByChanged(copy, incomplete, nil) || s.droppedByChanged(copy, nil, nil) {
		t.Fatal("a declared package or incomplete metadata must keep requires_resolution")
	}
}

// Rule: the newest stable release is evaluated even when the budget ends the ascending search.
func TestNewestReleaseEvaluatedUnderTightBudget(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	versions := map[string]Release{}
	for i := 1; i <= 60; i++ {
		versions[fmt.Sprintf("1.0.%d", i)] = release(map[string]string{"one": "1.0.0", "two": "1.0.0"})
	}
	versions["1.2.0"] = release(map[string]string{"one": "1.1.0", "two": "1.1.0"})
	evidence.packages["owner"] = available(versions)
	budget := recommendationBudget
	t.Cleanup(func() { recommendationBudget = budget })
	cut := 0
	for _, tight := range []int{300, 600, 1200, 2400} {
		recommendationBudget = tight
		result := recommendFixture(graph, project, evidence)
		if len(result.Evaluated) < 62 {
			cut++
		}
		if !slices.ContainsFunc(result.Evaluated, func(trial RecommendationTrial) bool { return trial.Target == "1.2.0" }) {
			t.Fatalf("budget %d: newest release not evaluated: %d trials", tight, len(result.Evaluated))
		}
	}
	if cut == 0 {
		t.Fatal("no budget cut the ascending search")
	}
}

// Rule: a release held by range_excludes names the excluding selectors.
func TestRangeExcludesBlockers(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	graph.Nodes["peerparent"] = Node{Location: "peerparent", Name: "peerparent", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "peerparent", Name: "peerparent", Kind: "prod", Range: "1.0.0"},
		Edge{From: "peerparent", To: "example", Name: "example", Kind: "prod", Range: "=1.0.0"})
	project := flaggedProject("example", "1.0.0", "<1.0.2")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.2": release(nil)}),
	}}
	result := recommendFixture(graph, project, evidence)
	found := false
	for _, trial := range result.Evaluated {
		if trial.Target == "1.0.2" && slices.Contains(trial.Blockers, "peerparent → example =1.0.0") {
			found = true
		}
	}
	if !found {
		t.Fatalf("blockers missing: %+v", result.Evaluated)
	}
}

// Rule: the installed controller's registry deprecation flag is reported when known.
func TestInstalledDeprecated(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	project := flaggedProject("example", "1.0.0", "<1.0.2")
	yes := true
	installed := release(nil)
	installed.Deprecated = &yes
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.0": installed, "1.0.2": release(nil)}),
	}}
	result := recommendFixture(graph, project, evidence)
	if result.InstalledDeprecated == nil || !*result.InstalledDeprecated {
		t.Fatalf("deprecation not reported: %+v", result.InstalledDeprecated)
	}
	evidence.packages["example"] = available(map[string]Release{"1.0.2": release(nil)})
	if result = recommendFixture(graph, project, evidence); result.InstalledDeprecated != nil {
		t.Fatalf("unknown deprecation must stay nil: %v", *result.InstalledDeprecated)
	}
}

// Rule: a range-refresh action reports the release the package manager would select.
func TestRangeRefreshResolvesTo(t *testing.T) {
	graph := directCandidateGraph(">=1.0.0")
	project := flaggedProject("example", "1.0.0", "<1.0.2")
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
		"example": available(map[string]Release{"1.0.2": release(nil), "1.0.3": release(nil)}),
	}}
	result := recommendFixture(graph, project, evidence)
	action := result.Actions[0]
	if action.Action != rangeRefresh || action.Target != "1.0.2" || action.ResolvesTo != "1.0.3" || action.ResolvesStatus == "" {
		t.Fatalf("resolves_to missing: %+v", action)
	}
}

// Rule: a controller that leaves copies also evaluates the exact version a sibling controller
// moves to, so a companion released in step is found under a bounded search.
func TestSiblingPairedReleaseEvaluated(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	graph.Nodes["framework"] = Node{Location: "framework", Name: "framework", Version: "1.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "framework", Name: "framework", Range: "1.0.0", Kind: "prod"})
	project.Libraries = append(project.Libraries, flaggedProject("framework", "1.0.0", "<1.5.0").Libraries...)
	evidence.packages["framework"] = available(map[string]Release{"1.5.0": release(nil)})
	versions := map[string]Release{}
	for i := 1; i <= 60; i++ {
		versions[fmt.Sprintf("1.0.%d", i)] = release(map[string]string{"one": "1.0.0", "two": "1.0.0"})
	}
	versions["1.5.0"] = release(map[string]string{"one": "1.1.0", "two": "1.1.0"})
	versions["1.6.0"] = release(map[string]string{"one": "1.0.0", "two": "1.0.0"})
	evidence.packages["owner"] = available(versions)
	budget := recommendationBudget
	t.Cleanup(func() { recommendationBudget = budget })
	recommendationBudget = 300
	copies := Assess(graph, project, "all", nil, candidateMatch)
	result := EvaluateRecommendations(graph, project, copies, "all", evidence, fixturePolicy())
	i := slices.IndexFunc(*result.Recommendations, func(r Recommendation) bool { return r.Controller.To == "owner" })
	if i < 0 {
		t.Fatal("owner recommendation missing")
	}
	owner := (*result.Recommendations)[i]
	if owner.Status != candidateFound || owner.Actions[0].Target != "1.5.0" || owner.MinimumKnown {
		t.Fatalf("paired release not chosen with an unproven minimum: %+v", owner)
	}
}

// Rule: a copy is removed only when the subtree of every dependency resolved afresh, walked
// through expected releases, never declares its package.
func TestCopyRemovedThroughResolvedSubtree(t *testing.T) {
	fixture := func(leafDeps map[string]string) Recommendation {
		graph, project, evidence := parentCandidateFixture()
		graph.Nodes["fresh"] = Node{Location: "fresh", Name: "fresh", Version: "0.9.0", Public: true}
		evidence.packages["fresh"] = available(map[string]Release{"1.0.0": release(map[string]string{"leaf": "<2.0.0"})})
		evidence.packages["leaf"] = available(map[string]Release{"1.0.0": release(leafDeps), "1.2.0": release(leafDeps), "2.0.0": release(nil)})
		evidence.packages["owner"] = available(map[string]Release{
			"1.1.0": release(map[string]string{"one": "1.1.0", "fresh": "1.0.0"}),
		})
		return recommendFixture(graph, project, evidence)
	}
	removed := func(r Recommendation) bool {
		return slices.ContainsFunc(r.Covered, func(c RecommendationCopy) bool { return c.Location == "two" && c.Reason == "removed_by_target" })
	}
	if clean := fixture(nil); !removed(clean) {
		t.Fatalf("unlocked terminal leaf should let the copy drop: %+v", clean)
	}
	if back := fixture(map[string]string{"two": ">=1.0.0"}); removed(back) {
		t.Fatalf("a resolved release declaring the package must keep requires_resolution: %+v", back)
	}
}

// Rule: a controller release held by an installed peer names that peer and its version.
func TestPeerIncompatibleBlockers(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	graph.Nodes["host"] = Node{Location: "host", Name: "host", Version: "8.0.0", Public: true}
	graph.Edges = append(graph.Edges, Edge{Manifest: "package.json", To: "host", Name: "host", Range: "8.0.0", Kind: "prod"},
		Edge{From: "owner", To: "host", Name: "host", Range: "^8.0.0", Kind: "peer"})
	peerRelease := release(map[string]string{"one": "1.1.0", "two": "1.1.0"})
	peerRelease.PeerDependencies = map[string]string{"host": ">=9.0.0"}
	evidence.packages["owner"] = available(map[string]Release{"1.1.0": peerRelease})
	result := recommendFixture(graph, project, evidence)
	if !slices.ContainsFunc(result.Evaluated, func(trial RecommendationTrial) bool {
		return trial.Target == "1.1.0" && slices.Contains(trial.Blockers, "owner → host >=9.0.0 (peer; installed 8.0.0)")
	}) {
		t.Fatalf("peer blocker missing: %+v", result.Evaluated)
	}
}

// Rule: Symfony Flex's require binds a copy that already satisfies it, and Composer's
// resolved release skips what it excludes.
func TestFlexRequireEligibility(t *testing.T) {
	composer := fixturePolicy()
	composer.NPM = false
	s := &candidateSearch{policy: &composer, match: candidateMatch, snapshots: map[string]ReleaseSnapshot{},
		source: &candidateEvidence{packages: map[string]ReleaseSnapshot{
			"symfony/cache": available(map[string]Release{"1.5.0": release(nil), "2.0.0": release(nil)}),
		}}}
	bound := Node{Location: "symfony/cache", Name: "symfony/cache", Version: "1.0.0", Public: true, FlexRequire: "<2.0.0"}
	if eligibility, reason := s.eligibilityAt(bound, "2.0.0", release(nil)); eligibility != "ineligible" || reason != "flex_require_excludes" {
		t.Fatalf("flex require not enforced: %s %s", eligibility, reason)
	}
	outside := bound
	outside.Version = "3.0.0"
	if eligibility, _ := s.eligibilityAt(outside, "2.0.0", release(nil)); eligibility != "eligible" {
		t.Fatal("flex require bound a copy outside it")
	}
	edge := Edge{From: "parent", To: "symfony/cache", Name: "symfony/cache", Range: ">=1.0.0"}
	if version, _ := (&coordinatedSearch{candidateSearch: s}).resolvesTo(bound, []Edge{edge}); version != "1.5.0" {
		t.Fatalf("composer resolves_to = %q, want 1.5.0", version)
	}
}

// Rule: the target is the highest compatible release that needs no more work than the
// minimum; the minimum stays an alternative, and a new major or added work is never chosen.
func TestHighestCompatibleTarget(t *testing.T) {
	clearing := map[string]string{"one": "1.1.0", "two": "1.1.0"}
	graph, project, evidence := parentCandidateFixture()
	evidence.packages["owner"] = available(map[string]Release{
		"1.0.1": release(map[string]string{"one": "1.0.0", "two": "1.0.0"}),
		"1.1.0": release(clearing), "1.3.0": release(clearing),
		"1.4.0": release(map[string]string{"one": "1.1.0", "two": "1.1.0", "extra": "1.0.0"}),
		"2.0.0": release(clearing),
	})
	evidence.packages["extra"] = available(map[string]Release{"1.0.0": release(nil)})
	result := recommendFixture(graph, project, evidence)
	if result.Actions[0].Target != "1.3.0" || len(result.Alternatives) == 0 || result.Alternatives[0].Kind != "minimum" ||
		result.Alternatives[0].Target != "1.1.0" || !result.MinimumKnown {
		t.Fatalf("highest compatible target not chosen: %+v %+v", result.Actions[0], result.Alternatives)
	}
}

// Rule: a compatible bump that clears the controller's own copy is preferred to a later major
// that covers more; the major is listed as the full-coverage alternative.
func TestCompatibleOwnRoutePreferredToMajor(t *testing.T) {
	graph, project, evidence := parentCandidateFixture()
	project.Libraries = append(project.Libraries, flaggedProject("owner", "1.0.0", "<1.1.0").Libraries...)
	pinned := map[string]string{"one": "1.0.0", "two": "1.0.0"}
	evidence.packages["owner"] = available(map[string]Release{
		"1.1.0": release(pinned), "1.2.0": release(pinned),
		"2.0.0": release(map[string]string{"one": "1.1.0", "two": "1.1.0"}),
	})
	result := recommendFixture(graph, project, evidence)
	kinds := map[string]string{}
	for _, alternative := range result.Alternatives {
		kinds[alternative.Kind] = alternative.Target
	}
	if result.Status != candidateFound || result.Actions[0].Target != "1.2.0" || kinds["minimum"] != "1.1.0" || kinds["full_coverage"] != "2.0.0" {
		t.Fatalf("compatible route not preferred: target %q alternatives %+v", result.Actions[0].Target, result.Alternatives)
	}
	if !slices.ContainsFunc(result.Remaining, func(c RecommendationCopy) bool { return c.Location == "one" }) {
		t.Fatalf("copies the compatible route leaves must stay remaining: %+v", result.Remaining)
	}
}

// A release is compatible with itself, so a target that is its own minimum lists no
// full-coverage alternative.
func TestCompatibleWithItself(t *testing.T) {
	s := &candidateSearch{policy: ptr(fixturePolicy()), match: candidateMatch}
	if !s.compatible("1.12.1", "1.12.1") || s.compatible("1.0.0", "2.0.0") || s.compatible("0.1.0", "0.2.0") || !s.compatible("1.0.0", "1.4.0") {
		t.Fatal("compatible lines misjudged")
	}
}

func ptr[T any](value T) *T { return &value }
