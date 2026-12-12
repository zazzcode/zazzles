package install

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, root, name, contents string) {
	t.Helper()
	file := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
}

func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	err := fs.WalkDir(os.DirFS(root), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir():
			files[path+"/"] = ""
		case entry.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(filepath.Join(root, path))
			files[path] = "symlink: " + link
			return err
		default:
			content, err := os.ReadFile(filepath.Join(root, path))
			files[path] = string(content)
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func invoke(t *testing.T, target, input string, want int, args ...string) string {
	t.Helper()
	return invokeScript(t, "install.sh", target, input, want, args...)
}

func invokeScript(t *testing.T, script, target, input string, want int, args ...string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX sh")
	}
	cmd := exec.Command("sh", append([]string{script, "--target", target}, args...)...)
	cmd.Env = append(os.Environ(), "ZAZZLES_INSTALL_ASSUME_TTY=0")
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
		cmd.Env = append(cmd.Env, "ZAZZLES_INSTALL_ASSUME_TTY=1")
	}
	output, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = exit.ExitCode()
	}
	if code != want {
		t.Fatalf("exit %d, want %d\n%s", code, want, output)
	}
	return string(bytes.TrimSpace(output))
}

func contains(t *testing.T, output string, values ...string) {
	t.Helper()
	for _, value := range values {
		if !strings.Contains(output, value) {
			t.Errorf("missing %q in:\n%s", value, output)
		}
	}
}

func TestNonInteractiveRefusal(t *testing.T) {
	target := t.TempDir()
	put(t, target, "AGENTS.md", "Existing rules\n")
	put(t, target, ".claude/marker", "")
	before := tree(t, target)
	out := invoke(t, target, "", 2)
	contains(t, out, "agents", "claude", "Primary", "--skills-dir")
	invoke(t, target, "", 2, "--skills-dir", "../elsewhere")
	contains(t, invoke(t, target, "", 2, "--harness", "invalid/id", "--yes"), "Invalid harness ID")
	contains(t, invoke(t, target, "", 2, "--harness", "agents"), "write .zazzles/manifest.json")
	if after := tree(t, target); !reflect.DeepEqual(after, before) {
		t.Fatalf("target changed: %v", after)
	}
}

const skill = "zazzles-example"
const header = "---\nname: zazzles-example\ndescription: \"Apply the example skill when testing the installer.\"\n---\n"

func fixtureAssets(t *testing.T) string {
	t.Helper()
	assets := t.TempDir()
	put(t, assets, "skills/"+skill+"/SKILL.md", header+"\nExample.\n")
	put(t, assets, "skills/"+skill+"/more.md", "More.\n")
	config, err := os.ReadFile("../assets/zazzles/config.json")
	if err != nil {
		t.Fatal(err)
	}
	put(t, assets, "zazzles/config.json", string(config))
	put(t, assets, "zazzles/runs.gitignore", "*\n!.gitignore\n")
	put(t, assets, "zazzles/ephemeral.gitignore", "*\n!.gitignore\n")
	return assets
}

func install(t *testing.T, target, assets string, args ...string) string {
	t.Helper()
	return invoke(t, target, "", 0, append([]string{"--from", assets, "--yes"}, args...)...)
}

func link(t *testing.T, destination, name string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX symlinks")
	}
	if err := os.Symlink(destination, name); err != nil {
		t.Fatal(err)
	}
}

type manifest struct {
	Schema       string
	Version      string
	SourceCommit string `json:"source_commit"`
	InstalledAt  string `json:"installed_at"`
	Primary      string
	PointerDirs  []string `json:"pointer_dirs"`
	LinkedDirs   []string `json:"linked_dirs"`
	Skills       []string
	Harnesses    []string
	Files        []struct{ Path, SHA256, Kind string }
}

