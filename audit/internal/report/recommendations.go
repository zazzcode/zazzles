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
		for _, copy := range item.Covered {
			fmt.Fprintf(b, "  - Covered %s · %s\n", markdown(copy.Location), markdown(candidateReasonLabel(copy.Reason)))
		}
		for _, copy := range item.Remaining {
			fmt.Fprintf(b, "  - Remaining %s · %s\n", markdown(copy.Location), markdown(candidateReasonLabel(copy.Reason)))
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
