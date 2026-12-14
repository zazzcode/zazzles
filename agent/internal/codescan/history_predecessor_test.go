package codescan

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestVerificationTransitionCanSupplyAbsentContract(t *testing.T) {
	h, a, _, b, _, _, _ := verificationChronology(t, false)
	w := &h.work[0]
	original := w.contract
	w.contract, w.history.TicketRef = verificationWork{}, ""
	h.inventory = map[string]verificationWork{b.WorkID: original}
	changed, err := h.joinInventory(w, []string{b.FindingID}, 1)
	if err != nil || !changed || w.contract.WorkID != a.WorkID || w.history.TicketRef != original.Ticket ||
		len(w.contract.Callers) != 1 || len(w.contract.Callers[0].Assertions) != 1 || len(h.transitionHolds) != 0 {
		t.Fatalf("mapped contract could not supply prior missing inventory: %+v / %+v / %v", w.contract, h.transitionHolds, err)
	}
}

func TestVerificationTransitionHoldsConflictingInventory(t *testing.T) {
	for _, policy := range []bool{false, true} {
		t.Run(map[bool]string{false: "migration", true: "policy"}[policy], func(t *testing.T) {
			h, a, _, b, _, c, _ := verificationChronology(t, true)
			h.steps[1].BaselineRef, h.steps[2].BaselineRef = "B", "B"
			h.work = h.work[:1]
			original := h.work[0].contract.Callers[0].Assertions[0]
			change := original
			change.Expectation = "changed expected behavior"
			h.inventory = map[string]verificationWork{
				b.WorkID: {WorkID: b.WorkID, Ticket: "conflicting-ticket", Callers: []verificationCaller{{Caller: a.EntryID, Assertions: []verificationAssertion{change}}}},
			}
			ab := testHistoryComparison("ab", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{b.FindingID}},
			}, b)
			ab.EvaluationOnly, ab.MeasuredCoverage = policy, !policy
			h.bridgeMeasured, h.adjacent, h.computed[verificationPairKey{0, 1}] = policy, ab, ab
			h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
				Ref: "review", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{b.FindingID}, ContinuedCallers: []string{a.EntryID},
			}
			if err := h.step(1, ab); err != nil {
				t.Fatal(err)
			}
			c.Action, c.Status = "preserve", "protected"
			h.byFinding[2][c.FindingID], h.captures[2].items = c, []Item{c}
			ac := testHistoryComparison("ac", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{c.FindingID}},
			}, c)
			bc := testHistoryComparison("bc", []ComparisonRow{
				{WorkID: b.WorkID, Outcome: "unchanged", Relation: "matched", CandidateIDs: []string{c.FindingID}},
			}, c)
			h.bridgeMeasured, h.adjacent = false, bc
			h.computed[verificationPairKey{0, 2}], h.computed[verificationPairKey{1, 2}] = ac, bc
			if err := h.step(2, bc); err != nil {
				t.Fatal(err)
			}
			work := h.work[0]
			if work.contract.Callers[0].Assertions[0] != original || work.history.TicketRef != "ticket-original" || work.accepted || work.history.State != "held" {
				t.Fatalf("conflict allowed inventory replacement or acceptance: %+v", work)
			}
			for _, hold := range []Hold{{a.WorkID, "predecessor_ticket_conflict"}, {a.EntryID, "predecessor_assertion_conflict"}} {
				if !slices.Contains(work.history.Observations[1].Holds, hold) || !slices.Contains(work.history.Observations[2].Holds, hold) {
					t.Fatalf("unresolved conflict did not persist: %+v", work.history.Observations)
				}
			}
		})
	}
}

func TestVerificationPolicyBridgeRejectsSharedPriorFinding(t *testing.T) {
	h, a, x, b, _, _, _ := verificationChronology(t, false)
	h.steps[1].BaselineRef = "B"
	h.work[1].history.Observations[0].CandidateIDs = []string{a.FindingID}
	ab := testHistoryComparison("ab", []ComparisonRow{
		{WorkID: a.WorkID, Outcome: "held", Relation: "moved", CandidateIDs: []string{b.FindingID}},
		{WorkID: x.WorkID, Outcome: "held", Relation: "missing"},
	}, b)
	ab.EvaluationOnly = true
	h.bridgeMeasured, h.adjacent, h.computed[verificationPairKey{0, 1}] = true, ab, ab
	h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
		Ref: "review", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{b.FindingID}, ContinuedCallers: []string{a.EntryID},
	}
	if err := h.step(1, ab); err != nil {
		t.Fatal(err)
	}
	if h.work[0].policyWorkID != "" || !slices.Contains(h.transitionHolds, Hold{a.WorkID, "policy_bridge_reconciliation_required"}) {
		t.Fatalf("two retained originals could share a prior bridge edge: %+v", h.transitionHolds)
	}
}

