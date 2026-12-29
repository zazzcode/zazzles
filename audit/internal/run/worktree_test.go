package run

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// checkoutVars is the environment that Worktree gets in these tests.
var checkoutVars = sysenv.Of([]string{"PATH=/usr/bin:/bin"})

// gitIn runs Git in dir without the configuration of the computer.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("/usr/bin/git", args...)
	cmd.Dir = dir
	cmd.Env = []string{
		"PATH=/usr/bin:/bin", "HOME=" + dir, "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ALLOW_PROTOCOL=file",
		"GIT_AUTHOR_NAME=Probe", "GIT_AUTHOR_EMAIL=probe@example.invalid", "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME=Probe", "GIT_COMMITTER_EMAIL=probe@example.invalid", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// checkout makes a repository with one commit: a manifest, a lockfile in a folder and an ignore file.
func checkout(t *testing.T, dir string, init ...string) string {
	t.Helper()
	writeFile(t, filepath.Join(dir, "app", "package.json"), "{\"name\": \"probe\"}\n")
	writeFile(t, filepath.Join(dir, "app", "package-lock.json"), "{\"lock\": 1}\n")
	writeFile(t, filepath.Join(dir, ".gitignore"), "ignored/\n")
	gitIn(t, dir, append([]string{"init", "-q"}, init...)...)
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "probe")
	return dir
}

