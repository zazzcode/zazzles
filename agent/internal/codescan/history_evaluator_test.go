package codescan

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestVerificationPolicyBridge(t *testing.T) {
	a := comparisonFixtureCapture(t, "before")
	b := comparisonFixtureCapture(t, "before")
	b.pin.RunID = nonempty("new-policy-run")
	b.manifest.Producer.Binary = nonempty(strings.Repeat("b", 64))
	b.pin.ScannerSHA256 = b.manifest.Producer.Binary
	pair, err := reconcile(RequestPair{Schema: ComparisonSchema}, a, b, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	if !pair.EvaluationOnly || pair.MeasuredCoverage {
		t.Fatalf("07 comparison credited cross-evaluator evidence: %+v", pair)
	}
	h := verificationChain{captures: []boundCapture{a, b}, budget: new(budget)}
	measured, err := h.measurePolicyBridge(1)
	if err != nil || !measured {
		t.Fatalf("independent complete scans on identical tree did not qualify bridge coverage: %v", err)
	}
	for _, tc := range []struct {
		name   string
		update func(*boundCapture)
	}{
		{"narrow old scope", func(c *boundCapture) { c.manifest.Scope.Applied.Entry = nonempty("only-one") }},
		{"unmeasured old zero", func(c *boundCapture) {
			c.items = nil
			c.manifest.Coverage.Rows = nil
		}},
		{"edited tree", func(c *boundCapture) { c.pin.Tree = nonempty(strings.Repeat("b", 40)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h.captures[0] = comparisonFixtureCapture(t, "before")
			tc.update(&h.captures[0])
			measured, err := h.measurePolicyBridge(1)
			if err != nil || measured {
				t.Fatalf("unqualified evaluator bridge measured: %v", err)
			}
		})
	}
}

func TestVerificationReviewedPolicyAnchor(t *testing.T) {
	h, a, _, b, _, c, _ := verificationChronology(t, true)
	previous := h.work[0].history.Observations[0]
	h.steps[1].BaselineRef = "B"
	h.steps[2].BaselineRef = "B"
	h.bridgeMeasured = true
	h.adjacent = testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: "held", Relation: "moved", CandidateIDs: []string{b.FindingID}}}, b)
	reviewed := verificationDisposition{Ref: "policy-review", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{b.FindingID}, ContinuedCallers: []string{a.EntryID}}
	h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "ab", "A", "B"}] = reviewed
	obs := historyObservation("B", Pins{})
	obs.CandidateIDs = []string{b.FindingID}
	if err := h.reconcilePredecessor(&h.work[0], &obs, historyRelation{}, 1, previous, true); err != nil {
		t.Fatal(err)
	}
	if h.work[0].policyWorkID != b.WorkID || h.work[0].policyAnchor != 1 || len(h.transitionHolds) != 0 || len(obs.DispositionRefs) != 1 {
		t.Fatalf("reviewed policy mapping failed: %+v %+v", h.work[0], h.transitionHolds)
	}
	direct := testHistoryComparison("ac", []ComparisonRow{{WorkID: a.WorkID, Outcome: "open", Relation: "matched", CandidateIDs: []string{c.FindingID}, CoverageChanges: []Hold{{a.WorkID, "scanner_changed"}}}}, c)
	next := testHistoryComparison("bc", []ComparisonRow{{WorkID: b.WorkID, Outcome: "regressed", Relation: "matched", CandidateIDs: []string{c.FindingID}}}, c)
	h.work = h.work[:1]
	h.work[0].history.Observations = append(h.work[0].history.Observations, obs)
	h.computed[verificationPairKey{0, 2}] = direct
	h.computed[verificationPairKey{1, 2}] = next
	if err := h.step(2, next); err != nil {
		t.Fatal(err)
	}
	latest := h.work[0].history.Observations[2]
	if latest.State != "regressed" || len(latest.Holds) != 0 || len(latest.ComparisonIDs) != 2 {
		t.Fatalf("comparable post-bridge loss did not preserve historical lineage: %+v", latest)
	}
}

