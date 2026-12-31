package facts

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// proposedEdges returns the selectors that reach each location after the changed releases are
// installed, and the dependencies of changed releases that the package manager must resolve
// afresh because no evidenced lock route admits them. A resolved dependency's subtree is not
// evidenced, so it is not traversed.
func (s *coordinatedSearch) proposedEdges(changed map[string]releaseChoice) (map[string][]Edge, []Edge, string) {
	return s.proposedEdgesFrom([]string{s.root.To}, changed)
}

// proposedEdgesFrom is proposedEdges started from several root locations at once: the
// consolidated plan starts from every controller its recommendations were computed for, and
// s.subtree is the union of their subtrees.
func (s *coordinatedSearch) proposedEdgesFrom(starts []string, changed map[string]releaseChoice) (map[string][]Edge, []Edge, string) {
	incoming := make(map[string][]Edge)
	var resolutions []Edge
	reached := make(map[string]bool)
	queue := slices.Clone(starts)
	avoid := make(map[string]bool, len(starts))
	for _, start := range starts {
		avoid[start] = true
	}
	for i := 0; i < len(queue); i++ {
		location := queue[i]
		if reached[location] {
			continue
		}
		reached[location] = true
		edges := s.graph.outgoing[location]
		if choice, ok := changed[location]; ok {
			var reason string
			var resolved []Edge
			edges, resolved, reason = s.releaseEdges(location, choice, changed)
			if reason != "" {
				return nil, nil, reason
			}
			resolutions = append(resolutions, resolved...)
		}
		for _, edge := range edges {
			if edge.Range == "" && edge.Reason == "unavailable_range" && s.graph.nodes[location].Ecosystem == "pnpm" {
				edge = s.pnpmLockedSelector(edge)
			}
			if !spendVisit(&s.budget) {
				return nil, nil, "recommendation_limit"
			}
			if !traversable(edge.Kind) || edge.ExcludedBy != "" || edge.To == "" {
				continue
			}
			incoming[edge.To] = append(incoming[edge.To], edge)
			queue = append(queue, edge.To)
		}
	}
	// Keep independently controlled consumers of any known reached or affected
	// location in the intersection for a shared locked copy.
	for location := range s.subtree {
		for _, edge := range s.selecting(location) {
			if !spendVisit(&s.budget) {
				return nil, nil, "recommendation_limit"
			}
			switch {
			case edge.From == "" || !s.subtree[edge.From]:
				incoming[location] = append(incoming[location], edge)
			case !reached[edge.From]:
				switch s.alternateRouteAvoiding(edge.From, avoid, &s.budget) {
				case "route_limit":
					return nil, nil, "recommendation_limit"
				case "alternate_route":
					incoming[location] = append(incoming[location], edge)
				}
			}
		}
		slices.SortFunc(incoming[location], compareEdge)
		incoming[location] = slices.CompactFunc(incoming[location], equalEdge)
	}
	return incoming, resolutions, ""
}

