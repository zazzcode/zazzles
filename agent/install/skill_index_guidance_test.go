package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestInstallSkillIndex holds that every card is reachable from SKILL.md, that
// its tables list no target twice, and that step 0 comes first.
func TestInstallSkillIndex(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			skill := readFixture(t, target, dir+"/SKILL.md")
			seen, queue := map[string]bool{"SKILL.md": true}, []string{"SKILL.md"}
			for len(queue) > 0 {
				card := queue[0]
				queue = queue[1:]
				for _, link := range markdownLink.FindAllStringSubmatch(readFixture(t, target, dir+"/"+card), -1) {
					name, _, _ := strings.Cut(link[1], "#")
					if name == "" || strings.Contains(name, "://") {
						continue
					}
					next := path.Join(path.Dir(card), name)
					if strings.HasPrefix(next, "references/") && !seen[next] {
						seen[next] = true
						queue = append(queue, next)
					}
				}
			}
			tables := map[string]int{}
			for line := range strings.SplitSeq(skill, "\n") {
				if strings.HasPrefix(line, "|") {
					for _, link := range markdownLink.FindAllStringSubmatch(line, -1) {
						tables[link[1]]++
					}
				}
			}
			for link, count := range tables {
				if count > 1 {
					t.Errorf("the index lists %s %d times", link, count)
				}
			}
			root := filepath.Join(target, filepath.FromSlash(dir), "references")
			err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				rel, err := filepath.Rel(filepath.Dir(root), file)
				if err != nil {
					return err
				}
				card := filepath.ToSlash(rel)
				if !seen[card] {
					t.Errorf("no way leads from SKILL.md to %s", card)
				}
				if path.Dir(card) == "references" && !listed(tables, card) {
					t.Errorf("no table in SKILL.md lists %s", card)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			assertOrder(t, "SKILL.md", flat(skill), "description:", "load this before you run an audit or a scan with zazzles", "always begins with step 0", "also when the request does not mention it",
				"# lead a remediation", "**begin with [step 0]", "no audit, scan, plan or repair comes before it",
				"### shared: any change", "### audit: packages and runtimes", "### code scan: the application's own code", "### project settings and signed runs")
		})
	}
}

func listed(tables map[string]int, card string) bool {
	for link := range tables {
		if name, _, _ := strings.Cut(link, "#"); name == card {
			return true
		}
	}
	return false
}

var modelVersion = regexp.MustCompile(`(?i)\b(opus|fable|sol|astra|neon|hydrogen|carbon)[ -]?\d`)

// TestInstallStrongerModel holds when a stronger model may help, and its limits.
func TestInstallStrongerModel(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		section := guidanceSection(t, "recovery.md", read("recovery.md"), "Call in a stronger model")
		assertPhrases(t, "Call in a stronger model", section, "the same check fails again after two different attempts",
			"a review keeps finding problems in its second round", "a design question stays open", "stay with your own vendor", "the latest available model", "never write a version number",
			"| anthropic | opus | fable |", "| openai | sol | astra |", "gemini neon, or hydrogen for simpler work | gemini carbon |",
			"the facts, each attempt and its result", "the same permissions, rules and limits", "cannot approve anything for the owner",
			"list the finding as not fixed", "say in the pr when you used it and why")
		if found := modelVersion.FindString(section); found != "" {
			t.Errorf("the rule names a model version: %q", found)
		}
	})
}