func readManifest(t *testing.T, target string) manifest {
	t.Helper()
	var value manifest
	content, err := os.ReadFile(filepath.Join(target, ".zazzles/manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestDetect(t *testing.T) {
	for _, test := range []struct {
		name  string
		files map[string]string
		want  []string
		code  int
	}{
		{"agents directory", map[string]string{".agents/marker": ""}, []string{"Detected agents", "Primary: .agents/skills"}, 0},
		{"agents rule", map[string]string{"AGENTS.md": ""}, []string{"Detected agents", "Primary: .agents/skills"}, 0},
		{"claude directory", map[string]string{".claude/marker": ""}, []string{"Detected claude", "Primary: .claude/skills"}, 0},
		{"claude rule", map[string]string{"CLAUDE.md": ""}, []string{"Detected claude", "Primary: .claude/skills"}, 0},
		{"codex", map[string]string{".codex/marker": ""}, []string{"Detected codex", "Primary: .agents/skills"}, 0},
		{"cursor", map[string]string{".cursor/marker": ""}, []string{"Detected cursor", "Primary: .cursor/skills"}, 0},
		{"two harnesses", map[string]string{".agents/marker": "", "CLAUDE.md": ""}, []string{"Detected agents", "Detected claude", "Primary: .agents/skills"}, 0},
		{"existing claude", map[string]string{".claude/skills/existing/SKILL.md": "", "AGENTS.md": ""}, []string{"Skills in .claude/skills: 1", "Primary: .claude/skills"}, 0},
		{"named custom", map[string]string{"tools/agent-skills/existing/SKILL.md": "", "AGENTS.md": "Skills live in tools/agent-skills.\n"}, []string{"Named in repository rules: tools/agent-skills", "Primary: tools/agent-skills"}, 0},
		{"named breaks tie", map[string]string{".agents/skills/existing/SKILL.md": "", ".claude/skills/existing/SKILL.md": "", "AGENTS.md": "Skills live in `.claude/skills/`.\n"}, []string{"Primary: .claude/skills"}, 0},
		{"ambiguous", map[string]string{".agents/skills/existing/SKILL.md": "", ".claude/skills/existing/SKILL.md": ""}, []string{"Skills in .agents/skills: 1", "Skills in .claude/skills: 1", "--skills-dir"}, 2},
		{"ignored", map[string]string{"node_modules/x/skills/existing/SKILL.md": ""}, []string{"Primary proposal: choose a folder"}, 2},
		{"two empty named folders", map[string]string{
			"foo/skills/marker": "", "bar/skills/marker": "", "AGENTS.md": "Candidates are foo/skills and bar/skills.\n",
		}, []string{"Primary proposal: choose a folder", "Named in repository rules: foo/skills", "Named in repository rules: bar/skills"}, 2},
		{"empty", nil, []string{"Primary proposal: choose a folder"}, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := t.TempDir()
			for name, content := range test.files {
				put(t, target, name, content)
			}
			before := tree(t, target)
			contains(t, invoke(t, target, "", test.code, "--detected", "--dry-run"), test.want...)
			if after := tree(t, target); !reflect.DeepEqual(after, before) {
				t.Fatal("detection changed the target")
			}
		})
	}

	t.Run("symbolic alias", func(t *testing.T) {
		target := t.TempDir()
		put(t, target, ".agents/skills/existing/SKILL.md", "")
		put(t, target, ".claude/marker", "")
		link(t, "../.agents/skills", filepath.Join(target, ".claude/skills"))
		install(t, target, fixtureAssets(t), "--detected")
		got := readManifest(t, target)
		if got.Primary != ".agents/skills" || len(got.PointerDirs) != 0 || !slices.Equal(got.LinkedDirs, []string{".claude/skills"}) {
			t.Fatalf("unexpected linked placement: %+v", got)
		}
	})
}

// Detection stays unchanged; the plan and setup guide tell the reader how Claude Code finds the skills.
func TestClaudeDiscoveryNote(t *testing.T) {
	const flag = "--pointer-dir .claude/skills"
	for _, test := range []struct {
		name string
		args []string
		note bool
	}{
		{"agents only", []string{"--detected"}, true},
		{"claude pointer", []string{"--detected", "--pointer-dir", ".claude/skills"}, false},
		{"claude harness", []string{"--harness", "agents,claude"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := t.TempDir()
			put(t, target, "AGENTS.md", "# Rules\n")
			out := install(t, target, fixtureAssets(t), test.args...)
			guide := tree(t, target)[".zazzles/SETUP.md"]
			if strings.Contains(out, flag) != test.note || strings.Contains(guide, flag) != test.note {
				t.Fatalf("Claude Code note present=%v, want %v:\n%s\n%s", strings.Contains(out, flag), test.note, out, guide)
			}
			if test.name == "agents only" {
				contains(t, out, "AGENTS.md — recommended. Add the Zazzles section shown in .zazzles/agent-rules.md.")
			}
		})
	}
}

func TestPlacement(t *testing.T) {
	for _, test := range []struct{ harness, primary, pointer string }{
		{"agents,claude", ".agents/skills", ".claude/skills"},
		{"claude", ".claude/skills", ""},
		{"agents,codex", ".agents/skills", ""},
	} {
		t.Run(test.harness, func(t *testing.T) {
			target, assets := t.TempDir(), fixtureAssets(t)
			const extra = "zazzles-extra"
			put(t, assets, "skills/"+extra+"/SKILL.md", strings.Replace(header, skill, extra, 1))
			install(t, target, assets, "--harness", test.harness)
			got := readManifest(t, target)
			if got.Primary != test.primary || len(got.Skills) != 2 || !slices.Contains(got.Skills, extra) {
				t.Fatalf("unexpected placement: %+v", got)
			}
			files := tree(t, target)
			if files[test.primary+"/"+skill+"/SKILL.md"] != header+"\nExample.\n" || files[test.primary+"/"+skill+"/more.md"] != "More.\n" {
				t.Fatal("full skill contents differ from source")
			}
			if test.pointer != "" {
				pointer := files[test.pointer+"/"+skill+"/SKILL.md"]
				contains(t, pointer, test.primary+"/"+skill+"/SKILL.md")
				if !strings.HasPrefix(pointer, header) || len(got.PointerDirs) != 1 {
					t.Fatalf("unexpected pointer %q", pointer)
				}
			} else if len(got.PointerDirs) != 0 {
				t.Fatalf("unexpected pointer dirs: %v", got.PointerDirs)
			}
		})
	}
}

func TestDryRun(t *testing.T) {
	target, assets := t.TempDir(), fixtureAssets(t)
	before := tree(t, target)
	out := invoke(t, target, "", 0, "--from", assets, "--harness", "agents,claude", "--dry-run")
	if after := tree(t, target); !reflect.DeepEqual(after, before) {
		t.Fatal("dry run changed the target")
	}
	install(t, target, assets, "--harness", "agents,claude")
	for path := range tree(t, target) {
		if !strings.HasSuffix(path, "/") {
			contains(t, out, "write "+path)
		}
	}
}

func TestDryRunNamesSettledPrimary(t *testing.T) {
	target := t.TempDir()
	before := tree(t, target)
	out := invoke(t, target, "", 0, "--from", fixtureAssets(t), "--harness", "codex", "--dry-run")
	if first, _, _ := strings.Cut(out, "\n"); first != "Primary proposal: .agents/skills (from --harness codex)" {
		t.Errorf("unexpected first line %q", first)
	}
	contains(t, out, "Primary: .agents/skills", "write .zazzles/manifest.json")
	if after := tree(t, target); !reflect.DeepEqual(after, before) {
		t.Fatal("dry run changed the target")
	}
}

func TestGeneratedWhitespace(t *testing.T) {
	for _, harness := range []string{"codex", "agents,claude"} {
		t.Run(harness, func(t *testing.T) {
			target := t.TempDir()
			if output, err := exec.Command("git", "-C", target, "init", "-q").CombinedOutput(); err != nil {
				t.Skipf("git unavailable: %v\n%s", err, output)
			}
			install(t, target, fixtureAssets(t), "--harness", harness)
			checked := 0
			for path, content := range tree(t, target) {
				if !strings.HasPrefix(path, ".zazzles/") || !strings.HasSuffix(path, ".md") {
					continue
				}
				checked++
				if !strings.HasSuffix(content, "\n") || strings.HasSuffix(content, "\n\n") {
					t.Errorf("%s must end with exactly one newline", path)
				}
				for number, line := range strings.Split(content, "\n") {
					if strings.TrimRight(line, " \t") != line {
						t.Errorf("%s:%d has trailing whitespace: %q", path, number+1, line)
					}
				}
			}
			if checked < 3 {
				t.Fatalf("checked only %d generated guides", checked)
			}
			if output, err := exec.Command("git", "-C", target, "diff", "--check", "--no-index", "/dev/null", ".zazzles/README.md").CombinedOutput(); err != nil && len(output) > 0 {
				t.Errorf("git diff --check: %s", output)
			}
		})
	}
}

func TestManifest(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "project with spaces")
	if err := os.Mkdir(target, 0755); err != nil {
		t.Fatal(err)
	}
	install(t, target, fixtureAssets(t), "--harness", "agents,claude")
	got := readManifest(t, target)
	if got.Schema != "zazzles.agent.manifest/v1" || got.Version != "0.2.0-dev" ||
		got.SourceCommit == "" || !slices.Equal(got.Harnesses, []string{"agents", "claude"}) {
		t.Fatalf("unexpected manifest: %+v", got)
	}
	if _, err := time.Parse(time.RFC3339, got.InstalledAt); err != nil {
		t.Fatal(err)
	}
	files := tree(t, target)
	last := ""
	for _, file := range got.Files {
		content, ok := files[file.Path]
		if !ok || last >= file.Path || fmt.Sprintf("%x", sha256.Sum256([]byte(content))) != file.SHA256 {
			t.Errorf("unexpected record: %+v", file)
		}
		delete(files, file.Path)
		last = file.Path
	}
	for path := range files {
		if !strings.HasSuffix(path, "/") && path != ".zazzles/manifest.json" {
			t.Errorf("unlisted file: %s", path)
		}
	}
}

