package facts

// resolvesTo returns the release the package manager selects when it refreshes a locked copy:
// the highest stable release that every selector admits (for Composer, which enforces the
// platform, conflicts and Flex constraints, the highest one that is also eligible), with that release's status against
// every captured advisory for the package ("clears", "affected" or "unknown"). It returns ""
// when the release metadata or a selector cannot be read.
func (s *coordinatedSearch) resolvesTo(node Node, selectors []Edge) (string, string) {
	if s.policy == nil || len(selectors) == 0 {
		return "", ""
	}
	// Rule: under a verified root override only the override's range selects the release, not
	// the ranges its dependents declare.
	if selector := overrideRange(node); selector != "" {
		selectors = []Edge{{Name: node.Name, Range: selector, Kind: "override"}}
	}
	snapshot := s.snapshot(node)
	versions := s.versions(snapshot)
	for i := len(versions) - 1; i >= 0; i-- {
		version := versions[i]
		if !s.policy.Stable(version) {
			continue
		}
		admitted := true
		for _, edge := range selectors {
			outcome, _ := s.checkSelector(node, version, edge, false)
			if outcome == unknown {
				return "", ""
			}
			if outcome != clears {
				admitted = false
				break
			}
		}
		if !admitted {
			continue
		}
		if !s.policy.NPM {
			if eligibility, _ := s.eligibilityAt(node, version, snapshot.Releases[version]); eligibility != "eligible" {
				continue
			}
		}
		// A release the minimum release age holds is not what the manager installs today.
		if eligibility, _ := s.releaseAge(node, version, snapshot.Releases[version]); version != node.Version && eligibility == "ineligible" {
			continue
		}
		if s.policy.NPM && version != node.Version {
			if young, _ := s.dependencyAge(node.Location, version, snapshot.Releases[version]); young {
				continue
			}
		}
		switch status, _ := s.proposedAdvisories(node, version); status {
		case clears:
			return version, clears
		case rejected:
			return version, "affected"
		default:
			return version, unknown
		}
	}
	return "", ""
}
