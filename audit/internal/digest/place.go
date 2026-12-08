package digest

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// row is one action-table row (dependency, runtime or set) or one set member package.
type row struct {
	kind    string
	id      string
	name    string
	subject *subject
	set     string
	class   string
	own     *ownAction
	// package members: versions moved from, the highest target, the locations moved, and
	// each location's own move.
	from      map[string]bool
	to        string
	locations map[string]bool
	moves     map[string]move
	// commands and commandReason are a package or set row's commands, decided once every
	// row's position is known.
	commands      []string
	commandReason string
	predicted     string
	plan          bool
	step          bool
	recs          []string
	peers         []string
	// attributed holds the copies whose disposition names this row; clearSet the copies its
	// own action clears if it were the only action applied.
	attributed map[string]bool
	clearSet   map[string]bool
	members    []*row
	runtime    *facts.RuntimeBaseline
	rtTarget   string
	// Computed by order.
	standalone int
	claimed    []*copyInfo
	openAfter  int
	position   int
	worst      string
	scope      string
	via        string
	decision   bool
	// removed marks a remove-unused row (usage not-found); fallback is its class without
	// ladder rule 1.
	removed  bool
	fallback *fallbackRow
}

// ownAction is the action a dependency row takes on its own declaration.
type ownAction struct {
	target, change  string
	breaking        bool
	fromPlan        bool
	recommendations []string
	peers           []string
	// lower holds the step targets below the chosen one, which become minimum alternatives.
	lower []facts.RecommendationStep
	steps []facts.RecommendationStep
}

type pkgLoc struct{ pkg, location string }

// move is one location's installed version and its target.
type move struct{ from, to string }

func newRow(kind, id, name string) *row {
	return &row{kind: kind, id: id, name: name, attributed: map[string]bool{}, clearSet: map[string]bool{},
		from: map[string]bool{}, locations: map[string]bool{}, moves: map[string]move{}}
}

func (b *projectBuilder) depRow(s *subject) *row {
	if r := b.deps[s.id]; r != nil {
		return r
	}
	r := newRow(KindDependency, s.id, s.name)
	r.subject = s
	b.deps[s.id] = r
	return r
}

func (b *projectBuilder) packageRow(set, name string) *row {
	id := packageID(b.dir(), set, b.eco(), name)
	if r := b.packages[id]; r != nil {
		return r
	}
	r := newRow(KindPackage, id, name)
	r.set = set
	b.packages[id] = r
	return r
}

func (b *projectBuilder) compare(x, y string) int {
	if b.policy.Valid(x) && b.policy.Valid(y) {
		return b.policy.Compare(x, y)
	}
	switch {
	case x == y:
		return 0
	case x < y:
		return -1
	}
	return 1
}

func (b *projectBuilder) higherOf(x, y string) string {
	if x == "" || y != "" && b.compare(y, x) > 0 {
		return y
	}
	return x
}

// placePlan turns plan actions into rows and attributes each covered location to the row of
// the action that clears it. It returns a reason when a covered location cannot be placed.
func (b *projectBuilder) placePlan() string {
	plan := b.cand.Plan
	if plan == nil {
		return ""
	}
	actionRow := map[string]*row{}
	planTarget := map[pkgLoc]string{}
	for _, a := range plan.Actions {
		var r *row
		switch a.Action {
		case "runtime-upgrade":
			b.runtimeRow(a.RecommendationAction)
			continue
		case "dependency-resolution":
			if s := b.subjectAt(a.Location, a.Recommendations); s != nil && !slices.Contains(b.resolved[s.id], a.Package) {
				b.resolved[s.id] = append(b.resolved[s.id], a.Package)
			}
			continue
		}
		if a.Target == "" {
			continue
		}
		switch {
		case a.Action == "range-refresh" || a.Action == "child-refresh":
			r = b.packageRow(setRefresh, a.Package)
			r.addMove(a.RecommendationAction, b)
			r.plan = true
			r.recs = appendUnique(r.recs, a.Recommendations...)
			if a.ResolvesStatus != "" && a.ResolvesStatus != predictedClears {
				r.predicted = a.ResolvesStatus
			}
		case b.declared(a.Location):
			s := b.subjectAt(a.Location, a.Recommendations)
			r = b.depRow(s)
			b.planOwnAction(r, a)
		case b.admits(a.Location, a.Target):
			r = b.packageRow(setParent, a.Package)
			r.addMove(a.RecommendationAction, b)
			r.plan = true
			r.recs = appendUnique(r.recs, a.Recommendations...)
		default:
			r = b.packageRow(setOverride, a.Package)
			r.addMove(a.RecommendationAction, b)
			r.step = true
			r.recs = appendUnique(r.recs, a.Recommendations...)
		}
		r.peers = appendUnique(r.peers, a.UnmetPeers...)
		if actionRow[a.Location] == nil {
			actionRow[a.Location] = r
		}
		key := pkgLoc{a.Package, a.Location}
		planTarget[key] = b.higherOf(planTarget[key], a.Target)
		if b.movers[key] == nil {
			b.movers[key] = r
		}
	}
	covered := map[string]bool{}
	for _, location := range plan.Covered {
		covered[location] = true
		c := b.affected[location]
		if c == nil || c.cleared != nil {
			continue
		}
		r := actionRow[location]
		if r == nil {
			r = b.coveringRow(location, plan, actionRow)
		}
		if r == nil {
			return "a covered copy of project " + b.dir() + " is not cleared by any plan action"
		}
		b.clear(c, r)
	}
	chosen := map[pkgLoc]string{}
	for _, entry := range plan.Remaining {
		b.placeRemaining(entry, covered, planTarget, chosen)
	}
	return ""
}

