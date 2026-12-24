package facts

import (
	"maps"
	"slices"
)

// memberRecommendation stands in for a member's controller in a consolidated plan: its own
// recommendation's changes, actions and resolution at its own target, else the controller at
// the trial release alone. Such a release is judged on its projected tree, 06's resolver for
// the changed tree, when 06 projected it; otherwise the dependencies of that release alone
// that no lock route admits are resolved afresh, so the rest of the graph is judged as the
// picked recommendations have it.
func memberRecommendation(m jointMember, id string, actions []RecommendationAction) Recommendation {
	rec := Recommendation{ID: id, Controller: m.rec.Controller, Scope: m.rec.Scope, Status: candidateFound, Actions: actions,
		resolveOwn: m.projection == nil, joint: id, projection: m.projection}
	if m.own {
		rec.changed = maps.Clone(m.rec.changed)
		rec.Covered, rec.resolved, rec.resolveOwn = m.rec.Covered, m.rec.resolved, false
	} else {
		rec.changed = map[string]releaseChoice{m.location: {m.version, m.release}}
	}
	return rec
}

// hypothetical is the selection a combination is judged as: the picked single recommendations
// whose controller is not held, and each moved member at its trial release; a held controller
// that does not move stays installed. replaced names the picked recommendations left out.
func hypothetical(picked []Recommendation, moved []jointMember, held map[string]bool) ([]Recommendation, map[string]bool) {
	var hypo []Recommendation
	replaced := map[string]bool{}
	for _, rec := range picked {
		if held[rec.Controller.To] {
			replaced[rec.ID] = true
			continue
		}
		hypo = append(hypo, rec)
	}
	for _, m := range moved {
		actions := m.rec.Actions
		if !m.own {
			actions = []RecommendationAction{{Action: parentUpgrade, Package: m.rec.Controller.Name, Location: m.location, Target: m.version}}
		}
		hypo = append(hypo, memberRecommendation(m, "joint-trial", actions))
	}
	return hypo, replaced
}

// judge evaluates a selection on the consolidated graph of the plan: the plan's actions less
// those only a left-out recommendation proposed.
func (j *jointPass) judge(moved []jointMember, held map[string]bool) *reconciler {
	hypo, replaced := hypothetical(j.picked, moved, held)
	before := clonePlan(j.plan)
	before.Actions = slices.DeleteFunc(before.Actions, func(a PlanAction) bool {
		return len(a.Recommendations) > 0 && !slices.ContainsFunc(a.Recommendations, func(id string) bool { return !replaced[id] })
	})
	r := j.passes(before, j.recs, hypo)
	j.jointWork.evaluations++
	j.jointWork.maxBuild = max(j.jointWork.maxBuild, r.maxBuild)
	j.jointWork.maxEvaluation = max(j.jointWork.maxEvaluation, r.spent)
	j.combination += r.spent
	return r
}

// jointWork is what the joint pass spent: consolidated evaluations, and the most graph visits
// one graph build, one evaluation (at most maxGraphPasses builds) and one combination (its
// evaluation and one per member alone) spent. Each build has its own allowance of
// recommendationBudget visits.
type jointWork struct {
	evaluations, maxBuild, maxEvaluation, maxCombination int
}

func memberLocations(members []jointMember) map[string]bool {
	out := map[string]bool{}
	for _, m := range members {
		out[m.location] = true
	}
	return out
}

// trialOf judges one combination.
func (j *jointPass) trialOf(members []jointMember, union map[string]bool) jointTrial {
	trial := jointTrial{members: members, status: noneAvailable}
	fail := func(stage int, status, reason string) jointTrial {
		trial.stage, trial.status, trial.reason = stage, status, reason
		return trial
	}
	if stage, status, reason := j.membersEligible(members); reason != "" {
		return fail(stage, status, reason)
	}
	misses := j.source.misses
	r := j.judge(members, memberLocations(members))
	if r.proposed == nil {
		return fail(stageGraph, unknown, fallbackReason(r.graphReason, holdGraphUnknown))
	}
	for _, location := range slices.Sorted(maps.Keys(union)) {
		if r.unjudged[location] {
			return fail(stageGraph, unknown, fallbackReason(r.held[location], holdLimit))
		}
	}
	for _, m := range members {
		actions, status, reason := r.memberActions(m)
		if reason != "" {
			stage := stageSelection
			if reason == introducesAffected {
				stage = stageIntroduces
			}
			return fail(stage, status, reason)
		}
		trial.actions = append(trial.actions, actions)
	}
	trial = j.coverage(trial, r, union, j.source.misses > misses)
	if trial.status == candidateFound {
		trial = j.onlyTogether(trial)
	}
	return trial
}

