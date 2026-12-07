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
	"separate_controller", "requires_resolution", "override_unverified", "override_removal_requires_resolution",
	"unmatched_record", "recommendation_limit", "bundle_unverified", "verified_archive",
}

// addNextSteps sets NextSteps on each remaining copy of a recommendation: the lowest eligible
// release that clears the copy and what would have to change to install it.
func (s *coordinatedSearch) addNextSteps(r *Recommendation) {
	local := nextStepVisits
	for i := range r.Remaining {
		copy := &r.Remaining[i]
		if copy.Record == nil || slices.Contains(nextStepSkipped, copy.Reason) {
			continue
		}
		if steps := s.copySteps(*copy, &local); len(steps) != 0 {
			copy.NextSteps = steps
		}
	}
}

func (s *coordinatedSearch) copySteps(copy RecommendationCopy, local *int) []RecommendationStep {
	node, ok := s.graph.nodes[copy.Location]
	if !ok || !node.Public || s.policy == nil {
		return nil
	}
	node.Location = copy.Location
	snapshot := s.snapshot(node)
	versions := s.versions(snapshot)
	subject := Copy{Name: copy.Name, Location: copy.Location, Record: copy.Record, Version: copy.Version}
	var clearing []string
	var blocked *RecommendationStep
	for _, version := range versions {
		if !spendVisit(local) {
			return nil
		}
		if !s.newer(copy.Version, version) || !s.policy.Stable(version) {
			continue
		}
		if outcome, _ := s.classifyVersion(subject, version); outcome != clears {
			continue
		}
		if eligibility, reason := s.eligibility(node, snapshot.Releases[version]); eligibility != "eligible" {
			if blocked == nil {
				blocked = &RecommendationStep{Action: "upgrade-blocked", Package: copy.Name, Location: copy.Location,
					Target: version, Reason: s.blockedReason(node, snapshot.Releases[version], reason)}
			}
			continue
		}
		clearing = append(clearing, version)
	}
	if len(clearing) == 0 {
		if blocked != nil {
			// A release clears the copy but cannot be installed as the project stands; replacing
			// the package would be the wrong advice.
			return []RecommendationStep{*blocked}
		}
		if !snapshot.Complete || len(versions) == 0 {
			return nil
		}
		reason := "no_clearing_release"
		if newest := snapshot.Releases[versions[len(versions)-1]]; newest.Deprecated != nil && *newest.Deprecated {
			reason = "no_clearing_release_deprecated"
		}
		return []RecommendationStep{{Action: "replace", Package: copy.Name, Location: copy.Location, Reason: reason}}
	}
	target := clearing[0]
	var manifest, parents []Edge
	for _, edge := range s.selecting(copy.Location) {
		if outcome, _ := s.checkSelector(node, target, edge, false); outcome == clears {
			continue
		}
		if edge.From == "" {
			manifest = append(manifest, edge)
		} else {
			parents = append(parents, edge)
		}
	}
	if len(manifest) == 0 && len(parents) == 0 {
		return []RecommendationStep{{Action: "refresh", Package: copy.Name, Location: copy.Location, Target: target, Reason: "selectors_admit"}}
	}
	slices.SortFunc(manifest, compareEdge)
	slices.SortFunc(parents, compareEdge)
	var steps []RecommendationStep
	if len(manifest) != 0 {
		steps = append(steps, RecommendationStep{Action: "manifest-edit", Package: copy.Name, Location: copy.Location, Target: target, Selectors: manifest})
	}
	if len(parents) != 0 {
		steps = append(steps, s.parentSteps(node, parents, clearing, local)...)
		steps = append(steps, RecommendationStep{Action: "override", Package: copy.Name, Location: copy.Location, Target: target, Selectors: parents})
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
		parent, ok := s.graph.nodes[location]
		if !ok || !parent.Public {
			continue
		}
		parent.Location = location
		snapshot := s.snapshot(parent)
		for _, version := range s.versions(snapshot) {
			if !spendVisit(local) {
				return steps
			}
			if !s.newer(parent.Version, version) || !s.policy.Stable(version) {
				continue
			}
			release := snapshot.Releases[version]
			if eligibility, _ := s.eligibility(parent, release); eligibility != "eligible" {
				continue
			}
			if admitted := s.admittedClearing(child, byParent[location], clearing, release); admitted != "" {
				steps = append(steps, RecommendationStep{Action: "parent-upgrade", Package: parent.Name, Location: location,
					Target: version, Reason: "admits_" + admitted})
				break
			}
		}
	}
	return steps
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
func (s *coordinatedSearch) blockedReason(node Node, release Release, reason string) string {
	if reason == "conflicting_dependency" {
		// Name the locked package the release conflicts with, as in
		// conflicting_dependency:symfony/property-info v6.4.22 (<6.4.30).
		for _, name := range slices.Sorted(maps.Keys(release.Conflicts)) {
			for _, location := range slices.Sorted(maps.Keys(s.graph.nodes)) {
				locked := s.graph.nodes[location]
				if match, known := s.match(locked.Version, release.Conflicts[name]); locked.Name == name && known && match {
					return reason + ":" + name + " " + locked.Version + " (" + release.Conflicts[name] + ")"
				}
			}
		}
		return reason
	}
	if reason != "runtime_unbound" && reason != "runtime_incompatible" {
		return reason
	}
	for _, runtime := range slices.Sorted(maps.Keys(release.Engines)) {
		version := node.Environment[runtime]
		if version == "" && reason == "runtime_unbound" {
			return reason + ":" + runtime
		}
		if version == "" || reason != "runtime_incompatible" {
			continue
		}
		if matches, known := s.match(version, release.Engines[runtime]); version == "disabled" || known && !matches {
			return reason + ":" + runtime + " " + release.Engines[runtime]
		}
	}
	return reason
}
