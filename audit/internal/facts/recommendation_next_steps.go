package facts

import (
	"maps"
	"slices"
	"strings"
)

// nextStepVisits bounds the release scans of one recommendation's next-step search. It is
// local because the coordinated search budget may already be spent.
const nextStepVisits = 20000

// nextStepSkipped lists remaining-copy reasons for which no release lookup can name a step.
var nextStepSkipped = []string{
	separateControllerReason, "requires_resolution", "override_unverified", "override_removal_requires_resolution",
	"unmatched_record", "recommendation_limit", "bundle_unverified", "verified_archive", "becomes_locked_copy",
	projectedAffected,
}

// addNextSteps sets NextSteps on each remaining copy of a recommendation: the lowest eligible
// release that clears the copy and what would have to change to install it.
func (s *coordinatedSearch) addNextSteps(r *Recommendation) {
	s.useAfterGraph(r)
	defer func() { s.after, s.afterChanged = nil, nil }()
	local := nextStepVisits
	for i := range r.Remaining {
		copy := &r.Remaining[i]
		// Rule: a vendored copy is never refreshed or overridden on its own; its route is its
		// owner's, set by the vendored routes.
		if copy.Record == nil || slices.Contains(nextStepSkipped, copy.Reason) || s.vendoredAt(copy.Location) {
			continue
		}
		if steps := s.copySteps(*copy, &local); len(steps) != 0 {
			copy.NextSteps = steps
		}
	}
}

// vendoredAt reports whether the locked copy at location is vendored inside another package.
func (s *candidateSearch) vendoredAt(location string) bool {
	bundled := s.graph.nodes[location].Bundled
	return bundled != nil && *bundled
}

func (s *coordinatedSearch) copySteps(copy RecommendationCopy, local *int) []RecommendationStep {
	node, clearing, fallback, lookup := s.clearingReleases(copy, local)
	if lookup != lookupDone || len(clearing) == 0 {
		return fallback
	}
	return s.clearingSteps(node, copy, clearing, local)
}

// releaseLookup is how a search for the releases that clear a copy ended.
type releaseLookup int

const (
	// lookupDone scanned every release.
	lookupDone releaseLookup = iota
	// lookupNoEvidence had no release evidence to scan: the copy is not a public package or no
	// version policy applies.
	lookupNoEvidence
	// lookupSpent ran out of the allowance before the last release.
	lookupSpent
)

// clearingReleases lists the eligible stable releases above the copy that clear it of every
// captured advisory. With none, fallback is the upgrade-blocked or replace step to name, if any;
// the lookup says whether every release was scanned, the copy had no release evidence, or the
// allowance ran out first.
func (s *coordinatedSearch) clearingReleases(copy RecommendationCopy, local *int) (Node, []string, []RecommendationStep, releaseLookup) {
	node, ok := s.graph.nodes[copy.Location]
	if !ok || !node.Public || s.policy == nil {
		return node, nil, nil, lookupNoEvidence
	}
	node.Location = copy.Location
	snapshot := s.snapshot(node)
	versions := s.versions(snapshot)
	subject := Copy{Name: copy.Name, Location: copy.Location, Record: copy.Record, Version: copy.Version}
	var clearing []string
	var blocked *RecommendationStep
	deprecated := false
	for _, version := range versions {
		if !spendVisit(local) {
			return node, nil, nil, lookupSpent
		}
		if !s.newer(copy.Version, version) || !s.policy.Stable(version) {
			continue
		}
		if outcome, _ := s.classifyVersion(subject, version); outcome != clears {
			continue
		}
		// Rule: a named target is clear of every advisory Audit knows for the package, not only the record's.
		if status, _ := s.proposedAdvisories(node, version); status == rejected {
			continue
		}
		if eligibility, reason := s.eligibilityAt(node, version, snapshot.Releases[version]); eligibility != "eligible" {
			if reason == "deprecated" {
				// Rule: a deprecated release is never named; if only deprecated releases clear, replace the package.
				deprecated = true
				continue
			}
			if blocked == nil {
				blocked = &RecommendationStep{Action: "upgrade-blocked", Package: copy.Name, Location: copy.Location,
					Target: version, Reason: s.blockedReason(node, version, snapshot.Releases[version], reason)}
			}
			continue
		}
		clearing = append(clearing, version)
	}
	if len(clearing) == 0 {
		if blocked != nil {
			// A release clears the copy but cannot be installed as the project stands; replacing
			// the package would be the wrong advice.
			return node, nil, []RecommendationStep{*blocked}, lookupDone
		}
		if !snapshot.Complete || len(versions) == 0 {
			return node, nil, nil, lookupDone
		}
		reason := "no_clearing_release"
		if newest := snapshot.Releases[versions[len(versions)-1]]; deprecated || newest.Deprecated != nil && *newest.Deprecated {
			reason = "no_clearing_release_deprecated"
		}
		return node, nil, []RecommendationStep{{Action: "replace", Package: copy.Name, Location: copy.Location, Reason: reason}}, lookupDone
	}
	return node, clearing, nil, lookupDone
}