func TestVerificationTransitionInventory(t *testing.T) {
	for _, policy := range []bool{false, true} {
		t.Run(map[bool]string{false: "migration", true: "policy"}[policy], func(t *testing.T) {
			h, a, _, b, _, _, _ := verificationChronology(t, false)
			h.steps[1].BaselineRef = "B"
			h.bridgeMeasured = policy
			h.adjacent = testHistoryComparison("ab", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{b.FindingID}},
			}, b)
			h.adjacent.EvaluationOnly = policy
			h.adjacent.MeasuredCoverage = !policy
			h.computed[verificationPairKey{0, 1}] = h.adjacent
			original := h.work[0].contract.Callers[0]
			extra := original.Assertions[0]
			extra.AssertionID = "second-assertion"
			h.inventory = map[string]verificationWork{
				a.WorkID: {WorkID: a.WorkID, Callers: []verificationCaller{{Caller: original.Caller, Assertions: []verificationAssertion{extra}}}},
				b.WorkID: {WorkID: b.WorkID, Callers: []verificationCaller{{Caller: "outside-scan", Assertions: []verificationAssertion{extra}}}},
			}
			h.work = h.work[:1]
			h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
				Ref: "review", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{b.FindingID}, ContinuedCallers: []string{a.EntryID, "outside-scan"},
			}
			if err := h.step(1, h.adjacent); err != nil {
				t.Fatal(err)
			}
			work := h.work[0]
			if len(work.contract.Callers) != 2 || len(work.contract.Callers[0].Assertions) != 2 ||
				work.contract.Callers[1].Caller != "outside-scan" || work.history.TicketRef != "ticket-original" || len(h.transitionHolds) != 0 {
				t.Fatalf("transition dropped independent inventory or failed correct review: %+v / %+v", work.contract, h.transitionHolds)
			}
			for _, hold := range []Hold{{a.EntryID, "behavior_assertions_required"}, {"outside-scan", "behavior_assertions_required"}} {
				if !slices.Contains(work.history.Observations[1].Holds, hold) && !policy {
					t.Fatalf("migration qualified without added evidence: %+v", work.history.Observations[1])
				}
			}
		})
	}
}

func TestVerificationUnqualifiedPolicyBridgeZero(t *testing.T) {
	for _, tc := range []struct {
		name           string
		evaluationOnly bool
	}{
		{"sameTreeUnmeasured", true},
		{"simultaneousSourceEdit", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _, _, _, _, _, _ := verificationChronology(t, false)
			h.work = nil
			h.captures[1].items = nil
			h.byFinding[1] = nil
			h.steps[1].BaselineRef = "B"
			h.adjacent = testHistoryComparison("ab", nil)
			h.adjacent.EvaluationOnly = tc.evaluationOnly
			h.adjacent.CoverageChanges = []CoverageChange{{Reason: "scanner_changed"}}
			if err := h.step(1, h.adjacent); err != nil {
				t.Fatal(err)
			}
			if len(h.transitionHolds) == 0 {
				t.Fatal("unqualified empty-inventory evaluator bridge had no hold")
			}
		})
	}
}

func TestVerificationPolicyBridgeRejectsNonUniqueEdges(t *testing.T) {
	for _, relation := range []string{"merged", "moved"} {
		t.Run(relation, func(t *testing.T) {
			h, a, x, b, _, _, _ := verificationChronology(t, false)
			h.steps[1].BaselineRef = "B"
			h.bridgeMeasured = true
			h.adjacent = testHistoryComparison("ab", []ComparisonRow{
				{WorkID: a.WorkID, Relation: relation, CandidateIDs: []string{b.FindingID}},
				{WorkID: x.WorkID, Relation: relation, CandidateIDs: []string{b.FindingID}},
			}, b)
			h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
				Ref: "review", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{b.FindingID}, ContinuedCallers: []string{a.EntryID},
			}
			obs := historyObservation("B", Pins{})
			obs.CandidateIDs = []string{b.FindingID}
			if err := h.reconcilePredecessor(&h.work[0], &obs, historyRelation{}, 1, h.work[0].history.Observations[0], false); err != nil {
				t.Fatal(err)
			}
			if h.work[0].policyWorkID != "" || len(h.transitionHolds) == 0 {
				t.Fatalf("shared counterpart qualified: %+v / %+v", h.work[0], h.transitionHolds)
			}
		})
	}
}

func TestVerificationMigrationUsesPolicyAnchor(t *testing.T) {
	h, a, _, b, _, c, _ := verificationChronology(t, false)
	h.steps[1].BaselineRef = "B"
	h.steps[2].BaselineRef = "C"
	h.work = h.work[:1]
	w := &h.work[0]
	w.policyWorkID, w.policyAnchor = b.WorkID, 1
	w.history.Observations = append(w.history.Observations, HistoryObservation{CandidateIDs: []string{b.FindingID}})
	ac := testHistoryComparison("ac", []ComparisonRow{{WorkID: a.WorkID, Relation: "matched", CandidateIDs: []string{c.FindingID}}}, c)
	bc := testHistoryComparison("bc", []ComparisonRow{{WorkID: b.WorkID, Relation: "moved", Outcome: "open", CandidateIDs: []string{c.FindingID}}}, c)
	bc.MeasuredCoverage = true
	h.computed[verificationPairKey{0, 2}], h.computed[verificationPairKey{1, 2}], h.adjacent = ac, bc, bc
	h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "bc", "B", "C"}] = verificationDisposition{
		Ref: "anchor-review", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{c.FindingID}, ContinuedCallers: []string{a.EntryID},
	}
	if err := h.step(2, bc); err != nil {
		t.Fatal(err)
	}
	if len(h.transitionHolds) != 0 || !slices.Contains(w.history.Observations[2].DispositionRefs, "anchor-review") {
		t.Fatalf("new migration did not use policy anchor: %+v / %+v", w.history.Observations[2], h.transitionHolds)
	}
}

