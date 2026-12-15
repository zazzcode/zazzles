package codescan

import (
	"slices"
	"testing"
)

func TestComparisonInventoryOutsideSelection(t *testing.T) {
	before := comparisonInventoryCapture(
		inventoryItem("a", "confirmed_vulnerability", "repair"),
		inventoryItem("b", "protected_for_claim", "preserve"),
		inventoryItem("c", "needs_review", "investigate"),
		inventoryItem("d", "confirmed_vulnerability", "repair"),
	)
	after := comparisonInventoryCapture(
		inventoryItem("a", "protected_for_claim", "preserve"),
		inventoryItem("b", "confirmed_vulnerability", "repair"),
		inventoryItem("e", "confirmed_vulnerability", "repair"),
	)
	result := inventoryComparison(t, before, after, []matchPair{{0, 0}, {1, 1}}, map[string]bool{"work-a": true})
	if result.WholeCounts.Originals != 4 || result.WholeCounts.Candidates != 3 ||
		result.WholeCounts.Regressions != 1 || result.WholeCounts.ActionableNew != 1 ||
		result.SelectedCounts.Originals != 1 || result.SelectedCounts.CandidateResolved != 1 ||
		result.SelectedCounts.Regressions != 0 || result.SelectedCounts.New != 0 {
		t.Fatalf("whole=%+v selected=%+v", result.WholeCounts, result.SelectedCounts)
	}
	if !slices.Equal(result.Regressions, []string{"work-b"}) || len(result.New) != 1 ||
		result.New[0].FindingID != "e" || result.New[0].Classification != "newly_observed" {
		t.Fatalf("new=%+v regressions=%v", result.New, result.Regressions)
	}
	if len(result.Rows) != 4 || result.Rows[1].Selected || result.Rows[1].Outcome != "regressed" ||
		!slices.Contains(result.Rows[1].Reasons, "protection_lost") ||
		result.Rows[2].Relation != "missing" || result.Rows[2].Outcome != "held" ||
		!hasComparisonCoverageHold(result.Holds, "claim_missing") || len(result.Investigations) != 1 || result.Investigations[0].FindingID != "c" {
		t.Fatalf("rows=%+v investigations=%+v", result.Rows, result.Investigations)
	}
}

func TestComparisonInventoryMeasuredZeroAndReplacement(t *testing.T) {
	zero := comparisonInventoryCapture()
	newIssue := comparisonInventoryCapture(inventoryItem("new", "confirmed_vulnerability", "repair"))
	prior := comparisonInventoryCapture(inventoryItem("old", "confirmed_vulnerability", "repair"))

	complete := inventoryComparison(t, zero, zero, nil, nil)
	if !complete.MeasuredCoverage || complete.BaselineState != "no_baseline_findings" ||
		complete.WholeCounts.CandidateResolved != 0 || len(complete.New) != 0 || len(complete.Holds) != 0 {
		t.Fatalf("checked zero did not survive the comparison: %+v", complete)
	}
	added := inventoryComparison(t, zero, newIssue, nil, nil)
	if !added.MeasuredCoverage || added.BaselineState != "no_baseline_findings" ||
		added.WholeCounts.CandidateResolved != 0 || added.WholeCounts.ActionableNew != 1 ||
		len(added.New) != 1 || added.New[0].Classification != "newly_observed" {
		t.Fatalf("zero to new: %+v", added)
	}
	replaced := inventoryComparison(t, prior, newIssue, nil, nil)
	if replaced.WholeCounts.Originals != 1 || replaced.WholeCounts.Candidates != 1 ||
		replaced.WholeCounts.CandidateResolved != 0 || replaced.WholeCounts.ActionableNew != 1 ||
		len(replaced.Rows) != 1 || replaced.Rows[0].Relation != "missing" || replaced.Rows[0].Outcome != "held" ||
		!slices.Contains(replaced.Rows[0].Reasons, "claim_missing") {
		t.Fatalf("equal-count replacement: %+v", replaced)
	}
}

