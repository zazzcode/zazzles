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

// pythonOfProject moves the marker environment of a lockfile to the Python that the project has, and says
// whether that changes it. A value that is not one release stands for its line. When the project names only
// the line, a release of that line in the lockfile is more exact and stays. An unknown version changes nothing.
func pythonOfProject(env map[string]string, base *facts.RuntimeBaseline) (map[string]string, bool) {
	if base == nil || base.Current == "" {
		return nil, false
	}
	line := freshness.LineKey("python", base.Current)
	if line == "" || base.CurrentBasis == "line" && env["python_version"] == line {
		return nil, false
	}
	moved := lifecycle.ProjectedEnvironment(env, line)
	model.BindPythonVersion(moved, base.Current)
	return moved, !maps.Equal(moved, env)
}

// unassessed gives the reason for a vulnerable package without an assessment, by its location. It names the
// input when the project has others, because a step can move the same package there. later is the line that the
// plan was projected on, and installs the locations that it installs.
func (pass pythonPass) unassessed(others bool, later string, installs map[string]bool) func(string) string {
	line := pass.graph.Environment["python_version"]
	if line == "" {
		return func(string) string { return "" }
	}
	where := ":Python " + line
	if others {
		where += " (" + pass.source + ")"
	}
	elsewhere := pass.graph.NotOnPython()
	return func(location string) string {
		reason, there := model.ReasonNotAssessedFor+where, ", and Python "+later+" installs it"
		if elsewhere[location] {
			reason, there = model.ReasonNotInstalledOn+where, ", but on Python "+later
		}
		if installs[location] {
			reason += there
		}
		return reason
	}
}

// projectPython sets the plan of a Python project: the plans of its inputs, and the updates that only
// another Python line allows. For those it runs a second assessment of each input on a proposed
// environment for the target line, and records it as the baseline's projection. It does so when the
// runtime is due (base.Upgrade), when its version is not known, and when a copy stays open only because its
// fixed release needs a newer line. While the projection has blockers it tries the next larger line, at most
// maxTriedLines, and keeps the smallest line with the fewest. For a step that needs it, only a line on
// which the projection finds an action counts.
//
// With an upgrade the plan starts with the runtime-upgrade action to the target. Then it keeps the
// current actions in order and appends the actions for copies that none of them moves, each with
// basis projected and the runtime-upgrade prerequisite. Without a known version there is no upgrade,
// and they have the reason current_runtime_unknown instead. The current assessment, its copies, counts
// and coverage are unchanged.
func (b bundle) projectPython(index int, scope string, passes []pythonPass, result *facts.ProjectCandidates) {
	base := b.runtimeBaseline(index, "python")
	if base == nil || len(passes) == 0 || b.candidates == nil {
		return
	}
	stays := base.Current != "" && base.Upgrade == ""
	needed := stays && slices.ContainsFunc(passes, func(pass pythonPass) bool {
		return b.needsNewerLine(base, "python", pass.assessment.Plan)
	})
	// Only a project with a recommendation has something to project.
	if !slices.ContainsFunc(passes, func(pass pythonPass) bool {
		return pass.assessment.Recommendations != nil && len(*pass.assessment.Recommendations) > 0
	}) {
		return
	}
	target := strings.TrimSuffix(base.Recommended, ".x")
	var chosen *lineProjection
	var blocked, lines []string
	if target != "" && (!stays || needed) {
		lines = append([]string{target}, b.candidates.nextLines[index]...)
	}
	for i, line := range lines {
		if i == maxTriedLines || chosen != nil && len(chosen.projection.Blockers) == 0 {
			break
		}
		run := b.projectLine(index, scope, passes, line, result)
		if len(run.projection.Blockers) > 0 {
			blocked = append(blocked, line)
		}
		if stays && len(run.appended) == 0 {
			continue
		}
		if chosen == nil || len(run.projection.Blockers) < len(chosen.projection.Blockers) {
			chosen = &run
		}
	}
	if chosen == nil && !stays {
		return
	}
	// The cached baseline is shared by different views of the assessment, so the projection changes its
	// own copy only.
	projected := *base
	if chosen != nil && (stays || chosen.projection.Line != target) {
		moved, _ := b.baselineOn(index, "python", chosen.projection.Line)
		projected = *moved
	}
	open := needed && chosen == nil
	if chosen != nil {
		open = len(chosen.projection.Blockers) > 0
		projected.Limits = slices.Clone(projected.Limits)
		for _, line := range blocked {
			if line != chosen.projection.Line {
				projected.Limits = append(projected.Limits, "projection_blocked:"+line)
			}
		}
		projected.Projections = []facts.RuntimeProjection{chosen.projection}
	}
	projected = *noteUntriedLines(&projected, open, len(lines)-maxTriedLines)
	plan := &facts.ConsolidatedPlan{Recommendations: []string{}, Actions: []facts.PlanAction{}, Covered: []string{},
		Remaining: []facts.RecommendationCopy{}}
	if projected.Upgrade != "" {
		plan.Actions = append(plan.Actions, upgradeAction(&projected))
	}
	unnamed := map[string]bool{}
	for _, pass := range passes {
		mergePlan(plan, pass.assessment.Plan)
		named := len(plan.Remaining)
		var later string
		var installs map[string]bool
		if chosen != nil {
			later, installs = chosen.projection.Line, chosen.installs
		}
		plan.NameTheRest(pass.source, pass.assessment, pass.graph.Graph, pass.project.Libraries, pass.unassessed(len(passes) > 1, later, installs))
		for _, c := range plan.Remaining[named:] {
			unnamed[c.Location] = true
		}
	}
	if chosen != nil {
		for _, a := range chosen.appended {
			a.Basis = "projected"
			if projected.Upgrade != "" {
				a.Prerequisite = "runtime-upgrade"
			} else {
				a.PrerequisiteReason = reasonRuntimeUnknown
			}
			plan.Actions = append(plan.Actions, a)
			// A package that the plan did not know on the line of today has no step there. The one on the new line waits for it.
			for i, left := range plan.Remaining {
				if left.Location == a.Location && unnamed[a.Location] {
					plan.Remaining[i].NextSteps = []facts.RecommendationStep{a.Waiting(left.Reason)}
				}
			}
		}
	}
	result.Runtime, result.Plan = &projected, plan
}

