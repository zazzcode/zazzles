package facts

import (
	"cmp"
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

// againItem is one dependency to follow. sure is false once the route holds only for one order
// of the changes: a locked copy the plan drops is reused before, and replaced after, the drop.
type againItem struct {
	name, selector string
	sure           bool
}

// againCheck follows what the planned releases install.
type againCheck struct {
	*coordinatedSearch
	// moved maps each location the plan moves to its new version.
	moved   map[string]string
	covered map[string]Copy
	seen    map[string]bool
	visits  int
	// kept holds the locked locations still installed after every change, built once.
	kept map[string]bool
	// returned holds the covered locations the current release selects again.
	returned map[string]bool
	stop     string
	at       string
}

// Rule: a copy counts as cleared only when no release the plan installs selects its affected
// version again: directly, through a package that is new, or through a locked package that
// another change drops, even if only one order of the changes brings it back. The check runs
// after the plan is chosen and changes no choice. It reads only release metadata the run
// already read; where that ends, the plan names the release in Unconfirmed. Ecosystems with one
// version per package are not checked.
func (p *planSearch) selectedAgain(plan *ConsolidatedPlan) {
	if p == nil || p.search == nil || p.search.policy == nil || !p.search.policy.NPM || p.search.match == nil || len(plan.Covered) == 0 {
		return
	}
	saved := p.search.source
	p.search.source = &cachedSource{}
	defer func() { p.search.source = saved }()
	c := &againCheck{coordinatedSearch: &coordinatedSearch{candidateSearch: p.search}, moved: map[string]string{}, covered: map[string]Copy{}}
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
		}
	}
	back := map[string][]string{}
	for _, location := range slices.Sorted(maps.Keys(c.moved)) {
		c.follow(location)
		for copy := range c.returned {
			back[copy] = append(back[copy], by[location]...)
		}
		if c.stop != "" {
			plan.Unconfirmed = append(plan.Unconfirmed, PlanUnconfirmed{location, c.at, c.stop, by[location]})
		}
	}
	for _, location := range slices.Sorted(maps.Keys(back)) {
		copy := c.covered[location]
		slices.Sort(back[location])
		plan.Covered = slices.DeleteFunc(plan.Covered, func(at string) bool { return at == location })
		plan.Remaining = append(plan.Remaining, c.copyEvidence(copy, nil, "", ReasonSelectedAgain))
		plan.Reconciled = append(plan.Reconciled, PlanReconciliation{Location: location, Name: copy.Name, Version: copy.Version,
			Change: "uncovered", Reason: ReasonSelectedAgain, Recommendations: slices.Compact(back[location])})
	}
	slices.SortStableFunc(plan.Remaining, func(a, b RecommendationCopy) int { return strings.Compare(a.Location, b.Location) })
	slices.SortStableFunc(plan.Reconciled, func(a, b PlanReconciliation) int { return strings.Compare(a.Location, b.Location) })
}

// follow walks everything the release at a moved location installs.
func (c *againCheck) follow(location string) {
	c.seen, c.returned, c.stop, c.at = map[string]bool{}, map[string]bool{}, "", ""
	c.root = Edge{To: location}
	node := c.graph.nodes[location]
	queue := c.dependencies(node.Name, c.snapshot(node).Releases[c.moved[location]], true)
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

func (c *againCheck) dependencies(name string, release Release, sure bool) []againItem {
	deps, known := releaseDependencies(release)
	if !known {
		c.unknown(name, projectionIncomplete)
		return nil
	}
	var out []againItem
	for _, dep := range deps {
		if dep.kind != "peer" && !slices.Contains(release.Bundled, dep.name) {
			out = append(out, againItem{dep.name, dep.selector, sure})
		}
	}
	return out
}

// resolve settles one dependency as the package manager would: a copy that stays installed, a
// locked copy the plan drops, or the highest release the selector admits.
func (c *againCheck) resolve(item againItem) []againItem {
	name, selector := c.constraint(item.name, item.selector)
	key := name + "@" + selector
	if item.sure {
		key += " sure"
	}
	if c.seen[key] {
		return nil
	}
	c.seen[key] = true
	if name == "" || opaqueSelector(selector) {
		c.unknown(item.name, projectionOpaque)
		return nil
	}
	dropped := ""
	for _, location := range c.graph.byName[name] {
		version, moved := c.moved[location]
		if !moved {
			version = c.graph.nodes[location].Version
		}
		if admitted, known := c.match(version, selector); !known {
			c.unknown(name, projectionSelector)
			return nil
		} else if !admitted {
			continue
		}
		if moved || !c.leaves(location) && c.stays(location) {
			return nil
		}
		if dropped == "" || c.policy.Compare(c.graph.nodes[dropped].Version, version) < 0 {
			dropped = location
		}
	}
	version, release, fresh := "", Release{}, false
	if node, reason := c.projectionNode(name); reason != "" {
		c.unknown(name, reason)
	} else if snapshot := c.snapshot(node); !snapshot.Complete {
		c.unknown(name, projectionIncomplete)
	} else if picked, rel, reason := c.projectionVersion(node, snapshot, []string{selector}); reason != "" {
		c.unknown(name, reason)
	} else {
		version, release, fresh = picked, rel, true
	}
	var next []againItem
	if dropped != "" {
		sure := item.sure && fresh && version == c.graph.nodes[dropped].Version
		c.installs(name, c.graph.nodes[dropped].Version)
		for _, edge := range c.graph.outgoing[dropped] {
			if edge.Kind != "peer" && traversable(edge.Kind) && edge.ExcludedBy == "" {
				next = append(next, againItem{edge.Name, edge.Range, sure})
			}
		}
		if sure {
			return next
		}
	}
	if fresh {
		c.installs(name, version)
		next = append(next, c.dependencies(name, release, item.sure)...)
	}
	return next
}

// installs marks the covered copies whose affected version comes back.
func (c *againCheck) installs(name, version string) {
	for location, copy := range c.covered {
		if copy.Name != name {
			continue
		}
		switch status, _ := c.classifyVersion(copy, version); status {
		case rejected:
			c.returned[location] = true
		case unknown:
			c.unknown(name, "advisory_range_unknown")
		}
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
