package codescan

import (
	"slices"
	"testing"
)

func TestVerificationProtectedPolicyCounterpartUsesRetentionProof(t *testing.T) {
	for _, control := range []string{"retained", "missing retention", "old repair proof", "return", "failed bridge", "actionable counterpart", "context origin", "protected origin", "actionable return recovered", "actionable return without proof", "unresolved repair", "prior reviewable repair", "mixed investigated", "mixed missing proof", "reviewed policy removal", "policy removal without review", "policy removal with unresolved repair"} {
		t.Run(control, func(t *testing.T) {
			h, a, _, b, _, c, d := verificationChronology(t, true)
			h.work = h.work[:1]
			if control == "context origin" {
				a.Action, a.Status = "context", "not_applicable"
				h.work[0].original = a
			}
			if control == "protected origin" {
				a.Action, a.Status = "preserve", "protected"
				h.work[0].original = a
			}
			hadAcceptance := a.Action == "repair" && !oneOf(control, "unresolved repair", "prior reviewable repair", "policy removal with unresolved repair")
			if oneOf(control, "unresolved repair", "prior reviewable repair", "policy removal with unresolved repair") {
				delete(h.proofs.dispositions, dispositionKey{"accept_repair", a.WorkID, a.EntryID, "ab", "A", "B"})
			}
			assertion := h.work[0].contract.Callers[0].Assertions[0].AssertionID
			sourceKey := behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}
			proof := h.proofs.behaviors[sourceKey]
			if oneOf(control, "unresolved repair", "policy removal with unresolved repair") {
				delete(h.proofs.behaviors, sourceKey)
			}
			c.Action, c.Status, d.Action, d.Status = "preserve", "protected", "preserve", "protected"
			d.EntryID = c.EntryID
			if control == "actionable counterpart" {
				c.Action, c.Status = "repair", "confirmed"
			}
			postBridgeAction := oneOf(control, "actionable return recovered", "actionable return without proof")
			if postBridgeAction {
				d.Action, d.Status = "repair", "confirmed"
			}
			setContinuityStages(h, []Item{a, b, c, d})
			ab := continuityPair("ab", a, b, "matched")
			runOutcomeHistory(t, h, ab, 1)
			if h.work[0].accepted != hadAcceptance {
				t.Fatal("unexpected initial acceptance")
			}
			bc := continuityPair("bc", b, c, "moved")
			bc.EvaluationOnly = true
			bc.CoverageChanges = []CoverageChange{{Subject: "scanner", Reason: "scanner_changed"}}
			bc.MeasuredCoverage = true
			h.bridgeMeasured = true
			h.steps[2].BaselineRef, h.steps[3].BaselineRef = "C", "C"
			if control != "failed bridge" {
				h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "bc", "B", "C"}] =
					verificationDisposition{Ref: "reviewed-bridge", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{c.FindingID}, ContinuedCallers: []string{a.EntryID}}
			}
			ac := continuityPair("ac", a, c, "matched")
			ac.EvaluationOnly, ac.MeasuredCoverage = true, false
			row := ac.rows[a.WorkID]
			row.CoverageChanges = []Hold{{"scanner", "scanner_changed"}}
			ac.rows[a.WorkID] = row
			h.computed[verificationPairKey{0, 2}] = ac
			runOutcomeHistory(t, h, bc, 2)
			h.bridgeMeasured = false
			if control != "failed bridge" &&
				(h.work[0].policyWorkID != c.WorkID || h.work[0].accepted != (hadAcceptance && c.Action == "preserve")) {
				t.Fatalf("reviewed bridge did not preserve the qualified comparator identity: %+v", h.work[0].history.Observations[2])
			}
			key := behaviorKey{a.WorkID, a.EntryID, assertion, "C", "D"}
			proof.Ref, proof.Before.CaptureRef, proof.After.CaptureRef = "counterpart-proof", "C", "D"
			if !oneOf(control, "old repair proof", "actionable counterpart") {
				proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.Result
			}
			if !oneOf(control, "missing retention", "mixed missing proof") {
				h.proofs.behaviors[key] = proof
			}
			// An approval cannot turn protected-to-protected proof into repair.
			h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, a.EntryID, "cd", "C", "D"}] =
				verificationDisposition{Ref: "not-repair", BehaviorRefs: []string{proof.Ref}}
			ad := continuityPair("ad", a, d, "matched")
			if oneOf(control, "reviewed policy removal", "policy removal without review", "policy removal with unresolved repair") {
				checkPolicyCounterpartRemoval(t, h, a, b, c, proof, control)
				return
			}
			h.computed[verificationPairKey{0, 3}] = ad
			h.computed[verificationPairKey{1, 3}] = continuityPair("bd", b, d, "moved")
			cd := continuityPair("cd", c, d, "moved")
			if oneOf(control, "mixed investigated", "mixed missing proof") {
				review := d
				review.WorkID, review.FindingID, review.Action, review.Status = "review-work", "zz-review", "investigate", "review"
				h.captures[3].items = append(h.captures[3].items, review)
				h.byFinding[3][review.FindingID] = review
				cd = testHistoryComparison("cd", []ComparisonRow{{
					WorkID: c.WorkID, Evidence: evidenceRef(c), Relation: "split", Outcome: "held",
					Reasons: []string{"review_disposition_required"}, CandidateIDs: []string{d.FindingID, review.FindingID},
					Successors: []Successor{{FindingID: d.FindingID, Outcome: "unchanged"}, {FindingID: review.FindingID, Outcome: "held"}},
				}}, d, review)
				h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "cd", "C", "D"}] =
					verificationDisposition{Ref: "reviewed-mixed-counterpart"}
			}
			runOutcomeHistory(t, h, cd, 3)
			if postBridgeAction {
				checkPostBridgeRecovery(t, h, a, c, d, proof, assertion, control == "actionable return recovered")
				return
			}
			want := "ready_for_review"
			if oneOf(control, "missing retention", "old repair proof", "failed bridge", "unresolved repair", "mixed missing proof") {
				want = "held"
			}
			if control == "actionable counterpart" {
				want = "accepted"
			}
			latest := h.work[0].history.Observations[3]
			if latest.State != want || (control == "actionable counterpart") != slices.Contains(latest.DispositionRefs, "not-repair") ||
				(want == "accepted" || want == "ready_for_review" && hadAcceptance && control != "mixed investigated") != h.work[0].accepted {
				t.Fatalf("protected counterpart state = %s, want %s: %+v", latest.State, want, latest)
			}
			if control == "return" {
				e := d
				e.Action, e.Status = "repair", "confirmed"
				appendContinuityStage(h, e, "E")
				h.computed[verificationPairKey{0, 4}] = continuityPair("ae", a, e, "moved")
				ce := continuityPair("ce", c, e, "moved")
				ce.MeasuredCoverage = true
				h.computed[verificationPairKey{2, 4}] = ce
				runOutcomeHistory(t, h, continuityPair("de", d, e, "moved"), 4)
				if got := h.work[0].history.Observations[4]; got.State != "regressed" {
					t.Fatalf("return after protected policy counterpart: %+v", got)
				}
			}
		})
	}
}

