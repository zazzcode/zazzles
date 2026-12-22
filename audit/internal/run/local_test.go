package run

import (
	"path"
	"slices"
	"strings"
	"testing"
)

// A local package whose dependencies the owner's lockfile records is part of the owner's
// project, as a workspace member is: Yarn's file: and portal: entries at the path the lockfile
// records from its own directory (Yarn 1 writes every manifest's path that way, Berry joins it to
// the declarer's) and npm's linked directories with a package entry of their own. A link:
// package, a tarball, a path that leaves the owner, a directory the lockfile does not record,
// one that keeps its own lockfile, one behind an npm v1 lockfile and one whose owner is not
// audited stay projects of their own.
func TestDetectLocalPackages(t *testing.T) {
	root := t.TempDir()
	deps := `{"name":"zz-local","dependencies":{"zz-leaf":"^1.0.0"}}`
	v1Lock := libs(t, "v1-local/yarn.lock")
	// Yarn 1 writes a member's file:./libs/zz-file-dir from the lockfile's directory.
	v1wsLock := strings.ReplaceAll(v1Lock, `"zz-file-dir@file:./libs/zz-file-dir"`,
		`"zz-file-dir@file:./packages/a/libs/zz-file-dir"`)
	// Yarn 1 writes file:./tools/x/ as ./tools/x, and the nested ./nested of tools/x as
	// ./tools/x/nested, in the key and in the dependencies of the entry that declares it.
	v1SlashLock := `# yarn lockfile v1


"zz-x-nested@file:./tools/x/nested":
  version "1.0.0"
  dependencies:
    zz-leaf "^1.0.0"

"zz-x@file:./tools/x":
  version "1.0.0"
  dependencies:
    zz-x-nested "file:./tools/x/nested"

zz-leaf@^1.0.0:
  version "1.0.3"
  resolved "https://registry.yarnpkg.com/zz-leaf/-/zz-leaf-1.0.3.tgz#4444444444444444444444444444444444444444"
`
	npmLock := `{"lockfileVersion":3,"packages":{
		"":{"name":"npm","devDependencies":{"zz-tool":"file:tools/zz-tool","zz-outside":"file:../zz-outside"}},
		"node_modules/zz-tool":{"resolved":"tools/zz-tool","link":true},
		"tools/zz-tool":{"name":"zz-tool","version":"1.0.0","dependencies":{"zz-leaf":"^1.0.0"}},
		"node_modules/zz-outside":{"resolved":"../zz-outside","link":true},
		"../zz-outside":{"name":"zz-outside","version":"1.0.0"},
		"node_modules/zz-leaf":{"version":"1.0.0","resolved":"https://registry.npmjs.org/zz-leaf/-/zz-leaf-1.0.0.tgz"}}}`
	writeTree(t, root, map[string]string{
		// Yarn 1, the root declaring the directories. The tarball's name is a directory here,
		// and zz-outside is file:../zz-outside, so either would be hidden if followed.
		"v1/package.json":                            libs(t, "v1-local/package.json"),
		"v1/yarn.lock":                               v1Lock,
		"v1/tools/zz-dev-dir/package.json":           deps,
		"v1/libs/zz-file-dir/package.json":           deps,
		"v1/libs/zz-file-tar-1.0.0.tgz/package.json": deps,
		"v1/libs/zz-link/package.json":               deps,
		"v1/libs/zz-stray/package.json":              deps,
		"zz-outside/package.json":                    deps,
		"v1slash/package.json":                       `{"name":"v1slash","devDependencies":{"zz-x":"file:./tools/x/"}}`,
		"v1slash/yarn.lock":                          v1SlashLock,
		"v1slash/tools/x/package.json":               `{"name":"zz-x","dependencies":{"zz-x-nested":"file:./nested"}}`,
		"v1slash/tools/x/nested/package.json":        deps,
		"v1slash/nested/package.json":                deps,
		// Yarn 1, a member declaring the directory under its own; the root names neither.
		"v1ws/package.json":                             `{"name":"v1ws","workspaces":["packages/*"]}`,
		"v1ws/yarn.lock":                                v1wsLock,
		"v1ws/packages/a/package.json":                  `{"name":"zz-a","dependencies":{"zz-file-dir":"file:./libs/zz-file-dir"}}`,
		"v1ws/packages/a/libs/zz-file-dir/package.json": deps,
		"v1ws/libs/zz-file-dir/package.json":            deps,
		// Yarn 1, the local directory keeps a lockfile of its own.
		"v1own/package.json":                  libs(t, "v1-local/package.json"),
		"v1own/yarn.lock":                     v1Lock,
		"v1own/tools/zz-dev-dir/package.json": deps,
		"v1own/tools/zz-dev-dir/yarn.lock":    string(yarnFixture(t, "v1-basic/yarn.lock")),
		// Owners that are not audited: workspace patterns discovery cannot match, and competing
		// lockfiles. Their local packages stay projects.
		"v1fail/package.json":            `{"name":"v1fail","workspaces":["packages/{a,b}"],"devDependencies":{"zz-x":"file:./tools/x/"}}`,
		"v1fail/yarn.lock":               v1SlashLock,
		"v1fail/tools/x/package.json":    deps,
		"v1compete/package.json":         `{"name":"v1compete","devDependencies":{"zz-x":"file:./tools/x/"}}`,
		"v1compete/yarn.lock":            v1SlashLock,
		"v1compete/package-lock.json":    `{"lockfileVersion":3,"packages":{}}`,
		"v1compete/tools/x/package.json": deps,
		// Berry: file:, a nested file: and portal: are covered, link:, a tarball and a portal that
		// leaves the owner are not.
		"berry/package.json":                            libs(t, "berry-local/package.json"),
		"berry/yarn.lock":                               libs(t, "berry-local/yarn.lock"),
		"berry/tools/zz-dev-dir/package.json":           deps,
		"berry/libs/zz-file-dir/package.json":           deps,
		"berry/libs/zz-file-dir/nested/package.json":    deps,
		"berry/libs/zz-file-tar-1.0.0.tgz/package.json": deps,
		"berry/libs/zz-portal/package.json":             deps,
		"berry/libs/zz-link/package.json":               deps,
		// npm v3 links the directory and records its package entry; v1 records no locations.
		"npm/package.json":                `{"name":"npm","devDependencies":{"zz-tool":"file:tools/zz-tool","zz-outside":"file:../zz-outside"}}`,
		"npm/package-lock.json":           npmLock,
		"npm/tools/zz-tool/package.json":  deps,
		"npm/tools/zz-stray/package.json": deps,
		// npm-shrinkwrap.json is no lockfile to discovery, so the directory is claimed; the Agent's
		// inventory counts it and refuses the directory (known limit, Audit 23 amendment).
		"npmshrink/package.json":                      `{"name":"npmshrink","devDependencies":{"zz-tool":"file:tools/zz-tool"}}`,
		"npmshrink/package-lock.json":                 npmLock,
		"npmshrink/tools/zz-tool/package.json":        deps,
		"npmshrink/tools/zz-tool/npm-shrinkwrap.json": `{"lockfileVersion":3,"packages":{"":{}}}`,
		"npmv1/package.json":                          `{"name":"npmv1","devDependencies":{"zz-tool":"file:tools/zz-tool"}}`,
		"npmv1/package-lock.json":                     `{"lockfileVersion":1,"dependencies":{"zz-tool":{"version":"file:tools/zz-tool"}}}`,
		"npmv1/tools/zz-tool/package.json":            deps,
	})
	d := Detect(root, "")
	var keys []string
	for _, p := range d.Projects {
		keys = append(keys, p.Dir+":"+p.Ecosystem+":"+p.Status)
	}
	want := []string{
		"berry:yarn:", "berry/libs/zz-file-tar-1.0.0.tgz:npm:no_lockfile", "berry/libs/zz-link:npm:no_lockfile",
		"npm:npm:", "npm/tools/zz-stray:npm:no_lockfile", "npmshrink:npm:",
		"npmv1:npm:", "npmv1/tools/zz-tool:npm:no_lockfile",
		"v1:yarn:", "v1/libs/zz-file-tar-1.0.0.tgz:npm:no_lockfile", "v1/libs/zz-link:npm:no_lockfile",
		"v1/libs/zz-stray:npm:no_lockfile",
		"v1compete:npm:failed", "v1compete/tools/x:npm:no_lockfile",
		"v1fail:yarn:failed", "v1fail/tools/x:npm:no_lockfile",
		"v1own:yarn:", "v1own/tools/zz-dev-dir:yarn:",
		"v1slash:yarn:", "v1slash/nested:npm:no_lockfile",
		"v1ws:yarn:", "v1ws/libs/zz-file-dir:npm:no_lockfile",
		"zz-outside:npm:no_lockfile",
	}
	if !slices.Equal(keys, want) {
		t.Fatalf("projects\n%v\nwant\n%v", keys, want)
	}
	for _, p := range d.Projects {
		if p.Dir == "v1ws" && !slices.Equal(p.Workspaces, []string{".", "packages/a"}) {
			t.Errorf("v1ws members %v: a local package is no workspace member", p.Workspaces)
		}
	}
	if len(d.MemberLocks) != 0 {
		t.Errorf("member locks %+v: a local package's own lockfile is its own project", d.MemberLocks)
	}
}

