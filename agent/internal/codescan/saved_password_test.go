package codescan

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
		var u scanUse
		if err := json.Unmarshal(fmt.Appendf(nil, record, tt.kind, tt.facts, tt.kind, strings.Repeat("a", 64), tt.answers), &u); err != nil {
			t.Fatal(err)
		}
		if got := supportedProtection(u, nil); got != tt.want {
			t.Errorf("%s: supported = %v, want %v", tt.kind, got, tt.want)
		}
	}
}

// protectedPasswordSample returns the saved sample with one password record as an
// earlier version could write it: the answer not_password, shown as Protected.
func protectedPasswordSample(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../../scan/testdata/saved-reports/vuln-symfony/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	var r map[string]any
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	for _, v := range r["uses"].([]any) {
		u := v.(map[string]any)
		if u["kind"] != "password_hash_candidate" {
			continue
		}
		a := u["assessment"].(map[string]any)
		a["finding_status"], a["protection"] = "protected_for_claim", "sufficient"
		a["answers"].(map[string]any)["password_input"] = "not_password"
		for _, w := range r["findings"].([]any) {
			if f := w.(map[string]any); f["use_id"] == u["id"] {
				f["status"], f["record_type"] = "protected_for_claim", "protection"
				delete(f, "strategy")
			}
		}
		if raw, err = json.Marshal(r); err != nil {
			t.Fatal(err)
		}
		return raw
	}
	t.Fatal("the sample has no password record")
	return nil
}

func TestCaptureWithProtectedPasswordIsRefused(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "findings.json"), protectedPasswordSample(t), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := loadCapture(dir, new(budget))
	if err == nil || !strings.Contains(err.Error(), "scan the project again") {
		t.Fatalf("err = %v", err)
	}
}
