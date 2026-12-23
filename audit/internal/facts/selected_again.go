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

// PlanUnconfirmed is a planned release whose new dependencies could not all be followed, so a
// copy the plan covers could come back through it. Package is where the check stopped, Reason why.
type PlanUnconfirmed struct {
	Location        string   `json:"location"`
	Package         string   `json:"package"`
	Reason          string   `json:"reason"`
	Recommendations []string `json:"recommendations"`
}

// againItem is one dependency to follow.
type againItem struct {
	name, selector string
	// from is the locked location the dependent is installed at or below; to is the copy the lock
	// gives it, when the dependent is a locked package.
	from, to string
	peer     bool
}

// againCheck follows what the planned releases install.
type againCheck struct {
	*coordinatedSearch
	// moved maps each location the plan moves to its new version.
	moved map[string]string
	// forced holds the moved locations that no command of their own moves: a planned release's
	// selector excludes the locked version. Before that release is installed the old one can be reused.
	forced  map[string]bool
	covered map[string]Copy
	seen    map[string]bool
	visits  int
	// kept holds the locked locations still installed after every change, built once.
	kept map[string]bool
	// returned maps each covered location the current release brings back to the version installed.
	returned map[string]string
	stop     string
	at       string
}

// Rule: a copy counts as cleared only when no release the plan installs selects it, or another
// affected version of its package, again: directly, through a package that is new, or through a
// locked package that another change drops, even if only one order of the changes brings it back.
// The check runs after the plan is chosen and changes no choice. It reads only release metadata
// the run already read; where that ends, the plan names the release in Unconfirmed. Ecosystems
// with one version per package are not checked.
func (p *planSearch) selectedAgain(plan *ConsolidatedPlan) {
	if p == nil || p.search == nil || p.search.policy == nil || !p.search.policy.NPM || p.search.match == nil || len(plan.Covered) == 0 {
		return
	}
	saved := p.search.source
	p.search.source = &cachedSource{}
	defer func() { p.search.source = saved }()
	c := &againCheck{coordinatedSearch: &coordinatedSearch{candidateSearch: p.search}, moved: map[string]string{}, forced: map[string]bool{}, covered: map[string]Copy{}}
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
			c.forced[a.Location] = c.replaced(a, plan.Actions)
		}
	}
	back, version := map[string][]string{}, map[string]string{}
	for _, location := range slices.Sorted(maps.Keys(c.moved)) {
		c.follow(location)
		for copy, installed := range c.returned {
			back[copy] = append(back[copy], by[location]...)
			version[copy] = cmp.Or(version[copy], installed)
		}
		if c.stop != "" {
			plan.Unconfirmed = append(plan.Unconfirmed, PlanUnconfirmed{location, c.at, c.stop, by[location]})
		}
	}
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

// replaced reports whether a refresh has no command of its own, by the rule the digest uses for
// its rows (selectedByPlanMove): only releases that other plan actions install select the copy,
// one of them excludes the locked version, and the ranges locked today exclude the target.
func (c *againCheck) replaced(a PlanAction, actions []PlanAction) bool {
	if a.Action != "child-refresh" && a.Action != "intermediate-refresh" || len(a.Selectors) == 0 {
		return false
	}
	excluded := false
	for _, e := range a.Selectors {
		if e.From == "" || !slices.ContainsFunc(actions, func(other PlanAction) bool {
			return other.Location == e.From && other.Target != "" && other.Action != "range-refresh" && other.Action != "child-refresh"
		}) {
			return false
		}
		admitted, known := c.admits(e, a.Current)
		excluded = excluded || known && !admitted
	}
	return excluded && slices.ContainsFunc(c.graph.incoming[a.Location], func(e Edge) bool {
		admitted, known := c.admits(e, a.Target)
		return known && !admitted
	})
}

func (c *againCheck) admits(e Edge, version string) (bool, bool) {
	_, selector := c.constraint(e.Name, e.Range)
	return c.match(version, selector)
}

