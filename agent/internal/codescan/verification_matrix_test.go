package codescan

import (
	"slices"
	"testing"
)

func TestScanChangeGate(t *testing.T) {
	for _, tc := range []struct {
		name, state, hold string
		prepare           func(*boundCapture, *boundCapture)
		newCount          int
	}{
		{name: "affirmative checked zero", state: "no_findings_in_scope"},
		{name: "narrow zero", state: "held", hold: "complete_comparable_scope_required",
			prepare: func(_, after *boundCapture) { after.manifest.Scope.Applied.EntryKind = nonempty("grpc") }},
		{name: "unmeasured zero", state: "held", hold: "complete_comparable_scope_required",
			prepare: func(before, after *boundCapture) {
				before.manifest.Coverage.Rows, after.manifest.Coverage.Rows = nil, nil
			}},
		{name: "zero to new", state: "held", hold: "repair_and_rescan", newCount: 1,
			prepare: func(_, after *boundCapture) {
				*after = comparisonInventoryCapture(inventoryItem("new", "confirmed_vulnerability", "repair"))
			}},
		{name: "same tree evaluator drift", state: "held", hold: "complete_comparable_scope_required",
			prepare: func(_, after *boundCapture) { after.manifest.Producer.BuildRevision = nonempty("new-build") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := comparisonInventoryCapture(), comparisonInventoryCapture()
			if tc.prepare != nil {
				tc.prepare(&before, &after)
			}
			h := matrixChain("change", before, after)
			runMatrixChain(t, h, nil)
			if h.result.Source.State != tc.state || len(h.result.New) != tc.newCount ||
				tc.hold != "" && !hasComparisonCoverageHold(h.result.Source.Reasons, tc.hold) {
				t.Fatalf("source=%+v new=%v", h.result.Source, h.result.New)
			}
		})
	}
	for _, name := range []string{"unchanged debt", "exchanged debt", "protected loss"} {
		t.Run(name, func(t *testing.T) {
			before, after := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
			wantDebt, wantNew, wantRegressions, state := 2, 0, 0, "ready_for_review"
			switch name {
			case "exchanged debt":
				// Different retained caller identities with equal inventory counts.
				before.items, after.items = before.items[:1], after.items[1:]
				wantDebt, wantNew, state = 0, 1, "held"
			case "protected loss":
				before.items[0].Status, before.items[0].Action = "protected_for_claim", "preserve"
				wantDebt, wantRegressions, state = 1, 1, "held"
			}
			h := matrixChain("change", before, after)
			runMatrixChain(t, h, nil)
			if h.result.Source.State != state || len(h.result.Debt) != wantDebt || len(h.result.New) != wantNew ||
				len(h.result.Regressed) != wantRegressions || !h.final.MeasuredCoverage {
				t.Fatalf("source=%+v debt=%v new=%v regressed=%v measured=%t", h.result.Source, h.result.Debt,
					h.result.New, h.result.Regressed, h.final.MeasuredCoverage)
			}
		})
	}
}

func TestScanRepairRescan(t *testing.T) {
	for _, tc := range []struct {
		name, middle, last string
		removal            bool
		behavior, accepts  int
	}{
		{"restoration with omitted caller", "held", "open", false, 1, 1},
		{"restoration awaiting independent acceptance", "ready_for_review", "open", false, 2, 0},
		{"accepted restoration returns", "accepted", "regressed", false, 2, 2},
		{"mere disappearance", "held", "open", true, 0, 0},
		{"reviewed removal awaiting acceptance", "ready_for_review", "open", true, 2, 0},
		{"reviewed removal with partial acceptance", "ready_for_review", "open", true, 2, 1},
		{"independently accepted removal returns", "accepted", "regressed", true, 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b, c := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
			work := a.items[0]
			if tc.removal {
				b.items = b.items[1:]
			} else {
				b.items[0].Status, b.items[0].Action = "protected_for_claim", "preserve"
			}
			h := matrixChain("final", a, b, c)
			addMatrixBehavior(t, h, work, a.items[1].EntryID, tc.behavior, tc.accepts, tc.removal)
			runMatrixChain(t, h, nil)
			index := slices.IndexFunc(h.result.History, func(row WorkHistory) bool { return row.WorkID == work.WorkID })
			if index == -1 {
				t.Fatalf("original work %s disappeared", work.WorkID)
			}
			row := h.result.History[index]
			if len(row.Observations) != 3 {
				t.Fatalf("want three observations, got %d", len(row.Observations))
			}
			middle := row.Observations[1]
			if middle.State != tc.middle || row.State != tc.last ||
				slices.Contains(h.result.Regressed, work.WorkID) != (tc.last == "regressed") {
				t.Fatalf("middle=%s (%v), final=%s, regressed=%v", middle.State, middle.Holds, row.State, h.result.Regressed)
			}
			if tc.behavior == 1 && !slices.Contains(middle.Holds, Hold{a.items[1].EntryID, "behavior_assertions_required"}) {
				t.Fatalf("omitted caller lost its independent behavior obligation: %v", middle.Holds)
			}
		})
	}
}