// coveringRow attributes a covered location that no action moves (removed by its parent's
// target, or no longer routed) to the controller action of the first plan recommendation that
// covers it, else to that recommendation's first moving action.
func (b *projectBuilder) coveringRow(location string, plan *facts.ConsolidatedPlan, actionRow map[string]*row) *row {
	for _, id := range plan.Recommendations {
		r := b.recs[id]
		if r == nil || !slices.ContainsFunc(r.Covered, func(c facts.RecommendationCopy) bool { return c.Location == location }) {
			continue
		}
		if row := actionRow[r.Controller.To]; row != nil {
			return row
		}
		for _, a := range r.Actions {
			if a.Target != "" && actionRow[a.Location] != nil {
				return actionRow[a.Location]
			}
		}
		for _, a := range plan.Actions {
			if a.Target != "" && slices.Contains(a.Recommendations, id) && actionRow[a.Location] != nil {
				return actionRow[a.Location]
			}
		}
	}
	return nil
}

func (b *projectBuilder) planOwnAction(r *row, a facts.PlanAction) {
	change := a.ChangeSize
	if change == "" {
		change = b.policy.ChangeSize(a.Current, a.Target)
	}
	breaking := change == changeMajor || a.RefactorRequired
	if r.own != nil && r.own.fromPlan && b.compare(a.Target, r.own.target) <= 0 {
		r.own.recommendations = appendUnique(r.own.recommendations, a.Recommendations...)
		return
	}
	r.own = &ownAction{target: a.Target, change: change, breaking: breaking, fromPlan: true,
		recommendations: appendUnique(nil, a.Recommendations...), peers: a.UnmetPeers}
	r.plan = true
}

// addMove merges a plan action or step into a package row: one record per name, locations
// merged, each location keeping its own target (the higher when a location is moved twice).
func (r *row) addMove(a facts.RecommendationAction, b *projectBuilder) {
	if a.Current != "" {
		r.from[a.Current] = true
	}
	target := a.Target
	if a.ResolvesTo != "" && a.Action == "range-refresh" {
		target = b.higherOf(target, a.ResolvesTo)
	}
	r.to = b.higherOf(r.to, target)
	if a.Location != "" {
		r.locations[a.Location] = true
		if existing, ok := r.moves[a.Location]; !ok || b.compare(target, existing.to) > 0 {
			r.moves[a.Location] = move{from: a.Current, to: target}
		}
	}
}

// moveGroups lists the row's distinct (from, to) moves with their location counts.
func (b *projectBuilder) moveGroups(r *row) []Move {
	counts := map[move]int{}
	for _, m := range r.moves {
		counts[m]++
	}
	out := make([]Move, 0, len(counts))
	for m, n := range counts {
		out = append(out, Move{From: m.from, To: m.to, Locations: n})
	}
	slices.SortFunc(out, func(x, y Move) int {
		if c := b.compare(x.From, y.From); c != 0 {
			return c
		}
		return b.compare(x.To, y.To)
	})
	return out
}

