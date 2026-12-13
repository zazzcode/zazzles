package codescan

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRequestValidation(t *testing.T) {
	bundle, err := filepath.Abs("../../../scan/testdata/remediation/shared-helper/reference/before")
	if err != nil {
		t.Fatal(err)
	}
	requestFile := filepath.Join(t.TempDir(), "request.json")
	run := func(t *testing.T, req map[string]any, want int) []byte {
		t.Helper()
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(requestFile, raw, 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		code, err := Run(requestFile, &out)
		if code != want || (err != nil) != (want == 1) || (out.Len() == 0) != (want == 1) {
			t.Fatalf("code=%d err=%v stdout_bytes=%d; want code=%d", code, err, out.Len(), want)
		}
		return out.Bytes()
	}
	raw, err := os.ReadFile(filepath.Join(bundle, "scan-run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved manifest
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	bind := func() map[string]any {
		data, err := json.Marshal(saved.Scope.Applied)
		if err != nil {
			t.Fatal(err)
		}
		var scope map[string]any
		if err := json.Unmarshal(data, &scope); err != nil {
			t.Fatal(err)
		}
		return map[string]any{
			"schema": Schema, "mode": "bind", "bundle_dir": bundle, "repository": filepath.Join(t.TempDir(), "missing"),
			"repository_id": str(saved.Target.RepositoryID), "revision": str(saved.Target.Revision), "tree": str(saved.Target.Tree),
			"findings_sha256": saved.Artifact.Digest, "manifest_sha256": digest(raw),
			"scanner_sha256": str(saved.Producer.Binary), "scope_sha256": saved.Scope.Digest,
			"inputs_sha256": saved.Target.InputsSHA256, "objective_sha256": strings.Repeat("a", 64),
			"run_id": "test-run", "expected_scope": scope,
		}
	}
	for _, key := range []string{"repository", "repository_id", "run_id", "revision", "findings_sha256"} {
		t.Run("inspect_"+key, func(t *testing.T) {
			run(t, map[string]any{"schema": Schema, "mode": "inspect", "bundle_dir": bundle, key: ""}, 1)
		})
	}
	for _, tc := range []struct {
		key   string
		value any
	}{
		{"runners", []string{"bogus"}},
		{"entry_kind", "unknown"},
		{"route", "//not-a-route"},
		{"discovery_limit", 1001},
		{"check_ids", []string{"../unsafe"}},
		{"selected_entries", []string{"../unsafe"}},
		{"exclusions", []map[string]any{{"stage": "invented", "path": "safe", "entry_id": nil, "reason": "skipped_directory"}}},
		{"exclusions", []map[string]any{{"stage": "walk", "path": "../unsafe", "entry_id": nil, "reason": "skipped_directory"}}},
		{"exclusions", []map[string]any{{"stage": "walk", "path": "nested", "entry_id": "entry", "reason": "skipped_directory"}}},
	} {
		t.Run("bind_"+tc.key, func(t *testing.T) {
			req := bind()
			req["expected_scope"].(map[string]any)[tc.key] = tc.value
			run(t, req, 1)
		})
	}
	t.Run("bind_missing_entry_id", func(t *testing.T) {
		req := bind()
		delete(req["expected_scope"].(map[string]any), "entry_id")
		run(t, req, 1)
	})
	t.Run("bind_valid_different_scope", func(t *testing.T) {
		req := bind()
		req["expected_scope"].(map[string]any)["runners"] = []string{"javascript"}
		var result Intake
		if err := json.Unmarshal(run(t, req, 2), &result); err != nil {
			t.Fatal(err)
		}
		if result.Binding != "held" || !slices.Contains(result.Holds, Hold{Subject: "binding", Reason: "scope_unknown"}) {
			t.Fatalf("binding=%q holds=%v; want scope_unknown hold", result.Binding, result.Holds)
		}
	})
}
