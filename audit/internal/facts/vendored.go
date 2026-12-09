package facts

import (
	"maps"
	"slices"
)

// Reasons and step actions of vendored copies.
const (
	reasonOwnerRemoved          = "vendored_owner_removed"
	reasonOwnerUpdateUnverified = "vendored_owner_update_unverified"
	reasonOwnerOverride         = "vendored_owner_override_unverified"
	reasonOwnerKept             = "vendored_owner_kept"
	reasonNoRoute               = "vendored_no_route"
	reasonOwnerShared           = "vendored_owner_shared"
	reasonVerifiedArchive       = "verified_archive"
	reasonBundleUnverified      = "bundle_unverified"

	stepOwnerUpgrade  = "owner-upgrade"
	stepOwnerOverride = "owner-override"
	verifyArchives    = "inspect-artifacts"
)

// Owner states of one trial: the owner stays at its locked version on the controller's own
// path (kept), only other declared dependencies still reach it (shared), no path reaches it and
// nothing installs its package (removed), the trial installs another release of it (updated), or
// the trial could not tell (unknown).
const (
	ownerKept    = "kept"
	ownerShared  = "shared"
	ownerRemoved = "removed"
	ownerUpdated = "updated"
)

// ownerState is what one trial does to a vendoring owner. projected marks a state read from a
// projected tree, or a projection's stop.
type ownerState struct {
	state, version, reason string
	projected              bool
}

func bundled(copy Copy) bool { return copy.Bundled != nil && *copy.Bundled && copy.BundleOwner != "" }

// Rule: a vendored copy cannot be moved on its own. It is covered only when the trial removes its
// owner from every incoming path and nothing installs the owner's package again, or when the
// trial moves the owner to a release whose published archive was verified and vendors the
// package at a version the captured advisories do not affect.
func (s *coordinatedSearch) vendoredMember(copy Copy, selected, resolutions []Edge, changed map[string]releaseChoice) (RecommendationCopy, Release, string) {
	if copy.BundleOwner == "" {
		return s.copyEvidence(copy, selected, "", reasonBundleUnverified), Release{}, unknown
	}
	owner := s.graph.nodes[copy.BundleOwner]
	if choice, moved := changed[copy.BundleOwner]; moved {
		if kept := s.lockedOwnerKept(copy.BundleOwner, resolutions); kept.state != "" {
			return s.copyEvidence(copy, selected, "", fallbackReason(kept.reason, reasonBundleUnverified)), Release{}, unknown
		}
		return s.vendoredArchive(copy, selected, owner, choice.version)
	}
	if len(selected) > 0 {
		return s.copyEvidence(copy, selected, "", reasonBundleUnverified), Release{}, unknown
	}
	switch state := s.ownerGone(copy.BundleOwner, resolutions, changed); state.state {
	case ownerRemoved:
		return s.copyEvidence(copy, selected, "", reasonOwnerRemoved), Release{}, clears
	case ownerUpdated:
		return s.vendoredArchive(copy, selected, owner, state.version)
	default:
		return s.copyEvidence(copy, selected, "", fallbackReason(state.reason, reasonBundleUnverified)), Release{}, unknown
	}
}

// vendoredArchive judges a vendored copy whose owner moves to version by the owner's published
// archive: verified_archive when it vendors the package at a clear version, the classify reason
// when at an affected one, and the archive's gap otherwise.
func (s *coordinatedSearch) vendoredArchive(copy Copy, selected []Edge, owner Node, version string) (RecommendationCopy, Release, string) {
	result, reason, _ := s.checkArchive(copy, owner, version, bundleUpgrade, map[string]string{})
	if result == clears {
		reason = reasonVerifiedArchive
	}
	return s.copyEvidence(copy, selected, "", reason), Release{}, result
}

