package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInstallPublisherLookup holds the lookup of advisories that only the
// publisher has listed, and the places that lead to it, in both copies.
func TestInstallPublisherLookup(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			read := func(name string) string { return readFixture(t, target, dir+"/"+name) }
			card := read("references/publisher-advisories.md")
			assertPhrases(t, "publisher-advisories.md", card,
				"**every** installed package, direct and transitive, also those that you do not change",
				"at the baseline, after its audit capture", "before you choose a version", "on the final head",
				"or github answers 404 in step 3, take the address of the newest version from the public registry", "make at most eight requests at a time, here and in step 3", "if you cannot tell, treat the package as private", "never send the name of a private package to a public service",
				"gh api --hostname github.com --paginate", "security-advisories?state=published&per_page=100", "go through every advisory of the repository and rule it out only for one of these reasons",
				"another spelling, or an older or newer name of the same package, is not a different one", "at or above the fixed version of its own release line", "read the text of every other advisory. it is a match, or undecided",
				"where `owner/name` alone means github", "without `.git` at the end, and only if both parts consist of letters, digits, `.`, `_` and `-`",
				"an empty list counts as zero, except for these two. if you are not sure", "such as `symfony/*` and `illuminate/*`: ask the main repository", "such as django, or one outside github: read that list",
				"audit already lists it for that version under the same ghsa or cve number",
				"whether it is fixed or open. if neither audit nor a publisher has an open one, write", "name the tool that audit used",
				"a comma can also separate release lines: `< 1.1.22, >= 2.0.0 < 2.1.8` includes 1.1.11", "name the publisher as the source in the pr",
				"apart from audit's counts and from the signed records", `never write only "all advisories cleared"`,
				"list each package that you could not check, with the reason", "a failed request is not a zero")
			assertOrder(t, "publisher-advisories.md", flat(card), "1. **list**", "2. **find the source repository**", "3. **get the advisories**", "4. **compare**", "5. **plan**")
			assertPhrases(t, "SKILL.md", read("SKILL.md"), "(references/publisher-advisories.md)")
			assertPhrases(t, "dependencies.md", read("references/dependencies.md"),
				"[look up the publishers' own advisories](publisher-advisories.md) for every installed package",
				"check each target against its [publisher's advisories](publisher-advisories.md)",
				"[lookup at the publishers](publisher-advisories.md) on the final head", "which sources show zero on which date")
			assertPhrases(t, "strategy.md", read("references/strategy.md"), "(publisher-advisories.md)")
			assertPhrases(t, "stack.md", read("references/stack.md"), "[publishers](publisher-advisories.md) included")
			root := filepath.Join(target, filepath.FromSlash(dir))
			err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() || filepath.Ext(path) != ".md" {
					return err
				}
				text, err := os.ReadFile(path)
				if err == nil && strings.Contains(flat(string(text)), "by hand") {
					t.Errorf("%s says \"by hand\"; name the steps and the source instead", path)
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestGuideNamesPublisherLookup holds the same lookup in the user guide.
func TestGuideNamesPublisherLookup(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("..", "..", "docs", "agent", "running-a-remediation.md"))
	if err != nil {
		t.Fatal(err)
	}
	assertPhrases(t, "running-a-remediation.md", string(text),
		"[look up the publishers' advisories]", "for every installed package. report which sources show zero, and on which date")
}
