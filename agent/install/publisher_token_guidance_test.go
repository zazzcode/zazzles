package main

import (
	"os"
	"path/filepath"
	"testing"
)

const tokenCheck = `printenv zazzles_audit_github_token | grep -q . && echo set || echo "not set"`

// TestInstallPublisherToken holds what the agent does when the publisher check
// could not finish, and what it never does with a token, in both copies.
func TestInstallPublisherToken(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			card := readFixture(t, target, dir+"/references/publisher-advisories.md")
			assertPhrases(t, "publisher-advisories.md", card,
				tokenCheck, "never print its value",
				"`no_access` and the cause `http 401, token refused`", "this is never a clean result",
				"`state` is `rate_limited`), and the command says `set`", "run the same audit again, on the same commit, into a new folder. it goes on from the shared cache",
				"the command says `not set`:** do the steps below for what is left. name the variable once in the overview", "without any permission",
				"first read [when the check could not finish](#when-the-check-could-not-finish)", "take the first case that applies",
				"use the new capture in place of the first one", "if it stops again, do the steps below",
				"the team has to renew or remove it", "docs/agent/installing.md#optional-a-github-token-for-publisher-advisories",
				"never create a token, never ask for one in the chat, and never put the token of a signed-in `gh`", "or any other token that you find, into the variable",
				"| `rate_limited` | first read [when the check could not finish]", "only for what is left, as for `partial`",
				"do not compare the count of an audit whose check stopped early", "with the count of another audit",
				`gh api --hostname github.com --paginate`)
			// The way to each case, in the order in which the card gives them.
			assertOrder(t, "publisher-advisories.md", flat(card), "## let audit look first",
				"where `state` is not `done`, first read [when the check could not finish]", "### when the check could not finish",
				"take the first case that applies", "**github refused the token:**", "say this in the pr's [overview]",
				"**the check stopped at a rate limit** (", "**the check stopped at a rate limit, and", "## steps")
		})
	}
}

// TestGuideSetsUpPublisherToken holds the setup of the optional token in the
// install guide, and the pages that lead to it.
func TestGuideSetsUpPublisherToken(t *testing.T) {
	read := func(name string) string {
		text, err := os.ReadFile(filepath.FromSlash(name))
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	guide := read("../../docs/agent/installing.md")
	assertPhrases(t, "installing.md", guide,
		"60 requests an hour without a token", "[5,000 with one", "sends the token only to `api.github.com` and never prints or saves it",
		"does not read `gh_token` or `github_token`",
		"\"github refused the token in `zazzles_audit_github_token` (http 401)\"",
		"restart the agent and your terminal, and check. `set` does not show which token it is",
		"a person does these steps, not an agent", "fine-grained tokens", "add no permission", "an expiry date",
		"allow public repositories only", "outside the project", tokenCheck, "**renew it**", "**remove it.**",
		"### claude code in the desktop app", "### codex", "### ci", "| another agent |", "add the check of step 3 before the audit command", "${{ secrets.zazzles_audit_github_token }}")
	assertOrder(t, "installing.md", flat(guide), "1. **create the token.**", "2. **save it outside the project",
		"3. **check it from inside the agent's own shell.**", "4. **renew it**", "5. **remove it.**")
	const link = "installing.md#optional-a-github-token-for-publisher-advisories"
	for _, page := range []string{"../../docs/audit/advisory-sources.md", "../../docs/audit/reference/rules/advisories.md", "../../docs/agent/running-a-remediation.md"} {
		assertPhrases(t, page, read(page), link)
	}
}
