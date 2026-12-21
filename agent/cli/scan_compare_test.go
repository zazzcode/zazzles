package cli_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

const comparisonSchema = "zazzles.agent.scan-comparison/v1"

func TestScanPartialRepair(t *testing.T) {
	t.Parallel()
	before := scanFixtureBinding(t, "before")
	after := scanFixtureBinding(t, "after")
	baseline := runScanInspect(t, before, 0)
	selected := runScanInspect(t, after, 0)
	requireScanHold(t, selected, "caller_excluded")
	current := selected["items"].([]any)
	if len(current) != 1 {
		t.Fatalf("expected one candidate from /one, got %d", len(current))
	}
	const one = "finding:candidate:v1:f074c6edfaff1ca72d07804ef9248186796414ae09a005f21aa3a8f8e55976b2"
	const two = "finding:candidate:v1:b6bbad2d0a8a480af43f9b7554d1d799ac2601ca56ddb0b07ed1c35be127f0b8"
	const successor = "finding:candidate:v1:512da92640ff2eed1498e099a726ae018211ffb78099a708257e702df2d10b91"
	workOne := fixtureWorkID(t, baseline, one)
	workTwo := fixtureWorkID(t, baseline, two)
	request := map[string]any{"schema": comparisonSchema, "before": before, "after": after}
	assertUnreviewed := runScanCompare(t, request, 2, "the excluded /two caller must retain its original held row")
	assertFixtureRow(t, assertUnreviewed, workTwo, "missing", "held", "caller_excluded")
	assertFixtureRow(t, assertUnreviewed, workOne, "ambiguous", "held", "relationship_ambiguous")
	request["relationships"] = []any{map[string]any{
		"work_id": workOne, "finding_id": successor, "kind": "moved", "review_ref": "fixture-review",
	}}
	hint := runScanCompare(t, request, 2, "a mapping hint cannot advance resolution")
	assertFixtureRow(t, hint, workOne, "ambiguous", "held", "relationship_ambiguous")
	oldClaim := fixtureReviewedEndpoint(t, before, one)
	newClaim := fixtureReviewedEndpoint(t, after, successor)
	edges := []any{map[string]any{
		"work_id": workOne, "finding_id": successor, "kind": "moved", "before": oldClaim, "after": newClaim,
	}}
	review := map[string]any{
		"review_ref": "fixture-review", "reviewer": "fixture-independent-reviewer", "decision": "approved",
		"before": baseline["pins"], "after": selected["pins"], "edges": edges,
		"edge_set_sha256": fixtureReviewDigest(t, baseline["pins"], selected["pins"], edges),
	}
	request["relationship_review"] = review
	result := runScanCompare(t, request, 2, "reviewed /one repair and excluded /two must coexist")
	oneRow := assertFixtureRow(t, result, workOne, "moved", "candidate_resolved", "positive_protection")
	assertFixtureRow(t, result, workTwo, "missing", "held", "caller_excluded")
	field := func(item map[string]any, k string) string { return item[k].([]any)[0].(string) }
	if field(oneRow["evidence"].(map[string]any), "operand_roles") != "sql_text" ||
		field(result["candidates"].([]any)[0].(map[string]any)["evidence"].(map[string]any), "operand_roles") != "sql_parameters" ||
		field(oneRow, "candidate_ids") != successor {
		t.Fatal("reviewed move did not preserve the original and successor operand roles")
	}
	t.Run("exact review evidence", func(t *testing.T) {
		newClaim["registration_id"] = "foreign-registration"
		review["edge_set_sha256"] = fixtureReviewDigest(t, baseline["pins"], selected["pins"], edges)
		runScanCompare(t, request, 1, "reviewed but foreign caller evidence is invalid")
		newClaim["registration_id"] = fixtureReviewedEndpoint(t, after, successor)["registration_id"]
	})
	t.Run("stale review pin", func(t *testing.T) {
		review["after"].(map[string]any)["run_id"] = "wrong-execution"
		review["edge_set_sha256"] = fixtureReviewDigest(t, baseline["pins"], selected["pins"], edges)
		runScanCompare(t, request, 1, "review of a different run cannot validate a move")
	})

}

func runScanCompare(t *testing.T, request map[string]any, want int, assertion string) map[string]any {
	t.Helper()
	path := filepath.Join(t.TempDir(), "comparison.json")
	if err := os.WriteFile(path, scanJSON(t, request), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"scan-compare", path}, strings.NewReader(""), &stdout, &stderr)
	if code != want {
		t.Fatalf("%s: exit = %d, want %d (stdout %d bytes): %s", assertion, code, want, stdout.Len(), &stderr)
	}
	if want == 1 {
		if stdout.Len() != 0 {
			t.Fatalf("invalid comparison emitted %d bytes", stdout.Len())
		}
		return nil
	}
	assertCanonicalComparisonReceipt(t, stdout.Bytes(), assertion)
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil || result == nil {
		t.Fatalf("decode comparison receipt: %v", err)
	}
	return result
}

func assertCanonicalComparisonReceipt(t *testing.T, raw []byte, assertion string) {
	t.Helper()
	reader := json.NewDecoder(bytes.NewReader(raw))
	reader.UseNumber()
	var decoded any
	if err := reader.Decode(&decoded); err != nil {
		t.Fatalf("%s: decode receipt for canonical byte check: %v", assertion, err)
	}
	var expected bytes.Buffer
	writer := json.NewEncoder(&expected)
	writer.SetEscapeHTML(false)
	if err := writer.Encode(decoded); err != nil {
		t.Fatalf("%s: encode canonical receipt: %v", assertion, err)
	}
	if !bytes.Equal(raw, expected.Bytes()) {
		t.Errorf("%s: receipt differs from canonical JSON with one final LF (prefix %.60q, want %.60q)",
			assertion, raw, expected.Bytes())
	}
}

