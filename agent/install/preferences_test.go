package main

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	preferencesStandard = ".zazzles/standards/project-preferences.md"
	standardsReadme     = ".zazzles/standards/README.md"
)

// emptyApplications are the three kinds of new application the starters must
// serve. The installer reads no manifest, so each must give the same result.
var emptyApplications = []struct{ kind, manifest, body string }{
	{"javascript", "package.json", "{\"name\": \"app\", \"version\": \"1.0.0\"}\n"},
	{"python", "pyproject.toml", "[project]\nname = \"app\"\nversion = \"1.0.0\"\n"},
	{"php", "composer.json", "{\"name\": \"team/app\", \"require\": {}}\n"},
}

func emptyApplication(t *testing.T, manifest, body string) string {
	t.Helper()
	target := fixtureTarget(t)
	writeFixture(t, target, manifest, body, 0o644)
	return target
}

var markdownLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// assertLinksResolve checks that every relative link in an installed Markdown
// file names a file or directory inside the target, and an existing heading
// when it carries an anchor.
func assertLinksResolve(t *testing.T, target, file string) {
	t.Helper()
	body := readFixture(t, target, file)
	links := markdownLink.FindAllStringSubmatch(body, -1)
	if len(links) == 0 {
		t.Fatalf("%s has no links to check", file)
	}
	for _, link := range links {
		ref := link[1]
		if strings.Contains(ref, "://") || strings.HasPrefix(ref, "mailto:") {
			t.Errorf("%s links outside the application: %s", file, ref)
			continue
		}
		name, anchor, _ := strings.Cut(ref, "#")
		dest := file
		if name != "" {
			dest = path.Join(path.Dir(file), name)
		}
		if strings.HasPrefix(dest, "..") {
			t.Errorf("%s link leaves the application: %s", file, ref)
			continue
		}
		if _, err := os.Stat(filepath.Join(target, dest)); err != nil {
			t.Errorf("%s link %s does not resolve: %v", file, ref, err)
			continue
		}
		if anchor != "" && !hasAnchor(readFixture(t, target, dest), anchor) {
			t.Errorf("%s link %s names a missing heading", file, ref)
		}
	}
}

func hasAnchor(body, anchor string) bool {
	for line := range strings.SplitSeq(body, "\n") {
		heading, ok := strings.CutPrefix(strings.TrimLeft(line, "#"), " ")
		if !ok || !strings.HasPrefix(line, "#") {
			continue
		}
		slug := strings.Map(func(r rune) rune {
			switch {
			case r == ' ':
				return '-'
			case r == '-' || r == '_' || ('0' <= r && r <= '9') || ('a' <= r && r <= 'z'):
				return r
			}
			return -1
		}, strings.ToLower(heading))
		if slug == anchor {
			return true
		}
	}
	return false
}

// A fresh install into any kind of empty application seeds both files as
// embedded, every link in them resolves, and the index routes the preferences.
func TestInstallSeedsProjectPreferences(t *testing.T) {
	for _, app := range emptyApplications {
		t.Run(app.kind, func(t *testing.T) {
			target := emptyApplication(t, app.manifest, app.body)
			preview := invoke(t, filepath.Join("..", ".."), target, "install", "--detected", "--dry-run")
			for _, file := range []string{standardsReadme, preferencesStandard} {
				if !strings.Contains(preview, "would add "+file) {
					t.Errorf("preview omits %s", file)
				}
			}
			assertAbsent(t, target, ".zazzles")
			out := invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
			if strings.Contains(out, "review routes") {
				t.Error("a fresh install asks to review routes")
			}
			for file, embedded := range map[string]string{
				standardsReadme:     "standards/README.md",
				preferencesStandard: "standards/project-preferences.md",
			} {
				want, err := os.ReadFile(embedded)
				if err != nil {
					t.Fatal(err)
				}
				assertContents(t, target, file, string(want))
				assertLinksResolve(t, target, file)
			}
			assertContents(t, target, app.manifest, app.body)
			var index struct {
				Standards []struct {
					File      string
					AppliesTo struct{ Paths, Activities []string } `yaml:"applies_to"`
				}
			}
			if err := yaml.Unmarshal([]byte(readFixture(t, target, standardsIndex)), &index); err != nil {
				t.Fatal(err)
			}
			var activities string
			for _, rule := range index.Standards {
				if rule.File == "README.md" {
					t.Error("the index routes the README")
				}
				if rule.File == "project-preferences.md" {
					activities += strings.ToLower(strings.Join(rule.AppliesTo.Activities, "\n"))
				}
			}
			requirePhrases(t, "preferences route", activities, "planning", "remediation", "review")
		})
	}
}

