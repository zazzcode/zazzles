package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

type accountingTransport func(*http.Request) (*http.Response, error)

func (f accountingTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func testAccountingStop(t *testing.T) {
	use := selectedSQLUse(t)
	report := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{use}}
	client, err := New("openai", "fixture-model", "offline-stub")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.SetLimits(Limits{}); err != nil {
		t.Fatal(err)
	}
	var physical atomic.Int64
	client.UseEndpoint("http://offline.invalid", &http.Client{Transport: accountingTransport(func(*http.Request) (*http.Response, error) {
		physical.Add(1)
		return &http.Response{StatusCode: http.StatusUnauthorized, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})})
	rec := NewAccounting(client, false, 0)
	failed := client.AssessScheduled(WithAccounting(context.Background(), rec), report, ScheduleOptions{Limit: 1})
	if !failed || physical.Load() != 1 || report.Uses[0].Assessment.Status != "failed" {
		t.Fatalf("counting fixture did not execute the stopped assessment: failed=%t, attempts=%d, status=%s",
			failed, physical.Load(), report.Uses[0].Assessment.Status)
	}
	if got := len(rec.Snapshot(report).Attempts); int64(got) != physical.Load() {
		t.Fatalf("recorded physical attempts = %d, counting transport = %d", got, physical.Load())
	}
}

func TestJudgmentAccounting(t *testing.T) {
	t.Run("account stop", testAccountingStop)
	t.Run("disabled and family exclusion", testAccountingDisabled)
	t.Run("duplicate family selection", testAccountingDuplicateFamilies)
	t.Run("TPM prevents admission", testAccountingTPM)
	t.Run("request cap and completed equivalence reuse", testAccountingCap)
	t.Run("failed leader cannot supply reuse", testAccountingFailedLeader)
	t.Run("retry and request parity", testAccountingParity)
	t.Run("configured model versus returned alias", testAccountingReturnedAlias)
	t.Run("follow-up and discovery", testAccountingFollowUpAndDiscovery)
	t.Run("failed follow-up provenance", testAccountingFailedFollowUp)
	t.Run("split path requests", testAccountingSplit)
	t.Run("split follow-up provenance", testAccountingSplitFollowUp)
	t.Run("cancellation reconciles physical attempts", testAccountingCanceled)
}

func accountingStub(t *testing.T, respond func(int64, []byte) (int, []byte)) (*Client, *atomic.Int64) {
	t.Helper()
	c, err := New("openai", "fixture-model", "offline-stub")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SetLimits(Limits{}); err != nil {
		t.Fatal(err)
	}
	var physical atomic.Int64
	c.UseEndpoint("http://offline.invalid", &http.Client{Transport: accountingTransport(func(req *http.Request) (*http.Response, error) {
		n := physical.Add(1)
		data, err := io.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			return nil, err
		}
		status, body := respond(n, data)
		return &http.Response{StatusCode: status, Header: http.Header{"Retry-After": {"0"}}, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})})
	return c, &physical
}

func accountingChoices(t *testing.T, data []byte, selectChoice func(string, []map[string]string) string) []byte {
	t.Helper()
	var request struct {
		Questions []struct {
			Name    string              `json:"name"`
			Choices []map[string]string `json:"choices"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(data, &request); err != nil {
		t.Error(err)
		return nil
	}
	answers := []map[string]string{}
	for _, q := range request.Questions {
		choice := selectChoice(q.Name, q.Choices)
		if choice == "" && len(q.Choices) > 0 {
			choice = q.Choices[0]["value"]
		}
		answers = append(answers, map[string]string{"name": q.Name, "type": "choice", "choice": choice})
	}
	payload, err := json.Marshal(map[string]any{"model": "fixture-model", "answers": answers, "usage": map[string]int{"input_tokens": 11, "output_tokens": 3}})
	if err != nil {
		t.Error(err)
	}
	return payload
}

func accountingSQLAnswers(t *testing.T, data []byte) []byte {
	t.Helper()
	return accountingChoices(t, data, func(name string, _ []map[string]string) string { return scheduleAnswers[name] })
}

func verifyAccounting(t *testing.T, rec *Accounting, r *analysis.AnalysisReport, physical int64) analysis.Judgment {
	t.Helper()
	j := rec.Snapshot(r)
	if err := analysis.ValidateJudgment(&j, r, analysispacks.FamilySlugForKind); err != nil {
		t.Fatalf("invalid accounting: %v", err)
	}
	if int64(j.Counts.TransportAttempts) != physical {
		t.Fatalf("ledger attempts %d differ from the stub's %d", j.Counts.TransportAttempts, physical)
	}
	return j
}

func testAccountingDisabled(t *testing.T) {
	r := scheduleSQLReport(t, 1, 2)
	j := verifyAccounting(t, NewAccounting(nil, false, 0), r, 0)
	if j.Stop.State != "disabled" || j.Counts.NotRun != 2 || j.Provider != nil {
		t.Fatalf("disabled accounting: %+v", j.Counts)
	}
	bad := j
	bad.Discovery = analysis.JudgmentDiscovery{Enabled: true, Limit: 1}
	bad.Caps.Concurrency = 1
	if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
		t.Error("reader accepted impossible disabled-judge configuration")
	}
	c, physical := accountingStub(t, func(_ int64, data []byte) (int, []byte) {
		return http.StatusOK, accountingSQLAnswers(t, data)
	})
	rec := NewAccounting(c, false, 0)
	c.AssessScheduled(WithAccounting(context.Background(), rec), r, ScheduleOptions{Limit: 2, SkippedFamilies: []string{"sql"}})
	j = verifyAccounting(t, rec, r, physical.Load())
	if j.Counts.Skipped != 2 || j.Counts.TransportAttempts != 0 || j.Uses[0].Reason == nil || *j.Uses[0].Reason != "family_filter" {
		t.Fatalf("filter accounting: %+v", j.Counts)
	}

	bad = j
	bad.Uses = slices.Clone(j.Uses)
	bad.Uses[0].Reason = accountingString("request_cap")
	if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
		t.Error("reader accepted family exclusion relabeled as cap")
	}
	bad.Uses[0].Outcome, bad.Uses[0].Reason = "not_run", accountingString("judge_stopped")
	bad.Counts = analysis.CountJudgment(bad.Uses, bad.Attempts)
	if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
		t.Error("reader accepted stopped-use outcome in a finished run")
	}
}

func testAccountingTPM(t *testing.T) {
	r := scheduleSQLReport(t, 1, 1)
	c, physical := accountingStub(t, func(_ int64, _ []byte) (int, []byte) { return http.StatusBadRequest, nil })
	if err := c.SetLimits(Limits{TPM: 1}); err != nil {
		t.Fatal(err)
	}
	rec := NewAccounting(c, false, 0)
	c.AssessScheduled(WithAccounting(context.Background(), rec), r, ScheduleOptions{Limit: 1})
	j := verifyAccounting(t, rec, r, physical.Load())
	if j.Counts.TransportAttempts != 0 || j.Counts.Skipped != 1 || j.Uses[0].Reason == nil ||
		*j.Uses[0].Reason != "request_preflight" || j.Stop.State != "finished" {
		t.Fatalf("TPM-refused request was not recorded as unattempted preflight skip: %+v", j.Counts)
	}
	bad := j
	bad.Uses = slices.Clone(j.Uses)
	gate := *bad.Uses[0].Gate
	gate.Code = "evidence_gate"
	bad.Uses[0].Reason, bad.Uses[0].Gate = &gate.Code, &gate
	if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
		t.Fatal("reader accepted TPM refusal relabeled as a generic evidence gate")
	}
}

func testAccountingCap(t *testing.T) {
	r := scheduleSQLReport(t, 2, 2)
	c, physical := accountingStub(t, func(_ int64, data []byte) (int, []byte) {
		return http.StatusOK, accountingSQLAnswers(t, data)
	})
	rec := NewAccounting(c, false, 0)
	c.AssessScheduled(WithAccounting(context.Background(), rec), r, ScheduleOptions{Limit: 1})
	j := verifyAccounting(t, rec, r, physical.Load())
	if j.Counts.Completed != 1 || j.Counts.Reused != 1 || j.Counts.Skipped != 2 || j.Counts.AssessmentRequests != 1 {
		t.Fatalf("cap and reuse accounting: %+v", j.Counts)
	}
	bad := j
	bad.Uses = slices.Clone(j.Uses)
	for i := range bad.Uses {
		if bad.Uses[i].Outcome == "skipped" {
			bad.Uses[i].Reason = accountingString("family_filter")
			if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
				t.Error("reader accepted request cap relabeled as family exclusion")
			}
			break
		}
	}
	for i, row := range j.Uses {
		if row.Outcome == "reused" {
			if row.ReusedFrom == nil || row.OriginRequestSHA256 == nil {
				t.Fatal("reused row lacks original identity and digest")
			}
			j.Uses[i].ReusedFrom = &row.UseID
			if err := analysis.ValidateJudgment(&j, r, analysispacks.FamilySlugForKind); err == nil {
				t.Fatal("reader accepted forged reuse origin")
			}
		}
	}
}

func testAccountingFailedLeader(t *testing.T) {
	r := scheduleSQLReport(t, 1, 3)
	c, physical := accountingStub(t, func(n int64, data []byte) (int, []byte) {
		if n == 1 {
			return http.StatusBadRequest, nil
		}
		return http.StatusOK, accountingSQLAnswers(t, data)
	})
	rec := NewAccounting(c, false, 0)
	c.AssessScheduled(WithAccounting(context.Background(), rec), r, ScheduleOptions{Limit: 2})
	j := verifyAccounting(t, rec, r, physical.Load())
	if j.Counts.Failed != 1 || j.Counts.Completed != 1 || j.Counts.Reused != 1 || j.Counts.AttemptedUses != 2 {
		t.Fatalf("leader accounting: %+v", j.Counts)
	}
}

func testAccountingParity(t *testing.T) {
	run := func(concurrency int, recording bool) (*analysis.AnalysisReport, map[string]string, analysis.Judgment) {
		r := scheduleSQLReport(t, 3, 2)
		c, physical := accountingStub(t, func(n int64, data []byte) (int, []byte) {
			if n == 1 {
				return http.StatusServiceUnavailable, nil
			}
			return http.StatusOK, accountingSQLAnswers(t, data)
		})
		rec := NewAccounting(c, false, 0)
		ctx := context.Background()
		if recording {
			ctx = WithAccounting(ctx, rec)
		}
		digests := map[string]string{}
		if c.AssessScheduled(ctx, r, ScheduleOptions{Limit: 3, Concurrency: concurrency, SaveTrace: func(id string, trace DecisionTrace) error {
			digests[id] = trace.RequestDigest
			return nil
		}}) {
			t.Fatal("temporary provider response prevented completion")
		}
		if !recording {
			return r, digests, analysis.Judgment{}
		}
		j := verifyAccounting(t, rec, r, physical.Load())
		if j.Counts.Retries != 1 || j.Counts.TransportAttempts != 4 || j.Counts.AssessmentRequests != 3 {
			t.Fatalf("retry accounting: %+v", j.Counts)
		}
		return r, digests, j
	}
	off, offDigests, _ := run(1, false)
	on, onDigests, serial := run(1, true)
	concurrent, concurrentDigests, parallel := run(3, true)
	if !reflect.DeepEqual(off, on) || !reflect.DeepEqual(on, concurrent) ||
		!reflect.DeepEqual(offDigests, onDigests) || !reflect.DeepEqual(onDigests, concurrentDigests) ||
		!reflect.DeepEqual(serial.Uses, parallel.Uses) || serial.Counts != parallel.Counts {
		t.Fatal("telemetry or concurrency changed recorded assessments, request digests or logical outcomes")
	}
	bad := parallel
	bad.Provider = accountingString("jev")
	if err := analysis.ValidateJudgment(&bad, concurrent, analysispacks.FamilySlugForKind); err == nil {
		t.Error("reader accepted provider swapped against saved completed assessments")
	}
	bad = parallel
	bad.Model = accountingString("other-model")
	if err := analysis.ValidateJudgment(&bad, concurrent, analysispacks.FamilySlugForKind); err == nil {
		t.Error("reader accepted configured model replaced after dispatch")
	}
	bad = parallel
	bad.Counts.TransportAttempts++
	if err := analysis.ValidateJudgment(&bad, concurrent, analysispacks.FamilySlugForKind); err == nil {
		t.Fatal("reader accepted forged attempt count")
	}
	bad = parallel
	bad.Attempts = append([]analysis.JudgmentAttempt{}, parallel.Attempts...)
	bad.Attempts[0].RequestSHA256 = strings.Repeat("f", 64)
	if err := analysis.ValidateJudgment(&bad, concurrent, analysispacks.FamilySlugForKind); err == nil {
		t.Fatal("reader accepted incorrect assessment request digest")
	}
	bad = parallel
	bad.Attempts = []analysis.JudgmentAttempt{}
	bad.Counts = analysis.CountJudgment(bad.Uses, bad.Attempts)
	if err := analysis.ValidateJudgment(&bad, concurrent, analysispacks.FamilySlugForKind); err == nil {
		t.Fatal("reader accepted completed judgments without their transport evidence")
	}
}

func testAccountingReturnedAlias(t *testing.T) {
	for _, tc := range []struct{ name, configured, returned string }{
		{"safe returned alias", "fixture-model", "canonical-model:2026"},
		{"unsafe returned alias", "fixture-model", "https://offline.invalid/returned-private-value"},
		{"unsafe configured alias", "https://offline.invalid/configured-private-value", "fixture-model"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := scheduleSQLReport(t, 1, 1)
			c, physical := accountingStub(t, func(_ int64, data []byte) (int, []byte) {
				output := accountingSQLAnswers(t, data)
				return http.StatusOK, bytes.Replace(output, []byte(`"fixture-model"`), []byte(`"`+tc.returned+`"`), 1)
			})
			c.model = tc.configured
			rec := NewAccounting(c, false, 0)
			c.AssessScheduled(WithAccounting(context.Background(), rec), r, ScheduleOptions{Limit: 1})
			j := verifyAccounting(t, rec, r, physical.Load())
			if j.Counts.Completed != 1 || r.Uses[0].Assessment.Model != tc.returned {
				t.Fatal("the saved provider alias was changed")
			}
			if analysis.SafeInputLabel(tc.configured, 256) {
				if j.Model == nil || j.Attempts[0].RequestedModel == nil || *j.Model != tc.configured ||
					*j.Attempts[0].RequestedModel != tc.configured {
					t.Fatal("request identity did not retain the configured model")
				}
			} else if j.Model != nil || j.Attempts[0].RequestedModel != nil || !slices.Contains(j.Reasons, "model_unrecorded") {
				t.Fatal("unsafe configured model did not remain redacted")
			}
			wire, err := json.Marshal(j)
			if err != nil || bytes.Contains(wire, []byte("private-value")) {
				t.Fatal("private alias reached the judgment receipt")
			}
		})
	}
}

func followUpAccountingAnswers(t *testing.T, data []byte) []byte {
	t.Helper()
	return accountingChoices(t, data, func(name string, choices []map[string]string) string {
		switch name {
		case "route_binding":
			return "route"
		case "path_traversal":
			return "unknown"
		case "containment_control":
			return "none"
		case "protection_coverage":
			return "incomplete"
		case neededQuestion:
			for _, ch := range choices {
				if strings.Contains(ch["value"], "helper") || strings.Contains(ch["value"], "missing") {
					return ch["value"]
				}
			}
		}
		if strings.HasPrefix(name, resolvePrefix) {
			return citeNone
		}
		return ""
	})
}

func testAccountingFollowUpAndDiscovery(t *testing.T) {
	r := followUpReport(t, "helper1", "missing_a", "missing_b", "missing_c")
	c, physical := accountingStub(t, func(_ int64, data []byte) (int, []byte) {
		return http.StatusOK, followUpAccountingAnswers(t, data)
	})
	rec := NewAccounting(c, true, 2)
	ctx := WithAccounting(context.Background(), rec)
	ev := analysis.Evidence{SHA256: strings.Repeat("a", 64)}
	for i, id := range []string{"first-proposal", "second-proposal"} {
		p, _ := c.DiscoverTrace(WithDiscoveryAttempt(ctx, i), analysis.DiscoveryProposal{ID: id, Registration: ev, Handler: ev})
		r.Discovery = append(r.Discovery, p)
	}
	c.AssessScheduled(ctx, r, ScheduleOptions{Limit: 100, Concurrency: 2})
	j := verifyAccounting(t, rec, r, physical.Load())
	if j.Counts.FollowUpAttempts != 1 || j.Counts.DiscoveryAttempts != 2 || j.Counts.AssessmentAttempts != 4 ||
		j.Counts.TransportAttempts != 7 || j.Counts.AttemptedUses != 4 {
		t.Fatalf("follow-up or discovery accounting: %+v", j.Counts)
	}
	forgedShare := j
	forgedShare.Caps.FollowUpPercent = 0
	if err := analysis.ValidateJudgment(&forgedShare, r, analysispacks.FamilySlugForKind); err == nil {
		t.Error("reader accepted a dispatched follow-up under a zero-share cap")
	}
	forgedBase := j
	forgedBase.FollowUpBaseRequests = 100
	if err := analysis.ValidateJudgment(&forgedBase, r, analysispacks.FamilySlugForKind); err == nil {
		t.Error("reader accepted an inflated follow-up budget with only four eligible primary slots")
	}
	testAccountingForgedPrimary(t, j, r)

	followed := r.Uses[0].ID
	for _, phase := range []string{"assessment", "follow_up", "discovery"} {
		bad := j
		bad.Attempts = slices.DeleteFunc(slices.Clone(j.Attempts), func(a analysis.JudgmentAttempt) bool {
			return a.Phase == phase && (phase != "assessment" || a.UseID != nil && *a.UseID == followed)
		})
		bad.Counts = analysis.CountJudgment(bad.Uses, bad.Attempts)
		if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
			t.Errorf("reader accepted deletion of evidenced %s phase", phase)
		}
	}
	bad := j
	bad.Attempts = slices.Clone(j.Attempts)
	for i := range bad.Attempts {
		a := &bad.Attempts[i]
		if a.Phase == "discovery" {
			a.RequestSHA256 = r.Discovery[1-a.Group].RequestDigest
		}
	}
	if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
		t.Fatal("reader accepted otherwise valid discovery digests at the wrong ordinal")
	}

}

func testAccountingFailedFollowUp(t *testing.T) {
	r := followUpReport(t, "helper1", "missing_a", "missing_b", "missing_c")
	c, physical := accountingStub(t, func(n int64, data []byte) (int, []byte) {
		if n == 5 {
			return http.StatusBadRequest, nil
		}
		return http.StatusOK, followUpAccountingAnswers(t, data)
	})
	rec := NewAccounting(c, false, 0)
	c.AssessScheduled(WithAccounting(context.Background(), rec), r, ScheduleOptions{Limit: 4})
	j := verifyAccounting(t, rec, r, physical.Load())
	f := r.Uses[0].Assessment.FollowUp
	if j.Counts.FollowUpRequests != 1 || f == nil || f.Status != "failed" || f.Evidence == nil {
		t.Fatal("fixture did not exercise a failed admitted follow-up")
	}
	index := slices.IndexFunc(j.Attempts, func(a analysis.JudgmentAttempt) bool { return a.Phase == "follow_up" })
	if index < 0 {
		t.Fatal("fixture has no follow-up attempt")
	}
	for name, mutate := range map[string]func(*analysis.Judgment){
		"impossible ordinal": func(bad *analysis.Judgment) { bad.Attempts[index].RequestIndex = 999 },
		"relabeled request":  func(bad *analysis.Judgment) { bad.Attempts[index].Phase = "assessment" },
		"omitted job": func(bad *analysis.Judgment) {
			bad.Uses = slices.Clone(bad.Uses)
			for i := range bad.Uses {
				bad.Uses[i].FollowUp = nil
			}
		},
		"unrecorded digest": func(bad *analysis.Judgment) { bad.Attempts[index].RequestSHA256 = strings.Repeat("a", 64) },
		"missing request":   func(bad *analysis.Judgment) { bad.Attempts = slices.Delete(bad.Attempts, index, index+1) },
	} {
		t.Run(name, func(t *testing.T) {
			bad := j
			bad.Attempts = slices.Clone(j.Attempts)
			mutate(&bad)
			bad.Counts = analysis.CountJudgment(bad.Uses, bad.Attempts)
			if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
				t.Error("reader accepted contradictory failed follow-up receipt")
			}
		})
	}
}

func testAccountingSplitFollowUp(t *testing.T) {
	for _, mode := range []string{"sent", "preflight", "canceled"} {
		t.Run(mode, func(t *testing.T) {
			u := groupedUse(t)
			base := followUpReport(t, "missing_a", "missing_b", "missing_c", "missing_d")
			base.Uses = append(base.Uses, u)
			// The primary stage uses the normal scheduled dispatch.
			// The independent XSS use exercises the dispatch path for split follow-ups.
			c, physical := accountingStub(t, func(_ int64, data []byte) (int, []byte) {
				if bytes.Contains(data, []byte("path_traversal")) {
					return http.StatusOK, followUpAccountingAnswers(t, data)
				}
				return http.StatusOK, xssAnswer(u, "openai", "raw")
			})
			rec := NewAccounting(c, false, 0)
			ctx := WithAccounting(context.Background(), rec)
			c.AssessScheduled(ctx, base, ScheduleOptions{Limit: 5})
			savedUse := &base.Uses[len(base.Uses)-1]
			primary := savedUse.Assessment
			if primary.Status != "completed" || len(primary.PathGroups) != 0 {
				t.Fatalf("expected a completed direct primary, got %q with %d groups", primary.Status, len(primary.PathGroups))
			}
			full, err := unescapedBudgetForm(c, u)
			if err != nil {
				t.Fatal(err)
			}
			withRequestLimit(t, len(full)-1)
			if mode == "preflight" {
				if err := c.SetLimits(Limits{TPM: 1}); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "canceled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			before := physical.Load()
			group := slices.IndexFunc(rec.attempts, func(a analysis.JudgmentAttempt) bool {
				return a.UseID != nil && *a.UseID == u.ID
			})
			if group < 0 {
				t.Fatal("expected a recorded primary attempt")
			}
			results := c.dispatch(ctx, []planned{{use: u, group: rec.attempts[group].Group, phase: "follow_up"}}, 1)
			a := results[0].assessment
			rec.retainFollowUp(u.ID, a)
			receipt := rec.followUps[u.ID]
			if len(receipt.PathGroups) != 2 || receipt.RequestSHA256 == nil {
				t.Fatalf("expected split follow-up provenance, got %+v", receipt)
			}
			want := int64(0)
			if mode == "sent" {
				want = 2
			}
			if got := physical.Load() - before; got != want {
				t.Fatalf("physical follow-up requests = %d, want %d", got, want)
			}
			for i, group := range receipt.PathGroups {
				if group.Group != i || group.RequestSHA256 == nil || (group.Status == "completed") != (want > 0) {
					t.Fatalf("unexpected follow-up group: %+v", group)
				}
			}
			status := "failed"
			if mode == "sent" {
				savedUse.Assessment = a
				status = "sent"
			}
			savedUse.Assessment.FollowUp = &analysis.FollowUp{
				Status: status, Kind: followUpKind, Symbol: "helper1", Evidence: &base.Files[0],
			}
			j := verifyAccounting(t, rec, base, physical.Load())
			if j.Counts.FollowUpRequests != int(want) {
				t.Fatalf("counted follow-up requests = %d, want %d", j.Counts.FollowUpRequests, want)
			}

		})
	}
}

func testAccountingSplit(t *testing.T) {
	u := groupedUse(t)
	c, physical := accountingStub(t, func(_ int64, _ []byte) (int, []byte) {
		return http.StatusOK, xssAnswer(u, "openai", "raw")
	})
	full, err := unescapedBudgetForm(c, u)
	if err != nil {
		t.Fatal(err)
	}
	withRequestLimit(t, len(full)-1)
	rec := NewAccounting(c, false, 0)
	r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
	c.AssessScheduled(WithAccounting(context.Background(), rec), r, ScheduleOptions{Limit: 2})
	j := verifyAccounting(t, rec, r, physical.Load())
	if j.Counts.SplitRequests != 2 || j.Counts.SplitAttempts != 2 || j.Counts.AttemptedUses != 1 {
		t.Fatalf("path group accounting: %+v", j.Counts)
	}
	for name, mutate := range map[string]func([]analysis.JudgmentAttempt) []analysis.JudgmentAttempt{
		"deleted group": func(a []analysis.JudgmentAttempt) []analysis.JudgmentAttempt { return a[:1] },
		"duplicated digest": func(a []analysis.JudgmentAttempt) []analysis.JudgmentAttempt {
			a[1].RequestSHA256 = a[0].RequestSHA256
			return a
		},
		"forged ordinal": func(a []analysis.JudgmentAttempt) []analysis.JudgmentAttempt { a[1].RequestIndex += 4; return a },
	} {
		bad := j
		bad.Attempts = mutate(slices.Clone(j.Attempts))
		bad.Counts = analysis.CountJudgment(bad.Uses, bad.Attempts)
		if err := analysis.ValidateJudgment(&bad, r, analysispacks.FamilySlugForKind); err == nil {
			t.Errorf("reader accepted %s", name)
		}
	}
}

func testAccountingCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := scheduleSQLReport(t, 4, 1)
	c, physical := accountingStub(t, func(n int64, data []byte) (int, []byte) {
		if n == 1 {
			cancel()
		}
		// Without this a worker can send a fourth request before the end.
		<-ctx.Done()
		return http.StatusOK, accountingSQLAnswers(t, data)
	})
	rec := NewAccounting(c, false, 0)
	c.AssessScheduled(WithAccounting(ctx, rec), r, ScheduleOptions{Limit: 4, Concurrency: 3})
	j := verifyAccounting(t, rec, r, physical.Load())
	if j.Stop.State != "stopped" || j.Stop.Reason == nil || *j.Stop.Reason != "context_canceled" ||
		j.Counts.TransportAttempts < 1 || j.Counts.TransportAttempts > 3 {
		t.Fatalf("unexpected cancellation accounting: %+v", j.Counts)
	}
}
