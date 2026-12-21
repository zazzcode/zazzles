package codescan

import (
	"encoding/json"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// A saved document-operation protection must be accepted under every protocol
// the scanner can have written, and under no other.
func TestInjectionProofDocumentProtocols(t *testing.T) {
	for _, c := range []struct {
		name, protocol, contract, control string
		want                              bool
	}{
		{"v2", "document-operation-v2", "mongodb-document-query-v1", "data_only", true},
		{"v3", "document-operation-v3", "mongodb-document-query-v1", "data_only", true},
		{"unknown version", "document-operation-v4", "mongodb-document-query-v1", "data_only", false},
		{"v3 with another contract", "document-operation-v3", "prisma-filter-object-v1", "data_only", false},
		{"v3 with request control", "document-operation-v3", "mongodb-document-query-v1", "operator", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			raw, err := json.Marshal(map[string]any{
				"id": "use", "kind": "nosql_query_candidate", "api_model": map[string]any{"id": c.contract},
				"assessment": map[string]any{"question_version": c.protocol, "answers": map[string]string{
					"injection_protection": "protected", "operation": "database_query", "request_control": c.control,
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			var u scanUse
			if err := json.Unmarshal(raw, &u); err != nil {
				t.Fatal(err)
			}
			if got := injectionProof(u); got != c.want {
				t.Fatalf("injectionProof = %v, want %v", got, c.want)
			}
		})
	}
}

// TestFinalSupportRefusal: the reader accepts only the answer Supported of
// scanmeaning.FinalSupport. Every other value is refused, the zero value and
// an answer that this build does not name included.
func TestFinalSupportRefusal(t *testing.T) {
	for n := range 256 {
		if s := scanmeaning.Support(n); finalSupported(s) != (s == scanmeaning.Supported) {
			t.Errorf("answer %d: accepted %v", n, finalSupported(s))
		}
	}
	// The reader asks finalSupported and compares no answer itself.
	u := scanUse{Assessment: assessment{Status: "completed", FindingStatus: "needs_review"}}
	if validSavedResult(u, scanFinding{RecordType: "finding", Status: "confirmed_vulnerability", AssessmentState: "completed"}, nil) {
		t.Error("a Confirmed vulnerability without its assessment was accepted")
	}
}
