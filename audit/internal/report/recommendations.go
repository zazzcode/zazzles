package report

import (
	"cmp"
	"fmt"
	"html/template"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func orderedRecommendations(items []model.CandidateRecommendationSummary) []model.CandidateRecommendationSummary {
	rank := map[string]int{"candidate-found": 0, "unknown": 1, "none-available": 2}
	scope := map[string]int{"prod": 0, "dev": 1, "unknown": 2}
	ordered := slices.Clone(items)
	slices.SortStableFunc(ordered, func(a, b model.CandidateRecommendationSummary) int {
		return cmp.Or(cmp.Compare(rank[a.Status], rank[b.Status]), cmp.Compare(scope[a.Scope], scope[b.Scope]))
	})
	return ordered
}

// candidateRemainingVersions gives the controller summary a short list of
// affected versions to check. The assessment below retains every location.
func candidateRemainingVersions(remaining []model.CandidateLocationSummary) string {
	var versions []string
	seen := make(map[string]bool)
	for _, copy := range remaining {
		if copy.Reason == "separate_controller" {
			continue
		}
		label := strings.TrimSpace(copy.Package + " " + copy.Version)
		if label != "" && !seen[label] {
			seen[label] = true
			versions = append(versions, label)
		}
	}
	const preview = 3
	if len(versions) > preview {
		return fmt.Sprintf("%s and %d more", strings.Join(versions[:preview], ", "), len(versions)-preview)
	}
	return strings.Join(versions, ", ")
}

func candidateGapCounts(gaps []model.CandidateGapSummary) map[string]int {
	counts := make(map[string]int)
	for _, gap := range gaps {
		counts[gap.Reason]++
	}
	return counts
}

func candidateReasonLabels(reasons []string) []string {
	labels := make([]string, len(reasons))
	for i, reason := range reasons {
		labels[i] = candidateReasonLabel(reason)
	}
	return labels
}

func candidateReasonLabel(reason string) string {
	switch reason {
	case "unavailable_range":
		return "missing dependency selector"
	case "registry_ineligible":
		return "public registry provenance unavailable"
	case "recommendation_limit":
		return "search limit reached"
	case "action_evidence_incomplete":
		return "candidate evidence incomplete"
	case "removed_by_target":
		return "removed by the target"
	case "conflict":
		return "conflicts with an earlier pick"
	case "no_added_coverage":
		return "adds no coverage"
	case "becomes_locked_copy":
		return "becomes another installed copy once the plan is applied"
	case "selected_again":
		return "installed again by a planned upgrade"
	default:
		return statusLabel(reason)
	}
}

// planningBlock groups one project's runtime baseline and consolidated plan.
type planningBlock struct {
	Project, Ecosystem string
	Runtime            *model.CandidateRuntimeSummary
	Plan               *model.CandidatePlanSummary
}

// planningBlocks lists projects in companion order; a project may have either part alone.
func planningBlocks(candidates *model.CandidateOverview) []planningBlock {
	var blocks []planningBlock
	find := func(project, ecosystem string) *planningBlock {
		for i := range blocks {
			if blocks[i].Project == project && blocks[i].Ecosystem == ecosystem {
				return &blocks[i]
			}
		}
		blocks = append(blocks, planningBlock{Project: project, Ecosystem: ecosystem})
		return &blocks[len(blocks)-1]
	}
	for i := range candidates.Runtimes {
		rt := &candidates.Runtimes[i]
		find(rt.Project, rt.Ecosystem).Runtime = rt
	}
	for i := range candidates.Plans {
		plan := &candidates.Plans[i]
		find(plan.Project, plan.Ecosystem).Plan = plan
	}
	return blocks
}

func runtimeLines(rt *model.CandidateRuntimeSummary) []string {
	var lines []string
	current := "Current runtime: " + strings.TrimSpace(rt.Runtime+" "+rt.Current)
	if rt.Current == "" {
		current += " unbound"
	}
	if rt.CurrentSource != "" {
		current += " · source " + statusLabel(rt.CurrentSource)
	}
	if rt.CurrentStatus != "" {
		current += " · " + statusLabel(rt.CurrentStatus)
	}
	if rt.CurrentEOL != "" {
		current += " · support ends " + rt.CurrentEOL
	}
	lines = append(lines, current)
	if rt.Recommended != "" {
		line := "Recommended runtime: " + rt.Runtime + " " + rt.Recommended
		if rt.RecommendedEOL != "" {
			line += " · support ends " + rt.RecommendedEOL
		}
		lines = append(lines, line)
	}
	moved := rt.Evaluated != "" && rt.Evaluated != rt.Current
	if rt.Evaluated != "" {
		line := "Recommendations evaluated on " + rt.Runtime + " " + rt.Evaluated
		if strings.HasSuffix(rt.Evaluated, ".x") {
			line += " (its newest release)"
		}
		lines = append(lines, line)
	}
	if moved {
		if rt.ImpactUnavailable {
			lines = append(lines, "Runtime impact could not be read from the lockfile")
		} else if len(rt.Impact) == 0 {
			lines = append(lines, "No locked package excludes "+rt.Runtime+" "+rt.Recommended)
		}
		for _, impact := range rt.Impact {
			lines = append(lines, fmt.Sprintf("Excludes %s %s: %s %s at %s requires %s %s",
				rt.Runtime, rt.Recommended, impact.Package, impact.Version, impact.Location, rt.Runtime, impact.Requires))
		}
	}
	if rt.Schedule != "" {
		lines = append(lines, "Release schedule: "+rt.Schedule)
	}
	return lines
}

func planSummaryLine(plan *model.CandidatePlanSummary) string {
	return fmt.Sprintf("%s serving %s · %d covered · %d remaining", quantity(len(plan.Actions), "action"),
		quantity(len(plan.Recommendations), "recommendation"), plan.Covered, len(plan.Remaining))
}

func planActionLine(rt *model.CandidateRuntimeSummary, labels map[string]string, action model.CandidatePlanAction) string {
	var line string
	location := shortLocation(action.Location)
	at := " at " + location
	if location == action.Package+"@"+action.Current {
		at = ""
	}
	switch {
	case action.Action == "runtime-upgrade":
		line = fmt.Sprintf("Upgrade %s %s → %s", action.Package, action.Current, action.Target)
		if rt != nil && rt.Runtime == action.Package {
			var notes []string
			if rt.CurrentEOL != "" {
				notes = append(notes, action.Current+" "+statusLabel(rt.CurrentStatus)+", support ends "+rt.CurrentEOL)
			}
			if rt.RecommendedEOL != "" {
				notes = append(notes, action.Target+" supported until "+rt.RecommendedEOL)
			}
			if len(notes) > 0 {
				line += " (" + strings.Join(notes, "; ") + ")"
			}
		}
	case action.Target != "":
		line = fmt.Sprintf("%s %s%s · %s → %s", actionLabel(action.Action), action.Package, at, action.Current, action.Target)
		if note := actionNote(action.CandidateActionSummary); note != "" {
			line += " (" + note + ")"
		}
	default:
		line = fmt.Sprintf("%s %s%s", actionLabel(action.Action), action.Package, at)
		if action.Declaration != "" {
			line += " · " + action.Declaration
		}
	}
	if action.ManifestEdit {
		line += " · manifest edit"
		if edits := shortEdges(action.ManifestEdits, nil); len(edits) > 0 {
			line += " · " + strings.Join(edits, ", ")
		}
	}
	if len(action.Recommendations) > 0 {
		line += " · serves " + strings.Join(labelAll(labels, action.Recommendations), ", ")
	}
	if action.Joint != "" {
		line += " · moves together with the other actions of " + action.Joint
	}
	return line
}

// planActionTitle keeps what the text drops: the recommendation IDs and the full location.
func planActionTitle(action model.CandidatePlanAction) string {
	var parts []string
	if len(action.Recommendations) > 0 {
		parts = append(parts, "recommendation "+strings.Join(action.Recommendations, ", "))
	}
	if shortLocation(action.Location) != action.Location {
		parts = append(parts, "location "+action.Location)
	}
	return strings.Join(parts, " · ")
}

// recommendationLabels names each recommendation by its controller, adding the manifest when
// a project has several recommendations for the same controller name.
func recommendationLabels(candidates *model.CandidateOverview) map[string]string {
	type key struct{ project, ecosystem, name string }
	counts := make(map[key]int)
	for _, item := range candidates.Recommendations {
		counts[key{item.Project, item.Ecosystem, item.Controller}]++
	}
	labels := make(map[string]string)
	for _, item := range candidates.Recommendations {
		label := item.Controller
		if counts[key{item.Project, item.Ecosystem, item.Controller}] > 1 && item.Manifest != "" {
			label += " (" + item.Manifest + ")"
		}
		labels[item.ID] = label
	}
	return labels
}

func labelAll(labels map[string]string, ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id
		if label := labels[id]; label != "" {
			out[i] = label
		}
	}
	return out
}

