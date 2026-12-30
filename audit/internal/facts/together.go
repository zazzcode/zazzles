package facts

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// originConflict is the origin of a set of packages whose releases refuse each other's versions of today.
const originConflict = "conflict"

// reasonSetLimit says that the search for such a set gave up before it had tried every release.
const reasonSetLimit = "set_search_limit"

// reasonSetWorse says that such a set exists, and that with it the project would end with a conflict or an
// affected version that it does not have otherwise.
const reasonSetWorse = "set_ends_worse"

// togetherVisits is how many releases the search tries for one set. It is a variable so tests can lower it.
var togetherVisits = 2000

// together moves a copy that the plan leaves open although a release fixes it, with the packages that must
// move too. A single move is judged against the versions of today. A package manager that installs one
// version of each package judges a set of versions against each other, so the move is possible when every
// package that is in the way has a release that fits too.
type together struct {
	*coordinatedSearch
	// at is the version of each location that moves, and moved are the locations of the set being tried.
	at    map[string]string
	moved map[string]bool
	// fixed are the locations that keep their release from here on: once the sets are found, all that an
	// action moves.
	fixed map[string]bool
	// here are the packages that are still there at the end, with those that the set being tried needs.
	here map[string]bool
	// loose are the locations that nothing leads to today, and copies the affected ones.
	loose  []string
	copies map[string]Copy
	// read holds the claims of each release that was looked at.
	read map[string][]claim
	// left is how many releases may still be tried for the set, and spent says that one more was wanted.
	left  int
	spent bool
	// worse is the package for which the end of the set being tried is worse than without it.
	worse string
}

// Rule: when the fixed release of a copy that the plan leaves open conflicts with an installed version, or
// nothing is known to be in its way, the copy moves, together with the packages that are in the way. Each
// takes the highest release of its line that every declaration admits, that no advisory names, and that
// refuses none of the others, as the plan has them by then. A package that the plan moves already can go
// higher, and its action then has the new release. Every package moves at most once in a set and only up, so
// the search ends. A set is taken when the project after every move has no conflict and no affected package
// that it does not have without the set. What the run cannot read, or a declaration of the project excludes,
// leaves the copy open as before.
//
// Then no action changes any more. The project after every move says which other packages have to follow,
// which copies are fixed, and what does not go together.
//
// npm, pnpm and Yarn are left out: they install several versions of a package, so a version of one copy
// says nothing about the others, and a release there has no conflicts with the rest of the project. What
// their releases bring back is followed by selectedAgain.
func (p *planSearch) together(plan *ConsolidatedPlan, recs []Recommendation) {
	if p == nil || p.search == nil || p.search.policy == nil || plan == nil {
		return
	}
	if p.search.policy.NPM {
		p.selectedAgain(plan)
		return
	}
	if p.search.source == nil {
		return
	}
	t := &together{coordinatedSearch: &coordinatedSearch{candidateSearch: p.search}, at: map[string]string{},
		copies: map[string]Copy{}, read: map[string][]claim{}}
	for _, copy := range p.affected {
		t.copies[copy.Location] = copy
	}
	reached := t.end().here
	for _, location := range slices.Sorted(maps.Keys(t.graph.nodes)) {
		if !reached[location] {
			t.loose = append(t.loose, location)
		}
	}
	for _, a := range plan.Actions {
		if before, two := t.at[a.Location]; a.Target != "" && a.Location != "" && (!two || t.newer(before, a.Target)) {
			t.at[a.Location] = a.Target
		}
	}
	tried := map[string]bool{}
	for again := true; again; {
		again = false
		for _, copy := range slices.Clone(plan.Remaining) {
			target := ownTarget(copy)
			if target == "" || tried[copy.Location] || !slices.ContainsFunc(plan.Remaining, func(c RecommendationCopy) bool { return c.Location == copy.Location }) {
				continue
			}
			before := maps.Clone(t.at)
			if t.set(copy.Location, target) {
				again = true
				t.join(p, plan, before, copy.Location, recs)
				continue
			}
			switch {
			case t.spent:
				p.setLimit = true
				plan.leftOut(copy.Location, reasonSetLimit, "")
			case t.worse != "":
				node := t.graph.nodes[t.worse]
				plan.leftOut(copy.Location, reasonSetWorse, node.Name+" "+node.Version)
			}
			tried[copy.Location] = t.spent
		}
	}
	t.finish(plan, recs)
}

