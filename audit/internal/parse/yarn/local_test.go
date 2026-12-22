package yarn

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// The edges both local fixtures share, from|name|range|kind|to|reason.
var localEdges = []string{
	"package.json|zz-dev-dir||dev|zz-dev-dir@file:tools/zz-dev-dir|",
	"package.json|zz-file-dir||prod|zz-file-dir@file:vendor/zz-file-dir|",
	"package.json|zz-file-tar||prod||unsupported_resolution",
	"package.json|zz-git||prod||unsupported_resolution",
	"package.json|zz-left|^1.0.0|prod|zz-left@1.0.0|",
	"package.json|zz-link||prod|zz-link@link:vendor/zz-link|",
	"package.json|zz-outside||prod||unsupported_resolution",
	"package.json|zz-url||prod||unsupported_resolution",
	"zz-dev-dir@file:tools/zz-dev-dir|zz-dev-only|^2.0.0|prod|zz-dev-only@2.0.0|",
	"zz-file-dir@file:vendor/zz-file-dir|zz-mid|^1.0.0|prod|zz-mid@1.1.0|",
	"zz-mid@1.1.0|zz-leaf|^1.0.0|prod|zz-leaf@1.0.3|",
}

var berryLocalEdges = []string{
	"package.json|zz-abs||prod||unsupported_resolution",
	"package.json|zz-exec||prod||unsupported_resolution",
	"package.json|zz-portal||prod|zz-portal@portal:vendor/zz-portal|",
	"zz-file-dir@file:vendor/zz-file-dir|zz-nested||prod|zz-nested@file:vendor/zz-file-dir/nested|",
	"zz-nested@file:vendor/zz-file-dir/nested|zz-nested-dep|^1.0.0|prod|zz-nested-dep@1.0.0|",
	"zz-portal@portal:vendor/zz-portal|zz-portal-dep|^3.0.0|prod|zz-portal-dep@3.0.1|",
}

