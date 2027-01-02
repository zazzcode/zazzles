package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	agentcli "github.com/zazzcode/zazzles/agent/cli"
)

// TestInstalledScanPlanCard verifies that both fresh and updated installations
// deliver references/scan-plan.md identically, keep specs/README.md consistent
// with the owner-yes gate, avoid .zazz/ leakage, and name only real remediate
// scan-plan subcommands.
func TestInstalledScanPlanCard(t *testing.T) {
	source, target := filepath.Join("..", ".."), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")

	skillCard := readFixture(t, target, skillDir+"/references/scan-plan.md")
	guideCard := readFixture(t, target, guidesDir+"/references/scan-plan.md")
	if skillCard != guideCard {
		t.Fatal("skill and guide copies of references/scan-plan.md differ")
	}

	// Re-install (update path) preserves identical installed card.
	invoke(t, source, target, "install", "--detected")
	if got := readFixture(t, target, skillDir+"/references/scan-plan.md"); got != skillCard {
		t.Fatal("updated installation changed references/scan-plan.md")
	}

	// Shipped card must never depend on Zazzles development tree (.zazz/).
	if strings.Contains(skillCard, ".zazz/") {
		t.Fatal("references/scan-plan.md must not reference .zazz/")
	}

	// Core rules required on the installed card.
	assertPhrases(t, "scan-plan.md", skillCard,
		"no code before the owner's yes",
		"one row for every finding and review item",
		"one commit for each repair",
		"never force-push",
		"never merge",
		"remediate scan-plan show --phase next",
		"remediate scan-plan check --source .",
		"remediate scan-plan set",
		"git worktree",
	)

	// Pointers in SKILL.md, sources.md, zazzles-spec-builder, and specs/README.md.
	assertPhrases(t, "SKILL.md", readFixture(t, target, skillDir+"/SKILL.md"), "references/scan-plan.md")
	assertPhrases(t, "sources.md", readFixture(t, target, skillDir+"/references/sources.md"), "scan-plan.md")
	assertPhrases(t, "zazzles-spec-builder", readFixture(t, target, ".agents/skills/zazzles-spec-builder/SKILL.md"), ".zazzles/docs/remediation/references/scan-plan.md")
	assertPhrases(t, "specs/README.md", readFixture(t, target, ".zazzles/specs/README.md"),
		"for a code scan remediation plan",
		"wait for the owner's explicit yes",
	)

	// Every scan-plan subcommand named on the card exists in remediate CLI.
	var out, diag bytes.Buffer
	code := agentcli.Run([]string{"scan-plan", "--help"}, strings.NewReader(""), &out, &diag)
	if code != 0 || diag.Len() != 0 {
		t.Fatalf("scan-plan --help failed: code=%d stderr=%q", code, diag.String())
	}
	help := out.String()
	for _, sub := range []string{"show", "check", "set"} {
		if !strings.Contains(help, sub) {
			t.Errorf("remediate scan-plan --help missing %q named in scan-plan.md", sub)
		}
	}
}