// shortLocation drops a trailing pnpm peer suffix: next@15.0.4(react@19) shows as next@15.0.4.
func shortLocation(location string) string {
	open := strings.Index(location, "(")
	if open <= 0 {
		return location
	}
	head := location[:open]
	if strings.ContainsAny(head, " /") && !strings.HasPrefix(head, "@") || strings.LastIndex(head, "@") <= 0 || strings.HasSuffix(head, "@") {
		return location
	}
	return head
}

// shortSelector shortens the location before the arrow of "from → name range".
func shortSelector(selector string) string {
	from, rest, ok := strings.Cut(selector, " → ")
	if !ok {
		return selector
	}
	return shortLocation(from) + " → " + rest
}

// shortEdges shortens edges and drops repeats, and any already in skip.
func shortEdges(edges, skip []string) []string {
	seen := make(map[string]bool)
	for _, edge := range skip {
		seen[edge] = true
	}
	var out []string
	for _, edge := range edges {
		short := shortSelector(edge)
		if !seen[short] {
			seen[short] = true
			out = append(out, short)
		}
	}
	return out
}

// actionRow is one displayed line of a recommendation's actions. Dependency resolutions are
// collapsed into a single row that lists each package.
type actionRow struct {
	Label, Package, Location, FullLocation, Change, Note string
	ManifestEdit                                         bool
	Edits                                                []string
	Resolved                                             []string
	Title                                                string
}

