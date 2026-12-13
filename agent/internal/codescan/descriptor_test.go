package codescan

import (
	"path/filepath"
	"testing"
)

func TestIntakeDescriptorProjection(t *testing.T) {
	base := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference")
	for _, name := range []string{"before", "after"} {
		if _, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: filepath.Join(base, name)}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, key string
		value     any
	}{
		{"entry_route", "entry.path", "/one"},
		{"entry_method", "entry.method", "DELETE"},
		{"instance_hash", "entry.instance_sha256", nil},
		{"claim_family", "claim_kind", "authorization"},
		{"missing_check", "check_id", nil},
		{"invented_unknown", "unknowns", []string{"claim_kind_unrecorded"}},
		{"missing_pack", "component_pack", nil},
		{"missing_operation_hash", "operation.sha256", nil},
		{"relabel_api_model", "operation.api_model_id", "different-api"},
		{"alter_operation_name", "operation.name", "different-operation"},
		{"null_dispatch_mechanism", "caller.mechanism", nil},
		{"fake_callable_name", "caller.callable_name", "fake"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pair := copyCoveragePair(t, filepath.Join(base, "before"), func(m map[string]any) {
				d := m["claims"].([]any)[0].(map[string]any)["descriptor"].(map[string]any)
				for i, c := range tc.key {
					if c == '.' {
						d = d[tc.key[:i]].(map[string]any)
						d[tc.key[i+1:]] = tc.value
						return
					}
				}
				d[tc.key] = tc.value
			})
			assertInvalidCoveragePair(t, pair)
		})
	}
}
