package codescan

import (
	"cmp"
	"errors"
	"slices"
)

func (h *verificationChain) decide(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, n int, edgeCoverage, regression, adjacentOpen bool) error {
	row := direct.row
	before := h.req.CaptureRefs[direct.before]
	after := obs.CaptureRef
	hold := func(subject, reason string) { obs.Holds = append(obs.Holds, Hold{subject, reason}) }
	prior := w.history.Observations[len(w.history.Observations)-1]
	w.protectedBranchHeld = false
	defer func() { w.branchBehavior = nil }()
	actionableCount := 0
	protected, reviewCandidate, allProtectedOrReview := false, false, len(obs.CandidateIDs) > 0
	for _, id := range obs.CandidateIDs {
		switch h.byFinding[n][id].Action {
		case "repair":
			actionableCount++
			allProtectedOrReview = false
		case "preserve":
			protected = true
		case "investigate":
			reviewCandidate = true
		default:
			allProtectedOrReview = false
		}
	}
	actionable := actionableCount > 0
	positive := oneOf(row.Outcome, "open", "regressed") && len(row.CoverageChanges) == 0 &&
		oneOf(row.Relation, "matched", "moved", "split", "merged")
	sameExposure := positive && h.sameExposure(w, prior, *obs, direct, n, edgeCoverage)
	w.history.Continuous = w.history.Continuous && sameExposure
	w.changeContinuous = w.changeContinuous && sameExposure
	beforeAction := w.original.Action
	if direct.before != w.start {
		beforeAction = h.byFinding[direct.before][row.Evidence.FindingID].Action
	}
	protectedCounterpart := w.policyWorkID != "" && direct.before == w.policyAnchor &&
		row.WorkID == w.policyWorkID && beforeAction == "preserve"
	investigation := beforeAction == "investigate" || reviewCandidate || hasInvestigationHold(obs.Holds)
	investigated := false
	if investigation {
		review, ok := h.proofs.disposition("investigation", w.history.WorkID, "", direct.pair.ComparisonID, before, after, nil, h.steps[n].ReviewAt)
		if ok {
			investigated = true
			obs.DispositionRefs = append(obs.DispositionRefs, review.Ref)
			obs.Holds = removeHistoryReason(obs.Holds, "review_disposition_required")
		} else {
			w.unresolvedInvestigation = true
		}
	}
	// Each earlier observation keeps the comparison that needed review.
	// A disposition on this comparison cannot satisfy that earlier need.
	if w.unresolvedInvestigation {
		hold(w.history.WorkID, "investigation_review_required")
		w.accepted, w.acceptedRemoval = false, false
	}
	if w.original.Action == "preserve" && len(w.protectedOrigins) == 0 {
		w.protectedOrigins = append(w.protectedOrigins, protectedOrigin{before: w.start, workID: w.original.WorkID, entryID: w.original.EntryID, action: "preserve"})
	}
	hadProtection := len(w.protectedOrigins) > 0
	beforeBranchHolds := len(obs.Holds)
	retained, newProof, related, err := h.trackProtectedOrigins(w, obs, direct, prior, n)
	if err != nil {
		return err
	}
	controlRelation := oneOf(row.Relation, "matched", "moved", "split", "merged")
	continuousControl := retained && controlRelation && edgeCoverage && protected && allProtectedOrReview && beforeBranchHolds == 0
	continuedProtection := continuousControl && len(obs.Holds) == 0
	if hadProtection && (!continuousControl || reviewCandidate) {
		w.measuredProtectionLoss = h.firstMeasuredProtectionLoss(w, prior, obs, direct, n, edgeCoverage)
		w.protectionNeedsProof = true
	}
	if actionable && !w.seenActionable {
		w.seenActionable, w.actionableAnchor = true, n
		if row.Relation == "split" {
			w.actionableSplit = w.splitContinuations
		}
	}
	if actionable && protectedCounterpart && w.policyActionableAnchor <= w.policyAnchor {
		w.policyActionableAnchor = n
		w.policyActionMeasured = direct.pair.MeasuredCoverage && h.adjacent.MeasuredCoverage &&
			edgeCoverage && row.Outcome == "regressed" && len(obs.CandidateIDs) == 1 &&
			reciprocalHistoryEvidence(direct.pair, row, obs.CandidateIDs[0]) &&
			h.measuredPolicyReturn(prior, obs.CandidateIDs[0], n)
		w.actionableSplit = nil
		if row.Relation == "split" {
			w.actionableSplit = w.splitContinuations
		}
	}
	if protectedCounterpart && w.policyActionMeasured && w.policyActionableAnchor < n {
		w.policyActionMeasured = h.continuesPolicyAction(prior, *obs, n)
	}
	if actionable && (oneOf(row.Outcome, "open", "regressed") || adjacentOpen) {
		w.affectedActionable = w.affectedActionable || hadProtection || w.original.Action != "repair" || regression || actionableCount > 1 ||
			oneOf(prior.State, "protected", "ready_for_review", "accepted")
		obs.State = "open"
		if adjacentOpen && !oneOf(row.Outcome, "open", "regressed") {
			hold(w.history.WorkID, "relationship_history_conflict")
		}
		confirmedRecurrence := w.accepted && regression && edgeCoverage && positive ||
			w.acceptedRemoval && positive && direct.pair.MeasuredCoverage
		confirmedLoss := len(w.actionableSplitHolds) == 0 && len(w.actionableSplitPending) == 0 && row.Outcome == "regressed" && edgeCoverage && len(row.CoverageChanges) == 0
		activeLoss := confirmedLoss
		if w.changeBaselineWorkID != "" && n > h.baseline {
			active := h.final.rows[w.changeBaselineWorkID]
			activeLoss = active.Outcome == "regressed" && len(active.CoverageChanges) == 0 && h.final.MeasuredCoverage
		}
		if n > h.baseline && len(w.actionableSplitHolds) == 0 && len(w.actionableSplitPending) == 0 &&
			(confirmedRecurrence || activeLoss || regression && edgeCoverage && h.adjacent.MeasuredCoverage) {
			w.changeProtectionLoss = true
		}
		if confirmedLoss || confirmedRecurrence {
			obs.State = "regressed"
			w.seenRegression = true
		}
		w.accepted, w.acceptedRemoval = false, false
		if risk, ok := h.proofs.disposition("residual", w.history.WorkID, "", direct.pair.ComparisonID, before, after, nil, h.steps[n].ReviewAt); ok {
			obs.State = "residual"
			obs.DispositionRefs = canonicalSet(append(obs.DispositionRefs, risk.Ref))
			obs.Residuals = append(obs.Residuals, HistoryResidual{risk.Ref, risk.Owner, risk.Reason, risk.Scope, risk.ReviewTrigger, risk.ExpiresAt, risk.TriggerCheckedAt})
		}
		return nil
	}
	if w.accepted && !w.acceptedRemoval && (!edgeCoverage || len(row.CoverageChanges) > 0 || row.Relation == "ambiguous" || reviewCandidate) {
		w.accepted = false
	}
	if w.acceptedRemoval && (row.Relation != "missing" || len(row.CoverageChanges) > 0) {
		w.accepted, w.acceptedRemoval = false, false
	}
	recoveredProtection := false
	activeActionable := w.activeActionableAnchor()
	if protectedCounterpart && !w.policyControlProved && activeActionable <= w.policyAnchor && !actionable {
		obs.State = "held"
		hold(w.history.WorkID, "claim_outcome_uncertain")
		return nil
	}
	splitRecovery := (w.original.Action != "repair" || protectedCounterpart) && w.seenActionable && activeActionable < n &&
		(!protectedCounterpart || activeActionable > w.policyAnchor) &&
		w.history.Observations[activeActionable-w.start].Relationship == "split"
	acceptanceMayReplaceProtection := continuedProtection && h.canUseAcceptedRecovery(w, prior, obs, direct, n)
	if !splitRecovery && w.protectionNeedsProof && !acceptanceMayReplaceProtection && retained && protected && allProtectedOrReview && controlRelation {
		if err := h.verifyRetainedProtection(w, obs, related, n); err != nil {
			return err
		}
		if obs.State != "ready_for_review" {
			return nil
		}
		recoveredProtection = true
	}
	switch {
	case protectedCounterpart && !splitRecovery && !actionable:
		if row.Relation == "missing" && len(obs.CandidateIDs) == 0 && len(row.CoverageChanges) == 0 &&
			direct.pair.MeasuredCoverage && h.adjacent.MeasuredCoverage {
			if w.policyActionableAnchor > w.policyAnchor {
				proved, err := h.verifyPolicyActionableAbsence(w, obs, n)
				if err != nil || !proved {
					obs.State = "held"
					return err
				}
			}
			_, err := h.checkWorkBehavior(w, obs, direct, true, false, true, h.steps[n].ReviewAt)
			return err
		}
		if !retained || !continuedProtection || !direct.pair.MeasuredCoverage || !h.adjacent.MeasuredCoverage ||
			!h.positiveControlOutcome(row, n, "unchanged") || !slices.Equal(row.CandidateIDs, obs.CandidateIDs) {
			obs.State = "held"
			hold(w.history.WorkID, "claim_outcome_uncertain")
			return nil
		}
		if !recoveredProtection {
			if _, err := h.checkWorkBehavior(w, obs, direct, false, true, true, h.steps[n].ReviewAt); err != nil {
				return err
			}
		}
		if obs.State == "ready_for_review" && w.policyActionableAnchor > w.policyAnchor {
			return h.verifyActionableRecovery(w, obs, n)
		}
		return nil
	case w.original.Action != "repair" && w.seenActionable || splitRecovery:
		obs.State = "held"
		if !retained || !protected || !allProtectedOrReview {
			w.accepted = false
			hold(w.history.WorkID, "claim_outcome_uncertain")
			return nil
		}
		if splitRecovery {
			return h.verifySplitRecovery(w, obs, direct, prior, related, n)
		}
		err := h.verifyActionableRecovery(w, obs, n)
		if err != nil || !acceptanceMayReplaceProtection || obs.State == "accepted" {
			return err
		}
		w.accepted, w.protectionNeedsProof = false, true
		if obs.State == "held" {
			return nil
		}
		return h.verifyRetainedProtection(w, obs, related, n)
	case investigation:
		controlRequired := w.original.Action == "repair" || hadProtection
		if controlRequired && retained && protected && allProtectedOrReview && controlRelation {
			if w.original.Action != "repair" {
				if !recoveredProtection {
					obs.State = "held"
					if continuedProtection {
						obs.State = "protected"
					}
				}
				return nil
			}
			return h.verifyRepairRecovery(w, obs, direct, n, recoveredProtection)
		}
		obs.State = "held"
		if controlRequired || actionable {
			hold(w.history.WorkID, "claim_outcome_uncertain")
		} else if investigated && len(obs.Holds) == 0 {
			obs.State = "investigated"
			if continuedProtection {
				obs.State = "protected"
			}
		}
	case retained && row.Outcome == "candidate_resolved" && !actionable:
		return h.verifyRepairRecovery(w, obs, direct, n, recoveredProtection)
	case row.Relation == "missing" && len(obs.CandidateIDs) == 0 && len(row.CoverageChanges) == 0 && w.original.Action == "repair":
		if direct.before != w.start && beforeAction != "repair" {
			obs.State = "held"
			hold(w.history.WorkID, "actionable_origin_reconciliation_required")
			return nil
		}
		return h.verifyWorkBehavior(w, obs, direct, true, h.steps[n].ReviewAt)
	case recoveredProtection:
		return nil
	case len(w.protectedOrigins) > 0 && !continuedProtection:
		obs.State = "held"
		hold(w.history.WorkID, "claim_outcome_uncertain")
	case continuedProtection && !actionable:
		obs.State = "protected"
		if hadProtection && newProof {
			obs.State = "ready_for_review"
		}
	case row.Outcome == "unchanged" && !actionable:
		obs.State = itemHistoryState(w.original)
		if obs.State == "open" {
			obs.State = "held"
			hold(w.history.WorkID, "claim_outcome_uncertain")
		}
	default:
		obs.State = "held"
		hold(w.history.WorkID, "claim_outcome_uncertain")
	}
	return nil
}