func TestScanDependencyFirst(t *testing.T) {
	for _, tc := range []struct {
		name, wantHold                       string
		integrated, final, wrongTree, replay bool
	}{
		{name: "source ready before integrated handoff", wantHold: "integrated_dependency_handoff_required"},
		{name: "integrated before fresh final", integrated: true, wantHold: "final_dependency_proof_required"},
		{name: "wrong final tree", integrated: true, final: true, wrongTree: true, wantHold: "final_dependency_proof_required"},
		{name: "replayed audit", integrated: true, final: true, replay: true, wantHold: "fresh_dependency_execution_required"},
		{name: "both independently accepted executions", integrated: true, final: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := matrixChain("final", comparisonInventoryCapture(), comparisonInventoryCapture())
			h.result.Workflow, h.objective.Workflow, h.objective.RepositoryID = "combined", "combined", "matrix"
			dir := t.TempDir()
			var refs []string
			if tc.integrated {
				refs = append(refs, matrixAudit(t, dir, "integrated", "audit-first", h.req.CaptureRefs[0], h.captures[0].pin, false, []string{"dependency-a"}))
			}
			if tc.final {
				run := "audit-final"
				if tc.replay {
					run = "audit-first"
				}
				refs = append(refs, matrixAudit(t, dir, "final", run, h.req.CaptureRefs[1], h.captures[1].pin, tc.wrongTree, []string{}))
			}
			catalog, err := openVerificationCatalog(dir, new(budget))
			if err != nil {
				t.Fatal(err)
			}
			defer catalog.Close()
			dep, err := verifyDependency(catalog, refs, h.objective, h.req.Mode, h.req.CaptureRefs[0], h.req.CaptureRefs[1],
				h.captures[0].pin, h.captures[1].pin)
			if err != nil {
				t.Fatal(err)
			}
			runMatrixChain(t, h, dep.Holds)
			if h.result.Source.State != "no_findings_in_scope" {
				t.Fatalf("source coverage was lost: %+v", h.result.Source)
			}
			if tc.wantHold == "" {
				if h.result.Combined.State != "no_findings_in_scope" || len(dep.Refs) != 2 ||
					!slices.Equal(dep.BaselineOpenWorkIDs, []string{"dependency-a"}) || len(dep.OpenWorkIDs) != 0 {
					t.Fatalf("combined=%+v audit=%+v", h.result.Combined, dep)
				}
			} else if h.result.Combined.State != "held" || !hasComparisonCoverageHold(h.result.Combined.Reasons, tc.wantHold) {
				t.Fatalf("combined=%+v audit=%+v", h.result.Combined, dep)
			}
		})
	}
}

