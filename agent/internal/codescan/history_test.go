package codescan

import (
	"slices"
	"testing"
)

func TestVerificationChronologicalHistory(t *testing.T) {
	for _, accepted := range []bool{true, false} {
		name := "behavior_only"
		if accepted {
			name = "independently_accepted"
		}
		t.Run(name, func(t *testing.T) {
			h, a, x, b, z, c, y := verificationChronology(t, accepted)
			ab := testHistoryComparison("ab", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{b.FindingID}, Reasons: []string{"positive_protection"}},
				{WorkID: x.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"caller_excluded", "claim_missing"}},
			}, b, z)
			h.computed[verificationPairKey{0, 1}] = ab
			h.adjacent = ab
			if err := h.step(1, ab); err != nil {
				t.Fatal(err)
			}
			expected := "ready_for_review"
			if accepted {
				expected = "accepted"
			}
			if h.work[0].history.State != expected || h.work[1].history.State != "held" || len(h.work) != 3 {
				t.Fatalf("unexpected B state: %+v", h.work)
			}
			ac := testHistoryComparison("ac", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: "open", Relation: "matched", CandidateIDs: []string{c.FindingID}},
				{WorkID: x.WorkID, Outcome: "open", Relation: "matched", CandidateIDs: []string{y.FindingID}},
			}, c, y)
			bc := testHistoryComparison("bc", []ComparisonRow{
				{WorkID: b.WorkID, Outcome: "regressed", Relation: "moved", CandidateIDs: []string{c.FindingID}},
				{WorkID: z.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}, CoverageChanges: []Hold{{z.WorkID, "coverage_missing"}}},
			}, c, y)
			h.computed[verificationPairKey{0, 2}] = ac
			h.computed[verificationPairKey{1, 2}] = bc
			h.adjacent = bc
			if err := h.step(2, bc); err != nil {
				t.Fatal(err)
			}
			expected = "open"
			if accepted {
				expected = "regressed"
			}
			original, excluded, addition := h.work[0].history, h.work[1].history, h.work[2].history
			if original.State != expected || original.TicketRef != "ticket-original" || excluded.State != "open" || excluded.Continuous ||
				addition.FirstSeen != "B" || addition.State != "held" || len(addition.Observations) != 2 || len(addition.Observations[1].CandidateIDs) != 0 ||
				!slices.Equal(addition.Observations[1].ComparisonIDs, []string{"bc"}) {
				t.Fatalf("unexpected C state: %+v %+v %+v", original, excluded, addition)
			}
			if accepted {
				h.unqualifyHistory()
				if h.work[0].history.State != "held" || h.work[0].seenRegression {
					t.Fatal("missing retained history left recurrence qualified")
				}
			}
		})
	}
}

func verificationChronology(t *testing.T, accepted bool) (*verificationChain, Item, Item, Item, Item, Item, Item) {
	t.Helper()
	toItem := func(work, finding, entry, action, status string) Item {
		return Item{WorkID: work, FindingID: finding, EntryID: entry, Action: action, Status: status}
	}
	a := toItem("a-work", "a", "entry-one", "repair", "confirmed")
	x := toItem("x-work", "x", "entry-two", "repair", "confirmed")
	b := toItem("b-work", "b", "entry-one", "preserve", "protected")
	z := toItem("z-work", "z", "entry-three", "repair", "confirmed")
	c := toItem("c-work", "c", "entry-one", "repair", "confirmed")
	y := toItem("y-work", "y", "entry-two", "repair", "confirmed")
	assertion := verificationAssertion{AssertionID: "assertion", Expectation: "reject", Harness: "fixture", Test: "control", BeforeResult: "unprotected", AfterResult: "protected", Discriminating: true}
	contract := verificationWork{WorkID: a.WorkID, Ticket: "ticket-original", Callers: []verificationCaller{{Caller: a.EntryID, Assertions: []verificationAssertion{assertion}}}}
	proof := verificationBehavior{
		Ref: "behavior", Expectation: assertion.Expectation, Harness: assertion.Harness, Test: assertion.Test,
		Before: verificationExecution{CaptureRef: "A", Result: "unprotected", ExpectedResult: "unprotected", Executions: 1},
		After:  verificationExecution{CaptureRef: "B", Result: "protected", ExpectedResult: "protected", Executions: 1},
	}
	proofs := verificationProofs{
		behaviors:    map[behaviorKey]verificationBehavior{{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}: proof},
		dispositions: map[dispositionKey]verificationDisposition{},
	}
	if accepted {
		proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, a.EntryID, "ab", "A", "B"}] = verificationDisposition{Ref: "acceptance", BehaviorRefs: []string{"behavior"}}
	}
	result := newVerification("final")
	h := &verificationChain{req: VerificationRequest{CaptureRefs: []string{"A", "B", "C"}},
		captures:  []boundCapture{{capture: capture{items: []Item{a, x}}}, {capture: capture{items: []Item{b, z}}}, {capture: capture{items: []Item{c, y}}}},
		byFinding: []map[string]Item{{a.FindingID: a, x.FindingID: x}, {b.FindingID: b, z.FindingID: z}, {c.FindingID: c, y.FindingID: y}},
		inventory: map[string]verificationWork{a.WorkID: contract}, steps: make([]verificationObjective, 3),
		proofs: proofs, budget: new(budget), computed: map[verificationPairKey]*verificationCompared{}, result: &result}
	for _, item := range []Item{a, x} {
		if err := h.addWork(0, item, "baseline"); err != nil {
			t.Fatal(err)
		}
	}
	return h, a, x, b, z, c, y
}

