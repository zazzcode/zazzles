package main

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	targetRuns      = ".zazzles/runs"
	targetEphemeral = ".zazzles/ephemeral"
	oldIgnoreRules  = "/bin/\n/install-state/\n/runs/\n"
)

func TestInstallPrivateTargetLayout(t *testing.T) {
	dir, source := t.TempDir(), fixtureSource(t)
	initLayoutRepository(t, dir)
	preview := invoke(t, source, dir, "install", "--detected", "--dry-run")
	assertAbsent(t, dir, ".zazzles")
	assertAbsent(t, dir, ".agents")
	invoke(t, source, dir, "install", "--detected")

	for _, path := range []string{targetRuns, targetEphemeral} {
		info, err := os.Lstat(filepath.Join(dir, path))
		if err != nil {
			t.Errorf("private directory %s: %v", path, err)
			continue
		}
		if !info.IsDir() || info.Mode().Perm() != 0o700 {
			t.Errorf("%s mode = %v, want directory mode 0700", path, info.Mode())
		}
		if !strings.Contains(preview, "would create "+path+"/") {
			t.Errorf("preview omitted creation of %s: %q", path, preview)
		}
	}
	for _, path := range []string{binDir, guidesDir, stateDir, targetSpecPath} {
		if info, err := os.Lstat(filepath.Join(dir, path)); err != nil || !info.IsDir() {
			t.Errorf("expected installed directory %s: %v, %v", path, info, err)
		}
	}
}

func TestInstallTargetLayoutGitVisibility(t *testing.T) {
	dir, source := t.TempDir(), fixtureSource(t)
	initLayoutRepository(t, dir)
	invoke(t, source, dir, "install", "--detected")
	const run = targetRuns + "/evidence.json"
	const scratch = targetEphemeral + "/temporary.json"
	const specification = targetSpecPath + "/refactor.md"
	for _, path := range []string{run, scratch, specification} {
		writeFixture(t, dir, path, "fixture\n", 0o600)
	}
	for _, path := range []string{binDir + "/remediate", manifestPath, run, scratch} {
		assertLayoutVisibility(t, dir, path, true)
	}
	for _, path := range []string{ignore, setupPath, guidesDir + "/SKILL.md", targetSpecPath + "/README.md",
		targetSpecPath + "/specs-index.md", specification} {
		assertLayoutVisibility(t, dir, path, false)
	}
}

func TestTargetLayoutMigratesExactLegacyIgnores(t *testing.T) {
	dir, source := t.TempDir(), fixtureSource(t)
	initLayoutRepository(t, dir)
	invoke(t, source, dir, "install", "--detected")
	const rootRules = "# local rules\n/vendor/\n"
	const record = targetRuns + "/record.json"
	const scratch = targetEphemeral + "/work.json"
	const specification = targetSpecPath + "/refactor.md"
	writeFixture(t, dir, ".gitignore", rootRules, 0o644)
	writeFixture(t, dir, ignore, oldIgnoreRules, 0o644)
	writeFixture(t, dir, record, "private run\n", 0o600)
	chmodFixture(t, dir, targetRuns, 0o755)
	writeFixture(t, dir, specification, "reviewable design\n", 0o644)
	if err := os.Remove(filepath.Join(dir, targetEphemeral)); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}

	manifest := readFixture(t, dir, manifestPath)
	preview := invoke(t, source, dir, "install", "--detected", "--dry-run")
	if !strings.Contains(preview, "would update "+ignore) ||
		!strings.Contains(preview, "would create "+targetEphemeral+"/") {
		t.Fatalf("preview omitted legacy migration: %q", preview)
	}
	assertContents(t, dir, ignore, oldIgnoreRules)
	assertContents(t, dir, manifestPath, manifest)
	assertAbsent(t, dir, targetEphemeral)

	got := invoke(t, source, dir, "install", "--detected")
	if strings.Contains(got, "No changes") {
		t.Fatalf("layout-only migration reported no changes: %q", got)
	}
	assertContents(t, dir, manifestPath, manifest)
	writeFixture(t, dir, scratch, "private scratch\n", 0o600)
	for _, args := range [][]string{
		{"verify"},
		{"install"},
		{"install"},
		{"rollback", "--dry-run"},
		{"rollback"},
		{"verify"},
		{"remove", "--dry-run"},
		{"remove"},
	} {
		if len(args) == 1 && args[0] == "install" {
			writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# New guide\n", 0o644)
		}
		invoke(t, source, dir, append(args, "--detected")...)
		assertContents(t, dir, ".gitignore", rootRules)
		assertContents(t, dir, ignore, oldIgnoreRules+"/ephemeral/\n")
		info, err := os.Lstat(filepath.Join(dir, targetRuns))
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Fatalf("legacy run directory changed: %v, %v", info, err)
		}
		assertContents(t, dir, record, "private run\n")
		assertContents(t, dir, scratch, "private scratch\n")
		assertContents(t, dir, specification, "reviewable design\n")
		assertLayoutVisibility(t, dir, record, true)
		assertLayoutVisibility(t, dir, scratch, true)
		assertLayoutVisibility(t, dir, specification, false)
		assertLayoutVisibility(t, dir, ignore, false)
	}
	assertAbsent(t, dir, binDir+"/remediate")
}

