package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInstallProofRules holds what proves that a fix stopped an attack, and
// what an agent does when the attack cannot be tested, in both copies.
func TestInstallProofRules(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			card := readFixture(t, target, dir+"/references/behavior.md")
			assertPhrases(t, "behavior.md", card,
				"a status code alone, such as 500 or 200, is not proof", "names the code that rejected the attack",
				"differs only in the attack part and whose effect you can see", "let the test read the log",
				"if an attack test is impossible or not allowed, do not try it another way. do not rephrase it, split it up or give it to another agent. go on with the proof below",
				"locked, installed, and loaded by the running application, or by the tool that uses it", "no other copy in an affected version", "normal use of the feature still works",
				`write "cleared by version. attack test: not done" with the reason. never write that the attack is blocked`,
				"a repair of the application's own code, or an unsafe setting:** this is not enough. it stays open",
				"the [structural proof](sources.md#prove-the-result) stays valid for the code scan items that the source handoff names")
			assertPhrases(t, "dependencies.md", readFixture(t, target, dir+"/references/dependencies.md"),
				"lead, worker and reviewer all follow steps 2 and 4 of [behavior and delivery](behavior.md)")
			assertPhrases(t, "stack.md", readFixture(t, target, dir+"/references/stack.md"),
				"check each proof against step 2 of [behavior and delivery](behavior.md)",
				"do not ask for an attack test that is impossible or not allowed",
				"names each open [required follow-up](behavior.md#required-follow-up)")
			_, body, _ := strings.Cut(card, "## PR body")
			assertPhrases(t, "PR body", body, `write "cleared by version. attack test: not done" and the reason`)
		})
	}
}

// TestInstallRequiredFollowUp holds the path of a weakness that an upgrade does
// not remove: found in the strategy, reported in its own section, handed over.
func TestInstallRequiredFollowUp(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			read := func(name string) string { return readFixture(t, target, dir+"/"+name) }
			assertPhrases(t, "strategy.md", read("references/strategy.md"),
				"read what each critical or high advisory is about, and any security warning that the new version prints",
				"upgrading does not remove it", "do not call the advisory fixed", "(behavior.md#required-follow-up)")
			_, section, found := strings.Cut(read("references/behavior.md"), "\n## Required follow-up\n")
			if !found {
				t.Fatal("behavior.md has no section for the required follow-up")
			}
			assertPhrases(t, "Required follow-up", section, "directly under the result", "in the result line",
				"**problem:**", "**risk:**", "**dev team:**", "**owner:**", "**done when:**",
				"required follow-up, not fixed here", "never create, request or print a production key",
				"give the audit report and this report to the agent that does the code scan work", "both parts stay open")
			assertPhrases(t, "SKILL.md", read("SKILL.md"),
				"hand over the audit report and the dependency report with its [required follow-ups](references/behavior.md#required-follow-up)")
			assertPhrases(t, "sources.md", read("references/sources.md"), "[required follow-up](behavior.md#required-follow-up)",
				"with permission for source edits, make the dev team's part", "the owner's part stays open", "keep it out of the scan work list",
				"use the two reports only for the follow-ups. they decide nothing about a scan item")
			assertPhrases(t, "dependencies.md", read("references/dependencies.md"), "open [required follow-ups](behavior.md#required-follow-up)")
		})
	}
}

// TestGuidesNameRequiredFollowUp holds the same handover in the user guides.
func TestGuidesNameRequiredFollowUp(t *testing.T) {
	for file, want := range map[string]string{
		"../../docs/agent/running-a-remediation.md": "name the open [required follow-ups]",
		"../../docs/agent/how-it-works.md":          "in combined work, the code scan agent also receives the audit report and the dependency report",
		"../../docs/dependency-remediation-flow.md": "give the code scan agent the audit report and the dependency report with its [required follow-ups]",
	} {
		text, err := os.ReadFile(filepath.FromSlash(file))
		if err != nil {
			t.Fatal(err)
		}
		assertPhrases(t, file, string(text), want)
	}
}
