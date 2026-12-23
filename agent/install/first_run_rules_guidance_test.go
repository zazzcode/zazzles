package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestInstallFirstRunRules holds the rules the first complete remediation run
// added: each one is in the card an agent opens for that step, in both copies.
func TestInstallFirstRunRules(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, tc := range []struct {
		rule, card string
		want       []string
	}{
		{"override is proved", "dependencies.md", []string{
			"where the installed version reads it", "](ecosystems/index.md)", "if the row has a command, use its key", "narrowest key", "a successful install is no proof",
			"every copy which was not affected kept its version", "show that your test runs that code",
			"hold the row and report the override as not proven"}},
		{"one plan", "dependencies.md", []string{
			"one plan for the whole stack", "same copy, another class or target", "record both proposals and the reason",
			"a copy or advisory that the baseline did not have", "the planned target is now affected itself"}},
		{"major version", "strategy.md", []string{
			"loses security support within twelve months", "decide once for every place", "when its security fixes end",
			"try the higher version in a separate checkout", "similar rework:** take the higher version",
			"while it still gets security fixes", "support date is unknown", "do not settle on it"}},
		{"cause of a blocked attack", "behavior.md", []string{
			"show that the fix is what stopped it", "still reaches that code", "fix in front of it, or code removed",
			"the attack must work on the old one"}},
		{"stale statements", "behavior.md", []string{
			"companion packages", "tests that expect the flaw", "statements that the change makes false", "dated records",
			"repeat the search on the finished unit"}},
		{"each layer", "migration.md", []string{
			"state what behavior changes, or that none does, and what will prove it", "such as a refresh or an override"}},
		{"place of plans", "migration.md", []string{
			"`.zazzles/specs/` is the default place", "keep the same review and pinned revision", "without a link or a local path", "no specification-only draft for a private design"}},
		{"private evidence", "stack.md", []string{"where evidence is kept private, state its results in the pr body"}},
		{"saved reviews", "stack.md", []string{
			"finish writing the evidence before the review starts", "save each review report as the reviewer returned it",
			"model, the round and the exact revision", "only when a saved report passes that revision"}},
		{"saved design review", "migration.md", []string{"save the report as [branch management](stack.md#publish-and-maintain) says"}},
		{"pnpm steps", "ecosystems/pnpm.md", []string{
			"verified on pnpm 11", "only from `pnpm-workspace.yaml`", "still exits 0", "`pnpm update name... --depth infinity --no-save --ignore-scripts` in a single project",
			"`pnpm -r update name... --depth infinity --no-save --ignore-scripts` in a workspace with members", "remove an unused dependency",
			"no other parent asks for a range that admits",
			"not with the installed one", "`anymatch>picomatch`", "--frozen-lockfile", "add `--prod`"}},
		{"npm override", "ecosystems/npm.md", []string{"`overrides` in the root `package.json`", "](../dependencies.md#prove-an-override)"}},
		{"yarn override", "ecosystems/yarn.md", []string{"`resolutions` in the root `package.json`", "](../dependencies.md#prove-an-override)"}},
	} {
		for _, dir := range []string{skillDir, guidesDir} {
			t.Run(dir+"/"+tc.rule, func(t *testing.T) {
				body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, dir+"/references/"+tc.card))), " ")
				for _, phrase := range tc.want {
					if !strings.Contains(body, phrase) {
						t.Errorf("%s omits %q", tc.card, phrase)
					}
				}
			})
		}
	}
}