func (s *coordinatedSearch) releaseEdges(location string, choice releaseChoice, changed map[string]releaseChoice) ([]Edge, []Edge, string) {
	release := choice.release
	deps, known := releaseDependencies(release)
	if !known {
		return nil, nil, fallbackReason(release.DependencyReason, "release_dependencies_unknown")
	}
	bundled := make(map[string]string)
	if len(release.Bundled) > 0 {
		owner := s.graph.nodes[location]
		for _, copy := range s.members {
			if !spendVisit(&s.budget) {
				return nil, nil, "recommendation_limit"
			}
			action := parentUpgrade
			if copy.BundleOwner == location {
				action = bundleUpgrade
			}
			status, reason, _ := s.checkArchive(copy, owner, choice.version, action, bundled)
			if status != clears {
				return nil, nil, reason
			}
		}
	}
	// Rule: a release judged on its projected tree routes only through the locked copies the
	// projection reuses; the rest of its tree is the projection's package set.
	if p := s.projections[location]; p != nil && p.Target == choice.version {
		if p.Stop != "" {
			return nil, nil, p.Stop
		}
		return slices.Clone(p.Edges), nil, ""
	}
	var edges, resolutions []Edge
	for _, dep := range deps {
		if !spendVisit(&s.budget) {
			return nil, nil, "recommendation_limit"
		}
		name, selector := s.constraint(dep.name, dep.selector)
		if version := bundled[dep.name]; version != "" && name == dep.name && dep.kind != "peer" {
			if admitted, known := s.match(version, selector); !known || !admitted {
				return nil, nil, "bundle_selector_conflict"
			}
			continue
		}
		target := ""
		for _, old := range s.graph.outgoing[location] {
			if !spendVisit(&s.budget) {
				return nil, nil, "recommendation_limit"
			}
			if old.Name == dep.name && old.Kind == dep.kind && s.graph.nodes[old.To].Name == name && old.ExcludedBy == "" {
				if target != "" && target != old.To {
					return nil, nil, "ambiguous_dependency_route"
				}
				target = old.To
			}
		}
		if target != "" && !slices.ContainsFunc(s.members, func(copy Copy) bool { return copy.Location == target }) {
			node := s.graph.nodes[target]
			version := node.Version
			retained := true
			if selected, ok := changed[target]; ok {
				version = selected.version
			} else if dep.kind != "peer" {
				// The dependent supplies a peer from its own scope, so a widened peer selector keeps
				// the installed peer whenever it still admits it. An installed dependency is kept
				// only on an unchanged selector or an exact pin of the locked version.
				retained = s.retainedDependency(location, dep, name, selector) == target
			}
			if admitted, known := s.match(version, selector); !retained || !known || !admitted {
				target = ""
			}
		}
		if target == "" && dep.kind == "peer" {
			target = s.movedPeer(name, selector, changed)
		}
		if target == "" && dep.kind == "peer" && slices.Contains(release.OptionalPeers, dep.name) {
			// An optional peer that the project does not install constrains nothing, but one the
			// dependent resolves to an installed copy must still admit it.
			if reason := s.installedPeerConflict(location, dep.name, selector); reason != "" {
				return nil, nil, reason
			}
			continue
		}
		if target == "" {
			// A peer is not installed by its dependent, so a changed peer route stays unverified.
			if !s.resolve && !s.resolveAt[location] || dep.kind == "peer" || name == "" || selector == "" {
				return nil, nil, "changed_dependency_route"
			}
			resolutions = append(resolutions, Edge{From: location, Name: dep.name, Kind: dep.kind, Range: dep.selector})
			continue
		}
		edge := Edge{From: location, To: target, Name: dep.name, Kind: dep.kind, Range: dep.selector}
		for _, previous := range s.graph.outgoing[location] {
			if previous.To == target && previous.Name == dep.name && previous.Kind == dep.kind {
				edge.Group, edge.Workspace = previous.Group, previous.Workspace
				break
			}
		}
		edges = append(edges, edge)
	}
	return edges, resolutions, ""
}

// movedPeer is the moved joint controller that provides a peer: one of that name whose moved
// release admits the selector, or "".
func (s *coordinatedSearch) movedPeer(name, selector string, changed map[string]releaseChoice) string {
	for _, location := range slices.Sorted(maps.Keys(s.peerProviders)) {
		choice, moved := changed[location]
		if !moved || s.graph.nodes[location].Name != name {
			continue
		}
		if match, known := s.match(choice.version, selector); known && match {
			return location
		}
	}
	return ""
}

