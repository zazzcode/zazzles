package facts

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func composerPolicy() VersionPolicy {
	return VersionPolicy{Match: model.MatchComposerConstraint, Valid: model.IsComposerStable, Stable: model.IsComposerStable,
		Compare: model.CompareComposerVersions, ChangeSize: model.ComposerChangeSize}
}

// caretMatch admits caret and "||" selectors on top of the fixture matcher.
func caretMatch(version, constraint string) (bool, bool) {
	for _, alt := range strings.Split(constraint, "||") {
		alt = strings.TrimSpace(alt)
		if base, ok := strings.CutPrefix(alt, "^"); ok {
			if !model.IsVersion(base) || !model.IsVersion(version) {
				return false, false
			}
			if strings.SplitN(base, ".", 2)[0] == strings.SplitN(version, ".", 2)[0] && model.CompareVersions(version, base) >= 0 {
				return true, true
			}
			continue
		}
		matched, known := candidateMatch(version, alt)
		if !known {
			return false, false
		}
		if matched {
			return true, true
		}
	}
	return false, true
}

func osvSearch(policy VersionPolicy, name string, affected model.OSVAffected) *candidateSearch {
	return &candidateSearch{policy: &policy, match: policy.Match, osv: map[string][]model.OSVAffected{name: {affected}}}
}

func osvRange(events ...model.OSVRangeEvent) []model.OSVRange {
	return []model.OSVRange{{Type: "ECOSYSTEM", Events: events}}
}

func TestOSVBoundNormalization(t *testing.T) {
	// A short npm bound is ordered as its three-part release, so a bounded range yields a known answer.
	t.Run("npm short introduced bound", func(t *testing.T) {
		s := osvSearch(fixturePolicy(), "next", model.OSVAffected{Ecosystem: "npm", Package: "next",
			Ranges: osvRange(model.OSVRangeEvent{Introduced: "13.0"}, model.OSVRangeEvent{Fixed: "14.2.30"})})
		for version, wantAffected := range map[string]bool{"16.4.5": false, "14.0.0": true} {
			affected, known := s.classifyOSV("next", version)
			if affected != wantAffected || !known {
				t.Fatalf("%s: affected=%v known=%v", version, affected, known)
			}
		}
	})
	// A Composer pre-release bound orders stable releases exactly as its base release does.
	t.Run("composer pre-release introduced bound", func(t *testing.T) {
		s := osvSearch(composerPolicy(), "symfony/http-kernel", model.OSVAffected{Ecosystem: "Packagist", Package: "symfony/http-kernel",
			Ranges: osvRange(model.OSVRangeEvent{Introduced: "6.0.0-BETA1"}, model.OSVRangeEvent{Fixed: "6.4.40"})})
		for version, wantAffected := range map[string]bool{"v6.4.51": false, "v6.4.20": true} {
			affected, known := s.classifyOSV("symfony/http-kernel", version)
			if affected != wantAffected || !known {
				t.Fatalf("%s: affected=%v known=%v", version, affected, known)
			}
		}
	})
	// A Composer last_affected pre-release excludes the stable release of the same base.
	t.Run("composer pre-release last affected", func(t *testing.T) {
		s := osvSearch(composerPolicy(), "symfony/http-kernel", model.OSVAffected{Ecosystem: "Packagist", Package: "symfony/http-kernel",
			Ranges: osvRange(model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{LastAffected: "6.4.0-RC1"})})
		for version, wantAffected := range map[string]bool{"6.3.9": true, "6.4.0": false} {
			affected, known := s.classifyOSV("symfony/http-kernel", version)
			if affected != wantAffected || !known {
				t.Fatalf("%s: affected=%v known=%v", version, affected, known)
			}
		}
	})
	// A listed pre-release version never equals a stable candidate, so it leaves the answer known.
	t.Run("composer exact pre-release list", func(t *testing.T) {
		s := osvSearch(composerPolicy(), "symfony/http-kernel", model.OSVAffected{Ecosystem: "Packagist", Package: "symfony/http-kernel",
			Versions: []string{"6.4.0-BETA2"}})
		if affected, known := s.classifyOSV("symfony/http-kernel", "6.4.1"); affected || !known {
			t.Fatalf("affected=%v known=%v", affected, known)
		}
	})
	// An unparseable bound in an unrelated form still keeps the interval unknown.
	t.Run("unparseable bound stays unknown", func(t *testing.T) {
		s := osvSearch(fixturePolicy(), "next", model.OSVAffected{Ecosystem: "npm", Package: "next",
			Ranges: osvRange(model.OSVRangeEvent{Introduced: "1.x.y"}, model.OSVRangeEvent{Fixed: "14.2.30"})})
		if affected, known := s.classifyOSV("next", "16.4.5"); affected || known {
			t.Fatalf("affected=%v known=%v", affected, known)
		}
	})
}

