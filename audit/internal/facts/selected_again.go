package facts

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ReasonSelectedAgain is the reason of a copy that a change of the plan clears and the plan selects again.
const ReasonSelectedAgain = "selected_again"

// againVisits bounds the dependencies one plan's check follows.
const againVisits = 20000

// ReasonAffectedMayRemain marks a covered copy whose package can still be installed at an affected
// version, by the order of the upgrades or by the releases the package manager picks.
const ReasonAffectedMayRemain = "affected_version_may_remain"

// PlanUnconfirmed is a planned release after which a covered copy must be checked. Copy is the
// location of that copy; without it the check could not follow what the release installs, and any
// covered copy could come back through it. Package is the copy's, or where the check stopped.
type PlanUnconfirmed struct {
	Location        string   `json:"location"`
	Copy            string   `json:"copy,omitempty"`
	Package         string   `json:"package"`
	Reason          string   `json:"reason"`
	Recommendations []string `json:"recommendations"`
}

// againItem is one dependency to follow.
type againItem struct {
	name, selector string
	// from is the locked location the dependent is installed at or below.
	from string
	peer bool
}

// againCheck follows what the planned releases install.
type againCheck struct {
	*coordinatedSearch
	// moved maps each location the plan moves to its new version.
	moved map[string]string
	// replaced holds the moved locations whose locked version a planned release excludes.
	replaced map[string]bool
	// refreshed holds the moved locations an update inside the ranges moves.
	refreshed map[string]bool
	covered   map[string]Copy
	seen      map[string]bool
	visits    int
	// kept holds the locked locations still installed after every change, built once.
	kept map[string]bool
	// returned maps each covered location the current release brings back to the version installed,
	// when the package manager picks the highest release for every range.
	returned map[string]string
	// old holds the locked copies the current release can keep at the version the plan changes.
	old map[string]bool
	// sure remembers the dependencies that bring a copy back whatever release is picked.
	sure map[string]bool
	// open holds the dependencies being judged; loops counts how often one was met again.
	open         map[string]bool
	loops, tries int
	stop         string
	at           string
}

