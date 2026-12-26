// Package mavenprobe commits the Maven probe project for tests. Audit makes a run on that commit and
// saves it; the remediation Agent reads the saved run against the same commit. Only tests import it.
package mavenprobe

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Files are the project's files: a root and the modules app and lib.
var Files = []string{"pom.xml", "app/pom.xml", "lib/pom.xml"}

// Repository copies the project into a new directory named probe and commits it. The revision is the
// same on every computer.
func Repository(t testing.TB) (dir, revision string) {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("the source directory is unknown")
	}
	project := filepath.Join(filepath.Dir(here), "../../audit/internal/parse/maven/testdata/probe/project")
	dir = filepath.Join(t.TempDir(), "probe")
	if err := os.CopyFS(dir, os.DirFS(project)); err != nil {
		t.Fatal(err)
	}
	return dir, Commit(t, dir)
}

// Commit records every file of dir with a fixed author, committer, date and message, and no
// configuration of the computer, and returns the revision.
func Commit(t testing.TB, dir string) string {
	t.Helper()
	git := func(args ...string) string {
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = dir
		cmd.Env = []string{
			"PATH=/usr/bin:/bin", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_DEFAULT_HASH=sha1",
			"GIT_AUTHOR_NAME=Maven Probe", "GIT_AUTHOR_EMAIL=probe@example.invalid", "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z",
			"GIT_COMMITTER_NAME=Maven Probe", "GIT_COMMITTER_EMAIL=probe@example.invalid", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "Maven probe")
	return git("rev-parse", "HEAD")
}