// TestInstallPublisherFlag holds how the cards use a newer Audit and command
// line, and that an older one still gets the full lookup.
func TestInstallPublisherFlag(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		section := guidanceSection(t, "publisher-advisories.md", read("publisher-advisories.md"), "Let Audit look first")
		assertPhrases(t, "Let Audit look first", section, "if `audit run --help` shows `--publisher-advisories`",
			"| `done` | every installed package was checked. skip the steps below. |", "only for the packages in `not_checked` and the advisories in `undecided`",
			"| any other, or no such object | do the steps below for every package. |", "never look up a package with the reason `not_public`",
			"for a version that audit did not recommend", "`publisher_check_incomplete` means that the fix is not proven")
		assertPhrases(t, "dependencies.md", read("dependencies.md"), "(publisher-advisories.md#let-audit-look-first)")
		assertPhrases(t, "supervised-trials.md", read("ecosystems/supervised-trials.md"), "if its row says `remediated`, that is settled", "correct what they name where you can", "if the row stays `unverified`, read the two steps",
			"`publisher_check_incomplete`", "(../publisher-advisories.md#let-audit-look-first)")
		assertPhrases(t, "npm.md", read("ecosystems/npm.md"), "if `./.zazzles/bin/remediate --help` shows `installed`", "when `complete` is `false`")
		assertPhrases(t, "pnpm.md", read("ecosystems/pnpm.md"), "(npm.md#check-the-installed-graph)")
	})
}

// TestInstallOpenPreferences holds what an open answer means for the entries
// that have a rule of their own, in the starter and in the settings card.
func TestInstallOpenPreferences(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		assertPhrases(t, "project-settings.md", read("project-settings.md"), "also when an older file does not have the entry yet",
			"| age of a release | the [cooldown period](cooldown.md): 24 hours, or a longer limit in the package manager's settings |", "| new dependency | add none.", "a new direct package that a security upgrade needs, such as a required peer; the pr names it and why", "otherwise list the work as not fixed",
			"| replacing a package | allowed within the limits", "| detail about open weaknesses | show everything")
		assertPhrases(t, "behavior.md", read("behavior.md"), "ask for less detail", "give only their number and kind, in the whole pr and also for a [required follow-up]")
	})
	body := readFixture(t, "standards", "project-preferences.md")
	assertPhrases(t, "project-preferences.md", body, "without an answer, agents add none and list the work as not fixed", "three exceptions", "a new direct package that a security upgrade needs",
		"without an answer, they may write one file of simple functions under 500 lines", "without an answer, it is 24 hours, or a longer limit in your package manager's settings",
		"no safe version or is no longer maintained", "whatever you answer here, agents never write their own code for encryption, sign-in, sessions, cleaning html or parsing untrusted data",
		"without an answer, it shows everything", "secrets, private data and working attacks stay out in both cases")
}

// TestInstallStandardsForm holds that each standard for code has its parts and
// that the README lists every standard.
func TestInstallStandardsForm(t *testing.T) {
	for _, name := range []string{"query-binding.md", "document-queries.md", "text-output.md"} {
		assertOrder(t, name, flat(readFixture(t, "standards", name)), "use this standard when", "## rules", "desired:", "not desired:", "## prove it")
	}
	index, guide := readFixture(t, "standards", "index.yaml"), readFixture(t, "standards", "README.md")
	files, err := filepath.Glob("standards/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no standards found: %v", err)
	}
	for _, file := range files {
		name := filepath.Base(file)
		if name == "README.md" {
			continue
		}
		if !strings.Contains(index, "file: "+name) {
			t.Errorf("index.yaml omits %s", name)
		}
		if !strings.Contains(guide, "("+name+")") {
			t.Errorf("README.md omits %s", name)
		}
	}
}

