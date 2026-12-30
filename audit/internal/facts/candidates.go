package facts

import (
	"cmp"
	"maps"
	"reflect"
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
	// dependencyResolution names a dependency of a changed release that the package manager
	// resolves afresh, because no evidenced lock route admits its declared selector.
	dependencyResolution = "dependency-resolution"

	candidateLimit = 500
)

// recommendationBudget bounds the graph visits of one controller's coordinated search. Real
// lock graphs reach hundreds of locked packages under one framework controller, and each
// assessed release re-walks the proposed subtree, so the bound is sized for those graphs.
var recommendationBudget = 200_000

type candidateSearch struct {
	graph      graphIndex
	reach      reachability
	scope      scopeSet
	source     CandidateSource
	match      rangeMatcher
	packages   map[string]*packageEvidence
	snapshots  map[string]ReleaseSnapshot
	archives   map[archiveKey]ArchiveSnapshot
	policy     *VersionPolicy
	osv        map[string][]model.OSVAffected
	exactFixes map[string]map[string][]string
	// advisoryOSV holds each Python advisory's own captured OSV entries for its package, keyed
	// like exactFixes, so a pip-audit record without a range is decided by its own interval.
	advisoryOSV map[string]map[string][]model.OSVAffected
	// keepTagRanges keeps a published entry's commit ranges unless a version range sits beside
	// them (Python), so a version list taken from repository tags does not decide a release.
	keepTagRanges bool
	// publishedEntries keeps each merged published entry with its advisory ID, so an advisory
	// settled by the audit tool's exact fix can find its published copy.
	publishedEntries map[string][]publishedEntry
	// advisoriesLoaded marks the package names whose published advisories were merged into osv.
	advisoriesLoaded map[string]bool
	declarationHold  string
	// projectionMemo holds each (controller, release) projection of the run; projectionLookups
	// counts the packages outside the lock read through the projection allowance, and
	// projectionLimits names the run-wide projection limits a lookup reached.
	projectionMemo map[string]*Projection
	// young holds each release, by location and version, that needs a new dependency of which
	// every fitting release is too young.
	young map[string]youngDependency
	// ageSnapshots holds the packages read only to judge the age of their releases.
	ageSnapshots      map[string]ReleaseSnapshot
	projectionLookups int
	projectionLimits  map[string]bool
	// sorted holds the release list of each snapshot that was sorted, by the address of its
	// releases. A plan search asks for the same long lists thousands of times.
	sorted map[uintptr]sortedReleases
}

// sortedReleases keeps the releases too, so that no other map gets their address.
type sortedReleases struct {
	releases map[string]Release
	versions []string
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
	return evaluateCandidates(graph, project, copies, scope, source, match, nil)
}

// EvaluateRecommendations uses evaluator version 2. EvaluateCandidates remains
// the evaluator for archived version 08 companions.
func EvaluateRecommendations(graph Graph, project model.Project, copies ProjectCopies, scope string,
	source CandidateSource, policy VersionPolicy) ProjectCandidates {
	if !policy.Known() {
		return ProjectCandidates{Dir: project.Dir, Ecosystem: project.Ecosystem, Status: "unsupported", Reasons: []string{"ecosystem"},
			Assessments: []CandidateAssessment{}, Groups: []CandidateGroup{}, EdgeGaps: new([]EdgeGap{}), Recommendations: new([]Recommendation{})}
	}
	return evaluateCandidates(graph, project, copies, scope, source, policy.Match, &policy)
}

