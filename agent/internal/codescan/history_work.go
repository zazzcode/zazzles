package codescan

import (
	"cmp"
	"slices"
)

func historyObservation(ref string, pin Pins) HistoryObservation {
	return HistoryObservation{CaptureRef: ref, Pins: pin, CandidateIDs: []string{}, ComparisonIDs: []string{},
		Holds: []Hold{}, BehaviorRefs: []string{}, DispositionRefs: []string{}, ReverseLinks: []HistoryReverseLink{}, Residuals: []HistoryResidual{}}
}

func itemHistoryState(item Item) string {
	switch item.Action {
	case "repair":
		return "open"
	case "investigate":
		return "held"
	case "preserve":
		return "protected"
	default:
		return "context"
	}
}

func (h *verificationChain) addWork(n int, item Item, classification string) error {
	if err := h.budget.add(1); err != nil {
		return err
	}
	capture := h.captures[n]
	obs := historyObservation(h.req.CaptureRefs[n], capture.pin)
	obs.CandidateIDs = append(obs.CandidateIDs, item.FindingID)
	obs.Relationship, obs.State = "first_seen", itemHistoryState(item)
	if n > 0 && h.adjacent.ComparisonID != "" {
		obs.ComparisonIDs = append(obs.ComparisonIDs, h.adjacent.ComparisonID)
	}
	work := h.inventory[item.WorkID]
	row := WorkHistory{WorkID: item.WorkID, FindingID: item.FindingID, Origin: capture.pin, FirstSeen: obs.CaptureRef,
		TicketRef: work.Ticket, Classification: classification, State: obs.State, Continuous: item.Action == "repair", Observations: []HistoryObservation{obs}}
	h.work = append(h.work, trackedScanWork{history: row, original: item, start: n, contract: work, changeContinuous: n == h.baseline && item.Action == "repair"})
	return nil
}

type historyRelation struct {
	row    ComparisonRow
	pair   *verificationCompared
	before int
}