// The starter is one question per entry, each unknown until the team answers.
// It tells an agent what unknown means and what no answer can do.
func TestProjectPreferencesStarter(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, fixtureSource(t), target, "install", "--detected")
	body := readFixture(t, target, preferencesStandard)
	_, entries, ok := strings.Cut(body, "\n## Records and access\n")
	if !ok {
		t.Fatal("missing the first group of entries")
	}
	questions := 0
	for _, entry := range strings.Split(entries, "\n### ")[1:] {
		question, rest, _ := strings.Cut(entry, "\n")
		rest, _, _ = strings.Cut(rest, "\n## ")
		questions++
		if strings.Count(question, "?") != 1 || !strings.HasSuffix(question, "?") {
			t.Errorf("entry %q is not one question", question)
		}
		lines := strings.Split(strings.TrimSpace(rest), "\n")
		if lines[len(lines)-1] != "Not decided" || strings.Count(rest, "Not decided") != 1 {
			t.Errorf("entry %q does not end with its value Not decided", question)
		}
	}
	if questions != strings.Count(body, "\n### ") || questions < 8 {
		t.Errorf("found %d entries", questions)
	}
	requirePhrases(t, "entries", normalizedGuide(entries),
		"who may read and change which records", "owner", "tenant", "role", "public",
		"data access", "avoid", "new dependency", "approves", "validat", "error response",
		"tests", "style", "not to edit", "existing callers",
		"an answer counts only as committed before the repair starts",
		"allows more than the code shows is reported as a contradiction",
		"an answer alone never proves that a caller cannot reach a record",
		"a finding there is held as `needs_owner`, never closed or skipped", "the place is not edited")
	for _, process := range []string{"size", "name a change", "who answers"} {
		if strings.Contains(strings.ToLower(entries), process) {
			t.Errorf("process setting %q belongs to the workflow file", process)
		}
	}
	intro, _, _ := strings.Cut(body, "\n## Records and access\n")
	requirePhrases(t, "intro", normalizedGuide(intro),
		"the team owns this file",
		"`not decided` means unknown",
		"look in the project", "follow what the project shows", "cite",
		"whether or not the index lists it", "set it back to `not decided`",
		"record the question", "narrowest choice that keeps existing callers working",
		"say so in the pull request", "propose an answer",
		"for records, follow the [remediation guide](../docs/remediation/references/sources.md#check-what-a-plain-value-reaches)",
		"never stops the work", "never fill in",
		"cannot permit closing, hiding or skipping a finding",
		"lower a repair rule", "switch off verification",
		"record the conflict", "follow the remediation guide",
		"tracked with the application", "no secrets")
	for _, word := range []string{"javascript", "typescript", "python", "php", "java", "ruby", "golang", "npm", "composer", "node.js"} {
		if strings.Contains(strings.ToLower(body), word) {
			t.Errorf("starter names %q", strings.TrimSpace(word))
		}
	}
}

