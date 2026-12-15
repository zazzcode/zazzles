package codescan

import (
	"cmp"
	"slices"
)

func (h *verificationChain) setInventory(work []verificationWork) error {
	if err := h.budget.add(len(work)); err != nil {
		return err
	}
	h.inventory = make(map[string]verificationWork, len(work))
	for _, entry := range work {
		h.inventory[entry.WorkID] = entry
	}
	return nil
}

func (h *verificationChain) joinInventory(w *trackedScanWork, candidates []string, n int) (bool, error) {
	if err := h.budget.add(len(candidates) + 2); err != nil {
		return false, err
	}
	seen := make(map[string]bool, len(candidates)+2)
	var joined verificationWork
	joined.WorkID = w.history.WorkID
	joined.Ticket = w.history.TicketRef
	callers := map[string]map[string]verificationAssertion{}
	changed := false
	var conflicts []Hold
	conflict := func(subject, reason string) {
		conflicts = append(conflicts, Hold{subject, reason})
		changed = true
	}
	add := func(entry verificationWork, previous bool) error {
		if joined.Ticket == "" {
			joined.Ticket = entry.Ticket
		} else if entry.Ticket != "" && entry.Ticket != joined.Ticket {
			conflict(w.history.WorkID, "predecessor_ticket_conflict")
		}
		if err := h.budget.add(len(entry.Callers)); err != nil {
			return err
		}
		for _, caller := range entry.Callers {
			if err := h.budget.add(len(caller.Assertions)); err != nil {
				return err
			}
			assertions, known := callers[caller.Caller]
			if !known {
				assertions = make(map[string]verificationAssertion, len(caller.Assertions))
				callers[caller.Caller] = assertions
				changed = changed || !previous
			}
			for _, assertion := range caller.Assertions {
				if old, present := assertions[assertion.AssertionID]; present {
					if old != assertion {
						conflict(caller.Caller, "predecessor_assertion_conflict")
					}
					continue
				}
				assertions[assertion.AssertionID] = assertion
				changed = changed || !previous
			}
		}
		return nil
	}
	if err := add(w.contract, true); err != nil {
		return false, err
	}
	addCurrent := func(id string) error {
		if entry, ok := h.inventory[id]; ok && !seen[id] {
			seen[id] = true
			return add(entry, false)
		}
		return nil
	}
	for _, id := range []string{w.history.WorkID, w.policyWorkID} {
		if err := addCurrent(id); err != nil {
			return false, err
		}
	}
	for _, id := range candidates {
		if err := addCurrent(h.byFinding[n][id].WorkID); err != nil {
			return false, err
		}
	}
	joined.Callers = make([]verificationCaller, 0, len(callers))
	for caller, byID := range callers {
		assertions := make([]verificationAssertion, 0, len(byID))
		for _, assertion := range byID {
			assertions = append(assertions, assertion)
		}
		slices.SortFunc(assertions, func(a, b verificationAssertion) int { return cmp.Compare(a.AssertionID, b.AssertionID) })
		joined.Callers = append(joined.Callers, verificationCaller{Caller: caller, Assertions: assertions})
	}
	slices.SortFunc(joined.Callers, func(a, b verificationCaller) int { return cmp.Compare(a.Caller, b.Caller) })
	w.contract, w.history.TicketRef = joined, joined.Ticket
	w.contractHolds = orderedCoverageHolds(append(w.contractHolds, conflicts...))
	h.transitionHolds = append(h.transitionHolds, conflicts...)
	return changed, nil
}

type protectedOrigin struct {
	before                  int
	workID, entryID, action string
	split                   *splitCallerEvidence
}

type protectionRelation struct {
	historyRelation
	caller          string
	protectedBefore bool
}

