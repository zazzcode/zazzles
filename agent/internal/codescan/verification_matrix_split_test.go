package codescan

import (
	"slices"
	"testing"
)

type newlyActionableSplitCase struct {
	name, state, mode                                                                                                                          string
	benign, move, noAdjacent, noGroup, noApproval, unrelated, noReview, reviewSibling, narrow, converge, intermediate, noAnchor, linked, recur bool
	retained, noInitial, wrongRetained, equalRepair, sustain, breakSustain, bridge, failedBridge                                               bool
}

func TestVerificationNewlyActionableSplitRecovery(t *testing.T) {
	runNewlyActionableSplitRecovery(t, []string{"context", "investigate", "preserve"}, []newlyActionableSplitCase{
		{name: "two repairs", state: "accepted"},
		{name: "context sibling", state: "accepted", benign: true},
		{name: "review sibling", state: "accepted", benign: true, reviewSibling: true},
		{name: "missing sibling investigation", state: "held", benign: true, reviewSibling: true, noReview: true},
		{name: "change", state: "accepted", mode: "change"},
		{name: "selected batch", state: "accepted", mode: "batch"},
		{name: "linked change baseline", state: "accepted", mode: "change", linked: true},
		{name: "recurrence after group acceptance", state: "accepted", recur: true},
		{name: "control loss without full acceptance", state: "ready_for_review", recur: true, noApproval: true},
		{name: "narrow recovery", state: "held", narrow: true},
		{name: "move before recovery", state: "accepted", intermediate: true},
		{name: "move missing first actionable proof", state: "held", intermediate: true, noAnchor: true},
		{name: "move missing adjacent proof", state: "held", intermediate: true, noAdjacent: true},
		{name: "converging branches", state: "held", converge: true},
		{name: "reviewed move", state: "accepted", move: true},
		{name: "missing branch proof", state: "held", noAdjacent: true},
		{name: "missing group proof", state: "held", noGroup: true},
		{name: "partial group approval", state: "ready_for_review", noApproval: true},
		{name: "unrelated protected member", state: "held", unrelated: true},
		{name: "missing investigation", state: "held", noReview: true},
	})
}

func TestVerificationNewlyActionableSplitWithRetainedSibling(t *testing.T) {
	runNewlyActionableSplitRecovery(t, []string{"context", "preserve"}, []newlyActionableSplitCase{
		{name: "retained and repaired siblings", state: "accepted", retained: true},
		{name: "missing retained sibling proof", state: "held", retained: true, noAdjacent: true},
		{name: "missing initial protection proof", state: "held", retained: true, noInitial: true},
		{name: "retained proof with wrong before behavior", state: "held", retained: true, wrongRetained: true},
		{name: "nondiscriminating repair sibling", state: "held", retained: true, equalRepair: true},
		{name: "retained sibling and partial approval", state: "ready_for_review", retained: true, noApproval: true},
	})
}

func TestVerificationSplitRecoveryKeepsLiveRecurrenceBasis(t *testing.T) {
	runNewlyActionableSplitRecovery(t, []string{"context", "investigate", "preserve"}, []newlyActionableSplitCase{
		{name: "two proven protected moves", state: "accepted", recur: true, sustain: true},
		{name: "retained sibling and protected moves", state: "accepted", retained: true, recur: true, sustain: true},
		{name: "without initial acceptance", state: "ready_for_review", noApproval: true, recur: true, sustain: true},
		{name: "missing evidence on intermediate protection", state: "accepted", recur: true, sustain: true, breakSustain: true},
	})
}

func TestVerificationSplitRecoveryUsesReviewedPolicyAnchor(t *testing.T) {
	runNewlyActionableSplitRecovery(t, []string{"context", "preserve"}, []newlyActionableSplitCase{
		{name: "final", state: "accepted", bridge: true},
		{name: "change", state: "accepted", bridge: true, mode: "change"},
		{name: "batch with a retained sibling", state: "accepted", bridge: true, mode: "batch", retained: true},
		{name: "partial approval", state: "ready_for_review", bridge: true, noApproval: true},
		{name: "missing original branch proof", state: "held", bridge: true, noAdjacent: true},
		{name: "no policy reconciliation", state: "held", bridge: true, failedBridge: true},
	})
}

