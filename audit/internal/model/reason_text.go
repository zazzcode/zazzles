package model

import "strings"

// ReasonText is a reason code of the candidate evaluation in words. The report and the record of the
// remediation plan both take it from here.
func ReasonText(reason string) string {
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
		return strings.ReplaceAll(reason, "_", " ")
	}
}
