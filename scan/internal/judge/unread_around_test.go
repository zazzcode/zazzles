package judge

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestUnreadAroundTheHandler: when the code around a handler was not read, an answer that
// the operation is safe gives no Protected, and an answer that it is not safe stands.
func TestUnreadAroundTheHandler(t *testing.T) {
	for _, kind := range []string{"framework_unknown", "unresolved_wrapper"} {
		for _, judged := range []bool{false, true} {
			limit := analysis.Gap{Kind: kind, Detail: "what runs before the handler is not read"}
			use := analysis.CandidateUse{Kind: "command_execution_candidate", Completeness: &analysis.Completeness{}}
			if judged {
				use.Completeness.Judged = []analysis.Gap{limit}
			} else {
				use.Completeness.Blockers = []analysis.Gap{limit}
			}
			if _, stopped := resolutionGate(use); stopped {
				t.Errorf("%s: the record is not sent to the model", kind)
			}
			if got := analysis.UnreadAround(use); len(got) != 1 || got[0] != limit {
				t.Errorf("%s: limits %v", kind, got)
			}
			moved := judgeUnreadAround(use)
			if len(moved.Completeness.Blockers) != 0 || len(moved.Completeness.Judged) != 1 || len(use.Completeness.Blockers)+len(use.Completeness.Judged) != 1 {
				t.Errorf("%s: the limit is not left to the model, or the record was changed", kind)
			}
		}
	}
	other := analysis.CandidateUse{Kind: "command_execution_candidate", Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: "parse_error"}}}}
	if _, stopped := resolutionGate(other); !stopped || len(analysis.UnreadAround(other)) != 0 {
		t.Error("another limit is treated as one around the handler")
	}
}

// TestUnreadAroundBarsProtected: the limit counts wherever the record carries it, also in a
// family without a claim of its own.
func TestUnreadAroundBarsProtected(t *testing.T) {
	limit := analysis.Gap{Kind: "unresolved_wrapper", Detail: "wrapper semantics not modeled"}
	use := analysis.CandidateUse{Kind: "log_sink_candidate", Gaps: []analysis.Gap{{Kind: "log_non_content_only", Detail: "length"}},
		Context: []analysis.Evidence{{Kind: "logger_binding"}}, Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source"}}}}
	judged := func(u analysis.CandidateUse) analysis.Assessment {
		a := analysis.Assessment{Status: "completed", Answers: map[string]string{"log_exposure": "protected", "data_class": "credential", "content_exposure": "no", "redaction": "not_applicable"}}
		applyPolicy(u, &a)
		return a
	}
	if a := judged(use); a.FindingStatus != "protected_for_claim" {
		t.Fatalf("the answers do not protect without the limit: %s", a.Reason)
	}
	use.Gaps = append(use.Gaps, limit)
	if a := judged(use); a.FindingStatus != "needs_evidence" || a.Protection != "uncertain" || len(a.BlockingGaps) != 1 {
		t.Errorf("with the limit: %+v", a)
	}
}
