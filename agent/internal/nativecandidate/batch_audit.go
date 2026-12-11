package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

type batchAuditor struct {
	client                            AuditClient
	contextFile, output, binarySHA256 string
	startID                           string
}

func (a batchAuditor) baseline(ctx context.Context, initial batchState) (batchState, []batchResidual, error) {
	if !hasDigest(a.startID, "s-") || !hasDigest(initial.ID, "s-") || initial.Bundle == "" {
		return initial, nil, errors.New("batch Audit baseline requires pinned start and local side identities")
	}
	dir, err := os.MkdirTemp(a.output, "audit-baseline-")
	if err != nil {
		return initial, nil, err
	}
	start, err := a.gate(ctx, dir, "start-self", AuditPair{Before: initial.Bundle, After: initial.Bundle}, a.startID, a.startID)
	if err != nil {
		return initial, nil, err
	}
	// A full start capture can use saved detector output and advisory enrichment.
	// Its snapshot export verifies the original detector reports against the catalog.
	if !solveGateComplete(start, "") {
		return initial, nil, errors.New("batch Audit start capture is incomplete or unbound")
	}
	for _, reason := range start.Reasons {
		switch reason {
		case "no_common_frozen_source", "advisory_enrichment_outside_frozen_feed":
		default:
			return initial, nil, fmt.Errorf("batch Audit start capture held: %s", reason)
		}
	}
	startRows, err := batchAuditRows(start)
	if err != nil {
		return initial, nil, err
	}
	local := initial
	local.Bundle, err = a.replay(ctx, dir, local.Tree)
	if err != nil {
		return initial, nil, err
	}
	self, err := a.gate(ctx, dir, "local-self", AuditPair{Before: local.Bundle, After: local.Bundle}, local.ID, local.ID)
	if err != nil {
		return initial, nil, err
	}
	if !solveGatePassed(self, "") {
		return initial, nil, fmt.Errorf("batch Audit local baseline held: %s", strings.Join(self.Reasons, ", "))
	}
	rows, err := batchAuditRows(self)
	if err != nil {
		return initial, nil, err
	}
	if len(startRows.Cleared) != 0 || len(rows.Cleared) != 0 || !sameBatchAuditResiduals(startRows.Remaining, rows.Remaining) {
		return initial, nil, errors.New("batch Audit local baseline differs from the full start capture")
	}
	return local, rows.Remaining, nil
}

func (a batchAuditor) assess(ctx context.Context, initial, checkpoint, trial batchState) (batchState, batchAssessment, error) {
	dir, err := os.MkdirTemp(a.output, "audit-attempt-")
	if err != nil {
		return trial, batchAssessment{}, err
	}
	trial.Bundle, err = a.replay(ctx, dir, trial.Tree)
	if err != nil {
		return trial, batchAssessment{}, err
	}
	self, err := a.gate(ctx, dir, "trial-self", AuditPair{Before: trial.Bundle, After: trial.Bundle}, trial.ID, trial.ID)
	if err != nil {
		return trial, batchAssessment{}, err
	}
	if !solveGatePassed(self, "") {
		return trial, batchAssessment{}, fmt.Errorf("batch Audit trial capture held: %s", strings.Join(self.Reasons, ", "))
	}
	trial.ID = self.AfterID
	candidate, err := batchAuditRows(self)
	if err != nil {
		return trial, batchAssessment{}, err
	}
	if len(candidate.Cleared) != 0 {
		return trial, batchAssessment{}, errors.New("batch Audit trial self comparison reports clears")
	}

	var result batchAssessment
	var reasons []string
	for _, comparison := range []struct {
		name string
		side batchState
	}{
		{"original", initial},
		{"checkpoint", checkpoint},
	} {
		pair := AuditPair{Before: comparison.side.Bundle, After: trial.Bundle}
		gate, err := a.gate(ctx, dir, comparison.name, pair, comparison.side.ID, trial.ID)
		if err != nil {
			return trial, batchAssessment{}, err
		}
		if !solveGateComplete(gate, "") {
			return trial, batchAssessment{}, fmt.Errorf("batch Audit %s comparison is incomplete or unbound: %s", comparison.name, strings.Join(gate.Reasons, ", "))
		}
		for _, reason := range gate.Reasons {
			switch reason {
			case "new_advisories", "affected_production_reach_expanded":
				reasons = append(reasons, reason)
			default:
				return trial, batchAssessment{}, fmt.Errorf("batch Audit %s evidence held: %s", comparison.name, reason)
			}
		}
		rows, err := batchAuditRows(gate)
		if err != nil {
			return trial, batchAssessment{}, err
		}
		if !sameBatchAuditResiduals(rows.Remaining, candidate.Remaining) {
			return trial, batchAssessment{}, fmt.Errorf("batch Audit %s comparison disagrees with trial affected identities", comparison.name)
		}
		if comparison.name == "original" {
			result = rows
		}
	}
	slices.Sort(reasons)
	result.Retry = len(reasons) != 0
	result.Reason = strings.Join(slices.Compact(reasons), ", ")
	return trial, result, nil
}

