package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/testprogram"
)

func TestInstallRepeatVerifyAndRemove(t *testing.T) {
	target, source := fixtureTarget(t), fixtureSource(t)
	writeFixture(t, target, "AGENTS.md", "private rules\n", 0o640)
	writeFixture(t, target, ".zazzles/runs/example/events.jsonl", "run", 0o600)
	invoke(t, source, target, "install", "--detected", "--dry-run")
	assertAbsent(t, target, ".agents")
	assertAbsent(t, target, ".zazzles/install-state")
	invoke(t, source, target, "--detected")
	invoke(t, source, target, "verify", "--detected")
	const skill = ".agents/skills/remediate"
	const docs = ".zazzles/docs/remediation"
	for _, card := range []string{"SKILL.md", "references/recovery.md"} {
		assertContents(t, target, skill+"/"+card, readFixture(t, target, docs+"/"+card))
	}
	if got := control(t, target, "remediate", "argument with spaces"); got != "remediate argument with spaces\n" {
		t.Fatalf("launcher output = %q", got)
	}
	if got := control(t, target, "audit", "help"); got != "audit help\n" {
		t.Fatalf("launcher output = %q", got)
	}
	manifest := readFixture(t, target, ".zazzles/install-state/manifest.json")
	invoke(t, source, target, "install", "--detected")
	assertContents(t, target, ".zazzles/install-state/manifest.json", manifest)

	writeFixture(t, target, skill+"/references/recovery.md", "local edits", 0o644)
	writeFixture(t, target, docs+"/notes.md", "local notes", 0o644)
	invokeFailure(t, source, target, "recovery.md", "verify", "--detected")
	preview := invoke(t, source, target, "remove", "--detected", "--dry-run")
	if !strings.Contains(preview, "preserve "+skill+"/references/recovery.md") {
		t.Fatalf("remove preview = %q", preview)
	}
	assertContents(t, target, ".zazzles/install-state/manifest.json", manifest)
	invoke(t, source, target, "remove", "--detected")
	invoke(t, source, target, "remove", "--detected")
	assertAbsent(t, target, ".zazzles/bin/remediate")
	assertAbsent(t, target, ".zazzles/bin/.audit")
	assertAbsent(t, target, docs+"/SKILL.md")
	assertContents(t, target, skill+"/references/recovery.md", "local edits")
	assertContents(t, target, docs+"/notes.md", "local notes")
	assertContents(t, target, "AGENTS.md", "private rules\n")
	assertContents(t, target, ".zazzles/runs/example/events.jsonl", "run")
	if got := readFixture(t, target, ".zazzles/.gitignore"); !strings.Contains(got, "/runs/") {
		t.Fatalf("missing protective ignores after removal: %q", got)
	}
}

func TestUpdateAndRollback(t *testing.T) {
	target, source := fixtureTarget(t), fixtureSource(t)
	const card = ".zazzles/docs/remediation/references/recovery.md"
	invoke(t, source, target, "install", "--detected")
	writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# Updated recovery\n", 0o644)
	invoke(t, source, target, "install", "--detected", "--dry-run")
	assertContents(t, target, card, "# Recover the run\n")
	invoke(t, source, target, "install", "--detected")
	assertContents(t, target, card, "# Updated recovery\n")
	writeFixture(t, target, ".zazzles/docs/remediation/notes.md", "notes", 0o644)

	chmodFixture(t, target, card, 0o600)
	invokeFailure(t, source, target, "recovery.md", "rollback", "--detected")
	assertContents(t, target, card, "# Updated recovery\n")
	chmodFixture(t, target, card, 0o644)
	invoke(t, source, target, "rollback", "--detected", "--dry-run")
	assertContents(t, target, card, "# Updated recovery\n")
	invoke(t, source, target, "rollback", "--detected")
	invoke(t, source, target, "verify", "--detected")
	assertContents(t, target, card, "# Recover the run\n")
	assertContents(t, target, ".zazzles/docs/remediation/notes.md", "notes")
}