func runNewlyActionableSplitRecovery(t *testing.T, origins []string, cases []newlyActionableSplitCase) {
	t.Helper()
	for _, origin := range origins {
		for _, tc := range cases {
			if tc.noReview && origin != "investigate" && !tc.reviewSibling || tc.recur && origin == "preserve" && !tc.sustain {
				continue
			}
			t.Run(origin+"/"+tc.name, func(t *testing.T) {
				h, a, _, x, y, p, q := verificationChronology(t, false)
				h.work = h.work[:1]
				h.req.Mode = tc.mode
				base := 0
				last, previousRef, finalRef, directID, adjacentID := 2, "B", "C", "ac", "bc"
				if tc.intermediate {
					last, previousRef, finalRef, directID, adjacentID = 3, "C", "D", "ad", "cd"
					h.steps = append(h.steps, verificationObjective{})
					h.captures = append(h.captures, h.captures[2])
					h.byFinding = append(h.byFinding, nil)
					h.req.CaptureRefs = append(h.req.CaptureRefs, finalRef)
				}
				if tc.mode == "batch" {
					h.req.WorkIDs = []string{a.WorkID}
				}
				a.Action, a.Status = origin, map[string]string{"context": "context", "investigate": "review", "preserve": "protected"}[origin]
				h.work[0].original = a
				h.byFinding[0][a.FindingID] = a
				effective := a
				if tc.bridge {
					base, last = 1, last+1
					effective = stageSplitPolicyAnchor(t, h, a, tc.failedBridge)
				}
				x.EntryID = a.EntryID
				x.Action, x.Status = "repair", "confirmed"
				if tc.benign {
					y.Action, y.Status = "context", "not_applicable"
					if tc.reviewSibling {
						y.Action, y.Status = "investigate", "review"
					}
				}
				if tc.retained {
					y.Action, y.Status = "preserve", "protected"
				}
				p.Action, p.Status, q.Action, q.Status = "preserve", "protected", "preserve", "protected"
				q.EntryID = y.EntryID
				if tc.move {
					q.EntryID = "moved-from-" + y.EntryID
				}
				h.byFinding[base+1] = map[string]Item{x.FindingID: x, y.FindingID: y}
				h.byFinding[last] = map[string]Item{p.FindingID: p, q.FindingID: q}
				h.captures[base+1].items, h.captures[last].items = []Item{x, y}, []Item{p, q}
				original := h.work[0].contract.Callers[0]
				sibling := verificationCaller{Caller: y.EntryID, Assertions: slices.Clone(original.Assertions)}
				if tc.benign {
					sibling.Assertions[0].Discriminating = false
					sibling.Assertions[0].BeforeResult = sibling.Assertions[0].AfterResult
				}
				if tc.equalRepair {
					original.Assertions = slices.Clone(original.Assertions)
					original.Assertions[0].Discriminating = false
					original.Assertions[0].BeforeResult = original.Assertions[0].AfterResult
				}
				h.work[0].contract.Callers = []verificationCaller{original, sibling}
				if tc.retained && !tc.noInitial {
					assertion := original.Assertions[0].AssertionID
					initial := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}]
					initial.Ref = "initial-" + y.EntryID
					if origin == "preserve" {
						initial.Before.Result, initial.Before.ExpectedResult = initial.After.Result, initial.After.Result
					}
					h.proofs.behaviors[behaviorKey{a.WorkID, y.EntryID, assertion, "A", "B"}] = initial
				}
				for _, caller := range h.work[0].contract.Callers {
					assertion := caller.Assertions[0]
					proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}]
					proof.After.CaptureRef = finalRef
					proof.Before.Result, proof.Before.ExpectedResult = assertion.BeforeResult, assertion.BeforeResult
					if tc.retained && caller.Caller == y.EntryID && !tc.wrongRetained {
						proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.Result
					}
					proof.Before.CaptureRef, proof.Ref = previousRef, "adjacent-"+caller.Caller
					if !tc.noAdjacent || caller.Caller != y.EntryID {
						h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion.AssertionID, previousRef, finalRef}] = proof
					}
					if tc.intermediate && (!tc.noAnchor || caller.Caller != y.EntryID) {
						proof.Before.CaptureRef, proof.Ref = "B", "anchor-"+caller.Caller
						h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion.AssertionID, "B", finalRef}] = proof
					}
					proof.Before.CaptureRef, proof.Ref = "A", "group-"+caller.Caller
					proof.Before.Result, proof.Before.ExpectedResult = assertion.BeforeResult, assertion.BeforeResult
					if origin == "preserve" {
						proof.Before.Result, proof.Before.ExpectedResult = assertion.AfterResult, assertion.AfterResult
					}
					if !tc.noGroup || caller.Caller != y.EntryID {
						h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion.AssertionID, "A", finalRef}] = proof
					}
					if !tc.noApproval || caller.Caller != y.EntryID {
						h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, caller.Caller, directID, "A", finalRef}] = verificationDisposition{Ref: "approval-" + caller.Caller, BehaviorRefs: []string{proof.Ref}}
					}
				}
				if origin == "investigate" || tc.reviewSibling {
					if !tc.noReview {
						h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{Ref: "investigated-ab"}
					}
					h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", directID, "A", finalRef}] = verificationDisposition{Ref: "investigated-ac"}
				}
				candidates := []string{x.FindingID, y.FindingID}
				slices.Sort(candidates)
				abOutcome := "open"
				if origin == "preserve" {
					abOutcome = "regressed"
				}
				abRow := ComparisonRow{WorkID: effective.WorkID, Relation: "split", Outcome: abOutcome, CandidateIDs: candidates}
				if tc.reviewSibling {
					abRow.Reasons = []string{"review_disposition_required"}
				}
				if tc.linked {
					h.baseline = 1
					h.steps[1].BaselineRef, h.steps[2].BaselineRef = "B", "B"
					h.inventory[a.WorkID] = h.work[0].contract
					h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
						Ref: "linked-reconciliation", OriginFindingID: a.FindingID, ReplacementFindingIDs: candidates,
						ContinuedCallers: []string{a.EntryID, y.EntryID},
					}
				}
				ab := testHistoryComparison("ab", []ComparisonRow{abRow}, x, y)
				h.computed[verificationPairKey{base, base + 1}] = ab
				if tc.bridge {
					addSplitBridgeOriginPair(h, a, x, y, base+1, tc.failedBridge)
				}
				runOutcomeHistory(t, h, ab, base+1)
				yPrevious := y
				if tc.intermediate {
					if origin == "investigate" {
						h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ac", "A", "C"}] = verificationDisposition{Ref: "investigated-intermediate"}
					}
					yPrevious.WorkID, yPrevious.FindingID, yPrevious.EntryID = "moved-work", "moved-finding", "moved-entry"
					h.byFinding[2] = map[string]Item{x.FindingID: x, yPrevious.FindingID: yPrevious}
					h.captures[2].items = []Item{x, yPrevious}
					acRow := abRow
					acRow.CandidateIDs = []string{x.FindingID, yPrevious.FindingID}
					slices.Sort(acRow.CandidateIDs)
					ac := testHistoryComparison("ac", []ComparisonRow{acRow}, x, yPrevious)
					ac.MeasuredCoverage = true
					h.computed[verificationPairKey{0, 2}] = ac
					runOutcomeHistory(t, h, testHistoryComparison("bc", []ComparisonRow{
						{WorkID: x.WorkID, Relation: "matched", Outcome: "open", CandidateIDs: []string{x.FindingID}},
						{WorkID: y.WorkID, Relation: "moved", Outcome: "open", CandidateIDs: []string{yPrevious.FindingID}},
					}, x, yPrevious), 2)
				}
				items := []Item{p, q}
				candidates = []string{p.FindingID, q.FindingID}
				if tc.unrelated {
					extra := p
					extra.FindingID, extra.WorkID = "zz-extra", "extra-work"
					h.byFinding[last][extra.FindingID] = extra
					items, candidates = append(items, extra), append(candidates, extra.FindingID)
				}
				slices.Sort(candidates)
				outcome, reasons := successorOutcome(a, p, nil)
				ac := testHistoryComparison(directID, []ComparisonRow{{WorkID: effective.WorkID, Relation: "split", Outcome: outcome, Reasons: reasons, CandidateIDs: candidates}}, items...)
				ac.MeasuredCoverage = true
				yOutcome, yReasons := successorOutcome(y, q, nil)
				yRow := ComparisonRow{WorkID: yPrevious.WorkID, Relation: "matched", Outcome: yOutcome, Reasons: yReasons, CandidateIDs: []string{q.FindingID}}
				if tc.converge {
					yRow.CandidateIDs = []string{p.FindingID}
				}
				if tc.move || tc.intermediate {
					yRow.Relation = "moved"
				}
				xRow := ComparisonRow{WorkID: x.WorkID, Relation: "matched", Outcome: "candidate_resolved", CandidateIDs: []string{p.FindingID}}
				bc := testHistoryComparison(adjacentID, []ComparisonRow{xRow, yRow}, p, q)
				if tc.intermediate {
					yAnchor := yRow
					yAnchor.WorkID = y.WorkID
					bd := testHistoryComparison("bd", []ComparisonRow{xRow, yAnchor}, p, q)
					bd.MeasuredCoverage = true
					h.computed[verificationPairKey{1, last}] = bd
				}
				h.computed[verificationPairKey{base, last}] = ac
				if tc.bridge {
					addSplitBridgeOriginPair(h, a, p, q, last, tc.failedBridge)
					if tc.bridge && a.Action == "preserve" {
						// The effective protected anchor is independently compared
						// for control retention as well as repair.
						h.computed[verificationPairKey{base, last}] = ac
					}
				}
				if tc.narrow {
					h.adjacent, h.final = bc, ac
					h.computed[verificationPairKey{1, 2}] = bc
					if err := h.step(2, bc); err != nil {
						t.Fatal(err)
					}
				} else {
					runOutcomeHistory(t, h, bc, last)
				}
				if err := h.finish(h.transitionHolds, nil); err != nil {
					t.Fatal(err)
				}
				obs := h.work[0].history.Observations[last]
				if obs.State != tc.state || (tc.state == "accepted") != (h.result.RepairsAccepted == 1) {
					t.Fatalf("state = %s, want %s: %+v", obs.State, tc.state, obs)
				}
				if tc.bridge && !tc.failedBridge && (h.work[0].policyWorkID != effective.WorkID ||
					h.work[0].history.WorkID != a.WorkID ||
					h.work[0].history.TicketRef != "ticket-original" ||
					!slices.Contains(h.work[0].history.Observations[1].DispositionRefs, "policy-reconciliation")) {
					t.Fatalf("policy anchor or original ticket lost: %+v", h.work[0].history)
				}
				if tc.linked && (len(h.result.New) != 0 || len(h.transitionHolds) != 0 ||
					!slices.Contains(h.work[0].history.Observations[1].DispositionRefs, "linked-reconciliation")) {
					t.Fatalf("linked baseline lost its reconciliation or projected historical new work: %+v", h.result)
				}
				if tc.mode == "change" && !tc.linked && origin == "preserve" &&
					!slices.Contains(h.result.Source.Reasons, Hold{a.WorkID, "investigate_regression"}) {
					t.Fatalf("change lost earlier protected control regression: %+v", h.result.Source)
				}
				if tc.intermediate && tc.state != "held" &&
					(!slices.Contains(obs.BehaviorRefs, "anchor-"+y.EntryID) || !slices.Contains(obs.ComparisonIDs, "bd")) {
					t.Fatalf("missing first actionable branch proof: %+v", obs)
				}
				if tc.state != "held" && (!slices.Contains(obs.BehaviorRefs, "adjacent-"+y.EntryID) ||
					!slices.Contains(obs.BehaviorRefs, "adjacent-"+a.EntryID) ||
					!slices.Contains(obs.BehaviorRefs, "group-"+a.EntryID) ||
					!slices.Contains(obs.BehaviorRefs, "group-"+y.EntryID)) {
					t.Fatalf("proofs not scoped to both pairs and original callers: %+v", obs)
				}
				if tc.sustain {
					p, q = sustainNewlyActionableSplit(t, h, a, x, y, p, q, tc)
					last += 2
				}
				if tc.recur && !(tc.sustain && origin == "preserve") {
					returnRef, directReturn, adjacentReturn := "D", "ad", "cd"
					if tc.sustain {
						returnRef, directReturn, adjacentReturn = "F", "af", "ef"
					}
					if origin == "investigate" {
						h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", directReturn, "A", returnRef}] = verificationDisposition{Ref: "investigated-return"}
					}
					next := q
					next.Action, next.Status = "repair", "confirmed"
					h.byFinding = append(h.byFinding, map[string]Item{p.FindingID: p, next.FindingID: next})
					h.captures = append(h.captures, h.captures[last])
					h.captures[last+1].items = []Item{p, next}
					h.req.CaptureRefs = append(h.req.CaptureRefs, returnRef)
					h.steps = append(h.steps, verificationObjective{})
					ad := testHistoryComparison(directReturn, []ComparisonRow{
						{WorkID: a.WorkID, Relation: "split", Outcome: "open", CandidateIDs: candidates},
					}, p, next)
					ad.MeasuredCoverage = true
					h.computed[verificationPairKey{0, last + 1}] = ad
					if tc.sustain {
						for _, before := range []int{1, 2} {
							oldItems := h.captures[before].items
							leftOutcome, leftReasons := successorOutcome(oldItems[0], p, nil)
							rightOutcome, rightReasons := successorOutcome(oldItems[1], next, nil)
							retention := testHistoryComparison(h.req.CaptureRefs[before]+returnRef, []ComparisonRow{
								{WorkID: oldItems[0].WorkID, Relation: "matched", Outcome: leftOutcome, Reasons: leftReasons, CandidateIDs: []string{p.FindingID}},
								{WorkID: oldItems[1].WorkID, Relation: "moved", Outcome: rightOutcome, Reasons: rightReasons, CandidateIDs: []string{next.FindingID}},
							}, p, next)
							retention.MeasuredCoverage = true
							h.computed[verificationPairKey{before, last + 1}] = retention
						}
					}
					runOutcomeHistory(t, h, testHistoryComparison(adjacentReturn, []ComparisonRow{
						{WorkID: p.WorkID, Relation: "matched", Outcome: "unchanged", CandidateIDs: []string{p.FindingID}},
						{WorkID: q.WorkID, Relation: "matched", Outcome: "regressed", CandidateIDs: []string{q.FindingID}},
					}, p, next), last+1)
					want := "regressed"
					if tc.noApproval || tc.breakSustain {
						want = "open"
					}
					if got := h.work[0].history.Observations[last+1].State; got != want {
						t.Fatalf("after losing control, history state = %s, want %s", got, want)
					}
				}
			})
		}
	}
}