func (a batchAuditor) verifyBinary() error {
	if !filepath.IsAbs(a.client.Binary) || !hasDigest(a.binarySHA256, "") {
		return errors.New("batch Audit requires a trusted absolute executable and pinned digest")
	}
	actual, err := a.client.binaryDigest()
	if err != nil || actual != a.binarySHA256 {
		return errors.New("batch Audit executable differs from the approved digest")
	}
	return nil
}

func (a batchAuditor) replay(parent context.Context, dir, tree string) (string, error) {
	if err := a.verifyBinary(); err != nil {
		return "", err
	}
	if !filepath.IsAbs(tree) || !filepath.IsAbs(a.contextFile) {
		return "", errors.New("batch Audit requires absolute local tree and comparison context paths")
	}
	bundle := filepath.Join(dir, "bundle")
	home, err := os.MkdirTemp(dir, "home-")
	if err != nil {
		return "", err
	}
	defer os.Remove(home)
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.client.Binary, "run", "--frozen-input", "--comparison-context", a.contextFile, "--target", tree, "--out", bundle)
	cmd.Env = []string{"HOME=" + home, "PATH=/nonexistent"}
	cmd.WaitDelay = time.Second
	stdout := auditOutputBuffer{limit: 64 << 10, cancel: cancel}
	stderr := auditOutputBuffer{limit: 64 << 10, cancel: cancel}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	if err := errors.Join(writePrivate(dir, "run.stdout", stdout.buffer.Bytes()), writePrivate(dir, "run.stderr", stderr.buffer.Bytes())); err != nil {
		return bundle, err
	}
	if stdout.exceeded || stderr.exceeded {
		return bundle, errors.New("batch Audit frozen run output exceeded limit")
	}
	if ctx.Err() != nil {
		return bundle, ctx.Err()
	}
	if runErr != nil {
		return bundle, fmt.Errorf("batch Audit frozen run failed: %w", runErr)
	}
	return bundle, a.verifyBinary()
}

func (a batchAuditor) gate(ctx context.Context, dir, name string, pair AuditPair, before, after string) (gateEvidence, error) {
	if err := a.verifyBinary(); err != nil {
		return gateEvidence{}, err
	}
	gate, err := a.client.gate(ctx, pair, before, "")
	if err != nil {
		return gateEvidence{}, fmt.Errorf("batch Audit %s comparison failed: %w", name, err)
	}
	if _, err := retainSolveGate(dir, name, gate); err != nil {
		return gateEvidence{}, err
	}
	if err := a.verifyBinary(); err != nil {
		return gateEvidence{}, err
	}
	if after != "" && gate.AfterID != after {
		return gateEvidence{}, fmt.Errorf("batch Audit %s comparison side identity mismatch", name)
	}
	return gate, nil
}