func TestVerificationLinkedHistoryCheckpoint(t *testing.T) {
	h := verificationChain{
		req:      VerificationRequest{CaptureRefs: []string{"A", "B", "C", "D", "E", "F", "G"}},
		baseline: 4, steps: make([]verificationObjective, 7), budget: new(budget),
	}
	h.steps[0].BaselineRef, h.steps[1].BaselineRef = "A", "A"
	h.steps[2].BaselineRef, h.steps[3].BaselineRef = "C", "C"
	h.steps[4].BaselineRef, h.steps[5].BaselineRef, h.steps[6].BaselineRef = "E", "E", "E"
	result := newVerification("final")
	h.result = &result
	catalog := &verificationCatalog{budget: h.budget, records: map[[2]string]catalogRecord{}}
	for _, ref := range h.req.CaptureRefs {
		record := HistoryRecord{Kind: "history", PriorRef: result.HistoryHead, CaptureRef: ref}
		raw, err := canonical(record)
		if err != nil {
			t.Fatal(err)
		}
		result.HistoryHead = digest(raw)
		result.HistoryRecords = append(result.HistoryRecords, record)
		if ref != "G" {
			h.req.HistoryRefs = append(h.req.HistoryRefs, result.HistoryHead)
			catalog.records[[2]string{result.HistoryHead, "history"}] = catalogRecord{reflect.ValueOf(record), "history"}
		}
	}
	h.objective.ExpectedHistoryHead = h.req.HistoryRefs[5]
	h.steps[2].ExpectedHistoryHead = h.req.HistoryRefs[0]
	if _, err := h.checkHistory(catalog); err == nil {
		t.Error("contradictory middle pin qualified")
	}
	h.steps[2].ExpectedHistoryHead = ""
	if holds, err := h.checkHistory(catalog); err != nil || len(holds) == 0 {
		t.Errorf("missing middle pin did not hold: %+v / %v", holds, err)
	}
	for _, ref := range h.req.HistoryRefs[1:3] {
		h.steps[2].ExpectedHistoryHead = ref
		if holds, err := h.checkHistory(catalog); err != nil || len(holds) != 0 {
			t.Errorf("legitimate extended prefix failed: %+v / %v", holds, err)
		}
	}
	h.steps[2].ExpectedHistoryHead = h.req.HistoryRefs[3]
	if _, err := h.checkHistory(catalog); err == nil {
		t.Error("middle pin at the objective's terminal execution qualified")
	}
}

func TestVerificationBuildChecksEarlierZeroPolicyBridge(t *testing.T) {
	for _, narrow := range []bool{false, true} {
		t.Run(map[bool]string{false: "measured", true: "narrow"}[narrow], func(t *testing.T) {
			result := newVerification("final")
			h := verificationChain{
				req:      VerificationRequest{CaptureRefs: []string{"A", "B", "C", "D"}},
				captures: make([]boundCapture, 4), steps: make([]verificationObjective, 4), baseline: 2,
				reviewed: map[verificationPairKey]RequestPair{}, budget: new(budget), result: &result,
			}
			for n := range h.captures {
				capture := comparisonFixtureCapture(t, "before")
				capture.items = nil
				capture.pin.RunID = nonempty(h.req.CaptureRefs[n])
				h.steps[n].BaselineRef = "A"
				if n < 2 && narrow && n == 1 {
					capture.manifest.Scope.Applied.Entry = nonempty("only-one")
				}
				if n >= 2 {
					h.steps[n].BaselineRef = "C"
					capture.manifest.Producer.Binary = nonempty(strings.Repeat("b", 64))
					capture.pin.ScannerSHA256 = capture.manifest.Producer.Binary
				}
				h.captures[n] = capture
				for prior := 0; prior < n; prior++ {
					h.reviewed[verificationPairKey{prior, n}] = RequestPair{Schema: ComparisonSchema}
				}
			}
			if err := h.build(); err != nil {
				t.Fatal(err)
			}
			if len(h.work) != 0 || !h.final.MeasuredCoverage {
				t.Fatalf("control did not reach the independently complete final pair: %d / %+v", len(h.work), h.final)
			}
			hold := Hold{"C", "policy_bridge_coverage_required"}
			if slices.Contains(h.transitionHolds, hold) != narrow {
				t.Fatalf("bridge coverage mismatch for narrow=%t: %+v", narrow, h.transitionHolds)
			}
		})
	}
}

