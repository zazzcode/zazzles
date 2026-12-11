package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstalledCandidatePlanning(t *testing.T) {
	target := t.TempDir()
	assets, err := filepath.Abs("../assets")
	if err != nil {
		t.Fatal(err)
	}
	install(t, target, assets, "--harness", "agents")
	invoke(t, target, "", 0, "--verify")
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(target, ".agents/skills/zazzles-dependency-remediation", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	contains(t, read("process/01-intake.md"), "guides/native-candidates.md")
	contains(t, read("guides/native-candidates.md"),
		"native-candidate", "digest-first", "ranked_eligible_ids", "pin_unqualified",
		"known-exploited", "exact plan SHA", "whole-project", "Python", "Composer")
}
