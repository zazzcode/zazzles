package facts

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// projectionItem is one declared dependency waiting in the resolver's work list.
type projectionItem struct {
	dependent string
	dep       releaseDependency
	// direct marks a dependency the controller release itself declares.
	direct bool
}

// projectionPeer is a peer a projected release declares, checked once the tree is known.
type projectionPeer struct {
	dependent, name, selector string
	optional                  bool
}

// project returns the projection of one controller release, memoized per (controller,
// release) for the run, so a later pass that needs it reads it and fetches nothing.
func (s *coordinatedSearch) project(version string, release Release) *Projection {
	key := s.root.To + "\x00" + version
	if p, ok := s.projectionMemo[key]; ok {
		return p
	}
	p := s.resolveProjection(version, release)
	if s.projectionMemo == nil {
		s.projectionMemo = map[string]*Projection{}
	}
	s.projectionMemo[key] = p
	return p
}

// Rule: the projection is the set of package versions the package manager would install for
// the controller at the release: a locked copy is reused where the package manager would reuse
// it, taken with its locked subtree as it is; any other dependency is resolved to the highest
// stable release its selector admits in captured metadata, and its own dependencies are
// resolved in turn. The work list is processed in one deterministic order.
func (s *coordinatedSearch) resolveProjection(version string, release Release) *Projection {
	controller := s.graph.nodes[s.root.To]
	p := &Projection{Controller: s.root.To, Target: version, Packages: map[string][]ProjectedPackage{}}
	stop := func(reason, trigger string) *Projection {
		p.Stop, p.Trigger = reason, trigger
		return p
	}
	deps, known := releaseDependencies(release)
	if !known {
		return stop(projectionIncomplete, controller.Name)
	}
	p.Vendored = slices.Clone(release.Bundled)
	var queue []projectionItem
	var peers []projectionPeer
	enqueue := func(dependent string, rel Release, deps []releaseDependency, direct bool) {
		var names []Node
		for _, dep := range deps {
			if slices.Contains(rel.Bundled, dep.name) {
				continue
			}
			if dep.kind == "peer" {
				peers = append(peers, projectionPeer{dependent, dep.name, dep.selector, slices.Contains(rel.OptionalPeers, dep.name)})
				continue
			}
			queue = append(queue, projectionItem{dependent, dep, direct})
			if name, _ := s.constraint(dep.name, dep.selector); name != "" && !s.publicLocked(name) {
				if node, reason := s.projectionNode(name); reason == "" {
					names = append(names, node)
				}
			}
		}
		s.prefetchProjection(names)
	}
	enqueue(controller.Name+" "+version, release, deps, true)
	expanded := map[string]bool{}
	fetched := map[string]bool{}
	reusedAt := map[string]bool{}
	p.reusedAt = reusedAt
	// Single-version ecosystems keep one version per name and every selector on it.
	single := s.policy != nil && !s.policy.NPM
	chosen := map[string]string{}
	selectors := map[string][]string{}
	for i := 0; i < len(queue); i++ {
		item := queue[i]
		if !spendVisit(&s.budget) {
			return stop(projectionLimit, item.dep.name)
		}
		name, selector := s.constraint(item.dep.name, item.dep.selector)
		if name == "" || opaqueSelector(selector) {
			return stop(projectionOpaque, item.dep.name)
		}
		if single {
			selectors[name] = append(selectors[name], selector)
			if version, ok := chosen[name]; ok {
				if admitted, known := s.match(version, selector); !known {
					return stop(projectionSelector, name)
				} else if !admitted {
					return stop(projectionConflict, name)
				}
				continue
			}
		}
		location, reused, reason := s.projectionReuse(item, name, selector, selectors[name])
		if reason != "" {
			return stop(reason, name)
		}
		if reused {
			if single {
				chosen[name] = s.graph.nodes[location].Version
			}
			if !s.addReused(p, location, item, reusedAt) {
				return stop(projectionLimit, name)
			}
			continue
		}
		node, reason := s.projectionNode(name)
		if reason != "" {
			return stop(reason, name)
		}
		if !s.publicLocked(name) && !fetched[name] {
			fetched[name] = true
			p.Fetched++
		}
		snapshot := s.projectionSnapshot(node)
		switch {
		case snapshot.Reason == ProjectionTime:
			return stop(projectionLimit, name)
		case snapshot.Reason == "registry_ineligible":
			return stop(projectionOpaque, name)
		case !snapshot.Complete || snapshot.Reason == ProjectionLookups:
			return stop(projectionIncomplete, name)
		}
		wanted := []string{selector}
		if single {
			wanted = append(s.otherSelectors(name), selectors[name]...)
		}
		picked, rel, reason := s.projectionVersion(node, snapshot, wanted)
		if reason != "" {
			return stop(reason, name)
		}
		if single {
			chosen[name] = picked
		}
		if expanded[name+"@"+picked] {
			continue
		}
		expanded[name+"@"+picked] = true
		p.Expanded++
		if p.Expanded > projectionVersions {
			return stop(projectionLimit, name)
		}
		p.Packages[name] = append(p.Packages[name], ProjectedPackage{Name: name, Version: picked})
		deps, known := releaseDependencies(rel)
		if !known {
			return stop(projectionIncomplete, name)
		}
		enqueue(name+" "+picked, rel, deps, false)
	}
	if name, reason := s.projectionPeers(p, peers); reason != "" {
		return stop(reason, name)
	}
	s.projectionAdvisories(p)
	return p
}