func testHistoryComparison(id string, rows []ComparisonRow, items ...Item) *verificationCompared {
	out := &verificationCompared{Comparison: Comparison{ComparisonID: id}, rows: map[string]ComparisonRow{}, candidates: map[string]ComparisonCandidate{}}
	for _, item := range items {
		out.candidates[item.FindingID] = ComparisonCandidate{FindingID: item.FindingID, Action: item.Action, Status: item.Status}
	}
	for _, row := range rows {
		out.rows[row.WorkID] = row
		for _, id := range row.CandidateIDs {
			candidate := out.candidates[id]
			candidate.ReverseLinks = append(candidate.ReverseLinks, ReverseLink{row.WorkID, "reviewed"})
			out.candidates[id] = candidate
		}
	}
	for _, item := range items {
		if len(out.candidates[item.FindingID].ReverseLinks) == 0 {
			out.New = append(out.New, NewObservation{item.FindingID, "newly_observed", item.Action, item.Status})
		}
	}
	return out
}

func TestVerificationRemovalReturnAndResidualReview(t *testing.T) {
	for _, mode := range []string{"accepted", "reviewed", "unreviewed"} {
		accepted := mode == "accepted"
		reviewed := mode != "unreviewed"
		h, a, x, _, _, c, y := verificationChronology(t, accepted)
		h.captures[1].items = nil
		h.byFinding[1] = map[string]Item{}
		if reviewed {
			h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
				Ref: "removal", BehaviorRefs: []string{"behavior"}, OriginFindingID: a.FindingID, ContinuedCallers: []string{a.EntryID},
			}
		}
		ab := testHistoryComparison("ab", []ComparisonRow{
			{WorkID: a.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}},
			{WorkID: x.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"caller_excluded", "claim_missing"}},
		})
		h.computed[verificationPairKey{0, 1}] = ab
		h.adjacent = ab
		if err := h.step(1, ab); err != nil {
			t.Fatal(err)
		}
		expected := "held"
		if accepted {
			expected = "accepted"
		} else if reviewed {
			expected = "ready_for_review"
		}
		if got := h.work[0].history.State; got != expected {
			t.Fatalf("removal mode=%s yielded %s, want %s", mode, got, expected)
		}
		ac := testHistoryComparison("ac", []ComparisonRow{
			{WorkID: a.WorkID, Outcome: "open", Relation: "matched", CandidateIDs: []string{c.FindingID}},
			{WorkID: x.WorkID, Outcome: "open", Relation: "matched", CandidateIDs: []string{y.FindingID}},
		}, c, y)
		ac.MeasuredCoverage = true
		bc := testHistoryComparison("bc", nil, c, y)
		h.computed[verificationPairKey{0, 2}] = ac
		h.computed[verificationPairKey{1, 2}] = bc
		h.adjacent = bc
		h.steps[2].ReviewAt = "2026-12-13T00:00:00Z"
		h.proofs.dispositions[dispositionKey{"residual", a.WorkID, "", "ac", "A", "C"}] = verificationDisposition{
			Decision: "residual", Ref: "expired", ExpiresAt: h.steps[2].ReviewAt,
		}
		if err := h.step(2, bc); err != nil {
			t.Fatal(err)
		}
		if got := h.work[0].history.State; accepted && got != "regressed" || !accepted && got != "open" {
			t.Fatalf("return in mode=%s yielded %s", mode, got)
		}
		if accepted && !h.work[0].changeProtectionLoss {
			t.Fatal("the accepted removal returned without recording the change-mode loss")
		}
		if len(h.work[0].history.Observations[2].Residuals) != 0 {
			t.Fatal("expired residual permitted review")
		}
	}
}

