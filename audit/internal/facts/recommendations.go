package facts

import (
	"slices"
	"strings"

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
	// resolveAt does so for the releases at the given locations only.
	resolve   bool
	resolveAt map[string]bool
	// verifyFresh makes a refreshed child's dependency that no locked copy serves count as
	// resolved only when its release documents and advisories were read and the release the
	// package manager would install is clear; it is set while an in-range refresh is verified
	// against a breaking route.
	verifyFresh bool
	// peerProviders are the moved controllers of joint recommendations: a changed release's
	// peer on one of them is satisfied by its moved release when that release admits it.
	peerProviders map[string]bool
	// blocked records the selectors that exclude each tried controller release, by version.
	blocked map[string][]string
	// paired lists releases evaluated even when the ascending search stops short: the exact
	// versions sibling controllers move to, since publishers release companions in step.
	paired []string
	// after and afterChanged describe the graph the chosen plan produces: the selectors that
	// reach each location and the releases it installs. Next steps are judged on it.
	after        map[string][]Edge
	afterChanged map[string]releaseChoice
	// projections maps a changed location to the projected tree its release is judged on.
	projections map[string]*Projection
	// consolidated is set on the combined graph of a plan, where a copy that other declared
	// dependencies still select is judged by the member rule on their selectors.
	consolidated bool
}

func (s *candidateSearch) recommendations(project model.Project, locked []Copy, gaps []EdgeGap) []Recommendation {
	results := []Recommendation{}
	affected, uncertain := splitCopies(locked)
	if len(affected) == 0 {
		return results
	}
	var roots []Edge
	for _, root := range s.graph.roots {
		controller := s.graph.nodes[root.To]
		if root.Manifest == "" || root.ExcludedBy != "" || rootScope(root.Kind)&s.scope == 0 ||
			controller.Name == "" || !s.validVersion(controller.Version) {
			continue
		}
		item, ok := s.recommend(root, affected, uncertain, gaps, nil)
		if !ok {
			continue
		}
		item.ID = evidenceID(project.Dir, project.Ecosystem, item.Controller, item.Scope, item.Actions)
		results = append(results, item)
		roots = append(roots, root)
	}
	// Rule: a controller that leaves copies also evaluates the exact versions its sibling
	// controllers move to, when it publishes them, so a companion released in step with a
	// framework target is never missed by a bounded search.
	for i, item := range results {
		if s.policy == nil || item.Status == candidateFound && len(item.Remaining) == 0 {
			continue
		}
		controller := s.graph.nodes[roots[i].To]
		releases := s.snapshot(controller).Releases
		var paired []string
		for j, sibling := range results {
			if j == i || len(sibling.Actions) == 0 || sibling.Actions[0].Target == "" {
				continue
			}
			version := sibling.Actions[0].Target
			_, published := releases[version]
			tried := slices.ContainsFunc(item.Evaluated, func(trial RecommendationTrial) bool { return trial.Target == version })
			if published && !tried && !slices.Contains(paired, version) && s.newer(controller.Version, version) && s.policy.Stable(version) {
				paired = append(paired, version)
			}
		}
		if len(paired) == 0 {
			continue
		}
		slices.SortFunc(paired, s.policy.Compare)
		if again, ok := s.recommend(roots[i], affected, uncertain, gaps, paired); ok {
			again.ID = evidenceID(project.Dir, project.Ecosystem, again.Controller, again.Scope, again.Actions)
			results[i] = again
		}
	}
	return results
}

// splitCopies returns the affected copies with a record and the copies whose status is unknown
// for a reason other than scope.
func splitCopies(locked []Copy) (affected, uncertain []Copy) {
	for _, copy := range locked {
		if copy.Status == "affected" && copy.Record != nil {
			affected = append(affected, copy)
		} else if copy.Status == unknown && copy.Reason != "out_of_scope" {
			uncertain = append(uncertain, copy)
		}
	}
	return affected, uncertain
}

