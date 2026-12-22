package yarn

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// v1ParentPathAmbiguous is what Yarn 1.22.22 added to the v1-parent-path lockfile when a third
// member, apps/x/c, also declares zz-shared as file:../shared, beside its own zz-shared and
// zz-util: two local entries of each name, so the cache path either zz-shared records for zz-util
// names none Audit can tell apart.
const v1ParentPathAmbiguous = `
"zz-shared@file:apps/x/shared":
  version "2.0.0"
  dependencies:
    zz-reg-shared "^1.0.0"
    zz-util "file:../cache/v6/npm-zz-shared-2.0.0-af489728-9e53-41af-95fa-de2ecc9f3854-1797943972040/node_modules/util"

"zz-util@file:apps/x/util":
  version "2.0.0"
  dependencies:
    zz-reg-util "^1.0.0"
`

// The registry copies of v1-parent-path, each given one advisory.
var v1ParentPathVulnerable = []string{"zz-reg-out@1.0.0", "zz-reg-shared@1.0.0", "zz-reg-util@1.0.0"}

// #436: two Yarn 1 members that declare file:../shared reach one local package, keyed from the
// lockfile's folder; its own file:../util is followed through Yarn's cache path, and what both
// bring in is scoped through each member. A path that leaves the project stays a gap, and so does
// a cache path when two local entries share the name (Audit 23 D-3, D-6).
func TestYarnV1ParentPath(t *testing.T) {
	const fixture = "v1-parent-path"
	raw := output(t, load(t, fixture, "all.json"), nil, v1ParentPathVulnerable)
	t.Run("two members", func(t *testing.T) {
		lock, decl := load(t, fixture, "yarn.lock"), workspaceDeclarations(t, fixture, []string{".", "packages/a", "packages/b"}, nil)
		graph, err := CopyGraph(lock, decl)
		if err != nil {
			t.Fatal(err)
		}
		edges := edgeLines(graph)
		for _, want := range []string{
			"packages/a/package.json|zz-out||prod||unsupported_resolution",
			"packages/a/package.json|zz-shared||prod|zz-shared@file:packages/shared|",
			"packages/b/package.json|zz-shared||dev|zz-shared@file:packages/shared|",
			"zz-shared@file:packages/shared|zz-util||prod|zz-util@file:packages/util|",
		} {
			if !slices.Contains(edges, want) {
				t.Errorf("no edge %s in\n%s", want, strings.Join(edges, "\n"))
			}
		}
		if node, ok := graph.Nodes["zz-shared@file:packages/shared"]; !ok || node.Public {
			t.Errorf("shared node %+v %v", node, ok)
		}
		libraries, limits, err := Libraries(raw, lock, decl, "all")
		if err != nil {
			t.Fatal(err)
		}
		wantLimits := []string{
			"1 locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production",
			"1 locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory",
		}
		if slices.Sort(wantLimits); !slices.Equal(limits, wantLimits) {
			t.Errorf("limits %q", limits)
		}
		want := map[string][]string{
			"zz-reg-out":    {},
			"zz-reg-shared": {"packages/a>zz-shared>zz-reg-shared", "packages/b>zz-shared>zz-reg-shared"},
			"zz-reg-util":   {"packages/a>zz-shared>zz-util>zz-reg-util", "packages/b>zz-shared>zz-util>zz-reg-util"},
		}
		if len(libraries) != len(want) {
			t.Fatalf("%d records, want %d", len(libraries), len(want))
		}
		for _, l := range libraries {
			if l.Scope != "prod" || l.Direct || !slices.Equal(paths(l), want[l.Name]) {
				t.Errorf("%s: %s %v %q; want prod %q", l.Name, l.Scope, l.Direct, paths(l), want[l.Name])
			}
		}
		a := assess(t, graph, libraries, "all")
		for _, location := range []string{"zz-reg-shared@1.0.0", "zz-reg-util@1.0.0"} {
			var got []string
			for _, m := range copyAt(t, a, location).Members {
				got = append(got, m.Dir+":"+m.Scope)
			}
			if want := []string{"packages/a:prod", "packages/b:dev"}; !slices.Equal(got, want) {
				t.Errorf("%s members %q, want %q", location, got, want)
			}
		}
	})
	t.Run("ambiguous cache path", func(t *testing.T) {
		lock := append(load(t, fixture, "yarn.lock"), v1ParentPathAmbiguous...)
		decl := workspaceDeclarations(t, fixture, []string{".", "packages/a", "packages/b"}, func(d *yarnlock.Declarations) {
			c, err := yarnlock.ReadMember("apps/x/c", []byte(`{"name":"zz-c","version":"1.0.0","dependencies":{"zz-shared":"file:../shared"}}`), keep)
			if err != nil {
				t.Fatal(err)
			}
			d.Members = append(d.Members, c)
		})
		graph, err := CopyGraph(lock, decl)
		if err != nil {
			t.Fatal(err)
		}
		edges := edgeLines(graph)
		for _, want := range []string{
			"apps/x/c/package.json|zz-shared||prod|zz-shared@file:apps/x/shared|",
			"packages/a/package.json|zz-shared||prod|zz-shared@file:packages/shared|",
			"zz-shared@file:apps/x/shared|zz-util||prod||missing_snapshot",
			"zz-shared@file:packages/shared|zz-util||prod||missing_snapshot",
		} {
			if !slices.Contains(edges, want) {
				t.Errorf("no edge %s in\n%s", want, strings.Join(edges, "\n"))
			}
		}
		libraries, _, err := Libraries(raw, lock, decl, "all")
		if err != nil {
			t.Fatal(err)
		}
		want := map[string][]string{
			"zz-reg-out":    {},
			"zz-reg-shared": {"apps/x/c>zz-shared>zz-reg-shared", "packages/a>zz-shared>zz-reg-shared", "packages/b>zz-shared>zz-reg-shared"},
			"zz-reg-util":   {},
		}
		if len(libraries) != len(want) {
			t.Fatalf("%d records, want %d", len(libraries), len(want))
		}
		for _, l := range libraries {
			if !slices.Equal(paths(l), want[l.Name]) {
				t.Errorf("%s: paths %q, want %q", l.Name, paths(l), want[l.Name])
			}
		}
	})
}
