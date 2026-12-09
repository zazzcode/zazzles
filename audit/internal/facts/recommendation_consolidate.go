package facts

import (
	"slices"
	"sort"
)

// separateControllerReason marks a remaining copy owned by a different controller.
const separateControllerReason = "separate_controller"

// consolidatePlan combines a project's recommendations into one plan, or returns nil. With a
// search, the plan's covered and remaining sets and the steps of what remains are then judged
// on the graph all picked recommendations produce together; a nil search skips that.
func consolidatePlan(recommendations []Recommendation, search *planSearch) *ConsolidatedPlan {
	if len(recommendations) == 0 {
		return nil
	}
	picked, covered, rejected := pickCoverage(recommendations)
	plan := &ConsolidatedPlan{
		Recommendations: []string{},
		Actions:         []PlanAction{},
		Covered:         []string{},
		Remaining:       []RecommendationCopy{},
	}
	for _, r := range picked {
		plan.Recommendations = append(plan.Recommendations, r.ID)
	}
	for location := range covered {
		plan.Covered = append(plan.Covered, location)
	}
	sort.Strings(plan.Covered)
	plan.Actions, plan.Conflicts = planActions(picked)
	plan.Conflicts = mergeConflicts(plan.Conflicts, rejected)
	plan.Remaining = planRemaining(recommendations, covered)
	plan.Excluded = planExclusions(recommendations, picked)
	search.reconcile(plan, recommendations, picked)
	return plan
}

// planExclusions names each unpicked recommendation and why: its own non-found status, else a
// conflict with a picked recommendation's targets, else no added coverage.
func planExclusions(recommendations, picked []Recommendation) []PlanExclusion {
	pickedIDs := map[string]bool{}
	targets := map[pkgLocation]planTarget{}
	for _, r := range picked {
		pickedIDs[r.ID] = true
		for _, a := range r.Actions {
			if a.Target != "" {
				targets[pkgLocation{a.Package, a.Location}] = planTarget{a.Target, r.ID}
			}
		}
	}
	var excluded []PlanExclusion
	for _, r := range recommendations {
		if pickedIDs[r.ID] {
			continue
		}
		reason := "no_added_coverage"
		if r.Status != candidateFound {
			reason = r.Status
		} else if len(actionConflicts(r, targets)) != 0 {
			reason = "conflict"
		}
		excluded = append(excluded, PlanExclusion{Recommendation: r.ID, Reason: reason})
	}
	sort.Slice(excluded, func(i, j int) bool { return excluded[i].Recommendation < excluded[j].Recommendation })
	return excluded
}

// changesSomething reports whether an action names a target or edits a manifest.
func changesSomething(a RecommendationAction) bool {
	return a.Target != "" || a.ManifestEdit || len(a.ManifestEdits) != 0
}

// pickCoverage greedily selects candidates that add the most uncovered locations. A candidate
// whose targets conflict with an already picked one is not picked and is returned as conflicts.
func pickCoverage(recommendations []Recommendation) ([]Recommendation, map[string]bool, []PlanConflict) {
	covered := map[string]bool{}
	used := make([]bool, len(recommendations))
	targets := map[pkgLocation]planTarget{}
	var picked []Recommendation
	for {
		best, bestAdds := -1, 0
		for i, r := range recommendations {
			if used[i] || r.Status != candidateFound {
				continue
			}
			// Rule: a recommendation conflicting with a picked one is never picked, so covered counts picked actions only.
			if len(actionConflicts(r, targets)) != 0 {
				continue
			}
			adds := newLocations(r, covered)
			if adds == 0 {
				continue
			}
			if best < 0 || adds > bestAdds ||
				adds == bestAdds && (len(r.Actions) < len(recommendations[best].Actions) ||
					len(r.Actions) == len(recommendations[best].Actions) && r.ID < recommendations[best].ID) {
				best, bestAdds = i, adds
			}
		}
		if best < 0 {
			break
		}
		used[best] = true
		picked = append(picked, recommendations[best])
		for _, a := range recommendations[best].Actions {
			if a.Target != "" {
				targets[pkgLocation{a.Package, a.Location}] = planTarget{a.Target, recommendations[best].ID}
			}
		}
		for _, copy := range recommendations[best].Covered {
			covered[copy.Location] = true
		}
	}
	// Rule: a skipped conflicting recommendation is recorded only when it would still add coverage.
	var rejected []PlanConflict
	for i, r := range recommendations {
		if !used[i] && r.Status == candidateFound && newLocations(r, covered) != 0 {
			rejected = append(rejected, actionConflicts(r, targets)...)
		}
	}
	return picked, covered, rejected
}

type pkgLocation struct{ pkg, location string }

// actionConflicts lists where r's targets differ from the picked targets at the same package location.
func actionConflicts(r Recommendation, picked map[pkgLocation]planTarget) []PlanConflict {
	var conflicts []PlanConflict
	for _, a := range r.Actions {
		loc := pkgLocation{a.Package, a.Location}
		if first, ok := picked[loc]; ok && a.Target != "" && first.target != a.Target {
			conflicts = append(conflicts, PlanConflict{Package: a.Package, Location: a.Location,
				Targets: []string{first.target, a.Target}, Recommendations: []string{first.id, r.ID}})
		}
	}
	return conflicts
}

