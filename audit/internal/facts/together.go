package facts

import (
	"maps"
	"slices"
	"strings"
)

// originConflict is the origin of a set of packages whose releases refuse each other's versions of today.
const originConflict = "conflict"

// togetherVisits is how many releases the search for such sets tries for one project. It is a variable
// so tests can lower it.
var togetherVisits = 2000

// together moves a copy that the plan leaves open although a release fixes it, with the packages that must
// move too. A single move is judged against the versions of today. A package manager that installs one
// version of each package judges a set of versions against each other, so the move is possible when every
// package that is in the way has a release that fits too.
type together struct {
	*coordinatedSearch
	// at is the version of each location that the plan moves, and moved are the locations of the set
	// being tried.
	at    map[string]string
	moved map[string]bool
	left  int
}

// Rule: when the fixed release of a copy that the plan leaves open conflicts with an installed version, or
// nothing is known to be in its way, the copy moves, together with the packages that are in the way. Each
// takes the highest release of its line that every declaration admits, that no advisory names, and that
// refuses none of the others, as the plan has them by then. Every package moves at most once in a set and
// only up, so the search ends. What the run cannot read, or a declaration of the project excludes, leaves
// the copy open as before.
//
// npm, pnpm and Yarn are left out: they install several versions of a package, so a version of one copy
// says nothing about the others, and a release there has no conflicts with the rest of the project.
func (p *planSearch) together(plan *ConsolidatedPlan, recs []Recommendation) {
	if p == nil || p.search == nil || p.search.policy == nil || p.search.policy.NPM || p.search.source == nil || plan == nil {
		return
	}
	t := &together{coordinatedSearch: &coordinatedSearch{candidateSearch: p.search}, at: map[string]string{}, left: togetherVisits}
	for _, a := range plan.Actions {
		if a.Target != "" && a.Location != "" {
			t.at[a.Location] = a.Target
		}
	}
	for again := true; again; {
		again = false
		for _, copy := range slices.Clone(plan.Remaining) {
			target := ownTarget(copy)
			if target == "" || !slices.ContainsFunc(plan.Remaining, func(c RecommendationCopy) bool { return c.Location == copy.Location }) {
				continue
			}
			before := maps.Clone(t.at)
			t.moved = map[string]bool{}
			if !t.settle(copy.Location, target) {
				t.at = before
				continue
			}
			again = true
			t.join(p, plan, before, copy.Location, recs)
		}
	}
}

// ownTarget is the release that fixes a copy, when only a conflict with an installed package or nothing
// known is in its way, or "".
func ownTarget(copy RecommendationCopy) string {
	for _, step := range copy.NextSteps {
		if step.Location == copy.Location && (step.Action == "refresh" ||
			step.Action == "upgrade-blocked" && strings.HasPrefix(step.Reason, "conflicting_dependency:")) {
			return step.Target
		}
	}
	return ""
}

// version is the one that the plan has at a location by now.
func (t *together) version(location string) string {
	if version, ok := t.at[location]; ok {
		return version
	}
	return t.graph.nodes[location].Version
}

// planned is the release that the plan has at a location, for one that it moves.
func (t *together) planned(location string) Release {
	node := t.graph.nodes[location]
	node.Location = location
	return t.snapshot(node).Releases[t.at[location]]
}

// settle moves a location to the highest release of the line of from that fits, and with it every package
// that is in its way. It leaves the plan as it was when there is none.
func (t *together) settle(location, line string) bool {
	node := t.graph.nodes[location]
	node.Location = location
	if t.moved[location] || !node.Public {
		return false
	}
	snapshot := t.snapshot(node)
	for _, version := range slices.Backward(t.versions(snapshot)) {
		if !t.newer(t.version(location), version) || !t.policy.Stable(version) || !t.compatible(line, version) {
			continue
		}
		if !spendVisit(&t.left) {
			return false
		}
		release := snapshot.Releases[version]
		if eligibility, _ := t.eligibility(node, version, release, false); eligibility != "eligible" {
			continue
		}
		if status, _ := t.proposedAdvisories(node, version); status != clears || t.overrideChange(node, version) != "" {
			continue
		}
		at, moved := maps.Clone(t.at), maps.Clone(t.moved)
		t.at[location], t.moved[location] = version, true
		if t.clearWay(location, version, release) {
			return true
		}
		t.at, t.moved = at, moved
	}
	return false
}

