package facts

import (
	"cmp"
	"maps"
	"slices"
)

// projectionTriggers are the held codes of a controller trial that call for a projection.
var projectionTriggers = []string{"changed_dependency_route", "child_routes_unverified", "requires_resolution"}

// projectionCandidate is one release chosen for projection: its line's breaking distance from
// the installed line, and whether it is the newest of its line or the minimum alternative.
type projectionCandidate struct {
	version  string
	release  Release
	distance int
	minimum  bool
}

// projectedResult is a projected trial with the candidate it was run for.
type projectedResult struct {
	projectionCandidate
	result Recommendation
}

// projectedTrial is the coordinated trial of one controller release judged on its projected
// tree: the member rule of planFor with the projection's reused routes as the release's edges,
// and the outcome table for each copy no route reaches any more.
func (s *coordinatedSearch) projectedTrial(version string, release Release) Recommendation {
	p := s.project(version, release)
	saved, resolve := s.projections, s.resolve
	s.projections, s.resolve = map[string]*Projection{s.root.To: p}, false
	result := s.evaluatePlan(map[string]releaseChoice{s.root.To: {version, release}})
	s.projections, s.resolve = saved, resolve
	result.projection = p
	if p.Stop != "" {
		return result
	}
	if len(result.Actions) > 0 {
		result.Actions[0].UnmetPeers = p.UnmetPeers
		result.Actions[0].UndatedDependencies = p.Undated
	}
	if p.Partial {
		// Rule: a projection whose advisory coverage is partial clears nothing, because
		// "introduces no affected version" cannot be known.
		result.AdvisoryScope = "partial"
		for _, entry := range result.Covered {
			entry.Target, entry.Becomes, entry.Reason = "", "", advisoryScopePartial
			result.Remaining = append(result.Remaining, entry)
		}
		if len(result.Covered) > 0 {
			result.Covered = []RecommendationCopy{}
			result.Actions = result.Actions[:1]
			result.ConditionalCopies = 0
			slices.SortFunc(result.Remaining, func(a, b RecommendationCopy) int { return cmp.Compare(a.Location, b.Location) })
			result.Status, result.Coverage, result.Reason = unknown, unknown, advisoryScopePartial
		}
	}
	return result
}

// projectedMember applies the outcome table to an affected copy beneath a projected controller:
// a copy the projected tree keeps at its location through a reused locked route is judged by
// the member rule on that route; of the others, a copy another declared dependency reaches
// stays with separate_controller (on a plan's combined graph it is judged by the member rule on
// those selectors), and any other copy is removed, replaced or still affected as the projected
// tree holds its name. ok is false when the copy is not beneath a projection or
// is judged by the member rule.
func (s *coordinatedSearch) projectedMember(copy Copy, selected, resolutions []Edge, changed map[string]releaseChoice) (RecommendationCopy, Release, string, bool) {
	if len(s.projections) == 0 || copy.Bundled != nil && *copy.Bundled {
		return RecommendationCopy{}, Release{}, "", false
	}
	if _, moved := changed[copy.Location]; moved {
		return RecommendationCopy{}, Release{}, "", false
	}
	var owners []*Projection
	avoid := map[string]bool{}
	for _, location := range slices.Sorted(maps.Keys(s.projections)) {
		p := s.projections[location]
		if p.Stop == "" && changed[location].version == p.Target && s.reachesAny(location, map[string]bool{copy.Location: true}) {
			owners = append(owners, p)
			avoid[location] = true
		}
	}
	if len(owners) == 0 {
		return RecommendationCopy{}, Release{}, "", false
	}
	kept := slices.ContainsFunc(owners, func(p *Projection) bool { return p.reusedAt[copy.Location] })
	if kept && len(selected) > 0 {
		return RecommendationCopy{}, Release{}, "", false
	}
	// Rule: on a plan's combined graph a copy the projection drops but other declared
	// dependencies still select keeps the disposition and steps their selectors give it; the
	// separate_controller outcome describes one controller's trial only.
	if !kept && s.consolidated && len(selected) > 0 {
		return RecommendationCopy{}, Release{}, "", false
	}
	// others are the changed releases other than the projected owners that reach the copy on the
	// locked graph. On a combined graph that holds joint members, a route through them is replaced
	// by what their new releases declare, which selects nothing here, so it is no alternate
	// route; without joint members the 13.06 rule stands.
	var others map[string]releaseChoice
	if !kept {
		if s.consolidated && len(s.peerProviders) > 0 {
			for _, location := range slices.Sorted(maps.Keys(changed)) {
				if !avoid[location] && s.reachesAny(location, map[string]bool{copy.Location: true}) {
					if others == nil {
						others = map[string]releaseChoice{}
					}
					others[location] = changed[location]
				}
			}
		}
		through := maps.Clone(avoid)
		for location := range others {
			through[location] = true
		}
		switch s.alternateRouteAvoiding(copy.Location, through, &s.budget) {
		case "route_limit":
			return s.copyEvidence(copy, selected, "", "recommendation_limit"), Release{}, unknown, true
		case "alternate_route":
			return s.copyEvidence(copy, selected, "", separateControllerReason), Release{}, rejected, true
		}
		if len(selected) > 0 {
			return RecommendationCopy{}, Release{}, "", false
		}
	}
	var entry RecommendationCopy
	outcome := clears
	for _, p := range owners {
		next, result := s.projectedOutcome(copy, p)
		if outcome == clears {
			entry, outcome = next, result
		}
	}
	// Rule: a copy the other changed releases also reached is removed only when none of them,
	// nor anything they resolve afresh, declares its package.
	if outcome == clears && len(others) > 0 && !s.droppedByChanged(copy, others, resolutions) {
		return s.copyEvidence(copy, selected, "", "requires_resolution"), Release{}, unknown, true
	}
	return entry, Release{}, outcome, true
}