func continuityPair(id string, before, after Item, relation string) *verificationCompared {
	outcome, reasons := successorOutcome(before, after, nil)
	pair := testHistoryComparison(id, []ComparisonRow{{WorkID: before.WorkID, Evidence: evidenceRef(before),
		Relation: relation, Outcome: outcome, Reasons: reasons, CandidateIDs: []string{after.FindingID}}}, after)
	pair.MeasuredCoverage = true
	return pair
}

func setContinuityStages(h *verificationChain, items []Item) {
	h.req.CaptureRefs, h.captures, h.byFinding, h.steps = nil, nil, nil, nil
	for n, item := range items {
		appendContinuityStage(h, item, string(rune('A'+n)))
	}
}

func appendContinuityStage(h *verificationChain, item Item, ref string) {
	h.req.CaptureRefs = append(h.req.CaptureRefs, ref)
	h.captures = append(h.captures, boundCapture{capture: capture{items: []Item{item}}})
	h.byFinding = append(h.byFinding, map[string]Item{item.FindingID: item})
	h.steps = append(h.steps, verificationObjective{})
}

func TestVerificationPreviouslyActionableProtectedSplitCannotConverge(t *testing.T) {
	for _, mode := range []string{"final", "change", "batch"} {
		for _, accepted := range []bool{false, true} {
			label := "unapproved protection"
			if accepted {
				label = "accepted protection"
			}
			t.Run(mode+"/"+label, func(t *testing.T) {
				h, a, _, x, y, p, q := verificationChronology(t, false)
				h.work = h.work[:1]
				h.req.Mode = mode
				if mode == "batch" {
					h.req.WorkIDs = []string{a.WorkID}
				}
				x.Action, x.Status, x.EntryID = "repair", "confirmed", a.EntryID
				p.Action, p.Status, q.Action, q.Status = "preserve", "protected", "preserve", "protected"
				q.EntryID = y.EntryID
				r := p
				r.WorkID, r.FindingID = "r-work", "r"
				setContinuityStages(h, []Item{a, x, p, r, r})
				for i, item := range []Item{y, q} {
					n := i + 1
					h.captures[n].items = append(h.captures[n].items, item)
					h.byFinding[n][item.FindingID] = item
				}
				assertion := h.work[0].contract.Callers[0].Assertions[0]
				h.work[0].contract.Callers = append(h.work[0].contract.Callers, verificationCaller{Caller: y.EntryID, Assertions: []verificationAssertion{assertion}})
				seed := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}]
				for _, caller := range h.work[0].contract.Callers {
					for _, proof := range []struct{ start, end, pair string }{{"A", "C", "ac"}, {"B", "C", "bc"}, {"A", "D", "ad"}, {"A", "E", "ae"}} {
						record := seed
						record.Ref, record.Before.CaptureRef, record.After.CaptureRef = proof.pair+"-"+caller.Caller, proof.start, proof.end
						h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion.AssertionID, proof.start, proof.end}] = record
						if proof.start == "A" && (accepted || proof.end != "C") {
							h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, caller.Caller, proof.pair, proof.start, proof.end}] =
								verificationDisposition{Ref: "accepted-" + record.Ref, BehaviorRefs: []string{record.Ref}}
						}
					}
				}
				group := func(id string, left, right Item, outcome string) *verificationCompared {
					ids := []string{left.FindingID, right.FindingID}
					slices.Sort(ids)
					pair := testHistoryComparison(id, []ComparisonRow{{WorkID: a.WorkID, Relation: "split", Outcome: outcome, CandidateIDs: ids}}, left, right)
					pair.MeasuredCoverage = true
					return pair
				}
				runOutcomeHistory(t, h, group("ab", x, y, "open"), 1)
				h.computed[verificationPairKey{0, 2}] = group("ac", p, q, "candidate_resolved")
				bc := testHistoryComparison("bc", []ComparisonRow{
					{WorkID: x.WorkID, Relation: "matched", Outcome: "candidate_resolved", CandidateIDs: []string{p.FindingID}},
					{WorkID: y.WorkID, Relation: "matched", Outcome: "candidate_resolved", CandidateIDs: []string{q.FindingID}},
				}, p, q)
				runOutcomeHistory(t, h, bc, 2)
				if got := h.work[0].history.Observations[2]; (got.State == "accepted") != accepted || len(got.Holds) != 0 {
					t.Fatalf("fixture did not establish protected branches: %+v", got)
				}
				converged := func(id string) *verificationCompared {
					pair := testHistoryComparison(id, []ComparisonRow{
						{WorkID: p.WorkID, Relation: "merged", Outcome: "unchanged", CandidateIDs: []string{r.FindingID}},
						{WorkID: q.WorkID, Relation: "merged", Outcome: "unchanged", CandidateIDs: []string{r.FindingID}},
					}, r)
					pair.MeasuredCoverage = true
					return pair
				}
				h.computed[verificationPairKey{0, 3}] = continuityPair("ad", a, r, "moved")
				runOutcomeHistory(t, h, converged("cd"), 3)
				h.computed[verificationPairKey{0, 4}] = continuityPair("ae", a, r, "moved")
				h.computed[verificationPairKey{2, 4}] = converged("ce")
				runOutcomeHistory(t, h, continuityPair("de", r, r, "matched"), 4)
				if err := h.finish(nil, nil); err != nil {
					t.Fatal(err)
				}
				for _, obs := range h.work[0].history.Observations[3:] {
					if obs.State != "held" || !slices.Contains(obs.Holds, Hold{y.EntryID, "relationship_history_conflict"}) {
						t.Fatalf("same-original branches qualified after convergence: %+v", obs)
					}
				}
				if h.result.RepairsAccepted != 0 || h.result.Source.State != "held" {
					t.Fatalf("convergence produced release or acceptance: %+v", h.result.Source)
				}
				if mode == "batch" {
					h.req.WorkIDs = []string{"independent-work"}
					if work := h.work[0]; !h.inScope(work, work.history.Observations[4]) {
						t.Fatal("durable lineage hold disappeared from an unrelated selection")
					}
				}
				appendContinuityStage(h, r, "F")
				fork := q
				fork.FindingID, fork.WorkID = "z-fork", "z-fork-work"
				h.byFinding[5][fork.FindingID] = fork
				h.captures[5].items = append(h.captures[5].items, fork)
				h.computed[verificationPairKey{0, 5}] = group("af", r, fork, "candidate_resolved")
				h.computed[verificationPairKey{2, 5}] = converged("cf")
				runOutcomeHistory(t, h, testHistoryComparison("ef", []ComparisonRow{
					{WorkID: r.WorkID, Relation: "split", Outcome: "unchanged", CandidateIDs: []string{r.FindingID, fork.FindingID}},
				}, r, fork), 5)
				if obs := h.work[0].history.Observations[5]; obs.State != "held" ||
					!slices.Contains(obs.Holds, Hold{y.EntryID, "relationship_history_conflict"}) {
					t.Fatalf("a later split erased the original lineage conflict: %+v", obs)
				}
			})
		}
	}
}