func TestVerificationTransitionInventoryLimit(t *testing.T) {
	h, _, _, b, _, _, _ := verificationChronology(t, false)
	w := &h.work[0]
	before := w.contract
	h.budget.references = maxReferences - 4
	_, err := h.joinInventory(w, []string{b.FindingID}, 1)
	if err == nil || !strings.Contains(err.Error(), "size_limit") || len(w.contractHolds) != 0 ||
		w.contract.Ticket != before.Ticket || !slices.Equal(w.contract.Callers[0].Assertions, before.Callers[0].Assertions) {
		t.Fatalf("one-over assertion expansion returned a partial contract: %+v / %v", w.contract, err)
	}
}

func TestVerificationChangeUsesLinkedSamePolicyBaseline(t *testing.T) {
	for _, tc := range []struct {
		name, origin, status string
		newLoss, oldLoss     bool
	}{
		{"historical practice", "repair", "poor_practice", false, false},
		{"historical protection loss", "preserve", "protected_for_claim", false, true},
		{"historical context transition", "context", "not_applicable", false, false},
		{"actual loss after baseline", "preserve", "protected_for_claim", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
			c, d := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
			a.items, b.items, c.items, d.items = a.items[:1], b.items[:1], c.items[:1], d.items[:1]
			a.items[0].Action, a.items[0].Status = tc.origin, tc.status
			if tc.newLoss {
				b.items[0].Action, b.items[0].Status = tc.origin, tc.status
				c.items[0].Action, c.items[0].Status = tc.origin, tc.status
			}
			h := matrixChain("change", a, b, c, d)
			h.req.RepositoryID = "matrix"
			prefix := matrixChain("change", a, b)
			past := verificationObjective{
				Kind: "objective", RepositoryID: "matrix", Workflow: "source_only", BaselineRef: h.req.CaptureRefs[0],
				ObjectiveSHA256: h.req.Captures[0].ObjectiveSHA256, ScopeSHA256: h.req.Captures[0].ScopeSHA256,
				CaptureRefs: h.req.CaptureRefs[:2], ReviewAt: "2026-12-13T00:00:00Z", Work: []verificationWork{},
			}
			prefix.steps[0], prefix.steps[1], prefix.objective = past, past, past
			if err := prefix.build(); err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			for _, record := range prefix.result.HistoryRecords {
				raw, err := canonical(record)
				if err != nil {
					t.Fatal(err)
				}
				h.req.HistoryRefs = append(h.req.HistoryRefs, proofTestArtifact(t, dir, raw))
			}
			current := past
			current.BaselineRef, current.CaptureRefs = h.req.CaptureRefs[2], h.req.CaptureRefs[2:]
			current.PredecessorRef, current.ExpectedHistoryHead = proofTestRecord(t, dir, past), prefix.result.HistoryHead
			h.req.ObjectiveRef = proofTestRecord(t, dir, current)
			catalog, err := openVerificationCatalog(dir, h.budget)
			if err != nil {
				t.Fatal(err)
			}
			defer catalog.Close()
			objectives, holds, err := readVerificationObjectives(h.req, catalog)
			if err != nil || len(holds) != 0 || objectives.baseline != 2 {
				t.Fatalf("linked objectives did not bind: %+v %v %v", objectives, holds, err)
			}
			h.steps, h.objective, h.baseline = objectives.steps, objectives.current, objectives.baseline
			pair, err := compareBound(verificationPair(h.req.Captures[0], h.req.Captures[2]), h.captures[0], h.captures[2], new(budget))
			if err != nil {
				t.Fatal(err)
			}
			work := a.items[0]
			h.proofs.dispositions[dispositionKey{"reconcile", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[2]}] =
				verificationDisposition{Ref: "reviewed-baseline", OriginFindingID: work.FindingID, ReplacementFindingIDs: []string{c.items[0].FindingID}}
			if err := h.build(); err != nil {
				t.Fatal(err)
			}
			holds, err = h.checkHistory(catalog)
			if err != nil || len(holds) != 0 || len(h.transitionHolds) != 0 {
				t.Fatalf("reconciliation or checked history blocked: %v / %v / %v", err, holds, h.transitionHolds)
			}
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			if got := slices.Contains(h.result.Debt, work.WorkID); got == tc.newLoss ||
				(h.result.Source.State == "held") != tc.newLoss || len(h.result.New) != 0 ||
				slices.Contains(h.result.Regressed, work.WorkID) != (tc.oldLoss || tc.newLoss) {
				t.Fatalf("linked change result source=%+v debt=%v new=%v historical losses=%v", h.result.Source, h.result.Debt, h.result.New, h.result.Regressed)
			}
		})
	}
}

