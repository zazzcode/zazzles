package facts

import (
	"maps"
	"slices"
	"sort"
)

// plannedAction is the target a plan action names at a package location and the
// recommendations that propose it.
type plannedAction struct {
	target          string
	recommendations []string
}

// Rule: joint recommendations are considered in set order once the single recommendations are
// picked. One is picked when it adds a newly covered copy and each of its targets equals the
// picked action at that package and location, replaces a lower target of the member's own
// single recommendation, or meets no picked action there; any other difference lists it under
// conflicts. A picked joint supersedes every picked single of a member not at its own target,
// as its trial left them out. After the picks, Audit 11's reconciliation runs again on the
// final actions.
func (p *planSearch) pickJoints(plan *ConsolidatedPlan, recs, picked []Recommendation, rejected []PlanConflict) {
	planned := map[pkgLocation]plannedAction{}
	for _, a := range plan.Actions {
		if a.Target != "" {
			planned[pkgLocation{a.Package, a.Location}] = plannedAction{a.Target, a.Recommendations}
		}
	}
	covered := map[string]bool{}
	for _, location := range plan.Covered {
		covered[location] = true
	}
	superseded := map[string]bool{}
	replaces := map[string][]string{}
	var chosen []*JointRecommendation
	var conflicts []PlanConflict
	for i := range p.joints {
		j := &p.joints[i]
		if j.Status != candidateFound || !slices.ContainsFunc(j.Covered, func(c RecommendationCopy) bool { return !covered[c.Location] }) {
			continue
		}
		replace, conflict := p.jointConflicts(j, planned)
		if len(conflict) > 0 {
			conflicts = append(conflicts, conflict...)
			continue
		}
		chosen = append(chosen, j)
		replaces[j.ID] = append(replace, leftOut(j, picked)...)
		for _, id := range replaces[j.ID] {
			superseded[id] = true
		}
		for loc, a := range planned {
			if len(a.recommendations) > 0 && !slices.ContainsFunc(a.recommendations, func(id string) bool { return !superseded[id] }) {
				delete(planned, loc)
			}
		}
		maps.Copy(covered, j.trial.covered)
		for _, a := range j.Actions {
			if a.Target != "" {
				planned[pkgLocation{a.Package, a.Location}] = plannedAction{a.Target, []string{j.ID}}
			}
		}
	}
	next := p.supportedPlan(recs, picked, chosen, replaces, rejected)
	if next == nil {
		if len(conflicts) > 0 {
			plan.Conflicts = mergeConflicts(plan.Conflicts, conflicts)
		}
		return
	}
	next.Conflicts = mergeConflicts(next.Conflicts, conflicts)
	*plan = *next
}

// supportedPlan builds the plan of the joint picks and drops a pick none of whose copies the
// reconciled plan covers, building again until every pick holds, or returns nil when none
// does. A kept pick's covered copies and added count are those the plan covers.
func (p *planSearch) supportedPlan(recs, picked []Recommendation, chosen []*JointRecommendation, replaces map[string][]string,
	rejected []PlanConflict) *ConsolidatedPlan {
	for len(chosen) > 0 {
		superseded := map[string]bool{}
		for _, j := range chosen {
			for _, id := range replaces[j.ID] {
				superseded[id] = true
			}
		}
		next := p.jointPlan(recs, picked, chosen, superseded, rejected)
		kept := slices.DeleteFunc(slices.Clone(chosen), func(j *JointRecommendation) bool {
			return !slices.ContainsFunc(j.Covered, func(c RecommendationCopy) bool { return slices.Contains(next.Covered, c.Location) })
		})
		if len(kept) == len(chosen) {
			for _, j := range chosen {
				j.Covered = slices.DeleteFunc(j.Covered, func(c RecommendationCopy) bool { return !slices.Contains(next.Covered, c.Location) })
				j.Added = len(j.Covered)
			}
			return next
		}
		chosen = kept
	}
	return nil
}

// leftOut lists the picked single recommendations a joint pick's trial left out: those of every
// member not at its own selected target, whatever their actions. The trial judged the member's
// controller moved without them, so the plan drops them too (superseded_by_joint).
func leftOut(j *JointRecommendation, picked []Recommendation) []string {
	var out []string
	for _, m := range j.trial.members {
		if m.own {
			continue
		}
		for _, rec := range picked {
			if rec.Controller.To == m.location {
				out = append(out, rec.ID)
			}
		}
	}
	return out
}

