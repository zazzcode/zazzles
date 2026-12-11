package compare

import "github.com/zazzcode/zazzles/audit/internal/enrich"

// PromotionHolds applies the resolved-lockfile policy to a validated comparison. An optional
// objective narrows the promised effect; it never narrows the regression or evidence checks.
func (d *Delta) PromotionHolds(summary Summary) []string {
	before, after := d.Pair.Before, d.Pair.After
	var reasons []string
	if summary.Binding.Status != "bound" || before.Provenance != ProvenanceManifest || after.Provenance != ProvenanceManifest {
		reasons = append(reasons, "unbound_lockfile_evidence")
	}
	if !frozen(before, after) {
		reasons = append(reasons, "no_common_frozen_source")
	}
	if before.Capture == nil || after.Capture == nil || before.Capture.Observed.AuditBuildSHA256 == "" ||
		before.Capture.Observed.AuditBuildSHA256 != after.Capture.Observed.AuditBuildSHA256 || before.AuditVersion != after.AuditVersion {
		reasons = append(reasons, "audit_build_unmatched")
	}
	if summary.Status != "complete" {
		reasons = append(reasons, "incomplete_comparison")
		reasons = append(reasons, summary.StatusReasons...)
	}
	for _, side := range []*Side{before, after} {
		if side.Scope != "all" || len(side.EcosystemFilter) != 0 {
			reasons = append(reasons, "whole_workspace_required")
		}
		if side.AdvisoryDetails != "" && side.AdvisoryDetails != enrich.DetailsOffline {
			reasons = append(reasons, "advisory_enrichment_outside_frozen_feed")
		}
		for _, project := range side.Projects {
			reasons = append(reasons, projectPromotionHolds(project)...)
		}
	}
	for _, coverage := range summary.Coverage {
		if (coverage.Dimension == "detection" || coverage.Dimension == "graph" || coverage.Dimension == "member_reach") &&
			coverage.Status != "complete" {
			reasons = append(reasons, coverage.Reasons...)
		}
	}
	for _, row := range d.Rows {
		switch {
		case row.Kind == KindPolicy || row.Kind == KindScope:
			reasons = append(reasons, row.Reasons...)
		case row.Kind == KindAdvisory && row.Outcome == OutcomeRemaining && expandedProductionReach(d.meta[row], row.Advisory.Key):
			reasons = append(reasons, "affected_production_reach_expanded")
		}
	}
	if summary.Counts.Transitions.Whole.New != 0 {
		reasons = append(reasons, "new_advisories")
	}
	if summary.Counts.Transitions.Whole.Inconclusive != 0 {
		reasons = append(reasons, "inconclusive_advisories")
	}
	if objective := summary.ObjectiveResult; objective != nil && objective.Result != "met_in_compared_state" {
		reasons = append(reasons, "objective_"+objective.Result)
	}
	return sortedUnique(reasons)
}

func projectPromotionHolds(project Project) []string {
	var reasons []string
	if project.Tool == "" || project.ToolVersion == "" {
		reasons = append(reasons, "detector_version_unobserved")
	}
	if project.Ecosystem == "python" {
		// Python's authoritative inputs are captured lock/pin snapshots in the saved graph.
		if project.Graph == nil || len(project.Passes) == 0 {
			reasons = append(reasons, "pin_snapshot_unobserved")
		}
		return reasons
	}
	if project.Lock == nil {
		reasons = append(reasons, "lockfile_unobserved")
	}
	scopes := map[string]bool{}
	for _, pass := range project.Passes {
		if pass.Reason == "" && pass.SHA256 != "" {
			scopes[pass.Scope] = true
		}
	}
	if !scopes["all"] || !scopes["prod"] {
		reasons = append(reasons, "all_and_prod_passes_required")
	}
	return reasons
}

// An existing advisory can gain a production consumer without producing a new advisory row.
func expandedProductionReach(meta *rowMeta, advisory string) bool {
	count := func(units []*unit) (int, map[string]int) {
		production := 0
		members := map[string]int{}
		for _, unit := range units {
			if !unit.affected[advisory] {
				continue
			}
			if unit.scope == "prod" {
				production++
			}
			for _, member := range unit.members {
				if member.Scope == "prod" {
					members[member.Dir]++
				}
			}
		}
		return production, members
	}
	before, beforeMembers := count(meta.before)
	after, afterMembers := count(meta.after)
	if after > before {
		return true
	}
	for member, reach := range afterMembers {
		if reach > beforeMembers[member] {
			return true
		}
	}
	return false
}
