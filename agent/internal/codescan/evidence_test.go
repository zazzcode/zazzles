package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestIntakeSavedEvidenceAndDispatch(t *testing.T) {
	t.Parallel()
	fixture := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference")
	for _, tc := range []struct {
		name, label string
		mutate      func(map[string]any)
	}{
		{"unresolved_with_callable", "before", func(r map[string]any) { firstObject(r, "dispatch_bindings")["resolution"] = "unresolved" }},
		{"partial_without_gap", "before", func(r map[string]any) { firstObject(r, "dispatch_bindings")["resolution"] = "partial" }},
		{"negative_dispatch_stage", "before", func(r map[string]any) { firstObject(r, "dispatch_bindings")["stage"] = -1 }},
		{"missing_dispatch_mechanism", "before", func(r map[string]any) { delete(firstObject(r, "dispatch_bindings"), "mechanism") }},
		{"missing_sink", "after", func(r map[string]any) { delete(firstObject(r, "uses"), "sink") }},
		{"wrong_nested_evidence_hash", "after", func(r map[string]any) {
			complete := firstObject(r, "uses")["completeness"].(map[string]any)
			firstObject(complete["evidence"].(map[string]any), "bound_parameters")["sha256"] = "0000000000000000000000000000000000000000000000000000000000000000"
		}},
	} {
		for _, paired := range []bool{false, true} {
			testName := tc.name + "/standalone"
			if paired {
				testName = tc.name + "/paired"
			}
			t.Run(testName, func(t *testing.T) {
				dir := copyCoveragePair(t, filepath.Join(fixture, tc.label), func(map[string]any) {})
				rewriteEvidencePair(t, dir, paired, tc.mutate)
				assertInvalidCoveragePair(t, dir)
			})
		}
	}
	symfony := filepath.Join("..", "..", "..", "scan", "testdata", "saved-reports", "vuln-symfony")
	t.Run("incompatible_linked_payload", func(t *testing.T) {
		dir := t.TempDir()
		raw, err := os.ReadFile(filepath.Join(symfony, "findings.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "findings.json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
		rewriteEvidencePair(t, dir, false, func(r map[string]any) {
			joins := map[string]bool{}
			for _, f := range r["findings"].([]any) {
				f := f.(map[string]any)
				if x, ok := f["linked_use_ids"].([]any); ok && len(x) > 0 {
					joins[f["use_id"].(string)] = true
				}
			}
			for _, u := range r["uses"].([]any) {
				u := u.(map[string]any)
				if u["kind"] == "authorization_candidate" && joins[u["id"].(string)] {
					u["pollution"] = map[string]any{}
					return
				}
			}
			t.Fatal("fixture has no reciprocal authorization endpoint")
		})
		assertInvalidCoveragePair(t, dir)
	})
	t.Run("historical_partial_and_unresolved_dispatches", func(t *testing.T) {
		if _, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: symfony}); err != nil {
			t.Fatal(err)
		}
	})
}

func firstObject(r map[string]any, key string) map[string]any {
	return r[key].([]any)[0].(map[string]any)
}

func rewriteEvidencePair(t *testing.T, dir string, paired bool, mutate func(map[string]any)) {
	t.Helper()
	edit := func(name string, change func(map[string]any)) []byte {
		t.Helper()
		path := filepath.Join(dir, name)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if err = json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		change(v)
		encoded, err := canonical(v)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, encoded, 0600); err != nil {
			t.Fatal(err)
		}
		return encoded
	}
	changed := edit("findings.json", mutate)
	if !paired {
		if err := os.Remove(filepath.Join(dir, "scan-run.json")); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return
	}
	edit("scan-run.json", func(v map[string]any) {
		a := v["artifact"].(map[string]any)
		a["bytes"], a["sha256"] = len(changed), digest(changed)
	})
}
