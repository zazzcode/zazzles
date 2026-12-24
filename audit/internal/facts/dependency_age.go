package facts

import "time"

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

// onlyYoung returns the release that is old enough first when a selector admits stable releases
// of a package and the package's release-age policy holds each of them.
func (s *coordinatedSearch) onlyYoung(node Node, snapshot ReleaseSnapshot, selector string) (youngDependency, bool) {
	var first youngDependency
	var earliest time.Time
	for _, version := range s.versions(snapshot) {
		if !s.policy.Stable(version) {
			continue
		}
		if match, known := s.match(version, selector); !known {
			return youngDependency{}, false
		} else if !match {
			continue
		}
		release := snapshot.Releases[version]
		if version == node.Version {
			return youngDependency{}, false
		}
		if eligibility, _ := s.releaseAge(node, version, release); eligibility != "ineligible" {
			return youngDependency{}, false
		}
		published, _ := time.Parse(time.RFC3339Nano, release.Published)
		if first.name == "" || published.Before(earliest) {
			first, earliest = youngDependency{node.Name, version, release.Published}, published
		}
	}
	return first, first.name != ""
}

// Rule: a release whose new dependency can only be met by releases that are too young is held
// as a release that is itself too young: the package manager would refuse the install. A locked
// copy that fits is kept and has no age. npm and pnpm leave out an optional dependency they
// cannot install, so that one holds nothing. A dependency whose publish time is unknown is not
// counted as too young; it is named instead.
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
	snapshot := s.snapshot(node)
	if !snapshot.Complete {
		return held, false, ""
	}
	if version, release, ok := s.expectedVersion(name, selector); ok {
		return held, false, s.undated(node, version, release)
	}
	if edge.Kind == "optional" {
		return held, false, ""
	}
	held, young = s.onlyYoung(node, snapshot, selector)
	return held, young, ""
}

// undated names a release whose age cannot be checked because its publish time is unknown, or "".
func (s *candidateSearch) undated(node Node, version string, release Release) string {
	if eligibility, _ := s.releaseAge(node, version, release); eligibility == unknown {
		return node.Name + " " + version
	}
	return ""
}

// childAge checks the dependencies a refreshed child release declares. It holds the release and
// reports true when one of them is too young, and otherwise lists those without a publish time.
func (s *coordinatedSearch) childAge(location, version string, release Release) (bool, []string) {
	deps, known := releaseDependencies(release)
	if !known {
		return false, nil
	}
	var undated []string
	for _, dep := range deps {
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

// childUndated is the second answer of childAge, for a search that resolves dependencies afresh.
func (s *coordinatedSearch) childUndated(location, version string, release Release) []string {
	if !s.resolve || terminalRelease(release) {
		return nil
	}
	_, undated := s.childAge(location, version, release)
	return undated
}
