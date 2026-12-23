package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallSourceNavigation(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		card := readFixture(t, target, dir+"/references/sources.md")
		for _, phrase := range []string{"scan-inspect --evidence", "execution_complete", "reused_from", "scan-locate", "entry_ambiguous", "scan-compare", "scan-verify", "source-only", "integrated revision"} {
			if !strings.Contains(card, phrase) {
				t.Errorf("%s source card omits %q", dir, phrase)
			}
		}
		_, selection, _ := strings.Cut(card, "## Select work from Scan evidence")
		selection, _, _ = strings.Cut(selection, "\n## ")
		selection = strings.Join(strings.Fields(selection), " ")
		for _, phrase := range []string{"`scan-packet` output for the selected `work_id`", "adds no work",
			"`to_verify` text names evidence for the operator to obtain and is not proof",
			"`same_operation` lists only callers the saved report has a use for",
			"A sink without a byte range or a file digest, such as a setting without a range, is no operation",
			// 350.27 and 350.30: every home in rank order, the rank as plan.
			"`kinds: [\"card\",\"route\",\"setting\"]`", "the ranks run from 1 without a gap",
			"`cards_recorded: false` still lists every route", "never zero",
			"Work the lowest rank inside your selection that is not held.",
			"Report ranks outside the selection as skipped, never as done.",
			"A held item stays pending while the next one proceeds.",
			"Each work ID of the intake must stand in exactly one row",
			"Do not plan from a saved packet that has no `impact_entries` or that disagrees with the index:",
			"request it again from the same capture and never guess a rank.",
			"Do not score items yourself; a new capture needs a new index."} {
			if !strings.Contains(selection, phrase) {
				t.Errorf("%s work selection omits %q", dir, phrase)
			}
		}
	}
}

func TestInstallSourceDisposition(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		body := readFixture(t, target, dir+"/references/sources.md")
		for _, check := range []struct {
			action string
			want   []string
		}{
			{"investigate", []string{"`investigation`", "exact comparison", "`claim_missing`", "no repair credit"}},
			{"repair", []string{"`remove`", "`retire`", "`accept_repair`", "each caller"}},
		} {
			t.Run(dir+"/"+check.action, func(t *testing.T) {
				_, section, found := strings.Cut(body, "### `"+check.action+"`")
				if !found {
					t.Fatalf("missing decision for %s", check.action)
				}
				section, _, _ = strings.Cut(section, "\n##")
				section = strings.Join(strings.Fields(strings.ToLower(section)), " ")
				for _, word := range check.want {
					if !strings.Contains(section, word) {
						t.Errorf("%s decision omits %q", check.action, word)
					}
				}
			})
		}
	}
}

func TestInstallEvidenceOnlySourceHandoff(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	check := func(path string, requirements ...string) {
		t.Helper()
		body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, path))), " ")
		for _, phrase := range []string{"training variant", "fixed variant", "lab case", "evaluation material", "answer key", "custodian", "evaluator"} {
			if strings.Contains(body, phrase) {
				t.Errorf("%s assumes %q", path, phrase)
			}
		}
		for _, phrase := range requirements {
			if !strings.Contains(body, phrase) {
				t.Errorf("%s omits %q", path, phrase)
			}
		}
	}
	for _, dir := range []string{skillDir, guidesDir} {
		check(dir+"/SKILL.md", "plan from the scan evidence, the code, the project's rules and its ordinary tests", "do not open a file that step 0 reported as a list of planted flaws")
		check(dir+"/references/sources.md", "bound", "action", "repair", "work_id",
			"lists of planted flaws and earlier solutions", "fresh context", "investigation")
		check(dir+"/references/behavior.md", "original input", "intended response", "unchanged")
	}
	for _, path := range []string{builderPath, builderCopy} {
		check(path, "before opening", "remediate", "source handoff", "bound repair item",
			"do not open a file that step 0 reported as a list of planted flaws", "fresh design context", "protected controls", "project")
	}
	check(loggingStandard, "original revision", "unchanged assertions")
}