func TestVerificationDelayedProtectionUsesReviewedSplitContinuation(t *testing.T) {
	for _, tc := range []struct {
		name, state                                                                                                               string
		moved, noDelayed, noOriginal, noGroup, noApproval, ambiguous, unreviewed, unchanged, missing, narrow, extra, intermediate bool
	}{
		{name: "reviewed protected descendants", state: "accepted"},
		{name: "reviewed move retains original caller", state: "accepted", moved: true},
		{name: "unchanged actionable intermediate", state: "accepted", intermediate: true},
		{name: "missing new caller continuation proof", state: "held", noDelayed: true},
		{name: "missing original caller continuation proof", state: "held", noOriginal: true},
		{name: "unassociated protected descendant", state: "held", extra: true},
		{name: "missing original group proof", state: "held", noGroup: true},
		{name: "group proof without full acceptance", state: "ready_for_review", noApproval: true},
		{name: "ambiguous continuation", state: "held", ambiguous: true},
		{name: "missing adjacent continuation", state: "held", missing: true},
		{name: "unmeasured adjacent continuation", state: "held", narrow: true},
		{name: "unreviewed earlier split", state: "held", unreviewed: true},
		{name: "unchanged actionable caller behavior", state: "held", unchanged: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, a, _, x, y, p, q := verificationChronology(t, false)
			h.work = h.work[:1]
			x.Action, x.Status = a.Action, a.Status
			p.Action, p.Status, q.Action, q.Status = "preserve", "protected", "preserve", "protected"
			q.EntryID = y.EntryID
			if tc.moved {
				q.EntryID = "moved-protected-caller"
			}
			h.byFinding[1][x.FindingID], h.byFinding[1][y.FindingID] = x, y
			h.captures[1].items = []Item{x, y}
			h.byFinding[2][p.FindingID], h.byFinding[2][q.FindingID] = p, q
			h.captures[2].items = []Item{p, q}
			latestNumber, olderRef, latestRef, originComparison := 2, "B", "C", "ac"
			if tc.intermediate {
				latestNumber, olderRef, latestRef, originComparison = 3, "C", "D", "ad"
				h.req.CaptureRefs = append(h.req.CaptureRefs, latestRef)
				h.steps = append(h.steps, verificationObjective{})
				h.byFinding = append(h.byFinding, h.byFinding[2])
				h.byFinding[2] = maps.Clone(h.byFinding[1])
				h.captures = append(h.captures, h.captures[2])
				h.captures[2].items = []Item{x, y}
			}
			groupCaller := h.work[0].contract.Callers[0]
			newCaller := verificationCaller{Caller: y.EntryID, Assertions: slices.Clone(groupCaller.Assertions)}
			if tc.unchanged {
				newCaller.Assertions[0].BeforeResult = newCaller.Assertions[0].AfterResult
				newCaller.Assertions[0].Discriminating = false
			}
			h.work[0].contract.Callers = append(h.work[0].contract.Callers, newCaller)
			assertion := groupCaller.Assertions[0].AssertionID
			source := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}]
			for _, caller := range []verificationCaller{groupCaller, newCaller} {
				proof := source
				proof.After.CaptureRef, proof.Ref = latestRef, "group-"+caller.Caller
				proof.Before.Result, proof.Before.ExpectedResult = caller.Assertions[0].BeforeResult, caller.Assertions[0].BeforeResult
				if !tc.noGroup || caller.Caller != y.EntryID {
					h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion, "A", latestRef}] = proof
				}
				if !tc.noApproval || caller.Caller != y.EntryID {
					h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, caller.Caller, originComparison, "A", latestRef}] =
						verificationDisposition{Ref: "accepted-" + caller.Caller, BehaviorRefs: []string{proof.Ref}}
				}
				if caller.Caller == y.EntryID && !tc.noDelayed || caller.Caller == a.EntryID && !tc.noOriginal {
					proof.Before.CaptureRef, proof.Ref = olderRef, "continued-"+caller.Caller
					h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion, olderRef, latestRef}] = proof
				}
			}
			abRow := ComparisonRow{WorkID: a.WorkID, Outcome: "open", Relation: "split", CandidateIDs: []string{x.FindingID, y.FindingID}}
			if tc.unreviewed {
				abRow.Relation, abRow.Outcome, abRow.Reasons = "ambiguous", "held", []string{"relationship_ambiguous"}
			}
			ab := testHistoryComparison("ab", []ComparisonRow{abRow}, x, y)
			runOutcomeHistory(t, h, ab, 1)
			if tc.intermediate {
				midOrigin := testHistoryComparison("ac", []ComparisonRow{abRow}, x, y)
				midAdjacent := testHistoryComparison("bc", []ComparisonRow{
					{WorkID: x.WorkID, Outcome: "open", Relation: "matched", CandidateIDs: []string{x.FindingID}},
					{WorkID: y.WorkID, Outcome: "open", Relation: "matched", CandidateIDs: []string{y.FindingID}},
				}, x, y)
				h.computed[verificationPairKey{0, 2}] = midOrigin
				runOutcomeHistory(t, h, midAdjacent, 2)
			}
			candidates := []Item{p, q}
			candidateIDs := []string{p.FindingID, q.FindingID}
			if tc.extra {
				extra := p
				extra.FindingID, extra.WorkID = "z", "extra-unassociated-work"
				h.byFinding[latestNumber][extra.FindingID] = extra
				h.captures[latestNumber].items = append(h.captures[latestNumber].items, extra)
				candidates, candidateIDs = append(candidates, extra), append(candidateIDs, extra.FindingID)
			}
			ac := testHistoryComparison(originComparison, []ComparisonRow{{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "split",
				CandidateIDs: candidateIDs}}, candidates...)
			ac.MeasuredCoverage = true
			next := ComparisonRow{WorkID: y.WorkID, Outcome: "candidate_resolved", Relation: "matched", CandidateIDs: []string{q.FindingID}}
			if tc.moved {
				next.Relation = "moved"
			}
			if tc.ambiguous {
				next.Relation, next.Outcome, next.Reasons = "ambiguous", "held", []string{"relationship_ambiguous"}
			}
			if tc.missing {
				next.Relation, next.Outcome, next.CandidateIDs = "missing", "held", nil
			}
			bc := testHistoryComparison(olderRef+latestRef, []ComparisonRow{{WorkID: x.WorkID, Outcome: "candidate_resolved", Relation: "matched",
				CandidateIDs: []string{p.FindingID}}, next}, p, q)
			h.computed[verificationPairKey{0, latestNumber}] = ac
			if tc.narrow {
				h.adjacent, h.final = bc, ac
				h.computed[verificationPairKey{latestNumber - 1, latestNumber}] = bc
				if err := h.step(latestNumber, bc); err != nil {
					t.Fatal(err)
				}
			} else {
				runOutcomeHistory(t, h, bc, latestNumber)
			}
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			latest := h.work[0].history.Observations[latestNumber]
			if latest.State != tc.state || (tc.state == "accepted") != (h.result.RepairsAccepted == 1) ||
				(tc.state == "held") != (h.result.Source.State == "held") ||
				tc.state != "held" && (!slices.Contains(latest.BehaviorRefs, "continued-"+y.EntryID) ||
					!slices.Contains(latest.BehaviorRefs, "continued-"+a.EntryID)) ||
				(tc.missing || tc.narrow) && !slices.Contains(latest.Holds, Hold{y.EntryID, "relationship_history_conflict"}) ||
				tc.extra && !slices.Contains(latest.Holds, Hold{a.EntryID, "relationship_history_conflict"}) {
				t.Fatalf("delayed protected caller incorrect: %+v, source %+v", latest, h.result.Source)
			}
		})
	}
}

