package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The page says what a project runs on today and which schedule has the dates, never which line to move to
// or what stops the move.
func TestRuntimeLinesSayWhatIs(t *testing.T) {
	rt := &model.CandidateRuntimeSummary{Runtime: "node", Current: "22.0.0", CurrentStatus: "ending", CurrentEOL: "2027-04-30", Recommended: "24.x", RecommendedEOL: "2028-04-30",
		Evaluated: "24.x", RecommendedReason: "enough_support", ImpactUnavailable: true, Schedule: "node-schedule", Limits: []string{"no_lockfile"},
		Blockers: []model.CandidateRuntimeImpact{{Package: "zz-a", Version: "1.0.0", Requires: "<24"}}}
	lines := strings.Join(runtimeLines(rt), "\n")
	for _, fact := range []string{"22.0.0", "2027-04-30", "node-schedule"} {
		if !strings.Contains(lines, fact) {
			t.Errorf("no %q in %s", fact, lines)
		}
	}
	for _, advice := range []string{"24.x", "2028-04-30", "enough_support", "zz-a", "excludes", "impact"} {
		if strings.Contains(lines, advice) {
			t.Errorf("%q in %s", advice, lines)
		}
	}
}
