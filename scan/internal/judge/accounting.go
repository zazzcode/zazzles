package judge

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type accountingKey struct{}
type accountingCallKey struct{}

type accountingCall struct {
	group        int
	requestIndex int
	useID        string
	phase        string
}

type primaryJudgment struct {
	digest string
	groups []analysis.JudgmentPathGroup
}

type accountingRequest struct {
	account *Accounting
	row     analysis.JudgmentAttempt
}

// Accounting observes one run without retaining any model payloads.
type Accounting struct {
	mu           sync.Mutex
	client       *Client
	caps         analysis.JudgmentCaps
	discovery    analysis.JudgmentDiscovery
	skips        map[string]analysis.JudgmentGate
	primary      map[string]primaryJudgment
	followUpBase int
	followUps    map[string]analysis.JudgmentFollowUp
	attempts     []analysis.JudgmentAttempt
	canceled     bool
}

func NewAccounting(client *Client, discoveryEnabled bool, discoveryLimit int) *Accounting {
	if !discoveryEnabled {
		discoveryLimit = 0
	}
	rec := &Accounting{
		client: client, discovery: analysis.JudgmentDiscovery{Enabled: discoveryEnabled, Limit: discoveryLimit},
		skips: map[string]analysis.JudgmentGate{}, primary: map[string]primaryJudgment{}, followUps: map[string]analysis.JudgmentFollowUp{},
		attempts: []analysis.JudgmentAttempt{},
	}
	if client != nil {
		rec.caps = analysis.JudgmentCaps{FollowUpPercent: FollowUpPercent, Concurrency: 1, MaxRetries: maxRetries, RequestBytes: requestLimit}
		if client.limiter != nil {
			rec.caps.RPM, rec.caps.TPM = client.limiter.settings.RPM, client.limiter.settings.TPM
		}
	}
	return rec
}

func WithAccounting(ctx context.Context, rec *Accounting) context.Context {
	if rec == nil {
		return ctx
	}
	return context.WithValue(ctx, accountingKey{}, rec)
}

func accountingFrom(ctx context.Context) *Accounting {
	rec, _ := ctx.Value(accountingKey{}).(*Accounting)
	return rec
}

// WithDiscoveryAttempt sets the zero-based ordinal from the discovery runner.
func WithDiscoveryAttempt(ctx context.Context, ordinal int) context.Context {
	return withAccountingCall(ctx, accountingCall{group: ordinal, phase: "discovery"})
}

func withAccountingCall(ctx context.Context, call accountingCall) context.Context {
	if accountingFrom(ctx) == nil {
		return ctx
	}
	return context.WithValue(ctx, accountingCallKey{}, call)
}

func withAccountingPathGroup(ctx context.Context, ordinal int) context.Context {
	call, ok := ctx.Value(accountingCallKey{}).(accountingCall)
	if !ok {
		return ctx
	}
	call.requestIndex = ordinal
	return withAccountingCall(ctx, call)
}