func TestVerificationChangeDebtReciprocity(t *testing.T) {
	for _, relation := range []string{"matched", "split", "merged", "missing_reverse"} {
		t.Run(relation, func(t *testing.T) {
			h, a, x, b, _, _, _ := verificationChronology(t, false)
			b.Action, b.Status = a.Action, a.Status
			h.byFinding[1][b.FindingID], h.captures[1].items = b, []Item{b}
			pair := testHistoryComparison("ab", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: "open", Relation: relation, CandidateIDs: []string{b.FindingID}},
			}, b)
			candidate := pair.candidates[b.FindingID]
			candidate.ReverseLinks = []ReverseLink{{a.WorkID, "snapshot"}}
			if relation == "merged" {
				candidate.ReverseLinks = append(candidate.ReverseLinks, ReverseLink{x.WorkID, "reviewed"})
			}
			if relation == "missing_reverse" {
				row := pair.rows[a.WorkID]
				row.Relation = "matched"
				pair.rows[a.WorkID] = row
				candidate.ReverseLinks = nil
			}
			pair.candidates[b.FindingID] = candidate
			h.req.Mode = "change"
			h.work = h.work[:1]
			runOutcomeHistory(t, h, pair, 1)
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			if debt := slices.Contains(h.result.Debt, a.WorkID); debt != (relation == "matched") {
				t.Fatalf("debt=%t for %s, readiness=%+v", debt, relation, h.result.Source)
			}
		})
	}
}

func TestVerificationNewlyAffectedWorkInMode(t *testing.T) {
	t.Run("unaccepted_protection_lost_in_selected_batch", func(t *testing.T) {
		h, a, x, b, _, c, _ := verificationChronology(t, false)
		h.captures[1].items, h.captures[2].items = []Item{b}, []Item{c}
		ab := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{b.FindingID}}}, b)
		runOutcomeHistory(t, h, ab, 1)
		ac := testHistoryComparison("ac", []ComparisonRow{{WorkID: a.WorkID, Outcome: "open", Relation: "moved", CandidateIDs: []string{c.FindingID}}}, c)
		bc := testHistoryComparison("bc", []ComparisonRow{{WorkID: b.WorkID, Outcome: "regressed", Relation: "moved", CandidateIDs: []string{c.FindingID}}}, c)
		h.computed[verificationPairKey{0, 2}] = ac
		runOutcomeHistory(t, h, bc, 2)
		h.req.Mode, h.req.WorkIDs = "batch", []string{x.WorkID}
		if err := h.finish(nil, nil); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(h.result.Holds, Hold{a.WorkID, "repair_and_rescan"}) || slices.Contains(h.result.Regressed, a.WorkID) {
			t.Fatalf("unaccepted protection loss omitted or called recurrence: %+v", h.result)
		}
	})
	for _, mode := range []string{"batch", "change", "final"} {
		t.Run(mode+"_new_actionable_with_residual", func(t *testing.T) {
			h, a, x, b, _, _, _ := verificationChronology(t, false)
			h.work[0].original.Action = "context"
			h.work[0].history.Observations[0].State = "context"
			b.Action, b.Status = "repair", "confirmed"
			h.byFinding[1][b.FindingID], h.captures[1].items = b, []Item{b}
			h.steps[1].ReviewAt = "2026-12-13T00:00:00Z"
			h.proofs.dispositions[dispositionKey{"residual", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
				Ref: "accepted-residual", Decision: "residual", ExpiresAt: "2026-12-14T00:00:00Z",
			}
			pair := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: "open", Relation: "moved", CandidateIDs: []string{b.FindingID}}}, b)
			runOutcomeHistory(t, h, pair, 1)
			h.req.Mode, h.req.WorkIDs = mode, []string{x.WorkID}
			if mode != "batch" {
				h.work, h.req.WorkIDs = h.work[:1], nil
			}
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(h.result.New, a.WorkID) || len(h.work[0].history.Observations[1].Residuals) != 1 {
				t.Fatalf("actionable transition or residual omitted: %+v", h.result)
			}
			if mode == "change" && h.result.Source.State != "held" || mode == "final" && h.result.Source.State != "ready_for_review_with_residuals" {
				t.Fatalf("mode %s readiness: %+v", mode, h.result.Source)
			}
		})
	}
}

func runOutcomeHistory(t *testing.T, h *verificationChain, pair *verificationCompared, n int) {
	t.Helper()
	pair.MeasuredCoverage = true
	h.computed[verificationPairKey{n - 1, n}] = pair
	h.final, h.adjacent = pair, pair
	if err := h.step(n, pair); err != nil {
		t.Fatal(err)
	}
}

