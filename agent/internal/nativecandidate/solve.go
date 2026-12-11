package nativecandidate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"
)

const solveResultSchema = "zazzles.native.solve-result/v1"

type solveResult struct {
	Schema             string         `json:"schema"`
	Status             string         `json:"status"`
	Reason             string         `json:"reason"`
	PlanSHA            string         `json:"plan_sha256"`
	AuditSHA           string         `json:"audit_sha256"`
	FeedSHA            string         `json:"feed_sha256"`
	BeforeID           string         `json:"before_id"`
	Baseline           *solveBaseline `json:"baseline,omitempty"`
	Attempts           []solveAttempt `json:"attempts"`
	BlockedSlot        string         `json:"blocked_slot,omitempty"`
	RepairVerifiedSlot string         `json:"repair_verified_slot,omitempty"`
	SelectedSlot       string         `json:"selected_slot,omitempty"`
	Residuals          *Receipt       `json:"residuals,omitempty"`
}

type solveBaseline struct {
	Gate   *solveGateReceipt `json:"gate,omitempty"`
	Inputs *Receipt          `json:"inputs,omitempty"`
	Locks  []Receipt         `json:"locks"`
}

type solveRun struct {
	plan     solvePlan
	planRoot string
	out      string
	audit    func(context.Context, AuditPair, string, string) (gateEvidence, error)
}

type solveReference struct {
	bundle     string
	repair     string
	production string
	roles      map[string]string
	inputsSHA  string
}

func solve(ctx context.Context, client AuditClient, planPath, planSHA, out string) (solveResult, error) {
	plan, root, err := loadSolvePlan(planPath, planSHA)
	if err != nil {
		return solveResult{}, err
	}
	dest, err := outputPath(out)
	if err != nil || inside(root, dest) || inside(dest, root) {
		return solveResult{}, errors.New("plan inputs and solve output overlap")
	}
	client, err = client.trusted(root, dest)
	if err != nil {
		return solveResult{}, err
	}
	hash, err := client.binaryDigest()
	if err != nil || hash != plan.AuditSHA {
		return solveResult{}, errors.New("Audit executable differs from approved plan")
	}
	if err := os.Mkdir(dest, 0700); err != nil {
		return solveResult{}, err
	}
	run := solveRun{plan: plan, planRoot: root, out: dest, audit: client.gate}
	return run.execute(ctx, planSHA)
}

func (run solveRun) execute(parent context.Context, planSHA string) (result solveResult, err error) {
	ctx, cancel := context.WithTimeout(parent, time.Duration(run.plan.TotalSeconds)*time.Second)
	defer cancel()
	result = solveResult{
		Schema: solveResultSchema, Status: "evidence_error", Reason: "baseline_unverified",
		PlanSHA: planSHA, AuditSHA: run.plan.AuditSHA, FeedSHA: run.plan.FeedSHA,
		BeforeID: run.plan.Baseline.ID, Attempts: []solveAttempt{},
	}
	defer func() {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) && parent.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			result.Status, result.Reason, err = "held", "time_budget_exhausted", nil
		}
		err = errors.Join(err, publishSolveResult(run.out, result))
	}()
	working, err := os.MkdirTemp(run.out, ".bundles-")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(working)
	reference, baseline, err := run.baseline(ctx, working)
	result.Baseline = &baseline
	if baseline.Gate != nil && baseline.Gate.Outcome == "passed" {
		rows := relativeSolveRows("baseline", baseline.Gate)
		result.Residuals = &rows
	}
	if err != nil {
		return result, err
	}
	return run.trySlots(ctx, working, reference, result)
}

