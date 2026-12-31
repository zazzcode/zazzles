package facts

import (
	"maps"
	"slices"
	"strings"
)

// Holds on a plan remaining entry that the consolidated graph could not answer.
const (
	holdGraphUnknown = "consolidated_graph_unknown"
	holdConflict     = "consolidated_conflict"
	holdLimit        = "consolidated_limit"
	holdIdentity     = "consolidated_identity_ambiguous"
)

// consolidatedStepVisits is the step allowance of the consolidated plan per picked
// recommendation. It is a variable so tests can lower it.
var consolidatedStepVisits = nextStepVisits

// planSearch carries what the consolidated plan is judged with beyond the recommendations: the
// project's search and its affected and uncertain copies. A nil planSearch leaves the plan as
// the individual recommendations describe it.
type planSearch struct {
	search    *candidateSearch
	affected  []Copy
	uncertain []Copy
	gaps      []EdgeGap
	// severity ranks each affected package version by its worst advisory band.
	severity map[RecordKey]int
	// joints lists the joint recommendations tried; jointLimit is set when more sets existed
	// than were tried.
	joints     []JointRecommendation
	jointLimit bool
	// setLimit is set when the search for packages that move together gave up on one of them.
	setLimit bool
	// jointWork counts the graph visits of the joint pass; jointMisses the lookups it answered
	// from nothing the run had read.
	jointWork   jointWork
	jointMisses int
}

// reconciler judges one consolidated plan on the graph all its selected changes produce.
type reconciler struct {
	*coordinatedSearch
	plan    *ConsolidatedPlan
	picked  []Recommendation
	starts  []string
	changed map[string]releaseChoice
	// routed is changed plus the release each plan refresh installs, when its metadata is
	// complete: the consolidated graph routes through it, while the member rule judges a
	// refreshed copy against the consolidated selectors as planFor does.
	routed     map[string]releaseChoice
	conflict   bool
	proposed   map[string][]Edge
	resolved   []Edge
	reached    map[string]bool
	copies     map[string]Copy
	original   map[string]RecommendationCopy
	covered    map[string]bool
	remaining  map[string]RecommendationCopy
	reconciled []PlanReconciliation
	appended   []PlanAction
	removed    map[string]bool
	// held maps a remaining location to its hold; a held location reached by a selected change
	// keeps its individual entry with no step.
	held map[string]string
	// unjudged marks the locations the member rule did not reach because of a hold.
	unjudged map[string]bool
	// overrides routes the refresh at a location through the given installed release, or not at
	// all when it is ""; retargets records the installed releases this pass moved refreshes to.
	overrides, retargets map[string]string
	// cleared holds the member rule's entry for each copy it judged clear.
	cleared map[string]RecommendationCopy
	// graphReason is why the consolidated graph could not be built, when it could not.
	graphReason string
	// spent and maxBuild are the graph visits of every build passes made for this evaluation,
	// summed and at most.
	spent, maxBuild int
}

// Rule: the plan's covered and remaining sets and the steps of what remains are judged on the
// graph that every selected change produces together, with the member rule planFor uses, so a
// residual is described at the point after all selected actions are applied. The individual
// recommendations are never changed. A plan that picks nothing is judged too: its consolidated
// graph is the locked graph, and its steps still name the selectors they leave.
func (p *planSearch) reconcile(plan *ConsolidatedPlan, recommendations, picked []Recommendation) *reconciler {
	if p == nil || p.search == nil || plan == nil {
		return nil
	}
	r := p.passes(plan, recommendations, picked)
	r.planSteps()
	r.write()
	return r
}

