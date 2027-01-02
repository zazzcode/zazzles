package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// planCard is the section of a card, from its heading to the next one of the same level.
func planCard(t *testing.T, text, heading string) string {
	t.Helper()
	level, _, _ := strings.Cut(heading, " ")
	_, rest, found := strings.Cut(text, "\n"+heading+"\n")
	if !found {
		t.Fatalf("no section %q", heading)
	}
	section, _, _ := strings.Cut(rest, "\n"+level+" ")
	return section
}

// TestInstallPlanIsTheSource holds that the Agent takes its planned pull requests from the proven plan, and that
// one section alone says what a draft stands on.
func TestInstallPlanIsTheSource(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	// Each of these sent the Agent to another plan, or gave another order.
	old := []string{"audit query plan --bundle dir --project", "audit folder with the plan", "plan rows of `digest.md`", "`runtime` layer first", "sibling on the original base", "runtime prerequisite first",
		"`independent` actions", "base every later draft on this one", "or on the last of the [tests and removals drafts]", "`layer: "}
	for _, dir := range []string{skillDir, guidesDir} {
		card := readFixture(t, target, dir+"/references/dependencies.md")
		for _, command := range []string{"audit query plan\n", "audit query plan --project FOLDER --unit ID\n", "audit query schema remediation-plan`"} {
			if !strings.Contains(planCard(t, card, "## Apply a plan row"), command) {
				t.Errorf("%s: the card has no %q", dir, command)
			}
		}
		if save := "audit plan save --bundle .zazzles/runs/audit-before --target .\n"; !strings.Contains(planCard(t, card, "## Run Audit"), save) {
			t.Errorf("%s: the card does not save the plan of the first audit", dir)
		}
		rule := planCard(t, readFixture(t, target, dir+"/references/stack.md"), "### What a draft stands on")
		if !strings.Contains(rule, "a draft stands on the draft of its unit's `parent`") {
			t.Errorf("%s: the rule does not name the parent", dir)
		}
		for _, name := range append([]string{dir + "/SKILL.md"}, referenceFiles(t, target, dir)...) {
			body := strings.Join(strings.Fields(strings.ToLower(readFixture(t, target, name))), " ")
			for _, phrase := range old {
				if strings.Contains(body, phrase) {
					t.Errorf("%s has %q, which the plan replaced", name, phrase)
				}
			}
		}
	}
}

// TestInstallPlanFields holds the table of the card against the published schema: a field that the plan does not
// have would send the Agent on a search.
func TestInstallPlanFields(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	fields := map[string]bool{"plan_sha256": true, "run": true, "proven": true, "false": true} // The query adds these, and false is a value.
	var walk func(v any)
	walk = func(v any) {
		switch value := v.(type) {
		case map[string]any:
			if properties, ok := value["properties"].(map[string]any); ok {
				for name := range properties {
					fields[name] = true
				}
			}
			for _, field := range []string{"enum", "const"} {
				words, _ := value[field].([]any)
				if word, ok := value[field].(string); ok {
					words = append(words, word)
				}
				for _, word := range words {
					if text, ok := word.(string); ok {
						fields[text] = true
					}
				}
			}
			for _, next := range value {
				walk(next)
			}
		case []any:
			for _, next := range value {
				walk(next)
			}
		}
	}
	var schema any
	if err := json.Unmarshal([]byte(readFixture(t, filepath.Join("..", "..", "docs", "audit", "schema"), "zazzles.audit.remediation-plan.v1.schema.json")), &schema); err != nil {
		t.Fatal(err)
	}
	walk(schema)
	row := regexp.MustCompile("(?m)^\\| `([a-z_]+)` \\| (.*) \\|$")
	word := regexp.MustCompile("`([a-z_0-9]+)`")
	for _, dir := range []string{skillDir, guidesDir} {
		var kinds []string
		for _, match := range row.FindAllStringSubmatch(planCard(t, readFixture(t, target, dir+"/references/dependencies.md"), "## Apply a plan row"), -1) {
			if match[1] == "kind" {
				continue // The head of the table.
			}
			kinds = append(kinds, match[1])
			for _, field := range word.FindAllStringSubmatch(match[2], -1) {
				if !fields[field[1]] {
					t.Errorf("%s: the plan has no %q, which the row of %s names", dir, field[1], match[1])
				}
			}
		}
		if want := []string{"source", "project", "unit", "runtime", "step", "stays_open"}; !slices.Equal(kinds, want) {
			t.Errorf("%s: the card explains the kinds %v, want %v", dir, kinds, want)
		}
	}
}