// The README explains the folder in terms the team owns, and how its files
// relate to the guides the installer manages.
func TestStandardsReadmeStarter(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, fixtureSource(t), target, "install", "--detected")
	body := normalizedGuide(readFixture(t, target, standardsReadme))
	requirePhrases(t, "readme", body,
		"the team owns", "commit them with the application",
		"team preferences", "rule for one topic", "(project-preferences.md)", "(index.yaml)",
		"add a standard", "applies_to", "activities", "paths",
		"a file the index does not list is not used, except `project-preferences.md`, which agents always read",
		"to stop using a preference, set it back to `not decided`",
		"these links stop working if zazzles is removed",
		"an upgrade adds starter files that are missing", "never changes a file that you edited",
		"review the routes", "verify, rollback and remove leave this folder as it is",
		"the guide decides whether the weakness is gone",
		"the standard decides how this project does the repair",
		"would leave the weakness open", "recorded, not followed",
		"no secrets")
}

// Both copies of the skill and the source guide send agents to the
// preferences before anything else, and the policy guide repeats the limits.
func TestInstallReadsPreferencesFirst(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			skill := normalizedGuide(readFixture(t, target, dir+"/SKILL.md"))
			first := strings.Index(skill, "read `.zazzles/standards/project-preferences.md` first")
			if first < 0 || first > strings.Index(skill, "`.zazzles/standards/index.yaml`") {
				t.Error("SKILL.md does not read the preferences before the index")
			}
			requirePhrases(t, "skill", skill, "`not decided` means follow what the project shows")
			sources := readFixture(t, target, dir+"/references/sources.md")
			_, opening, _ := strings.Cut(sources, "\n\n")
			if !strings.HasPrefix(normalizedGuide(opening), "finish [step 0](prepare-text.md) before the first scan and before you open a report. then read `.zazzles/standards/project-preferences.md` first.") {
				t.Error("sources.md does not open with the preferences")
			}
			requirePhrases(t, "implementer hand-off", normalizedGuide(guideSection(t, sources, "## Select work from Scan evidence")),
				"give the implementer the `scan-packet` output for the selected `work_id` values, `.zazzles/standards/project-preferences.md`, the applicable project rules")
			reach := normalizedGuide(guideSection(t, sources, "### Check what a plain value reaches"))
			requirePhrases(t, "reach", reach,
				"the records entry of `.zazzles/standards/project-preferences.md` counts only as committed at the baseline revision",
				"apply a limit it states with its own failing test and cite it",
				"when it allows more than the code, a comparable route or the stored data shows, or it changed in the same draft as the repair, it is contradictory evidence",
				"keep the injection repair, the disposition is `needs_owner`, cite both",
				"`not decided` is no evidence either way",
				"a written answer alone never makes the answer \"no\"; the project must show the same somewhere other than the route under repair",
				"the draft's reviewer checks whether the records entry changed in the draft")
			if strings.Contains(reach, "team's stated limit") {
				t.Error("the records entry is still a limit on its own word")
			}
			settings := normalizedGuide(guideSection(t, readFixture(t, target, dir+"/references/project-settings.md"), "## Set team preferences"))
			requirePhrases(t, "settings", settings, "`.zazzles/standards/project-preferences.md`", "`not decided`",
				"whether or not the index routes it", "(sources.md#check-what-a-plain-value-reaches)",
				"narrowest choice that keeps existing callers working", "sets it back to `not decided`",
				"look in the project", "record a question", "never stops the work", "never fills in", "propose",
				"cannot permit closing, hiding or skipping a finding", "lower a repair rule", "switch off verification",
				"no secrets")
		})
	}
}