// uniformTarget is the one target every moved location has, or "".
func uniformTarget(r *row) string {
	target := ""
	for _, m := range r.moves {
		switch {
		case target == "":
			target = m.to
		case target != m.to:
			return ""
		}
	}
	if len(r.moves) == 0 {
		return r.to
	}
	return target
}

// admits reports whether every dependent's range of a location admits the target, so the
// move is a refresh within the dependents' ranges rather than a forced version.
func (b *projectBuilder) admits(location, target string) bool {
	if b.graph == nil || b.policy.Match == nil {
		return true
	}
	for _, e := range b.graph.Edges {
		if e.To != location || e.From == "" || e.Range == "" {
			continue
		}
		if matches, supported := b.policy.Match(target, e.Range); supported && !matches {
			return false
		}
	}
	return true
}

func (b *projectBuilder) runtimeRow(a facts.RecommendationAction) {
	name := a.Package
	if b.cand.Runtime != nil && b.cand.Runtime.Runtime != "" {
		name = b.cand.Runtime.Runtime
	}
	if b.runtime == nil {
		b.runtime = newRow(KindRuntime, runtimeID(b.dir(), name), name)
		b.runtime.runtime = b.cand.Runtime
		b.runtime.plan = true
	}
	b.runtime.rtTarget = a.Target
}

func (b *projectBuilder) clear(c *copyInfo, r *row) {
	c.cleared = r
	r.attributed[c.c.Location] = true
}

func (b *projectBuilder) leave(c *copyInfo, reason string, route Route) {
	c.reason, c.route = reason, route
}

// placeRemaining applies the contradiction guard to one remaining entry's next steps, in
// their order, then chooses its route by the preference order and places the copy.
func (b *projectBuilder) placeRemaining(entry facts.RecommendationCopy, covered map[string]bool, planTarget, chosen map[pkgLoc]string) {
	if covered[entry.Location] {
		b.dropped += len(entry.NextSteps)
		return
	}
	c := b.affected[entry.Location]
	if c == nil || c.cleared != nil || c.reason != "" {
		return
	}
	var kept []facts.RecommendationStep
	var joiner *row
	var joined facts.RecommendationStep
	for _, step := range entry.NextSteps {
		drop, mover := b.contradicts(step, planTarget, chosen)
		switch {
		case mover != nil:
			if joiner == nil {
				joiner, joined = mover, step
			}
		case drop:
			b.dropped++
		default:
			kept = append(kept, step)
		}
	}
	if joiner != nil {
		b.join(c, joiner, joined)
		return
	}
	if len(entry.NextSteps) > 0 && len(kept) == 0 {
		b.leave(c, ReasonContradicts, Route{Class: ClassNone, Package: c.c.Name, Change: changeNone})
		return
	}
	step, rank := b.pick(kept, c)
	switch rank {
	case rankRefresh:
		r := b.packageRow(setRefresh, step.Package)
		r.addMove(stepAction(step), b)
		r.step = true
		b.choose(chosen, step, r)
		b.clear(c, r)
	case rankParent, rankParentBreaking:
		s := b.subjectAt(step.Location, nil)
		r := b.depRow(s)
		if r.own != nil && r.own.fromPlan {
			b.higher[s.id] = append(b.higher[s.id], step)
			b.leave(c, ReasonHigherStep, b.stepRoute(step, c))
			return
		}
		b.stepOwnAction(r, step)
		b.choose(chosen, step, r)
		b.clear(c, r)
	case rankOverride, rankOverrideBreaking:
		r := b.packageRow(setOverride, step.Package)
		r.addMove(stepAction(step), b)
		r.step = true
		r.predicted = predictedUnknown
		b.choose(chosen, step, r)
		b.clear(c, r)
	case rankReplace, rankBlocked:
		reason := step.Reason
		if reason == "" {
			reason = entry.Reason
		}
		b.leave(c, code(reason), b.stepRoute(step, c))
	default:
		route := Route{Class: ClassNone, Package: c.c.Name, Change: changeNone}
		if len(kept) > 0 {
			route = b.stepRoute(kept[0], c)
		}
		b.leave(c, code(entry.Reason), route)
	}
}

