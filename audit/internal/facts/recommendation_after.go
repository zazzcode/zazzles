package facts

import (
	"slices"
	"strings"
)

// ancestorDepth bounds how far above a remaining copy's parent a next step looks: the parent
// and its own parent. A refresh further up is left to the planner's preview.
const ancestorDepth = 2

// useAfterGraph points the next-step search at the graph the chosen plan produces, so a step
// is named against the selectors and releases that will be installed, not the starting lock.
func (s *coordinatedSearch) useAfterGraph(r *Recommendation) {
	s.after, s.afterChanged = nil, nil
	if len(r.changed) == 0 || r.Status != candidateFound {
		return
	}
	budget, resolve, projections := s.budget, s.resolve, s.projections
	s.budget, s.resolve = nextStepVisits, r.resolved
	if r.projection != nil {
		s.projections = map[string]*Projection{s.root.To: r.projection}
	}
	if after, _, reason := s.proposedEdges(r.changed); reason == "" {
		s.after, s.afterChanged = after, r.changed
	}
	s.budget, s.resolve, s.projections = budget, resolve, projections
}

// stepSelecting returns the selectors that reach a location once the plan is applied.
func (s *coordinatedSearch) stepSelecting(location string) []Edge {
	if s.after != nil {
		if edges, ok := s.after[location]; ok {
			return edges
		}
	}
	return s.selecting(location)
}

// stepNode returns a locked node at the release the plan installs there.
func (s *coordinatedSearch) stepNode(location string) (Node, bool) {
	node, ok := s.graph.nodes[location]
	if !ok {
		return node, false
	}
	node.Location = location
	if choice, moved := s.afterChanged[location]; moved {
		node.Version = choice.version
	}
	return node, true
}

// expectedChild returns the version the package manager is expected to install for a
// release's declaration of a package: a locked copy that satisfies it, else the highest
// admitted stable release.
func (s *coordinatedSearch) expectedChild(release Release, name string) string {
	dependencies, complete := releaseDependencies(release)
	if !complete {
		return ""
	}
	for _, dependency := range dependencies {
		if dependency.kind == "peer" || dependency.name != name {
			continue
		}
		if version, _, ok := s.expectedVersion(dependency.name, dependency.selector); ok {
			return version
		}
		return ""
	}
	return ""
}

// grandparentSteps looks one level above a parent whose every admitting release is excluded by
// a selector of another package: when a single package's selectors hold the parent, a release
// of that package that the project can install, and under which the package manager installs
// an admitting parent release, clears the copy. held maps each admitting parent release to the
// child version installed under it.
func (s *coordinatedSearch) grandparentSteps(child Node, parent Node, held map[string]string, local *int) []RecommendationStep {
	owner := ""
	selecting := s.stepSelecting(parent.Location)
	for _, edge := range selecting {
		if edge.From == "" || s.memberRedeclaration(edge, selecting) {
			continue
		}
		excludes := true
		for version := range held {
			if outcome, _ := s.checkSelector(parent, version, edge, false); outcome == clears {
				excludes = false
				break
			}
		}
		if !excludes {
			continue
		}
		if owner != "" && owner != edge.From {
			// Another dependent would keep the old parent and its affected child.
			return nil
		}
		owner = edge.From
	}
	if owner == "" {
		return nil
	}
	grand, ok := s.stepNode(owner)
	if !ok || !grand.Public {
		return nil
	}
	snapshot := s.snapshot(grand)
	for _, version := range s.versions(snapshot) {
		if !spendVisit(local) {
			return nil
		}
		if !s.newer(grand.Version, version) || !s.policy.Stable(version) {
			continue
		}
		release := snapshot.Releases[version]
		if eligibility, _ := s.eligibilityAt(grand, version, release); eligibility != "eligible" {
			continue
		}
		if status, _ := s.proposedAdvisories(grand, version); status == rejected {
			continue
		}
		installed := s.expectedChild(release, parent.Name)
		childVersion, admits := held[installed]
		if !admits {
			continue
		}
		edits, ok := s.parentEdits(grand, version)
		if !ok {
			return nil
		}
		// Rule: the parent release the grandparent installs must also be admitted by the parent's
		// other selectors; a root declaration that excludes it is edited, a non-root one makes the
		// step unexecutable.
		parentEdits, ok := s.otherSelectorEdits(parent, installed, owner)
		if !ok {
			return nil
		}
		edits = append(edits, parentEdits...)
		return []RecommendationStep{{Action: "parent-upgrade", Package: grand.Name, Location: owner, Current: grand.Version,
			Target: version, Selectors: edits, Reason: "admits_" + parent.Name + " " + installed,
			Through: []string{parent.Name + " " + installed, child.Name + " " + childVersion}}}
	}
	return nil
}

