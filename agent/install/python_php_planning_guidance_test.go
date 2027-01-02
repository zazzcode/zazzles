package main

import (
	"path/filepath"
	"testing"
)

// eachInstalledCopy installs the skill and runs check on both copies. read
// returns a card by its path below references.
func eachInstalledCopy(t *testing.T, check func(t *testing.T, read func(name string) string)) {
	t.Helper()
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			check(t, func(name string) string { return readFixture(t, target, dir+"/references/"+name) })
		})
	}
}

// TestInstallFindUnusedPackages holds the search for uses before a package is
// upgraded, replaced or overridden.
func TestInstallFindUnusedPackages(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		card := read("dependencies.md")
		uses := guidanceSection(t, "dependencies.md", card, "Find out whether anything uses a package")
		assertPhrases(t, "uses", uses, "upgrade, replace or override", "or when it has no row", "a comment, a page or a document is not a use",
			"list what it registers", "one normal and one refused request", "every package that only it needs",
			"into their own draft, before the upgrades", "with the reason", "the tests must pass before and after")
		const link = "#find-out-whether-anything-uses-a-package"
		assertPhrases(t, "place", uses, "also before a runtime upgrade", "[one rule](stack.md#what-a-draft-stands-on) says what stands on this draft")
		assertOrder(t, "loop", flat(card), "make the [tests work]", "[remove what nothing uses]("+link, "for confirmed end of life")
		assertPhrases(t, "stack.md", read("stack.md"), "**removals that you found** go into the unit `removals`")
		assertPhrases(t, "plan rows", guidanceSection(t, "dependencies.md", card, "Apply a plan row"), "before all of them, [find out", link, "removals come first")
		for _, name := range []string{"stack.md", "substitution.md", "ecosystems/python.md"} {
			assertPhrases(t, name, read(name), "dependencies.md"+link)
		}
		assertPhrases(t, "supervised-trials.md", read("ecosystems/supervised-trials.md"), "`binding_unbound`", "no copy in an affected version is left",
			"for a package that only development uses, the full project is enough", "for a package that you removed or replaced there is no new version")
	})
}

// TestInstallJointMoves holds that only packages that block each other move
// together.
func TestInstallJointMoves(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		assertPhrases(t, "recommendations.md", read("recommendations.md"), "a proposed target for one pin, not as a change that installs alone",
			"move every pinned package that they exclude in the same unit", "whose own exact pin excludes the target",
			"never upgrade everything at once", "exactly the command and package list that it commits")
		assertPhrases(t, "composer.md", read("ecosystems/composer.md"), "name all of them in one command and add `--with-all-dependencies`",
			"a locked package that you did not name, add it by name", "add no others", "add `--dev` for a package in `require-dev`")
	})
}

// TestInstallPythonOrder holds the order of a Python run and the full list of
// installed packages.
func TestInstallPythonOrder(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		card := read("ecosystems/python.md")
		assertOrder(t, "python.md", flat(card), "after the [tests work](../tests.md), take the steps in this order: remove", "## find what nothing uses", "`requires-dist`", "main requests", "python-dotenv",
			"## upgrade the python version", "only when the [runtime card]", "install the old packages on the new python version first", "move only the packages that fail there",
			"cannot be installed there at all", "## write down the full installed list", "also for a complete one", "take each list on its own: production, and development", "throwaway container", "no passwords or keys",
			"each with an exact version, that list is complete and needs no new file", "go on with the next list", "`requirements-dev.lock.txt`",
			"before and after the upgrades", "separate generated file", "how it is made and used")
	})
}
