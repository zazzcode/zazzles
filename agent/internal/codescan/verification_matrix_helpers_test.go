package codescan

import (
	"slices"
	"strings"
	"testing"
)

func matrixChain(mode string, captures ...boundCapture) *verificationChain {
	scope := strings.Repeat("b", 64)
	r := newVerification(mode)
	r.Workflow = "source_only"
	h := &verificationChain{
		req: VerificationRequest{Mode: mode}, objective: verificationObjective{ScopeSHA256: scope},
		captures: captures, steps: make([]verificationObjective, len(captures)), budget: new(budget), result: &r,
		computed: make(map[verificationPairKey]*verificationCompared),
		proofs: verificationProofs{
			behaviors: make(map[behaviorKey]verificationBehavior), dispositions: make(map[dispositionKey]verificationDisposition),
		},
	}
	for i, capture := range captures {
		ref := strings.Repeat(string(rune('a'+i)), 64)
		h.req.CaptureRefs = append(h.req.CaptureRefs, ref)
		// The synthetic lineage keeps one revision and tree. Distinct retained
		// execution namespaces exercise receipt identity without invoking Git.
		pin := &h.captures[i].pin
		pin.RepositoryID, pin.Revision, pin.Tree = nonempty("matrix"), nonempty(strings.Repeat("a", 40)), nonempty(strings.Repeat("b", 40))
		pin.RunID = nonempty("matrix-" + ref[:1])
		expectedScope := capture.manifest.Scope.Applied
		expectedScope.OnlyFamilies = append([]string{}, expectedScope.OnlyFamilies...)
		expectedScope.SkipFamilies = append([]string{}, expectedScope.SkipFamilies...)
		expectedScope.Runners = append([]string{}, expectedScope.Runners...)
		if expectedScope.Exclusions == nil {
			expectedScope.Exclusions = []Exclusion{}
		}
		if expectedScope.ChecksSHA256 != nil {
			expectedScope.ChecksSHA256 = nonempty(scope)
		}
		req := Request{
			Schema: Schema, Mode: "bind", BundleDir: "retained", Repository: "matrix",
			RepositoryID: *pin.RepositoryID, Revision: *pin.Revision, Tree: *pin.Tree, RunID: *pin.RunID,
			FindingsSHA256: ref, ManifestSHA256: ref, ScannerSHA256: scope, InputsSHA256: scope,
			ScopeSHA256: scope, ObjectiveSHA256: scope, ExpectedScope: &expectedScope,
		}
		h.captures[i].request = req
		h.req.Captures = append(h.req.Captures, req)
	}
	return h
}

func runMatrixChain(t *testing.T, h *verificationChain, dependency []Hold) {
	t.Helper()
	if err := h.build(); err != nil {
		t.Fatal(err)
	}
	if len(h.lineageHolds) > 0 || h.final == nil {
		t.Fatalf("comparison did not complete: %v", h.lineageHolds)
	}
	if err := h.finish(h.transitionHolds, dependency); err != nil {
		t.Fatal(err)
	}
}

func addMatrixBehavior(t *testing.T, h *verificationChain, work Item, otherCaller string, behavior, accepts int, removal bool) {
	t.Helper()
	addMatrixBehaviorBetween(t, h, work, otherCaller, behavior, accepts, removal, 0, 1)
}