// projectedOutcome is the outcome table for a copy no route of the projected tree reaches.
func (s *coordinatedSearch) projectedOutcome(copy Copy, p *Projection) (RecommendationCopy, string) {
	versions := p.Packages[copy.Name]
	if len(versions) == 0 {
		return s.copyEvidence(copy, nil, "", "removed_by_target"), clears
	}
	var clean []ProjectedPackage
	unknownSeen := false
	for _, projected := range versions {
		switch status, _ := s.classifyVersion(copy, projected.Version); status {
		case rejected:
			return s.copyEvidence(copy, nil, projected.Version, projectedAffected), rejected
		case unknown:
			unknownSeen = true
		default:
			clean = append(clean, projected)
		}
	}
	if unknownSeen {
		return s.copyEvidence(copy, nil, "", "advisory_range_unknown"), unknown
	}
	best := clean[0]
	for _, projected := range clean[1:] {
		if s.policy.Compare(best.Version, projected.Version) < 0 {
			best = projected
		}
	}
	entry := s.copyEvidence(copy, nil, best.Version, replacedByTarget)
	if best.Reused {
		entry.Becomes = best.Location
	}
	return entry, clears
}

// projectReleases runs the projected trials of a controller after its search: the newest
// eligible stable release of the installed line, of the three nearest later breaking lines and of
// the newest line, and the minimum alternative, when their trial holds a projection trigger. Each projected trial
// replaces its release's entry in evaluated[]; the selection rule then decides the target.
func (s *coordinatedSearch) projectReleases(item Recommendation) Recommendation {
	if !projectionEnabled || s.policy == nil || s.source == nil || s.match == nil {
		return item
	}
	candidates := s.projectionCandidates(item)
	if len(candidates) == 0 {
		return item
	}
	budget, resolve := s.budget, s.resolve
	// The projection phase has its own visit allowance; when it is spent, projections stop
	// with projection_limit.
	s.budget = recommendationBudget
	// Rule: when a release's projected tree needs a too young package, the next release of its line
	// is projected instead. The visit allowance bounds this.
	for held := -1; checksNew(s.graph.nodes[s.root.To]) && held != len(s.young); candidates = s.projectionCandidates(item) {
		held = len(s.young)
		for _, candidate := range candidates {
			s.project(candidate.version, candidate.release)
		}
	}
	var results []projectedResult
	evaluated := slices.Clone(item.Evaluated)
	for _, candidate := range candidates {
		result := s.projectedTrial(candidate.version, candidate.release)
		results = append(results, projectedResult{candidate, result})
		trial := s.trial(candidate.version, result)
		trial.Projected = true
		remaining := len(result.Remaining)
		trial.Remaining = &remaining
		if i := slices.IndexFunc(evaluated, func(t RecommendationTrial) bool { return t.Target == candidate.version }); i >= 0 {
			evaluated[i] = trial
		}
	}
	s.budget, s.resolve = budget, resolve
	item.Evaluated = evaluated
	return s.selectProjection(item, results)
}

