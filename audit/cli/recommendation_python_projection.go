package cli

import (
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
)

// pythonPass is one Python lock or input as the current assessment read it: what rebuilding its
// graph needs, the current graph and the current result.
type pythonPass struct {
	source, scope string
	data          []byte
	declarations  pythonDeclarations
	defaults      bool
	project       model.Project
	graph         python.ProjectionGraph
	assessment    facts.ProjectCandidates
}

// projectPython runs, for a project whose Python line is end-of-life, ending or unbound, a second
// assessment of each input on a proposed environment for the target line, and records it as the
// baseline's projection. The target is the newest maintained line; when its
// projection has blockers, the next lower maintained line and then the fallback line are
// projected, at most three lines, and the newest of them without blockers becomes the target
// (stepped_down:projection_blockers). The fallback keeps its own projection. For an unbound
// runtime or a forward target, the plan starts with the runtime-upgrade action to the
// target, keeps the current actions in order and appends the actions only the target's
// projection finds, each with basis projected and the runtime-upgrade prerequisite. The current
// assessment, its copies, counts and coverage are unchanged.
func (b bundle) projectPython(index int, scope string, passes []pythonPass, result *facts.ProjectCandidates) {
	base := b.runtimeBaseline(index, "python")
	if base == nil || base.Recommended == "" || len(passes) == 0 || b.candidates == nil ||
		base.CurrentStatus != "eol" && base.CurrentStatus != "ending" && base.CurrentBasis != "unbound" {
		return
	}
	// Only a project with a recommendation has something to project.
	if !slices.ContainsFunc(passes, func(pass pythonPass) bool {
		return pass.assessment.Recommendations != nil && len(*pass.assessment.Recommendations) > 0
	}) {
		return
	}
	// The cached schedule baseline is shared by different views of the assessment. Each
	// projection starts with its original target and records changes in this result only.
	projected := *base
	projected.Limits = slices.Clone(base.Limits)
	if base.Fallback != nil {
		fallback := *base.Fallback
		projected.Fallback = &fallback
	}
	base, result.Runtime = &projected, &projected
	plan := &facts.ConsolidatedPlan{Recommendations: []string{}, Actions: []facts.PlanAction{}, Covered: []string{},
		Remaining: []facts.RecommendationCopy{}}
	for _, pass := range passes {
		mergePlan(plan, pass.assessment.Plan)
	}
	newest := strings.TrimSuffix(base.Recommended, ".x")
	fallback := ""
	if base.Fallback != nil {
		fallback = strings.TrimSuffix(base.Fallback.Line, ".x")
	}
	maintained := b.runtimeSnapshot().Choose("python", base.Current, b.assessedTime(), nil).Maintained
	runs := map[string]lineProjection{}
	var tried []string
	project := func(line string) {
		runs[line] = b.projectLine(index, scope, passes, line, result)
		tried = append(tried, line)
	}
	blocked := func(line string) bool { return len(runs[line].projection.Blockers) > 0 }
	project(newest)
	next := ""
	if !b.legacyRuntimeTargets && blocked(newest) {
		if i := slices.Index(maintained, newest); i >= 0 && i+1 < len(maintained) && maintained[i+1] != fallback {
			next = maintained[i+1]
			project(next)
		}
	}
	if _, done := runs[fallback]; fallback != "" && !done && len(tried) < maxProjectedLines {
		project(fallback)
	}
	// tried is newest first: the fallback is the lowest line projected.
	target := newest
	if i := slices.IndexFunc(tried, func(line string) bool { return !blocked(line) }); i >= 0 {
		target = tried[i]
	}
	chosen := runs[target]
	p := chosen.projection
	for _, line := range tried {
		if line != target && blocked(line) && (blocked(target) || freshness.CompareLineKeys(line, target) > 0) {
			base.Limits = append(base.Limits, "projection_blocked:"+line)
		}
	}
	if blocked(newest) && next != "" && fallback != "" && slices.ContainsFunc(maintained, func(line string) bool {
		return freshness.CompareLineKeys(line, next) < 0 && freshness.CompareLineKeys(line, fallback) > 0
	}) {
		base.Limits = append(base.Limits, "projection_lines_bounded")
	}
	if target != newest {
		status := b.runtimeSnapshot().Status("python", target, b.assessedTime())
		base.Recommended, base.RecommendedEOL, base.RecommendedEndPrecision = recommendedLine(target), status.End, status.Precision
		base.RecommendedReason = freshness.ReasonProjectionBlockers
	}
	if run, ok := runs[fallback]; ok {
		base.Fallback.Projection = &run.projection
	}
	base.Projections = []facts.RuntimeProjection{p}
	result.Plan = plan
	if !b.legacyRuntimeTargets && target == freshness.LineKey("python", base.Current) {
		base.Limits = append(base.Limits, "no_forward_runtime_target")
		return
	}
	upgrade := facts.PlanAction{RecommendationAction: facts.RecommendationAction{Action: "runtime-upgrade", Package: "python",
		Current: base.Current, Target: base.Recommended}, Recommendations: []string{}}
	plan.Actions = append(append([]facts.PlanAction{upgrade}, plan.Actions...), chosen.appended...)
}

