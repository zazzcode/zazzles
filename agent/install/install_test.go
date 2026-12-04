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
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX sh")
	}
	cmd := exec.Command("sh", append([]string{"install.sh", "--target", target}, args...)...)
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

func TestManifest(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "project with spaces")
	if err := os.Mkdir(target, 0755); err != nil {
		t.Fatal(err)
	}
	install(t, target, fixtureAssets(t), "--harness", "agents,claude")
	got := readManifest(t, target)
	if got.Schema != "zazzles.agent.manifest/v1" || got.Version != "0.1.0-dev" ||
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