// set looks for the releases of one location and of what is in its way with which the project ends no
// worse than before. A package that only the new release brings back moves too, when that helps.
func (t *together) set(location, line string) bool {
	before := t.end()
	t.moved, t.left, t.spent, t.worse = map[string]bool{}, togetherVisits, false, ""
	t.here = before.here
	return t.settle(location, line, func() bool {
		for {
			after := t.end()
			worse := after.worseThan(before)
			if worse == nil {
				return true
			}
			t.here = after.here
			if !slices.ContainsFunc(worse, func(at string) bool { return t.settle(at, t.version(at), nil) }) {
				t.worse = cmp.Or(t.worse, worse[0])
				return false
			}
		}
	})
}

// leftOut writes why a set was not taken as the reason of the step, with the package that is in the way.
func (plan *ConsolidatedPlan) leftOut(location, reason, other string) {
	for i := range plan.Remaining {
		c := &plan.Remaining[i]
		if c.Location != location {
			continue
		}
		c.NextSteps = slices.Clone(c.NextSteps)
		for n, step := range c.NextSteps {
			if !fixesOwn(*c, step) {
				continue
			}
			_, today, _ := strings.Cut(step.Reason, "conflicting_dependency:")
			c.NextSteps[n] = RecommendationStep{Action: "upgrade-blocked", Package: step.Package, Location: location, Target: step.Target,
				Reason: strings.TrimSuffix(reason+":"+cmp.Or(other, today), ":"), Release: step.Release}
		}
	}
}

