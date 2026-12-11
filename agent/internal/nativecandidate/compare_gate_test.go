package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestAuditGateOutcome(t *testing.T) {
	beforeID := "s-" + strings.Repeat("a", 64)
	afterID := "s-" + strings.Repeat("b", 64)
	for _, tc := range []struct {
		name       string
		exit       int
		objective  string
		diagnostic string
		change     func(map[string]any)
		want       []string
		valid      bool
	}{
		{name: "pass", objective: "met_in_compared_state", valid: true},
		{
			name: "open objective", exit: 4, objective: "open",
			diagnostic: `{"error":"promotion_held","reasons":["objective_open"]}`,
			want:       []string{"objective_open"}, valid: true,
		},
		{
			name: "exit four without a reason", exit: 4, objective: "open",
			diagnostic: `{"error":"promotion_held","reasons":[]}`,
		},
		{
			name: "exit four with malformed diagnostic", exit: 4, objective: "open",
			diagnostic: `{"error":"promotion_held","reasons":["objective_open"],"reasons":[]}`,
		},
		{
			name: "exit four without the declared objective reason", exit: 4, objective: "open",
			diagnostic: `{"error":"promotion_held","reasons":["new_advisories"]}`,
		},
		{
			name: "production reach expansion without remaining advisories", exit: 4, objective: "met_in_compared_state",
			diagnostic: `{"error":"promotion_held","reasons":["affected_production_reach_expanded"]}`,
		},
		{name: "pass with open objective", objective: "open"},
		{
			name: "wrong baseline", objective: "met_in_compared_state",
			change: func(summary map[string]any) { summary["before_id"] = afterID },
		},
		{
			name: "replayed summary without its details", objective: "met_in_compared_state",
			change: func(summary map[string]any) { summary["detail_count"] = 1 },
		},
		{
			name: "evidence error", exit: 3, objective: "open",
			diagnostic: `{"error":"promotion_held","reasons":["objective_open"]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			summary := map[string]any{
				"schema": "zazzles.audit.comparison/v1", "kind": "summary", "algorithm": "audit-compare-1",
				"before_id": beforeID, "after_id": afterID,
				"objective_id": "o-" + strings.Repeat("c", 64), "comparison_id": "x-" + strings.Repeat("d", 64),
				"status": "complete", "detail_sha256": digest(nil), "detail_count": 0,
				"binding": map[string]string{
					"status": "bound", "before_provenance": "manifest", "after_provenance": "manifest",
				},
				"objective_result": map[string]any{"kind": "bounded", "result": tc.objective, "regressions": 0},
				"counts": map[string]any{"advisory_transitions": map[string]any{
					"whole": map[string]int{"cleared": 0, "new": 0, "inconclusive": 0, "remaining": 0},
				}},
			}
			if tc.change != nil {
				tc.change(summary)
			}
			raw := append(encodeSourceFixture(t, summary), '\n')
			script := "#!/bin/sh\n" +
				"[ \"$*\" = 'compare --before before --after after --objective objective --gate --format jsonl' ] || exit 91\n" +
				"printf '%s\\n' '" + strings.TrimSpace(string(raw)) + "'\n" +
				"printf '%s' '" + tc.diagnostic + "' >&2\n" +
				"exit " + strconv.Itoa(tc.exit) + "\n"
			binary := filepath.Join(t.TempDir(), "audit")
			if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}

			client := AuditClient{Binary: binary}
			got, err := client.gate(context.Background(), AuditPair{"before", "after", "objective"}, beforeID, "o-"+strings.Repeat("c", 64))
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, gate error=%v", tc.valid, err)
			}
			if tc.valid && (got.BeforeID != beforeID || got.AfterID != afterID || got.ObjectiveResult != tc.objective ||
				!bytes.Equal(got.Raw, raw) || string(got.Diagnostic) != tc.diagnostic || !slices.Equal(got.Reasons, tc.want)) {
				t.Fatalf("unexpected gate receipt: %+v", got)
			}
		})
	}
}

func TestAuditGateRejectsInconsistentDetail(t *testing.T) {
	beforeID := "s-" + strings.Repeat("a", 64)
	line := []byte(`{"schema":"zazzles.audit.comparison/v1","kind":"advisory","id":"r-` +
		strings.Repeat("a", 64) + `","outcome":"new"}` + "\n")
	summary := map[string]any{
		"schema": "zazzles.audit.comparison/v1", "kind": "summary", "algorithm": "audit-compare-1",
		"before_id": beforeID, "after_id": beforeID, "objective_id": nil, "objective_result": nil,
		"comparison_id": "x-" + strings.Repeat("d", 64),
		"binding":       map[string]string{"status": "bound", "before_provenance": "manifest", "after_provenance": "manifest"},
		"status":        "complete", "detail_count": 1, "detail_sha256": digest(line),
		"counts": map[string]any{"advisory_transitions": map[string]any{
			"whole": map[string]int{"cleared": 0, "new": 0, "inconclusive": 0, "remaining": 0},
		}},
	}
	raw := encodeSourceFixture(t, summary)
	raw = append(append(raw, '\n'), line...)
	if _, err := decodeGateEvidence(raw, nil, 0, AuditPair{"before", "before", ""}, beforeID, ""); err == nil {
		t.Fatal("gate passed with an introduced advisory omitted from its counts")
	}
}

func TestAuditGateFrozenFixture(t *testing.T) {
	binary := os.Getenv("ZAZZLES_AUDIT_BIN")
	if binary == "" {
		t.Skip("set ZAZZLES_AUDIT_BIN to the built Audit CLI")
	}
	dir := t.TempDir()
	fixtures := "../../../audit/testdata"
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	writeSourceFixture(t, filepath.Join(dir, "bin/npm-cli.js"), nil)
	tool := filepath.Join(dir, "npm")
	if err := os.WriteFile(tool, readSourceFixture(t, filepath.Join(fixtures, "fake-tools/tool.sh")), 0700); err != nil {
		t.Fatal(err)
	}
	capture := func(t *testing.T, name, target, declaration string) string {
		t.Helper()
		out := filepath.Join(dir, "bundle-"+name)
		cmd := exec.Command(binary, "run", "--offline", "--no-cache", "--no-input", "--target", target,
			"--out", out, "--comparison-context", declaration)
		cmd.Env = []string{"PATH=" + dir, "HOME=" + dir, "FAKE_LOG=" + filepath.Join(dir, "calls")}
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("capture failed: %v: %s", err, log)
		}
		return out
	}

	baseInput := filepath.Join(fixtures, "compare/npm/base")
	baseAdvisories := readSourceFixture(t, filepath.Join(baseInput, "all.json"))
	fixedAdvisories := []byte(`{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"high":0}}}`)
	fixedProdAdvisories := append(slices.Clone(fixedAdvisories), '\n')
	responses := [][]byte{baseAdvisories, fixedAdvisories, fixedProdAdvisories}
	corpus := encodeSourceFixture(t, responses)
	corpusFile := filepath.Join(dir, "corpus.json")
	writeSourceFixture(t, corpusFile, corpus)
	fixture := sourceFixture{
		dir: dir, input: baseInput, declaration: filepath.Join(fixtures, "compare/contexts/npm.json"),
		corpusFile: corpusFile, hash: digest(corpus), before: baseAdvisories, afterAll: fixedAdvisories, afterProd: fixedProdAdvisories,
	}
	before, after := fixture.capturePair(t, "gate", "frozen_fixture", responses, capture)
	client := AuditClient{Binary: binary}
	self, err := client.gate(context.Background(), AuditPair{Before: before, After: before}, "", "")
	if err != nil || len(self.Reasons) != 0 || self.BeforeID != self.AfterID {
		t.Fatalf("descriptive baseline: reasons %v, err %v", self.Reasons, err)
	}

	objective := filepath.Join(dir, "threshold.json")
	writeSourceFixture(t, objective, encodeSourceFixture(t, map[string]any{
		"schema": "zazzles.audit.comparison-objective/v1", "scope": "all",
		"kind": "threshold", "severity_floor": "high", "before_id": self.BeforeID,
		"projects": []map[string]any{{"dir": ".", "ecosystem": "npm", "members": []string{"."}}},
	}))
	raw, err := client.output(context.Background(), AuditPair{before, before, objective}, 16<<10, "--format", "summary")
	var approved auditSummary
	if err != nil || json.Unmarshal(raw, &approved) != nil || !hasDigest(approved.ObjectiveID, "o-") {
		t.Fatalf("could not obtain objective ID from public Audit summary: %v", err)
	}
	for _, tc := range []struct {
		name, candidate, result string
		reasons                 []string
	}{
		{name: "resolved", candidate: after, result: "met_in_compared_state"},
		{name: "unchanged", candidate: before, result: "open", reasons: []string{"objective_open"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			evidence, err := client.gate(context.Background(), AuditPair{before, tc.candidate, objective}, self.BeforeID, approved.ObjectiveID)
			if err != nil || evidence.ObjectiveKind != "threshold" || evidence.ObjectiveResult != tc.result ||
				!slices.Equal(evidence.Reasons, tc.reasons) {
				t.Fatalf("gate result: %q, reasons %v, err %v", evidence.ObjectiveResult, evidence.Reasons, err)
			}
			var summary auditSummary
			header, _, _ := bytes.Cut(evidence.Raw, []byte{'\n'})
			if err := json.Unmarshal(header, &summary); err != nil || summary.DetailCount == nil || *summary.DetailCount < 1 {
				t.Fatalf("missing real advisory rows: %v", err)
			}
		})
	}
}