// onlyTogether keeps, of a combination's added copies, those no member clears alone: each
// member is judged moved with the other members installed and their single recommendations
// left out, so a copy one member's move clears on the plan's graph is not the combination's.
// A member whose solo graph cannot be built clears nothing alone.
func (j *jointPass) onlyTogether(trial jointTrial) jointTrial {
	held := memberLocations(trial.members)
	for _, m := range trial.members {
		r := j.judge([]jointMember{m}, held)
		if r.proposed == nil {
			continue
		}
		trial.added = slices.DeleteFunc(trial.added, func(c RecommendationCopy) bool { return r.covered[c.Location] })
	}
	if len(trial.added) == 0 {
		trial.stage, trial.status, trial.reason = stageCoverage, noneAvailable, reasonNoAddedCoverage
	}
	return trial
}

// membersEligible checks each member release as a single trial does, with the peers the other
// members provide checked against their trial releases, and its projection's outcome.
func (p *jointPass) membersEligible(members []jointMember) (int, string, string) {
	s := p.search
	for _, m := range members {
		node := s.graph.nodes[m.location]
		node.Location = m.location
		release := m.release
		release.PeerDependencies = maps.Clone(release.PeerDependencies)
		for _, other := range members {
			name := s.graph.nodes[other.location].Name
			selector, ok := release.PeerDependencies[name]
			if other.location == m.location || !ok {
				continue
			}
			if match, known := s.match(other.version, selector); !known {
				return stageEligibility, unknown, "peer_context_unbound"
			} else if !match {
				return stageEligibility, noneAvailable, "peer_incompatible"
			}
			delete(release.PeerDependencies, name)
		}
		if eligibility, reason := s.eligibilityAt(node, m.version, release); eligibility != "eligible" {
			return stageEligibility, eligibilityStatus(eligibilityOutcome(eligibility)), reason
		}
		if status, reason := s.proposedAdvisories(node, m.version); status == rejected {
			return stageEligibility, noneAvailable, reason
		} else if status != clears {
			return stageEligibility, unknown, reason
		}
		switch projection := m.projection; {
		case projection == nil:
		case projection.Stop != "":
			return stageEligibility, unknown, projection.Stop
		case projection.Partial:
			return stageIntroduces, noneAvailable, advisoryScopePartial
		case len(projection.Introduces) > 0:
			return stageIntroduces, noneAvailable, introducesAffected
		}
	}
	return 0, "", ""
}

// coverage decides a combination's outcome from the consolidated evaluation: the copies it
// covers that the plan does not, and none the plan covers left behind.
func (j *jointPass) coverage(trial jointTrial, r *reconciler, union map[string]bool, missed bool) jointTrial {
	planned := map[string]bool{}
	for _, location := range j.plan.Covered {
		planned[location] = true
		if !r.covered[location] {
			trial.stage, trial.reason = stageCoverage, reasonUncovers
			return trial
		}
	}
	trial.covered = maps.Clone(r.covered)
	for _, location := range slices.Sorted(maps.Keys(r.covered)) {
		if !union[location] || planned[location] {
			continue
		}
		entry, ok := r.cleared[location]
		if !ok {
			entry = r.copyEvidence(r.copies[location], nil, "", "route_removed")
		}
		entry.NextSteps, entry.Hold = nil, ""
		trial.added = append(trial.added, entry)
	}
	trial.remaining = []RecommendationCopy{}
	for _, location := range slices.Sorted(maps.Keys(r.remaining)) {
		if union[location] {
			entry := r.remaining[location]
			entry.NextSteps = nil
			trial.remaining = append(trial.remaining, entry)
		}
	}
	switch {
	case len(trial.added) > 0:
		trial.status = candidateFound
	case missed:
		trial.stage, trial.status, trial.reason = stageCoverage, unknown, projectionIncomplete
	default:
		trial.stage, trial.reason = stageCoverage, reasonNoAddedCoverage
	}
	return trial
}

