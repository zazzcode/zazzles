package report

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Rule C3: an unreadable lockfile reports unavailable impact, never "No locked package excludes".
func TestRuntimeLinesImpactUnavailable(t *testing.T) {
	rt := &model.CandidateRuntimeSummary{Runtime: "node", Current: "22.0.0", Recommended: "24.x", Evaluated: "24.x", ImpactUnavailable: true}
	lines := runtimeLines(rt)
	if !slices.Contains(lines, "Runtime impact could not be read from the lockfile") {
		t.Fatalf("lines: %v", lines)
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "No locked package") {
			t.Fatalf("unavailable impact reported as none: %v", lines)
		}
	}
	rt.ImpactUnavailable = false
	if !slices.Contains(runtimeLines(rt), "No locked package excludes node 24.x") {
		t.Fatalf("lines: %v", runtimeLines(rt))
	}
}
