package cli_test

import (
	"slices"
	"testing"
)

func TestScanRepairRescanIndependentAcceptance(t *testing.T) {
	t.Parallel()
	const original = "finding:candidate:v1:f074c6edfaff1ca72d07804ef9248186796414ae09a005f21aa3a8f8e55976b2"
	const successor = "finding:candidate:v1:512da92640ff2eed1498e099a726ae018211ffb78099a708257e702df2d10b91"
	const excluded = "finding:candidate:v1:b6bbad2d0a8a480af43f9b7554d1d799ac2601ca56ddb0b07ed1c35be127f0b8"
	a, b := scanFixtureBinding(t, "before"), scanFixtureBinding(t, "after")
	before, after := runScanInspect(t, a, 0), runScanInspect(t, b, 0)
	one, two := fixtureWorkID(t, before, original), fixtureWorkID(t, before, excluded)
	caller := fixtureReviewedEndpoint(t, a, original)
	edges := []any{map[string]any{"work_id": one, "finding_id": successor, "kind": "moved",
		"before": caller, "after": fixtureReviewedEndpoint(t, b, successor)}}
	proposals := []any{map[string]any{"work_id": one, "finding_id": successor, "kind": "moved", "review_ref": "independent-move"}}
	review := map[string]any{"review_ref": "independent-move", "reviewer": "fixture-mapping-reviewer", "decision": "approved",
		"before": before["pins"], "after": after["pins"], "edges": edges,
		"edge_set_sha256": fixtureReviewDigest(t, before["pins"], after["pins"], edges)}
	comparison := runScanCompare(t, map[string]any{"schema": comparisonSchema, "before": a, "after": b,
		"relationships": proposals, "relationship_review": review}, 2, "targeted capture retains excluded work")
	request := journeyRequest(t, "batch", "source_only", a, b)
	catalog, refs := request["catalog_dir"].(string), request["capture_refs"].([]string)
	assertion := map[string]any{"assertion_id": "parameter-contract", "expectation": "preserve statement shape",
		"harness": "fixture-http", "test": "TestParameterContract", "discriminating": true,
		"before_result": "unsafe", "after_result": "bound", "before_exit": 0, "after_exit": 0}
	makeWork := func(work, ticket string, caller any) map[string]any {
		return map[string]any{"work_id": work, "ticket": ticket, "callers": []any{
			map[string]any{"caller": caller, "assertions": []any{assertion}},
		}}
	}
	work := []any{makeWork(one, "source-one", caller["entry_id"]),
		makeWork(two, "source-two", fixtureReviewedEndpoint(t, a, excluded)["entry_id"])}
	if one > two {
		slices.Reverse(work)
	}
	request["work_ids"] = []string{one}
	request["objective_ref"] = journeyObjective(t, catalog, a, refs, "source_only", work)
	request["relationship_refs"] = []string{journeyRecord(t, catalog, map[string]any{"kind": "relationship",
		"before_ref": refs[0], "after_ref": refs[1], "relationships": proposals, "relationship_review": review})}

	verify := func(t *testing.T, exit int, description, state string, accepted int) {
		t.Helper()
		result := runScanVerify(t, request, exit, description)
		assertVerificationFixtureState(t, result, one, state, "source-one")
		assertVerificationFixtureState(t, result, two, "held", "source-two")
		if result["repairs_accepted"] != float64(accepted) {
			t.Fatalf("wanted %d accepted repairs, got %v", accepted, result["repairs_accepted"])
		}
	}
	verify(t, 2, "positive protection alone holds the repair", "held", 0)
	observe := func(binding map[string]any, ref, result string) map[string]any {
		return map[string]any{"capture_ref": ref, "revision": binding["revision"], "tree": binding["tree"],
			"result": result, "expected_result": result, "exit": 0, "expected_exit": 0, "executions": 1, "skips": 0,
			"setup_exit": 0, "teardown_exit": 0}
	}
	afterRun := observe(b, refs[1], "bound")
	behavior := map[string]any{"kind": "behavior", "work_id": one, "caller": caller["entry_id"],
		"assertion_id": assertion["assertion_id"], "expectation": assertion["expectation"], "harness": assertion["harness"], "test": assertion["test"],
		"artifact_sha256": journeyBytes(t, catalog, []byte("synthetic independent harness receipt")), "reviewer": "fixture-verifier",
		"before": observe(a, refs[0], "unsafe"), "after": afterRun}
	proof := journeyRecord(t, catalog, behavior)
	request["behavior_refs"] = []string{proof}
	verify(t, 0, "independent behavior makes the targeted repair reviewable", "ready_for_review", 0)

	request["disposition_refs"] = []string{journeyRecord(t, catalog, map[string]any{"kind": "disposition", "decision": "accept_repair",
		"work_id": one, "caller": caller["entry_id"], "comparison_id": comparison["comparison_id"],
		"before_ref": refs[0], "after_ref": refs[1], "reviewer": "fixture-acceptance-reviewer", "behavior_refs": []string{proof}})}
	verify(t, 0, "exact independent disposition accepts the selected repair", "accepted", 1)

	request["work_ids"] = []string{two}
	verify(t, 2, "the selected caller stays held despite acceptance outside the selection", "accepted", 1)
	request["work_ids"] = []string{one}

	delete(request, "disposition_refs")
	for _, test := range []struct {
		name    string
		data    map[string]any
		key     string
		invalid any
	}{
		{"skipped assertion", afterRun, "skips", 1},
		{"wrong tree", afterRun, "tree", a["tree"]},
		{"unrelated test", behavior, "test", "TestUnrelated"},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := test.data[test.key]
			test.data[test.key] = test.invalid
			t.Cleanup(func() { test.data[test.key] = value })
			request["behavior_refs"] = []string{journeyRecord(t, catalog, behavior)}
			verify(t, 2, "unsupported behavior holds the repair", "held", 0)
		})
	}
}

func assertVerificationFixtureState(t *testing.T, receipt map[string]any, work, state, ticket string) {
	t.Helper()
	for _, raw := range receipt["history"].([]any) {
		row := raw.(map[string]any)
		if row["work_id"] == work {
			if row["state"] != state || row["ticket_ref"] != ticket {
				t.Fatalf("expected state %s and ticket %s for %s, got %v", state, ticket, work, row)
			}
			return
		}
	}
	t.Fatalf("history omitted work %s: %v", work, receipt["holds"])
}