// A single established control that became affirmatively actionable can be
// restored with discriminating proof from that actionable capture.
func (h *verificationChain) firstMeasuredProtectionLoss(w *trackedScanWork, prior HistoryObservation, obs *HistoryObservation, direct historyRelation, n int, edgeCoverage bool) bool {
	if w.original.Action != "preserve" || w.seenActionable || w.protectionNeedsProof ||
		!edgeCoverage || len(obs.Holds) != 0 ||
		len(w.protectedOrigins) != 1 || len(prior.CandidateIDs) != 1 || len(obs.CandidateIDs) != 1 ||
		direct.row.Outcome != "regressed" || !direct.pair.MeasuredCoverage {
		return false
	}
	origin := w.protectedOrigins[0]
	previous := h.byFinding[n-1][prior.CandidateIDs[0]]
	id := obs.CandidateIDs[0]
	adjacent := h.adjacent.rows[previous.WorkID]
	return origin.before == w.start && origin.workID == w.original.WorkID && previous.Action == "preserve" &&
		h.adjacent.MeasuredCoverage && adjacent.Outcome == "regressed" &&
		reciprocalHistoryEvidence(direct.pair, direct.row, id) && reciprocalHistoryEvidence(h.adjacent, adjacent, id)
}

// A recovered claim requires proof from its actionable occurrence.
func (h *verificationChain) verifyActionableRecovery(w *trackedScanWork, obs *HistoryObservation, n int) error {
	obs.State = "held"
	before := w.activeActionableAnchor()
	if w.policyWorkID != "" && w.policyAnchor > before {
		before = w.policyAnchor
	}
	anchor := w.history.Observations[before-w.start]
	hold := func(reason string) { obs.Holds = append(obs.Holds, Hold{w.history.WorkID, reason}) }
	if !oneOf(anchor.Relationship, "first_seen", "matched", "moved", "split", "merged") ||
		slices.ContainsFunc(anchor.Holds, func(h Hold) bool {
			return oneOf(h.Reason, "relationship_ambiguous", "relationship_history_conflict")
		}) {
		hold("actionable_origin_reconciliation_required")
		return nil
	}
	if err := h.budget.add(len(anchor.CandidateIDs)); err != nil {
		return err
	}
	var original Item
	for _, id := range anchor.CandidateIDs {
		item := h.byFinding[before][id]
		if item.Action != "repair" {
			continue
		}
		if original.WorkID != "" {
			hold("actionable_origin_reconciliation_required")
			return nil
		}
		original = item
	}
	if original.WorkID == "" {
		hold("actionable_origin_reconciliation_required")
		return nil
	}
	pair, err := h.comparison(before, n)
	if err != nil {
		return err
	}
	if pair.ComparisonID != "" && !slices.Contains(obs.ComparisonIDs, pair.ComparisonID) {
		if err := h.budget.add(1); err != nil {
			return err
		}
		obs.ComparisonIDs = append(obs.ComparisonIDs, pair.ComparisonID)
	}
	row := pair.rows[original.WorkID]
	if before == w.policyActionableAnchor && before > w.policyAnchor && !pair.MeasuredCoverage {
		hold("claim_outcome_uncertain")
		return nil
	}
	if err := h.budget.add(len(row.CandidateIDs) + len(row.CoverageChanges) + len(row.Reasons) + len(row.Successors)); err != nil {
		return err
	}
	obs.Holds = append(obs.Holds, row.CoverageChanges...)
	if !oneOf(row.Relation, "matched", "moved", "split", "merged") ||
		!slices.Equal(row.CandidateIDs, obs.CandidateIDs) {
		hold("relationship_history_conflict")
		return nil
	}
	if !h.positiveControlOutcome(row, n, "candidate_resolved") {
		hold("claim_outcome_uncertain")
		return nil
	}
	return h.verifyRepairRecovery(w, obs, historyRelation{row, pair, before}, n, true)
}