// mergeConflicts joins conflicts per package location with sorted, deduplicated targets and IDs.
func mergeConflicts(lists ...[]PlanConflict) []PlanConflict {
	merged := map[pkgLocation]*PlanConflict{}
	var order []pkgLocation
	for _, list := range lists {
		for _, c := range list {
			loc := pkgLocation{c.Package, c.Location}
			if merged[loc] == nil {
				merged[loc] = &PlanConflict{Package: c.Package, Location: c.Location}
				order = append(order, loc)
			}
			m := merged[loc]
			m.Targets = append(m.Targets, c.Targets...)
			m.Recommendations = append(m.Recommendations, c.Recommendations...)
		}
	}
	var conflicts []PlanConflict
	for _, loc := range order {
		m := merged[loc]
		sort.Strings(m.Targets)
		m.Targets = slices.Compact(m.Targets)
		sort.Strings(m.Recommendations)
		m.Recommendations = slices.Compact(m.Recommendations)
		conflicts = append(conflicts, *m)
	}
	sort.Slice(conflicts, func(i, j int) bool {
		if conflicts[i].Package != conflicts[j].Package {
			return conflicts[i].Package < conflicts[j].Package
		}
		return conflicts[i].Location < conflicts[j].Location
	})
	return conflicts
}

func newLocations(r Recommendation, covered map[string]bool) int {
	seen := map[string]bool{}
	count := 0
	for _, copy := range r.Covered {
		if !covered[copy.Location] && !seen[copy.Location] {
			seen[copy.Location] = true
			count++
		}
	}
	return count
}

type planTarget struct{ target, id string }

// planActions dedupes the picked recommendations' actions and records conflicting targets.
func planActions(picked []Recommendation) ([]PlanAction, []PlanConflict) {
	changed := map[string]bool{}
	for _, r := range picked {
		for _, a := range r.Actions {
			if a.Target != "" {
				changed[a.Location] = true
			}
		}
	}
	type actionKey struct{ action, pkg, location, declaration string }
	actions := []PlanAction{}
	slots := map[actionKey]int{}
	firstTarget := map[pkgLocation]string{}
	proposals := map[pkgLocation][]planTarget{}
	for _, r := range picked {
		for _, a := range r.Actions {
			// Rule: a plan action must change something; no-op actions stay on their recommendation only.
			if !changesSomething(a) {
				continue
			}
			if a.Action == rangeRefresh && a.Target == "" && changed[a.Location] {
				continue
			}
			loc := pkgLocation{a.Package, a.Location}
			if a.Target != "" {
				proposals[loc] = append(proposals[loc], planTarget{a.Target, r.ID})
				if first := firstTarget[loc]; first != "" && first != a.Target {
					continue
				}
				firstTarget[loc] = a.Target
			}
			key := actionKey{action: a.Action, pkg: a.Package, location: a.Location}
			if a.Action == dependencyResolution {
				key.declaration = a.Declaration
			}
			if slot, ok := slots[key]; ok {
				if actions[slot].Target == a.Target && !slices.Contains(actions[slot].Recommendations, r.ID) {
					actions[slot].Recommendations = append(actions[slot].Recommendations, r.ID)
				}
				continue
			}
			slots[key] = len(actions)
			actions = append(actions, PlanAction{RecommendationAction: a, Recommendations: []string{r.ID}})
		}
	}
	var conflicts []PlanConflict
	for loc, items := range proposals {
		conflict := PlanConflict{Package: loc.pkg, Location: loc.location}
		for _, item := range items {
			conflict.Targets = append(conflict.Targets, item.target)
			conflict.Recommendations = append(conflict.Recommendations, item.id)
		}
		sort.Strings(conflict.Targets)
		conflict.Targets = slices.Compact(conflict.Targets)
		if len(conflict.Targets) < 2 {
			continue
		}
		sort.Strings(conflict.Recommendations)
		conflict.Recommendations = slices.Compact(conflict.Recommendations)
		conflicts = append(conflicts, conflict)
	}
	sort.Slice(conflicts, func(i, j int) bool {
		if conflicts[i].Package != conflicts[j].Package {
			return conflicts[i].Package < conflicts[j].Package
		}
		return conflicts[i].Location < conflicts[j].Location
	})
	return actions, conflicts
}

// planRemaining lists uncovered locations once each, with the most actionable copy.
func planRemaining(recommendations []Recommendation, covered map[string]bool) []RecommendationCopy {
	chosen := map[string]RecommendationCopy{}
	consider := func(copy RecommendationCopy) {
		if copy.Record == nil || covered[copy.Location] {
			return
		}
		current, ok := chosen[copy.Location]
		if !ok || remainingRank(copy) > remainingRank(current) {
			chosen[copy.Location] = copy
		}
	}
	for _, r := range recommendations {
		for _, copy := range r.Covered {
			consider(copy)
		}
		for _, copy := range r.Remaining {
			consider(copy)
		}
	}
	remaining := make([]RecommendationCopy, 0, len(chosen))
	for _, copy := range chosen {
		remaining = append(remaining, copy)
	}
	sort.Slice(remaining, func(i, j int) bool { return remaining[i].Location < remaining[j].Location })
	return remaining
}

// remainingRank prefers non-separate_controller entries, then entries with next steps.
func remainingRank(copy RecommendationCopy) int {
	rank := 0
	if copy.Becomes != "" {
		// The plan's own changes decide where this record ends up.
		rank += 4
	}
	if copy.Reason != separateControllerReason {
		rank += 2
	}
	if len(copy.NextSteps) > 0 {
		rank++
	}
	return rank
}
