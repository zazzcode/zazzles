package parse

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
)

// Build mention facts once so the benchmark measures lookup, including the cost of
// sharing a name with unrelated functions, independently of the language reader.
func pageVariableFixture(t testing.TB, src string) (MapCode, []*sitter.Node) {
	t.Helper()
	p, err := OpenParser(js.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	tree := p.Parse([]byte(src), nil)
	t.Cleanup(tree.Close)
	if tree.RootNode().HasError() {
		t.Fatal("invalid fixture")
	}
	facts := map[uintptr]Mention{}
	var nodes []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n.Kind() == "identifier" && src[n.StartByte():n.EndByte()] == "x" {
			facts[n.Id()] = Mention{Name: "x", Declares: n.Parent().Kind() == "variable_declarator"}
			nodes = append(nodes, n)
		}
		for _, child := range Children(n) {
			walk(child)
		}
	}
	walk(tree.RootNode())
	return MapCode{
		File:     "example.js",
		Function: func(n *sitter.Node) bool { return n.Kind() == "function_declaration" },
		Mention:  func(n *sitter.Node) Mention { return facts[n.Id()] },
	}, nodes
}

func TestPageVariable(t *testing.T) {
	for _, src := range []string{
		"x; function a(){ x; } function b(){ x; }",
		"var x; function a(){ var x; x; function b(){ x; } x; } x;",
		"function a(){ x; function b(){ var x; x; } var x; } function c(){ x; var x; }",
		"function a(){ var x; function b(){ var x; x; } x; } var x;",
	} {
		c, nodes := pageVariableFixture(t, src)
		var m PageMaps
		all := m.mentions(c, "x", nodes[0])
		if len(all) != len(nodes) {
			t.Fatalf("%s: indexed %d of %d mentions", src, len(all), len(nodes))
		}
		// The original full-list rule chooses the last enclosing declaration
		// in source order, then keeps every mention in its subtree.
		for i, n := range nodes {
			want := stretch{0, ^uint(0)}
			for _, v := range all {
				if v.Declares && v.fn.has(all[i].fn) {
					want = v.fn
				}
			}
			expected := slices.DeleteFunc(slices.Clone(all), func(v mention) bool { return !want.has(v.fn) })
			got, owner := m.variable(c, n)
			if len(got) != cap(got) {
				t.Fatalf("append could overwrite another mention at %d", i)
			}
			m.variable(c, nodes[len(nodes)-1-i])
			if owner != want || !slices.EqualFunc(got, expected, func(a, b mention) bool { return a.at.Id() == b.at.Id() }) {
				t.Fatalf("%s: mention %d got owner %v and %d nodes, want %v and %d", src, i, owner, len(got), want, len(expected))
			}
		}
		other, missing := pageVariableFixture(t, "x;")
		if got, owner := m.variable(other, missing[0]); got != nil || owner != (stretch{}) {
			t.Fatalf("unknown node returned %d mentions and owner %v", len(got), owner)
		}
	}
}

func TestPageVariableSharedStart(t *testing.T) {
	c, nodes := pageVariableFixture(t, "x;")
	statement := nodes[0].Parent()
	c.Mention = func(n *sitter.Node) Mention {
		if n.Id() == statement.Id() || n.Id() == nodes[0].Id() {
			return Mention{Name: "x"}
		}
		return Mention{}
	}
	var m PageMaps
	if got, _ := m.variable(c, nodes[0]); len(got) != 2 || got[1].at.Id() != nodes[0].Id() {
		t.Fatal("missed the identifier after a statement at the same byte")
	}
}

func TestPageVariableAllocations(t *testing.T) {
	c, nodes := pageVariableFixture(t, strings.Repeat("function a(){ var x; x; }\n", 64))
	var m PageMaps
	if got := testing.AllocsPerRun(100, func() {
		if all, _ := m.variable(c, nodes[63]); len(all) != 2 {
			t.Fatalf("got %d mentions, want 2", len(all))
		}
	}); got != 0 {
		t.Errorf("warmed variable lookup allocated %g times, want zero", got)
	}
}

func BenchmarkPageVariable(b *testing.B) {
	for _, count := range []int{1, 100, 3000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			c, nodes := pageVariableFixture(b, strings.Repeat("function a(){ var x; x; }\n", count))
			var m PageMaps
			m.variable(c, nodes[0])
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				m.variable(c, nodes[i%len(nodes)])
			}
		})
	}
}
