package workflow

import (
	"encoding/json"
	"strings"
	"testing"
)

func comparisonFixture(t *testing.T) (CompareRequest, map[string]any, string) {
	t.Helper()
	p := CompareRequest{BeforeID: "s-" + testDigest("before"), AfterID: "s-" + testDigest("after"),
		ObjectiveID: "o-" + testDigest("objective"), Targets: []string{"row-target"}}
	rowID := "r-" + testDigest("row")
	rows, err := json.Marshal(map[string]any{"schema": comparisonSchema, "id": rowID,
		"kind": "advisory", "outcome": "cleared", "association": "objective", "objective_keys": []string{"row-target"}})
	if err != nil {
		t.Fatal(err)
	}
	detail := string(rows) + "\n"
	summary := map[string]any{"schema": comparisonSchema, "kind": "summary", "algorithm": "audit-compare-1",
		"before_id": p.BeforeID, "after_id": p.AfterID, "objective_id": p.ObjectiveID, "comparison_id": "x-" + testDigest("comparison"),
		"status": "complete", "binding": map[string]string{"status": "bound"},
		"detail_sha256": hash([]byte(detail)), "detail_count": 1,
		"counts": map[string]any{"advisory_transitions": map[string]any{"whole": map[string]int{"new": 0, "cleared": 1, "remaining": 0, "inconclusive": 0}}},
		"objective_result": map[string]any{"kind": "bounded", "result": "met_in_compared_state", "regressions": 0,
			"targets": []map[string]string{{"key": "row-target", "row_id": rowID, "outcome": "cleared"}}},
	}
	return p, summary, detail
}

func TestQualifiedDependencyComparison(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*CompareRequest, map[string]any, *string)
		want   string
	}{
		{"exact", func(*CompareRequest, map[string]any, *string) {}, ""},
		{"same totals wrong target", func(p *CompareRequest, _ map[string]any, _ *string) { p.Targets[0] = "unrelated" }, "target"},
		{"corrupt detail", func(_ *CompareRequest, _ map[string]any, r *string) {
			*r = strings.Replace(*r, "cleared", "remaining", 1)
		}, "detail"},
		{"moved tree", func(p *CompareRequest, _ map[string]any, _ *string) { p.AfterID = "s-" + testDigest("other") }, "identity"},
		{"unqualified coverage", func(_ *CompareRequest, s map[string]any, _ *string) { s["status"] = "partial" }, "coverage"},
		{"detector false zero", func(_ *CompareRequest, s map[string]any, _ *string) {
			s["counts"] = map[string]any{"advisory_transitions": map[string]any{"whole": map[string]int{"cleared": 1, "remaining": 0, "inconclusive": 0}}}
		}, "regression"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, summary, detail := comparisonFixture(t)
			tt.change(&p, summary, &detail)
			head, _ := json.Marshal(summary)
			receipt, err := qualifyComparison(p, []byte(string(head)+"\n"+detail))
			if tt.want != "" {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("got %v, want %s", err, tt.want)
				}
			} else if err != nil || receipt.Comparison == "" || receipt.Evidence == "" {
				t.Fatalf("expected verified comparison: %v %+v", err, receipt)
			}
		})
	}
}

func TestQualifiedComparisonWithSeveralConsistentRows(t *testing.T) {
	p, summary, detail := comparisonFixture(t)
	rowID := "r-" + testDigest("row")
	detail += strings.Replace(detail, rowID, "r-"+testDigest("additional"), 1)
	summary["detail_count"] = 2
	summary["detail_sha256"] = hash([]byte(detail))
	summary["counts"] = map[string]any{"advisory_transitions": map[string]any{"whole": map[string]int{"cleared": 2, "remaining": 0, "new": 0, "inconclusive": 0}}}
	header, _ := json.Marshal(summary)
	if _, err := qualifyComparison(p, []byte(string(header)+"\n"+detail)); err != nil {
		t.Fatal(err)
	}
}
