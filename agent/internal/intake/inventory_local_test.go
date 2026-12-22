package intake

import (
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The local package fixtures: zz-root declares zz-tool at tools/zz-tool, which depends on
// zz-leaf from the registry.
const (
	localDeps   = `{"name":"zz-local","dependencies":{"zz-leaf":"^1.0.0"}}`
	localV1Lock = `# yarn lockfile v1


"zz-tool@file:./tools/zz-tool":
  version "1.0.0"
  dependencies:
    zz-leaf "^1.0.0"

zz-leaf@^1.0.0:
  version "1.0.3"
  resolved "https://registry.yarnpkg.com/zz-leaf/-/zz-leaf-1.0.3.tgz#4444444444444444444444444444444444444444"
`
	localNPMLock = `{"lockfileVersion":3,"packages":{
		"":{"name":"zz-root","devDependencies":{"zz-tool":"file:tools/zz-tool"}},
		"node_modules/zz-tool":{"resolved":"tools/zz-tool","link":true},
		"tools/zz-tool":{"name":"zz-tool","version":"1.0.0","dependencies":{"zz-leaf":"^1.0.0"}},
		"node_modules/zz-leaf":{"version":"1.0.0","resolved":"https://registry.npmjs.org/zz-leaf/-/zz-leaf-1.0.0.tgz"}}}`
)

func localRoot(spec string) string {
	return `{"name":"zz-root","devDependencies":{"zz-tool":"` + spec + `"}}`
}

func localBerryLock(protocol string) string {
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

// commitLocalTree writes the files into a new repository, commits them and returns the
// repository and the commit.
func commitLocalTree(t *testing.T, files map[string]string) (string, string) {
	t.Helper()
	repo := t.TempDir()
	for name, contents := range files {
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
	return repo, fixtureGit(t, repo, "rev-parse", "HEAD")
}

// A local package whose dependencies its owner's lockfile records belongs to the owner's
// project, as Audit's discovery keeps it (Audit 23 amendment): Yarn 1 and Berry file: and
// portal: entries, and an npm v2 or v3 link target with a package entry of its own. A workspace
// member that is also a link target stays a member. A link: package, a directory with its own
// lockfile, a pnpm file: directory and a directory the lockfile does not record stay projects
// of their own, so a lockless one is still rejected. A local package holding only
// npm-shrinkwrap.json is rejected too: the Agent counts that file as a lockfile and Audit does
// not, so Audit claims the directory and the Agent fails closed (known limit).
func TestInventoryLocalPackages(t *testing.T) {
	deps, v1Lock, berryLock, npmLock, root := localDeps, localV1Lock, localBerryLock, localNPMLock, localRoot
	pnpmLock := "lockfileVersion: '9.0'\nimporters:\n  .:\n    devDependencies:\n      zz-tool:\n        specifier: file:./tools/zz-tool\n        version: file:tools/zz-tool\n"
	for _, tc := range []struct {
		name    string
		files   map[string]string
		want    []string // project IDs; nil when inventory is rejected
		members []string // of the first project; [.] when nil
		err     string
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
		{name: "npm v2 link target", files: map[string]string{
			"package.json": root("file:tools/zz-tool"), "tools/zz-tool/package.json": deps,
			"package-lock.json": strings.Replace(npmLock, `"lockfileVersion":3,`, `"lockfileVersion":2,"dependencies":{},`, 1),
		}, want: []string{"npm:."}},
		{name: "npm member that is also a link target", files: map[string]string{
			"package.json":      `{"name":"zz-root","workspaces":["tools/*"],"devDependencies":{"zz-tool":"file:tools/zz-tool"}}`,
			"package-lock.json": npmLock, "tools/zz-tool/package.json": deps,
		}, want: []string{"npm:."}, members: []string{".", "tools/zz-tool"}},
		{name: "local package with only npm-shrinkwrap.json", files: map[string]string{
			"package.json": root("file:tools/zz-tool"), "package-lock.json": npmLock,
			"tools/zz-tool/package.json": deps, "tools/zz-tool/npm-shrinkwrap.json": `{"lockfileVersion":3,"packages":{"":{}}}`,
		}, err: `project "tools/zz-tool" requires one supported lockfile; found [npm-shrinkwrap.json]`},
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
			repo, revision := commitLocalTree(t, tc.files)
			_, projects, err := Inventory(repo, revision)
			if tc.err != "" {
				if err == nil || err.Error() != tc.err {
					t.Fatalf("Inventory = %+v, %v, want %q", projects, err, tc.err)
				}
				return
			}
			members := tc.members
			if members == nil {
				members = []string{"."}
			}
			var ids []string
			for i, p := range projects {
				ids = append(ids, p.ID)
				if i == 0 && !slices.Equal(p.Members, members) || i > 0 && !slices.Equal(p.Members, []string{"."}) {
					t.Errorf("%s members %v, want %v: a local package is no workspace member", p.ID, p.Members, members)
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
	repo, revision := commitLocalTree(t, map[string]string{
		"package.json":         `{"name":"zz-root","workspaces":["-m"],"devDependencies":{"zz-group":"file:./(group)"}}`,
		"yarn.lock":            "# yarn lockfile v1\n\n\n\"zz-group@file:./(group)\":\n  version \"1.0.0\"\n",
		"-m/package.json":      localDeps,
		"(group)/package.json": localDeps,
	})
	_, projects, err := Inventory(repo, revision)
	if err != nil || len(projects) != 1 || projects[0].ID != "yarn:." || !slices.Equal(projects[0].Members, []string{".", "-m"}) {
		t.Fatalf("Inventory = %+v, %v, want one yarn project with members [. -m]", projects, err)
	}
}

// A project that claims a local package binds with its owner's inputs: committedInputs pins the
// owner's files and verifySelectors reconciles the root's file: or portal: selector with the
// lockfile, so Bind accepts a capture of those roles. The local package's own package.json is
// neither pinned nor reconciled (known limit, Audit 23 amendment of 2026-12-22); this test
// fails when that changes, so the contract is updated with it.
func TestLocalPackageInputs(t *testing.T) {
	runtime := [][2]string{{".node-version", "runtime_pin"}, {".nvmrc", "runtime_pin"}}
	for _, tc := range []struct {
		name  string
		files map[string]string
		roles [][2]string
	}{
		{"npm v3 link target", map[string]string{
			"package.json": localRoot("file:tools/zz-tool"), "package-lock.json": localNPMLock, "tools/zz-tool/package.json": localDeps,
		}, append([][2]string{{"package.json", "root_manifest"}, {"package-lock.json", "lock"}, {".npmrc", "registry_policy"},
			{"npm-shrinkwrap.json", "lock"}}, runtime...)},
		{"berry portal", map[string]string{
			"package.json": localRoot("portal:./tools/zz-tool"), "yarn.lock": localBerryLock("portal"), "tools/zz-tool/package.json": localDeps,
		}, append([][2]string{{"package.json", "root_manifest"}, {"yarn.lock", "lock"}, {".npmrc", "registry_policy"},
			{".yarnrc.yml", "registry_policy"}, {".yarnrc", "registry_policy"}}, runtime...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, revision := commitLocalTree(t, tc.files)
			snapshot := newSnapshot(repo)
			tree, projects, err := snapshot.inventory(revision)
			if err != nil || len(projects) != 1 {
				t.Fatalf("inventory = %+v, %v, want one project", projects, err)
			}
			inputs, err := snapshot.committedInputs(projects[0])
			if err != nil {
				t.Fatalf("committedInputs: %v", err)
			}
			if _, pinned := inputs["tools/zz-tool/package.json"]; pinned || len(inputs) != len(tc.roles) {
				t.Errorf("inputs %v, want the owner's %d roles only", slices.Sorted(maps.Keys(inputs)), len(tc.roles))
			}
			f := bindingFixtureFor(revision, projects[0], tc.files)
			f.project["ecosystem"] = projects[0].Ecosystem
			f.inputs = nil
			for _, role := range tc.roles {
				state, size, sum := "absent", 0, ""
				if body, exists := tc.files[role[0]]; exists {
					state, size, sum = "present", len(body), digest([]byte(body))
				}
				f.inputs = append(f.inputs, map[string]any{"path": role[0], "role": role[1], "state": state, "size": size, "sha256": sum})
			}
			req := Request{Tree: tree, Revision: revision, Projects: projects, Bundles: f.save(t, t.TempDir())}
			if err := Bind(repo, req, revision); err != nil {
				t.Fatalf("Bind: %v", err)
			}
		})
	}
}

// zz-m, a member at pkgs/zz-m, declares its sibling file:../../-zz-sib; Berry joins it to -zz-sib
// in the lockfile's directory, a name that sorts before ".".
const localBerrySiblingLock = `__metadata:
  version: 10
  cacheKey: 10c0

"zz-root@workspace:.":
  version: 0.0.0-use.local
  resolution: "zz-root@workspace:."
  languageName: unknown
  linkType: soft

"zz-m@workspace:pkgs/zz-m":
  version: 0.0.0-use.local
  resolution: "zz-m@workspace:pkgs/zz-m"
  dependencies:
    zz-sib: "file:../../-zz-sib"
  languageName: unknown
  linkType: soft

"zz-sib@file:../../-zz-sib::locator=zz-m%40workspace%3Apkgs%2Fzz-m":
  version: 1.0.0
  resolution: "zz-sib@file:../../-zz-sib#../../-zz-sib::hash=abc123&locator=zz-m%40workspace%3Apkgs%2Fzz-m"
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

// The claim does not depend on which directory sorts first. Every local package nodelocal lists
// is inside its lockfile's directory, so it follows its owner in the visit: a non-root owner
// sorts before its descendants and the root is visited first. An owner b declaring file:../a, a
// directory that sorts before it, leaves its own directory, so no manager's path is followed and
// a stays a lockless project of its own, as Audit lists it. A Berry member's sibling inside the
// owner, even one that sorts before ".", is claimed from a nested owner and from the root.
func TestInventoryLocalPackageOrder(t *testing.T) {
	upV1 := "# yarn lockfile v1\n\n\n\"zz-tool@file:../a\":\n  version \"1.0.0\"\n  dependencies:\n    zz-leaf \"^1.0.0\"\n"
	upBerry := strings.NewReplacer("./tools/zz-tool", "../a").Replace(localBerryLock("file"))
	upNPM := `{"lockfileVersion":3,"packages":{"":{"name":"zz-root","devDependencies":{"zz-tool":"file:../a"}},` +
		`"node_modules/zz-tool":{"resolved":"../a","link":true},"../a":{"name":"zz-tool","version":"1.0.0"}}}`
	sibling := func(dir string) map[string]string {
		return map[string]string{
			path.Join(dir, "package.json"):           `{"name":"zz-root","private":true,"workspaces":["pkgs/*"]}`,
			path.Join(dir, "yarn.lock"):              localBerrySiblingLock,
			path.Join(dir, "pkgs/zz-m/package.json"): `{"name":"zz-m","dependencies":{"zz-sib":"file:../../-zz-sib"}}`,
			path.Join(dir, "-zz-sib/package.json"):   localDeps,
		}
	}
	notFollowed := `project "a" requires one supported lockfile; found []`
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string // the one project's ID; "" when inventory is rejected
		err   string
	}{
		{"yarn 1 owner b, package a", map[string]string{
			"b/package.json": localRoot("file:../a"), "b/yarn.lock": upV1, "a/package.json": localDeps}, "", notFollowed},
		{"berry owner b, package a", map[string]string{
			"b/package.json": localRoot("file:../a"), "b/yarn.lock": upBerry, "a/package.json": localDeps}, "", notFollowed},
		{"npm owner b, package a", map[string]string{
			"b/package.json": localRoot("file:../a"), "b/package-lock.json": upNPM, "a/package.json": localDeps}, "", notFollowed},
		{"berry member sibling from owner app", sibling("app"), "yarn:app", ""},
		{"berry member sibling from the root", sibling("."), "yarn:.", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, revision := commitLocalTree(t, tc.files)
			_, projects, err := Inventory(repo, revision)
			if tc.err != "" {
				if err == nil || err.Error() != tc.err {
					t.Fatalf("Inventory = %+v, %v, want %q", projects, err, tc.err)
				}
				return
			}
			if err != nil || len(projects) != 1 || projects[0].ID != tc.want || !slices.Equal(projects[0].Members, []string{".", "pkgs/zz-m"}) {
				t.Fatalf("Inventory = %+v, %v, want one project %s with members [. pkgs/zz-m]", projects, err, tc.want)
			}
		})
	}
}