func addMatrixBehaviorBetween(t *testing.T, h *verificationChain, work Item, otherCaller string, behavior, accepts int, removal bool, from, to int) {
	t.Helper()
	pair, err := compareBound(verificationPair(h.req.Captures[from], h.req.Captures[to]), h.captures[from], h.captures[to], new(budget))
	if err != nil {
		t.Fatal(err)
	}
	if !pair.MeasuredCoverage {
		t.Fatalf("repair control requires measured coverage: %+v", pair.Holds)
	}
	before, after := h.req.CaptureRefs[from], h.req.CaptureRefs[to]
	assertion := verificationAssertion{AssertionID: "assertion", Expectation: "reject", Harness: "fixture", Test: "control",
		BeforeResult: "unprotected", AfterResult: "protected", Discriminating: true}
	contract := verificationWork{WorkID: work.WorkID}
	callers := []string{work.EntryID, otherCaller}
	var behaviorRefs []string
	for i, caller := range callers {
		contract.Callers = append(contract.Callers, verificationCaller{Caller: caller, Assertions: []verificationAssertion{assertion}})
		if i >= behavior {
			continue
		}
		ref := "behavior-" + before[:1] + after[:1] + "-" + caller
		h.proofs.behaviors[behaviorKey{work.WorkID, caller, assertion.AssertionID, before, after}] = verificationBehavior{
			Ref: ref, Expectation: assertion.Expectation, Harness: assertion.Harness, Test: assertion.Test,
			Before: verificationExecution{CaptureRef: before, Revision: *h.captures[from].pin.Revision, Tree: *h.captures[from].pin.Tree, Result: "unprotected", ExpectedResult: "unprotected", Executions: 1},
			After:  verificationExecution{CaptureRef: after, Revision: *h.captures[to].pin.Revision, Tree: *h.captures[to].pin.Tree, Result: "protected", ExpectedResult: "protected", Executions: 1},
		}
		behaviorRefs = append(behaviorRefs, ref)
		if i < accepts {
			h.proofs.dispositions[dispositionKey{"accept_repair", work.WorkID, caller, pair.ComparisonID, before, after}] =
				verificationDisposition{Ref: "accept-" + caller, BehaviorRefs: []string{ref}}
		}
	}
	slices.Sort(callers)
	slices.Sort(behaviorRefs)
	slices.SortFunc(contract.Callers, func(a, b verificationCaller) int { return strings.Compare(a.Caller, b.Caller) })
	h.steps[0].Work = []verificationWork{contract}
	if removal && len(behaviorRefs) == len(callers) {
		h.proofs.dispositions[dispositionKey{"remove", work.WorkID, "", pair.ComparisonID, before, after}] =
			verificationDisposition{Ref: "reviewed-removal", BehaviorRefs: behaviorRefs, ContinuedCallers: callers, OriginFindingID: work.FindingID}
	}
}

func matrixAudit(t *testing.T, dir, phase, run, capture string, pin Pins, wrongTree bool, open []string) string {
	t.Helper()
	tree := *pin.Tree
	if wrongTree {
		tree = strings.Repeat("f", len(tree))
	}
	scopes := []string{"all_dependencies", "production"}
	artifact := proofTestArtifact(t, dir, []byte(run+" retained audit result\n"))
	audit := proofTestRecord(t, dir, verificationAuditResult{
		Kind: "audit_result", RunID: run, CaptureRef: capture, RepositoryID: *pin.RepositoryID,
		Revision: *pin.Revision, Tree: tree, Scopes: scopes, OpenWorkIDs: open, ResultSHA256: artifact,
	})
	const reviewer = "independent-audit-reviewer"
	acceptance := proofTestRecord(t, dir, verificationAuditAcceptance{
		Kind: "audit_acceptance", AuditSHA256: audit, CaptureRef: capture, Phase: phase, Reviewer: reviewer,
	})
	return proofTestRecord(t, dir, verificationDependency{
		Kind: "dependency", Phase: phase, RepositoryID: *pin.RepositoryID, CaptureRef: capture,
		Revision: *pin.Revision, Tree: tree, AuditSHA256: audit, AcceptanceSHA256: acceptance,
		Reviewer: reviewer, Scopes: scopes, OpenWorkIDs: open,
	})
}

