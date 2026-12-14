package codescan

import (
	"cmp"
	"errors"
	"slices"
)

// Verify recomputes read-only verification from trusted local records.
func Verify(req VerificationRequest) (Verification, error) {
	return verify(req, new(budget))
}

func verify(req VerificationRequest, b *budget) (Verification, error) {
	if err := validateVerificationRequest(req, b); err != nil {
		return Verification{}, err
	}
	result := newVerification(req.Mode)
	if req.CatalogDir == "" || req.ObjectiveRef == "" || len(req.CaptureRefs) == 0 {
		return verificationHold(result, []Hold{{"objective", "trusted_records_required"}}), nil
	}
	catalog, err := openVerificationCatalog(req.CatalogDir, b)
	if err != nil {
		return Verification{}, err
	}
	if catalog.root == nil {
		return verificationHold(result, []Hold{{"objective", "catalog_unavailable"}}), nil
	}
	defer catalog.Close()
	objectives, holds, err := readVerificationObjectives(req, catalog)
	if err != nil {
		return Verification{}, err
	}
	objective := objectives.current
	result.Workflow = objective.Workflow
	if len(holds) > 0 {
		return verificationHold(result, holds), nil
	}
	holds, err = readVerificationExecutions(req, catalog, objectives.steps)
	if err != nil {
		return Verification{}, err
	}
	if len(holds) > 0 {
		return verificationHold(result, holds), nil
	}
	pairs, relationshipHolds, err := verificationPairs(req, catalog)
	if err != nil {
		return Verification{}, err
	}
	captures, bindingHolds, err := verificationBindings(req, b)
	if err != nil {
		return Verification{}, err
	}
	if len(bindingHolds) > 0 {
		return verificationHold(result, append(bindingHolds, relationshipHolds...)), nil
	}
	result.Baseline = &captures[objectives.baseline].pin
	result.Candidate = &captures[len(captures)-1].pin
	carry, carryHolds, err := verificationCarry(captures, b)
	if err != nil {
		return Verification{}, err
	}
	result.CarryForward = carry
	proofs, err := loadVerificationProofs(catalog, req.BehaviorRefs, req.DispositionRefs)
	if err != nil {
		return Verification{}, err
	}
	chain := verificationChain{
		req: req, objective: objective, baseline: objectives.baseline, steps: objectives.steps, captures: captures, reviewed: pairs, budget: b, proofs: proofs,
		computed: map[verificationPairKey]*verificationCompared{}, result: &result,
	}
	if err := chain.build(); err != nil {
		return Verification{}, err
	}
	if len(chain.lineageHolds) > 0 {
		diagnostic := newVerification(req.Mode)
		diagnostic.Workflow = result.Workflow
		return verificationHold(diagnostic, chain.lineageHolds), nil
	}
	retainedHolds, err := chain.checkHistory(catalog)
	if err != nil {
		return Verification{}, err
	}
	dependencyEvidence, err := loadVerificationDependencyEvidence(catalog, req, objective, captures)
	if err != nil {
		return Verification{}, err
	}
	dependency := dependencyEvidence.result(objective.Workflow, req.Mode, req.CaptureRefs[objectives.baseline], req.CaptureRefs[len(captures)-1])
	result.DependencyOpen = append(result.DependencyOpen, dependency.OpenWorkIDs...)
	result.DependencyBaselineOpen = append(result.DependencyBaselineOpen, dependency.BaselineOpenWorkIDs...)
	result.DependencyRefs = append(result.DependencyRefs, dependency.Refs...)
	priorDependencyHolds := chain.priorDependencies(dependencyEvidence)
	dependency.Holds = append(dependency.Holds, priorDependencyHolds...)
	if len(dependencyEvidence.replayed) != 0 {
		dependency.Holds = append(dependency.Holds, Hold{"dependency", "fresh_dependency_execution_required"})
	}
	if len(retainedHolds) > 0 {
		chain.unqualifyHistory()
	}
	if err := chain.finish(append(append(append(relationshipHolds, retainedHolds...), chain.transitionHolds...), carryHolds...), dependency.Holds); err != nil {
		return Verification{}, err
	}
	return result, nil
}