func TestVerificationNewProtectedSplitProofIndependentOfOutcome(t *testing.T) {
	for _, tc := range []struct {
		name, origin, sibling string
		residual, proof       bool
		wantState, readiness  string
	}{
		{"actionable plus unproved protection", "preserve", "repair", false, false, "regressed", "held"},
		{"residual cannot cover a new caller", "preserve", "repair", true, false, "residual", "held"},
		{"separate residual and new caller proof", "preserve", "repair", true, true, "residual", "ready_for_review_with_residuals"},
		{"informational baseline gains split protection", "context", "preserve", false, false, "held", "held"},
		{"informational split with caller proof", "context", "preserve", false, true, "protected", "ready_for_review"},
		{"reviewed baseline gains split protection", "investigate", "preserve", false, false, "held", "held"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, a, _, p, sibling, _, _ := verificationChronology(t, false)
			h.work = h.work[:1]
			a.Action = tc.origin
			h.work[0].original, h.byFinding[0][a.FindingID] = a, a
			h.work[0].history.Observations[0].State = itemHistoryState(a)
			p.EntryID = "new-protected-caller"
			sibling.Action, sibling.EntryID = tc.sibling, a.EntryID
			h.byFinding[1][p.FindingID], h.byFinding[1][sibling.FindingID] = p, sibling
			h.captures[1].items = []Item{p, sibling}
			caller := h.work[0].contract.Callers[0]
			h.work[0].contract.Callers = append(h.work[0].contract.Callers, verificationCaller{Caller: p.EntryID, Assertions: caller.Assertions})
			key := behaviorKey{a.WorkID, caller.Caller, caller.Assertions[0].AssertionID, "A", "B"}
			proof := h.proofs.behaviors[key]
			if tc.origin == "preserve" {
				proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
			}
			h.proofs.behaviors[key] = proof
			if tc.proof {
				key.caller, proof.Ref = p.EntryID, "new-protected-proof"
				h.proofs.behaviors[key] = proof
			}
			outcome := "unchanged"
			var reasons []string
			if tc.sibling == "repair" {
				outcome = "regressed"
			}
			if tc.origin == "investigate" {
				outcome, reasons = "held", []string{"review_disposition_required"}
				h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{Ref: "investigated"}
			}
			if tc.residual {
				h.steps[1].ReviewAt = "2026-12-13T00:00:00Z"
				h.proofs.dispositions[dispositionKey{"residual", a.WorkID, "", "ab", "A", "B"}] =
					verificationDisposition{Ref: "residual", Decision: "residual", ExpiresAt: "2026-12-14T00:00:00Z"}
			}
			pair := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: outcome, Relation: "split",
				CandidateIDs: []string{p.FindingID, sibling.FindingID}, Reasons: reasons,
				Successors: []Successor{{FindingID: p.FindingID, Outcome: "unchanged"}, {FindingID: sibling.FindingID, Outcome: outcome}}}}, p, sibling)
			runOutcomeHistory(t, h, pair, 1)
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			obs := h.work[0].history.Observations[1]
			if obs.State != tc.wantState || h.result.Source.State != tc.readiness ||
				slices.Contains(obs.Holds, Hold{p.EntryID, "behavior_assertions_required"}) != !tc.proof ||
				(len(obs.Residuals) == 1) != tc.residual || h.result.RepairsAccepted != 0 {
				t.Fatalf("want %s/%s with new caller evidence=%t, got %+v and %+v", tc.wantState, tc.readiness, tc.proof, obs, h.result.Source)
			}
		})
	}
}

