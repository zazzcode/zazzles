package install

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestInstallWorkflowPreviewRoundTrip(t *testing.T) {
	target := t.TempDir()
	put(t, target, "AGENTS.md", "Target rules\n")
	const name = "zazzles-remediation-workflow-preview"
	const skillPath = ".agents/skills/" + name + "/SKILL.md"
	invoke(t, target, "", 0, "--skills-dir", ".agents/skills", "--yes")
	invoke(t, target, "", 0, "--detected", "--workflow-preview", "--dry-run")
	if _, err := os.Stat(filepath.Join(target, skillPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preview dry run changed installed skills")
	}
	invoke(t, target, "", 0, "--detected", "--workflow-preview", "--yes")
	m := readManifest(t, target)
	if !slices.Contains(m.Skills, name) || !slices.Contains(m.Skills, "zazzles-dependency-remediation") {
		t.Fatalf("preview should install alongside the legacy entry point: %v", m.Skills)
	}
	for _, card := range []string{"automation.md", "dependency-loop.md", "code-scan-loop.md"} {
		data, err := os.ReadFile(filepath.Join(target, filepath.Dir(skillPath), card))
		if err != nil || len(data) == 0 {
			t.Fatalf("missing installed automation guidance %s: %v", card, err)
		}
	}
	invoke(t, target, "", 0, "--verify")
	put(t, target, ".zazzles/runs/rebuild/events.json", "progress")
	put(t, target, ".agents/skills/"+name+"/operator-notes.txt", "local guidance")
	invoke(t, target, "", 0, "--detected", "--yes")
	invoke(t, target, "", 0, "--verify")
	if _, err := os.Stat(filepath.Join(target, skillPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("managed preview skill survived rollback")
	}
	files := tree(t, target)
	if files[".zazzles/runs/rebuild/events.json"] != "progress" ||
		files[".agents/skills/"+name+"/operator-notes.txt"] != "local guidance" ||
		files["AGENTS.md"] != "Target rules\n" {
		t.Fatal("rollback altered local edits or run progress")
	}
}
