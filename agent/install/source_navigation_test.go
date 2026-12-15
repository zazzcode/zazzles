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
			"`same_operation` lists only callers the saved report has a use for"} {
			if !strings.Contains(selection, phrase) {
				t.Errorf("%s work selection omits %q", dir, phrase)
			}
		}
	}
}

// TestInstallSourceProtectionForms: the repair choice reads the packet's
// protection forms and states what a listed form does not prove.
func TestInstallSourceProtectionForms(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		card := readFixture(t, target, dir+"/references/sources.md")
		_, repair, _ := strings.Cut(card, "## Choose the repair")
		repair, _, _ = strings.Cut(repair, "\n## ")
		repair = strings.Join(strings.Fields(repair), " ")
		for _, phrase := range []string{"packet's `protection_forms`", "Prefer a `recognized` form that the project rules allow",
			"A `judged` form also needs the decision model's answer", "plan independent proof or choose a recognized form",
			"not proof that the route is safe", "an unlisted repair can be correct",
			"Never drop a project-standard protection only because it is not listed"} {
			if !strings.Contains(repair, phrase) {
				t.Errorf("%s repair choice omits %q", dir, phrase)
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
		for _, phrase := range []string{"training variant", "fixed variant", "lab case"} {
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
		check(dir+"/SKILL.md", "before opening", "evaluation material", "project rules")
		check(dir+"/references/sources.md", "bound", "action", "repair", "work_id",
			"answer keys", "separate evaluator", "fresh context", "investigation")
		check(dir+"/references/behavior.md", "original input", "intended response", "unchanged")
	}
	for _, path := range []string{builderPath, builderCopy} {
		check(path, "before opening", "remediate", "source handoff", "bound repair item",
			"evaluation material", "fresh design context", "protected controls", "project")
	}
	check(loggingStandard, "original revision", "unchanged assertions")
}
