package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// TestInstallPlanProgress holds that the Agent writes what became of each planned pull request, in the form that Audit takes.
func TestInstallPlanProgress(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		card := planCard(t, readFixture(t, target, dir+"/references/dependencies.md"), "## Write down what became of each pull request")
		assertPhrases(t, dir+" progress", card, "write or change an entry each time something happens to it", "./.zazzles/bin/audit plan draw",
			"only the lead writes this file, in the checkout that has the plan", "set `read_at` to the time now in utc",
			"only the owner marks it ready there", "give both entries the same `url`, `state` and `tests`",
			"the entry has the last of them, and `note` names the others", "leave the entry out. name the branches in your final message, and say that the page does not show them",
			"it is `ready` or `merged` only when all of them are", "for a held one, `note` begins with \"held:\" and says why", "what failed, \"held:\" with the reason, or \"nothing to do:\" with the reason",
			"has no entry. name it in the overview", "correct the entry that the message names, and run it again")
		_, example, _ := strings.Cut(card, "```json\n")
		example, _, _ = strings.Cut(example, "```")
		checkEntries(t, example)

		// Each row of the table is a state that Audit takes, with the address and the result that the row names.
		rows := regexp.MustCompile("(?m)^\\| (`\\w+`(?:, `\\w+`)*) \\| (.+) \\|$").FindAllStringSubmatch(card, -1)
		seen := map[string]bool{}
		for _, row := range rows {
			for _, state := range regexp.MustCompile("`(\\w+)`").FindAllStringSubmatch(row[1], -1) {
				if state[1] == "state" {
					continue
				}
				seen[state[1]] = true
				url, tests, note := "https://git.example/app/pull/12", remediationplan.TestsPassed, ""
				if strings.Contains(row[2], "`url` is `"+remediationplan.NoAddress+"` and `tests` is `"+remediationplan.TestsNotRun+"`") {
					url, tests, note = remediationplan.NoAddress, remediationplan.TestsNotRun, "Nothing to do: no file uses it."
				}
				checkEntries(t, `{"dir": ".", "ecosystem": "npm", "requests": [{"unit": "option_b", "state": "`+state[1]+`", "url": "`+url+`", "tests": "`+tests+`", "note": "`+note+`"}]}`)
			}
		}
		for _, state := range []string{remediationplan.WorkOpen, remediationplan.WorkReady, remediationplan.WorkMerged, remediationplan.WorkClosed, remediationplan.WorkNotMade} {
			if !seen[state] {
				t.Errorf("%s does not say when a pull request is %s", dir, state)
			}
		}

		assertPhrases(t, dir+" audit", planCard(t, readFixture(t, target, dir+"/references/dependencies.md"), "## Run Audit"),
			"if work on an earlier plan has begun, it carries the entries over that still fit, and lists the others as `earlier`. close no pull request because of that list: name it in the overview, and the owner decides. [resume safely](recovery.md#go-on-with-a-saved-plan) says which of them you change.")
		resume := planCard(t, readFixture(t, target, dir+"/references/recovery.md"), "## Go on with a saved plan")
		assertPhrases(t, dir+" resume", resume, "read the state of each pull request in that file from the host", "go on in the order of the plan with the first planned pull request",
			"correct [every draft above a closed one](stack.md#what-a-draft-stands-on), also one that is `ready`, unless its `note` says that this was done",
			"has no entry, is `open`, or has a `note` that begins with \"held:\"", "pass over a held one unless its reason is gone", "what stands on a merged one now stands on the branch into which it was merged",
			"look also for local branches of drafts that were never published, and do not do their work again", "leave the others. do not make a closed one again: the owner decided", "save a new plan only when the owner asks for a new audit, or when every planned pull request is `merged`, `closed` or `not_made`. audit then carries your entries over.", "with the reason `replaced`", "change that draft to the new steps, and write its entry in `requests` again. do not open a second one. pass over a held one, as in point 3. name all the others in the overview: only the owner closes them",
			"with the reason `duplicate`, another pull request has or gets its place, such as when projects share one upgrade of their runtime now. do no more work on the duplicate, and name it in the overview",
			"a kept upgrade of a runtime that is `open` or `ready` can have more projects in `shared_with` now. when its tests did not run for each of them, set it back to `open`, put it on its `parent` of the new plan, and run them",
			"names a `merged` or `not_made` one that the new plan still asks for: see whether the audited commit has its merge, and whether its `note` still holds", "make it again, and write the new pull request into its entry", "the plan and the pull requests are then enough")
		assertPhrases(t, dir+" stack", planCard(t, readFixture(t, target, dir+"/references/stack.md"), "### What a draft stands on"),
			"a unit whose draft the owner closed** counts as one without a draft. so does each one that needs it", "without a draft it is `not_made`",
			"\"held: it needs pr #n, which was closed. please close this one too\" into its `note`, and do no more work on it",
			"free each draft that stays from all of those below it,** also one that is `ready`. go from the lowest one up", "merge this new base into it",
			"take out what it still has of their changes with a new commit. a published branch is never rewritten", "point it at the nearest draft below it that stays, or at the branch into which that one was merged",
			"`git diff` against the new base shows only its own change. then test and review it again", "\"built again without pr #n\" into its `note`. n is the real number, and each closed one is named")
		assertPhrases(t, dir+" skill", readFixture(t, target, dir+"/SKILL.md"), "if work on a saved plan has begun, [go on with that plan]",
			"[write down what became of it]", "every planned pull request has its entry in `remediation-work.json`, except a draft that is only a local branch", "proof: the path that `audit plan draw` printed")
	}
	// A coding agent chooses the skill from this line alone.
	head, _, _ := strings.Cut(strings.TrimPrefix(readFixture(t, target, skillDir+"/SKILL.md"), "---\n"), "\n---")
	assertPhrases(t, "description", head, `\"repair the dependencies\" or \"go on with the plan\"`)
}

