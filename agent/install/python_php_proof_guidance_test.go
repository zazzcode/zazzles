package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// guidanceSection returns the text of one "## " section of a card.
func guidanceSection(t *testing.T, name, text, heading string) string {
	t.Helper()
	_, rest, found := strings.Cut(text, "\n## "+heading+"\n")
	if !found {
		t.Fatalf("%s has no section %q", name, heading)
	}
	body, _, _ := strings.Cut(rest, "\n## ")
	return body
}

// TestInstallPythonPHPProof holds what proves a fix where the signed commands
// refuse the project, in both installed copies.
func TestInstallPythonPHPProof(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			read := func(name string) string { return readFixture(t, target, dir+"/references/"+name+".md") }
			trials := read("ecosystems/supervised-trials")
			assertPhrases(t, "supervised-trials.md", trials, "limits the signature, not the work", "open drafts as usual", "say in the pr that the result is unsigned")
			proof := guidanceSection(t, "supervised-trials.md", trials, "Prove a fix")
			assertPhrases(t, "Prove a fix", proof,
				"only when all of this is true, for the full project and for production",
				"a new audit run completed every check", "it no longer lists the advisory",
				"the new locked version is outside the affected range that the first audit run recorded",
				"only missing from the list proves nothing", "`inventory` refuses these projects",
				"`unverified` is undecided, not fixed", "`environment_unobserved`", "`--runtime-evidence` does not change this", "at both commits", "`predicate_unsupported`",
				"none of them is the package that you fixed", "names only packages or lines that audit did not audit", "lists the fixed package with its new version",
				"for a package that only development uses, the full project is enough: 1. in `findings.json`", "\"incomplete composer audit coverage\"", "\"composer omits unversioned branches from advisory checks\"",
				"with a version number, not a branch",
				"if the advisory lookup itself failed, or the package or its scope was not checked, nothing counts",
				"never call the project clean", "did not audit stays open", "is `audited` with exit 0 or 1", "`binding_not_bound`",
				"capture that layer before you change any package", "`environment_changed`",
				"says `open`, and `tracking.libraries[]` shows the same package version", "if `immediate` says `open`, the advisory is open", "in every other case it is undecided")
			assertOrder(t, "Prove a fix", flat(proof), "`--scope all`", "`--scope prod`", "commit the trial",
				"`audit compare --before base --after trial --format evidence`", "`stack repo plan`", "`--parent parent`")
			assertPhrases(t, "dependencies.md", read("dependencies"), "[prove a fix](ecosystems/supervised-trials.md#prove-a-fix) in place of `outcome`",
				"[their own commands](ecosystems/supervised-trials.md#prove-a-fix)", "cannot be signed. do the work and open the drafts as usual")
			assertPhrases(t, "strategy.md", read("strategy"), "python and php work is done as usual, but its result [cannot be signed]")
			for _, name := range []string{"ecosystems/python", "ecosystems/composer"} {
				assertPhrases(t, name, read(name), "[prove each fix](supervised-trials.md#prove-a-fix)")
			}
			assertPhrases(t, "index.md", read("ecosystems/index"), "do the work and open the drafts as usual, but the result cannot be signed")
		})
	}
}

// TestInstallUncheckedPackages holds the lookup of a package that Audit does
// not audit and the commit rule for a package from Git, in both copies.
func TestInstallUncheckedPackages(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			read := func(name string) string { return readFixture(t, target, dir+"/"+name) }
			card := read("references/dependencies.md")
			lookup := guidanceSection(t, "dependencies.md", card, "Look up a package that Audit does not check")
			assertOrder(t, "lookup", flat(lookup), "find its source repository and the full commit", "use its exact version in place of the commit", "read which packages it needs from its own files",
				"do not run its code", "source repository's security advisories", "osv", "private packages",
				`"not audited by audit"`, "the sources that you searched, the date", `"no advisory found in these sources", not "clean"`)
			pin := guidanceSection(t, "dependencies.md", card, "Pin a package from Git to a commit")
			assertPhrases(t, "pin", pin, "without asking", "use the commit that the application has now", "gets the checks of an upgrade",
				"`package-lock.json`", "`pnpm-lock.yaml`", "| yarn 1 |", "| yarn 4 |", "`source.reference`", "in composer, do this only for a branch", "and to `npm ci`", "`vcs_info.commit_id`", "`resolved_reference`",
				"if the commit cannot be found, change nothing", "do not take the newest commit in its place",
				"also security fixes, no longer arrive by themselves", "[overview](behavior.md#start-with-the-overview)")
			const lookupLink, pinLink = "dependencies.md#look-up-a-package-that-audit-does-not-check", "dependencies.md#pin-a-package-from-git-to-a-commit"
			assertPhrases(t, "SKILL.md", read("SKILL.md"), lookupLink, pinLink)
			assertPhrases(t, "python.md", read("references/ecosystems/python.md"), lookupLink, pinLink, "do not remove the line to get a clean result",
				"has no `output`, or that output lists no package", "audit checked no package of that file", "look up every package in the file")
			assertPhrases(t, "composer.md", read("references/ecosystems/composer.md"), pinLink, lookupLink,
				"[still count](supervised-trials.md#when-audit-cannot-check-every-package)")
		})
	}
}

// TestGuidePythonPHPProof holds the commands for these projects in the
// operator's guide.
func TestGuidePythonPHPProof(t *testing.T) {
	raw, err := os.ReadFile("../../docs/agent/running-a-remediation.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(raw), "\n### Python and PHP projects\n")
	if !found {
		t.Fatal("the running guide has no section for Python and PHP projects")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	assertPhrases(t, "running guide", section, "`inventory` exits with 1", "compare --before", "`binding_not_bound`", "`unverified` is undecided", "supervised-trials.md#prove-a-fix")
}
