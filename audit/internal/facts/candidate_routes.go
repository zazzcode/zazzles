package facts

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func (s *candidateSearch) checkAlternateRoute(target, changed string) string {
	budget := candidateLimit
	return s.alternateRoute(target, changed, &budget)
}

func (s *candidateSearch) alternateRoute(target, changed string, remaining *int) string {
	return s.alternateRouteAvoiding(target, map[string]bool{changed: true}, remaining)
}

// alternateRouteAvoiding is alternateRoute with a set of locations to avoid: it reports
// "alternate_route" when a manifest declaration reaches target without passing through any of
// them, "route_limit" when the budget runs out, and "" otherwise.
func (s *candidateSearch) alternateRouteAvoiding(target string, avoid map[string]bool, remaining *int) string {
	queue := []string{target}
	seen := make(map[string]bool)
	for i := 0; i < len(queue); i++ {
		location := queue[i]
		if avoid[location] || seen[location] {
			continue
		}
		seen[location] = true
		for _, edge := range s.selecting(location) {
			if !spendVisit(remaining) {
				return "route_limit"
			}
			if edge.Manifest != "" {
				return "alternate_route"
			}
			if !seen[edge.From] && !avoid[edge.From] {
				queue = append(queue, edge.From)
			}
		}
	}
	return ""
}

func (s *candidateSearch) reachesTarget(starts []string, target, changed string, remaining *int) (bool, bool) {
	queue := slices.Clone(starts)
	seen := make(map[string]bool)
	for i := 0; i < len(queue); i++ {
		location := queue[i]
		if location == changed || seen[location] {
			continue
		}
		if !spendVisit(remaining) {
			return false, false
		}
		if location == target {
			return true, true
		}
		seen[location] = true
		for _, edge := range s.graph.outgoing[location] {
			if traversable(edge.Kind) && !seen[edge.To] {
				queue = append(queue, edge.To)
			}
		}
	}
	return false, true
}

func (s *candidateSearch) evaluateRelease(copy Copy, plan actionPlan, node Node, version string,
	release Release, remaining *int) (CandidateEntry, *bool) {
	entry := CandidateEntry{Version: version}
	if s.policy != nil {
		eligibility, reason := s.eligibilityAt(node, version, release)
		if eligibility != "eligible" {
			entry.Result, entry.Reason = unknown, reason
			if eligibility == "ineligible" {
				entry.Result = rejected
			}
			return entry, nil
		}
	}
	if s.policy != nil && plan.location != copy.Location {
		if result, reason := s.proposedAdvisories(node, version); result != clears {
			entry.Result, entry.Reason = result, reason
			return entry, nil
		}
	}

	if plan.action == "published-fix" {
		entry.Result, entry.Reason = s.classifyVersion(copy, version)
		if entry.Result == clears {
			entry.Basis = "published_release_directness_unknown"
		}
		return entry, nil
	}
	allowEdit := plan.action != rangeRefresh
	selection, reason, edit, edges := s.checkSelection(node, version, allowEdit)
	if selection == clears && plan.action == directUpgrade && !edit {
		selection, reason = rejected, "manifest_edit_unnecessary"
	}
	entry.Result, entry.Reason, entry.Edges = selection, reason, edges
	if selection != clears {
		return entry, nil
	}
	if plan.location == copy.Location {
		entry.Result, entry.Reason = s.classifyVersion(copy, version)
		if entry.Result != clears {
			return entry, nil
		}
	}
	checkedArchive := plan.action == bundleUpgrade || len(release.Bundled) > 0
	bundled := make(map[string]string)
	if checkedArchive {
		entry.Result, entry.Reason, entry.Integrity = s.checkArchive(copy, node, version, plan.action, bundled)
		if entry.Result != clears {
			return entry, nil
		}
	}
	outcome, detail, dependencyEvidence := s.checkChangedRoutes(copy, node.Location, release, bundled, remaining)
	entry.Result, entry.Reason = outcome, detail
	entry.Edges = append(entry.Edges, dependencyEvidence...)
	if entry.Result == clears {
		entry.Basis = "declared_ranges_and_locked_routes"
		if checkedArchive {
			entry.Basis = "verified_archive_and_locked_routes"
		}
		return entry, &edit
	}
	return entry, nil
}

func (s *candidateSearch) checkSelection(node Node, version string, allowEdit bool) (string, string, bool, []CandidateEdgeResult) {
	edges := s.selecting(node.Location)
	if len(edges) == 0 {
		return unknown, "selectors_unavailable", false, nil
	}
	result, reason, edit := clears, "", false
	var evidence []CandidateEdgeResult
	for _, edge := range edges {
		outcome, detail := s.checkDeclaration(node, version, edge, edges, allowEdit)
		edit = edit || detail == "manifest_edit"
		if outcome == rejected && result != rejected || outcome == unknown && result == clears {
			result, reason = outcome, detail
		}
		evidence = append(evidence, CandidateEdgeResult{edge, outcome, detail})
	}
	if result == clears && !edit {
		evidence = nil
	}
	return result, reason, edit, evidence
}

