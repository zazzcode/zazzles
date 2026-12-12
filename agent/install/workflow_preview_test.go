package install

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInstallWorkflowPreviewRoundTrip(t *testing.T) {
	target := t.TempDir()
	put(t, target, "AGENTS.md", "Target rules\n")
	const name = "zazzles-remediation-workflow-preview"
	const guide = ".zazzles/docs/remediation/"
	const skillPath = ".agents/skills/" + name + "/SKILL.md"
	invoke(t, target, "", 0, "--skills-dir", ".agents/skills", "--yes")
	invoke(t, target, "", 0, "--detected", "--workflow-preview", "--dry-run")
	if _, err := os.Stat(filepath.Join(target, skillPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preview dry run changed installed skills")
	}
	if _, err := os.Stat(filepath.Join(target, guide)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preview dry run installed guides")
	}
	invoke(t, target, "", 0, "--detected", "--workflow-preview", "--yes")
	m := readManifest(t, target)
	if m.Schema != "zazzles.agent.manifest/v2" || !slices.Contains(m.Skills, name) || !slices.Contains(m.Skills, "zazzles-dependency-remediation") {
		t.Fatalf("preview should install alongside the legacy entry point: %v", m.Skills)
	}
	launcher := filepath.Join(target, ".zazzles/bin/native-candidate")
	shadow := t.TempDir()
	put(t, shadow, "sha256sum", "#!/bin/sh\nexit 99\n")
	if err := os.Chmod(filepath.Join(shadow, "sha256sum"), 0700); err != nil {
		t.Fatal(err)
	}
	run := func() ([]byte, error) {
		cmd := exec.Command(launcher, "workflow", "actor", "--actor", "lead", "--role", "lead", "--key", filepath.Join(target, "seed"))
		cmd.Dir = target
		cmd.Env = []string{"PATH=" + shadow + ":/usr/bin:/bin", "TMPDIR=" + t.TempDir()}
		return cmd.CombinedOutput()
	}
	if out, err := run(); err != nil || !strings.Contains(string(out), "public_key") {
		t.Fatalf("installed helper failed: %s %v", out, err)
	}
	installed := tree(t, target)
	if !strings.Contains(installed[".zazzles/SETUP.md"], "docs/remediation/automation.md") || !strings.Contains(installed[".zazzles/README.md"], "--workflow-preview") {
		t.Fatal("missing local routing or preview update flag")
	}
	for _, card := range []string{"automation.md", "dependency-loop.md", "code-scan-loop.md", "operator.md", "strategies.md", "strategies/resolve.md"} {
		data, err := os.ReadFile(filepath.Join(target, filepath.Dir(skillPath), card))
		if err != nil || len(data) == 0 || string(data) != installed[guide+card] {
			t.Fatalf("missing installed automation guidance %s: %v", card, err)
		}
	}
	invoke(t, target, "", 0, "--verify")
	if err := os.Chmod(launcher, 0755); err != nil {
		t.Fatal(err)
	}
	contains(t, invoke(t, target, "", 1, "--verify"), "unsafe-mode .zazzles/bin/native-candidate")
	if err := os.Chmod(launcher, 0700); err != nil {
		t.Fatal(err)
	}
	audit := ".zazzles/bin/audit"
	put(t, target, audit, "altered")
	if out, err := run(); err == nil || !strings.Contains(string(out), "digest") {
		t.Fatalf("accepted changed runtime: %s %v", out, err)
	}
	// Retain one locally modified executable during rollback.

	put(t, target, guide+"team-notes.md", "keep")
	put(t, target, ".zazzles/runs/rebuild/events.json", "progress")
	put(t, target, ".agents/skills/"+name+"/operator-notes.txt", "local guidance")
	invoke(t, target, "", 0, "--detected", "--yes")
	invoke(t, target, "", 0, "--verify")
	if _, err := os.Stat(filepath.Join(target, skillPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("managed preview skill survived rollback")
	}
	files := tree(t, target)
	if readManifest(t, target).Schema != "zazzles.agent.manifest/v1" || files[audit] != "altered" || files[".zazzles/bin/.gitignore"] == "" || files[".zazzles/bin/native-candidate"] != "" || files[guide+"team-notes.md"] != "keep" || files[guide+"automation.md"] != "" || files[".zazzles/runs/rebuild/events.json"] != "progress" ||
		files[".agents/skills/"+name+"/operator-notes.txt"] != "local guidance" ||
		files["AGENTS.md"] != "Target rules\n" {
		t.Fatal("rollback altered local edits or run progress")
	}
}
