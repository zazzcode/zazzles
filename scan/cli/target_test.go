package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestInputDrift(t *testing.T) {
	root, git := targetTestRepository(t)
	baselineIndex := targetTestRead(t, filepath.Join(root, ".git", "index"))
	manifest := targetTestScan(t, root)
	if manifest.Profile != "coverage" || manifest.Target.Worktree != "clean" {
		t.Fatalf("tracked fixture: profile=%q worktree=%q, want coverage/clean", manifest.Profile, manifest.Target.Worktree)
	}
	if manifest.Target.Revision != targetTestGit(t, root, git, "rev-parse", "HEAD") ||
		manifest.Target.Tree != targetTestGit(t, root, git, "rev-parse", "HEAD^{tree}") {
		t.Fatal("manifest revision or tree differs from independently read fixture")
	}
	targetTestWrite(t, filepath.Join(root, "fixture.js"), "const fixture = 2;\n")
	manifest = targetTestScan(t, root)
	if manifest.Target.Worktree != "dirty" {
		t.Fatalf("same-length source change: worktree=%q, want dirty", manifest.Target.Worktree)
	}
	tracked := filepath.Join(root, "fixture.js")
	targetTestWrite(t, tracked, "const fixture = 1;\n")
	if err := os.Chmod(tracked, 0700); err != nil {
		t.Fatal(err)
	}
	if got := targetTestScan(t, root); got.Target.Worktree != "dirty" {
		t.Fatalf("tracked executable mode changed: worktree=%q, want dirty", got.Target.Worktree)
	}
	if err := os.Remove(tracked); err != nil {
		t.Fatal(err)
	}
	if got := targetTestScan(t, root); got.Target.Worktree != "dirty" {
		t.Fatalf("tracked file absent from observed listing: worktree=%q, want dirty", got.Target.Worktree)
	}
	targetTestWrite(t, tracked, "const fixture = 1;\n")
	targetTestWrite(t, filepath.Join(root, "untracked.js"), "const untracked = true;\n")
	manifest = targetTestScan(t, root)
	if manifest.Target.Worktree != "dirty" {
		t.Fatalf("untracked source: worktree=%q, want dirty", manifest.Target.Worktree)
	}
	if after := targetTestRead(t, filepath.Join(root, ".git", "index")); !bytes.Equal(after, baselineIndex) {
		t.Fatal("passive scan modified the index")
	}
}