// In every kind of application, edited copies of both files stay exactly as
// the team left them through refresh, verify, rollback and remove.
func TestProjectPreferencesSurviveLifecycle(t *testing.T) {
	for _, app := range emptyApplications {
		t.Run(app.kind, func(t *testing.T) {
			target := emptyApplication(t, app.manifest, app.body)
			invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
			edited := map[string]string{
				preferencesStandard: "# Project preferences\n\n### Who may read and change which records?\n\nOwners only.\n",
				standardsReadme:     "# Our standards\n",
			}
			initial := map[string]os.FileInfo{}
			for file, content := range edited {
				writeFixture(t, target, file, content, 0o640)
				info, err := os.Lstat(filepath.Join(target, file))
				if err != nil {
					t.Fatal(err)
				}
				initial[file] = info
			}
			next := fixtureSource(t)
			for _, action := range []string{"install", "verify", "rollback", "verify", "remove"} {
				out := invoke(t, next, target, action, "--detected")
				for file, content := range edited {
					if strings.Contains(out, "add "+file) {
						t.Errorf("%s would replace %s", action, file)
					}
					now, err := os.Lstat(filepath.Join(target, file))
					if err != nil || !os.SameFile(initial[file], now) || now.Mode() != initial[file].Mode() || !now.ModTime().Equal(initial[file].ModTime()) {
						t.Fatalf("%s changed %s", action, file)
					}
					assertContents(t, target, file, content)
				}
			}
			assertContents(t, target, app.manifest, app.body)
		})
	}
}

// An installation made before these starters existed receives them on
// refresh, keeps its own index and is asked to add the route.
func TestPreferencesRefreshKeepsProjectIndex(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	const local = "standards:\n  - file: query-binding.md\n    applies_to:\n      paths: []\n      activities: [Changing queries]\n    purpose: Project route\n"
	writeFixture(t, target, standardsIndex, local, 0o644)
	for _, file := range []string{standardsReadme, preferencesStandard} {
		if err := os.Remove(filepath.Join(target, file)); err != nil {
			t.Fatal(err)
		}
	}
	preview := invoke(t, source, target, "install", "--detected", "--dry-run")
	assertAbsent(t, target, preferencesStandard)
	out := invoke(t, source, target, "install", "--detected")
	for _, text := range []string{preview, out} {
		requirePhrases(t, "refresh", text, "add "+standardsReadme, "add "+preferencesStandard,
			"review routes in .zazzles/standards/index.yaml")
		if strings.Contains(text, "add "+standardsIndex) {
			t.Error("refresh would replace the project index")
		}
	}
	assertContents(t, target, standardsIndex, local)
	for file, embedded := range map[string]string{standardsReadme: "standards/README.md", preferencesStandard: "standards/project-preferences.md"} {
		want, err := os.ReadFile(embedded)
		if err != nil {
			t.Fatal(err)
		}
		assertContents(t, target, file, string(want))
	}
}

// The README needs no route, and the preferences are read without one. The
// policy guide and the install guide agree, and the install guide shows the
// starter's route for tools that read only the index.
func TestPreferencesAlwaysReadAndReadmeUnrouted(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	writeFixture(t, target, standardsIndex, "standards: []\n", 0o644)
	if err := os.Remove(filepath.Join(target, standardsReadme)); err != nil {
		t.Fatal(err)
	}
	out := invoke(t, source, target, "install", "--detected")
	requirePhrases(t, "refresh", out, "add "+standardsReadme)
	if strings.Contains(out, "review routes") {
		t.Error("a new README asks for a route")
	}
	settings := readFixture(t, filepath.Join("..", ".."), "agent/assets/remediate/references/project-settings.md")
	requirePhrases(t, "settings", normalizedGuide(guideSection(t, settings, "## Customize project standards")),
		"a file outside the index is inactive, except `project-preferences.md`, which is always read",
		"to retire a topic starter")
	index := readFixture(t, filepath.Join("..", ".."), "agent/install/standards/index.yaml")
	_, entry, _ := strings.Cut(index, "standards:\n")
	entry, _, _ = strings.Cut(entry, "\n  - file: sensitive-data-logging.md")
	install := readFixture(t, filepath.Join("..", "..", "docs", "agent"), "installing.md")
	if !strings.Contains(entry, "file: project-preferences.md") || !strings.Contains(install, "```yaml\n"+entry+"\n```") {
		t.Errorf("installing.md does not show the starter route %q", entry)
	}
	requirePhrases(t, "installing", normalizedGuide(install),
		"agents read `project-preferences.md` whether or not the index lists it; its route serves tools that read only the index")
}