// clearingSteps names what would install a clearing release: a refresh when the selectors
// already admit one, else the manifest edits, parent upgrades and overrides that would.
func (s *coordinatedSearch) clearingSteps(node Node, copy RecommendationCopy, clearing []string, local *int) []RecommendationStep {
	// Rule: a verified override that admits no clearing release keeps the copy whatever its
	// declarations say, so no edit or upgrade clears it until the override changes.
	if override := node.Override; override != nil && override.Verified && !slices.ContainsFunc(clearing, func(version string) bool {
		admitted, known := s.match(version, override.Range)
		return admitted || !known
	}) {
		return []RecommendationStep{{Action: "upgrade-blocked", Package: copy.Name, Location: copy.Location, Target: clearing[0],
			Reason: "override_removal_requires_resolution"}}
	}
	// Rule: a step names the highest compatible clearing release (same major as the lowest fix),
	// since it needs no rework and carries later fixes. A refresh stays a refresh: its target is
	// the highest compatible clearing release the current selectors already admit.
	selectors := s.stepSelecting(copy.Location)
	excluding := func(target string) (manifest, parents []Edge) {
		for _, edge := range selectors {
			// A linked member's repeat of its own manifest declaration changes with that
			// declaration, which is judged itself.
			if s.memberRedeclaration(edge, selectors) {
				continue
			}
			if outcome, _ := s.checkSelector(node, target, edge, false); outcome == clears {
				continue
			}
			if edge.From == "" {
				manifest = append(manifest, edge)
			} else {
				parents = append(parents, edge)
			}
		}
		return manifest, parents
	}
	target := clearing[0]
	manifest, parents := excluding(target)
	for _, version := range slices.Backward(clearing) {
		if !s.compatible(clearing[0], version) {
			continue
		}
		if m, p := excluding(version); len(manifest) == 0 && len(parents) == 0 {
			if len(m) == 0 && len(p) == 0 {
				target = version
				break
			}
		} else {
			target, manifest, parents = version, m, p
			break
		}
	}
	if len(manifest) == 0 && len(parents) == 0 {
		release := s.snapshot(node).Releases[target]
		young, undated := s.dependencyAge(node.Location, target, release)
		if young {
			// The target needs a too young package: name the next best release, or what blocks this one.
			rest := slices.DeleteFunc(slices.Clone(clearing), func(version string) bool { return version == target })
			if len(rest) > 0 {
				steps := s.clearingSteps(node, copy, rest, local)
				if len(steps) != 1 || !strings.HasPrefix(steps[0].Reason, dependencyTooNew+":") || s.policy.Compare(steps[0].Target, target) < 0 {
					return steps
				}
			}
			// Every release is blocked: name the lowest.
			return []RecommendationStep{{Action: "upgrade-blocked", Package: copy.Name, Location: copy.Location, Target: target,
				Reason: s.blockedReason(node, target, release, dependencyTooNew)}}
		}
		// Rule: a refresh names the release the manager picks (highest stable release every selector admits) and its status.
		step := RecommendationStep{Action: "refresh", Package: copy.Name, Location: copy.Location, Target: target, Reason: "selectors_admit"}
		step.ResolvesTo, step.ResolvesStatus = s.resolvesTo(node, selectors)
		if step.ResolvesTo != "" && step.ResolvesTo != target {
			_, undated = s.dependencyAge(node.Location, step.ResolvesTo, s.snapshot(node).Releases[step.ResolvesTo])
		}
		step.UndatedDependencies = undated
		return []RecommendationStep{step}
	}
	slices.SortFunc(manifest, compareEdge)
	slices.SortFunc(parents, compareEdge)
	var steps []RecommendationStep
	if len(manifest) != 0 {
		steps = append(steps, RecommendationStep{Action: "manifest-edit", Package: copy.Name, Location: copy.Location, Target: target, Selectors: manifest})
	}
	if len(parents) != 0 {
		parentSteps := s.parentSteps(node, parents, clearing, local)
		steps = append(steps, parentSteps...)
		if s.policy.NPM {
			// Rule: an override that binds a declared name reaches only the parent selectors of the
			// copy's own name. An alias selector that no parent release admits holds the copy, so
			// only its blocked upgrade is named, as for Composer.
			bound, unbound := parents, []Edge(nil)
			if node.OverridesByEdgeName {
				bound = nil
				for _, edge := range parents {
					if edge.Name == copy.Name {
						bound = append(bound, edge)
					} else {
						unbound = append(unbound, edge)
					}
				}
			}
			if blocked := s.blockedParents(copy, target, unbound, parentSteps); len(blocked) != 0 {
				return blocked
			}
			if len(bound) != 0 {
				steps = append(steps, RecommendationStep{Action: "override", Package: copy.Name, Location: copy.Location, Target: target, Selectors: bound})
			}
		} else {
			// Rule: Composer has no override, so a parent selector that no parent release admits is a blocked upgrade.
			steps = append(steps, s.blockedParents(copy, target, parents, parentSteps)...)
		}
	}
	return steps
}