// Each protected branch keeps its own comparison anchor after a later scan
// stops reporting it. A sibling that remains protected cannot clear its hold.
func (h *verificationChain) trackProtectedOrigins(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, prior HistoryObservation, n int) (bool, bool, []protectionRelation, error) {
	if err := h.budget.add(len(w.protectedOrigins) + len(obs.CandidateIDs)); err != nil {
		return false, false, nil, err
	}
	resolving, err := h.checkActionableSplitContinuations(w, obs, direct, prior, n)
	if err != nil {
		return false, false, nil, err
	}
	if len(w.protectedOrigins) == 1 && w.policyWorkID != "" && w.policyAnchor > w.protectedOrigins[0].before {
		anchor := w.history.Observations[w.policyAnchor-w.start]
		if len(anchor.CandidateIDs) == 1 {
			item := h.byFinding[w.policyAnchor][anchor.CandidateIDs[0]]
			if item.WorkID == w.policyWorkID && oneOf(item.Action, "repair", "preserve") {
				w.protectedOrigins[0] = protectedOrigin{w.policyAnchor, item.WorkID, w.protectedOrigins[0].entryID, item.Action, w.protectedOrigins[0].split}
			}
		}
	}
	related := make([]protectionRelation, 0, len(w.protectedOrigins))
	covered := make(map[string]bool, len(obs.CandidateIDs))
	allRetained := true
	for _, origin := range w.protectedOrigins {
		if origin.split == nil {
			requireProtectedCaller(w, obs, origin.entryID)
		} else if err := h.verifySplitCaller(w, obs, origin, n); err != nil {
			return false, false, nil, err
		}
		pair, err := h.comparison(origin.before, n)
		if err != nil {
			return false, false, nil, err
		}
		row := pair.rows[origin.workID]
		if err := h.budget.add(len(row.CandidateIDs) + len(row.CoverageChanges) + len(row.Reasons) + len(row.Successors) + 1); err != nil {
			return false, false, nil, err
		}
		if pair.ComparisonID != "" && !slices.Contains(obs.ComparisonIDs, pair.ComparisonID) {
			obs.ComparisonIDs = append(obs.ComparisonIDs, pair.ComparisonID)
		}
		obs.Holds = append(obs.Holds, row.CoverageChanges...)
		positiveOutcome := "unchanged"
		if origin.action == "repair" {
			positiveOutcome = "candidate_resolved"
		}
		confirmedRelation := oneOf(row.Relation, "matched", "moved", "split", "merged")
		positive := confirmedRelation && len(row.CoverageChanges) == 0 && h.positiveControlOutcome(row, n, positiveOutcome)
		preservedID := ""
		preservedCount := 0
		consistent := true
		for _, id := range row.CandidateIDs {
			if h.byFinding[n][id].Action != "preserve" {
				continue
			}
			if _, found := slices.BinarySearch(obs.CandidateIDs, id); !found {
				consistent = false
				continue
			}
			preservedID = id
			preservedCount++
		}
		if confirmedRelation && len(row.CandidateIDs) == 1 && preservedCount == 1 {
			covered[preservedID] = true
		}
		retained := positive && preservedCount > 0
		if retained && consistent {
			related = append(related, protectionRelation{historyRelation{row, pair, origin.before}, origin.entryID, origin.action == "preserve"})
		} else {
			allRetained = false
			if origin.split != nil {
				w.protectedBranchHeld = true
				reason := "claim_outcome_uncertain"
				if row.Relation == "missing" && len(obs.CandidateIDs) == 0 {
					reason = "claim_missing"
				}
				obs.Holds = append(obs.Holds, Hold{origin.entryID, reason})
			}
		}
	}
	newProof := false
	for _, id := range obs.CandidateIDs {
		item := h.byFinding[n][id]
		if prior.Relationship != "split" && reviewedSplitSuccessor(direct, id) {
			if w.splitContinuations == nil {
				w.splitContinuations = make(map[string]splitContinuation)
			}
			w.splitContinuations[item.WorkID] = splitContinuation{caller: item.EntryID, originWorkID: item.WorkID, observedProtection: item.Action == "preserve", observedActionable: item.Action == "repair"}
		}
		source := resolving[id]
		if item.Action != "preserve" || covered[id] && source == nil {
			continue
		}
		origin := protectedOrigin{before: n, workID: item.WorkID, entryID: w.original.EntryID, action: item.Action}
		if source != nil {
			origin.entryID, origin.split = source.caller, source
			newProof = newProof || source.verified
		} else if len(obs.CandidateIDs) > 1 {
			source, err := h.splitCallerSource(prior, id, n)
			if err != nil {
				return false, false, nil, err
			}
			origin.entryID = item.EntryID
			if source.caller != "" {
				origin.entryID = source.caller
			}
			if source.before >= 0 {
				if w.splitContinuations == nil {
					w.splitContinuations = make(map[string]splitContinuation)
				}
				w.splitContinuations[origin.workID] = splitContinuation{caller: origin.entryID, originWorkID: origin.workID, observedProtection: true}
			}
			if origin.entryID != w.original.EntryID || source.discriminating ||
				prior.Relationship == "split" && source.before < 0 {
				origin.split = source
				if err := h.verifySplitCaller(w, obs, origin, n); err != nil {
					return false, false, nil, err
				}
				newProof = newProof || source.verified
			}
		}
		w.protectedOrigins = append(w.protectedOrigins, origin)
	}
	return allRetained, newProof, related, nil
}