// projectionCandidates lists the releases to project, at most projectionsPerController.
func (s *coordinatedSearch) projectionCandidates(item Recommendation) []projectionCandidate {
	node := s.graph.nodes[s.root.To]
	snapshot := s.snapshot(node)
	if len(snapshot.Releases) == 0 {
		return nil
	}
	triggered := func(version string) bool {
		i := slices.IndexFunc(item.Evaluated, func(t RecommendationTrial) bool { return t.Target == version })
		return i >= 0 && s.projectionTriggered(version, snapshot.Releases[version], item.Evaluated[i].Held)
	}
	var out []projectionCandidate
	add := func(version string, distance int, minimum bool) {
		if version == "" || len(out) >= projectionsPerController || !triggered(version) ||
			slices.ContainsFunc(out, func(c projectionCandidate) bool { return c.version == version }) {
			return
		}
		out = append(out, projectionCandidate{version, snapshot.Releases[version], distance, minimum})
	}
	for _, line := range s.newestOfLines(node, snapshot) {
		add(line.version, line.distance, false)
	}
	for _, alternative := range item.Alternatives {
		if alternative.Kind != "minimum" {
			continue
		}
		target := alternative.Target
		if _, held := s.young[s.root.To+"\x00"+target]; held {
			// The next eligible release above a held minimum may be the minimum instead.
			target = ""
			for _, version := range s.versions(snapshot) {
				if s.policy.Stable(version) && s.policy.Compare(alternative.Target, version) < 0 && s.projectionEligible(node, snapshot, version) {
					target = version
					break
				}
			}
		}
		if target != "" && s.projectionEligible(node, snapshot, target) {
			add(target, s.lineDistance(node, snapshot, target), true)
		}
	}
	return out
}

// projectionTriggered reports whether a trial's held codes call for a projection of the release.
func (s *coordinatedSearch) projectionTriggered(version string, release Release, held []string) bool {
	return slices.ContainsFunc(held, func(code string) bool { return slices.Contains(projectionTriggers, code) }) &&
		!s.peerRouteHeld(version, release)
}

// projectionEligible reports whether a release may be projected: eligible, and not rejected by
// captured advisories.
func (s *coordinatedSearch) projectionEligible(node Node, snapshot ReleaseSnapshot, version string) bool {
	if e, _ := s.eligibilityAt(node, version, snapshot.Releases[version]); e != "eligible" {
		return false
	}
	status, _ := s.proposedAdvisories(node, version)
	return status != rejected
}

// lineRelease is the newest eligible stable release of one breaking line.
type lineRelease struct {
	version  string
	distance int
}

// newestOfLines lists the newest eligible stable release of the installed line, then of each of
// the projectionLines nearest later breaking lines, nearest first, then of the newest line when
// it is not one of those. The nearest line that clears is selected; the newest becomes the
// full_coverage alternative when it clears more.
func (s *coordinatedSearch) newestOfLines(node Node, snapshot ReleaseSnapshot) []lineRelease {
	newest := func(line []string) string {
		for i := len(line) - 1; i >= 0; i-- {
			if s.projectionEligible(node, snapshot, line[i]) {
				return line[i]
			}
		}
		return ""
	}
	lines := s.releaseLines(node, snapshot)
	var out []lineRelease
	if len(lines) > 0 && s.compatible(node.Version, lines[0][0]) {
		if version := newest(lines[0]); version != "" {
			out = append(out, lineRelease{version, 0})
		}
		lines = lines[1:]
	}
	for i := 0; i < len(lines) && i < projectionLines; i++ {
		if version := newest(lines[i]); version != "" {
			out = append(out, lineRelease{version, i + 1})
		}
	}
	if last := len(lines) - 1; last >= projectionLines {
		if version := newest(lines[last]); version != "" {
			out = append(out, lineRelease{version, last + 1})
		}
	}
	return out
}

