package run

import (
	"slices"
	"strings"
	"testing"
)

// A local package whose dependencies the owner's lockfile records is part of the owner's
// project, as a workspace member is: Yarn's file: and portal: entries (v1 from the declaring
// manifest, Berry from the entry's joined path) and npm's linked directories with a package
// entry of their own. A link: package, a directory the lockfile does not record, one only another
// declarer names, one that keeps its own lockfile and one behind an npm v1 lockfile stay
// projects of their own.
func TestDetectLocalPackages(t *testing.T) {
	root := t.TempDir()
	deps := `{"name":"zz-local","dependencies":{"zz-leaf":"^1.0.0"}}`
	v1Lock := libs(t, "v1-local/yarn.lock")
	npmLock := `{"lockfileVersion":3,"packages":{
		"":{"name":"npm","devDependencies":{"zz-tool":"file:tools/zz-tool"}},
		"node_modules/zz-tool":{"resolved":"tools/zz-tool","link":true},
		"tools/zz-tool":{"name":"zz-tool","version":"1.0.0","dependencies":{"zz-leaf":"^1.0.0"}},
		"node_modules/zz-leaf":{"version":"1.0.0","resolved":"https://registry.npmjs.org/zz-leaf/-/zz-leaf-1.0.0.tgz"}}}`
	writeTree(t, root, map[string]string{
		// Yarn 1, the root declaring both directories.
		"v1/package.json":                  libs(t, "v1-local/package.json"),
		"v1/yarn.lock":                     v1Lock,
		"v1/tools/zz-dev-dir/package.json": deps,
		"v1/libs/zz-file-dir/package.json": deps,
		"v1/libs/zz-link/package.json":     deps,
		"v1/libs/zz-stray/package.json":    deps,
		// Yarn 1, a member declaring the directory under its own; the root names neither.
		"v1ws/package.json":                             `{"name":"v1ws","workspaces":["packages/*"]}`,
		"v1ws/yarn.lock":                                v1Lock,
		"v1ws/packages/a/package.json":                  `{"name":"zz-a","dependencies":{"zz-file-dir":"file:./libs/zz-file-dir"}}`,
		"v1ws/packages/a/libs/zz-file-dir/package.json": deps,
		"v1ws/libs/zz-file-dir/package.json":            deps,
		// Yarn 1, the local directory keeps a lockfile of its own.
		"v1own/package.json":                  libs(t, "v1-local/package.json"),
		"v1own/yarn.lock":                     v1Lock,
		"v1own/tools/zz-dev-dir/package.json": deps,
		"v1own/tools/zz-dev-dir/yarn.lock":    string(yarnFixture(t, "v1-basic/yarn.lock")),
		// Berry: file:, a nested file: and portal: are covered, link: is not.
		"berry/package.json":                         libs(t, "berry-local/package.json"),
		"berry/yarn.lock":                            libs(t, "berry-local/yarn.lock"),
		"berry/tools/zz-dev-dir/package.json":        deps,
		"berry/libs/zz-file-dir/package.json":        deps,
		"berry/libs/zz-file-dir/nested/package.json": deps,
		"berry/libs/zz-portal/package.json":          deps,
		"berry/libs/zz-link/package.json":            deps,
		// npm v3 links the directory and records its package entry; v1 records no locations.
		"npm/package.json":                 `{"name":"npm","devDependencies":{"zz-tool":"file:tools/zz-tool"}}`,
		"npm/package-lock.json":            npmLock,
		"npm/tools/zz-tool/package.json":   deps,
		"npm/tools/zz-stray/package.json":  deps,
		"npmv1/package.json":               `{"name":"npmv1","devDependencies":{"zz-tool":"file:tools/zz-tool"}}`,
		"npmv1/package-lock.json":          `{"lockfileVersion":1,"dependencies":{"zz-tool":{"version":"file:tools/zz-tool"}}}`,
		"npmv1/tools/zz-tool/package.json": deps,
	})
	d := Detect(root, "")
	var keys []string
	for _, p := range d.Projects {
		keys = append(keys, p.Dir+":"+p.Ecosystem+":"+p.Status)
	}
	want := []string{
		"berry:yarn:", "berry/libs/zz-link:npm:no_lockfile",
		"npm:npm:", "npm/tools/zz-stray:npm:no_lockfile",
		"npmv1:npm:", "npmv1/tools/zz-tool:npm:no_lockfile",
		"v1:yarn:", "v1/libs/zz-link:npm:no_lockfile", "v1/libs/zz-stray:npm:no_lockfile",
		"v1own:yarn:", "v1own/tools/zz-dev-dir:yarn:",
		"v1ws:yarn:", "v1ws/libs/zz-file-dir:npm:no_lockfile",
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

// libs reads a fixture with its local directories moved from vendor/, which discovery skips, to
// libs/.
func libs(t *testing.T, name string) string {
	t.Helper()
	return strings.ReplaceAll(string(yarnFixture(t, name)), "vendor", "libs")
}