// AC3, AC9: a followed local package is a node at name@protocol:path, not public, reached from
// its declarer by an edge with no range and reaching what its lockfile entry records; a link:
// package reaches nothing; git, URL and unread entries have no node and their edges are gaps.
func TestYarnLocalGraph(t *testing.T) {
	for _, test := range []struct {
		fixture string
		locals  map[string]string // location to version
		copies  []string
		edges   []string
	}{
		{"v1-local",
			map[string]string{"zz-dev-dir@file:tools/zz-dev-dir": "0.1.0", "zz-file-dir@file:vendor/zz-file-dir": "1.2.0", "zz-link@link:vendor/zz-link": ""},
			[]string{"zz-dev-only@2.0.0", "zz-git-dep@1.0.0", "zz-leaf@1.0.3", "zz-left@1.0.0", "zz-mid@1.1.0", "zz-tar-dep@1.0.0"},
			localEdges},
		{"berry-local",
			map[string]string{"zz-dev-dir@file:tools/zz-dev-dir": "0.1.0", "zz-file-dir@file:vendor/zz-file-dir": "1.2.0", "zz-link@link:vendor/zz-link": "",
				"zz-nested@file:vendor/zz-file-dir/nested": "1.0.0", "zz-portal@portal:vendor/zz-portal": ""},
			[]string{"zz-dev-only@2.0.0", "zz-git-dep@1.0.0", "zz-leaf@1.0.3", "zz-left@1.0.0", "zz-mid@1.1.0", "zz-nested-dep@1.0.0", "zz-portal-dep@3.0.1", "zz-tar-dep@1.0.0"},
			append(slices.Clone(localEdges), berryLocalEdges...)},
	} {
		t.Run(test.fixture, func(t *testing.T) {
			graph := copyGraph(t, test.fixture, "yarn.lock", []string{"."}, nil)
			want := append(slices.Clone(test.copies), slices.Collect(maps.Keys(test.locals))...)
			slices.Sort(want)
			if got := slices.Sorted(maps.Keys(graph.Nodes)); !slices.Equal(got, want) {
				t.Fatalf("nodes %q\nwant %q", got, want)
			}
			for location, version := range test.locals {
				n := graph.Nodes[location]
				if n.Location != location || n.Version != version || n.Public || n.InventoryOnly || n.Member != "" || !strings.HasPrefix(location, n.Name+"@") {
					t.Errorf("local node %+v", n)
				}
			}
			for _, location := range []string{"zz-git-dep@1.0.0", "zz-tar-dep@1.0.0"} {
				if n := graph.Nodes[location]; !n.InventoryOnly || n.Scope != "prod" {
					t.Errorf("%s is reached: %+v", location, n)
				}
			}
			want = slices.Sorted(slices.Values(test.edges))
			if got := edgeLines(graph); !slices.Equal(got, want) {
				t.Fatalf("edges\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// AC4, AC5: what a local package brings in takes its declarer's scope and a path through it;
// what only a git package brings in stays unreached; the limits count each kind apart.
func TestYarnLocalScope(t *testing.T) {
	type record struct {
		scope  string
		direct bool
		paths  []string
	}
	common := map[string]record{
		"zz-dev-only@2.0.0": {"dev", false, []string{".>zz-dev-dir>zz-dev-only"}},
		"zz-git-dep@1.0.0":  {"prod", false, []string{}},
		"zz-leaf@1.0.3":     {"prod", false, []string{".>zz-file-dir>zz-mid>zz-leaf"}},
		"zz-left@1.0.0":     {"prod", true, []string{".>zz-left"}},
		"zz-mid@1.1.0":      {"prod", false, []string{".>zz-file-dir>zz-mid"}},
		"zz-tar-dep@1.0.0":  {"prod", false, []string{}},
	}
	berry := maps.Clone(common)
	berry["zz-nested-dep@1.0.0"] = record{"prod", false, []string{".>zz-file-dir>zz-nested>zz-nested-dep"}}
	berry["zz-portal-dep@3.0.1"] = record{"prod", false, []string{".>zz-portal>zz-portal-dep"}}
	for _, test := range []struct {
		fixture string
		want    map[string]record
		unread  string
	}{
		{"v1-local", common, "2"},
		{"berry-local", berry, "4"},
	} {
		t.Run(test.fixture, func(t *testing.T) {
			lock, decl := load(t, test.fixture, "yarn.lock"), workspaceDeclarations(t, test.fixture, []string{"."}, nil)
			raw := output(t, load(t, test.fixture, "all.json"), nil, slices.Collect(maps.Keys(test.want)))
			libraries, limits, err := Libraries(raw, lock, decl, "all")
			if err != nil {
				t.Fatal(err)
			}
			wantLimits := []string{
				test.unread + " locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory",
				"2 locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production",
				"2 locked packages come from git or a URL; their own dependencies are not followed",
			}
			if slices.Sort(wantLimits); !slices.Equal(limits, wantLimits) {
				t.Fatalf("limits %q", limits)
			}
			if len(libraries) != len(test.want) {
				t.Fatalf("%d records, want %d", len(libraries), len(test.want))
			}
			for _, l := range libraries {
				w := test.want[l.Name+"@"+l.Version]
				if l.Scope != w.scope || l.Direct != w.direct || !slices.Equal(paths(l), w.paths) || l.DirectnessUnknown {
					t.Errorf("%s@%s: %s %v %q; want %s %v %q", l.Name, l.Version, l.Scope, l.Direct, paths(l), w.scope, w.direct, w.paths)
				}
			}
			// Production scope leaves out what only the local development root reaches.
			prod, _, err := Libraries(raw, lock, decl, "prod")
			if err != nil || slices.ContainsFunc(prod, func(l model.Library) bool { return l.Name == "zz-dev-only" }) || len(prod) != len(test.want)-1 {
				t.Fatalf("prod records %v %+v", err, prod)
			}
			// The inventory lists registry copies only: no local, git or URL package.
			rows, err := Inventory(lock, decl, "all")
			if err != nil || len(rows) != len(test.want) {
				t.Fatalf("inventory %v %+v", err, rows)
			}
		})
	}
}

// AC6 (parser side): each git and URL package once, with its origin, its commit when known and
// the scope of its declarers.
func TestYarnSources(t *testing.T) {
	for _, fixture := range []string{"v1-local", "berry-local"} {
		lock, decl := load(t, fixture, "yarn.lock"), workspaceDeclarations(t, fixture, []string{"."}, nil)
		got, err := Sources(lock, decl, "all")
		if err != nil {
			t.Fatal(err)
		}
		want := []Source{
			{Name: "zz-git", Version: "1.0.0", Scope: "prod", Origin: "git", Commit: "0123456789abcdef0123456789abcdef01234567"},
			{Name: "zz-url", Version: "1.0.0", Scope: "prod", Origin: "url"},
		}
		if fixture == "v1-local" {
			// Yarn 1 writes a tarball's SHA-1 as the fragment; it is kept for matching only.
			want[1].Commit = "8888888888888888888888888888888888888888"
		}
		// Each entry has its own identifier, a digest of its first lockfile key with no URL.
		for i := range got {
			if len(got[i].ID) != 16 || i > 0 && got[i].ID == got[i-1].ID || strings.Contains(got[i].ID, "example") {
				t.Errorf("%s: id %q", fixture, got[i].ID)
			}
			got[i].ID = ""
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: sources %+v", fixture, got)
		}
		if dev, err := Sources(lock, decl, "dev"); err != nil || len(dev) != 0 {
			t.Errorf("%s: dev sources %v %+v", fixture, err, dev)
		}
	}
}

// v1MemberLocals is the yarn.lock Yarn 1.22.22 wrote, offline and outside the repository, for
// the manifests of TestYarnV1MemberLocals, with the registry entries each local package records
// and the zz-alink and zz-tar entries added by hand, keyed by the same rewrite. Yarn rewrote each declared file: and link: path relative to the lockfile's
// folder, and the nested local package's own dependency relative to Yarn's cache copy of its
// parent.
const v1MemberLocals = `# THIS IS AN AUTOGENERATED FILE. DO NOT EDIT THIS FILE DIRECTLY.
# yarn lockfile v1


"zz-alink@link:./packages/a/alink":
  version "0.0.0"
  uid ""

"zz-a-dev@file:./packages/a/devtool":
  version "1.0.0"
  dependencies:
    zz-reg-dev "^1.0.0"

"zz-a-lib@file:./packages/a/libs/x", "zz-a-lib@file:packages/a/libs/x":
  version "1.0.0"
  dependencies:
    zz-reg-a "^1.0.0"

"zz-linked@link:shared-link":
  version "0.0.0"
  uid ""

"zz-nested@file:./tools/x/nested":
  version "1.0.0"
  dependencies:
    zz-reg-nested "^1.0.0"

"zz-out@file:../outside":
  version "1.0.0"
  dependencies:
    zz-reg-out "^1.0.0"

zz-reg-a@^1.0.0:
  version "1.0.0"
  resolved "https://registry.yarnpkg.com/zz-reg-a/-/zz-reg-a-1.0.0.tgz#1111111111111111111111111111111111111111"

zz-reg-dev@^1.0.0:
  version "1.0.0"
  resolved "https://registry.yarnpkg.com/zz-reg-dev/-/zz-reg-dev-1.0.0.tgz#2222222222222222222222222222222222222222"

zz-reg-nested@^1.0.0:
  version "1.0.0"
  resolved "https://registry.yarnpkg.com/zz-reg-nested/-/zz-reg-nested-1.0.0.tgz#3333333333333333333333333333333333333333"

zz-reg-out@^1.0.0:
  version "1.0.0"
  resolved "https://registry.yarnpkg.com/zz-reg-out/-/zz-reg-out-1.0.0.tgz#4444444444444444444444444444444444444444"

zz-reg-shared@^1.0.0:
  version "1.0.0"
  resolved "https://registry.yarnpkg.com/zz-reg-shared/-/zz-reg-shared-1.0.0.tgz#5555555555555555555555555555555555555555"

zz-reg-tools@^1.0.0:
  version "1.0.0"
  resolved "https://registry.yarnpkg.com/zz-reg-tools/-/zz-reg-tools-1.0.0.tgz#6666666666666666666666666666666666666666"

"zz-shared@file:packages/shared":
  version "1.0.0"
  dependencies:
    zz-reg-shared "^1.0.0"

"zz-tar@file:packages/x.tgz":
  version "1.0.0"
  resolved "file:packages/x.tgz#7777777777777777777777777777777777777777"

"zz-tools@file:./tools/x":
  version "1.0.0"
  dependencies:
    zz-nested "file:../cache/v6/npm-zz-tools-1.0.0-18e0ba5d-2821-4138-9fcf-e644a2a02a90-1797914917951/node_modules/zz-tools/nested"
    zz-reg-tools "^1.0.0"
`

// Yarn 1 forms each local package's lockfile key from the declaring manifest's directory, so a
// member's file: and link: declarations, a root path with a trailing slash and a nested local
// package's dependency reach their local nodes, and what those bring in takes the declarer's
// members and scope: development when declared in devDependencies (Audit 23 D-3, D-6).
func TestYarnV1MemberLocals(t *testing.T) {
	manifests := map[string]string{
		".":          `{"name":"zz-root","private":true,"workspaces":["packages/a","packages/b"],"dependencies":{"zz-tools":"file:./tools/x/"}}`,
		"packages/a": `{"name":"zz-a","version":"1.0.0","dependencies":{"zz-a-lib":"file:./libs/x","zz-shared":"file:../shared","zz-linked":"link:../../shared-link","zz-out":"file:../../../outside","zz-tar":"file:../x.tgz","zz-alink":"link:./alink"},"devDependencies":{"zz-a-dev":"file:./devtool"}}`,
		"packages/b": `{"name":"zz-b","version":"1.0.0","dependencies":{"zz-a-lib":"file:../a/libs/x"}}`,
	}
	var d yarnlock.Declarations
	for _, dir := range []string{".", "packages/a", "packages/b"} {
		m, err := yarnlock.ReadMember(dir, []byte(manifests[dir]), keep)
		if err != nil {
			t.Fatal(err)
		}
		d.Members = append(d.Members, m)
	}
	d.RegistryPublic = true
	decl, err := d.Encode()
	if err != nil {
		t.Fatal(err)
	}
	// Every local range is saved as the digest of the manifest's text.
	if !bytes.Contains(decl, []byte(yarnlock.RangeDigest("zz-a-lib", "file:./libs/x"))) || bytes.Contains(decl, []byte("file:")) {
		t.Fatalf("saved declarations %s", decl)
	}
	lock := []byte(v1MemberLocals)
	graph, err := CopyGraph(lock, decl)
	if err != nil {
		t.Fatal(err)
	}
	edges := edgeLines(graph)
	for _, want := range []string{
		"package.json|zz-tools||prod|zz-tools@file:tools/x|",
		"packages/a/package.json|zz-a-dev||dev|zz-a-dev@file:packages/a/devtool|",
		"packages/a/package.json|zz-alink||prod|zz-alink@link:packages/a/alink|",
		"packages/a/package.json|zz-a-lib||prod|zz-a-lib@file:packages/a/libs/x|",
		"packages/a/package.json|zz-linked||prod|zz-linked@link:shared-link|",
		"packages/a/package.json|zz-out||prod||unsupported_resolution",
		"packages/a/package.json|zz-shared||prod|zz-shared@file:packages/shared|",
		"packages/a/package.json|zz-tar||prod||unsupported_resolution",
		"packages/b/package.json|zz-a-lib||prod|zz-a-lib@file:packages/a/libs/x|",
		"zz-tools@file:tools/x|zz-nested||prod|zz-nested@file:tools/x/nested|",
	} {
		if !slices.Contains(edges, want) {
			t.Errorf("no edge %s in\n%s", want, strings.Join(edges, "\n"))
		}
	}
	copies := []string{"zz-reg-a@1.0.0", "zz-reg-dev@1.0.0", "zz-reg-nested@1.0.0", "zz-reg-out@1.0.0", "zz-reg-shared@1.0.0", "zz-reg-tools@1.0.0"}
	var rows []any
	for _, c := range copies {
		name, version, _ := strings.Cut(c, "@")
		rows = append(rows, map[string]any{"package": map[string]any{"name": name, "version": version, "ecosystem": "npm"}})
	}
	raw, err := json.Marshal(map[string]any{"results": []any{map[string]any{"source": map[string]any{"path": "yarn.lock", "type": "lockfile"}, "packages": rows}}})
	if err != nil {
		t.Fatal(err)
	}
	libraries, limits, err := Libraries(output(t, raw, nil, []string{"*"}), lock, decl, "all")
	if err != nil {
		t.Fatal(err)
	}
	wantLimits := []string{
		"1 locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production",
		"2 locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory",
	}
	if !slices.Equal(limits, wantLimits) {
		t.Errorf("limits %q", limits)
	}
	want := map[string]struct {
		scope string
		paths []string
	}{
		"zz-reg-a":      {"prod", []string{"packages/a>zz-a-lib>zz-reg-a", "packages/b>zz-a-lib>zz-reg-a"}},
		"zz-reg-dev":    {"dev", []string{"packages/a>zz-a-dev>zz-reg-dev"}},
		"zz-reg-nested": {"prod", []string{".>zz-tools>zz-nested>zz-reg-nested"}},
		"zz-reg-out":    {"prod", []string{}},
		"zz-reg-shared": {"prod", []string{"packages/a>zz-shared>zz-reg-shared"}},
		"zz-reg-tools":  {"prod", []string{".>zz-tools>zz-reg-tools"}},
	}
	if len(libraries) != len(want) {
		t.Fatalf("%d records, want %d", len(libraries), len(want))
	}
	for _, l := range libraries {
		w := want[l.Name]
		if l.Scope != w.scope || l.Direct || !slices.Equal(paths(l), w.paths) {
			t.Errorf("%s: %s %v %q; want %s %q", l.Name, l.Scope, l.Direct, paths(l), w.scope, w.paths)
		}
	}
	a := assess(t, graph, libraries, "all")
	for location, members := range map[string][]string{
		"zz-reg-a@1.0.0":   {"packages/a:prod", "packages/b:prod"},
		"zz-reg-dev@1.0.0": {"packages/a:dev"},
	} {
		var got []string
		for _, m := range copyAt(t, a, location).Members {
			got = append(got, m.Dir+":"+m.Scope)
		}
		if !slices.Equal(got, members) {
			t.Errorf("%s members %q, want %q", location, got, members)
		}
	}
}