func recommendationActions(actions []model.CandidateActionSummary) []actionRow {
	var rows []actionRow
	collapsed := -1
	for _, action := range actions {
		if action.Action == "dependency-resolution" {
			label := strings.TrimSpace(action.Package + " " + cmp.Or(action.Target, action.Declaration, action.Current))
			if collapsed < 0 {
				collapsed = len(rows)
				rows = append(rows, actionRow{Resolved: []string{}})
			}
			rows[collapsed].Resolved = append(rows[collapsed].Resolved, label)
			continue
		}
		row := actionRow{Label: actionLabel(action.Action), Package: action.Package, Location: shortLocation(action.Location),
			Note: actionNote(action), ManifestEdit: action.ManifestEdit}
		if row.Location != action.Location {
			row.FullLocation = action.Location
		}
		row.Change = action.Declaration
		if action.Target != "" {
			row.Change = action.Current + " → " + action.Target
		}
		var edits []string
		if action.ManifestEdit {
			edits = shortEdges(action.ManifestEdits, nil)
		}
		row.Edits = append(edits, shortEdges(action.Selectors, edits)...)
		all := append(slices.Clone(action.ManifestEdits), action.Selectors...)
		if slices.ContainsFunc(all, func(edge string) bool { return shortSelector(edge) != edge }) {
			row.Title = strings.Join(all, ", ")
		}
		rows = append(rows, row)
	}
	return rows
}

// actionLabel words an action kind; only dependency-resolution needs more than its name.
func actionLabel(action string) string {
	if action == "dependency-resolution" {
		return "resolved afresh by the package manager"
	}
	return action
}

// actionNote joins what the package manager resolves, whether the change needs a refactor
// specification, and any peer an installed copy does not satisfy.
func actionNote(action model.CandidateActionSummary) string {
	var notes []string
	if note := resolvesNote(action.ResolvesTo, action.ResolvesStatus); note != "" {
		notes = append(notes, note)
	}
	if action.RefactorRequired {
		notes = append(notes, "major change: refactor specification")
	}
	if len(action.UnmetPeers) > 0 {
		notes = append(notes, "unmet peers: "+strings.Join(action.UnmetPeers, "; "))
	}
	if len(action.UndatedDependencies) > 0 {
		notes = append(notes, "publish time unknown: "+strings.Join(action.UndatedDependencies, "; "))
	}
	return strings.Join(notes, "; ")
}

