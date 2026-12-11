package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type gateEvidence struct {
	Raw, Diagnostic                              []byte
	Reasons                                      []string
	BeforeID, AfterID, ObjectiveID, ComparisonID string
	ObjectiveKind, ObjectiveResult               string
	Status, Binding                              string
}

// gate separates a validated policy hold from an unavailable comparison. It
// retains the same complete detail stream Audit uses for residual evidence.
func (c AuditClient) gate(ctx context.Context, pair AuditPair, beforeID, objectiveID string) (gateEvidence, error) {
	const comparisonLimit = (64 << 20) + (16 << 10) + 1
	const diagnosticLimit = 64 << 10
	raw, diagnostic, exit, err := c.comparisonOutput(ctx, pair, comparisonLimit, diagnosticLimit, "--gate", "--format", "jsonl")
	if err != nil {
		return gateEvidence{}, err
	}
	return decodeGateEvidence(raw, diagnostic, exit, pair, beforeID, objectiveID)
}

func decodeGateEvidence(raw, diagnostic []byte, exit int, pair AuditPair, beforeID, objectiveID string) (gateEvidence, error) {
	if exit != 0 && exit != 4 {
		return gateEvidence{}, fmt.Errorf("Audit compare gate exited %d", exit)
	}

	header, rows, hasHeader := bytes.Cut(raw, []byte{'\n'})
	var summary auditSummary
	if !hasHeader || !utf8.Valid(header) || uniqueKeys(json.NewDecoder(bytes.NewReader(header)), 0) != nil ||
		json.Unmarshal(header, &summary) != nil || !validGateSummary(summary, pair, beforeID, objectiveID) {
		return gateEvidence{}, errors.New("invalid Audit gate summary or identity")
	}
	if !validGateDetails(rows, summary) {
		return gateEvidence{}, errors.New("Audit gate detail does not match the summary")
	}
	reasons, err := gateHoldReasons(diagnostic, exit)
	if err != nil {
		return gateEvidence{}, err
	}

	evidence := gateEvidence{
		Raw: raw, Diagnostic: diagnostic, Reasons: reasons,
		BeforeID: summary.BeforeID, AfterID: summary.AfterID, ObjectiveID: summary.ObjectiveID,
		ComparisonID: summary.ComparisonID, Status: summary.Status, Binding: summary.Binding.Status,
	}
	if summary.Verdict != nil {
		evidence.ObjectiveKind, evidence.ObjectiveResult = summary.Verdict.Kind, summary.Verdict.Result
	}
	if !matchingGateReasons(summary, reasons, evidence.ObjectiveResult) {
		return gateEvidence{}, errors.New("Audit gate diagnostic disagrees with the comparison")
	}
	return evidence, nil
}

func validGateSummary(summary auditSummary, pair AuditPair, beforeID, objectiveID string) bool {
	if summary.Schema != "zazzles.audit.comparison/v1" || summary.Kind != "summary" || summary.Algorithm != "audit-compare-1" ||
		!hasDigest(summary.BeforeID, "s-") || !hasDigest(summary.AfterID, "s-") ||
		!hasDigest(summary.ComparisonID, "x-") || !hasDigest(summary.DetailSHA256, "") ||
		!slices.Contains([]string{"complete", "partial", "incomparable"}, summary.Status) ||
		!slices.Contains([]string{"bound", "bound_with_reasons", "conflict", "unbound"}, summary.Binding.Status) ||
		!validGateProvenance(summary.Binding.BeforeProvenance) || !validGateProvenance(summary.Binding.AfterProvenance) {
		return false
	}
	if (beforeID != "" && beforeID != summary.BeforeID) ||
		(pair.Before == pair.After && summary.BeforeID != summary.AfterID) ||
		(beforeID == "" && pair.Before != pair.After) || summary.ObjectiveID != objectiveID {
		return false
	}
	whole := summary.Counts.Transitions.Whole
	for _, count := range []*int{summary.DetailCount, whole.Cleared, whole.Inconclusive, whole.New, whole.Remaining} {
		if count == nil || *count < 0 || *count > 100_000 {
			return false
		}
	}
	if pair.Objective == "" {
		return summary.ObjectiveID == "" && summary.Verdict == nil
	}
	verdict := summary.Verdict
	return hasDigest(summary.ObjectiveID, "o-") && verdict != nil &&
		slices.Contains([]string{"all", "bounded", "threshold"}, verdict.Kind) &&
		slices.Contains([]string{"met_in_compared_state", "open", "inconclusive"}, verdict.Result) &&
		verdict.Regressions != nil && *verdict.Regressions == *whole.New
}