func TestScanRepairRescanNewlyActionableOrigin(t *testing.T) {
	for _, status := range []struct{ action, status string }{
		{"context", "not_applicable"}, {"preserve", "protected_for_claim"}, {"investigate", "review"},
	} {
		t.Run(status.action, func(t *testing.T) {
			for _, tc := range []struct {
				name, finalAction, finalStatus, state string
				proofFrom, proofTo                    int
				residual                              bool
			}{
				{name: "no proof", finalAction: "preserve", finalStatus: "protected_for_claim", state: "held", proofFrom: -1},
				{name: "wrong before run", finalAction: "preserve", finalStatus: "protected_for_claim", state: "held", proofFrom: 0, proofTo: 2},
				{name: "actionable before run", finalAction: "preserve", finalStatus: "protected_for_claim", state: "accepted", proofFrom: 1, proofTo: 2},
				{name: "no compatible control", finalAction: "context", finalStatus: "not_applicable", state: "held", proofFrom: -1},
				{name: "prior residual keeps the actionable anchor", finalAction: "preserve", finalStatus: "protected_for_claim", state: "accepted", proofFrom: 1, proofTo: 2, residual: true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					a, b, c := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
					a.items[0].Action, a.items[0].Status = status.action, status.status
					c.items[0].Action, c.items[0].Status = tc.finalAction, tc.finalStatus
					work, secondCaller := a.items[0], a.items[1].EntryID
					a.items, b.items, c.items = a.items[:1], b.items[:1], c.items[:1]
					h := matrixChain("final", a, b, c)
					if tc.proofFrom >= 0 {
						addMatrixBehaviorBetween(t, h, work, secondCaller, 2, 2, false, tc.proofFrom, tc.proofTo)
					}
					for n := 1; n < len(h.captures); n++ {
						if status.action == "investigate" || n == 1 && tc.residual {
							pair, err := compareBound(verificationPair(h.req.Captures[0], h.req.Captures[n]), h.captures[0], h.captures[n], new(budget))
							if err != nil {
								t.Fatal(err)
							}
							if status.action == "investigate" {
								h.proofs.dispositions[dispositionKey{"investigation", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[n]}] = verificationDisposition{Ref: "investigation"}
							}
							if n == 1 && tc.residual {
								h.steps[n].ReviewAt = "2026-12-13T00:00:00Z"
								h.proofs.dispositions[dispositionKey{"residual", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[n]}] = verificationDisposition{
									Ref: "accepted-residual", Decision: "residual", ExpiresAt: "2026-12-14T00:00:00Z",
								}
							}
						}
					}
					runMatrixChain(t, h, nil)
					index := slices.IndexFunc(h.result.History, func(row WorkHistory) bool { return row.WorkID == work.WorkID })
					if index < 0 {
						t.Fatalf("original work missing %s", work.WorkID)
					}
					row := h.result.History[index]
					middle, latest := row.Observations[1], row.Observations[2]
					wantReadiness := "held"
					if tc.state == "accepted" {
						wantReadiness = "ready_for_review"
					}
					if row.State != tc.state || h.result.Source.State != wantReadiness ||
						!tc.residual && !oneOf(middle.State, "open", "regressed") ||
						tc.residual && (middle.State != "residual" || len(middle.Residuals) != 1) {
						t.Fatalf("want %s and %s, observed %s (%v), middle=%s, readiness=%+v", tc.state, wantReadiness,
							row.State, latest.Holds, middle.State, h.result.Source)
					}
					if tc.state == "held" && tc.finalAction == "preserve" && len(latest.BehaviorRefs) != 0 {
						t.Fatalf("unbound behavior proof qualified: %v", latest.BehaviorRefs)
					}
				})
			}
		})
	}
}

func TestScanReviewSuccessorKeepsControlObligation(t *testing.T) {
	for _, mode := range []string{"final", "change"} {
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []struct{ name, action, status, state string }{
				{"repair", "repair", "confirmed_vulnerability", "held"},
				{"preserve", "preserve", "protected_for_claim", "held"},
				{"investigate", "investigate", "review", "investigated"},
				{"context", "context", "not_applicable", "investigated"},
				{"unchanged protection", "preserve", "protected_for_claim", "protected"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					a, b := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
					a.items, b.items = a.items[:1], b.items[:1]
					a.items[0].Action, a.items[0].Status = tc.action, tc.status
					b.items[0].Action, b.items[0].Status = "investigate", "review"
					if tc.state == "protected" {
						b.items[0].Action, b.items[0].Status = tc.action, tc.status
					}
					work := a.items[0]
					h := matrixChain(mode, a, b)
					pair, err := compareBound(verificationPair(h.req.Captures[0], h.req.Captures[1]), h.captures[0], h.captures[1], new(budget))
					if err != nil {
						t.Fatal(err)
					}
					h.proofs.dispositions[dispositionKey{"investigation", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[1]}] =
						verificationDisposition{Ref: "reviewed"}
					runMatrixChain(t, h, nil)
					if len(h.result.History) != 1 || !h.final.MeasuredCoverage {
						t.Fatalf("expected one fully compared original: %+v", h.result.History)
					}
					row := h.result.History[0]
					obs := row.Observations[1]
					var dispositions []string
					if tc.state != "protected" {
						dispositions = []string{"reviewed"}
					}
					if !slices.Equal(obs.DispositionRefs, dispositions) || len(h.result.Investigations) != 0 ||
						len(h.result.Regressed) != 0 || h.result.RepairsAccepted != 0 {
						t.Fatalf("investigation or control state was misreported: %+v", h.result)
					}
					if row.State != tc.state || (h.result.Source.State == "held") != (tc.state == "held") ||
						tc.state == "held" && !slices.Contains(obs.Holds, Hold{work.WorkID, "claim_outcome_uncertain"}) {
						t.Fatalf("reviewed successor should be %s, got %s with source %+v", tc.state, row.State, h.result.Source)
					}
				})
			}
		})
	}
}