func sustainNewlyActionableSplit(t *testing.T, h *verificationChain, a, x, y, p, q Item, tc newlyActionableSplitCase) (Item, Item) {
	t.Helper()
	ids := []string{p.FindingID, q.FindingID}
	for i, stage := range []struct{ previous, capture, group, anchor, adjacent string }{{"C", "D", "ad", "bd", "cd"}, {"D", "E", "ae", "be", "de"}} {
		n := i + 3
		previousQ := q
		q.WorkID, q.EntryID = "moved-"+stage.capture, "moved-caller-"+stage.capture
		h.captures = append(h.captures, h.captures[n-1])
		h.captures[n].items = []Item{p, q}
		h.byFinding = append(h.byFinding, map[string]Item{p.FindingID: p, q.FindingID: q})
		h.req.CaptureRefs = append(h.req.CaptureRefs, stage.capture)
		h.steps = append(h.steps, verificationObjective{})
		if a.Action == "investigate" {
			h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", stage.group, "A", stage.capture}] =
				verificationDisposition{Ref: "investigated-" + stage.capture}
		}
		for _, caller := range h.work[0].contract.Callers {
			id := caller.Assertions[0].AssertionID
			for _, source := range []string{"A", "B"} {
				proof := h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, id, source, "C"}]
				proof.Ref, proof.After.CaptureRef = source+stage.capture+"-"+caller.Caller, stage.capture
				if tc.breakSustain && i == 0 && source == "B" && caller.Caller == y.EntryID {
					continue
				}
				h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, id, source, stage.capture}] = proof
			}
		}
		outcome, reasons := successorOutcome(a, p, nil)
		group := testHistoryComparison(stage.group, []ComparisonRow{{WorkID: a.WorkID, Relation: "split", Outcome: outcome, Reasons: reasons, CandidateIDs: ids}}, p, q)
		group.MeasuredCoverage = true
		h.computed[verificationPairKey{0, n}] = group
		yOutcome, yReasons := successorOutcome(y, q, nil)
		anchor := testHistoryComparison(stage.anchor, []ComparisonRow{
			{WorkID: x.WorkID, Relation: "matched", Outcome: "candidate_resolved", CandidateIDs: []string{p.FindingID}},
			{WorkID: y.WorkID, Relation: "moved", Outcome: yOutcome, Reasons: yReasons, CandidateIDs: []string{q.FindingID}},
		}, p, q)
		anchor.MeasuredCoverage = true
		h.computed[verificationPairKey{1, n}] = anchor
		adjacent := testHistoryComparison(stage.adjacent, []ComparisonRow{
			{WorkID: p.WorkID, Relation: "matched", Outcome: "unchanged", CandidateIDs: []string{p.FindingID}},
			{WorkID: previousQ.WorkID, Relation: "moved", Outcome: "unchanged", CandidateIDs: []string{q.FindingID}},
		}, p, q)
		if i > 0 {
			firstProtected := h.captures[2].items[1]
			retention := testHistoryComparison("ce", []ComparisonRow{
				{WorkID: p.WorkID, Relation: "matched", Outcome: "unchanged", CandidateIDs: []string{p.FindingID}},
				{WorkID: firstProtected.WorkID, Relation: "moved", Outcome: "unchanged", CandidateIDs: []string{q.FindingID}},
			}, p, q)
			retention.MeasuredCoverage = true
			h.computed[verificationPairKey{2, n}] = retention
		}
		runOutcomeHistory(t, h, adjacent, n)
		state := "ready_for_review"
		if tc.breakSustain && i == 0 {
			state = "held"
		}
		work := &h.work[0]
		obs := work.history.Observations[n]
		if obs.State != state || slices.ContainsFunc(obs.DispositionRefs, func(ref string) bool { return ref == "approval-"+a.EntryID || ref == "approval-"+y.EntryID }) {
			t.Fatalf("capture %s published historical approval: %+v", stage.capture, obs)
		}
		if work.accepted != (!tc.noApproval && !tc.breakSustain) {
			t.Fatalf("capture %s recurrence basis = %t, holds = %+v", stage.capture, work.accepted, obs.Holds)
		}
	}
	return p, q
}