func TestVerificationSameOriginSplitCannotConvergeDuringRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, mode                                              string
		adjacentProof, mixed, missing                           bool
		later, mergedOpen, unselected, shared, linked, residual bool
	}{
		{name: "final with missing adjacent proof", mode: "final"},
		{name: "final with complete adjacent proof", mode: "final", adjacentProof: true},
		{name: "change with missing adjacent proof", mode: "change"},
		{name: "change with complete adjacent proof", mode: "change", adjacentProof: true},
		{name: "selected batch with missing adjacent proof", mode: "batch"},
		{name: "selected batch with complete adjacent proof", mode: "batch", adjacentProof: true},
		{name: "actionable and protected siblings", mode: "final", adjacentProof: true, mixed: true},
		{name: "later match after merge", mode: "final", adjacentProof: true, later: true},
		{name: "shared caller still has two branches", mode: "final", adjacentProof: true, shared: true},
		{name: "later linked baseline cannot erase lost mapping", mode: "change", adjacentProof: true, later: true, linked: true},
		{name: "residual leaves unresolved mapping visible", mode: "batch", adjacentProof: true, mergedOpen: true, later: true, unselected: true, residual: true},
		{name: "later match after missing sibling", mode: "change", adjacentProof: true, missing: true, later: true},
		{name: "unselected later protection after open merge", mode: "batch", adjacentProof: true, mergedOpen: true, later: true, unselected: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, a, other, x, y, p, _ := verificationChronology(t, false)
			h.req.Mode = tc.mode
			if tc.mode == "batch" {
				selected := a.WorkID
				if tc.unselected {
					selected = other.WorkID
				}
				h.req.WorkIDs = []string{selected}
			}
			other.Action, other.Status = "preserve", "protected"
			h.work[1].original, h.byFinding[0][other.FindingID] = other, other
			h.work[1].history.Observations[0].State = "protected"
			selectedB, selectedC := other, other
			selectedB.FindingID, selectedC.FindingID = "selected-b", "selected-c"
			x.Action, x.Status = a.Action, a.Status
			if tc.shared {
				y.EntryID = x.EntryID
			}
			if tc.mixed {
				y.Action, y.Status = "preserve", "protected"
			}
			p.Action, p.Status = "preserve", "protected"
			outcome := "candidate_resolved"
			if tc.mergedOpen {
				p.Action, p.Status, outcome = a.Action, a.Status, "open"
			}
			h.byFinding[1][x.FindingID], h.byFinding[1][y.FindingID] = x, y
			h.byFinding[1][selectedB.FindingID], h.captures[1].items = selectedB, []Item{x, y, selectedB}
			h.byFinding[2][p.FindingID], h.byFinding[2][selectedC.FindingID] = p, selectedC
			h.captures[2].items = []Item{p, selectedC}
			caller := h.work[0].contract.Callers[0]
			if !tc.shared {
				h.work[0].contract.Callers = append(h.work[0].contract.Callers, verificationCaller{Caller: y.EntryID, Assertions: caller.Assertions})
			}
			assertion := caller.Assertions[0].AssertionID
			start := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}]
			if tc.mixed {
				splitProof := start
				splitProof.Ref = "established-protection"
				h.proofs.behaviors[behaviorKey{a.WorkID, y.EntryID, assertion, "A", "B"}] = splitProof
			}
			addCurrentProof := func(after, comparison string) {
				for _, entry := range []string{a.EntryID, y.EntryID} {
					proof := start
					proof.After.CaptureRef, proof.Ref = after, "group-"+entry
					h.proofs.behaviors[behaviorKey{a.WorkID, entry, assertion, "A", after}] = proof
					h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, entry, comparison, "A", after}] =
						verificationDisposition{Ref: "accepted-" + entry, BehaviorRefs: []string{proof.Ref}}
					if tc.adjacentProof {
						proof.Before.CaptureRef, proof.Ref = "B", "adjacent-"+entry
						h.proofs.behaviors[behaviorKey{a.WorkID, entry, assertion, "B", after}] = proof
					}
				}
			}
			addCurrentProof("C", "ac")
			ab := testHistoryComparison("ab", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: "open", Relation: "split", CandidateIDs: []string{x.FindingID, y.FindingID}},
				{WorkID: other.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedB.FindingID}},
			}, x, y, selectedB)
			runOutcomeHistory(t, h, ab, 1)
			ac := testHistoryComparison("ac", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: outcome, Relation: "matched", CandidateIDs: []string{p.FindingID}},
				{WorkID: other.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedC.FindingID}},
			}, p, selectedC)
			xRow := ComparisonRow{WorkID: x.WorkID, Outcome: outcome, Relation: "merged", CandidateIDs: []string{p.FindingID}}
			yRow := ComparisonRow{WorkID: y.WorkID, Outcome: outcome, Relation: "merged", CandidateIDs: []string{p.FindingID}}
			if tc.mixed {
				yRow.Outcome = "unchanged"
			}
			if tc.missing {
				xRow.Relation = "moved"
				yRow = ComparisonRow{WorkID: y.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}}
			}
			bc := testHistoryComparison("bc", []ComparisonRow{xRow, yRow,
				{WorkID: other.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedC.FindingID}},
			}, p, selectedC)
			h.computed[verificationPairKey{0, 2}] = ac
			runOutcomeHistory(t, h, bc, 2)
			candidate := h.work[0].history.Observations[2]
			if tc.mergedOpen && candidate.State != "open" {
				t.Fatalf("unresolved mapping overwrote open work: %+v", candidate)
			}
			if tc.later {
				q, selectedD := p, selectedC
				q.Action, q.Status = "preserve", "protected"
				finalOutcome := "candidate_resolved"
				if tc.residual {
					q.Action, q.Status, finalOutcome = a.Action, a.Status, "open"
				}
				h.req.CaptureRefs = append(h.req.CaptureRefs, "D")
				h.captures = append(h.captures, boundCapture{capture: capture{items: []Item{q, selectedD}}})
				h.byFinding = append(h.byFinding, map[string]Item{q.FindingID: q, selectedD.FindingID: selectedD})
				h.steps = append(h.steps, verificationObjective{})
				addCurrentProof("D", "ad")
				ad := testHistoryComparison("ad", []ComparisonRow{
					{WorkID: a.WorkID, Outcome: finalOutcome, Relation: "matched", CandidateIDs: []string{q.FindingID}},
					{WorkID: other.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedD.FindingID}},
				}, q, selectedD)
				continuation := "unchanged"
				if tc.mergedOpen {
					continuation = "candidate_resolved"
				}
				if tc.residual {
					continuation = "open"
					h.steps[3].ReviewAt = "2026-12-13T00:00:00Z"
					h.proofs.dispositions[dispositionKey{"residual", a.WorkID, "", "ad", "A", "D"}] =
						verificationDisposition{Ref: "residual", Decision: "residual", ExpiresAt: "2026-12-14T00:00:00Z"}
				}
				cd := testHistoryComparison("cd", []ComparisonRow{
					{WorkID: p.WorkID, Outcome: continuation, Relation: "matched", CandidateIDs: []string{q.FindingID}},
					{WorkID: other.WorkID, Outcome: "unchanged", Relation: "matched", CandidateIDs: []string{selectedD.FindingID}},
				}, q, selectedD)
				if tc.linked {
					h.baseline, h.steps[3].BaselineRef = 3, "D"
					h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "ad", "A", "D"}] =
						verificationDisposition{Ref: "linked-original", OriginFindingID: a.FindingID,
							ReplacementFindingIDs: []string{q.FindingID}, ContinuedCallers: []string{a.EntryID, y.EntryID}}
					h.proofs.dispositions[dispositionKey{"reconcile", other.WorkID, "", "ad", "A", "D"}] =
						verificationDisposition{Ref: "linked-other", OriginFindingID: other.FindingID, ReplacementFindingIDs: []string{selectedD.FindingID}}
				}
				ad.MeasuredCoverage = true
				h.computed[verificationPairKey{0, 3}] = ad
				runOutcomeHistory(t, h, cd, 3)
			}
			if err := h.finish(h.transitionHolds, nil); err != nil {
				t.Fatal(err)
			}
			latest := h.work[0].history.Observations[len(h.work[0].history.Observations)-1]
			conflict := Hold{y.EntryID, "relationship_history_conflict"}
			if tc.mixed {
				conflict.Subject = x.EntryID
			}
			wantState := "held"
			if tc.residual {
				wantState = "residual"
			}
			if len(h.transitionHolds) != 0 || latest.State != wantState || (len(latest.Residuals) != 0) != tc.residual || !slices.Contains(latest.Holds, conflict) ||
				!slices.Contains(h.result.Holds, conflict) || h.result.Source.State != "held" ||
				h.result.RepairsAccepted != 0 || len(h.result.Regressed) != 0 {
				t.Fatalf("split convergence bypassed protected repair review: %+v, source %+v, accepted count %d",
					latest, h.result.Source, h.result.RepairsAccepted)
			}
		})
	}
}

