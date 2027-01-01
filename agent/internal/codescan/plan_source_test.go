package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadPlanSourceManifestAndSafety(t *testing.T) {
	source := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	findingsBytes := readTestFile(t, source, "findings.json")
	manifestBytes := readTestFile(t, source, "scan-run.json")

	t.Run("reads sibling scan-run.json and extracts target revision", func(t *testing.T) {
		const wantCommit = "10451a2a9892173b2bfd09e87a54298524e5a23c"
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "findings.json"), findingsBytes, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "scan-run.json"), manifestBytes, 0o600); err != nil {
			t.Fatal(err)
		}

		src, err := LoadPlanSource(filepath.Join(dir, "findings.json"))
		if err != nil {
			t.Fatalf("LoadPlanSource failed: %v", err)
		}
		if src.Commit != wantCommit {
			t.Errorf("Commit = %q, want %q", src.Commit, wantCommit)
		}
		if src.FindingsSHA256 != digest(findingsBytes) {
			t.Errorf("FindingsSHA256 = %q, want %q", src.FindingsSHA256, digest(findingsBytes))
		}
	})

	t.Run("rejects sibling scan-run.json with mismatched artifact digest", func(t *testing.T) {
		badManifest := editSharedCode(t, manifestBytes, func(m map[string]any) {
			artifact := m["artifact"].(map[string]any)
			artifact["sha256"] = strings.Repeat("0", 64)
		})
		var plain any
		if err := json.Unmarshal(badManifest, &plain); err != nil {
			t.Fatal(err)
		}
		encoded, err := canonical(plain)
		if err != nil {
			t.Fatal(err)
		}

		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "findings.json"), findingsBytes, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "scan-run.json"), encoded, 0o600); err != nil {
			t.Fatal(err)
		}

		if _, err := LoadPlanSource(filepath.Join(dir, "findings.json")); err == nil || !strings.Contains(err.Error(), "digest_mismatch") {
			t.Fatalf("expected digest_mismatch error, got %v", err)
		}
	})

	t.Run("rejects symlinked findings file", func(t *testing.T) {
		dir := t.TempDir()
		realPath := filepath.Join(dir, "real-findings.json")
		if err := os.WriteFile(realPath, findingsBytes, 0o600); err != nil {
			t.Fatal(err)
		}
		linkPath := filepath.Join(dir, "findings.json")
		if err := os.Symlink(realPath, linkPath); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadPlanSource(linkPath); err == nil {
			t.Fatal("expected LoadPlanSource to reject symlinked findings file")
		}
	})
}