// resolutionFixture returns the shared-parent fixture whose only owner release declares
// a dependency absent from the lock graph, in addition to a clearing release of both children.
func resolutionFixture(extra string) (Graph, model.Project, *candidateEvidence) {
	graph, project, evidence := parentCandidateFixture()
	evidence.packages["owner"] = available(map[string]Release{
		"1.0.1": release(map[string]string{"one": "1.1.0", "two": "1.1.0", "extra": extra}),
	})
	return graph, project, evidence
}

func hasAction(actions []RecommendationAction, name string) bool {
	return slices.ContainsFunc(actions, func(a RecommendationAction) bool { return a.Action == name })
}

func TestDependencyResolutionFallback(t *testing.T) {
	// A release dependency without a lock route is resolved afresh and reported as partial coverage.
	t.Run("unlocked dependency is a resolution action", func(t *testing.T) {
		graph, project, evidence := resolutionFixture("^1.0.0")
		found := recommendFixture(graph, project, evidence)
		if found.Status != candidateFound || found.Coverage != "partial" || !found.RequiresResolution ||
			found.Reason != "requires_resolution" || len(found.Covered) != 2 ||
			!slices.ContainsFunc(found.Actions, func(a RecommendationAction) bool {
				return a.Action == dependencyResolution && a.Package == "extra" && a.Declaration == "^1.0.0" && a.Location == "owner"
			}) {
			t.Fatalf("resolution plan missing: %+v", found)
		}
	})
	// An exact pin to a release that captured OSV evidence marks affected holds the plan.
	t.Run("affected pinned dependency holds the plan", func(t *testing.T) {
		graph, project, evidence := resolutionFixture("1.0.5")
		project.Libraries[0].Advisories[0].Enrichment = &model.Enrichment{OSV: &model.OSVDetail{
			Affected: []model.OSVAffected{{Ecosystem: "npm", Package: "extra", Versions: []string{"1.0.5"}}},
		}}
		found := recommendFixture(graph, project, evidence)
		if found.Status == candidateFound || hasAction(found.Actions, dependencyResolution) {
			t.Fatalf("plan installed a captured affected release: %+v", found)
		}
	})
	// An affected copy the new release no longer reaches is unverified, not removed, when something resolves afresh.
	t.Run("unreached copy is not route removed", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		evidence.packages["owner"] = available(map[string]Release{
			"1.0.1": release(map[string]string{"one": "1.1.0", "extra": "^1.0.0"}),
		})
		found := recommendFixture(graph, project, evidence)
		if found.Status != candidateFound || found.Coverage != "partial" || !found.RequiresResolution ||
			!slices.ContainsFunc(found.Remaining, func(c RecommendationCopy) bool { return c.Location == "two" && c.Reason == "requires_resolution" }) ||
			slices.ContainsFunc(found.Covered, func(c RecommendationCopy) bool { return c.Location == "two" }) {
			t.Fatalf("unreached copy was covered as removed: %+v", found)
		}
	})
	// Without any fresh resolution, a dropped route still clears the copy as removed.
	t.Run("dropped route is removed when nothing resolves", func(t *testing.T) {
		graph, project, evidence := parentCandidateFixture()
		evidence.packages["owner"] = available(map[string]Release{"1.0.1": release(map[string]string{"one": "1.1.0"})})
		found := recommendFixture(graph, project, evidence)
		if !slices.ContainsFunc(found.Covered, func(c RecommendationCopy) bool { return c.Location == "two" && c.Reason == "route_removed" }) ||
			hasAction(found.Actions, dependencyResolution) {
			t.Fatalf("route removal changed: %+v", found)
		}
	})
}

