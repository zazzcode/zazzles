package nativecandidate

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"
)

type batchResult struct {
	Stop        string              `json:"stop"`
	Selected    string              `json:"selected,omitempty"`
	Checkpoints []string            `json:"checkpoints"`
	Attempts    int                 `json:"attempts"`
	Cleared     []string            `json:"cleared"`
	Remaining   []batchResidual     `json:"remaining"`
	Full        *batchCheck         `json:"full,omitempty"`
	Checks      []batchVerification `json:"verification"`
	Ledger      []batchLedgerEntry  `json:"ledger"`
	History     string              `json:"history"`
}
type batchVerification struct {
	State string     `json:"state"`
	Tier  string     `json:"tier"`
	Check batchCheck `json:"check"`
}
type acceptedBatch struct {
	state       batchState
	receipt     string
	assessment  batchAssessment
	ledgerIndex int
}

func batchCheckPasses(c batchCheck) bool {
	if c.Exit != 0 || c.Executed <= 0 || len(c.StepExits) == 0 {
		return false
	}
	for _, code := range c.StepExits {
		if code != 0 {
			return false
		}
	}
	return true
}

func batchProgress(groups []batchGroup, previous, now []string) string {
	have := make(map[string]bool, len(now))
	for _, k := range now {
		have[k] = true
	}
	for _, k := range previous {
		if !have[k] {
			return "prior_clear_lost"
		}
		delete(have, k)
	}
	for _, g := range groups {
		for _, t := range g.Targets {
			if have[t.key()] {
				return ""
			}
		}
	}
	return "no_progress"
}

func runBatches(ctx context.Context, initial batchState, groups []batchGroup, budget batchBudget, prior []batchLedgerEntry, ops batchOps) (result batchResult, err error) {
	pending, history := orderBatchGroups(groups, prior, ops.LedgerIdentity)
	result.History = history
	reasons := map[string]string{}
	for _, r := range ops.Remaining {
		reasons[r.ID] = r.Reason
	}
	for _, g := range groups {
		for _, t := range g.Targets {
			if reasons[t.key()] == "" {
				reasons[t.key()] = "unattempted"
			}
		}
	}
	defer func() {
		if err != nil {
			result.Stop = "evidence_failure"
			if errors.Is(err, context.Canceled) {
				result.Stop = "canceled"
			} else if errors.Is(err, context.DeadlineExceeded) {
				result.Stop = "time_budget"
			}
		}
		for _, id := range result.Cleared {
			delete(reasons, id)
		}
		for k, v := range reasons {
			result.Remaining = append(result.Remaining, batchResidual{ID: k, Reason: v})
		}
		slices.SortFunc(result.Remaining, func(a, b batchResidual) int { return strings.Compare(a.ID, b.ID) })
	}()
	if budget.Attempts < 1 || budget.BatchSize < 1 || budget.FullSeconds < 1 || budget.TotalSeconds <= budget.FullSeconds {
		return result, errors.New("invalid solve-loop budget")
	}
	end := time.Now().Add(time.Second * time.Duration(budget.TotalSeconds))
	if d, ok := ctx.Deadline(); ok && d.Before(end) {
		end = d
	}
	full, cancel := context.WithDeadline(ctx, end)
	defer cancel()
	work, stop := context.WithDeadline(full, end.Add(-time.Second*time.Duration(budget.FullSeconds)))
	defer stop()
	var accepted []acceptedBatch
	defer func() {
		for _, a := range accepted {
			ops.Discard(a.state)
		}
	}()
	queue := splitBatchQueue(pending, budget.BatchSize)
	err = result.runQueue(work, full, initial, queue, budget.Attempts, ops, reasons, &accepted)
	if err != nil {
		return result, err
	}
	err = result.verifyCombined(full, initial, accepted, budget.Attempts, ops, reasons)
	return result, err
}

func splitBatchQueue(pending []batchGroup, batchSize int) [][]batchGroup {
	var queue [][]batchGroup
	for len(pending) > 0 {
		n := 1
		for n < len(pending) && n < batchSize && pending[n].Route == pending[0].Route {
			n++
		}
		queue = append(queue, pending[:n])
		pending = pending[n:]
	}
	return queue
}

