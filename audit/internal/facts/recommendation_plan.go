package facts

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func (s *coordinatedSearch) evaluatePlan(changed map[string]releaseChoice) Recommendation {
	result := s.planFor(changed)
	result.changed, result.resolved = maps.Clone(changed), s.resolve
	return result
}

func (s *coordinatedSearch) planFor(changed map[string]releaseChoice) Recommendation {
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
			if reason == "range_excludes" {
				s.noteBlockers(rootChoice.version, edges)
			}
		} else if result.Reason == "peer_incompatible" {
			s.notePeerBlockers(node, rootChoice.version, rootChoice.release)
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
		result.owners = s.ownerFailure(reason)
		for _, copy := range s.members {
			result.Remaining = append(result.Remaining, s.copyEvidence(copy, s.selecting(copy.Location), "", reason))
		}
		return result
	}
	var undated []string
	young := false
	for _, location := range slices.Sorted(maps.Keys(changed)) {
		if s.projections[location] != nil {
			continue // The projection judged every package the release brings in.
		}
		tooNew, names := s.dependencyAge(location, changed[location].version, changed[location].release)
		young = young || tooNew
		undated = append(undated, names...)
	}
	if _, held := s.young[s.root.To+"\x00"+rootChoice.version]; young && held {
		// The held release is now ineligible, like one that is itself too young.
		return s.planFor(changed)
	}
	slices.Sort(undated)
	result.Actions[0].UndatedDependencies = slices.Compact(undated)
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
			UnmetPeers: s.unmetPeers(node.Name, choice.version, choice.release, changed),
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
		resolution := RecommendationAction{Action: dependencyResolution, Package: edge.Name, Location: edge.From, Declaration: edge.Range}
		if version, release, ok := s.expectedVersion(edge.Name, edge.Range); ok {
			resolution.UnmetPeers = s.unmetPeers(edge.Name, version, release, changed)
		}
		result.Actions = append(result.Actions, resolution)
	}
	incomplete := false
	for _, copy := range s.members {
		selected := proposed[copy.Location]
		entry, release, outcome := s.memberOutcome(copy, selected, resolutions, changed)
		if outcome == clears {
			result.Covered = append(result.Covered, entry)
			if entry.Target != "" && copy.Location == s.root.To && rootChoice.version == "" {
				result.Actions[0].Target = entry.Target
				s.noteResolves(&result.Actions[0], node)
				result.ReleaseEvidence = append(result.ReleaseEvidence, s.releaseEvidence(node, releaseChoice{entry.Target, release}))
			}
			if entry.Target != "" && copy.Location != s.root.To && entry.Reason != replacedByTarget {
				child := s.graph.nodes[copy.Location]
				refresh := RecommendationAction{
					Action: "child-refresh", Package: child.Name, Location: copy.Location, Current: copy.Version, Target: entry.Target, Selectors: selected,
				}
				s.noteResolves(&refresh, child)
				refresh.UnmetPeers = s.unmetPeers(child.Name, entry.Target, release, changed)
				result.Actions = append(result.Actions, refresh)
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
	result.owners = s.ownerStates(proposed, resolutions, changed)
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
	// A projected tree is a forecast: the package manager's preview remains the proof.
	resolved := len(resolutions) > 0 || s.projections[s.root.To] != nil || slices.ContainsFunc(result.Covered, func(copy RecommendationCopy) bool {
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

// memberOutcome is the one rule for whether a plan clears an affected copy: the copy's
// selectors on the graph the changed releases produce decide, unless no evidenced route reaches
// it while some dependencies are resolved afresh. planFor and the consolidated plan both use it.
func (s *coordinatedSearch) memberOutcome(copy Copy, selected, resolutions []Edge, changed map[string]releaseChoice) (RecommendationCopy, Release, string) {
	if copy.Bundled != nil && *copy.Bundled {
		return s.vendoredMember(copy, selected, resolutions, changed)
	}
	if entry, release, outcome, ok := s.projectedMember(copy, selected, resolutions, changed); ok {
		return entry, release, outcome
	}
	if _, replaced := changed[copy.Location]; len(selected) == 0 && len(resolutions) > 0 && !replaced {
		return s.resolvedMember(copy, resolutions, changed)
	}
	return s.evaluateMember(copy, selected, changed)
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
	advisories := copy.AdvisoryIDs
	if advisories == nil { // the copy was not assessed, for example because the lockfile and the manifests disagree on its scope
		advisories = []string{}
	}
	return RecommendationCopy{
		Location: copy.Location, Record: copy.Record, Name: copy.Name, Version: copy.Version,
		AdvisoryIDs: advisories, Selectors: edges, Target: target, Reason: reason,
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
func (s *coordinatedSearch) resolvedMember(copy Copy, resolutions []Edge, changed map[string]releaseChoice) (RecommendationCopy, Release, string) {
	var selectors []Edge
	for _, edge := range resolutions {
		if name, _ := s.constraint(edge.Name, edge.Range); name == copy.Name {
			selectors = append(selectors, edge)
		}
	}
	child := s.graph.nodes[copy.Location]
	if len(selectors) == 0 {
		if s.droppedByChanged(copy, changed, resolutions) {
			return s.copyEvidence(copy, selectors, "", "removed_by_target"), Release{}, clears
		}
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
		// Composer installs only an eligible release, so it skips one the platform, a conflict
		// or Flex excludes; npm and pnpm pick the highest admitted release regardless.
		if eligibility, _ := s.eligibilityAt(child, version, release); !s.policy.NPM && eligibility == "ineligible" {
			continue
		}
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

// droppedByChanged reports whether the copy leaves the install because no changed release
// declares its package any more. Every changed release's dependency metadata must be complete;
// otherwise a dropped dependency cannot be told from one that is unknown.
func (s *coordinatedSearch) droppedByChanged(copy Copy, changed map[string]releaseChoice, resolutions []Edge) bool {
	if len(changed) == 0 {
		return false
	}
	// A dependency resolved afresh brings its own subtree, which must be known not to declare
	// the copy's package.
	if declares, known := s.resolvedTreeDeclares(copy.Name, resolutions); declares || !known {
		return false
	}
	for _, location := range slices.Sorted(maps.Keys(changed)) {
		deps, known := releaseDependencies(changed[location].release)
		if !known {
			return false
		}
		for _, dep := range deps {
			if name, _ := s.constraint(dep.name, dep.selector); dep.name == copy.Name || name == copy.Name {
				return false
			}
		}
	}
	return true
}

// noteBlockers records the selectors that exclude a controller release as readable entries.
func (s *coordinatedSearch) noteBlockers(version string, edges []CandidateEdgeResult) {
	var blockers []string
	for _, result := range edges {
		if result.Result != rejected || result.Reason != "range_excludes" {
			continue
		}
		edge := result.Edge
		from := s.graph.nodes[edge.From].Name
		if from == "" {
			from = edge.Manifest
		}
		if edge.From == "" && from == "" {
			from = "root"
		}
		blockers = append(blockers, from+" → "+edge.Name+" "+edge.Range)
	}
	slices.Sort(blockers)
	blockers = slices.Compact(blockers)
	const limit = 5
	if len(blockers) > limit {
		more := len(blockers) - limit
		blockers = append(blockers[:limit], "+"+strconv.Itoa(more)+" more")
	}
	if len(blockers) == 0 {
		return
	}
	if s.blocked == nil {
		s.blocked = make(map[string][]string)
	}
	s.blocked[version] = blockers
}

// noteResolves sets the release a refresh selects when it may pick above the action's target.
func (s *coordinatedSearch) noteResolves(action *RecommendationAction, node Node) {
	if action.Target == "" || len(action.Selectors) == 0 ||
		action.Action != rangeRefresh && action.Action != "child-refresh" && action.Action != dependencyResolution {
		return
	}
	action.ResolvesTo, action.ResolvesStatus = s.resolvesTo(node, action.Selectors)
	installed := cmp.Or(action.ResolvesTo, action.Target)
	if installed != node.Version {
		_, undated := s.dependencyAge(node.Location, installed, s.snapshot(node).Releases[installed])
		action.UndatedDependencies = append(action.UndatedDependencies, undated...)
	}
}

// resolvedTreeVisits bounds the releases one removal check walks through.
const resolvedTreeVisits = 2000

// resolvedTreeDeclares walks the releases the package manager is expected to install for
// dependencies resolved afresh, each at a locked copy that satisfies its selector or else the
// highest admitted stable release, and reports whether any of them declares the package.
// known is false when a release, its metadata or a selector cannot be read.
func (s *coordinatedSearch) resolvedTreeDeclares(name string, resolutions []Edge) (declares, known bool) {
	type pending struct{ name, selector string }
	var queue []pending
	for _, edge := range resolutions {
		dependency, selector := s.constraint(edge.Name, edge.Range)
		queue = append(queue, pending{dependency, selector})
	}
	seen := map[string]bool{}
	for visits := 0; len(queue) > 0; visits++ {
		if visits == resolvedTreeVisits {
			return false, false
		}
		next := queue[0]
		queue = queue[1:]
		if next.name == name {
			return true, true
		}
		if seen[next.name+"@"+next.selector] {
			continue
		}
		seen[next.name+"@"+next.selector] = true
		release, ok := s.expectedRelease(next.name, next.selector)
		if !ok {
			return false, false
		}
		dependencies, complete := releaseDependencies(release)
		if !complete {
			return false, false
		}
		for _, dependency := range dependencies {
			if dependency.kind == "peer" {
				continue
			}
			child, selector := s.constraint(dependency.name, dependency.selector)
			queue = append(queue, pending{child, selector})
		}
	}
	return false, true
}

// expectedRelease returns the release metadata the package manager is expected to install for
// a selector: a locked copy that satisfies it, else the highest admitted stable release. An
// unlocked package is looked up on the controller's registry.
func (s *coordinatedSearch) expectedRelease(name, selector string) (Release, bool) {
	_, release, ok := s.expectedVersion(name, selector)
	return release, ok
}

// expectedVersion is expectedRelease with the version it selects.
func (s *coordinatedSearch) expectedVersion(name, selector string) (string, Release, bool) {
	return s.expectedThat(name, selector, nil)
}

// expectedThat is expectedVersion among the releases that fit, for a caller that judges them beside the versions
// of a plan and not beside those of today.
func (s *coordinatedSearch) expectedThat(name, selector string, fits func(Release) bool) (string, Release, bool) {
	node := Node{}
	for _, location := range s.graph.byName[name] {
		if candidate := s.graph.nodes[location]; candidate.Public {
			node, node.Location = candidate, location
			break
		}
	}
	if node.Name == "" {
		controller := s.graph.nodes[s.root.To]
		if !controller.Public {
			return "", Release{}, false
		}
		node = Node{Location: "resolved:" + name, Name: name, Ecosystem: controller.Ecosystem, Public: true, Environment: controller.Environment,
			ReleaseAge: controller.ReleaseAge}
	}
	snapshot := s.snapshot(node)
	if kept, found, known := s.lockedResolution(name, []string{selector}); !known {
		return "", Release{}, false
	} else if found {
		release, ok := snapshot.Releases[kept]
		return kept, release, ok
	}
	if !snapshot.Complete {
		return "", Release{}, false
	}
	versions := s.versions(snapshot)
	for i := len(versions) - 1; i >= 0; i-- {
		if !s.policy.Stable(versions[i]) {
			continue
		}
		match, known := s.match(versions[i], selector)
		if !known {
			return "", Release{}, false
		}
		if !match {
			continue
		}
		// Composer skips ineligible releases; npm and pnpm skip only those their release-age
		// policy holds, since they install a release regardless of its engines, peers or
		// deprecation.
		if s.policy.NPM {
			if versions[i] != node.Version {
				if eligibility, _ := s.releaseAge(node, versions[i], snapshot.Releases[versions[i]]); eligibility == "ineligible" {
					continue
				}
			}
		} else if eligibility, _ := s.eligibility(node, versions[i], snapshot.Releases[versions[i]], fits == nil); eligibility == "ineligible" {
			continue
		}
		if fits != nil && !fits(snapshot.Releases[versions[i]]) {
			continue
		}
		return versions[i], snapshot.Releases[versions[i]], true
	}
	return "", Release{}, false
}

// unmetPeers lists the peers of a release the plan installs, optional ones included, that an
// installed copy does not satisfy, unless the plan changes that copy. Every installed copy of
// the peer is checked, not only the one the dependent resolves, so an entry can name a copy the
// dependent would not use. pnpm installs with a warning and
// npm refuses the install, so either way the planner must resolve them.
func (s *coordinatedSearch) unmetPeers(name, version string, release Release, changed map[string]releaseChoice) []string {
	var out []string
	for _, peer := range slices.Sorted(maps.Keys(release.PeerDependencies)) {
		selector := release.PeerDependencies[peer]
		for _, location := range s.graph.byName[peer] {
			if _, moved := changed[location]; moved {
				continue
			}
			installed := s.graph.nodes[location].Version
			if match, known := s.match(installed, selector); known && !match {
				out = append(out, name+" "+version+" → "+peer+" "+selector+" (installed "+installed+")")
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// notePeerBlockers records the installed peers a controller release does not admit, as in
// "eslint-config-next → eslint >=9.0.0 (peer; installed 8.48.0)".
func (s *coordinatedSearch) notePeerBlockers(node Node, version string, release Release) {
	var blockers []string
	for _, peer := range slices.Sorted(maps.Keys(release.PeerDependencies)) {
		selector := release.PeerDependencies[peer]
		for _, location := range s.graph.byName[peer] {
			installed := s.graph.nodes[location].Version
			if match, known := s.match(installed, selector); known && !match {
				blockers = append(blockers, node.Name+" → "+peer+" "+selector+" (peer; installed "+installed+")")
			}
		}
	}
	slices.Sort(blockers)
	blockers = slices.Compact(blockers)
	if len(blockers) > 5 {
		blockers = append(blockers[:5], "+"+strconv.Itoa(len(blockers)-5)+" more")
	}
	if len(blockers) == 0 {
		return
	}
	if s.blocked == nil {
		s.blocked = make(map[string][]string)
	}
	s.blocked[version] = blockers
}