func TestVerificationMixedReviewOutcomes(t *testing.T) {
	for _, actionable := range []bool{true, false} {
		name := "protected"
		if actionable {
			name = "actionable"
		}
		for _, reviewed := range []bool{false, true} {
			label := name + "_without_disposition"
			if reviewed {
				label = name + "_with_disposition"
			}
			t.Run(label, func(t *testing.T) {
				h, a, _, b, r, _, _ := verificationChronology(t, false)
				h.work = h.work[:1]
				r.Action, r.Status = "investigate", "review"
				h.byFinding[1][r.FindingID], h.captures[1].items = r, []Item{b, r}
				outcome := "held"
				if actionable {
					b.Action, b.Status = "repair", "confirmed"
					h.byFinding[1][b.FindingID] = b
					outcome = "open"
				}
				if reviewed {
					h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{Ref: "investigated"}
				}
				pair := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: outcome, Relation: "split", CandidateIDs: []string{b.FindingID, r.FindingID}, Reasons: []string{"review_disposition_required"}}}, b, r)
				runOutcomeHistory(t, h, pair, 1)
				if err := h.finish(nil, nil); err != nil {
					t.Fatal(err)
				}
				obs := h.work[0].history.Observations[1]
				state := "held"
				if actionable {
					state = "open"
				} else if reviewed {
					state = "ready_for_review"
				}
				if obs.State != state || slices.Contains(h.result.Investigations, a.WorkID) != !reviewed ||
					slices.Contains(obs.DispositionRefs, "investigated") != reviewed ||
					!actionable && reviewed && !slices.Contains(obs.BehaviorRefs, "behavior") {
					t.Fatalf("mixed Review lost independent obligations: observation=%+v investigations=%v", obs, h.result.Investigations)
				}
			})
		}
	}
}

func TestVerificationReviewOriginRequiresBehaviorAfterActionable(t *testing.T) {
	h, a, _, b, _, c, _ := verificationChronology(t, false)
	h.work = h.work[:1]
	h.work[0].original.Action = "investigate"
	h.work[0].history.Observations[0].State = "held"
	b.Action, b.Status = "repair", "confirmed"
	c.Action, c.Status = "preserve", "protected"
	h.byFinding[1][b.FindingID], h.byFinding[2][c.FindingID] = b, c
	h.captures[1].items, h.captures[2].items = []Item{b}, []Item{c}
	ab := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: "open", Relation: "moved", CandidateIDs: []string{b.FindingID}}}, b)
	runOutcomeHistory(t, h, ab, 1)
	ac := testHistoryComparison("ac", []ComparisonRow{{WorkID: a.WorkID, Outcome: "held", Relation: "moved", CandidateIDs: []string{c.FindingID}, Reasons: []string{"review_disposition_required"}}}, c)
	bc := testHistoryComparison("bc", []ComparisonRow{{WorkID: b.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{c.FindingID}}}, c)
	h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ac", "A", "C"}] = verificationDisposition{Ref: "investigated"}
	h.computed[verificationPairKey{0, 2}] = ac
	runOutcomeHistory(t, h, bc, 2)
	obs := h.work[0].history.Observations[2]
	if obs.State != "held" || !slices.Contains(obs.Holds, Hold{a.EntryID, "behavior_assertions_required"}) || !slices.Contains(obs.DispositionRefs, "investigated") {
		t.Fatalf("investigation skipped behavior proof: %+v", obs)
	}
}

