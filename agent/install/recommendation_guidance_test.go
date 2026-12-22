package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallRecommendationEvidenceGuidance(t *testing.T) {
	target := fixtureTarget(t)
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
			"before selecting the `dependent` actions", "final candidate revision", "exact published head", "exact integrated commit",
		}},
		{"references/strategy.md", []string{
			"recommendations.md", "compare audit recommendations with native and targeted trials", "explain divergence",
		}},
		{"references/ecosystems.md", []string{
			"recommendations.md", "coverage.projects[]", "--remediation-facts", "all and production", "signed inventory",
			`coverage --require-recommendations . "$revision" "$all_bundle"`,
			`coverage --require-recommendations . "$revision" "$prod_bundle"`,
			"|| all_status=$?", "|| prod_status=$?", "exit 0", "exit 1", "exit 2",
			"continue independent supervised work", "](#check-both-scopes)",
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
			"check the evaluated runtime", "even when the plan has no actions", "recorded runtime source and evaluated version",
			"independently measured release in each target environment", "effective runtime selectors", "explicit support promises",
			"declared compatibility floor", "an unbound runtime", "minimum runtime versions of locked and proposed packages",
			"keep a compatible, maintained line", "hold conflicting runtime advice and actions that depend on it",
			"continue using independent recommendations", "capture fresh audit evidence for all and production scopes",
			"run the native resolver on that line", "record the conflict, why the plan diverged and the resolver outcome",
			"audit enrich --out disposable-copy --remediation-facts", "private disposable copy", "re-pin and replay", "fresh pinned capture",
			"never replace the signed baseline", "continue independent work", "hold closure for affected work",
			"`basis`", "`prerequisite`", "`layer`", "`eligibility`", "`runtime_option`", "`conflicts`", "`excluded`",
			"`current_basis`", "`observed[]`", "recommended_below_locked_minimum", "`dependent`", "`independent`",
			"reevaluate_copy", "candidate_evaluator_outdated", "audit ingest --raw", "--reevaluate", "lifecycle_replay_mismatch",
			"other than `recommended_below_locked_minimum`, which is a planning decision", "the strict check does not hold on it",
			"retrying the capture with the same inputs leaves the limitation in place", "candidate_evaluator_newer", "never reevaluate it",
			"do not repeat a capture that cannot improve", "each digest row with a target is ready for a trial",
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
		// An older evaluator is migrated offline with reevaluate_copy; no reference advises
		// Audit enrichment for it.
		for _, path := range referenceFiles(t, target, dir) {
			body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, path))), " ")
			for sentence := range strings.SplitSeq(body, ". ") {
				if strings.Contains(sentence, "evaluator") && strings.Contains(sentence, "enrich") {
					t.Errorf("%s advises enrichment for an older evaluator: %q", path, sentence)
				}
			}
		}
	}
}

// TestSkillShowsAuditsContextDeclaration keeps the skill's declaration the same as the one in
// Audit's reference, which names every field.
func TestSkillShowsAuditsContextDeclaration(t *testing.T) {
	const start = "```json\n{\n  \"schema\": \"zazzles.audit.comparison-context/v1\""
	block := func(path ...string) string {
		body, err := os.ReadFile(filepath.Join(append([]string{"..", ".."}, path...)...))
		if err != nil {
			t.Fatal(err)
		}
		_, rest, found := strings.Cut(string(body), start)
		example, _, closed := strings.Cut(rest, "\n```")
		if !found || !closed {
			t.Fatalf("%v has no context declaration", path)
		}
		return example
	}
	want := block("docs", "audit", "reference", "compare.md")
	if got := block("agent", "assets", "remediate", "references", "records.md"); got != want {
		t.Errorf("the skill's declaration is\n%s\nAudit's reference has\n%s", got, want)
	}
}

func TestRecommendationWalkthroughOrdersStrictChecks(t *testing.T) {
	body := readFixture(t, filepath.Join("..", ".."), "docs/agent/running-a-remediation.md")
	for _, step := range []string{
		`"$audit" run --target "$base_checkout"`,
		`"$tool" inventory "$repo" "$base"`,
		`"$tool" inspect --require-recommendations "$work/baseline.json"`,
		`|| baseline_status=$?`,
		`case "$baseline_status" in`,
		`exit "$baseline_status"`,
		`jq '{qualified, recommendations_available, reasons, coverage, keys}' "$work/intake.json"`,
		"## Prepare and inspect the trial",
		`"$audit" run --target "$trial_checkout"`,
		`"$tool" inventory "$repo" "$trial"`,
		`"$tool" inspect --require-recommendations "$work/candidate.json"`,
		`|| candidate_status=$?`,
		`case "$candidate_status" in`,
		`exit "$candidate_status"`,
		`"$tool" discover "$work/before" "$work/after"`,
	} {
		var found bool
		_, body, found = strings.Cut(body, step)
		if !found {
			t.Fatalf("remediation walkthrough omits or misorders %q", step)
		}
	}
}