// maxProjectedLines bounds the Python lines projected per project: the newest
// maintained line, the next lower one when the newest has blockers, and the fallback.
const maxProjectedLines = 3

// lineProjection is one projected line: its assessment and the plan actions only it finds.
type lineProjection struct {
	projection facts.RuntimeProjection
	appended   []facts.PlanAction
}

// projectLine assesses each input on a proposed environment for one line and compares it with
// the current assessment. Its lookups count toward the project's projection lookups.
func (b bundle) projectLine(index int, scope string, passes []pythonPass, line string, result *facts.ProjectCandidates) lineProjection {
	p := facts.RuntimeProjection{Line: line, Tested: facts.ProjectionTested{Kind: "range"},
		Changes: []facts.ProjectionChange{}, Blockers: []facts.ProjectionBlocker{}, Edges: []facts.ProjectionEdge{},
		Regeneration: []facts.ProjectionRegeneration{}, Limits: []string{}}
	b.projectRequiresPython(&p, b.Manifest.Projects[index].Project.Dir)
	var appended []facts.PlanAction
	judged := false
	policy := lifecycle.ProjectedPolicy(versionPolicy("python"))
	for _, pass := range passes {
		env := lifecycle.ProjectedEnvironment(pass.graph.Environment, line)
		graph := python.CopyGraphIn(pass.source, pass.data, pass.declarations.Manifest, pass.declarations.Workspaces,
			pass.defaults, env, pass.scope)
		if gap := lifecycle.GraphUnavailable(graph.Graph); gap != "" {
			p.Limits = append(p.Limits, "projected_graph_unavailable:"+model.CleanText(pass.source))
		}
		projected := b.recommendCandidateGraph(graph.Graph, pass.project, scope, policy)
		result.ProjectionLookups += projected.ProjectionLookups
		p.Limits = append(p.Limits, lifecycle.ProjectedOnly(pass.assessment, projected)...)
		b.compareGraphs(&p, pass, graph)
		var any bool
		appended, any = b.compareRecommendations(&p, pass, graph.Graph, projected, appended)
		judged = judged || any
	}
	if !judged && len(p.Blockers) == 0 {
		p.Status = "unknown"
	}
	lifecycle.FinishProjection(&p)
	return lineProjection{projection: p, appended: appended}
}