// jointConflicts compares a joint recommendation's targets with the picked actions: the
// recommendations whose lower targets it replaces, or the conflicts that keep it out.
func (p *planSearch) jointConflicts(j *JointRecommendation, planned map[pkgLocation]plannedAction) ([]string, []PlanConflict) {
	own := map[string]bool{}
	for _, m := range j.trial.members {
		own[m.rec.ID] = true
	}
	var replace []string
	var conflicts []PlanConflict
	for _, a := range j.Actions {
		existing, ok := planned[pkgLocation{a.Package, a.Location}]
		if a.Target == "" || !ok || existing.target == a.Target {
			continue
		}
		mine := len(existing.recommendations) > 0 && !slices.ContainsFunc(existing.recommendations, func(id string) bool { return !own[id] })
		if mine && p.search.newer(existing.target, a.Target) {
			replace = append(replace, existing.recommendations...)
			continue
		}
		ids := append(slices.Clone(existing.recommendations), j.ID)
		conflicts = append(conflicts, PlanConflict{Package: a.Package, Location: a.Location, Targets: []string{existing.target, a.Target},
			Recommendations: ids})
	}
	return replace, conflicts
}

// jointPlan assembles the plan again from the picked single recommendations, less those a joint
// pick supersedes, and every member of the joint picks, and reconciles it on the consolidated
// graph. Each action a joint pick proposes carries its ID, and its unmet peers are judged with
// every member moved.
func (p *planSearch) jointPlan(recs, picked []Recommendation, chosen []*JointRecommendation, superseded map[string]bool,
	rejected []PlanConflict) *ConsolidatedPlan {
	var selection []Recommendation
	for _, rec := range picked {
		if !superseded[rec.ID] {
			selection = append(selection, rec)
		}
	}
	for _, j := range chosen {
		for i, m := range j.trial.members {
			selection = append(selection, memberRecommendation(m, j.ID, j.trial.actions[i]))
		}
	}
	// Rule: before reconciliation the plan covers what its recommendations cover; the copies
	// the joint picks add are covered by the reconciliation, as on the trial's graph.
	covered := map[string]bool{}
	for _, rec := range selection {
		for _, c := range rec.Covered {
			covered[c.Location] = true
		}
	}
	plan := assemblePlan(recs, selection, covered, rejected)
	for i := range plan.Actions {
		a := &plan.Actions[i]
		for _, j := range chosen {
			if !slices.Contains(a.Recommendations, j.ID) {
				continue
			}
			a.Joint = j.ID
			if k := slices.IndexFunc(j.Actions, func(b RecommendationAction) bool {
				return b.Action == a.Action && b.Package == a.Package && b.Location == a.Location && b.Target == a.Target
			}); k >= 0 {
				a.UnmetPeers = j.Actions[k].UnmetPeers
				a.UndatedDependencies = j.Actions[k].UndatedDependencies
			}
			break
		}
	}
	for i := range plan.Excluded {
		if superseded[plan.Excluded[i].Recommendation] {
			plan.Excluded[i].Reason = reasonSuperseded
		}
	}
	for _, j := range chosen {
		plan.Joint = append(plan.Joint, j.ID)
	}
	p.reconcile(plan, recs, selection)
	return plan
}

// assemblePlan is the plan of a selection before reconciliation: its actions, covered and
// remaining locations, conflicts and exclusions. Members of joint recommendations are not
// listed as recommendations.
func assemblePlan(recommendations, picked []Recommendation, covered map[string]bool, rejected []PlanConflict) *ConsolidatedPlan {
	plan := &ConsolidatedPlan{
		Recommendations: []string{},
		Actions:         []PlanAction{},
		Covered:         []string{},
		Remaining:       []RecommendationCopy{},
	}
	for _, r := range picked {
		if r.joint == "" {
			plan.Recommendations = append(plan.Recommendations, r.ID)
		}
	}
	for location := range covered {
		plan.Covered = append(plan.Covered, location)
	}
	sort.Strings(plan.Covered)
	plan.Actions, plan.Conflicts = planActions(picked)
	plan.Conflicts = mergeConflicts(plan.Conflicts, rejected)
	plan.Remaining = planRemaining(recommendations, covered)
	plan.Excluded = planExclusions(recommendations, picked)
	return plan
}