func stageSplitPolicyAnchor(t *testing.T, h *verificationChain, a Item, failed bool) Item {
	t.Helper()
	old := a
	old.Action, old.Status, old.FindingID = "context", "not_applicable", "old"
	effective := a
	effective.WorkID = "policy-work"
	h.work[0].original, h.work[0].history.FindingID = old, old.FindingID
	h.work[0].history.Observations[0] = historyObservation("O", Pins{})
	h.work[0].history.Observations[0].CandidateIDs = []string{old.FindingID}
	h.work[0].history.Observations[0].Relationship, h.work[0].history.Observations[0].State = "first_seen", "context"
	h.req.CaptureRefs = append([]string{"O"}, h.req.CaptureRefs...)
	h.captures = append([]boundCapture{h.captures[0]}, h.captures...)
	h.captures[0].items, h.captures[1].items = []Item{old}, []Item{effective}
	h.byFinding = append([]map[string]Item{{old.FindingID: old}}, h.byFinding...)
	h.byFinding[1] = map[string]Item{effective.FindingID: effective}
	h.steps = append([]verificationObjective{{}}, h.steps...)
	for n := 1; n < len(h.steps); n++ {
		h.steps[n].BaselineRef = "A"
	}
	h.baseline = 1
	h.bridgeMeasured = true
	h.inventory[a.WorkID] = h.work[0].contract
	if !failed {
		h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "oa", "O", "A"}] =
			verificationDisposition{Ref: "policy-reconciliation", OriginFindingID: old.FindingID,
				ReplacementFindingIDs: []string{effective.FindingID}, ContinuedCallers: []string{a.EntryID}}
	}
	oa := testHistoryComparison("oa", []ComparisonRow{
		{WorkID: a.WorkID, Relation: "moved", Outcome: "unchanged", CandidateIDs: []string{effective.FindingID}},
	}, effective)
	runOutcomeHistory(t, h, oa, 1)
	h.bridgeMeasured = false
	return effective
}