func validGateProvenance(provenance string) bool {
	return provenance == "manifest" || provenance == "files"
}

func validGateDetails(rows []byte, summary auditSummary) bool {
	if digest(rows) != summary.DetailSHA256 {
		return false
	}
	seen := make(map[string]bool, *summary.DetailCount)
	transitions := make(map[string]int)
	for len(rows) != 0 {
		line, remaining, complete := bytes.Cut(rows, []byte{'\n'})
		if !complete || len(line) == 0 || len(line) > 1<<20 {
			return false
		}
		rows = remaining
		var row struct {
			Schema  string `json:"schema"`
			ID      string `json:"id"`
			Kind    string `json:"kind"`
			Outcome string `json:"outcome"`
		}
		if !utf8.Valid(line) || json.Unmarshal(line, &row) != nil || row.Schema != summary.Schema ||
			!hasDigest(row.ID, "r-") || seen[row.ID] ||
			!slices.Contains([]string{"advisory", "movement", "scope", "policy", "source", "coverage"}, row.Kind) {
			return false
		}
		seen[row.ID] = true
		if row.Kind == "advisory" {
			if !slices.Contains([]string{"cleared", "remaining", "new", "inconclusive"}, row.Outcome) {
				return false
			}
			transitions[row.Outcome]++
		}
	}
	whole := summary.Counts.Transitions.Whole
	return len(seen) == *summary.DetailCount && transitions["cleared"] == *whole.Cleared &&
		transitions["remaining"] == *whole.Remaining && transitions["new"] == *whole.New &&
		transitions["inconclusive"] == *whole.Inconclusive
}

func gateHoldReasons(diagnostic []byte, exit int) ([]string, error) {
	if exit == 0 && len(diagnostic) == 0 {
		return nil, nil
	}
	var hold struct {
		Error   string   `json:"error"`
		Reasons []string `json:"reasons"`
	}
	if exit != 4 || decodeDocument(bytes.NewReader(diagnostic), &hold) != nil ||
		hold.Error != "promotion_held" || len(hold.Reasons) == 0 || !slices.IsSorted(hold.Reasons) {
		return nil, errors.New("invalid Audit gate diagnostic")
	}
	for i, reason := range hold.Reasons {
		if strings.TrimSpace(reason) != reason || reason == "" || strings.ContainsFunc(reason, unicode.IsControl) ||
			(i > 0 && hold.Reasons[i-1] == reason) {
			return nil, errors.New("invalid Audit gate reason")
		}
	}
	return hold.Reasons, nil
}

// Validate the hold reasons that are directly observable in the summary.
// Reject reach expansion when there is no remaining advisory to expand.
func matchingGateReasons(summary auditSummary, reasons []string, objectiveResult string) bool {
	whole := summary.Counts.Transitions.Whole
	if *whole.Remaining == 0 && slices.Contains(reasons, "affected_production_reach_expanded") {
		return false
	}
	for _, condition := range []struct {
		reason string
		holds  bool
	}{
		{"new_advisories", *whole.New != 0},
		{"inconclusive_advisories", *whole.Inconclusive != 0},
		{"incomplete_comparison", summary.Status != "complete"},
		{"unbound_lockfile_evidence", summary.Binding.Status != "bound" ||
			summary.Binding.BeforeProvenance != "manifest" || summary.Binding.AfterProvenance != "manifest"},
		{"objective_open", objectiveResult == "open"},
		{"objective_inconclusive", objectiveResult == "inconclusive"},
	} {
		if slices.Contains(reasons, condition.reason) != condition.holds {
			return false
		}
	}
	return true
}