// passes builds the consolidated graph and judges every copy on it, building it again while a
// pass reroutes a refresh, at most maxGraphPasses times. It leaves the plan's sets unwritten.
func (p *planSearch) passes(plan *ConsolidatedPlan, recommendations, picked []Recommendation) *reconciler {
	actions := slices.Clone(plan.Actions)
	overrides := map[string]string{}
	var r *reconciler
	spent, maxBuild := 0, 0
	count := func(r *reconciler) {
		spent += recommendationBudget - r.budget
		maxBuild = max(maxBuild, recommendationBudget-r.budget)
	}
	defer func() { r.spent, r.maxBuild = spent, maxBuild }()
	// Rule: the graph routes through what the plan installs. When a pass retargets, removes or
	// appends a refresh whose release the graph routes differently, the graph is built again and
	// every copy judged anew. When the passes run out first, the copies a change reaches are held
	// with consolidated_limit and covered copies stay as the recommendations left them.
	for pass := 1; ; pass++ {
		plan.Actions = slices.Clone(actions)
		r = p.judged(plan, recommendations, picked, overrides)
		count(r)
		next, again := r.rerouted()
		if !again {
			break
		}
		if pass == maxGraphPasses {
			plan.Actions = slices.Clone(actions)
			r = p.reconciler(plan, recommendations, picked, overrides)
			r.indexMembersFrom(r.starts)
			r.holdReached(r.locations(), holdLimit)
			count(r)
			break
		}
		overrides = next
	}
	return r
}

// judged builds the consolidated graph, with each refresh at a location of overrides routed
// as overrides says, and gives every copy the member rule on it.
func (p *planSearch) judged(plan *ConsolidatedPlan, recommendations, picked []Recommendation, overrides map[string]string) *reconciler {
	r := p.reconciler(plan, recommendations, picked, overrides)
	if hold := r.consolidatedGraph(); hold == "" {
		r.judgeCopies()
	} else {
		r.holdReached(r.locations(), hold)
	}
	return r
}

func (p *planSearch) reconciler(plan *ConsolidatedPlan, recommendations, picked []Recommendation, overrides map[string]string) *reconciler {
	r := &reconciler{plan: plan, picked: picked, changed: map[string]releaseChoice{}, copies: map[string]Copy{},
		original: map[string]RecommendationCopy{}, covered: map[string]bool{}, remaining: map[string]RecommendationCopy{},
		removed: map[string]bool{}, held: map[string]string{}, unjudged: map[string]bool{}, overrides: overrides,
		retargets: map[string]string{}, cleared: map[string]RecommendationCopy{}}
	resolve := false
	var resolveAt, peerProviders map[string]bool
	for _, rec := range picked {
		resolve = resolve || rec.resolved
		if rec.joint != "" {
			if peerProviders == nil {
				peerProviders = map[string]bool{}
			}
			peerProviders[rec.Controller.To] = true
		}
		if rec.resolveOwn {
			if resolveAt == nil {
				resolveAt = map[string]bool{}
			}
			for location := range rec.changed {
				resolveAt[location] = true
			}
		}
		for _, location := range slices.Sorted(maps.Keys(rec.changed)) {
			choice := rec.changed[location]
			if previous, ok := r.changed[location]; ok && previous.version != choice.version {
				r.conflict = true
			}
			r.changed[location] = choice
		}
	}
	for _, rec := range recommendations {
		if !slices.Contains(r.starts, rec.Controller.To) {
			r.starts = append(r.starts, rec.Controller.To)
		}
	}
	r.coordinatedSearch = &coordinatedSearch{candidateSearch: p.search, root: recommendations[0].Controller, gaps: p.gaps,
		affected: p.affected, uncertain: p.uncertain, budget: recommendationBudget, resolve: resolve, resolveAt: resolveAt, peerProviders: peerProviders, projections: projectionsOf(picked),
		consolidated: true}
	for _, copy := range p.affected {
		r.copies[copy.Location] = copy
	}
	for _, location := range plan.Covered {
		r.covered[location] = true
	}
	for _, entry := range plan.Remaining {
		r.original[entry.Location] = entry
		r.remaining[entry.Location] = entry
	}
	r.routed = r.routedReleases()
	r.reached = r.reachedByChanges()
	return r
}