func TestVerificationSplitProofUsesOriginalPinsAfterInventoryJoin(t *testing.T) {
	for _, exact := range []bool{false, true} {
		h, a, _, _, _, _, _ := verificationChronology(t, false)
		w := &h.work[0]
		caller := w.contract.Callers[0]
		caller.Caller = "new-split-caller"
		w.contract.Callers = append(w.contract.Callers, caller)
		old := caller.Assertions[0]
		newAssertion := old
		newAssertion.AssertionID = "fresh-contract-assertion"
		first, repeat := &splitCallerEvidence{before: 0, after: 1, comparisonID: "ab", protectedBefore: true},
			&splitCallerEvidence{before: 0, after: 1, comparisonID: "ab", protectedBefore: true}
		origin := protectedOrigin{before: 1, entryID: caller.Caller, split: first}
		proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, old.AssertionID, "A", "B"}]
		proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
		h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, old.AssertionID, "A", "B"}] = proof
		b := historyObservation("B", Pins{})
		if err := h.verifySplitCaller(w, &b, origin, 1); err != nil {
			t.Fatal(err)
		}
		beforeCharge := h.budget.references
		origin.split = repeat
		if err := h.verifySplitCaller(w, &b, origin, 1); err != nil {
			t.Fatal(err)
		}
		if !first.verified || !repeat.verified || h.budget.references != beforeCharge || !slices.Equal(b.BehaviorRefs, []string{"behavior"}) {
			t.Fatalf("same caller pair was counted or materialized again: %+v", b)
		}
		origin.split = first
		w.branchBehavior = nil
		h.inventory = map[string]verificationWork{a.WorkID: {
			WorkID: a.WorkID, Callers: []verificationCaller{{Caller: caller.Caller, Assertions: []verificationAssertion{newAssertion}}},
		}}
		if changed, err := h.joinInventory(w, nil, 2); err != nil || !changed {
			t.Fatalf("new split assertion did not bind: %t %v", changed, err)
		}
		proof.Ref, proof.After.CaptureRef = "new-assertion-proof", "C"
		if exact {
			proof.After.CaptureRef = "B"
		}
		h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, newAssertion.AssertionID, "A", proof.After.CaptureRef}] = proof
		c := historyObservation("C", Pins{})
		if err := h.verifySplitCaller(w, &c, origin, 2); err != nil {
			t.Fatal(err)
		}
		if first.verified != exact || slices.Contains(c.Holds, Hold{caller.Caller, "behavior_assertions_required"}) == exact ||
			slices.Contains(c.BehaviorRefs, "new-assertion-proof") != exact || slices.Contains(c.BehaviorRefs, "behavior") ||
			!slices.Equal(b.BehaviorRefs, []string{"behavior"}) {
			t.Fatalf("earlier proof replaced or newly added assertion used wrong pins: B=%+v C=%+v", b, c)
		}
	}
}

func TestVerificationUnprovedSplitKeepsBatchResidualInScope(t *testing.T) {
	h, a, _, _, _, _, _ := verificationChronology(t, false)
	w := &h.work[0]
	caller := w.contract.Callers[0]
	caller.Caller = "new-split-caller"
	w.contract.Callers = append(w.contract.Callers, caller)
	assertion := caller.Assertions[0]
	source := &splitCallerEvidence{before: 0, after: 1, comparisonID: "ab", protectedBefore: true}
	origin := protectedOrigin{before: 1, entryID: caller.Caller, split: source}
	b := historyObservation("B", Pins{})
	if err := h.verifySplitCaller(w, &b, origin, 1); err != nil {
		t.Fatal(err)
	}
	w.branchBehavior, w.protectedBranchHeld = nil, false
	proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}]
	proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
	proof.After.CaptureRef = "C"
	h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion.AssertionID, "A", "C"}] = proof
	c := historyObservation("C", Pins{})
	c.State = "residual"
	h.req.Mode, h.req.WorkIDs = "batch", []string{"unrelated"}
	if err := h.verifySplitCaller(w, &c, origin, 2); err != nil {
		t.Fatal(err)
	}
	if source.verified || !slices.Contains(c.Holds, Hold{caller.Caller, "behavior_assertions_required"}) ||
		len(c.BehaviorRefs) != 0 || !h.inScope(*w, c) {
		t.Fatalf("later proof substituted for an unproved split or dropped the batch hold: %+v", c)
	}
}

