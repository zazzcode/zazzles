package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// TestDescriptorOperandPositions: the reader validates saved operand
// positions against the use's own dependencies and facts, derives claim roles
// from them, and keeps deriving today's roles for a pair without them.
func TestDescriptorOperandPositions(t *testing.T) {
	base := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "operand-roles", "reference")
	for _, name := range []string{"before-without", "before", "after"} {
		if _, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: filepath.Join(base, name)}); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	positions := func(report map[string]any, kind string) []any {
		for _, raw := range report["uses"].([]any) {
			u := raw.(map[string]any)
			if u["kind"] == kind && u["operand_positions"] != nil {
				return u["operand_positions"].([]any)
			}
		}
		t.Fatalf("no %s use with operand positions", kind)
		return nil
	}
	entry := func(report map[string]any, kind string) map[string]any {
		return positions(report, kind)[0].(map[string]any)
	}
	for _, tc := range []struct {
		name, code string
		mutate     func(map[string]any)
	}{
		{"dependency out of range", "invalid_reference", func(r map[string]any) { entry(r, "nosql_query_candidate")["dependency"] = 7 }},
		{"unknown position", "invalid_schema", func(r map[string]any) { entry(r, "nosql_query_candidate")["position"] = "selector" }},
		{"unknown read", "invalid_schema", func(r map[string]any) { entry(r, "nosql_query_candidate")["read"] = "guessed" }},
		{"unknown reason", "invalid_schema", func(r map[string]any) {
			e := entry(r, "nosql_query_candidate")
			e["position"], e["reason"] = "unknown", "unreadable"
		}},
		{"changed slot", "invalid_reference: claim descriptor", func(r map[string]any) { entry(r, "nosql_query_candidate")["slot"] = "update" }},
		{"at is not a transfer or source", "invalid_reference", func(r map[string]any) {
			at := entry(r, "nosql_query_candidate")["at"].(map[string]any)
			at["text"] = "req.body.other"
		}},
		{"wrong order", "invalid_reference", func(r map[string]any) {
			for _, raw := range r["uses"].([]any) {
				if u := raw.(map[string]any); u["kind"] == "nosql_query_candidate" && u["operand_positions"] != nil {
					list := u["operand_positions"].([]any)
					u["operand_positions"] = append(list, list[0])
					return
				}
			}
		}},
		{"edited existing fact", "invalid_reference", func(r map[string]any) {
			e := entry(r, "command_execution_candidate")
			e["slot"], e["position"] = "argument", "argument"
		}},
		{"edited rendering context", "invalid_reference", func(r map[string]any) {
			e := entry(r, "xss_candidate")
			e["slot"], e["position"] = "script", "script"
		}},
		{"literal entry on another operation", "invalid_reference", func(r map[string]any) {
			e := entry(r, "command_execution_candidate")
			e["read"], e["slot"], e["position"] = "literal_argument", "filter", "whole"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range []string{"findings.json", "scan-run.json"} {
				raw, err := os.ReadFile(filepath.Join(base, "before", file))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, file), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			rewriteEvidencePair(t, dir, true, tc.mutate)
			_, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: dir})
			if err == nil || !strings.HasPrefix(err.Error(), tc.code) {
				t.Fatalf("want %s, got %v", tc.code, err)
			}
		})
	}
}

// TestOperandVocabularySchemaParity holds the reader's vocabularies equal to
// the saved findings schema.
func TestOperandVocabularySchemaParity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "scan", "schema", "zazzles.scan.findings.v4.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Enum []string `json:"enum"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	for name, values := range map[string][]string{
		"operandRead": operandReads, "operandDocumentSlot": operandDocumentSlots, "operandOutputContext": operandOutputContexts,
		"operandDocumentPosition": operandPositions, "operandUnknownReason": operandUnknownReasons,
	} {
		if !slices.Equal(schema.Defs[name].Enum, values) {
			t.Errorf("%s: schema %v, reader %v", name, schema.Defs[name].Enum, values)
		}
	}
}