func TestVerificationChangeResidualCannotCoverIncreasedExposure(t *testing.T) {
	h, a, x, b, z, _, _ := verificationChronology(t, false)
	h.work = h.work[:1]
	h.req.Mode = "change"
	b.Action, b.Status = a.Action, a.Status
	h.byFinding[1][b.FindingID], h.captures[1].items = b, []Item{b, z}
	h.steps[1].ReviewAt = "2026-12-13T00:00:00Z"
	h.proofs.dispositions[dispositionKey{"residual", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
		Ref: "accepted-residual", Decision: "residual", ExpiresAt: "2026-12-14T00:00:00Z",
	}
	pair := testHistoryComparison("ab", []ComparisonRow{
		{WorkID: a.WorkID, Outcome: "open", Relation: "split", CandidateIDs: []string{b.FindingID, z.FindingID}},
	}, b, z)
	runOutcomeHistory(t, h, pair, 1)
	if err := h.finish(nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(h.work[0].history.Observations[1].Residuals) != 1 || !slices.Contains(h.result.Holds, Hold{a.WorkID, "repair_and_rescan"}) {
		t.Fatalf("split residual cleared change gate: %+v", h.result.Source)
	}
	latest := h.work[0].history.Observations[1]
	h.req.Mode, h.req.WorkIDs = "batch", []string{x.WorkID}
	if !h.inScope(h.work[0], latest) {
		t.Fatal("selected batch omitted the additional actionable branch")
	}
}

func TestVerificationRemovalReusesCallerProof(t *testing.T) {
	h, a, _, _, _, _, _ := verificationChronology(t, true)
	w := &h.work[0]
	caller := w.contract.Callers[0]
	retired := verificationCaller{Caller: "entry-two", Assertions: caller.Assertions}
	w.contract.Callers = append(w.contract.Callers, retired)
	assertion := caller.Assertions[0].AssertionID
	proof := h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion, "A", "B"}]
	proof.Ref = "retired-proof"
	h.proofs.behaviors[behaviorKey{a.WorkID, retired.Caller, assertion, "A", "B"}] = proof
	h.proofs.dispositions[dispositionKey{"retire", a.WorkID, retired.Caller, "ab", "A", "B"}] = verificationDisposition{
		Ref: "retired", BehaviorRefs: []string{proof.Ref},
	}
	h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{
		Ref: "removed", BehaviorRefs: []string{"behavior", proof.Ref}, OriginFindingID: a.FindingID, ContinuedCallers: []string{caller.Caller},
	}
	pair := testHistoryComparison("ab", nil)
	pair.MeasuredCoverage = true
	direct := historyRelation{pair: pair}
	obs := historyObservation("B", Pins{})
	obs.Holds = append(obs.Holds, Hold{a.WorkID, "claim_missing"})
	h.budget.references = maxReferences - 5 // Two caller/assertion pairs and one continued caller.
	if err := h.verifyWorkBehavior(w, &obs, direct, true, ""); err != nil {
		t.Fatal(err)
	}
	if w.accepted || w.acceptedRemoval || obs.State != "ready_for_review" || !slices.Equal(obs.DispositionRefs, []string{"acceptance", "removed", "retired"}) {
		t.Fatalf("mapping and partial acceptance produced incorrect removal: %+v", obs)
	}
}

func TestVerificationAdjacentCoverageInterruptsRecurrence(t *testing.T) {
	h, a, _, b, _, c, _ := verificationChronology(t, true)
	h.work = h.work[:1]
	h.req.Mode = "change"
	h.captures[1].items, h.captures[2].items = []Item{b}, []Item{c}
	ab := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: "candidate_resolved", Relation: "moved", CandidateIDs: []string{b.FindingID}}}, b)
	runOutcomeHistory(t, h, ab, 1)
	ac := testHistoryComparison("ac", []ComparisonRow{{WorkID: a.WorkID, Outcome: "open", Relation: "moved", CandidateIDs: []string{c.FindingID}}}, c)
	bc := testHistoryComparison("bc", []ComparisonRow{
		{WorkID: b.WorkID, Outcome: "open", Relation: "moved", CandidateIDs: []string{c.FindingID},
			CoverageChanges: []Hold{{"z", "coverage_missing"}, {"a", "coverage_missing"}, {"z", "coverage_missing"}}},
	}, c)
	h.computed[verificationPairKey{0, 2}] = ac
	runOutcomeHistory(t, h, bc, 2)
	if err := h.finish(nil, nil); err != nil {
		t.Fatal(err)
	}
	want := orderedCoverageHolds([]Hold{{"a", "coverage_missing"}, {a.WorkID, "repair_and_rescan"}, {"z", "coverage_missing"}})
	if h.work[0].history.State != "open" || h.work[0].history.Continuous || len(h.result.Regressed) != 0 || !slices.Equal(h.result.Holds, want) {
		t.Fatalf("coverage interruption lost deterministic holds or asserted recurrence: %+v", h.result.Source)
	}
}

