//go:build pmintegration

package digest

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// The override of a package that the project declares itself, with the installed npm. Run by hand:
//
//	go test -tags pmintegration -run TestDeclaredOverrideIntegration -v ./audit/internal/digest/
//
// Each case installs a project from the local registry stub, reads its lockfile as Audit does, and runs the commands of
// the digest on it. It says first that npm refuses the entry without the declaration.
func TestDeclaredOverrideIntegration(t *testing.T) {
	const begin, inside = `{"name":"zz-app","version":"1.0.0","private":true,`, "node_modules/zz-h/node_modules/zz-x"
	for _, tc := range []struct {
		name, manifest, member, to string
		refuses, command           bool
		after                      string // the declaration, "" when it stays
	}{
		{"a dependency", begin + `"dependencies":{"zz-h":"^1.0.0","zz-x":"^1.0.0"}}`, "", "1.5.0", true, true, `"zz-x":"^1.5.0"`},
		{"the next major version", begin + `"dependencies":{"zz-h":"^1.0.0","zz-x":"^1.0.0"}}`, "", "2.0.0", true, true, `"zz-x":"^1.5.0"`},
		{"for development", begin + `"dependencies":{"zz-h":"^1.0.0"},"devDependencies":{"zz-x":"^1.0.0"}}`, "", "2.0.0", true, true, `"zz-x":"^1.5.0"`},
		{"a workspace", begin + `"workspaces":["packages/*"],"dependencies":{"zz-h":"^1.0.0","zz-x":"^1.0.0"}}`,
			`{"name":"zz-member","version":"1.0.0","dependencies":{"zz-other":"^1.0.0"}}`, "2.0.0", true, true, `"zz-x":"^1.5.0"`},
		{"a range above the copy", begin + `"dependencies":{"zz-h":"^1.0.0","zz-x":"^1.5.0"}}`, "", "1.5.0", false, true, ""},
		{"a tag", begin + `"dependencies":{"zz-h":"^1.0.0","zz-x":"latest"}}`, "", "1.5.0", true, false, ""},
		{"an alias", begin + `"dependencies":{"zz-h":"^1.0.0","zz-x":"npm:zz-other@^1.0.0"}}`, "", "1.5.0", true, false, ""},
		{"a newer release in the same major version", begin + `"dependencies":{"zz-h":"^1.0.0","zz-x":"^1.0.0"}}`, "", "1.6.0", true, true, `"zz-x":"^1.5.0"`},
		{"for development and for users", begin + `"dependencies":{"zz-h":"^1.0.0"},"devDependencies":{"zz-x":"^1.5.0"},"peerDependencies":{"zz-x":"^1.0.0"}}`, "", "1.5.0", false, true, ""},
		{"in two sections", begin + `"dependencies":{"zz-h":"^1.0.0","zz-x":"^1.0.0"},"devDependencies":{"zz-x":"^1.0.0"}}`, "", "2.0.0", true, true, `"devDependencies":{"zz-x":"^1.5.0"}`},
		{"two ranges", begin + `"dependencies":{"zz-h":"^1.0.0","zz-x":"^1.0.0 || ^3.0.0"}}`, "", "1.5.0", true, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newStubRegistry(t)
			env := isolated(t, t.TempDir(), r)
			t.Logf("npm %s", toolVersion(t, "npm", env))
			r.Publish("zz-x", stubRelease{Version: "1.1.2"}, stubRelease{Version: "1.5.0"})
			r.Publish("zz-h", stubRelease{Version: "1.0.0", Deps: map[string]string{"zz-x": "~1.1.0"}})
			r.Publish("zz-other", stubRelease{Version: "1.0.0"})
			members := []string{"."}
			if tc.member != "" {
				members = append(members, "packages/a")
			}
			install := func() string { return installed(t, env, tc.manifest, tc.member) }
			dir := install()
			graph, err := npm.CopyGraph(read(t, filepath.Join(dir, "package-lock.json")), members)
			if err != nil || graph.Nodes[inside].Version != "1.1.2" {
				t.Fatalf("%v: the library has %q", err, graph.Nodes[inside].Version)
			}
			if tc.to != "1.5.0" {
				r.Publish("zz-x", stubRelease{Version: tc.to})
			}
			entry := []string{"npm pkg set 'overrides[zz-x@1.1.2]=" + tc.to + "'", "npm install --package-lock-only"}
			run := func(dir string, commands []string) bool {
				return !slices.ContainsFunc(commands, func(line string) bool { return !runIn(t, dir, env, line) })
			}
			if run(install(), entry) == tc.refuses {
				t.Errorf("npm refuses the entry alone: want %v", tc.refuses)
			}
			f := fixtureOf(t, graph)
			f.affected(inside, "zz-x", "1.1.2", "prod", "high", "zz-h")
			own := graph.Nodes["node_modules/zz-x"] // Audit judges each copy, and the check accepts those it found clear
			f.copies.Copies = append(f.copies.Copies, facts.Copy{Location: own.Location, Name: own.Name, Version: own.Version, Status: "clear"})
			f.rec("rec-h", "zz-h", "unknown")
			f.remain(inside, "range_excludes", step("override", "zz-x", inside, "1.1.2", tc.to, "major"))
			a := byID(built(t, f.input()).Records)["pkg:.:override:zz-x"].Action
			if (len(a.Commands) > 0) != tc.command {
				t.Fatalf("commands %q, reason %q", a.Commands, a.CommandReason)
			}
			if !tc.command {
				return
			}
			if !run(dir, a.Commands) || !runIn(t, dir, env, "npm ci --ignore-scripts") {
				t.Fatal("npm refuses the commands of the digest")
			}
			after, err := npm.CopyGraph(read(t, filepath.Join(dir, "package-lock.json")), members)
			if err != nil {
				t.Fatal(err)
			}
			// npm can keep one copy for both, where the declaration holds the forced version too.
			if own := after.Nodes["node_modules/zz-x"].Version; own != "1.5.0" && (own != tc.to || tc.to == "2.0.0") {
				t.Errorf("the project's own copy moved to %s", own)
			}
			if left := after.Nodes[inside].Version; left != "" && left != tc.to {
				t.Errorf("the library still has %s", left)
			}
			if manifest := string(read(t, filepath.Join(dir, "package.json"))); tc.after != "" && !strings.Contains(manifest, tc.after) {
				t.Errorf("the manifest lacks %s: %s", tc.after, manifest)
			}
			if r.Foreign() > 0 {
				t.Fatalf("%d requests reached an address other than the stub", r.Foreign())
			}
		})
	}
}