// recommend runs one controller's coordinated search; ok is false when the controller has no
// affected copy in its subtree.
func (s *candidateSearch) recommend(root Edge, affected, uncertain []Copy, gaps []EdgeGap, paired []string) (Recommendation, bool) {
	controller := s.graph.nodes[root.To]
	search := coordinatedSearch{candidateSearch: s, root: root, gaps: gaps, affected: affected, uncertain: uncertain, budget: recommendationBudget, paired: paired}
	search.indexMembers()
	if len(search.members) == 0 && search.budget > 0 {
		return Recommendation{}, false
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
		item = search.projectReleases(item)
		search.addNextSteps(&item)
		search.annotateChanges(&item)
		item.InstalledDeprecated = s.snapshot(controller).Releases[controller.Version].Deprecated
	}
	return item, true
}

func (s *coordinatedSearch) indexMembers() {
	s.indexMembersFrom([]string{s.root.To})
}

// indexMembersFrom collects the subtree below the start locations and the affected copies in it.
func (s *coordinatedSearch) indexMembersFrom(starts []string) {
	s.subtree = make(map[string]bool)
	queue := slices.Clone(starts)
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
	if evidenced.Status == candidateFound {
		if inPlace, ok := s.verifiedInPlace(evidenced); ok {
			return inPlace
		}
		return evidenced
	}
	if !slices.ContainsFunc(evidenced.Evaluated, func(trial RecommendationTrial) bool {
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
	// Preserve a known unsafe trial when resolving another edge was required to reach it.
	held := make(map[string]RecommendationTrial)
	for _, trial := range resolved.Evaluated {
		if slices.Contains(trial.Held, introducesAffected) {
			held[trial.Target] = trial
		}
	}
	for i, trial := range evidenced.Evaluated {
		if resolution, ok := held[trial.Target]; ok {
			evidenced.Evaluated[i] = resolution
		}
	}
	return evidenced
}

// verifiedInPlace applies the owner's rule of 2026-12-09 to an evidenced plan that crosses a
// breaking boundary (a major, or a 0.x minor): when the in-place trial, with the controller
// where it is, was held only by child_routes_unverified, the resolution pass runs on it, and a
// refresh that then clears every copy the breaking plan covers is the recommendation. The
// breaking release stays as the full-coverage alternative. A refresh that clears only some of
// those copies loses to the breaking plan by the rule that the plan covering more wins.
func (s *coordinatedSearch) verifiedInPlace(evidenced Recommendation) (Recommendation, bool) {
	if len(evidenced.Actions) == 0 || evidenced.Actions[0].Target == "" || len(evidenced.Evaluated) == 0 {
		return Recommendation{}, false
	}
	first := evidenced.Evaluated[0]
	node := s.graph.nodes[s.root.To]
	target := evidenced.Actions[0].Target
	if first.Target != "" || len(first.Held) == 0 || slices.ContainsFunc(first.Held, func(reason string) bool { return reason != "child_routes_unverified" }) ||
		!refactorChange(s.changeSize(node.Version, target), node.Version) {
		return Recommendation{}, false
	}
	s.resolve, s.verifyFresh, s.budget = true, true, recommendationBudget
	inPlace := s.tryController("", Release{})
	s.resolve, s.verifyFresh = false, false
	if inPlace.Status != candidateFound || inPlace.Eligibility != "eligible" || len(inPlace.Actions) == 0 || inPlace.Actions[0].Target != "" ||
		slices.ContainsFunc(evidenced.Covered, func(c RecommendationCopy) bool {
			return !slices.ContainsFunc(inPlace.Covered, func(d RecommendationCopy) bool { return d.Location == c.Location })
		}) {
		return Recommendation{}, false
	}
	inPlace.MinimumKnown = len(inPlace.GapIDs) == 0 && !inPlace.searchIncomplete
	inPlace.Alternatives = []RecommendationAlternative{{Kind: "full_coverage", Target: target, ChangeSize: s.changeSize(node.Version, target),
		Coverage: evidenced.Coverage, Covered: len(evidenced.Covered), Reason: evidenced.Reason}}
	inPlace.Evaluated = slices.Clone(evidenced.Evaluated)
	inPlace.Evaluated[0] = s.trial("", inPlace)
	return inPlace, true
}

func (s *coordinatedSearch) chooseOnce() Recommendation {
	node := s.graph.nodes[s.root.To]
	best := s.tryController("", Release{})
	trials := []RecommendationTrial{s.trial("", best)}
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
	versions := s.versions(snapshot)
	newest := ""
	for i := len(versions) - 1; i >= 0; i-- {
		if s.newer(node.Version, versions[i]) && s.policy.Stable(versions[i]) {
			newest = versions[i]
			break
		}
	}
	// The newest stable release is always evaluated: a tenth of the budget is held back for it
	// so a long release list cannot hide the line's current release.
	reserve := s.budget / 10
	s.budget -= reserve
	tried := map[string]bool{}
	// upper is the highest release on the minimum's line that covers at least as much; it
	// becomes the target, because a compatible release needs no rework and carries later fixes.
	var upper *Recommendation
	upperVersion := ""
	// own is the first release that clears the controller's own copy, and ownUpper the highest
	// release on its line that does so with no more work. A route on that line is preferred to
	// one on a later major, because a later major can need a refactor.
	var own, ownUpper *Recommendation
	ownVersion, ownUpperVersion, ownIncomplete := "", "", false
	consider := func(version string) {
		tried[version] = true
		result := s.tryController(version, snapshot.Releases[version])
		trials = append(trials, s.trial(version, result))
		if result.Status == candidateFound {
			// Versions ascend, so the first release covering the controller's own copy (or, when
			// the controller is not a member, the first candidate-found release) is the minimum.
			covers := slices.ContainsFunc(result.Covered, func(copy RecommendationCopy) bool { return copy.Location == s.root.To })
			if minimum == nil || rootMember && covers && !ownMinimum {
				minimum, ownMinimum = &RecommendationAlternative{
					Kind: "minimum", Target: version, Coverage: result.Coverage, Covered: len(result.Covered), Reason: result.Reason,
				}, covers
			}
			if rootMember && covers && result.Eligibility == "eligible" {
				switch {
				case own == nil:
					own, ownVersion, ownIncomplete = &result, version, incomplete
				case s.compatible(ownVersion, version) && s.noMoreOwnWork(*own, result) &&
					(ownUpperVersion == "" || s.policy.Compare(ownUpperVersion, version) < 0):
					ownUpper, ownUpperVersion = &result, version
				}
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
			if s.compatible(best.Actions[0].Target, version) && s.noMoreWork(best, result) &&
				(upperVersion == "" || s.policy.Compare(upperVersion, version) < 0) {
				upper, upperVersion = &result, version
			}
			return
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
	for _, version := range versions {
		if !spendVisit(&s.budget) {
			break
		}
		if !s.newer(node.Version, version) || !s.policy.Stable(version) {
			continue
		}
		consider(version)
	}
	limited := s.budget == 0
	s.budget += reserve
	foundInOrder := found
	for _, version := range append(slices.Clone(s.paired), newest) {
		if version != "" && !tried[version] {
			consider(version)
		}
	}
	// The newest release on the own copy's line is tried too, for the same reason.
	if own != nil {
		for i := len(versions) - 1; i >= 0; i-- {
			if version := versions[i]; s.policy.Stable(version) && s.compatible(ownVersion, version) {
				if !tried[version] {
					consider(version)
				}
				break
			}
		}
	}
	// The newest release on the minimum's line is always tried, so the compatible target is
	// known even when the ascending search stopped short of it.
	if found {
		for i := len(versions) - 1; i >= 0; i-- {
			if version := versions[i]; s.policy.Stable(version) && s.compatible(best.Actions[0].Target, version) {
				if !tried[version] {
					consider(version)
				}
				break
			}
		}
	}
	limited = limited || s.budget == 0
	if found && !foundInOrder {
		// The newest release cleared the controller after the ascending search stopped short, so
		// a lower release may also clear it.
		best.MinimumKnown = false
		if best.Reason == "" {
			best.Reason = "minimum_unknown"
		}
	}
	if upper != nil {
		// Rule: the target is the highest compatible release with at least the minimum's
		// coverage; the minimum stays listed as an alternative.
		lowest := best
		chosen := *upper
		chosen.MinimumKnown, chosen.GapIDs = lowest.MinimumKnown, lowest.GapIDs
		if chosen.Reason == "" {
			chosen.Reason = lowest.Reason
		}
		best = chosen
		if minimum == nil || minimum.Target != lowest.Actions[0].Target {
			minimum = &RecommendationAlternative{Kind: "minimum", Target: lowest.Actions[0].Target, Coverage: lowest.Coverage,
				Covered: len(lowest.Covered), Reason: lowest.Reason}
		}
		alternatives = slices.DeleteFunc(alternatives, func(a RecommendationAlternative) bool { return a.Target == upperVersion })
	}
	if own != nil && len(best.Actions) > 0 && best.Actions[0].Target != "" && !s.compatible(ownVersion, best.Actions[0].Target) &&
		s.policy.Compare(ownVersion, best.Actions[0].Target) < 0 {
		// Rule: a compatible bump that clears the controller's own copy is preferred to a later
		// major that covers more. The copies it leaves get next steps, and the later major is
		// listed as the full-coverage alternative, the route a refactor specification would take.
		full, fullVersion := best, best.Actions[0].Target
		chosen := *own
		if ownUpper != nil {
			chosen = *ownUpper
		}
		chosen.MinimumKnown = !ownIncomplete && !own.searchIncomplete && len(own.GapIDs) == 0
		best, found = chosen, true
		minimum = &RecommendationAlternative{Kind: "minimum", Target: ownVersion, Coverage: own.Coverage, Covered: len(own.Covered), Reason: own.Reason}
		alternatives = []RecommendationAlternative{{Kind: "full_coverage", Target: fullVersion, ChangeSize: s.changeSize(node.Version, fullVersion),
			Coverage: full.Coverage, Covered: len(full.Covered), Reason: full.Reason}}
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
	case limited && found:
		best.AlternativesReason = "recommendation_limit"
	case limited && !found:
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

// trial records an evaluated release with the selectors that excluded it.
func (s *coordinatedSearch) trial(target string, result Recommendation) RecommendationTrial {
	trial := recommendationTrial(target, result)
	trial.Blockers = slices.Concat(s.blocked[target], trial.Blockers)
	return trial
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
	var blockers []string
	if item := result.introduced; item != nil {
		blocker := target + " introduces " + item.Name + "@" + item.Version
		if len(item.AdvisoryIDs) > 0 {
			blocker += " (" + strings.Join(item.AdvisoryIDs, ", ") + ")"
		}
		blockers = []string{blocker}
	}
	return RecommendationTrial{
		Target: target, Status: result.Status, Coverage: result.Coverage, Eligibility: result.Eligibility,
		Covered: len(result.Covered), Held: slices.Compact(held), Blockers: blockers, owners: result.owners,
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

// compatible reports whether moving from one release to another stays on its line: the same
// major version, or the same minor for a 0.x release, where semver allows breaking changes.
func (s *candidateSearch) compatible(from, to string) bool {
	if from == to || s.policy != nil && s.policy.Valid(from) && s.policy.Valid(to) && s.policy.Compare(from, to) == 0 {
		return true
	}
	switch s.changeSize(from, to) {
	case "patch":
		return true
	case "minor":
		return !strings.HasPrefix(strings.TrimPrefix(strings.TrimSpace(from), "v"), "0.")
	}
	return false
}

// noMoreWork reports whether a candidate is at least as good as the minimum without adding
// work: it clears the controller, stays eligible, covers as many copies, and needs no more
// actions, resolutions or conditional copies.
func (s *coordinatedSearch) noMoreWork(minimum, candidate Recommendation) bool {
	return s.clearsController(candidate) && candidate.Eligibility == "eligible" &&
		len(candidate.Covered) >= len(minimum.Covered) && len(candidate.Actions) <= len(minimum.Actions) &&
		(!candidate.RequiresResolution || minimum.RequiresResolution) && candidate.ConditionalCopies <= minimum.ConditionalCopies
}

// noMoreOwnWork reports whether a release on the own copy's line still clears that copy, stays
// eligible and covers as many copies as the first one, without more actions, resolutions or
// conditional copies.
func (s *coordinatedSearch) noMoreOwnWork(first, candidate Recommendation) bool {
	return slices.ContainsFunc(candidate.Covered, func(copy RecommendationCopy) bool { return copy.Location == s.root.To }) &&
		candidate.Eligibility == "eligible" && len(candidate.Covered) >= len(first.Covered) &&
		len(candidate.Actions) <= len(first.Actions) && (!candidate.RequiresResolution || first.RequiresResolution) &&
		candidate.ConditionalCopies <= first.ConditionalCopies
}