// compareGraphs records the marker edges the projected line changes, the input files to
// regenerate, the lock's and the locked releases' Requires-Python that exclude the line, and why
// a marker stays undecided there.
func (b bundle) compareGraphs(p *facts.RuntimeProjection, pass pythonPass, graph python.ProjectionGraph) {
	affected := map[string]bool{}
	for _, assessment := range pass.assessment.Assessments {
		affected[assessment.Location] = true
	}
	// An affected copy the current graph does not reach has no assessment; its record does.
	vulnerable := map[string]bool{}
	for _, library := range pass.project.Libraries {
		if len(library.Advisories) > 0 {
			vulnerable[library.Name+"@"+library.Version] = true
		}
	}
	flat := pass.graph.Flat
	for _, nodes := range []map[string]facts.Node{pass.graph.Nodes, graph.Nodes} {
		for location, node := range nodes {
			if vulnerable[node.Name+"@"+node.Version] {
				affected[location] = true
			}
		}
	}
	for _, entry := range flat {
		if vulnerable[entry.Name+"@"+entry.Version] {
			affected[entry.Location] = true
		}
	}
	regenerate := func(reason string) {
		p.Regeneration = append(p.Regeneration, facts.ProjectionRegeneration{File: pass.source, Reason: reason})
	}
	edges, limits := lifecycle.EdgeChanges(pass.graph, graph, affected)
	flatEdges, flatLimits := lifecycle.FlatEdgeChanges(pass.source, flat, pass.graph.Environment, graph.Environment, affected)
	p.Limits = append(append(p.Limits, limits...), flatLimits...)
	for _, edge := range append(edges, flatEdges...) {
		p.Edges = append(p.Edges, edge)
		if edge.Change == "activated" && !edge.Locked {
			regenerate("new_dependency_unlocked")
		} else if edge.Change != "unknown" {
			regenerate("marker_edges_changed")
		}
	}
	for _, edge := range graph.Edges {
		if edge.Kind == "optional" && edge.Group != "" && edge.From == "" {
			p.Limits = append(p.Limits, "group_not_evaluated:"+model.CleanText(edge.Group))
		}
	}
	line := strings.TrimPrefix(graph.Environment["python_full_version"], model.LinePrefix)
	for _, location := range slices.Sorted(maps.Keys(graph.Nodes)) {
		node := graph.Nodes[location]
		if node.ExcludedBy != "" || !node.Public {
			continue
		}
		release, ok := b.candidates.Releases(node).Releases[node.Version]
		if !ok || release.EligibilityUnknown != "" {
			p.Limits = append(p.Limits, "metadata_unavailable:"+node.Name)
			continue
		}
		if release.Ineligible == "artifact_unavailable" {
			p.Limits = append(p.Limits, "artifact_unavailable:"+node.Name)
			continue
		}
		requires := release.Engines["python_full_version"]
		switch on, _ := model.PythonSpecifierOnLine(requires, line); on {
		case model.LineNone:
			p.Blockers = append(p.Blockers, facts.ProjectionBlocker{Kind: "locked_release_requires_python", Package: node.Name,
				Version: node.Version, File: pass.source, Requires: model.CleanText(requires)})
			regenerate("lock_requires_python_excludes")
		case model.LineSome:
			p.Limits = append(p.Limits, "patch_dependent")
		case model.LineUnknown:
			p.Limits = append(p.Limits, "locked_release_requires_python_unknown:"+node.Name)
		}
	}
}