// memberActions checks a member's root action against its selectors on the consolidated graph,
// its own manifest edge as an edit and every other selector as a parent's range, and returns
// its actions: its own recommendation's at its own target, else the root action and the
// dependencies its release resolves afresh. Unmet peers are judged with every member moved.
func (r *reconciler) memberActions(m jointMember) ([]RecommendationAction, string, string) {
	node := r.graph.nodes[m.location]
	node.Location = m.location
	selectors := r.proposed[m.location]
	if len(selectors) == 0 {
		return nil, unknown, "selectors_unavailable"
	}
	var edits []Edge
	for _, edge := range selectors {
		edit := edge.From == "" && edge.Manifest != ""
		outcome, detail := r.checkSelector(node, m.version, edge, edit)
		// A root edge is always editable in a joint trial, so the member's own manifest edge,
		// also a selector, carries the edit and no allowEdit gate is needed here.
		if outcome == rejected && r.memberRedeclaration(edge, selectors) {
			outcome, detail = clears, "member_manifest_edit"
		}
		switch {
		case outcome == rejected:
			return nil, noneAvailable, detail
		case outcome != clears:
			return nil, unknown, detail
		case detail == "manifest_edit":
			edits = append(edits, edge)
		}
	}
	var actions []RecommendationAction
	if m.own {
		actions = slices.Clone(m.rec.Actions)
	} else {
		action := RecommendationAction{Action: parentUpgrade, Package: node.Name, Location: m.location, Current: node.Version,
			Target: m.version, Declaration: m.rec.Controller.Range, Selectors: selectors, ManifestEdit: len(edits) > 0, ManifestEdits: edits}
		if _, affected := r.copies[m.location]; affected {
			action.Action = directUpgrade
		} else if slices.ContainsFunc(r.affected, func(c Copy) bool { return c.BundleOwner == m.location }) {
			action.Action = bundleUpgrade
		}
		action.ChangeSize = r.changeSize(action.Current, action.Target)
		action.RefactorRequired = refactorChange(action.ChangeSize, action.Current)
		if m.projection != nil {
			action.UndatedDependencies = slices.Clone(m.projection.Undated)
		}
		actions = []RecommendationAction{action}
		for _, edge := range r.resolved {
			if edge.From == m.location {
				actions = append(actions, RecommendationAction{Action: dependencyResolution, Package: edge.Name, Location: m.location, Declaration: edge.Range})
			}
		}
	}
	for _, edge := range r.resolved {
		if _, moved := m.rec.changed[edge.From]; edge.From == m.location || m.own && moved {
			_, young, undated := r.freshAge(edge)
			if young {
				return nil, noneAvailable, dependencyTooNew
			}
			if undated != "" && !m.own {
				actions[0].UndatedDependencies = append(actions[0].UndatedDependencies, undated)
			}
			if status, reason := r.resolvedAdvisories(edge); status != clears {
				if status == rejected {
					return nil, noneAvailable, introducesAffected
				}
				return nil, unknown, reason
			}
		}
	}
	r.jointPeers(actions, m)
	return actions, "", ""
}

// jointPeers recomputes the unmet peers of a member's actions with every member moved, and
// lists them all on the first action, as a recommendation does.
func (r *reconciler) jointPeers(actions []RecommendationAction, m jointMember) {
	var all []string
	for i := range actions {
		a := &actions[i]
		switch choice, moved := r.changed[a.Location]; {
		case a.Action == dependencyResolution:
			if version, release, ok := r.expectedVersion(a.Package, a.Declaration); ok {
				a.UnmetPeers = r.unmetPeers(a.Package, version, release, r.changed)
			}
		case moved && a.Target == choice.version:
			if a.Location == m.location && m.projection != nil {
				a.UnmetPeers = slices.Clone(m.projection.UnmetPeers)
			} else {
				a.UnmetPeers = r.unmetPeers(a.Package, a.Target, choice.release, r.changed)
			}
		}
		if i > 0 {
			all = append(all, a.UnmetPeers...)
		}
	}
	if len(actions) > 0 {
		all = append(all, actions[0].UnmetPeers...)
		slices.Sort(all)
		actions[0].UnmetPeers = slices.Compact(all)
	}
}