func (h *verificationChain) sameExposure(w *trackedScanWork, prior, obs HistoryObservation, direct historyRelation, n int, edgeCoverage bool) bool {
	if !edgeCoverage || len(prior.CandidateIDs) != 1 || len(obs.CandidateIDs) != 1 {
		return false
	}
	id := obs.CandidateIDs[0]
	current := h.byFinding[n][id]
	previous := h.byFinding[n-1][prior.CandidateIDs[0]]
	anchor := w.original
	if w.policyWorkID != "" {
		anchor = h.byFinding[direct.before][direct.row.Evidence.FindingID]
	}
	adjacent := h.adjacent.rows[previous.WorkID]
	return current.Action == "repair" && previous.Action == current.Action && anchor.Action == current.Action &&
		previous.Status == current.Status && anchor.Status == current.Status &&
		direct.row.Outcome == "open" && adjacent.Outcome == "open" &&
		reciprocalHistoryEvidence(direct.pair, direct.row, id) && reciprocalHistoryEvidence(h.adjacent, adjacent, id)
}

func reciprocalHistoryEvidence(pair *verificationCompared, row ComparisonRow, id string) bool {
	if !oneOf(row.Relation, "matched", "moved") ||
		len(row.CoverageChanges) != 0 || len(row.CandidateIDs) != 1 || row.CandidateIDs[0] != id {
		return false
	}
	links := pair.candidates[id].ReverseLinks
	return len(links) == 1 && links[0].WorkID == row.WorkID && oneOf(links[0].Basis, "snapshot", "logical", "reviewed")
}