func TestScanAcquiredProtectionObligation(t *testing.T) {
	for _, tc := range []struct {
		name, mode, origin, last, state string
		accepted, selectOther, repeated bool
	}{
		{"context acquired protection then reviewed", "final", "context", "investigate", "held", false, false, false},
		{"change acquired protection then reviewed", "change", "context", "investigate", "held", false, false, false},
		{"Review acquired protection then repeatedly reviewed", "final", "investigate", "investigate", "held", false, false, true},
		{"Review acquired protection retained", "final", "investigate", "preserve", "protected", false, false, false},
		{"repair awaiting acceptance then reviewed outside selection", "batch", "repair", "investigate", "held", false, true, false},
		{"accepted repair then reviewed outside selection", "batch", "repair", "investigate", "held", true, true, false},
		{"accepted repair renewed after Review outside selection", "batch", "repair", "review_then_actionable", "open", true, true, false},
		{"acquired protection returns to context", "change", "context", "context", "held", false, false, true},
		{"acquired protection disappears outside selection", "batch", "context", "missing", "held", false, true, false},
		{"acquired protection observed with narrow coverage", "batch", "context", "narrow", "held", false, true, false},
		{"unchanged acquired protection", "change", "context", "preserve", "protected", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, work := acquiredProtectionMatrix(t, tc.mode, tc.origin, tc.last, tc.accepted, tc.selectOther, tc.repeated)
			runMatrixChain(t, h, nil)
			index := slices.IndexFunc(h.result.History, func(row WorkHistory) bool { return row.WorkID == work.WorkID })
			if index < 0 {
				t.Fatalf("original work missing %s", work.WorkID)
			}
			row := h.result.History[index]
			latest := row.Observations[len(row.Observations)-1]
			if row.State != tc.state || (h.result.Source.State == "held") != oneOf(tc.state, "held", "open") ||
				slices.Contains(h.result.Debt, work.WorkID) || len(h.result.Regressed) != 0 || h.result.RepairsAccepted != 0 {
				t.Fatalf("acquired protection should be %s, got %s with local %v, source %+v, debt %v and regressions %v",
					tc.state, row.State, latest.Holds, h.result.Source, h.result.Debt, h.result.Regressed)
			}
			if tc.last == "investigate" && (!slices.Equal(latest.DispositionRefs, []string{"reviewed"}) || len(h.result.Investigations) != 0) {
				t.Fatalf("independently reviewed investigation was discarded: %+v", latest)
			}
		})
	}
}

func acquiredProtectionMatrix(t *testing.T, mode, origin, last string, accepted, selectOther, repeated bool) (*verificationChain, Item) {
	t.Helper()
	a, b, c := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
	set := func(item *Item, action string) {
		item.Action = action
		item.Status = map[string]string{"context": "not_applicable", "investigate": "review", "preserve": "protected_for_claim", "repair": "confirmed_vulnerability"}[action]
	}
	set(&a.items[0], origin)
	set(&b.items[0], "preserve")
	work, other := a.items[0], a.items[1]
	if selectOther {
		set(&a.items[1], "preserve")
		set(&b.items[1], "preserve")
		set(&c.items[1], "preserve")
	} else {
		a.items, b.items, c.items = a.items[:1], b.items[:1], c.items[:1]
	}
	switch last {
	case "missing":
		c.items = c.items[1:]
	case "narrow":
		set(&c.items[0], "preserve")
		c.manifest.Coverage.Rows = nil
	case "review_then_actionable":
		set(&c.items[0], "investigate")
	default:
		set(&c.items[0], last)
	}
	captures := []boundCapture{a, b, c}
	if repeated {
		captures = append(captures, c)
	}
	if last == "review_then_actionable" {
		d := loadPortableComparisonCoverage(t, "before")
		set(&d.items[1], "preserve")
		captures = append(captures, d)
	}
	h := matrixChain(mode, captures...)
	if selectOther {
		h.req.WorkIDs = []string{other.WorkID}
	}
	if origin == "repair" {
		accepts := 0
		if accepted {
			accepts = 2
		}
		addMatrixBehavior(t, h, work, other.EntryID, 2, accepts, false)
	}
	for n := 1; n < len(captures); n++ {
		if origin != "investigate" && (last != "investigate" || n == 1) && (last != "review_then_actionable" || n != 2) {
			continue
		}
		pair, err := compareBound(verificationPair(h.req.Captures[0], h.req.Captures[n]), h.captures[0], h.captures[n], new(budget))
		if err != nil {
			t.Fatal(err)
		}
		h.proofs.dispositions[dispositionKey{"investigation", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[n]}] =
			verificationDisposition{Ref: "reviewed"}
	}
	return h, work
}