// compareRecommendations evaluates each projected recommendation once. Current
// recommendations retain their coverage, and newly reached evidence receives a separate link.
func (b bundle) compareRecommendations(p *facts.RuntimeProjection, pass pythonPass, graph facts.Graph,
	projected facts.ProjectCandidates, appended []facts.PlanAction) ([]facts.PlanAction, bool) {
	judged := false
	var current []facts.Recommendation
	if pass.assessment.Recommendations != nil {
		current = *pass.assessment.Recommendations
	}
	match := projectedMatch(projected.Recommendations)
	pairs := make([]*facts.Recommendation, len(current))
	originals := map[*facts.Recommendation][]facts.Recommendation{}
	currentIDs := map[string]bool{}
	for i, r := range current {
		currentIDs[r.ID] = true
		pairs[i] = match(r)
		if proposed := pairs[i]; proposed != nil {
			originals[proposed] = append(originals[proposed], r)
		}
	}
	outcomes := map[*facts.Recommendation]facts.ProjectionOutcome{}
	links := map[string][]string{}
	var newChanges []facts.ProjectionChange
	if projected.Recommendations != nil {
		for i := range *projected.Recommendations {
			r := &(*projected.Recommendations)[i]
			matched := originals[r]
			prior := *r
			if len(matched) > 0 {
				prior = matched[0]
			}
			outcome := b.projectedOutcome(p, prior, r, graph)
			outcomes[r] = outcome
			judged = judged || outcome.Status != "unknown"
			for _, original := range matched {
				links[r.ID] = append(links[r.ID], original.ID)
			}
			advisories := newlyReachedAdvisories(*r, matched)
			if len(matched) > 0 && len(advisories) == 0 {
				continue
			}
			id := r.ID
			if currentIDs[id] {
				id = digest([]byte("python projection\x00" + p.Line + "\x00" + id))
			}
			newChanges = append(newChanges, facts.ProjectionChange{Recommendation: id,
				Current: facts.ProjectionOutcome{Status: "absent"}, Projected: outcome, AdvisoryIDs: advisories})
			if len(advisories) > 0 {
				links[r.ID] = append(links[r.ID], id)
			}
		}
	}
	for i, r := range current {
		proposed := pairs[i]
		outcome, evaluated := outcomes[proposed]
		if !evaluated {
			outcome = b.projectedOutcome(p, r, nil, graph)
			judged = judged || outcome.Status != "unknown"
		}
		if r.Status == "candidate-found" && r.Eligibility == "eligible" && len(r.Actions) > 0 &&
			outcome.Status == "conditional" && outcome.Target == r.Actions[0].Target {
			continue
		}
		p.Changes = append(p.Changes, facts.ProjectionChange{Recommendation: r.ID,
			Current: facts.ProjectionOutcome{Status: r.Status, Reason: r.Reason}, Projected: outcome})
	}
	p.Changes = append(p.Changes, newChanges...)
	if projected.Plan == nil {
		return appended, judged
	}
	key := func(a facts.PlanAction) string {
		return strings.Join([]string{a.Action, a.Package, a.Location, a.Target}, "\x00")
	}
	seen := map[string]bool{}
	if pass.assessment.Plan != nil {
		for _, a := range pass.assessment.Plan.Actions {
			seen[key(a)] = true
		}
	}
	for _, a := range appended {
		seen[key(a)] = true
	}
	for _, a := range projected.Plan.Actions {
		if seen[key(a)] {
			continue
		}
		seen[key(a)] = true
		ids := []string{}
		for _, id := range a.Recommendations {
			for _, link := range links[id] {
				if !slices.Contains(ids, link) {
					ids = append(ids, link)
				}
			}
		}
		if len(ids) == 0 {
			// An action no current recommendation explains would carry no advisory.
			p.Limits = append(p.Limits, "projected_action_unlinked:"+model.CleanText(a.Package))
			continue
		}
		a.Recommendations, a.Joint = ids, ""
		a.Basis, a.Prerequisite, a.PrerequisiteReason = "projected", "runtime-upgrade", ""
		appended = append(appended, a)
	}
	return appended, judged
}

