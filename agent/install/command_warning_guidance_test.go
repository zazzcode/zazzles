package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInstallCommandAndWarningRules holds the four checks of a command that the
// team gets and the advisory that a release only warns about, in both installed
// copies.
func TestInstallCommandAndWarningRules(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			read := func(name string) string { return readFixture(t, target, dir+"/references/"+name) }
			section := func(name, heading string) string {
				_, body, found := strings.Cut(read(name), "\n"+heading+"\n")
				if !found {
					t.Fatalf("%s has no section %q", name, heading)
				}
				body, _, _ = strings.Cut(body, "\n## ")
				return body
			}
			commands := section("behavior.md", "## Commands that you give the team")
			assertPhrases(t, "Commands", commands,
				"each command, update step and undo step that you give the team",
				"each command that the project already documents or runs, in its readme, dockerfile, scripts or ci, and that uses an upgraded package",
				"leave it out** if it is not needed", "choose the one that changes the least",
				"in full what the new version changed about that command, not only the headings",
				"warn** clearly, before the command, if it can delete or change data", "a backup step and a preview step",
				`write "not tried"** if you did not run the command`,
				"run no command and to set up no extra environment",
				"a command of the project stays where it is", "[overview](#start-with-the-overview)", "change the command only when the upgrade needs it")
			assertOrder(t, "Commands", flat(commands), "1. **leave it out**", "2. **read**", "3. **warn**", "4. **write")
			assertPhrases(t, "PR body", section("behavior.md", "## PR body"), "[commands](#commands-that-you-give-the-team)")

			assertPhrases(t, "strategy.md", read("strategy.md"),
				"read what each critical or high advisory is about",
				"sometimes the new version only adds a warning or documentation",
				"check whether the application still does the unsafe thing",
				"if it is still unsafe, do not call the advisory fixed", "[required follow-up](behavior.md#required-follow-up)")
			assertPhrases(t, "The loop", section("dependencies.md", "## The loop"),
				"before you count a critical or high advisory as fixed", "(strategy.md#choose-a-dependency-upgrade)", "only adds a warning",
				"check the [commands for the team](behavior.md#commands-that-you-give-the-team), those of the project too")

			assertPhrases(t, "Checklist", section("stack.md", "## Publish and maintain"),
				"every command, update step and undo step in the pr",
				"each command of the project that uses an upgraded package",
				"[four points](behavior.md#commands-that-you-give-the-team). you need not run them",
				"may try one when in doubt",
				"each critical or high advisory that the pr counts as fixed", "only adds a warning or documentation",
				"the application still does the unsafe thing, it is not fixed")
		})
	}
}

// TestGuideNamesCommandAndWarningRules holds the same rules in the user guide.
func TestGuideNamesCommandAndWarningRules(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("..", "..", "docs", "remediation", "audit", "checking-an-upgrade.md"))
	if err != nil {
		t.Fatal(err)
	}
	assertPhrases(t, "checking-an-upgrade.md", string(text),
		"each command in your readme, dockerfile, scripts or ci that uses an upgraded package",
		`it writes "not tried"`, "both stand in the overview at the top", "changes such a command only when the upgrade needs it", "the reviewer of the draft checks the same four points",
		"the new version only adds a warning or documentation, and your application still does the unsafe thing")
}
