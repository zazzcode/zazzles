package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
)

// qualifiedPatch retains evidence from a completed materialization. The
// operator's independently approved item digest binds the whole envelope,
// including the qualification, receipt order, and the exact postimage bytes.
type qualifiedPatch struct {
	Schema        string        `json:"schema"`
	Request       Receipt       `json:"request"`
	Execution     Receipt       `json:"execution"`
	Recipe        string        `json:"recipe"`
	Target        string        `json:"target"`
	AuditSHA256   string        `json:"audit_sha256"`
	ParentTree    string        `json:"parent_tree"`
	Before        string        `json:"before_bundle"`
	After         string        `json:"after_bundle"`
	AfterAssessed string        `json:"after_assessment_time"`
	Comparison    ComparisonRef `json:"comparison"`
	Replacements  []Receipt     `json:"replacements"`
}

func (q qualifiedPatch) candidateID(item Item, req Request) string {
	identity, _ := json.Marshal(struct {
		RequestID, Recipe, Target, Tree, Comparison string
		AuditSHA, ExecutionSHA                      string
		Tool                                        Pin
		Image                                       string
		Changes                                     []Change
	}{item.RequestID, q.Recipe, q.Target, q.ParentTree, q.Comparison.ComparisonID, q.AuditSHA256, q.Execution.SHA256, req.Tool, req.Image, item.Changes})
	return "n-" + digest(identity)
}

func loadQualifiedPatch(root *os.Root, item Item) (qualifiedPatch, Request, error) {
	data, err := readReceipt(root, *item.Qualification, documentLimit)
	var q qualifiedPatch
	if err != nil || decodeDocument(bytes.NewReader(data), &q) != nil ||
		q.Schema != "zazzles.native.qualification/v1" || !parentID.MatchString(q.ParentTree) ||
		!hasDigest(q.AuditSHA256, "") || len(q.Replacements) != len(item.Changes) {
		return q, Request{}, errors.New("invalid reviewed materialization evidence")
	}
	for _, handle := range []string{q.Before, q.After, q.Request.Path} {
		if !validPath(handle) || handle == "." {
			return q, Request{}, errors.New("invalid qualification handle")
		}
	}
	if q.Before == q.After || q.Comparison.BeforeID != item.BeforeID || q.Comparison.AfterID != item.AfterID ||
		q.Comparison.ComparisonID != item.ComparisonID {
		return q, Request{}, errors.New("qualification differs from the reviewed comparison")
	}
	data, err = readReceipt(root, q.Request, documentLimit)
	if err != nil {
		return q, Request{}, err
	}
	req, err := DecodeRequest(bytes.NewReader(data))
	if err != nil {
		return q, Request{}, err
	}
	canonical, err := json.Marshal(req)
	if err != nil || item.RequestID != "q-"+digest(canonical) || item.CandidateID != q.candidateID(item, req) ||
		req.Parent != item.Parent || req.PolicyID != item.PolicyID || req.BeforeID != item.BeforeID ||
		req.ObjectiveSHA256 != item.Objective.SHA256 || !slices.Contains(req.Recipes, q.Recipe) ||
		!slices.Equal(req.Inputs, item.Inputs) {
		return q, Request{}, errors.New("reviewed item does not identify the qualified request")
	}
	if q.Target != "" && !slices.ContainsFunc(req.Targets, func(target Target) bool { return target.Name == q.Target }) {
		return q, Request{}, errors.New("materialization target is outside the approved request")
	}
	if _, reason := recipeCommands(req, Attempt{Recipe: q.Recipe, Target: q.Target}); reason != "" {
		return q, Request{}, errors.New("materialization uses an unsupported recipe or tool pin")
	}
	return q, req, nil
}

var errCandidateIneligible = errors.New("candidate comparison ineligible")

type qualifiedObservation struct {
	Reference    ComparisonRef
	Rows         []AuditRow
	Replacements map[string][]byte
}

// A supervised proposal can reuse its deciding response while publishing the
// same retained bytes. Inspection and apply always obtain fresh replay.
type qualificationComparison struct {
	ref     ComparisonRef
	details []byte
	err     error
}

