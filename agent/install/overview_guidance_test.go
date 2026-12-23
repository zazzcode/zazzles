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
				"each one covers its own part and links the last one", "the last draft covers the whole run, always with the tables, and links the others",
				"as far as your permission to publish allows", "is not fixed, even when audit no longer lists it",
				"a code scan item is fixed only when it is `repaired` and a verifier accepted it", "says so in one sentence instead of the tables", "if the run ends without a draft, open an issue with the same overview, if you are allowed to",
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
			for _, name := range []string{"references/behavior.md", "references/sources.md", "references/strategy.md", "references/review-log.md", "references/project-settings.md", "references/dependencies.md"} {
				for _, old := range []string{"tell the owner", "first in the report", "stop and ask the owner", "every command; ask the owner",
					"after asking the owner", "ask the owner and continue", "with the project before relying", "reconcile it with the project", "escalate only"} {
					if strings.Contains(flat(read(name)), old) {
						t.Errorf("%s still says %q", name, old)
					}
				}
			}
		})
	}
}

// TestStandardsNamePullRequest holds that the seeded standards send conflicts
// and proposed answers to the pull request, not to a report.
func TestStandardsNamePullRequest(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for name, want := range map[string]string{
		"project-preferences.md": "an agent may propose one in the pull request",
		"README.md":              "the agent names the conflict in the pull request",
	} {
		text := readFixture(t, target, ".zazzles/standards/"+name)
		assertPhrases(t, name, text, want)
		for _, old := range []string{"in its report", "in your report", "reports the conflict"} {
			if strings.Contains(flat(text), old) {
				t.Errorf("%s still says %q", name, old)
			}
		}
	}
}

// TestGuideNamesPullRequestOverview holds the same start in the user guide, and
// that the guides let no question stop the run.
func TestGuideNamesPullRequestOverview(t *testing.T) {
	for name, want := range map[string][]string{
		"running-a-remediation.md": {"start the text of each draft with [what is fixed, and what is not and why]", "the pull request is the only way to reach the team"},
		"how-it-works.md":          {"the agent asks it in the pull request and does not wait for the answer"},
	} {
		text, err := os.ReadFile(filepath.Join("..", "..", "docs", "agent", name))
		if err != nil {
			t.Fatal(err)
		}
		assertPhrases(t, name, string(text), want...)
	}
}
