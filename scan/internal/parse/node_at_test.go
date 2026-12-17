package parse

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
)

// nodeAtByChildren is NodeAt as it was: each named child by its index.
func nodeAtByChildren(n *sitter.Node, start, end int) *sitter.Node {
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		if int(c.StartByte()) <= start && int(c.EndByte()) >= end {
			if found := nodeAtByChildren(c, start, end); found != nil {
				return found
			}
		}
	}
	if int(n.StartByte()) == start && int(n.EndByte()) == end {
		return n
	}
	return nil
}

// NodeAt finds the same node as before for the range of every node, and for ranges that
// no node has, in two grammars.
func TestNodeAtFindsTheSameNode(t *testing.T) {
	for name, tt := range map[string]struct {
		language []byte
		source   string
	}{
		"python":     {nil, "import os\n@app.get('/a')\ndef f(a, *b, **c):\n    x = [g(y) for y in a if y]\n    return os.system('ls ' + a + f'{b!r}') or (lambda: 1)()\nclass C(B):\n    def m(self): pass\n"},
		"javascript": {[]byte("js"), "const a = require('b');\nfunction f(x, {y}) { return `${x}` + [1, 2].map(z => z * 2) }\nclass C extends D { m() { this.x?.y(); } }\n"},
	} {
		t.Run(name, func(t *testing.T) {
			ptr := python.Language()
			if tt.language != nil {
				ptr = js.Language()
			}
			parser, err := OpenParser(ptr)
			if err != nil {
				t.Fatal(err)
			}
			defer parser.Close()
			tree := parser.Parse([]byte(tt.source), nil)
			defer tree.Close()
			root := tree.RootNode()
			var ranges [][2]int
			var walk func(*sitter.Node)
			walk = func(n *sitter.Node) {
				ranges = append(ranges, [2]int{int(n.StartByte()), int(n.EndByte())})
				for i := uint(0); i < n.ChildCount(); i++ {
					walk(n.Child(i))
				}
			}
			walk(root)
			for i := 0; i+3 <= len(tt.source); i += 3 {
				ranges = append(ranges, [2]int{i, i + 3}, [2]int{i, i})
			}
			for _, r := range ranges {
				want, got := nodeAtByChildren(root, r[0], r[1]), NodeAt(root, r[0], r[1])
				if (want == nil) != (got == nil) || want != nil && (want.Id() != got.Id()) {
					t.Errorf("%d-%d %q: got %v, want %v", r[0], r[1], strings.TrimSpace(tt.source[r[0]:r[1]]), got, want)
				}
			}
		})
	}
}
