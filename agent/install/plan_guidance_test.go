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
		"`independent` actions", "base every later draft on this one", "or on the last of the [tests and removals drafts]", "`layer: ",
		"upgrade to the audit target first", "implementation layer for affected work", "plan the upgrade before package changes", "plan package work on the base", "finish a runtime upgrade first. then"}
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
		for _, name := range append([]string{dir + "/SKILL.md", setupPath, targetSpecPath + "/README.md"}, referenceFiles(t, target, dir)...) {
			body := flat(readFixture(t, target, name))
			for _, phrase := range old {
				if strings.Contains(body, phrase) {
					t.Errorf("%s has %q, which the plan replaced", name, phrase)
				}
			}
			namesOldPlans(t, name, body, mentions[strings.TrimPrefix(strings.TrimPrefix(name, dir+"/"), "references/")])
		}
	}
}

// oldPlans are the files that also have a list of steps, and that the Agent once took for the plan.
var oldPlans = regexp.MustCompile("digest\\.md|digest rows?|remediation\\.json")

// mentions are all places in the cards that name one of oldPlans, and what each is for. None of them is the plan. So a
// sentence that nobody thought of fails too, and one that is changed or gone.
var mentions = map[string][]string{
	"cooldown.md": {"audit names the limit in `digest.md`", "audit lists such a fix in `digest.md` under \"fixes too new to install\""},
	"dependencies.md": {
		"open `digest.md` in the output folder first: it has the verdict and what is left open. the plan is `remediation-plan.json`",
		"never take the plan from the page, from `digest.md` or from another file",
		"`source` names an action in `remediation.json`",
		"run no command from `digest.md`",
	},
	"recommendations.md": {
		"keep `findings.json`, `remediation.json`, `remediation-plan.json`, `digest.md` and `raw/` in private evidence storage",
		"read the plan of each project not held with [`audit query plan`](dependencies.md#apply-a-plan-row), and the details of a step in its row or in the bound `remediation.json`",
		"`conflicts` and `excluded` of `candidates[].plan` in `remediation.json`",
	},
	"runtimes.md":          {"read \"python wheels\", \"python floor\" and \"node floor\" in the run conditions of `digest.md`"},
	"strategy.md":          {"read \"support ends within twelve months or is unknown\" in `digest.md` first"},
	"ecosystems/python.md": {"read the section \"python pins that have to move with a recommended release\" in `digest.md`"},
	"ecosystems/yarn.md":   {"the project's `commands: yarn <n>` sentence of `digest.md`"},
}

// namesOldPlans holds that body names oldPlans in the allowed phrases and nowhere else.
func namesOldPlans(t *testing.T, name, body string, allowed []string) {
	t.Helper()
	for _, phrase := range allowed {
		if strings.Count(body, phrase) != 1 {
			t.Errorf("%s does not have %q once", name, phrase)
		}
		body = strings.ReplaceAll(body, phrase, "")
	}
	for _, at := range oldPlans.FindAllStringIndex(body, -1) {
		t.Errorf("%s names another plan than the one of audit query plan: …%s…", name, body[max(0, at[0]-80):min(len(body), at[1]+80)])
	}
}