// lineProjection is one projected line: its assessment, the plan actions only it finds, and the vulnerable
// locations that it installs.
type lineProjection struct {
	projection facts.RuntimeProjection
	appended   []facts.PlanAction
	installs   map[string]bool
}

// projectLine assesses each input on a proposed environment for one line and compares it with
// the current assessment. Its lookups count toward the project's projection lookups.
func (b bundle) projectLine(index int, scope string, passes []pythonPass, line string, result *facts.ProjectCandidates) lineProjection {
	p := facts.RuntimeProjection{Line: line, Tested: facts.ProjectionTested{Kind: "range"},
		Changes: []facts.ProjectionChange{}, Blockers: []facts.ProjectionBlocker{}, Edges: []facts.ProjectionEdge{},
		Regeneration: []facts.ProjectionRegeneration{}, Limits: []string{}}
	b.projectRequiresPython(&p, b.Manifest.Projects[index].Project.Dir)
	var appended []facts.PlanAction
	judged, installs := false, map[string]bool{}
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
		for _, a := range projected.Assessments {
			installs[a.Location] = true
		}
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
	return lineProjection{projection: p, appended: appended, installs: installs}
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
	// A copy has one release in the plan, and the one that runs today goes first.
	moved := map[string]bool{}
	if pass.assessment.Plan != nil {
		for _, a := range pass.assessment.Plan.Actions {
			moved[a.Location] = true
		}
	}
	for _, a := range appended {
		moved[a.Location] = true
	}
	for _, a := range projected.Plan.Actions {
		if moved[a.Location] {
			continue
		}
		moved[a.Location] = true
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
	dst.Unconfirmed = append(dst.Unconfirmed, src.Unconfirmed...)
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