func (result *batchResult) runQueue(work, full context.Context, initial batchState, queue [][]batchGroup, maxAttempts int, ops batchOps, reasons map[string]string, accepted *[]acceptedBatch) error {
	checkpoint := acceptedBatch{state: initial}
	result.Stop = "no_progress"
	for len(queue) > 0 {
		if e := full.Err(); e != nil {
			return e
		}
		group := slices.DeleteFunc(queue[0], func(g batchGroup) bool {
			for _, target := range g.Targets {
				if !slices.Contains(checkpoint.assessment.Cleared, target.key()) {
					return false
				}
			}
			return true
		})
		queue[0] = group
		if len(group) == 0 {
			queue = queue[1:]
			continue
		}
		if result.Attempts >= maxAttempts {
			result.Stop = "attempt_budget"
			break
		}
		if work.Err() != nil {
			result.Stop = "time_budget"
			break
		}
		queue = queue[1:]
		result.Attempts++
		next, row, retry, e := tryBatch(work, initial, checkpoint, group, result.Attempts, ops, result)
		result.Ledger = append(result.Ledger, row)
		if e != nil {
			for _, g := range group {
				for _, t := range g.Targets {
					reasons[t.key()] = row.Reason
				}
			}
			if full.Err() == nil && errors.Is(work.Err(), context.DeadlineExceeded) && errors.Is(e, context.DeadlineExceeded) {
				result.Stop = "time_budget"
				break
			}
			return e
		}
		if row.Outcome == "accepted" {
			next.ledgerIndex = len(result.Ledger) - 1
			checkpoint = next
			*accepted = append(*accepted, next)
			result.Checkpoints = append(result.Checkpoints, next.receipt)
			continue
		}
		for _, g := range group {
			for _, t := range g.Targets {
				reasons[t.key()] = row.Reason
			}
		}
		if retry && len(group) > 1 {
			mid := len(group) / 2
			queue = append([][]batchGroup{group[:mid], group[mid:]}, queue...)
		}
	}
	for _, g := range queue {
		for _, u := range g {
			for _, t := range u.Targets {
				reasons[t.key()] = result.Stop
			}
		}
	}
	return nil
}

func (result *batchResult) verifyCombined(full context.Context, initial batchState, accepted []acceptedBatch, maxAttempts int, ops batchOps, reasons map[string]string) error {
	if len(accepted) == 0 {
		return full.Err()
	}
	checkpoint := accepted[len(accepted)-1]
	for i := len(accepted) - 1; i >= 0; i-- {
		a := accepted[i]
		if e := full.Err(); e != nil {
			return e
		}
		entryIndex := a.ledgerIndex
		recovery := i < len(accepted)-1
		if recovery {
			if result.Attempts >= maxAttempts {
				result.Stop = "recovery_budget"
				break
			}
			result.Attempts++
			replay := result.Ledger[a.ledgerIndex]
			replay.Recovery = true
			replay.ResolveNS, replay.AuditNS, replay.CheckNS = 0, 0, 0
			replay.Outcome, replay.Cleared = "error", 0
			entryIndex = len(result.Ledger)
			result.Ledger = append(result.Ledger, replay)
			record := &result.Ledger[entryIndex]
			previous := initial
			if i > 0 {
				previous = accepted[i-1].state
			}
			start := time.Now()
			checked, assessment, e := ops.Assess(full, initial, previous, a.state)
			record.AuditNS = time.Since(start).Nanoseconds()
			if e != nil {
				record.Reason = e.Error()
				return e
			}
			if assessment.Reason != "" {
				record.Outcome, record.Reason = "rejected", assessment.Reason
				continue
			}
			if checked.ID != a.state.ID || checked.Tree != a.state.Tree || !sameBatchClears(a.assessment.Cleared, assessment.Cleared) {
				record.Reason = "recovery evidence differs from retained checkpoint"
				return errors.New(record.Reason)
			}
			a.state, a.assessment = checked, assessment
		}
		record := &result.Ledger[entryIndex]
		start := time.Now()
		c, e := ops.Check(full, a.state, "full")
		record.CheckNS += time.Since(start).Nanoseconds()
		result.Checks = append(result.Checks, batchVerification{State: a.state.ID, Tier: "full", Check: c})
		result.Full = &c
		if e == nil {
			e = full.Err()
		}
		if e != nil {
			record.Outcome, record.Reason, record.Cleared = "error", e.Error(), 0
			return e
		}
		if !batchCheckPasses(c) {
			result.Stop = "full_check_failed"
			record.Outcome, record.Reason, record.Cleared = "rejected", result.Stop, 0
			continue
		}
		if recovery {
			record.Outcome = "accepted"
			record.Cleared = len(a.assessment.Cleared)
		}
		result.Selected = a.receipt
		result.Cleared = slices.Clone(a.assessment.Cleared)
		sort.Strings(result.Cleared)
		for _, r := range a.assessment.Remaining {
			if reasons[r.ID] == "" || reasons[r.ID] == "unattempted" {
				reasons[r.ID] = r.Reason
			}
		}
		if i < len(accepted)-1 {
			result.Stop = "recovered_prefix"
			for _, k := range checkpoint.assessment.Cleared {
				if !slices.Contains(result.Cleared, k) {
					reasons[k] = "full_check_failed"
				}
			}
		} else if result.Stop == "no_progress" {
			result.Stop = "verified"
		}
		break
	}
	if result.Selected == "" && len(accepted) > 0 {
		for _, k := range checkpoint.assessment.Cleared {
			reasons[k] = result.Stop
		}
	}
	return nil
}