// newlyReachedAdvisories returns the original advisories of projected copy evidence that
// none of the current recommendations linked to this one already contains.
func newlyReachedAdvisories(projected facts.Recommendation, current []facts.Recommendation) []string {
	type copyAdvisory struct{ location, advisory string }
	known := map[copyAdvisory]bool{}
	for _, recommendation := range current {
		for _, copy := range slices.Concat(recommendation.Covered, recommendation.Remaining) {
			for _, id := range copy.AdvisoryIDs {
				known[copyAdvisory{copy.Location, id}] = true
			}
		}
	}
	var ids []string
	for _, copy := range slices.Concat(projected.Covered, projected.Remaining) {
		for _, id := range copy.AdvisoryIDs {
			if !known[copyAdvisory{copy.Location, id}] {
				ids = append(ids, id)
			}
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// projectedOutcome judges one recommendation on the projected line by the Requires-Python of the
// release its controller would move to. Missing or unverified release metadata is unknown and
// never clears the finding.
func (b bundle) projectedOutcome(p *facts.RuntimeProjection, current facts.Recommendation, proposed *facts.Recommendation,
	graph facts.Graph) facts.ProjectionOutcome {
	found := proposed != nil && proposed.Status == "candidate-found" && proposed.Eligibility == "eligible" && len(proposed.Actions) > 0
	target := ""
	if found {
		target = proposed.Actions[0].Target
	} else if target = blockedTarget(proposed); target == "" {
		target = blockedTarget(&current)
	}
	reason := current.Reason
	if proposed != nil && proposed.Reason != "" {
		reason = proposed.Reason
	}
	if target == "" {
		return facts.ProjectionOutcome{Status: "unknown", Reason: reason}
	}
	to := current.Controller.To
	if proposed != nil {
		// A controller the current graph left unlinked is linked on the line.
		to = proposed.Controller.To
	}
	node, ok := graph.Nodes[to]
	if !ok {
		return facts.ProjectionOutcome{Status: "unknown", Target: target, Reason: "controller_not_projected"}
	}
	release, ok := b.candidates.Releases(node).Releases[target]
	// A release whose dependency metadata could not be read is unknown here too; one whose
	// markers stay undecided on the line keeps the projected assessment's own reason.
	if !ok || release.EligibilityUnknown != "" || release.Dependencies == nil && release.DependencyReason != "marker_or_extra_unbound" {
		p.Limits = append(p.Limits, "metadata_unavailable:"+node.Name)
		return facts.ProjectionOutcome{Status: "unknown", Target: target, Reason: "metadata_unavailable"}
	}
	requires := release.Engines["python_full_version"]
	status, why := lifecycle.CandidateOnLine(requires, p.Line, b.runtimeSnapshot())
	if status == "blocked" {
		p.Blockers = append(p.Blockers, facts.ProjectionBlocker{Kind: "candidate_requires_python", Package: node.Name,
			Version: target, File: current.Controller.Manifest, Requires: model.CleanText(requires)})
	}
	status, why, patch := lifecycle.ProjectedStatus(status, why, found, reason)
	if patch {
		p.Limits = append(p.Limits, "patch_dependent")
	}
	return facts.ProjectionOutcome{Status: status, Target: target, Reason: why}
}

// blockedTarget is the release a recommendation's controller copy would need, from its
// remaining next steps.
func blockedTarget(r *facts.Recommendation) string {
	if r == nil {
		return ""
	}
	for _, copy := range r.Remaining {
		if copy.Location != r.Controller.To {
			continue
		}
		for _, step := range copy.NextSteps {
			if step.Target != "" && step.Package == copy.Name {
				return step.Target
			}
		}
	}
	return ""
}

// projectedMatch pairs a current recommendation with the projected one of the same
// controller or, when the line links a controller the current graph left open, with the
// projected one that names one of its affected copies. The original advisory IDs are reached
// through that pair.
func projectedMatch(projected *[]facts.Recommendation) func(facts.Recommendation) *facts.Recommendation {
	byController := map[string]*facts.Recommendation{}
	byCopy := map[string]*facts.Recommendation{}
	if projected != nil {
		for i := range *projected {
			r := &(*projected)[i]
			byController[controllerKey(r.Controller)] = r
			for _, copy := range slices.Concat(r.Covered, r.Remaining) {
				if _, seen := byCopy[copy.Location]; !seen && copy.Location != "" {
					byCopy[copy.Location] = r
				}
			}
		}
	}
	return func(current facts.Recommendation) *facts.Recommendation {
		if r := byController[controllerKey(current.Controller)]; r != nil {
			return r
		}
		for _, copy := range slices.Concat(current.Covered, current.Remaining) {
			if r := byCopy[copy.Location]; r != nil {
				return r
			}
		}
		return nil
	}
}

func controllerKey(e facts.Edge) string {
	return strings.Join([]string{e.Manifest, e.Name, e.To, e.Group}, "\x00")
}

// mergePlan appends one input's current plan to the project's.
func mergePlan(dst, src *facts.ConsolidatedPlan) {
	if src == nil {
		return
	}
	dst.Recommendations = append(dst.Recommendations, src.Recommendations...)
	dst.Actions = append(dst.Actions, src.Actions...)
	dst.Conflicts = append(dst.Conflicts, src.Conflicts...)
	dst.Covered = append(dst.Covered, src.Covered...)
	dst.CoveredCopies = append(dst.CoveredCopies, src.CoveredCopies...)
	dst.Remaining = append(dst.Remaining, src.Remaining...)
	dst.Excluded = append(dst.Excluded, src.Excluded...)
	dst.Reconciled = append(dst.Reconciled, src.Reconciled...)
	dst.Joint = append(dst.Joint, src.Joint...)
}

// requiresRow is one Requires-Python declaration of a project or lock, from the lifecycle
// capture: its project-relative file and its PEP 440 specifier.
type requiresRow struct {
	file, spec string
	oversized  bool
}

// pythonRequires lists the project's own and its locks' Requires-Python declarations from the
// lifecycle capture, in declaration order: pyproject.toml requires-python and Poetry python,
// and the requires-python, python-versions, PDM target or recorded interpreter of each lock.
func (b bundle) pythonRequires(dir string) (project, locks []requiresRow) {
	derived, _ := b.derivedLifecycle()
	if derived == nil {
		return nil, nil
	}
	for _, d := range derived.Declarations {
		spec, ok := lifecycle.PythonRequires(d)
		if d.Project != dir || !ok {
			continue
		}
		row := requiresRow{file: d.File, spec: spec, oversized: slices.Contains(d.Limits, "declaration_oversized")}
		if dir != "." {
			row.file = strings.TrimPrefix(d.File, dir+"/")
		}
		switch d.Environment {
		case "project":
			project = append(project, row)
		case "lock":
			locks = append(locks, row)
		}
	}
	return project, locks
}

// projectRequiresPython evaluates the project's own and its locks' Requires-Python on the
// projected line. A project constraint that admits none of the line blocks it, and one that
// admits part of it is patch dependent. A lock whose every recorded range excludes the line
// blocks it and must be regenerated. A constraint that cannot be read is a limit.
func (b bundle) projectRequiresPython(p *facts.RuntimeProjection, dir string) {
	project, locks := b.pythonRequires(dir)
	var specs []string
	unknown := false
	for _, row := range project {
		if row.oversized {
			unknown = true
			continue
		}
		specs = append(specs, row.spec)
	}
	on, admitted := model.PythonSpecifiersOnLine(p.Line, specs...)
	switch on {
	case model.LineNone:
		p.Blockers = append(p.Blockers, facts.ProjectionBlocker{Kind: "project_requires_python", File: model.CleanText(project[0].file),
			Requires: model.CleanText(strings.Join(specs, " and "))})
	case model.LineSome:
		p.Limits = append(p.Limits, "patch_dependent")
	case model.LineUnknown:
		unknown = true
	}
	if unknown {
		p.Limits = append(p.Limits, "project_requires_python_unknown")
	} else {
		p.Tested.Admitted = admitted
	}
	byFile := map[string][]requiresRow{}
	for _, row := range locks {
		byFile[row.file] = append(byFile[row.file], row)
	}
	for _, file := range slices.Sorted(maps.Keys(byFile)) {
		var alternatives []string
		oversized := false
		for _, row := range byFile[file] {
			oversized = oversized || row.oversized
			if !row.oversized {
				spec := row.spec
				if strings.TrimSpace(spec) == "" {
					spec = "*"
				}
				alternatives = append(alternatives, spec)
			}
		}
		on, _ := model.PythonSpecifierOnLine(strings.Join(alternatives, " || "), p.Line)
		switch {
		case oversized || on == model.LineUnknown:
			p.Limits = append(p.Limits, "lock_requires_python_unknown:"+model.CleanText(file))
		case on == model.LineSome:
			p.Limits = append(p.Limits, "patch_dependent")
		case on == model.LineNone:
			for _, spec := range alternatives {
				p.Blockers = append(p.Blockers, facts.ProjectionBlocker{Kind: "lock_requires_python", File: model.CleanText(file),
					Requires: model.CleanText(spec)})
			}
			p.Regeneration = append(p.Regeneration, facts.ProjectionRegeneration{File: model.CleanText(file), Reason: "lock_requires_python_excludes"})
		}
	}
}
