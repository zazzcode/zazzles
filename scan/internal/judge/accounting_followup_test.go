package judge

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func testAccountingForgedPrimary(t *testing.T, j analysis.Judgment, r *analysis.AnalysisReport) {
	t.Helper()
	followed := r.Uses[0].ID
	for _, state := range []string{"no transport", "all failed", "sixth sent"} {
		t.Run(state, func(t *testing.T) {
			bad := j
			bad.Uses = slices.Clone(j.Uses)
			index := slices.IndexFunc(bad.Uses, func(row analysis.JudgmentUse) bool { return row.UseID == followed })
			row := &bad.Uses[index]
			i := slices.IndexFunc(j.Attempts, func(a analysis.JudgmentAttempt) bool {
				return a.UseID != nil && *a.UseID == followed && a.Phase == "assessment"
			})
			old := j.Attempts[i]
			bad.Attempts = slices.Delete(slices.Clone(j.Attempts), i, i+1)
			row.PrimaryPathGroups = []analysis.JudgmentPathGroup{{Group: 0, Status: "not_run"}, {Group: 1, Status: "not_run"}}
			row.PrimaryRequestSHA256 = accountingString(groupDigest(nil))
			if state == "all failed" || state == "sixth sent" {
				old.Phase = "split"
				groupState := "failed"
				if state == "sixth sent" {
					row.PrimaryPathGroups = append(row.PrimaryPathGroups,
						analysis.JudgmentPathGroup{Group: 2, Status: "not_run"},
						analysis.JudgmentPathGroup{Group: 3, Status: "not_run"},
						analysis.JudgmentPathGroup{Group: 4, Status: "not_run"},
						analysis.JudgmentPathGroup{Group: 5, Status: "not_run"})
					old.RequestIndex = 5
					groupState = "completed"
				}
				row.PrimaryPathGroups[old.RequestIndex] = analysis.JudgmentPathGroup{
					Group: old.RequestIndex, Status: groupState, RequestSHA256: &old.RequestSHA256,
				}
				row.PrimaryRequestSHA256 = accountingString(groupDigest([]string{old.RequestSHA256}))
				bad.Attempts = append(bad.Attempts, old)
				slices.SortFunc(bad.Attempts, analysis.CompareJudgmentAttempts)
			}
			bad.Counts = analysis.CountJudgment(bad.Uses, bad.Attempts)
			if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
				t.Errorf("reader accepted %s for a primary that led to a follow-up", state)
			}
		})
	}
}

func testAccountingDuplicateFamilies(t *testing.T) {
	for _, tt := range []struct {
		name       string
		only, skip []string
		skipped    bool
	}{
		{name: "included", only: []string{"sql", "sql"}, skip: []string{"logging", "logging"}},
		{name: "excluded by only", only: []string{"logging", "logging"}, skipped: true},
		{name: "skip overrides only", only: []string{"sql", "sql"}, skip: []string{"sql", "sql"}, skipped: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := scheduleSQLReport(t, 1, 1)
			r.OnlyFamilies, r.SkippedFamilies = tt.only, tt.skip
			disabled := verifyAccounting(t, NewAccounting(nil, false, 0), r, 0)
			if disabled.Counts.NotRun != 1 {
				t.Fatalf("disabled use accounting: %+v", disabled.Counts)
			}

			c, physical := accountingStub(t, func(_ int64, data []byte) (int, []byte) {
				return http.StatusOK, accountingSQLAnswers(t, data)
			})
			rec := NewAccounting(c, false, 0)
			c.AssessScheduled(WithAccounting(context.Background(), rec), r,
				ScheduleOptions{Limit: 1, SkippedFamilies: tt.skip, OnlyFamilies: tt.only})
			j := verifyAccounting(t, rec, r, physical.Load())
			if (j.Counts.Skipped == 1) != tt.skipped || (j.Counts.AssessmentRequests == 1) == tt.skipped {
				t.Fatalf("duplicate family selection accounting: %+v", j.Counts)
			}
		})
	}
}
