package facts

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	candidateFound = "candidate-found"
	noneAvailable  = "none-available"
	unknown        = "unknown"
	clears         = "clears"
	rejected       = "rejected"

	rangeRefresh    = "range-refresh"
	directUpgrade   = "direct-upgrade"
	parentUpgrade   = "parent-upgrade"
	ancestorUpgrade = "ancestor-upgrade"
	bundleUpgrade   = "bundle-owner-upgrade"

	candidateLimit = 500
)

type candidateSearch struct {
	graph     graphIndex
	reach     reachability
	scope     scopeSet
	source    CandidateSource
	match     rangeMatcher
	packages  map[string]*packageEvidence
	snapshots map[string]ReleaseSnapshot
	archives  map[archiveKey]ArchiveSnapshot
}

type archiveKey struct{ location, version string }

type actionPlan struct {
	action, location string
	declared         bool
}

// EvaluateCandidates assesses concrete actions without changing the application or its graph.
// The caller supplies already captured project scope and a normalized evidence source.
func EvaluateCandidates(graph Graph, project model.Project, copies ProjectCopies, scope string,
	source CandidateSource, match rangeMatcher) ProjectCandidates {
	result := ProjectCandidates{
		Dir: project.Dir, Ecosystem: project.Ecosystem, Status: "computed",
		Assessments: []CandidateAssessment{}, Groups: []CandidateGroup{},
	}
	if copies.Status == "unsupported" || copies.Status == "not_requested" {
		result.Status, result.Reasons = copies.Status, slices.Clone(copies.Reasons)
		return result
	}
	index := indexGraph(graph)
	packages, _ := indexFindings(graph, project.Libraries)
	search := candidateSearch{
		graph: index, reach: index.reachability(), scope: candidateScope(scope),
		source: source, match: match, packages: packages,
		snapshots: make(map[string]ReleaseSnapshot), archives: make(map[archiveKey]ArchiveSnapshot),
	}
	reasons := make(map[string]bool)
	if !copies.Complete {
		for _, reason := range copies.Reasons {
			reasons[reason] = true
		}
	}
	locked := slices.Clone(copies.Copies)
	slices.SortFunc(locked, func(a, b Copy) int { return cmp.Compare(a.Location, b.Location) })
	for _, copy := range locked {
		if copy.Status != "affected" || copy.Record == nil {
			continue
		}
		assessment := search.assess(copy, reasons)
		if assessment.Status == unknown {
			reasons[assessment.Reason] = true
		}
		for _, candidate := range assessment.Results {
			if candidate.Status == unknown || candidate.Status == candidateFound && !candidate.MinimumKnown {
				reasons[candidate.Reason] = true
			}
		}
		result.Assessments = append(result.Assessments, assessment)
	}
	if len(reasons) != 0 {
		result.Status = "partial"
		result.Reasons = slices.Sorted(maps.Keys(reasons))
	}
	result.Groups = candidateGroups(project, locked, result.Assessments)
	return result
}

func candidateScope(scope string) scopeSet {
	switch scope {
	case "prod":
		return production
	case "dev":
		return development
	default:
		return production | development
	}
}