type batchAuditSide struct {
	Units    []struct{ ID string } `json:"units"`
	Affected []string              `json:"affected"`
}

func batchAuditKey(parts ...string) (string, bool) {
	for _, part := range parts {
		if part == "" || strings.Contains(part, "|") || strings.ContainsFunc(part, unicode.IsControl) {
			return "", false
		}
	}
	return strings.Join(parts, "|"), true
}

// The public stream can include record or ambiguous rows. Only exact single-copy
// transitions establish batch progress or a known residual identity.
func batchAuditRows(gate gateEvidence) (batchAssessment, error) {
	var result batchAssessment
	_, rows, _ := bytes.Cut(gate.Raw, []byte{'\n'})
	beforeSeen := make(map[string]bool)
	afterSeen := make(map[string]bool)
	for len(rows) != 0 {
		line, rest, _ := bytes.Cut(rows, []byte{'\n'})
		rows = rest
		var row struct {
			Kind, Precision, Outcome string
			Project                  struct{ Dir, Ecosystem string }
			Advisory                 struct{ Key string }
			Before, After            batchAuditSide
			Reasons                  []string
		}
		if uniqueKeys(json.NewDecoder(bytes.NewReader(line)), 0) != nil || json.Unmarshal(line, &row) != nil {
			return batchAssessment{}, errors.New("malformed batch Audit detail")
		}
		if row.Kind != "advisory" {
			continue
		}
		var valid bool
		switch row.Outcome {
		case "cleared":
			valid = batchAuditTransition(row.Precision, row.Advisory.Key, row.Before, row.After)
		case "remaining":
			valid = batchAuditTransition(row.Precision, row.Advisory.Key, row.Before) &&
				batchAuditTransition(row.Precision, row.Advisory.Key, row.After)
		case "new":
			valid = batchAuditTransition(row.Precision, row.Advisory.Key, row.After, row.Before)
		}
		if !valid {
			return batchAssessment{}, errors.New("batch Audit lacks an exact copy and advisory transition")
		}
		if row.Outcome != "new" {
			id, ok := batchAuditKey(row.Project.Dir, row.Project.Ecosystem, row.Before.Units[0].ID, row.Advisory.Key)
			if !ok || beforeSeen[id] {
				return batchAssessment{}, errors.New("missing, ambiguous or duplicate batch Audit before identity")
			}
			beforeSeen[id] = true
			if row.Outcome == "cleared" {
				result.Cleared = append(result.Cleared, id)
			}
		}
		if row.Outcome != "cleared" {
			id, ok := batchAuditKey(row.Project.Dir, row.Project.Ecosystem, row.After.Units[0].ID, row.Advisory.Key)
			if !ok || afterSeen[id] {
				return batchAssessment{}, errors.New("missing, ambiguous or duplicate batch Audit after identity")
			}
			afterSeen[id] = true
			reason := row.Outcome
			if len(row.Reasons) != 0 {
				reason = strings.Join(row.Reasons, ", ")
			}
			result.Remaining = append(result.Remaining, batchResidual{ID: id, Reason: reason})
		}
	}
	slices.Sort(result.Cleared)
	slices.SortFunc(result.Remaining, func(a, b batchResidual) int { return strings.Compare(a.ID, b.ID) })
	return result, nil
}

func batchAuditTransition(precision, key string, affected batchAuditSide, unaffected ...batchAuditSide) bool {
	return precision == "copy" && key != "" && len(affected.Units) == 1 && slices.Contains(affected.Affected, key) &&
		(len(unaffected) == 0 || len(unaffected[0].Units) <= 1 && !slices.Contains(unaffected[0].Affected, key))
}

func sameBatchAuditResiduals(a, b []batchResidual) bool {
	return slices.EqualFunc(a, b, func(x, y batchResidual) bool { return x.ID == y.ID })
}