// follow walks everything the release at a moved location installs.
func (c *againCheck) follow(location string) {
	c.seen, c.returned, c.stop, c.at = map[string]bool{}, map[string]string{}, "", ""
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
	var out []string
	if c.graph.nodes[item.to].Location != "" {
		out = append(out, item.to)
	}
	if c.npmPaths() {
		for _, location := range npmScopes(item.from, item.name) {
			if _, ok := c.graph.nodes[location]; ok && location != item.to {
				out = append(out, location)
			}
		}
		return out
	}
	rest := slices.DeleteFunc(slices.Clone(c.graph.byName[name]), func(at string) bool {
		return at == item.to || c.graph.nodes[at].Ecosystem == "yarn" && !slices.ContainsFunc(c.graph.incoming[at], func(e Edge) bool {
			_, locked := c.constraint(e.Name, e.Range)
			return e.Name == item.name && locked == selector
		})
	})
	slices.SortStableFunc(rest, func(a, b string) int {
		return c.policy.Compare(c.graph.nodes[b].Version, c.graph.nodes[a].Version)
	})
	return append(out, rest...)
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

// overridden is the selector a root override puts in place of the item's own, and false when an
// override of the package could not be verified.
func (c *againCheck) overridden(item againItem, name, selector string) (string, bool) {
	for _, location := range c.graph.byName[name] {
		node := c.graph.nodes[location]
		switch {
		case node.Override == nil || node.OverridesByEdgeName && node.Override.Selector != item.name:
		case !node.Override.Verified:
			return "", false
		default:
			return node.Override.Range, true
		}
	}
	return selector, true
}

// resolve settles one dependency as the package manager would: a copy that stays installed, a
// locked copy the plan drops, or the highest release the selector admits.
func (c *againCheck) resolve(item againItem) []againItem {
	name, selector := c.constraint(item.name, item.selector)
	key := fmt.Sprint(item)
	if c.seen[key] {
		return nil
	}
	c.seen[key] = true
	selector, verified := c.overridden(item, name, selector)
	if !verified {
		c.unknown(name, "override_unverified")
		return nil
	}
	if name == "" || opaqueSelector(selector) {
		c.unknown(item.name, projectionOpaque)
		return nil
	}
	dropped, reused := "", false
	for _, location := range c.reusable(item, name, selector) {
		node := c.graph.nodes[location]
		version, moved := c.moved[location]
		if !moved {
			version = node.Version
		}
		stays := moved || !c.leaves(location) && c.stays(location)
		admitted, known := c.match(version, selector)
		if node.Name != name {
			admitted, known = false, true
		}
		// Rule: a copy another planned release replaces is still there when this one is installed
		// first. npm then keeps it only for a range that excludes the new version.
		if _, ok := c.covered[location]; ok && c.forced[location] && dropped == "" && !(admitted && c.npmPaths()) {
			if old, _ := c.match(node.Version, selector); old {
				dropped = location
			}
		}
		switch {
		case !known:
			c.unknown(name, projectionSelector)
			return nil
		case stays && (admitted || item.peer):
			// An installed copy a peer range excludes is reported, not replaced.
			reused = true
		case !stays && admitted && dropped == "":
			dropped = location
		}
		// npm looks no further than the nearest copy that stays.
		if reused || stays && c.npmPaths() && location != item.to {
			break
		}
	}
	if reused && dropped == "" {
		return nil
	}
	version, release, fresh := "", Release{}, false
	if !reused {
		version, release, fresh = c.newest(name, selector)
	}
	// A locked copy the plan drops is reused before the drop and resolved anew after it.
	var next []againItem
	if dropped != "" {
		same := fresh && version == c.graph.nodes[dropped].Version
		if copy, ok := c.covered[dropped]; ok {
			c.returned[dropped] = copy.Version
		}
		for _, edge := range c.graph.outgoing[dropped] {
			if traversable(edge.Kind) && edge.ExcludedBy == "" && (edge.Kind != "peer" || c.installsPeers()) {
				next = append(next, againItem{edge.Name, edge.Range, dropped, edge.To, edge.Kind == "peer"})
			}
		}
		if same {
			return next
		}
	}
	if fresh {
		c.installs(name, version)
		next = append(next, c.dependencies(c.placed(item), name, release)...)
	}
	return next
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
		deps, known := releaseDependencies(c.snapshot(c.graph.nodes[at]).Releases[version])
		for _, edge := range c.graph.outgoing[at] {
			// A moved copy keeps a locked dependency that its new release still admits.
			if !moved || !known || slices.ContainsFunc(deps, func(d releaseDependency) bool {
				_, selector := c.constraint(d.name, d.selector)
				ok, clear := c.match(c.graph.nodes[edge.To].Version, selector)
				return d.name == edge.Name && (ok || !clear)
			}) {
				queue = append(queue, edge)
			}
		}
	}
	return c.kept[location]
}
