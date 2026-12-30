package main

import (
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/projectsettings"
)

// A new install names a folder for each tool, below the one that its Git rules leave out.
func TestDefaultReportFolders(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	s, err := projectsettings.Load(target)
	if err != nil {
		t.Fatal(err)
	}
	if s.Reports.AuditFolder != runsDir+"/audit" || s.Reports.ScanFolder != runsDir+"/scan" {
		t.Errorf("%+v", s.Reports)
	}
}

// The settings file stays on a rollback, and older tools can stop at it. The installer says so, also before it acts.
func TestRollbackNamesTheSettings(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	if out := invoke(t, source, target, "install", "--detected"); strings.Contains(out, settingsStay) {
		t.Errorf("an install says it too:\n%s", out)
	}
	writeFixture(t, source, "agent/assets/remediate/SKILL.md", "# A newer bundle\n", 0o644)
	invoke(t, source, target, "install", "--detected")
	for _, args := range [][]string{{"rollback", "--detected", "--dry-run"}, {"rollback", "--detected"}} {
		if out := invoke(t, source, target, args...); strings.Count(out, settingsStay) != 1 {
			t.Errorf("%v:\n%s", args, out)
		}
	}
	// The steps of the message, on the default file. A heading with nothing under it stops every tool, older ones too.
	const file = ".zazzles/settings.yaml"
	text, err := os.ReadFile(target + "/" + file)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		line string
		ok   bool
	}{{"  audit_folder: .zazzles/runs/audit\n", true}, {"  scan_folder: .zazzles/runs/scan\n", false}, {"reports:\n", true}} {
		if !strings.Contains(string(text), step.line) {
			t.Fatalf("no line %q in\n%s", step.line, text)
		}
		text = []byte(strings.Replace(string(text), step.line, "", 1))
		writeFixture(t, target, file, string(text), 0o644)
		if _, err := projectsettings.Load(target); (err == nil) != step.ok {
			t.Errorf("without %q: %v", step.line, err)
		}
	}
}