func movedSplitFixture(t *testing.T, mode, inventory, initialRightAction string, moves int, removal, missingProof bool) (*verificationChain, Item, string) {
	t.Helper()
	h, a, unaffected, left, right, _, _ := verificationChronology(t, false)
	h.req.Mode = mode
	if mode == "batch" {
		h.req.WorkIDs = []string{unaffected.WorkID}
	}
	unaffected.Action, unaffected.Status = "preserve", "protected"
	h.work[1].original, h.byFinding[0][unaffected.FindingID] = unaffected, unaffected
	h.work[1].history.Observations[0].State = "protected"
	left.Action, left.Status = a.Action, a.Status
	originalRightCaller := right.EntryID
	finalIndex := moves + 2
	h.req.CaptureRefs = make([]string, finalIndex+1)
	for n := range h.req.CaptureRefs {
		h.req.CaptureRefs[n] = string(rune('A' + n))
	}
	h.captures = append(h.captures[:1], make([]boundCapture, finalIndex)...)
	h.steps = make([]verificationObjective, finalIndex+1)
	h.byFinding = append(h.byFinding[:1], make([]map[string]Item, finalIndex)...)
	assertion := h.work[0].contract.Callers[0].Assertions[0]
	alias := "entry-renamed-" + h.req.CaptureRefs[finalIndex-1]
	inventoried := originalRightCaller
	if inventory == "substituted" {
		inventoried = alias
	}
	if inventory != "missing" {
		h.work[0].contract.Callers = append(h.work[0].contract.Callers, verificationCaller{Caller: inventoried, Assertions: []verificationAssertion{assertion}})
	}
	addProofs := func() {
		end, previous := h.req.CaptureRefs[finalIndex], h.req.CaptureRefs[finalIndex-1]
		proof := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}]
		var refs, entries []string
		for _, caller := range h.work[0].contract.Callers {
			record := proof
			record.After.CaptureRef, record.Ref = end, "group-"+caller.Caller
			h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion.AssertionID, "A", end}] = record
			h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, caller.Caller, "A" + end, "A", end}] =
				verificationDisposition{Ref: "accepted-" + caller.Caller, BehaviorRefs: []string{record.Ref}}
			refs, entries = append(refs, record.Ref), append(entries, caller.Caller)
			if !removal && !(missingProof && caller.Caller != a.EntryID) {
				record.Before.CaptureRef, record.Ref = previous, "adjacent-"+caller.Caller
				h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion.AssertionID, previous, end}] = record
			}
		}
		if removal {
			h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "A" + end, "A", end}] =
				verificationDisposition{Ref: "reviewed-removal", BehaviorRefs: refs, OriginFindingID: a.FindingID, ContinuedCallers: entries}
		}
	}
	addProofs()
	for n := 1; n <= finalIndex; n++ {
		now, previousRef := h.req.CaptureRefs[n], h.req.CaptureRefs[n-1]
		previousLeft, previousRight := left, right
		if n == 1 && initialRightAction != "" {
			right.Action = initialRightAction
			if right.Action == "investigate" {
				right.Status = "review"
			} else {
				right.Status = "not_applicable"
			}
		}
		if n > 1 && n < finalIndex {
			right.Action, right.Status = a.Action, a.Status
			right.FindingID, right.WorkID, right.EntryID = "right-"+now, "right-work-"+now, "entry-renamed-"+now
		}
		outcome := "open"
		if n == finalIndex && !removal {
			left.Action, left.Status, right.Action, right.Status = "preserve", "protected", "preserve", "protected"
			outcome = "candidate_resolved"
		}
		candidates := []Item{left, right, unaffected}
		direct := ComparisonRow{WorkID: a.WorkID, Outcome: outcome, Relation: "split", CandidateIDs: []string{left.FindingID, right.FindingID}}
		if n == 1 && right.Action == "investigate" {
			direct.Reasons = []string{"review_disposition_required"}
			h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "AB", "A", "B"}] =
				verificationDisposition{Ref: "reviewed-initial-split-branch"}
		}
		if n == 1 && right.Action == "context" {
			direct.Reasons = []string{"claim_newly_inapplicable"}
		}

		adjacent := []ComparisonRow{
			{WorkID: previousLeft.WorkID, Outcome: outcome, Relation: "matched", CandidateIDs: []string{left.FindingID}},
			{WorkID: previousRight.WorkID, Outcome: outcome, Relation: "moved", CandidateIDs: []string{right.FindingID}},
		}
		if n == finalIndex && removal {
			candidates = []Item{unaffected}
			direct = ComparisonRow{WorkID: a.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}}
			adjacent = []ComparisonRow{
				{WorkID: previousLeft.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}},
				{WorkID: previousRight.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}},
			}
		}
		h.captures[n].items, h.byFinding[n] = candidates, map[string]Item{}
		for _, item := range candidates {
			h.byFinding[n][item.FindingID] = item
		}
		unchanged := ComparisonRow{WorkID: unaffected.WorkID, Outcome: "unchanged", Relation: "matched", CandidateIDs: []string{unaffected.FindingID}}
		base := testHistoryComparison("A"+now, []ComparisonRow{direct, unchanged}, candidates...)
		base.MeasuredCoverage = true
		h.computed[verificationPairKey{0, n}] = base
		step := base
		if n > 1 {
			step = testHistoryComparison(previousRef+now, append(adjacent, unchanged), candidates...)
		}
		runOutcomeHistory(t, h, step, n)
	}
	return h, a, originalRightCaller
}