// checkDeclaration is checkSelector for one of a location's selecting edges. Rule: a linked
// workspace member's edge that repeats the member's own manifest declaration, also selecting
// (memberRedeclaration), changes with that declaration, so the manifest edit that clears the
// declaration clears it too, as member_manifest_edit. It is no second manifest edit.
func (s *candidateSearch) checkDeclaration(node Node, version string, edge Edge, selecting []Edge, allowEdit bool) (string, string) {
	outcome, detail := s.checkSelector(node, version, edge, allowEdit)
	if allowEdit && outcome == rejected && s.memberRedeclaration(edge, selecting) {
		return clears, "member_manifest_edit"
	}
	return outcome, detail
}

// memberRedeclaration reports whether edge is a workspace member node's edge that repeats a
// declaration of the member's own package.json found among edges: the same name, range, kind
// and target. npm, pnpm and Yarn record a linked member's dependencies on the member's node, so
// the members that link it reach them; both edges are one declaration, which one manifest edit
// changes.
func (s *candidateSearch) memberRedeclaration(edge Edge, edges []Edge) bool {
	if edge.From == "" || edge.Manifest != "" {
		return false
	}
	member := s.graph.nodes[edge.From].Member
	if member == "" {
		return false
	}
	manifest := path.Join(member, "package.json")
	return slices.ContainsFunc(edges, func(root Edge) bool {
		return root.From == "" && root.Manifest == manifest && root.Name == edge.Name && root.Range == edge.Range &&
			root.Kind == edge.Kind && root.To == edge.To
	})
}

func (s *candidateSearch) checkSelector(node Node, version string, edge Edge, allowEdit bool) (string, string) {
	name, selector := s.constraint(edge.Name, edge.Range)
	if name != node.Name || selector == "" {
		return unknown, "selector_unavailable"
	}
	// Rule: an override that binds a declared name (a Yarn resolution) replaces the range of
	// each edge of that name and of no other, so an alias keeps its own range.
	if override := node.Override; node.OverridesByEdgeName && override != nil && override.Verified && edge.Name == override.Selector {
		selector = override.Range
	}
	admitted, supported := s.match(version, selector)
	// Rule: a verified root override replaces the ranges the dependents declare for its package,
	// so a release the override admits is admitted for every dependent.
	if !admitted && s.overrideAdmits(node, version) {
		return clears, ""
	}
	switch {
	case !supported:
		return unknown, "selector_unavailable"
	case admitted:
		return clears, ""
	case allowEdit && edge.Manifest != "":
		return clears, "manifest_edit"
	default:
		return rejected, "range_excludes"
	}
}

// overrideRange returns the range of the verified root override that selects the node's
// version, or "": npm applies it in place of every dependent's declared range for the package.
// An override that binds a declared name replaces only its own edges' ranges (checkSelector),
// so it has no range for the whole package.
func overrideRange(node Node) string {
	if override := node.Override; override != nil && override.Verified && !node.OverridesByEdgeName {
		return override.Range
	}
	return ""
}

// overrideAdmits reports whether the node's verified root override admits the release.
func (s *candidateSearch) overrideAdmits(node Node, version string) bool {
	selector := overrideRange(node)
	if selector == "" {
		return false
	}
	admitted, supported := s.match(version, selector)
	return supported && admitted
}

type releaseDependency struct {
	name, kind, selector string
}

