package facts

import (
	"maps"
	"slices"
	"strings"
)

func (s *coordinatedSearch) proposedEdges(changed map[string]releaseChoice) (map[string][]Edge, string) {
	incoming := make(map[string][]Edge)
	reached := make(map[string]bool)
	queue := []string{s.root.To}
	for i := 0; i < len(queue); i++ {
		location := queue[i]
		if reached[location] {
			continue
		}
		reached[location] = true
		edges := s.graph.outgoing[location]
		if choice, ok := changed[location]; ok {
			var reason string
			edges, reason = s.releaseEdges(location, choice, changed)
			if reason != "" {
				return nil, reason
			}
		}
		for _, edge := range edges {
			if edge.Range == "" && edge.Reason == "unavailable_range" && s.graph.nodes[location].Ecosystem == "pnpm" {
				edge = s.pnpmLockedSelector(edge)
			}
			if !spendVisit(&s.budget) {
				return nil, "recommendation_limit"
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
				return nil, "recommendation_limit"
			}
			switch {
			case edge.From == "" || !s.subtree[edge.From]:
				incoming[location] = append(incoming[location], edge)
			case !reached[edge.From]:
				switch s.alternateRoute(edge.From, s.root.To, &s.budget) {
				case "route_limit":
					return nil, "recommendation_limit"
				case "alternate_route":
					incoming[location] = append(incoming[location], edge)
				}
			}
		}
		slices.SortFunc(incoming[location], compareEdge)
		incoming[location] = slices.CompactFunc(incoming[location], equalEdge)
	}
	return incoming, ""
}

func (s *coordinatedSearch) releaseEdges(location string, choice releaseChoice, changed map[string]releaseChoice) ([]Edge, string) {
	release := choice.release
	deps, known := releaseDependencies(release)
	if !known {
		return nil, fallbackReason(release.DependencyReason, "release_dependencies_unknown")
	}
	bundled := make(map[string]string)
	if len(release.Bundled) > 0 {
		owner := s.graph.nodes[location]
		for _, copy := range s.members {
			if !spendVisit(&s.budget) {
				return nil, "recommendation_limit"
			}
			action := parentUpgrade
			if copy.BundleOwner == location {
				action = bundleUpgrade
			}
			status, reason, _ := s.checkArchive(copy, owner, choice.version, action, bundled)
			if status != clears {
				return nil, reason
			}
		}
	}
	if len(release.Overrides) > 0 {
		return nil, "override_unverified"
	}
	var edges []Edge
	for _, dep := range deps {
		if !spendVisit(&s.budget) {
			return nil, "recommendation_limit"
		}
		name, selector := s.constraint(dep.name, dep.selector)
		if version := bundled[dep.name]; version != "" && name == dep.name && dep.kind != "peer" {
			if admitted, known := s.match(version, selector); !known || !admitted {
				return nil, "bundle_selector_conflict"
			}
			continue
		}
		target := ""
		for _, old := range s.graph.outgoing[location] {
			if !spendVisit(&s.budget) {
				return nil, "recommendation_limit"
			}
			if old.Name == dep.name && old.Kind == dep.kind && s.graph.nodes[old.To].Name == name && old.ExcludedBy == "" {
				if target != "" && target != old.To {
					return nil, "ambiguous_dependency_route"
				}
				target = old.To
			}
		}
		if target == "" {
			return nil, "changed_dependency_route"
		}
		if !slices.ContainsFunc(s.members, func(copy Copy) bool { return copy.Location == target }) {
			node := s.graph.nodes[target]
			version := node.Version
			if selected, ok := changed[target]; ok {
				version = selected.version
			} else if s.retainedDependency(location, dep, name, selector) != target {
				return nil, "changed_dependency_route"
			}
			if admitted, known := s.match(version, selector); !known || !admitted {
				return nil, "changed_dependency_route"
			}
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
	return edges, ""
}

func (s *coordinatedSearch) evaluateMember(copy Copy, selectors []Edge, changed map[string]releaseChoice) (RecommendationCopy, Release, string) {
	makeResult := func(target, reason, outcome string, release Release) (RecommendationCopy, Release, string) {
		return s.copyEvidence(copy, selectors, target, reason), release, outcome
	}
	if copy.Bundled != nil && *copy.Bundled {
		if owner, ok := changed[copy.BundleOwner]; ok {
			result, reason, _ := s.checkArchive(copy, s.graph.nodes[copy.BundleOwner], owner.version, bundleUpgrade, make(map[string]string))
			if result == clears {
				reason = "verified_archive"
			}
			return makeResult("", reason, result, Release{})
		}
		return makeResult("", "bundle_unverified", unknown, Release{})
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
		if eligibility, detail := s.eligibility(child, release); eligibility != "eligible" {
			incomplete = incomplete || eligibility == unknown
			reason = fallbackReason(reason, detail)
			continue
		}
		// The refreshed child must not introduce an unassessed path to
		// another affected copy.
		if !terminalRelease(release) {
			reason, incomplete = "child_routes_unverified", true
			continue
		}
		if reason := s.overrideChange(child, version); reason != "" {
			if reason == "override_removal_requires_resolution" && len(changed) == 0 {
				reason = "override_unverified"
			}
			return makeResult(version, reason, unknown, release)
		}
		return makeResult(version, "requires_child_resolution", clears, release)
	}
	outcome := rejected
	if incomplete {
		outcome = unknown
	}
	return makeResult("", fallbackReason(reason, "no_clearing_child_release"), outcome, Release{})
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

func (s *candidateSearch) eligibility(node Node, release Release) (string, string) {
	if release.Ineligible != "" {
		return "ineligible", release.Ineligible
	}
	if release.EligibilityUnknown != "" {
		return unknown, release.EligibilityUnknown
	}
	for _, runtime := range slices.Sorted(maps.Keys(release.Engines)) {
		version := node.Environment[runtime]
		if version == "" {
			return unknown, "runtime_unbound"
		}
		if version == "disabled" {
			return "ineligible", "runtime_incompatible"
		}
		matches, known := s.match(version, release.Engines[runtime])
		if !known {
			return unknown, "runtime_selector_unknown"
		}
		if !matches {
			return "ineligible", "runtime_incompatible"
		}
	}
	for _, peer := range slices.Sorted(maps.Keys(release.PeerDependencies)) {
		var version string
		for _, edge := range s.graph.outgoing[node.Location] {
			if edge.Kind == "peer" && edge.Name == peer && !strings.Contains(edge.To, "patch_hash=") {
				locked := s.graph.nodes[edge.To].Version
				if version != "" && version != locked {
					return unknown, "peer_context_unbound"
				}
				version = locked
			}
		}
		matches, known := s.match(version, release.PeerDependencies[peer])
		if !known || version == "" {
			return unknown, "peer_context_unbound"
		}
		if !matches {
			return "ineligible", "peer_incompatible"
		}
	}
	return "eligible", ""
}

func (s *coordinatedSearch) pnpmLockedSelector(edge Edge) Edge {
	parent := s.graph.nodes[edge.From]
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
