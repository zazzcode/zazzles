// Package mavenprobe commits two Maven projects for tests: the probe, and one whose parents are no modules. Audit makes
// a run on each commit and saves it; the remediation Agent reads the saved run against the same commit. Only tests import it.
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

// Parents are the files of a project whose parents are no modules. The root takes its parent from
// parent/base.xml. The parent of app and lib is RemoteParent, which only the registry has: app looks
// for it at a place without a file, and lib at one with another project. A profile of the root lists the module dist, which has no file.
var Parents = map[string]string{
	"pom.xml": project(`<parent><groupId>g</groupId><artifactId>base</artifactId><version>1</version><relativePath>parent/base.xml</relativePath></parent>` +
		`<artifactId>root</artifactId><packaging>pom</packaging><modules><module>app</module><module>lib</module></modules><profiles><profile><id>release</id><modules><module>dist</module></modules></profile></profiles>`),
	"app/pom.xml": project(remote("../gone/pom.xml") + `<artifactId>app</artifactId>` +
		`<dependencies><dependency><groupId>org.yaml</groupId><artifactId>snakeyaml</artifactId><version>1.33</version></dependency></dependencies>`),
	"lib/pom.xml":      project(remote("../other/base.xml") + `<artifactId>lib</artifactId>`),
	"parent/base.xml":  project(`<groupId>g</groupId><artifactId>base</artifactId><version>1</version><packaging>pom</packaging>`),
	"other/base.xml":   project(`<groupId>g</groupId><artifactId>other</artifactId><version>1</version><packaging>pom</packaging>`),
	"osv-scanner.toml": "# no advisory is ignored\n",
}

// DistModule is a file for the module dist that brings in a package.
var DistModule = project(`<groupId>g</groupId><artifactId>dist</artifactId><version>1</version>` +
	`<dependencies><dependency><groupId>org.yaml</groupId><artifactId>snakeyaml</artifactId><version>1.30</version></dependency></dependencies>`)

// RemoteParent is the POM g:remote:1 of the registry.
var RemoteParent = project(`<groupId>g</groupId><artifactId>remote</artifactId><version>1</version><packaging>pom</packaging>`)

func project(body string) string {
	return "<project><modelVersion>4.0.0</modelVersion>" + body + "</project>\n"
}

func remote(place string) string {
	return `<parent><groupId>g</groupId><artifactId>remote</artifactId><version>1</version><relativePath>` + place + `</relativePath></parent>`
}

// ParentsRepository writes the files of Parents into a new directory and commits them.
func ParentsRepository(t testing.TB) (dir, revision string) {
	t.Helper()
	dir = t.TempDir()
	for name, text := range Parents {
		name = filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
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
