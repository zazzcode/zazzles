package digest

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// row is one action-table row (dependency, runtime or set) or one set member package.
type row struct {
	outsideMembers []string
	orderRequires  []string
	kind           string
	id             string
	name           string
	subject        *subject
	set            string
	class          string
	own            *ownAction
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
	// declaration is the project's own declaration that is in the way of an override.
	declaration *Declaration
	predicted   string
	plan        bool
	step        bool
	recs        []string
	peers       []string
	// undated holds the new packages the row installs whose publish time is unknown.
	undated []string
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
	// doubts say why the row's cleared count is not confirmed.
	doubts []Doubt
	// joint is the shown joint recommendation a dependency row is a member of.
	joint *jointGroup
}

// ownAction is the action a dependency row takes on its own declaration.
type ownAction struct {
	target, change string
	breaking       bool
	fromPlan       bool
	// projected marks a plan action that exists only on a projected Python line, so its target
	// needs the recommended runtime.
	projected       bool
	recommendations []string
	peers           []string
	// lower holds the step targets below the chosen one, which become minimum alternatives.
	lower []facts.RecommendationStep
	steps []facts.RecommendationStep
	// edits holds the IDs of the other declarations of the same location that the action
	// also edits, so the row's commands change every declaring manifest.
	edits []string
	// elsewhere holds the IDs of declarations of another location that the action also edits,
	// such as the parent's declaration that must admit the release a grandparent step installs;
	// no install command of the row's target changes them.
	elsewhere []string
	// uncommanded marks an action that edits a declaration no command of the row can change:
	// one of another location, or one that matches no declaration of the project.
	uncommanded bool
}

// allEdits lists the other declarations the action edits, saved as the record's action.edits:
// those of another copy first, then those of the row's own copy, each sorted. The list is cut
// from the end, and a declaration of the row's own copy can be found by the row's name and
// installed version, one of another package cannot.
func (o *ownAction) allEdits() []string {
	return appendUnique(sortedUnique(o.elsewhere, nil), sortedUnique(o.edits, nil)...)
}

// setEdits replaces the action's edited declarations.
func (o *ownAction) setEdits(e declarationEdits) {
	o.edits, o.elsewhere, o.uncommanded = e.same, e.elsewhere, e.uncommanded
}