// opaqueSelector reports a selector that names a git, URL or path source rather than a
// registry release.
func opaqueSelector(selector string) bool {
	lower := strings.ToLower(strings.TrimSpace(selector))
	for _, prefix := range []string{"git+", "git:", "git@", "http:", "https:", "file:", "link:", "portal:", "workspace:",
		"github:", "gitlab:", "bitbucket:", "./", "../", "/", "~/"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return strings.Contains(lower, "://")
}

// projectionReuse returns the locked location the package manager reuses for a dependency.
// npm reuses the dependent's own locked copy or the nearest admitted copy of the name in an
// enclosing node_modules scope; pnpm reuses an admitted copy already
// reachable from the controller; a single-version ecosystem reuses the locked version when
// every selector on the package, old and new, admits it.
func (s *coordinatedSearch) projectionReuse(item projectionItem, name, selector string, newSelectors []string) (string, bool, string) {
	admits := func(location string, wanted []string) (bool, string) {
		version := s.graph.nodes[location].Version
		for _, selector := range wanted {
			match, known := s.match(version, selector)
			if !known {
				return false, projectionSelector
			}
			if !match {
				return false, ""
			}
		}
		return true, ""
	}
	if item.direct {
		for _, old := range s.graph.outgoing[s.root.To] {
			if old.Name != item.dep.name || old.Kind != item.dep.kind || old.ExcludedBy != "" || old.To == "" ||
				s.graph.nodes[old.To].Name != name || s.policy != nil && !s.policy.NPM {
				continue
			}
			if ok, reason := admits(old.To, []string{selector}); reason != "" || ok {
				return old.To, ok, reason
			}
		}
	}
	switch {
	case s.policy != nil && !s.policy.NPM:
		for _, location := range s.graph.byName[name] {
			if !s.validVersion(s.graph.nodes[location].Version) {
				continue
			}
			wanted := append(s.otherSelectors(name), newSelectors...)
			if !slices.Contains(newSelectors, selector) {
				wanted = append(wanted, selector)
			}
			ok, reason := admits(location, wanted)
			return location, ok, reason
		}
	case s.graph.nodes[s.root.To].Ecosystem == "pnpm":
	case strings.Contains(s.root.To, "node_modules/") || s.npmPaths():
		for _, location := range npmScopes(s.root.To, name) {
			if node, ok := s.graph.nodes[location]; ok && node.Name == name {
				if ok, reason := admits(location, []string{selector}); reason != "" || ok {
					return location, ok, reason
				}
			}
		}
		return "", false, ""
	}
	// A graph whose locations are not install paths reuses an admitted copy already reachable
	// from the controller, as pnpm does.
	best := ""
	for _, location := range s.graph.byName[name] {
		if !s.subtree[location] {
			continue
		}
		ok, reason := admits(location, []string{selector})
		if reason != "" {
			return "", false, reason
		}
		if ok && (best == "" || s.policy.Compare(s.graph.nodes[best].Version, s.graph.nodes[location].Version) < 0) {
			best = location
		}
	}
	return best, best != "", ""
}

// npmPaths reports whether the graph's locations are npm install paths.
func (s *coordinatedSearch) npmPaths() bool {
	return slices.ContainsFunc(s.graph.roots, func(root Edge) bool { return strings.HasPrefix(root.To, "node_modules/") })
}

// npmScopes lists the node_modules locations npm searches for a package from a dependent,
// nearest first: the dependent's own node_modules, then each enclosing one up to the root.
func npmScopes(dependent, name string) []string {
	var out []string
	dir := dependent
	for {
		candidate := "node_modules/" + name
		if dir != "" {
			candidate = dir + "/" + candidate
		}
		out = append(out, candidate)
		if dir == "" {
			return out
		}
		if cut := strings.LastIndex(dir, "/node_modules/"); cut >= 0 {
			dir = dir[:cut]
		} else {
			dir = ""
		}
	}
}

// otherSelectors lists the selectors on a locked package that do not come from the controller,
// which a single-version ecosystem must still satisfy.
func (s *coordinatedSearch) otherSelectors(name string) []string {
	var out []string
	for _, location := range s.graph.byName[name] {
		for _, edge := range s.selecting(location) {
			if edge.From == s.root.To || edge.Range == "" {
				continue
			}
			_, selector := s.constraint(edge.Name, edge.Range)
			out = append(out, selector)
		}
	}
	return out
}

// addReused records a reused locked copy with its locked subtree, and the edge to it when the
// controller release declares it. It reports false when the visit allowance runs out.
func (s *coordinatedSearch) addReused(p *Projection, location string, item projectionItem, seen map[string]bool) bool {
	if item.direct {
		edge := Edge{From: s.root.To, To: location, Name: item.dep.name, Kind: item.dep.kind, Range: item.dep.selector}
		for _, previous := range s.graph.outgoing[s.root.To] {
			if previous.To == location && previous.Name == item.dep.name && previous.Kind == item.dep.kind {
				edge.Group, edge.Workspace = previous.Group, previous.Workspace
				break
			}
		}
		p.Edges = append(p.Edges, edge)
	}
	if seen[location] {
		return true
	}
	p.Reused++
	queue := []string{location}
	for i := 0; i < len(queue); i++ {
		at := queue[i]
		if seen[at] {
			continue
		}
		seen[at] = true
		node := s.graph.nodes[at]
		p.Packages[node.Name] = append(p.Packages[node.Name], ProjectedPackage{Name: node.Name, Version: node.Version, Location: at, Reused: true})
		for _, edge := range s.graph.outgoing[at] {
			if !spendVisit(&s.budget) {
				return false
			}
			// A peer is provided by an enclosing scope, not installed by this copy.
			if edge.Kind != "peer" && traversable(edge.Kind) && edge.ExcludedBy == "" && edge.To != "" && !seen[edge.To] {
				queue = append(queue, edge.To)
			}
		}
	}
	return true
}

// projectionNode returns the node whose release metadata a projected package is read from: a
// public locked copy of the name, else the controller's registry. A package whose only locked
// copies are not public, or a controller off the public registry, is opaque.
func (s *coordinatedSearch) projectionNode(name string) (Node, string) {
	for _, location := range s.graph.byName[name] {
		if candidate := s.graph.nodes[location]; candidate.Public {
			candidate.Location = location
			return candidate, ""
		}
	}
	// A package locked only as copies vendored inside other packages is resolved from the
	// controller's registry like any package outside the lock; one locked from another source
	// is opaque.
	controller := s.graph.nodes[s.root.To]
	vendoredOnly := !slices.ContainsFunc(s.graph.byName[name], func(location string) bool {
		bundled := s.graph.nodes[location].Bundled
		return bundled == nil || !*bundled
	})
	if !controller.Public || !vendoredOnly {
		return Node{}, projectionOpaque
	}
	return Node{Location: "resolved:" + name, Name: name, Ecosystem: controller.Ecosystem, Public: true,
		Environment: controller.Environment, ReleaseAge: controller.ReleaseAge}, ""
}

// projectionSnapshot reads a projected package's release metadata. A package in the lock is
// read as any other; one outside it goes through the source's projection allowance.
func (s *coordinatedSearch) projectionSnapshot(node Node) ReleaseSnapshot {
	if !strings.HasPrefix(node.Location, "resolved:") {
		return s.snapshot(node)
	}
	if saved, ok := s.snapshots[node.Location]; ok {
		return saved
	}
	var snapshot ReleaseSnapshot
	if source, ok := s.source.(ProjectionSource); ok {
		snapshot = source.ProjectionReleases(node)
	} else {
		snapshot = s.source.Releases(node)
	}
	s.projectionLookups++
	if snapshot.Reason == ProjectionLookups || snapshot.Reason == ProjectionTime {
		if s.projectionLimits == nil {
			s.projectionLimits = map[string]bool{}
		}
		s.projectionLimits[snapshot.Reason] = true
	}
	s.snapshots[node.Location] = snapshot
	s.mergeAdvisories(node.Name, snapshot)
	return snapshot
}

// prefetchProjection warms the source with the packuments the resolver is about to read, at
// most projectionWorkers at a time. It changes no answer: every package is read again in order.
func (s *coordinatedSearch) prefetchProjection(nodes []Node) {
	prefetcher, ok := s.source.(ProjectionPrefetcher)
	if !ok {
		return
	}
	var pending []Node
	for _, node := range nodes {
		if _, cached := s.snapshots[node.Location]; !cached {
			pending = append(pending, node)
		}
	}
	workers := min(max(projectionWorkers, 1), len(pending))
	var group sync.WaitGroup
	for worker := range workers {
		group.Go(func() {
			for i := worker; i < len(pending); i += workers {
				prefetcher.PrefetchProjection(pending[i])
			}
		})
	}
	group.Wait()
}

// projectionVersion picks the highest stable release every selector admits that the package
// manager would install: npm and pnpm skip only releases their release-age policy holds;
// Composer and Python skip ineligible releases.
func (s *coordinatedSearch) projectionVersion(node Node, snapshot ReleaseSnapshot, wanted []string) (string, Release, string) {
	versions := s.versions(snapshot)
	for i := len(versions) - 1; i >= 0; i-- {
		version := versions[i]
		if !s.policy.Stable(version) {
			continue
		}
		admitted := true
		for _, selector := range wanted {
			match, known := s.match(version, selector)
			if !known {
				return "", Release{}, projectionSelector
			}
			if !match {
				admitted = false
				break
			}
		}
		if !admitted {
			continue
		}
		release := snapshot.Releases[version]
		if s.policy.NPM {
			if version != node.Version {
				if eligibility, _ := s.releaseAge(node, version, release); eligibility == "ineligible" {
					continue
				}
			}
		} else if eligibility, _ := s.eligibilityAt(node, version, release); eligibility == "ineligible" {
			continue
		}
		return version, release, ""
	}
	if len(wanted) > 1 {
		return "", Release{}, projectionConflict
	}
	return "", Release{}, projectionIncomplete
}

// projectionPeers checks each peer of a projected release: satisfied by a projected or locked
// copy the selector admits; listed in UnmetPeers when unsatisfied and required; holding the
// projection when its provider is itself a changed package.
func (s *coordinatedSearch) projectionPeers(p *Projection, peers []projectionPeer) (string, string) {
	for _, peer := range peers {
		name, selector := s.constraint(peer.name, peer.selector)
		changed := false
		satisfied := false
		for _, projected := range p.Packages[name] {
			match, known := s.match(projected.Version, selector)
			if !known {
				return name, projectionSelector
			}
			if match {
				satisfied = true
			} else if !projected.Reused {
				changed = true
			}
		}
		if satisfied {
			continue
		}
		if changed {
			return name, projectionPeerHold
		}
		installed := s.scopeCopy(name)
		if installed != "" {
			match, known := s.match(installed, selector)
			if !known {
				return name, projectionSelector
			}
			if match {
				continue
			}
			p.UnmetPeers = append(p.UnmetPeers, peer.dependent+" → "+name+" "+selector+" (installed "+installed+")")
			continue
		}
		if !peer.optional {
			p.UnmetPeers = append(p.UnmetPeers, peer.dependent+" → "+name+" "+selector+" (not installed)")
		}
	}
	slices.Sort(p.UnmetPeers)
	p.UnmetPeers = slices.Compact(p.UnmetPeers)
	return "", ""
}

// scopeCopy returns the version of the locked copy of a package the controller's scope
// provides: for npm the nearest enclosing node_modules copy, elsewhere the highest locked copy.
func (s *coordinatedSearch) scopeCopy(name string) string {
	if s.policy != nil && s.policy.NPM && s.graph.nodes[s.root.To].Ecosystem != "pnpm" {
		for _, location := range npmScopes(s.root.To, name) {
			if node, ok := s.graph.nodes[location]; ok && node.Name == name {
				return node.Version
			}
		}
		return ""
	}
	best := ""
	for _, location := range s.graph.byName[name] {
		version := s.graph.nodes[location].Version
		if s.validVersion(version) && (best == "" || s.policy.Compare(best, version) < 0) {
			best = version
		}
	}
	return best
}

// projectionAdvisories lists the projected versions outside the lock that captured advisories
// affect, and marks the projection partial when a projected version's advisory status is
// unknown or a package fetched only for projection has no complete advisory capture.
func (s *coordinatedSearch) projectionAdvisories(p *Projection) {
	for _, name := range slices.Sorted(maps.Keys(p.Packages)) {
		inLock := s.publicLocked(name)
		for _, projected := range p.Packages[name] {
			if projected.Reused || s.lockedVersion(name, projected.Version) {
				continue
			}
			if !inLock && !s.snapshots["resolved:"+name].AdvisoriesComplete {
				p.Partial = true
			}
			switch status, _ := s.proposedAdvisories(Node{Name: name}, projected.Version); status {
			case rejected:
				p.Introduces = append(p.Introduces, Introduced{Name: name, Version: projected.Version, AdvisoryIDs: s.affectingIDs(name, projected.Version)})
			case unknown:
				p.Partial = true
			}
		}
	}
}

// lockedVersion reports whether a locked copy of the package is at the version.
func (s *candidateSearch) lockedVersion(name, version string) bool {
	return slices.ContainsFunc(s.graph.byName[name], func(location string) bool {
		locked := s.graph.nodes[location].Version
		return locked == version || s.validVersion(locked) && s.validVersion(version) && s.policy.Compare(locked, version) == 0
	})
}

// affectingIDs lists the advisory IDs whose captured ranges include a version: those of the
// audit records and those of the package's published advisories.
func (s *candidateSearch) affectingIDs(name, version string) []string {
	var ids []string
	if pkg := s.packages[name]; pkg != nil {
		for _, id := range slices.Sorted(maps.Keys(pkg.advisory)) {
			for selector := range pkg.advisory[id].ranges {
				if hit, known := s.match(version, selector); known && hit && selector != "" {
					ids = append(ids, id)
					break
				}
			}
		}
	}
	for _, location := range slices.Sorted(maps.Keys(s.snapshots)) {
		if location != "resolved:"+name && !slices.Contains(s.graph.byName[name], location) {
			continue
		}
		for _, advisory := range s.snapshots[location].Advisories {
			for _, entry := range advisory.Affected {
				if s.affectedEntry(entry.Versions, entry.Ranges, version) {
					ids = append(ids, advisory.ID)
					break
				}
			}
		}
	}
	slices.Sort(ids)
	return slices.Compact(append([]string{}, ids...))
}

// affectedEntry reports whether one advisory entry's explicit versions or SEMVER and ECOSYSTEM
// ranges include a version.
func (s *candidateSearch) affectedEntry(versions []string, ranges []model.OSVRange, version string) bool {
	for _, exact := range versions {
		if s.validVersion(exact) && s.policy.Compare(exact, version) == 0 {
			return true
		}
	}
	for _, scope := range ranges {
		if scope.Type != "SEMVER" && scope.Type != "ECOSYSTEM" {
			continue
		}
		if hit, _ := s.osvInterval(version, scope.Events); hit {
			return true
		}
	}
	return false
}

// publicLocked reports whether a public locked copy of the package exists, whose release
// metadata the capture reads; any other package is read through the projection allowance.
func (s *coordinatedSearch) publicLocked(name string) bool {
	return slices.ContainsFunc(s.graph.byName[name], func(location string) bool { return s.graph.nodes[location].Public })
}
