package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const targetSpecPath = ".zazzles/specs"

var targetSpecFiles = []string{"README.md", "specs-index.md"}

func TestInstallPreparesTargetSpecs(t *testing.T) {
	target, source := fixtureTarget(t), fixtureSource(t)
	preview := invoke(t, source, target, "install", "--detected", "--dry-run")
	assertAbsent(t, target, ".zazzles")
	invoke(t, source, target, "install", "--detected")

	dir := filepath.Join(target, targetSpecPath)
	assertSeededTargetSpecs(t, target)
	for _, name := range targetSpecFiles {
		if !strings.Contains(preview, "would add "+targetSpecPath+"/"+name) {
			t.Fatalf("install preview omitted %s: %q", name, preview)
		}
	}
	if !strings.Contains(preview, "would create "+targetSpecPath+"/") {
		t.Fatalf("install preview omitted target directory: %q", preview)
	}

	// An existing installation can predate the directory independently of its bundle ID.
	manifest := readFixture(t, target, manifestPath)
	for _, name := range targetSpecFiles {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	invoke(t, source, target, "verify", "--detected")
	assertAbsent(t, target, targetSpecPath)
	preview = invoke(t, source, target, "install", "--detected", "--dry-run")
	assertAbsent(t, target, targetSpecPath)
	if !strings.Contains(preview, "would create "+targetSpecPath+"/") {
		t.Fatalf("repeat preview omitted missing target directory: %q", preview)
	}
	report := invoke(t, source, target, "install", "--detected")
	if !strings.Contains(report, "create "+targetSpecPath+"/") || strings.Contains(report, "No changes") {
		t.Fatalf("repeat install omitted creation: %q", report)
	}
	assertSeededTargetSpecs(t, target)
	assertContents(t, target, manifestPath, manifest)
}

func assertSeededTargetSpecs(t *testing.T, target string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(target, targetSpecPath))
	if err != nil || len(entries) != len(targetSpecFiles) {
		t.Fatalf("expected two target templates: %v, %v", entries, err)
	}
	for _, name := range targetSpecFiles {
		if !strings.HasPrefix(readFixture(t, target, targetSpecPath+"/"+name), "# ") {
			t.Fatalf("template %s has no Markdown heading", name)
		}
	}
}

func TestInstallSeedsOnlyMissingTargetSpecFiles(t *testing.T) {
	for i, current := range targetSpecFiles {
		t.Run(current, func(t *testing.T) {
			target, source := fixtureTarget(t), fixtureSource(t)
			existing := targetSpecPath + "/" + current
			missing := targetSpecPath + "/" + targetSpecFiles[1-i]
			writeFixture(t, target, existing, "Target-authored contents\n", 0o640)

			preview := invoke(t, source, target, "install", "--detected", "--dry-run")
			if !strings.Contains(preview, "would add "+missing) || !strings.Contains(preview, "\nkeep "+existing+": ") || strings.Count(preview, existing) != 1 {
				t.Fatalf("preview should only add the missing file: %q", preview)
			}
			assertAbsent(t, target, missing)
			invoke(t, source, target, "install", "--detected")
			assertContents(t, target, existing, "Target-authored contents\n")
			if !strings.HasPrefix(readFixture(t, target, missing), "# ") {
				t.Fatalf("missing template %s was not seeded", missing)
			}
		})
	}
}

func TestInstallerPreservesUserSpecsAcrossLifecycle(t *testing.T) {
	target, source := fixtureTarget(t), fixtureSource(t)
	const specification = targetSpecPath + "/parser.md"
	const index = targetSpecPath + "/specs-index.md"
	writeFixture(t, target, specification, "Application-owned design\n", 0o640)
	writeFixture(t, target, targetSpecPath+"/README.md", "Application instructions\n", 0o640)
	writeFixture(t, target, index, "Application index\n", 0o640)
	specPath := filepath.Join(target, specification)
	original, err := os.Lstat(specPath)
	if err != nil {
		t.Fatal(err)
	}
	actions := [][]string{
		{"install", "--detected", "--dry-run"},
		{"install", "--detected"},
		{"install", "--detected"},
		{"verify", "--detected"},
		{"install", "--detected"},
		{"rollback", "--detected", "--dry-run"},
		{"rollback", "--detected"},
		{"verify", "--detected"},
		{"remove", "--detected", "--dry-run"},
		{"remove", "--detected"},
	}
	for i, args := range actions {
		if i == 4 {
			writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# Updated recovery\n", 0o644)
		}
		report := invoke(t, source, target, args...)
		for line := range strings.Lines(report) {
			if strings.HasPrefix(line, "keep ") {
				report = strings.Replace(report, line, "", 1)
			}
		}
		if strings.Contains(report, targetSpecPath) {
			t.Fatalf("%v claimed existing target specs: %q", args, report)
		}
		assertContents(t, target, specification, "Application-owned design\n")
		assertContents(t, target, targetSpecPath+"/README.md", "Application instructions\n")
		assertContents(t, target, index, "Application index\n")
		info, err := os.Lstat(specPath)
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(original, info) || info.Mode() != original.Mode() || !info.ModTime().Equal(original.ModTime()) {
			t.Fatalf("%v altered specs metadata", args)
		}
		if i > 0 && strings.Contains(readFixture(t, target, manifestPath), targetSpecPath) {
			t.Fatalf("%v included specs in the installer manifest", args)
		}
	}
	if strings.Contains(readFixture(t, target, ignore), "specs") {
		t.Fatal("installer ignores repository specs")
	}
}