func (h *verificationChain) step(n int, adjacent *verificationCompared) error {
	if err := h.budget.add(len(h.work) + len(adjacent.CoverageChanges)); err != nil {
		return err
	}
	evaluatorChanged := adjacent.EvaluationOnly || slices.ContainsFunc(adjacent.CoverageChanges, evaluatorCoverageChanged)
	if evaluatorChanged && !h.bridgeMeasured {
		h.transitionHolds = append(h.transitionHolds, Hold{h.req.CaptureRefs[n], "policy_bridge_coverage_required"})
	}
	if h.bridgeMeasured {
		if err := h.indexBridgePriorUses(); err != nil {
			return err
		}
	}
	observed := make(map[string]bool, len(h.byFinding[n]))
	for i := range h.work {
		work := &h.work[i]
		direct, err := h.comparison(work.start, n)
		if err != nil || len(h.lineageHolds) > 0 {
			return err
		}
		origin := historyRelation{direct.rows[work.history.WorkID], direct, work.start}
		primary := origin
		if work.policyWorkID != "" {
			anchor, err := h.comparison(work.policyAnchor, n)
			if err != nil || len(h.lineageHolds) > 0 {
				return err
			}
			primary = historyRelation{anchor.rows[work.policyWorkID], anchor, work.policyAnchor}
		}
		wasAccepted, wasRemoval, priorRemoval := work.accepted, work.acceptedRemoval, work.removalReview
		prior := work.history.Observations[len(work.history.Observations)-1]
		obs := historyObservation(h.req.CaptureRefs[n], h.captures[n].pin)
		obs.Relationship = primary.row.Relation
		obs.ComparisonIDs = append(obs.ComparisonIDs, direct.ComparisonID)
		if adjacent.ComparisonID != direct.ComparisonID {
			obs.ComparisonIDs = append(obs.ComparisonIDs, adjacent.ComparisonID)
		}
		if primary.pair.ComparisonID != direct.ComparisonID && primary.pair.ComparisonID != adjacent.ComparisonID {
			obs.ComparisonIDs = append(obs.ComparisonIDs, primary.pair.ComparisonID)
		}
		if err := h.addObservationEdges(&obs, primary, observed); err != nil {
			return err
		}
		adjacentRegression, adjacentOpen := false, false
		edgeCoverage := len(prior.CandidateIDs) > 0
		for _, id := range prior.CandidateIDs {
			item := h.byFinding[n-1][id]
			next := historyRelation{adjacent.rows[item.WorkID], adjacent, n - 1}
			if len(next.row.CandidateIDs) == 0 || len(next.row.CoverageChanges) > 0 || next.row.Relation == "ambiguous" {
				edgeCoverage = false
			}
			if oneOf(next.row.Outcome, "open", "regressed") {
				adjacentOpen = true
			}
			if next.row.Outcome == "regressed" {
				adjacentRegression = true
			}
			if adjacent.ComparisonID != primary.pair.ComparisonID {
				if err := h.addObservationEdges(&obs, next, observed); err != nil {
					return err
				}
			}
		}
		obs.CandidateIDs = canonicalSet(obs.CandidateIDs)
		slices.SortFunc(obs.ReverseLinks, compareHistoryReverseLinks)
		obs.ReverseLinks = slices.Compact(obs.ReverseLinks)
		if h.steps[n].BaselineRef != h.steps[n-1].BaselineRef {
			changed, err := h.joinInventory(work, obs.CandidateIDs, n)
			if err != nil {
				return err
			}
			if changed {
				work.accepted, work.acceptedRemoval, wasAccepted = false, false, false
			}
		}
		if err := h.budget.add(len(work.contractHolds)); err != nil {
			return err
		}
		obs.Holds = append(obs.Holds, work.contractHolds...)
		previousChangeContinuity := work.changeContinuous
		if err := h.decide(work, &obs, primary, n, edgeCoverage, adjacentRegression, adjacentOpen); err != nil {
			return err
		}
		if work.unresolvedInvestigation && !oneOf(obs.State, "open", "regressed", "residual") {
			obs.State = "held"
		}
		if obs.State != "accepted" {
			work.accepted, work.acceptedRemoval = false, false
			if wasAccepted && wasRemoval && h.continuesAcceptedAbsence(prior, obs, primary, priorRemoval, work.removalReview) {
				work.accepted, work.acceptedRemoval = true, true
			}
			if wasAccepted && !wasRemoval {
				continued, err := h.continuesAcceptedProtection(work, prior, obs, primary, n)
				if err != nil {
					return err
				}
				work.accepted = continued
			}
		}
		beforeReconciliation := len(h.transitionHolds)
		canReconcile := !evaluatorChanged || h.bridgeMeasured
		if canReconcile {
			if err := h.reconcilePredecessor(work, &obs, primary, n, prior, wasAccepted && !work.unresolvedInvestigation && len(work.actionableSplitHolds) == 0 && len(work.actionableSplitPending) == 0); err != nil {
				return err
			}
		}
		if !canReconcile || beforeReconciliation != len(h.transitionHolds) {
			work.accepted, work.acceptedRemoval = false, false
		}
		if work.changeBaselineWorkID != "" && n > h.baseline {
			work.changeContinuous = previousChangeContinuity && h.sameChangeExposure(work, prior, obs, n, edgeCoverage)
		}
		obs.BehaviorRefs = canonicalSet(obs.BehaviorRefs)
		obs.Holds = orderedCoverageHolds(obs.Holds)
		work.history.Observations = append(work.history.Observations, obs)
		work.history.State = obs.State
		if n == h.baseline {
			previousWorkID := prevWorkID(h.byFinding[n-1], prior)
			reconciled := canReconcile && beforeReconciliation == len(h.transitionHolds)
			work.changeContinuous = h.transitionContinuity(n, previousWorkID, work, obs, primary, adjacent, edgeCoverage, reconciled)
			if h.req.Mode == "change" {
				work.changeContinuous = false
				if reconciled {
					h.anchorChangeBaseline(work, obs, n, previousWorkID, primary, adjacent, edgeCoverage)
				}
			}
		}
	}
	if err := h.budget.add(len(adjacent.New)); err != nil {
		return err
	}
	classified := make(map[string]string, len(adjacent.New))
	for _, entry := range adjacent.New {
		classified[entry.FindingID] = entry.Classification
	}
	for _, item := range h.captures[n].items {
		if observed[item.FindingID] {
			continue
		}
		class := classified[item.FindingID]
		switch {
		case class == "" || len(item.Claim.Unknowns) > 0:
			class = "unclassified"
		case adjacent.EvaluationOnly:
			class = "newly_detectable"
		case class == "introduced" && !adjacent.MeasuredCoverage:
			class = "newly_observed"
		}
		if err := h.addWork(n, item, class); err != nil {
			return err
		}
	}

	return nil
}

func compareHistoryReverseLinks(a, b HistoryReverseLink) int {
	return cmp.Or(cmp.Compare(a.FindingID, b.FindingID), cmp.Compare(a.WorkID, b.WorkID), cmp.Compare(a.Basis, b.Basis))
}

