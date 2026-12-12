package cli

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestObservedPairReportsMissingReceiptsWithoutAPin(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	before := capture("1.0.0", true, "all")
	after := capture("1.1.0", false)
	result, err := outcome(repo, put(t, filepath.Join(dir, "before.json"), before), put(t, filepath.Join(dir, "after.json"), after))
	if err != nil {
		t.Fatal(err)
	}
	holds := result.Comparison.Holds
	if !slices.Contains(holds, "invalid_frozen_evidence:before") || slices.Contains(holds, "invalid_frozen_evidence:after") || result.Complete || result.Comparison.Qualified {
		t.Fatalf("holds %v", holds)
	}
}
