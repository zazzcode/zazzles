package nativecandidate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCaptureMatchesSealedInputs(t *testing.T) {
	r := fixtureRequest()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "raw"), 0700); err != nil {
		t.Fatal(err)
	}
	declared := map[string]any{"lineage": r.Lineage, "baseline_revision": r.Parent, "resolver": map[string]string{"executable": "npm", "version": "12.2.0"}, "runtime": []map[string]string{{"runtime": r.Runtime, "platform": r.Platform}}}
	origin := map[string]string{"class": "public_registry"}
	declared["evidence_origin"] = origin
	policy, _ := json.Marshal(origin)
	r.PolicyID = digest(policy)
	inputs := []map[string]any{}
	for _, in := range r.Inputs {
		inputs = append(inputs, map[string]any{"path": in.Path, "state": "present", "sha256": in.SHA256})
	}
	project := map[string]any{"dir": ".", "ecosystem": "npm", "inputs": inputs, "passes": []map[string]string{{"scope": "all"}, {"scope": "prod"}}}
	observed := map[string]any{"scope": "all", "inputs_stable": true, "assessed_at": r.AssessmentTime, "projects": []map[string]any{project}}
	capture := map[string]any{"schema": "zazzles.audit.comparison-context/v1", "kind": "capture", "declared": declared, "observed": observed}
	save := func() {
		t.Helper()
		data, err := json.Marshal(capture)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "raw/comparison-context.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	save()
	if err := checkCapture(root, r); err != nil {
		t.Fatal(err)
	}
	stale := r
	stale.AssessmentTime = "2025-01-01T00:00:00Z"
	if checkCapture(root, stale) == nil {
		t.Error("accepted stale assessment time")
	}
	equivalent := r
	equivalent.AssessmentTime = "2026-12-10T19:00:00-05:00"
	if err := checkCapture(root, equivalent); err != nil {
		t.Error(err)
	}
	wrongGroup := r
	wrongGroup.Groups = []string{"unreviewed"}
	if checkCapture(root, wrongGroup) == nil {
		t.Error("accepted uncaptured groups")
	}
	inputs[0]["sha256"] = digest(nil)
	save()
	if checkCapture(root, r) == nil {
		t.Fatal("accepted mismatched captured manifest")
	}
	inputs[0]["sha256"] = r.Inputs[0].SHA256
	project["inputs"] = append(inputs, map[string]any{"path": ".npmrc", "state": "present", "sha256": digest(nil)})
	save()
	if checkCapture(root, r) == nil {
		t.Fatal("ignored unsealed registry policy")
	}
	project["inputs"] = inputs
	other := map[string]any{"dir": "client", "ecosystem": "npm", "inputs": []map[string]any{{"path": "client/package-lock.json", "state": "present", "sha256": r.PolicyID}}}
	observed["projects"] = []map[string]any{project, other}
	php := map[string]any{"dir": "backend", "ecosystem": "php", "inputs": []map[string]any{{"path": "backend/composer.lock", "state": "present", "sha256": r.PolicyID}}}
	observed["projects"] = []map[string]any{project, php}
	save()
	if err := checkCapture(root, r); err != nil {
		t.Errorf("mixed project: %v", err)
	}
	observed["projects"] = []map[string]any{project, other}
	bad := r
	bad.Inputs = append(append([]Input(nil), r.Inputs...), Input{"client/package-lock.json", "lock", r.PolicyID})
	bad.AllowedPaths = []string{"client/package-lock.json"}
	save()
	if checkCapture(root, bad) == nil {
		t.Error("accepted sibling lock as selected project write")
	}
	observed["projects"] = []map[string]any{project}
	declared["lineage"] = "another"
	save()
	if checkCapture(root, r) == nil {
		t.Fatal("accepted different lineage")
	}
}