// installed makes a project of its manifests, with the lockfile that npm writes for them.
func installed(t *testing.T, env []string, manifest, member string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "zz-app")
	for name, text := range map[string]string{"package.json": manifest, "packages/a/package.json": member} {
		if text == "" {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !runIn(t, dir, env, "npm install --package-lock-only") {
		t.Fatal("the first install failed")
	}
	return dir
}

// fixtureOf is the evidence of a project with a real lockfile.
func fixtureOf(t *testing.T, graph facts.Graph) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	for _, e := range graph.Edges {
		if e.From == "" {
			f.declared[e.Manifest+"|"+e.Name+"|"+e.Kind] = e
		}
	}
	f.graph = graph
	return f
}

// The project's own copy is often the one that a library shares. Then the commands move it, and the digest says so.
// A second library with another version is no concern of the declaration: its entry alone leaves the project's copy.
func TestOwnCopyOverrideIntegration(t *testing.T) {
	for _, tc := range []struct{ declared, to, after string }{
		{"^1.0.0", "2.0.5", "^2.0.5"},
		{"~1.1.0", "1.5.0", "~1.5.0"},
		{"1.1.2", "2.0.5", "2.0.5"},
	} {
		t.Run(tc.declared, func(t *testing.T) {
			r := newStubRegistry(t)
			env := isolated(t, t.TempDir(), r)
			t.Logf("npm %s", toolVersion(t, "npm", env))
			r.Publish("zz-x", stubRelease{Version: "1.1.2"}, stubRelease{Version: "2.0.1"})
			r.Publish("zz-h", stubRelease{Version: "1.0.0", Deps: map[string]string{"zz-x": "~1.1.0"}})
			r.Publish("zz-k", stubRelease{Version: "1.0.0", Deps: map[string]string{"zz-x": "2.0.1"}})
			manifest := `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-h":"^1.0.0","zz-k":"^1.0.0","zz-x":"` + tc.declared + `"}}`
			dir, alone := installed(t, env, manifest, ""), installed(t, env, manifest, "")
			graph, err := npm.CopyGraph(read(t, filepath.Join(dir, "package-lock.json")), nil)
			const own, other = "node_modules/zz-x", "node_modules/zz-k/node_modules/zz-x"
			if err != nil || graph.Nodes[own].Version != "1.1.2" || graph.Nodes[other].Version != "2.0.1" {
				t.Fatalf("%v: %+v", err, graph.Nodes)
			}
			r.Publish("zz-x", stubRelease{Version: "1.1.9"}, stubRelease{Version: "1.5.0"}, stubRelease{Version: "1.5.9"}, stubRelease{Version: "2.0.5"}, stubRelease{Version: "2.1.0"})
			f := fixtureOf(t, graph)
			f.affected(own, "zz-x", "1.1.2", "prod", "high", "zz-h", "zz-x")
			f.affected(other, "zz-x", "2.0.1", "prod", "high", "zz-k")
			f.rec("rec-h", "zz-h", "unknown")
			f.rec("rec-k", "zz-k", "unknown")
			f.remain(own, "range_excludes", step("override", "zz-x", own, "1.1.2", tc.to, "major"))
			f.remain(other, "range_excludes", step("override", "zz-x", other, "2.0.1", "2.0.5", "patch"))
			p := byID(built(t, f.input()).Records)["pkg:.:override:zz-x"]
			if d := p.Action.Declaration; d == nil || d.After != tc.after || !slices.Equal(d.Covers, []string{"1.1.2"}) || len(p.Package.OwnMoves) != 1 || p.Package.OwnMoves[0].To != tc.to {
				t.Fatalf("%+v, %+v", p.Action, p.Package)
			}
			after := func(dir string, commands []string) facts.Graph {
				for _, line := range append(commands, "npm ci --ignore-scripts") {
					if !runIn(t, dir, env, line) {
						t.Fatalf("npm refuses %q", line)
					}
				}
				graph, err := npm.CopyGraph(read(t, filepath.Join(dir, "package-lock.json")), nil)
				if err != nil {
					t.Fatal(err)
				}
				return graph
			}
			if g := after(dir, p.Action.Commands); g.Nodes[own].Version != tc.to || slices.ContainsFunc(slices.Collect(maps.Values(g.Nodes)), func(n facts.Node) bool { return n.Name == "zz-x" && n.Version != tc.to && n.Version != "2.0.5" }) {
				t.Errorf("after the commands: %+v", g.Nodes)
			}
			if g := after(alone, []string{"npm pkg set 'overrides[zz-x@2.0.1]=2.0.5'", "npm install --package-lock-only"}); g.Nodes[own].Version != "1.1.2" || g.Nodes[other].Version != "2.0.5" {
				t.Errorf("the other version alone: %+v", g.Nodes)
			}
		})
	}
}
