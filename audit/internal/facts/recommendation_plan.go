package facts

import (
	"cmp"
	"maps"
	"slices"
)

func (s *coordinatedSearch) evaluatePlan(changed map[string]releaseChoice) Recommendation {
	result := s.base()
	node := s.graph.nodes[s.root.To]
	rootChoice := changed[s.root.To]
	action := RecommendationAction{
		Action: rangeRefresh, Package: node.Name, Location: s.root.To, Current: node.Version,
		Target: rootChoice.version, Declaration: s.root.Range, Selectors: s.selecting(s.root.To),
	}
	result.Eligibility = "eligible"
	if rootChoice.version != "" {
		action.Action = parentUpgrade
		if slices.ContainsFunc(s.members, func(copy Copy) bool { return copy.BundleOwner == s.root.To }) {
			action.Action = bundleUpgrade
		}
		if slices.ContainsFunc(s.members, func(copy Copy) bool { return copy.Location == s.root.To }) {
			action.Action = directUpgrade
		}
		outcome, reason, edit, edges := s.checkSelection(node, rootChoice.version, true)
		result.Eligibility, result.Reason = s.eligibility(node, rootChoice.release)
		if outcome != clears {
			result.Eligibility, result.Reason = eligibilityStatus(outcome), reason
		}
		action.ManifestEdit = edit
		for _, selection := range edges {
			if selection.Reason == "manifest_edit" {
				action.ManifestEdits = append(action.ManifestEdits, selection.Edge)
			}
		}
		result.ReleaseEvidence = append(result.ReleaseEvidence, s.releaseEvidence(node, rootChoice))
	}
	result.Actions = append(result.Actions, action)
	if action.Target != "" && result.Eligibility == "eligible" {
		if status, reason := s.proposedAdvisories(node, action.Target); status != clears {
			return s.holdAdvisory(result, status, reason)
		}
		if reason := s.overrideChange(node, action.Target); reason != "" {
			return s.holdOverride(result, node, reason)
		}
	}
	if result.Eligibility != "eligible" {
		for _, copy := range s.members {
			result.Remaining = append(result.Remaining, s.copyEvidence(copy, s.selecting(copy.Location), "", result.Reason))
		}
		if result.Eligibility == "ineligible" {
			result.Status = noneAvailable
		}
		return result
	}
	proposed, reason := s.proposedEdges(changed)
	if reason != "" {
		result.Reason = reason
		for _, copy := range s.members {
			result.Remaining = append(result.Remaining, s.copyEvidence(copy, s.selecting(copy.Location), "", reason))
		}
		return result
	}
	for _, location := range slices.Sorted(maps.Keys(changed)) {
		if location == s.root.To {
			continue
		}
		selected, known := proposed[location]
		if !known || len(selected) == 0 {
			result.Reason = "intermediate_route_missing"
			return result
		}
		node, choice := s.graph.nodes[location], changed[location]
		result.Eligibility, result.Reason = s.eligibility(node, choice.release)
		if result.Eligibility != "eligible" {
			return result
		}
		if result.Reason = s.admitted(node, choice.version, selected); result.Reason != "" {
			return result
		}
		result.Actions = append(result.Actions, RecommendationAction{
			Action: "intermediate-refresh", Package: node.Name, Location: location, Current: node.Version, Target: choice.version, Selectors: selected,
		})
		if status, reason := s.proposedAdvisories(node, choice.version); status != clears {
			return s.holdAdvisory(result, status, reason)
		}
		if reason := s.overrideChange(node, choice.version); reason != "" {
			return s.holdOverride(result, node, reason)
		}
		result.ReleaseEvidence = append(result.ReleaseEvidence, s.releaseEvidence(node, choice))
	}
	incomplete := false
	for _, copy := range s.members {
		selected := proposed[copy.Location]
		entry, release, outcome := s.evaluateMember(copy, selected, changed)
		if outcome == clears {
			result.Covered = append(result.Covered, entry)
			if entry.Target != "" && copy.Location == s.root.To && rootChoice.version == "" {
				result.Actions[0].Target = entry.Target
				result.ReleaseEvidence = append(result.ReleaseEvidence, s.releaseEvidence(node, releaseChoice{entry.Target, release}))
			}
			if entry.Target != "" && copy.Location != s.root.To {
				child := s.graph.nodes[copy.Location]
				result.Actions = append(result.Actions, RecommendationAction{
					Action: "child-refresh", Package: child.Name, Location: copy.Location, Current: copy.Version, Target: entry.Target, Selectors: selected,
				})
				result.ReleaseEvidence = append(result.ReleaseEvidence, s.releaseEvidence(child, releaseChoice{entry.Target, release}))
				result.ConditionalCopies++
			}
		} else {
			result.Remaining = append(result.Remaining, entry)
			if result.Reason == "" {
				result.Reason = entry.Reason
			}
			incomplete = incomplete || outcome == unknown
			if entry.Reason == "advisory_range_unknown" {
				result.AdvisoryScope = "partial"
			}
			if entry.Reason == "override_removal_requires_resolution" {
				result.Actions = append(result.Actions, removalAction(s.graph.nodes[copy.Location]))
			}
		}
		relevant := s.gaps
		if len(changed) > 0 {
			relevant = slices.DeleteFunc(slices.Clone(relevant), func(gap EdgeGap) bool {
				_, replaced := changed[gap.Edge.From]
				return replaced && gap.Reason == "unavailable_range"
			})
		}
		result.GapIDs = append(result.GapIDs, s.relevantGaps(relevant, copy.Location, &s.budget)...)
	}
	for _, copy := range s.affected {
		if s.subtree[copy.Location] || !slices.ContainsFunc(s.members, func(member Copy) bool { return member.Name == copy.Name }) {
			continue
		}
		result.Remaining = append(result.Remaining, s.copyEvidence(copy, s.selecting(copy.Location), "", "separate_controller"))
	}
	for _, copy := range s.uncertain {
		if !s.subtree[copy.Location] && !slices.ContainsFunc(s.members, func(member Copy) bool { return member.Name == copy.Name }) {
			continue
		}
		result.Remaining = append(result.Remaining, s.copyEvidence(copy, s.selecting(copy.Location), "", copy.Reason))
		incomplete = true
	}
	slices.Sort(result.GapIDs)
	result.GapIDs = slices.Compact(result.GapIDs)
	slices.SortFunc(result.Remaining, func(a, b RecommendationCopy) int { return cmp.Compare(a.Location, b.Location) })
	result.searchIncomplete = incomplete
	result.RequiresResolution = len(result.Covered) > 0 || slices.ContainsFunc(result.Actions, func(a RecommendationAction) bool { return a.Action == "remove-override" })
	switch {
	case len(result.Covered) > 0:
		result.Status, result.Coverage = candidateFound, "complete"
		if len(result.Remaining) > 0 || len(result.GapIDs) > 0 {
			result.Coverage = "partial"
			if len(result.GapIDs) > 0 {
				result.Reason = fallbackReason(result.Reason, "unresolved_edges")
			}
			if len(result.Remaining) > 0 {
				result.Reason = fallbackReason(result.Reason, result.Remaining[0].Reason)
			}
		}
	case !incomplete && len(result.GapIDs) == 0:
		result.Status, result.Coverage = noneAvailable, "complete"
	}
	return result
}