func TestComparisonInventoryLinkedPractice(t *testing.T) {
	claim := inventoryItem("injection", "confirmed_vulnerability", "repair")
	practice := inventoryItem("practice", "poor_practice", "repair")
	claim.LinkedFindingIDs = []string{practice.FindingID}
	practice.LinkedFindingIDs = []string{claim.FindingID}
	before := comparisonInventoryCapture(claim, practice)
	claim.Status, claim.Action = "protected_for_claim", "preserve"
	after := comparisonInventoryCapture(claim, practice)
	result := inventoryComparison(t, before, after, []matchPair{{0, 0}, {1, 1}}, nil)
	if len(result.Rows) != 2 || result.Rows[0].WorkID != "work-injection" || result.Rows[0].Outcome != "candidate_resolved" ||
		!slices.Contains(result.Rows[0].Reasons, "positive_protection") ||
		result.Rows[1].WorkID != "work-practice" || result.Rows[1].Outcome != "open" ||
		!slices.Contains(result.Rows[1].Reasons, "actionable_successor") || len(result.New) != 0 {
		t.Fatalf("linked work lost independent disposition: %+v", result.Rows)
	}
}

func TestComparisonInventoryEvaluatorBridge(t *testing.T) {
	for _, tc := range []struct {
		name, tree string
		changed    bool
		want       bool
	}{
		{"same-tree evaluator bridge", "same-tree", true, true},
		{"source changes under new evaluator", "later-tree", true, false},
		{"source changes under same evaluator", "later-tree", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := comparisonInventoryCapture()
			after := comparisonInventoryCapture()
			after.pin.Tree = nonempty(tc.tree)
			if tc.changed {
				after.manifest.Producer.BuildRevision = nonempty("new-scanner-build")
			}
			result, err := reconcile(RequestPair{}, before, after, new(budget))
			if err != nil {
				t.Fatal(err)
			}
			if result.EvaluationOnly != tc.want || result.MeasuredCoverage == tc.changed ||
				hasComparisonCoverageHold(result.Holds, "scanner_changed") != tc.changed || len(result.Regressions) != 0 {
				t.Fatalf("evaluator_only=%v measured=%v holds=%v regressions=%v", result.EvaluationOnly,
					result.MeasuredCoverage, result.Holds, result.Regressions)
			}
		})
	}
}