func sameBatchClears(a, b []string) bool {
	aa, bb := slices.Clone(a), slices.Clone(b)
	sort.Strings(aa)
	sort.Strings(bb)
	return slices.Equal(aa, bb)
}

func tryBatch(ctx context.Context, initial batchState, checkpoint acceptedBatch, groups []batchGroup, n int, ops batchOps, result *batchResult) (accepted acceptedBatch, row batchLedgerEntry, retry bool, err error) {
	row = ops.LedgerIdentity
	row.Version = 1
	row.Route = groups[0].Route
	row.BatchSize = len(groups)
	row.GroupIDs = nil
	for _, g := range groups {
		row.GroupIDs = append(row.GroupIDs, g.ID)
	}
	row.Outcome = "error"
	start := time.Now()
	trial, e := ops.Resolve(ctx, checkpoint.state, groups)
	row.ResolveNS = time.Since(start).Nanoseconds()
	defer func() {
		if trial.Tree != "" && trial.Tree != initial.Tree && trial.Tree != checkpoint.state.Tree && row.Outcome != "accepted" {
			ops.Discard(trial)
		}
		if err != nil {
			row.Reason = err.Error()
		}
	}()
	if e != nil {
		if errors.Is(e, errBatchRejected) {
			row.Outcome = "rejected"
			row.Reason = e.Error()
			return accepted, row, true, nil
		}
		return accepted, row, false, e
	}
	if trial.Tree == "" || trial.Tree == checkpoint.state.Tree || trial.Tree == initial.Tree {
		return accepted, row, false, errors.New("resolver returned non-disposable tree")
	}
	start = time.Now()
	checked, a, e := ops.Assess(ctx, initial, checkpoint.state, trial)
	row.AuditNS = time.Since(start).Nanoseconds()
	if e != nil {
		return accepted, row, false, e
	}
	if a.Reason != "" {
		row.Outcome = "rejected"
		row.Reason = a.Reason
		return accepted, row, a.Retry, nil
	}
	if checked.Tree != trial.Tree || checked.ID == "" {
		return accepted, row, false, errors.New("assessment did not bind trial tree")
	}
	if why := batchProgress(groups, checkpoint.assessment.Cleared, a.Cleared); why != "" {
		row.Outcome = "rejected"
		row.Reason = why
		return accepted, row, true, nil
	}
	start = time.Now()
	c, e := ops.Check(ctx, checked, "fast")
	row.CheckNS = time.Since(start).Nanoseconds()
	result.Checks = append(result.Checks, batchVerification{State: checked.ID, Tier: "fast", Check: c})
	if e != nil {
		return accepted, row, false, e
	}
	if !batchCheckPasses(c) {
		row.Outcome = "rejected"
		row.Reason = "fast_check_failed"
		return accepted, row, true, nil
	}
	if e = ctx.Err(); e != nil {
		return accepted, row, false, e
	}
	path, e := ops.Retain(ctx, checked, n)
	if e != nil {
		return accepted, row, false, e
	}
	if path == "" {
		return accepted, row, false, errors.New("missing retained checkpoint receipt")
	}
	row.Outcome = "accepted"
	row.Cleared = len(a.Cleared) - len(checkpoint.assessment.Cleared)
	return acceptedBatch{state: checked, receipt: path, assessment: a}, row, false, nil
}