func (run solveRun) trySlots(ctx context.Context, working string, reference solveReference, result solveResult) (solveResult, error) {
	result.Status, result.Reason = "held", "alternatives_exhausted"
	for _, slot := range run.plan.Slots {
		if err := ctx.Err(); err != nil {
			result.Status, result.Reason = "evidence_error", "solve_interrupted"
			return result, err
		}
		if len(result.Attempts) == run.plan.MaxAttempts {
			result.Reason = "attempt_budget_exhausted"
			break
		}
		if slot.Approval == "owner_required" {
			result.Reason, result.BlockedSlot = "owner_approval_required", slot.ID
			break
		}
		attempt, err := run.attempt(ctx, working, reference, slot, len(result.Attempts)+1)
		result.Attempts = append(result.Attempts, attempt)
		if err != nil {
			result.Status, result.Reason = "evidence_error", attempt.Reason
			return result, err
		}
		if err := ctx.Err(); err != nil {
			result.Status, result.Reason = "evidence_error", "solve_interrupted"
			return result, err
		}
		if attempt.Disposition == "retry" {
			continue
		}
		result.RepairVerifiedSlot = slot.ID
		rows := relativeSolveRows(attempt.EvidenceDir, attempt.Threshold)
		result.Residuals = &rows
		result.Reason = "production_threshold_open"
		if attempt.Disposition == "verified" {
			result.Status, result.Reason, result.SelectedSlot = "verified", "objectives_verified", slot.ID
		}
		break
	}
	return result, nil
}

func (run solveRun) baseline(ctx context.Context, working string) (reference solveReference, record solveBaseline, err error) {
	scratch, err := os.MkdirTemp(run.out, ".baseline-")
	if err != nil {
		return reference, record, err
	}
	defer os.RemoveAll(scratch)
	defer func() {
		if publishErr := publishSolveRecord(run.out, scratch, "baseline"); publishErr != nil {
			record = solveBaseline{}
			err = errors.Join(err, publishErr)
		}
	}()
	before := run.plan.Baseline
	record.Inputs, err = retainSolveJSON(scratch, "inputs.json", before.Inputs)
	if err != nil {
		return reference, record, err
	}
	reference.bundle, err = copySolveBundle(run.planRoot, before.Bundle, filepath.Join(working, "baseline"), ctx)
	if err != nil {
		return reference, record, err
	}
	reference.roles, err = readSolveCapture(reference.bundle, before, run.plan)
	if err != nil {
		return reference, record, err
	}
	tree, err := solveSideFromTree(run.planRoot, before)
	if err != nil {
		return reference, record, err
	}
	record.Locks, err = retainSolveInputs(ctx, tree, scratch, before.Inputs, reference.roles)
	if err != nil {
		return reference, record, err
	}
	gate, err := run.audit(ctx, AuditPair{Before: reference.bundle, After: reference.bundle}, before.ID, "")
	if err != nil {
		return reference, record, err
	}
	record.Gate, err = retainSolveGate(scratch, "gate", gate)
	if err != nil || !solveGatePassed(gate, "") {
		return reference, record, errors.Join(errors.New("baseline did not pass the gate"), err)
	}
	members, err := readSolveMembers(reference.bundle)
	if err != nil {
		return reference, record, err
	}
	if err := run.retainObjectives(scratch, members); err != nil {
		return reference, record, err
	}
	reference.inputsSHA = solveInputDigest(before.Inputs)
	reference.repair = filepath.Join(run.out, "baseline", "repair-objective.json")
	reference.production = filepath.Join(run.out, "baseline", "production-objective.json")
	return reference, record, nil
}

func (run solveRun) retainObjectives(dir string, members map[string][]string) error {
	root, err := os.OpenRoot(run.planRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	objectives := []struct {
		receipt solveObjectiveReceipt
		kind    string
		name    string
	}{
		{run.plan.RepairObjective, "bounded", "repair-objective.json"},
		{run.plan.ProductionObjective, "threshold", "production-objective.json"},
	}
	for _, objective := range objectives {
		data, err := readReceipt(root, objective.receipt.Receipt, documentLimit)
		if err != nil {
			return err
		}
		if err := validateSolveObjective(data, run.plan.Baseline.ID, objective.kind, members); err != nil {
			return err
		}
		if err := writePrivate(dir, objective.name, data); err != nil {
			return err
		}
	}
	return nil
}

func writeSolveOutput(out io.Writer, result solveResult) error {
	// The full result is written to the private run directory. IDs, paths and
	// diagnostic reasons may disclose application details.
	return json.NewEncoder(out).Encode(struct {
		Schema string `json:"schema"`
		Status string `json:"status"`
		Reason string `json:"reason"`
	}{result.Schema, result.Status, result.Reason})
}