func TestInstallRejectsTargetSpecsCollisions(t *testing.T) {
	for _, kind := range []string{"file", "symlink", "dangling symlink"} {
		t.Run(kind, func(t *testing.T) {
			target, source, external := fixtureTarget(t), fixtureSource(t), t.TempDir()
			full := filepath.Join(target, targetSpecPath)
			if kind == "file" {
				writeFixture(t, target, targetSpecPath, "user data", 0o644)
			} else {
				destination := external
				if kind == "dangling symlink" {
					destination = filepath.Join(external, "absent")
				}
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(destination, full); err != nil {
					t.Fatal(err)
				}
			}

			invokeFailure(t, source, target, targetSpecPath, "install", "--detected", "--dry-run")
			invokeFailure(t, source, target, targetSpecPath, "install", "--detected")
			assertAbsent(t, target, ".agents")
			assertAbsent(t, target, stateDir)
			assertAbsent(t, target, ignore)
			entries, err := os.ReadDir(external)
			if err != nil || len(entries) != 0 {
				t.Fatalf("install changed the link destination: %v, %v", entries, err)
			}
			if kind == "file" {
				assertContents(t, target, targetSpecPath, "user data")
			} else if _, err := os.Readlink(full); err != nil {
				t.Fatalf("install changed the target symlink: %v", err)
			}
		})
	}
}

func TestInstallRejectsSeededSpecFileCollisions(t *testing.T) {
	for _, name := range targetSpecFiles {
		for _, kind := range []string{"directory", "symlink"} {
			t.Run(name+"/"+kind, func(t *testing.T) {
				target, source, outside := fixtureTarget(t), fixtureSource(t), t.TempDir()
				conflict := targetSpecPath + "/" + name
				full := filepath.Join(target, conflict)
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					t.Fatal(err)
				}
				if kind == "directory" {
					if err := os.Mkdir(full, 0o755); err != nil {
						t.Fatal(err)
					}
				} else {
					writeFixture(t, outside, "template.md", "External data\n", 0o644)
					if err := os.Symlink(filepath.Join(outside, "template.md"), full); err != nil {
						t.Fatal(err)
					}
				}

				invokeFailure(t, source, target, conflict, "install", "--detected", "--dry-run")
				invokeFailure(t, source, target, conflict, "install", "--detected")
				assertAbsent(t, target, ".agents")
				assertAbsent(t, target, ignore)
				assertAbsent(t, target, stateDir)
				for _, other := range targetSpecFiles {
					if other != name {
						assertAbsent(t, target, targetSpecPath+"/"+other)
					}
				}
				if kind == "symlink" {
					assertContents(t, outside, "template.md", "External data\n")
				}
			})
		}
	}
}

func TestInstallRechecksTargetSpecsAfterBuild(t *testing.T) {
	target, source := fixtureTarget(t), fixtureSource(t)
	builder := func(source, tool string) ([]byte, error) {
		if tool == "audit" {
			if err := os.MkdirAll(filepath.Join(target, targetSpecPath, "specs-index.md"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		return fakeBuild(source, tool)
	}
	err := run([]string{"install", "--detected"}, source, target, builder, io.Discard)
	if err == nil || !strings.Contains(err.Error(), targetSpecPath) {
		t.Fatalf("late specs collision exit = %v", err)
	}
	assertAbsent(t, target, targetSpecPath+"/README.md")
	assertAbsent(t, target, ".agents")
	assertAbsent(t, target, stateDir)
	assertAbsent(t, target, ignore)
}