func TestInstallRefusesUnownedFileOrSymlink(t *testing.T) {
	for _, name := range []string{"unowned identical file", "symlink file", "symlink directory"} {
		t.Run(name, func(t *testing.T) {
			target, source, external := fixtureTarget(t), fixtureSource(t), t.TempDir()
			switch name {
			case "unowned identical file":
				writeFixture(t, target, ".agents/skills/remediate/SKILL.md", "# Remediation\n", 0o644)
			case "symlink file":
				writeFixture(t, external, "file", "external", 0o644)
				if err := os.MkdirAll(filepath.Join(target, ".zazzles/bin"), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(external, "file"), filepath.Join(target, ".zazzles/bin/audit")); err != nil {
					t.Fatal(err)
				}
			case "symlink directory":
				if err := os.Symlink(external, filepath.Join(target, ".zazzles")); err != nil {
					t.Fatal(err)
				}
			}
			invokeFailure(t, source, target, "", "install", "--detected")
			assertAbsent(t, target, ".zazzles/install-state")
			assertAbsent(t, external, "bin")
			if name == "symlink file" {
				assertContents(t, external, "file", "external")
			}
		})
	}
}

func TestLauncherRejectsSubstitution(t *testing.T) {
	for _, name := range []string{"bytes", "mode", "symlink", "hardlink"} {
		t.Run(name, func(t *testing.T) {
			target, source := fixtureTarget(t), fixtureSource(t)
			invoke(t, source, target, "install", "--detected")
			const payload = ".zazzles/bin/.remediate"
			full := filepath.Join(target, payload)
			switch name {
			case "bytes":
				writeFixture(t, target, payload, "#!/bin/sh\necho substituted\n", 0o700)
			case "mode":
				chmodFixture(t, target, payload, 0o755)
			case "symlink", "hardlink":
				copyPath := filepath.Join(target, ".zazzles/bin/intruder")
				if err := os.Rename(full, copyPath); err != nil {
					t.Fatal(err)
				}
				createLink := os.Symlink
				if name == "hardlink" {
					createLink = os.Link
				}
				if err := createLink(copyPath, full); err != nil {
					t.Fatal(err)
				}
			}
			launcher := exec.Command(filepath.Join(target, ".zazzles/bin/remediate"), "test")
			launcher.Dir = target
			launcher.Env = []string{"PATH=/nonexistent"}
			out, err := launcher.CombinedOutput()
			if err == nil || !strings.Contains(string(out), "launcher:") || strings.Contains(string(out), "substituted") {
				t.Fatalf("launcher executed invalid payload or gave no diagnostic: %q, %v", out, err)
			}
			invokeFailure(t, source, target, ".remediate", "verify", "--detected")
		})
	}
}

func TestDetectedUsesClosestRepositoryAndExplicitIsRelative(t *testing.T) {
	target, source := t.TempDir(), fixtureSource(t)
	writeFixture(t, target, ".git", "gitdir: /unused/worktree\n", 0o644)
	writeFixture(t, target, "nested/a/input", "user", 0o644)
	caller := filepath.Join(target, "nested/a")
	invoke(t, source, caller, "install", "--detected")
	assertContents(t, target, ".zazzles/docs/remediation/SKILL.md", "# Remediation\n")
	assertAbsent(t, caller, ".zazzles")
	invoke(t, source, caller, "install", "--target", "..")
	assertContents(t, filepath.Dir(caller), ".zazzles/docs/remediation/SKILL.md", "# Remediation\n")
}

func fixtureSource(t *testing.T) string {
	t.Helper()
	source := t.TempDir()
	writeFixture(t, source, "agent/assets/zazzles-spec-builder/SKILL.md", "# Build a spec\n", 0o644)
	writeFixture(t, source, "agent/assets/remediate/SKILL.md", "# Remediation\n", 0o644)
	writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# Recover the run\n", 0o644)
	return source
}

func fakeBuild(_ string, name string) ([]byte, error) {
	return []byte(fmt.Sprintf("#!/bin/sh\nprintf '%%s %%s\\n' %s \"$1\"\n", name)), nil
}

func invoke(t *testing.T, source, caller string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(args, source, caller, fakeBuild, &out); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out.String())
	}
	return out.String()
}

func invokeFailure(t *testing.T, source, caller, want string, args ...string) {
	t.Helper()
	err := run(args, source, caller, fakeBuild, io.Discard)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%v error = %v, want %q", args, err, want)
	}
}

func control(t *testing.T, target, name, arg string) string {
	t.Helper()
	cmd := exec.Command(filepath.Join(target, ".zazzles/bin", name), arg)
	cmd.Dir = target
	cmd.Env = []string{"PATH=/nonexistent"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run %s: %v\n%s", name, err, out)
	}
	return string(out)
}

func writeFixture(t *testing.T, root, name, content string, mode fs.FileMode) {
	t.Helper()
	name = filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func chmodFixture(t *testing.T, root, name string, mode fs.FileMode) {
	t.Helper()
	if err := os.Chmod(filepath.Join(root, name), mode); err != nil {
		t.Fatal(err)
	}
}

func assertAbsent(t *testing.T, root, name string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
		t.Fatalf("%s should be absent, stat error = %v", name, err)
	}
}