func readVerificationExecutions(req VerificationRequest, c *verificationCatalog, steps []verificationObjective) ([]Hold, error) {
	var holds []Hold
	prior := ""
	for n, ref := range req.CaptureRefs {
		var record verificationCapture
		ok, err := c.read(ref, "capture", &record)
		if err != nil {
			return nil, err
		}
		if !ok {
			holds = append(holds, Hold{ref, "capture_record_unavailable"})
		} else if !record.matches(req.Captures[n]) ||
			string(record.PriorRef) != prior || req.Captures[n].ObjectiveSHA256 != steps[n].ObjectiveSHA256 {
			return nil, errors.New("invalid_reference: conflicting verification execution or predecessor")
		}
		if ok {
			finalStep := n == len(steps)-1 || steps[n].BaselineRef != steps[n+1].BaselineRef
			if finalStep && record.ReviewAt != "" {
				got, _ := parseVerificationReviewInstant(string(record.ReviewAt))
				want, _ := parseVerificationReviewInstant(steps[n].ReviewAt)
				if !got.Equal(want) {
					return nil, errors.New("invalid_reference: capture review instant conflicts with objective")
				}
			}
			steps[n].ReviewAt = string(record.ReviewAt)
		}
		if ok && n == len(req.CaptureRefs)-1 {
			switch {
			case req.Mode == "final" && record.Purpose != "final":
				holds = append(holds, Hold{ref, "final_capture_required"})
			case req.Mode != "final" && record.Purpose == "final":
				holds = append(holds, Hold{ref, "final_capture_not_allowed"})
			}
		}
		prior = ref
	}
	return holds, nil
}

func verificationBindings(req VerificationRequest, b *budget) ([]boundCapture, []Hold, error) {
	captures := make([]boundCapture, len(req.Captures))
	var holds []Hold
	for i, binding := range req.Captures {
		capture, reason, err := loadBoundCapture(binding, b)
		if err != nil {
			return nil, nil, err
		}
		if reason != "" {
			holds = append(holds, Hold{req.CaptureRefs[i], reason})
		}
		captures[i] = capture
	}
	return captures, holds, nil
}

func verificationHold(result Verification, holds []Hold) Verification {
	result.Holds = append(result.Holds, orderedCoverageHolds(holds)...)
	result.NextActions = append(result.NextActions, result.Holds...)
	result.Source.Reasons = result.Holds
	result.Combined.Reasons = result.Holds
	if result.Workflow == "source_only" {
		result.Combined = VerificationReadiness{"unavailable", []Hold{{"dependency", "source_only_objective"}}}
	}
	return result
}

func verificationCarry(captures []boundCapture, b *budget) ([]VerificationCarry, []Hold, error) {
	type key struct{ run, work string }
	byOrigin := map[key]VerificationCarry{}
	runs := make(map[string]bool, len(captures))
	for _, capture := range captures {
		runs[capture.request.RunID] = true
	}
	var holds []Hold
	for _, capture := range captures {
		if err := b.add(len(capture.carry)); err != nil {
			return nil, nil, err
		}
		for _, carry := range capture.carry {
			k := key{str(carry.Origin.RunID), carry.WorkID}
			if previous, known := byOrigin[k]; known && (previous.FindingID != carry.FindingID || str(previous.TicketRef) != str(carry.TicketRef)) {
				return nil, nil, errors.New("invalid_reference: conflicting retained work origin or ticket")
			}
			row := VerificationCarry{carry.Origin, carry.WorkID, carry.FindingID, carry.TicketRef, carry.State}
			if !runs[k.run] || carry.State != "retained" {
				holds = append(holds, Hold{carry.WorkID, "carry_history_reconciliation_required"})
			}
			byOrigin[k] = row
		}
	}
	rows := make([]VerificationCarry, 0, len(byOrigin))
	for _, row := range byOrigin {
		rows = append(rows, row)
	}
	slices.SortFunc(rows, func(a, b VerificationCarry) int {
		return cmp.Or(cmp.Compare(str(a.Origin.RunID), str(b.Origin.RunID)), cmp.Compare(a.WorkID, b.WorkID))
	})
	return rows, holds, nil
}

func (h *verificationChain) priorDependencies(evidence verificationDependencyEvidence) []Hold {
	if h.objective.Workflow == "source_only" {
		return nil
	}
	var holds []Hold
	for start := 0; start < h.baseline; {
		objective := h.steps[start]
		end := start + len(objective.CaptureRefs) - 1
		result := evidence.result(objective.Workflow, "batch", h.req.CaptureRefs[start], h.req.CaptureRefs[end])
		h.result.DependencyBaselineOpen = append(h.result.DependencyBaselineOpen, result.BaselineOpenWorkIDs...)
		h.result.DependencyRefs = append(h.result.DependencyRefs, result.Refs...)
		for _, hold := range result.Holds {
			holds = append(holds, Hold{h.req.CaptureRefs[start], hold.Reason})
		}
		start = end + 1
	}
	h.result.DependencyBaselineOpen = canonicalSet(h.result.DependencyBaselineOpen)
	h.result.DependencyRefs = canonicalSet(h.result.DependencyRefs)
	return holds
}
