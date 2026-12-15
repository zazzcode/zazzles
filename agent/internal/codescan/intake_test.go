package codescan

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResponseBoundary(t *testing.T) {
	row := Item{FindingID: strings.Repeat("a", 512)}
	result := Intake{Schema: Schema, Kind: "intake", Binding: "inspection", Items: []Item{row, row}, Holds: []Hold{}, CarryForward: []CarryResult{}, NextSteps: []string{}}
	expected, err := canonical(result)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := encodeIntake(result, len(expected))
	if err != nil || !bytes.Equal(raw, expected) {
		t.Fatalf("exact bound: %v", err)
	}
	if raw, err = encodeIntake(result, len(expected)-1); err == nil || raw != nil || !strings.Contains(err.Error(), "size_limit") {
		t.Fatalf("one-over bound returned %d bytes and %v", len(raw), err)
	}
}

func TestRequestBoundary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "intake.json")
	content := []byte(`{"schema":"zazzles.agent.scan-intake/v1","mode":"inspect","bundle_dir":"bundle"}`)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	p := bytes.Repeat([]byte{' '}, maxRequest-len(content))
	if _, err = io.Copy(f, io.MultiReader(bytes.NewReader(content), bytes.NewReader(p))); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if req, err := readRequest(path); err != nil || req.Mode != "inspect" {
		t.Fatalf("exact bound: %v", err)
	}
	f, err = os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write([]byte{' '})
	if err := errors.Join(err, f.Close()); err != nil {
		t.Fatal(err)
	}
	if _, err := readRequest(path); err == nil || !strings.Contains(err.Error(), "size_limit") {
		t.Fatalf("one-over bound: %v", err)
	}
}

func TestCarryCacheRetainsRequestedItems(t *testing.T) {
	path := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	original, err := loadCapture(path, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	if len(original.items) != 2 {
		t.Fatal("expected two distinct fixture works")
	}
	item := original.items[0]
	keep := retainCarryOrigin(original, map[string]struct{}{item.WorkID: {}})
	if len(keep.items) != 1 || keep.items[item.WorkID].FindingID != item.FindingID {
		t.Fatal("cache held unrequested item or lost requested projection")
	}
	original.items[0].FindingID = "overwritten"
	if keep.items[item.WorkID].FindingID != item.FindingID {
		t.Fatal("cached item aliases original backing array")
	}

	makeRow := func(run string, item Item) CarryRequest {
		pins := original.pins()
		pins.RunID = nonempty(run)
		pins.ObjectiveSHA256 = nonempty(strings.Repeat("f", 64))
		return CarryRequest{OriginBundleDir: &path, Origin: pins, WorkID: item.WorkID, FindingID: item.FindingID,
			UseID: item.UseID, EntryID: item.EntryID, InvocationContextID: item.InvocationContextID, DispatchBindingID: item.DispatchBindingID, ClaimKind: item.Kind}
	}
	req := Request{RepositoryID: str(keep.pins.RepositoryID)}
	for i := 0; i < 128; i++ {
		run := fmt.Sprintf("origin-%03d", i)
		req.CarryForward = append(req.CarryForward, makeRow(run, item), makeRow(run, original.items[1]))
	}
	b := &budget{captures: maxCaptures - 1}
	var holds []Hold
	results, err := carry(req, Pins{}, &holds, b)
	if err != nil || len(results) != 256 || len(holds) != 0 || b.captures != maxCaptures {
		t.Fatalf("reuse: %d results, %d holds, %d captures, error %v", len(results), len(holds), b.captures, err)
	}
	for i, row := range results {
		if row.State != "retained" || row.Item == nil || row.Item.FindingID != row.FindingID ||
			str(row.Origin.RunID) != fmt.Sprintf("origin-%03d", i/2) {
			t.Fatal("origin namespaces or item projections changed")
		}
	}
	req.CarryForward = append(req.CarryForward, req.CarryForward[0])
	if _, err := carry(req, Pins{}, &holds, new(budget)); err == nil || !strings.Contains(err.Error(), "duplicate carry work") {
		t.Fatalf("duplicate work: %v", err)
	}
	req.CarryForward = req.CarryForward[:2]
	req.CarryForward[1].Origin.ObjectiveSHA256 = nonempty(strings.Repeat("e", 64))
	if _, err := carry(req, Pins{}, &holds, new(budget)); err == nil || !strings.Contains(err.Error(), "inconsistent carry origin") {
		t.Fatalf("reused namespace disagreed on objective: %v", err)
	}
}

func TestCarryCacheMissingOriginUsesOneSlot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unavailable")
	repo, rev, sha := "synthetic", strings.Repeat("a", 40), strings.Repeat("b", 64)
	req := Request{RepositoryID: repo}
	for i := 0; i < 128; i++ {
		id := fmt.Sprintf("finding:%d", i)
		pins := Pins{RunID: nonempty("origin"), RepositoryID: &repo, Revision: &rev, Tree: &rev, FindingsSHA256: sha,
			ManifestSHA256: &sha, ScannerSHA256: &sha, ScopeSHA256: &sha, InputsSHA256: &sha, ObjectiveSHA256: &sha}
		req.CarryForward = append(req.CarryForward, CarryRequest{OriginBundleDir: &path, Origin: pins, FindingID: id,
			WorkID: "sc-" + framedDigest("scan-work/v1", sha, id), UseID: "use:one", EntryID: "entry:one",
			InvocationContextID: "invocation:one", DispatchBindingID: "dispatch:one", ClaimKind: "test_claim"})
	}
	b := &budget{captures: maxCaptures - 1}
	var holds []Hold
	rows, err := carry(req, Pins{}, &holds, b)
	if err != nil || len(rows) != 128 || len(holds) != 128 || b.captures != maxCaptures {
		t.Fatalf("missing origin: %d rows and %d captures, %v", len(rows), b.captures, err)
	}
	for _, row := range rows {
		if row.State != "pending" || row.Item != nil {
			t.Fatal("missing origin conferred a projection")
		}
	}
}

func TestResolvedLimitAloneDoesNotHoldClaim(t *testing.T) {
	c := loadPortableComparisonCoverage(t, "before").capture
	claim := c.manifest.Claims[0]
	u := c.index.uses[claim.UseID]
	limit := gap{Kind: "fixture_limit"}
	u.Completeness.Judged = []gap{limit}
	if !c.claimEvidenceIncomplete(claim, u) {
		t.Fatal("unresolved limit lost")
	}
	u.Completeness.Resolved = []gap{limit}
	claim.Resolved = []claimRef{{Ledger: "completeness_resolved_gaps", Index: 0}}
	if c.claimEvidenceIncomplete(claim, u) {
		t.Fatal("resolved limit still blocks claim evidence")
	}
}