func TestVerificationInterruptedSplitObligationAndReviewedRetirement(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		review, retire, omitInventory bool
	}{
		{name: "review and context cannot collapse into one control", review: true},
		{name: "unreviewed total absence cannot collapse into one control"},
		{name: "fully reviewed retirement permits acceptance", retire: true},
		{name: "retirement missing one caller inventory remains held", retire: true, omitInventory: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, a, _, x, y, p, q := verificationChronology(t, false)
			h.work = h.work[:1]
			x.Action, x.Status = a.Action, a.Status
			h.captures[1].items = []Item{x, y}
			h.byFinding[1][x.FindingID], h.byFinding[1][y.FindingID] = x, y
			caller := h.work[0].contract.Callers[0]
			if !tc.omitInventory {
				h.work[0].contract.Callers = append(h.work[0].contract.Callers, verificationCaller{Caller: y.EntryID, Assertions: caller.Assertions})
			}
			assertion := caller.Assertions[0].AssertionID
			proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}]
			addProofs := func(after, comparison string) []string {
				var refs []string
				for _, caller := range h.work[0].contract.Callers {
					record := proof
					record.After.CaptureRef, record.Ref = after, after+"-behavior-"+caller.Caller
					h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion, "A", after}] = record
					h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, caller.Caller, comparison, "A", after}] =
						verificationDisposition{Ref: after + "-accept-" + caller.Caller, BehaviorRefs: []string{record.Ref}}
					refs = append(refs, record.Ref)
				}
				return refs
			}
			ab := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: "open", Relation: "split",
				CandidateIDs: []string{x.FindingID, y.FindingID}}}, x, y)
			runOutcomeHistory(t, h, ab, 1)
			acRow := ComparisonRow{WorkID: a.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}}
			bcRows := []ComparisonRow{
				{WorkID: x.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}},
				{WorkID: y.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}},
			}
			var candidates []Item
			if tc.review {
				p.Action, p.Status, p.EntryID = "investigate", "review", x.EntryID
				q.Action, q.Status, q.EntryID = "context", "not_applicable", y.EntryID
				candidates = []Item{p, q}
				acRow.Relation, acRow.CandidateIDs, acRow.Reasons = "split", []string{p.FindingID, q.FindingID}, []string{"review_disposition_required"}
				bcRows[0].Relation, bcRows[0].CandidateIDs, bcRows[0].Reasons = "moved", []string{p.FindingID}, []string{"review_disposition_required"}
				bcRows[1].Relation, bcRows[1].CandidateIDs, bcRows[1].Reasons = "moved", []string{q.FindingID}, []string{"claim_newly_inapplicable"}
				h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ac", "A", "C"}] = verificationDisposition{Ref: "independent-review"}
			}
			h.captures[2].items, h.byFinding[2] = candidates, map[string]Item{}
			for _, candidate := range candidates {
				h.byFinding[2][candidate.FindingID] = candidate
			}
			if tc.retire {
				refs := addProofs("C", "ac")
				callers := []string{a.EntryID}
				if !tc.omitInventory {
					callers = append(callers, y.EntryID)
				}
				h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "ac", "A", "C"}] =
					verificationDisposition{Ref: "reviewed-retirement", BehaviorRefs: refs, OriginFindingID: a.FindingID, ContinuedCallers: callers}
			}
			ac, bc := testHistoryComparison("ac", []ComparisonRow{acRow}, candidates...), testHistoryComparison("bc", bcRows, candidates...)
			ac.MeasuredCoverage = true
			h.computed[verificationPairKey{0, 2}] = ac
			runOutcomeHistory(t, h, bc, 2)
			if !tc.retire {
				protection := p
				protection.Action, protection.Status = "preserve", "protected"
				h.req.CaptureRefs = append(h.req.CaptureRefs, "D")
				h.steps = append(h.steps, verificationObjective{})
				h.captures = append(h.captures, boundCapture{capture: capture{items: []Item{protection}}})
				h.byFinding = append(h.byFinding, map[string]Item{protection.FindingID: protection})
				addProofs("D", "ad")
				ad := testHistoryComparison("ad", []ComparisonRow{{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "matched",
					CandidateIDs: []string{protection.FindingID}}}, protection)
				var next []ComparisonRow
				if tc.review {
					for _, candidate := range candidates {
						next = append(next, ComparisonRow{WorkID: candidate.WorkID, Outcome: "unchanged", Relation: "merged", CandidateIDs: []string{protection.FindingID}})
					}
				}
				h.computed[verificationPairKey{0, 3}] = ad
				runOutcomeHistory(t, h, testHistoryComparison("cd", next, protection), 3)
			}
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			obs := h.work[0].history.Observations[len(h.work[0].history.Observations)-1]
			approved := tc.retire && !tc.omitInventory
			if (obs.State == "accepted") != approved || (h.result.Source.State == "held") == approved ||
				(h.result.RepairsAccepted == 1) != approved ||
				tc.omitInventory && !slices.Contains(obs.Holds, Hold{y.EntryID, "caller_inventory_required"}) ||
				!tc.retire && !slices.Contains(obs.Holds, Hold{y.EntryID, "claim_outcome_uncertain"}) {
				t.Fatalf("split interruption or retirement incorrectly resolved: %+v, source %+v", obs, h.result.Source)
			}
		})
	}
}