// resolvesNote words what the package manager selects for a refresh without naming it.
func resolvesNote(to, status string) string {
	if to == "" {
		return ""
	}
	switch status {
	case "clears":
		return "resolves to " + to + ", clears"
	case "affected":
		return "resolves to " + to + ", still affected"
	}
	return "resolves to " + to
}

func planExclusionLine(labels map[string]string, excluded model.CandidatePlanExclusion) string {
	return "Not in the plan: " + labelAll(labels, []string{excluded.Recommendation})[0] + " — " + candidateReasonLabel(excluded.Reason)
}

func deprecatedLine(item model.CandidateRecommendationSummary) string {
	return "installed " + item.Controller + " release is deprecated"
}

func heldByLine(item model.CandidateRecommendationSummary) string {
	if len(item.HeldBy) == 0 {
		return ""
	}
	return "held by " + strings.Join(item.HeldBy, ", ")
}

func planConflictLine(labels map[string]string, conflict model.CandidatePlanConflict) string {
	return fmt.Sprintf("Conflict: %s at %s is moved to %s by %s", conflict.Package, shortLocation(conflict.Location),
		strings.Join(conflict.Targets, " and "), strings.Join(labelAll(labels, conflict.Recommendations), ", "))
}

func runtimeOptionLine(item model.CandidateRecommendationSummary) string {
	option := item.RuntimeOption
	if option == nil {
		return ""
	}
	line := "Clears on " + option.Target
	if len(option.Engines) > 0 {
		line += " with engines " + strings.Join(option.Engines, ", ")
	}
	return line + "; requires runtime upgrade"
}

func minimumLine(item model.CandidateRecommendationSummary) string {
	var lines []string
	if minimum := item.Minimum; minimum != nil {
		lines = append(lines, fmt.Sprintf("Minimum clearing release: %s (covers %d, change size %s)", minimum.Target, minimum.Covered, minimum.ChangeSize))
	}
	if full := item.FullCoverage; full != nil {
		lines = append(lines, fmt.Sprintf("Full coverage needs %s (covers %d, change size %s); a later major can need a refactor", full.Target, full.Covered, full.ChangeSize))
	}
	return strings.Join(lines, " · ")
}

// becomesNote names the installed copy a record resolves to once the plan is applied.
func becomesNote(location string) string {
	if location == "" {
		return ""
	}
	return " → " + shortLocation(location)
}

// dependencyDetail is one action row's section below the first screen: the row's entry and the
// collapsed blocks of the controllers it names, which link to the row's Left open lines instead
// of repeating the residual list.
type dependencyDetail struct {
	Anchor, ID  string
	Subject     string
	Entry       template.HTML
	Leaves      []lineLink
	Controllers []model.CandidateRecommendationSummary
}

// dependencyDetails gives each shown action row its detail section with the controllers whose
// declaration it is, and returns the controllers no shown row names.
func dependencyDetails(s screen, candidates *model.CandidateOverview) ([]dependencyDetail, []model.CandidateRecommendationSummary) {
	var recs []model.CandidateRecommendationSummary
	if candidates != nil {
		recs = orderedRecommendations(candidates.Recommendations)
	}
	used := make([]bool, len(recs))
	var details []dependencyDetail
	for _, p := range s.Projects {
		for _, row := range append(slices.Clone(p.Rows.Shown), p.Rows.Rest...) {
			d := dependencyDetail{Anchor: row.Anchor, ID: row.ID, Subject: row.Cells[2], Entry: row.Entry, Leaves: row.Leaves}
			for i, rec := range recs {
				if !used[i] && row.Kind == "dependency" && rec.Controller == row.Name && rec.Project == row.Dir && rec.Ecosystem == row.Ecosystem &&
					(rec.Manifest == "" || strings.HasSuffix(row.ID, ":"+rec.Controller) && strings.Contains(row.ID, rec.Manifest)) {
					used[i] = true
					d.Controllers = append(d.Controllers, rec)
				}
			}
			details = append(details, d)
		}
	}
	var others []model.CandidateRecommendationSummary
	for i, rec := range recs {
		if !used[i] {
			others = append(others, rec)
		}
	}
	return details, others
}