func checkPostBridgeRecovery(t *testing.T, h *verificationChain, a, c, d Item, retention verificationBehavior, assertion string, proved bool) {
	t.Helper()
	e := d
	e.Action, e.Status = "preserve", "protected"
	appendContinuityStage(h, e, "E")
	h.steps[4].BaselineRef = "C"
	retention.Before.CaptureRef, retention.After.CaptureRef, retention.Ref = "C", "E", "retention-ce"
	h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "C", "E"}] = retention
	if proved {
		proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}]
		proof.Before.CaptureRef, proof.After.CaptureRef, proof.Ref = "D", "E", "repair-de"
		h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "D", "E"}] = proof
		h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, a.EntryID, "de", "D", "E"}] =
			verificationDisposition{Ref: "accepted-after-actual-return", BehaviorRefs: []string{proof.Ref}}
	}
	h.computed[verificationPairKey{0, 4}] = continuityPair("ae", a, e, "moved")
	h.computed[verificationPairKey{2, 4}] = continuityPair("ce", c, e, "moved")
	runOutcomeHistory(t, h, continuityPair("de", d, e, "moved"), 4)
	latest := h.work[0].history.Observations[4]
	if proved {
		if latest.State != "accepted" || !slices.Contains(latest.BehaviorRefs, "repair-de") || !slices.Contains(latest.BehaviorRefs, "retention-ce") {
			t.Fatalf("actual post-bridge repair not verified: %+v", latest)
		}
	} else if latest.State != "held" || h.work[0].accepted {
		t.Fatalf("retention proof substituted for post-bridge repair: %+v", latest)
	}
}