func TestVerificationSplitCallerIdentitySurvivesOpenMoves(t *testing.T) {
	for _, mode := range []string{"final", "change", "batch"} {
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []struct {
				name, inventory, hold, initialRightAction string
				moves                                     int
				removal, missingProof                     bool
			}{
				{"original caller qualifies protection", "original", "", "", 1, false, false},
				{"initial Review caller survives open move and protects", "original", "", "investigate", 1, false, false},
				{"initial context caller survives open move and retires", "original", "", "context", 1, true, false},
				{"moved initial Review caller cannot substitute retirement", "substituted", "caller_inventory_required", "investigate", 1, true, false},
				{"original caller qualifies through repeated moves", "original", "", "", 2, false, false},
				{"substituted caller cannot qualify protection", "substituted", "caller_inventory_required", "", 1, false, false},
				{"missing caller cannot qualify protection", "missing", "caller_inventory_required", "", 1, false, false},
				{"missing original proof holds protection", "original", "behavior_assertions_required", "", 1, false, true},
				{"original caller qualifies removal", "original", "", "", 1, true, false},
				{"substituted caller cannot qualify removal after repeated moves", "substituted", "caller_inventory_required", "", 2, true, false},
				{"missing caller cannot qualify removal", "missing", "caller_inventory_required", "", 1, true, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					h, work, caller := movedSplitFixture(t, mode, tc.inventory, tc.initialRightAction, tc.moves, tc.removal, tc.missingProof)
					if err := h.finish(nil, nil); err != nil {
						t.Fatal(err)
					}
					index := slices.IndexFunc(h.result.History, func(row WorkHistory) bool { return row.WorkID == work.WorkID })
					row := h.result.History[index]
					latest := row.Observations[len(row.Observations)-1]
					if tc.hold == "" {
						if latest.State != "accepted" || h.result.Source.State != "ready_for_review" || h.result.RepairsAccepted != 1 {
							t.Fatalf("authenticated split caller did not qualify: latest=%+v readiness=%+v", latest, h.result.Source)
						}
						if !tc.removal && !slices.Contains(latest.BehaviorRefs, "adjacent-"+caller) {
							t.Fatalf("original caller's adjacent proof omitted: %v", latest.BehaviorRefs)
						}
					} else if latest.State != "held" || h.result.Source.State != "held" || h.result.RepairsAccepted != 0 ||
						!slices.Contains(latest.Holds, Hold{caller, tc.hold}) || slices.Contains(h.result.Debt, work.WorkID) {
						t.Fatalf("wrong caller qualified or hold was omitted: latest=%+v readiness=%+v", latest, h.result.Source)
					}
				})
			}
		})
	}
}