func TestComparisonInventoryRegroupedPins(t *testing.T) {
	before := loadPortableComparisonCoverage(t, "before")
	again := loadPortableComparisonCoverage(t, "before")
	dir := copyCoveragePair(t, assessmentFixtures+"before", func(map[string]any) {})
	rewriteEvidencePair(t, dir, true, func(report map[string]any) {
		findings := report["findings"].([]any)
		if len(findings) != 2 {
			t.Fatalf("want two retained callers, got %d", len(findings))
		}
		representative, member := findings[0].(map[string]any), findings[1].(map[string]any)
		if representative["grouped_into"] != nil {
			representative, member = member, representative
		}
		delete(representative, "grouped_use_ids")
		delete(member, "grouped_into")
		representative["grouped_into"] = member["id"]
		member["grouped_use_ids"] = []any{representative["use_id"]}
		findings[0], findings[1] = member, representative
	})
	regroupedCapture := mustCarryCapture(t, dir)
	regrouped := boundCapture{capture: regroupedCapture, pin: regroupedCapture.pins()}
	run := func(after boundCapture) Comparison {
		t.Helper()
		r, err := reconcile(RequestPair{}, before, after, new(budget))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	same, changed := run(again), run(regrouped)
	if changed.ComparisonID == same.ComparisonID || changed.After.FindingsSHA256 != regrouped.pin.FindingsSHA256 ||
		str(changed.After.ManifestSHA256) != str(regrouped.pin.ManifestSHA256) || len(changed.Rows) != 2 ||
		len(changed.Candidates) != 2 || len(changed.New) != 0 {
		t.Fatalf("regrouped receipt did not retain new pins and original inventory: %+v", changed)
	}
	for n, row := range changed.Rows {
		prior := same.Rows[n]
		if row.Relation != "matched" || row.WorkID != prior.WorkID || !slices.Equal(row.CandidateIDs, prior.CandidateIDs) {
			t.Fatalf("regrouping changed a typed link: fixed=%+v regrouped=%+v", prior, row)
		}
	}
	for n, candidate := range changed.Candidates {
		if !slices.Equal(candidate.ReverseLinks, same.Candidates[n].ReverseLinks) || len(candidate.ReverseLinks) != 1 {
			t.Fatalf("regrouping changed reverse links: %+v", candidate)
		}
	}
}

func inventoryItem(id, status, action string) Item {
	return Item{WorkID: "work-" + id, FindingID: id, UseID: "use-" + id, EntryID: "entry-id",
		InvocationContextID: "invocation-id", DispatchBindingID: "dispatch", Status: status, Action: action}
}

func comparisonInventoryCapture(items ...Item) boundCapture {
	side := comparisonZeroCoverageCapture()
	side.items = append([]Item(nil), items...)
	side.manifest.Judgment.Stop.State = "disabled"
	row := &side.manifest.Coverage.Rows[1]
	for _, item := range items {
		row.State = "observed"
		row.UseIDs = append(row.UseIDs, item.UseID)
		side.manifest.Claims = append(side.manifest.Claims, scanClaim{
			FindingID: item.FindingID, UseID: item.UseID, Rows: []string{row.ID}, LinkedFindingIDs: item.LinkedFindingIDs,
			Descriptor: scanDescriptor{CheckID: row.CheckID, ComponentSHA256: nonempty("component")},
		})
	}
	return side
}

func inventoryComparison(t *testing.T, before, after boundCapture, links []matchPair, selected map[string]bool) Comparison {
	t.Helper()
	c := compareCoverageTest(t, before, after)
	identities := func(items []Item) []identity {
		out := make([]identity, len(items))
		for n, item := range items {
			out[n] = identity{item: item, complete: true}
		}
		return out
	}
	left, right := identities(before.items), identities(after.items)
	g := matchGraph{pairs: map[matchPair]string{}, left: make([][]matchPair, len(left)), right: make([][]matchPair, len(right))}
	for _, link := range links {
		g.add(link, "compatible_exact")
	}
	initial := Comparison{MeasuredCoverage: c.measured, Holds: c.holds, CoverageChanges: c.changes}
	result, err := completeInventory(initial, left, right, g, c, selected, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestComparisonEvaluatorPolicyGatesMatchedClaims(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		edit         func(*scanJudgment)
	}{
		{name: "same policy"},
		{name: "observed workload", edit: func(j *scanJudgment) {
			j.FollowUpBase = new(1)
			j.Counts["assessment_attempts"]++
			j.Counts["transport_attempts"]++
			j.Counts["retries"]++
		}},
		{name: "configured cap", reason: "judgment_caps_changed", edit: func(j *scanJudgment) {
			j.Caps["use_limit"]--
		}},
		{name: "discovery policy", reason: "discovery_policy_changed", edit: func(j *scanJudgment) {
			j.Discovery.Enabled, j.Discovery.Limit = true, 2
		}},
	} {
		for _, sameTree := range []bool{true, false} {
			tree := "different tree"
			if sameTree {
				tree = "same tree"
			}
			t.Run(tc.name+"/"+tree, func(t *testing.T) {
				before, after := comparisonPolicyOutcomePair(t, sameTree)
				if tc.edit != nil {
					tc.edit(after.manifest.Judgment)
				}
				result, err := reconcile(RequestPair{WorkIDs: []string{before.items[0].WorkID}}, before, after, new(budget))
				if err != nil {
					t.Fatal(err)
				}
				assertComparisonPolicyOutcomes(t, result, before, tc.reason, sameTree)
			})
		}
	}
}

func comparisonPolicyOutcomePair(t *testing.T, sameTree bool) (boundCapture, boundCapture) {
	t.Helper()
	before, after := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
	if len(before.items) != 2 || len(after.items) != 2 {
		t.Fatal("expected the portable pair of completed claims")
	}
	// Keep the loaded claim identities, coverage and successful judgment
	// evidence. Vary the projected outcomes to exercise both transitions.
	before.items[1].Status, before.items[1].Action = "protected_for_claim", "preserve"
	after.items[0].Status, after.items[0].Action = "protected_for_claim", "preserve"
	if !sameTree {
		after.pin.Tree = nonempty("different-tree")
	}
	return before, after
}

func assertComparisonPolicyOutcomes(t *testing.T, result Comparison, before boundCapture, reason string, sameTree bool) {
	t.Helper()
	if len(result.Rows) != 2 || !result.Rows[0].Selected || result.Rows[1].Selected ||
		result.Rows[0].Relation != "matched" || result.Rows[1].Relation != "matched" {
		t.Fatalf("expected two matched rows with one selected: %+v", result.Rows)
	}
	if result.EvaluationOnly != (reason != "" && sameTree) {
		t.Errorf("evaluation_only=%t with policy reason %q on same tree=%t", result.EvaluationOnly, reason, sameTree)
	}
	if reason == "" {
		if len(result.Holds) != 0 || result.WholeCounts.CandidateResolved != 1 || result.SelectedCounts.CandidateResolved != 1 ||
			result.WholeCounts.Regressions != 1 || result.SelectedCounts.Regressions != 0 ||
			!slices.Equal(result.Regressions, []string{before.items[1].WorkID}) {
			t.Errorf("comparable policy lost repair or regression: %+v", result)
		}
		assertComparisonPolicyRow(t, result.Rows[0], "candidate_resolved", "positive_protection")
		assertComparisonPolicyRow(t, result.Rows[1], "regressed", "protection_lost")
		return
	}
	if result.WholeCounts.CandidateResolved != 0 || result.SelectedCounts.CandidateResolved != 0 ||
		result.WholeCounts.Regressions != 0 || result.SelectedCounts.Regressions != 0 || len(result.Regressions) != 0 ||
		result.WholeCounts.Held != 1 || result.SelectedCounts.Held != 1 || result.WholeCounts.Open != 1 || result.SelectedCounts.Open != 0 {
		t.Errorf("changed policy gave repair or regression credit, or dropped open work: whole=%+v selected=%+v regressions=%v",
			result.WholeCounts, result.SelectedCounts, result.Regressions)
	}
	for _, row := range result.Rows {
		hold := Hold{Subject: row.WorkID, Reason: reason}
		if !slices.Contains(row.CoverageChanges, hold) || !slices.Contains(result.Holds, hold) {
			t.Errorf("work %s missing local policy hold %q", row.WorkID, reason)
		}
	}
	assertComparisonPolicyRow(t, result.Rows[0], "held", reason)
	assertComparisonPolicyRow(t, result.Rows[1], "open", reason)
	if len(result.Rows[1].Successors) != 1 || !slices.Contains(result.Rows[1].Successors[0].Reasons, "actionable_successor") {
		t.Errorf("unselected actionable successor is not retained: %+v", result.Rows[1])
	}
}

func assertComparisonPolicyRow(t *testing.T, row ComparisonRow, outcome, reason string) {
	t.Helper()
	if row.Outcome != outcome || !slices.Contains(row.Reasons, reason) || len(row.Successors) != 1 ||
		row.Successors[0].Outcome != outcome || !slices.Contains(row.Successors[0].Reasons, reason) {
		t.Errorf("want %s/%s at row and successor, got %+v", outcome, reason, row)
	}
}