func checkPolicyCounterpartRemoval(t *testing.T, h *verificationChain, a, b, c Item, proof verificationBehavior, control string) {
	t.Helper()
	h.byFinding[3], h.captures[3].items = nil, nil
	for _, stage := range []struct {
		index int
		ref   string
		item  Item
	}{{0, "ad", a}, {1, "bd", b}, {2, "cd", c}} {
		pair := testHistoryComparison(stage.ref, []ComparisonRow{{WorkID: stage.item.WorkID, Evidence: evidenceRef(stage.item),
			Relation: "missing", Outcome: "held", Reasons: []string{"claim_missing"}}})
		pair.MeasuredCoverage = true
		h.computed[verificationPairKey{stage.index, 3}] = pair
	}
	if control != "policy removal without review" {
		h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "cd", "C", "D"}] =
			verificationDisposition{Ref: "policy-removal", OriginFindingID: a.FindingID, BehaviorRefs: []string{proof.Ref}}
		h.proofs.dispositions[dispositionKey{"retire", a.WorkID, a.EntryID, "cd", "C", "D"}] =
			verificationDisposition{Ref: "policy-retirement", BehaviorRefs: []string{proof.Ref}}
	}
	runOutcomeHistory(t, h, h.computed[verificationPairKey{2, 3}], 3)
	latest := h.work[0].history.Observations[3]
	if control == "reviewed policy removal" {
		if latest.State != "accepted" || !h.work[0].acceptedRemoval || !slices.Contains(latest.DispositionRefs, "policy-retirement") {
			t.Fatalf("independent removal and retirement were not honored: %+v", latest)
		}
	} else if latest.State != "held" || h.work[0].acceptedRemoval {
		t.Fatalf("missing review or prior repair earned removal credit: %+v", latest)
	}
}

