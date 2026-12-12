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
}

func TestFrozenPassReceiptCoverage(t *testing.T) {
	req, _ := frozenAuditPair(t)
	manifest := filepath.Join(req.AfterBundle, "raw", "run.json")
	name := filepath.Join(req.AfterBundle, "raw", "comparison-context.json")
	manifestBytes, contextBytes := mustRead(t, manifest), mustRead(t, name)
	for _, tc := range []struct {
		name  string
		edit  func(origin, project map[string]any, receipts []any)
		valid bool
	}{
		{"reordered distinct receipts", func(_, _ map[string]any, receipts []any) {
			receipts[0], receipts[1] = receipts[1], receipts[0]
		}, true},
		{"missing receipt", func(origin, _ map[string]any, receipts []any) {
			origin["receipts"] = receipts[:1]
		}, false},
		{"duplicate request", func(_, _ map[string]any, receipts []any) {
			receipts[1] = receipts[0]
		}, false},
		{"excess receipt with matching response", func(origin, _ map[string]any, receipts []any) {
			origin["receipts"] = append(receipts, map[string]any{
				"request_sha256":  strings.Repeat("1", 64),
				"response_sha256": receipts[0].(map[string]any)["response_sha256"],
				"fixture_sha256":  origin["feed_fixture_sha256"],
			})
		}, false},
		{"unrelated receipt response", func(_, _ map[string]any, receipts []any) {
			receipts[1].(map[string]any)["response_sha256"] = strings.Repeat("1", 64)
		}, false},
		{"wrong receipt fixture", func(_, _ map[string]any, receipts []any) {
			receipts[1].(map[string]any)["fixture_sha256"] = strings.Repeat("1", 64)
		}, false},
		{"substituted observed scope", func(_, project map[string]any, _ []any) {
			passes := project["passes"].([]any)
			passes[1].(map[string]any)["scope"] = passes[0].(map[string]any)["scope"]
		}, false},
		{"substituted observed project", func(_, project map[string]any, _ []any) {
			project["dir"] = "unrelated"
		}, false},
		{"substituted observed response", func(_, project map[string]any, _ []any) {
			project["passes"].([]any)[1].(map[string]any)["response_sha256"] = strings.Repeat("1", 64)
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var captured, record map[string]any
			if err := json.Unmarshal(contextBytes, &captured); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(manifestBytes, &record); err != nil {
				t.Fatal(err)
			}
			origin := captured["declared"].(map[string]any)["evidence_origin"].(map[string]any)
			receipts := origin["receipts"].([]any)
			if len(receipts) != 2 || receipts[0].(map[string]any)["response_sha256"] != receipts[1].(map[string]any)["response_sha256"] {
				t.Fatal("the fixture must contain identical all and production responses")
			}
			project := captured["observed"].(map[string]any)["projects"].([]any)[0].(map[string]any)
			tc.edit(origin, project, receipts)
			writeJSON(t, name, captured)
			record["comparison_context"].(map[string]any)["sha256"] = sum(mustRead(t, name))
			writeJSON(t, manifest, record)
			if err := ValidateBaselineContext(req.AfterBundle, sum(mustRead(t, manifest)), *req.Context); (err == nil) != tc.valid {
				t.Errorf("baseline validation valid=%v, error=%v", tc.valid, err)
			}
			changed := req
			var err error
			_, changed.AfterID, err = Discover(req.BeforeBundle, req.AfterBundle)
			if err != nil {
				t.Fatal(err)
			}
			out, err := Compare(changed)
			if tc.valid && (err != nil || !out.Qualified) || !tc.valid && (err == nil || len(out.Parts) != 0 || out.Qualified) {
				t.Errorf("comparison valid=%v, error=%v, parts=%d, qualified=%v", tc.valid, err, len(out.Parts), out.Qualified)
			}
		})
	}
}

func TestUnpinnedFrozenComparisonIsDescriptive(t *testing.T) {
	req, _ := frozenAuditPair(t)
	req.Context = nil
	out, err := Compare(req)
	if err != nil || out.Qualified || len(out.Cleared) != 1 {
		t.Fatalf("unpinned comparison: error=%v, qualified=%v, clears=%v", err, out.Qualified, out.Cleared)
	}
}