// choose records the route a step takes, so later steps at the same package and location
// are judged against it.
func (b *projectBuilder) choose(chosen map[pkgLoc]string, step facts.RecommendationStep, r *row) {
	key := pkgLoc{step.Package, step.Location}
	chosen[key] = b.higherOf(chosen[key], step.Target)
	if b.compare(step.Target, chosen[key]) == 0 || b.movers[key] == nil {
		b.movers[key] = r
	}
}

// join clears a copy whose step a move at the same package and location already reaches: the
// copy joins that move, whichever came first in the file. A lower parent step joining a
// step-derived dependency action is kept as a lower target, as when it came first.
func (b *projectBuilder) join(c *copyInfo, r *row, step facts.RecommendationStep) {
	if r.kind == KindDependency && r.own != nil && !r.own.fromPlan && (step.Action == "parent-upgrade" || step.Action == "manifest-edit") {
		b.stepOwnAction(r, step)
	}
	b.clear(c, r)
}

func stepAction(s facts.RecommendationStep) facts.RecommendationAction {
	target := s.Target
	if s.Action == "refresh" && s.ResolvesTo != "" {
		target = s.ResolvesTo
	}
	return facts.RecommendationAction{Action: s.Action, Package: s.Package, Location: s.Location, Current: s.Current, Target: target}
}

// stepOwnAction promotes a parent or manifest step naming a dependency without an own plan
// action: the highest target is the action, each lower target an alternative of kind minimum.
func (b *projectBuilder) stepOwnAction(r *row, step facts.RecommendationStep) {
	r.step = true
	if r.own == nil {
		r.own = &ownAction{target: step.Target, change: stepChange(step, b), breaking: stepBreaking(step), steps: []facts.RecommendationStep{step}}
		return
	}
	r.own.steps = append(r.own.steps, step)
	switch c := b.compare(step.Target, r.own.target); {
	case c > 0:
		previous := r.own.target
		r.own.lower = append(r.own.lower, facts.RecommendationStep{Package: step.Package, Target: previous, ChangeSize: r.own.change})
		r.own.target, r.own.change, r.own.breaking = step.Target, stepChange(step, b), stepBreaking(step)
	case c < 0:
		r.own.lower = append(r.own.lower, step)
	}
}

func stepChange(s facts.RecommendationStep, b *projectBuilder) string {
	if s.ChangeSize != "" {
		return s.ChangeSize
	}
	if s.Current != "" && s.Target != "" {
		return b.policy.ChangeSize(s.Current, s.Target)
	}
	return changeUnknown
}

func stepBreaking(s facts.RecommendationStep) bool {
	return s.ChangeSize == changeMajor || s.RefactorRequired
}

// contradicts is the guard. A step a move at that package and location already reaches (a
// selected action at the same or a higher target, or an earlier chosen route at a higher one)
// returns that move's row: the copy joins it. A step whose current release differs from what
// the plan leaves there is dropped.
func (b *projectBuilder) contradicts(s facts.RecommendationStep, planTarget, chosen map[pkgLoc]string) (bool, *row) {
	key := pkgLoc{s.Package, s.Location}
	if s.Target != "" {
		if t, ok := planTarget[key]; ok && b.compare(s.Target, t) <= 0 {
			return true, b.movers[key]
		}
		if t, ok := chosen[key]; ok && b.compare(s.Target, t) < 0 {
			return true, b.movers[key]
		}
	}
	if s.Current == "" || s.Location == "" {
		return false, nil
	}
	left := planTarget[key]
	if left == "" && b.nameAt(s.Location) == s.Package {
		left = b.versionAt(s.Location)
	}
	return left != "" && left != s.Current, nil
}

// Route preference ranks, first available wins.
const (
	rankNone = iota
	rankRefresh
	rankParent
	rankOverride
	rankParentBreaking
	rankOverrideBreaking
	rankReplace
	rankBlocked
)