// TestInstallPlanStates holds that every refusal of the query and every reason for no plan has a next step.
func TestInstallPlanStates(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	source := readFixture(t, filepath.Join("..", "..", "internal", "remediationplan"), "record.go")
	var reasons []string
	for _, match := range regexp.MustCompile(`(?m)^\s*NoPlan\w+\s*= "(\w+)"`).FindAllStringSubmatch(source, -1) {
		reasons = append(reasons, match[1])
	}
	if len(reasons) < 5 {
		t.Fatalf("the reasons of the plan were not found: %v", reasons)
	}
	// The row "another reason" sends these to the recovery that inspect names.
	other := []string{"project_not_audited", "evaluation_unsupported", "recommendations_not_computed"}
	for _, dir := range []string{skillDir, guidesDir} {
		section := planCard(t, readFixture(t, target, dir+"/references/recommendations.md"), "### When there is no plan to follow")
		for _, word := range append([]string{"plan_absent", "plan_not_usable", "plans_folder", `"not proven"`, "no project has an order", "missing", "another reason"}, reasons...) {
			if !strings.Contains(section, word) && !slices.Contains(other, word) {
				t.Errorf("%s: %s has no next step", dir, word)
			}
		}
		for _, match := range regexp.MustCompile("(?m)^\\| `no_plan`: (.*?) \\|").FindAllStringSubmatch(section, -1) {
			for _, reason := range regexp.MustCompile("`(\\w+)`").FindAllStringSubmatch(match[1], -1) {
				if !slices.Contains(reasons, reason[1]) {
					t.Errorf("%s: no plan has the reason %s", dir, reason[1])
				}
			}
		}
	}
}

// TestInstallPlanRules holds the owner's decisions on the planned pull requests, in both copies.
func TestInstallPlanRules(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		for file, want := range map[string][]string{
			"SKILL.md": {"with a plan they come first, and the runtime stands on them"},
			"references/dependencies.md": {
				"make one draft for each unit, in their order", "prepare every unit, also forced versions, runtimes and major upgrades",
				"each has a draft of its own, and needs [new tests]", "never offer a draft whose tests fail",
				"and with a runtime those whose `runtime.state` is `needed`",
				"with any other shape there is nothing to choose: prepare every unit",
				"without a `fork`, `option_b` is the later part of the one plan",
			},
			"references/stack.md": {
				"what needs a held unit is held with it. for a held runtime, that is each step whose `runtime.state` is `needed`",
				"their draft comes right after the tests, and what stood on the tests stands on it",
				"then the removals come below that draft, where the old tool still tests them, and what stood on the removals stands on that draft",
				"the tests of the second project stand on the common updates of the first, and the runtime stands on those of the last",
			},
			"references/ecosystems/supervised-trials.md": {
				"with a plan, the updates stand below the runtime upgrade. prove each advisory that they fix on their own draft",
				"do not read `full_stack` for such an advisory",
			},
			"references/tests.md": {
				"only when a version is forced, or when you have to change application code",
				"new tests go into the draft of that change, as its first commit",
				"a project without any test gets the first two in every case, in its tests draft",
			},
		} {
			assertPhrases(t, dir+"/"+file, readFixture(t, target, dir+"/"+file), want...)
		}
	}
}
