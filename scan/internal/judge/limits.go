package judge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// The reasons of a request that never reached HTTP because the scan's own
// controls refused it. Each one begins with one of these prefixes, and
// notSent is the only test for them.
const (
	// limiterRefusalPrefix begins a pacing refusal: a TPM reservation that
	// can never fit, or pacing ended by a canceled context.
	limiterRefusalPrefix = "judge limit: "
	// StoppedReasonPrefix begins the reason of a record the scan did not send
	// because it had stopped: an account failure or an unresponsive model.
	// The stop's own cause follows it.
	StoppedReasonPrefix = "not sent: the scan stopped after "
)

var errTPMPreflight = errors.New(limiterRefusalPrefix + "request token reservation exceeds the configured TPM window")

// stoppedReason names the stop that kept a record from being sent.
func stoppedReason(cause string) string { return StoppedReasonPrefix + cause }

// notSent reports a reason that the scan's own controls gave a request that
// never reached HTTP: a stopped scan, a pacing refusal or canceled pacing.
func notSent(reason string) bool {
	return strings.HasPrefix(reason, StoppedReasonPrefix) || strings.HasPrefix(reason, limiterRefusalPrefix)
}

// pacingCanceled is the reason of a request whose retry wait ended with its
// context; acquire wraps the same words around the context's error.
func pacingCanceled(err error) string {
	return limiterRefusalPrefix + "pacing canceled: " + err.Error()
}

// Limits configures shared per-scan request and token pacing. Zero disables a limit.
type Limits struct {
	RPM int
	TPM int64
}

type requestWindowEntry struct {
	id     uint64
	at     time.Time
	tokens int64
}

// requestLimiter is shared by concurrent requests. Every field after mu is
// guarded by mu; settings is fixed at construction. acquire reserves a window
// entry and complete reconciles that same entry, so no lock is held across HTTP.
type requestLimiter struct {
	mu          sync.Mutex
	settings    Limits
	attempts    int
	input       int64
	unknown     int
	retries     int
	consecutive int // final failures since the last success, for the outage breaker
	halted      string
	concurrency int
	reserved    uint64
	window      []requestWindowEntry
	now         func() time.Time
	wait        func(context.Context, time.Duration) error
}

func newRequestLimiter(cfg Limits) (*requestLimiter, error) {
	if cfg.RPM < 0 || cfg.TPM < 0 {
		return nil, errors.New("judge rate limits cannot be negative")
	}
	return &requestLimiter{settings: cfg, now: time.Now, wait: waitDecisionWindow}, nil
}