// checkEntries holds that Audit takes the entries of one project, as a card shows them.
func checkEntries(t *testing.T, project string) {
	t.Helper()
	work := `{"schema": "` + remediationplan.WorkSchema + `", "plan_sha256": "` + strings.Repeat("ab", 32) + `", "read_at": "2027-01-01T12:00:00Z", "projects": [` + project + `]}`
	w, err := remediationplan.DecodeWork([]byte(work))
	if err != nil {
		t.Errorf("Audit refuses %s: %v", project, err)
		return
	}
	plan := remediationplan.Record{Projects: []remediationplan.Project{{Dir: ".", Ecosystem: "npm", Units: []remediationplan.Unit{{ID: "option_b"}}}}}
	if err := w.Check(plan); err != nil {
		t.Errorf("Audit refuses %s: %v", project, err)
	}
	if !json.Valid([]byte(project)) {
		t.Error("the example is no JSON")
	}
}

// TestGuidesSayWhoWritesTheProgress holds the guides for people to what the Agent does.
func TestGuidesSayWhoWritesTheProgress(t *testing.T) {
	for name, want := range map[string]string{
		"docs/audit/how-it-works.md":            "the remediation agent writes them while it works",
		"docs/audit/guides/remediation-plan.md": "the remediation agent writes the entries of the work file",
		"docs/audit/reference/records.md":       "the remediation agent writes the entries",
		"docs/agent/how-it-works.md":            "writes what became of it into `remediation-work.json`",
		"docs/remediation/README.md":            "the page shows what became of each one",
	} {
		body := flat(readFixture(t, filepath.Join("..", ".."), name))
		if !strings.Contains(body, want) {
			t.Errorf("%s does not say %q", name, want)
		}
		if old := regexp.MustCompile(`does not write the work file|nothing in zazzles writes`).FindString(body); old != "" {
			t.Errorf("%s has %q", name, old)
		}
	}
}