func (s *candidateSearch) assess(copy Copy, gaps map[string]bool) CandidateAssessment {
	result := CandidateAssessment{Location: copy.Location, Record: *copy.Record, Status: unknown, Results: []CandidateResult{}}
	switch {
	case s.source == nil || s.match == nil:
		result.Reason = "candidate_evidence_unavailable"
	case s.packages[copy.Name] == nil || s.graph.nodes[copy.Location].Name != copy.Name:
		result.Reason = "unmatched_copy"
	case s.unresolvedRoutes():
		result.Reason = "unresolved_route"
	case gaps["overrides_incompletely_captured"] || gaps["declarations_unavailable"]:
		result.Reason = "declarations_incomplete"
	}
	if result.Reason != "" {
		return result
	}
	plans, complete := s.planActions(copy)
	if !complete {
		result.Reason = "route_limit"
	}
	if len(plans) == 0 && result.Reason == "" {
		result.Reason = "bundle_owner_unknown"
	}
	found, incomplete := false, !complete
	for _, plan := range plans {
		action := s.evaluate(copy, plan)
		result.Results = append(result.Results, action)
		found = found || action.Status == candidateFound
		incomplete = incomplete || action.Status == unknown
	}
	switch {
	case found:
		result.Status, result.Reason = candidateFound, ""
	case len(plans) > 0 && !incomplete:
		result.Status, result.Reason = noneAvailable, "all_actions_exhausted"
	case result.Reason == "":
		result.Reason = "action_evidence_incomplete"
	}
	slices.SortStableFunc(result.Results, compareCandidateResults)
	return result
}

func compareCandidateResults(a, b CandidateResult) int {
	if a.Status != candidateFound && b.Status != candidateFound {
		return 0
	}
	return cmp.Or(
		prioritize(a.Status == candidateFound, b.Status == candidateFound),
		prioritize(a.Action == rangeRefresh, b.Action == rangeRefresh),
		prioritize(a.Declared, b.Declared),
		cmp.Compare(changeSizeRank(a.ChangeSize), changeSizeRank(b.ChangeSize)),
		model.CompareVersions(a.Target, b.Target),
		cmp.Compare(a.Location, b.Location),
	)
}

func prioritize(a, b bool) int {
	if a == b {
		return 0
	}
	if a {
		return -1
	}
	return 1
}

func changeSizeRank(size string) int {
	switch size {
	case "patch":
		return 1
	case "minor":
		return 2
	case "major":
		return 3
	default:
		return 4
	}
}

func (s *candidateSearch) unresolvedRoutes() bool {
	for _, scope := range s.reach.gaps {
		if scope&s.scope != 0 {
			return true
		}
	}
	return false
}

func (s *candidateSearch) planActions(copy Copy) ([]actionPlan, bool) {
	var plans []actionPlan
	if copy.Bundled != nil && *copy.Bundled {
		if _, known := s.graph.nodes[copy.BundleOwner]; !known {
			return nil, true
		}
		plans = append(plans, actionPlan{bundleUpgrade, copy.BundleOwner, s.declared(copy.BundleOwner)})
	} else {
		direct := s.declared(copy.Location)
		plans = append(plans, actionPlan{rangeRefresh, copy.Location, direct})
		if direct {
			plans = append(plans, actionPlan{directUpgrade, copy.Location, true})
		}
	}
	visited := map[string]bool{copy.Location: true}
	queue := []string{copy.Location}
	remaining := candidateLimit
	for i := 0; i < len(queue); i++ {
		for _, edge := range s.selecting(queue[i]) {
			if !spendVisit(&remaining) {
				return plans, false
			}
			from := edge.From
			if from == "" || visited[from] {
				continue
			}
			visited[from] = true
			queue = append(queue, from)
			node := s.graph.nodes[from]
			if node.Name == "" || node.Version == "" || from == copy.BundleOwner {
				continue
			}
			action := ancestorUpgrade
			if i == 0 {
				action = parentUpgrade
			}
			plans = append(plans, actionPlan{action, from, s.declared(from)})
		}
	}
	return plans, true
}

func (s *candidateSearch) selecting(location string) []Edge {
	var selected []Edge
	for _, edge := range s.graph.incoming[location] {
		if edge.From == "" && edge.Manifest != "" && rootScope(edge.Kind)&s.scope != 0 ||
			edge.From != "" && traversable(edge.Kind) && s.reach.scopes[edge.From]&s.scope != 0 {
			selected = append(selected, edge)
		}
	}
	return selected
}

func (s *candidateSearch) declared(location string) bool {
	return slices.ContainsFunc(s.selecting(location), func(edge Edge) bool { return edge.Manifest != "" })
}