// releaseLines groups the stable releases newer than the installed one into breaking lines,
// oldest first; the installed line, when it has newer releases, comes first.
func (s *coordinatedSearch) releaseLines(node Node, snapshot ReleaseSnapshot) [][]string {
	var lines [][]string
	for _, version := range s.versions(snapshot) {
		if !s.newer(node.Version, version) || !s.policy.Stable(version) {
			continue
		}
		if n := len(lines); n > 0 && s.compatible(lines[n-1][0], version) {
			lines[n-1] = append(lines[n-1], version)
			continue
		}
		lines = append(lines, []string{version})
	}
	return lines
}

// lineDistance is the number of breaking boundaries between the installed release and a
// release: 0 on the installed line.
func (s *coordinatedSearch) lineDistance(node Node, snapshot ReleaseSnapshot, version string) int {
	if s.compatible(node.Version, version) {
		return 0
	}
	distance := 0
	for _, line := range s.releaseLines(node, snapshot) {
		if s.compatible(node.Version, line[0]) {
			continue
		}
		distance++
		if slices.Contains(line, version) {
			return distance
		}
	}
	return distance
}

// selectable reports whether a projected trial may become the target.
func selectable(r projectedResult) bool {
	p := r.result.projection
	return r.result.Status == candidateFound && p != nil && p.Stop == "" && !p.Partial && len(p.Introduces) == 0
}

// Rule: a projected release becomes the target when it is candidate-found, introduces no
// affected package version, has complete advisory coverage and, when an evidenced target
// exists, clears strictly more copies without crossing more breaking boundaries than it: the
// highest compatible target stays an owner decision, and a breaking projection that clears more
// is the full_coverage alternative. Among such releases the lowest breaking distance wins, then
// the most copies cleared, then the highest version.
func (s *coordinatedSearch) selectProjection(item Recommendation, results []projectedResult) Recommendation {
	evidenced := item.Status == candidateFound
	node := s.graph.nodes[s.root.To]
	evidencedDistance := 0
	if evidenced && len(item.Actions) > 0 && item.Actions[0].Target != "" {
		evidencedDistance = s.lineDistance(node, s.snapshot(node), item.Actions[0].Target)
	}
	var best *projectedResult
	for i := range results {
		r := &results[i]
		if !selectable(*r) || evidenced && (len(r.result.Covered) <= len(item.Covered) || r.distance > evidencedDistance) {
			continue
		}
		if best == nil || r.distance < best.distance || r.distance == best.distance &&
			(len(r.result.Covered) > len(best.result.Covered) ||
				len(r.result.Covered) == len(best.result.Covered) && s.policy.Compare(best.version, r.version) < 0) {
			best = r
		}
	}
	selected := item
	selectedDistance, selectedCovered := 0, 0
	if evidenced {
		selectedDistance, selectedCovered = evidencedDistance, len(item.Covered)
	}
	if best != nil {
		selected = best.result
		selected.Evaluated = item.Evaluated
		selected.MinimumKnown = false
		selected.AlternativesReason = item.AlternativesReason
		selected.Alternatives = slices.DeleteFunc(slices.Clone(item.Alternatives), func(a RecommendationAlternative) bool {
			return a.Target == best.version
		})
		if item.RuntimeOption != nil && !s.clearsController(selected) {
			selected.RuntimeOption = item.RuntimeOption
		}
		selected.Projection = best.result.projection.companion()
		selectedDistance, selectedCovered = best.distance, len(best.result.Covered)
	}
	if best == nil && len(selected.Actions) > 0 {
		// The projection of the release the plain search installs names what lies deeper in its tree.
		installs := cmp.Or(selected.Actions[0].ResolvesTo, selected.Actions[0].Target)
		if p := s.projectionMemo[s.root.To+"\x00"+installs]; p != nil && len(p.Undated) > 0 {
			undated := slices.Sorted(slices.Values(append(slices.Clone(selected.Actions[0].UndatedDependencies), p.Undated...)))
			selected.Actions = slices.Clone(selected.Actions)
			selected.Actions[0].UndatedDependencies = slices.Compact(undated)
		}
	}
	selected.Alternatives = s.projectedAlternatives(selected, results, best, selectedDistance, selectedCovered)
	// Rule: an alternative for a release whose trial is projected states that trial's figures,
	// so the companion, the digest and evaluated[] never give two figures for one release. A
	// projected alternative keeps the reason that it could not be selected for.
	for i, alternative := range selected.Alternatives {
		j := slices.IndexFunc(results, func(r projectedResult) bool { return r.version == alternative.Target })
		if j < 0 {
			continue
		}
		result := &selected.Alternatives[i]
		result.Covered = len(results[j].result.Covered)
		result.Coverage = results[j].result.Coverage
		if !alternative.Projected {
			result.Reason = results[j].result.Reason
		}
	}
	return selected
}