// clearWay moves every package that refuses a release, or that it refuses, until none is left.
func (t *together) clearWay(location, version string, release Release) bool {
	for {
		others, known := t.inTheWay(location, version, release)
		if !known {
			return false
		}
		if len(others) == 0 {
			return true
		}
		if !t.settle(others[0], t.version(others[0])) {
			return false
		}
	}
}

// inTheWay lists the locations whose version by now does not go with a release: one that it conflicts
// with or does not accept as a dependency, and one that conflicts with it or needs another version of it.
// known is false when that cannot be told, or when what refuses the release does not move.
func (t *together) inTheWay(location, version string, release Release) (others []string, known bool) {
	name := t.graph.nodes[location].Name
	dependencies, complete := releaseDependencies(release)
	if !complete {
		return nil, false
	}
	known = true
	// refuse notes a location when a range does or does not hold a version of a package.
	refuse := func(other, pkg, version, selector string, wanted bool) {
		actual, constraint := t.constraint(pkg, selector)
		holds, understood := t.match(version, constraint)
		if !understood || actual != pkg {
			known = false
		} else if holds != wanted && !slices.Contains(others, other) {
			others = append(others, other)
		}
	}
	one := func(pkg string) string {
		locations := t.graph.byName[pkg]
		if len(locations) > 1 {
			known = false // The rule is for one version of each package.
		}
		if len(locations) != 1 {
			return ""
		}
		return locations[0]
	}
	if one(name) == "" {
		return nil, false
	}
	for _, pkg := range slices.Sorted(maps.Keys(release.Conflicts)) {
		if other := one(pkg); other != "" && other != location {
			refuse(other, pkg, t.version(other), release.Conflicts[pkg], false)
		}
	}
	for _, d := range dependencies {
		if other := one(d.name); other != "" {
			refuse(other, d.name, t.version(other), d.selector, true)
		} else if status, _ := t.resolvedAdvisories(Edge{Name: d.name, Kind: d.kind, Range: d.selector}); status != clears {
			known = false
		}
	}
	// What the installed releases declare, except those that the plan moves.
	for _, other := range t.graph.conflictors[name] {
		if _, planned := t.at[other]; !planned && other != location {
			refuse(other, name, version, t.graph.nodes[other].Conflicts[name], false)
		}
	}
	for _, edge := range t.selecting(location) {
		if edge.From == "" {
			if outcome, _ := t.checkSelector(t.graph.nodes[location], version, edge, false); outcome != clears {
				return nil, false
			}
		} else if _, planned := t.at[edge.From]; !planned {
			refuse(edge.From, name, version, edge.Range, true)
		}
	}
	// What the releases of the plan declare.
	for _, other := range slices.Sorted(maps.Keys(t.at)) {
		if other == location {
			continue
		}
		release := t.planned(other)
		if selector, ok := release.Conflicts[name]; ok {
			refuse(other, name, version, selector, false)
		}
		if selector, ok := release.Dependencies[name]; ok {
			refuse(other, name, version, selector, true)
		}
	}
	slices.Sort(others)
	return others, known
}

