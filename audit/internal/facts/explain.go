package facts

import (
	"cmp"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// ControllerTrial is the outcome of the coordinated trial of one controller release: what
// evaluated[] summarizes as a count, with the copies themselves.
type ControllerTrial struct {
	Status      string
	Coverage    string
	Eligibility string
	Covered     []RecommendationCopy
	Remaining   []RecommendationCopy
}

// ReleaseCheck is the copy-level check of one (copy, action) pair for a named package release.
type ReleaseCheck struct {
	Copy           string
	Location       string
	Action         string
	ActionLocation string
	Result         string
	Reason         string
	// Blocking lists the selecting edges whose outcome is not clears.
	Blocking []CandidateEdgeResult
}

// explainSearch prepares the evaluator's search state exactly as EvaluateRecommendations does,
// without evaluating anything.
func explainSearch(graph Graph, project model.Project, copies ProjectCopies, scope string,
	source CandidateSource, policy VersionPolicy) (*candidateSearch, []Copy, []EdgeGap) {
	p := policy
	graph = recoverPNPMSelectors(graph, source, &p)
	index := indexGraph(graph)
	packages, _ := indexFindings(graph, project.Libraries)
	s := &candidateSearch{
		graph: index, reach: index.reachability(), scope: candidateScope(scope),
		source: source, match: p.Match, packages: packages, policy: &p,
		snapshots: make(map[string]ReleaseSnapshot), archives: make(map[archiveKey]ArchiveSnapshot),
	}
	if !copies.Complete {
		for _, hold := range []string{"overrides_incompletely_captured", "declarations_unavailable"} {
			if slices.Contains(copies.Reasons, hold) {
				s.declarationHold = hold
				break
			}
		}
	}
	s.osv = candidateOSV(project)
	s.exactFixes = candidateExactFixes(project)
	s.advisoryOSV = candidateAdvisoryOSV(project, s.policy)
	s.keepTagRanges = project.Ecosystem == "python"
	gaps := s.edgeGaps(project)
	locked := slices.Clone(copies.Copies)
	slices.SortFunc(locked, func(a, b Copy) int { return cmp.Compare(a.Location, b.Location) })
	return s, locked, gaps
}

// ExplainControllerTrial runs the coordinated trial behind evaluated[] (tryController) for one
// controller location and one target release over the given candidate source. projected is
// the release's evaluated[].projected flag, the single record of whether the evaluator judged
// the release on its projected tree: then the projected trial is run with the same resolver,
// so the two never disagree. It reports false when the controller is not a root of the graph,
// its search is held, or the release is not in the source. It changes no check.
func ExplainControllerTrial(graph Graph, project model.Project, copies ProjectCopies, scope string,
	source CandidateSource, policy VersionPolicy, controller, target string, projected bool) (ControllerTrial, bool) {
	if source == nil || policy.Match == nil {
		return ControllerTrial{}, false
	}
	s, locked, gaps := explainSearch(graph, project, copies, scope, source, policy)
	if s.declarationHold != "" {
		return ControllerTrial{}, false
	}
	var affected, uncertain []Copy
	for _, copy := range locked {
		if copy.Status == "affected" && copy.Record != nil {
			affected = append(affected, copy)
		} else if copy.Status == unknown && copy.Reason != "out_of_scope" {
			uncertain = append(uncertain, copy)
		}
	}
	index := slices.IndexFunc(s.graph.roots, func(root Edge) bool {
		return root.To == controller && root.Manifest != "" && root.ExcludedBy == "" && rootScope(root.Kind)&s.scope != 0
	})
	if index < 0 {
		return ControllerTrial{}, false
	}
	root := s.graph.roots[index]
	search := coordinatedSearch{candidateSearch: s, root: root, gaps: gaps, affected: affected, uncertain: uncertain, budget: recommendationBudget}
	search.indexMembers()
	release, ok := s.snapshot(s.graph.nodes[root.To]).Releases[target]
	if !ok {
		return ControllerTrial{}, false
	}
	if projected {
		result := search.projectedTrial(target, release)
		return ControllerTrial{Status: result.Status, Coverage: result.Coverage, Eligibility: result.Eligibility,
			Covered: result.Covered, Remaining: result.Remaining}, true
	}
	result := search.tryController(target, release)
	held := recommendationTrial(target, result).Held
	if result.Status != candidateFound && (slices.Contains(held, "changed_dependency_route") || slices.Contains(held, "child_routes_unverified")) {
		search.resolve, search.budget = true, recommendationBudget
		if again := search.tryController(target, release); again.Status == candidateFound || again.Reason == dependencyTooNew {
			result = again
		}
	}
	return ControllerTrial{Status: result.Status, Coverage: result.Coverage, Eligibility: result.Eligibility,
		Covered: result.Covered, Remaining: result.Remaining}, true
}

// ExplainRelease runs the copy-level check (evaluateRelease) for each (copy, action) pair whose
// action moves the named package to the release, over every affected copy. It changes no check.
func ExplainRelease(graph Graph, project model.Project, copies ProjectCopies, scope string,
	source CandidateSource, policy VersionPolicy, pkg, version string) []ReleaseCheck {
	if source == nil || policy.Match == nil {
		return nil
	}
	s, locked, _ := explainSearch(graph, project, copies, scope, source, policy)
	var checks []ReleaseCheck
	for _, copy := range locked {
		if copy.Status != "affected" || copy.Record == nil {
			continue
		}
		plans, _ := s.planActions(copy)
		for _, plan := range plans {
			node := s.graph.nodes[plan.location]
			if node.Name != pkg {
				continue
			}
			check := ReleaseCheck{Copy: copy.ID, Location: copy.Location, Action: plan.action, ActionLocation: plan.location}
			release, ok := s.snapshot(node).Releases[version]
			if !ok {
				check.Result, check.Reason = unknown, "release_missing"
				checks = append(checks, check)
				continue
			}
			remaining := candidateLimit
			entry, _ := s.evaluateRelease(copy, plan, node, version, release, &remaining)
			check.Result, check.Reason = entry.Result, entry.Reason
			for _, edge := range entry.Edges {
				if edge.Result != clears {
					check.Blocking = append(check.Blocking, edge)
				}
			}
			checks = append(checks, check)
		}
	}
	return checks
}