func TestDocsCopied(t *testing.T) {
	target, assets := t.TempDir(), fixtureAssets(t)
	put(t, assets, "zazzles/docs/a.md", "# Guide\n")
	install(t, target, assets, "--harness", "agents")
	for _, file := range readManifest(t, target).Files {
		if file.Path == ".zazzles/docs/a.md" && file.Kind == "docs" && tree(t, target)[file.Path] == "# Guide\n" {
			return
		}
	}
	t.Fatal("missing documentation asset")
}

func TestConflicts(t *testing.T) {
	target, assets := t.TempDir(), fixtureAssets(t)
	skillPath := ".agents/skills/" + skill + "/SKILL.md"
	morePath := ".agents/skills/" + skill + "/more.md"
	put(t, target, skillPath, "Custom.\n")
	put(t, target, morePath, "More.\n")
	before := tree(t, target)
	contains(t, invoke(t, target, "", 1, "--from", assets, "--harness", "agents", "--yes"), "Conflict at "+skillPath)
	if after := tree(t, target); !reflect.DeepEqual(after, before) {
		t.Fatal("refusal changed target")
	}
	contains(t, install(t, target, assets, "--harness", "agents", "--force", skillPath), "adopt "+morePath, "write "+skillPath)
}

func TestSymlinkRefusal(t *testing.T) {
	for _, path := range []string{".claude/skills", ".zazzles", ".agents/skills/" + skill + "/SKILL.md", ".zazzles/config.json"} {
		t.Run(path, func(t *testing.T) {
			target, outside := t.TempDir(), t.TempDir()
			full := filepath.Join(target, path)
			if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
				t.Fatal(err)
			}
			link(t, outside, full)
			before := tree(t, target)
			invoke(t, target, "", 1, "--from", fixtureAssets(t), "--harness", "agents,claude", "--yes")
			if !reflect.DeepEqual(before, tree(t, target)) || len(tree(t, outside)) != 1 {
				t.Fatal("refusal changed target or outside path")
			}
		})
	}
}

func TestAssetPaths(t *testing.T) {
	for path := range tree(t, "../assets") {
		if strings.ContainsAny(path, " \"'") || strings.ContainsFunc(path, func(ch rune) bool { return ch < 32 || ch == 127 }) {
			t.Errorf("invalid asset path %q", path)
		}
	}
}

