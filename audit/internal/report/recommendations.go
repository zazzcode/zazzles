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
		for _, advisory := range source.Advisories {
			fmt.Fprintf(b, " · %s %s", markdown(advisory.Name), markdown(advisory.Status))
		}
		b.WriteString("\n")
	}
	for _, item := range orderedRecommendations(candidates.Recommendations) {
		fmt.Fprintf(b, "\n- %s (%s) · %s at %s · %s · %s coverage · %d covered · %d require a named child resolution · %d remaining",
			markdown(item.Project), markdown(item.Ecosystem), markdown(item.Controller), markdown(item.Location), markdown(item.Status),
			markdown(item.Coverage), len(item.Covered), item.ConditionalCopies, len(item.Remaining))
		if item.Reason != "" {
			fmt.Fprintf(b, " · %s", markdown(candidateReasonLabel(item.Reason)))
		}
		if !item.MinimumKnown && item.Status == "candidate-found" {
			b.WriteString(" · minimum unknown")
		}
		fmt.Fprintf(b, "\n  - %s %s · %s scope · eligibility %s · advisory evidence %s\n",
			markdown(item.Manifest), markdown(item.Declaration), markdown(item.Scope), markdown(item.Eligibility), markdown(item.AdvisoryScope))
		for _, action := range item.Actions {
			switch {
			case action.Target != "":
				fmt.Fprintf(b, "  - %s %s at %s · %s → %s", markdown(action.Action), markdown(action.Package),
					markdown(action.Location), markdown(action.Current), markdown(action.Target))
			default:
				fmt.Fprintf(b, "  - %s %s at %s · %s", markdown(action.Action), markdown(action.Package),
					markdown(action.Location), markdown(action.Declaration))
			}
			if action.ManifestEdit {
				b.WriteString(" · manifest edit")
				if len(action.ManifestEdits) > 0 {
					fmt.Fprintf(b, " · %s", markdown(strings.Join(action.ManifestEdits, ", ")))
				}
			}
			if len(action.Selectors) > 0 {
				fmt.Fprintf(b, " · %s", markdown(strings.Join(action.Selectors, ", ")))
			}
			b.WriteString("\n")
		}
		if line := runtimeOptionLine(item); line != "" {
			fmt.Fprintf(b, "  - %s\n", markdown(line))
		}
		if line := minimumLine(item); line != "" {
			fmt.Fprintf(b, "  - %s\n", markdown(line))
		}
		for _, copy := range item.Covered {
			fmt.Fprintf(b, "  - Covered %s · %s\n", markdown(copy.Location), markdown(candidateReasonLabel(copy.Reason)))
		}
		for _, copy := range item.Remaining {
			fmt.Fprintf(b, "  - Remaining %s · %s\n", markdown(copy.Location), markdown(candidateReasonLabel(copy.Reason)))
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
				fmt.Fprintf(b, "%d. %s\n", i+1, markdown(planActionLine(block.Runtime, action)))
			}
			for _, conflict := range plan.Conflicts {
				fmt.Fprintf(b, "- %s\n", markdown(planConflictLine(conflict)))
			}
			for _, copy := range plan.Remaining {
				fmt.Fprintf(b, "- Remaining %s · %s\n", markdown(copy.Location), markdown(candidateReasonLabel(copy.Reason)))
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

func planActionLine(rt *model.CandidateRuntimeSummary, action model.CandidatePlanAction) string {
	var line string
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
		line = fmt.Sprintf("%s %s at %s · %s → %s", action.Action, action.Package, action.Location, action.Current, action.Target)
	default:
		line = fmt.Sprintf("%s %s at %s", action.Action, action.Package, action.Location)
		if action.Declaration != "" {
			line += " · " + action.Declaration
		}
	}
	if action.ManifestEdit {
		line += " · manifest edit"
		if len(action.ManifestEdits) > 0 {
			line += " · " + strings.Join(action.ManifestEdits, ", ")
		}
	}
	if len(action.Recommendations) > 0 {
		line += " · serves " + strings.Join(action.Recommendations, ", ")
	}
	return line
}

func planConflictLine(conflict model.CandidatePlanConflict) string {
	return fmt.Sprintf("Conflict: %s at %s is moved to %s by %s", conflict.Package, conflict.Location,
		strings.Join(conflict.Targets, " and "), strings.Join(conflict.Recommendations, ", "))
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
	minimum := item.Minimum
	if minimum == nil {
		return ""
	}
	return fmt.Sprintf("Minimum clearing release: %s (covers %d, change size %s)", minimum.Target, minimum.Covered, minimum.ChangeSize)
}