func TestScanRelations(t *testing.T) {
	before := scanFixtureBinding(t, "before")
	after := scanFixtureBinding(t, "before")
	after["run_id"] = "synthetic-repeat"
	request := map[string]any{"schema": comparisonSchema, "before": before, "after": after}
	result := runScanCompare(t, request, 0, "each same-tree original must have a reciprocal contextual relationship")
	rows, candidates := result["rows"].([]any), result["candidates"].([]any)
	if len(rows) != 2 || len(candidates) != 2 || len(result["new"].([]any)) != 0 {
		t.Fatal("same-tree comparison did not preserve both callers")
	}
	for _, row := range rows {
		r := row.(map[string]any)
		if r["relation"] != "matched" || len(r["candidate_ids"].([]any)) != 1 {
			t.Fatalf("original lacked a unique match: %v", r)
		}
	}
}

func TestScanComparisonDrift(t *testing.T) {
	before := scanFixtureBinding(t, "before")
	after := scanFixtureBinding(t, "after")
	after["tree"] = strings.Repeat("f", 40)
	request := map[string]any{"schema": comparisonSchema, "before": before, "after": after}
	result := runScanCompare(t, request, 2, "a stale tree pin must hold without a partial comparison")
	requireScanHold(t, result, "unbound_tree")
	if _, present := result["rows"]; present {
		t.Fatal("binding diagnostic included rows")
	}
}

func TestScanWholeRegression(t *testing.T) {
	before := scanFixtureBinding(t, "before")
	after := scanFixtureBinding(t, "after")
	items := runScanInspect(t, before, 0)["items"].([]any)
	selected := items[0].(map[string]any)["work_id"]
	request := map[string]any{
		"schema": comparisonSchema, "before": before, "after": after, "work_ids": []any{selected},
	}
	result := runScanCompare(t, request, 2, "whole regression inventory must still contain unselected originals")
	whole := result["whole_counts"].(map[string]any)
	subset := result["selected_counts"].(map[string]any)
	if whole["originals"] != float64(2) || subset["originals"] != float64(1) || len(result["rows"].([]any)) != 2 {
		t.Fatal("partial selection changed whole inventory")
	}
}

func fixtureWorkID(t *testing.T, result map[string]any, finding string) string {
	t.Helper()
	for _, entry := range result["items"].([]any) {
		item := entry.(map[string]any)
		if item["finding_id"] == finding {
			return item["work_id"].(string)
		}
	}
	t.Fatalf("missing fixture finding %s", finding)
	return ""
}

func assertFixtureRow(t *testing.T, result map[string]any, work, relation, outcome, reason string) map[string]any {
	t.Helper()
	rows, ok := result["rows"].([]any)
	if !ok {
		t.Fatalf("missing computed rows: %v", result["holds"])
	}
	for _, entry := range rows {
		row := entry.(map[string]any)
		if row["work_id"] != work {
			continue
		}
		if row["relation"] != relation || row["outcome"] != outcome {
			t.Fatalf("row %s got relation %v outcome %v reasons %v, want %s/%s", work, row["relation"], row["outcome"], row["reasons"], relation, outcome)
		}
		for _, have := range row["reasons"].([]any) {
			if have == reason {
				return row
			}
		}
		t.Fatalf("row %s is missing reason %s, got %v", work, reason, row["reasons"])
	}
	t.Fatalf("missing original work row %s", work)
	return nil
}

func fixtureReviewedEndpoint(t *testing.T, request map[string]any, finding string) map[string]any {
	t.Helper()
	_, scan := savedScanObject(t, request["bundle_dir"].(string), "scan-run.json")
	for _, entry := range scan["claims"].([]any) {
		claim := entry.(map[string]any)
		if claim["finding_id"] != finding {
			continue
		}
		v := claim["descriptor"].(map[string]any)
		caller := v["caller"].(map[string]any)
		ingress := v["entry"].(map[string]any)
		op := v["operation"].(map[string]any)
		return map[string]any{
			"entry_id": ingress["id"], "invocation_context_id": caller["invocation_context_id"],
			"dispatch_binding_id": caller["dispatch_binding_id"], "registration_id": caller["registration_id"],
			"callable_id": caller["callable_id"], "language": "python", "entry_kind": ingress["kind"],
			"claim_kind": v["claim_kind"], "check_id": v["check_id"], "operation_kind": op["kind"], "api_model_id": op["api_model_id"],
			"operation_name": op["name"], "operation_contract_id": op["contract_id"], "operation_context": op["context"],
			"operands": v["operands"],
		}
	}
	t.Fatalf("missing fixture claim %s", finding)
	return nil
}

func fixtureReviewDigest(t *testing.T, values ...any) string {
	t.Helper()
	h := sha256.New()
	frame := func(raw []byte) {
		_ = binary.Write(h, binary.BigEndian, uint64(len(raw)))
		_, _ = h.Write(raw)
	}
	frame([]byte("scan-relationship-edges/v1"))
	for _, value := range values {
		var raw bytes.Buffer
		encoder := json.NewEncoder(&raw)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(value); err != nil {
			t.Fatal(err)
		}
		frame(bytes.TrimSuffix(raw.Bytes(), []byte{'\n'}))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
