package report

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func summarizeRecommendations(b *strings.Builder, candidates *model.CandidateOverview) {
	summarizePlanning(b, candidates)
	for _, source := range candidates.Sources {
		fmt.Fprintf(b, "\n- %s (%s) · %s · release source %s", markdown(source.Project), markdown(source.Ecosystem),
			markdown(source.Tool), markdown(source.Registry))
		if source.ReleaseAgeMinutes > 0 {
			fmt.Fprintf(b, " · minimum release age %d minutes (`%s`)", source.ReleaseAgeMinutes, markdown(source.ReleaseAgeSource))
		}
		for _, advisory := range source.Advisories {
			fmt.Fprintf(b, " · %s %s", markdown(advisory.Name), markdown(advisory.Status))
		}
		b.WriteString("\n")
	}
	for _, item := range orderedRecommendations(candidates.Recommendations) {
		fmt.Fprintf(b, "\n- %s (%s) · %s at %s · %s · %s coverage · %d covered · %d require a named child resolution · %d remaining",
			markdown(item.Project), markdown(item.Ecosystem), markdown(item.Controller), markdown(shortLocation(item.Location)), markdown(item.Status),
			markdown(item.Coverage), len(item.Covered), item.ConditionalCopies, len(item.Remaining))
		if item.InstalledDeprecated {
			fmt.Fprintf(b, " · %s", markdown(deprecatedLine(item)))
		}
		if item.Reason != "" {
			fmt.Fprintf(b, " · %s", markdown(candidateReasonLabel(item.Reason)))
		}
		if !item.MinimumKnown && item.Status == "candidate-found" {
			b.WriteString(" · minimum unknown")
		}
		fmt.Fprintf(b, "\n  - %s %s · %s scope · eligibility %s · advisory evidence %s\n",
			markdown(item.Manifest), markdown(item.Declaration), markdown(item.Scope), markdown(item.Eligibility), markdown(item.AdvisoryScope))
		for _, row := range recommendationActions(item.Actions) {
			fmt.Fprintf(b, "  - %s\n", markdown(row.Text()))
		}
		if line := runtimeOptionLine(item); line != "" {
			fmt.Fprintf(b, "  - %s\n", markdown(line))
		}
		if line := minimumLine(item); line != "" {
			fmt.Fprintf(b, "  - %s\n", markdown(line))
		}
		if line := heldByLine(item); line != "" {
			fmt.Fprintf(b, "  - %s\n", markdown(line))
		}
		for _, copy := range item.Covered {
			fmt.Fprintf(b, "  - Covered %s · %s\n", markdown(shortLocation(copy.Location)), markdown(candidateReasonLabel(copy.Reason)))
		}
		for _, copy := range item.Remaining {
			fmt.Fprintf(b, "  - Remaining %s · %s%s\n", markdown(shortLocation(copy.Location)), markdown(candidateReasonLabel(copy.Reason)), markdown(becomesNote(copy.Becomes)))
			for _, step := range copy.NextSteps {
				fmt.Fprintf(b, "    - Next step: %s\n", markdown(step))
			}
		}
		if len(item.GapIDs) > 0 {
			fmt.Fprintf(b, "  - %d linked unresolved edges. See [remediation evidence](remediation.json) for the gap IDs.\n", len(item.GapIDs))
		}
		if item.RequiresResolution {
			b.WriteString("  - Verify the required resolutions in a package-manager preview and audit the resulting lockfile.\n")
		}
	}
	if len(candidates.EdgeGaps) != 0 {
		counts := candidateGapCounts(candidates.EdgeGaps)
		fmt.Fprintf(b, "\n%s. See [remediation evidence](remediation.json) for the exact edges.\n", quantity(len(candidates.EdgeGaps), "lock edge detail"))
		for _, reason := range slices.Sorted(maps.Keys(counts)) {
			fmt.Fprintf(b, "\n- %s · %d", markdown(candidateReasonLabel(reason)), counts[reason])
		}
		b.WriteString("\n")
	}
}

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

// summarizePlanning writes each project's runtime baseline, then its consolidated plan.
func summarizePlanning(b *strings.Builder, candidates *model.CandidateOverview) {
	labels := recommendationLabels(candidates)
	for _, block := range planningBlocks(candidates) {
		if rt := block.Runtime; rt != nil {
			fmt.Fprintf(b, "\n#### Runtime baseline · %s (%s)\n\n", markdown(block.Project), markdown(block.Ecosystem))
			for _, line := range runtimeLines(rt) {
				fmt.Fprintf(b, "- %s\n", markdown(line))
			}
		}
		if plan := block.Plan; plan != nil {
			fmt.Fprintf(b, "\n#### Consolidated plan · %s (%s)\n\n", markdown(block.Project), markdown(block.Ecosystem))
			fmt.Fprintf(b, "%s\n\n", markdown(planSummaryLine(plan)))
			for i, action := range plan.Actions {
				fmt.Fprintf(b, "%d. %s\n", i+1, markdown(planActionLine(block.Runtime, labels, action)))
			}
			for _, conflict := range plan.Conflicts {
				fmt.Fprintf(b, "- %s\n", markdown(planConflictLine(labels, conflict)))
			}
			for _, excluded := range plan.Excluded {
				fmt.Fprintf(b, "- %s\n", markdown(planExclusionLine(labels, excluded)))
			}
			for _, copy := range plan.Remaining {
				fmt.Fprintf(b, "- Remaining %s · %s\n", markdown(shortLocation(copy.Location)), markdown(candidateReasonLabel(copy.Reason)))
				for _, step := range copy.NextSteps {
					fmt.Fprintf(b, "  - Next step: %s\n", markdown(step))
				}
			}
		}
	}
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

// Text words the row for Markdown.
func (r actionRow) Text() string {
	if r.Resolved != nil {
		return "Resolved afresh by the package manager: " + strings.Join(r.Resolved, ", ")
	}
	line := r.Label + " " + r.Package + " at " + r.Location
	if r.Change != "" {
		line += " · " + r.Change
	}
	if r.Note != "" {
		line += " (" + r.Note + ")"
	}
	if r.ManifestEdit {
		line += " · manifest edit"
	}
	if len(r.Edits) > 0 {
		line += " · " + strings.Join(r.Edits, ", ")
	}
	return line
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
