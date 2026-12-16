package codescan

import (
	"errors"
	"slices"
)

type verificationObjectives struct {
	current  verificationObjective
	baseline int
	steps    []verificationObjective
}

func readVerificationObjectives(req VerificationRequest, c *verificationCatalog) (verificationObjectives, []Hold, error) {
	chain := verificationObjectives{steps: make([]verificationObjective, len(req.Captures))}
	end := len(req.Captures)
	ref := req.ObjectiveRef
	visited := map[string]bool{}
	for end > 0 {
		if ref == "" {
			return chain, nil, errors.New("invalid_reference: verification objective skips retained captures")
		}
		if visited[ref] {
			return chain, nil, errors.New("invalid_reference: cyclic verification objectives")
		}
		visited[ref] = true
		var objective verificationObjective
		ok, err := c.read(ref, "objective", &objective)
		if err != nil {
			return chain, nil, err
		}
		if !ok {
			return chain, []Hold{{ref, "objective_unavailable"}}, nil
		}
		if !objective.valid() || objective.RepositoryID != req.RepositoryID || len(objective.CaptureRefs) > end {
			return chain, nil, errors.New("invalid_reference: verification objective conflicts with trusted record")
		}
		start := end - len(objective.CaptureRefs)
		if start == end || objective.BaselineRef != req.CaptureRefs[start] ||
			!slices.Equal(objective.CaptureRefs, req.CaptureRefs[start:end]) ||
			objective.ObjectiveSHA256 != req.Captures[start].ObjectiveSHA256 || objective.ScopeSHA256 != req.Captures[start].ScopeSHA256 ||
			!fullCoverageSelection(*req.Captures[start].ExpectedScope) {
			return chain, nil, errors.New("invalid_reference: verification baseline conflicts with trusted full scope")
		}
		if objective.Workflow == "" {
			objective.Workflow = "combined"
		}
		if end == len(req.Captures) {
			chain.current, chain.baseline = objective, start
		}
		for i := start; i < end; i++ {
			chain.steps[i] = objective
		}
		end, ref = start, objective.PredecessorRef
	}
	if ref != "" {
		return chain, nil, errors.New("invalid_reference: predecessor lies outside retained verification chain")
	}
	return chain, nil, nil
}

func (h *verificationChain) reconcilePredecessor(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, n int, previous HistoryObservation, wasAccepted bool) error {
	if w.start >= n || h.steps[n].BaselineRef == h.steps[n-1].BaselineRef {
		return nil
	}
	if h.bridgeMeasured {
		return h.reconcilePolicyBridge(w, obs, n, previous, wasAccepted)
	}
	refs := h.req.CaptureRefs
	review, ok := h.proofs.disposition("reconcile", w.history.WorkID, "", direct.pair.ComparisonID, refs[direct.before], refs[n], nil, h.steps[n].ReviewAt)
	if !ok || review.OriginFindingID != w.history.FindingID || !slices.Equal(review.ReplacementFindingIDs, obs.CandidateIDs) ||
		direct.row.Relation == "ambiguous" || !direct.pair.MeasuredCoverage {
		h.transitionHolds = append(h.transitionHolds, Hold{w.history.WorkID, "predecessor_reconciliation_required"})
		return nil
	}
	if err := h.budget.add(len(review.ContinuedCallers)); err != nil {
		return err
	}
	if !continuedCallerInventory(w.contract, review.ContinuedCallers) {
		h.transitionHolds = append(h.transitionHolds, Hold{w.history.WorkID, "predecessor_caller_inventory_changed"})
		return nil
	}
	obs.DispositionRefs = canonicalSet(append(obs.DispositionRefs, review.Ref))
	return nil
}

func (h *verificationChain) measurePolicyBridge(n int) (bool, error) {
	before, after := h.captures[n-1].pin.Tree, h.captures[n].pin.Tree
	if str(before) == "" || str(before) != str(after) {
		return false, nil
	}
	for _, capture := range h.captures[n-1 : n+1] {
		coverage, err := compareCoverage(capture, capture, h.budget)
		if err != nil || !coverage.measured {
			return false, err
		}
	}
	return true, nil
}

func (h *verificationChain) reconcilePolicyBridge(w *trackedScanWork, obs *HistoryObservation, n int, previous HistoryObservation, wasAccepted bool) error {
	fail := func() {
		h.transitionHolds = append(h.transitionHolds, Hold{w.history.WorkID, "policy_bridge_reconciliation_required"})
	}
	if len(previous.CandidateIDs) != 1 || len(obs.CandidateIDs) != 1 {
		fail()
		return nil
	}
	oldID, newID := previous.CandidateIDs[0], obs.CandidateIDs[0]
	oldItem := h.byFinding[n-1][oldID]
	if h.bridgePriorUses[oldID] > 1 || !reciprocalHistoryMatch(h.adjacent, oldItem.WorkID, newID) {
		fail()
		return nil
	}
	refs := h.req.CaptureRefs
	review, ok := h.proofs.disposition("reconcile", w.history.WorkID, "", h.adjacent.ComparisonID, refs[n-1], refs[n], nil, h.steps[n].ReviewAt)
	if !ok || review.OriginFindingID != w.history.FindingID || !slices.Equal(review.ReplacementFindingIDs, obs.CandidateIDs) {
		fail()
		return nil
	}
	if err := h.budget.add(len(review.ContinuedCallers)); err != nil {
		return err
	}
	if !continuedCallerInventory(w.contract, review.ContinuedCallers) {
		fail()
		return nil
	}
	item := h.byFinding[n][newID]
	repairRequired := w.original.Action == "repair" || w.seenActionable
	priorBridge := w.policyAnchor == n-1 && w.policyWorkID == oldItem.WorkID && w.policyControlProved
	established := oldItem.Action == "preserve" && (priorBridge ||
		oneOf(previous.State, "accepted", "ready_for_review", "protected") && len(previous.Holds) == 0)
	w.policyControlProved = item.Action == "preserve" && (!repairRequired || established)
	w.policyAnchor, w.policyWorkID = n, item.WorkID
	w.accepted, w.acceptedRemoval = wasAccepted && item.Action == "preserve", false
	obs.DispositionRefs = canonicalSet(append(obs.DispositionRefs, review.Ref))
	return nil
}

func continuedCallerInventory(work verificationWork, reviewed []string) bool {
	if len(work.Callers) != len(reviewed) {
		return false
	}
	for i, caller := range work.Callers {
		if caller.Caller != reviewed[i] {
			return false
		}
	}
	return true
}

func evaluatorCoverageChanged(change CoverageChange) bool {
	return oneOf(change.Reason, "scanner_changed", "checks_changed", "judgment_policy_changed",
		"judgment_caps_changed", "discovery_policy_changed", "runner_scope_changed", "sensitive_fields_changed")
}

func (h *verificationChain) indexBridgePriorUses() error {
	h.bridgePriorUses = make(map[string]int, len(h.work))
	for i := range h.work {
		observations := h.work[i].history.Observations
		priorIDs := observations[len(observations)-1].CandidateIDs
		if err := h.budget.add(len(priorIDs)); err != nil {
			return err
		}
		for _, id := range priorIDs {
			h.bridgePriorUses[id]++
		}
	}
	return nil
}