// blockedParents names an upgrade-blocked step for each parent location that has no parent-upgrade step.
func (s *coordinatedSearch) blockedParents(copy RecommendationCopy, target string, parents []Edge, upgrades []RecommendationStep) []RecommendationStep {
	var steps []RecommendationStep
	seen := map[string]bool{}
	for _, edge := range parents {
		upgraded := slices.ContainsFunc(upgrades, func(step RecommendationStep) bool { return step.Location == edge.From })
		if upgraded || seen[edge.From] {
			continue
		}
		seen[edge.From] = true
		steps = append(steps, RecommendationStep{Action: "upgrade-blocked", Package: copy.Name, Location: copy.Location, Target: target,
			Selectors: []Edge{edge}, Reason: "parent_selector_excludes:" + s.graph.nodes[edge.From].Name + " " + edge.Range})
	}
	return steps
}

// parentSteps names, per distinct parent location, the lowest eligible stable parent release
// whose declaration of the copy's package admits some clearing version.
func (s *coordinatedSearch) parentSteps(child Node, edges []Edge, clearing []string, local *int) []RecommendationStep {
	var locations []string
	byParent := make(map[string][]Edge)
	for _, edge := range edges {
		if _, seen := byParent[edge.From]; !seen {
			locations = append(locations, edge.From)
		}
		byParent[edge.From] = append(byParent[edge.From], edge)
	}
	slices.Sort(locations)
	var steps []RecommendationStep
	for _, location := range locations {
		parent, ok := s.stepNode(location)
		if !ok || !parent.Public {
			continue
		}
		snapshot := s.snapshot(parent)
		// held maps admitting parent releases that another package's selector excludes to the
		// child version installed under them, for a step one level up.
		held := map[string]string{}
		emitted := false
		for _, version := range s.versions(snapshot) {
			if !spendVisit(local) {
				return steps
			}
			if !s.newer(parent.Version, version) || !s.policy.Stable(version) {
				continue
			}
			release := snapshot.Releases[version]
			if eligibility, _ := s.eligibilityAt(parent, version, release); eligibility != "eligible" {
				continue
			}
			// Rule: a parent release that a known advisory covers is never named.
			if status, _ := s.proposedAdvisories(parent, version); status == rejected {
				continue
			}
			// Rule: a release whose declaration still admits the locked child leaves it where it is,
			// because the package manager keeps a locked version that satisfies every selector; it
			// is not a step that clears the copy.
			if s.keepsLocked(child, byParent[location], release) {
				continue
			}
			if admitted := s.admittedClearing(child, byParent[location], clearing, release); admitted != "" {
				// Rule: emit a parent-upgrade only when it is executable. Every selector selecting the
				// parent must admit the parent target (a lock refresh reaches it) or be a root
				// declaration (a manifest edit, named in Selectors). A non-root selector that excludes
				// the target would need its own override, so that release is recorded in held for a
				// step one level up and the next release is tried; the first executable one is named.
				if edits, ok := s.parentEdits(parent, version); ok {
					steps = append(steps, RecommendationStep{Action: "parent-upgrade", Package: parent.Name, Location: location,
						Current: parent.Version, Target: version, Selectors: edits, Reason: "admits_" + admitted})
					emitted = true
					break
				}
				if installed := s.expectedChild(release, child.Name); slices.Contains(clearing, installed) {
					held[version] = installed
				}
			}
		}
		// Rule: when another package pins the parent, refreshing that package can still clear
		// the copy, as an in-range refresh of an intermediate does once the plan is applied.
		if !emitted && len(held) > 0 && ancestorDepth > 1 {
			steps = append(steps, s.grandparentSteps(child, parent, held, local)...)
		}
	}
	return steps
}