func TestVerificationProtectedPolicyMoveKeepsOriginalCallerAfterEarlierRepair(t *testing.T) {
	h, a, _, b, _, c, d := verificationChronology(t, false)
	h.work = h.work[:1]
	a.Action, a.Status, b.Action, b.Status = "context", "not_applicable", "repair", "confirmed"
	b.EntryID = a.EntryID
	c.Action, c.Status, d.Action, d.Status = "preserve", "protected", "preserve", "protected"
	d.EntryID = "bridged-caller-alias"
	e := d
	e.WorkID, e.FindingID = "e-work", "e"
	h.work[0].original = a
	setContinuityStages(h, []Item{a, b, c, d, e})
	runOutcomeHistory(t, h, continuityPair("ab", a, b, "matched"), 1)
	assertion := h.work[0].contract.Callers[0].Assertions[0].AssertionID
	repair := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}]
	repair.Before.CaptureRef, repair.After.CaptureRef, repair.Ref = "B", "C", "repair-bc"
	h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "B", "C"}] = repair
	h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, a.EntryID, "bc", "B", "C"}] =
		verificationDisposition{Ref: "accepted-bc", BehaviorRefs: []string{repair.Ref}}
	h.computed[verificationPairKey{0, 2}] = continuityPair("ac", a, c, "matched")
	runOutcomeHistory(t, h, continuityPair("bc", b, c, "matched"), 2)
	if !h.work[0].accepted {
		t.Fatal("fixture repair did not qualify")
	}
	h.steps[3].BaselineRef, h.steps[4].BaselineRef = "D", "D"
	h.bridgeMeasured = true
	cd := continuityPair("cd", c, d, "moved")
	cd.EvaluationOnly = true
	cd.CoverageChanges = []CoverageChange{{Subject: "scanner", Reason: "scanner_changed"}}
	for before, item := range []Item{a, b} {
		pair := continuityPair(string(rune('a'+before))+"d", item, d, "moved")
		row := pair.rows[item.WorkID]
		row.CoverageChanges = []Hold{{"scanner", "scanner_changed"}}
		pair.rows[item.WorkID] = row
		h.computed[verificationPairKey{before, 3}] = pair
	}
	h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "cd", "C", "D"}] =
		verificationDisposition{Ref: "reviewed-policy-move", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{d.FindingID}, ContinuedCallers: []string{a.EntryID}}
	runOutcomeHistory(t, h, cd, 3)
	h.bridgeMeasured = false
	retention := repair
	retention.Before.CaptureRef, retention.After.CaptureRef, retention.Ref = "D", "E", "retention-de"
	retention.Before.Result, retention.Before.ExpectedResult = retention.After.Result, retention.After.Result
	h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "D", "E"}] = retention
	h.computed[verificationPairKey{0, 4}] = continuityPair("ae", a, e, "moved")
	runOutcomeHistory(t, h, continuityPair("de", d, e, "moved"), 4)
	if obs := h.work[0].history.Observations[4]; obs.State != "ready_for_review" || !h.work[0].accepted ||
		!slices.Equal(obs.BehaviorRefs, []string{"retention-de"}) {
		t.Fatalf("reviewed protected counterpart did not retain original caller: %+v", obs)
	}
}

