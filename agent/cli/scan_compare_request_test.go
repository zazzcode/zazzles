package cli_test

import (
	"strings"
	"testing"
)

func TestScanComparisonRequest(t *testing.T) {
	before := scanFixtureBinding(t, "before")
	after := scanFixtureBinding(t, "after")
	unknown := "sc-" + strings.Repeat("a", 64)
	other := "sc-" + strings.Repeat("f", 64)
	for _, tc := range []struct {
		name string
		key  string
		val  any
	}{
		{"empty explicit selection", "work_ids", []any{}},
		{"null explicit selection", "work_ids", nil},
		{"foreign selection", "work_ids", []string{unknown}},
		{"duplicate selection", "work_ids", []string{unknown, unknown}},
		{"unsorted selection", "work_ids", []string{other, unknown}},
		{"null review", "relationship_review", nil},
		{"null relationships", "relationships", nil},
		{"null binding", "before", nil},
		{"unknown comparison key", "clearance", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := map[string]any{"schema": comparisonSchema, "before": before, "after": after}
			req[tc.key] = tc.val
			runScanCompare(t, req, 1, tc.name)
		})
	}
	t.Run("inspect is not a comparable binding", func(t *testing.T) {
		inspected := map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": before["bundle_dir"]}
		req := map[string]any{"schema": comparisonSchema, "before": inspected, "after": after}
		runScanCompare(t, req, 1, "before mode is inspect")
	})
	t.Run("unqualified capture pairs emit no rows", func(t *testing.T) {
		req := map[string]any{"schema": comparisonSchema, "before": after, "after": before}
		result := runScanCompare(t, req, 2, "reverse Git history must hold")
		requireScanHold(t, result, "repository_lineage_unknown")
		if len(result) != 4 || result["algorithm"] != "claim/v1" {
			t.Fatalf("lineage diagnostic leaked comparison inventory: %v", result)
		}
	})
}

func TestScanComparisonCarry(t *testing.T) {
	before := scanFixtureBinding(t, "before")
	after := scanFixtureBinding(t, "before")
	after["run_id"] = "synthetic-new-execution"
	baseline := runScanInspect(t, before, 0)
	item := baseline["items"].([]any)[0].(map[string]any)
	carried := map[string]any{
		"origin_bundle_dir": before["bundle_dir"], "origin": baseline["pins"], "ticket_ref": "original-ticket",
		"claim_kind": item["kind"],
	}
	for _, key := range []string{"work_id", "finding_id", "use_id", "entry_id", "invocation_context_id", "dispatch_binding_id"} {
		carried[key] = item[key]
	}
	after["carry_forward"] = []any{carried}
	before["carry_forward"] = []any{}
	req := map[string]any{"schema": comparisonSchema, "before": before, "after": after}
	result := runScanCompare(t, req, 0, "comparison retains authenticated origin and ticket")
	ref := result["after_carry_forward"].([]any)[0].(map[string]any)
	if ref["state"] != "retained" || ref["ticket_ref"] != "original-ticket" || ref["work_id"] != item["work_id"] ||
		ref["origin"].(map[string]any)["run_id"] != before["run_id"] {
		t.Fatalf("comparison changed origin reference: %v", ref)
	}

	carried["origin_bundle_dir"] = nil
	pending := runScanCompare(t, req, 2, "unavailable origin remains pending")
	requireScanHold(t, pending, "origin_unavailable")
	if pending["comparison_id"] == result["comparison_id"] || pending["after_carry_forward"].([]any)[0].(map[string]any)["state"] != "pending" {
		t.Fatal("pending origin was hidden or omitted from the comparison identity")
	}

	carried["origin"].(map[string]any)["objective_sha256"] = strings.Repeat("b", 64)
	runScanCompare(t, req, 1, "cross-side run identity conflict is invalid")
}

func TestScanComparisonDualBindingHolds(t *testing.T) {
	before := scanFixtureBinding(t, "before")
	after := scanFixtureBinding(t, "after")
	before["findings_sha256"] = strings.Repeat("e", 64)
	after["tree"] = strings.Repeat("f", 40)
	req := map[string]any{"schema": comparisonSchema, "before": before, "after": after}
	result := runScanCompare(t, req, 2, "both invalid pins must emit just a sorted binding diagnostic")
	holds := result["holds"].([]any)
	if len(result) != 4 || len(holds) != 2 {
		t.Fatalf("unexpected diagnostic shape: %v", result)
	}
	for n, want := range [][2]string{{"after", "unbound_tree"}, {"before", "pin_mismatch"}} {
		hold := holds[n].(map[string]any)
		if hold["subject"] != want[0] || hold["reason"] != want[1] {
			t.Fatalf("hold %d got %v, want %v", n, hold, want)
		}
	}
}