func (s *coordinatedSearch) evaluateMember(copy Copy, selectors []Edge, changed map[string]releaseChoice) (RecommendationCopy, Release, string) {
	makeResult := func(target, reason, outcome string, release Release) (RecommendationCopy, Release, string) {
		return s.copyEvidence(copy, selectors, target, reason), release, outcome
	}
	if choice, ok := changed[copy.Location]; ok {
		status, reason := s.classifyVersion(copy, choice.version)
		if status == clears {
			reason = "clearing_controller_release"
		}
		return makeResult(choice.version, reason, status, choice.release)
	}
	child := s.graph.nodes[copy.Location]
	if child.Override != nil && !child.Override.Verified {
		return makeResult("", "override_unverified", unknown, Release{})
	}
	if len(selectors) == 0 {
		return makeResult("", "route_removed", clears, Release{})
	}
	if !child.Public {
		return makeResult("", "registry_ineligible", unknown, Release{})
	}
	snapshot := s.snapshot(child)
	reason := snapshot.Reason
	incomplete := !snapshot.Complete
	for _, version := range s.versions(snapshot) {
		if !spendVisit(&s.budget) {
			return makeResult("", "recommendation_limit", unknown, Release{})
		}
		if !s.newer(child.Version, version) || !s.policy.Stable(version) {
			continue
		}
		release := snapshot.Releases[version]
		if err := s.admitted(child, version, selectors); err != "" {
			incomplete = incomplete || err != "range_excludes"
			reason = fallbackReason(reason, err)
			continue
		}
		status, detail := s.classifyVersion(copy, version)
		if status != clears {
			incomplete = incomplete || status == unknown
			reason = fallbackReason(reason, detail)
			continue
		}
		if eligibility, detail := s.eligibilityAt(child, version, release); eligibility != "eligible" {
			incomplete = incomplete || eligibility == unknown
			reason = fallbackReason(reason, detail)
			continue
		}
		// The refreshed child must not introduce an unassessed path to
		// another affected copy.
		if s.resolve && !terminalRelease(release) {
			if young, _ := s.dependencyAge(copy.Location, version, release); young {
				reason = fallbackReason(reason, dependencyTooNew)
				continue
			}
		}
		if !terminalRelease(release) && !s.resolvedChild(release) {
			reason, incomplete = "child_routes_unverified", true
			continue
		}
		if reason := s.overrideChange(child, version); reason != "" {
			if reason == "override_removal_requires_resolution" && len(changed) == 0 {
				reason = "override_unverified"
			}
			return makeResult(version, reason, unknown, release)
		}
		if !terminalRelease(release) {
			return makeResult(version, "requires_resolution", clears, release)
		}
		return makeResult(version, "requires_child_resolution", clears, release)
	}
	outcome := rejected
	if incomplete {
		outcome = unknown
	}
	// Rule: once a changed release selects the package anew, the package manager reuses a
	// locked copy that satisfies every selector. When that copy is still affected, the record
	// becomes that copy, whose own entry carries the next steps.
	if outcome == rejected && slices.ContainsFunc(selectors, func(edge Edge) bool { _, moved := changed[edge.From]; return moved }) {
		if location := s.reusedCopy(copy, selectors); location != "" {
			entry := s.copyEvidence(copy, selectors, s.graph.nodes[location].Version, "becomes_locked_copy")
			entry.Becomes = location
			return entry, Release{}, rejected
		}
	}
	return makeResult("", fallbackReason(reason, "no_clearing_child_release"), outcome, Release{})
}

// reusedCopy returns the other locked location the package manager reuses for the selectors,
// when it is still affected, or "".
func (s *coordinatedSearch) reusedCopy(copy Copy, selectors []Edge) string {
	ranges := make([]string, 0, len(selectors))
	for _, edge := range selectors {
		_, selector := s.constraint(edge.Name, edge.Range)
		if strings.TrimSpace(selector) == "" {
			return ""
		}
		ranges = append(ranges, selector)
	}
	version, found, known := s.lockedResolution(copy.Name, ranges)
	if !found || !known || version == copy.Version {
		return ""
	}
	if status, _ := s.classifyVersion(copy, version); status != rejected {
		return ""
	}
	for _, location := range s.graph.byName[copy.Name] {
		if location != copy.Location && s.graph.nodes[location].Version == version {
			return location
		}
	}
	return ""
}

func (s *coordinatedSearch) admitted(node Node, version string, edges []Edge) string {
	for _, edge := range edges {
		if !spendVisit(&s.budget) {
			return "recommendation_limit"
		}
		if status, reason := s.checkSelector(node, version, edge, false); status != clears {
			return reason
		}
	}
	return ""
}

// RuntimeEligibility checks all release runtime or Composer platform selectors against their
// bound values. Candidate selection and runtime prerequisite linking use the same matcher.
func RuntimeEligibility(environment, requires map[string]string, match func(string, string) (bool, bool)) (string, string) {
	for _, runtime := range slices.Sorted(maps.Keys(requires)) {
		version := environment[runtime]
		switch version {
		case "":
			return unknown, "runtime_unbound"
		case "disabled":
			return "ineligible", "runtime_incompatible"
		}
		if matches, known := match(version, requires[runtime]); !known {
			return unknown, "runtime_selector_unknown"
		} else if !matches {
			return "ineligible", "runtime_incompatible"
		}
	}
	return "eligible", ""
}

// Rule: a deprecated npm release is never a new target; the installed release stays assessable.
// Packagist's abandoned flag covers every release of a package, so it does not hold an upgrade.
func (s *candidateSearch) neverTarget(release Release) bool {
	return (s.policy == nil || s.policy.NPM) && release.Deprecated != nil && *release.Deprecated
}

// eligibility assesses a release without knowing its version, so it cannot apply the conflicts
// that locked Composer packages declare against the candidate version. Callers that know the
// version use eligibilityAt.
func (s *candidateSearch) eligibilityAt(node Node, version string, release Release) (string, string) {
	return s.eligibility(node, version, release, true)
}