func TestVerificationPostBridgeRemovalRequiresActionableEvidence(t *testing.T) {
	for _, mode := range []string{"final", "change", "batch"} {
		for _, control := range []string{"only protected proof", "both proofs and approvals", "no group approval", "missing group removal review", "unmeasured actionable pair", "wrong actionable behavior", "wrong group approval refs", "wrong group removal refs", "weak actionable mapping", "context counterpart", "review counterpart", "actionable counterpart", "equal trusted behavior"} {
			t.Run(mode+"/"+control, func(t *testing.T) {
				h, a, b, c, d := postBridgeRemovalStart(t, mode, control)
				appendContinuityStage(h, d, "E")
				h.byFinding[4], h.captures[4].items = nil, nil
				h.steps[4].BaselineRef = "C"
				protectedRemoval := postBridgeRemovalPair("ce", c)
				actionableRemoval := postBridgeRemovalPair("de", d)
				if control == "unmeasured actionable pair" {
					actionableRemoval.MeasuredCoverage = false
				}
				h.computed[verificationPairKey{0, 4}] = postBridgeRemovalPair("ae", a)
				h.computed[verificationPairKey{1, 4}] = postBridgeRemovalPair("be", b)
				h.computed[verificationPairKey{2, 4}] = protectedRemoval
				h.computed[verificationPairKey{3, 4}] = actionableRemoval
				addPostBridgeRemovalProof(h, a, "C", "E", "ce", c.Action == "preserve", control != "no group approval", control != "missing group removal review", false)
				if control != "only protected proof" {
					addPostBridgeRemovalProof(h, a, "D", "E", "de", false, false, false, control == "wrong actionable behavior")
				}
				if control == "review counterpart" {
					h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ce", "C", "E"}] =
						verificationDisposition{Ref: "reviewed-C-to-E"}
				}
				if oneOf(control, "wrong group approval refs", "wrong group removal refs") {
					key := dispositionKey{"accept_repair", a.WorkID, a.EntryID, "ce", "C", "E"}
					if control == "wrong group removal refs" {
						key = dispositionKey{"remove", a.WorkID, "", "ce", "C", "E"}
					}
					review := h.proofs.dispositions[key]
					review.BehaviorRefs = []string{"de-proof"}
					h.proofs.dispositions[key] = review
				}
				// The preceding capture's comparison cache was discarded.
				delete(h.computed, verificationPairKey{2, 3})
				h.result.ComparisonIDs = []string{"cd"}
				h.adjacent, h.final = actionableRemoval, protectedRemoval
				if err := h.step(4, actionableRemoval); err != nil {
					t.Fatal(err)
				}
				if err := h.finish(h.transitionHolds, nil); err != nil {
					t.Fatal(err)
				}
				want := "held"
				switch control {
				case "both proofs and approvals", "actionable counterpart":
					want = "accepted"
				case "no group approval", "wrong group approval refs":
					want = "ready_for_review"
				}
				got := h.work[0].history.Observations[4]
				if got.State != want || h.work[0].acceptedRemoval != (want == "accepted") ||
					(h.result.RepairsAccepted == 1) != (want == "accepted") {
					t.Fatalf("removed state = %s, want %s: %+v", got.State, want, got)
				}
				if want != "held" && c.Action == "preserve" && (!slices.Contains(got.BehaviorRefs, "ce-proof") || !slices.Contains(got.BehaviorRefs, "de-proof") ||
					!slices.Contains(got.DispositionRefs, "ce-retire") || slices.Contains(got.DispositionRefs, "de-accept")) {
					t.Fatalf("wrong pair credited for actionable removal: %+v", got)
				}
				if mode == "change" && c.Action == "preserve" && !slices.Contains(h.result.Source.Reasons, Hold{a.WorkID, "investigate_regression"}) {
					t.Fatalf("removal erased in-scope protection loss: %+v", h.result.Source)
				}
				if oneOf(control, "both proofs and approvals", "no group approval", "only protected proof") {
					checkPostBridgeContinuedAbsence(t, h, a, b, c, d, want)
				}
				if !slices.Equal(h.result.ComparisonIDs, []string{"cd"}) {
					t.Fatalf("a later capture reread the preceding C-to-D comparison: %v", h.result.ComparisonIDs)
				}
			})
		}
	}
}

func postBridgeRemovalPair(id string, source Item) *verificationCompared {
	pair := testHistoryComparison(id, []ComparisonRow{{WorkID: source.WorkID, Evidence: evidenceRef(source),
		Relation: "missing", Outcome: "held", Reasons: []string{"claim_missing"}}})
	pair.MeasuredCoverage = true
	return pair
}

