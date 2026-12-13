package report

import (
	"errors"
	"fmt"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// ValidateSavedGroups checks fold eligibility before enrichment can replace the
// recorded grouping. Call analysis.ValidateSaved first for reciprocal joins.
func ValidateSavedGroups(r *analysis.AnalysisReport) error {
	if r == nil {
		return errors.New("findings: saved report is required")
	}
	uses := make(map[string]*analysis.CandidateUse, len(r.Uses))
	for i := range r.Uses {
		u := &r.Uses[i]
		if !analysis.SavedProtectionSupported(*u) && describe(*u).Status == "protected_for_claim" {
			return fmt.Errorf("uses[%d].assessment: regenerated protection lacks supported control evidence", i)
		}
		uses[u.ID] = u
	}
	findings := make(map[string]*analysis.Finding, len(r.Findings))
	for i := range r.Findings {
		findings[r.Findings[i].UseID] = &r.Findings[i]
	}
	for i, f := range r.Findings {
		if len(f.GroupedUseIDs) == 0 {
			continue
		}
		key, eligible := savedGroupKey(uses[f.UseID], f.Status)
		if !eligible {
			return fmt.Errorf("findings[%d].grouped_use_ids: representative lacks eligible sink or destination proof", i)
		}
		for j, id := range f.GroupedUseIDs {
			var status string
			if member := findings[id]; member != nil {
				status = member.Status
			}
			if other, ok := savedGroupKey(uses[id], status); !ok || other != key {
				return fmt.Errorf("findings[%d].grouped_use_ids[%d]: member does not match eligible sink, status or destination proof", i, j)
			}
		}
	}
	return nil
}

func savedGroupKey(u *analysis.CandidateUse, status string) (sinkGroupKey, bool) {
	if u == nil || u.Sink.Span.File == "" || status == "" {
		return sinkGroupKey{}, false
	}
	s := u.Sink.Span
	key := sinkGroupKey{kind: u.Kind, file: s.File, start: s.StartByte, end: s.EndByte,
		status: status, configured: analysis.ConfiguredLog(*u)}
	if u.Kind == "outbound_http_candidate" {
		key.outbound = outboundObservationKey(*u, status)
		return key, key.outbound != ""
	}
	return key, true
}