// ownerGone describes an owner that no incoming path of the changed graph reaches: a projected
// tree that installs its package again updates it (or keeps it, at the locked version), else it
// is removed when no changed release and nothing resolved afresh declares its package.
func (s *coordinatedSearch) ownerGone(owner string, resolutions []Edge, changed map[string]releaseChoice) ownerState {
	node := s.graph.nodes[owner]
	projected := false
	others := maps.Clone(changed)
	for _, location := range slices.Sorted(maps.Keys(s.projections)) {
		p := s.projections[location]
		if p.Stop != "" || changed[location].version != p.Target || !s.reachesAny(location, map[string]bool{owner: true}) {
			continue
		}
		projected = true
		delete(others, location)
		version := ""
		for _, pkg := range p.Packages[node.Name] {
			// Rule: a projected tree that still installs the owner's locked release, reused or
			// afresh, on any path keeps the owner, whatever other release it installs beside it.
			if pkg.Version == node.Version || pkg.Reused && pkg.Location == owner {
				return ownerState{state: ownerKept, projected: true}
			}
			if version == "" || s.policy.Compare(version, pkg.Version) < 0 {
				version = pkg.Version
			}
		}
		if version != "" {
			return ownerState{state: ownerUpdated, version: version, projected: true}
		}
	}
	ownerCopy := Copy{Name: node.Name, Location: owner, Version: node.Version}
	if len(others) > 0 && !s.droppedByChanged(ownerCopy, others, resolutions) || !projected && len(others) == 0 {
		return ownerState{state: unknown, reason: "requires_resolution", projected: projected}
	}
	if declares, known := s.resolvedTreeDeclares(node.Name, resolutions); declares || !known {
		return ownerState{state: unknown, reason: "requires_resolution", projected: projected}
	}
	return ownerState{state: ownerRemoved, projected: projected}
}

// lockedOwnerKept reports, for an owner a trial moves, whether the owner's locked release stays
// installed on another incoming path: an active projected tree reuses the owner's location or
// installs its locked release, or a dependency resolved afresh may declare the owner's package.
// The state is kept or unknown (requires_resolution); "" when nothing keeps it.
func (s *coordinatedSearch) lockedOwnerKept(owner string, resolutions []Edge) ownerState {
	node := s.graph.nodes[owner]
	for _, location := range slices.Sorted(maps.Keys(s.projections)) {
		p := s.projections[location]
		if p.Stop != "" {
			continue
		}
		if p.reusedAt[owner] || slices.ContainsFunc(p.Packages[node.Name], func(pkg ProjectedPackage) bool {
			return pkg.Version == node.Version || pkg.Reused && pkg.Location == owner
		}) {
			return ownerState{state: ownerKept, projected: true}
		}
	}
	if declares, known := s.resolvedTreeDeclares(node.Name, resolutions); declares || !known {
		return ownerState{state: unknown, reason: "requires_resolution"}
	}
	return ownerState{}
}

// ownerStates records, for each owner of a vendored member, what the trial on the proposed graph
// does to it, so the vendored routes can be read from the trials after the search.
func (s *coordinatedSearch) ownerStates(proposed map[string][]Edge, resolutions []Edge, changed map[string]releaseChoice) map[string]ownerState {
	var owners []string
	for _, copy := range s.members {
		if bundled(copy) && !slices.Contains(owners, copy.BundleOwner) {
			owners = append(owners, copy.BundleOwner)
		}
	}
	if len(owners) == 0 {
		return nil
	}
	next := map[string][]string{}
	for _, to := range slices.Sorted(maps.Keys(proposed)) {
		for _, edge := range proposed[to] {
			if edge.From != "" {
				next[edge.From] = append(next[edge.From], to)
			}
		}
	}
	reached := map[string]bool{s.root.To: true}
	queue := []string{s.root.To}
	for i := 0; i < len(queue); i++ {
		for _, to := range next[queue[i]] {
			if !reached[to] {
				reached[to] = true
				queue = append(queue, to)
			}
		}
	}
	projected := s.projections[s.root.To] != nil
	out := map[string]ownerState{}
	for _, owner := range owners {
		switch choice, moved := changed[owner]; {
		case moved:
			out[owner] = ownerState{state: ownerUpdated, version: choice.version, projected: projected}
			if kept := s.lockedOwnerKept(owner, resolutions); kept.state != "" {
				out[owner] = kept
			}
		case reached[owner]:
			out[owner] = ownerState{state: ownerKept, projected: projected}
		case len(proposed[owner]) > 0:
			out[owner] = ownerState{state: ownerShared, projected: projected}
		default:
			out[owner] = s.ownerGone(owner, resolutions, changed)
		}
	}
	return out
}

// ownerFailure records every vendored member's owner as unknown when the trial's graph could not
// be built, with the reason; a projection's stop is marked projected.
func (s *coordinatedSearch) ownerFailure(reason string) map[string]ownerState {
	out := map[string]ownerState{}
	projected := s.projections[s.root.To] != nil
	for _, copy := range s.members {
		if bundled(copy) {
			out[copy.BundleOwner] = ownerState{state: unknown, reason: reason, projected: projected}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