// The scan root is visited first, so it claims a member or local package whose name sorts
// before "." bytewise, such as "-m" or "(group)".
func TestDetectRootClaimsFirst(t *testing.T) {
	root := t.TempDir()
	deps := `{"name":"zz-local","dependencies":{"zz-leaf":"^1.0.0"}}`
	writeTree(t, root, map[string]string{
		"package.json": `{"name":"zz-root","workspaces":["-m"],"devDependencies":{"zz-group":"file:./(group)"}}`,
		"yarn.lock": `# yarn lockfile v1


"zz-group@file:./(group)":
  version "1.0.0"
`,
		"-m/package.json":      deps,
		"(group)/package.json": deps,
	})
	d := Detect(root, "")
	var keys []string
	for _, p := range d.Projects {
		keys = append(keys, p.Dir+":"+p.Ecosystem+":"+p.Status)
	}
	if want := []string{".:yarn:"}; !slices.Equal(keys, want) {
		t.Fatalf("projects %v, want %v", keys, want)
	}
	if got := d.Projects[0].Workspaces; !slices.Equal(got, []string{".", "-m"}) {
		t.Errorf("members %v, want [. -m]", got)
	}
}

// libs reads a fixture with its local directories moved from vendor/, which discovery skips, to
// libs/.
func libs(t *testing.T, name string) string {
	t.Helper()
	return strings.ReplaceAll(string(yarnFixture(t, name)), "vendor", "libs")
}

