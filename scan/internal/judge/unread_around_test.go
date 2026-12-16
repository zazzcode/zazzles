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
			if got := unreadAround(use); len(got) != 1 || got[0] != limit {
				t.Errorf("%s: limits %v", kind, got)
			}
			moved := judgeUnreadAround(use)
			if len(moved.Completeness.Blockers) != 0 || len(moved.Completeness.Judged) != 1 || len(use.Completeness.Blockers)+len(use.Completeness.Judged) != 1 {
				t.Errorf("%s: the limit is not left to the model, or the record was changed", kind)
			}
		}
	}
	other := analysis.CandidateUse{Kind: "command_execution_candidate", Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: "parse_error"}}}}
	if _, stopped := resolutionGate(other); !stopped || len(unreadAround(other)) != 0 {
		t.Error("another limit is treated as one around the handler")
	}
}