// reachedByChanges lists the locked locations that a selected change has a path to.
func (r *reconciler) reachedByChanges() map[string]bool {
	reached := map[string]bool{}
	queue := slices.Sorted(maps.Keys(r.routed))
	for i := 0; i < len(queue); i++ {
		if reached[queue[i]] {
			continue
		}
		reached[queue[i]] = true
		for _, edge := range r.graph.outgoing[queue[i]] {
			if edge.To != "" && traversable(edge.Kind) && !reached[edge.To] {
				queue = append(queue, edge.To)
			}
		}
	}
	return reached
}

// consolidatedGraph builds the selectors after every selected change, or returns the hold that
// applies when it cannot be built.
func (r *reconciler) consolidatedGraph() string {
	r.indexMembersFrom(r.starts)
	switch {
	case r.conflict:
		r.graphReason = holdConflict
		return holdConflict
	case r.budget == 0:
		r.graphReason = holdLimit
		return holdLimit
	}
	proposed, resolutions, reason := r.proposedEdgesFrom(r.starts, r.routed)
	r.graphReason = reason
	switch reason {
	case "":
		r.proposed, r.resolved = proposed, resolutions
		return ""
	case "recommendation_limit":
		return holdLimit
	case "ambiguous_dependency_route":
		// Rule: the copies the ambiguous dependency may be any of cannot be identified; every
		// other copy the selected changes reach is on an unknown graph.
		for location := range r.ambiguousTargets() {
			if _, ok := r.remaining[location]; ok {
				r.held[location] = holdIdentity
			}
		}
	}
	return holdGraphUnknown
}

// ambiguousTargets lists the locked locations of a changed release's dependency that has more
// than one locked route from that release.
func (r *reconciler) ambiguousTargets() map[string]bool {
	out := map[string]bool{}
	for _, location := range slices.Sorted(maps.Keys(r.routed)) {
		deps, known := releaseDependencies(r.routed[location].release)
		if !known {
			continue
		}
		for _, dep := range deps {
			name, _ := r.constraint(dep.name, dep.selector)
			var targets []string
			for _, old := range r.graph.outgoing[location] {
				if old.Name == dep.name && old.Kind == dep.kind && r.graph.nodes[old.To].Name == name && old.ExcludedBy == "" &&
					!slices.Contains(targets, old.To) {
					targets = append(targets, old.To)
				}
			}
			if len(targets) > 1 {
				for _, target := range targets {
					out[target] = true
				}
			}
		}
	}
	return out
}

// locations lists every originally affected location of the plan, covered or remaining, in order.
func (r *reconciler) locations() []string {
	all := slices.Collect(maps.Keys(r.covered))
	for location := range r.remaining {
		if !r.covered[location] {
			all = append(all, location)
		}
	}
	slices.Sort(all)
	return all
}

// holdReached marks the locations unjudged and sets the hold on each remaining one a selected
// change reaches that has none.
func (r *reconciler) holdReached(locations []string, hold string) {
	for _, location := range locations {
		r.unjudged[location] = true
		if _, remaining := r.remaining[location]; remaining && r.reached[location] && r.held[location] == "" {
			r.held[location] = hold
		}
	}
}

// judgeCopies gives each originally affected copy the member rule on the consolidated graph.
func (r *reconciler) judgeCopies() {
	locations := r.locations()
	for i, location := range locations {
		copy, ok := r.copies[location]
		// Rule: a copy no selected change reaches keeps its disposition: the consolidated graph
		// is the locked graph there, so a different answer could only come from the search mode,
		// not from the plan. A vendored copy is judged by its owner on the consolidated graph.
		if !ok || !r.subtree[location] || !r.reached[location] {
			continue
		}
		if before, ok := r.original[location]; ok && before.Reason == "becomes_locked_copy" {
			continue
		}
		if r.budget == 0 {
			r.holdReached(locations[i:], holdLimit)
			return
		}
		selected := r.proposed[location]
		entry, release, outcome := r.memberOutcome(copy, selected, r.copyResolutions(location), r.changed)
		if entry.Reason == "recommendation_limit" {
			r.holdReached(locations[i:], holdLimit)
			return
		}
		r.apply(copy, entry, release, outcome, selected)
	}
}

