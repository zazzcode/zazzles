package nativecandidate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBatchAuditRotatedGate(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		wrongSide    bool
	}{
		{name: "both comparisons pass"},
		{name: "covering original clear reapplied", reason: "new_advisories"},
		{name: "checkpoint production reach expands", reason: "affected_production_reach_expanded"},
		{name: "incompatible checkpoint evidence", reason: "no_common_frozen_source"},
		{name: "substituted candidate side", wrongSide: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			contextFile := filepath.Join(dir, "pinned-context.json")
			tree := filepath.Join(dir, "candidate")
			start := batchState{Bundle: filepath.Join(dir, "start"), ID: batchAuditTestID("a"), Tree: tree}
			initial := batchState{Bundle: filepath.Join(dir, "original"), ID: batchAuditTestID("b")}
			checkpoint := batchState{Bundle: filepath.Join(dir, "checkpoint"), ID: batchAuditTestID("c")}
			trial := batchState{Tree: tree, ID: batchAuditTestID("d")}
			fixed := batchAuditTestRow("cleared", "c-fixed")
			open := batchAuditTestRow("remaining", "c-open")
			candidateID := trial.ID
			if tc.wrongSide {
				candidateID = batchAuditTestID("f")
			}
			checkpointOpen := open
			if tc.reason == "new_advisories" {
				checkpointOpen = batchAuditTestRow("new", "c-open")
			}
			batchAuditTestGate(t, dir, "start", start.ID, start.ID, "no_common_frozen_source", open)
			batchAuditTestGate(t, dir, "original", initial.ID, trial.ID, "", fixed, open)
			batchAuditTestGate(t, dir, "checkpoint", checkpoint.ID, candidateID, tc.reason, checkpointOpen)
			batchAuditTestGate(t, dir, "trial", trial.ID, trial.ID, "", open)

			binary := filepath.Join(dir, "audit")
			script := fmt.Sprintf(`#!/bin/sh
case "$1" in
	run)
		[ "$2" = "--frozen-input" ] &&
		[ "$3" = "--comparison-context" ] && [ "$4" = '%s' ] &&
		[ "$5" = "--target" ] && [ "$6" = '%s' ] &&
		[ "$7" = "--out" ] && [ "$#" = 8 ] && /bin/mkdir "$8" || exit 90 ;;
	compare)
		[ "$2" = "--before" ] && [ "$4" = "--after" ] &&
		[ "$6" = "--gate" ] && [ "$7" = "--format" ] &&
		[ "$8" = "jsonl" ] && [ "$#" = 8 ] || exit 91
		case "$3" in
			'%s') [ "$3" = "$5" ] || exit 92; fixture=start ;;
			'%s') fixture=original ;;
			'%s') fixture=checkpoint ;;
			*/bundle) [ "$3" = "$5" ] || exit 93; fixture=trial ;;
			*) exit 94 ;;
		esac
		/bin/cat '%s'/"$fixture".jsonl
		if [ -s '%s'/"$fixture".hold ]; then
			/bin/cat '%s'/"$fixture".hold >&2
			exit 4
		fi ;;
	*) exit 95 ;;
esac
`, contextFile, tree, start.Bundle, initial.Bundle, checkpoint.Bundle, dir, dir, dir)
			if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			auditor := batchAuditor{
				client: AuditClient{Binary: binary}, binarySHA256: digest([]byte(script)),
				contextFile: contextFile, output: dir, startID: start.ID,
			}
			gotState, got, err := auditor.assess(context.Background(), initial, checkpoint, trial)
			if tc.wrongSide || tc.reason == "no_common_frozen_source" {
				if err == nil {
					t.Fatal("incompatible comparison was accepted")
				}
			} else if err != nil || gotState.ID != trial.ID || got.Reason != tc.reason ||
				got.Retry != (tc.reason != "") || !slices.Equal(got.Cleared, []string{".|npm|c-fixed|GHSA-fixture@npm/pkg"}) ||
				!slices.Equal(got.Remaining, []batchResidual{{ID: ".|npm|c-open|GHSA-fixture@npm/pkg", Reason: "remaining"}}) {
				t.Fatalf("assessment = %+v, state = %+v, error = %v", got, gotState, err)
			}
			for _, name := range []string{"trial-self.jsonl", "original.jsonl", "checkpoint.jsonl"} {
				info, err := os.Stat(filepath.Join(filepath.Dir(gotState.Bundle), name))
				if err != nil || info.Mode().Perm()&0077 != 0 {
					t.Fatalf("missing private gate evidence %s: %v", name, err)
				}
			}
			local, remaining, err := auditor.baseline(context.Background(), batchState{
				Tree: tree, Bundle: start.Bundle, ID: trial.ID,
			})
			if err != nil || local.ID != trial.ID || len(remaining) != 1 {
				t.Fatalf("baseline = %+v, residuals = %+v, error = %v", local, remaining, err)
			}
			_, _, err = auditor.baseline(context.Background(), batchState{Tree: tree, Bundle: start.Bundle, ID: initial.ID})
			if err == nil {
				t.Fatal("baseline accepted a substituted expected local side")
			}
			auditor.binarySHA256 = strings.Repeat("1", 64)
			_, _, err = auditor.assess(context.Background(), initial, checkpoint, trial)
			if err == nil {
				t.Fatal("batch Audit accepted a substituted executable")
			}
		})
	}
}

func batchAuditTestID(s string) string { return "s-" + strings.Repeat(s, 64) }

func batchAuditTestRow(outcome, unit string) map[string]any {
	const advisory = "GHSA-fixture@npm/pkg"
	before, after := []string{advisory}, []string{advisory}
	switch outcome {
	case "new":
		before = nil
	case "cleared":
		after = nil
	}
	return map[string]any{
		"kind": "advisory", "schema": "zazzles.audit.comparison/v1", "id": "r-" + digest([]byte(unit)),
		"project": map[string]string{"dir": ".", "ecosystem": "npm"}, "precision": "copy", "outcome": outcome,
		"advisory": map[string]string{"key": advisory},
		"before":   map[string]any{"units": []map[string]string{{"id": unit}}, "affected": before},
		"after":    map[string]any{"units": []map[string]string{{"id": unit}}, "affected": after},
	}
}

func batchAuditTestGate(t *testing.T, dir, label, beforeID, afterID, reason string, rows ...map[string]any) {
	t.Helper()
	var detail []byte
	counts := map[string]int{"new": 0, "inconclusive": 0, "cleared": 0, "remaining": 0}
	for _, row := range rows {
		line, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		detail = append(append(detail, line...), '\n')
		counts[row["outcome"].(string)]++
	}
	summary := map[string]any{
		"schema": "zazzles.audit.comparison/v1", "kind": "summary", "algorithm": "audit-compare-1",
		"before_id": beforeID, "after_id": afterID, "comparison_id": "x-" + digest([]byte(label)),
		"status": "complete", "detail_sha256": digest(detail), "detail_count": len(rows),
		"binding": map[string]string{
			"status": "bound", "before_provenance": "manifest", "after_provenance": "manifest",
		},
		"counts": map[string]any{"advisory_transitions": map[string]any{"whole": counts}},
	}
	if err := os.WriteFile(filepath.Join(dir, label+".jsonl"), append(append(encodeSourceFixture(t, summary), '\n'), detail...), 0600); err != nil {
		t.Fatal(err)
	}
	if reason != "" {
		hold := encodeSourceFixture(t, map[string]any{"error": "promotion_held", "reasons": []string{reason}})
		if err := os.WriteFile(filepath.Join(dir, label+".hold"), hold, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
