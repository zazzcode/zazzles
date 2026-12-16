package analysis

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// TestSavedPasswordHashIsNeverProtected checks that a saved Protected password
// hash has no support, also from a report of an earlier version. The enumeration
// record, built the same way, shows that nothing else is missing.
func TestSavedPasswordHashIsNeverProtected(t *testing.T) {
	const record = `{"kind": "%s_candidate", "%s": {}, "completeness": {"claim_kind": "%s", "required": ["operation"], "evidence": {"operation": [
		{"kind": "operation", "sha256": "%s", "span": {"file": "app.php", "start_line": 3, "end_line": 3, "start_byte": 10, "end_byte": 20}}]}},
		"assessment": {"status": "completed", "finding_status": "protected_for_claim", "protection": "sufficient", "answers": %s}}`
	for _, tt := range []struct {
		kind, facts, answers string
		want                 bool
	}{
		{"account_enumeration", "enumeration", `{"response_difference": "indistinguishable", "existence_disclosure": "does_not_disclose"}`, true},
		{"password_hash", "password_hash", `{"password_input": "not_password", "hash_strength": "fast_digest"}`, false},
	} {
		var u CandidateUse
		if err := json.Unmarshal(fmt.Appendf(nil, record, tt.kind, tt.facts, tt.kind, strings.Repeat("a", 64), tt.answers), &u); err != nil {
			t.Fatal(err)
		}
		if got := SavedProtectionSupported(u); got != tt.want {
			t.Errorf("%s: supported = %v, want %v", tt.kind, got, tt.want)
		}
	}
}