func TestInstallTargetLayoutRejectsUnsafePaths(t *testing.T) {
	for _, path := range []string{targetRuns, targetEphemeral, ignore} {
		for _, kind := range []string{"file", "symlink", "directory"} {
			t.Run(path+"/"+kind, func(t *testing.T) {
				dir, source, outside := fixtureTarget(t), fixtureSource(t), t.TempDir()
				full := filepath.Join(dir, path)
				if err := os.Mkdir(filepath.Dir(full), 0o755); err != nil {
					t.Fatal(err)
				}
				switch kind {
				case "file":
					writeFixture(t, dir, path, oldIgnoreRules+"# local rules\n", 0o644)
				case "symlink":
					if err := os.Symlink(outside, full); err != nil {
						t.Fatal(err)
					}
				case "directory":
					if err := os.Mkdir(full, 0o700); err != nil {
						t.Fatal(err)
					}
					chmodFixture(t, dir, path, 0o777)
				}

				invokeFailure(t, source, dir, path, "install", "--detected", "--dry-run")
				invokeFailure(t, source, dir, path, "install", "--detected")
				for _, candidate := range []string{".agents", binDir, stateDir, targetSpecPath, targetRuns, targetEphemeral, ignore} {
					if candidate != path {
						assertAbsent(t, dir, candidate)
					}
				}
				if kind == "file" {
					assertContents(t, dir, path, oldIgnoreRules+"# local rules\n")
				}
				entries, err := os.ReadDir(outside)
				if err != nil || len(entries) != 0 {
					t.Fatalf("changed link destination: %v, %v", entries, err)
				}
			})
		}
	}
}

func TestTargetLayoutIgnoreModeDiagnostic(t *testing.T) {
	const currentRules = oldIgnoreRules + "/ephemeral/\n"
	const changedRules = currentRules + "# private fixture rule\n"
	const modeConflict = ".zazzles/.gitignore has mode 0600, expected 0644 for managed ignore rules; in a clone, make a new clone under umask 022"
	const contentConflict = ".zazzles/.gitignore conflicts with managed ignore rules; move or delete it, then run the same command again"
	for _, tc := range []struct {
		name, rules, wantError string
		mode                   fs.FileMode
	}{
		{"current restrictive", currentRules, modeConflict, 0o600},
		{"legacy restrictive", oldIgnoreRules, modeConflict, 0o600},
		{"changed restrictive", changedRules, contentConflict, 0o600},
		{"changed standard", changedRules, contentConflict, 0o644},
		{"current standard", currentRules, "", 0o644},
		{"legacy standard", oldIgnoreRules, "", 0o644},
	} {
		for _, action := range []string{"install", "rollback"} {
			t.Run(action+"/"+tc.name, func(t *testing.T) {
				dir, source := fixtureTarget(t), fixtureSource(t)
				var manifest string
				if action == "rollback" {
					invoke(t, source, dir, "install", "--detected")
					writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# Updated recovery\n", 0o644)
					invoke(t, source, dir, "install", "--detected")
					manifest = readFixture(t, dir, manifestPath)
				}
				writeFixture(t, dir, ignore, tc.rules, tc.mode)
				chmodFixture(t, dir, ignore, tc.mode)
				for _, dryRun := range []bool{true, false} {
					args := []string{action, "--detected"}
					if dryRun {
						args = append(args, "--dry-run")
					}
					if tc.wantError == "" {
						invoke(t, source, dir, args...)
					} else {
						var out strings.Builder
						err := run(args, source, dir, fakeBuild, &out)
						if err == nil || err.Error() != tc.wantError || out.Len() != 0 {
							t.Errorf("%v error = %v, output = %q, want only %q", args, err, out.String(), tc.wantError)
						}
					}
					if dryRun || tc.wantError != "" {
						assertLayoutIgnore(t, dir, tc.rules, tc.mode)
						if action == "rollback" {
							assertContents(t, dir, manifestPath, manifest)
						} else {
							for _, path := range []string{stateDir, targetRuns, targetEphemeral} {
								assertAbsent(t, dir, path)
							}
						}
					}
				}
				if tc.wantError == "" {
					assertLayoutIgnore(t, dir, currentRules, 0o644)
					invoke(t, source, dir, "verify", "--detected")
				}
			})
		}
	}
}

func assertLayoutIgnore(t *testing.T, dir, rules string, mode fs.FileMode) {
	t.Helper()
	assertContents(t, dir, ignore, rules)
	info, err := os.Lstat(filepath.Join(dir, ignore))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode() != mode {
		t.Fatalf("%s mode = %v, want %v", ignore, info.Mode(), mode)
	}
}

func TestTargetLayoutRechecksIgnoreBeforeWriting(t *testing.T) {
	dir, source := fixtureTarget(t), fixtureSource(t)
	writeFixture(t, dir, ignore, oldIgnoreRules, 0o644)
	chmodFixture(t, dir, ignore, 0o644)
	const modified = oldIgnoreRules + "# edit during compilation\n"
	builder := func(source, tool string) ([]byte, error) {
		if tool == "audit" {
			writeFixture(t, dir, ignore, modified, 0o644)
		}
		return fakeBuild(source, tool)
	}
	err := run([]string{"install", "--detected"}, source, dir, builder, io.Discard)
	if err == nil || !strings.Contains(err.Error(), ignore) {
		t.Fatalf("late ignore collision: %v", err)
	}
	assertContents(t, dir, ignore, modified)
	for _, path := range []string{targetRuns, targetEphemeral, targetSpecPath, stateDir, ".agents"} {
		assertAbsent(t, dir, path)
	}
}

func initLayoutRepository(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "-C", dir, "init", "--quiet")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
}

func assertLayoutVisibility(t *testing.T, dir, path string, ignored bool) {
	t.Helper()
	cmd := exec.Command("git", "-C", dir, "-c", "core.excludesFile=/dev/null", "check-ignore", "--quiet", "--", path)
	var exit *exec.ExitError
	out, err := cmd.CombinedOutput()
	if ignored && err == nil || !ignored && errors.As(err, &exit) && exit.ExitCode() == 1 {
		return
	}
	t.Errorf("git check-ignore %s (want ignored=%t): %v\n%s", path, ignored, err, out)
}