// parentEdits returns the root declarations that must change to install the parent release, and
// false when a non-root selector of the parent excludes it.
func (s *coordinatedSearch) parentEdits(parent Node, version string) ([]Edge, bool) {
	var edits []Edge
	selecting := s.stepSelecting(parent.Location)
	for _, edge := range selecting {
		if s.memberRedeclaration(edge, selecting) {
			continue
		}
		if edge.From == "" {
			if outcome, _ := s.checkSelector(parent, version, edge, false); outcome != clears {
				edits = append(edits, edge)
			}
			continue
		}
		if outcome, _ := s.checkSelector(parent, version, edge, false); outcome != clears {
			return nil, false
		}
	}
	slices.SortFunc(edits, compareEdge)
	return edits, true
}

// keepsLocked reports whether the release declares the child's package for every edge from the
// parent with a selector that admits the child's locked version.
func (s *coordinatedSearch) keepsLocked(child Node, edges []Edge, release Release) bool {
	dependencies, complete := releaseDependencies(release)
	if !complete {
		return false
	}
	for _, edge := range edges {
		kept := false
		for _, dependency := range dependencies {
			if dependency.kind == "peer" || dependency.name != edge.Name {
				continue
			}
			name, selector := s.constraint(dependency.name, dependency.selector)
			if name != child.Name || strings.TrimSpace(selector) == "" {
				continue
			}
			if match, supported := s.match(child.Version, selector); supported && match {
				kept = true
			}
		}
		if !kept {
			return false
		}
	}
	return len(edges) > 0
}

// admittedClearing returns the lowest clearing version that the release's non-peer declarations
// admit for every edge from that parent, or "" when there is none.
func (s *coordinatedSearch) admittedClearing(child Node, edges []Edge, clearing []string, release Release) string {
	dependencies, complete := releaseDependencies(release)
	if !complete {
		return ""
	}
	for _, version := range clearing {
		all := true
		for _, edge := range edges {
			found := false
			for _, dependency := range dependencies {
				if dependency.kind == "peer" || dependency.name != edge.Name {
					continue
				}
				name, selector := s.constraint(dependency.name, dependency.selector)
				if name != child.Name || strings.TrimSpace(selector) == "" {
					continue
				}
				if match, supported := s.match(version, selector); supported && match {
					found = true
					break
				}
			}
			if !found {
				all = false
				break
			}
		}
		if all {
			return version
		}
	}
	return ""
}

// blockedReason names the runtime or extension a release needs when that is what blocks it, as
// in runtime_unbound:ext-xml, so the planner knows what to confirm or install.
func (s *coordinatedSearch) blockedReason(node Node, version string, release Release, reason string) string {
	if reason == "conflicting_dependency" {
		// Name the locked package the release conflicts with, as in
		// conflicting_dependency:symfony/property-info v6.4.22 (<6.4.30).
		for _, name := range slices.Sorted(maps.Keys(release.Conflicts)) {
			for _, location := range s.graph.byName[name] {
				locked := s.graph.nodes[location]
				if match, known := s.match(locked.Version, release.Conflicts[name]); known && match {
					return reason + ":" + name + " " + locked.Version + " (" + release.Conflicts[name] + ")"
				}
			}
		}
		// A locked package can conflict with this release instead, as Composer checks both ways.
		for _, location := range s.graph.conflictors[node.Name] {
			if location == node.Location {
				continue
			}
			locked := s.graph.nodes[location]
			if match, known := s.match(version, locked.Conflicts[node.Name]); known && match {
				return reason + ":" + locked.Name + " " + locked.Version + " conflicts " + node.Name + " " + locked.Conflicts[node.Name]
			}
		}
		return reason
	}
	if reason == dependencyTooNew {
		return reason + ":" + s.young[node.Location+"\x00"+version].String()
	}
	if reason == "flex_require_excludes" {
		return reason + ":" + node.FlexRequire
	}
	if reason == "release_too_new" && release.Published != "" {
		// Name the publish time, so the planner knows when the release becomes installable.
		return reason + ":" + release.Published
	}
	if reason != "runtime_unbound" && reason != "runtime_incompatible" {
		return reason
	}
	for _, runtime := range slices.Sorted(maps.Keys(release.Engines)) {
		bound := node.Environment[runtime]
		if bound == "" && reason == "runtime_unbound" {
			return reason + ":" + runtime
		}
		if bound == "" || reason != "runtime_incompatible" {
			continue
		}
		if matches, known := s.match(bound, release.Engines[runtime]); bound == "disabled" || known && !matches {
			return reason + ":" + runtime + " " + release.Engines[runtime]
		}
	}
	return reason
}
