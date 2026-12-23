package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallDraftImplementationGuidance(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")

	type guidanceCheck struct {
		path string
		want []string
	}
	checks := []guidanceCheck{
		{setupPath, []string{"independent review", "pin", "draft", "proposal", "prior owner approval", "signed",
			"independent agent review", "fixes", "re-review", "final head"}},
		{targetSpecPath + "/README.md", []string{"independent review", "pin", "draft", "proposal", "prior owner approval", "signed", "merge",
			"independent agent review", "fixes", "re-review", "final head"}},
		{targetSpecPath + "/specs-index.md", []string{"reviewed revision", "draft", "proposal", "owner approval", "merge", "signed",
			"independent agent review", "fixes", "re-review", "final head"}},
	}
	for _, dir := range []string{skillDir, guidesDir} {
		for _, entry := range []string{"/SKILL.md", "/references/dependencies.md"} {
			checks = append(checks, guidanceCheck{dir + entry,
				[]string{"without waiting for owner approval", "unless stricter instructions apply",
					"independent agent review", "fixes", "final head", "draft", "signed"}})
		}
		checks = append(checks, guidanceCheck{dir + "/references/migration.md",
			[]string{"independent review", "proposal", "owner approval", "signed", "draft"}})
		for card, order := range map[string]string{"stack": "upgrade the runtime before the packages", "strategy": "runtime first"} {
			checks = append(checks, guidanceCheck{dir + "/references/" + card + ".md",
				[]string{"mutually exclusive", "same parent", "pros and cons", "draft", "runtimes.md", order}})
		}
	}
	for _, check := range checks {
		t.Run(check.path, func(t *testing.T) {
			body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, check.path))), " ")
			switch check.path {
			case setupPath, targetSpecPath + "/README.md", skillDir + "/references/migration.md", guidesDir + "/references/migration.md":
				check.want = append(check.want, "draft pr is the owner review gate", "runtime", "end-of-life")
			}
			for _, phrase := range append(check.want, "only the owner", "ready") {
				if !strings.Contains(body, phrase) {
					t.Errorf("installed guidance omits %q", phrase)
				}
			}
			for _, stale := range []string{
				"obtain owner acceptance of the exact specification revision",
				"ask the owner to accept the exact revision",
				"obtain acceptance of the exact revision",
				"obtain approval for the exact migration specification",
			} {
				if strings.Contains(body, stale) {
					t.Errorf("installed guidance still mandates %q", stale)
				}
			}
		})
	}
}
