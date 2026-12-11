package nativecandidate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type solveAttempt struct {
	ID              string            `json:"id"`
	EvidenceDir     string            `json:"evidence_dir"`
	Disposition     string            `json:"disposition"`
	Reason          string            `json:"reason"`
	BeforeInputsSHA string            `json:"before_inputs_sha256"`
	AfterInputsSHA  string            `json:"after_inputs_sha256"`
	AfterID         string            `json:"after_id"`
	Inputs          *Receipt          `json:"inputs,omitempty"`
	Locks           []Receipt         `json:"locks"`
	Behavior        *Receipt          `json:"behavior,omitempty"`
	BehaviorStatus  string            `json:"behavior_status"`
	FailedChecks    []string          `json:"failed_checks,omitempty"`
	Repair          *solveGateReceipt `json:"repair,omitempty"`
	Threshold       *solveGateReceipt `json:"threshold,omitempty"`
}

func (run solveRun) attempt(ctx context.Context, working string, reference solveReference, slot solveSlot, number int) (record solveAttempt, err error) {
	candidate := *slot.Candidate
	record = solveAttempt{
		ID: slot.ID, EvidenceDir: fmt.Sprintf("attempt-%d", number), Disposition: "stopped",
		Reason: "trial_evidence_unavailable", BeforeInputsSHA: reference.inputsSHA,
		AfterInputsSHA: solveInputDigest(candidate.Inputs), AfterID: candidate.ID,
		Locks: []Receipt{}, BehaviorStatus: "missing",
	}
	scratch, err := os.MkdirTemp(run.out, ".trial-")
	if err != nil {
		return record, err
	}
	defer os.RemoveAll(scratch)
	defer func() {
		publishErr := writeDocument(scratch, "attempt.json", record)
		if publishErr == nil {
			publishErr = publishSolveRecord(run.out, scratch, record.EvidenceDir)
		}
		if publishErr != nil {
			record.Disposition, record.Reason = "stopped", "trial_evidence_unavailable"
			record.EvidenceDir = ""
			record.Inputs, record.Behavior, record.Repair, record.Threshold, record.Locks = nil, nil, nil, nil, nil
			err = errors.Join(err, publishErr)
		}
	}()
	record.Inputs, err = retainSolveJSON(scratch, "inputs.json", candidate.Inputs)
	if err != nil {
		return record, err
	}
	if len(slot.Behavior) > 0 {
		record.Behavior, err = retainSolveJSON(scratch, "behavior.json", slot.Behavior)
		if err != nil {
			return record, err
		}
		record.BehaviorStatus = "retained"
	}
	after, err := copySolveBundle(run.planRoot, candidate.Bundle, filepath.Join(working, record.EvidenceDir), ctx)
	if err != nil {
		return record, err
	}
	defer os.RemoveAll(after)
	roles, err := readSolveCapture(after, candidate, run.plan)
	if err != nil {
		record.Reason = "trial_capture_mismatch"
		return record, err
	}
	tree, err := solveSideFromTree(run.planRoot, candidate)
	if err != nil {
		return record, err
	}
	record.Locks, err = retainSolveInputs(ctx, tree, scratch, candidate.Inputs, roles)
	if err != nil {
		record.Reason = "trial_inputs_mismatch"
		return record, err
	}
	if err := verifySolveWrites(run.plan.AllowedPaths, run.plan.Baseline.Inputs, candidate.Inputs, reference.roles, roles); err != nil {
		record.Reason = "trial_write_unapproved"
		return record, err
	}
	return run.decide(ctx, scratch, reference, after, slot, record)
}

func (run solveRun) decide(ctx context.Context, dir string, reference solveReference, after string, slot solveSlot, record solveAttempt) (solveAttempt, error) {
	record.Reason = "repair_gate_unverified"
	pair := AuditPair{Before: reference.bundle, After: after, Objective: reference.repair}
	gate, err := run.audit(ctx, pair, run.plan.Baseline.ID, run.plan.RepairObjective.ObjectiveID)
	if err != nil || gate.AfterID != record.AfterID {
		return record, errors.Join(errors.New("repair gate side differs from approved trial"), err)
	}
	record.Repair, err = retainSolveGate(dir, "repair-gate", gate)
	if err != nil {
		return record, err
	}
	if !solveGatePassed(gate, "bounded") {
		if retryableSolveGate(gate) {
			record.Disposition, record.Reason = "retry", "repair_gate_held"
			return record, nil
		}
		return record, errors.New("repair gate is incomplete or requires different evidence")
	}
	record.FailedChecks, err = verifySolveBehavior(run.plan.RequiredChecks, slot.Behavior, reference.inputsSHA, record.AfterInputsSHA)
	if err != nil {
		record.BehaviorStatus, record.Reason = "invalid", "behavior_evidence_unverified"
		return record, err
	}
	if len(record.FailedChecks) != 0 {
		record.BehaviorStatus, record.Disposition, record.Reason = "failed", "retry", "behavior_check_failed"
		return record, nil
	}
	record.BehaviorStatus, record.Reason = "passed", "threshold_gate_unverified"
	pair.Objective = reference.production
	return run.verifyThreshold(ctx, dir, pair, record)
}

func (run solveRun) verifyThreshold(ctx context.Context, dir string, pair AuditPair, record solveAttempt) (solveAttempt, error) {
	gate, err := run.audit(ctx, pair, run.plan.Baseline.ID, run.plan.ProductionObjective.ObjectiveID)
	if err != nil || gate.AfterID != record.AfterID {
		return record, errors.Join(errors.New("threshold gate side differs from approved trial"), err)
	}
	record.Threshold, err = retainSolveGate(dir, "threshold-gate", gate)
	if err != nil {
		return record, err
	}
	if solveGatePassed(gate, "threshold") {
		record.Disposition, record.Reason = "verified", "objectives_verified"
		return record, nil
	}
	if solveGateComplete(gate, "threshold") && gate.ObjectiveResult == "open" &&
		len(gate.Reasons) == 1 && gate.Reasons[0] == "objective_open" {
		record.Disposition, record.Reason = "held", "production_threshold_open"
		return record, nil
	}
	return record, errors.New("production threshold is inconclusive or incomparable")
}

func solveGateComplete(gate gateEvidence, kind string) bool {
	return gate.Binding == "bound" && gate.Status == "complete" && gate.ObjectiveKind == kind
}

func solveGatePassed(gate gateEvidence, kind string) bool {
	return len(gate.Reasons) == 0 && solveGateComplete(gate, kind) &&
		(kind == "" || gate.ObjectiveResult == "met_in_compared_state")
}

func retryableSolveGate(gate gateEvidence) bool {
	if !solveGateComplete(gate, "bounded") || len(gate.Reasons) == 0 || gate.ObjectiveResult == "inconclusive" {
		return false
	}
	for _, reason := range gate.Reasons {
		switch reason {
		case "objective_open", "new_advisories", "affected_production_reach_expanded":
		default:
			return false
		}
	}
	return true
}