// finish reads the packages that follow and the copies that are fixed from the project after every move.
func (t *together) finish(plan *ConsolidatedPlan, recs []Recommendation) {
	t.fixed = map[string]bool{}
	for location := range t.at {
		t.fixed[location] = true
	}
	for i := range plan.Actions { // Two actions can move one package.
		if a := &plan.Actions[i]; t.fixed[a.Location] && a.Target != "" {
			t.move(a, t.at[a.Location])
		}
	}
	follow := t.followers(plan, recs, nil)
	fit, refusals := t.fit()
	if !maps.Equal(fit.at, t.at) {
		at := maps.Clone(fit.at)
		for _, r := range refusals { // What has no release that fits is listed without one.
			at[r.at], at[r.to] = fit.at[r.at], fit.at[r.to]
		}
		follow = t.followers(plan, recs, at)
	}
	for i, locations := range follow {
		for _, location := range locations {
			node := t.graph.nodes[location]
			plan.Actions[i].Follows = append(plan.Actions[i].Follows, Follower{Package: node.Name, Location: location, Current: node.Version, Target: t.at[location]})
		}
	}
	e := t.end()
	left := false // An affected package is gone, and what is open could bring it back.
	for _, location := range slices.Clone(plan.Covered) {
		copy, known := t.copies[location]
		left = left || known && !e.here[location]
		if known && e.affected[location] {
			plan.putBack(t.copyEvidence(copy, nil, t.version(location), ReasonSelectedAgain), t.because(plan, location))
		}
	}
	for _, copy := range slices.Clone(plan.Remaining) {
		if c, known := t.copies[copy.Location]; known && !e.affected[copy.Location] && (e.here[copy.Location] || len(e.open) == 0) {
			plan.countFixed(t.copyEvidence(c, nil, t.at[copy.Location], ""), t.because(plan, copy.Location))
		}
	}
	doubt := func(location, other, reason, refuses string) {
		at := plan.stepOf(location)
		u := PlanUnconfirmed{at, "", other, reason, plan.recommendationsAt(at), refuses}
		if !slices.ContainsFunc(plan.Unconfirmed, func(o PlanUnconfirmed) bool {
			return o.Location == at && o.Package == other && o.Reason == reason && o.Refuses == refuses
		}) {
			plan.Unconfirmed = append(plan.Unconfirmed, u)
		}
	}
	for _, r := range refusals {
		for _, side := range [][2]string{{r.at, r.claim.name}, {r.to, r.name}} {
			if t.at[side[0]] != "" {
				doubt(side[0], side[1], ReasonCanBeRefused, fit.says(r))
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(e.open)) {
		refused := slices.ContainsFunc(refusals, func(r refusal) bool { return r.claim.name == name })
		if o := e.open[name]; o.inPlan || left && !refused {
			doubt(o.from, name, projectionIncomplete, "")
		}
	}
}

// putBack lists a copy that the plan counted as fixed under what stays open.
func (plan *ConsolidatedPlan) putBack(copy RecommendationCopy, recommendations []string) {
	plan.Covered = slices.DeleteFunc(plan.Covered, func(at string) bool { return at == copy.Location })
	plan.Remaining = append(plan.Remaining, copy)
	plan.Reconciled = append(plan.Reconciled, PlanReconciliation{Location: copy.Location, Name: copy.Name, Version: copy.Version,
		Change: "uncovered", Reason: ReasonSelectedAgain, Recommendations: recommendations})
	slices.SortStableFunc(plan.Remaining, func(a, b RecommendationCopy) int { return strings.Compare(a.Location, b.Location) })
	slices.SortStableFunc(plan.Reconciled, func(a, b PlanReconciliation) int { return strings.Compare(a.Location, b.Location) })
}

// countFixed counts a copy that the plan left open as fixed, because it follows or leaves the project.
func (plan *ConsolidatedPlan) countFixed(copy RecommendationCopy, recommendations []string) {
	plan.Remaining = slices.DeleteFunc(plan.Remaining, func(c RecommendationCopy) bool { return c.Location == copy.Location })
	plan.Covered = append(plan.Covered, copy.Location)
	slices.Sort(plan.Covered)
	reason := "removed_by_target"
	if copy.Target != "" {
		reason = "clearing_controller_release"
	}
	plan.Reconciled = append(plan.Reconciled, PlanReconciliation{Location: copy.Location, Name: copy.Name, Version: copy.Version,
		Change: "covered", Reason: reason, Recommendations: recommendations})
	slices.SortStableFunc(plan.Reconciled, func(a, b PlanReconciliation) int { return strings.Compare(a.Location, b.Location) })
}

// stepOf is the location of the action that moves a location, itself or with what follows.
func (plan *ConsolidatedPlan) stepOf(location string) string {
	for _, a := range plan.Actions {
		if slices.ContainsFunc(a.Follows, func(f Follower) bool { return f.Location == location }) {
			return a.Location
		}
	}
	return location
}

func (plan *ConsolidatedPlan) recommendationsAt(location string) []string {
	ids := []string{}
	for _, a := range plan.Actions {
		if a.Location == location {
			ids = append(ids, a.Recommendations...)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// because lists the recommendations whose release needs a location, or all when none of them does itself.
func (t *together) because(plan *ConsolidatedPlan, location string) []string {
	var ids []string
	for _, from := range slices.Sorted(maps.Keys(t.fixed)) {
		all, _ := t.claims(from)
		if slices.ContainsFunc(all, func(c claim) bool { return c.needs && c.name == t.graph.nodes[location].Name }) {
			ids = append(ids, plan.recommendationsAt(from)...)
		}
	}
	if len(ids) == 0 {
		ids = slices.Clone(plan.Recommendations)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// follows lists the locations that no action moves and that do not go with the release of one, or with what
// follows it, each at the first action that needs it, and moves them. The release is the one that the
// recommendations expect, or else the highest one that fits, by the rule for a set. Without either the
// location keeps the version of today, and its release is not known.
func (t *together) follows(a PlanAction, recs []Recommendation, named map[string]bool, at map[string]string) (out []string) {
	if !t.fixed[a.Location] || a.Target == "" {
		return nil
	}
	here := func(location string) bool { return location == a.Location || slices.Contains(out, location) }
	for {
		clashes := slices.SortedFunc(maps.Keys(t.end().clashes), compareClashes)
		other := ""
		for _, c := range clashes {
			for _, pair := range [][2]string{{c.from, c.to}, {c.to, c.from}} {
				_, listed := at[pair[1]]
				if other == "" && here(pair[0]) && !t.fixed[pair[1]] && !named[pair[1]] && (at == nil || listed) {
					other = pair[1]
				}
			}
		}
		if other == "" {
			return out
		}
		before := maps.Clone(t.at)
		if at == nil {
			t.lead(other, expectedAt(recs, a.Recommendations, other))
		} else if at[other] != "" {
			t.at[other] = at[other]
		}
		for _, location := range slices.Sorted(maps.Keys(t.graph.nodes)) {
			if !named[location] && (location == other || t.at[location] != before[location]) {
				named[location], out = true, append(out, location)
			}
		}
	}
}

// followers moves what has to move with each action, and lists it. With at, the releases are decided already, and
// what moves only for another follower is listed at the last action.
func (t *together) followers(plan *ConsolidatedPlan, recs []Recommendation, at map[string]string) [][]string {
	named, out := map[string]bool{}, make([][]string, len(plan.Actions))
	maps.DeleteFunc(t.at, func(location, _ string) bool { return !t.fixed[location] })
	last := 0
	for i, a := range plan.Actions {
		if out[i] = t.follows(a, recs, named, at); t.fixed[a.Location] && a.Target != "" {
			last = i
		}
	}
	for _, location := range slices.Sorted(maps.Keys(at)) {
		if at[location] != "" && !t.fixed[location] && !named[location] {
			t.at[location], out[last] = at[location], append(out[last], location)
		}
	}
	return out
}

// lead moves a location that no action moves to a release that goes with everything else, if there is one.
func (t *together) lead(location, expected string) {
	before, at := t.end(), maps.Clone(t.at)
	if expected != "" {
		t.at[location] = expected
		if after := t.end(); after.worseThan(before) == nil && !after.refuses(location) {
			return
		}
		t.at = maps.Clone(at)
	}
	if !t.set(location, t.graph.nodes[location].Version) || t.end().refuses(location) {
		t.at = at
	}
}

// expectedAt is the release that the recommendations of an action expect at a location that they cover, or "".
func expectedAt(recs []Recommendation, ids []string, location string) string {
	for _, r := range recs {
		for _, c := range r.Covered {
			if slices.Contains(ids, r.ID) && c.Location == location && c.Target != "" {
				return c.Target
			}
		}
	}
	return ""
}

// ownTarget is the release that fixes a copy, when only a conflict with an installed package or nothing
// known is in its way, or "".
func ownTarget(copy RecommendationCopy) string {
	for _, step := range copy.NextSteps {
		if fixesOwn(copy, step) {
			return step.Target
		}
	}
	return ""
}

func fixesOwn(copy RecommendationCopy, step RecommendationStep) bool {
	return step.Location == copy.Location && (step.Action == "refresh" ||
		step.Action == "upgrade-blocked" && strings.HasPrefix(step.Reason, "conflicting_dependency:"))
}

// version is the one that the plan has at a location by now.
func (t *together) version(location string) string {
	if version, ok := t.at[location]; ok {
		return version
	}
	return t.graph.nodes[location].Version
}

// release is the one that the plan has at a location, for one that moves.
func (t *together) release(location string) Release {
	node := t.graph.nodes[location]
	node.Location = location
	return t.snapshot(node).Releases[t.at[location]]
}

// settle moves a location to the highest release of the line of from that fits, and with it every package
// that is in its way. With accept, that has the last word on a release. It leaves the plan as it was when
// there is none.
func (t *together) settle(location, line string, accept func() bool) bool {
	node := t.graph.nodes[location]
	node.Location = location
	if t.moved[location] || t.fixed[location] || !node.Public {
		return false
	}
	snapshot := t.snapshot(node)
	for _, version := range slices.Backward(t.versions(snapshot)) {
		if !t.newer(t.version(location), version) || !t.policy.Stable(version) || !t.compatible(line, version) {
			continue
		}
		if t.spent = !spendVisit(&t.left); t.spent {
			return false
		}
		if !t.allowed(node, version, snapshot.Releases[version]) {
			continue
		}
		at, moved, here := maps.Clone(t.at), maps.Clone(t.moved), maps.Clone(t.here)
		t.at[location], t.moved[location] = version, true
		if t.clearWay(location) && (accept == nil || accept()) {
			return true
		}
		t.at, t.moved, t.here = at, moved, here
	}
	return false
}

// allowed says whether a package may move to a release at all, whatever the others do.
func (t *together) allowed(node Node, version string, release Release) bool {
	for _, edge := range t.graph.incoming[node.Location] {
		if edge.From == "" && edge.ExcludedBy == "" {
			if outcome, _ := t.checkSelector(node, version, edge, false); outcome != clears {
				return false
			}
		}
	}
	eligibility, _ := t.eligibility(node, version, release, false)
	status, _ := t.proposedAdvisories(node, version)
	return t.policy.Stable(version) && eligibility == "eligible" && status == clears && t.overrideChange(node, version) == ""
}

// clearWay moves every package that refuses the release at a location, or that it refuses, until none is left.
func (t *together) clearWay(location string) bool {
	for {
		others, known := t.inTheWay(location)
		if !known {
			return false
		}
		if len(others) == 0 {
			return true
		}
		if !t.settle(others[0], t.version(others[0]), nil) {
			return false
		}
	}
}

// inTheWay lists the locations whose version by now does not go with the one at a location: one that it
// refuses or does not accept as a dependency, and one that refuses it or needs another version of it.
// known is false when that cannot be told, or when what refuses the release does not move.
func (t *together) inTheWay(location string) (others []string, known bool) {
	node, version := t.graph.nodes[location], t.version(location)
	claims, known := t.claims(location)
	if !known || len(t.graph.byName[node.Name]) != 1 {
		return nil, false
	}
	judge := func(other string, c claim, version string) {
		ok, understood := t.meets(c, version)
		if known = known && understood; understood && !ok && !slices.Contains(others, other) {
			others = append(others, other)
		}
	}
	for _, c := range claims {
		switch installed := t.graph.byName[c.name]; {
		case len(installed) > 1:
			known = false // The rule is for one version of each package.
		case len(installed) == 0 && c.needs:
			if status, _ := t.resolvedAdvisories(Edge{Name: c.name, Kind: "prod", Range: c.selector}); status != clears {
				known = false
			}
		case len(installed) == 1 && installed[0] != location && (c.needs || t.here[installed[0]]):
			t.here[installed[0]] = true
			judge(installed[0], c, t.version(installed[0]))
		}
	}
	for _, edge := range t.graph.incoming[location] {
		if edge.From == "" && edge.ExcludedBy == "" {
			if outcome, _ := t.checkSelector(node, version, edge, false); outcome != clears {
				return nil, false
			}
		}
	}
	from := slices.Concat(t.graph.conflictors[node.Name], slices.Collect(maps.Keys(t.at)))
	for _, edge := range t.graph.incoming[location] {
		from = append(from, edge.From)
	}
	slices.Sort(from)
	for _, other := range slices.Compact(from) {
		if other == "" || other == location || !t.here[other] && !t.moved[other] {
			continue
		}
		all, _ := t.claims(other)
		for _, c := range all {
			if c.name == node.Name {
				judge(other, c, version)
			}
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
	for _, location := range slices.Sorted(maps.Keys(before)) {
		if t.moved[location] {
			continue
		}
		version := t.at[location]
		delete(t.at, location)
		for moved := range t.moved {
			others, _ := t.inTheWay(moved)
			members[location] = members[location] || slices.Contains(others, location)
		}
		t.at[location] = version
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
		entry.ReleaseEvidence = append(entry.ReleaseEvidence, t.releaseEvidence(node, releaseChoice{target, t.release(location)}))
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
	t.moveFurther(p, plan)
	if joint == "" {
		return
	}
	entry.Added = len(entry.Covered)
	plan.Joint = append(plan.Joint, entry.ID)
	p.joints = append(p.joints, entry)
}

// moveFurther writes the release that the plan has now into the picked sets that were found before.
func (t *together) moveFurther(p *planSearch, plan *ConsolidatedPlan) {
	for i := range p.joints {
		j := &p.joints[i]
		if !slices.Contains(plan.Joint, j.ID) {
			continue
		}
		for n := range j.Controllers {
			if c := &j.Controllers[n]; t.moved[c.Location] {
				c.Target = t.at[c.Location]
				j.ReleaseEvidence[n] = t.releaseEvidence(t.graph.nodes[c.Location], releaseChoice{c.Target, t.release(c.Location)})
			}
		}
		for n := range j.Actions {
			if a := &j.Actions[n]; t.moved[a.Location] && a.Target != "" {
				a.Target, a.ChangeSize = t.at[a.Location], t.changeSize(a.Current, t.at[a.Location])
			}
		}
		for n := range j.Covered {
			if c := &j.Covered[n]; t.moved[c.Location] && c.Target != "" {
				c.Target = t.at[c.Location]
			}
		}
	}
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

// move gives an action another release.
func (t *together) move(a *PlanAction, target string) {
	if a.Target != target {
		a.Target, a.ResolvesTo, a.ResolvesStatus = target, "", ""
		a.ChangeSize = t.changeSize(a.Current, target)
	}
}

// act gives the plan the move of one member, or changes the one that the plan has, and returns it.
func (t *together) act(plan *ConsolidatedPlan, c JointController, ids []string, joint string) RecommendationAction {
	i := slices.IndexFunc(plan.Actions, func(a PlanAction) bool { return a.Location == c.Location && a.Target != "" })
	if i < 0 {
		a := RecommendationAction{Action: "child-refresh", Package: c.Name, Location: c.Location, Current: c.Current, Selectors: t.selecting(c.Location)}
		if root := t.declaration(c.Location); root != nil {
			a.Action, a.Declaration = rangeRefresh, root.Range
		}
		plan.Actions = append(plan.Actions, PlanAction{RecommendationAction: a, Recommendations: []string{}})
		i = len(plan.Actions) - 1
	}
	a := &plan.Actions[i]
	t.move(a, c.Target)
	a.Recommendations = append(slices.Clone(a.Recommendations), ids...)
	if a.Joint == "" {
		a.Joint = joint
	}
	return a.RecommendationAction
}
