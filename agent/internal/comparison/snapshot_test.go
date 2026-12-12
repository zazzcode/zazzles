package comparison

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotUsesOnlyReferencedRawEvidence(t *testing.T) {
	req, _ := frozenAuditPair(t)
	unrelated := filepath.Join(req.BeforeBundle, "raw", "unrelated")
	if err := os.Mkdir(unrelated, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(req.BeforeBundle, "findings.json"), filepath.Join(unrelated, "symlink")); err != nil {
		t.Fatal(err)
	}
	out, err := Compare(req)
	if err != nil || !out.Qualified || len(out.Cleared) != 1 {
		t.Fatalf("unrelated raw entry affected comparison: %v, %v", out.Qualified, err)
	}
}

func TestSnapshotLegacyRawLayout(t *testing.T) {
	legacy := filepath.Join(auditTestData, "recommendations", "legacy08", "raw")
	current := filepath.Join(auditTestData, "recommendations", "bundle")
	s, err := captureBundle(legacy, t.TempDir())
	if err != nil || s.findings != legacyFindings || !validDigest(s.digests[s.findings]) {
		t.Fatalf("legacy findings path = %q, %v", s.findings, err)
	}
	a, b, err := Discover(legacy, current)
	if err != nil || !validID(a, "s-") || !validID(b, "s-") || a == b {
		t.Fatalf("legacy and current side IDs = %q, %q, %v", a, b, err)
	}
}

func TestSnapshotAggregateLimits(t *testing.T) {
	req, _ := frozenAuditPair(t)
	run := mustRead(t, filepath.Join(req.BeforeBundle, "raw", "run.json"))
	findings := mustRead(t, filepath.Join(req.BeforeBundle, "findings.json"))
	for name, tc := range map[string]snapshotLimits{
		"file count": {files: 1, bytes: 1 << 20},
		"byte":       {files: 100, bytes: int64(max(len(run), len(findings)))},
	} {
		_, err := captureBoundedBundle(req.BeforeBundle, t.TempDir(), tc)
		if err == nil || !strings.Contains(err.Error(), "aggregate snapshot "+name+" limit") {
			t.Errorf("%s limit error = %v", name, err)
		}
	}
}

func TestSnapshotRejectsMissingOrLinkedReference(t *testing.T) {
	req, _ := frozenAuditPair(t)
	evidence := filepath.Join(req.BeforeBundle, "raw", "comparison-context.json")
	moved := filepath.Join(t.TempDir(), "capture.json")
	if err := os.Rename(evidence, moved); err != nil {
		t.Fatal(err)
	}
	if out, err := Compare(req); err == nil || len(out.Parts) != 0 {
		t.Fatalf("missing referenced capture accepted: %+v, %v", out, err)
	}
	if err := os.Symlink(moved, evidence); err != nil {
		t.Fatal(err)
	}
	if out, err := Compare(req); err == nil || len(out.Parts) != 0 {
		t.Fatalf("linked referenced capture accepted: %+v, %v", out, err)
	}
}

func TestValidateBaselineContext(t *testing.T) {
	req, _ := frozenAuditPair(t)
	manifest := filepath.Join(req.BeforeBundle, "raw", "run.json")
	digest := sum(mustRead(t, manifest))
	if err := ValidateBaselineContext(req.BeforeBundle, digest, *req.Context); err != nil {
		t.Fatal(err)
	}
	wrong := *req.Context
	wrong.FeedFixture += "-alternate"
	if err := ValidateBaselineContext(req.BeforeBundle, digest, wrong); err == nil {
		t.Fatal("accepted a different declared fixture")
	}
	if err := ValidateBaselineContext(req.AfterBundle, digest, *req.Context); err == nil {
		t.Fatal("accepted a substituted manifest with the same fixture")
	}

	name := filepath.Join(req.BeforeBundle, "raw", "comparison-context.json")
	var captured struct {
		Schema   string         `json:"schema"`
		Kind     string         `json:"kind"`
		Declared map[string]any `json:"declared"`
		Observed map[string]any `json:"observed"`
	}
	if err := json.Unmarshal(mustRead(t, name), &captured); err != nil {
		t.Fatal(err)
	}
	// Keep the declared and independently observed fixture digests pinned.
	// A receipt for unrelated detector output cannot qualify the source.
	origin := captured.Declared["evidence_origin"].(map[string]any)
	receipts := origin["receipts"].([]any)
	for _, receipt := range receipts {
		receipt.(map[string]any)["response_sha256"] = strings.Repeat("1", 64)
	}
	writeJSON(t, name, captured)
	var record map[string]any
	if err := json.Unmarshal(mustRead(t, manifest), &record); err != nil {
		t.Fatal(err)
	}
	record["comparison_context"].(map[string]any)["sha256"] = sum(mustRead(t, name))
	writeJSON(t, manifest, record)
	if err := ValidateBaselineContext(req.BeforeBundle, sum(mustRead(t, manifest)), *req.Context); err == nil {
		t.Fatal("accepted a declared and observed fixture without matching detector receipts")
	}
}