// eligibility is eligibilityAt. Without beside, the conflicts between the release and the installed
// versions are left out, for a caller that judges the release beside other versions.
func (s *candidateSearch) eligibility(node Node, version string, release Release, beside bool) (string, string) {
	if release.Ineligible != "" {
		return "ineligible", release.Ineligible
	}
	if release.EligibilityUnknown != "" {
		return unknown, release.EligibilityUnknown
	}
	if version != "" && version != node.Version {
		if s.neverTarget(release) {
			return "ineligible", "deprecated"
		}
		// Rule: the package manager's minimum release age holds releases published too recently.
		if eligibility, reason := s.releaseAge(node, version, release); eligibility != "eligible" {
			return eligibility, reason
		}
		if _, held := s.young[node.Location+"\x00"+version]; held {
			return "ineligible", dependencyTooNew
		}
	}
	if beside {
		if eligibility, reason := s.composerConflicts(node, version, release); eligibility != "eligible" {
			return eligibility, reason
		}
	}
	if eligibility, reason := s.composerVirtual(node, release); eligibility != "eligible" {
		return eligibility, reason
	}
	// Rule: Symfony Flex filters symfony/* packages to `extra.symfony.require`, so a release
	// outside it cannot install where the locked copy already satisfies it.
	if node.FlexRequire != "" {
		if locked, known := s.match(node.Version, node.FlexRequire); known && locked {
			if admitted, known := s.match(version, node.FlexRequire); !known {
				return unknown, "flex_require_unknown"
			} else if !admitted {
				return "ineligible", "flex_require_excludes"
			}
		}
	}
	if eligibility, reason := RuntimeEligibility(node.Environment, s.newNeeds(node, release), s.match); eligibility != "eligible" {
		return eligibility, reason
	}
	for _, peer := range slices.Sorted(maps.Keys(release.PeerDependencies)) {
		var peerVersion string
		for _, edge := range s.graph.outgoing[node.Location] {
			if edge.Kind == "peer" && edge.Name == peer && !strings.Contains(edge.To, "patch_hash=") {
				locked := s.graph.nodes[edge.To].Version
				if peerVersion != "" && peerVersion != locked {
					return unknown, "peer_context_unbound"
				}
				peerVersion = locked
			}
		}
		if peerVersion == "" && slices.Contains(release.OptionalPeers, peer) {
			// An optional peer the application does not install places no requirement, but one
			// the dependent resolves to an installed copy must admit it.
			if reason := s.installedPeerConflict(node.Location, peer, release.PeerDependencies[peer]); reason != "" {
				if reason == "peer_incompatible" {
					return "ineligible", reason
				}
				return unknown, reason
			}
			continue
		}
		matches, known := s.match(peerVersion, release.PeerDependencies[peer])
		if !known || peerVersion == "" {
			return unknown, "peer_context_unbound"
		}
		if !matches {
			return "ineligible", "peer_incompatible"
		}
	}
	return "eligible", ""
}

// pnpmLockedSelector recovers the range of a pnpm lock edge whose snapshot records only the
// resolved version. The range comes from the parent's exact installed release metadata, and is
// kept only when it admits the locked target. It reads only the evidence source, so raw replay
// recovers the same ranges.
func (s *candidateSearch) pnpmLockedSelector(edge Edge) Edge {
	parent := s.graph.nodes[edge.From]
	if !parent.Public {
		return edge
	}
	release, ok := s.snapshot(parent).Releases[parent.Version]
	if !ok {
		return edge
	}
	deps, known := releaseDependencies(release)
	if !known {
		return edge
	}
	for _, dep := range deps {
		if dep.name != edge.Name || dep.kind != edge.Kind {
			continue
		}
		name, selector := s.constraint(dep.name, dep.selector)
		target := s.graph.nodes[edge.To]
		if match, valid := s.match(target.Version, selector); valid && match && name == target.Name {
			edge.Range, edge.Reason = dep.selector, ""
		}
	}
	return edge
}

// installedPeerConflict checks an optional peer that a release adds against the copy the
// dependent resolves to. npm resolves a peer from the nearest enclosing node_modules; pnpm and
// Yarn locations carry no path, so any locked copy of the name is used and differing versions are
// ambiguous. It returns "" when no copy is installed or the copy satisfies the selector.
func (s *candidateSearch) installedPeerConflict(dependent, peer, selector string) string {
	var found []string
	if model.KeyedLayout(s.graph.nodes[dependent].Ecosystem) {
		for _, location := range s.graph.byName[peer] {
			found = append(found, s.graph.nodes[location].Version)
		}
	} else {
		dir := dependent
		for {
			candidate := "node_modules/" + peer
			if dir != "" {
				candidate = dir + "/" + candidate
			}
			if node, ok := s.graph.nodes[candidate]; ok && node.Name == peer {
				found = append(found, node.Version)
				break
			}
			if dir == "" {
				break
			}
			if cut := strings.LastIndex(dir, "/node_modules/"); cut >= 0 {
				dir = dir[:cut]
			} else {
				dir = ""
			}
		}
	}
	if len(found) == 0 {
		return ""
	}
	for _, version := range found[1:] {
		if version != found[0] {
			return "peer_context_unbound"
		}
	}
	match, known := s.match(found[0], selector)
	switch {
	case !known || found[0] == "":
		return "peer_context_unbound"
	case !match:
		return "peer_incompatible"
	}
	return ""
}