// apply records the member rule's outcome for one copy by the table of Audit 11, section 3.2.
func (r *reconciler) apply(copy Copy, entry RecommendationCopy, release Release, outcome string, selected []Edge) {
	location := copy.Location
	if outcome == clears {
		r.cleared[location] = entry
	}
	switch {
	case r.covered[location] && outcome == clears:
		r.retarget(copy, entry, selected)
	case r.covered[location]:
		delete(r.covered, location)
		r.remaining[location] = r.remainingEntry(location, entry)
		for _, a := range r.plan.Actions {
			if a.Location == location && r.refreshes(a) {
				r.removed[location] = true
			}
		}
		r.record(copy, "uncovered", entry.Reason, selected)
	case outcome == clears:
		delete(r.remaining, location)
		r.covered[location] = true
		ids := r.record(copy, "covered", entry.Reason, selected)
		r.reconciled[len(r.reconciled)-1].MovedBy = r.movedBy(ids, selected)
		if _, moved := r.changed[location]; entry.Target != "" && !moved && entry.Reason != replacedByTarget {
			child := r.graph.nodes[location]
			refresh := RecommendationAction{Action: "child-refresh", Package: child.Name, Location: location, Current: copy.Version,
				Target: entry.Target, Selectors: selected}
			r.noteResolves(&refresh, child)
			refresh.UnmetPeers = r.unmetPeers(child.Name, entry.Target, release, r.changed)
			refresh.ChangeSize = r.changeSize(refresh.Current, refresh.Target)
			r.appended = append(r.appended, PlanAction{RecommendationAction: refresh, Recommendations: ids})
		}
	default:
		r.remaining[location] = r.remainingEntry(location, entry)
	}
}

// movedBy names the first of the recommendations whose changed releases select a location when
// every selector comes from a changed release, so the copy cannot move before that
// recommendation's controller action; "" when a refresh or a root declaration also selects it.
func (r *reconciler) movedBy(ids []string, selected []Edge) string {
	if len(selected) == 0 || slices.ContainsFunc(selected, func(edge Edge) bool { _, ok := r.changed[edge.From]; return !ok }) {
		return ""
	}
	for _, id := range ids {
		for _, rec := range r.picked {
			if rec.ID == id && slices.ContainsFunc(selected, func(edge Edge) bool { _, ok := rec.changed[edge.From]; return ok }) {
				return id
			}
		}
	}
	return ""
}

// remainingEntry is a remaining copy as the member rule describes it on the consolidated graph.
func (r *reconciler) remainingEntry(location string, entry RecommendationCopy) RecommendationCopy {
	out := entry
	if before, ok := r.original[location]; ok {
		out = before
		out.Selectors, out.Target, out.Reason, out.Becomes = entry.Selectors, entry.Target, entry.Reason, entry.Becomes
	}
	out.NextSteps, out.Hold = nil, ""
	return out
}

// record adds a location to plan.reconciled and returns the recommendations it names.
func (r *reconciler) record(copy Copy, change, reason string, selected []Edge) []string {
	ids := r.selectingIDs(copy.Location, selected)
	r.reconciled = append(r.reconciled, PlanReconciliation{Location: copy.Location, Name: copy.Name, Version: copy.Version,
		Change: change, Reason: reason, Recommendations: ids})
	return ids
}