type nonActionableSplitCase struct {
	name, action, wantHold                string
	move, continued, substitute           bool
	noProof, noReview, noOldReview        bool
	equal, discriminate                   bool
	preserved, interrupted                bool
	retire, sustain                       bool
	converge, partial, noProtectionReview bool
	siblingProtected, narrow              bool
}

func nonActionableSplitFixture(t *testing.T, mode string, tc nonActionableSplitCase) (*verificationChain, Item, string) {
	t.Helper()
	h, a, unaffected, left, right, _, _ := verificationChronology(t, false)
	h.req.Mode = mode
	if mode == "batch" {
		h.req.WorkIDs = []string{unaffected.WorkID}
	}
	unaffected.Action, unaffected.Status = "preserve", "protected"
	h.work[1].original, h.byFinding[0][unaffected.FindingID] = unaffected, unaffected
	h.work[1].history.Observations[0].State = "protected"
	left.Action, left.Status = a.Action, a.Status
	caller := right.EntryID
	setAction := func(item Item, action string) Item {
		item.Action = action
		item.Status = map[string]string{"repair": "confirmed", "preserve": "protected", "context": "not_applicable", "investigate": "review"}[action]
		return item
	}
	firstRight := setAction(right, tc.action)
	if tc.converge {
		left = setAction(left, tc.action)
	}
	captures := [][]Item{{a, unaffected}, {left, firstRight, unaffected}}
	if tc.preserved {
		captures[1][0], captures[1][1] = setAction(left, "preserve"), setAction(right, "preserve")
		left.Action, left.Status, firstRight = "preserve", "protected", setAction(right, "investigate")
	}
	if tc.interrupted {
		captures[1][1] = setAction(right, "repair")
	}
	rename := func(item Item) Item {
		item.FindingID, item.WorkID, item.EntryID = "right-moved", "right-work-moved", "entry-renamed-right"
		return item
	}
	if tc.continued || tc.preserved || tc.interrupted {
		if tc.continued && tc.move {
			firstRight = rename(firstRight)
		}
		captures = append(captures, []Item{left, firstRight, unaffected})
	}
	if tc.move && !tc.continued {
		firstRight = rename(firstRight)
	}
	if tc.siblingProtected {
		captures[1][0] = setAction(left, "preserve")
	}
	protected := len(captures)
	if tc.converge {
		captures = append(captures, []Item{setAction(left, "preserve"), unaffected})
	} else {
		captures = append(captures, []Item{setAction(left, "preserve"), setAction(firstRight, "preserve"), unaffected})
	}
	if tc.sustain {
		captures = append(captures, captures[protected])
	}
	if tc.retire {
		captures = append(captures, []Item{unaffected})
	}
	last := len(captures) - 1
	h.req.CaptureRefs = make([]string, len(captures))
	h.steps = make([]verificationObjective, len(captures))
	h.captures = make([]boundCapture, len(captures))
	h.byFinding = make([]map[string]Item, len(captures))
	for n := range captures {
		h.req.CaptureRefs[n] = string(rune('A' + n))
		h.captures[n].items, h.byFinding[n] = captures[n], map[string]Item{}
		for _, item := range captures[n] {
			h.byFinding[n][item.FindingID] = item
		}
	}
	original := h.work[0].contract.Callers[0]
	member := verificationCaller{Caller: caller, Assertions: slices.Clone(original.Assertions)}
	if tc.substitute {
		member.Caller = firstRight.EntryID
	}
	if tc.equal {
		member.Assertions[0].BeforeResult = member.Assertions[0].AfterResult
		member.Assertions[0].Discriminating = tc.discriminate
	}
	h.work[0].contract.Callers = append(h.work[0].contract.Callers, member)
	template := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, original.Assertions[0].AssertionID, "A", "B"}]
	saveProof := func(left, right int, caller verificationCaller, retained bool) string {
		refs := h.req.CaptureRefs
		assertion := caller.Assertions[0]
		record := template
		record.Before.CaptureRef, record.After.CaptureRef = refs[left], refs[right]
		record.Before.Result, record.Before.ExpectedResult = assertion.BeforeResult, assertion.BeforeResult
		if retained {
			record.Before.Result, record.Before.ExpectedResult = assertion.AfterResult, assertion.AfterResult
		}
		record.Ref = refs[left] + refs[right] + "-" + caller.Caller
		h.proofs.behaviors[behaviorKey{a.WorkID, caller.Caller, assertion.AssertionID, refs[left], refs[right]}] = record
		return record.Ref
	}
	for n := 1; n <= last; n++ {
		now := h.req.CaptureRefs[n]
		if n == protected || n == last || tc.preserved && n == 1 {
			var refs []string
			for _, member := range h.work[0].contract.Callers {
				ref := saveProof(0, n, member, false)
				refs = append(refs, ref)
				h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, member.Caller, "A" + now, "A", now}] =
					verificationDisposition{Ref: "accepted-" + ref, BehaviorRefs: []string{ref}}
			}
			if tc.retire && n == last {
				h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "A" + now, "A", now}] =
					verificationDisposition{Ref: "reviewed-removal", BehaviorRefs: refs, OriginFindingID: a.FindingID, ContinuedCallers: []string{original.Caller, member.Caller}}
			}
		}
		if n == protected {
			if tc.preserved {
				for _, member := range h.work[0].contract.Callers {
					saveProof(1, n, member, true)
				}
			} else {
				if !tc.siblingProtected {
					saveProof(n-1, n, original, false)
				}
				if !tc.noProof {
					saveProof(n-1, n, member, false)
				}
			}
		}
		if (n == 1 && !tc.noOldReview || n != 1 && !tc.noReview) && (!tc.noProtectionReview || n != protected) &&
			(slices.ContainsFunc(captures[n], func(item Item) bool { return item.Action == "investigate" }) ||
				slices.ContainsFunc(captures[n-1], func(item Item) bool { return item.Action == "investigate" }) ||
				tc.noProtectionReview && n == last) {
			h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "A" + now, "A", now}] =
				verificationDisposition{Ref: "reviewed-" + now}
		}
		for prior := 0; prior < n; prior++ {
			rows := []ComparisonRow{{WorkID: unaffected.WorkID, Outcome: "unchanged", Relation: "matched", CandidateIDs: []string{unaffected.FindingID}}}
			leftSide, rightSide := captures[prior][:len(captures[prior])-1], captures[n][:len(captures[n])-1]
			for i, before := range leftSide {
				row := ComparisonRow{WorkID: before.WorkID, Outcome: "unchanged", Relation: "matched"}
				switch {
				case len(rightSide) == 0:
					row.Outcome, row.Relation, row.Reasons = "held", "missing", []string{"claim_missing"}
				case prior == 0:
					if len(rightSide) > 1 {
						row.Relation = "split"
					}
					for _, after := range rightSide {
						outcome, reasons := successorOutcome(before, after, nil)
						row.CandidateIDs = append(row.CandidateIDs, after.FindingID)
						row.Reasons = append(row.Reasons, reasons...)
						row.Successors = append(row.Successors, Successor{FindingID: after.FindingID, Outcome: outcome, Reasons: reasons})
						if outcomeRank(outcome) > outcomeRank(row.Outcome) {
							row.Outcome = outcome
						}
					}
				case len(rightSide) == 1 && len(leftSide) == 2:
					if tc.partial && i == 1 {
						row.Outcome, row.Relation, row.Reasons = "held", "missing", []string{"claim_missing"}
					} else {
						after := rightSide[0]
						row.Outcome, row.Reasons = successorOutcome(before, after, nil)
						row.CandidateIDs = []string{after.FindingID}
						if !tc.partial {
							row.Relation = "merged"
						}
					}
				default:
					after := rightSide[i]
					row.Outcome, row.Reasons = successorOutcome(before, after, nil)
					row.CandidateIDs = []string{after.FindingID}
					if before.FindingID != after.FindingID {
						row.Relation = "moved"
					}
				}
				rows = append(rows, row)
			}
			pair := testHistoryComparison(h.req.CaptureRefs[prior]+now, rows, captures[n]...)
			pair.MeasuredCoverage = true
			h.computed[verificationPairKey{prior, n}] = pair
		}
		step := h.computed[verificationPairKey{n - 1, n}]
		if tc.narrow && n == protected {
			step.MeasuredCoverage = false
			h.adjacent, h.final = step, step
			if err := h.step(n, step); err != nil {
				t.Fatal(err)
			}
		} else {
			runOutcomeHistory(t, h, step, n)
		}
	}
	return h, a, caller
}