// resolvedChild reports whether, in a search that lets the package manager resolve
// dependencies afresh, a refreshed child release with dependencies may be installed: none of
// its dependencies is expected at a release that captured advisories mark as affected.
func (s *coordinatedSearch) resolvedChild(release Release) bool {
	deps, known := releaseDependencies(release)
	if !s.resolve || !known || len(release.Bundled) > 0 {
		return false
	}
	for _, dep := range deps {
		if dep.kind == "peer" {
			continue
		}
		edge := Edge{Name: dep.name, Kind: dep.kind, Range: dep.selector}
		if status, _ := s.resolvedAdvisories(edge); status != clears {
			return false
		}
		if s.verifyFresh && !s.freshDependencyClear(edge) {
			return false
		}
	}
	return true
}

// freshDependencyClear reports whether a dependency of a refreshed child is kept at a locked
// copy or, when no locked copy serves it, resolves to a release whose document and advisories
// were read and which no known advisory covers. A missing document is not clear.
func (s *coordinatedSearch) freshDependencyClear(edge Edge) bool {
	name, selector := s.constraint(edge.Name, edge.Range)
	if _, found, known := s.lockedResolution(name, []string{selector}); !known {
		return false
	} else if found {
		return true
	}
	version, _, ok := s.expectedVersion(name, selector)
	if !ok {
		return false
	}
	status, _ := s.proposedAdvisories(Node{Name: name}, version)
	return status == clears
}

// newNeeds are the runtime requirements of a release without those that the installed release has in the
// same words and that the project states no version for, such as a PHP extension. A package manager that
// refuses a lockfile whose requirements are not met shows that the project meets them today, so they do
// not hold the release. npm, pnpm and Yarn can install such a release, so there they still do. The
// runtime itself stays: the plan has its own answer for a project that does not state its version.
func (s *candidateSearch) newNeeds(node Node, release Release) map[string]string {
	if s.policy == nil || s.policy.NPM {
		return release.Engines
	}
	// Its version is stated under more than one name, such as python_full_version or php-64bit.
	runtime := model.RuntimeOfEcosystem(model.ProjectEcosystem(node.Ecosystem))
	needs := maps.Clone(release.Engines)
	for name, text := range release.Engines {
		if node.Environment[name] != "" || strings.HasPrefix(name, runtime) {
			continue
		}
		if today, known := s.snapshot(node).Releases[node.Version].Engines[name]; known && today == text {
			delete(needs, name)
		}
	}
	return needs
}

// composerConflicts holds a Packagist release that conflicts with a locked package version, and
// a release that a locked package's own `conflict` entry refuses. version is empty when the
// caller does not know it.
func (s *candidateSearch) composerConflicts(node Node, version string, release Release) (string, string) {
	for _, name := range slices.Sorted(maps.Keys(release.Conflicts)) {
		for _, location := range s.graph.byName[name] {
			locked := s.graph.nodes[location]
			match, known := s.match(locked.Version, release.Conflicts[name])
			if !known {
				return unknown, "conflict_selector_unknown"
			}
			if match {
				return "ineligible", "conflicting_dependency"
			}
		}
	}
	if version != "" {
		for _, location := range s.graph.conflictors[node.Name] {
			if location == node.Location {
				continue
			}
			match, known := s.match(version, s.graph.nodes[location].Conflicts[node.Name])
			if !known {
				return unknown, "conflict_selector_unknown"
			}
			if match {
				return "ineligible", "conflicting_dependency"
			}
		}
	}
	return "eligible", ""
}

// composerVirtual holds a Packagist release that changes the virtual or replaced packages its
// installed release declares, since that changes how Composer resolves the rest of the project.
func (s *candidateSearch) composerVirtual(node Node, release Release) (string, string) {
	if len(release.Provides) == 0 && len(release.Replaces) == 0 {
		return "eligible", ""
	}
	installed, found := s.snapshot(node).Releases[node.Version]
	if !found || !slices.Equal(installed.Provides, release.Provides) || !slices.Equal(installed.Replaces, release.Replaces) {
		return unknown, "virtual_dependency_changed"
	}
	return "eligible", ""
}