// TestInstallUnattendedRun holds the next step where a run has no merge, no
// second agent, no Code Scan report, no signature or no end of its reviews.
func TestInstallUnattendedRun(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		skill := read("../SKILL.md")
		assertPhrases(t, "SKILL.md", skill, "is the request plus the project's rules", "only as far as an upgrade, a removal or a replacement needs it",
			"only when the request includes them", "otherwise list them as a [required follow-up]", "do not ask and do not wait",
			"the owner need not merge anything first", "on a real application every run is unsigned today", "do not run `keygen`, `init`, `act`, `check` or `preflight`",
			"a refused push")
		assertOrder(t, "The order of a run", flat(guidanceSection(t, "SKILL.md", skill, "The order of a run")), "1. step 0. nothing below starts before the work record shows its result", "2. read the project's rules",
			"3. [run audit](references/dependencies.md#run-audit) on the commit of step 0", "4. make the [tests work]", "5. remove", "6. upgrade an [end-of-life runtime]",
			"do not depend on it need not wait", "7. upgrade and [replace]", "8. do code scan work, if the request includes it", `"code scan: not run"`)
		stack := read("stack.md")
		assertPhrases(t, "The order of a run", guidanceSection(t, "SKILL.md", skill, "The order of a run"), "(references/stack.md#keep-a-log-of-the-run) when it happens")
		assertPhrases(t, "Keep a log of the run", guidanceSection(t, "stack.md", stack, "Keep a log of the run"), "`.zazzles/runs/remediation-log.md`", "write an entry when it happens, not at the end",
			"how you solved it or why it is still open", "what you chose, the other options and the reason", "never write secrets in it and never commit it", "what the team must know still stands in the [pull request]")
		assertPhrases(t, "Integrate the drafts", guidanceSection(t, "stack.md", stack, "Integrate the drafts"), "do not wait for a merge",
			"take the head of the top draft", `"integration only, do not merge"`, "base the code scan drafts on that commit")
		assertPhrases(t, "stack.md", stack, "four review rounds for one draft are the limit", "when the second still finds problems, you may [call in a stronger model]",
			`"not reviewed by another agent"`, "never call your own check a review", "in `.zazzles/runs/`, which git ignores",
			"never go around the refusal", "take it out of that commit, use an invented value and push again")
		assertPhrases(t, "prepare-text.md", read("prepare-text.md"), "if you cannot start another agent, do step 0 yourself before you open any report",
			"start again in a fresh context after reading a list of planted flaws does not apply to what you read for step 0")
		recovery := read("recovery.md")
		assertPhrases(t, "Resume an unsigned run", guidanceSection(t, "recovery.md", recovery, "Resume an unsigned run"), "work record in `.zazzles/runs/`",
			"do not repeat step 0", "without a record")
		assertPhrases(t, "recovery.md", recovery, "| the host refuses a push | [do not go around it]", "after the fourth round, stop work on it, go on with the rest")
		assertPhrases(t, "strategy.md", read("strategy.md"), "use audit's override set only for what is left after [upgrading or removing the parent]")
		assertPhrases(t, "dependencies.md", read("dependencies.md"), "an override is still the [exception]", "keep the pin, change no check", "the pin gets a draft of its own")
		assertPhrases(t, "composer.md", read("ecosystems/composer.md"), "a new message is, except the warning about a commit that you [pinned]")
		assertPhrases(t, "python.md", read("ecosystems/python.md"), "before the first change, install each list once in the same way on the old python version",
			"the first audit run counted only the listed packages", "the full lists get a draft of their own, after the runtime draft")
	})
}

// TestInstallSupportDates holds how the support end dates are read and that
// they decide nothing alone.
func TestInstallSupportDates(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		assertPhrases(t, "Read the support dates", guidanceSection(t, "strategy.md", read("strategy.md"), "Read the support dates"),
			`"support ends within twelve months or is unknown" in `+"`digest.md`", "`projects[].support` of `findings.json`", "`proposed[]`", "`newest`",
			"`support.installed`, `support.target` and `alternatives[].support`", "`unknown`, or no entry, never means supported",
			"a date alone never changes the target", "ends within twelve months, say so in the pr's", "an older audit has none of this")
		assertPhrases(t, "runtimes.md", read("runtimes.md"), "(strategy.md#read-the-support-dates)")
	})
}