type investigationLineageCase struct {
	name, ending                        string
	early, current, late, moved, linked bool
}

func investigationLineageFixture(t *testing.T, mode string, tc investigationLineageCase) (*verificationChain, string, string) {
	t.Helper()
	h, a, unaffected, reviewItem, _, protected, _ := verificationChronology(t, false)
	h.req.Mode = mode
	switch mode {
	case "batch":
		h.req.WorkIDs = []string{unaffected.WorkID}
	case "selected_batch":
		h.req.Mode, h.req.WorkIDs = "batch", []string{a.WorkID}
	}
	unaffected.Action, unaffected.Status = "preserve", "protected"
	h.work[1].original, h.byFinding[0][unaffected.FindingID] = unaffected, unaffected
	h.work[1].history.Observations[0].State = "protected"
	reviewItem.Action, reviewItem.Status = "investigate", "review"
	if tc.moved {
		reviewItem.EntryID = "renamed-review-caller"
	}
	protected.Action, protected.Status = "preserve", "protected"
	third := []Item{protected, unaffected}
	if tc.ending == "open" || tc.ending == "residual" {
		protected.Action, protected.Status = a.Action, a.Status
		third[0] = protected
	}
	stages := [][]Item{{a, unaffected}, {reviewItem, unaffected}, third}
	if tc.ending == "sustain" || tc.ending == "retire" {
		fourth := slices.Clone(third)
		if tc.ending == "retire" {
			fourth = []Item{unaffected}
		}
		stages = append(stages, fourth)
	}
	h.req.CaptureRefs = make([]string, len(stages))
	h.steps = make([]verificationObjective, len(stages))
	h.captures = make([]boundCapture, len(stages))
	h.byFinding = make([]map[string]Item, len(stages))
	for n, items := range stages {
		h.req.CaptureRefs[n] = string(rune('A' + n))
		h.captures[n].items, h.byFinding[n] = items, map[string]Item{}
		for _, item := range items {
			h.byFinding[n][item.FindingID] = item
		}
	}
	if tc.linked {
		h.baseline = 2
		for n := 2; n < len(stages); n++ {
			h.steps[n].BaselineRef = "C"
		}
		h.proofs.dispositions[dispositionKey{"reconcile", a.WorkID, "", "AC", "A", "C"}] =
			verificationDisposition{Ref: "linked-reconciliation", OriginFindingID: a.FindingID,
				ReplacementFindingIDs: []string{protected.FindingID}, ContinuedCallers: []string{a.EntryID}}
		h.proofs.dispositions[dispositionKey{"reconcile", unaffected.WorkID, "", "AC", "A", "C"}] =
			verificationDisposition{Ref: "linked-unaffected", OriginFindingID: unaffected.FindingID,
				ReplacementFindingIDs: []string{unaffected.FindingID}}
	}
	assertion := h.work[0].contract.Callers[0].Assertions[0]
	template := h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", "B"}]
	for n := 1; n < len(stages); n++ {
		after := h.req.CaptureRefs[n]
		if []bool{tc.early, tc.current, tc.late}[n-1] {
			h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "A" + after, "A", after}] =
				verificationDisposition{Ref: "investigation-" + after}
		}
		proof := template
		proof.After.CaptureRef, proof.Ref = after, "behavior-"+after
		h.proofs.behaviors[behaviorKey{a.WorkID, a.EntryID, assertion.AssertionID, "A", after}] = proof
		h.proofs.dispositions[dispositionKey{"accept_repair", a.WorkID, a.EntryID, "A" + after, "A", after}] =
			verificationDisposition{Ref: "accept-" + after, BehaviorRefs: []string{proof.Ref}}
		if tc.ending == "retire" && n == len(stages)-1 {
			h.proofs.dispositions[dispositionKey{"remove", a.WorkID, "", "A" + after, "A", after}] =
				verificationDisposition{Ref: "reviewed-retirement", BehaviorRefs: []string{proof.Ref}, OriginFindingID: a.FindingID,
					ContinuedCallers: []string{a.EntryID}}
		}
		if tc.ending == "residual" && n == len(stages)-1 {
			h.steps[n].ReviewAt = "2026-12-13T00:00:00Z"
			h.proofs.dispositions[dispositionKey{"residual", a.WorkID, "", "A" + after, "A", after}] =
				verificationDisposition{Ref: "approved-residual", Decision: "residual", ExpiresAt: "2026-12-14T00:00:00Z"}
		}
		for i := 0; i < n; i++ {
			before := stages[i][0]
			row := ComparisonRow{WorkID: before.WorkID, Outcome: "held", Relation: "missing", Reasons: []string{"claim_missing"}}
			if len(stages[n]) > 1 {
				current := stages[n][0]
				row.Outcome, row.Reasons = successorOutcome(before, current, nil)
				row.Relation = "matched"
				if before.FindingID != current.FindingID {
					row.Relation = "moved"
				}
				row.CandidateIDs = []string{current.FindingID}
			}
			stable := ComparisonRow{WorkID: unaffected.WorkID, Outcome: "unchanged", Relation: "matched", CandidateIDs: []string{unaffected.FindingID}}
			pair := testHistoryComparison(h.req.CaptureRefs[i]+after, []ComparisonRow{row, stable}, stages[n]...)
			pair.MeasuredCoverage = true
			h.computed[verificationPairKey{i, n}] = pair
		}
		runOutcomeHistory(t, h, h.computed[verificationPairKey{n - 1, n}], n)
		if err := h.record(n); err != nil {
			t.Fatal(err)
		}
	}
	return h, a.WorkID, unaffected.WorkID
}

