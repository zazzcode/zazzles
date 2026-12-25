package parse

import (
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestSQLInvocationSources(t *testing.T) {
	parser, err := OpenParser(python.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	src := []byte("db = open_store()\ndef unused(): pass\ndef read(x):\n    if x:\n        db.run(x)\ndef entry():\n    read(input)\n")
	tree := parser.Parse(src, nil)
	defer tree.Close()
	root := tree.RootNode()
	ev := func(kind string, node *sitter.Node) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Span: Span("a.py", node), Text: node.Utf8Text(src)}
	}
	witness := func(text string) analysis.Evidence {
		i := strings.Index(string(src), text)
		return ev("target", NodeAt(root, i, i+len(text)))
	}
	calls := []analysis.Evidence{witness("read(input)")}
	for _, mode := range []string{"ordinary", "ambiguous", "missing", "incomplete", "budget"} {
		t.Run(mode, func(t *testing.T) {
			u := analysis.CandidateUse{Sink: witness("db.run(x)"), Completeness: &analysis.Completeness{}}
			file := func(name string) SQLSourceFile {
				if name != "a.py" {
					return SQLSourceFile{}
				}
				return SQLSourceFile{Root: root, Evidence: ev, Bindings: func(n *sitter.Node) SQLBindings {
					if n.Utf8Text(src) == "db" {
						return SQLBindings{Local: []*sitter.Node{root.NamedChild(0)}, Ambiguous: mode == "ambiguous", Incomplete: mode == "incomplete"}
					}
					return SQLBindings{}
				}}
			}
			var refs []analysis.Span
			switch mode {
			case "missing":
				refs = []analysis.Span{{File: "missing.py", EndByte: 10}}
			case "budget":
				w := sqlSourceWalk{file: file, seen: map[uintptr]bool{}, remaining: 1}
				w.follow(file("a.py"), root.NamedChild(2))
				if !w.limited {
					t.Fatal("ignored work limit")
				}
				return
			}
			SQLInvocationSources(&u, calls, refs, file)
			if u.Context[0].Kind != "sql_invocation" || calls[0].Kind != "target" {
				t.Fatal("lost active call or altered argument")
			}
			if (len(u.Completeness.Blockers) > 0) != (mode != "ordinary") {
				t.Fatal(u.Completeness.Blockers)
			}
			if mode == "missing" || mode == "incomplete" {
				if len(u.Context) != 1 {
					t.Error("partial selection escaped")
				}
				return
			}
			var got []int
			for _, e := range u.Context[1:] {
				got = append(got, e.Span.StartLine)
			}
			if !slices.Equal(got, []int{3, 6, 1}) {
				t.Fatalf("unexpected guarded sink, caller or cyclic declaration %v", got)
			}
		})
	}
}