// TestGuidesNameOnePlan holds the guides for people to what the Agent does. In docs/audit it knows only some old phrases.
func TestGuidesNameOnePlan(t *testing.T) {
	root := filepath.Join("..", "..")
	allowed := map[string][]string{
		"README.md":                           {"it includes `findings.json`, `summary.md`, `digest.md`, `raw/` and any companion files, including `remediation.json` when available"},
		"docs/agent/how-it-works.md":          {"`strategy[].candidates`, as `remediation.json` has it. the actions there explain a step, and their order is not the plan"},
		"docs/agent/running-a-remediation.md": {"the `commands: yarn <n>` line of `digest.md`"},
	}
	old := regexp.MustCompile("agent does not (read|follow|take)[^.]* (plan|page)|recommendations and the plan are still passed through|digest rows are the plan")
	var read int
	for _, pattern := range []string{"README.md", "docs/*.md", "docs/*/*.md", "docs/*/*/*.md", "docs/*/*/*/*.md"} {
		files, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			name, err := filepath.Rel(root, file)
			if err != nil {
				t.Fatal(err)
			}
			name = filepath.ToSlash(name)
			if strings.HasPrefix(name, "docs/samples/") {
				continue // Saved reports of projects, which the Agent never reads.
			}
			read++
			body := flat(readFixture(t, root, name))
			if found := old.FindString(body); found != "" {
				t.Errorf("%s has %q", name, found)
			}
			// The guides of Audit explain its own files. Those of the Agent name the plan.
			if name == "README.md" || strings.HasPrefix(name, "docs/agent/") || strings.HasPrefix(name, "docs/remediation/") {
				namesOldPlans(t, name, body, allowed[name])
			}
		}
	}
	if read < 40 {
		t.Errorf("only %d guides were read", read)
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
		for _, word := range append([]string{"plan_absent", "plan_not_usable", "plans_folder", `"not proven"`, "no project has an order", "missing", "another reason", "`unknown_project`", "`unknown_unit`", "`usage`"}, reasons...) {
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
			"SKILL.md": {"with a plan, its order and each `parent` say what comes before the runtime, beside it and on it"},
			"references/dependencies.md": {
				"make one draft for each unit, in their order", "prepare every unit, also forced versions, runtimes and major upgrades",
				"each has a draft of its own, and needs [new tests]", "never offer a draft whose tests fail",
				"and with a runtime those whose `runtime.state` is `needed`",
				"with any other shape there is nothing to choose: prepare every unit",
				"without a `fork`, `option_b` is the later part of the one plan",
				"take the projects in the order in which the query prints them, and a runtime that they share where [the rule](stack.md#what-a-draft-stands-on) puts it", "a unit whose `parent` has no draft yet waits for that one",
				"a unit with `shared_with` has one entry, in the project where the plan has the unit", "call the program by its full path", "a composer or python step never has one",
				"the first implementation layer for the work that needs the new version. use",
				"a fix that is only too new to install gets [its own draft]", "use `coverage` for those. it does not read the npm, pnpm and yarn projects, also when it ends with exit 0. for them, use the saved plan and `audit query runtime`, and write in the work record that their strict check was not possible. [prove a fix](ecosystems/supervised-trials.md#prove-a-fix) with `audit compare` in all of them",
				"--publisher-advisories --scope all --remediation-facts",
				"only when you had to audit again before the first repair, such as after a failed project or a missing lockfile, save that new audit",
			},
			"references/stack.md": {
				"**a unit without a draft,** because there was nothing to do, its work failed or it is held: what stood on it stands on its `parent`",
				"**removals that you found** go into the unit `removals`",
				"**a change that also needs another draft** stands on that one, such as an update that runs only on the new runtime",
				"everything that they need must still be below them: move that too",
				"**two drafts that need each other** become one, in the place of the lower one",
				"if no test runs on the old runtime, the removals come right after it, and the updates on them",
				"**projects that take their runtime from one file** and move to the same version share one runtime draft",
				"**work without a unit,** such as a [replaced library](substitution.md#choose-the-replacement), a pin to a commit or a runtime that the plan does not name, stands on the last of the tests and removals drafts",
				"of a python project** stands on the last draft of that project",
				"**nothing stands on a draft that may not be merged as it is:**",
				"what needs a unit that failed or is held, is held with it. for a held runtime, that is each step whose `runtime.state` is `needed`",
				"their draft comes right after the tests, and what stood on the tests stands on it",
				"then the removals come below that draft, where the old tool still tests them, and what stood on the removals stands on that draft",
				"the tests of the second project stand on the common updates of the first, and the runtime stands on those of the last",
				"`shared_with` names the other projects of a runtime unit, and `parent_project` the project of a `parent` that is not in the unit's own one",
				"on each runtime draft, run the tests of every project that takes its runtime from that file, on both drafts when there are two",
				"if a project cannot run on the version of a draft, hold that draft and say so in its `note`",
			},
			"references/recommendations.md": {"if the plan was changed, take it from git, or run `audit plan save` again with the audit that it came from: both keep the work file",
				"if another version of zazzles saved it, run audit again and save the new plan: that keeps the work too",
				"if the plans folder still has a `remediation-work.json` with entries, take `remediation-plan.json` from git, or run `audit plan save` again with the audit that it came from"},
			"references/runtimes.md":            {"for the work that needs the new version, after the [tests work]", "or for python and composer projects in `coverage`. an npm, pnpm or yarn project in a repository that `inventory` refuses has neither. there, the plan's unit of kind `runtime` and the rows of `audit query runtime` decide. when a row has `current_basis` `floor`, measure the running release first"},
			"references/ecosystems/composer.md": {"chooses releases for the php in `config.platform.php`", "run it on the php line of the application"},
			"references/substitution.md":        {"finish a runtime upgrade first only when the replacement needs the new version"},
			"references/ecosystems/python.md": {
				"remove what nothing uses, make the plan's updates, upgrade the python version, make the updates that need it, and write down the full installed list",
				"if the new python version is held, write the list down on today's version",
			},
			"references/ecosystems/supervised-trials.md": {
				"with a plan, the updates stand below the runtime upgrade. prove each advisory that they fix on their own draft",
				"do not read `full_stack` for such an advisory. it can say `unverified`",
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
	// The start page sends the Agent to the plan, and no longer names an order in which the runtime comes before the packages.
	assertPhrases(t, setupPath, readFixture(t, target, setupPath), "how to save the plan in the project",
		"unused packages, then the pull requests of the [saved plan](docs/remediation/references/dependencies.md#apply-a-plan-row) in its order")
}

// TestInstallProofLessons holds what Agents missed on scratch copies of real applications: each of these cost a wrong number,
// a wrong release or work that was done twice.
func TestInstallProofLessons(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		for name, phrases := range map[string][]string{
			"references/dependencies.md": {"says that n lines are missing: ask again with a larger `--limit`", "a step for a package that one of your removals took out is done", "if the owner closes the draft of that removal, the package is back, and so is its step", "the tests must pass before and after, except for [known failures](tests.md#check-what-is-there)", "advise the owner to put the folder into git",
				"except for [known failures](tests.md#check-what-is-there)", "it is `passed` too when only [known failures](tests.md#check-what-is-there) are left: `note` names them"},
			"references/ecosystems/composer.md":          {"update vendor/package:target --dry-run --minimal-changes", "without it composer takes the newest release that `composer.json` allows"},
			"references/ecosystems/supervised-trials.md": {"`after_graph_incomplete` with composer, for a package that you removed or replaced"},
			"references/stack.md":                        {"and not on the last draft that you made. two units with the same `parent` stand beside each other", "its base is that of the lowest one", "when the project had no tests, when they are more than a few files"},
			"references/prepare-text.md":                 {"is no text: keep it, and report its path", "a screenshot can list planted flaws", "keep the script or setting itself, and report its path"},
			"references/recovery.md":                     {"a removal that you found has no entry, so look on the host for the draft of removals too, also a closed one", "do the [steps that come back](dependencies.md#apply-a-plan-row) first, also those of a planned pull request that is `not_made` or `merged`", "only the steps that come back in point 2 are an exception"},
			"references/tests.md":                        {"a few files in a project that had tests"},
			"references/cooldown.md":                     {"with yarn 1, hold back a young release that another package brings with a temporary entry in `resolutions`. take the entry out before you commit, install again, and check that the version stayed"},
			"SKILL.md":                                   {"or \"no passed review\" with what is still open after the last round"},
		} {
			assertPhrases(t, dir+"/"+name, readFixture(t, target, dir+"/"+name), phrases...)
		}
	}
}
