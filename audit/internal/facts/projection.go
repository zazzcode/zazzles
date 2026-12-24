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
	// optional marks a dependency the package manager leaves out when it cannot install it: an
	// optional one, or one that only an optional one brings in.
	optional bool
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

// projector is the state of one projection while its work list is resolved.
type projector struct {
	s     *coordinatedSearch
	p     *Projection
	queue []projectionItem
	peers []projectionPeer
	// expanded holds each package version whose dependencies are listed: true when the release
	// needs it, false when only an optional dependency brings it in.
	expanded map[string]bool
	fetched  map[string]bool
	// Single-version ecosystems keep one version per name and every selector on it.
	single    bool
	chosen    map[string]string
	selectors map[string][]string
}

// Rule: the projection is the set of package versions the package manager would install for
// the controller at the release: a locked copy is reused where the package manager would reuse
// it, taken with its locked subtree as it is; any other dependency is resolved to the highest
// stable release its selector admits in captured metadata, and its own dependencies are
// resolved in turn. The work list is processed in one deterministic order.
func (s *coordinatedSearch) resolveProjection(version string, release Release) *Projection {
	controller := s.graph.nodes[s.root.To]
	p := &Projection{Controller: s.root.To, Target: version, Packages: map[string][]ProjectedPackage{}, reusedAt: map[string]bool{}}
	deps, known := releaseDependencies(release)
	if !known {
		p.Stop, p.Trigger = projectionIncomplete, controller.Name
		return p
	}
	p.Vendored = slices.Clone(release.Bundled)
	r := &projector{s: s, p: p, expanded: map[string]bool{}, fetched: map[string]bool{},
		single: s.policy != nil && !s.policy.NPM, chosen: map[string]string{}, selectors: map[string][]string{}}
	r.enqueue(controller.Name+" "+version, release, deps, true, false)
	for i := 0; i < len(r.queue); i++ {
		if reason, trigger := r.resolve(r.queue[i]); reason != "" {
			p.Stop, p.Trigger = reason, trigger
			return p
		}
	}
	if name, reason := s.projectionPeers(p, r.peers); reason != "" {
		p.Stop, p.Trigger = reason, name
		return p
	}
	s.projectionAdvisories(p)
	return p
}

// enqueue adds a release's dependencies to the work list, skipping the ones it bundles (they
// are vendored content) and keeping its peers for the check once the tree is known, and warms
// the source with the packages outside the lock.
func (r *projector) enqueue(dependent string, rel Release, deps []releaseDependency, direct, optional bool) {
	s := r.s
	checked := checksNew(s.graph.nodes[s.root.To])
	var names []Node
	for _, dep := range deps {
		if slices.Contains(rel.Bundled, dep.name) {
			continue
		}
		if dep.kind == "peer" {
			r.peers = append(r.peers, projectionPeer{dependent, dep.name, dep.selector, slices.Contains(rel.OptionalPeers, dep.name)})
			continue
		}
		r.queue = append(r.queue, projectionItem{dependent, dep, direct, checked && (optional || dep.kind == "optional")})
		if name, _ := s.constraint(dep.name, dep.selector); name != "" && !s.publicLocked(name) {
			if node, reason := s.projectionNode(name); reason == "" {
				names = append(names, node)
			}
		}
	}
	s.prefetchProjection(names)
}

// resolve settles one dependency of the work list: reused, already chosen, or resolved afresh
// and expanded. It returns the stop reason and the package that caused it.
func (r *projector) resolve(item projectionItem) (string, string) {
	s := r.s
	if !spendVisit(&s.budget) {
		return projectionLimit, item.dep.name
	}
	name, selector := s.constraint(item.dep.name, item.dep.selector)
	if name == "" || opaqueSelector(selector) {
		return projectionOpaque, item.dep.name
	}
	if r.single {
		r.selectors[name] = append(r.selectors[name], selector)
		if version, ok := r.chosen[name]; ok {
			if admitted, known := s.match(version, selector); !known {
				return projectionSelector, name
			} else if !admitted {
				return projectionConflict, name
			}
			return "", ""
		}
	}
	location, reused, reason := s.projectionReuse(item, name, selector, r.selectors[name], r.p.reusedAt)
	if reason != "" {
		return reason, name
	}
	if reused {
		if r.single {
			r.chosen[name] = s.graph.nodes[location].Version
		}
		if !s.addReused(r.p, location, item, r.p.reusedAt) {
			return projectionLimit, name
		}
		return "", ""
	}
	return r.resolveFresh(item, name, selector)
}