// join writes a settled set into the plan. Every package that moved, and every one of the plan that would
// be in the way at its version of today, belongs to the set. A copy that moves alone is a move of the
// recommendations that left it open.
func (t *together) join(p *planSearch, plan *ConsolidatedPlan, before map[string]string, copy string, recs []Recommendation) {
	members := maps.Clone(t.moved)
	set := maps.Clone(t.at)
	for _, location := range slices.Sorted(maps.Keys(before)) {
		if t.moved[location] {
			continue
		}
		delete(t.at, location)
		for moved := range t.moved {
			others, _ := t.inTheWay(moved, set[moved], t.planned(moved))
			members[location] = members[location] || slices.Contains(others, location)
		}
		t.at[location] = set[location]
	}
	entry := JointRecommendation{Origin: originConflict, Status: candidateFound, RequiresResolution: true, Trials: 1,
		Covered: []RecommendationCopy{}, Remaining: []RecommendationCopy{}, Actions: []RecommendationAction{}, UnmetPeers: []string{}}
	for _, location := range slices.Sorted(maps.Keys(members)) {
		if !members[location] {
			continue
		}
		node, target := t.graph.nodes[location], t.at[location]
		controller := JointController{Name: node.Name, Location: location, Current: node.Version, Target: target}
		if root := t.declaration(location); root != nil {
			controller.Manifest = root.Manifest
		}
		entry.Controllers = append(entry.Controllers, controller)
		entry.ReleaseEvidence = append(entry.ReleaseEvidence, t.releaseEvidence(node, releaseChoice{target, t.planned(location)}))
	}
	entry.ID = jointID(entry.Controllers)
	ids, joint := []string{entry.ID}, entry.ID
	if len(entry.Controllers) == 1 {
		ids, joint = leftBy(recs, copy), ""
	}
	for _, c := range entry.Controllers {
		entry.Actions = append(entry.Actions, t.act(plan, c, ids, joint))
	}
	plan.Remaining = slices.DeleteFunc(plan.Remaining, func(c RecommendationCopy) bool {
		if !t.moved[c.Location] {
			return false
		}
		c.Target, c.Reason, c.NextSteps, c.Hold, c.Becomes = t.at[c.Location], "clearing_controller_release", nil, "", ""
		entry.Covered = append(entry.Covered, c)
		plan.Covered = append(plan.Covered, c.Location)
		return true
	})
	slices.Sort(plan.Covered)
	if joint == "" {
		return
	}
	entry.Added = len(entry.Covered)
	plan.Joint = append(plan.Joint, entry.ID)
	p.joints = append(p.joints, entry)
}

// leftBy lists the recommendations that leave a location open.
func leftBy(recs []Recommendation, location string) []string {
	ids := []string{}
	for _, r := range recs {
		if slices.ContainsFunc(r.Remaining, func(c RecommendationCopy) bool { return c.Location == location }) {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

// declaration is the project's own declaration of a location, or nil.
func (t *together) declaration(location string) *Edge {
	for _, edge := range t.selecting(location) {
		if edge.From == "" {
			return &edge
		}
	}
	return nil
}

// act gives the plan the move of one member, or changes the one that the plan has, and returns it.
func (t *together) act(plan *ConsolidatedPlan, c JointController, ids []string, joint string) RecommendationAction {
	i := slices.IndexFunc(plan.Actions, func(a PlanAction) bool { return a.Location == c.Location && a.Target != "" })
	if i < 0 {
		a := RecommendationAction{Action: "child-refresh", Package: c.Name, Location: c.Location, Current: c.Current, Selectors: t.selecting(c.Location)}
		if root := t.declaration(c.Location); root != nil {
			a.Action, a.Declaration = rangeRefresh, root.Range
		}
		plan.Actions = append(plan.Actions, PlanAction{RecommendationAction: a})
		i = len(plan.Actions) - 1
	}
	a := &plan.Actions[i]
	if a.Target != c.Target {
		a.Target, a.ResolvesTo, a.ResolvesStatus = c.Target, "", ""
		a.ChangeSize = t.changeSize(a.Current, a.Target)
	}
	a.Recommendations = append(slices.Clone(a.Recommendations), ids...)
	if a.Joint == "" {
		a.Joint = joint
	}
	return a.RecommendationAction
}