func prevWorkID(items map[string]Item, prior HistoryObservation) string {
	if len(prior.CandidateIDs) != 1 {
		return ""
	}
	return items[prior.CandidateIDs[0]].WorkID
}

func (h *verificationChain) transitionContinuity(n int, previousWorkID string, work *trackedScanWork, obs HistoryObservation,
	primary historyRelation, adjacent *verificationCompared, covered, reconciled bool) bool {
	if !reconciled || len(obs.CandidateIDs) != 1 || len(work.contractHolds) > 0 {
		return false
	}
	current := obs.CandidateIDs[0]
	if work.policyWorkID != "" && work.policyAnchor == n {
		return h.byFinding[n][current].Action == "repair"
	}
	return covered && obs.State == "open" && len(obs.Holds) == 0 &&
		reciprocalHistoryMatch(primary.pair, primary.row.WorkID, current) &&
		reciprocalHistoryMatch(adjacent, previousWorkID, current)
}

func reciprocalHistoryMatch(pair *verificationCompared, workID, candidateID string) bool {
	row, exists := pair.rows[workID]
	if !exists || !oneOf(row.Relation, "moved", "matched") || len(row.CandidateIDs) != 1 || row.CandidateIDs[0] != candidateID {
		return false
	}
	reverse := pair.candidates[candidateID].ReverseLinks
	return len(reverse) == 1 && reverse[0].WorkID == workID
}

func (h *verificationChain) addObservationEdges(obs *HistoryObservation, relation historyRelation, observed map[string]bool) error {
	row := relation.row
	if err := h.budget.add(len(row.CoverageChanges) + len(row.Reasons) + len(row.CandidateIDs)); err != nil {
		return err
	}
	for _, id := range row.CandidateIDs {
		links := relation.pair.candidates[id].ReverseLinks
		if err := h.budget.add(len(links)); err != nil {
			return err
		}
		obs.CandidateIDs = append(obs.CandidateIDs, id)
		observed[id] = true
		for _, link := range links {
			obs.ReverseLinks = append(obs.ReverseLinks, HistoryReverseLink{id, link.WorkID, link.Basis})
		}
	}
	obs.Holds = append(obs.Holds, row.CoverageChanges...)
	for _, reason := range row.Reasons {
		if !oneOf(reason, "positive_protection", "context_preserved", "actionable_successor", "protection_lost", "cited_source_unchanged") {
			obs.Holds = append(obs.Holds, Hold{row.WorkID, reason})
		}
	}
	return nil
}

func (h *verificationChain) canUseAcceptedRecovery(w *trackedScanWork, prior HistoryObservation, obs *HistoryObservation, direct historyRelation, n int) bool {
	if !w.measuredProtectionLoss || !w.seenActionable || n != w.actionableAnchor+1 ||
		len(w.protectedOrigins) != 1 || len(prior.CandidateIDs) != 1 || len(obs.CandidateIDs) != 1 ||
		!direct.pair.MeasuredCoverage || !h.adjacent.MeasuredCoverage {
		return false
	}
	actionable := h.byFinding[n-1][prior.CandidateIDs[0]]
	next := h.adjacent.rows[actionable.WorkID]
	id := obs.CandidateIDs[0]
	return direct.row.Outcome == "unchanged" && next.Outcome == "candidate_resolved" &&
		reciprocalHistoryEvidence(direct.pair, direct.row, id) && reciprocalHistoryEvidence(h.adjacent, next, id)
}

func (h *verificationChain) verifyRepairRecovery(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, n int, requireChange bool) error {
	discriminating, err := h.checkWorkBehavior(w, obs, direct, false, false, false, h.steps[n].ReviewAt)
	if err != nil || !requireChange || obs.State == "held" || discriminating {
		return err
	}
	caller := w.original.EntryID
	if w.original.Action != "repair" && direct.row.Evidence.EntryID != "" {
		caller = direct.row.Evidence.EntryID
	}
	w.accepted, w.protectionNeedsProof = false, true
	obs.State = "held"
	obs.Holds = append(obs.Holds, Hold{caller, "behavior_assertions_required"})
	return nil
}

func (h *verificationChain) anchorChangeBaseline(w *trackedScanWork, obs HistoryObservation, n int, previousWorkID string,
	primary historyRelation, adjacent *verificationCompared, covered bool) {
	if len(obs.CandidateIDs) != 1 || len(w.contractHolds) > 0 {
		return
	}
	id := obs.CandidateIDs[0]
	bridged := w.policyWorkID != "" && w.policyAnchor == n
	if !bridged && (!covered || len(obs.Holds) > 0 || !primary.pair.MeasuredCoverage || !adjacent.MeasuredCoverage ||
		!reciprocalHistoryEvidence(primary.pair, primary.row, id) ||
		!reciprocalHistoryEvidence(adjacent, adjacent.rows[previousWorkID], id)) {
		return
	}
	item := h.byFinding[n][id]
	w.changeBaselineWorkID = item.WorkID
	w.changeContinuous = item.Action == "repair"
}