func TestVerificationReviewedProtectionSuccessors(t *testing.T) {
	for _, tc := range []struct {
		name, relation, state, hold string
		proof                       bool
	}{
		{"missing behavior", "split", "held", "behavior_assertions_required", false},
		{"valid retained protection", "split", "ready_for_review", "", true},
		{"ambiguous protection", "ambiguous", "held", "relationship_ambiguous", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, a, _, p, r, _, _ := verificationChronology(t, true)
			h.work = h.work[:1]
			a.Action, a.Status = "preserve", p.Status
			h.work[0].original, h.byFinding[0][a.FindingID] = a, a
			h.work[0].history.Observations[0].State = "protected"
			r.Action, r.Status = "investigate", "review"
			h.byFinding[1][r.FindingID], h.captures[1].items = r, []Item{p, r}
			h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{Ref: "investigated"}
			if !tc.proof {
				clear(h.proofs.behaviors)
			}
			for key, proof := range h.proofs.behaviors {
				proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
				h.proofs.behaviors[key] = proof
			}
			reasons := []string{"review_disposition_required"}
			if tc.relation == "ambiguous" {
				reasons = append(reasons, "relationship_ambiguous")
			}
			pair := testHistoryComparison("ab", []ComparisonRow{{WorkID: a.WorkID, Outcome: "held", Relation: tc.relation, CandidateIDs: []string{p.FindingID, r.FindingID}, Reasons: reasons,
				Successors: []Successor{{FindingID: p.FindingID, Outcome: "unchanged"}, {FindingID: r.FindingID, Outcome: "held"}}}}, p, r)
			runOutcomeHistory(t, h, pair, 1)
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			obs := h.work[0].history.Observations[1]
			if obs.State != tc.state || tc.hold != "" && !hasComparisonCoverageHold(obs.Holds, tc.hold) ||
				!slices.Equal(obs.DispositionRefs, []string{"investigated"}) || h.result.RepairsAccepted != 0 ||
				(tc.state == "ready_for_review") != slices.Equal(obs.BehaviorRefs, []string{"behavior"}) {
				t.Fatalf("investigation and protection obligations were not independent: %+v", obs)
			}
		})
	}
}

func TestVerificationSplitProtectionObligations(t *testing.T) {
	for _, missingCaller := range []bool{false, true} {
		h, a, _, x, y, p, r := verificationChronology(t, false)
		h.work = h.work[:1]
		a.Action, a.Status = "preserve", "protected"
		h.work[0].original, h.byFinding[0][a.FindingID] = a, a
		y.Action, y.Status = a.Action, a.Status
		if !missingCaller {
			y.EntryID = a.EntryID
		}
		h.byFinding[1][y.FindingID], h.captures[1].items = y, []Item{x, y}
		p.Action, p.Status = a.Action, a.Status
		r.Action, r.Status, r.EntryID = "investigate", "review", y.EntryID
		h.byFinding[2][p.FindingID], h.byFinding[2][r.FindingID] = p, r
		h.captures[2].items = []Item{p, r}
		ab := testHistoryComparison("ab", []ComparisonRow{
			{WorkID: a.WorkID, Outcome: "unchanged", Relation: "split", CandidateIDs: []string{x.FindingID, y.FindingID}},
		}, x, y)
		runOutcomeHistory(t, h, ab, 1)
		if missingCaller != slices.Contains(h.work[0].history.Observations[1].Holds, Hold{y.EntryID, "caller_inventory_required"}) {
			t.Fatalf("split caller inventory incorrectly evaluated: %+v", h.work[0].history.Observations[1])
		}
		ac := testHistoryComparison("ac", []ComparisonRow{
			{WorkID: a.WorkID, Outcome: "held", Relation: "split", CandidateIDs: []string{p.FindingID, r.FindingID},
				Reasons:    []string{"review_disposition_required"},
				Successors: []Successor{{FindingID: p.FindingID, Outcome: "unchanged"}, {FindingID: r.FindingID, Outcome: "held"}}},
		}, p, r)
		bc := testHistoryComparison("bc", []ComparisonRow{
			{WorkID: x.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{p.FindingID}},
			{WorkID: y.WorkID, Outcome: "held", Relation: "moved", CandidateIDs: []string{r.FindingID}, Reasons: []string{"review_disposition_required"}},
		}, p, r)
		h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ac", "A", "C"}] = verificationDisposition{Ref: "reviewed"}
		for key, proof := range h.proofs.behaviors {
			proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
			proof.After.CaptureRef, key.after = "C", "C"
			h.proofs.behaviors[key] = proof
		}
		h.computed[verificationPairKey{0, 2}] = ac
		runOutcomeHistory(t, h, bc, 2)
		obs := h.work[0].history.Observations[2]
		if obs.State != "held" || !slices.Contains(obs.Holds, Hold{a.WorkID, "claim_outcome_uncertain"}) ||
			!slices.Contains(obs.DispositionRefs, "reviewed") {
			t.Fatalf("surviving protection obscured the protected sibling: %+v", obs)
		}
	}
}

