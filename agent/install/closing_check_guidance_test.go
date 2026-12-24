package main

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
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
			order := guidanceSection(t, "SKILL.md", skill, "The order of a run")
			assertOrder(t, "the order of a run", flat(order),
				"1. step 0.",
				"start that record with the list [before your final message](#before-your-final-message)",
				"9. check the list [before your final message](#before-your-final-message)")
			list := guidanceSection(t, "SKILL.md", skill, "Before your final message")
			assertPhrases(t, "Before your final message", list,
				"copy this list into the work record in `.zazzles/runs/` at the start of the run",
				"a new session goes on with the copy that is there", "update it as each pull request is finished",
				"a point is done only with its proof beside it", "the reviewed commit", "the name of the saved review report", "the audit folder",
				"if something is missing, do it without asking, within the limits of the cards. if you cannot",
				"after the [last review round]", "or a forced push", `say so in the pull request, under "not fixed, and why"`)
			assertOrder(t, "Before your final message", flat(list),
				"1. every pull request has a [passed review of its latest version]", `or says "not reviewed by another agent"`,
				"2. each review is [saved in full, word for word]",
				"3. a [final audit]", "of the last version is saved", "with several drafts, also audit [one commit that holds every reviewed dependency draft]",
				"4. no [published]", "branch was rewritten or force-pushed", "proof: the commits that you pushed are still in it",
				"5. the last pull request shows the [final state of the whole run]")
			links := regexp.MustCompile(`\]\((references/[^)#]+)#([^)]+)\)`).FindAllStringSubmatch(list, -1)
			var targets []string
			for _, link := range links {
				targets = append(targets, strings.TrimPrefix(link[1], "references/")+"#"+link[2])
			}
			want := []string{
				"stack.md#publish-and-maintain", "stack.md#publish-and-maintain",
				"dependencies.md#the-loop", "stack.md#integrate-the-drafts",
				"stack.md#publish-and-maintain", "behavior.md#start-with-the-overview",
				"stack.md#publish-and-maintain", "behavior.md#start-with-the-overview",
			}
			if !slices.Equal(targets, want) {
				t.Fatalf("the list links %v, want %v", targets, want)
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
		`or says "not reviewed by another agent"`, "saved word for word", "a final audit of the last version", "one commit that holds every reviewed dependency draft",
		"no published branch was rewritten or force-pushed", "within its other limits", "the final state of the whole run")
}