func hasInvestigationHold(holds []Hold) bool {
	return slices.ContainsFunc(holds, func(hold Hold) bool {
		return oneOf(hold.Reason, "review_disposition_required", "investigation_review_required")
	})
}

func (h *verificationChain) verifyWorkBehavior(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, removal bool, reviewAt string) error {
	_, err := h.checkWorkBehavior(w, obs, direct, removal, false, false, reviewAt)
	return err
}

func (h *verificationChain) checkWorkBehavior(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, removal, retentionOnly, retainedControl bool, reviewAt string) (bool, error) {
	obs.State = "held"
	if slices.ContainsFunc(obs.Holds, func(h Hold) bool {
		return h.Reason != "review_disposition_required" && h.Reason != "investigation_review_required" &&
			(!removal || h.Reason != "claim_missing")
	}) {
		return false, nil
	}
	before, after := h.req.CaptureRefs[direct.before], obs.CaptureRef
	comparison := direct.pair.ComparisonID
	callerInventory := false
	actionableCaller := ""
	if !retentionOnly && !retainedControl && w.original.Action != "repair" && w.seenActionable &&
		!(w.actionableSplit != nil && direct.row.Relation == "split" && direct.before < w.activeActionableAnchor()) {
		actionableCaller = direct.row.Evidence.EntryID
	}
	actionableInventory := actionableCaller == ""
	actionableDiscrimination := false
	complete := len(w.contract.Callers) > 0
	repairAcceptance := !retentionOnly && (w.original.Action == "repair" || w.seenActionable)
	allAccepted := complete && repairAcceptance
	var callerBehavior [][]string
	var removalBehaviorRefs []string
	for _, caller := range w.contract.Callers {
		if caller.Caller == w.original.EntryID {
			callerInventory = true
		}
		if caller.Caller == actionableCaller {
			actionableInventory = true
		}
		evidence, err := h.scanCallerBehavior(w, caller, obs, direct.before, retainedControl)
		if err != nil {
			return false, err
		}
		refs, ok, discriminating := evidence.refs, evidence.complete, evidence.discriminating
		if removal {
			callerBehavior = append(callerBehavior, refs)
			removalBehaviorRefs = append(removalBehaviorRefs, refs...)
		} else if _, recorded := w.branchBehavior[branchBehaviorKey{caller.Caller, obs.CaptureRef, direct.before, retainedControl}]; !recorded {
			obs.BehaviorRefs = append(obs.BehaviorRefs, refs...)
		}
		if !ok {
			complete = false
			obs.Holds = append(obs.Holds, Hold{caller.Caller, "behavior_assertions_required"})
			continue
		}
		if caller.Caller == actionableCaller || actionableCaller == "" && caller.Caller == w.original.EntryID {
			actionableDiscrimination = discriminating
		}
		if !repairAcceptance {
			continue
		}
		if accept, ok := h.proofs.disposition("accept_repair", w.history.WorkID, caller.Caller, comparison, before, after, refs, reviewAt); ok {
			obs.DispositionRefs = append(obs.DispositionRefs, accept.Ref)
		} else {
			allAccepted = false
		}
	}
	if !callerInventory {
		complete = false
		obs.Holds = append(obs.Holds, Hold{w.original.EntryID, "caller_inventory_required"})
	}
	if !actionableInventory && actionableCaller != w.original.EntryID {
		complete = false
		obs.Holds = append(obs.Holds, Hold{actionableCaller, "caller_inventory_required"})
	}
	if removal {
		removalBehaviorRefs = canonicalSet(removalBehaviorRefs)
		if len(obs.BehaviorRefs) == 0 {
			obs.BehaviorRefs = removalBehaviorRefs
		} else {
			if err := h.budget.add(len(removalBehaviorRefs)); err != nil {
				return false, err
			}
			obs.BehaviorRefs = append(obs.BehaviorRefs, removalBehaviorRefs...)
		}
	}
	obs.BehaviorRefs = canonicalSet(obs.BehaviorRefs)
	obs.DispositionRefs = canonicalSet(obs.DispositionRefs)
	if !complete || hasInvestigationHold(obs.Holds) {
		return false, nil
	}
	if removal {
		reviewed, err := h.reviewRemoval(w, obs, direct, before, after, reviewAt, removalBehaviorRefs, callerBehavior)
		if err != nil {
			return false, err
		}
		if reviewed == nil {
			obs.Holds = append(obs.Holds, Hold{w.history.WorkID, "reviewed_removal_required"})
			return false, nil
		}
		obs.State = "ready_for_review"
		w.protectionNeedsProof = false
		w.actionableSplitPending = nil
		w.accepted, w.acceptedRemoval, w.removalReview = allAccepted, allAccepted, reviewed
		if allAccepted {
			obs.State = "accepted"
		}
		obs.Holds = removeHistoryReason(obs.Holds, "claim_missing")
		return false, nil
	}
	obs.State = "ready_for_review"
	w.protectionNeedsProof = false
	if allAccepted {
		w.accepted, w.acceptedRemoval = true, false
		obs.State = "accepted"
	}
	return actionableDiscrimination, nil
}