func TestVerificationMixedSplitRequiresNewProtectedCaller(t *testing.T) {
	for _, tc := range []struct {
		name, hold                  string
		inventory, proof, laterLoss bool
	}{
		{name: "uninventoried protected branch", hold: "caller_inventory_required"},
		{name: "inventoried branch without proof", hold: "behavior_assertions_required", inventory: true},
		{name: "full protected branch proof", inventory: true, proof: true},
		{name: "later loss outside selection", inventory: true, proof: true, laterLoss: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, a, x, p, r, m, y := verificationChronology(t, false)
			a.Action, a.Status = "preserve", p.Status
			h.work[0].original, h.byFinding[0][a.FindingID] = a, a
			h.work[0].history.Observations[0].State = "protected"
			x.Action, x.Status = a.Action, a.Status
			h.work[1].original, h.byFinding[0][x.FindingID] = x, x
			selectedB, selectedC := x, x
			selectedB.FindingID, selectedC.FindingID = "selected-b", "selected-c"
			p.EntryID = "new-split-caller"
			r.Action, r.Status = "investigate", "review"
			h.byFinding[1][p.FindingID], h.byFinding[1][r.FindingID] = p, r
			h.byFinding[1][selectedB.FindingID], h.captures[1].items = selectedB, []Item{p, r, selectedB}
			h.req.Mode, h.req.WorkIDs = "batch", []string{x.WorkID}
			caller := h.work[0].contract.Callers[0]
			newCaller := verificationCaller{Caller: p.EntryID, Assertions: caller.Assertions}
			if tc.inventory {
				h.work[0].contract.Callers = append(h.work[0].contract.Callers, newCaller)
			}
			key := behaviorKey{a.WorkID, caller.Caller, caller.Assertions[0].AssertionID, "A", "B"}
			proof := h.proofs.behaviors[key]
			proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
			h.proofs.behaviors[key] = proof
			if tc.proof {
				key.caller = newCaller.Caller
				proof.Ref = "new-caller-proof"
				h.proofs.behaviors[key] = proof
			}
			h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ab", "A", "B"}] = verificationDisposition{Ref: "reviewed-b"}
			ab := testHistoryComparison("ab", []ComparisonRow{
				{WorkID: a.WorkID, Outcome: "held", Relation: "split", CandidateIDs: []string{p.FindingID, r.FindingID},
					Reasons:    []string{"review_disposition_required"},
					Successors: []Successor{{FindingID: p.FindingID, Outcome: "unchanged"}, {FindingID: r.FindingID, Outcome: "held"}}},
				{WorkID: x.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedB.FindingID}},
			}, p, r, selectedB)
			runOutcomeHistory(t, h, ab, 1)
			middle := h.work[0].history.Observations[1]
			if tc.hold != "" && (middle.State != "held" || !slices.Contains(middle.Holds, Hold{newCaller.Caller, tc.hold})) ||
				tc.hold == "" && middle.State != "ready_for_review" {
				t.Fatalf("mixed split caller proof incorrectly evaluated: %+v", middle)
			}
			if tc.laterLoss {
				m.Action, m.Status, m.EntryID = "investigate", "review", newCaller.Caller
				y.Action, y.Status, y.EntryID = a.Action, a.Status, a.EntryID
				h.byFinding[2][m.FindingID], h.byFinding[2][y.FindingID] = m, y
				h.byFinding[2][selectedC.FindingID], h.captures[2].items = selectedC, []Item{m, y, selectedC}
				ac := testHistoryComparison("ac", []ComparisonRow{
					{WorkID: a.WorkID, Outcome: "held", Relation: "split", CandidateIDs: []string{m.FindingID, y.FindingID},
						Reasons:    []string{"review_disposition_required"},
						Successors: []Successor{{FindingID: m.FindingID, Outcome: "held"}, {FindingID: y.FindingID, Outcome: "unchanged"}}},
					{WorkID: x.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedC.FindingID}},
				}, m, y, selectedC)
				bc := testHistoryComparison("bc", []ComparisonRow{
					{WorkID: p.WorkID, Outcome: "held", Relation: "moved", CandidateIDs: []string{m.FindingID}, Reasons: []string{"review_disposition_required"}},
					{WorkID: r.WorkID, Outcome: "held", Relation: "moved", CandidateIDs: []string{y.FindingID}, Reasons: []string{"review_disposition_required"}},
					{WorkID: x.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{selectedC.FindingID}},
				}, m, y, selectedC)
				proof.After.CaptureRef = "C"
				for _, entry := range []string{caller.Caller, newCaller.Caller} {
					key.caller, key.after = entry, "C"
					h.proofs.behaviors[key] = proof
				}
				h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ac", "A", "C"}] = verificationDisposition{Ref: "reviewed-c"}
				h.computed[verificationPairKey{0, 2}] = ac
				runOutcomeHistory(t, h, bc, 2)
				latest := h.work[0].history.Observations[2]
				if latest.State != "held" || !slices.Contains(latest.Holds, Hold{a.WorkID, "claim_outcome_uncertain"}) {
					t.Fatalf("a protected sibling masked the new caller's loss: %+v", latest)
				}
			}
			if err := h.finish(nil, nil); err != nil {
				t.Fatal(err)
			}
			if len(h.result.Debt) != 0 || (h.result.Source.State == "held") != (tc.hold != "" || tc.laterLoss) || h.result.RepairsAccepted != 0 {
				t.Fatalf("unselected split protection incorrectly affected batch: %+v", h.result.Source)
			}
		})
	}
}

