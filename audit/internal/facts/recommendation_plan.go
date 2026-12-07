package facts

import (
	"cmp"
	"maps"
	"slices"
	"strings"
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
		result.Eligibility, result.Reason = s.eligibilityAt(node, rootChoice.version, rootChoice.release)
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
	proposed, resolutions, reason := s.proposedEdges(changed)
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
		result.Eligibility, result.Reason = s.eligibilityAt(node, choice.version, choice.release)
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
	for _, edge := range resolutions {
		if status, reason := s.resolvedAdvisories(edge); status != clears {
			return s.holdAdvisory(result, status, reason)
		}
		result.Actions = append(result.Actions, RecommendationAction{
			Action: dependencyResolution, Package: edge.Name, Location: edge.From, Declaration: edge.Range,
		})
	}
	incomplete := false
	for _, copy := range s.members {
		selected := proposed[copy.Location]
		entry, release, outcome := s.evaluateMember(copy, selected, changed)
		if _, replaced := changed[copy.Location]; len(selected) == 0 && len(resolutions) > 0 && !replaced {
			entry, release, outcome = s.resolvedMember(copy, resolutions)
		}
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
	resolved := len(resolutions) > 0 || slices.ContainsFunc(result.Covered, func(copy RecommendationCopy) bool {
		return copy.Reason == "requires_resolution"
	})
	if resolved {
		result.RequiresResolution = true
	}
	switch {
	case len(result.Covered) > 0:
		result.Status, result.Coverage = candidateFound, "complete"
		if resolved {
			result.Coverage = "partial"
			result.Reason = fallbackReason(result.Reason, "requires_resolution")
		}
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

// resolvedMember assesses an affected copy that no evidenced route reaches once the changed
// releases are installed, while some of their dependencies are resolved afresh. A resolved
// dependency of the same package is expected at the highest stable release that every resolved
// selector admits, as npm, pnpm and Composer choose without a lock entry. Without one, the copy
// may still be reached through a resolved subtree, which the snapshot does not show.
func (s *coordinatedSearch) resolvedMember(copy Copy, resolutions []Edge) (RecommendationCopy, Release, string) {
	var selectors []Edge
	for _, edge := range resolutions {
		if name, _ := s.constraint(edge.Name, edge.Range); name == copy.Name {
			selectors = append(selectors, edge)
		}
	}
	child := s.graph.nodes[copy.Location]
	if len(selectors) == 0 {
		return s.copyEvidence(copy, selectors, "", "requires_resolution"), Release{}, unknown
	}
	// A locked copy that satisfies every resolved selector is reused: npm and pnpm keep an
	// existing copy that satisfies the range, and `composer update pkg` keeps locked versions.
	var ranges []string
	for _, edge := range selectors {
		_, selector := s.constraint(edge.Name, edge.Range)
		ranges = append(ranges, selector)
	}
	if kept, found, known := s.lockedResolution(copy.Name, ranges); !known {
		return s.copyEvidence(copy, selectors, "", "dependency_selector_unknown"), Release{}, unknown
	} else if found {
		if status, _ := s.classifyVersion(copy, kept); status != clears {
			return s.copyEvidence(copy, selectors, "", "requires_resolution"), Release{}, status
		}
		var release Release
		if child.Public {
			release = s.snapshot(child).Releases[kept]
		}
		return s.copyEvidence(copy, selectors, kept, "requires_resolution"), release, clears
	}
	if !child.Public {
		return s.copyEvidence(copy, selectors, "", "requires_resolution"), Release{}, unknown
	}
	snapshot := s.snapshot(child)
	if !snapshot.Complete {
		return s.copyEvidence(copy, selectors, "", fallbackReason(snapshot.Reason, "requires_resolution")), Release{}, unknown
	}
	versions := s.versions(snapshot)
	for i := len(versions) - 1; i >= 0; i-- {
		version := versions[i]
		if !spendVisit(&s.budget) {
			return s.copyEvidence(copy, selectors, "", "recommendation_limit"), Release{}, unknown
		}
		if !s.policy.Stable(version) {
			continue
		}
		admitted := true
		for _, edge := range selectors {
			_, selector := s.constraint(edge.Name, edge.Range)
			if match, known := s.match(version, selector); !known {
				return s.copyEvidence(copy, selectors, "", "dependency_selector_unknown"), Release{}, unknown
			} else if !match {
				admitted = false
				break
			}
		}
		if !admitted {
			continue
		}
		release := snapshot.Releases[version]
		if status, reason := s.classifyVersion(copy, version); status != clears {
			return s.copyEvidence(copy, selectors, version, reason), release, status
		}
		if eligibility, reason := s.eligibilityAt(child, version, release); eligibility != "eligible" {
			return s.copyEvidence(copy, selectors, version, reason), release, eligibilityOutcome(eligibility)
		}
		return s.copyEvidence(copy, selectors, version, "requires_resolution"), release, clears
	}
	return s.copyEvidence(copy, selectors, "", "range_excludes"), Release{}, rejected
}

func eligibilityOutcome(eligibility string) string {
	if eligibility == "ineligible" {
		return rejected
	}
	return unknown
}

// resolvedAdvisories checks the release a resolved dependency is expected at against captured
// advisory evidence: the exact version its selector pins, or the highest stable release that
// the selector admits in a locked copy's release evidence. A resolved dependency must not
// install a release that the audit already knows is affected.
func (s *coordinatedSearch) resolvedAdvisories(edge Edge) (string, string) {
	name, selector := s.constraint(edge.Name, edge.Range)
	expected := strings.TrimSpace(strings.TrimPrefix(selector, "="))
	if !s.validVersion(expected) {
		expected = ""
		if _, found, known := s.lockedResolution(name, []string{selector}); found && known {
			// The package manager keeps the locked copy, so the plan installs nothing new here.
			// An affected kept copy stays in its own remaining entry; it does not hold the plan.
			return clears, ""
		}
		for _, location := range s.graph.byName[name] {
			if expected != "" {
				break
			}
			node := s.graph.nodes[location]
			if !node.Public {
				continue
			}
			snapshot := s.snapshot(node)
			versions := s.versions(snapshot)
			for i := len(versions) - 1; i >= 0 && expected == ""; i-- {
				if match, known := s.match(versions[i], selector); known && match && s.policy.Stable(versions[i]) {
					expected = versions[i]
				}
			}
			break
		}
	}
	if expected == "" {
		return clears, ""
	}
	if status, reason := s.proposedAdvisories(Node{Name: name}, expected); status == rejected {
		return status, reason
	}
	return clears, ""
}

// lockedResolution returns the highest locked version of a package that satisfies every
// selector, which is the copy a package manager reuses instead of resolving afresh. known is
// false when a selector cannot be evaluated against a locked version.
func (s *candidateSearch) lockedResolution(name string, selectors []string) (version string, found, known bool) {
	for _, location := range s.graph.byName[name] {
		locked := s.graph.nodes[location].Version
		if !s.validVersion(locked) {
			continue
		}
		admitted := true
		for _, selector := range selectors {
			match, supported := s.match(locked, selector)
			if !supported {
				return "", false, false
			}
			if !match {
				admitted = false
				break
			}
		}
		if admitted && (!found || s.policy.Compare(version, locked) < 0) {
			version, found = locked, true
		}
	}
	return version, found, true
}