func addSplitBridgeOriginPair(h *verificationChain, original, left, right Item, n int, failed bool) {
	outcome := "held"
	var ids []string
	if !failed {
		outcome = "open"
		ids = []string{left.FindingID, right.FindingID}
		slices.Sort(ids)
	}
	out := testHistoryComparison("o"+h.req.CaptureRefs[n], []ComparisonRow{
		{WorkID: original.WorkID, Relation: "ambiguous", Outcome: outcome, CandidateIDs: ids, Reasons: []string{"relationship_ambiguous"}},
	}, left, right)
	h.computed[verificationPairKey{0, n}] = out
}

func TestVerificationReviewedAbsenceRetainsRemovalRecurrenceBasis(t *testing.T) {
	for _, control := range []string{"reviewed", "no second review", "no second behavior", "unmeasured", "no first acceptance", "inventory changed", "retired caller"} {
		t.Run(control, func(t *testing.T) {
			h, a, _, _, _, d, _ := verificationChronology(t, control != "no first acceptance")
			h.work = h.work[:1]
			h.req.Mode, h.req.CaptureRefs = "change", []string{"A", "B", "C", "D"}
			h.steps, h.captures, h.byFinding = make([]verificationObjective, 4), make([]boundCapture, 4), make([]map[string]Item, 4)
			h.byFinding[0], h.captures[0].items = map[string]Item{a.FindingID: a}, []Item{a}
			h.byFinding[3], h.captures[3].items = map[string]Item{d.FindingID: d}, []Item{d}
			assertion := h.work[0].contract.Callers[0].Assertions[0]
			behavior := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}]
			for n, end := range []string{"B", "C"} {
				comparison := []string{"ab", "ac"}[n]
				behavior.After.CaptureRef = end
				if n == 1 {
					behavior.Ref = "continued-absence"
				}
				if n == 0 || control != "no second behavior" {
					h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", end}] = behavior
				}
				if n == 0 || control != "no second review" {
					h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", comparison, "A", end}] = verificationDisposition{
						Ref: "removal-" + end, BehaviorRefs: []string{behavior.Ref}, OriginFindingID: a.FindingID, ContinuedCallers: []string{a.EntryID},
					}
				}
				if n == 1 && control == "retired caller" {
					key := dispositionKey{"remove", a.WorkID, "", comparison, "A", end}
					removal := h.proofs.dispositions[key]
					removal.ContinuedCallers = nil
					h.proofs.dispositions[key] = removal
					h.proofs.dispositions[dispositionKey{"retire", a.WorkID, a.EntryID, comparison, "A", end}] =
						verificationDisposition{Ref: "retired-C", BehaviorRefs: []string{behavior.Ref}}
				}
				if n == 1 && control == "inventory changed" {
					h.steps[2].BaselineRef, h.steps[3].BaselineRef = "C", "C"
					next := h.work[0].contract
					caller := next.Callers[0]
					changed := assertion
					changed.AssertionID = "new-independent-assertion"
					caller.Assertions = append(slices.Clone(caller.Assertions), changed)
					next.Callers = []verificationCaller{caller}
					h.inventory[a.WorkID] = next
				}
				absent := testHistoryComparison(comparison, []ComparisonRow{{WorkID: a.WorkID, Relation: "missing", Outcome: "held", Reasons: []string{"claim_missing"}}})
				adjacent := absent
				if n == 1 {
					adjacent = testHistoryComparison("bc", nil)
					absent.MeasuredCoverage = true
					h.computed[verificationPairKey{0, 2}] = absent
				}
				if n == 1 && control == "unmeasured" {
					h.computed[verificationPairKey{1, 2}], h.adjacent, h.final = adjacent, adjacent, absent
					if err := h.step(2, adjacent); err != nil {
						t.Fatal(err)
					}
				} else {
					runOutcomeHistory(t, h, adjacent, n+1)
				}
			}
			c := h.work[0].history.Observations[2]
			if (control == "reviewed" || control == "no first acceptance" || control == "retired caller") && (c.State != "ready_for_review" || !slices.Contains(c.DispositionRefs, "removal-C") || slices.Contains(c.DispositionRefs, "acceptance")) {
				t.Fatalf("current removal state or receipt = %+v", c)
			}
			ad := testHistoryComparison("ad", []ComparisonRow{{WorkID: a.WorkID, Relation: "matched", Outcome: "open", CandidateIDs: []string{d.FindingID}}}, d)
			ad.MeasuredCoverage = true
			h.computed[verificationPairKey{0, 3}] = ad
			runOutcomeHistory(t, h, testHistoryComparison("cd", nil, d), 3)
			want := "open"
			if control == "reviewed" {
				want = "regressed"
			}
			if got := h.work[0].history.Observations[3]; got.State != want {
				t.Fatalf("return state = %s, want %s: C=%+v D=%+v", got.State, want, c, got)
			}
			if err := h.finish(h.transitionHolds, nil); err != nil {
				t.Fatal(err)
			}
			if control == "reviewed" && (!slices.Contains(h.result.Regressed, a.WorkID) || h.result.Source.State != "held") {
				t.Fatalf("change assessment missed accepted removal return: %+v", h.result)
			}
		})
	}
}

