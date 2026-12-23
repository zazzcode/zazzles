package main

import (
	"io/fs"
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
			assertOrder(t, "SKILL.md", flat(skill), "description:", "always begins with step 0", "also when the task does not mention it",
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
			"a review keeps finding problems", "a design question stays open", "stay with your own vendor", "the latest available model", "never write a version number",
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
			"| age of a release | the [cooldown period](cooldown.md): 24 hours, or a longer limit in the package manager's settings |", "| new dependency | add none.", "otherwise list the work as not fixed",
			"| replacing a package | allowed within the limits", "| detail about open weaknesses | show everything")
		assertPhrases(t, "behavior.md", read("behavior.md"), "ask for less detail", "give only their number and kind, in the whole pr and also for a [required follow-up]")
	})
	body := readFixture(t, "standards", "project-preferences.md")
	assertPhrases(t, "project-preferences.md", body, "without an answer, agents add none and list the work as not fixed",
		"without an answer, they may write one file of simple functions under 500 lines", "without an answer, it is 24 hours, or a longer limit in your package manager's settings",
		"no safe version or is no longer maintained are exceptions", "whatever you answer here, agents never write their own code for encryption, sign-in, sessions, cleaning html or parsing untrusted data",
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