func (s *candidateSearch) snapshot(node Node) ReleaseSnapshot {
	if !node.Public || !model.IsNPMPackageName(node.Name) {
		return ReleaseSnapshot{Reason: "registry_ineligible"}
	}
	if saved, ok := s.snapshots[node.Location]; ok {
		return saved
	}
	snapshot := s.source.Releases(node)
	s.snapshots[node.Location] = snapshot
	return snapshot
}

func (s *candidateSearch) evaluate(copy Copy, plan actionPlan) CandidateResult {
	node := s.graph.nodes[plan.location]
	node.Location = plan.location
	result := CandidateResult{
		Action: plan.action, Package: node.Name, Location: plan.location, Current: node.Version,
		Status: unknown, Declared: plan.declared, Ledger: []CandidateEntry{},
	}
	if !model.IsVersion(node.Version) || node.Name == "" {
		result.Reason = "locked_release_unknown"
		return result
	}
	if copy.Override != nil || node.Override != nil {
		result.Reason = "override_unverified"
		return result
	}
	if plan.location != copy.Location {
		if reason := s.checkAlternateRoute(copy.Location, plan.location); reason != "" {
			result.Reason = reason
			return result
		}
	}
	snapshot := s.snapshot(node)
	if snapshot.Releases == nil {
		result.Reason = fallbackReason(snapshot.Reason, "metadata_missing")
		return result
	}
	versions := slices.SortedFunc(maps.Keys(snapshot.Releases), model.CompareVersions)
	incomplete := !snapshot.Complete
	remaining := candidateLimit
	for _, version := range versions {
		size := model.VersionChange(node.Version, version)
		if size == "unknown" {
			continue
		}
		if !spendVisit(&remaining) {
			result.Reason = "release_limit"
			return result
		}
		release := snapshot.Releases[version]
		entry, edit := s.evaluateRelease(copy, plan, node, version, release, &remaining)
		result.Ledger = append(result.Ledger, entry)
		if entry.Result == clears {
			result.Status, result.Target, result.ChangeSize = candidateFound, version, size
			result.Basis, result.ManifestEdit, result.MinimumKnown = entry.Basis, edit, !incomplete
			result.Engines, result.Peers = release.Engines, release.PeerDependencies
			if incomplete {
				result.Reason = "minimum_unknown"
			}
			return result
		}
		incomplete = incomplete || entry.Result == unknown
	}
	if incomplete {
		result.Reason = fallbackReason(snapshot.Reason, "inconclusive_search")
	} else {
		result.Status, result.Reason = noneAvailable, "releases_exhausted"
	}
	return result
}

func fallbackReason(reason, fallback string) string {
	if reason != "" {
		return reason
	}
	return fallback
}

func (s *candidateSearch) classifyVersion(copy Copy, version string) (string, string) {
	pkg := s.packages[copy.Name]
	if pkg == nil || len(pkg.advisory) == 0 || !model.IsVersion(version) {
		return unknown, "advisory_range_unknown"
	}
	missing := false
	for _, advisory := range pkg.advisory {
		for selector := range advisory.ranges {
			if selector == "" {
				missing = true
				continue
			}
			hit, supported := s.match(version, selector)
			if !supported {
				missing = true
			} else if hit {
				return rejected, "affected_release"
			}
		}
	}
	if missing {
		return unknown, "advisory_range_unknown"
	}
	return clears, ""
}

func registryConstraint(name, selector string) (actual, constraint string) {
	raw, alias := strings.CutPrefix(selector, "npm:")
	if !alias {
		return name, strings.TrimSpace(selector)
	}
	at := strings.LastIndexByte(raw, '@')
	if at <= 0 || !model.IsNPMPackageName(raw[:at]) {
		return "", ""
	}
	return raw[:at], strings.TrimSpace(raw[at+1:])
}