func (h *verificationChain) reviewRemoval(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, before, after, reviewAt string, removalBehaviorRefs []string, callerBehavior [][]string) (*verificationDisposition, error) {
	comparison := direct.pair.ComparisonID
	removal, ok := h.proofs.disposition("remove", w.history.WorkID, "", comparison, before, after, removalBehaviorRefs, reviewAt)
	if !ok || removal.OriginFindingID != w.history.FindingID {
		return nil, nil
	}
	if err := h.budget.add(len(removal.ReplacementFindingIDs) + len(removal.ContinuedCallers)); err != nil {
		return nil, err
	}
	for _, finding := range removal.ReplacementFindingIDs {
		candidate, ok := direct.pair.candidates[finding]
		if !ok || candidate.Action != "preserve" || !direct.pair.MeasuredCoverage {
			return nil, nil
		}
	}
	for _, caller := range removal.ContinuedCallers {
		if _, ok := slices.BinarySearchFunc(w.contract.Callers, caller, func(item verificationCaller, id string) int { return cmp.Compare(item.Caller, id) }); !ok {
			return nil, nil
		}
	}
	for i, caller := range w.contract.Callers {
		if _, continues := slices.BinarySearch(removal.ContinuedCallers, caller.Caller); continues {
			continue
		}
		retire, ok := h.proofs.disposition("retire", w.history.WorkID, caller.Caller, comparison, before, after, callerBehavior[i], reviewAt)
		if !ok {
			return nil, nil
		}
		obs.DispositionRefs = append(obs.DispositionRefs, retire.Ref)
	}
	obs.DispositionRefs = canonicalSet(append(obs.DispositionRefs, removal.Ref))
	return &removal, nil
}

