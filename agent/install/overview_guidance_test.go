package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInstallPullRequestOverview holds the overview at the top of each pull
// request, and the cards that send facts and questions there, in both copies.
func TestInstallPullRequestOverview(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			read := func(name string) string { return readFixture(t, target, dir+"/"+name) }
			card := read("references/behavior.md")
			_, body, found := strings.Cut(card, "\n## PR body\n")
			if !found {
				t.Fatal("behavior.md has no section for the PR body")
			}
			assertPhrases(t, "PR body", body,
				"the pr is the only way to reach the team", "never wait for an answer", "what needs an approval is not done, and stands in the pr with the reason",
				`never write only "see the report"`, "omit secrets, private data and working attacks",
				`"not fixed" also holds everything that is undecided, was not checked or waits for an approval`,
				"each with the possible answers and what you did meanwhile", "packages that could not be checked",
				"the last draft covers the whole run and links the others", "if the run ends without a draft, open an issue with the same overview, if you are allowed to",
				"all five points follow there in full")
			assertOrder(t, "PR body", flat(body), "### start with the overview", "### fixed", "### not fixed, and why", "### then the details", "**decision**")
			if strings.Contains(flat(card), "in the report.\" never create") {
				t.Error("behavior.md still sends the reader of a PR to the report")
			}
			for _, name := range []string{"dependencies", "prepare-text", "project-settings", "publisher-advisories", "recovery", "review-log", "runtimes", "sources", "stack", "strategy"} {
				assertPhrases(t, name, read("references/"+name+".md"), "[overview](behavior.md#start-with-the-overview)")
			}
			assertPhrases(t, "SKILL.md", read("SKILL.md"), "[overview](references/behavior.md#start-with-the-overview)", "never wait for an answer")
			assertPhrases(t, "sources.md", read("references/sources.md"),
				"stop the code scan work, put the question in the overview and continue other work", "its open items and questions also stand in full")
			for _, name := range []string{"references/behavior.md", "references/sources.md", "references/strategy.md", "references/review-log.md"} {
				for _, old := range []string{"tell the owner", "first in the report", "stop and ask the owner", "every command; ask the owner"} {
					if strings.Contains(flat(read(name)), old) {
						t.Errorf("%s still says %q", name, old)
					}
				}
			}
		})
	}
}

// TestGuideNamesPullRequestOverview holds the same start in the user guide.
func TestGuideNamesPullRequestOverview(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("..", "..", "docs", "agent", "running-a-remediation.md"))
	if err != nil {
		t.Fatal(err)
	}
	assertPhrases(t, "running-a-remediation.md", string(text),
		"start the text of each draft with [what is fixed, and what is not and why]", "the pull request is the only way to reach the team")
}