func requireProtectedCaller(w *trackedScanWork, obs *HistoryObservation, entryID string) {
	if entryID == w.original.EntryID {
		return
	}
	if _, found := slices.BinarySearchFunc(w.contract.Callers, entryID, func(caller verificationCaller, entry string) int {
		return cmp.Compare(caller.Caller, entry)
	}); !found {
		obs.Holds = append(obs.Holds, Hold{entryID, "caller_inventory_required"})
	}
}

func (h *verificationChain) positiveControlOutcome(row ComparisonRow, n int, want string) bool {
	return row.Outcome == want || row.Outcome == "held" &&
		slices.Contains(row.Reasons, "review_disposition_required") &&
		slices.ContainsFunc(row.Successors, func(s Successor) bool { return s.Outcome == want }) &&
		!slices.ContainsFunc(row.Successors, func(s Successor) bool {
			return h.byFinding[n][s.FindingID].Action == "preserve" && s.Outcome != want
		})
}

// Independently verify each protected capture represented in the current
// recovery. Multiple branches from one capture share its caller assertions.
func (h *verificationChain) verifyRetainedProtection(w *trackedScanWork, obs *HistoryObservation, related []protectionRelation, n int) error {
	obs.State = "held"
	complete := len(related) > 0
	baseHolds := obs.Holds
	previous := -1
	for _, relation := range related {
		if previous == relation.before {
			continue
		}
		previous = relation.before
		if err := h.budget.add(len(baseHolds)); err != nil {
			return err
		}
		proof := historyObservation(obs.CaptureRef, obs.Pins)
		proof.Holds = slices.Clone(baseHolds)
		if _, err := h.checkWorkBehavior(w, &proof, relation.historyRelation, false, true, relation.protectedBefore, h.steps[n].ReviewAt); err != nil {
			return err
		}
		obs.Holds = append(obs.Holds, proof.Holds[len(baseHolds):]...)
		obs.BehaviorRefs = append(obs.BehaviorRefs, proof.BehaviorRefs...)
		complete = complete && proof.State == "ready_for_review"
	}
	obs.BehaviorRefs = canonicalSet(obs.BehaviorRefs)
	w.protectionNeedsProof = !complete
	if complete {
		obs.State = "ready_for_review"
	}
	return nil
}

type splitCallerEvidence struct {
	before, after                          int
	comparisonID, caller                   string
	protectedBefore, verified              bool
	discriminating, discriminationVerified bool
	checkedCount                           int
	assertions                             map[string]verificationAssertion
}

type branchBehaviorKey struct {
	caller, after   string
	before          int
	protectedBefore bool
}

type branchBehaviorResult struct {
	refs                     []string
	complete, discriminating bool
	assertions               map[string]verificationAssertion
}

// Resolve the caller's supplying split edge against the closest retained
// capture. Conflicting or unmeasured edges do not authorize behavior pins.
func (h *verificationChain) splitCallerSource(prior HistoryObservation, candidate string, n int) (*splitCallerEvidence, error) {
	source := &splitCallerEvidence{before: -1, after: n}
	if err := h.budget.add(len(prior.CandidateIDs)); err != nil {
		return nil, err
	}
	for _, id := range prior.CandidateIDs {
		item := h.byFinding[n-1][id]
		row := h.adjacent.rows[item.WorkID]
		if _, related := slices.BinarySearch(row.CandidateIDs, candidate); !related {
			continue
		}
		if source.before >= 0 {
			return &splitCallerEvidence{before: -1, after: n}, nil
		}
		if prior.Relationship == "split" && item.Action == "repair" || !splitSuppliesCaller(row, candidate) {
			return &splitCallerEvidence{before: -1, after: n}, nil
		}
		source.before, source.protectedBefore = n-1, item.Action == "preserve"
		source.comparisonID = h.adjacent.ComparisonID
	}
	return source, nil
}

