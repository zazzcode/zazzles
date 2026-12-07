package facts

import (
	"slices"
	"sort"
)

const (
	rangeRefreshAction         = "range-refresh"
	dependencyResolutionAction = "dependency-resolution"
	separateControllerReason   = "separate_controller"
)

// consolidatePlan combines a project's recommendations into one plan, or returns nil.
func consolidatePlan(recommendations []Recommendation) *ConsolidatedPlan {
	if len(recommendations) == 0 {
		return nil
	}
	picked, covered := pickCoverage(recommendations)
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
	plan.Remaining = planRemaining(recommendations, covered)
	return plan
}

// pickCoverage greedily selects candidates that add the most uncovered locations.
func pickCoverage(recommendations []Recommendation) ([]Recommendation, map[string]bool) {
	covered := map[string]bool{}
	used := make([]bool, len(recommendations))
	var picked []Recommendation
	for {
		best, bestAdds := -1, 0
		for i, r := range recommendations {
			if used[i] || r.Status != candidateFound {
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
			return picked, covered
		}
		used[best] = true
		picked = append(picked, recommendations[best])
		for _, copy := range recommendations[best].Covered {
			covered[copy.Location] = true
		}
	}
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
	type pkgLocation struct{ pkg, location string }
	firstTarget := map[pkgLocation]string{}
	proposals := map[pkgLocation][]planTarget{}
	for _, r := range picked {
		for _, a := range r.Actions {
			if a.Action == rangeRefreshAction && a.Target == "" && changed[a.Location] {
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
			if a.Action == dependencyResolutionAction {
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
	if copy.Reason != separateControllerReason {
		rank += 2
	}
	if len(copy.NextSteps) > 0 {
		rank++
	}
	return rank
}