func TestVerificationProtectedSplitNeedsNewCallerBehavior(t *testing.T) {
	for _, withProof := range []bool{false, true} {
		h, a, _, p, q, _, _ := verificationChronology(t, false)
		h.work = h.work[:1]
		a.Action, a.Status = p.Action, p.Status
		h.work[0].original, h.byFinding[0][a.FindingID] = a, a
		q.Action, q.Status, q.EntryID = p.Action, p.Status, "new-split-caller"
		h.byFinding[1][q.FindingID], h.captures[1].items = q, []Item{p, q}
		caller := h.work[0].contract.Callers[0]
		h.work[0].contract.Callers = append(h.work[0].contract.Callers, verificationCaller{Caller: q.EntryID, Assertions: caller.Assertions})
		key := behaviorKey{a.WorkID, caller.Caller, caller.Assertions[0].AssertionID, "A", "B"}
		proof := h.proofs.behaviors[key]
		proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
		h.proofs.behaviors[key] = proof
		if withProof {
			key.caller, proof.Ref = q.EntryID, "new-caller-proof"
			h.proofs.behaviors[key] = proof
		}
		pair := testHistoryComparison("ab", []ComparisonRow{
			{WorkID: a.WorkID, Outcome: "unchanged", Relation: "split", CandidateIDs: []string{p.FindingID, q.FindingID}},
		}, p, q)
		runOutcomeHistory(t, h, pair, 1)
		obs := h.work[0].history.Observations[1]
		if withProof && obs.State != "ready_for_review" ||
			!withProof && (obs.State != "held" || h.work[0].protectionNeedsProof ||
				!slices.Contains(obs.Holds, Hold{q.EntryID, "behavior_assertions_required"})) {
			t.Fatalf("protected split with new caller proof=%t was misreported: %+v", withProof, obs)
		}
	}
}

func TestVerificationAcceptedRecoveryRequiresReciprocityAndCoverage(t *testing.T) {
	for _, variant := range []string{"reciprocal", "baseline merge", "actionable merge", "baseline narrow", "actionable narrow"} {
		t.Run(variant, func(t *testing.T) {
			h, a, x, b, _, c, _ := verificationChronology(t, true)
			a.Action, b.Action, c.Action = "preserve", "repair", "preserve"
			h.work[0].original, h.byFinding[1][b.FindingID] = a, b
			h.work[0].seenActionable, h.work[0].measuredProtectionLoss, h.work[0].actionableAnchor = true, true, 1
			h.work[0].protectedOrigins = []protectedOrigin{{before: 0, workID: a.WorkID, entryID: a.EntryID, action: a.Action}}
			directRow := ComparisonRow{WorkID: a.WorkID, Relation: "matched", CandidateIDs: []string{c.FindingID}, Outcome: "unchanged"}
			nextRow := ComparisonRow{WorkID: b.WorkID, Relation: "moved", CandidateIDs: []string{c.FindingID}, Outcome: "candidate_resolved"}
			direct := testHistoryComparison("ac", []ComparisonRow{directRow}, c)
			next := testHistoryComparison("bc", []ComparisonRow{nextRow}, c)
			direct.MeasuredCoverage, next.MeasuredCoverage = variant != "baseline narrow", variant != "actionable narrow"
			if variant == "baseline merge" || variant == "actionable merge" {
				pair := direct
				if variant == "actionable merge" {
					pair = next
				}
				candidate := pair.candidates[c.FindingID]
				candidate.ReverseLinks = append(candidate.ReverseLinks, ReverseLink{x.WorkID, "reviewed"})
				pair.candidates[c.FindingID] = candidate
			}
			h.adjacent = next
			prior, obs := historyObservation("B", Pins{}), historyObservation("C", Pins{})
			prior.CandidateIDs, obs.CandidateIDs = []string{b.FindingID}, []string{c.FindingID}
			if got := h.canUseAcceptedRecovery(&h.work[0], prior, &obs, historyRelation{directRow, direct, 0}, 2); got != (variant == "reciprocal") {
				t.Fatalf("recovery waiver=%t for %s", got, variant)
			}
		})
	}
}
