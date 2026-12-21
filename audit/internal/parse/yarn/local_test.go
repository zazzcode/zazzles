package yarn

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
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