func TestPassiveTargetObservation(t *testing.T) {
	t.Run("Git metadata without callbacks or includes", func(t *testing.T) {
		root, git := targetTestRepository(t)
		dir := filepath.Join(root, "nested")
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		targetTestWrite(t, filepath.Join(dir, "extra.js"), "const nested = true;\n")
		targetTestGit(t, root, git, "add", "nested/extra.js")
		if got := observeTarget(root); got.Worktree != "dirty" {
			t.Fatalf("staged path should be dirty, got %q ", got.Worktree)
		}
		targetTestGit(t, root, git, "commit", "--quiet", "-m", "Nested tracked fixture")
		want := targetTestGit(t, root, git, "rev-parse", "HEAD^{tree}")
		callback := filepath.Join(t.TempDir(), "monitor")
		canary := filepath.Join(t.TempDir(), "unexpected")
		targetTestWrite(t, callback, "#!/bin/sh\nprintf called > '"+canary+"'\n")
		if err := os.Chmod(callback, 0700); err != nil {
			t.Fatal(err)
		}
		targetTestGit(t, root, git, "config", "core.fsmonitor", callback)
		ignored := filepath.Join(t.TempDir(), "invalid-config")
		targetTestWrite(t, ignored, "[invalid header\n")
		targetTestGit(t, root, git, "config", "include.path", ignored)
		initialIndex := targetTestRead(t, filepath.Join(root, ".git", "index"))
		got := observeTarget(root)
		if got.Tree == nil || *got.Tree != want || got.index == nil || got.Worktree != "unknown" || len(got.Limits) != 0 {
			t.Fatalf("isolated metadata unavailable or overstated: tree=%t staged-state=%q limits=%v", got.Tree != nil, got.Worktree, got.Limits)
		}
		if _, err := os.Lstat(canary); !os.IsNotExist(err) {
			t.Fatal("worktree callback ran")
		}
		if !bytes.Equal(initialIndex, targetTestRead(t, filepath.Join(root, ".git", "index"))) {
			t.Fatal("passive observation modified the index")
		}
	})
	t.Run("changed HEAD", func(t *testing.T) {
		root, git := targetTestRepository(t)
		before := observeTarget(root)
		targetTestGit(t, root, git, "commit", "--quiet", "--allow-empty", "-m", "Synthetic later revision")
		after := observeTarget(root)
		got := finalizeTarget(before, after, nil, analysis.InputSet{}, "")
		if got.Worktree != "changed" || !slices.Contains(got.Limits, "git_target_changed") {
			t.Fatalf("moved HEAD lost: state=%q limits=%v", got.Worktree, got.Limits)
		}
	})
	t.Run("commit content must match its object name", func(t *testing.T) {
		root, git := targetTestRepository(t)
		revision := targetTestGit(t, root, git, "rev-parse", "HEAD")
		targetTestGit(t, root, git, "commit", "--quiet", "--allow-empty", "-m", "Second object with the same tree")
		second := targetTestGit(t, root, git, "rev-parse", "HEAD")
		objects := filepath.Join(root, ".git", "objects")
		targetTestWrite(t, filepath.Join(root, ".git", "HEAD"), revision+"\n")
		original := filepath.Join(objects, revision[:2], revision[2:])
		if err := os.Chmod(original, 0600); err != nil {
			t.Fatal(err)
		}
		targetTestWrite(t, original, string(targetTestRead(t, filepath.Join(objects, second[:2], second[2:]))))
		if got := observeTarget(root); got.Tree != nil || !slices.Contains(got.Limits, "git_observation_unavailable") {
			t.Fatal("object with a mismatched digest established a tree")
		}
	})
	t.Run("administrative checkout pointer", func(t *testing.T) {
		other, _ := targetTestRepository(t)
		root := t.TempDir()
		targetTestWrite(t, filepath.Join(root, ".git"), "gitdir: "+filepath.Join(other, ".git")+"\n")
		if got := observeTarget(root); got.Revision != nil || !slices.Contains(got.Limits, "git_observation_unavailable") {
			t.Fatal("linked Git directory established a revision")
		}
	})
	t.Run("scratch path inside target", func(t *testing.T) {
		root, _ := targetTestRepository(t)
		t.Setenv("TMPDIR", root)
		if got := observeTarget(root); !slices.Contains(got.Limits, "git_observation_unavailable") {
			t.Fatal("target inside scratch base was not held")
		}
		if paths, err := filepath.Glob(filepath.Join(root, "scan-git-*")); err != nil || len(paths) != 0 {
			t.Fatalf("unexpected scratch paths inside target: count=%d (%v)", len(paths), err)
		}
	})
}

func TestInputTargetPathAlias(t *testing.T) {
	root, _ := targetTestRepository(t)
	alias := filepath.Join(t.TempDir(), "linked-target")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	manifest := targetTestScan(t, alias)
	if manifest.Target.Worktree == "clean" || !slices.Contains(manifest.Limits, "input_path_alias_unverified") {
		t.Fatalf("target alias was overqualified: worktree=%q limits=%v", manifest.Target.Worktree, manifest.Limits)
	}
}

func TestPassiveTargetPhysicalContainment(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "Repo")
	for _, path := range []string{filepath.Join(root, "tmp"), filepath.Join(root, "bin"), filepath.Join(parent, "Repo-sibling")} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	gitPath := filepath.Join(root, "bin", "git")
	targetTestWrite(t, gitPath, "physical containment fixture")
	for _, tc := range []struct {
		name, path string
		blocked    bool
	}{
		{"root", root, true},
		{"child directory", filepath.Join(root, "tmp"), true},
		{"child file", gitPath, true},
		{"ancestor", parent, false},
		{"sibling", filepath.Join(parent, "Repo-sibling"), false},
		{"stat failure", filepath.Join(parent, "not-present"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := targetInside(root, tc.path); got != tc.blocked {
				t.Fatalf("physical containment=%t, want %t", got, tc.blocked)
			}
		})
	}
	t.Run("case aliases", func(t *testing.T) {
		alias := filepath.Join(parent, "repo")
		info, err := os.Stat(alias)
		if os.IsNotExist(err) {
			t.Skip("fixture volume is case-sensitive")
		}
		if err != nil {
			t.Fatal(err)
		}
		original, err := os.Stat(root)
		if err != nil || !os.SameFile(original, info) {
			t.Fatal("case-alias fixture has different physical identity")
		}
		for _, path := range []string{filepath.Join(alias, "tmp"), filepath.Join(alias, "bin", "git")} {
			resolved, err := filepath.EvalSymlinks(path)
			if err != nil {
				t.Fatal(err)
			}
			if !targetInside(root, resolved) {
				t.Fatal("case-aliased target ancestor escaped containment")
			}
		}
	})
}