func TestVerificationSplitCallerContinuationUsesPreviousWorkIDs(t *testing.T) {
	for _, variant := range []string{"swap", "pending swap", "review", "context", "protected", "unmeasured"} {
		t.Run(variant, func(t *testing.T) {
			h, a, _, left, right, nextLeft, nextRight := verificationChronology(t, false)
			w := &h.work[0]
			left.Action, right.Action = "repair", "repair"
			nextLeft.Action, nextRight.Action = "repair", "repair"
			switch variant {
			case "pending swap":
				left.Action, right.Action, nextLeft.Action = "investigate", "context", "investigate"
				w.actionableSplitPending = map[string]string{left.WorkID: left.EntryID, right.WorkID: right.EntryID}
			case "review":
				right.Action = "investigate"
			case "context":
				right.Action = "context"
			case "protected":
				right.Action = "preserve"
			}
			adjacentOutcome := "open"
			if right.Action == "preserve" {
				adjacentOutcome = "regressed"
			}
			if variant == "review" || variant == "context" {
				w.actionableSplitPending = map[string]string{right.WorkID: right.EntryID}
			}
			nextLeft.WorkID, nextRight.WorkID = right.WorkID, left.WorkID
			nextLeft.EntryID, nextRight.EntryID = "moved-left", "moved-right"
			h.byFinding[1][left.FindingID], h.byFinding[1][right.FindingID] = left, right
			h.byFinding[2][nextLeft.FindingID], h.byFinding[2][nextRight.FindingID] = nextLeft, nextRight
			w.splitContinuations = map[string]splitContinuation{left.WorkID: {caller: left.EntryID}, right.WorkID: {caller: right.EntryID}}
			prior, obs := historyObservation("B", Pins{}), historyObservation("C", Pins{})
			prior.Relationship, prior.CandidateIDs = "split", []string{left.FindingID, right.FindingID}
			prior.ReverseLinks = []HistoryReverseLink{{left.FindingID, a.WorkID, "reviewed"}, {right.FindingID, a.WorkID, "reviewed"}}
			obs.CandidateIDs = []string{nextLeft.FindingID, nextRight.FindingID}
			directRow := ComparisonRow{WorkID: a.WorkID, Outcome: "open", Relation: "split", CandidateIDs: obs.CandidateIDs}
			direct := testHistoryComparison("ac", []ComparisonRow{directRow}, nextLeft, nextRight)
			leftOutcome := "open"
			if variant == "pending swap" {
				leftOutcome = "held"
			}
			h.adjacent = testHistoryComparison("bc", []ComparisonRow{
				{WorkID: left.WorkID, Outcome: leftOutcome, Relation: "moved", CandidateIDs: []string{nextLeft.FindingID}},
				{WorkID: right.WorkID, Outcome: adjacentOutcome, Relation: "moved", CandidateIDs: []string{nextRight.FindingID}},
			}, nextLeft, nextRight)
			h.adjacent.MeasuredCoverage = variant != "unmeasured"
			if _, err := h.checkActionableSplitContinuations(w, &obs, historyRelation{directRow, direct, 0}, prior, 2); err != nil {
				t.Fatal(err)
			}
			if variant == "unmeasured" {
				if len(w.splitContinuations) != 0 || !slices.Contains(obs.Holds, Hold{right.EntryID, "relationship_history_conflict"}) {
					t.Fatalf("unmeasured move carried caller identity: %+v, holds %v", w.splitContinuations, obs.Holds)
				}
			} else if variant == "pending swap" {
				if len(w.actionableSplitPending) != 1 || w.actionableSplitPending[nextLeft.WorkID] != left.EntryID ||
					!slices.Contains(obs.Holds, Hold{left.EntryID, "claim_outcome_uncertain"}) ||
					slices.Contains(obs.Holds, Hold{right.EntryID, "claim_outcome_uncertain"}) {
					t.Fatalf("resumed branch erased an unrelated pending caller: pending=%v holds=%v", w.actionableSplitPending, obs.Holds)
				}
			} else if w.splitContinuations[nextLeft.WorkID].caller != left.EntryID ||
				w.splitContinuations[nextRight.WorkID].caller != right.EntryID || len(w.actionableSplitPending) != 0 || len(obs.Holds) != 0 {
				t.Fatalf("caller association crossed or flattened WorkIDs: %+v, holds %v", w.splitContinuations, obs.Holds)
			}
		})
	}
}
