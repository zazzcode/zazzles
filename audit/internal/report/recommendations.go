package report

import (
	"fmt"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func summarizeRecommendations(b *strings.Builder, candidates *model.CandidateOverview) {
	for _, source := range candidates.Sources {
		fmt.Fprintf(b, "\n- %s (%s) · %s · release evidence from %s", markdown(source.Project), markdown(source.Ecosystem),
			markdown(source.Tool), markdown(source.Registry))
		for _, advisory := range source.Advisories {
			fmt.Fprintf(b, " · %s %s", markdown(advisory.Name), markdown(advisory.Status))
		}
		b.WriteString("\n")
	}
	for _, item := range candidates.Recommendations {
		fmt.Fprintf(b, "\n- %s (%s) · %s at %s · %s · %s coverage · %d covered · %d require a named child resolution · %d remaining",
			markdown(item.Project), markdown(item.Ecosystem), markdown(item.Controller), markdown(item.Location), markdown(item.Status),
			markdown(item.Coverage), len(item.Covered), item.ConditionalCopies, len(item.Remaining))
		if item.Reason != "" {
			fmt.Fprintf(b, " · %s", markdown(statusLabel(item.Reason)))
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
			fmt.Fprintf(b, "  - Covered %s · %s\n", markdown(copy.Location), markdown(statusLabel(copy.Reason)))
		}
		for _, copy := range item.Remaining {
			fmt.Fprintf(b, "  - Remaining %s · %s\n", markdown(copy.Location), markdown(statusLabel(copy.Reason)))
		}
		if len(item.GapIDs) > 0 {
			fmt.Fprintf(b, "  - %d linked unresolved edges. See [remediation evidence](remediation.json) for the gap IDs.\n", len(item.GapIDs))
		}
		if item.RequiresResolution {
			b.WriteString("  - Verify the required resolutions in a package-manager preview and audit the resulting lockfile.\n")
		}
	}
	for _, gap := range candidates.EdgeGaps {
		fmt.Fprintf(b, "\n- %s (%s) · %s at %s · %s %s · %s edge · %s scope · %s\n",
			markdown(gap.Project), markdown(gap.Ecosystem), markdown(statusLabel(gap.Reason)), markdown(gap.Location),
			markdown(gap.Package), markdown(gap.Selector), markdown(gap.Kind), markdown(gap.Scope), markdown(statusLabel(gap.NextStep)))
	}
}