// Rule: a copy counts as cleared unless a release the plan installs needs it, or another affected
// version of its package, again: directly, through a package that is new, or through a locked
// package that another change drops. That is judged on the state after every change, and only
// where every release the package manager could pick leads there. Where one pick, the lockfile of
// today or the order of the upgrades suggests it, or the metadata the run read ends, the copy
// stays counted and Unconfirmed names what to check. The check runs after the plan
// is chosen, changes no choice and makes no request. Ecosystems with one version per package are
// not checked.
func (p *planSearch) selectedAgain(plan *ConsolidatedPlan) {
	if p == nil || p.search == nil || p.search.policy == nil || !p.search.policy.NPM || p.search.match == nil || len(plan.Covered) == 0 {
		return
	}
	saved := p.search.source
	p.search.source = &cachedSource{}
	defer func() { p.search.source = saved }()
	c := &againCheck{coordinatedSearch: &coordinatedSearch{candidateSearch: p.search}, moved: map[string]string{}, replaced: map[string]bool{}, refreshed: map[string]bool{}, covered: map[string]Copy{}}
	for _, copy := range p.affected {
		if slices.Contains(plan.Covered, copy.Location) && (copy.Bundled == nil || !*copy.Bundled) {
			c.covered[copy.Location] = copy
		}
	}
	by := map[string][]string{}
	for _, a := range plan.Actions {
		if version := cmp.Or(a.ResolvesTo, a.Target); version != "" && p.search.graph.nodes[a.Location].Name == a.Package {
			c.moved[a.Location] = version
			by[a.Location] = a.Recommendations
			c.refreshed[a.Location] = a.Action == rangeRefresh || a.Action == "child-refresh" || a.Action == "intermediate-refresh"
			c.replaced[a.Location] = slices.ContainsFunc(a.Selectors, func(e Edge) bool {
				_, selector := c.constraint(e.Name, e.Range)
				admitted, known := c.match(a.Current, selector)
				return known && !admitted
			})
		}
	}
	back, version := map[string][]string{}, map[string]string{}
	for _, location := range slices.Sorted(maps.Keys(c.moved)) {
		c.follow(location)
		for copy, installed := range c.returned {
			if !c.stays(location) || !c.certain(location, copy) {
				c.old[copy] = true
				continue
			}
			back[copy] = append(back[copy], by[location]...)
			version[copy] = cmp.Or(version[copy], installed)
		}
		if c.stop != "" {
			plan.Unconfirmed = append(plan.Unconfirmed, PlanUnconfirmed{location, "", c.at, c.stop, by[location]})
		}
		c.earlyRefresh(location)
		for _, old := range slices.Sorted(maps.Keys(c.old)) {
			if copy, ok := c.covered[old]; ok {
				plan.Unconfirmed = append(plan.Unconfirmed, PlanUnconfirmed{location, old, copy.Name, ReasonAffectedMayRemain, by[location]})
			}
		}
	}
	plan.Unconfirmed = slices.DeleteFunc(plan.Unconfirmed, func(u PlanUnconfirmed) bool { return back[u.Copy] != nil })
	for _, location := range slices.Sorted(maps.Keys(back)) {
		copy := c.covered[location]
		slices.Sort(back[location])
		plan.Covered = slices.DeleteFunc(plan.Covered, func(at string) bool { return at == location })
		plan.Remaining = append(plan.Remaining, c.copyEvidence(copy, nil, version[location], ReasonSelectedAgain))
		plan.Reconciled = append(plan.Reconciled, PlanReconciliation{Location: location, Name: copy.Name, Version: copy.Version,
			Change: "uncovered", Reason: ReasonSelectedAgain, Recommendations: slices.Compact(back[location])})
	}
	slices.SortStableFunc(plan.Remaining, func(a, b RecommendationCopy) int { return strings.Compare(a.Location, b.Location) })
	slices.SortStableFunc(plan.Reconciled, func(a, b PlanReconciliation) int { return strings.Compare(a.Location, b.Location) })
}

// follow walks everything the release at a moved location installs.
func (c *againCheck) follow(location string) {
	c.seen, c.returned, c.old, c.stop, c.at = map[string]bool{}, map[string]string{}, map[string]bool{}, "", ""
	c.root = Edge{To: location}
	node := c.graph.nodes[location]
	queue := c.dependencies(location, node.Name, c.snapshot(node).Releases[c.moved[location]])
	for i := 0; i < len(queue); i++ {
		if c.visits++; c.visits > againVisits {
			c.unknown(queue[i].name, projectionLimit)
			return
		}
		queue = append(queue, c.resolve(queue[i])...)
	}
}

func (c *againCheck) unknown(name, reason string) {
	if c.stop == "" {
		c.at, c.stop = name, reason
	}
}

func (c *againCheck) dependencies(from, name string, release Release) []againItem {
	deps, known := releaseDependencies(release)
	if !known {
		c.unknown(name, projectionIncomplete)
		return nil
	}
	var out []againItem
	for _, dep := range deps {
		peer := dep.kind == "peer"
		if slices.Contains(release.Bundled, dep.name) || peer && (slices.Contains(release.OptionalPeers, dep.name) || !c.installsPeers()) {
			continue
		}
		out = append(out, againItem{name: dep.name, selector: dep.selector, from: from, peer: peer})
	}
	return out
}

// installsPeers reports whether the package manager installs a missing peer: npm and pnpm do by
// default, Yarn does not.
func (c *againCheck) installsPeers() bool {
	return c.graph.nodes[c.root.To].Ecosystem != "yarn"
}