func waitDecisionWindow(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetLimits starts shared scan pacing. Call before the client's first request.
// It does not enable requests, load credentials or change the request payload.
func (c *Client) SetLimits(cfg Limits) error {
	l, err := newRequestLimiter(cfg)
	if err == nil {
		c.limiter = l
	}
	return err
}

// reservationTokens is a conservative input-token estimate: observed request
// JSON runs 3.7–4.4 bytes per token, so bytes/3 over-reserves; complete()
// still raises the entry to reported usage when that is larger.
func reservationTokens(size int) int64 { return int64((size+2)/3) + 512 }

// oversized reports a request whose reservation can never fit the TPM window.
// A nil limiter refuses nothing.
func (l *requestLimiter) oversized(size int) bool {
	return l != nil && l.settings.TPM > 0 && reservationTokens(size) > l.settings.TPM
}

// haltReason returns the failure that stopped the scan, or "". A nil limiter never halts.
func (l *requestLimiter) haltReason() string {
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.halted
}

// useConcurrency records the largest assessment concurrency for LimitSummary.
func (l *requestLimiter) useConcurrency(n int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.concurrency = max(l.concurrency, n)
}

// acquire admits one request and returns its window reservation (0 when pacing
// is off). It re-checks the halt after every pacing wait, and it releases mu
// while waiting so that completions and halts are recorded meanwhile.
func (l *requestLimiter) acquire(ctx context.Context, size int) (uint64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	reserve := reservationTokens(size)
	for {
		if err := ctx.Err(); err != nil {
			return 0, fmt.Errorf(limiterRefusalPrefix+"pacing canceled: %w", err)
		}
		if l.halted != "" {
			return 0, errors.New(stoppedReason(l.halted))
		}
		if l.oversized(size) {
			return 0, errTPMPreflight
		}
		if l.settings.RPM == 0 && l.settings.TPM == 0 {
			l.attempts++
			return 0, nil
		}
		now := l.now()
		var tokens int64
		keep := l.window[:0]
		for _, r := range l.window {
			if now.Sub(r.at) < time.Minute {
				keep = append(keep, r)
				tokens += r.tokens
			}
		}
		l.window = keep
		fullRequests := l.settings.RPM > 0 && len(keep) >= l.settings.RPM
		fullTokens := l.settings.TPM > 0 && tokens > l.settings.TPM-reserve
		if !fullRequests && !fullTokens {
			l.attempts++
			l.reserved++
			l.window = append(l.window, requestWindowEntry{l.reserved, now, reserve})
			return l.reserved, nil
		}
		// The oldest retained request expires first; recheck both windows afterward.
		delay := time.Minute - now.Sub(keep[0].at)
		l.mu.Unlock()
		err := l.wait(ctx, delay)
		l.mu.Lock()
		if err != nil {
			return 0, fmt.Errorf(limiterRefusalPrefix+"pacing canceled: %w", err)
		}
	}
}

func responseInputUsage(data []byte) (int64, bool) {
	var response struct {
		Usage struct {
			Input      *int64 `json:"input_tokens"`
			TotalInput *int64 `json:"total_input_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(data, &response) != nil {
		return 0, false
	}
	n := response.Usage.Input
	if n == nil {
		n = response.Usage.TotalInput
	}
	if n == nil || *n < 0 {
		return 0, false
	}
	return *n, true
}

// outageThreshold is how many consecutive requests may fail, each after its
// retries and with no success between, before the scan stops as an outage.
const outageThreshold = 5

// complete records one admitted request's final outcome. A non-empty stop is
// an account failure and halts new acquisitions; any other failure reason
// counts toward the outage breaker, and a success resets it. Reported usage
// raises that request's own window reservation.
func (l *requestLimiter) complete(id uint64, data []byte, reason, stop string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	tokens, ok := responseInputUsage(data)
	switch {
	case stop != "":
		l.stop(stop)
	case reason != "":
		l.countFailure(reason)
	default:
		l.consecutive = 0
	}
	if !ok {
		l.unknown++
		return
	}
	if tokens > math.MaxInt64-l.input {
		l.unknown++
		l.stop("provider usage accounting overflow")
		return
	}
	l.input += tokens
	for k := range l.window {
		if l.window[k].id == id && id != 0 && tokens > l.window[k].tokens {
			l.window[k].tokens = tokens
		}
	}
}

// stop halts new acquisitions with the first stop reason. Caller holds mu.
func (l *requestLimiter) stop(reason string) {
	if l.halted == "" {
		l.halted = reason
	}
}

// countFailure counts a final request failure and stops the scan once
// outageThreshold failures arrive in a row. Caller holds mu.
func (l *requestLimiter) countFailure(reason string) {
	l.consecutive++
	if l.consecutive >= outageThreshold {
		l.stop(fmt.Sprintf("decision model not responding: %d consecutive requests failed after retries (last: %s)", l.consecutive, reason))
	}
}

// failed counts a failure found after transport succeeded, such as an
// undecodable answer. A nil limiter counts nothing.
func (l *requestLimiter) failed(reason string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.countFailure(reason)
}

// abandon records a retried attempt: window entry kept, usage unknown, no halt.
// The provider saw the request, so its reservation still counts against RPM/TPM.
func (l *requestLimiter) abandon(id uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.unknown++
}

// waitRetry waits before a transient-failure retry without holding mu. A nil
// limiter uses a plain timer; both honor cancellation.
func (l *requestLimiter) waitRetry(ctx context.Context, d time.Duration) error {
	if l == nil {
		return waitDecisionWindow(ctx, d)
	}
	return l.wait(ctx, d)
}

// noteRetry counts an admitted retry for LimitSummary. A nil limiter counts nothing.
func (l *requestLimiter) noteRetry() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.retries++
}

// StopReason returns why the scan stopped sending decision requests: an
// account failure or a decision-model outage. It is "" when the scan ran to
// the end, even if individual assessments failed.
func (c *Client) StopReason() string {
	return c.limiter.haltReason()
}

// LimitSummary describes configured scan-local controls and conservative accounting.
// It is report metadata, never model evidence or a provider invoice.
func (c *Client) LimitSummary() string {
	l := c.limiter
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.settings.RPM == 0 && l.settings.TPM == 0 && l.halted == "" && l.retries == 0 {
		return ""
	}
	mode := "requests remain sequential"
	if l.concurrency > 1 {
		mode = fmt.Sprintf("up to %d assessment requests in flight", l.concurrency)
	}
	retries := ""
	if l.retries > 0 {
		retries = fmt.Sprintf("; retries %d", l.retries)
	}
	return fmt.Sprintf("Decision-model limits (one scan; discovery and assessment share state): RPM %d, estimated input TPM %d; %s. Attempts %d; reported input tokens %d; unknown-usage attempts %d%s. %s", l.settings.RPM, l.settings.TPM, mode, l.attempts, l.input, l.unknown, retries, strings.TrimSpace(l.halted))
}