// scratchDir is a temporary folder with its real path, as the target of a run has.
func scratchDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestWorktreeState(t *testing.T) {
	lock := "app/package-lock.json"
	touch := func(t *testing.T, name string) {
		t.Helper()
		if err := os.Chtimes(name, time.Now(), time.Now().Add(-time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	remove := func(t *testing.T, name string) {
		t.Helper()
		if err := os.RemoveAll(name); err != nil {
			t.Fatal(err)
		}
	}
	// submodule adds a repository as a submodule and commits it.
	submodule := func(t *testing.T, dir string) {
		t.Helper()
		gitIn(t, dir, "submodule", "--quiet", "add", checkout(t, scratchDir(t)), "part")
		gitIn(t, dir, "commit", "-q", "-m", "part")
	}
	// marked gives a file a mark of the index and changes the file.
	marked := func(t *testing.T, dir, mark string) string {
		t.Helper()
		gitIn(t, dir, "update-index", mark, lock)
		writeFile(t, filepath.Join(dir, lock), "{}\n")
		return dir
	}
	// sparse leaves the folder docs and the files at the top in the checkout, without the lockfile.
	sparse := func(t *testing.T, dir string) string {
		t.Helper()
		writeFile(t, filepath.Join(dir, "docs", "a.txt"), "1\n")
		gitIn(t, dir, "add", "-A")
		gitIn(t, dir, "commit", "-q", "-m", "docs")
		gitIn(t, dir, "sparse-checkout", "set", "docs")
		return dir
	}
	for _, tc := range []struct {
		name, want string
		init       []string
		// change works on the clean checkout and can name another target.
		change func(t *testing.T, dir string) string
		files  []string
		out    string
	}{
		{name: "clean", want: model.WorktreeClean},
		{name: "touched", want: model.WorktreeClean, change: func(t *testing.T, dir string) string {
			touch(t, filepath.Join(dir, lock))
			return dir
		}},
		{name: "changed", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "app", "package.json"), "{}\n")
			return dir
		}},
		{name: "changed in the second of the index, same size", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			name := filepath.Join(dir, "app", "package.json")
			for range 20 {
				start := time.Now().Unix()
				writeFile(t, name, "{\"name\": \"probe\"}\n")
				gitIn(t, dir, "add", "-A")
				writeFile(t, name, "{\"name\": \"other\"}\n")
				if time.Now().Unix() == start {
					// A copy of the index that got a time of its own would now be newer than the change.
					time.Sleep(time.Until(time.Unix(start+1, 0)))
					return dir
				}
			}
			t.Fatal("never two writes and the index in one second")
			return dir
		}},
		{name: "staged", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "app", "package.json"), "{}\n")
			gitIn(t, dir, "add", "-A")
			return dir
		}},
		{name: "deleted", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			remove(t, filepath.Join(dir, "app", "package.json"))
			return dir
		}},
		{name: "new file", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "notes.txt"), "new\n")
			return dir
		}},
		{name: "new lockfile", want: model.WorktreeDirty, files: []string{lock, "tool/package-lock.json"}, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "tool", "package-lock.json"), "{}\n")
			return dir
		}},
		{name: "ignored lockfile", want: model.WorktreeDirty, files: []string{lock, "ignored/package-lock.json"}, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "ignored", "package-lock.json"), "{}\n")
			return dir
		}},
		{name: "ignored requirements file", want: model.WorktreeDirty, files: []string{"ignored/requirements.txt"}, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "ignored", "requirements.txt"), "a==1\n")
			return dir
		}},
		{name: "another ignored file", want: model.WorktreeClean, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "ignored", "cache"), "x\n")
			return dir
		}},
		{name: "ignored by the exclude list of the checkout", want: model.WorktreeClean, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), "notes.txt\n")
			writeFile(t, filepath.Join(dir, "notes.txt"), "mine\n")
			return dir
		}},
		{name: "the output folder", want: model.WorktreeClean, out: "reports/[1]*", change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "reports", "[1]*", "report.html"), "old\n")
			return dir
		}},
		{name: "a file beside the output folder", want: model.WorktreeDirty, out: "reports/[1]*", change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "reports", "[1]*", "report.html"), "old\n")
			writeFile(t, filepath.Join(dir, "reports", "notes.txt"), "new\n")
			return dir
		}},
		{name: "objects with SHA-256", want: model.WorktreeClean, init: []string{"--object-format=sha256"}},
		{name: "changed, objects with SHA-256", want: model.WorktreeDirty, init: []string{"--object-format=sha256"}, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, lock), "{}\n")
			return dir
		}},
		{name: "shallow clone", want: model.WorktreeClean, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, lock), "{\"lock\": 2}\n")
			gitIn(t, dir, "commit", "-q", "-a", "-m", "second")
			clone := filepath.Join(scratchDir(t), "clone")
			gitIn(t, dir, "clone", "-q", "--depth=1", "file://"+dir, clone)
			if count := gitIn(t, clone, "rev-list", "--count", "HEAD"); count != "1" {
				t.Fatalf("the clone has %s commits", count)
			}
			return clone
		}},
		{name: "linked worktree", want: model.WorktreeClean, change: func(t *testing.T, dir string) string {
			linked := filepath.Join(scratchDir(t), "linked")
			gitIn(t, dir, "worktree", "add", "-q", linked)
			return linked
		}},
		{name: "changed linked worktree", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			linked := filepath.Join(scratchDir(t), "linked")
			gitIn(t, dir, "worktree", "add", "-q", linked)
			writeFile(t, filepath.Join(linked, lock), "{}\n")
			return linked
		}},
		{name: "other line ends", want: model.WorktreeClean, change: func(t *testing.T, dir string) string {
			gitIn(t, dir, "config", "core.autocrlf", "true")
			remove(t, filepath.Join(dir, lock))
			gitIn(t, dir, "checkout", "-q", "--", ".")
			if data, err := os.ReadFile(filepath.Join(dir, lock)); err != nil || !strings.HasSuffix(string(data), "\r\n") {
				t.Fatalf("the checkout has no CRLF: %q, %v", data, err)
			}
			touch(t, filepath.Join(dir, lock))
			return dir
		}},
		{name: "only the executable bit", want: model.WorktreeClean, change: func(t *testing.T, dir string) string {
			if err := os.Chmod(filepath.Join(dir, lock), 0o755); err != nil {
				t.Fatal(err)
			}
			return dir
		}},
		// Git does not look at a marked file, so no change of it is known.
		{name: "marked with --skip-worktree", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			return marked(t, dir, "--skip-worktree")
		}},
		{name: "marked with --assume-unchanged", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			return marked(t, dir, "--assume-unchanged")
		}},
		{name: "marked with both", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			return marked(t, marked(t, dir, "--skip-worktree"), "--assume-unchanged")
		}},
		{name: "a marked file and another change", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "app", "package.json"), "{}\n")
			return marked(t, dir, "--skip-worktree")
		}},
		{name: "a marked file and an ignored lockfile", want: model.WorktreeDirty, files: []string{"ignored/package-lock.json"}, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, "ignored", "package-lock.json"), "{}\n")
			return marked(t, dir, "--skip-worktree")
		}},
		{name: "sparse checkout", want: model.WorktreeUnknown, change: sparse},
		{name: "sparse checkout with a changed lockfile outside it", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			sparse(t, dir)
			writeFile(t, filepath.Join(dir, lock), "{}\n")
			return dir
		}},
		{name: "changed sparse checkout", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			sparse(t, dir)
			writeFile(t, filepath.Join(dir, "docs", "a.txt"), "2\n")
			return dir
		}},
		{name: "sparse checkout with a sparse index", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			sparse(t, dir)
			gitIn(t, dir, "sparse-checkout", "set", "--sparse-index", "docs")
			writeFile(t, filepath.Join(dir, lock), "{}\n")
			return dir
		}},
		{name: "merge with a conflict", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			for _, side := range []string{"ours", "theirs"} {
				gitIn(t, dir, "checkout", "-q", "-B", side, headOf(t, dir))
				writeFile(t, filepath.Join(dir, lock), side+"\n")
				gitIn(t, dir, "commit", "-q", "-a", "-m", side)
			}
			gitIn(t, dir, "rm", "-q", "--cached", lock)
			gitIn(t, dir, "read-tree", "-i", "-m", "ours~1", "ours", "theirs")
			gitIn(t, dir, "ls-files", "--error-unmatch", "--unmerged", lock)
			return dir
		}},
		{name: "submodule", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			submodule(t, dir)
			return dir
		}},
		{name: "changed submodule", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			submodule(t, dir)
			writeFile(t, filepath.Join(dir, "part", lock), "{}\n")
			return dir
		}},
		{name: "submodule and another change", want: model.WorktreeDirty, change: func(t *testing.T, dir string) string {
			submodule(t, dir)
			writeFile(t, filepath.Join(dir, lock), "{}\n")
			return dir
		}},
		{name: ".gitmodules without a repository inside", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, ".gitmodules"), "")
			gitIn(t, dir, "add", "-A")
			gitIn(t, dir, "commit", "-q", "-m", "no part")
			return dir
		}},
		{name: "repository inside without .gitmodules", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			checkout(t, filepath.Join(dir, "part"))
			gitIn(t, dir, "-c", "advice.addEmbeddedRepo=false", "add", "part")
			gitIn(t, dir, "commit", "-q", "-m", "part")
			writeFile(t, filepath.Join(dir, "part", lock), "{}\n")
			return dir
		}},
		{name: "no Git folder", want: model.WorktreeNoGit, change: func(t *testing.T, dir string) string {
			remove(t, filepath.Join(dir, ".git"))
			return dir
		}},
		{name: "Git folder only above", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			return filepath.Join(dir, "app")
		}},
		{name: "no commit yet", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			remove(t, filepath.Join(dir, ".git"))
			gitIn(t, dir, "init", "-q")
			return dir
		}},
		{name: "index that Git cannot read", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			writeFile(t, filepath.Join(dir, ".git", "index"), "no index")
			return dir
		}},
		{name: "missing objects", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			remove(t, filepath.Join(dir, ".git", "objects"))
			return dir
		}},
		{name: "folder that cannot be read", want: model.WorktreeUnknown, change: func(t *testing.T, dir string) string {
			if os.Getuid() == 0 {
				t.Skip("root reads every folder")
			}
			locked := filepath.Join(dir, "locked")
			if err := os.Mkdir(locked, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(locked, 0o700) })
			return dir
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := checkout(t, scratchDir(t), tc.init...)
			if tc.change != nil {
				dir = tc.change(t, dir)
			}
			files := tc.files
			if files == nil {
				files = []string{lock}
			}
			out := filepath.Join(scratchDir(t), "out")
			if tc.out != "" {
				out = filepath.Join(dir, filepath.FromSlash(tc.out))
			}
			if got := Worktree(t.Context(), checkoutVars, dir, out, headOf(t, dir), files); got != tc.want {
				t.Errorf("state %q, want %q", got, tc.want)
			}
		})
	}

	// slow is a folder with a git that does not end in time.
	slow := scratchDir(t)
	if err := os.WriteFile(filepath.Join(slow, "git"), []byte("#!/bin/sh\nexec sleep 60\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := checkout(t, scratchDir(t))
	inside := filepath.Join(dir, "ignored")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inside, "git"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, path string }{
		{"no Git program", scratchDir(t)}, {"Git program only inside the target", inside}, {"time is over", slow + ":/bin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
			defer cancel()
			if got := Worktree(ctx, sysenv.Of([]string{"PATH=" + tc.path}), dir, slow, headOf(t, dir), nil); got != model.WorktreeUnknown {
				t.Errorf("state %q, want %q", got, model.WorktreeUnknown)
			}
		})
	}
}