func verifyQualification(ctx context.Context, client AuditClient, root *os.Root, dir string, q qualifiedPatch, req Request, item Item, executionSHA string, baseline *ComparisonRef, comparison *qualificationComparison) (qualifiedObservation, error) {
	var result qualifiedObservation
	before, err := checkedHandle(dir, q.Before)
	if err != nil {
		return result, err
	}
	after, err := checkedHandle(dir, q.After)
	if err != nil || inside(before, after) || inside(after, before) {
		return result, errors.New("qualification bundle roots overlap")
	}
	objective, err := checkedHandle(dir, item.Objective.Path)
	if err != nil {
		return result, err
	}
	obj, err := readReceipt(root, item.Objective, documentLimit)
	if err != nil || objectiveScope(obj, req) != nil {
		return result, errors.New("reviewed qualification has invalid objective scope")
	}
	if err := checkBaselineCapture(before, req); err != nil {
		return result, err
	}
	if err := verifyExecutionReceipt(root, before, after, q, req, item, executionSHA); err != nil {
		return result, err
	}
	if req.Ecosystem == "php" {
		if err := checkComposerQualification(before, req); err != nil {
			return result, err
		}
	}

	replacement, afterRequest, err := loadQualifyingReplacements(root, q, req, item)
	if err != nil {
		return result, err
	}
	if err := checkBaselineCapture(after, afterRequest); err != nil {
		return result, err
	}
	if req.Ecosystem == "php" {
		if err := checkComposerQualification(after, afterRequest); err != nil {
			return result, err
		}
	}

	if baseline == nil {
		self := AuditPair{Before: before, After: before, Objective: objective}
		ref, err := client.Compare(ctx, self, req.BeforeID)
		if err != nil || client.checkBaselineTargets(ctx, self, req, ref) != nil {
			return result, errors.New("qualification baseline is unresolved")
		}
		baseline = &ref
	}
	if baseline.Result != "open" || baseline.Inconclusive != 0 || baseline.Binding != "bound" || baseline.Status != "complete" {
		return result, errCandidateIneligible
	}
	if comparison == nil {
		pair := AuditPair{Before: before, After: after, Objective: objective}
		ref, details, err := client.readQualificationComparison(ctx, pair, req.BeforeID)
		comparison = &qualificationComparison{ref, details, err}
	}
	deciding, details, err := comparison.ref, comparison.details, comparison.err
	if err != nil {
		if errors.Is(err, errAuditMovement) {
			return result, errCandidateIneligible
		}
		return result, err
	}
	if deciding.AfterID != item.AfterID || (q.Comparison.ComparisonID != "" && !reflect.DeepEqual(deciding, q.Comparison)) {
		return result, errors.New("qualification comparison differs from captured evidence")
	}
	if deciding.Binding != "bound" ||
		deciding.Status != "complete" || deciding.Result != "met_in_compared_state" ||
		deciding.Regressions != 0 || deciding.Inconclusive != 0 || len(deciding.Rows) == 0 {
		return result, errCandidateIneligible
	}
	for _, bundle := range []string{before, after} {
		if err := checkQualifiedMemberScope(bundle, req); err != nil {
			return result, err
		}
	}
	result.Rows, err = checkPlannedMovement(details, deciding, req, item.Changes)
	if err != nil {
		return result, err
	}
	result.Reference, result.Replacements = deciding, replacement
	return result, nil
}

func loadQualifyingReplacements(root *os.Root, q qualifiedPatch, req Request, item Item) (map[string][]byte, Request, error) {
	afterReq := req
	afterReq.AssessmentTime = q.AfterAssessed
	afterReq.Inputs = slices.Clone(req.Inputs)
	replacements := make(map[string][]byte, len(item.Changes))
	postImages := make(map[string]string, len(item.Changes))
	remaining := int64(maxTrialArchiveBytes)
	for i, change := range item.Changes {
		receipt := q.Replacements[i]
		if receipt.SHA256 != change.After || !slices.Contains(req.AllowedPaths, change.Path) {
			return nil, Request{}, errors.New("reviewed patch exceeds its qualified path or order")
		}
		data, err := readReceipt(root, receipt, min(remaining, maxFileBytes))
		if err != nil {
			return nil, Request{}, err
		}
		remaining -= int64(len(data))
		replacements[change.Path] = data
		postImages[change.Path] = change.After
	}
	for i, in := range afterReq.Inputs {
		if hash, ok := postImages[in.Path]; ok {
			afterReq.Inputs[i].SHA256 = hash
		}
	}
	return replacements, afterReq, nil
}

func verifyExecutionReceipt(root *os.Root, before, after string, q qualifiedPatch, req Request, item Item, executionSHA string) error {
	// This operator-controlled digest comes from the isolation supervisor. It
	// is independent of the later exact-item approval and of the checkout.
	if q.Execution.SHA256 == "" || q.Execution.SHA256 != executionSHA {
		return errors.New("trusted execution receipt required")
	}
	raw, err := readReceipt(root, q.Execution, documentLimit)
	var execution isolatedExecutionReceipt
	if err != nil || decodeDocument(bytes.NewReader(raw), &execution) != nil {
		return errors.New("could not read the reviewed execution receipt")
	}
	if err := validateExecution(execution, req, Attempt{Recipe: q.Recipe, Target: q.Target}, item.RequestID); err != nil {
		return err
	}
	if !materialized(execution) || execution.AfterID != item.AfterID || !slices.Equal(execution.Changes, item.Changes) {
		return errors.New("execution receipt differs from the qualified trial")
	}
	left, leftErr := frozenCaptureHash(before)
	right, rightErr := frozenCaptureHash(after)
	if leftErr != nil || rightErr != nil || execution.CorpusSHA != left || execution.CorpusSHA != right {
		return errors.New("execution receipt is bound to a different frozen corpus")
	}
	return nil
}
