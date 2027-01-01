package scanplan_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/scanplan"
)

func TestMakeKeepsThePlan(t *testing.T) {
	sample := sampleFindingsPath(t, "python-insecure-app")

	t.Run("writes once and refuses to overwrite existing plan", func(t *testing.T) {
		target := t.TempDir()
		res, err := scanplan.Make(scanplan.MakeOptions{
			FindingsPath: sample,
			TargetDir:    target,
			Name:         "python-insecure-app",
		})
		if err != nil {
			t.Fatalf("first Make failed: %v", err)
		}
		canonTarget, err := filepath.EvalSymlinks(target)
		if err != nil {
			t.Fatal(err)
		}
		wantPath := filepath.Join(canonTarget, ".zazzles", "plans", "scan", scanplan.PlanFileName)
		if res.Path != wantPath {
			t.Fatalf("res.Path = %q, want %q", res.Path, wantPath)
		}
		firstBytes, err := os.ReadFile(wantPath)
		if err != nil {
			t.Fatal(err)
		}
		if scanplan.SHA256(firstBytes) != res.PlanSHA256 {
			t.Errorf("PlanSHA256 = %q, want %q", res.PlanSHA256, scanplan.SHA256(firstBytes))
		}

		// Second Make must fail with ErrPlanExists and leave original bytes intact.
		_, err = scanplan.Make(scanplan.MakeOptions{
			FindingsPath: sample,
			TargetDir:    target,
			Name:         "other-name",
		})
		if !errors.Is(err, scanplan.ErrPlanExists) {
			t.Fatalf("second Make error = %v, want ErrPlanExists", err)
		}
		afterBytes, err := os.ReadFile(wantPath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(firstBytes, afterBytes) {
			t.Fatal("second Make modified existing remediation-plan.json")
		}
	})

	t.Run("refuses scan without shared_code cards", func(t *testing.T) {
		raw, err := os.ReadFile(sample)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		delete(doc, "shared_code")
		stripped, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		scanDir := t.TempDir()
		noCardsPath := filepath.Join(scanDir, "findings-no-cards.json")
		if err := os.WriteFile(noCardsPath, stripped, 0o644); err != nil {
			t.Fatal(err)
		}

		target := t.TempDir()
		_, err = scanplan.Make(scanplan.MakeOptions{
			FindingsPath: noCardsPath,
			TargetDir:    target,
		})
		if !errors.Is(err, codescan.ErrScanNeedsCards) {
			t.Fatalf("Make without cards error = %v, want ErrScanNeedsCards", err)
		}
		planPath := filepath.Join(target, ".zazzles", "plans", "scan", scanplan.PlanFileName)
		if _, statErr := os.Stat(planPath); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("expected no plan written when cards are missing, stat err = %v", statErr)
		}
	})
}

