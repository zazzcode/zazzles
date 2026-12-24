package facts

import (
	"slices"
	"time"
)

// dependencyTooNew is the reason of a release that needs a new package of which every fitting
// release is younger than the minimum release age.
const dependencyTooNew = "dependency_too_new"

// youngPasses bounds how often one controller's search starts again after a projection found a
// release with a too young dependency.
const youngPasses = 8

// youngDependency is the fitting release of a new dependency that is old enough first.
type youngDependency struct{ name, version, published string }

func (d youngDependency) String() string { return d.name + " " + d.version + " " + d.published }

// holdYoung records that a release at a location needs a dependency that is still too young. It
// reports whether that is new; from then on eligibilityAt holds the release.
func (s *candidateSearch) holdYoung(location, version string, dependency youngDependency) bool {
	key := location + "\x00" + version
	if _, held := s.young[key]; held {
		return false
	}
	if s.young == nil {
		s.young = map[string]youngDependency{}
	}
	s.young[key] = dependency
	return true
}

// ageSnapshot reads a package's releases for their age only. Unlike snapshot it adds none of the
// package's advisories to the search, so the check changes no result unless a release is too young.
func (s *candidateSearch) ageSnapshot(node Node) ReleaseSnapshot {
	if saved, ok := s.snapshots[node.Location]; ok {
		return saved
	}
	if saved, ok := s.ageSnapshots[node.Location]; ok || s.source == nil {
		return saved
	}
	snapshot := s.source.Releases(node)
	if !s.answersFromMemo() {
		if s.ageSnapshots == nil {
			s.ageSnapshots = map[string]ReleaseSnapshot{}
		}
		s.ageSnapshots[node.Location] = snapshot
	}
	return snapshot
}

// fittingAge judges the releases of a package that a selector admits. young is set when there are
// some and the package's release-age policy holds each of them; held is then the one that is old
// enough first. undated names the highest one that is not too young when its publish time is
// unknown, or the package when the selector cannot be read.
func (s *coordinatedSearch) fittingAge(node Node, snapshot ReleaseSnapshot, selector string) (held youngDependency, young bool, undated string) {
	var earliest time.Time
	for _, version := range slices.Backward(s.versions(snapshot)) {
		match, known := s.match(version, selector)
		if !known {
			return youngDependency{}, false, node.Name
		}
		if !match {
			continue
		}
		if s.lockedAt(node.Name, version) {
			return youngDependency{}, false, ""
		}
		release := snapshot.Releases[version]
		switch eligibility, _ := s.releaseAge(node, version, release); eligibility {
		case "ineligible":
			published, _ := time.Parse(time.RFC3339Nano, release.Published)
			if held.name == "" || !published.After(earliest) {
				held, earliest = youngDependency{node.Name, version, release.Published}, published
			}
		case unknown:
			return youngDependency{}, false, node.Name + " " + version
		default:
			return youngDependency{}, false, ""
		}
	}
	return held, held.name != "", ""
}

// checksNew reports whether the age of new packages is checked in the node's project. Rule: a
// project with any root override is not checked, because the override can decide which release is
// installed; the run conditions say so.
func checksNew(node Node) bool { return node.ReleaseAge != nil && !node.ReleaseAge.NewUnchecked }

// freshAge judges the age of one dependency of a release the plan installs.
func (s *coordinatedSearch) freshAge(edge Edge) (held youngDependency, young bool, undated string) {
	if s.policy == nil || !s.policy.NPM || edge.Kind == "peer" {
		return held, false, ""
	}
	name, selector := s.constraint(edge.Name, edge.Range)
	if name == "" || opaqueSelector(selector) {
		return held, false, ""
	}
	if _, kept, known := s.lockedResolution(name, []string{selector}); kept || !known {
		return held, false, ""
	}
	node, reason := s.projectionNode(name)
	if reason != "" || !checksNew(node) {
		return held, false, ""
	}
	snapshot := s.ageSnapshot(node)
	if !snapshot.Complete {
		return held, false, name
	}
	held, young, undated = s.fittingAge(node, snapshot, selector)
	return held, young && edge.Kind != "optional", undated
}

// Rule: a release whose new dependency can only be met by releases that are too young is held
// as a release that is itself too young: the package manager would refuse the install. A locked
// copy that fits is kept and has no age, and a bundled package comes with the release. npm and
// pnpm leave out an optional dependency they cannot install, so that one holds nothing. A
// dependency whose publish time is unknown is not counted as too young; it is named instead.
//
// dependencyAge checks the dependencies a release at a location declares. It holds the release
// and reports true when one of them is too young, and otherwise lists those of unknown age.
func (s *coordinatedSearch) dependencyAge(location, version string, release Release) (bool, []string) {
	deps, known := releaseDependencies(release)
	if !known || s.graph.nodes[location].Version == version {
		return false, nil // The installed release has no age.
	}
	var undated []string
	for _, dep := range deps {
		if slices.Contains(release.Bundled, dep.name) {
			continue
		}
		held, young, name := s.freshAge(Edge{Name: dep.name, Kind: dep.kind, Range: dep.selector})
		if young {
			s.holdYoung(location, version, held)
			return true, nil
		}
		if name != "" {
			undated = append(undated, name)
		}
	}
	return false, undated
}

// lockedAt reports whether a public copy of the package is locked at a version, which is then not
// installed anew.
func (s *candidateSearch) lockedAt(name, version string) bool {
	return slices.ContainsFunc(s.graph.byName[name], func(location string) bool {
		return s.graph.nodes[location].Public && s.graph.nodes[location].Version == version
	})
}

// markProjectedHolds marks the trials of releases that a projection found held as projected, as
// they are judged on that tree and a plain trial of them does not see the dependency.
func (s *coordinatedSearch) markProjectedHolds(trials []RecommendationTrial) {
	for i := range trials {
		p := s.projectionMemo[s.root.To+"\x00"+trials[i].Target]
		if p != nil && p.Stop == dependencyTooNew && !trials[i].Projected {
			remaining := len(s.members)
			trials[i].Projected, trials[i].Remaining = true, &remaining
		}
	}
}
