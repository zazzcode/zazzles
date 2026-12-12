package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallRecommendationEvidenceGuidance(t *testing.T) {
	target := t.TempDir()
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")

	checks := []struct {
		path string
		want []string
	}{
		{"SKILL.md", []string{
			"references/recommendations.md", "capture and read audit recommendation evidence", "where supported and authorized",
		}},
		{"references/dependencies.md", []string{
			"recommendations.md", "at baseline intake", "even with zero package findings", "after a runtime change",
			"before package selection", "final candidate revision", "exact published head", "exact integrated commit",
		}},
		{"references/strategy.md", []string{
			"recommendations.md", "compare audit recommendations with native and targeted trials", "explain divergence",
		}},
		{"references/ecosystems.md", []string{
			"recommendations.md", "coverage.projects[]", "--remediation-facts", "all and production", "signed inventory",
		}},
		{"references/stack.md", []string{
			"recommendations.md", "draft pr review checklist", "recommendation evidence", "exact published head", "only the owner",
		}},
		{"references/recommendations.md", []string{
			"--remediation-facts", "npm and pnpm", "python", "composer", "--package-freshness", "--inspect-artifacts",
			"optional for exploratory trials", "all and production scopes", "combined capture", "private data",
			"actual recommendation assessment scope", "--sources", "--offline",
			"inspect --require-recommendations", "coverage --require-recommendations", "exit 2", "recommendations_available",
			"inspect.coverage[]", "coverage.projects[]", "recommendation_evidence.status", "available", "partial", "missing", "unsupported",
			"recommendation_evidence.reasons", "recommendation_evidence.recovery", "absent evidence cannot establish a zero result",
			"digest.md", "remediation.json", "ordered actions", "runtime", "coverage gaps", "native and targeted",
			"audit enrich --out disposable-copy --remediation-facts", "private disposable copy", "re-pin and replay", "fresh pinned capture",
			"never replace the signed baseline", "continue independent work", "hold closure for affected work",
		}},
	}
	for _, dir := range []string{skillDir, guidesDir} {
		for _, check := range checks {
			path := dir + "/" + check.path
			t.Run(path, func(t *testing.T) {
				body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, path))), " ")
				for _, phrase := range check.want {
					if !strings.Contains(body, phrase) {
						t.Errorf("installed guidance omits %q", phrase)
					}
				}
			})
		}
	}
}