func TestVerificationReviewedRemovalKeepsSplitProofObligation(t *testing.T) {
	for _, mode := range []string{"final", "change", "batch"} {
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []struct {
				name, splitProof, state      string
				reviewed, accepted, migrated bool
			}{
				{"missing split proof with reviewed removal", "", "held", true, false, false},
				{"missing split proof with accepted removal", "", "held", true, true, false},
				{"substituted split proof with accepted removal", "BC", "held", true, true, false},
				{"exact split proof without removal review", "AB", "held", false, false, false},
				{"exact split proof with reviewed removal", "AB", "ready_for_review", true, false, false},
				{"exact split proof with accepted removal", "AB", "accepted", true, true, false},
				{"migrated split proof keeps current removal refs separate", "AB", "accepted", true, true, true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					h, a, x, p, sibling, _, _ := verificationChronology(t, false)
					h.req.Mode = mode
					if mode == "batch" {
						h.req.WorkIDs = []string{x.WorkID}
					}
					x.Action, x.Status = "preserve", "protected"
					h.work[1].original, h.byFinding[0][x.FindingID] = x, x
					h.work[1].history.Observations[0].State = "protected"
					selectedB, selectedC := x, x
					selectedB.FindingID, selectedC.FindingID = "selected-b", "selected-c"
					p.EntryID, sibling.EntryID = "new-split-caller", a.EntryID
					h.byFinding[1][p.FindingID], h.byFinding[1][sibling.FindingID] = p, sibling
					h.byFinding[1][selectedB.FindingID], h.captures[1].items = selectedB, []Item{p, sibling, selectedB}
					h.byFinding[2][selectedC.FindingID], h.captures[2].items = selectedC, []Item{selectedC}
					caller := h.work[0].contract.Callers[0]
					h.work[0].contract.Callers = append(h.work[0].contract.Callers, verificationCaller{Caller: p.EntryID, Assertions: caller.Assertions})
					assertion := caller.Assertions[0].AssertionID
					split := h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion, "A", "B"}]
					if tc.splitProof != "" {
						before, after := tc.splitProof[:1], tc.splitProof[1:]
						split.Before.CaptureRef, split.After.CaptureRef = before, after
						split.Ref = "split-assertion"
						h.proofs.behaviors[behaviorKey{a.WorkID, p.EntryID, assertion, before, after}] = split
					}
					var removalRefs []string
					for _, entry := range []string{caller.Caller, p.EntryID} {
						proof := split
						proof.Before.CaptureRef, proof.After.CaptureRef = "A", "C"
						proof.Ref = "removal-assertion-" + entry
						h.proofs.behaviors[behaviorKey{a.WorkID, entry, assertion, "A", "C"}] = proof
						removalRefs = append(removalRefs, proof.Ref)
						if tc.accepted {
							h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, entry, "ac", "A", "C"}] =
								verificationDisposition{Ref: "accept-removal-" + entry, BehaviorRefs: []string{proof.Ref}}
						}
					}
					if tc.reviewed {
						h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "ac", "A", "C"}] =
							verificationDisposition{Ref: "reviewed-removal", BehaviorRefs: removalRefs,
								OriginFindingID: a.FindingID, ContinuedCallers: []string{caller.Caller, p.EntryID}}
					}
					ab := testHistoryComparison("ab", []ComparisonRow{
						{WorkID: a.WorkID, Outcome: "open", Relation: "split", CandidateIDs: []string{p.FindingID, sibling.FindingID}},
						{WorkID: x.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedB.FindingID}},
					}, p, sibling, selectedB)
					runOutcomeHistory(t, h, ab, 1)
					middle := h.work[0].history.Observations[1]
					if middle.State != "open" || slices.Contains(middle.Holds, Hold{p.EntryID, "behavior_assertions_required"}) != (tc.splitProof != "AB") {
						t.Fatalf("independent split evidence was not evaluated: %+v", middle)
					}
					if tc.migrated {
						added := caller.Assertions[0]
						added.AssertionID = "migration-assertion"
						h.inventory = map[string]verificationWork{a.WorkID: {WorkID: a.WorkID, Callers: []verificationCaller{
							{Caller: p.EntryID, Assertions: []verificationAssertion{added}},
						}}}
						if changed, err := h.joinInventory(&h.work[0], nil, 2); err != nil || !changed {
							t.Fatalf("split caller migration was not applied: %t %v", changed, err)
						}
						extra := split
						extra.Ref = "earlier-split-ref"
						h.proofs.behaviors[behaviorKey{a.WorkID, p.EntryID, added.AssertionID, "A", "B"}] = extra
						extra.Ref, extra.After.CaptureRef = "current-removal-ref", "C"
						h.proofs.behaviors[behaviorKey{a.WorkID, p.EntryID, added.AssertionID, "A", "C"}] = extra
						current := h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, p.EntryID, "ac", "A", "C"}]
						current.BehaviorRefs = canonicalSet(append(current.BehaviorRefs, extra.Ref))
						h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, p.EntryID, "ac", "A", "C"}] = current
						removal := h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "ac", "A", "C"}]
						removal.BehaviorRefs = canonicalSet(append(removal.BehaviorRefs, extra.Ref))
						h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "ac", "A", "C"}] = removal
					}

					ac := testHistoryComparison("ac", []ComparisonRow{
						{WorkID: a.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}},
						{WorkID: x.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedC.FindingID}},
					}, selectedC)
					ac.MeasuredCoverage = true
					bc := testHistoryComparison("bc", []ComparisonRow{
						{WorkID: p.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}},
						{WorkID: sibling.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}},
						{WorkID: x.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedC.FindingID}},
					}, selectedC)
					h.computed[verificationPairKey{0, 2}] = ac
					runOutcomeHistory(t, h, bc, 2)
					if err := h.finish(nil, nil); err != nil {
						t.Fatal(err)
					}
					latest := h.work[0].history.Observations[2]
					callerHold := Hold{p.EntryID, "behavior_assertions_required"}
					if latest.State != tc.state || (h.result.Source.State == "held") != (tc.state == "held") ||
						(h.result.RepairsAccepted == 1) != (tc.state == "accepted") ||
						slices.Contains(latest.Holds, callerHold) != (tc.splitProof != "AB") ||
						slices.Contains(latest.DispositionRefs, "reviewed-removal") != (tc.reviewed && tc.splitProof == "AB") ||
						slices.Contains(latest.BehaviorRefs, "earlier-split-ref") != tc.migrated ||
						slices.Contains(h.result.Debt, a.WorkID) {
						t.Fatalf("removal changed the split-proof obligation: %+v, source %+v, accepted count %d", latest, h.result.Source, h.result.RepairsAccepted)
					}
				})
			}
		})
	}
}