// resolveFresh resolves a dependency no locked copy serves to the release the package manager
// would install, and adds that release's dependencies to the work list.
func (r *projector) resolveFresh(item projectionItem, name, selector string) (string, string) {
	s, p, optional := r.s, r.p, item.optional
	declared := Edge{Name: item.dep.name, Kind: "prod", Range: item.dep.selector}
	noteUndated := func() {
		if _, _, undated := s.freshAge(declared); undated != "" {
			p.Undated = append(p.Undated, undated)
		}
	}
	node, reason := s.projectionNode(name)
	if reason != "" {
		return reason, name
	}
	if !s.publicLocked(name) && !r.fetched[name] {
		r.fetched[name] = true
		p.Fetched++
	}
	snapshot := s.projectionSnapshot(node)
	switch {
	case snapshot.Reason == ProjectionTime:
		noteUndated()
		return projectionLimit, name
	case snapshot.Reason == "registry_ineligible":
		return projectionOpaque, name
	case !snapshot.Complete || snapshot.Reason == ProjectionLookups:
		noteUndated()
		return projectionIncomplete, name
	}
	wanted := []string{selector}
	if r.single {
		wanted = append(s.otherSelectors(name, p.reusedAt), r.selectors[name]...)
	}
	picked, rel, reason := s.projectionVersion(node, snapshot, wanted)
	if reason == projectionIncomplete && s.policy.NPM {
		if held, young, _ := s.freshAge(declared); young && optional {
			return "", "" // The package manager leaves it out.
		} else if young {
			s.holdYoung(s.root.To, p.Target, held)
			return dependencyTooNew, name
		}
	}
	if reason != "" {
		noteUndated()
		return reason, name
	}
	if r.single {
		r.chosen[name] = picked
	}
	key := name + "@" + picked
	if required, seen := r.expanded[key]; seen {
		if required || optional {
			return "", ""
		}
		// Reached first as optional only: its own dependencies are required after all.
		r.expanded[key] = true
		if deps, known := releaseDependencies(rel); known {
			r.enqueue(name+" "+picked, rel, deps, false, false)
		}
		return "", ""
	}
	r.expanded[key] = !optional
	p.Expanded++
	if p.Expanded > projectionVersions {
		return projectionLimit, name
	}
	p.Packages[name] = append(p.Packages[name], ProjectedPackage{Name: name, Version: picked})
	noteUndated()
	deps, known := releaseDependencies(rel)
	if !known {
		return projectionIncomplete, name
	}
	r.enqueue(name+" "+picked, rel, deps, false, optional)
	return "", ""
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
func (s *coordinatedSearch) projectionReuse(item projectionItem, name, selector string, newSelectors []string, kept map[string]bool) (string, bool, string) {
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
			wanted := append(s.otherSelectors(name, kept), newSelectors...)
			if !slices.Contains(newSelectors, selector) {
				wanted = append(wanted, selector)
			}
			ok, reason := admits(location, wanted)
			return location, ok, reason
		}
	case model.KeyedLayout(s.graph.nodes[s.root.To].Ecosystem):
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

// otherSelectors lists the selectors on a locked package that a single-version ecosystem must
// still satisfy: those of dependents outside the controller's locked subtree, and of copies in
// it that the projection keeps. A package the new release drops constrains nothing.
func (s *coordinatedSearch) otherSelectors(name string, kept map[string]bool) []string {
	var out []string
	for _, location := range s.graph.byName[name] {
		for _, edge := range s.selecting(location) {
			if edge.From == s.root.To || edge.Range == "" || edge.From != "" && s.subtree[edge.From] && !kept[edge.From] {
				continue
			}
			_, selector := s.constraint(edge.Name, edge.Range)
			out = append(out, selector)
		}
	}
	return out
}

// addReused records a reused locked copy with its locked subtree, and the edge that selects it.
// A copy a freshly resolved package reuses gets an edge from the controller with that package's
// selector, since the fresh package has no locked location: the projected tree reaches the copy
// through the controller, and the member rule judges it on that selector. It reports false when
// the visit allowance runs out.
func (s *coordinatedSearch) addReused(p *Projection, location string, item projectionItem, seen map[string]bool) bool {
	edge := Edge{From: s.root.To, To: location, Name: item.dep.name, Kind: item.dep.kind, Range: item.dep.selector}
	for _, previous := range s.graph.outgoing[s.root.To] {
		if previous.To == location && previous.Name == item.dep.name && previous.Kind == item.dep.kind {
			edge.Group, edge.Workspace = previous.Group, previous.Workspace
			break
		}
	}
	p.Edges = append(p.Edges, edge)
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
	if s.answersFromMemo() {
		return s.source.Releases(node)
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
			if version != node.Version && !(checksNew(node) && s.lockedAt(node.Name, version)) {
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
	if s.policy != nil && s.policy.NPM && !model.KeyedLayout(s.graph.nodes[s.root.To].Ecosystem) {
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

// projectionAdvisories lists the projected versions resolved afresh that captured advisories
// affect, and marks the projection partial when a projected version's advisory status is
// unknown or a package fetched only for projection has no complete advisory capture.
func (s *coordinatedSearch) projectionAdvisories(p *Projection) {
	for _, name := range slices.Sorted(maps.Keys(p.Packages)) {
		inLock := s.publicLocked(name)
		for _, projected := range p.Packages[name] {
			// Every version resolved afresh is a new install, whether or not the same version is
			// locked elsewhere; only a reused locked copy installs nothing new.
			if projected.Reused {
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
