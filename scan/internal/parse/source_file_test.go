package parse

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	py "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The programs of source_*_test.go, entry_route_test.go and sql_text_source_test.go are
// synthetic. None is modelled on a sample application.

// relevantForms is a small table for these tests. The tables of the language
// packages are tested there.
var relevantForms = BindingForms{
	Names:     func(kind, _ string) bool { return kind == "identifier" },
	Functions: map[string]bool{"function_definition": true},
	Scopes:    map[string]bool{"class_definition": true},
	Through:   map[string]bool{"dotted_name": true},
	Reads: func(parent, field string) bool {
		switch parent {
		case "argument_list", "binary_operator", "return_statement", "attribute", "call", "expression_statement", "if_statement":
			return true
		}
		return parent == "assignment" && field == "right" || parent == "default_parameter" && field == "value"
	},
	Inner: func(parent, field string) bool {
		return parent == "parameters" || parent == "default_parameter" && field == "name" || parent == "assignment" && field == "left"
	},
}

func relevantFile(t *testing.T, src string) SourceFile {
	t.Helper()
	parser, err := OpenParser(py.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	tree := parser.Parse([]byte(src), nil)
	t.Cleanup(tree.Close)
	root := tree.RootNode()
	return SourceFile{Root: root, Src: []byte(src), Bindings: NewBindings(root, []byte(src), relevantForms),
		Name: func(n *sitter.Node, parent, field string) bool {
			return n.Kind() == "identifier" && (parent != "attribute" || field == "object")
		},
		Reads: func(x Binding) bool { return x.Parent.Kind() == "decorator" },
		Defines: func(n *sitter.Node) bool {
			return n.Kind() != "decorated_definition" && (n.Kind() != "expression_statement" || n.NamedChild(0).Kind() == "assignment")
		},
		Functions: relevantForms.Functions, Block: "block"}
}

// relevantAt selects for the last occurrence of place and checks each block
// against the source at its span.
func relevantAt(t *testing.T, f SourceFile, place string) ([]string, bool) {
	t.Helper()
	at := strings.LastIndex(string(f.Src), place)
	if at < 0 {
		t.Fatalf("missing %q", place)
	}
	sp := analysis.Span{File: "a.py", StartByte: at, EndByte: at + len(place)}
	blocks, ok := RelevantClosure(f, sp)
	var out []string
	held, last := false, -1
	for _, b := range blocks {
		s := b.Span
		if b.Kind != SQLTextSourceExcerptKind || s.File != "a.py" || b.SHA256 != fmt.Sprintf("%x", sha256.Sum256(f.Src)) {
			t.Errorf("evidence %+v", b)
		}
		if b.Text != string(f.Src[s.StartByte:s.EndByte]) || s.StartByte <= last {
			t.Errorf("text or order of block %+v", s)
		}
		if from, to := 1+strings.Count(string(f.Src[:s.StartByte]), "\n"), 1+strings.Count(string(f.Src[:s.EndByte]), "\n"); s.StartLine != from || s.EndLine != to {
			t.Errorf("lines %d-%d, want %d-%d", s.StartLine, s.EndLine, from, to)
		}
		if s.StartByte > 0 && f.Src[s.StartByte-1] != '\n' || s.EndByte < len(f.Src) && f.Src[s.EndByte] != '\n' {
			t.Errorf("block %+v is not whole lines", s)
		}
		held = held || s.StartByte <= at && at+len(place) <= s.EndByte
		last = s.EndByte
		out = append(out, b.Text)
	}
	if held != ok {
		t.Errorf("selected %v, place held %v", ok, held)
	}
	return out, ok
}

func TestRelevantSource(t *testing.T) {
	for _, tt := range []struct {
		name, src, place string
		want             []string
	}{
		{"a nested function is taken with the statement around it",
			"def other():\n    pass\n\ndef outer(a):\n    def inner(b):\n        return run(b)\n    return inner\n", "run(b)",
			[]string{"def outer(a):\n    def inner(b):\n        return run(b)\n    return inner"}},
		{"outside every function", "x = 1\ny = 2\nrun(y)\n", "run(y)", []string{"y = 2\nrun(y)"}},
		{"bindings are followed", "import driver\nunused = 1\ndb = driver.open()\nother = 2\ndef f(v):\n    return db.run(v)\n", "db.run(v)",
			[]string{"import driver", "db = driver.open()", "def f(v):\n    return db.run(v)"}},
		{"blank lines join blocks, other code does not", "a = 1\n\n  \nb = a\n# note\nrun(b)\n", "run(b)", []string{"a = 1\n\n  \nb = a", "run(b)"}},
		{"each file-level binding", "db = one()\nx = 1\ndb = two()\ny = 1\ndef f():\n    return db.run()\n", "db.run()",
			[]string{"db = one()", "db = two()", "def f():\n    return db.run()"}},
		{"a parameter shadows", "value = 1\nx = 1\ndef f(value):\n    return run(value)\n", "run(value)", []string{"def f(value):\n    return run(value)"}},
		{"a default value is not the parameter", "db = 1\nx = 1\ndef f(db=db):\n    return run(db)\n", "run(db)",
			[]string{"db = 1", "def f(db=db):\n    return run(db)"}},
		{"a parameter of one method is no name of the next", "db = 1\nx = 1\nclass C:\n    def a(self, db):\n        pass\n    def b(self):\n        return db.run()\n", "db.run()",
			[]string{"db = 1", "class C:\n    def a(self, db):\n        pass\n    def b(self):\n        return db.run()"}},
		{"a local import leaves the name open", "from a import read\nx = 1\ndef f():\n    from b import read\n    return read(1)\n", "read(1)",
			[]string{"from a import read", "def f():\n    from b import read\n    return read(1)"}},
		{"a member is no name", "def strip():\n    pass\n\nx = 1\ndef f(v):\n    return v.strip()\n", "v.strip()", []string{"def f(v):\n    return v.strip()"}},
		{"a decorator is read, and binds nothing", "def guard(f):\n    return f\n\nx = 1\n@guard\ndef other():\n    pass\n\ny = 1\n@guard\ndef f(v):\n    return run(v)\n", "run(v)",
			[]string{"def guard(f):\n    return f", "@guard\ndef f(v):\n    return run(v)"}},
		{"strings and comments name nothing", "def noted():\n    pass\n\nx = 1\ndef f(v):\n    # noted(v)\n    return run('noted')\n", "run('noted')",
			[]string{"def f(v):\n    # noted(v)\n    return run('noted')"}},
		{"two statements on a line", "a = 1; run(a)\nb = 2\n", "run(a)", []string{"a = 1; run(a)"}},
		{"no last line break", "b = 2\nrun(1)", "run(1)", []string{"run(1)"}},
		{"carriage returns", "b = 2\r\n\r\nrun(b)\r\nc = 3\r\n", "run(b)", []string{"b = 2\r\n\r\nrun(b)\r"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := relevantAt(t, relevantFile(t, tt.src), tt.place); !ok || !slices.Equal(got, tt.want) {
				t.Errorf("selected %v\n got %q\nwant %q", ok, got, tt.want)
			}
		})
	}
}