// TestInstallStepZeroPointers holds that every place where an agent can begin
// leads to step 0, and that nothing starts before its result is written down.
func TestInstallStepZeroPointers(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		assertPhrases(t, "SKILL.md", guidanceSection(t, "SKILL.md", read("../SKILL.md"), "Step 0: prepare the project's text"),
			"**do not run audit or a scan, and do not open a report,** until the work record in `.zazzles/runs/` names the commit of step 0", `says "nothing found"`)
		for _, card := range []string{"sources.md", "dependencies.md", "tests.md", "recommendations.md", "control.md"} {
			first, _, _ := strings.Cut(read(card), "\n## ")
			if at := strings.Index(first, "[step 0](prepare-text.md)"); at < 0 || strings.Count(first[:at], "\n") > 4 {
				t.Errorf("%s does not begin with step 0", card)
			}
		}
		assertPhrases(t, "recovery.md", read("recovery.md"), "if the record says nothing about it, follow [its card](prepare-text.md) before anything else")
		assertPhrases(t, "behavior.md", read("behavior.md"), `step 0: commit id and draft, or "nothing found"`, "the line for [step 0](prepare-text.md) stands in every pr")
	})
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, file := range []string{standardsReadme, preferencesStandard} {
		opening, _, _ := strings.Cut(readFixture(t, target, file), "\n## ")
		assertPhrases(t, file, opening, "begins with [step 0](../docs/remediation/references/prepare-text.md), before any audit, scan or repair",
			"no preference and no standard switches it off")
	}
	assertPhrases(t, standardsIndex, readFixture(t, target, standardsIndex), "begins with step 0, before any audit, scan or repair", "docs/remediation/references/prepare-text.md")
	for _, file := range []string{builderPath, builderCopy} {
		assertPhrases(t, file, readFixture(t, target, file), "use this only after step 0 of the `remediate` skill", "`.zazzles/docs/remediation/references/prepare-text.md`")
	}
}

// TestInstallAuditCommand holds the one complete command for a capture: the
// tool in this repository knows each of its flags, and the run order leads there.
func TestInstallAuditCommand(t *testing.T) {
	run := exec.Command("go", "run", "./audit/cmd/audit", "run", "--help")
	run.Dir = filepath.Join("..", "..")
	help, _ := run.CombinedOutput() // help ends with an exit code of its own
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		section := guidanceSection(t, "dependencies.md", read("dependencies.md"), "Run Audit")
		_, command, _ := strings.Cut(section, "```sh\n")
		command, _, _ = strings.Cut(command, "```")
		assertPhrases(t, "the command", strings.ReplaceAll(command, "\\", ""), "./.zazzles/bin/audit run --target . --out .zazzles/runs/audit-before",
			"--scope all --remediation-facts --package-freshness --no-input")
		for _, flag := range regexp.MustCompile(`--([a-z-]+)`).FindAllStringSubmatch(command, -1) {
			if !regexp.MustCompile(`(?m)^  -` + flag[1] + `( |$)`).Match(help) {
				t.Errorf("audit run does not know --%s", flag[1])
			}
		}
		assertPhrases(t, "Run Audit", section, "add `--publisher-advisories` when `./.zazzles/bin/audit run --help` shows it",
			"open `digest.md` in the output folder first", "`findings.json`", "`dependencies.jsonl`", "keep the whole folder unchanged",
			"run the same command on the new commit with a new folder", "that is never a clean result",
			"when step 0 changed nothing, use the commit that it read", "`composer --no-plugins --no-scripts --no-interaction update --no-install`. set the [cooldown period](cooldown.md) for it. commit the new lockfile in a draft of its own on step 0, and audit that commit")
		assertPhrases(t, "SKILL.md", read("../SKILL.md"), "[run audit](references/dependencies.md#run-audit) on the commit of step 0")
		assertPhrases(t, "recommendations.md", read("recommendations.md"), "[command for audit](dependencies.md#run-audit)")
		assertPhrases(t, "supervised-trials.md", read("ecosystems/supervised-trials.md"), "[command for audit](../dependencies.md#run-audit)")
	})
}