// reusable lists the locked copies the package manager can give an item, best first. npm
// searches the node_modules folders above the dependent. pnpm takes any locked copy, here the
// highest version first. Yarn takes one only for a range the lockfile already has.
func (c *againCheck) reusable(item againItem, name, selector string) []string {
	if c.npmPaths() {
		var out []string
		for _, location := range npmScopes(item.from, item.name) {
			if _, ok := c.graph.nodes[location]; ok {
				out = append(out, location)
			}
		}
		return out
	}
	rest := slices.DeleteFunc(slices.Clone(c.graph.byName[name]), func(at string) bool {
		return c.graph.nodes[at].Ecosystem == "yarn" && !slices.ContainsFunc(c.graph.incoming[at], func(e Edge) bool {
			_, locked := c.constraint(e.Name, e.Range)
			return e.Name == item.name && locked == selector
		})
	})
	slices.SortStableFunc(rest, func(a, b string) int {
		return c.policy.Compare(c.graph.nodes[b].Version, c.graph.nodes[a].Version)
	})
	return rest
}

// placed is the location npm gives a new package: the highest folder above its dependent up to
// which no copy that stays has its name. Other package managers need no location.
func (c *againCheck) placed(item againItem) string {
	at := item.from
	if !c.npmPaths() {
		return at
	}
	for _, location := range npmScopes(item.from, item.name) {
		_, moved := c.moved[location]
		if _, ok := c.graph.nodes[location]; ok && (moved || !c.leaves(location) && c.stays(location)) {
			break
		}
		at = location
	}
	return at
}

// overridden is the selector a root override puts in place of a dependency's own, by the name it is
// declared with, and false when an
// override of the package could not be verified.
func (s *candidateSearch) overridden(declared, name, selector string) (string, bool) {
	for _, location := range s.graph.byName[name] {
		node := s.graph.nodes[location]
		switch {
		case node.Override == nil || node.OverridesByEdgeName && node.Override.Selector != declared:
		case !node.Override.Verified:
			return "", false
		default:
			return node.Override.Range, true
		}
	}
	return selector, true
}

// find is the locked copy the package manager gives an item, "" for none: with before, while the
// lockfile is unchanged, else once every change is applied. It is false when a selector cannot
// be read. npm looks no further than the nearest copy of the name.
func (c *againCheck) find(item againItem, name, selector string, before bool) (string, bool) {
	for _, location := range c.reusable(item, name, selector) {
		node := c.graph.nodes[location]
		version, moved := c.moved[location]
		if before || !moved {
			version = node.Version
		}
		if !before && !moved && (c.leaves(location) || !c.stays(location)) {
			continue
		}
		admitted, known := c.match(version, selector)
		if !known && node.Name == name {
			return "", false
		}
		// pnpm reports an installed copy that a peer range excludes; npm can add another one.
		if node.Name == name && (admitted || item.peer && !before && !c.npmPaths()) {
			return location, true
		}
		if c.npmPaths() {
			return "", true
		}
	}
	return "", true
}

// keepsOld adds a locked copy that can stay at its old version, and what it holds, to old.
func (c *againCheck) keepsOld(location, selector string) {
	if c.old[location] || !c.mayStay(location, selector) {
		return
	}
	c.old[location] = true
	for _, edge := range c.graph.outgoing[location] {
		if edge.ExcludedBy == "" && traversable(edge.Kind) {
			_, selector := c.constraint(edge.Name, edge.Range)
			c.keepsOld(edge.To, selector)
		}
	}
}

// earlyRefresh adds a copy that stays because its refresh runs before the upgrade that opens
// or drops the range excluding the new version, when the project or a dependent the plan leaves
// alone admits the old version. pnpm gives that dependent the new version at once, except for a peer.
func (c *againCheck) earlyRefresh(location string) {
	for _, edge := range c.graph.incoming[location] {
		_, moved := c.moved[edge.From]
		if c.refreshed[location] && (c.npmPaths() || edge.Kind == "peer" && c.installsPeers()) && (edge.From == "" || !moved && c.stays(edge.From)) {
			_, selector := c.constraint(edge.Name, edge.Range)
			c.keepsOld(location, selector)
		}
	}
}