func TestVerificationRecoveryOfCoveredSplitNeedsFreshCallerProof(t *testing.T) {
	for _, withProof := range []bool{false, true} {
		h, a, _, x, y, p, q := verificationChronology(t, false)
		h.work = h.work[:1]
		x.Action, x.Status, y.Action, y.Status = "preserve", "protected", "preserve", "protected"
		p.Action, p.Status, q.Action, q.Status = a.Action, a.Status, a.Action, a.Status
		q.EntryID = y.EntryID
		h.captures[1].items, h.captures[2].items = []Item{x, y}, []Item{p, q}
		h.byFinding[1][x.FindingID], h.byFinding[1][y.FindingID] = x, y
		h.byFinding[2][p.FindingID], h.byFinding[2][q.FindingID] = p, q
		xFinal, yFinal := x, y
		xFinal.FindingID, yFinal.FindingID = "final-x", "final-y"
		h.req.CaptureRefs = append(h.req.CaptureRefs, "D")
		h.steps = append(h.steps, verificationObjective{})
		h.captures = append(h.captures, boundCapture{capture: capture{items: []Item{xFinal, yFinal}}})
		h.byFinding = append(h.byFinding, map[string]Item{xFinal.FindingID: xFinal, yFinal.FindingID: yFinal})
		caller := h.work[0].contract.Callers[0]
		h.work[0].contract.Callers = append(h.work[0].contract.Callers, verificationCaller{Caller: y.EntryID, Assertions: caller.Assertions})
		assertion := caller.Assertions[0].AssertionID
		proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion, "A", "B"}]
		h.proofs.behaviors[behaviorKey{a.WorkID, y.EntryID, assertion, "A", "B"}] = proof
		for _, entry := range []string{a.EntryID, y.EntryID} {
			group := proof
			group.After.CaptureRef, group.Ref = "D", "group-"+entry
			h.proofs.behaviors[behaviorKey{a.WorkID, entry, assertion, "A", "D"}] = group
			h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, entry, "ad", "A", "D"}] =
				verificationDisposition{Ref: "accepted-" + entry, BehaviorRefs: []string{group.Ref}}
			retained := group
			retained.Before.CaptureRef, retained.Ref = "B", "retained-"+entry
			retained.Before.Result, retained.Before.ExpectedResult = retained.After.Result, retained.After.ExpectedResult
			h.proofs.behaviors[behaviorKey{a.WorkID, entry, assertion, "B", "D"}] = retained
			if withProof {
				adjacent := group
				adjacent.Before.CaptureRef, adjacent.Ref = "C", "adjacent-"+entry
				h.proofs.behaviors[behaviorKey{a.WorkID, entry, assertion, "C", "D"}] = adjacent
			}
		}
		ab := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "split",
			CandidateIDs: []string{x.FindingID, y.FindingID}}}, x, y)
		runOutcomeHistory(t, h, ab, 1)
		ac := testHistoryComparison("ac", []ComparisonRow{{WorkID: a.WorkID, Outcome: "open", Relation: "split",
			CandidateIDs: []string{p.FindingID, q.FindingID}}}, p, q)
		bc := testHistoryComparison("bc", []ComparisonRow{
			{WorkID: x.WorkID, Outcome: "regressed", Relation: "moved", CandidateIDs: []string{p.FindingID}},
			{WorkID: y.WorkID, Outcome: "regressed", Relation: "moved", CandidateIDs: []string{q.FindingID}},
		}, p, q)
		h.computed[verificationPairKey{0, 2}] = ac
		runOutcomeHistory(t, h, bc, 2)
		ad := testHistoryComparison("ad", []ComparisonRow{{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "split",
			CandidateIDs: []string{xFinal.FindingID, yFinal.FindingID}}}, xFinal, yFinal)
		bd := testHistoryComparison("bd", []ComparisonRow{
			{WorkID: x.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{xFinal.FindingID}},
			{WorkID: y.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{yFinal.FindingID}},
		}, xFinal, yFinal)
		cd := testHistoryComparison("cd", []ComparisonRow{
			{WorkID: p.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{xFinal.FindingID}},
			{WorkID: q.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{yFinal.FindingID}},
		}, xFinal, yFinal)
		h.computed[verificationPairKey{0, 3}], h.computed[verificationPairKey{1, 3}] = ad, bd
		runOutcomeHistory(t, h, cd, 3)
		if err := h.finish(nil, nil); err != nil {
			t.Fatal(err)
		}
		latest := h.work[0].history.Observations[3]
		if (latest.State == "accepted") != withProof || (h.result.RepairsAccepted == 1) != withProof ||
			(h.result.Source.State == "held") == withProof ||
			slices.Contains(latest.BehaviorRefs, "adjacent-"+y.EntryID) != withProof ||
			slices.Contains(latest.Holds, Hold{y.EntryID, "behavior_assertions_required"}) == withProof {
			t.Fatalf("earlier positive protection substituted for fresh caller proof=%t: %+v, source %+v", withProof, latest, h.result.Source)
		}
	}
}

