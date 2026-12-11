package nativecandidate

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type sourceFixture struct {
	dir, input, declaration, corpusFile, hash string
	before, afterAll, afterProd               []byte
}

func checkAuditSourceBases(t *testing.T, client AuditClient, fixtures string, capture func(*testing.T, string, string, string) string, run func(*testing.T, ...string) []byte) {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(fixtures, "npm/base")
	beforeReport := readSourceFixture(t, filepath.Join(source, "all.json"))
	afterAll := []byte(`{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"high":0}}}`)
	afterProd := append(slices.Clone(afterAll), '\n')
	// Treat the exact stub detector responses as the fixture corpus. Extra
	// provider/registry metadata would still be required for a native trial.
	corpus := encodeSourceFixture(t, [][]byte{beforeReport, afterAll, afterProd})
	corpusFile := filepath.Join(dir, "corpus.json")
	writeSourceFixture(t, corpusFile, corpus)
	fixture := sourceFixture{
		dir: dir, input: source, declaration: filepath.Join(fixtures, "contexts/npm.json"),
		corpusFile: corpusFile, hash: digest(corpus), before: beforeReport, afterAll: afterAll, afterProd: afterProd,
	}
	for _, tc := range []struct {
		name, class, source, basis string
		passReceipts               [][]byte
	}{
		{"frozen", "frozen_fixture", "complete", "+frozen_source", [][]byte{beforeReport, afterAll, afterProd}},
		{"unmatched-prod", "frozen_fixture", "partial", "+before_predicate", [][]byte{beforeReport, afterAll}},
		{"live-basis", "public_registry", "partial", "+before_predicate", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := fixture.capturePair(t, tc.name, tc.class, tc.passReceipts, capture)
			var header struct {
				BeforeID string `json:"before_id"`
				Coverage []struct{ Dimension, Status string }
			}
			raw := run(t, "compare", "--before", before, "--after", after, "--format", "summary")
			if err := json.Unmarshal(raw, &header); err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(header.Coverage, func(c struct{ Dimension, Status string }) bool {
				return c.Dimension == "source" && c.Status == tc.source
			}) {
				t.Fatalf("source coverage = %+v, expected %s", header.Coverage, tc.source)
			}
			objective := filepath.Join(dir, tc.name+"-objective.json")
			writeSourceFixture(t, objective, encodeSourceFixture(t, map[string]any{
				"schema": "zazzles.audit.comparison-objective/v1", "kind": "bounded", "scope": "all", "before_id": header.BeforeID,
				"projects": []map[string]any{{"dir": ".", "ecosystem": "npm", "members": []string{"."}}},
				"targets":  []map[string]string{{"dir": ".", "ecosystem": "npm", "unit": "copy", "id": "c-b28e7c700a", "advisory": "GHSA-aaaa-aaaa-aaaa"}},
			}))
			pair := AuditPair{Before: before, After: after, Objective: objective}
			ref, err := client.Compare(context.Background(), pair, header.BeforeID)
			if err != nil || ref.Regressions != 0 || ref.Inconclusive != 0 || ref.Result != "met_in_compared_state" || len(ref.Rows) != 1 {
				t.Fatalf("unexpected frozen comparison: %+v, %v", ref, err)
			}
			row, err := client.Row(context.Background(), pair, ref.Rows[0])
			if err != nil || row.Precision != "copy" || row.Outcome != "cleared" || !strings.HasSuffix(row.MatchBasis, tc.basis) {
				t.Fatalf("expected %s copy clearance: %+v, %v", tc.basis, row, err)
			}
			if slices.Contains(ref.Reasons, "before_predicate_clears") != (tc.basis == "+before_predicate") {
				t.Fatalf("unexpected objective reasons: %v", ref.Reasons)
			}
		})
	}
}

func (f sourceFixture) capturePair(t *testing.T, name, class string, passReceipts [][]byte,
	capture func(*testing.T, string, string, string) string,
) (string, string) {
	t.Helper()
	contextFile := filepath.Join(f.dir, name+"-context.json")
	var declaration map[string]any
	raw := readSourceFixture(t, f.declaration)
	if err := json.Unmarshal(raw, &declaration); err != nil {
		t.Fatal(err)
	}
	origin := map[string]any{"class": class}
	if passReceipts != nil {
		receipts := make([]map[string]string, 0, len(passReceipts))
		for _, pass := range passReceipts {
			receipts = append(receipts, map[string]string{
				"request_sha256":  digest([]byte("synthetic-request:" + digest(pass))),
				"response_sha256": digest(pass),
				"fixture_sha256":  f.hash,
			})
		}
		origin["feed_fixture"], origin["feed_fixture_file"], origin["feed_fixture_sha256"], origin["receipts"] = "synthetic-npm", f.corpusFile, f.hash, receipts
	}
	declaration["evidence_origin"] = origin
	writeSourceFixture(t, contextFile, encodeSourceFixture(t, declaration))

	before, after := "", ""
	for _, side := range []string{"before", "after"} {
		name := name + "-" + side
		target := filepath.Join(f.dir, name)
		if err := os.CopyFS(target, os.DirFS(f.input)); err != nil {
			t.Fatal(err)
		}
		lockPath := filepath.Join(target, "package-lock.json")
		var lock map[string]json.RawMessage
		if err := json.Unmarshal(readSourceFixture(t, lockPath), &lock); err != nil {
			t.Fatal(err)
		}
		var packages map[string]map[string]any
		if err := json.Unmarshal(lock["packages"], &packages); err != nil {
			t.Fatal(err)
		}
		packages["node_modules/b"]["dependencies"] = map[string]string{"vuln": "^1.0.0"}
		if side == "after" {
			for _, prefix := range []string{"node_modules/a", "node_modules/b"} {
				packages[prefix+"/node_modules/vuln"]["version"] = "1.1.0"
			}
		}
		lock["packages"] = encodeSourceFixture(t, packages)
		writeSourceFixture(t, lockPath, encodeSourceFixture(t, lock))
		if side == "before" {
			// Use identical synthetic detector bytes for both baseline passes.
			writeSourceFixture(t, filepath.Join(target, "prod.json"), f.before)
			before = capture(t, name, target, contextFile)
			continue
		}
		for _, pass := range []struct {
			name string
			data []byte
		}{{"all", f.afterAll}, {"prod", f.afterProd}} {
			writeSourceFixture(t, filepath.Join(target, pass.name+".json"), pass.data)
			writeSourceFixture(t, filepath.Join(target, pass.name+".exit"), []byte("0\n"))
		}
		after = capture(t, name, target, contextFile)
	}
	return before, after
}

func readSourceFixture(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func writeSourceFixture(t *testing.T, p string, data []byte) {
	t.Helper()
	if err := os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func encodeSourceFixture(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