// headOf returns the commit of a checkout, or nothing without a commit or a Git folder.
func headOf(t *testing.T, dir string) string {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(dir, ".git")); err != nil {
		return ""
	}
	cmd := exec.Command("/usr/bin/git", "rev-parse", "--verify", "--quiet", "HEAD")
	cmd.Dir = dir
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

// TestWorktreeRunsNothingOfTheTarget gives a checkout every kind of program that git status can
// start from its configuration, checks that a plain git status starts them, and that Worktree does not.
func TestWorktreeRunsNothingOfTheTarget(t *testing.T) {
	temporary := scratchDir(t)
	t.Setenv("TMPDIR", temporary)
	dir, marks := checkout(t, scratchDir(t)), scratchDir(t)
	program := func(name, body string) string {
		path := filepath.Join(marks, name+".sh")
		if err := os.WriteFile(path, []byte("#!/bin/sh\necho ran >> '"+filepath.Join(marks, name)+"'\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	hooks := filepath.Join(marks, "hooks")
	writeFile(t, filepath.Join(dir, ".gitattributes"), "*.json filter=probe diff=probe\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "attributes")
	hook := program("hook", "")
	for _, folder := range []string{hooks, filepath.Join(dir, ".git", "hooks")} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(folder, "post-index-change")
		os.Remove(path)
		if err := os.Symlink(hook, path); err != nil {
			t.Fatal(err)
		}
	}
	configure := func(where string) {
		for name, value := range map[string]string{
			"filter.probe.clean": program("filter", "cat"), "filter.probe.required": "true",
			"core.fsmonitor": program("monitor", "exit 1"), "core.hooksPath": hooks,
			"diff.probe.textconv": program("textconv", "cat"), "diff.external": program("external", ""),
		} {
			gitIn(t, where, "config", name, value)
		}
	}
	// A repository inside the checkout has a configuration too.
	part := checkout(t, filepath.Join(dir, "part"))
	gitIn(t, dir, "-c", "advice.addEmbeddedRepo=false", "add", "part")
	gitIn(t, dir, "commit", "-q", "-m", "part")
	configure(part)
	configure(dir)
	ran := func() (names []string) {
		for _, name := range []string{"filter", "monitor", "hook", "textconv", "external"} {
			if os.Remove(filepath.Join(marks, name)) == nil {
				names = append(names, name)
			}
		}
		return names
	}
	stale := func() {
		for _, name := range []string{"package.json", "package-lock.json"} {
			for _, where := range []string{dir, part} {
				if err := os.Chtimes(filepath.Join(where, "app", name), time.Now(), time.Now().Add(-time.Hour)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}

	stale()
	ran()
	gitIn(t, dir, "status", "--porcelain")
	if got := fmt.Sprint(ran()); got != "[filter monitor hook]" {
		t.Fatalf("a plain git status ran %s, so this test does not show that Worktree is safe", got)
	}

	// An index entry with another time makes Git read the file, which is when a filter runs.
	for _, name := range []string{"package.json", "package-lock.json"} {
		if err := os.Chtimes(filepath.Join(dir, "app", name), time.Now(), time.Now().Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	before := treeState(t, dir)
	revision := headOf(t, dir)
	// Variables of the caller reach Git as little as the configuration does.
	vars := sysenv.Of([]string{
		"PATH=/usr/bin:/bin", "GIT_DIR=" + filepath.Join(dir, ".git"), "GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=core.fsmonitor", "GIT_CONFIG_VALUE_0=" + filepath.Join(marks, "monitor.sh"),
	})
	if got := Worktree(t.Context(), vars, dir, marks, revision, []string{"app/package-lock.json"}); got != model.WorktreeUnknown {
		t.Errorf("state %q, want %q for a clean checkout with a repository inside", got, model.WorktreeUnknown)
	}
	writeFile(t, filepath.Join(part, "app", "package.json"), "{}\n")
	delete(before, "part/app/package.json")
	if got := Worktree(t.Context(), vars, dir, marks, revision, []string{"app/package-lock.json"}); got != model.WorktreeUnknown {
		t.Errorf("state %q, want %q for a change in the repository inside", got, model.WorktreeUnknown)
	}
	if names := ran(); len(names) > 0 {
		t.Errorf("Worktree ran %v of the target", names)
	}
	after := treeState(t, dir)
	delete(after, "part/app/package.json")
	for name, state := range after {
		if before[name] != state {
			t.Errorf("%s was %q and is %q", name, before[name], state)
		}
	}
	if len(before) != len(after) {
		t.Errorf("the checkout had %d entries and has %d", len(before), len(after))
	}
	if left, err := os.ReadDir(temporary); err != nil || len(left) > 0 {
		t.Errorf("left in the temporary folder: %v, %v", left, err)
	}
}

// treeState returns the mode, the time and the digest of everything in dir, its Git folder included.
func treeState(t *testing.T, dir string) map[string]string {
	t.Helper()
	state := map[string]string{}
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		text := fmt.Sprint(info.Mode(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			text += fmt.Sprintf(" %x", sha256.Sum256(data))
		}
		relative, err := filepath.Rel(dir, name)
		state[filepath.ToSlash(relative)] = text
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return state
}