func removeHistoryReason(holds []Hold, reason string) []Hold {
	return slices.DeleteFunc(holds, func(h Hold) bool { return h.Reason == reason })
}

func (h *verificationChain) finish(global, dependency []Hold) error {
	result := h.result
	source := append([]Hold{}, global...)
	finalBinding := h.captures[len(h.captures)-1].request
	if h.req.Mode != "batch" || len(h.work) == 0 {
		if finalBinding.ScopeSHA256 != h.objective.ScopeSHA256 || !h.final.MeasuredCoverage {
			source = append(source, Hold{"coverage", "complete_comparable_scope_required"})
		}
	} else {
		for _, coverage := range h.final.CoverageChanges {
			if oneOf(coverage.Reason, "scanner_changed", "checks_changed", "judgment_policy_changed", "discovery_policy_changed", "judgment_caps_changed", "runner_scope_changed", "sensitive_fields_changed") {
				source = append(source, Hold{coverage.Subject, coverage.Reason})
			}
		}
	}
	selected := make(map[string]bool, len(h.req.WorkIDs))
	for _, work := range h.req.WorkIDs {
		selected[work] = true
	}
	for _, work := range h.work {
		row := work.history
		delete(selected, row.WorkID)
		obs := row.Observations[len(row.Observations)-1]
		inMode := h.inScope(work, obs)
		transition := work.affectedActionable && oneOf(work.original.Action, "context", "investigate")
		addition := work.start > 0 && oneOf(work.original.Action, "repair", "investigate")
		if transition && (h.req.Mode != "change" || work.actionableAnchor > h.baseline) ||
			addition && (h.req.Mode != "change" || work.start > h.baseline) {
			result.New = append(result.New, row.WorkID)
		}
		if work.seenRegression {
			result.Regressed = append(result.Regressed, row.WorkID)
		}
		if h.req.Mode == "change" && work.changeProtectionLoss {
			source = append(source, Hold{row.WorkID, "investigate_regression"})
		}
		if hasInvestigationHold(obs.Holds) || work.original.Action == "investigate" && len(row.Observations) == 1 {
			result.Investigations = append(result.Investigations, row.WorkID)
		}
		if row.State == "accepted" {
			result.RepairsAccepted++
		}
		if !inMode && oneOf(row.State, "open", "held", "regressed") {
			result.Debt = append(result.Debt, row.WorkID)
		}
		if inMode {
			source = append(source, obs.Holds...)
			switch row.State {
			case "open":
				source = append(source, Hold{row.WorkID, "repair_and_rescan"})
			case "held":
				source = append(source, Hold{row.WorkID, "reconcile_evidence"})
			case "regressed":
				source = append(source, Hold{row.WorkID, "investigate_regression"})
			case "residual":
				if h.req.Mode == "change" && (!work.changeContinuous || work.start > h.baseline) {
					source = append(source, Hold{row.WorkID, "repair_and_rescan"})
				}
			}
		}
		result.History = append(result.History, row)
	}
	if len(selected) > 0 {
		return errors.New("invalid_reference: verification selection names unknown work")
	}
	h.finishReadiness(source, dependency)
	return nil
}