// addEdits adds the edited declarations of another action at the same target.
func (o *ownAction) addEdits(e declarationEdits) {
	o.edits, o.elsewhere = sortedUnique(o.edits, e.same), sortedUnique(o.elsewhere, e.elsewhere)
	o.uncommanded = o.uncommanded || e.uncommanded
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
	if b.policy.Reads(x) && b.policy.Reads(y) {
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
	b.indexJoints(plan)
	reconciled := map[string]facts.PlanReconciliation{}
	for _, entry := range plan.Reconciled {
		if entry.Change == "covered" {
			reconciled[entry.Location] = entry
		}
	}
	actionRow := map[string]*row{}
	planTarget := map[pkgLoc]string{}
	for _, a := range plan.Actions {
		var r *row
		// Rule: a refresh of a copy only a recommendation's changed releases select moves with that
		// recommendation's controller row, so it is not a refresh-set member with its own command.
		if a.Action == "child-refresh" && reconciled[a.Location].MovedBy != "" {
			continue
		}
		// Rule: a child or intermediate refresh whose selectors all come from releases another plan
		// action installs, and which the locked release does not satisfy, runs when that action
		// does: the package manager selects it then. It is no refresh-set or parent-set member, and
		// the copies it clears belong to the row that moves the controller.
		if (a.Action == "child-refresh" || a.Action == "intermediate-refresh") && b.selectedByPlanMove(a, plan) {
			continue
		}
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
		// Rule: a direct move of a declared dependency's own copy to a release its declared range
		// admits needs no manifest edit (`manifest_edit` false), so it is a refresh of the package,
		// not a bump that rewrites the range.
		case a.Action == "range-refresh" || a.Action == "child-refresh" ||
			a.Action == "direct-upgrade" && b.declared(a.Location) && !a.ManifestEdit:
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
			b.noteJointMember(a, r)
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
		r.undated = appendUnique(r.undated, a.UndatedDependencies...)
		if actionRow[a.Location] == nil {
			actionRow[a.Location] = r
		}
		key := pkgLoc{a.Package, a.Location}
		planTarget[key] = b.higherOf(planTarget[key], a.Target)
		if b.movers[key] == nil {
			b.movers[key] = r
		}
	}
	for _, u := range plan.Unconfirmed {
		r := actionRow[u.Location]
		if r == nil && len(u.Recommendations) > 0 {
			r = b.recommendationRow(u.Recommendations[0], u.Location, plan, actionRow)
		}
		b.upgradeRows = append(b.upgradeRows, r)
	}
	covered := map[string]bool{}
	locations, back := slices.Clone(plan.Covered), b.comesBack()
	for _, location := range slices.Sorted(maps.Keys(back)) {
		if !back[location] {
			locations = append(locations, location)
		}
	}
	for _, location := range locations {
		covered[location] = true
		c := b.affected[location]
		if c == nil || c.cleared != nil || b.placeJointCopy(c) {
			continue
		}
		// Rule: a location the consolidated graph covers is cleared by the controller row of the
		// recommendation whose changed releases alone select it, else by its child-refresh row,
		// else by the controller action of the first recommendation the reconciliation names.
		r := actionRow[location]
		entry, ok := reconciled[location]
		if ok && entry.MovedBy != "" {
			r = b.recommendationRow(entry.MovedBy, location, plan, actionRow)
		}
		if r == nil && ok && len(entry.Recommendations) > 0 {
			r = b.recommendationRow(entry.Recommendations[0], location, plan, actionRow)
		}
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
	// Rule: a copy that becomes another locked copy has no steps of its own; when the row of a
	// plan action or step clears that copy, it clears this one too.
	for _, entry := range plan.Remaining {
		c, dest := b.affected[entry.Location], b.affected[entry.Becomes]
		if entry.Becomes != "" && c != nil && dest != nil && c.cleared == nil && c.reason == code(entry.Reason) &&
			len(entry.NextSteps) == 0 && dest.cleared != nil {
			c.reason, c.route, c.chained = "", Route{}, true
			b.clear(c, dest.cleared)
		}
	}
	return ""
}

// selectedByPlanMove reports whether every selector of a refresh comes from a release that
// another plan action installs (an action with a target other than a refresh of a locked
// copy), some selector excludes the release locked now, and the ranges locked now exclude the
// target, so the refresh is not admissible before that action.
func (b *projectBuilder) selectedByPlanMove(a facts.PlanAction, plan *facts.ConsolidatedPlan) bool {
	if len(a.Selectors) == 0 || b.policy.Match == nil || b.lockedRangesAdmit(a.Location, a.Target) {
		return false
	}
	excluded := false
	for _, selector := range a.Selectors {
		if selector.From == "" || !slices.ContainsFunc(plan.Actions, func(other facts.PlanAction) bool {
			return other.Location == selector.From && other.Target != "" && other.Action != "range-refresh" && other.Action != "child-refresh"
		}) {
			return false
		}
		if matches, supported := b.policy.Match(a.Current, selector.Range); supported && !matches {
			excluded = true
		}
	}
	return excluded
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
		if row := b.recommendationRow(id, location, plan, actionRow); row != nil {
			return row
		}
	}
	// A copy a superseded single recommendation covered is cleared by the joint member that
	// moves its controller.
	for _, excluded := range plan.Excluded {
		r := b.recs[excluded.Recommendation]
		if excluded.Reason != "superseded_by_joint" || r == nil || actionRow[r.Controller.To] == nil ||
			!slices.ContainsFunc(r.Covered, func(c facts.RecommendationCopy) bool { return c.Location == location }) {
			continue
		}
		return actionRow[r.Controller.To]
	}
	for _, id := range plan.Joint {
		if row := b.jointRow(id, location); row != nil {
			return row
		}
	}
	return nil
}

// recommendationRow is the row of a plan recommendation's controller action, else of its first
// moving action.
func (b *projectBuilder) recommendationRow(id, location string, plan *facts.ConsolidatedPlan, actionRow map[string]*row) *row {
	r := b.recs[id]
	if r == nil {
		return b.jointRow(id, location)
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
	return nil
}

func (b *projectBuilder) planOwnAction(r *row, a facts.PlanAction) {
	change := a.ChangeSize
	if change == "" {
		change = b.changeSize(a.Current, a.Target)
	}
	breaking := change == changeMajor || a.RefactorRequired
	edits := b.otherEdits(r.subject, a.Location, a.Target, a.ManifestEdits, false)
	if r.own != nil && r.own.fromPlan && b.compare(a.Target, r.own.target) <= 0 {
		r.own.recommendations = appendUnique(r.own.recommendations, a.Recommendations...)
		if b.compare(a.Target, r.own.target) == 0 {
			r.own.addEdits(edits)
		}
		return
	}
	r.own = &ownAction{target: a.Target, change: change, breaking: breaking, fromPlan: true, projected: a.Basis == "projected",
		recommendations: appendUnique(nil, a.Recommendations...), peers: a.UnmetPeers}
	r.own.setEdits(edits)
	r.plan = true
}

// declarationEdits sorts the other root declarations an action edits: same, of the action's
// location, which the row's install commands change; elsewhere, of another location; and
// uncommanded, set when any edit is one no install command of the row's target changes.
type declarationEdits struct {
	same, elsewhere []string
	uncommanded     bool
}

// otherEdits lists the declarations, other than the row's own, that an action edits: the root
// declarations among its edges. With excluding set (a step's selectors), a declaration of the
// action's location counts only when its range excludes the target, because only those need the
// edit; a declaration of another location is listed by the evaluator only when it excludes the
// release it must admit (the parent a grandparent step installs), so it always counts.
//
// Rule: an action that edits several declarations of one location (two members that declare the
// same version) is one row, whose commands edit every declaring manifest; the other
// declarations' rows point at it. An action that also edits a declaration of another location,
// or one that matches no declaration, has no command (installCommands), because the row's
// install of its own target does not change that declaration.
func (b *projectBuilder) otherEdits(own *subject, location, target string, edges []facts.Edge, excluding bool) declarationEdits {
	var out declarationEdits
	for _, e := range edges {
		if e.From != "" || e.Manifest == "" {
			continue
		}
		if excluding && e.To == location && b.policy.Match != nil {
			if matches, supported := b.policy.Match(target, e.Range); supported && matches {
				continue
			}
		}
		i := slices.IndexFunc(b.roots[e.To], func(root rootEdge) bool { return root.manifest == e.Manifest && root.name == e.Name })
		if i < 0 {
			out.uncommanded = true
			continue
		}
		s := b.subjectFor(b.roots[e.To][i])
		switch {
		case s.id == own.id:
		case e.To == location:
			out.same = appendUnique(out.same, s.id)
		default:
			out.elsewhere = appendUnique(out.elsewhere, s.id)
			out.uncommanded = true
		}
	}
	// pnpm keeps the locked copy of every manifest that is not edited, also when its range admits
	// the target, so the action edits each manifest that declares the location.
	if b.project.Ecosystem == model.EcosystemPNPM {
		for _, root := range b.roots[location] {
			if s := b.subjectFor(root); s.id != own.id {
				out.same = appendUnique(out.same, s.id)
			}
		}
	}
	slices.Sort(out.same)
	slices.Sort(out.elsewhere)
	return out
}

// sortedUnique is the sorted union of two ID lists.
func sortedUnique(list, more []string) []string {
	out := appendUnique(slices.Clone(list), more...)
	slices.Sort(out)
	return out
}

// installCommands is a row's own install: its declaration's command, then one for each other
// declaration of the location the action edits. When any declaration has no command the row has
// none, with the reason of the first such declaration in that order, so no row prints commands
// that leave a declaration it counts as cleared. An action that also edits a declaration no
// install of the row's target changes (uncommanded) has none, with template_not_implemented.
func (b *projectBuilder) installCommands(cc commandContext, s *subject, own *ownAction) ([]string, string) {
	if own.uncommanded {
		return nil, commandNotImpl
	}
	commands, reason := cc.installCommand(s, own.target, b.dir())
	if reason != "" {
		return nil, reason
	}
	for _, id := range own.edits {
		more, reason := cc.installCommand(b.subjects[id], own.target, b.dir())
		if reason != "" {
			return nil, reason
		}
		commands = append(commands, more...)
	}
	return commands, ""
}

// addMove merges a plan action or step into a package row: one record per name, locations
// merged, each location keeping its own target (the higher when a location is moved twice).
func (r *row) addMove(a facts.RecommendationAction, b *projectBuilder) {
	if a.Current != "" {
		r.from[a.Current] = true
	}
	r.undated = appendUnique(r.undated, a.UndatedDependencies...)
	target := a.Target
	if a.ResolvesTo != "" && (a.Action == "range-refresh" || a.Action == "child-refresh") {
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

// lockedRangesAdmit reports whether the ranges the locked dependents declare are all known and
// all admit the target, so a refresh reaches it before any other action moves.
func (b *projectBuilder) lockedRangesAdmit(location, target string) bool {
	if b.graph == nil {
		return false
	}
	edges := 0
	for _, e := range b.graph.Edges {
		if e.To != location || e.From == "" {
			continue
		}
		edges++
		if matches, supported := b.policy.Match(target, e.Range); e.Range == "" || !supported || !matches {
			return false
		}
	}
	return edges > 0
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