func (h *verificationChain) sameChangeExposure(w *trackedScanWork, prior, obs HistoryObservation, n int, covered bool) bool {
	if !covered || len(obs.Holds) != 0 || len(prior.CandidateIDs) != 1 || len(obs.CandidateIDs) != 1 ||
		!h.final.MeasuredCoverage || !h.adjacent.MeasuredCoverage {
		return false
	}
	id := obs.CandidateIDs[0]
	current := h.byFinding[n][id]
	previous := h.byFinding[n-1][prior.CandidateIDs[0]]
	active := h.final.rows[w.changeBaselineWorkID]
	baseline := h.byFinding[h.baseline][active.Evidence.FindingID]
	adjacent := h.adjacent.rows[previous.WorkID]
	return current.Action == "repair" && previous.Action == current.Action && baseline.Action == current.Action &&
		previous.Status == current.Status && baseline.Status == current.Status && active.Outcome == "open" && adjacent.Outcome == "open" &&
		reciprocalHistoryEvidence(h.final, active, id) && reciprocalHistoryEvidence(h.adjacent, adjacent, id)
}

// A prior acceptance supports recurrence only while the same measured
// protections continue. It never supplies a disposition for this capture.
func (h *verificationChain) continuesAcceptedProtection(w *trackedScanWork, prior, obs HistoryObservation, direct historyRelation, n int) (bool, error) {
	qualifiedBridge := w.policyWorkID != "" && w.policyAnchor == n-1 && direct.before == w.policyAnchor &&
		direct.row.WorkID == w.policyWorkID && !slices.ContainsFunc(prior.Holds, func(hold Hold) bool {
		return hold.Reason != "claim_outcome_uncertain" && !evaluatorCoverageChanged(CoverageChange{Reason: hold.Reason})
	})
	if !qualifiedBridge && (!oneOf(prior.State, "accepted", "ready_for_review", "protected") || len(prior.Holds) != 0) ||
		!oneOf(obs.State, "ready_for_review", "protected") || len(obs.Holds) != 0 ||
		!direct.pair.MeasuredCoverage || !h.adjacent.MeasuredCoverage ||
		len(direct.row.CoverageChanges) != 0 || !oneOf(direct.row.Relation, "matched", "moved", "split", "merged") ||
		len(prior.CandidateIDs) == 0 || len(prior.CandidateIDs) != len(obs.CandidateIDs) ||
		!slices.Equal(direct.row.CandidateIDs, obs.CandidateIDs) {
		return false, nil
	}
	if err := h.budget.add(len(prior.CandidateIDs)); err != nil {
		return false, err
	}
	for _, id := range prior.CandidateIDs {
		item := h.byFinding[n-1][id]
		row := h.adjacent.rows[item.WorkID]
		if item.Action != "preserve" || row.Outcome != "unchanged" || len(row.CandidateIDs) != 1 ||
			!reciprocalHistoryEvidence(h.adjacent, row, row.CandidateIDs[0]) ||
			h.byFinding[n][row.CandidateIDs[0]].Action != "preserve" {
			return false, nil
		}
		if _, found := slices.BinarySearch(obs.CandidateIDs, row.CandidateIDs[0]); !found {
			return false, nil
		}
	}
	return true, nil
}

func (h *verificationChain) continuesAcceptedAbsence(prior, obs HistoryObservation, direct historyRelation, earlier, current *verificationDisposition) bool {
	return earlier != nil && current != nil && oneOf(prior.State, "accepted", "ready_for_review") &&
		obs.State == "ready_for_review" && direct.row.Relation == "missing" &&
		len(prior.CandidateIDs) == 0 && len(obs.CandidateIDs) == 0 && len(prior.Holds) == 0 && len(obs.Holds) == 0 &&
		direct.pair.MeasuredCoverage && h.adjacent.MeasuredCoverage && len(direct.row.CoverageChanges) == 0 &&
		len(h.adjacent.CoverageChanges) == 0 && slices.Equal(earlier.ContinuedCallers, current.ContinuedCallers) &&
		slices.Equal(earlier.ReplacementFindingIDs, current.ReplacementFindingIDs)
}