func eligibilityStatus(outcome string) string {
	switch outcome {
	case clears:
		return "eligible"
	case rejected:
		return "ineligible"
	default:
		return unknown
	}
}

func (s *coordinatedSearch) copyEvidence(copy Copy, edges []Edge, target, reason string) RecommendationCopy {
	if edges == nil {
		edges = []Edge{}
	}
	return RecommendationCopy{
		Location: copy.Location, Record: copy.Record, Name: copy.Name, Version: copy.Version,
		AdvisoryIDs: copy.AdvisoryIDs, Selectors: edges, Target: target, Reason: reason,
	}
}

func (s *coordinatedSearch) releaseEvidence(node Node, choice releaseChoice) RecommendationRelease {
	return RecommendationRelease{
		Package: node.Name, Version: choice.version, Source: choice.release.Source, Artifact: choice.release.Artifact,
		Engines: choice.release.Engines, Peers: choice.release.PeerDependencies, Deprecated: choice.release.Deprecated, Support: "unknown",
	}
}

func (s *coordinatedSearch) holdOverride(result Recommendation, node Node, reason string) Recommendation {
	result.Reason = reason
	result.Eligibility = unknown
	if reason == "override_removal_requires_resolution" {
		result.Actions = append(result.Actions, removalAction(node))
		result.RequiresResolution = true
	}
	for _, copy := range s.members {
		result.Remaining = append(result.Remaining, s.copyEvidence(copy, s.selecting(copy.Location), "", reason))
	}
	return result
}

func removalAction(node Node) RecommendationAction {
	override := node.Override
	selector := Edge{Manifest: override.Source, Name: override.Selector, Range: override.Range, Kind: "override"}
	return RecommendationAction{
		Action: "remove-override", Package: node.Name, Location: node.Location, Current: node.Version, Declaration: override.Range,
		ManifestEdit: true, ManifestEdits: []Edge{selector}, Selectors: []Edge{selector},
	}
}

func (s *candidateSearch) overrideChange(node Node, target string) string {
	if node.Override == nil {
		return ""
	}
	if !node.Override.Verified {
		return "override_unverified"
	}
	matched, known := s.match(target, node.Override.Range)
	if !known {
		return "override_unverified"
	}
	if !matched {
		return "override_removal_requires_resolution"
	}
	return ""
}

func (s *coordinatedSearch) holdAdvisory(result Recommendation, status, reason string) Recommendation {
	result.Reason = reason
	if status == unknown {
		result.AdvisoryScope = "partial"
		result.searchIncomplete = true
	} else {
		result.Status = noneAvailable
	}
	for _, copy := range s.members {
		result.Remaining = append(result.Remaining, s.copyEvidence(copy, s.selecting(copy.Location), "", reason))
	}
	return result
}
