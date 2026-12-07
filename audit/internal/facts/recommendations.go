package facts

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type coordinatedSearch struct {
	*candidateSearch
	root      Edge
	members   []Copy
	affected  []Copy
	uncertain []Copy
	subtree   map[string]bool
	gaps      []EdgeGap
	budget    int
	// resolve lets a changed release's dependency without an evidenced lock route be resolved
	// afresh by the package manager. It is set only after the evidenced search finds no plan.
	resolve bool
}

func (s *candidateSearch) recommendations(project model.Project, locked []Copy, gaps []EdgeGap) []Recommendation {
	results := []Recommendation{}
	var affected, uncertain []Copy
	for _, copy := range locked {
		if copy.Status == "affected" && copy.Record != nil {
			affected = append(affected, copy)
		} else if copy.Status == unknown && copy.Reason != "out_of_scope" {
			uncertain = append(uncertain, copy)
		}
	}
	if len(affected) == 0 {
		return results
	}
	for _, root := range s.graph.roots {
		controller := s.graph.nodes[root.To]
		if root.Manifest == "" || root.ExcludedBy != "" || rootScope(root.Kind)&s.scope == 0 ||
			controller.Name == "" || !s.validVersion(controller.Version) {
			continue
		}
		search := coordinatedSearch{candidateSearch: s, root: root, gaps: gaps, affected: affected, uncertain: uncertain, budget: recommendationBudget}
		search.indexMembers()
		if len(search.members) == 0 && search.budget > 0 {
			continue
		}
		item := search.base()
		if s.declarationHold != "" {
			item.Reason = s.declarationHold
			for _, gap := range gaps {
				if gap.Reason == item.Reason && candidateScope(gap.Scope)&s.scope != 0 {
					item.GapIDs = append(item.GapIDs, gap.ID)
				}
			}
			for _, copy := range search.members {
				item.Remaining = append(item.Remaining, search.copyEvidence(copy, s.selecting(copy.Location), "", item.Reason))
			}
		} else {
			item = search.choose()
			search.addNextSteps(&item)
		}
		item.ID = evidenceID(project.Dir, project.Ecosystem, item.Controller, item.Scope, item.Actions)
		results = append(results, item)
	}
	return results
}

func (s *coordinatedSearch) indexMembers() {
	s.subtree = make(map[string]bool)
	queue := []string{s.root.To}
	for i := 0; i < len(queue); i++ {
		if s.subtree[queue[i]] {
			continue
		}
		s.subtree[queue[i]] = true
		for _, edge := range s.graph.outgoing[queue[i]] {
			if !spendVisit(&s.budget) {
				break
			}
			if traversable(edge.Kind) && edge.ExcludedBy == "" && edge.To != "" {
				queue = append(queue, edge.To)
			}
		}
	}
	for _, copy := range s.affected {
		if s.subtree[copy.Location] {
			s.members = append(s.members, copy)
		}
	}
}

func (s *coordinatedSearch) base() Recommendation {
	return Recommendation{
		Controller: s.root, Scope: rootScope(s.root.Kind).name(), Actions: []RecommendationAction{},
		Status: unknown, Coverage: unknown, Eligibility: unknown, AdvisoryScope: "complete-for-snapshot",
		Covered: []RecommendationCopy{}, Remaining: []RecommendationCopy{},
		ReleaseEvidence: []RecommendationRelease{},
	}
}

// choose prefers a plan whose every route is evidenced in the lockfile. Only when that search
// finds no plan because a changed release declares dependencies the lockfile cannot route, or
// a refreshed child has dependencies of its own, does it search again, with its own visit
// budget, letting the package manager resolve those dependencies afresh. Such a plan always
// requires resolution and never claims complete coverage.
func (s *coordinatedSearch) choose() Recommendation {
	evidenced := s.chooseOnce()
	if evidenced.Status == candidateFound || !slices.ContainsFunc(evidenced.Evaluated, func(trial RecommendationTrial) bool {
		return slices.Contains(trial.Held, "changed_dependency_route") || slices.Contains(trial.Held, "child_routes_unverified")
	}) {
		return evidenced
	}
	s.resolve, s.budget = true, recommendationBudget
	resolved := s.chooseOnce()
	s.resolve = false
	if resolved.Status == candidateFound {
		return resolved
	}
	return evidenced
}

