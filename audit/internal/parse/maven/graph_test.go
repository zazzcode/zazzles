package maven

import (
	"path/filepath"
	"testing"

	"deps.dev/util/maven"
	"deps.dev/util/resolve"
)

func TestMavenScopeRule(t *testing.T) {
	f := loadFixture(t, filepath.Join("testdata", "cases", "scope-rows"))
	for _, module := range []string{"s1", "s2", "s3", "s4", "s5", "s6", "s7", "s8", "s9"} {
		graph, _ := f.mustResolve(t, module+"/pom.xml")
		want := f.mavenResult(t, module)
		if len(want.packages) == 0 {
			t.Fatalf("%s: Maven's tree is empty", module)
		}
		for key, scope := range want.packages {
			if got := packagesOf(graph)[key]; got != scope {
				t.Errorf("%s: %s is %q, Maven says %q", module, key, got, scope)
			}
		}
		if module == "s8" || module == "s9" {
			if p, _ := findNode(graph, "t.cases.scopes:p"); p.Scope != "compile" {
				t.Errorf("%s: p is %q", module, p.Scope)
			}
		}
	}

	type edge struct {
		from, to int
		scope    string
	}
	for _, c := range []struct {
		name  string
		edges []edge // node 0 is the file
		want  []string
	}{
		{"a system edge and a compile edge", []edge{{0, 1, "compile"}, {0, 2, "compile"}, {1, 3, "system"}, {2, 3, "compile"}},
			[]string{"", "compile", "compile", "compile"}},
		{"a cycle: x needs c2, c2 needs c1, c1 needs c2", []edge{{0, 1, "provided"}, {1, 3, "compile"}, {3, 2, "compile"}, {2, 3, "compile"}},
			[]string{"", "provided", "provided", "provided"}},
	} {
		g := &resolve.Graph{Nodes: make([]resolve.Node, len(c.want))}
		for i := range g.Nodes {
			g.Nodes[i].Version.Name = string(rune('a' + i))
		}
		for _, e := range c.edges {
			if err := g.AddEdge(resolve.NodeID(e.from), resolve.NodeID(e.to), "1", resolve.MavenDepType(maven.Dependency{Scope: maven.String(e.scope)}, "")); err != nil {
				t.Fatal(err)
			}
		}
		for i, got := range mavenScopes(g) {
			if got != c.want[i] {
				t.Errorf("%s: node %d is %q, want %q", c.name, i, got, c.want[i])
			}
		}
	}
}
