package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

func TestOutcomeSeparatesRepairsAndControls(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	before := capture("1.0.0", true)
	after := capture("1.1.0", false)
	left := put(t, filepath.Join(dir, "before.json"), before)
	right := put(t, filepath.Join(dir, "after.json"), after)
	check := func(file, state string, count int) {
		t.Helper()
		result, err := execute([]string{"outcome", repo, left, file}, nil)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			State    string
			Cleared  int
			Current  int
			Complete *bool
			Packages []struct {
				Name          string
				Before, After []string
			}
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if got.State != state || got.Cleared != count || got.Current != 1-count || got.Complete == nil || *got.Complete || len(got.Packages) != 1 {
			t.Fatal(string(raw))
		}
		row := got.Packages[0]
		if row.Name != "leaf" || len(row.Before) != 1 || row.Before[0] != "1.0.0" || len(row.After) != 1 || row.After[0] != []string{"1.0.0", "1.1.0"}[count] {
			t.Fatal(row)
		}
	}
	check(left, "unchanged_control", 0)
	check(right, "observed_zero", 1)
	after.Tree = before.Tree
	if _, err := execute([]string{"outcome", repo, left, put(t, right, after)}, nil); err == nil {
		t.Fatal("accepted mismatched commit")
	}
}

func TestOutcomeRejectsLostAdvisoryAsRepair(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "project")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	first := capture("1.0.0", true)
	put(t, filepath.Join(repo, "readme"), []byte("unrelated"))
	last := capture("1.0.0", false)
	got, err := outcome(repo, put(t, filepath.Join(dir, "before.json"), first), put(t, filepath.Join(dir, "after.json"), last))
	if err != nil || got.State != "unchanged_control" {
		t.Fatalf("same lock %q %v", got.State, err)
	}
}

func TestAffectedCopyCounts(t *testing.T) {
	items := []intake.Association{
		{ProjectID: "a", CopyID: "first", PackageScope: "prod", AdvisoryID: "a"},
		{ProjectID: "a", CopyID: "first", PackageScope: "prod", AdvisoryID: "b"},
		{ProjectID: "b", CopyID: "first", PackageScope: "dev", AdvisoryID: "c"},
		{ProjectID: "b", CopyID: "other", PackageScope: "unknown", AdvisoryID: "d"},
	}
	got := countCopies(items)
	if got.All != 3 || got.Production != 1 || got.Unknown != 1 {
		t.Fatal(got)
	}
}

func TestAffectedVersionStillPresent(t *testing.T) {
	items := []intake.Association{{ProjectID: "a", Name: "lib", Version: "1"}}
	original := intake.Versions{"a": {"lib": {"1"}}}
	for _, trial := range []intake.Versions{{}, {"a": {"lib": {"1", "2"}}}} {
		if changedVersions(items, original, trial) {
			t.Fatal(trial)
		}
	}
}