func TestRuleFilesUntouched(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(fmt.Sprint(existing), func(t *testing.T) {
			target := t.TempDir()
			if existing {
				put(t, target, "AGENTS.md", "# Rules\n\nExisting rules.\n")
				put(t, target, "CLAUDE.md", "@AGENTS.md\n")
			}
			before := tree(t, target)
			install(t, target, fixtureAssets(t), "--harness", "agents,claude")
			after := tree(t, target)
			for path, contents := range before {
				if after[path] != contents {
					t.Errorf("changed %s", path)
				}
			}
			for path := range after {
				if _, ok := before[path]; ok {
					continue
				}
				if path == ".agents/" || path == ".claude/" {
					continue
				}
				if !strings.HasPrefix(path, ".agents/skills/") && !strings.HasPrefix(path, ".claude/skills/") && !strings.HasPrefix(path, ".zazzles/") {
					t.Errorf("unexpected path: %s", path)
				}
			}
		})
	}
}

func TestInteractiveChoice(t *testing.T) {
	target, assets := t.TempDir(), fixtureAssets(t)
	original := tree(t, target)
	out := invoke(t, target, "\n\n", 2, "--from", assets)
	contains(t, out, "agents recommended", "[ ] agents", "[ ] claude", "[ ] codex", "[ ] cursor")
	if !reflect.DeepEqual(original, tree(t, target)) {
		t.Fatal("empty input changed the target")
	}
	contains(t, invoke(t, target, "claude,agents\nnone\ny\n", 0, "--from", assets), "Primary: .agents/skills")
	got := readManifest(t, target)
	if got.Primary != ".agents/skills" || len(got.PointerDirs) != 0 || !slices.Equal(got.Harnesses, []string{"claude", "agents"}) {
		t.Fatalf("unexpected interactive choice: %+v", got)
	}
}

func TestUnwritablePointerRefusesPlacement(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires enforced POSIX directory permissions")
	}
	target := t.TempDir()
	blocked := filepath.Join(target, ".claude", "skills")
	if err := os.MkdirAll(filepath.Dir(blocked), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(blocked, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(blocked, 0755); err != nil {
			t.Error(err)
		}
	})
	before := tree(t, target)
	contains(t, invoke(t, target, "", 1, "--from", fixtureAssets(t), "--harness", "agents,claude", "--yes"),
		"Unwritable directory: .claude/skills")
	if !reflect.DeepEqual(before, tree(t, target)) {
		t.Fatal("failed placement changed the target")
	}
}

func TestSetupGuide(t *testing.T) {
	root, assets := t.TempDir(), fixtureAssets(t)
	target, custom := filepath.Join(root, "standard"), filepath.Join(root, "custom")
	for _, dir := range []string{target, custom} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	put(t, assets, "skills/zazzles-extra/SKILL.md", strings.Replace(header, skill, "zazzles-extra", 1))
	install(t, target, assets, "--harness", "agents,claude")
	files := tree(t, target)
	guide := files[".zazzles/SETUP.md"]
	contains(t, guide, "Composer 2.11.4", "pip-audit 2.10.1", "filelock", "OSV-Scanner 2.7.1", "audit tools")
	quickStart, _, ok := strings.Cut(guide, "## 1. What you need")
	if !ok {
		t.Fatal("setup guide must include the manual steps")
	}
	contains(t, quickStart, "```text\nSet up Zazzles Remediation Skills", "Read .zazzles/agent-rules.md.",
		"apply the required items", ".zazzles/ephemeral/<run-id>/audit-start/findings.json", "stop once the reviewed plan is ready")
	contains(t, guide, "git add -- .agents/skills .claude/skills .zazzles",
		"For **Agent Skills** (for example, Codex)", "For **Claude Code**", "Look for 2 installed skills",
		"git add -- AGENTS.md", "git add -- CLAUDE.md",
		"- `zazzles-extra`", "- `"+skill+"`",
		"use the verified files directly for planning", "record catalog discovery as pending",
		"Keep a referenced remediation companion", "checks the companion's SHA-256 and schema",
		"**Just do it** (the default)", "**Review the plan first.**", "You may open draft pull requests.",
		"never merges, never marks a pull request ready for review", "cannot grant it", "including teaching pins")
	// The generated rule points to the run authority without introducing a second approval gate.
	contains(t, files[".zazzles/agent-rules.md"],
		"runs unattended by default", "A separate reference lab keeps its teaching scenarios",
		"needs the grant in the start request", "the agent never merges or")
	if count := strings.Count(guide, "List the available skill names that start with zazzles-."); count != 2 {
		t.Errorf("want one skill-check prompt per tool, got %d", count)
	}
	inFence := false
	for _, line := range strings.Split(guide, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
		}
		for _, prompt := range []string{"git add ", "git diff ", "git commit ", "audit run ", "cp path/to/", "List the available ", "Read .zazzles/", "Use zazzles-", "Continue from "} {
			if strings.HasPrefix(line, prompt) && !inFence {
				t.Errorf("unfenced prompt or command: %s", line)
			}
		}
	}
	if inFence {
		t.Error("unclosed fence")
	}
	var settings map[string]any
	if err := json.Unmarshal([]byte(files[".zazzles/config.json"]), &settings); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for key, value := range settings {
		if nested, ok := value.(map[string]any); ok {
			for child := range nested {
				keys = append(keys, key+"."+child)
			}
		} else {
			keys = append(keys, key)
		}
	}
	var documented []string
	for _, line := range strings.Split(guide, "\n") {
		if key, _, ok := strings.Cut(strings.TrimPrefix(line, "| `"), "`"); ok && strings.HasPrefix(line, "| `") {
			documented = append(documented, key)
		}
	}
	slices.Sort(keys)
	slices.Sort(documented)
	if !slices.Equal(keys, documented) {
		t.Errorf("documented settings = %v, want %v", documented, keys)
	}
	install(t, custom, assets, "--skills-dir", "tools/agent-skills", "--pointer-dir", "none")
	guide = tree(t, custom)[".zazzles/SETUP.md"]
	contains(t, guide, "This step is required", "tools/agent-skills", "git add -- AGENTS.md")
	if strings.Contains(guide, "git add -- CLAUDE.md") {
		t.Error("setup lists an unselected rule file to stage")
	}
	if first, rules, commit := strings.Index(guide, "## 1."), strings.Index(guide, "## Add the Zazzles section"), strings.Index(guide, "## 2."); !(first >= 0 && first < rules && rules < commit) {
		t.Errorf("required rule step must follow step 1 and precede step 2:\n%s", guide)
	}
	lint := exec.Command("go", "run", "./tools/mdlint", "-all", root)
	lint.Dir = "../.."
	if output, err := lint.CombinedOutput(); err != nil {
		t.Fatalf("rendered Markdown lint failed: %v\n%s", err, output)
	}
}