func TestScanRecoveryUsesInterveningProtection(t *testing.T) {
	for _, tc := range []struct {
		name, origin, retention string
		narrow                  bool
		want                    string
	}{
		{"earlier repair proof alone", "repair", "", false, "held"},
		{"repair expectation at protected before capture", "repair", "unprotected", false, "held"},
		{"both independently verified", "repair", "protected", false, "accepted"},
		{"context control recovered", "context", "protected", false, "ready_for_review"},
		{"retention proof following incomplete coverage", "context", "protected", true, "ready_for_review"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			last := "investigate"
			if tc.narrow {
				last = "narrow"
			}
			prior, work := acquiredProtectionMatrix(t, "final", tc.origin, last, true, false, false)
			after := loadPortableComparisonCoverage(t, "before")
			caller := after.items[1].EntryID
			after.items = after.items[:1]
			after.items[0].Action, after.items[0].Status = "preserve", "protected_for_claim"
			captures := append(prior.captures, after)
			if tc.narrow {
				captures = append(captures, after)
			}
			h := matrixChain("final", captures...)
			copy(h.steps, prior.steps)
			h.proofs = prior.proofs
			final := len(captures) - 1
			repair, accepts := 0, 0
			if tc.origin == "repair" {
				repair, accepts = 2, 2
			}
			addMatrixBehaviorBetween(t, h, work, caller, repair, accepts, false, 0, final)
			if !tc.narrow {
				pair, err := compareBound(verificationPair(h.req.Captures[0], h.req.Captures[final]), h.captures[0], h.captures[final], new(budget))
				if err != nil {
					t.Fatal(err)
				}
				h.proofs.dispositions[dispositionKey{"investigation", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[final]}] =
					verificationDisposition{Ref: "independent-investigation"}
			}
			if tc.retention != "" {
				addMatrixBehaviorBetween(t, h, work, caller, 2, 0, false, 1, final)
				for key, proof := range h.proofs.behaviors {
					if key.before == h.req.CaptureRefs[1] && key.after == h.req.CaptureRefs[final] {
						proof.Before.Result, proof.Before.ExpectedResult = tc.retention, tc.retention
						h.proofs.behaviors[key] = proof
					}
				}
			}
			runMatrixChain(t, h, nil)
			row := h.result.History[0]
			obs := row.Observations[final]
			if row.Observations[2].State != "held" || obs.State != tc.want ||
				(tc.want == "held") != (h.result.Source.State == "held") ||
				(tc.want == "accepted") != (h.result.RepairsAccepted == 1) || len(h.result.Regressed) != 0 {
				t.Fatalf("expected %s from retained control, got %+v with source %+v", tc.want, row, h.result.Source)
			}
		})
	}
}