func releaseDependencies(release Release) ([]releaseDependency, bool) {
	if !completeRelease(release) {
		return nil, false
	}
	var result []releaseDependency
	for _, name := range slices.Sorted(maps.Keys(release.Dependencies)) {
		if _, optional := release.OptionalDependencies[name]; !optional {
			result = append(result, releaseDependency{name, "prod", release.Dependencies[name]})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(release.OptionalDependencies)) {
		result = append(result, releaseDependency{name, "optional", release.OptionalDependencies[name]})
	}
	for _, name := range slices.Sorted(maps.Keys(release.PeerDependencies)) {
		result = append(result, releaseDependency{name, "peer", release.PeerDependencies[name]})
	}
	return result, true
}

func completeRelease(release Release) bool {
	return release.DependencyReason == "" && release.Dependencies != nil && release.OptionalDependencies != nil && release.PeerDependencies != nil &&
		release.Overrides != nil && release.Bundled != nil
}

func terminalRelease(release Release) bool {
	return completeRelease(release) && len(release.Dependencies) == 0 && len(release.OptionalDependencies) == 0 &&
		len(release.PeerDependencies) == 0 && len(release.Bundled) == 0 && len(release.Overrides) == 0
}

func (s *candidateSearch) checkChangedRoutes(copy Copy, changed string, release Release, bundled map[string]string,
	remaining *int) (string, string, []CandidateEdgeResult) {
	dependencies, known := releaseDependencies(release)
	if !known {
		return unknown, fallbackReason(release.DependencyReason, "release_dependencies_unknown"), nil
	}
	if len(release.Overrides) > 0 {
		return unknown, "override_unverified", nil
	}
	result, reason := clears, ""
	var evidence []CandidateEdgeResult
	for _, dependency := range dependencies {
		if !spendVisit(remaining) {
			if result != rejected {
				result, reason = unknown, "route_limit"
			}
			break
		}
		outcome, detail := s.checkChangedRoute(copy, changed, dependency, bundled, remaining)
		// An optional peer that the project does not install constrains nothing; an excluded or
		// unresolved peer edge records that absence. One the dependent resolves to an installed
		// copy must admit the new selector.
		installed := slices.ContainsFunc(s.graph.outgoing[changed], func(edge Edge) bool {
			return edge.Kind == "peer" && edge.Name == dependency.name && edge.ExcludedBy == "" && edge.To != ""
		})
		if outcome != clears && dependency.kind == "peer" && slices.Contains(release.OptionalPeers, dependency.name) && !installed {
			outcome, detail = clears, ""
			if reason := s.installedPeerConflict(changed, dependency.name, dependency.selector); reason == "peer_incompatible" {
				outcome, detail = rejected, reason
			} else if reason != "" {
				outcome, detail = unknown, reason
			}
		}
		if outcome == rejected && result != rejected || outcome == unknown && result == clears {
			result, reason = outcome, detail
		}
		edge := Edge{From: changed, Name: dependency.name, Range: dependency.selector, Kind: dependency.kind}
		evidence = append(evidence, CandidateEdgeResult{edge, outcome, detail})
	}
	if result == clears {
		evidence = nil
	}
	return result, reason, evidence
}

func (s *candidateSearch) checkChangedRoute(copy Copy, changed string, dependency releaseDependency,
	bundled map[string]string, remaining *int) (string, string) {
	name, selector := s.constraint(dependency.name, dependency.selector)
	if name == "" || selector == "" {
		return unknown, "dependency_selector_unknown"
	}
	if bundledVersion := bundled[dependency.name]; bundledVersion != "" && name == dependency.name && dependency.kind != "peer" {
		if admitted, supported := s.match(bundledVersion, selector); !supported || !admitted {
			return unknown, "bundle_selector_conflict"
		}
		return clears, ""
	}
	if name == copy.Name && dependency.kind != "peer" {
		return s.checkChildRange(copy, selector, remaining)
	}
	retained := s.retainedDependency(changed, dependency, name, selector)
	if retained == "" {
		if dependency.kind == "peer" {
			return unknown, "changed_dependency_route"
		}
		if reason := s.checkChangedLeaf(changed, dependency, name, selector, remaining); reason != "" {
			return unknown, reason
		}
		return clears, ""
	}
	reaches, complete := s.reachesTarget([]string{retained}, copy.Location, changed, remaining)
	if !complete {
		return unknown, "route_limit"
	}
	if reaches {
		return rejected, "retained_affected_route"
	}
	return clears, ""
}

// checkChangedLeaf avoids assuming a modified sibling stays on its old lock path.
// An already evidenced public dependency whose admitted releases are all terminal
// cannot introduce another path to the assessed copy.
func (s *candidateSearch) checkChangedLeaf(changed string, dep releaseDependency, name, selector string, remaining *int) string {
	var sibling Node
	for _, edge := range s.graph.outgoing[changed] {
		node := s.graph.nodes[edge.To]
		if edge.Name != dep.name || edge.Kind != dep.kind || node.Name != name || !node.Public || node.Override != nil {
			continue
		}
		if sibling.Location != "" && sibling.Location != edge.To {
			return "changed_dependency_route"
		}
		node.Location = edge.To
		sibling = node
	}
	if sibling.Location == "" {
		return "changed_dependency_route"
	}
	snapshot := s.snapshot(sibling)
	if !snapshot.Complete {
		return fallbackReason(snapshot.Reason, "changed_dependency_route")
	}
	observed := false
	for _, version := range s.versions(snapshot) {
		if !spendVisit(remaining) {
			return "release_limit"
		}
		admitted, supported := s.match(version, selector)
		if !supported {
			return "dependency_selector_unknown"
		}
		if !admitted {
			continue
		}
		observed = true
		if !terminalRelease(snapshot.Releases[version]) {
			return "changed_dependency_route"
		}
	}
	if !observed {
		return "no_admitted_release"
	}
	return ""
}

func (s *candidateSearch) retainedDependency(changed string, dep releaseDependency, name, selector string) string {
	target := ""
	for _, current := range s.graph.outgoing[changed] {
		if current.Name != dep.name || current.Kind != dep.kind || current.To == "" {
			continue
		}
		old := s.graph.nodes[current.To]
		actual, prior := s.constraint(current.Name, current.Range)
		if old.Name != name || actual != name || old.Override != nil {
			continue
		}
		locked := strings.TrimSpace(strings.TrimPrefix(selector, "="))
		exactRetained := old.Public && s.validVersion(locked) && s.matchExact(locked, old.Version)
		if selector != prior && !exactRetained {
			continue
		}
		if admitted, supported := s.match(old.Version, selector); !supported || !admitted {
			continue
		}
		if target != "" && target != current.To {
			return ""
		}
		target = current.To
	}
	return target
}

func (s *candidateSearch) checkChildRange(copy Copy, selector string, remaining *int) (string, string) {
	currentAdmitted, supported := s.match(copy.Version, selector)
	if !supported {
		return unknown, "dependency_selector_unknown"
	}
	if currentAdmitted {
		return rejected, "range_permits_affected"
	}
	child := s.graph.nodes[copy.Location]
	child.Location = copy.Location
	if child.Override != nil {
		return unknown, "override_unverified"
	}
	snapshot := s.snapshot(child)
	if !snapshot.Complete {
		return unknown, fallbackReason(snapshot.Reason, "child_metadata_incomplete")
	}
	admitted := false
	for _, version := range s.versions(snapshot) {
		if !spendVisit(remaining) {
			return unknown, "release_limit"
		}
		selected, known := s.match(version, selector)
		if !known {
			return unknown, "dependency_selector_unknown"
		}
		if !selected {
			continue
		}
		admitted = true
		outcome, reason := s.classifyVersion(copy, version)
		if outcome != clears {
			return outcome, reason
		}
		// A clearing version at the first changed edge cannot rule out a
		// nested copy newly selected by that release's own manifest.
		if !terminalRelease(snapshot.Releases[version]) {
			return unknown, "child_routes_unverified"
		}
	}
	if !admitted {
		return unknown, "no_admitted_release"
	}
	return clears, ""
}

func (s *candidateSearch) checkArchive(copy Copy, owner Node, version, action string,
	bundled map[string]string) (string, string, string) {
	key := archiveKey{owner.Location, version}
	archive, saved := s.archives[key]
	if !saved {
		archive = s.source.Inspect(owner, version)
		if !s.answersFromMemo() {
			s.archives[key] = archive
		}
	}
	if !archive.Complete || archive.Integrity == "" {
		return unknown, fallbackReason(archive.Reason, "bundle_unverified"), archive.Integrity
	}
	expected := ""
	if action == bundleUpgrade {
		relative, found := strings.CutPrefix(copy.Location, owner.Location+"/")
		if !found || !strings.HasPrefix(relative, "node_modules/") {
			return unknown, "bundle_path_unknown", archive.Integrity
		}
		expected = "package/" + relative
	}
	evidenceGap := ""
	if !archive.RootVerified {
		evidenceGap = fallbackReason(archive.Reason, "bundle_root_unverified")
	}
	for _, entry := range archive.Packages {
		if entry.Path == expected && entry.Name != copy.Name {
			evidenceGap = fallbackReason(evidenceGap, "bundle_identity_changed")
		}
		if entry.Name == copy.Name {
			outcome, reason := s.classifyVersion(copy, entry.Version)
			if outcome == rejected {
				return outcome, reason, archive.Integrity
			}
			if outcome == unknown {
				evidenceGap = fallbackReason(evidenceGap, reason)
			}
		}
		if !entry.Terminal {
			// The archive inventory alone cannot rule out packages selected by
			// a bundled child's production, optional, or peer declarations.
			evidenceGap = fallbackReason(evidenceGap, "bundle_routes_unverified")
		}
		if alias, found := strings.CutPrefix(entry.Path, "package/node_modules/"); found && model.IsNPMPackageName(alias) &&
			!strings.Contains(alias, "/node_modules/") && alias == entry.Name {
			bundled[alias] = entry.Version
		}
	}
	if evidenceGap != "" {
		return unknown, evidenceGap, archive.Integrity
	}
	return clears, "", archive.Integrity
}

func (s *candidateSearch) matchExact(a, b string) bool {
	if s.policy != nil {
		return s.policy.Compare(a, b) == 0
	}
	return model.CompareVersions(a, b) == 0
}
