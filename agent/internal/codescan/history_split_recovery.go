package codescan

import "slices"

// The original split supplies the group binding and its approvals. Each
// branch also has its own behavior comparison from the actionable capture.
func (h *verificationChain) verifySplitRecovery(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, prior HistoryObservation, related []protectionRelation, n int) error {
	obs.State = "held"
	w.accepted, w.acceptedRemoval = false, false
	conflict := func() {
		obs.Holds = append(obs.Holds, Hold{w.history.WorkID, "relationship_history_conflict"})
	}
	origin := w.original
	if direct.before != w.start {
		if w.policyWorkID == "" || direct.before != w.policyAnchor || direct.before >= w.activeActionableAnchor() {
			conflict()
			return nil
		}
		bridge := w.history.Observations[direct.before-w.start]
		if len(bridge.CandidateIDs) != 1 {
			conflict()
			return nil
		}
		origin = h.byFinding[direct.before][bridge.CandidateIDs[0]]
		if origin.WorkID != w.policyWorkID {
			conflict()
			return nil
		}
	}
	if origin.WorkID != direct.row.WorkID || !direct.pair.MeasuredCoverage || !h.adjacent.MeasuredCoverage ||
		!slices.Equal(direct.row.CandidateIDs, obs.CandidateIDs) ||
		len(prior.CandidateIDs) != len(obs.CandidateIDs) || len(w.splitContinuations) != len(obs.CandidateIDs) ||
		!splitProtectionEstablished(origin.Action, direct.row, false, false) &&
			!(origin.Action == "preserve" && direct.row.Outcome == "unchanged") {
		conflict()
		return nil
	}
	if err := h.budget.add(len(obs.CandidateIDs)); err != nil {
		return err
	}
	for _, id := range prior.CandidateIDs {
		item := h.byFinding[n-1][id]
		row := h.adjacent.rows[item.WorkID]
		if len(row.CandidateIDs) != 1 || !reciprocalHistoryEvidence(h.adjacent, row, row.CandidateIDs[0]) ||
			!reviewedSplitSuccessor(direct, row.CandidateIDs[0]) || h.byFinding[n][row.CandidateIDs[0]].Action != "preserve" {
			conflict()
			return nil
		}
	}
	// The adjacent edges and caller behavior have already been checked
	// while carrying the split. Recheck the group shape at its proof anchor
	// so an intervening move cannot substitute another branch's evidence.
	before := w.activeActionableAnchor()
	anchor := w.history.Observations[before-w.start]
	if len(anchor.CandidateIDs) != len(obs.CandidateIDs) ||
		slices.ContainsFunc(anchor.Holds, func(h Hold) bool {
			return oneOf(h.Reason, "relationship_ambiguous", "relationship_history_conflict")
		}) {
		conflict()
		return nil
	}
	pair, err := h.comparison(before, n)
	if err != nil {
		return err
	}
	if !pair.MeasuredCoverage {
		conflict()
		return nil
	}
	if err := h.budget.add(len(anchor.CandidateIDs)); err != nil {
		return err
	}
	for _, id := range anchor.CandidateIDs {
		item := h.byFinding[before][id]
		row := pair.rows[item.WorkID]
		branch := w.actionableSplit[item.WorkID]
		if branch.caller == "" || !reviewedSplitOrigin(anchor, id, direct.row.WorkID) ||
			len(row.CandidateIDs) != 1 || !reciprocalHistoryEvidence(pair, row, row.CandidateIDs[0]) {
			conflict()
			return nil
		}
		candidate := h.byFinding[n][row.CandidateIDs[0]]
		current := w.splitContinuations[candidate.WorkID]
		if candidate.Action != "preserve" ||
			current.originWorkID != branch.originWorkID || current.caller != branch.caller {
			conflict()
			return nil
		}
		protectedBefore := item.Action == "preserve"
		if !splitProtectionEstablished(item.Action, row, false, false) && !(protectedBefore && row.Outcome == "unchanged") {
			obs.Holds = append(obs.Holds, Hold{branch.caller, "claim_outcome_uncertain"})
			return nil
		}
		source := &splitCallerEvidence{before: before, after: n, comparisonID: pair.ComparisonID,
			caller: branch.caller, protectedBefore: protectedBefore, discriminating: item.Action == "repair"}
		if err := h.verifySplitCaller(w, obs, protectedOrigin{entryID: branch.caller, split: source}, n); err != nil {
			return err
		}
	}
	// A later interrupted control has its own protected caller. Requiring
	// every caller on that capture would replace the repair sibling's
	// discriminating evidence with protected expectations.
	if w.protectionNeedsProof {
		if err := h.budget.add(len(related)); err != nil {
			return err
		}
		for _, relation := range related {
			if relation.before == direct.before || relation.before == before {
				continue
			}
			source := &splitCallerEvidence{before: relation.before, after: n, comparisonID: relation.pair.ComparisonID,
				caller: relation.caller, protectedBefore: relation.protectedBefore, discriminating: !relation.protectedBefore}
			if err := h.verifySplitCaller(w, obs, protectedOrigin{entryID: relation.caller, split: source}, n); err != nil {
				return err
			}
		}
	}
	_, err = h.checkWorkBehavior(w, obs, direct, false, false, origin.Action == "preserve", h.steps[n].ReviewAt)
	return err
}