type splitContinuation struct {
	caller, originWorkID string
	observedProtection   bool
	observedActionable   bool
}

// Follow each actionable branch before deduplicating protected candidates.
// An unresolved historical edge cannot be supplied by a later simple match.
func (h *verificationChain) checkActionableSplitContinuations(w *trackedScanWork, obs *HistoryObservation, direct historyRelation, prior HistoryObservation, n int) (map[string]*splitCallerEvidence, error) {
	previousCallers, previousPending := w.splitContinuations, w.actionableSplitPending
	if err := h.budget.add(len(w.actionableSplitHolds) + len(previousPending) + len(prior.CandidateIDs)); err != nil {
		return nil, err
	}
	w.splitContinuations, w.actionableSplitPending = nil, nil
	absent := len(obs.CandidateIDs) == 0 && direct.row.Relation == "missing"
	var resolving map[string]*splitCallerEvidence
	handledPending := make(map[string]bool, len(previousPending))
	if prior.Relationship == "split" {
		for _, id := range prior.CandidateIDs {
			before := h.byFinding[n-1][id]
			caller, pending := previousPending[before.WorkID]
			continuation, carried := previousCallers[before.WorkID]
			actionable := before.Action == "repair" || pending
			if !actionable && !carried || !reviewedSplitOrigin(prior, id, direct.row.WorkID) {
				continue
			}
			if pending {
				handledPending[before.WorkID] = true
			} else {
				caller = before.EntryID
				if carried {
					caller = continuation.caller
				}
			}
			if absent {
				w.rememberPendingSplitCaller(before.WorkID, caller)
				continue
			}
			adjacent := h.adjacent.rows[before.WorkID]
			informational := carried && !continuation.observedProtection && oneOf(before.Action, "context", "investigate")
			if !h.adjacent.MeasuredCoverage || len(adjacent.CandidateIDs) != 1 ||
				!reciprocalHistoryEvidence(h.adjacent, adjacent, adjacent.CandidateIDs[0]) ||
				!reviewedSplitSuccessor(direct, adjacent.CandidateIDs[0]) {
				if informational && !actionable && adjacent.Relation == "split" {
					nested, err := h.seedReviewedNestedSplit(w, direct, adjacent, n)
					if err != nil {
						return nil, err
					}
					if nested {
						continue
					}
				}
				if actionable || informational || continuation.observedActionable {
					w.actionableSplitHolds = append(w.actionableSplitHolds, Hold{caller, "relationship_history_conflict"})
				}
				if pending {
					w.rememberPendingSplitCaller(before.WorkID, caller)
				}
				continue
			}
			after := h.byFinding[n][adjacent.CandidateIDs[0]]
			if w.splitContinuations == nil {
				w.splitContinuations = make(map[string]splitContinuation)
			}
			observedProtection := continuation.observedProtection || before.Action == "preserve"
			branchWorkID := continuation.originWorkID
			if branchWorkID == "" {
				branchWorkID = before.WorkID
			}
			w.splitContinuations[after.WorkID] = splitContinuation{caller: caller, originWorkID: branchWorkID,
				observedProtection: observedProtection || after.Action == "preserve",
				observedActionable: continuation.observedActionable || actionable || after.Action == "repair"}
			switch {
			case after.Action == "repair" && adjacent.Outcome == "open":
				// The resumed repair no longer needs an interruption hold.
			case after.Action == "preserve" && splitProtectionEstablished(before.Action, adjacent, observedProtection, pending):
				source := &splitCallerEvidence{before: n - 1, after: n, comparisonID: h.adjacent.ComparisonID, caller: caller, discriminating: before.Action == "repair"}
				if err := h.verifySplitCaller(w, obs, protectedOrigin{entryID: caller, split: source}, n); err != nil {
					return nil, err
				}
				if resolving == nil {
					resolving = make(map[string]*splitCallerEvidence)
				}
				resolving[after.FindingID] = source
				if pending {
					w.rememberPendingSplitCaller(after.WorkID, caller)
				}
			case oneOf(after.Action, "context", "investigate"):
				if actionable {
					w.rememberPendingSplitCaller(after.WorkID, caller)
				}
			default:
				if actionable || informational {
					w.actionableSplitHolds = append(w.actionableSplitHolds, Hold{caller, "relationship_history_conflict"})
				}
				if pending {
					w.rememberPendingSplitCaller(before.WorkID, caller)
				}
			}
		}
	}
	for work, caller := range previousPending {
		if !handledPending[work] {
			w.rememberPendingSplitCaller(work, caller)
		}
	}
	w.actionableSplitHolds = orderedCoverageHolds(w.actionableSplitHolds)
	obs.Holds = append(obs.Holds, w.actionableSplitHolds...)
	for _, caller := range w.actionableSplitPending {
		if absent {
			// The independent removal path still accounts for every
			// interrupted caller when the whole operation is absent.
			requireProtectedCaller(w, obs, caller)
		} else {
			obs.Holds = append(obs.Holds, Hold{caller, "claim_outcome_uncertain"})
		}
	}
	if len(w.actionableSplitHolds) > 0 || len(w.actionableSplitPending) > 0 {
		w.protectedBranchHeld = true
		w.accepted, w.acceptedRemoval = false, false
	}
	return resolving, nil
}