func TestScanMeasuredProtectionLossNeedsAcceptanceOrRetention(t *testing.T) {
	for _, tc := range []struct {
		name, mode, state, unchangedCaller                 string
		accepts, baseline                                  int
		retention, retentionOnly, residual, blocked, later bool
	}{
		{name: "no acceptance", mode: "final", state: "held", blocked: true},
		{name: "partial acceptance", mode: "final", state: "held", accepts: 1, blocked: true},
		{name: "full acceptance", mode: "final", state: "accepted", accepts: 2},
		{name: "all approvals with unchanged actionable caller", mode: "final", state: "held", accepts: 2, unchangedCaller: "actionable", blocked: true},
		{name: "unrelated caller may remain unchanged", mode: "final", state: "accepted", accepts: 2, unchangedCaller: "other"},
		{name: "retention with unchanged actionable caller and approvals", mode: "final", state: "held", accepts: 2, retention: true, unchangedCaller: "actionable", blocked: true},
		{name: "accepted waiver carries forward", mode: "final", state: "accepted", accepts: 2, later: true},
		{name: "retention proof alone", mode: "final", state: "held", retention: true, retentionOnly: true, blocked: true},
		{name: "retention and partial approvals", mode: "final", state: "ready_for_review", retention: true, accepts: 1},
		{name: "retention and behavior", mode: "final", state: "ready_for_review", retention: true},
		{name: "change after full acceptance", mode: "change", state: "accepted", accepts: 2, blocked: true},
		{name: "change after valid residual", mode: "change", state: "residual", residual: true, blocked: true},
		{name: "prior objective regression", mode: "change", state: "accepted", baseline: 2, accepts: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b, c := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
			a.items[0].Action, a.items[0].Status = "preserve", "protected_for_claim"
			c.items[0].Action, c.items[0].Status = a.items[0].Action, a.items[0].Status
			work, other := a.items[0], a.items[1].EntryID
			a.items, b.items, c.items = a.items[:1], b.items[:1], c.items[:1]
			captures := []boundCapture{a, b, c}
			if tc.residual {
				captures = captures[:2]
			}
			if tc.later {
				captures = append(captures, c)
			}
			h := matrixChain(tc.mode, captures...)
			h.baseline = tc.baseline
			if tc.residual {
				pair, err := compareBound(verificationPair(h.req.Captures[0], h.req.Captures[1]), h.captures[0], h.captures[1], new(budget))
				if err != nil {
					t.Fatal(err)
				}
				h.steps[1].ReviewAt = "2026-12-13T00:00:00Z"
				h.proofs.dispositions[dispositionKey{"residual", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[1]}] =
					verificationDisposition{Ref: "reviewed-residual", Decision: "residual", ExpiresAt: "2026-12-14T00:00:00Z"}
			} else {
				behavior := 2
				if tc.retentionOnly {
					behavior = 0
				}
				addMatrixBehaviorBetween(t, h, work, other, behavior, tc.accepts, false, 1, 2)
				if tc.later {
					addMatrixBehaviorBetween(t, h, work, other, behavior, tc.accepts, false, 1, 3)
				}
				if tc.retention {
					addMatrixBehaviorBetween(t, h, work, other, 2, 0, false, 0, 2)
					for key, proof := range h.proofs.behaviors {
						if key.before == h.req.CaptureRefs[0] {
							proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
							h.proofs.behaviors[key] = proof
						}
					}
				}
				if tc.unchangedCaller != "" {
					entry := work.EntryID
					if tc.unchangedCaller == "other" {
						entry = other
					}
					for i := range h.steps[0].Work[0].Callers {
						caller := &h.steps[0].Work[0].Callers[i]
						if caller.Caller != entry {
							continue
						}
						for j := range caller.Assertions {
							assertion := &caller.Assertions[j]
							assertion.BeforeResult, assertion.BeforeExit = assertion.AfterResult, assertion.AfterExit
							assertion.Discriminating = false
							key := behaviorKey{work.WorkID, entry, assertion.AssertionID, h.req.CaptureRefs[1], h.req.CaptureRefs[2]}
							proof := h.proofs.behaviors[key]
							proof.Before.Result, proof.Before.ExpectedResult = proof.After.Result, proof.After.ExpectedResult
							proof.Before.Exit, proof.Before.ExpectedExit = proof.After.Exit, proof.After.ExpectedExit
							h.proofs.behaviors[key] = proof
						}
					}
				}
			}
			runMatrixChain(t, h, nil)
			row := h.result.History[0]
			if row.State != tc.state || (h.result.Source.State == "held") != tc.blocked ||
				(h.result.RepairsAccepted == 1) != (tc.state == "accepted") {
				t.Fatalf("want %s (blocked=%t), got %s with source %+v and %d accepted", tc.state, tc.blocked, row.State, h.result.Source, h.result.RepairsAccepted)
			}
			if tc.later && row.Observations[2].State != "accepted" {
				t.Fatalf("initial control recovery did not use the accepted waiver: %+v", row.Observations[2])
			}
			if tc.mode == "change" && slices.Contains(h.result.Holds, Hold{work.WorkID, "investigate_regression"}) != tc.blocked {
				t.Fatalf("current-baseline protection loss incorrectly classified: %+v", h.result.Source)
			}
		})
	}
}