func TestAgentRules(t *testing.T) {
	const heading = "## Dependency remediation (Zazzles)"
	const agentsSection = heading + "\n\nZazzles skills are in `.agents/skills`.\n"
	template, err := os.ReadFile("rules-section.md.in")
	if err != nil {
		t.Fatal(err)
	}
	// The section the installer writes now, reflowed to show that only the words are compared.
	current := strings.ReplaceAll(strings.ReplaceAll(string(template), "@FOLDERS@", "`.agents/skills`"), "\n", "\n\n")
	for _, test := range []struct {
		name, agents, claude, status, file string
		args, extra                        []string
	}{
		{"custom", "", "", "required", "AGENTS.md", []string{"--skills-dir", "tools/agent-skills", "--pointer-dir", "none"}, []string{"tools/agent-skills"}},
		{"other folder", "Skills live in `tools/skills`.\n", "", "required", "AGENTS.md", []string{"--harness", "agents"}, []string{"tools/skills", ".agents/skills"}},
		{"existing without section", "# Rules\n", "", "recommended", "AGENTS.md", []string{"--harness", "agents"}, nil},
		{"import", "# Rules\n", "@AGENTS.md\n", "recommended", "AGENTS.md", []string{"--harness", "agents,claude"}, nil},
		{"create agents", "", "", "recommended", "AGENTS.md", []string{"--harness", "agents"}, []string{"Create the file"}},
		{"create claude import", "# Rules\n", "", "recommended", "CLAUDE.md", []string{"--harness", "agents,claude"}, []string{"`@AGENTS.md`"}},
		{"create claude section", "", "", "recommended", "CLAUDE.md", []string{"--harness", "claude"}, []string{"Create the file with the section"}},
		{"done", current, "", "done", "AGENTS.md", []string{"--harness", "agents"}, nil},
		{"old wording with right folders", heading + "\n\nZazzles skills are in `.agents/skills`.\nAn unattended remediation request on this delivery target can authorize reviewed\nlocal fixes. For C5/C6 publication, get the committer's answer.\n", "", "update", "AGENTS.md", []string{"--harness", "agents"}, []string{"wording is from an earlier revision"}},
		{"update", strings.Replace(agentsSection, ".agents/skills", "custom/skills", 1), "", "update", "AGENTS.md", []string{"--harness", "agents"}, nil},
		{"older checkpoint wording", agentsSection + "Get the committer's answer at the skill's checkpoints before changing a dependency, pushing, or opening a pull request.\n", "", "update", "AGENTS.md", []string{"--harness", "agents"}, []string{"Replace the older checkpoint wording"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := t.TempDir()
			if test.agents != "" {
				put(t, target, "AGENTS.md", test.agents)
			}
			if test.claude != "" {
				put(t, target, "CLAUDE.md", test.claude)
			}
			out := install(t, target, fixtureAssets(t), test.args...)
			contains(t, out, test.file+" — "+test.status)
			files := tree(t, target)
			rules := files[".zazzles/agent-rules.md"]
			contains(t, rules, "`"+test.file+"` — **"+test.status+"**", heading,
				"zazzles-dependency-remediation", ".zazzles/runs/", "committer's answer",
				"Do not turn assumptions into\nrestrictions.", "record it and continue authorized work")
			contains(t, rules, test.extra...)
			if test.name == "import" && strings.Contains(rules, "`CLAUDE.md` —") {
				t.Error("CLAUDE.md only imports AGENTS.md")
			}
			if test.status == "done" && strings.Contains(files[".zazzles/SETUP.md"], "## Add the Zazzles section") {
				t.Error("setup includes rules step even though all rules are done")
			}
		})
	}
	intake, err := os.ReadFile("../assets/skills/zazzles-dependency-remediation/process/01-intake.md")
	if err != nil {
		t.Fatal(err)
	}
	contains(t, string(intake), ".zazzles/agent-rules.md", "unapplied `required` item", "once when recording the defaults")
}