func TestPlansFolder(t *testing.T) {
	t.Run("default inside target", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "my-app")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := scanplan.ResolvePlansFolder(target, "")
		if err != nil {
			t.Fatal(err)
		}
		canonTarget, err := filepath.EvalSymlinks(target)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(canonTarget, ".zazzles", "plans", "scan")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("configured inside target used as-is", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "my-app")
		cfgDir := filepath.Join(target, ".zazzles")
		if err := os.MkdirAll(cfgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cfgDir, "settings.yaml"), []byte("version: 1\nplans:\n  scan_folder: docs/security/scan\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := scanplan.ResolvePlansFolder(target, "")
		if err != nil {
			t.Fatal(err)
		}
		canonTarget, err := filepath.EvalSymlinks(target)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(canonTarget, "docs", "security", "scan")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("configured outside target appends application folder name", func(t *testing.T) {
		base := t.TempDir()
		target := filepath.Join(base, "my-app")
		outside := filepath.Join(base, "shared-plans")
		cfgDir := filepath.Join(target, ".zazzles")
		if err := os.MkdirAll(cfgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		yaml := "version: 1\nplans:\n  scan_folder: " + filepath.ToSlash(outside) + "\n"
		if err := os.WriteFile(filepath.Join(cfgDir, "settings.yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := scanplan.ResolvePlansFolder(target, "")
		if err != nil {
			t.Fatal(err)
		}
		canonBase, err := filepath.EvalSymlinks(base)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(canonBase, "shared-plans", "my-app")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("configured ~/plans expands home and appends application folder name", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		target := filepath.Join(t.TempDir(), "my-app")
		cfgDir := filepath.Join(target, ".zazzles")
		if err := os.MkdirAll(cfgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cfgDir, "settings.yaml"), []byte("version: 1\nplans:\n  scan_folder: ~/plans\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := scanplan.ResolvePlansFolder(target, "")
		if err != nil {
			t.Fatal(err)
		}
		canonHome, err := filepath.EvalSymlinks(home)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(canonHome, "plans", "my-app")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("refused plans.scan_folder fails", func(t *testing.T) {
		for _, bad := range []string{"~somebody/plans", "~/", "~"} {
			target := filepath.Join(t.TempDir(), "my-app")
			cfgDir := filepath.Join(target, ".zazzles")
			if err := os.MkdirAll(cfgDir, 0o755); err != nil {
				t.Fatal(err)
			}
			yaml := "version: 1\nplans:\n  scan_folder: " + bad + "\n"
			if err := os.WriteFile(filepath.Join(cfgDir, "settings.yaml"), []byte(yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := scanplan.ResolvePlansFolder(target, ""); err == nil {
				t.Errorf("ResolvePlansFolder(%q) succeeded, want error", bad)
			}
		}
	})

	t.Run("rejects symlinked plans directory inside target and refuses Make write", func(t *testing.T) {
		base := t.TempDir()
		target := filepath.Join(base, "my-app")
		outside := filepath.Join(base, "outside")
		if err := os.MkdirAll(filepath.Join(target, ".zazzles"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(outside, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(target, ".zazzles", "plans")); err != nil {
			t.Fatal(err)
		}
		if _, err := scanplan.ResolvePlansFolder(target, ""); err == nil {
			t.Fatal("ResolvePlansFolder succeeded across symlinked .zazzles/plans")
		}
		if _, err := scanplan.Make(scanplan.MakeOptions{
			FindingsPath: sampleFindingsPath(t, "python-insecure-app"),
			TargetDir:    target,
		}); err == nil {
			t.Fatal("Make succeeded across symlinked .zazzles/plans")
		}
		if _, statErr := os.Stat(filepath.Join(outside, "scan", scanplan.PlanFileName)); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("Make wrote outside target via symlink: stat err = %v", statErr)
		}
	})

	t.Run("rejects configured plans.scan_folder through symlinked parent", func(t *testing.T) {
		base := t.TempDir()
		target := filepath.Join(base, "my-app")
		realOut := filepath.Join(base, "real-out")
		linkOut := filepath.Join(base, "link-out")
		if err := os.MkdirAll(filepath.Join(target, ".zazzles"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(realOut, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(realOut, linkOut); err != nil {
			t.Fatal(err)
		}
		yaml := "version: 1\nplans:\n  scan_folder: " + filepath.ToSlash(filepath.Join(linkOut, "nested")) + "\n"
		if err := os.WriteFile(filepath.Join(target, ".zazzles", "settings.yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := scanplan.ResolvePlansFolder(target, ""); err == nil {
			t.Fatal("ResolvePlansFolder succeeded through symlinked plans.scan_folder parent")
		}
	})

	t.Run("explicit --plans wins as-is", func(t *testing.T) {
		base := t.TempDir()
		target := filepath.Join(base, "my-app")
		explicit := filepath.Join(base, "custom-out")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := scanplan.ResolvePlansFolder(target, explicit)
		if err != nil {
			t.Fatal(err)
		}
		canonBase, err := filepath.EvalSymlinks(base)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(canonBase, "custom-out")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