func TestVerificationIndependentOriginsCanStillMerge(t *testing.T) {
	h, a, x, p, _, _, _ := verificationChronology(t, false)
	h.captures[1].items = []Item{p}
	assertion := h.work[0].contract.Callers[0].Assertions[0]
	second := verificationCaller{Caller: x.EntryID, Assertions: []verificationAssertion{assertion}}
	h.work[1].contract = verificationWork{WorkID: x.WorkID, Callers: []verificationCaller{second}}
	proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}]
	for _, item := range []Item{a, x} {
		record := proof
		record.Ref = "merge-" + item.EntryID
		h.proofs.behaviors[behaviorKey{item.WorkID, item.EntryID, assertion.AssertionID, "A", "B"}] = record
		h.proofs.dispositions[dispositionKey{"accept_repair", item.WorkID, item.EntryID, "ab", "A", "B"}] =
			verificationDisposition{Ref: "accepted-" + item.EntryID, BehaviorRefs: []string{record.Ref}}
	}
	pair := testHistoryComparison("ab", []ComparisonRow{
		{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "merged", CandidateIDs: []string{p.FindingID}},
		{WorkID: x.WorkID, Outcome: "candidate_resolved", Relation: "merged", CandidateIDs: []string{p.FindingID}},
	}, p)
	runOutcomeHistory(t, h, pair, 1)
	if err := h.finish(nil, nil); err != nil {
		t.Fatal(err)
	}
	if h.result.Source.State != "ready_for_review" || h.result.RepairsAccepted != 2 || len(h.result.Regressed) != 0 {
		t.Fatalf("independently tracked merge was treated as a prior split: %+v", h.result)
	}
}

func TestVerificationPolicyBridgeDoesNotCarryAcceptanceAcrossMissingInvestigation(t *testing.T) {
	h, a, _, p, _, q, _ := verificationChronology(t, false)
	h.work = h.work[:1]
	a.Action, a.Status = "investigate", "review"
	q.Action, q.Status = p.Action, p.Status
	h.work[0].original, h.byFinding[0][a.FindingID] = a, a
	h.byFinding[2][q.FindingID], h.captures[2].items = q, []Item{q}
	previous := historyObservation("B", Pins{})
	previous.State, previous.CandidateIDs = "accepted", []string{p.FindingID}
	h.work[0].history.Observations = append(h.work[0].history.Observations, previous)
	h.work[0].accepted = true
	h.steps[2].BaselineRef, h.bridgeMeasured = "C", true
	ac := testHistoryComparison("ac", []ComparisonRow{{WorkID: a.WorkID, Outcome: "held", Relation: "matched",
		CandidateIDs: []string{q.FindingID}, Reasons: []string{"review_disposition_required"}}}, q)
	bc := testHistoryComparison("bc", []ComparisonRow{{WorkID: p.WorkID, Outcome: "unchanged", Relation: "matched",
		CandidateIDs: []string{q.FindingID}}}, q)
	bc.EvaluationOnly = true
	h.computed[verificationPairKey{0, 2}], h.computed[verificationPairKey{1, 2}], h.adjacent = ac, bc, bc
	h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "bc", "B", "C"}] =
		verificationDisposition{Ref: "reviewed-bridge", OriginFindingID: a.FindingID, ReplacementFindingIDs: []string{q.FindingID}, ContinuedCallers: []string{a.EntryID}}
	if err := h.step(2, bc); err != nil {
		t.Fatal(err)
	}
	w := h.work[0]
	latest := w.history.Observations[2]
	if w.accepted || !w.unresolvedInvestigation || w.policyWorkID != q.WorkID || len(h.transitionHolds) != 0 ||
		latest.State != "held" || !slices.Contains(latest.DispositionRefs, "reviewed-bridge") {
		t.Fatalf("policy reconciliation supplied missing investigation or reinstated acceptance: work=%+v transition=%v", w, h.transitionHolds)
	}
}