// otherSelectorEdits checks the selectors of parent other than owner's against version: root
// declarations that exclude it are returned for editing, and a non-root one that excludes it
// returns false.
func (s *coordinatedSearch) otherSelectorEdits(parent Node, version, owner string) ([]Edge, bool) {
	var edits []Edge
	selecting := s.stepSelecting(parent.Location)
	for _, edge := range selecting {
		if edge.From == owner && owner != "" || s.memberRedeclaration(edge, selecting) {
			continue
		}
		if outcome, _ := s.checkSelector(parent, version, edge, false); outcome != clears {
			if edge.From != "" {
				return nil, false
			}
			edits = append(edits, edge)
		}
	}
	return edits, true
}

// refactorChange reports whether a change of the given size crosses a major, or a minor below
// 1.0, in any ecosystem's version scheme.
func refactorChange(size, current string) bool {
	if size == "major" {
		return true
	}
	if size != "minor" {
		return false
	}
	major, _, _ := strings.Cut(strings.TrimLeft(current, "vV"), ".")
	return major == "0"
}

// LeavesLine reports whether a change of the given size, from the current version, leaves its
// line. It is asked only where an ecosystem's versions state one. A size that is not known gives
// no answer, so a caller asks for that first.
func LeavesLine(size, current string) bool { return refactorChange(size, current) }

// SelectorRange gives the package that a saved selector of name asks for and the range that it
// accepts: an alias names both, and a plain range is about name itself. Both are empty for an alias
// that cannot be read.
func SelectorRange(name, selector string) (actual, constraint string) {
	return registryConstraint(name, selector)
}

// annotateChanges sets each action's and step's change size, and marks the changes that need
// a refactor specification: a change of an application declaration, an override or a parent
// upgrade that crosses a major (or a 0.x minor). A child moved inside its parent's own range
// is part of the parent's change.
func (s *coordinatedSearch) annotateChanges(r *Recommendation) {
	// The plan keeps only actions with a target, so the controller's action also lists every
	// unmet peer its plan brings in.
	if len(r.Actions) > 0 {
		var peers []string
		for _, action := range r.Actions {
			peers = append(peers, action.UnmetPeers...)
		}
		slices.Sort(peers)
		r.Actions[0].UnmetPeers = slices.Compact(peers)
	}
	for i := range r.Actions {
		action := &r.Actions[i]
		if action.Current == "" || action.Target == "" {
			continue
		}
		action.ChangeSize = s.changeSize(action.Current, action.Target)
		declared := i == 0 && action.Action != rangeRefresh
		action.RefactorRequired = declared && refactorChange(action.ChangeSize, action.Current)
	}
	for i := range r.Remaining {
		for j := range r.Remaining[i].NextSteps {
			step := &r.Remaining[i].NextSteps[j]
			if step.Current == "" {
				step.Current = r.Remaining[i].Version
			}
			if step.Target == "" || step.Current == "" {
				continue
			}
			step.ChangeSize = s.changeSize(step.Current, step.Target)
			step.RefactorRequired = refactorChange(step.ChangeSize, step.Current) &&
				slices.Contains([]string{"manifest-edit", "parent-upgrade", "override", "upgrade-blocked"}, step.Action)
		}
	}
}
