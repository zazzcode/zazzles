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

func checkAuditSourceBases(t *testing.T, client AuditClient, fixtures string, capture func(string, string, string) string, run func(...string) []byte) {
	t.Helper()
	dir := t.TempDir()
	read := func(p string) []byte {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	write := func(p string, data []byte) {
		t.Helper()
		if err := os.WriteFile(p, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	encode := func(v any) []byte {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	source := filepath.Join(fixtures, "npm/base")
	beforeReport := read(filepath.Join(source, "all.json"))
	afterAll := []byte(`{"auditReportVersion":2,"vulnerabilities":{},"metadata":{"vulnerabilities":{"high":0}}}`)
	afterProd := append(slices.Clone(afterAll), '\n')
	// Treat the exact stub detector responses as the fixture corpus. Extra
	// provider/registry metadata would still be required for a native trial.
	corpus := encode([][]byte{beforeReport, afterAll, afterProd})
	corpusFile := filepath.Join(dir, "corpus.json")
	write(corpusFile, corpus)
	hash := digest(corpus)
	for _, tc := range []struct {
		name, class, source, basis string
		passReceipts               [][]byte
	}{
		{"frozen", "frozen_fixture", "complete", "+frozen_source", [][]byte{beforeReport, afterAll, afterProd}},
		{"unmatched-prod", "frozen_fixture", "partial", "+before_predicate", [][]byte{beforeReport, afterAll}},
		{"live-basis", "public_registry", "partial", "+before_predicate", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			contextFile := filepath.Join(dir, tc.name+"-context.json")
			var declaration map[string]any
			raw := read(filepath.Join(fixtures, "contexts/npm.json"))
			if err := json.Unmarshal(raw, &declaration); err != nil {
				t.Fatal(err)
			}
			origin := map[string]any{"class": tc.class}
			if tc.passReceipts != nil {
				receipts := make([]map[string]string, 0, len(tc.passReceipts))
				for _, pass := range tc.passReceipts {
					receipts = append(receipts, map[string]string{
						"request_sha256":  digest([]byte("synthetic-request:" + digest(pass))),
						"response_sha256": digest(pass),
						"fixture_sha256":  hash,
					})
				}
				origin["feed_fixture"], origin["feed_fixture_file"], origin["feed_fixture_sha256"], origin["receipts"] = "synthetic-npm", corpusFile, hash, receipts
			}
			declaration["evidence_origin"] = origin
			write(contextFile, encode(declaration))

			before, after := "", ""
			for _, side := range []string{"before", "after"} {
				name := tc.name + "-" + side
				target := filepath.Join(dir, name)
				if err := os.CopyFS(target, os.DirFS(source)); err != nil {
					t.Fatal(err)
				}
				lockPath := filepath.Join(target, "package-lock.json")
				var lock map[string]json.RawMessage
				if err := json.Unmarshal(read(lockPath), &lock); err != nil {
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
				lock["packages"] = encode(packages)
				write(lockPath, encode(lock))
				if side == "before" {
					// Use identical synthetic detector bytes for both baseline passes.
					write(filepath.Join(target, "prod.json"), beforeReport)
					before = capture(name, target, contextFile)
					continue
				}
				for _, pass := range []struct {
					name string
					data []byte
				}{{"all", afterAll}, {"prod", afterProd}} {
					write(filepath.Join(target, pass.name+".json"), pass.data)
					write(filepath.Join(target, pass.name+".exit"), []byte("0\n"))
				}
				after = capture(name, target, contextFile)
			}
			var header struct {
				BeforeID string `json:"before_id"`
				Coverage []struct{ Dimension, Status string }
			}
			raw = run("compare", "--before", before, "--after", after, "--format", "summary")
			if err := json.Unmarshal(raw, &header); err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(header.Coverage, func(c struct{ Dimension, Status string }) bool {
				return c.Dimension == "source" && c.Status == tc.source
			}) {
				t.Fatalf("source coverage = %+v, expected %s", header.Coverage, tc.source)
			}
			objective := filepath.Join(dir, tc.name+"-objective.json")
			write(objective, encode(map[string]any{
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