func (s *coordinatedSearch) chooseOnce() Recommendation {
	node := s.graph.nodes[s.root.To]
	best := s.tryController("", Release{})
	trials := []RecommendationTrial{recommendationTrial("", best)}
	if s.budget == 0 {
		best.Reason = "recommendation_limit"
		if best.Status != candidateFound {
			best.Status, best.Coverage = unknown, unknown
		}
		best.Evaluated = trials
		best.MinimumKnown = false
		return best
	}
	if s.clearsController(best) {
		// The current declarations already permit the smallest operation.
		best.MinimumKnown = len(best.GapIDs) == 0 && !best.searchIncomplete
		best.Evaluated = trials
		return best
	}
	snapshot := s.snapshot(node)
	incomplete := !snapshot.Complete || best.Status == unknown || best.searchIncomplete
	var alternatives []RecommendationAlternative
	found := false
	var minimum *RecommendationAlternative
	ownMinimum := false
	var runtimeOption *RecommendationRuntimeOption
	rootMember := slices.ContainsFunc(s.members, func(copy Copy) bool { return copy.Location == s.root.To })
	for _, version := range s.versions(snapshot) {
		if !spendVisit(&s.budget) {
			break
		}
		if !s.newer(node.Version, version) || !s.policy.Stable(version) {
			continue
		}
		result := s.tryController(version, snapshot.Releases[version])
		trials = append(trials, recommendationTrial(version, result))
		if result.Status == candidateFound {
			// Versions ascend, so the first release covering the controller's own copy (or, when
			// the controller is not a member, the first candidate-found release) is the minimum.
			covers := slices.ContainsFunc(result.Covered, func(copy RecommendationCopy) bool { return copy.Location == s.root.To })
			if minimum == nil || rootMember && covers && !ownMinimum {
				minimum, ownMinimum = &RecommendationAlternative{
					Kind: "minimum", Target: version, Coverage: result.Coverage, Covered: len(result.Covered), Reason: result.Reason,
				}, covers
			}
		}
		if runtimeOption == nil && rootMember && result.Eligibility == "ineligible" && result.Reason == "runtime_incompatible" {
			if status, _ := s.proposedAdvisories(node, version); status == clears {
				runtimeOption = &RecommendationRuntimeOption{Target: version, Engines: snapshot.Releases[version].Engines}
			}
		}
		if found {
			if size := s.changeSize(best.Actions[0].Target, version); size == "patch" {
				alternatives = append(alternatives, RecommendationAlternative{
					Target: version, ChangeSize: size, Coverage: result.Coverage, Covered: len(result.Covered), Reason: result.Reason,
				})
			}
			continue
		}
		switch {
		case s.clearsController(result):
			best, found = result, true
			best.MinimumKnown = !incomplete && !result.searchIncomplete && len(best.GapIDs) == 0
			if incomplete || result.searchIncomplete {
				best.Reason = "minimum_unknown"
			}
		case len(result.Covered) > len(best.Covered) || best.Reason == "" && result.Reason != "" || len(result.Covered) == len(best.Covered) && result.Reason == "override_removal_requires_resolution":
			best = result
		}
		incomplete = incomplete || result.Status == unknown || result.searchIncomplete
	}
	best.Alternatives = alternatives
	if minimum != nil && len(best.Actions) > 0 && best.Actions[0].Target != minimum.Target {
		minimum.ChangeSize = s.changeSize(node.Version, minimum.Target)
		best.Alternatives = append([]RecommendationAlternative{*minimum}, alternatives...)
	}
	if runtimeOption != nil && !s.clearsController(best) {
		best.RuntimeOption = runtimeOption
	}
	best.Evaluated = trials
	switch {
	case s.budget == 0 && found:
		best.AlternativesReason = "recommendation_limit"
	case s.budget == 0 && !found:
		best.MinimumKnown, best.Reason = false, "recommendation_limit"
		if best.Status != candidateFound {
			best.Status, best.Coverage = unknown, unknown
		}
	case best.Status == candidateFound && !found:
		best.MinimumKnown = false
	case best.Status != candidateFound && incomplete:
		best.Status, best.Coverage = unknown, unknown
		best.Reason = fallbackReason(snapshot.Reason, fallbackReason(best.Reason, "inconclusive_search"))
	}
	return best
}

// maxChangedIntermediates bounds how many intermediate packages one trial changes at once.
// Combinations beyond it grow exponentially on real graphs and are reported as an incomplete search.
const maxChangedIntermediates = 2