func evaluateCandidates(graph Graph, project model.Project, copies ProjectCopies, scope string,
	source CandidateSource, match rangeMatcher, policy *VersionPolicy) ProjectCandidates {
	result := ProjectCandidates{
		Dir: project.Dir, Ecosystem: project.Ecosystem, Status: "computed",
		Assessments: []CandidateAssessment{}, Groups: []CandidateGroup{},
	}
	if policy != nil {
		result.EdgeGaps = new([]EdgeGap{})
		result.Recommendations = new([]Recommendation{})
	}
	if copies.Status == "unsupported" || copies.Status == "not_requested" {
		result.Status, result.Reasons = copies.Status, slices.Clone(copies.Reasons)
		return result
	}
	if policy != nil {
		graph = recoverPNPMSelectors(graph, source, policy)
	}
	index := indexGraph(graph)
	packages, _ := indexFindings(graph, project.Libraries)
	search := candidateSearch{
		graph: index, reach: index.reachability(), scope: candidateScope(scope),
		source: source, match: match, packages: packages, policy: policy,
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
	if policy != nil {
		for _, reason := range []string{"overrides_incompletely_captured", "declarations_unavailable"} {
			if reasons[reason] {
				search.declarationHold = reason
				break
			}
		}
		search.osv = candidateOSV(project)
		search.exactFixes = candidateExactFixes(project)
		search.advisoryOSV = candidateAdvisoryOSV(project, search.policy)
		search.keepTagRanges = project.Ecosystem == "python"
		*result.EdgeGaps = search.edgeGaps(project)
		for _, gap := range *result.EdgeGaps {
			if !gap.Excluded && candidateScope(gap.Scope)&search.scope != 0 {
				reasons[gap.Reason] = true
			}
		}
		// Reserve the evidence request budget for known direct copies first.
		for _, copy := range locked {
			if copy.Status == "affected" && (search.declared(copy.Location) || search.publishedFix(copy.Location)) && source != nil {
				search.snapshot(search.graph.nodes[copy.Location])
			}
		}
	}
	for _, copy := range locked {
		if copy.Status != "affected" || copy.Record == nil {
			continue
		}
		assessment := search.assess(copy, reasons)
		if policy != nil {
			budget := candidateLimit
			assessment.GapIDs = search.relevantGaps(*result.EdgeGaps, copy.Location, &budget)
		}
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
	if policy != nil && source != nil && match != nil {
		*result.Recommendations = search.recommendations(project, locked, *result.EdgeGaps)
		affected, uncertain := splitCopies(locked)
		plans := &planSearch{search: &search, affected: affected, uncertain: uncertain, gaps: *result.EdgeGaps, severity: severities(project)}
		result.Plan = consolidatePlan(*result.Recommendations, plans)
		search.unreachedRemaining(result.Plan)
		if result.Plan != nil && slices.ContainsFunc(result.Plan.Remaining, func(c RecommendationCopy) bool { return c.Hold == holdLimit }) {
			reasons[holdLimit] = true
		}
		result.Joint = plans.joints
		result.Vendored = plans.vendored(result.Plan, *result.Recommendations)
		if plans.jointLimit {
			reasons[reasonJointLimit] = true
		}
		if plans.setLimit {
			reasons[reasonSetLimit] = true
		}
		for _, item := range *result.Recommendations {
			if item.Status == unknown || item.Coverage != "complete" || item.Status == candidateFound && !item.MinimumKnown {
				reasons[fallbackReason(item.Reason, "recommendation_incomplete")] = true
			}
		}
		result.ProjectionLookups = search.projectionLookups
		if len(search.projectionLimits) > 0 {
			result.Limits = slices.Sorted(maps.Keys(search.projectionLimits))
		}
	}
	if len(reasons) != 0 {
		result.Status = "partial"
		result.Reasons = slices.Sorted(maps.Keys(reasons))
	}
	result.Groups = candidateGroups(project, locked, result.Assessments)
	return result
}

// severities ranks each affected package version by its worst advisory band.
func severities(project model.Project) map[RecordKey]int {
	out := map[RecordKey]int{}
	for _, library := range project.Libraries {
		key := RecordKey{library.Name, library.Version}
		for _, advisory := range library.Advisories {
			band := model.AdvisoryBand(advisory)
			if band == "medium" {
				band = "moderate"
			}
			out[key] = max(out[key], model.SeverityRank(band))
		}
	}
	return out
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
	case s.policy == nil && s.unresolvedRoutes():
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
	compare := model.CompareVersions
	if s.policy != nil {
		compare = s.policy.Compare
	}
	slices.SortStableFunc(result.Results, func(a, b CandidateResult) int { return compareCandidateResults(a, b, compare) })
	return result
}

func compareCandidateResults(a, b CandidateResult, compare func(string, string) int) int {
	if a.Status != candidateFound && b.Status != candidateFound {
		return 0
	}
	return cmp.Or(
		prioritize(a.Status == candidateFound, b.Status == candidateFound),
		prioritize(a.Action == rangeRefresh, b.Action == rangeRefresh),
		prioritize(a.Declared, b.Declared),
		cmp.Compare(changeSizeRank(a.ChangeSize), changeSizeRank(b.ChangeSize)),
		compare(a.Target, b.Target),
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
	} else if s.policy != nil && s.publishedFix(copy.Location) {
		return []actionPlan{{"published-fix", copy.Location, false}}, true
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

// publishedFix reports whether an inventory-only copy is fixed by installing a published
// release of it: a lock entry with no requirement graph (a Python pin) is its own declaration.
// In a keyed Node layout an inventory-only copy is one no declared root reaches (an installed
// peer or a stale entry): nothing selects it, so it keeps the range-refresh plan, whose missing
// selector leaves it affected and unplanned.
func (s *candidateSearch) publishedFix(location string) bool {
	node := s.graph.nodes[location]
	return node.InventoryOnly && !Unreached(node, node.Ecosystem)
}

// Unreached reports whether a copy of a project in the given ecosystem is one no declared root
// reaches in a keyed layout: nothing selects it, so no release is looked up for it and no
// controller owns it.
func Unreached(node Node, ecosystem string) bool {
	return node.InventoryOnly && model.KeyedLayout(ecosystem)
}

// unreachedRemaining gives each plan remaining entry for an unreached copy the reason
// selectors_unavailable: it is left because nothing selects it, not because another
// controller owns it.
func (s *candidateSearch) unreachedRemaining(plan *ConsolidatedPlan) {
	if plan == nil {
		return
	}
	for i, copy := range plan.Remaining {
		if node := s.graph.nodes[copy.Location]; copy.Reason == separateControllerReason && Unreached(node, node.Ecosystem) {
			plan.Remaining[i].Reason = "selectors_unavailable"
		}
	}
}

func (s *candidateSearch) selecting(location string) []Edge {
	var selected []Edge
	for _, edge := range s.graph.incoming[location] {
		if s.policy != nil && edge.ExcludedBy != "" {
			continue
		}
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
	if !node.Public || s.policy == nil && !model.IsNPMPackageName(node.Name) {
		return ReleaseSnapshot{Reason: "registry_ineligible"}
	}
	if saved, ok := s.snapshots[node.Location]; ok {
		return saved
	}
	if s.answersFromMemo() {
		return s.source.Releases(node)
	}
	snapshot := s.source.Releases(node)
	s.snapshots[node.Location] = snapshot
	s.mergeAdvisories(node.Name, snapshot)
	return snapshot
}

// answersFromMemo reports that the joint pass's source is in place: a lookup that reaches it
// is one the run did not make, answered as incomplete and kept in no memo.
func (s *candidateSearch) answersFromMemo() bool {
	_, ok := s.source.(*cachedSource)
	return ok
}

func (s *candidateSearch) evaluate(copy Copy, plan actionPlan) CandidateResult {
	node := s.graph.nodes[plan.location]
	node.Location = plan.location
	result := CandidateResult{
		Action: plan.action, Package: node.Name, Location: plan.location, Current: node.Version,
		Status: unknown, Declared: plan.declared, Ledger: []CandidateEntry{},
	}
	if !s.validVersion(node.Version) || node.Name == "" {
		result.Reason = "locked_release_unknown"
		return result
	}
	if copy.Override != nil || node.Override != nil {
		result.Reason = "override_unverified"
		return result
	}
	if s.policy != nil && node.InventoryOnly && !s.publishedFix(plan.location) {
		// Nothing selects a copy no declared root reaches, so no release is looked up for it.
		result.Reason = "selectors_unavailable"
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
	versions := s.versions(snapshot)
	incomplete := !snapshot.Complete
	remaining := candidateLimit
	for _, version := range versions {
		size := s.changeSize(node.Version, version)
		if !s.newer(node.Version, version) || s.policy != nil && !s.policy.Stable(version) {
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
	s.loadAdvisories(copy.Name)
	pkg := s.packages[copy.Name]
	if pkg == nil || len(pkg.advisory) == 0 || !s.validVersion(version) {
		return unknown, "advisory_range_unknown"
	}
	missing := false
	// The audit tool's exact fix settles its own advisory: that advisory's captured OSV entries
	// are not consulted again for the release.
	var settled []model.OSVAffected
	for id, advisory := range pkg.advisory {
		for selector := range advisory.ranges {
			if selector == "" {
				if s.policy != nil && slices.ContainsFunc(s.exactFixes[copy.Name][id], func(exact string) bool {
					return s.validVersion(exact) && s.policy.Compare(version, exact) == 0
				}) {
					settled = append(settled, s.advisoryOSV[copy.Name][id]...)
					for _, published := range s.publishedEntries[copy.Name] {
						if published.id == id || advisory.ids[published.id] {
							settled = append(settled, published.entry)
						}
					}
					continue
				}
				if entries := s.advisoryOSV[copy.Name][id]; s.policy != nil && len(entries) > 0 {
					affected, known := s.classifyEntries(entries, version)
					if affected {
						return rejected, "affected_release"
					}
					missing = missing || !known
					continue
				}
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
	if s.policy != nil {
		// A settled advisory's own entries still reject a release they name as affected; only
		// their undecided ranges give way to the exact fix.
		if affected, _ := s.classifyEntries(settled, version); affected {
			return rejected, "affected_release"
		}
		entries := slices.DeleteFunc(slices.Clone(s.osv[copy.Name]), func(entry model.OSVAffected) bool {
			return slices.ContainsFunc(settled, func(own model.OSVAffected) bool { return reflect.DeepEqual(own, entry) })
		})
		affected, known := s.classifyEntries(entries, version)
		if affected {
			return rejected, "affected_release"
		}
		missing = missing || !known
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

// VersionPolicy isolates ecosystem-specific release rules from graph reasoning.
//
// The zero policy belongs to an ecosystem without one. It decides nothing: check Known, or read a
// version with Reads, before a call to one of the functions.
type VersionPolicy struct {
	NPM        bool
	Match      rangeMatcher
	Compare    func(a, b string) int
	Valid      func(string) bool
	Stable     func(string) bool
	ChangeSize func(from, to string) string
}

// Known reports whether the ecosystem has a policy.
func (p VersionPolicy) Known() bool { return p.Match != nil }

// Reads reports whether the policy exists and can order the version.
func (p VersionPolicy) Reads(version string) bool { return p.Valid != nil && p.Valid(version) }

func (s *candidateSearch) validVersion(version string) bool {
	if s.policy != nil {
		return s.policy.Valid(version)
	}
	return model.IsVersion(version)
}

func (s *candidateSearch) changeSize(from, to string) string {
	if s.policy != nil {
		return s.policy.ChangeSize(from, to)
	}
	return model.VersionChange(from, to)
}

// versions returns the snapshot's releases from the lowest to the highest. Callers only read it.
func (s *candidateSearch) versions(snapshot ReleaseSnapshot) []string {
	address := reflect.ValueOf(snapshot.Releases).Pointer()
	if saved, ok := s.sorted[address]; ok && len(saved.versions) == len(snapshot.Releases) {
		return saved.versions
	}
	compare := model.CompareVersions
	if s.policy != nil {
		compare = func(a, b string) int { return cmp.Or(s.policy.Compare(a, b), cmp.Compare(a, b)) }
	}
	versions := slices.SortedFunc(maps.Keys(snapshot.Releases), compare)
	if s.sorted == nil {
		s.sorted = map[uintptr]sortedReleases{}
	}
	s.sorted[address] = sortedReleases{snapshot.Releases, versions}
	return versions
}

func (s *candidateSearch) newer(from, to string) bool {
	if s.policy != nil {
		return s.policy.Valid(to) && s.policy.Compare(from, to) < 0
	}
	return model.VersionChange(from, to) != "unknown"
}

func (s *candidateSearch) constraint(name, selector string) (string, string) {
	if s.policy != nil && !s.policy.NPM {
		return name, strings.TrimSpace(selector)
	}
	return registryConstraint(name, selector)
}

// recoverPNPMSelectors fills the range of each pnpm lock edge whose snapshot records only the
// resolved version. The range comes from the parent's exact installed release metadata, and is
// kept only when it admits the locked target. Recovering every edge once, before evaluation,
// gives every check and the edge gap list the same selectors. It reads only the evidence source,
// so raw replay recovers the same ranges.
func recoverPNPMSelectors(graph Graph, source CandidateSource, policy *VersionPolicy) Graph {
	search := candidateSearch{graph: graphIndex{nodes: graph.Nodes}, source: source, policy: policy, match: policy.Match, snapshots: map[string]ReleaseSnapshot{}}
	edges := slices.Clone(graph.Edges)
	for i, edge := range edges {
		if graph.recoversRange(edge) {
			edges[i] = search.pnpmLockedSelector(edge)
		}
	}
	graph.Edges = edges
	return graph
}

func (g Graph) recoversRange(edge Edge) bool {
	return edge.Range == "" && edge.Reason == "unavailable_range" && g.Nodes[edge.From].Ecosystem == "pnpm"
}

// RangeParents returns the installed packages whose release metadata recoverPNPMSelectors reads.
func (g Graph) RangeParents() []Node {
	var parents []Node
	for _, edge := range g.Edges {
		if g.recoversRange(edge) {
			parents = append(parents, g.Nodes[edge.From])
		}
	}
	return parents
}
