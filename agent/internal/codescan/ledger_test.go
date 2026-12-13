package codescan

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCarryCurrentNamespace(t *testing.T) {
	beforePath := sharedHelperReferencePath("before")
	before := mustCarryCapture(t, beforePath)
	afterPath := sharedHelperReferencePath("after")
	after := mustCarryCapture(t, afterPath)
	beforeRow := currentCarryRow(before, beforePath)
	afterRow := currentCarryRow(after, afterPath)

	t.Run("changed capture under same run", func(t *testing.T) {
		req := currentBindRequest(t, after, afterPath, afterRow.Origin)
		req.CarryForward = []CarryRequest{beforeRow}
		requireIntakeRejected(t, req, "invalid_reference", "inconsistent")
	})
	t.Run("different objective under same run", func(t *testing.T) {
		req := currentBindRequest(t, before, beforePath, beforeRow.Origin)
		req.ObjectiveSHA256 = strings.Repeat("a", 64)
		req.CarryForward = []CarryRequest{beforeRow}
		requireIntakeRejected(t, req, "invalid_reference", "inconsistent")
	})
	t.Run("held capture disagrees despite matching job pins", func(t *testing.T) {
		req := currentBindRequest(t, before, afterPath, beforeRow.Origin)
		req.CarryForward = []CarryRequest{beforeRow}
		requireIntakeRejected(t, req, "invalid_reference", "inconsistent")
	})
	t.Run("same observation under a distinct run", func(t *testing.T) {
		req := currentBindRequest(t, before, beforePath, beforeRow.Origin)
		req.RunID = "later-job"
		req.CarryForward = []CarryRequest{beforeRow}
		got, err := Inspect(req)
		if err != nil || len(got.CarryForward) != 1 || got.CarryForward[0].State != "retained" ||
			str(got.Pins.RunID) == str(got.CarryForward[0].Origin.RunID) {
			t.Fatalf("distinct run should retain the same-byte capture: %v", err)
		}
	})
	t.Run("exact current namespace", func(t *testing.T) {
		req := currentBindRequest(t, before, beforePath, beforeRow.Origin)
		req.CarryForward = []CarryRequest{beforeRow}
		got, err := Inspect(req)
		if err != nil || len(got.CarryForward) != 1 || got.CarryForward[0].State != "retained" {
			t.Fatalf("identical current capture may be retained: %v", err)
		}
	})
}

func TestCarryCurrentRepository(t *testing.T) {
	beforePath := sharedHelperReferencePath("before")
	foreignPath := withCarryRepository(t, beforePath, "fixture-repository-B")
	foreign := mustCarryCapture(t, foreignPath)
	row := currentCarryRow(foreign, foreignPath)
	req := Request{Schema: Schema, Mode: "inspect", BundleDir: beforePath,
		RepositoryID: "fixture-repository-B", CarryForward: []CarryRequest{row}}
	t.Run("foreign manifest identity", func(t *testing.T) {
		requireIntakeRejected(t, req, "invalid_reference", "repository")
	})
	t.Run("manifestless inspection", func(t *testing.T) {
		standalone := t.TempDir()
		writeCarryFixture(t, standalone, "findings.json", readCarryFixture(t, beforePath, "findings.json"))
		req.BundleDir = standalone
		got, err := Inspect(req)
		if err != nil || got.Binding != "inspection" || got.Pins.RepositoryID != nil || len(got.CarryForward) != 1 ||
			got.CarryForward[0].State != "retained" {
			t.Fatalf("manifestless inspection must remain unbound: %v", err)
		}
	})
}

func TestIntakeRejectsUnsafeRepositoryLabel(t *testing.T) {
	path := withCarryRepository(t, sharedHelperReferencePath("before"), "/private/intake-root-canary")
	requireIntakeRejected(t, Request{Schema: Schema, Mode: "inspect", BundleDir: path}, "invalid_schema", "repository")
}

func requireIntakeRejected(t *testing.T, req Request, codeClass, message string) {
	t.Helper()
	raw, err := canonical(req)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeCarryFixture(t, dir, "request.json", raw)
	var out bytes.Buffer
	code, err := Run(filepath.Join(dir, "request.json"), &out)
	if code != 1 || out.Len() != 0 || err == nil || !strings.HasPrefix(err.Error(), codeClass+":") ||
		!strings.Contains(err.Error(), message) || strings.Contains(err.Error(), "intake-root-canary") {
		t.Fatalf("want redacted atomic %s rejection, got exit %d, %d output bytes, error %v", message, code, out.Len(), err)
	}
}

func currentBindRequest(t *testing.T, c capture, path string, p Pins) Request {
	t.Helper()
	return Request{Schema: Schema, Mode: "bind", BundleDir: path, Repository: t.TempDir(), RepositoryID: str(p.RepositoryID),
		RunID: str(p.RunID), Revision: str(p.Revision), Tree: str(p.Tree), FindingsSHA256: p.FindingsSHA256,
		ManifestSHA256: str(p.ManifestSHA256), ScannerSHA256: str(p.ScannerSHA256), ScopeSHA256: str(p.ScopeSHA256),
		InputsSHA256: str(p.InputsSHA256), ObjectiveSHA256: str(p.ObjectiveSHA256), ExpectedScope: &c.manifest.Scope.Applied}
}

func currentCarryRow(c capture, path string) CarryRequest {
	p := c.pins()
	p.RunID, p.ObjectiveSHA256 = nonempty("current-job"), nonempty(strings.Repeat("f", 64))
	item := c.items[0]
	return CarryRequest{OriginBundleDir: &path, Origin: p,
		WorkID: item.WorkID, FindingID: item.FindingID, ClaimKind: item.Kind, UseID: item.UseID,
		EntryID: item.EntryID, InvocationContextID: item.InvocationContextID, DispatchBindingID: item.DispatchBindingID}
}

func mustCarryCapture(t *testing.T, path string) capture {
	t.Helper()
	c, err := loadCapture(path, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func sharedHelperReferencePath(phase string) string {
	return filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", phase)
}

func withCarryRepository(t *testing.T, source, repository string) string {
	t.Helper()
	path := t.TempDir()
	writeCarryFixture(t, path, "findings.json", readCarryFixture(t, source, "findings.json"))
	var receipt map[string]any
	if err := json.Unmarshal(readCarryFixture(t, source, "scan-run.json"), &receipt); err != nil {
		t.Fatal(err)
	}
	receipt["target"].(map[string]any)["repository_id"] = repository
	wire, err := canonical(receipt)
	if err != nil {
		t.Fatal(err)
	}
	writeCarryFixture(t, path, "scan-run.json", wire)
	return path
}

func readCarryFixture(t *testing.T, dir, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeCarryFixture(t *testing.T, dir, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		t.Fatal(err)
	}
}