// certain reports whether the release at a moved location brings an affected version of a covered
// copy's package back whatever release the package manager picks for the ranges on the way.
func (c *againCheck) certain(location, copy string) bool {
	c.sure, c.open = map[string]bool{}, map[string]bool{}
	return c.brings(location, c.snapshot(c.graph.nodes[location]).Releases[c.moved[location]], copy)
}

func (c *againCheck) brings(from string, release Release, copy string) bool {
	if _, known := releaseDependencies(release); !known {
		return false
	}
	return slices.ContainsFunc(c.dependencies(from, "", release), func(item againItem) bool {
		key := fmt.Sprint(item)
		if sure, ok := c.sure[key]; ok {
			return sure
		}
		if c.open[key] {
			c.loops++ // a cycle proves nothing
			return false
		}
		loops := c.loops
		c.open[key] = true
		sure := c.always(item, copy)
		delete(c.open, key)
		// Not proved inside a cycle can still be proved from outside it.
		if sure || loops == c.loops {
			c.sure[key] = sure
		}
		return sure
	})
}

// always reports whether every release that fits an item is an affected version of the copy's
// package or brings one.
func (c *againCheck) always(item againItem, copy string) bool {
	name, selector := c.constraint(item.name, item.selector)
	selector, verified := c.overridden(item.name, name, selector)
	if c.tries++; c.tries > againVisits || !verified || name == "" || opaqueSelector(selector) {
		return false
	}
	if reused, known := c.find(item, name, selector, false); reused != "" || !known {
		return false
	}
	// pnpm takes a peer from what the dependents above provide, also outside its range. npm can
	// leave one unmet where another version of the package is installed.
	if item.peer && !c.npmPaths() {
		return false
	}
	if item.peer && slices.ContainsFunc(c.graph.byName[name], func(at string) bool { return !c.leaves(at) && c.stays(at) }) {
		return false
	}
	node, reason := c.projectionNode(name)
	if reason != "" {
		return false
	}
	snapshot := c.snapshot(node)
	if !snapshot.Complete {
		return false
	}
	at, fits := c.placed(item), 0
	for _, version := range slices.Sorted(maps.Keys(snapshot.Releases)) {
		release := snapshot.Releases[version]
		admitted, known := c.match(version, selector)
		if !known {
			return false
		}
		if !admitted {
			continue
		}
		fits++
		if c.covered[copy].Name == name {
			if status, _ := c.classifyVersion(c.covered[copy], version); status == rejected {
				continue
			}
		}
		if !c.brings(at, release, copy) {
			return false
		}
	}
	return fits != 0
}

// mayStay reports whether a copy the plan changes can keep its locked version for a selector that
// admits it, because the release with that selector is installed first.
func (c *againCheck) mayStay(location, selector string) bool {
	version, moved := c.moved[location]
	if !moved {
		return c.leaves(location) || !c.stays(location)
	}
	// A refresh that every range of today, or an override, admits works whenever it runs.
	if c.graph.nodes[location].Override != nil || c.refreshed[location] && !slices.ContainsFunc(c.graph.incoming[location], func(e Edge) bool {
		_, today := c.constraint(e.Name, e.Range)
		admitted, known := c.match(version, today)
		return !known || !admitted
	}) {
		return false
	}
	// The refresh does nothing before the upgrade that opens the range, and pnpm and npm then keep
	// the locked version. npm replaces it where a planned release excludes it, for every range
	// that admits the new version. An upgrade of a package the project declares moves npm's
	// copy for every dependent, and pnpm's and Yarn's for each range that admits the new version.
	declared := !c.refreshed[location] && slices.ContainsFunc(c.graph.roots, func(e Edge) bool { return e.To == location })
	if admitted, _ := c.match(version, selector); admitted {
		return !declared && !(c.npmPaths() && c.replaced[location])
	}
	return !declared || !c.npmPaths()
}