// projectedAlternatives adds the projected releases that are not the target: the installed
// line's newest release as within_line, the breaking release that clears the most beyond the
// target as full_coverage, and every projection that introduces affected versions or whose
// advisory coverage is partial, with that code as its reason.
func (s *coordinatedSearch) projectedAlternatives(selected Recommendation, results []projectedResult, best *projectedResult,
	selectedDistance, selectedCovered int) []RecommendationAlternative {
	node := s.graph.nodes[s.root.To]
	target := ""
	if len(selected.Actions) > 0 {
		target = selected.Actions[0].Target
	}
	alternatives := slices.Clone(selected.Alternatives)
	add := func(r projectedResult, reason string, covered int) {
		kind := "full_coverage"
		switch {
		case r.minimum:
			kind = "minimum"
		case r.distance == 0:
			kind = "within_line"
		}
		coverage := r.result.Coverage
		if reason == advisoryScopePartial {
			coverage = unknown
		}
		alternatives = slices.DeleteFunc(alternatives, func(a RecommendationAlternative) bool { return a.Target == r.version })
		alternatives = append(alternatives, RecommendationAlternative{Kind: kind, Target: r.version, ChangeSize: s.changeSize(node.Version, r.version),
			Coverage: coverage, Covered: covered, Reason: reason, Projected: true})
	}
	var full *projectedResult
	for i := range results {
		r := results[i]
		if best != nil && r.version == best.version || r.version == target {
			continue
		}
		p := r.result.projection
		switch {
		case p == nil || p.Stop != "":
		case p.Partial:
			add(r, advisoryScopePartial, 0)
		case len(p.Introduces) > 0:
			add(r, introducesAffected, len(r.result.Covered))
		case r.minimum || r.result.Status != candidateFound:
		case r.distance == 0:
			add(r, r.result.Reason, len(r.result.Covered))
		case r.distance > selectedDistance && len(r.result.Covered) > selectedCovered:
			if full == nil || len(r.result.Covered) > len(full.result.Covered) ||
				len(r.result.Covered) == len(full.result.Covered) && s.policy.Compare(full.version, r.version) < 0 {
				full = &results[i]
			}
		}
	}
	if full != nil {
		add(*full, full.result.Reason, len(full.result.Covered))
	}
	return alternatives
}

// peerRouteHeld reports whether a controller release declares a peer the trial stage cannot
// route: a peer is not installed by its dependent, so that hold stays changed_dependency_route
// and the release is not projected.
func (s *coordinatedSearch) peerRouteHeld(version string, release Release) bool {
	saved := s.resolve
	s.resolve = true
	choice := releaseChoice{version, release}
	_, _, reason := s.releaseEdges(s.root.To, choice, map[string]releaseChoice{s.root.To: choice})
	s.resolve = saved
	return reason == "changed_dependency_route"
}
