package intake

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A local package whose dependencies its owner's lockfile records belongs to the owner's
// project, as Audit's discovery keeps it (Audit 23 amendment): Yarn 1 and Berry file: and
// portal: entries, and an npm v2 or v3 link target with a package entry of its own. A link:
// package, a directory with its own lockfile, a pnpm file: directory and a directory the
// lockfile does not record stay projects of their own, so a lockless one is still rejected.
func TestInventoryLocalPackages(t *testing.T) {
	deps := `{"name":"zz-local","dependencies":{"zz-leaf":"^1.0.0"}}`
	v1Lock := `# yarn lockfile v1


"zz-tool@file:./tools/zz-tool":
  version "1.0.0"
  dependencies:
    zz-leaf "^1.0.0"

zz-leaf@^1.0.0:
  version "1.0.3"
  resolved "https://registry.yarnpkg.com/zz-leaf/-/zz-leaf-1.0.3.tgz#4444444444444444444444444444444444444444"
`
	berryLock := func(protocol string) string {
		return `__metadata:
  version: 10
  cacheKey: 10c0

"zz-root@workspace:.":
  version: 0.0.0-use.local
  resolution: "zz-root@workspace:."
  dependencies:
    zz-tool: "` + protocol + `:./tools/zz-tool"
  languageName: unknown
  linkType: soft

"zz-tool@` + protocol + `:./tools/zz-tool::locator=zz-root%40workspace%3A.":
  version: 1.0.0
  resolution: "zz-tool@` + protocol + `:./tools/zz-tool::locator=zz-root%40workspace%3A."
  dependencies:
    zz-leaf: "npm:^1.0.0"
  languageName: node
  linkType: hard

"zz-leaf@npm:^1.0.0":
  version: 1.0.3
  resolution: "zz-leaf@npm:1.0.3"
  languageName: node
  linkType: hard
`
	}
	npmLock := `{"lockfileVersion":3,"packages":{
		"":{"name":"zz-root","devDependencies":{"zz-tool":"file:tools/zz-tool"}},
		"node_modules/zz-tool":{"resolved":"tools/zz-tool","link":true},
		"tools/zz-tool":{"name":"zz-tool","version":"1.0.0","dependencies":{"zz-leaf":"^1.0.0"}},
		"node_modules/zz-leaf":{"version":"1.0.0","resolved":"https://registry.npmjs.org/zz-leaf/-/zz-leaf-1.0.0.tgz"}}}`
	pnpmLock := "lockfileVersion: '9.0'\nimporters:\n  .:\n    devDependencies:\n      zz-tool:\n        specifier: file:./tools/zz-tool\n        version: file:tools/zz-tool\n"
	root := func(spec string) string {
		return `{"name":"zz-root","devDependencies":{"zz-tool":"` + spec + `"}}`
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string // project IDs; nil when inventory is rejected
		err   string
	}{
		{name: "yarn 1 file", files: map[string]string{
			"package.json": root("file:./tools/zz-tool"), "yarn.lock": v1Lock, "tools/zz-tool/package.json": deps,
		}, want: []string{"yarn:."}},
		{name: "yarn 1 file declared from a nested owner", files: map[string]string{
			"app/package.json": root("file:./tools/zz-tool"), "app/yarn.lock": v1Lock, "app/tools/zz-tool/package.json": deps,
		}, want: []string{"yarn:app"}},
		{name: "berry file", files: map[string]string{
			"package.json": root("file:./tools/zz-tool"), "yarn.lock": berryLock("file"), "tools/zz-tool/package.json": deps,
		}, want: []string{"yarn:."}},
		{name: "berry portal", files: map[string]string{
			"package.json": root("portal:./tools/zz-tool"), "yarn.lock": berryLock("portal"), "tools/zz-tool/package.json": deps,
		}, want: []string{"yarn:."}},
		{name: "npm v3 link target", files: map[string]string{
			"package.json": root("file:tools/zz-tool"), "package-lock.json": npmLock, "tools/zz-tool/package.json": deps,
		}, want: []string{"npm:."}},
		{name: "local package with its own lockfile", files: map[string]string{
			"package.json": root("file:./tools/zz-tool"), "yarn.lock": v1Lock,
			"tools/zz-tool/package.json": deps, "tools/zz-tool/yarn.lock": strings.Replace(v1Lock, `"zz-tool@file:./tools/zz-tool"`, `"zz-other@file:./zz-other"`, 1),
		}, want: []string{"yarn:.", "yarn:tools/zz-tool"}},
		{name: "berry link", files: map[string]string{
			"package.json": root("link:./tools/zz-tool"), "yarn.lock": berryLock("link"), "tools/zz-tool/package.json": deps,
		}, err: `project "tools/zz-tool" requires one supported lockfile; found []`},
		{name: "pnpm file", files: map[string]string{
			"package.json": root("file:./tools/zz-tool"), "pnpm-lock.yaml": pnpmLock, "tools/zz-tool/package.json": deps,
		}, err: `project "tools/zz-tool" requires one supported lockfile; found []`},
		{name: "directory the lockfile does not record", files: map[string]string{
			"package.json": root("file:./tools/zz-tool"), "yarn.lock": v1Lock,
			"tools/zz-tool/package.json": deps, "tools/zz-stray/package.json": deps,
		}, err: `project "tools/zz-stray" requires one supported lockfile; found []`},
		{name: "npm v1 records no locations", files: map[string]string{
			"package.json": root("file:tools/zz-tool"), "tools/zz-tool/package.json": deps,
			"package-lock.json": `{"lockfileVersion":1,"dependencies":{"zz-tool":{"version":"file:tools/zz-tool"}}}`,
		}, err: `project "tools/zz-tool" requires one supported lockfile; found []`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			for name, contents := range tc.files {
				file := filepath.Join(repo, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			fixtureGit(t, repo, "init", "-q")
			fixtureGit(t, repo, "add", ".")
			fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "local packages")
			_, projects, err := Inventory(repo, fixtureGit(t, repo, "rev-parse", "HEAD"))
			if tc.err != "" {
				if err == nil || err.Error() != tc.err {
					t.Fatalf("Inventory = %+v, %v, want %q", projects, err, tc.err)
				}
				return
			}
			var ids []string
			for _, p := range projects {
				ids = append(ids, p.ID)
				if !slices.Equal(p.Members, []string{"."}) {
					t.Errorf("%s members %v: a local package is no workspace member", p.ID, p.Members)
				}
			}
			if err != nil || !slices.Equal(ids, tc.want) {
				t.Fatalf("Inventory = %v, %v, want %v", ids, err, tc.want)
			}
		})
	}
}

// The repository root is visited first, so it claims a member or local package whose name
// sorts before "." bytewise, as Audit's discovery does.
func TestInventoryRootClaimsFirst(t *testing.T) {
	repo := t.TempDir()
	deps := `{"name":"zz-local","dependencies":{"zz-leaf":"^1.0.0"}}`
	for name, contents := range map[string]string{
		"package.json":         `{"name":"zz-root","workspaces":["-m"],"devDependencies":{"zz-group":"file:./(group)"}}`,
		"yarn.lock":            "# yarn lockfile v1\n\n\n\"zz-group@file:./(group)\":\n  version \"1.0.0\"\n",
		"-m/package.json":      deps,
		"(group)/package.json": deps,
	} {
		file := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fixtureGit(t, repo, "init", "-q")
	fixtureGit(t, repo, "add", ".")
	fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "root first")
	_, projects, err := Inventory(repo, fixtureGit(t, repo, "rev-parse", "HEAD"))
	if err != nil || len(projects) != 1 || projects[0].ID != "yarn:." || !slices.Equal(projects[0].Members, []string{".", "-m"}) {
		t.Fatalf("Inventory = %+v, %v, want one yarn project with members [. -m]", projects, err)
	}
}