func TestVerificationInvestigationRemainsOwnedByOriginalComparison(t *testing.T) {
	for _, mode := range []string{"final", "change", "batch", "selected_batch"} {
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []investigationLineageCase{
				{name: "later disposition cannot clear early Review", current: true},
				{name: "missing current Review", early: true},
				{name: "both owning Review dispositions qualify", early: true, current: true},
				{name: "moved Review remains outstanding", current: true, moved: true},
				{name: "moved and independently reviewed", early: true, current: true, moved: true},
				{name: "unrelated late disposition cannot clear protection-time Review", ending: "sustain", early: true, late: true},
				{name: "earlier independent reviews allow later protection", ending: "sustain", early: true, current: true},
				{name: "reviewed retirement keeps earlier Review outstanding", ending: "retire", current: true, late: true},
				{name: "independently reviewed removal can qualify", ending: "retire", early: true, current: true},
				{name: "resumed action keeps earlier Review without soliciting later approval", ending: "open", current: true},
				{name: "residual leaves earlier Review open", ending: "residual", current: true},
				{name: "linked baseline cannot replace early Review", ending: "sustain", current: true, late: true, linked: true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					h, workID, unaffectedID := investigationLineageFixture(t, mode, tc)
					if err := h.finish(h.transitionHolds, nil); err != nil {
						t.Fatal(err)
					}
					index := slices.IndexFunc(h.result.History, func(history WorkHistory) bool { return history.WorkID == workID })
					row := h.result.History[index]
					latest := row.Observations[len(row.Observations)-1]
					missing := !tc.early || !tc.current
					state := "accepted"
					switch {
					case tc.ending == "open", tc.ending == "residual":
						state = tc.ending
					case missing:
						state = "held"
					}
					if latest.State != state || (h.result.Source.State == "held") != missing ||
						slices.Contains(h.result.Investigations, workID) != missing ||
						slices.Contains(h.result.Investigations, unaffectedID) ||
						(h.result.RepairsAccepted == 1) != !missing ||
						slices.Contains(latest.Holds, Hold{workID, "investigation_review_required"}) != missing ||
						slices.Contains(h.result.Debt, workID) ||
						len(h.transitionHolds) != 0 {
						t.Fatalf("investigation lost or credited (want %s, missing=%t): observation=%+v readiness=%+v investigations=%v accepted=%d",
							state, missing, latest, h.result.Source, h.result.Investigations, h.result.RepairsAccepted)
					}
					if tc.ending != "" && slices.Contains(latest.DispositionRefs, "investigation-"+latest.CaptureRef) {
						t.Fatalf("a carried hold requested a disposition on an unrelated comparison: %+v", latest)
					}
					if slices.Contains(row.Observations[1].DispositionRefs, "investigation-B") != tc.early ||
						tc.ending == "" && slices.Contains(latest.DispositionRefs, "investigation-C") != tc.current {
						t.Fatalf("a legitimate owning investigation was lost: %+v", row.Observations)
					}
				})
			}
		})
	}
}