func TestUpdate(t *testing.T) {
	target, assets := t.TempDir(), fixtureAssets(t)
	const primary = "engineering/agent-skills"
	const pointer = ".claude/skills"
	const source = "skills/" + skill + "/"
	put(t, assets, source+"edited.md", "Original.\n")
	put(t, assets, source+"retired.md", "Remove me.\n")
	install(t, target, assets, "--skills-dir", primary, "--pointer-dir", pointer)
	put(t, target, primary+"/"+skill+"/edited.md", "Team edit.\n")
	put(t, target, ".zazzles/config.json", "{ \"team\": true }\n")
	put(t, assets, source+"edited.md", "New upstream.\n")
	put(t, assets, source+"more.md", "New contents.\n")
	if err := os.Remove(filepath.Join(assets, source+"retired.md")); err != nil {
		t.Fatal(err)
	}

	out := install(t, target, assets, "--detected")
	contains(t, out, "keep locally modified "+primary+"/"+skill+"/edited.md",
		"keep locally modified .zazzles/config.json", "remove "+primary+"/"+skill+"/retired.md")
	got := readManifest(t, target)
	if got.Primary != primary || !slices.Equal(got.PointerDirs, []string{pointer}) {
		t.Fatalf("changed folders on update: %+v", got)
	}
	files := tree(t, target)
	if files[primary+"/"+skill+"/edited.md"] != "Team edit.\n" ||
		files[primary+"/"+skill+"/more.md"] != "New contents.\n" ||
		files[".zazzles/config.json"] != "{ \"team\": true }\n" {
		t.Fatal("update did not keep local settings/edits or copy new contents")
	}
	if _, exists := files[primary+"/"+skill+"/retired.md"]; exists {
		t.Fatal("obsolete unmodified file was not removed")
	}
	install(t, target, assets, "--detected")
	if tree(t, target)[primary+"/"+skill+"/edited.md"] != "Team edit.\n" {
		t.Fatal("a subsequent update overwrote a local edit")
	}
	out = install(t, target, assets, "--skills-dir", ".agents/skills")
	contains(t, out, "keep locally modified "+primary+"/"+skill+"/edited.md")
	if files := tree(t, target); files[primary+"/"+skill+"/edited.md"] != "Team edit.\n" ||
		files[".agents/skills/"+skill+"/more.md"] != "New contents.\n" {
		t.Fatal("folder migration did not preserve the local edit or move the installed skill")
	}
	invoke(t, target, "", 0, "--verify")
}

func TestKeptConfigNote(t *testing.T) {
	target := t.TempDir()
	assets := fixtureAssets(t)
	out := install(t, target, assets, "--harness", "agents")
	if strings.Contains(out, "lacks these default keys") {
		t.Errorf("a fresh install must not report missing keys:\n%s", out)
	}
	// A kept config from an older revision has no run.mode; the installer notes it and leaves the file alone.
	old := `{ "commands": {"build": null}, "checkpoints": {"c1_scope": "production", "c2_grouping": "per-library"} }` + "\n"
	put(t, target, ".zazzles/config.json", old)
	out = install(t, target, assets, "--harness", "agents")
	contains(t, out, "the kept .zazzles/config.json lacks these default keys", "run.mode", "upgrades.posture", "An absent key means its default")
	if strings.Contains(out, "checkpoints.scope") || strings.Contains(out, "checkpoints.plan_grouping") {
		t.Errorf("installer reported configured legacy presets as missing: %s", out)
	}
	if got := tree(t, target)[".zazzles/config.json"]; got != old {
		t.Errorf("installer edited the kept config: %q", got)
	}
}

func TestVerify(t *testing.T) {
	target := t.TempDir()
	install(t, target, fixtureAssets(t), "--harness", "agents,claude")
	if got := tree(t, target)[".zazzles/ephemeral/.gitignore"]; got != "*\n!.gitignore\n" {
		t.Fatalf("unexpected ephemeral ignore file %q", got)
	}
	contains(t, invoke(t, target, "", 0, "--verify"), "match .zazzles/ephemeral/.gitignore", "match .zazzles/runs/.gitignore")
	const primary = ".agents/skills/" + skill + "/"
	const pointer = ".claude/skills/" + skill + "/SKILL.md"
	put(t, target, ".zazzles/config.json", "{}\n")
	put(t, target, primary+"extra.md", "A local file.\n")
	out := invoke(t, target, "", 0, "--verify")
	contains(t, out, "match "+primary+"SKILL.md", "modified .zazzles/config.json", "unknown "+primary+"extra.md")
	if err := os.Remove(filepath.Join(target, pointer)); err != nil {
		t.Fatal(err)
	}
	put(t, target, primary+"more.md", "Edited.\n")
	out = invoke(t, target, "", 1, "--verify")
	contains(t, out, "modified "+primary+"more.md", "missing "+pointer)
}

func TestUninstall(t *testing.T) {
	target, assets := t.TempDir(), fixtureAssets(t)
	put(t, target, ".agents/pre-existing", "")
	install(t, target, assets, "--harness", "agents,claude")
	const edited = ".agents/skills/" + skill + "/more.md"
	put(t, target, edited, "Local.\n")
	put(t, target, ".zazzles/config.json", "{}\n")
	put(t, target, ".zazzles/runs/plan.md", "Plan.\n")
	put(t, target, ".zazzles/ephemeral/export.json", "{}\n")
	put(t, target, ".zazzles/specs/example.md", "Spec.\n")
	before := tree(t, target)
	contains(t, invoke(t, target, "", 0, "--uninstall", "--dry-run"), "remove .zazzles/manifest.json",
		"keep locally modified "+edited, "keep locally modified .zazzles/config.json")
	if !reflect.DeepEqual(before, tree(t, target)) {
		t.Fatal("uninstall dry run changed the target")
	}
	invoke(t, target, "", 0, "--uninstall", "--yes")
	after := tree(t, target)
	for path, contents := range after {
		if path == "./" || strings.HasPrefix(path, ".zazzles/runs/") ||
			strings.HasPrefix(path, ".zazzles/ephemeral/") || strings.HasPrefix(path, ".zazzles/specs/") {
			if before[path] != contents {
				t.Errorf("changed %s", path)
			}
			continue
		}
		switch path {
		case ".agents/", ".agents/pre-existing", ".agents/skills/", ".agents/skills/" + skill + "/",
			edited, ".zazzles/", ".zazzles/config.json":
		default:
			t.Errorf("unexpected retained path: %s", path)
		}
	}
	for _, path := range []string{edited, ".zazzles/config.json", ".agents/pre-existing",
		".zazzles/runs/.gitignore", ".zazzles/runs/plan.md", ".zazzles/ephemeral/.gitignore",
		".zazzles/ephemeral/export.json", ".zazzles/specs/example.md"} {
		if contents, ok := after[path]; !ok || contents != before[path] {
			t.Errorf("uninstall removed or changed %s", path)
		}
	}
}