// The claim does not depend on which directory sorts first. Every local package nodelocal lists
// is inside its lockfile's directory, so it follows its owner in the visit: a non-root owner
// sorts before its descendants and the root is visited first. An owner b declaring file:../a, a
// directory that sorts before it, leaves its own directory, so no manager's path is followed and
// a stays a project of its own, as the Agent's inventory lists it. A Berry member's sibling
// inside the owner, even one that sorts before ".", is claimed from a nested owner and from the
// root.
func TestDetectLocalPackageOrder(t *testing.T) {
	deps := `{"name":"zz-local","dependencies":{"zz-leaf":"^1.0.0"}}`
	owner := `{"name":"zz-root","devDependencies":{"zz-tool":"file:../a"}}`
	upV1 := "# yarn lockfile v1\n\n\n\"zz-tool@file:../a\":\n  version \"1.0.0\"\n"
	upBerry := `__metadata:
  version: 10
  cacheKey: 10c0

"zz-root@workspace:.":
  version: 0.0.0-use.local
  resolution: "zz-root@workspace:."
  dependencies:
    zz-tool: "file:../a"
  languageName: unknown
  linkType: soft

"zz-tool@file:../a::locator=zz-root%40workspace%3A.":
  version: 1.0.0
  resolution: "zz-tool@file:../a#../a::hash=abc123&locator=zz-root%40workspace%3A."
  languageName: node
  linkType: hard
`
	upNPM := `{"lockfileVersion":3,"packages":{"":{"name":"zz-root","devDependencies":{"zz-tool":"file:../a"}},` +
		`"node_modules/zz-tool":{"resolved":"../a","link":true},"../a":{"name":"zz-tool","version":"1.0.0"}}}`
	// zz-m, a member at pkgs/zz-m, declares its sibling file:../../-zz-sib; Berry joins it to
	// -zz-sib in the lockfile's directory, a name that sorts before ".".
	siblingLock := `__metadata:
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
  languageName: node
  linkType: hard
`
	sibling := func(dir string) map[string]string {
		return map[string]string{
			path.Join(dir, "package.json"):           `{"name":"zz-root","private":true,"workspaces":["pkgs/*"]}`,
			path.Join(dir, "yarn.lock"):              siblingLock,
			path.Join(dir, "pkgs/zz-m/package.json"): `{"name":"zz-m","dependencies":{"zz-sib":"file:../../-zz-sib"}}`,
			path.Join(dir, "-zz-sib/package.json"):   deps,
		}
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"yarn 1 owner b, package a", map[string]string{"b/package.json": owner, "b/yarn.lock": upV1, "a/package.json": deps},
			[]string{"a:npm:no_lockfile", "b:yarn:"}},
		{"berry owner b, package a", map[string]string{"b/package.json": owner, "b/yarn.lock": upBerry, "a/package.json": deps},
			[]string{"a:npm:no_lockfile", "b:yarn:"}},
		{"npm owner b, package a", map[string]string{"b/package.json": owner, "b/package-lock.json": upNPM, "a/package.json": deps},
			[]string{"a:npm:no_lockfile", "b:npm:"}},
		{"berry member sibling from owner app", sibling("app"), []string{"app:yarn:"}},
		{"berry member sibling from the root", sibling("."), []string{".:yarn:"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, tc.files)
			var keys []string
			for _, p := range Detect(root, "").Projects {
				keys = append(keys, p.Dir+":"+p.Ecosystem+":"+p.Status)
			}
			if !slices.Equal(keys, tc.want) {
				t.Fatalf("projects %v, want %v", keys, tc.want)
			}
		})
	}
}
