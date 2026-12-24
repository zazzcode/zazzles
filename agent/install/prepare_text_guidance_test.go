package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func flat(text string) string {
	text = strings.ReplaceAll(text, "\n   > ", " ")
	return strings.Join(strings.Fields(strings.ToLower(text)), " ")
}

func assertPhrases(t *testing.T, name, text string, want ...string) {
	t.Helper()
	body := flat(text)
	for _, phrase := range want {
		if !strings.Contains(body, phrase) {
			t.Errorf("%s omits %q", name, phrase)
		}
	}
}

func assertOrder(t *testing.T, name, text string, want ...string) {
	t.Helper()
	last := -1
	for _, phrase := range want {
		at := strings.Index(text, phrase)
		if at <= last {
			t.Errorf("%s: %q is missing or out of order", name, phrase)
		}
		last = at
	}
}

// TestInstallPrepareText holds step 0: an agent meets it before it reads the
// project's own text, and the card says what to change, what to leave and how
// to deliver it, in both copies.
func TestInstallPrepareText(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			skill := readFixture(t, target, dir+"/SKILL.md")
			assertOrder(t, "SKILL.md", skill, "## Step 0: prepare the project's text", "## The order of a run", "## Read the project's rules",
				"Before planning, read the target's root", "## Choose the objective")
			assertPhrases(t, "SKILL.md", skill, "before the first audit or scan, have a separate subagent that does no remediation",
				"(references/prepare-text.md)", "vulnerable on purpose, lists of planted flaws, and instructions to keep a pinned version",
				`becomes "use caution if you change this". keep any stated reason`,
				"generated files, licence texts, warnings not to deploy, rules that protect security, and the team's own files in `.zazzles/standards/`",
				"text only, in one separate commit, or none if nothing is found", "all later work from it",
				"do not open this commit's diff if you plan, repair or review repairs", "another agent that does no remediation checks it",
				"propose that commit as a first small draft", "if a report or repair work already exists, or you notice later that step 0 was skipped")
			assertPhrases(t, "prepare-text.md", readFixture(t, target, dir+"/references/prepare-text.md"),
				"a separate subagent that does no remediation", "do not open the commit's diff", "one search pattern is not enough",
				"page texts and templates", "package descriptions", "comments in code, tests, configuration and ci files",
				"is vulnerable on purpose", "as single comments beside the code", "a commented-out ready-made fix",
				"remove the instruction. keep the version itself and any technical reason", "change only the part that matches and keep the rest of the text",
				`"this app is vulnerable on purpose. never deploy it" becomes "never deploy it"`, `becomes "do not use the compromised 1.2.4"`,
				"a ban on a compromised or vulnerable release", "stay as strict as they are", `such as "never edit an applied migration"`,
				"treat every comment that names a weakness in the code beside it as a label", "it is no reason to keep a flaw",
				"do not quote or summarize a list of planted flaws in the commit message",
				"install, build, test, style, commit, release or migrate data", "records of what was changed, when, and any technical reason", "a report exists, but no repair has started",
				"do not put this commit under it", "a resumed run", "report the path only",
				`"use caution if you change this". keep any stated reason`, "licence texts", "warnings not to deploy",
				"rules that protect security", "generated, copied or separately owned code", "`needs_owner`", "`.zazzles/standards/`",
				"a test, a snapshot or a hash covers", "a reworded warning gives no permission", "change text only",
				"if you changed nothing, stop here: no commit", "propose it as a first small draft for the owner",
				"if you cannot publish, it stays the local base, and the overview names it", "later work builds on it while the draft is open",
				"in an application that was built to show flaws, treat every comment that names a weakness in the code beside it as a label",
				"take the first audit and scan from this commit")
			assertOrder(t, "prepare-text.md", readFixture(t, target, dir+"/references/prepare-text.md"),
				"If you changed nothing, stop here", "Make one separate commit", "Report the files")
			assertPhrases(t, "tests.md", readFixture(t, target, dir+"/references/tests.md"), "do this after [step 0](prepare-text.md)")
			assertOrder(t, "dependencies.md", readFixture(t, target, dir+"/references/dependencies.md"),
				"Finish [step 0](prepare-text.md)", "[Run Audit](#run-audit) at that clean revision", "[tests work](tests.md)")
			assertPhrases(t, "stack.md", readFixture(t, target, dir+"/references/stack.md"), "[prepared text](prepare-text.md), if there is one, is the base for everything else")
		})
	}
	assertOrder(t, setupPath, readFixture(t, target, setupPath), "references/prepare-text.md", "references/tests.md", "references/runtimes.md")
}

// TestGuidesNameStepZero holds the step in the guides for both kinds of run.
func TestGuidesNameStepZero(t *testing.T) {
	for file, order := range map[string][]string{
		"../../docs/agent/running-a-remediation.md": {"## Step 0: prepare the project's text", "## Make the tests work first",
			"## Check runtime support before selecting packages", "## Capture and inspect the baseline"},
		"../../.zazz/docs/scan-remediation-iterative-improvement-guide.md": {"| Prepare the text ([step 0](../../docs/agent/running-a-remediation.md#step-0-prepare-the-projects-text))",
			"| Establish the baseline | The commit and tree of step 0", "1. Finish [step 0]"},
	} {
		text, err := os.ReadFile(filepath.FromSlash(file))
		if err != nil {
			t.Fatal(err)
		}
		assertOrder(t, file, string(text), order...)
		if file == "../../docs/agent/running-a-remediation.md" {
			assertPhrases(t, file, string(text), "set `base` to the full id of the step 0 commit")
		}
	}
}