func TestManifestPathScope(t *testing.T) {
	target := t.TempDir()
	install(t, target, fixtureAssets(t), "--harness", "agents")
	put(t, target, "AGENTS.md", "Keep these rules.\n")
	manifestPath := ".zazzles/manifest.json"
	altered := strings.Replace(tree(t, target)[manifestPath], ".agents/skills/"+skill+"/SKILL.md", "AGENTS.md", 1)
	put(t, target, manifestPath, altered)
	before := tree(t, target)
	contains(t, invoke(t, target, "", 1, "--uninstall", "--yes"), "Invalid installation manifest")
	if !reflect.DeepEqual(before, tree(t, target)) {
		t.Fatal("invalid manifest changed the target")
	}
}

func TestCaseOverlapRefusedBeforeWrite(t *testing.T) {
	target := t.TempDir()
	put(t, target, "casecheck", "")
	if _, err := os.Stat(filepath.Join(target, "CASECHECK")); os.IsNotExist(err) {
		t.Skip("temporary filesystem distinguishes path case")
	} else if err != nil {
		t.Fatal(err)
	}
	before := tree(t, target)
	contains(t, invoke(t, target, "", 1, "--from", fixtureAssets(t), "--harness", "agents", "--pointer-dir", ".AGENTS/skills", "--yes"),
		"Overlapping install paths")
	if !reflect.DeepEqual(before, tree(t, target)) {
		t.Fatal("overlapping install plan changed the target")
	}
}