func addPostBridgeRemovalProof(h *verificationChain, a Item, before, end, comparison string, protected, approval, review, equal bool) {
	assertion := h.work[0].contract.Callers[0].Assertions[0].AssertionID
	proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}]
	proof.Before.CaptureRef, proof.After.CaptureRef, proof.Ref = before, end, comparison+"-proof"
	if protected || equal {
		proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.Result
	}
	h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, before, end}] = proof
	if review {
		h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", comparison, before, end}] =
			verificationDisposition{Ref: comparison + "-remove", OriginFindingID: a.FindingID, BehaviorRefs: []string{proof.Ref}}
		h.proofs.dispositions[dispositionKey{"retire", a.WorkID, a.EntryID, comparison, before, end}] =
			verificationDisposition{Ref: comparison + "-retire", BehaviorRefs: []string{proof.Ref}}
	}
	if approval {
		h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, a.EntryID, comparison, before, end}] =
			verificationDisposition{Ref: comparison + "-accept", BehaviorRefs: []string{proof.Ref}}
	}
}

func postBridgeRemovalStart(t *testing.T, mode, control string) (*verificationChain, Item, Item, Item, Item) {
	t.Helper()
	h, a, _, b, _, c, d := verificationChronology(t, true)
	h.work = h.work[:1]
	h.req.Mode = mode
	if mode == "batch" {
		h.req.WorkIDs = []string{a.WorkID}
	}
	c.Action, c.Status, d.Action, d.Status = "preserve", "protected", "repair", "confirmed"
	switch control {
	case "context counterpart":
		c.Action, c.Status = "context", "not_applicable"
	case "actionable counterpart":
		c.Action, c.Status = "repair", "confirmed"
	case "review counterpart":
		c.Action, c.Status = "investigate", "review"
	case "equal trusted behavior":
		caller := &h.work[0].contract.Callers[0]
		caller.Assertions = slices.Clone(caller.Assertions)
		assertion := &caller.Assertions[0]
		assertion.BeforeResult, assertion.Discriminating = assertion.AfterResult, false
		key := behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}
		proof := h.proofs.behaviors[key]
		proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.Result
		h.proofs.behaviors[key] = proof
	}
	d.EntryID = a.EntryID
	setContinuityStages(h, []Item{a, b, c, d})
	runOutcomeHistory(t, h, continuityPair("ab", a, b, "matched"), 1)
	h.baseline, h.steps[2].BaselineRef, h.steps[3].BaselineRef = 2, "C", "C"
	h.bridgeMeasured = true
	bc := continuityPair("bc", b, c, "moved")
	bc.EvaluationOnly, bc.CoverageChanges = true, []CoverageChange{{Subject: "scanner", Reason: "scanner_changed"}}
	ac := continuityPair("ac", a, c, "moved")
	ac.EvaluationOnly, ac.MeasuredCoverage = true, false
	row := ac.rows[a.WorkID]
	row.CoverageChanges = []Hold{{"scanner", "scanner_changed"}}
	ac.rows[a.WorkID] = row
	h.computed[verificationPairKey{0, 2}] = ac
	h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "bc", "B", "C"}] =
		verificationDisposition{Ref: "reviewed-bridge", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{c.FindingID}, ContinuedCallers: []string{a.EntryID}}
	if control == "review counterpart" {
		h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ac", "A", "C"}] = verificationDisposition{Ref: "reviewed-A-to-C"}
		h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "cd", "C", "D"}] = verificationDisposition{Ref: "reviewed-C-to-D"}
	}
	runOutcomeHistory(t, h, bc, 2)
	h.bridgeMeasured = false
	h.computed[verificationPairKey{0, 3}] = continuityPair("ad", a, d, "moved")
	h.computed[verificationPairKey{1, 3}] = continuityPair("bd", b, d, "moved")
	change := continuityPair("cd", c, d, "moved")
	if control == "weak actionable mapping" {
		candidate := change.candidates[d.FindingID]
		candidate.ReverseLinks[0].Basis = "weak"
		change.candidates[d.FindingID] = candidate
	}
	runOutcomeHistory(t, h, change, 3)
	if work := h.work[0]; work.policyWorkID != c.WorkID || c.Action == "preserve" && work.policyActionableAnchor != 3 {
		t.Fatalf("test fixture lacked policy anchor or actionable return: %+v", work.history)
	}
	return h, a, b, c, d
}