func TestScanMeasuredAdjacentLossWithoutRecurrence(t *testing.T) {
	for _, mode := range []string{"change", "final"} {
		t.Run(mode, func(t *testing.T) {
			a, b, c := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
			b.items[0].Action, b.items[0].Status = "preserve", "protected_for_claim"
			work, other := a.items[0], a.items[1].EntryID
			a.items, b.items, c.items = a.items[:1], b.items[:1], c.items[:1]
			h := matrixChain(mode, a, b, c)
			addMatrixBehavior(t, h, work, other, 2, 0, false)
			pair, err := compareBound(verificationPair(h.req.Captures[0], h.req.Captures[2]), h.captures[0], h.captures[2], new(budget))
			if err != nil {
				t.Fatal(err)
			}
			h.steps[2].ReviewAt = "2026-12-13T00:00:00Z"
			h.proofs.dispositions[dispositionKey{"residual", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[2]}] =
				verificationDisposition{Ref: "reviewed-residual", Decision: "residual", ExpiresAt: "2026-12-14T00:00:00Z"}
			runMatrixChain(t, h, nil)
			row := h.result.History[0]
			if row.State != "residual" || len(h.result.Regressed) != 0 || h.result.RepairsAccepted != 0 ||
				slices.Contains(h.result.Holds, Hold{work.WorkID, "investigate_regression"}) != (mode == "change") {
				t.Fatalf("observed loss was confused with an accepted recurrence: row=%s source=%+v regressions=%v", row.State, h.result.Source, h.result.Regressed)
			}
		})
	}
}

func TestVerificationInformationalSplitMayGainProtection(t *testing.T) {
	for _, mode := range []string{"final", "change", "batch"} {
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []nonActionableSplitCase{
				{name: "context matched with proof", action: "context"},
				{name: "context moved with unchanged expected behavior", action: "context", move: true, equal: true},
				{name: "continued context moves before observed protection", action: "context", move: true, continued: true},
				{name: "context with distinct protected sibling", action: "context", siblingProtected: true},
				{name: "protected sibling cannot substitute context proof", action: "context", siblingProtected: true, noProof: true, wantHold: "behavior_assertions_required"},
				{name: "unmeasured context edge stays unresolved", action: "context", narrow: true, wantHold: "relationship_history_conflict"},
				{name: "two context branches cannot converge to one protection", action: "context", converge: true, wantHold: "relationship_history_conflict"},
				{name: "two reviewed branches remain unresolved after convergence and later match", action: "investigate", converge: true, sustain: true, wantHold: "relationship_history_conflict"},
				{name: "later match cannot erase an informational sibling's absence", action: "context", converge: true, partial: true, sustain: true, wantHold: "relationship_history_conflict"},
				{name: "context missing adjacent proof", action: "context", noProof: true, wantHold: "behavior_assertions_required"},
				{name: "context discriminator is enforced", action: "context", equal: true, discriminate: true, wantHold: "behavior_assertions_required"},
				{name: "context alias cannot substitute inventory", action: "context", move: true, substitute: true, wantHold: "caller_inventory_required"},
				{name: "Review moved with unchanged expected behavior", action: "investigate", move: true, equal: true},
				{name: "continued Review cannot substitute the earlier investigation", action: "investigate", move: true, continued: true, noOldReview: true, wantHold: "investigation_review_required"},
				{name: "later Review cannot cover investigation missing when protection began", action: "investigate", noProtectionReview: true, sustain: true, wantHold: "investigation_review_required"},
				{name: "later retirement cannot cover investigation missing when protection began", action: "investigate", noProtectionReview: true, retire: true, wantHold: "investigation_review_required"},
				{name: "continued Review move with exact proof", action: "investigate", move: true, continued: true},
				{name: "Review without source investigation holds despite current investigation", action: "investigate", noOldReview: true, wantHold: "investigation_review_required"},
				{name: "Review without current investigation holds", action: "investigate", noReview: true, wantHold: "investigation_review_required"},
				{name: "Review missing adjacent proof", action: "investigate", noProof: true, wantHold: "behavior_assertions_required"},
				{name: "context matched sustained protection", action: "context", sustain: true},
				{name: "Review protection later retires", action: "investigate", move: true, retire: true},
				{name: "interrupted actionable branch still holds", action: "context", interrupted: true, wantHold: "claim_outcome_uncertain"},
				{name: "previously protected branch uses retention evidence", action: "investigate", preserved: true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					h, work, caller := nonActionableSplitFixture(t, mode, tc)
					if err := h.finish(nil, nil); err != nil {
						t.Fatal(err)
					}
					index := slices.IndexFunc(h.result.History, func(row WorkHistory) bool { return row.WorkID == work.WorkID })
					row := h.result.History[index]
					latest := row.Observations[len(row.Observations)-1]
					if tc.wantHold == "" {
						if latest.State != "accepted" || h.result.Source.State != "ready_for_review" || h.result.RepairsAccepted != 1 {
							t.Fatalf("independent protection did not qualify: %+v, source %+v", latest, h.result.Source)
						}
					} else if latest.State != "held" || h.result.Source.State != "held" || h.result.RepairsAccepted != 0 ||
						!slices.Contains(latest.Holds, Hold{caller, tc.wantHold}) && !slices.Contains(latest.Holds, Hold{work.WorkID, tc.wantHold}) ||
						slices.Contains(h.result.Debt, work.WorkID) {
						t.Fatalf("missing evidence or substituted caller was not held: %+v, source %+v", latest, h.result.Source)
					}
				})
			}
		})
	}
}

