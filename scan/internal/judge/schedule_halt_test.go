package judge

import (
	"context"
	"math"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Expected outcomes of one record in the stop-cause table.
const (
	wantFailed   = "failed"   // sent; the answer was malformed
	wantRejected = "rejected" // sent; HTTP 401 stopped the scan
	wantStopped  = "stopped"  // not sent: the scan had stopped
	wantLimit    = "limit"    // not sent: no free use slot
	wantCanceled = "canceled" // not sent: the context had ended
	wantTPM      = "tpm"      // never sendable: its TPM reservation can never fit
	wantAny      = ""         // not checked (an observation record)
)

// TestScheduleStopCause pins the one rule for a record that was not sent:
// whatever stopped its group's sending at the moment its next member would
// have been sent names it. A stopped scan (or an ended context) comes first;
// otherwise a member that finds no free use slot gets the request-limit
// reason. A record the plan refused before HTTP keeps its own refusal. Priority
// order decides nothing. Records are in priority order: group g holds the next
// members uses g*members to g*members+members-1.
func TestScheduleStopCause(t *testing.T) {
	malformed := func(through int) func(int) bool { return func(k int) bool { return k <= through } }
	for _, tc := range []struct {
		name            string
		groups, members int
		limit           int
		malformed       func(int) bool
		reject          int // request ordinal answered HTTP 401; 0 for none
		cancelAt        int // request ordinal during which the context ends; 0 for none
		requests        int
		want            []string
		tpm             int64 // estimated input tokens per minute; 0 for none
		claims, reverse bool  // add the family claims; reverse report order
	}{
		{"no limit: halt in the first wave", 2, 2, math.MaxInt32, malformed(1), 2, 0, 2,
			[]string{wantFailed, wantStopped, wantRejected, wantStopped}, 0, false, false},
		{"limit 2: the plan left group 2 without a slot before the halt", 3, 2, 2, malformed(1), 2, 0, 2,
			[]string{wantFailed, wantStopped, wantRejected, wantStopped, wantLimit, wantLimit}, 0, false, false},
		{"limit 3: every leader had a slot; the halt stopped every group", 3, 2, 3, malformed(1), 2, 0, 2,
			[]string{wantFailed, wantStopped, wantRejected, wantStopped, wantStopped, wantStopped}, 0, false, false},
		{"limit 4: a slot was free when the halt stopped every group", 3, 2, 4, malformed(2), 3, 0, 3,
			[]string{wantFailed, wantStopped, wantFailed, wantStopped, wantRejected, wantStopped}, 0, false, false},
		{"no limit: halt in the second wave", 2, 3, math.MaxInt32, malformed(3), 4, 0, 4,
			[]string{wantFailed, wantFailed, wantStopped, wantFailed, wantRejected, wantStopped}, 0, false, false},
		{"limit 4: the cap stopped two groups before a second-wave halt", 3, 2, 4, malformed(3), 4, 0, 4,
			[]string{wantFailed, wantRejected, wantFailed, wantLimit, wantFailed, wantLimit}, 0, false, false},
		{"no limit: the context ends during the first request", 2, 2, math.MaxInt32, nil, 0, 1, 1,
			[]string{wantFailed, wantCanceled, wantCanceled, wantCanceled}, 0, false, false},
		// The two SQL records are over the TPM reservation and ranked after the
		// request that stops the scan: they keep the TPM refusal, as the
		// manifest's request_preflight gate says.
		{"no limit: TPM-refused records ranked after the stop keep their refusal", 2, 1, math.MaxInt32, nil, 1, 0, 1,
			[]string{wantRejected, wantAny, wantStopped, wantAny, wantTPM, wantTPM}, 5000, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sc := scheduleScenario{name: "stop_cause", groups: tc.groups, members: tc.members, limit: tc.limit, limits: &Limits{TPM: tc.tpm}, malformed: tc.malformed, claims: tc.claims}
			if tc.reject > 0 {
				sc.status = failOrdinal(tc.reject, http.StatusUnauthorized)
			}
			stub := &scheduleStub{}
			c, r, opts := prepareScheduleScenario(t, sc, stub, 1)
			if tc.reverse {
				slices.Reverse(r.Uses)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancelAt > 0 {
				stub.before = func(k int, _ []byte) {
					if k == tc.cancelAt {
						cancel()
					}
				}
				// An answer could still arrive before the client sees the end.
				stub.hold = func(k int) bool { return k == tc.cancelAt }
			}
			rec := NewAccounting(c, false, 0)
			c.AssessScheduled(WithAccounting(ctx, rec), r, opts)
			if stub.count() != tc.requests {
				t.Fatalf("requests=%d, want %d", stub.count(), tc.requests)
			}
			limited, refused := 0, 0
			for k, u := range r.Uses {
				if tc.want[k] == wantTPM {
					refused++
				}
				if got := stopCauseOutcome(u.Assessment); tc.want[k] != wantAny && got != tc.want[k] {
					t.Fatalf("use %d: %s (%s %q), want %s", k, got, u.Assessment.Status, u.Assessment.Reason, tc.want[k])
				}
				if tc.want[k] == wantLimit {
					limited++
				}
			}
			if analysis.CountJudgeRequestLimited(r) != limited {
				t.Fatalf("limit reasons=%d, want %d", analysis.CountJudgeRequestLimited(r), limited)
			}
			// The manifest agrees: one request_cap gate per limit reason, with
			// fewer available slots than required and no more than the limit.
			gates, preflight := 0, 0
			for _, u := range rec.Snapshot(r).Uses {
				if g := u.Gate; g != nil && g.Code == "request_preflight" && g.Basis != nil && *g.Basis == "tpm" {
					preflight++
				}
				if g := u.Gate; g != nil && g.Code == "request_cap" {
					gates++
					if *g.Available >= *g.Required || *g.Available < 0 || *g.Available > int64(tc.limit) {
						t.Fatalf("%s: gate available %d required %d", u.UseID, *g.Available, *g.Required)
					}
				}
				if u.Outcome == "not_run" && tc.reject > 0 && (u.Reason == nil || *u.Reason != "judge_stopped") {
					t.Fatalf("%s: not_run in a stopped scan without judge_stopped: %+v", u.UseID, u)
				}
			}
			if gates != limited || preflight != refused {
				t.Fatalf("request_cap gates=%d, want %d; tpm preflight gates=%d, want %d", gates, limited, preflight, refused)
			}
		})
	}
}

func stopCauseOutcome(a analysis.Assessment) string {
	switch {
	case a.Status == "failed" && a.Reason == "judge HTTP 401":
		return wantRejected
	case a.Status == "failed":
		return wantFailed
	case a.Status == "not_run" && a.Reason == stoppedReason("decision model account or credentials rejected (judge HTTP 401)"):
		return wantStopped
	case a.Status == "not_run" && a.Reason == analysis.JudgeRequestLimitReason:
		return wantLimit
	case a.Status == "not_run" && strings.HasPrefix(a.Reason, limiterRefusalPrefix+"pacing canceled"):
		return wantCanceled
	case a.Status == "not_run" && a.Reason == errTPMPreflight.Error():
		return wantTPM
	}
	return a.Status + ": " + a.Reason
}

// TestScheduleHaltNamesTheHaltNotTheLimit: with four workers, the halt of a
// run without a request limit still names every unsent record by the stop,
// whichever leader received the malformed answer, and the report has no
// limited-run notice.
func TestScheduleHaltNamesTheHaltNotTheLimit(t *testing.T) {
	sc := scheduleScenario{name: "halt_without_limit", groups: 2, members: 2, limit: math.MaxInt32, limits: &Limits{},
		malformed: func(k int) bool { return k == 1 }, status: failOrdinal(2, http.StatusUnauthorized)}
	stub := &scheduleStub{}
	c, r, opts := prepareScheduleScenario(t, sc, stub, 4)
	c.AssessScheduled(context.Background(), r, opts)
	unsent := 0
	for _, u := range r.Uses {
		switch stopCauseOutcome(u.Assessment) {
		case wantStopped:
			unsent++
		case wantFailed, wantRejected:
		default:
			t.Fatalf("%s: %+v", u.ID, u.Assessment)
		}
	}
	if stub.count() != 2 || unsent != 2 || analysis.LimitedRunNotice(r) != "" {
		t.Fatalf("requests=%d unsent=%d notice %q", stub.count(), unsent, analysis.LimitedRunNotice(r))
	}
}