func TestVerificationSingleProtectionRetainsRecurrenceBasis(t *testing.T) {
	for _, origin := range []string{"repair", "context"} {
		for _, control := range []string{"reviewed move", "linked", "unmeasured", "weak", "missing proof", "missing acceptance"} {
			t.Run(origin+"/"+control, func(t *testing.T) {
				h, a, _, b, _, c, _ := verificationChronology(t, false)
				h.work = h.work[:1]
				a.Action, b.Action, c.Action = origin, "repair", "preserve"
				h.work[0].original = a
				b.EntryID = a.EntryID
				d := c
				d.WorkID, d.EntryID = "d-work", "d-caller"
				e := d
				e.Action = "repair"
				stages := []Item{a, b, c, d, e}
				h.req.CaptureRefs = []string{"A", "B", "C", "D", "E"}
				h.captures, h.steps, h.byFinding = make([]boundCapture, 5), make([]verificationObjective, 5), make([]map[string]Item, 5)
				for n, item := range stages {
					h.captures[n].items = []Item{item}
					h.byFinding[n] = map[string]Item{item.FindingID: item}
				}
				start, comparison := "A", "ac"
				if origin == "context" {
					start, comparison = "B", "bc"
				}
				id := h.work[0].contract.Callers[0].Assertions[0].AssertionID
				source := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, id, "A", "B"}]
				for _, end := range []string{"C", "D"} {
					proof := source
					proof.Before.CaptureRef, proof.After.CaptureRef, proof.Ref = start, end, "proof-"+end
					if control != "missing proof" || end != "D" {
						h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, id, start, end}] = proof
					}
				}
				if control != "missing acceptance" {
					h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, a.EntryID, comparison, start, "C"}] =
						verificationDisposition{Ref: "acceptance-C", BehaviorRefs: []string{"proof-C"}}
				}
				if control == "linked" {
					h.baseline = 3
					h.steps[3].BaselineRef, h.steps[4].BaselineRef = "D", "D"
					h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "ad", "A", "D"}] =
						verificationDisposition{Ref: "linked-D", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{d.FindingID}, ContinuedCallers: []string{a.EntryID}}
				}
				stepSingleProtectionHistory(t, h, stages, control)
				observations := h.work[0].history.Observations
				if after := observations[3]; after.State == "accepted" || slices.Contains(after.DispositionRefs, "acceptance-C") {
					t.Fatalf("later capture published historical approval: %+v", after)
				}
				want := "open"
				if control == "reviewed move" || control == "linked" {
					want = "regressed"
				}
				if got := observations[4]; got.State != want {
					t.Fatalf("return state = %s, want %s: D=%+v E=%+v", got.State, want, observations[3], got)
				}
			})
		}
	}
}

