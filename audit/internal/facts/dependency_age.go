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
// unknown. A prerelease counts only as a release the package manager could still take.
func (s *coordinatedSearch) fittingAge(node Node, snapshot ReleaseSnapshot, selector string) (held youngDependency, young bool, undated string) {
	var earliest time.Time
	other := false
	for _, version := range slices.Backward(s.versions(snapshot)) {
		match, known := s.match(version, selector)
		if !known {
			return youngDependency{}, false, ""
		}
		if !match {
			continue
		}
		release := snapshot.Releases[version]
		eligibility := "eligible"
		if version != node.Version {
			eligibility, _ = s.releaseAge(node, version, release)
		}
		stable := s.policy.Stable(version)
		switch {
		case eligibility != "ineligible" && stable:
			if eligibility == unknown {
				undated = node.Name + " " + version
			}
			return youngDependency{}, false, undated
		case eligibility != "ineligible":
			other = true
		case stable:
			published, _ := time.Parse(time.RFC3339Nano, release.Published)
			if held.name == "" || !published.After(earliest) {
				held, earliest = youngDependency{node.Name, version, release.Published}, published
			}
		}
	}
	return held, held.name != "" && !other, ""
}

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
	if reason != "" || node.ReleaseAge == nil {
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
	if !known {
		return false, nil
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

// childUndated lists the dependencies of unknown age of a refreshed child release, for a search
// that resolves dependencies afresh.
func (s *coordinatedSearch) childUndated(location, version string, release Release) []string {
	if !s.resolve || terminalRelease(release) {
		return nil
	}
	_, undated := s.dependencyAge(location, version, release)
	return undated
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