func checkPostBridgeContinuedAbsence(t *testing.T, h *verificationChain, a, b, c, d Item, previousState string) {
	t.Helper()
	appendContinuityStage(h, d, "F")
	h.byFinding[5], h.captures[5].items = nil, nil
	h.steps[5].BaselineRef = "C"
	h.computed[verificationPairKey{0, 5}] = postBridgeRemovalPair("af", a)
	h.computed[verificationPairKey{1, 5}] = postBridgeRemovalPair("bf", b)
	h.computed[verificationPairKey{2, 5}] = postBridgeRemovalPair("cf", c)
	h.computed[verificationPairKey{3, 5}] = postBridgeRemovalPair("df", d)
	addPostBridgeRemovalProof(h, a, "C", "F", "cf", true, false, true, false)
	addPostBridgeRemovalProof(h, a, "D", "F", "df", false, false, false, false)
	runOutcomeHistory(t, h, testHistoryComparison("ef", nil), 5)
	want := "ready_for_review"
	if previousState == "held" {
		want = "held"
	}
	if obs := h.work[0].history.Observations[5]; obs.State != want || h.work[0].acceptedRemoval != (previousState == "accepted") {
		t.Fatalf("continued absence lost its exact behavior or carried unsupported approval: %+v", obs)
	}
	appendContinuityStage(h, d, "G")
	h.steps[6].BaselineRef = "C"
	h.computed[verificationPairKey{0, 6}] = continuityPair("ag", a, d, "moved")
	h.computed[verificationPairKey{2, 6}] = continuityPair("cg", c, d, "moved")
	runOutcomeHistory(t, h, testHistoryComparison("fg", nil, d), 6)
	want = "open"
	if previousState == "accepted" {
		want = "regressed"
	}
	if obs := h.work[0].history.Observations[6]; obs.State != want {
		t.Fatalf("later return from reviewed absence = %s, want %s: %+v", obs.State, want, obs)
	}
}

func TestVerificationPostBridgeRemovalTracksMeasuredInterveningMove(t *testing.T) {
	for _, weak := range []bool{false, true} {
		name := "reciprocal move"
		if weak {
			name = "weak adjacent move"
		}
		t.Run(name, func(t *testing.T) {
			h, a, b, c, d := postBridgeRemovalStart(t, "final", "")
			e := d
			e.WorkID, e.FindingID, e.EntryID = "moved-work", "moved-finding", "reviewed-caller-alias"
			appendContinuityStage(h, e, "E")
			h.steps[4].BaselineRef = "C"
			h.computed[verificationPairKey{0, 4}] = continuityPair("ae", a, e, "moved")
			h.computed[verificationPairKey{2, 4}] = continuityPair("ce", c, e, "moved")
			move := continuityPair("de", d, e, "moved")
			if weak {
				link := move.candidates[e.FindingID]
				link.ReverseLinks[0].Basis = "weak"
				move.candidates[e.FindingID] = link
			}
			delete(h.computed, verificationPairKey{2, 3})
			runOutcomeHistory(t, h, move, 4)
			appendContinuityStage(h, e, "F")
			h.byFinding[5], h.captures[5].items = nil, nil
			h.steps[5].BaselineRef = "C"
			h.computed[verificationPairKey{0, 5}] = postBridgeRemovalPair("af", a)
			h.computed[verificationPairKey{1, 5}] = postBridgeRemovalPair("bf", b)
			h.computed[verificationPairKey{2, 5}] = postBridgeRemovalPair("cf", c)
			h.computed[verificationPairKey{3, 5}] = postBridgeRemovalPair("df", d)
			addPostBridgeRemovalProof(h, a, "C", "F", "cf", true, true, true, false)
			addPostBridgeRemovalProof(h, a, "D", "F", "df", false, false, false, false)
			runOutcomeHistory(t, h, postBridgeRemovalPair("ef", e), 5)
			want := "accepted"
			if weak {
				want = "held"
			}
			got := h.work[0].history.Observations[5]
			if got.State != want || !weak && !slices.Contains(got.ComparisonIDs, "df") {
				t.Fatalf("intervening move = %s, want %s: %+v", got.State, want, got)
			}
		})
	}
}