func TestVerificationInformationalNestedSplitRequiresReviewedEdges(t *testing.T) {
	for _, variant := range []string{"reviewed", "uncertain", "unmeasured"} {
		t.Run(variant, func(t *testing.T) {
			h, a, _, left, right, nextLeft, nextRight := verificationChronology(t, false)
			w := &h.work[0]
			left.Action, right.Action, nextLeft.Action, nextRight.Action = "context", "context", "context", "preserve"
			extra := nextRight
			extra.WorkID, extra.FindingID, extra.EntryID = "new-work", "z-extra", "new-entry"
			h.byFinding[1][left.FindingID], h.byFinding[1][right.FindingID] = left, right
			h.byFinding[2][nextLeft.FindingID], h.byFinding[2][nextRight.FindingID], h.byFinding[2][extra.FindingID] = nextLeft, nextRight, extra
			w.splitContinuations = map[string]splitContinuation{left.WorkID: {caller: left.EntryID}, right.WorkID: {caller: right.EntryID}}
			prior, obs := historyObservation("B", Pins{}), historyObservation("C", Pins{})
			prior.Relationship, prior.CandidateIDs = "split", []string{left.FindingID, right.FindingID}
			prior.ReverseLinks = []HistoryReverseLink{{left.FindingID, a.WorkID, "reviewed"}, {right.FindingID, a.WorkID, "reviewed"}}
			obs.CandidateIDs = []string{nextLeft.FindingID, nextRight.FindingID, extra.FindingID}
			base := ComparisonRow{WorkID: a.WorkID, Outcome: "held", Relation: "split", CandidateIDs: obs.CandidateIDs}
			direct := testHistoryComparison("ac", []ComparisonRow{base}, nextLeft, nextRight, extra)
			h.adjacent = testHistoryComparison("bc", []ComparisonRow{
				{WorkID: left.WorkID, Outcome: "unchanged", Relation: "moved", CandidateIDs: []string{nextLeft.FindingID}},
				{WorkID: right.WorkID, Outcome: "unchanged", Relation: "split", CandidateIDs: []string{nextRight.FindingID, extra.FindingID}},
			}, nextLeft, nextRight, extra)
			h.adjacent.MeasuredCoverage = variant != "unmeasured"
			if variant == "uncertain" {
				entry := h.adjacent.candidates[extra.FindingID]
				entry.ReverseLinks = []ReverseLink{{right.WorkID, "possible"}}
				h.adjacent.candidates[extra.FindingID] = entry
			}
			if _, err := h.checkActionableSplitContinuations(w, &obs, historyRelation{base, direct, 0}, prior, 2); err != nil {
				t.Fatal(err)
			}
			if variant != "reviewed" {
				if !slices.Contains(obs.Holds, Hold{right.EntryID, "relationship_history_conflict"}) {
					t.Fatalf("unproved nested split replaced its earlier caller: %+v", obs)
				}
				return
			}
			source, err := h.splitCallerSource(prior, nextRight.FindingID, 2)
			if err != nil || len(obs.Holds) != 0 || w.splitContinuations[extra.WorkID].caller != extra.EntryID ||
				source.before != 1 || source.after != 2 || source.comparisonID != "bc" || source.protectedBefore {
				t.Fatalf("independently reviewed nested split lost its supplying pair: source=%+v holds=%v error=%v", source, obs.Holds, err)
			}
		})
	}
}