// pick chooses a left copy's route: refresh, a parent move without a breaking boundary, an
// override without one, a parent move across one, an override across one, replace. A parent
// step naming a package that is not a declared dependency is not chosen, and an override is
// never written into a vendored copy.
func (b *projectBuilder) pick(steps []facts.RecommendationStep, c *copyInfo) (facts.RecommendationStep, int) {
	best, bestRank := facts.RecommendationStep{}, rankNone
	for _, s := range steps {
		rank := rankNone
		switch s.Action {
		case "refresh":
			if s.ResolvesStatus == predictedClears && s.Target != "" {
				rank = rankRefresh
			}
		case "parent-upgrade", "manifest-edit":
			if s.Target != "" && b.declared(s.Location) {
				rank = rankParent
				if stepBreaking(s) {
					rank = rankParentBreaking
				}
			}
		case "override":
			if s.Target != "" && (c.c.Bundled == nil || !*c.c.Bundled) {
				rank = rankOverride
				if stepBreaking(s) {
					rank = rankOverrideBreaking
				}
			}
		case "replace":
			rank = rankReplace
		case "upgrade-blocked":
			rank = rankBlocked
		}
		if rank != rankNone && (bestRank == rankNone || rank < bestRank) {
			best, bestRank = s, rank
		}
	}
	return best, bestRank
}

// stepRoute is the route object of a step: its class, the package it acts on, its target and
// change size.
func (b *projectBuilder) stepRoute(s facts.RecommendationStep, c *copyInfo) Route {
	route := Route{Package: s.Package, Target: s.Target, Change: s.ChangeSize}
	switch s.Action {
	case "refresh":
		route.Class = ClassRefresh
	case "override":
		route.Class = ClassOverride
	case "replace":
		route.Class, route.Target = ClassReplace, ""
	case "upgrade-blocked":
		route.Class = ClassNone
	default:
		switch {
		case stepBreaking(s):
			route.Class = ClassMajor
		case s.Package == c.c.Name:
			route.Class = ClassBump
		default:
			route.Class = ClassParent
		}
	}
	if route.Change == "" {
		route.Change = changeUnknown
		if route.Class == ClassReplace || route.Class == ClassNone {
			route.Change = changeNone
		}
	}
	return route
}

// placeLeftovers leaves every affected copy the plan did not place: without a path it is
// unattributed; otherwise candidate evaluation did not reach it.
func (b *projectBuilder) placeLeftovers() {
	for _, c := range b.ordered {
		if c.cleared != nil || c.reason != "" {
			continue
		}
		reason := ReasonNotEvaluated
		if len(c.subjects) == 0 {
			reason = ReasonUnattributed
		}
		b.leave(c, reason, Route{Class: ClassNone, Package: c.c.Name, Change: changeNone})
	}
}

// dependencyRows gives every declared dependency that reaches an affected copy a row.
func (b *projectBuilder) dependencyRows() {
	for _, c := range b.ordered {
		for _, id := range c.subjects {
			b.depRow(b.subjects[id])
		}
	}
	for _, id := range slices.Sorted(maps.Keys(b.subjects)) {
		if r := b.deps[id]; r != nil && r.own == nil && len(b.reachable(id)) == 0 {
			delete(b.deps, id)
		}
	}
}

func appendUnique(list []string, values ...string) []string {
	for _, v := range values {
		if v != "" && !slices.Contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}

// reconcileOwnMoves settles a declared dependency whose own copy a refresh or parent set also
// moves. When the set's target is at or above the dependency's own target, the dependency has
// no own action for that move and its copies are cleared by the set member; when its own
// target is higher, the own action stays and the set no longer names that location.
func (b *projectBuilder) reconcileOwnMoves() {
	for _, id := range slices.Sorted(maps.Keys(b.deps)) {
		d := b.deps[id]
		if d.own == nil {
			continue
		}
		location := d.subject.location
		for _, pid := range slices.Sorted(maps.Keys(b.packages)) {
			p := b.packages[pid]
			mv, ok := p.moves[location]
			if !ok || p.set == setOverride || d.own == nil {
				continue
			}
			if b.compare(mv.to, d.own.target) >= 0 {
				for loc := range d.attributed {
					b.clear(b.affected[loc], p)
				}
				d.attributed, d.own, d.step, d.plan = map[string]bool{}, nil, false, false
				continue
			}
			delete(p.moves, location)
			delete(p.locations, location)
			if p.attributed[location] {
				delete(p.attributed, location)
				b.clear(b.affected[location], d)
			}
			p.from = map[string]bool{}
			for _, m := range p.moves {
				p.from[m.from] = true
			}
			if len(p.moves) == 0 {
				for loc := range p.attributed {
					b.clear(b.affected[loc], d)
				}
				delete(b.packages, pid)
			}
		}
	}
}
