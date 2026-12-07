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

func (s *coordinatedSearch) choose() Recommendation {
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
	for _, version := range s.versions(snapshot) {
		if !spendVisit(&s.budget) {
			break
		}
		if !s.newer(node.Version, version) || !s.policy.Stable(version) {
			continue
		}
		result := s.tryController(version, snapshot.Releases[version])
		trials = append(trials, recommendationTrial(version, result))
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
	var intermediates []string
	for location := range s.subtree {
		if location == s.root.To || slices.ContainsFunc(s.members, func(copy Copy) bool { return copy.Location == location }) {
			continue
		}
		node := s.graph.nodes[location]
		if node.Public && len(s.graph.outgoing[location]) > 0 && s.validVersion(node.Version) {
			intermediates = append(intermediates, location)
		}
	}
	slices.Sort(intermediates)
	incomplete := false
	var visit func(int) bool
	visit = func(start int) bool {
		for i := start; i < len(intermediates); i++ {
			location := intermediates[i]
			node := s.graph.nodes[location]
			if !spendVisit(&s.budget) {
				return false
			}
			snapshot := s.snapshot(node)
			incomplete = incomplete || !snapshot.Complete
			for _, version := range s.versions(snapshot) {
				if !spendVisit(&s.budget) {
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
				if visit(i + 1) {
					return true
				}
				delete(choices, location)
			}
		}
		return false
	}
	visit(0)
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