func stepSingleProtectionHistory(t *testing.T, h *verificationChain, stages []Item, control string) {
	t.Helper()
	for n := 1; n < len(stages); n++ {
		for before, from := range stages[:n] {
			to := stages[n]
			outcome, reasons := successorOutcome(from, to, nil)
			id := string(rune('a'+before)) + string(rune('a'+n))
			pair := testHistoryComparison(id, []ComparisonRow{{WorkID: from.WorkID, Evidence: evidenceRef(from),
				Relation: "moved", Outcome: outcome, Reasons: reasons, CandidateIDs: []string{to.FindingID}}}, to)
			pair.MeasuredCoverage = true
			h.computed[verificationPairKey{before, n}] = pair
		}
		h.adjacent, h.final = h.computed[verificationPairKey{n - 1, n}], h.computed[verificationPairKey{0, n}]
		if n == 3 && control == "unmeasured" {
			h.adjacent.MeasuredCoverage = false
		}
		if n == 3 && control == "weak" {
			id := stages[n].FindingID
			candidate := h.adjacent.candidates[id]
			candidate.ReverseLinks[0].Basis = "weak"
			h.adjacent.candidates[id] = candidate
		}
		if err := h.step(n, h.adjacent); err != nil {
			t.Fatal(err)
		}
	}
}
