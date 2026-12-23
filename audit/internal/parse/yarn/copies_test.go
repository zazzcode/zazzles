package yarn

import (
	"encoding/json"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	usagescan "github.com/zazzcode/zazzles/audit/internal/usage"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// keep is the selector rule the run saves ranges with: anything else is saved as a digest.
func keep(r string) bool { return r != "" && copyRange(r) == r }

// workspaceDeclarations builds the canonical declarations of a fixture's members.
func workspaceDeclarations(t *testing.T, fixture string, members []string, change func(*yarnlock.Declarations)) []byte {
	t.Helper()
	var d yarnlock.Declarations
	for _, dir := range members {
		m, err := yarnlock.ReadMember(dir, load(t, fixture, path.Join(dir, "package.json")), keep)
		if err != nil {
			t.Fatal(err)
		}
		d.Members = append(d.Members, m)
	}
	d.RegistryPublic = true
	if change != nil {
		change(&d)
	}
	data, err := d.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func copyGraph(t *testing.T, fixture, lock string, members []string, change func(*yarnlock.Declarations)) facts.Graph {
	t.Helper()
	graph, err := CopyGraph(load(t, fixture, lock), workspaceDeclarations(t, fixture, members, change))
	if err != nil {
		t.Fatal(err)
	}
	return graph
}

func edgeLine(e facts.Edge) string {
	return strings.Join([]string{e.From + e.Manifest, e.Name, e.Range, e.Kind, e.To, e.Reason}, "|")
}

func edgeLines(g facts.Graph) []string {
	var out []string
	for _, e := range g.Edges {
		out = append(out, edgeLine(e))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// assess runs the shared assessment the way the run does: the exact map from the records and
// the npm range matcher.
func assess(t *testing.T, graph facts.Graph, libraries []model.Library, scope string) facts.ProjectCopies {
	t.Helper()
	p := model.Project{Dir: ".", Ecosystem: model.EcosystemYarn, Status: "audited", Libraries: libraries}
	return facts.Assess(graph, p, scope, ExactCopyAdvisories(libraries, graph), npm.MatchRange)
}

func copyAt(t *testing.T, a facts.ProjectCopies, location string) facts.Copy {
	t.Helper()
	i := slices.IndexFunc(a.Copies, func(c facts.Copy) bool { return c.Location == location })
	if i < 0 {
		t.Fatalf("no copy at %s: %+v", location, a.Copies)
	}
	return a.Copies[i]
}

// AC14: one node per locked name and version, located name@version, Public from the entry and
// registry_public; two versions are two copies and only the affected one is affected.
func TestYarnCopies(t *testing.T) {
	for _, test := range []struct{ fixture, lock, expected string }{
		{"v1-basic", "yarn.lock", "v1-basic"}, {"v1-npm-written", "yarn.lock", "v1-basic"},
		{"berry-basic", "yarn.lock", "berry-basic"}, {"berry-basic", "yarn-metadata-8.lock", "berry-basic"},
		{"berry-basic", "yarn-metadata-6.lock", "berry-basic"},
	} {
		t.Run(test.fixture+"/"+test.lock, func(t *testing.T) {
			var want expectation
			if err := json.Unmarshal(load(t, test.expected, "expected.json"), &want); err != nil {
				t.Fatal(err)
			}
			graph := copyGraph(t, test.fixture, test.lock, []string{"."}, nil)
			if got := slices.Sorted(maps.Keys(graph.Nodes)); !slices.Equal(got, slices.Sorted(maps.Keys(want.Copies))) {
				t.Fatalf("nodes %q", got)
			}
			for location, node := range graph.Nodes {
				if node.Location != location || node.Name+"@"+node.Version != location || node.Public != want.Copies[location].Public {
					t.Errorf("node %+v, want public %v", node, want.Copies[location].Public)
				}
				if node.InventoryOnly != (len(want.Copies[location].Paths) == 0) || node.InventoryOnly && node.Scope != "prod" {
					t.Errorf("node %s: unreached %v scope %q", location, node.InventoryOnly, node.Scope)
				}
			}
			if lines := edgeLines(graph); slices.ContainsFunc(lines, func(l string) bool { return !strings.HasSuffix(l, "|") }) {
				t.Fatalf("gap edges %q", lines)
			}
			// Without a public registry no copy is public.
			private := copyGraph(t, test.fixture, test.lock, []string{"."}, func(d *yarnlock.Declarations) { d.RegistryPublic = false })
			for _, node := range private.Nodes {
				if node.Public {
					t.Errorf("registry_public false: %s is public", node.Location)
				}
			}
			// Two versions of minimist: only the one the record names is affected.
			raw := output(t, load(t, test.fixture, "all.json"), nil, nil)
			libraries, _, err := Libraries(raw, load(t, test.fixture, test.lock), workspaceDeclarations(t, test.fixture, []string{"."}, nil), "all")
			if err != nil {
				t.Fatal(err)
			}
			a := assess(t, graph, libraries, "all")
			if a.Status != "computed" || !a.Complete {
				t.Fatalf("assessment %s %v", a.Status, a.Reasons)
			}
			for _, location := range []string{"minimist@0.0.8", "minimist@1.2.5"} {
				if c, ok := graph.Nodes[location]; ok {
					got := copyAt(t, a, location)
					record := slices.ContainsFunc(libraries, func(l model.Library) bool { return l.Name+"@"+l.Version == location })
					if (got.Status == "affected") != record || got.Version != c.Version {
						t.Errorf("%s: %s %s (record %v)", location, got.Status, got.Reason, record)
					}
				}
			}
			for _, r := range a.Records {
				if !r.Complete || r.Affected != 1 {
					t.Errorf("record %+v", r)
				}
			}
		})
	}
	// A v1 copy on a private host or with no resolved URL is a copy that is not public.
	graph := copyGraph(t, "v1-sources", "yarn.lock", []string{"."}, nil)
	for _, location := range []string{"is-number@7.0.0", "inherits@2.0.3"} {
		if node, ok := graph.Nodes[location]; !ok || node.Public {
			t.Errorf("%s: %+v", location, node)
		}
	}
	if !graph.Nodes["wrappy@1.0.2"].Public {
		t.Error("a public tarball is public")
	}
}

// AC15: protocols and patches. The edges, nodes and limits of berry-protocols are its
// expected table; every unsupported entry makes the assessment partial.
func TestYarnProtocols(t *testing.T) {
	var want struct {
		Nodes map[string]struct {
			Public    bool `json:"public"`
			Unreached bool `json:"unreached"`
		} `json:"nodes"`
		Edges  []string `json:"edges"`
		Limits []string `json:"limits"`
	}
	if err := json.Unmarshal(load(t, "berry-protocols", "expected.json"), &want); err != nil {
		t.Fatal(err)
	}
	resolutions := func(d *yarnlock.Declarations) { d.Resolutions = map[string]string{"ms": "2.1.3"} }
	graph := copyGraph(t, "berry-protocols", "yarn.lock", []string{"."}, resolutions)
	if got := slices.Sorted(maps.Keys(graph.Nodes)); !slices.Equal(got, slices.Sorted(maps.Keys(want.Nodes))) {
		t.Fatalf("nodes %q", got)
	}
	for location, node := range graph.Nodes {
		if node.Public != want.Nodes[location].Public || node.InventoryOnly != want.Nodes[location].Unreached {
			t.Errorf("node %+v", node)
		}
	}
	if got := edgeLines(graph); !slices.Equal(got, want.Edges) {
		t.Fatalf("edges\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want.Edges, "\n"))
	}
	decl := workspaceDeclarations(t, "berry-protocols", []string{"."}, resolutions)
	libraries, limits, err := Libraries(load(t, "berry-protocols", "all.json"), load(t, "berry-protocols", "yarn.lock"), decl, "all")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(limits, want.Limits) {
		t.Fatalf("limits %q", limits)
	}
	a := assess(t, graph, libraries, "all")
	if a.Status != "partial" || !slices.Equal(a.Reasons, []string{"unsupported_resolution"}) {
		t.Fatalf("assessment %s %v", a.Status, a.Reasons)
	}
	// The project patch is one copy, not public, and the record's copy.
	if c := copyAt(t, a, "minimist@1.2.5"); c.Status != "affected" || c.Public || c.Record == nil {
		t.Fatalf("patched copy %+v", c)
	}
	// A built-in patch changes nothing: berry-basic's resolve is one public copy, reached by
	// its declaration, with no gap.
	basic := copyGraph(t, "berry-basic", "yarn.lock", []string{"."}, nil)
	resolve := slices.DeleteFunc(slices.Collect(maps.Keys(basic.Nodes)), func(l string) bool { return !strings.HasPrefix(l, "resolve@") })
	if len(resolve) != 1 || !basic.Nodes[resolve[0]].Public || basic.Nodes[resolve[0]].InventoryOnly {
		t.Fatalf("built-in patch nodes %q", resolve)
	}
	// An optional peer is not a gap (Audit 17): peers are no edges at all.
	for _, e := range basic.Edges {
		if e.Reason != "" || e.Kind == "peer" {
			t.Errorf("berry-basic edge %+v", e)
		}
	}
}

// AC28: with defaultProtocol changed, a range without a protocol is not looked up as
// name@npm:range; the edge is missing_snapshot. Without the setting the same lockfile
// resolves it.
func TestYarnDefaultProtocolGraph(t *testing.T) {
	plain := copyGraph(t, "berry-basic", "yarn.lock", []string{"."}, nil)
	changed := copyGraph(t, "berry-basic", "yarn.lock", []string{"."}, func(d *yarnlock.Declarations) { d.DefaultProtocolChanged = true })
	root := func(g facts.Graph, name string) facts.Edge {
		for _, e := range g.Edges {
			if e.From == "" && e.Name == name {
				return e
			}
		}
		t.Fatalf("no root %s", name)
		return facts.Edge{}
	}
	if e := root(plain, "debug"); e.To != "debug@4.3.4" || e.Reason != "" {
		t.Fatalf("plain %+v", e)
	}
	if e := root(changed, "debug"); e.To != "" || e.Reason != yarnlock.MissingSnapshot {
		t.Fatalf("changed %+v", e)
	}
	// An alias names its protocol and still resolves.
	if e := root(changed, "my-ms"); e.To != "ms@2.0.0" {
		t.Fatalf("alias %+v", e)
	}
	a := assess(t, changed, nil, "all")
	if a.Status != "partial" || !slices.Contains(a.Reasons, yarnlock.MissingSnapshot) {
		t.Fatalf("assessment %s %v", a.Status, a.Reasons)
	}
}

// AC31 at the graph: a declaration the lockfile lacks is a root gap, and the assessment is
// partial. The fixtures also hold a parent-path resolution Audit does not understand, so D-5
// names every gap overrides_incompletely_captured; without it the drift is missing_snapshot.
func TestYarnDriftGraph(t *testing.T) {
	for _, fixture := range []string{"v1-resolutions", "berry-resolutions"} {
		for _, incomplete := range []bool{true, false} {
			graph := copyGraph(t, fixture, "yarn.lock", []string{"."}, func(d *yarnlock.Declarations) {
				d.Resolutions, d.ResolutionsIncomplete = map[string]string{"ms": "2.1.3"}, incomplete
			})
			reason := yarnlock.MissingSnapshot
			if incomplete {
				reason = yarnlock.OverridesIncomplete
			}
			gaps := slices.DeleteFunc(edgeLines(graph), func(l string) bool { return strings.HasSuffix(l, "|") })
			want := []string{"package.json|is-number|^7.0.0|prod||" + reason}
			if fixture == "berry-resolutions" {
				// Berry keys the resolved minimist only: the parent-path resolution changed the key.
				want = []string{"mkdirp@0.5.1|minimist|0.0.8|prod||" + reason, want[0]}
			}
			if !slices.Equal(gaps, want) {
				t.Fatalf("%s incomplete %v: gaps %q", fixture, incomplete, gaps)
			}
			if a := assess(t, graph, nil, "all"); a.Status != "partial" || !slices.Equal(a.Reasons, []string{reason}) {
				t.Fatalf("%s assessment %s %v", fixture, a.Status, a.Reasons)
			}
		}
	}
}

// Members: every member is a workspace member of the graph, a member another member links to
// is a node with its production edges, and copies are attributed to the members that reach
// them.
func TestYarnCopyMembers(t *testing.T) {
	for _, test := range []struct {
		fixture string
		members []string
	}{
		{"v1-workspaces", []string{".", "packages/a", "packages/b"}},
		{"berry-workspaces", []string{".", "packages/a", "packages/a/sub", "packages/b"}},
	} {
		t.Run(test.fixture, func(t *testing.T) {
			graph := copyGraph(t, test.fixture, "yarn.lock", test.members, nil)
			if !slices.Equal(graph.WorkspaceMembers, test.members) || facts.MemberAttributionReason(graph) != "" {
				t.Fatalf("members %q, reason %q", graph.WorkspaceMembers, facts.MemberAttributionReason(graph))
			}
			b := graph.Nodes[pnpmImporter("packages/b")]
			if b.Member != "packages/b" {
				t.Fatalf("linked member node %+v", b)
			}
			if !slices.Contains(edgeLines(graph), pnpmImporter("packages/b")+"|lodash|4.17.20|prod|lodash@4.17.20|") {
				t.Fatalf("linked member edges %q", edgeLines(graph))
			}
			libraries := []model.Library{{Name: "lodash", Version: "4.17.20", Advisories: []model.Advisory{{IDs: []string{"GHSA-test"}, Affected: "<4.17.21"}}}}
			a := assess(t, graph, libraries, "all")
			c := copyAt(t, a, "lodash@4.17.20")
			var dirs []string
			for _, m := range c.Members {
				dirs = append(dirs, m.Dir+":"+m.Scope)
			}
			want := []string{"packages/a:prod", "packages/b:prod"}
			if test.fixture == "berry-workspaces" {
				want = []string{"packages/a:prod", "packages/a/sub:prod", "packages/b:prod"}
			}
			if c.Status != "affected" || !slices.Equal(dirs, want) {
				t.Fatalf("copy %s, members %q", c.Status, dirs)
			}
		})
	}
}

func pnpmImporter(dir string) string { return memberPrefix + dir }

// Review r1: Yarn binds a relative range two members declare once per member, by the member's
// locator. Each member's edge reaches its own key: the link is unsupported_resolution, the patch
// reaches its base copy, and that copy is attributed to both members, with no other gap.
func TestYarnTwoParentsGraph(t *testing.T) {
	members := []string{".", "packages/a", "packages/b"}
	graph := copyGraph(t, "berry-two-parents", "yarn.lock", members, nil)
	want := []string{
		"packages/a/package.json|minimist||prod|minimist@1.2.5|",
		"packages/a/package.json|shared||prod|shared@link:shared|",
		"packages/b/package.json|minimist||prod|minimist@1.2.5|",
		"packages/b/package.json|shared||prod|shared@link:shared|",
	}
	if got := edgeLines(graph); !slices.Equal(got, want) {
		t.Fatalf("edges\n%s", strings.Join(got, "\n"))
	}
	libraries, limits, err := Libraries(load(t, "berry-two-parents", "all.json"), load(t, "berry-two-parents", "yarn.lock"),
		workspaceDeclarations(t, "berry-two-parents", members, nil), "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(libraries) != 1 || libraries[0].Scope != "prod" || !libraries[0].Direct || !slices.Equal(paths(libraries[0]), []string{"packages/a>minimist", "packages/b>minimist"}) {
		t.Fatalf("libraries %+v", libraries)
	}
	if slices.ContainsFunc(limits, func(l string) bool { return strings.Contains(l, "reached from no declared root") }) {
		t.Fatalf("limits %q", limits)
	}
	// Both members' link:../../shared is one followed package in the project (Audit 23 D-3).
	if n := graph.Nodes["shared@link:shared"]; n.Name != "shared" || n.Version != "" || n.Public || n.InventoryOnly {
		t.Fatalf("shared node %+v", n)
	}
	a := assess(t, graph, libraries, "all")
	if a.Status != "computed" || len(a.Reasons) != 0 {
		t.Fatalf("assessment %s %v", a.Status, a.Reasons)
	}
	c := copyAt(t, a, "minimist@1.2.5")
	var dirs []string
	for _, m := range c.Members {
		dirs = append(dirs, m.Dir+":"+m.Scope)
	}
	if c.Status != "affected" || c.Public || !slices.Equal(dirs, []string{"packages/a:prod", "packages/b:prod"}) {
		t.Fatalf("copy %+v, members %q", c, dirs)
	}
}

// The usage scan learns each member's declared names; bins and the install script come from the
// installed package the caller reads, and stay unknown otherwise.
func TestYarnUsageFacts(t *testing.T) {
	members := []string{".", "packages/a", "packages/a/sub", "packages/b"}
	lock, err := UsageFacts(load(t, "berry-workspaces", "yarn.lock"), workspaceDeclarations(t, "berry-workspaces", members, nil),
		func(member, name string) (usagescan.Installed, bool) {
			return usagescan.Installed{InstallScript: name == "lodash"}, name == "lodash"
		})
	if err != nil {
		t.Fatal(err)
	}
	if got := lock.Declared(); !slices.Equal(got, []string{"@ws/a", "@ws/b", "lodash", "minimist", "node-fetch", "once"}) {
		t.Fatalf("declared %q", got)
	}
	if d := lock.Dependencies["lodash"]; d.HasBin || !d.BinsKnown || !d.InstallScript {
		t.Errorf("lodash %+v", d)
	}
	if d := lock.Dependencies["minimist"]; d.HasBin || !d.BinsKnown || d.InstallScript || !slices.Equal(d.Members, []string{".", "packages/a", "packages/b"}) {
		t.Errorf("minimist %+v", d)
	}
}

// TestYarnUsageBinsFromLock checks that a Yarn 4 lockfile states a package's commands: no bin
// block means none. An older lockfile, and Yarn 1, say nothing.
func TestYarnUsageBinsFromLock(t *testing.T) {
	const entries = `
"none@npm:^1.0.0":
  version: 1.0.0
  resolution: "none@npm:1.0.0"

"some@npm:^1.0.0":
  version: 1.0.0
  resolution: "some@npm:1.0.0"
  bin:
    zeta: cli.js
    alpha: cli.js

"odd@npm:^1.0.0":
  version: 1.0.0
  resolution: "odd@npm:1.0.0"
  bin: cli.js
`
	manifest := `{"name":"app","dependencies":{"none":"^1.0.0","some":"^1.0.0","odd":"^1.0.0","absent":"^1.0.0"}}`
	member, err := yarnlock.ReadMember(".", []byte(manifest), keep)
	if err != nil {
		t.Fatal(err)
	}
	declared, err := yarnlock.Declarations{Members: []yarnlock.Member{member}, RegistryPublic: true}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	facts := func(lock string) map[string]usagescan.Dependency {
		got, err := UsageFacts([]byte(lock), declared, nil)
		if err != nil {
			t.Fatal(err)
		}
		return got.Dependencies
	}
	yarn4 := facts("__metadata:\n  version: 8\n" + entries)
	if d := yarn4["none"]; d.HasBin || !d.BinsKnown {
		t.Errorf("a package without a bin block: %+v", d)
	}
	if d := yarn4["some"]; !d.HasBin || !d.BinsKnown || !slices.Equal(d.Bins, []string{"alpha", "zeta"}) {
		t.Errorf("a package with a bin block: %+v", d)
	}
	yarn3 := facts("__metadata:\n  version: 6\n" + entries)
	yarn1 := facts("# yarn lockfile v1\n\nnone@^1.0.0:\n  version \"1.0.0\"\n  resolved \"https://registry.yarnpkg.com/none/-/none-1.0.0.tgz#0000000000000000000000000000000000000000\"\n")
	for name, d := range map[string]usagescan.Dependency{"odd": yarn4["odd"], "absent": yarn4["absent"], "Yarn 3": yarn3["none"], "Yarn 1": yarn1["none"]} {
		if !d.HasBin || d.BinsKnown {
			t.Errorf("%s does not state the commands: %+v", name, d)
		}
	}
}

// TestYarnUsageBinsOfTwoVersions: members that resolve a name to different entries join their
// commands, and one entry without known commands leaves the package unknown.
func TestYarnUsageBinsOfTwoVersions(t *testing.T) {
	const lock = `__metadata:
  version: 8

"tool@npm:^1.0.0":
  version: 1.0.0
  resolution: "tool@npm:1.0.0"

"tool@npm:^2.0.0":
  version: 2.0.0
  resolution: "tool@npm:2.0.0"
  bin:
    tool: cli.js

"alias@npm:tool@^2.0.0":
  version: 2.0.0
  resolution: "tool@npm:2.0.0"
  bin:
    tool: cli.js

"forked@npm:^1.0.0":
  version: 1.0.0
  resolution: "forked@npm:1.0.0"

"forked@https://example.test/forked.tgz":
  version: 1.0.0
  resolution: "forked@https://example.test/forked.tgz"
`
	var members []yarnlock.Member
	for dir, manifest := range map[string]string{
		".": `{"name":"root","workspaces":["a"],"dependencies":{"tool":"^1.0.0","forked":"^1.0.0","alias":"npm:tool@^2.0.0"}}`,
		"a": `{"name":"a","dependencies":{"tool":"^2.0.0","forked":"https://example.test/forked.tgz"}}`,
	} {
		member, err := yarnlock.ReadMember(dir, []byte(manifest), keep)
		if err != nil {
			t.Fatal(err)
		}
		members = append(members, member)
	}
	slices.SortFunc(members, func(a, b yarnlock.Member) int { return strings.Compare(a.Dir, b.Dir) })
	declared, err := yarnlock.Declarations{Members: members, RegistryPublic: true}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	facts, err := UsageFacts([]byte(lock), declared, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tool", "alias"} {
		if d := facts.Dependencies[name]; !d.HasBin || !d.BinsKnown || !slices.Equal(d.Bins, []string{"tool"}) {
			t.Errorf("%s: %+v", name, d)
		}
	}
	if d := facts.Dependencies["forked"]; d.BinsKnown || !d.HasBin {
		t.Errorf("a URL package states no commands: %+v", d)
	}
}