func TestInputSkippedMembershipCannotBeClean(t *testing.T) {
	for _, tc := range []struct {
		path      string
		withChild bool
	}{
		{path: "node_modules", withChild: true},
		{path: "child/.git"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			root, _ := targetTestRepository(t)
			skipped := filepath.Join(root, filepath.FromSlash(tc.path))
			if err := os.MkdirAll(skipped, 0700); err != nil {
				t.Fatal(err)
			}
			if tc.withChild {
				targetTestWrite(t, filepath.Join(skipped, "extra.txt"), "unread acquisition canary")
			}
			manifest := targetTestScan(t, root)
			if manifest.Target.Worktree != "unknown" ||
				!slices.Contains(manifest.Limits, "worktree_unrecorded") ||
				!slices.Contains(manifest.Limits, "directory_inventory_unrecorded") {
				t.Fatalf("skipped membership overstated: worktree=%q limits=%v", manifest.Target.Worktree, manifest.Limits)
			}
			matches := 0
			for _, observation := range manifest.Target.Inputs {
				if strings.HasPrefix(observation.Path, tc.path+"/") {
					t.Fatal("scanner observed a child of the skipped directory")
				}
				if observation.Path == tc.path {
					if observation.State != "excluded" || targetValue(observation.Reason) != "skipped_directory" ||
						observation.SHA256 != nil || observation.Bytes != nil || observation.Children != nil {
						t.Fatal("skipped directory reported unobserved content")
					}
					matches++
				}
			}
			if matches != 1 {
				t.Fatalf("expected exactly one exclusion observation, got %d", matches)
			}
		})
	}
}

type targetTestManifest struct {
	Profile string   `json:"profile"`
	Limits  []string `json:"limits"`
	Target  struct {
		Revision string                      `json:"revision"`
		Tree     string                      `json:"tree"`
		Worktree string                      `json:"worktree"`
		Inputs   []analysis.InputObservation `json:"inputs"`
	} `json:"target"`
}

func targetTestScan(t *testing.T, root string) targetTestManifest {
	t.Helper()
	manifest, _ := targetTestScanBundle(t, root)
	return manifest
}

func targetTestScanBundle(t *testing.T, root string) (targetTestManifest, string) {
	t.Helper()
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--analyze", "--json", "--run-manifest", "--output-dir", out, root}, &stdout, &stderr); code != 0 {
		t.Fatalf("fixture scan exited %d: %s", code, stderr.String())
	}
	pattern := filepath.Join(out, "*", "run-*", "scan-run.json")
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) != 1 {
		t.Fatalf("expected one run manifest, got %d (%v)", len(files), err)
	}
	data := targetTestRead(t, files[0])
	var manifest targetTestManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest, filepath.Dir(files[0])
}

func targetTestRepository(t *testing.T) (root, git string) {
	t.Helper()
	return targetTestRepositoryFormat(t, "sha1")
}

func targetTestRepositoryFormat(t *testing.T, format string) (root, git string) {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	root, err = filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	initialize := exec.Command(git, "-C", root, "init", "--quiet", "--template=", "--object-format="+format)
	initialize.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + root, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_SYSTEM=" + os.DevNull, "GIT_CONFIG_GLOBAL=" + os.DevNull, "LC_ALL=C"}
	if err := initialize.Run(); err != nil {
		if format != "sha1" {
			t.Skipf("installed Git cannot create a %s repository: %v", format, err)
		}
		t.Fatal(err)
	}
	targetTestWrite(t, filepath.Join(root, "fixture.js"), "const fixture = 1;\n")
	targetTestGit(t, root, git, "add", "fixture.js")
	targetTestGit(t, root, git, "commit", "--quiet", "-m", "Synthetic observation fixture")
	return root, git
}

func targetTestGit(t *testing.T, root, git string, args ...string) string {
	t.Helper()
	args = append([]string{"-C", root, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command(git, args...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + root, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_SYSTEM=" + os.DevNull, "GIT_CONFIG_GLOBAL=" + os.DevNull, "LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("initialize or inspect synthetic Git fixture: %v", err)
	}
	return strings.TrimSpace(string(out))
}

func targetTestRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func targetTestWrite(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}
