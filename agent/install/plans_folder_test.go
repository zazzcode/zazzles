package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/projectsettings"
)

// A new install names the folder of each plan. Git does not ignore them, because the plan belongs to the whole team.
func TestInstalledPlansFolder(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	s, err := projectsettings.Load(target)
	if err != nil {
		t.Fatal(err)
	}
	if s.Plans.AuditFolder != projectsettings.DefaultAuditPlans || s.Plans.ScanFolder != projectsettings.DefaultScanPlans {
		t.Errorf("%+v", s.Plans)
	}
	starter, err := os.ReadFile("settings.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", target, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	for _, folder := range []string{s.Plans.AuditFolder, s.Plans.ScanFolder} {
		// Without its line the default would hide that the starter does not name the folder.
		if !strings.Contains(string(starter), "_folder: "+folder+"\n") {
			t.Errorf("the starter settings do not name %s", folder)
		}
		plan := filepath.Join(folder, "remediation-plan.json")
		writeFixture(t, target, plan, "{}\n", 0o644)
		if out, err := exec.Command("git", "-C", target, "check-ignore", "-v", plan).CombinedOutput(); err == nil {
			t.Errorf("Git ignores the plan: %s", out)
		}
	}
	// The same question for a run, which Git must ignore: so the one above can fail.
	if err := exec.Command("git", "-C", target, "check-ignore", "-q", runsDir+"/audit/findings.json").Run(); err != nil {
		t.Errorf("Git does not ignore a run: %v", err)
	}
}