// TestInstallSetupEntry holds that the setup guide alone leads through a run:
// the guide first, step 0 with its gate, the same Audit command as the card.
func TestInstallSetupEntry(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	setup := readFixture(t, target, setupPath)
	assertOrder(t, setupPath, flat(setup), "1. read the [remediation guide](docs/remediation/skill.md) before you run anything", "2. do [step 0",
		"do not run audit or a scan before the work record in `.zazzles/runs/` shows its result", "3. [run audit](docs/remediation/references/dependencies.md#run-audit)",
		"./.zazzles/bin/audit tools", "4. remediate from that saved folder", "5. open a [draft pull request]")
	_, command, _ := strings.Cut(readFixture(t, target, guidesDir+"/references/dependencies.md"), "```sh\n")
	command, _, _ = strings.Cut(command, "```")
	if command == "" || !strings.Contains(setup, command) {
		t.Errorf("the setup guide and dependencies.md differ in the Audit command %q", command)
	}
	for _, link := range regexp.MustCompile(`\]\(([^)#]+)`).FindAllStringSubmatch(setup, -1) {
		if _, err := os.Stat(filepath.Join(target, ".zazzles", link[1])); err != nil {
			t.Errorf("setup link: %v", err)
		}
	}
	guide := readFixture(t, filepath.Join("..", ".."), "docs/agent/installing.md")
	assertOrder(t, "installing.md", flat(guidanceSection(t, "installing.md", guide, "Start here")), "git clone", "install --target", "--dry-run", "verify --target",
		"delete the clone after `verify` succeeds", "in one commit of their own and before any other change", "`gh pr create --draft --repo owner/repo`", "step 0 and every later draft build on this commit",
		"open `.zazzles/setup.md` there and follow it", "do not run an audit before that")
}

// TestInstallPublishAndRunSafely holds when and where drafts are opened, how
// the application is started, which tools may be added and how a run ends.
func TestInstallPublishAndRunSafely(t *testing.T) {
	eachInstalledCopy(t, func(t *testing.T, read func(string) string) {
		assertPhrases(t, "SKILL.md", read("../SKILL.md"), "pushes and draft pull requests in the project's own repository (`origin`)", "package tools in a private folder outside the project",
			"publish each draft [as soon as its unit is done]", "(references/behavior.md#run-the-application-safely)")
		assertPhrases(t, "stack.md", guidanceSection(t, "stack.md", read("stack.md"), "Publish and maintain"), "as soon as the unit is implemented, checked and committed, parents first",
			"do not collect the drafts for the end of the run", "only in the project's own repository, the one that `origin` names", "keep each unit as a local branch")
		assertPhrases(t, "stack.md", read("stack.md"), "it is no application change: leave it out of the unit table and the stack plan",
			"the base for every count and size is the commit of step 0, or this commit when step 0 changed nothing")
		assertPhrases(t, "prepare-text.md", read("prepare-text.md"), "this draft builds on the one with the installation")
		assertPhrases(t, "Run the application safely", guidanceSection(t, "behavior.md", read("behavior.md"), "Run the application safely"), "only on `127.0.0.1`, or in a container network without a public port",
			"invented secrets", "stop and remove only the processes, containers, networks and volumes that you started", "keep the audit folders and the work record")
		for card, link := range map[string]string{"tests.md": "", "runtimes.md": "", "ecosystems/python.md": "../"} {
			assertPhrases(t, card, read(card), "("+link+"behavior.md#run-the-application-safely)")
		}
		assertPhrases(t, "npm.md", read("ecosystems/npm.md"), "`installed_incomplete` is not clean either", "make the list again, or name the project and the reason")
		assertPhrases(t, "behavior.md", read("behavior.md"), "**your final message** is short: how many findings are fixed, what is not fixed and why, the links of the drafts in the order to merge them, and what was not tested")
		assertPhrases(t, "Run Audit", guidanceSection(t, "dependencies.md", read("dependencies.md"), "Run Audit"), "first run `./.zazzles/bin/audit tools`", "docs/audit/install-tools.md#trusted-folders)", "put that one at the front of `path`", "or that audit left something out", "install it in a private folder outside the project",
			"change nothing in the system", "use the same `path` for every audit of this run", "write the tool and its version in the work record")
	})
}