// selectingIDs names the picked recommendations whose changed releases select a location on the
// consolidated graph; when none does any more, those that selected it on the locked graph, then
// those whose changes reach it, then those that list it, else every picked recommendation.
func (r *reconciler) selectingIDs(location string, selected []Edge) []string {
	byEdges := func(edges []Edge) []string {
		var ids []string
		for _, rec := range r.picked {
			moves := func(edge Edge) bool {
				_, changed := rec.changed[edge.From]
				return changed || slices.ContainsFunc(rec.Actions, func(a RecommendationAction) bool {
					return a.Location == edge.From && a.Target != "" && edge.From != ""
				})
			}
			if slices.ContainsFunc(edges, moves) {
				ids = append(ids, rec.ID)
			}
		}
		return ids
	}
	ids := byEdges(selected)
	if len(ids) == 0 {
		ids = byEdges(r.selecting(location))
	}
	if len(ids) == 0 {
		for _, rec := range r.picked {
			if len(rec.changed) > 0 && r.reachesFrom(slices.Sorted(maps.Keys(rec.changed)), location) {
				ids = append(ids, rec.ID)
			}
		}
	}
	if len(ids) == 0 {
		for _, rec := range r.picked {
			lists := func(c RecommendationCopy) bool { return c.Location == location }
			if slices.ContainsFunc(rec.Covered, lists) || slices.ContainsFunc(rec.Remaining, lists) {
				ids = append(ids, rec.ID)
			}
		}
	}
	if len(ids) == 0 {
		for _, rec := range r.picked {
			ids = append(ids, rec.ID)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// copyResolutions lists the dependencies resolved afresh by the picked recommendations whose
// moved releases reach a location on the locked graph.
//
// Rule: a copy is counted by its location, so another recommendation's freshly resolved subtree
// could at most install a new copy elsewhere; removal is judged only against the resolutions of
// the recommendations that removed the copy's selectors.
func (r *reconciler) copyResolutions(location string) []Edge {
	if len(r.resolved) == 0 {
		return nil
	}
	moves := map[string]bool{}
	for _, rec := range r.picked {
		var from []string
		for moved := range rec.changed {
			from = append(from, moved)
		}
		for _, a := range rec.Actions {
			if a.Target != "" && a.Location != "" {
				from = append(from, a.Location)
			}
		}
		slices.Sort(from)
		if r.reachesFrom(from, location) {
			for _, f := range from {
				moves[f] = true
			}
		}
	}
	var out []Edge
	for _, edge := range r.resolved {
		if moves[edge.From] {
			out = append(out, edge)
		}
	}
	return out
}

// reachesFrom reports whether any of the locations has a locked path to the location.
func (r *reconciler) reachesFrom(starts []string, location string) bool {
	for _, from := range starts {
		if from == location || r.reachesAny(from, map[string]bool{location: true}) {
			return true
		}
	}
	return false
}

// write stores the reconciled sets, actions and records in the plan.
func (r *reconciler) write() {
	r.plan.Covered = slices.Sorted(maps.Keys(r.covered))
	if r.plan.Covered == nil {
		r.plan.Covered = []string{}
	}
	remaining := make([]RecommendationCopy, 0, len(r.remaining))
	for _, location := range slices.Sorted(maps.Keys(r.remaining)) {
		remaining = append(remaining, r.remaining[location])
	}
	r.plan.Remaining = remaining
	actions := make([]PlanAction, 0, len(r.plan.Actions)+len(r.appended))
	for _, a := range r.plan.Actions {
		if !r.removed[a.Location] || !r.refreshes(a) {
			actions = append(actions, a)
		}
	}
	slices.SortStableFunc(r.appended, func(a, b PlanAction) int { return strings.Compare(a.Location, b.Location) })
	r.plan.Actions = append(actions, r.appended...)
	slices.SortStableFunc(r.reconciled, func(a, b PlanReconciliation) int { return strings.Compare(a.Location, b.Location) })
	r.plan.Reconciled = r.reconciled
}

// projectionsOf maps each picked recommendation's controller to the projected tree its target
// rests on. Rule: where a selected recommendation rests on a projection, the consolidated graph
// takes that projection's memoized package set as the controller's changed subtree.
func projectionsOf(picked []Recommendation) map[string]*Projection {
	var out map[string]*Projection
	for _, rec := range picked {
		if rec.projection == nil || rec.projection.Stop != "" {
			continue
		}
		if out == nil {
			out = map[string]*Projection{}
		}
		out[rec.Controller.To] = rec.projection
	}
	return out
}