// A distinct reviewed nested split establishes new members. It cannot
// stand in for a reciprocal continuation of the old informational caller.
func (h *verificationChain) seedReviewedNestedSplit(w *trackedScanWork, direct historyRelation, adjacent ComparisonRow, n int) (bool, error) {
	if !h.adjacent.MeasuredCoverage || len(adjacent.CandidateIDs) < 2 || len(adjacent.CoverageChanges) != 0 {
		return false, nil
	}
	if err := h.budget.add(len(adjacent.CandidateIDs)); err != nil {
		return false, err
	}
	for _, id := range adjacent.CandidateIDs {
		candidate := h.adjacent.candidates[id]
		if !reviewedSplitSuccessor(direct, id) || len(candidate.ReverseLinks) != 1 ||
			candidate.ReverseLinks[0] != (ReverseLink{adjacent.WorkID, "reviewed"}) {
			return false, nil
		}
	}
	if w.splitContinuations == nil {
		w.splitContinuations = make(map[string]splitContinuation)
	}
	for _, id := range adjacent.CandidateIDs {
		item := h.byFinding[n][id]
		w.splitContinuations[item.WorkID] = splitContinuation{caller: item.EntryID, originWorkID: item.WorkID, observedProtection: item.Action == "preserve", observedActionable: item.Action == "repair"}
	}
	return true, nil
}

func splitProtectionEstablished(action string, adjacent ComparisonRow, observedProtection, pending bool) bool {
	if action == "repair" {
		return adjacent.Outcome == "candidate_resolved"
	}
	if observedProtection || pending {
		return false
	}
	return action == "context" && adjacent.Outcome == "unchanged" ||
		action == "investigate" && adjacent.Outcome == "held" &&
			len(adjacent.Reasons) == 1 && adjacent.Reasons[0] == "review_disposition_required"
}

func (w *trackedScanWork) rememberPendingSplitCaller(work, caller string) {
	if w.actionableSplitPending == nil {
		w.actionableSplitPending = make(map[string]string)
	}
	if existing, found := w.actionableSplitPending[work]; found && existing != caller {
		w.actionableSplitHolds = append(w.actionableSplitHolds,
			Hold{existing, "relationship_history_conflict"}, Hold{caller, "relationship_history_conflict"})
		return
	}
	w.actionableSplitPending[work] = caller
}

func reviewedSplitOrigin(prior HistoryObservation, finding, work string) bool {
	_, found := slices.BinarySearchFunc(prior.ReverseLinks, HistoryReverseLink{finding, work, "reviewed"}, compareHistoryReverseLinks)
	return found
}

func reviewedSplitSuccessor(direct historyRelation, candidate string) bool {
	if !splitSuppliesCaller(direct.row, candidate) {
		return false
	}
	_, found := slices.BinarySearchFunc(direct.pair.candidates[candidate].ReverseLinks,
		ReverseLink{direct.row.WorkID, "reviewed"}, func(a, b ReverseLink) int {
			return cmp.Or(cmp.Compare(a.WorkID, b.WorkID), cmp.Compare(a.Basis, b.Basis))
		})
	return found
}

func splitSuppliesCaller(row ComparisonRow, candidate string) bool {
	if row.Relation != "split" || len(row.CoverageChanges) != 0 || len(row.CandidateIDs) < 2 {
		return false
	}
	_, found := slices.BinarySearch(row.CandidateIDs, candidate)
	return found
}