// resolve settles one dependency on the state after every change: a copy that is installed, or
// the highest release the selector admits, whose dependencies it returns.
func (c *againCheck) resolve(item againItem) []againItem {
	name, selector := c.constraint(item.name, item.selector)
	key := fmt.Sprint(item)
	if c.seen[key] {
		return nil
	}
	c.seen[key] = true
	selector, verified := c.overridden(item.name, name, selector)
	if !verified {
		c.unknown(name, "override_unverified")
		return nil
	}
	if name == "" || opaqueSelector(selector) {
		c.unknown(item.name, projectionOpaque)
		return nil
	}
	old, knownOld := c.find(item, name, selector, true)
	reused, knownNew := c.find(item, name, selector, false)
	if !knownOld || !knownNew {
		c.unknown(name, projectionSelector)
		return nil
	}
	if old != "" {
		c.keepsOld(old, selector)
	}
	if reused != "" {
		return nil
	}
	version, release, ok := c.newest(name, selector)
	if !ok {
		return nil
	}
	c.installs(name, version)
	return c.dependencies(c.placed(item), name, release)
}

// newest is the release the package manager selects when no locked copy fits.
func (c *againCheck) newest(name, selector string) (string, Release, bool) {
	node, reason := c.projectionNode(name)
	if reason != "" {
		c.unknown(name, reason)
		return "", Release{}, false
	}
	snapshot := c.snapshot(node)
	if !snapshot.Complete {
		c.unknown(name, projectionIncomplete)
		return "", Release{}, false
	}
	version, release, reason := c.projectionVersion(node, snapshot, []string{selector})
	if reason != "" {
		c.unknown(name, reason)
	}
	return version, release, reason == ""
}

// installs marks the covered copy that a new release of its package brings back when the release
// is affected: the copy of that version, else the nearest lower one, else the first.
func (c *againCheck) installs(name, version string) {
	best, rank := "", func(location string) int {
		return c.policy.Compare(c.covered[location].Version, version)
	}
	for _, location := range slices.Sorted(maps.Keys(c.covered)) {
		if c.covered[location].Name != name {
			continue
		}
		if best == "" || rank(best) != 0 && rank(location) <= 0 &&
			(rank(best) > 0 || c.policy.Compare(c.covered[location].Version, c.covered[best].Version) > 0) {
			best = location
		}
	}
	if best == "" {
		return
	}
	switch status, _ := c.classifyVersion(c.covered[best], version); status {
	case rejected:
		c.returned[best] = version
	case unknown:
		c.unknown(name, "advisory_range_unknown")
	}
}

// leaves reports whether the plan clears a locked copy without moving it, so it goes.
func (c *againCheck) leaves(location string) bool {
	_, moved := c.moved[location]
	_, covered := c.covered[location]
	return covered && !moved
}

// stays reports whether a locked copy is still installed once every change is applied: a
// declaration or another copy that stays selects it.
func (c *againCheck) stays(location string) bool {
	if c.kept != nil {
		return c.kept[location]
	}
	c.kept = map[string]bool{}
	queue := slices.Clone(c.graph.roots)
	for i := 0; i < len(queue); i++ {
		at := queue[i].To
		if queue[i].ExcludedBy != "" || at == "" || c.kept[at] || c.leaves(at) || queue[i].From != "" && !traversable(queue[i].Kind) {
			continue
		}
		c.kept[at] = true
		version, moved := c.moved[at]
		admits := func(selector string, to string) bool {
			ok, clear := c.match(cmp.Or(c.moved[to], c.graph.nodes[to].Version), selector)
			return ok || !clear
		}
		deps, known := releaseDependencies(c.snapshot(c.graph.nodes[at]).Releases[version])
		for _, edge := range c.graph.outgoing[at] {
			// A moved copy keeps a locked dependency that its new release still admits.
			if !moved || !known || slices.ContainsFunc(deps, func(d releaseDependency) bool {
				_, selector := c.constraint(d.name, d.selector)
				return d.name == edge.Name && admits(selector, edge.To)
			}) {
				queue = append(queue, edge)
			}
		}
	}
	return c.kept[location]
}
