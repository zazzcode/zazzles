package agent

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	assetRoot    = "assets/skills"
	leadSkill    = "zazzles-dependency-remediation"
	builderSkill = "zazzles-spec-builder"
)

func TestSkillStructure(t *testing.T) {
	for skill, files := range map[string][]string{
		leadSkill: {
			"SKILL.md", "process/01-intake.md", "process/02-triage.md", "process/03-plan.md",
			"guides/usage-inventory.md", "guides/checkpoints.md", "guides/untrusted-input.md",
			"ecosystems/npm.md", "ecosystems/pnpm.md", "templates/plan.md", "templates/run-log.md",
		},
		builderSkill: {"SKILL.md", "templates/remediation-spec.md"},
	} {
		t.Run(skill, func(t *testing.T) {
			for _, file := range files {
				info, err := os.Lstat(filepath.Join(assetRoot, skill, file))
				if err != nil || !info.Mode().IsRegular() {
					t.Errorf("expected regular file %s (%v)", file, err)
				}
			}
			router := readAsset(t, skill, "SKILL.md")
			if lines := strings.Count(strings.TrimSuffix(router, "\n"), "\n") + 1; lines >= 150 {
				t.Errorf("router is %d lines, want fewer than 150", lines)
			}
			lines := strings.Split(router, "\n")
			if len(lines) < 4 || lines[0] != "---" || lines[1] != "name: "+skill || lines[3] != "---" {
				t.Fatal("want front matter with name matching folder and a description")
			}
			// Shipped routers use only name and a double-quoted, single-line description.
			if !regexp.MustCompile(`^description: "(?:[^"\\]|\\["\\])+"$`).MatchString(lines[2]) {
				t.Error("want a nonempty double-quoted description")
			}
		})
	}
}

var (
	companionPath  = regexp.MustCompile("\x60(zazzles-[a-z0-9-]+)\x60[ \\t\\n]+skill(?:'s|’s)[ \\t\\n]+\x60([^\x60]+)\x60")
	fileReference  = regexp.MustCompile("\x60([^\x60\\n]+)\x60|\\]\\(<?([^>#()\\s]+)(?:#[^>()\\s]*)?>?(?:[ \\t]+\"[^\"]*\")?\\)|(?m:^[ \\t]{0,3}\\[[^\\]\\n]+\\]:[ \\t]+<?([^>#()\\s]+))")
	windowsDrive   = regexp.MustCompile(`^[A-Za-z]:`)
	plainForbidden = regexp.MustCompile("(?m)(?:^|[ \t\x60\"'(=<])((?:/|~/|[A-Za-z]:[\\\\/]|\\.\\./)[A-Za-z0-9_.-][^ \t\n\x60\"')]*)")
	harnessPath    = regexp.MustCompile(`(^|/)(\.agents|\.claude|\.codex|\.cursor|\.zazz)(/|$)`)
)

func TestSkillReferences(t *testing.T) {
	assets := os.DirFS(assetRoot)
	err := fs.WalkDir(assets, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			t.Errorf("asset must be a regular file: %s", file)
			return nil
		}
		if path.Ext(file) != ".md" {
			return nil
		}
		contents, err := fs.ReadFile(assets, file)
		if err != nil {
			return err
		}
		skill, _, _ := strings.Cut(file, "/")
		for _, problem := range referenceProblems(assets, skill, string(contents)) {
			t.Errorf("%s: %s", file, problem)
		}
		return nil
	})
	if err != nil {
		t.Error(err)
	}

	fixture := fstest.MapFS{
		"lead/guides/x.md":               &fstest.MapFile{},
		"zazzles-example/templates/x.md": &fstest.MapFile{},
	}
	for _, test := range []struct {
		name   string
		text   string
		passes bool
	}{
		{"target paths", "Read `.zazzles/runs/<run-id>/plan.md` and `AGENTS.md`.", true},
		{"local from skill root", "Read `guides/x.md`.", true},
		{"companion", "The `zazzles-example` skill's\n`templates/x.md`.", true},
		{"missing", "Read `guides/missing.md`.", false},
		{"missing linked", "Read [guide](guides/missing.md#first).", false},
		{"missing reference link", "[guide]: guides/missing.md#first", false},
		{"missing companion", "The `zazzles-example` skill's `templates/missing.md`.", false},
		{"parent", "Read `../x.md`.", false},
		{"fenced parent", "```sh\ncat ../x.md\n```", false},
		{"file URL", "Read [local file](file:///tmp/x.md).", false},
		{"missing local data", "Read `guides/x.json`.", false},
		{"parent in target", "Read `.zazzles/runs/../plan.md`.", false},
		{"absolute", "Read `/tmp/plan.md`.", false},
		{"absolute JSON", "Read `/tmp/config.json`.", false},
		{"home", "Read `~/plan.md`.", false},
		{"Windows", "Read `C:\\work\\plan.md`.", false},
		{"harness", "Read `.claude/skills/lead/SKILL.md`.", false},
		{"external link", "See [release notes](https://example.org/CHANGELOG.md).", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			problems := referenceProblems(fixture, "lead", test.text)
			if (len(problems) == 0) != test.passes {
				t.Errorf("passes = %v, want %v (problems: %v)", len(problems) == 0, test.passes, problems)
			}
		})
	}
}