func (rec *Accounting) schedule(limit, concurrency int) {
	if rec == nil {
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.caps.UseLimit, rec.caps.Concurrency = limit, concurrency
}

func (rec *Accounting) skip(useID, reason string) {
	rec.setGate(useID, analysis.JudgmentGate{Code: reason})
}

func (rec *Accounting) cut(useID, reason, basis string, available, required int64) {
	rec.setGate(useID, analysis.JudgmentGate{Code: reason, Basis: &basis, Available: &available, Required: &required})
}

func (rec *Accounting) setGate(useID string, gate analysis.JudgmentGate) {
	if rec == nil {
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.skips[useID] = gate
}

func (rec *Accounting) retainPrimary(uses []analysis.CandidateUse) {
	if rec == nil {
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	for _, use := range uses {
		a := use.Assessment
		rec.primary[use.ID] = primaryJudgment{digest: a.RequestDigest, groups: accountingPathGroups(a.PathGroups)}
	}
}

func accountingPathGroups(groups []analysis.PathGroupResult) []analysis.JudgmentPathGroup {
	out := make([]analysis.JudgmentPathGroup, 0, len(groups))
	for _, row := range groups {
		out = append(out, analysis.JudgmentPathGroup{
			Group: row.Group, RequestSHA256: accountingString(row.RequestDigest), Status: row.Status,
		})
	}
	return out
}

func (rec *Accounting) retainFollowUpBase(calls int) {
	if rec == nil {
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.followUpBase = calls
}

func (rec *Accounting) retainFollowUp(useID string, a analysis.Assessment) {
	if rec == nil {
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.followUps[useID] = analysis.JudgmentFollowUp{
		Status: a.Status, RequestSHA256: accountingString(a.RequestDigest), PathGroups: accountingPathGroups(a.PathGroups),
	}
}

func (rec *Accounting) finish(canceled bool) {
	if rec == nil || !canceled {
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.canceled = true
}

func observeAccountingRequest(ctx context.Context, payload []byte, trace *DecisionTrace, model string) accountingRequest {
	rec := accountingFrom(ctx)
	tag, tagged := ctx.Value(accountingCallKey{}).(accountingCall)
	if rec == nil || !tagged {
		return accountingRequest{}
	}
	var digest string
	if trace != nil {
		digest = trace.RequestDigest
	}
	if digest == "" {
		digest = fmt.Sprintf("%x", sha256.Sum256(payload))
	}
	var requested *string
	if analysis.SafeInputLabel(model, 256) {
		requested = accountingString(model)
	}
	return accountingRequest{account: rec, row: analysis.JudgmentAttempt{
		Group: tag.group, UseID: accountingString(tag.useID), Phase: tag.phase, RequestIndex: tag.requestIndex,
		RequestSHA256: digest, RequestedModel: requested,
	}}
}

func (r accountingRequest) preflight(tpm int64, size int) {
	if r.row.UseID != nil && r.row.Phase != "follow_up" {
		r.account.cut(*r.row.UseID, "request_preflight", "tpm", tpm, reservationTokens(size))
	}
}

func observeRequestSizeGate(ctx context.Context, useID string, size int) {
	tag, _ := ctx.Value(accountingCallKey{}).(accountingCall)
	if tag.phase != "follow_up" {
		accountingFrom(ctx).cut(useID, "request_preflight", "request_bytes", int64(requestLimit), int64(size))
	}
}

func (r accountingRequest) sent(attempt int) {
	if r.account == nil {
		return
	}
	r.row.AttemptIndex = attempt
	r.account.mu.Lock()
	defer r.account.mu.Unlock()
	r.account.attempts = append(r.account.attempts, r.row)
}

func accountingString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (rec *Accounting) Snapshot(report *analysis.AnalysisReport) analysis.Judgment {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	result := analysis.Judgment{
		ReusePolicy: analysis.JudgmentReusePolicy, Caps: rec.caps, Discovery: rec.discovery,
		FollowUpBaseRequests: rec.followUpBase,
		QuestionVersions:     analysis.JudgmentQuestionVersions(report),
		Guidelines:           append([]analysis.GuidelinesRef{}, report.AnalysisGuidelines...),
		Attempts:             append([]analysis.JudgmentAttempt{}, rec.attempts...),
		Uses:                 make([]analysis.JudgmentUse, 0, len(report.Uses)),
	}
	result.Stop = rec.stop()
	if rec.client != nil {
		result.Provider = accountingString(rec.client.provider)
		// The version of all requests of the build. Version 9 changed only the
		// SQL text request; the body of wireBundle still says evidence_version 8.
		result.WireVersion = accountingString(analysis.JudgmentWireVersion)
		if analysis.SafeInputLabel(rec.client.model, 256) {
			result.Model = accountingString(rec.client.model)
		}
	}
	for i := range result.Guidelines {
		result.Guidelines[i].Languages = append([]string{}, result.Guidelines[i].Languages...)
	}
	attempted := make(map[string]bool)
	for _, a := range result.Attempts {
		if a.UseID != nil {
			attempted[*a.UseID] = true
		}
	}
	for _, use := range report.Uses {
		result.Uses = append(result.Uses, rec.use(use, attempted[use.ID], result.Stop.State))
	}
	result.Reasons = analysis.JudgmentReasons(&result)
	slices.SortFunc(result.Uses, func(a, b analysis.JudgmentUse) int { return strings.Compare(a.UseID, b.UseID) })
	slices.SortFunc(result.Attempts, analysis.CompareJudgmentAttempts)
	result.Counts = analysis.CountJudgment(result.Uses, result.Attempts)
	return result
}

func (rec *Accounting) stop() analysis.JudgmentStop {
	if rec.client == nil {
		return analysis.JudgmentStop{State: "disabled"}
	}
	if reason := rec.client.StopReason(); reason != "" {
		code := "judge_stopped"
		switch {
		case strings.HasPrefix(reason, "decision model account"):
			code = "provider_account_stopped"
		case strings.HasPrefix(reason, "decision model not responding"):
			code = "provider_outage"
		}
		return analysis.JudgmentStop{State: "stopped", Reason: &code}
	}
	if rec.canceled {
		return analysis.JudgmentStop{State: "stopped", Reason: accountingString("context_canceled")}
	}
	return analysis.JudgmentStop{State: "finished"}
}

func (rec *Accounting) use(use analysis.CandidateUse, attempted bool, stop string) analysis.JudgmentUse {
	a := use.Assessment
	primary := rec.primary[use.ID]
	out := analysis.JudgmentUse{
		UseID: use.ID, RequestSHA256: accountingString(a.RequestDigest), QuestionVersion: accountingString(a.QuestionVersion),
		PrimaryRequestSHA256: accountingString(primary.digest),
		PrimaryPathGroups:    append([]analysis.JudgmentPathGroup{}, primary.groups...),
	}
	if followUp, ok := rec.followUps[use.ID]; ok {
		out.FollowUp = &followUp
	}
	if use.Components != nil {
		out.ComponentSHA256 = accountingString(use.Components.Digest)
	}
	switch {
	case a.Status == "completed" && a.DeduplicatedFrom != "":
		out.Outcome = "reused"
		out.ReusedFrom = accountingString(a.DeduplicatedFrom)
		out.InheritedOutcome = accountingString("completed")
		out.OriginRequestSHA256 = accountingString(rec.primary[a.DeduplicatedFrom].digest)
	case a.Status == "completed":
		out.Outcome = "completed"
	case a.Status == "failed" || attempted:
		out.Outcome, out.Reason = "failed", accountingString("assessment_failed")
	case rec.skips[use.ID].Code != "":
		gate := rec.skips[use.ID]
		out.Outcome, out.Reason, out.Gate = "skipped", &gate.Code, &gate
	default:
		out.Outcome = "not_run"
		reason := "not_reached"
		switch stop {
		case "disabled":
			reason = "judge_disabled"
		case "stopped":
			reason = "judge_stopped"
		}
		out.Reason = accountingString(reason)
	}
	return out
}