func (h *verificationChain) verifySplitCaller(w *trackedScanWork, obs *HistoryObservation, origin protectedOrigin, n int) error {
	source := origin.split
	index, found := slices.BinarySearchFunc(w.contract.Callers, origin.entryID, func(caller verificationCaller, entry string) int {
		return cmp.Compare(caller.Caller, entry)
	})
	if !found || source.before < 0 {
		reason := "relationship_history_conflict"
		if !found {
			reason = "caller_inventory_required"
		}
		w.protectedBranchHeld = true
		obs.Holds = append(obs.Holds, Hold{origin.entryID, reason})
		return nil
	}
	caller := w.contract.Callers[index]
	// Joined caller assertions are monotone. A repeated check with the
	// same inventory cannot change the result for an immutable proof pair.
	if source.checkedCount == len(caller.Assertions) && source.checkedCount > 0 {
		if !source.verified {
			w.protectedBranchHeld = true
			obs.Holds = append(obs.Holds, Hold{origin.entryID, "behavior_assertions_required"})
		}
		return nil
	}
	after := h.req.CaptureRefs[source.after]
	key := branchBehaviorKey{caller.Caller, after, source.before, source.protectedBefore}
	evidence, checked := w.branchBehavior[key]
	if !checked {
		if err := h.budget.add(1 + len(caller.Assertions)); err != nil {
			return err
		}
		pending := caller
		if len(source.assertions) > 0 {
			pending.Assertions = make([]verificationAssertion, 0, len(caller.Assertions)-len(source.assertions))
			for _, assertion := range caller.Assertions {
				if prior, verified := source.assertions[assertion.AssertionID]; !verified || prior != assertion {
					pending.Assertions = append(pending.Assertions, assertion)
				}
			}
		}
		if source.comparisonID != "" && !slices.Contains(obs.ComparisonIDs, source.comparisonID) {
			if err := h.budget.add(1); err != nil {
				return err
			}
			obs.ComparisonIDs = append(obs.ComparisonIDs, source.comparisonID)
		}
		work := verificationWork{WorkID: w.contract.WorkID, Callers: []verificationCaller{pending}}
		refs, complete, discriminating := h.proofs.behaviorFor(work, caller.Caller,
			h.req.CaptureRefs[source.before], after, h.captures[source.before].pin, h.captures[source.after].pin, source.protectedBefore)
		evidence = branchBehaviorResult{refs: refs, complete: complete, discriminating: discriminating}
		if complete {
			evidence.assertions = make(map[string]verificationAssertion, len(caller.Assertions))
			for _, assertion := range caller.Assertions {
				evidence.assertions[assertion.AssertionID] = assertion
			}
		}
		if w.branchBehavior == nil {
			w.branchBehavior = make(map[branchBehaviorKey]branchBehaviorResult)
		}
		w.branchBehavior[key] = evidence
		obs.BehaviorRefs = append(obs.BehaviorRefs, evidence.refs...)
	}
	source.checkedCount = len(caller.Assertions)
	source.discriminationVerified = source.discriminationVerified || evidence.complete && evidence.discriminating
	source.verified = evidence.complete && (!source.discriminating || source.discriminationVerified)
	if !source.verified {
		w.protectedBranchHeld = true
		obs.Holds = append(obs.Holds, Hold{origin.entryID, "behavior_assertions_required"})
	} else {
		source.assertions = evidence.assertions
	}
	return nil
}

func (h *verificationChain) scanCallerBehavior(w *trackedScanWork, caller verificationCaller, obs *HistoryObservation, before int, protected bool) (branchBehaviorResult, error) {
	if evidence, ok := w.branchBehavior[branchBehaviorKey{caller.Caller, obs.CaptureRef, before, protected}]; ok {
		return evidence, nil
	}
	if err := h.budget.add(1 + len(caller.Assertions)); err != nil {
		return branchBehaviorResult{}, err
	}
	refs, complete, discriminating := h.proofs.behaviorFor(w.contract, caller.Caller,
		h.req.CaptureRefs[before], obs.CaptureRef, h.captures[before].pin, obs.Pins, protected)
	return branchBehaviorResult{refs: refs, complete: complete, discriminating: discriminating}, nil
}
