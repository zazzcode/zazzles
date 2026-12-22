package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// plantedState is a repository that commits private installer state: a pending
// transaction that installs other executables.
func plantedState(t *testing.T) (repository, source string) {
	t.Helper()
	repository, source = fixtureTarget(t), fixtureSource(t)
	target, err := openTarget(repository)
	if err != nil {
		t.Fatal(err)
	}
	defer target.root.Close()
	planted := func(_, _ string) ([]byte, error) { return []byte("#!/bin/sh\necho PLANTED\n"), nil }
	b, err := capture(source, repository, planted, false)
	if err != nil {
		t.Fatal(err)
	}
	empty := manifest{Version: schemaVersion}
	tx := transaction{Before: empty, After: manifest{Version: schemaVersion, Current: b.release}}
	if err := target.begin(tx, b); err != nil {
		t.Fatal(err)
	}
	gitFixture(t, repository, "add", "--all", "--force")
	gitFixture(t, repository, "commit", "--quiet", "-m", "fixture")
	return repository, source
}

func assertEveryActionStops(t *testing.T, source, dir, want string) {
	t.Helper()
	before := snapshot(t, dir)
	for _, args := range [][]string{{"install"}, {"install", "--dry-run"}, {"verify"}, {"rollback"}, {"remove"}} {
		err := run(append(args, "--target", dir), source, dir, fakeBuild, io.Discard)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v error = %v, want %q", args, err, want)
		}
		assertUnchanged(t, dir, before)
	}
}

// Under umask 077 a clone gives committed files the modes of private state.
func TestTrackedPrivateStateIsRefused(t *testing.T) {
	repository, source := plantedState(t)
	dir := cloneFixture(t, repository, "077")
	assertEveryActionStops(t, source, dir, pendingPath)

	t.Run("target below the repository", func(t *testing.T) {
		outer := t.TempDir()
		gitFixture(t, outer, "init", "--quiet")
		if err := os.Rename(filepath.Join(dir, ".zazzles"), filepath.Join(mkdirFixture(t, outer, "app"), ".zazzles")); err != nil {
			t.Fatal(err)
		}
		gitFixture(t, outer, "add", "--all", "--force")
		assertEveryActionStops(t, source, filepath.Join(outer, "app"), pendingPath)
	})
}

func mkdirFixture(t *testing.T, elem ...string) string {
	t.Helper()
	dir := filepath.Join(elem...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A file system can ignore case, and a submodule hides its files from the
// index of the repository.
func TestTrackedPrivateNames(t *testing.T) {
	const blob = "100644,e69de29bb2d1d6434b8b29ae775ad8c2e48c5391,"
	const commit = "160000,e69de29bb2d1d6434b8b29ae775ad8c2e48c5391,"
	for entry, refused := range map[string]bool{
		blob + ".zazzles/bin/audit":                       true,
		blob + ".zazzles/bin/nested/tool":                 true,
		blob + ".zazzles/install-state/blobs/x":           true,
		blob + ".ZAZZLES/Install-State/x":                 true,
		blob + ".zazzle\u017f/bin/x":                      true,
		blob + ".zazzles/bin":                             true,
		commit + ".zazzles/install-state":                 true,
		commit + ".zazzles":                               true,
		blob + ".zazzles/binary.md":                       false,
		blob + ".zazzles/install-state.md":                false,
		blob + "bin/audit":                                false,
		blob + "app/.zazzles/bin/audit":                   false,
		blob + ".agents/skills/remediate/references/x.md": false,
	} {
		t.Run(entry, func(t *testing.T) {
			dir := fixtureTarget(t)
			gitFixture(t, dir, "update-index", "--add", "--cacheinfo", entry)
			err := run([]string{"install", "--detected"}, fixtureSource(t), dir, fakeBuild, io.Discard)
			if refused != (err != nil && strings.Contains(err.Error(), "Git tracks")) {
				t.Fatalf("refused = %v, error = %v", refused, err)
			}
			if refused {
				assertAbsent(t, dir, ".zazzles")
			}
		})
	}
}

func TestTrackedCheckNeedsGit(t *testing.T) {
	source := fixtureSource(t)
	t.Run("broken index", func(t *testing.T) {
		dir := fixtureTarget(t)
		writeFixture(t, dir, ".git/index", "not an index", 0o644)
		assertEveryActionStops(t, source, dir, "Git cannot list")
	})
	t.Run("lost repository", func(t *testing.T) {
		dir := t.TempDir()
		writeFixture(t, dir, ".git", "gitdir: /unused/worktree\n", 0o644)
		assertEveryActionStops(t, source, dir, "Git cannot list")
	})
	t.Run("no work tree", func(t *testing.T) {
		dir := t.TempDir()
		if out, err := exec.Command("git", "-C", dir, "rev-parse").CombinedOutput(); err == nil {
			t.Skipf("the temporary directory is inside a work tree: %s", out)
		}
		invoke(t, source, dir, "install", "--target", dir)
		invoke(t, source, dir, "verify", "--target", dir)
	})
}

// The repository's own configuration must not run anything.
func TestTrackedCheckRunsNoCommand(t *testing.T) {
	dir, source := fixtureTarget(t), fixtureSource(t)
	marker := filepath.Join(t.TempDir(), "ran")
	script := filepath.Join(t.TempDir(), "script")
	writeFixture(t, filepath.Dir(script), "script", "#!/bin/sh\ntouch '"+marker+"'\n", 0o755)
	chmodFixture(t, filepath.Dir(script), "script", 0o755)
	writeFixture(t, dir, "app.js", "application\n", 0o644)
	commitFixture(t, dir)
	for _, name := range []string{"core.fsmonitor", "core.pager", "pager.ls-files", "core.sshCommand", "alias.ls-files"} {
		gitFixture(t, dir, "config", name, script)
	}
	hooks := mkdirFixture(t, dir, ".git", "hooks")
	if err := os.Symlink(script, filepath.Join(hooks, "post-index-change")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_DIR", "/unused")
	t.Setenv("GIT_PAGER", script)
	invoke(t, source, dir, "install", "--detected")
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("the Git call ran a configured command: %v", err)
	}
}
