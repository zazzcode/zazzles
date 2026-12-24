package main

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestInstallClosingCheck holds the list that an agent goes through before its
// final message, and the places in the order of a run that lead to it.
func TestInstallClosingCheck(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			skill := readFixture(t, target, dir+"/SKILL.md")
			order := section(t, skill, "The order of a run")
			assertOrder(t, "the order of a run", flat(order),
				"1. start the work record with the list [before your final message](#before-your-final-message)",
				"then do step 0",
				"9. check the list [before your final message](#before-your-final-message)")
			list := section(t, skill, "Before your final message")
			assertPhrases(t, "Before your final message", list,
				"copy this list into the work record in `.zazzles/runs/` at the start of the run",
				"a new session goes on with the copy that is there", "update it as each pull request is finished",
				"a point is done only with its proof beside it", "the reviewed commit", "the name of the saved review report", "the audit folder",
				"if something is missing, do it without asking. if you cannot, say so in the pull request")
			assertOrder(t, "Before your final message", flat(list),
				"1. every pull request has a [passed review of its latest version]", `or says "not reviewed by another agent"`,
				"2. each review is [saved in full, word for word]",
				"3. a [final audit]", "of the last version is saved",
				"4. no branch that was already [published]", "was replaced",
				"5. the last pull request shows the [final state of the whole run]")
			links := regexp.MustCompile(`\]\((references/[^)#]+)#([^)]+)\)`).FindAllStringSubmatch(list, -1)
			if len(links) != 5 {
				t.Fatalf("the list has %d links to rules, want 5", len(links))
			}
			for _, link := range links {
				card := readFixture(t, target, path.Join(dir, link[1]))
				heading := strings.ReplaceAll(link[2], "-", " ")
				if !strings.Contains(strings.ToLower(card), "# "+heading+"\n") {
					t.Errorf("%s has no heading for #%s", link[1], link[2])
				}
			}
		})
	}
}

// TestGuideNamesClosingCheck holds the same check in the rules for users.
func TestGuideNamesClosingCheck(t *testing.T) {
	read := func(name string) string {
		text, err := os.ReadFile(filepath.Join("..", "..", "docs", "remediation", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	assertPhrases(t, "README.md", read("README.md"), "(shared/pull-requests.md#check-the-whole-run-before-the-last-message)")
	assertPhrases(t, "pull-requests.md", read("shared/pull-requests.md"), "## check the whole run before the last message",
		`or says "not reviewed by another agent"`, "saved word for word", "a final audit of the last version",
		"no published branch was replaced", "the final state of the whole run")
}

// section returns the text under one second-level heading.
func section(t *testing.T, text, heading string) string {
	t.Helper()
	_, rest, found := strings.Cut(text, "\n## "+heading+"\n")
	if !found {
		t.Fatalf("missing section %q", heading)
	}
	body, _, _ := strings.Cut(rest, "\n## ")
	return body
}