func TestVerificationLaterReviewLeavesEarlierRecordUnchanged(t *testing.T) {
	without, _, _ := investigationLineageFixture(t, "final", investigationLineageCase{})
	with, _, _ := investigationLineageFixture(t, "final", investigationLineageCase{current: true})
	if without.result.HistoryRecords[0] != with.result.HistoryRecords[0] {
		t.Fatal("review of the later comparison changed the earlier retained record")
	}
}

func TestVerificationUnselectedPreExistingReviewRetainsBatchScope(t *testing.T) {
	for _, approved := range []bool{false, true} {
		h, a, selected, b, _, _, _ := verificationChronology(t, false)
		a.Action, a.Status, b.Action, b.Status = "investigate", "review", "investigate", "review"
		selected.Action, selected.Status = "preserve", "protected"
		h.work[0].original, h.byFinding[0][a.FindingID] = a, a
		h.work[1].original, h.byFinding[0][selected.FindingID] = selected, selected
		h.work[0].history.Observations[0].State = "held"
		h.work[1].history.Observations[0].State = "protected"
		if h.work[0].unresolvedInvestigation {
			t.Fatal("first-seen Review created a permanent obligation before a comparison")
		}
		h.req.Mode, h.req.WorkIDs = "batch", []string{selected.WorkID}
		h.byFinding[1][b.FindingID], h.byFinding[1][selected.FindingID] = b, selected
		h.captures[1].items = []Item{b, selected}
		if approved {
			h.proofs.dispositions[dispositionKey{"investigation", a.WorkID, "", "ab", "A", "B"}] =
				verificationDisposition{Ref: "investigation-B"}
		}
		pair := testHistoryComparison("ab", []ComparisonRow{
			{WorkID: a.WorkID, Outcome: "held", Relation: "matched", CandidateIDs: []string{b.FindingID}, Reasons: []string{"review_disposition_required"}},
			{WorkID: selected.WorkID, Outcome: "unchanged", Relation: "matched", CandidateIDs: []string{selected.FindingID}},
		}, b, selected)
		runOutcomeHistory(t, h, pair, 1)
		if err := h.finish(nil, nil); err != nil {
			t.Fatal(err)
		}
		if h.result.Source.State != "ready_for_review" || slices.Contains(h.result.Investigations, a.WorkID) == approved ||
			slices.Contains(h.result.Debt, a.WorkID) == approved || h.work[0].unresolvedInvestigation == approved {
			t.Fatalf("pre-existing Review changed unrelated batch readiness or inventory: %+v", h.result)
		}
	}
}