func (h *verificationChain) inScope(w trackedScanWork, obs HistoryObservation) bool {
	if h.req.Mode == "change" {
		openDebt := obs.State == "open" || w.changeBaselineWorkID != "" && obs.State == "regressed"
		unchanged := w.start <= h.baseline && w.changeContinuous && openDebt && len(obs.Holds) == 0
		return !unchanged
	}
	if h.req.Mode == "batch" && len(h.req.WorkIDs) > 0 {
		_, selected := slices.BinarySearch(h.req.WorkIDs, w.history.WorkID)
		return selected || w.start > 0 || w.seenRegression || w.affectedActionable || w.protectedBranchHeld ||
			len(w.protectedOrigins) > 0 && oneOf(obs.State, "held", "open") ||
			w.original.Action != "investigate" && hasInvestigationHold(obs.Holds)
	}
	return true
}

func (h *verificationChain) finishReadiness(source, dependency []Hold) {
	r := h.result
	slices.SortFunc(r.History, func(a, b WorkHistory) int {
		if a.WorkID < b.WorkID {
			return -1
		}
		if a.WorkID > b.WorkID {
			return 1
		}
		return 0
	})
	r.New = canonicalSet(r.New)
	r.Regressed = canonicalSet(r.Regressed)
	r.Investigations = canonicalSet(r.Investigations)
	r.Debt = canonicalSet(r.Debt)
	source = orderedCoverageHolds(source)
	r.Source = VerificationReadiness{"ready_for_review", source}
	if len(source) > 0 {
		r.Source.State = "held"
	} else if len(r.History) == 0 && h.final.MeasuredCoverage {
		r.Source.State = "no_findings_in_scope"
	} else if slices.ContainsFunc(r.History, func(row WorkHistory) bool { return row.State == "residual" }) {
		r.Source.State = "ready_for_review_with_residuals"
	}
	r.Holds = orderedCoverageHolds(append(append([]Hold{}, source...), dependency...))
	r.NextActions = append(r.NextActions, r.Holds...)
	if r.Workflow == "source_only" {
		r.Combined = VerificationReadiness{"unavailable", []Hold{{"dependency", "source_only_objective"}}}
	} else {
		r.Combined = VerificationReadiness{r.Source.State, r.Holds}
		if len(dependency) > 0 {
			r.Combined.State = "held"
		}
	}
}