func referenceProblems(assets fs.FS, skill, contents string) []string {
	var problems []string
	for _, match := range plainForbidden.FindAllStringSubmatch(contents, -1) {
		problems = append(problems, "forbidden path "+match[1])
	}
	companions := make(map[int]string)
	for _, match := range companionPath.FindAllStringSubmatchIndex(contents, -1) {
		companions[match[4]] = contents[match[2]:match[3]]
	}
	for _, match := range fileReference.FindAllStringSubmatchIndex(contents, -1) {
		for i := 2; i < len(match); i += 2 {
			if start := match[i]; start >= 0 {
				owner := skill
				if companion, ok := companions[start]; ok {
					owner = companion
				}
				for _, token := range strings.Fields(contents[start:match[i+1]]) {
					if problem := referenceProblem(assets, owner, token); problem != "" {
						problems = append(problems, problem)
					}
				}
			}
		}
	}
	return problems
}

func referenceProblem(assets fs.FS, skill, token string) string {
	file, _, _ := strings.Cut(strings.Trim(token, "\"'(),;"), "#")
	scheme, _, hasScheme := strings.Cut(file, "://")
	if hasScheme {
		if scheme == "https" || scheme == "http" {
			return ""
		}
		return "forbidden path " + file
	}
	file = strings.ReplaceAll(file, "\\", "/")
	if strings.HasPrefix(file, "/") || strings.HasPrefix(file, "~") || windowsDrive.MatchString(file) ||
		slices.Contains(strings.Split(file, "/"), "..") || harnessPath.MatchString(file) {
		return "forbidden path " + file
	}
	if strings.HasPrefix(file, ".zazzles/") || strings.HasPrefix(file, ".github/") ||
		file == "AGENTS.md" || file == "CLAUDE.md" || file == "CONTRIBUTING.md" {
		return ""
	}
	if path.Ext(file) == ".md" || (strings.Contains(file, "/") && path.Ext(file) != "") {
		if info, err := fs.Stat(assets, path.Join(skill, file)); err != nil || !info.Mode().IsRegular() {
			return "missing file " + path.Join(skill, file)
		}
	}
	return ""
}

func TestTemplateSections(t *testing.T) {
	t.Run("plan", func(t *testing.T) {
		plan := readAsset(t, leadSkill, "templates/plan.md")
		checkHeadings(t, plan, []string{
			"Run", "Coverage", "Decisions", "Open questions", "Units", "Replacement items", "Deferred", "Work items",
		})
		checkColumns(t, plan, "Units", "ID | Project | Workspace | Change | Size | Tier | Members | Worst severity | Scope | Usage | Readiness | Work items")
		checkColumns(t, plan, "Work items", "ID | Kind | Units | Depends on | Specification | Branch | PR | State")
	})
	t.Run("remediation specification", func(t *testing.T) {
		checkHeadings(t, readAsset(t, builderSkill, "templates/remediation-spec.md"), []string{
			"0 Capability", "1 Units and advisories", "2 Invariants", "3 Scope", "4 Decisions",
			"5 Usage and call sites", "6 Acceptance criteria", "7 Test strategy", "8 TDD entry point and sequence",
			"9 Evidence", "10 Halt conditions", "11 Implementer prompt", "12 Change log",
		})
	})
}

func TestEcosystemSections(t *testing.T) {
	for _, manager := range []string{"npm", "pnpm"} {
		t.Run(manager, func(t *testing.T) {
			checkHeadings(t, readAsset(t, leadSkill, "ecosystems/"+manager+".md"), []string{
				"Detect", "Inspect", "Test and build", "Re-audit",
			})
		})
	}
}

func readAsset(t *testing.T, skill, file string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(assetRoot, skill, file))
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func checkHeadings(t *testing.T, text string, want []string) {
	t.Helper()
	var got []string
	for _, line := range strings.Split(text, "\n") {
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			got = append(got, heading)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("headings = %q, want %q", got, want)
	}
}

func checkColumns(t *testing.T, text, heading, columns string) {
	t.Helper()
	_, section, _ := strings.Cut(text, "\n## "+heading+"\n")
	section, _, _ = strings.Cut(section, "\n## ")
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "|") {
			if want := "| " + columns + " |"; line != want {
				t.Errorf("%s columns = %s, want %s", heading, line, want)
			}
			return
		}
	}
	t.Errorf("missing table under %s", heading)
}