func (w *trackedScanWork) activeActionableAnchor() int {
	if w.policyActionableAnchor > w.policyAnchor {
		return w.policyActionableAnchor
	}
	return w.actionableAnchor
}

// Proof from an actionable return is independent of the protected
// comparison that supplies the removal and caller approvals.
func (h *verificationChain) verifyPolicyActionableAbsence(w *trackedScanWork, obs *HistoryObservation, n int) (bool, error) {
	conflict := func() (bool, error) {
		obs.Holds = append(obs.Holds, Hold{w.history.WorkID, "actionable_origin_reconciliation_required"})
		return false, nil
	}
	before := w.policyActionableAnchor
	anchor := w.history.Observations[before-w.start]
	if !w.policyActionMeasured || len(anchor.CandidateIDs) != 1 ||
		!oneOf(anchor.State, "open", "regressed", "residual") || len(anchor.Holds) != 0 {
		return conflict()
	}
	item := h.byFinding[before][anchor.CandidateIDs[0]]
	if item.Action != "repair" {
		return conflict()
	}
	pair, err := h.comparison(before, n)
	if err != nil {
		return false, err
	}
	if !measuredHistoryAbsence(pair, item.WorkID) {
		return conflict()
	}
	if !slices.Contains(obs.ComparisonIDs, pair.ComparisonID) {
		if err := h.budget.add(1); err != nil {
			return false, err
		}
		obs.ComparisonIDs = append(obs.ComparisonIDs, pair.ComparisonID)
	}
	complete, actionableInventoried := true, false
	for _, caller := range w.contract.Callers {
		evidence, err := h.scanCallerBehavior(w, caller, obs, before, false)
		if err != nil {
			return false, err
		}
		obs.BehaviorRefs = append(obs.BehaviorRefs, evidence.refs...)
		if !evidence.complete || caller.Caller == w.original.EntryID && !evidence.discriminating {
			obs.Holds = append(obs.Holds, Hold{caller.Caller, "behavior_assertions_required"})
			complete = false
		}
		if caller.Caller == w.original.EntryID {
			actionableInventoried = true
		}
	}
	if !actionableInventoried {
		obs.Holds = append(obs.Holds, Hold{w.original.EntryID, "caller_inventory_required"})
	}
	return complete && actionableInventoried, nil
}

func (h *verificationChain) measuredPolicyReturn(prior HistoryObservation, candidate string, n int) bool {
	if len(prior.CandidateIDs) != 1 || len(h.adjacent.CoverageChanges) != 0 {
		return false
	}
	previous := h.byFinding[n-1][prior.CandidateIDs[0]]
	row := h.adjacent.rows[previous.WorkID]
	return previous.Action == "preserve" && row.Outcome == "regressed" &&
		reciprocalHistoryEvidence(h.adjacent, row, candidate)
}

func (h *verificationChain) continuesPolicyAction(prior, obs HistoryObservation, n int) bool {
	if !h.adjacent.MeasuredCoverage || len(h.adjacent.CoverageChanges) != 0 || len(prior.Holds) != 0 {
		return false
	}
	if len(prior.CandidateIDs) == 0 {
		return len(obs.CandidateIDs) == 0 && prior.Relationship == "missing" &&
			oneOf(prior.State, "ready_for_review", "accepted")
	}
	if len(prior.CandidateIDs) != 1 || !oneOf(prior.State, "open", "regressed", "residual", "ready_for_review", "accepted", "protected") {
		return false
	}
	previous := h.byFinding[n-1][prior.CandidateIDs[0]]
	if len(obs.CandidateIDs) == 0 {
		return measuredHistoryAbsence(h.adjacent, previous.WorkID)
	}
	if len(obs.CandidateIDs) != 1 {
		return false
	}
	id := obs.CandidateIDs[0]
	row := h.adjacent.rows[previous.WorkID]
	if !reciprocalHistoryEvidence(h.adjacent, row, id) {
		return false
	}
	switch h.byFinding[n][id].Action {
	case "repair":
		return oneOf(row.Outcome, "open", "regressed")
	case "preserve":
		return oneOf(row.Outcome, "candidate_resolved", "unchanged")
	}
	return false
}

func measuredHistoryAbsence(pair *verificationCompared, workID string) bool {
	row := pair.rows[workID]
	return pair.MeasuredCoverage && len(pair.CoverageChanges) == 0 && row.Relation == "missing" &&
		len(row.CandidateIDs) == 0 && len(row.CoverageChanges) == 0 &&
		!slices.ContainsFunc(row.Reasons, func(reason string) bool { return reason != "claim_missing" })
}