func readFixture(t *testing.T, root, name string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func assertContents(t *testing.T, root, name, want string) {
	t.Helper()
	if got := readFixture(t, root, name); got != want {
		t.Fatalf("%s = %q, want %q", name, got, want)
	}
}

func TestSeparateSetupPreservesTargetGuide(t *testing.T) {
	target, source := fixtureTarget(t), fixtureSource(t)
	const existing = ".zazzles/SETUP.md"
	const setup = ".zazzles/REMEDIATION.md"
	writeFixture(t, target, existing, "legacy guide", 0600)
	invokeFailure(t, source, target, "SETUP.md", "install", "--detected")
	invoke(t, source, target, "install", "--detected", "--separate-setup", "--dry-run")
	assertAbsent(t, target, setup)
	invoke(t, source, target, "install", "--detected", "--separate-setup")
	invoke(t, source, target, "verify", "--detected")
	if !strings.Contains(readFixture(t, target, setup), "--separate-setup") {
		t.Fatal("missing repeatable install instructions")
	}
	invoke(t, source, target, "install", "--detected", "--separate-setup")
	invoke(t, source, target, "remove", "--detected")
	assertContents(t, target, existing, "legacy guide")
	assertAbsent(t, target, setup)
	writeFixture(t, target, setup, "user notes", 0644)
	invokeFailure(t, source, target, "REMEDIATION.md", "install", "--detected", "--separate-setup")
	assertContents(t, target, setup, "user notes")
}

func TestInstallerFixtureInsideRepository(t *testing.T) {
	outer := t.TempDir()
	writeFixture(t, outer, ".git", "gitdir: /unused/worktree\n", 0o644)
	writeFixture(t, outer, "AGENTS.md", "owner rules", 0o644)
	target := filepath.Join(outer, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	markFixtureRoot(t, target)
	if got := detectRoot(target); got != target {
		t.Fatalf("installer would leave the test target %s for %s", target, got)
	}
	invoke(t, fixtureSource(t), target, "install", "--detected")
	assertContents(t, target, skillDir+"/SKILL.md", "# Remediation\n")
	assertContents(t, outer, "AGENTS.md", "owner rules")
	assertAbsent(t, outer, ".agents")
	assertAbsent(t, outer, ".zazzles")
}

// Do not let --detected walk from a nested TMPDIR into the developer's checkout.
func fixtureTarget(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	markFixtureRoot(t, dir)
	return dir
}

func markFixtureRoot(t *testing.T, dir string) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestPortableSetupGuide(t *testing.T) {
	for _, tc := range []struct {
		path string
		args string
	}{
		{setupPath, "install --target ."},
		{separateSetupPath, "install --separate-setup --target ."},
	} {
		t.Run(filepath.Base(tc.path), func(t *testing.T) {
			var first string
			for range 2 {
				source, target := fixtureSource(t), fixtureTarget(t)
				invoke(t, source, target, strings.Fields(tc.args)...)
				guide := readFixture(t, target, tc.path)
				if strings.Contains(guide, source) || strings.Contains(guide, target) {
					t.Fatal("shareable setup embeds a local checkout path")
				}
				if first != "" && guide != first {
					t.Fatal("setup changed between equivalent installations")
				}
				first = guide
				start := strings.LastIndex(guide, "\n```sh\n")
				if start < 0 {
					t.Fatal("missing refresh example")
				}
				command, _, ok := strings.Cut(guide[start+len("\n```sh\n"):], "\n```")
				if !ok {
					t.Fatal("unterminated refresh command")
				}
				const script = "trusted tool's installer"
				testprogram.Write(t, filepath.Join(source, script), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"))
				unset := exec.Command("/bin/sh", "-c", command)
				unset.Dir, unset.Env = target, []string{}
				if out, err := unset.CombinedOutput(); err == nil || !bytes.Contains(out, []byte("ZAZZLES_INSTALLER")) {
					t.Fatalf("missing installer diagnostic = %q, err = %v", out, err)
				}
				cmd := exec.Command("/bin/sh", "-c", command)
				cmd.Dir = target
				cmd.Env = []string{"ZAZZLES_INSTALLER=" + filepath.Join(source, script)}
				if got, err := cmd.CombinedOutput(); err != nil || string(got) != strings.ReplaceAll(tc.args, " ", "\n")+"\n" {
					t.Fatalf("refresh arguments = %q, err = %v", got, err)
				}
			}
		})
	}
}
