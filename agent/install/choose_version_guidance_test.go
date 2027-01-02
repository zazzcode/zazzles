package main

import "testing"

// TestInstallForcedVersions holds that the parent comes before an override and
// that each forced version is named in the overview.
func TestInstallForcedVersions(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		proof := guidanceSection(t, "dependencies.md", read("dependencies.md"), "Prove an override")
		assertOrder(t, "Prove an override", flat(proof), "always upgrade the parent", "if nothing uses the parent, [remove it]",
			"force a version only when no release of the parent fixes it", "what lets the forced version go away",
			"really loads the forced package", "the finding is not fixed", "[forced versions]")
		assertOrder(t, "overview", flat(guidanceSection(t, "behavior.md", read("behavior.md"), "PR body")), "### not fixed, and why",
			"**forced versions** come directly below the tables", "the parent that needs it", "why upgrading or removing the parent did not work",
			"how you tested it", "what lets it go away", "[required follow-ups]")
	})
}

// TestInstallCooldown holds the limit for new releases and what happens when
// the only fix is younger.
func TestInstallCooldown(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		card := read("cooldown.md")
		assertPhrases(t, "cooldown.md", card, "24 hours, or longer when the project's preferences or its package manager settings say so", "every command that you run",
			"`--before time`", "`minimumreleaseage: 1440`", "`yarn_npm_preapproved_packages=name@version`", "`--min-release-age-exclude=name`", "`policy.cooldown.ignore`", "`--uploaded-prior-to time`",
			"none may be younger than the limit", "for python and composer, audit applies none", "these settings replace it",
			"none of them may be younger than the limit", "write that one in place of 24 hours")
		assertOrder(t, "young fix", flat(card), "if an older release fixes the weakness too, that one is the default", "names this version as the fixed one",
			"new install scripts", "throwaway container without passwords or keys", "do not open a draft with this version",
			"separate draft with only this change", "put nothing on top of it", "never the whole limit", "\"not fixed, and why\"",
			"begin the title with `🚨 under 24 hours old:`", "then the cve, the package and the version", "above everything else", "> [!caution]", "the cooldown period ends: time utc", "advisory: cve, severity, url", "why not wait: reason", "only when the advisory or the known-exploited list",
			"the same for a person and for an agent", "waits until the period ends", "accepts the risk now, and writes the reason",
			"you do not merge it",
			"take the first row that fits", "was asked for by the team", "closes a weakness that the older one leaves open", "two drafts from the same parent", "closes no other weakness", "stack nothing on either draft", "`✅ option a, default (merge only one):`",
			"`🚨 option b, under 24 hours old (merge only one):`", "close the other", "there is no option b", "you close neither")
		assertPhrases(t, "stack.md", read("stack.md"), "stack no other work on an option:", "only slices of the same option stand on it", "is a stack of its own", "merge only one stack", "leave out each draft with a [young release]")
		assertPhrases(t, "SKILL.md", read("../SKILL.md"), "(references/cooldown.md)")
	})
}

// TestInstallVersionCorrections holds the lockfile check, the pnpm steps and
// the corrected sentences of the manager cards.
func TestInstallVersionCorrections(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		for name, want := range map[string][]string{
			"dependencies.md": {"with every manager, read the lockfile", "exit 0 proves nothing", "also when its range already admits it",
				"`action.edits_more`", "without a command never means that there is nothing to do"},
			"ecosystems/pnpm.md": {"11.25.0 and 12.23.0", "for every pnpm row", "from a capture by an older audit", "set a temporary [override]",
				"only if the target stays without the override and no other package moved"},
			"ecosystems/yarn.md":     {"from the yarn commands, commit only `package.json` and `yarn.lock` files", "[cooldown period](../cooldown.md)"},
			"recovery.md":            {"if only the base moved, first check whether the [audited commit still counts]"},
			"ecosystems/composer.md": {"`composer validate --strict --no-check-publish`", "first on the unchanged base"},
			"ecosystems/npm.md":      {"`npm install-scripts approve name`"},
			"recommendations.md":     {"use the group's target"},
			"runtimes.md":            {"check the supported lines above the target, up to `runtime.newest`, smallest first", `or "unknown"`},
			"stack.md":               {"never go around the refusal", "keep the audited commit as `baseline_revision`", "otherwise run audit again on the new base"},
			"behavior.md":            {"no copy in an affected version is left", "by its own output, not only by the image tag"},
		} {
			assertPhrases(t, name, read(name), want...)
		}
	})
}