type releaseChoice struct {
	version string
	release Release
}

func (s *coordinatedSearch) tryController(version string, release Release) Recommendation {
	choices := make(map[string]releaseChoice)
	if version != "" {
		choices[s.root.To] = releaseChoice{version, release}
	}
	best := s.evaluatePlan(choices)
	if s.clearsController(best) || s.budget == 0 || best.Eligibility == "ineligible" ||
		best.Eligibility == unknown {
		return best
	}
	// Only a controller release can clear the controller's own affected copy, and only an
	// intermediate on a path to a remaining copy can change how that copy resolves.
	remaining := make(map[string]bool, len(best.Remaining))
	for _, copy := range best.Remaining {
		remaining[copy.Location] = true
	}
	if remaining[s.root.To] {
		return best
	}
	var intermediates []string
	for location := range s.subtree {
		if location == s.root.To || slices.ContainsFunc(s.members, func(copy Copy) bool { return copy.Location == location }) {
			continue
		}
		node := s.graph.nodes[location]
		if node.Public && len(s.graph.outgoing[location]) > 0 && s.validVersion(node.Version) && s.reachesAny(location, remaining) {
			intermediates = append(intermediates, location)
		}
	}
	slices.Sort(intermediates)
	incomplete := false
	// The search for the current declarations may spend a quarter of the remaining budget and each
	// controller release an eighth, so later releases are still tried on large graphs.
	share := 8
	if version == "" {
		share = 4
	}
	floor := s.budget - s.budget/share
	spend := func() bool {
		if s.budget <= floor {
			if s.budget > 0 {
				incomplete = true
			}
			return false
		}
		return spendVisit(&s.budget)
	}
	var visit func(int, int) bool
	visit = func(start, depth int) bool {
		for i := start; i < len(intermediates); i++ {
			location := intermediates[i]
			node := s.graph.nodes[location]
			if !spend() {
				return false
			}
			snapshot := s.snapshot(node)
			incomplete = incomplete || !snapshot.Complete
			for _, version := range s.versions(snapshot) {
				if !spend() {
					return false
				}
				if !s.newer(node.Version, version) || !s.policy.Stable(version) {
					continue
				}
				choices[location] = releaseChoice{version, snapshot.Releases[version]}
				plan := s.evaluatePlan(choices)
				if s.clearsController(plan) {
					best = plan
					best.searchIncomplete = best.searchIncomplete || incomplete
					return true
				}
				if len(plan.Covered) > len(best.Covered) || len(plan.Covered) == len(best.Covered) && plan.Reason == "override_removal_requires_resolution" {
					best = plan
				}
				incomplete = incomplete || plan.Status == unknown || plan.searchIncomplete
				if depth+1 >= maxChangedIntermediates {
					incomplete = incomplete || i+1 < len(intermediates)
				} else if visit(i+1, depth+1) {
					return true
				}
				delete(choices, location)
			}
		}
		return false
	}
	visit(0, 0)
	best.searchIncomplete = best.searchIncomplete || incomplete
	return best
}

func (s *coordinatedSearch) clearsController(result Recommendation) bool {
	return result.Status == candidateFound && len(s.members) > 0 && len(result.Covered) == len(s.members)
}

func recommendationTrial(target string, result Recommendation) RecommendationTrial {
	var held []string
	if result.Reason != "" {
		held = append(held, result.Reason)
	}
	for _, copy := range result.Remaining {
		if copy.Reason != "" {
			held = append(held, copy.Reason)
		}
	}
	slices.Sort(held)
	return RecommendationTrial{
		Target: target, Status: result.Status, Coverage: result.Coverage, Eligibility: result.Eligibility,
		Covered: len(result.Covered), Held: slices.Compact(held),
	}
}

// reachesAny reports whether a locked location has a dependency path to any of the targets.
func (s *coordinatedSearch) reachesAny(location string, targets map[string]bool) bool {
	seen := map[string]bool{location: true}
	queue := []string{location}
	for i := 0; i < len(queue); i++ {
		for _, edge := range s.graph.outgoing[queue[i]] {
			if edge.To == "" || seen[edge.To] || !traversable(edge.Kind) {
				continue
			}
			if targets[edge.To] {
				return true
			}
			seen[edge.To] = true
			queue = append(queue, edge.To)
		}
	}
	return false
}
