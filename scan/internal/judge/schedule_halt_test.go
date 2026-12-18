package judge

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const haltAfter401 = "judge limit: stopped after decision model account or credentials rejected (judge HTTP 401)"

// TestScheduleHaltNamesTheHaltNotTheLimit: a run with no request limit whose
// first answer is malformed and whose second request is rejected by the
// account. The member of the first group was never sent, because the scan
// halted before the wave that would have sent it. It names the halt, not a
// request limit, and the report has no limited-run notice.
func TestScheduleHaltNamesTheHaltNotTheLimit(t *testing.T) {
	for _, n := range []int{1, 4} {
		t.Run(fmt.Sprintf("N=%d", n), func(t *testing.T) {
			sc := scheduleScenario{name: "halt_without_limit", groups: 2, members: 2, limit: math.MaxInt32, limits: &Limits{},
				malformed: func(k int) bool { return k == 1 }, status: failOrdinal(2, http.StatusUnauthorized)}
			stub := &scheduleStub{}
			c, r, opts := prepareScheduleScenario(t, sc, stub, n)
			rec := NewAccounting(c, false, 0)
			c.AssessScheduled(WithAccounting(context.Background(), rec), r, opts)
			if stub.count() != 2 {
				t.Fatalf("requests=%d, want 2", stub.count())
			}
			unsent := 0
			for _, u := range r.Uses {
				a := u.Assessment
				if a.Reason == analysis.JudgeRequestLimitReason {
					t.Fatalf("%s: a run without a request limit names the limit: %+v", u.ID, a)
				}
				if a.Status == "not_run" {
					if a.Reason != haltAfter401 {
						t.Fatalf("%s: unsent record reason %q, want the halt", u.ID, a.Reason)
					}
					unsent++
				}
			}
			// Two leaders were sent; both members of the two groups were not.
			if unsent != 2 {
				t.Fatalf("unsent=%d, want 2: %+v", unsent, r.Uses)
			}
			if analysis.CountJudgeRequestLimited(r) != 0 || analysis.LimitedRunNotice(r) != "" {
				t.Fatalf("limited-run notice %q", analysis.LimitedRunNotice(r))
			}
			judgment := rec.Snapshot(r)
			for _, u := range judgment.Uses {
				if u.Gate != nil && u.Gate.Code == "request_cap" {
					t.Fatalf("%s carries a request_cap gate after a halt", u.UseID)
				}
				if u.Outcome == "not_run" && (u.Reason == nil || *u.Reason != "judge_stopped") {
					t.Fatalf("%s: not_run without judge_stopped: %+v", u.UseID, u)
				}
			}
		})
	}
}

// TestScheduleCapBeforeHaltKeepsTheLimit: with a binding request limit that
// every leader's slot uses up, the member of the first group found no
// unassigned slot, so the cap stopped it before the halt: it keeps the
// request-limit reason. The records after the halting request name the halt.
func TestScheduleCapBeforeHaltKeepsTheLimit(t *testing.T) {
	sc := scheduleScenario{name: "cap_then_halt", groups: 3, members: 2, limit: 3, limits: &Limits{},
		malformed: func(k int) bool { return k == 1 }, status: failOrdinal(2, http.StatusUnauthorized)}
	stub := &scheduleStub{}
	c, r, opts := prepareScheduleScenario(t, sc, stub, 1)
	c.AssessScheduled(context.Background(), r, opts)
	// Priority order is report order: group g holds uses 2g and 2g+1.
	want := []string{"", analysis.JudgeRequestLimitReason, "judge HTTP 401", haltAfter401, haltAfter401, haltAfter401}
	for k, u := range r.Uses {
		if k == 0 {
			if u.Assessment.Status != "failed" {
				t.Fatalf("use 0: %+v", u.Assessment)
			}
			continue
		}
		if u.Assessment.Reason != want[k] {
			t.Fatalf("use %d: reason %q, want %q", k, u.Assessment.Reason, want[k])
		}
	}
}