func TestFailedWriteRollsBack(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX sh")
	}
	realMove, err := exec.LookPath("mv")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	put(t, bin, "mv", "#!/bin/sh\nfor last do :; done\n"+
		"case \"$last\" in ./.claude/skills/*/SKILL.md) exit 1 ;; esac\n"+
		"exec \"$ZAZZLES_TEST_REAL_MV\" \"$@\"\n")
	if err := os.Chmod(filepath.Join(bin, "mv"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZAZZLES_TEST_REAL_MV", realMove)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	target := t.TempDir()
	path := ".agents/skills/" + skill + "/SKILL.md"
	put(t, target, path, "Existing rules.\n")
	before := tree(t, target)
	invoke(t, target, "", 1, "--from", fixtureAssets(t), "--harness", "agents,claude", "--force", path, "--yes")
	if !reflect.DeepEqual(before, tree(t, target)) {
		t.Fatal("failed write did not restore the original tree")
	}
}

// archiveCopy mimics `git archive ... | tar -x`: the installer files and
// VERSION in a tree that is not a Git checkout.
func archiveCopy(t *testing.T) (script, agentDir string) {
	t.Helper()
	agentDir = filepath.Join(t.TempDir(), "agent")
	dir := filepath.Join(agentDir, "install")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	version, err := os.ReadFile("../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	put(t, agentDir, "VERSION", string(version))
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		content, err := os.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		put(t, dir, entry.Name(), string(content))
	}
	return filepath.Join(dir, "install.sh"), agentDir
}

func installFrom(t *testing.T, script, target, assets string, want int, args ...string) string {
	t.Helper()
	return invokeScript(t, script, target, "", want, append([]string{"--from", assets, "--yes"}, args...)...)
}

func TestSourceCommitFlag(t *testing.T) {
	script, _ := archiveCopy(t)
	target, assets := t.TempDir(), fixtureAssets(t)
	const commit = "0123456789abcdef0123456789abcdef01234567"
	out := installFrom(t, script, target, assets, 0, "--harness", "agents", "--source-commit", commit)
	contains(t, out, "write .zazzles/manifest.json")
	if got := readManifest(t, target).SourceCommit; got != commit {
		t.Fatalf("manifest source_commit %q, want %q", got, commit)
	}
	readme := tree(t, target)[".zazzles/README.md"]
	contains(t, readme, "source commit `"+commit+"`")
	contains(t, invokeScript(t, script, target, "", 0, "--verify"), "Installed: 0.2.0-dev from "+commit)

	// An update replaces the recorded commit.
	installFrom(t, script, target, assets, 0, "--detected", "--source-commit", "abcdef1")
	if got := readManifest(t, target).SourceCommit; got != "abcdef1" {
		t.Fatalf("update kept %q", got)
	}
	contains(t, tree(t, target)[".zazzles/README.md"], "source commit `abcdef1`")
	contains(t, invokeScript(t, script, target, "", 0, "--verify"), "Installed: 0.2.0-dev from abcdef1")
}

func TestSourceCommitRejected(t *testing.T) {
	script, _ := archiveCopy(t)
	for _, value := range []string{"abc123", "ABCDEF1", "0123456789abcdef0123456789abcdef012345678", "xyz1234", "abcdef1;touch pwned", "$(id)", "abcdef1 ", "-abcdef1"} {
		target := t.TempDir()
		before := tree(t, target)
		out := installFrom(t, script, target, fixtureAssets(t), 2, "--harness", "agents", "--source-commit", value)
		contains(t, out, "Invalid --source-commit")
		if after := tree(t, target); !reflect.DeepEqual(after, before) {
			t.Fatalf("%q wrote to the target: %v", value, after)
		}
	}
	installFrom(t, script, t.TempDir(), fixtureAssets(t), 2, "--harness", "agents", "--source-commit")
}

func TestSourceCommitFile(t *testing.T) {
	script, agentDir := archiveCopy(t)
	const fromFile = "fedcba9876543210fedcba9876543210fedcba98"
	put(t, agentDir, "SOURCE_COMMIT", fromFile+"\n")
	target, assets := t.TempDir(), fixtureAssets(t)
	installFrom(t, script, target, assets, 0, "--harness", "agents")
	if got := readManifest(t, target).SourceCommit; got != fromFile {
		t.Fatalf("file ignored: %q", got)
	}
	contains(t, tree(t, target)[".zazzles/README.md"], "source commit `"+fromFile+"`")

	installFrom(t, script, target, assets, 0, "--detected", "--source-commit", "1234567")
	if got := readManifest(t, target).SourceCommit; got != "1234567" {
		t.Fatalf("flag did not beat file: %q", got)
	}

	put(t, agentDir, "SOURCE_COMMIT", "not a commit\n")
	bad := t.TempDir()
	contains(t, installFrom(t, script, bad, assets, 1, "--harness", "agents"), "Invalid agent/SOURCE_COMMIT")
	if len(tree(t, bad)) != 1 {
		t.Fatalf("invalid file wrote to the target: %v", tree(t, bad))
	}

	if err := os.Remove(filepath.Join(agentDir, "SOURCE_COMMIT")); err != nil {
		t.Fatal(err)
	}
	unknown := t.TempDir()
	installFrom(t, script, unknown, assets, 0, "--harness", "agents")
	if got := readManifest(t, unknown).SourceCommit; got != "unknown" {
		t.Fatalf("want unknown, got %q", got)
	}
}

func TestReadmeOmitsEmptyLists(t *testing.T) {
	bare := t.TempDir()
	install(t, bare, fixtureAssets(t), "--harness", "agents", "--pointer-dir", "none")
	readme := tree(t, bare)[".zazzles/README.md"]
	contains(t, readme, "- Full skills in `.agents/skills`")
	for number, line := range strings.Split(readme, "\n") {
		if strings.HasPrefix(line, "- ") && strings.HasSuffix(line, ":") {
			t.Errorf("README.md:%d is an empty list line: %q", number+1, line)
		}
	}
	if strings.Contains(readme, "Pointer folders") || strings.Contains(readme, "Linked folders") {
		t.Errorf("empty lists were not omitted:\n%s", readme)
	}

	pointed := t.TempDir()
	install(t, pointed, fixtureAssets(t), "--harness", "agents", "--pointer-dir", ".claude/skills")
	contains(t, tree(t, pointed)[".zazzles/README.md"], "- Pointer folders: .claude/skills")
}

// With two visible skill folders the installer passes a newline-separated list to its rule-section
// check. BSD awk rejects that list in an -v assignment, which used to leave the list empty and mark
// a section naming only one folder as up to date.
func TestRuleSectionNamingOneOfTwoFoldersNeedsUpdate(t *testing.T) {
	target, assets := t.TempDir(), fixtureAssets(t)
	put(t, target, "AGENTS.md", "## Dependency remediation (Zazzles)\n\nZazzles skills are in `.agents/skills`.\n")
	out := install(t, target, assets, "--harness", "agents", "--pointer-dir", ".claude/skills")
	if strings.Contains(out, "awk:") {
		t.Errorf("awk reported an error:\n%s", out)
	}
	contains(t, out, "AGENTS.md — update")
	if strings.Contains(out, "AGENTS.md — done") {
		t.Errorf("a section missing .claude/skills was reported up to date:\n%s", out)
	}
}

// A skill script keeps its executable bit through the install, and verify still reports a match.
func TestInstallKeepsExecutableBit(t *testing.T) {
	target, assets := t.TempDir(), fixtureAssets(t)
	put(t, assets, "skills/"+skill+"/scripts/check.sh", "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(filepath.Join(assets, "skills", skill, "scripts/check.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	install(t, target, assets, "--harness", "agents,claude")
	mode := func(name string) os.FileMode {
		info, err := os.Stat(filepath.Join(target, ".agents/skills", skill, name))
		if err != nil {
			t.Fatal(err)
		}
		return info.Mode().Perm()
	}
	if mode("scripts/check.sh")&0o111 != 0o111 {
		t.Errorf("installed script mode = %v, want executable", mode("scripts/check.sh"))
	}
	if mode("more.md")&0o111 != 0 {
		t.Errorf("installed document mode = %v, want not executable", mode("more.md"))
	}
	contains(t, invoke(t, target, "", 0, "--verify"), "match .agents/skills/"+skill+"/scripts/check.sh")
	// An update over an installed script keeps the bit too.
	put(t, assets, "skills/"+skill+"/scripts/check.sh", "#!/bin/sh\nexit 0 # changed\n")
	if err := os.Chmod(filepath.Join(assets, "skills", skill, "scripts/check.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	install(t, target, assets, "--harness", "agents,claude")
	if mode("scripts/check.sh")&0o111 != 0o111 {
		t.Errorf("updated script mode = %v, want executable", mode("scripts/check.sh"))
	}
}