func peerFixture(peers map[string]string, optional []string) (Graph, model.Project, *candidateEvidence) {
	graph, project, evidence := parentCandidateFixture()
	next := release(map[string]string{"one": "1.1.0", "two": "1.1.0"})
	next.PeerDependencies, next.OptionalPeers = peers, optional
	evidence.packages["owner"] = available(map[string]Release{"1.0.1": next})
	return graph, project, evidence
}

func TestPeerRouteHandling(t *testing.T) {
	// An optional peer the project does not install places no requirement on the plan.
	t.Run("uninstalled optional peer", func(t *testing.T) {
		graph, project, evidence := peerFixture(map[string]string{"react": "^18.0.0"}, []string{"react"})
		found := recommendFixture(graph, project, evidence)
		if found.Status != candidateFound || found.Coverage != "complete" || len(found.Covered) != 2 {
			t.Fatalf("optional peer held the plan: %+v", found)
		}
	})
	// A required peer the project does not install keeps the plan from being recommended.
	t.Run("uninstalled required peer", func(t *testing.T) {
		graph, project, evidence := peerFixture(map[string]string{"react": "^18.0.0"}, nil)
		found := recommendFixture(graph, project, evidence)
		if found.Status == candidateFound || len(found.Evaluated) < 2 || !slices.Contains(found.Evaluated[1].Held, "peer_context_unbound") {
			t.Fatalf("missing peer did not hold the plan: %+v", found)
		}
	})
	// An npm graph keeps an uninstalled optional peer as an excluded edge. That edge records an
	// absence, so a release explanation that keeps the peer optional still clears the upgrade.
	t.Run("excluded optional peer edge clears", func(t *testing.T) {
		graph, project, evidence := peerFixture(map[string]string{"react": "^18.0.0"}, []string{"react"})
		graph.Edges = append(graph.Edges, Edge{From: "owner", Name: "react", Kind: "peer", Range: "^18.0.0",
			Reason: "optional_peer_absent", ExcludedBy: "npm-optional-peer"})
		var parents []CandidateResult
		for _, a := range evaluateFixture(graph, project, evidence).Assessments {
			for _, r := range a.Results {
				if r.Action == parentUpgrade {
					parents = append(parents, r)
				}
			}
		}
		if len(parents) == 0 {
			t.Fatal("no parent upgrade evaluated")
		}
		for _, r := range parents {
			if r.Status != candidateFound {
				t.Errorf("parent upgrade %s (%s), want candidate-found", r.Status, r.Reason)
			}
		}
	})
	// A locked peer edge the install excludes cannot supply the peer, so the changed route is held.
	t.Run("excluded peer edge is a changed route", func(t *testing.T) {
		graph, project, evidence := peerFixture(map[string]string{"react": "^18.0.0"}, nil)
		graph.Nodes["react"] = Node{Location: "react", Name: "react", Version: "18.2.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{From: "owner", To: "react", Name: "react", Kind: "peer", Range: "^18.0.0", ExcludedBy: "platform"})
		policy := fixturePolicy()
		policy.Match = caretMatch
		copies := Assess(graph, project, "all", nil, policy.Match)
		found := (*EvaluateRecommendations(graph, project, copies, "all", evidence, policy).Recommendations)[0]
		if found.Status == candidateFound || len(found.Evaluated) < 2 || !slices.Contains(found.Evaluated[1].Held, "changed_dependency_route") {
			t.Fatalf("changed peer route was not held: %+v", found)
		}
	})
	// A peer selector widened to still admit the installed peer keeps the locked route.
	t.Run("widened peer keeps installed peer", func(t *testing.T) {
		graph, project, evidence := peerFixture(map[string]string{"react": "^18.2.0 || ^19.0.0"}, nil)
		graph.Nodes["react"] = Node{Location: "react", Name: "react", Version: "18.2.0", Public: true}
		graph.Edges = append(graph.Edges, Edge{From: "owner", To: "react", Name: "react", Kind: "peer", Range: "^18.2.0"})
		policy := fixturePolicy()
		policy.Match = caretMatch
		copies := Assess(graph, project, "all", nil, policy.Match)
		result := EvaluateRecommendations(graph, project, copies, "all", evidence, policy)
		found := (*result.Recommendations)[0]
		for _, trial := range found.Evaluated {
			if slices.Contains(trial.Held, "changed_dependency_route") {
				t.Fatalf("widened peer was treated as a changed route: %+v", found)
			}
		}
		if found.Status != candidateFound || len(found.Covered) != 2 {
			t.Fatalf("widened peer held the plan: %+v", found)
		}
	})
}

func TestComposerRelations(t *testing.T) {
	policy := composerPolicy()
	newSearch := func(locked string, installed Release) (*candidateSearch, Node) {
		node := Node{Location: "vendor/owner", Name: "acme/owner", Version: "1.0.0", Public: true}
		graph := Graph{Nodes: map[string]Node{
			node.Location:  node,
			"vendor/other": {Location: "vendor/other", Name: "acme/other", Version: locked, Public: true},
		}}
		return &candidateSearch{
			graph: indexGraph(graph), policy: &policy, match: policy.Match,
			snapshots: map[string]ReleaseSnapshot{node.Location: {Releases: map[string]Release{"1.0.0": installed}, Complete: true}},
		}, node
	}
	// A release that conflicts with a locked package version is ineligible; a clear lock is eligible.
	t.Run("conflicts", func(t *testing.T) {
		for locked, want := range map[string]string{"1.5.0": "ineligible", "2.1.0": "eligible"} {
			s, node := newSearch(locked, Release{})
			status, reason := s.eligibilityAt(node, "", Release{Conflicts: map[string]string{"acme/other": "<2.0"}})
			if status != want || (want == "ineligible") != (reason == "conflicting_dependency") {
				t.Fatalf("locked %s: %s %s", locked, status, reason)
			}
		}
	})
	// Changing the virtual packages a release provides leaves its effect on resolution unknown.
	t.Run("provides", func(t *testing.T) {
		s, node := newSearch("2.1.0", Release{Provides: []string{"psr/log-implementation"}})
		if status, reason := s.eligibilityAt(node, "", Release{Provides: []string{"psr/log-implementation", "psr/other"}}); status != unknown || reason != "virtual_dependency_changed" {
			t.Fatalf("changed provides: %s %s", status, reason)
		}
		if status, reason := s.eligibilityAt(node, "", Release{Provides: []string{"psr/log-implementation"}}); status != "eligible" || reason != "" {
			t.Fatalf("equal provides: %s %s", status, reason)
		}
	})
}

func TestRecoverPNPMSelectors(t *testing.T) {
	build := func(selector string) []Edge {
		graph := Graph{
			Nodes: map[string]Node{
				"parent": {Location: "parent", Name: "parent", Version: "1.0.0", Ecosystem: "pnpm", Public: true},
				"child":  {Location: "child", Name: "child", Version: "1.2.0", Ecosystem: "pnpm", Public: true},
			},
			Edges: []Edge{{From: "parent", To: "child", Name: "child", Kind: "prod", Reason: "unavailable_range"}},
		}
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{
			"parent": available(map[string]Release{"1.0.0": release(map[string]string{"child": selector})}),
		}}
		policy := fixturePolicy()
		return recoverPNPMSelectors(graph, evidence, &policy).Edges
	}
	// A parent's declared selector that admits the locked target restores the lock edge's range.
	t.Run("admitting selector recovered", func(t *testing.T) {
		if edges := build(">=1.0.0"); edges[0].Range != ">=1.0.0" || edges[0].Reason != "" {
			t.Fatalf("%+v", edges)
		}
	})
	// A declared selector that excludes the locked target leaves the edge unchanged.
	t.Run("excluding selector ignored", func(t *testing.T) {
		if edges := build("<1.1.0"); edges[0].Range != "" || edges[0].Reason != "unavailable_range" {
			t.Fatalf("%+v", edges)
		}
	})
}
