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
		Name: func(kind, parent, field string) bool {
			return kind == "identifier" && (parent != "attribute" || field == "object")
		},
		Reads: func(parent, _ string) bool { return parent == "decorator" }}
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

func TestRelevantSourceLimits(t *testing.T) {
	// names binds n names, and run reads each: n+1 statements.
	names := func(n int) string {
		var b strings.Builder
		var args []string
		for i := range n {
			fmt.Fprintf(&b, "v%d = %d\n", i, i)
			args = append(args, fmt.Sprintf("v%d", i))
		}
		return b.String() + "run(" + strings.Join(args, ", ") + ")\n"
	}
	sized := func(n int) string { return "run('" + strings.Repeat("x", n-len("run('')")) + "')" }
	for _, tt := range []struct {
		name, src, place string
		ok               bool
	}{
		{"statement at the size limit", "a = 1\n" + sized(SQLTextExcerptWholeFileLimit), "run(", true},
		{"statement over the size limit", "a = 1\n" + sized(SQLTextExcerptWholeFileLimit+1), "run(", false},
		{"line over the size limit", "a = 1; b = " + sized(SQLTextExcerptWholeFileLimit), "a = 1", false},
		{"binding over the size limit", "a = " + sized(SQLTextExcerptWholeFileLimit) + "\nuse(a)\n", "use(a)", false},
		{"statements at the limit", names(RelevantSourceStatementLimit - 1), "run(", true},
		{"statements over the limit", names(RelevantSourceStatementLimit), "run(", false},
		{"syntax error", "def (:\n\nrun(1)\n", "run(1)", false},
		{"no statement holds the place", "a = 1\nrun(a)\n", "a = 1\nrun(a)", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := relevantAt(t, relevantFile(t, tt.src), tt.place); ok != tt.ok || !ok && len(got) != 0 {
				t.Errorf("selected %v with %d blocks, want %v", ok, len(got), tt.ok)
			}
		})
	}
	f := relevantFile(t, "a = 1\n\nb = 2\n")
	for _, sp := range []analysis.Span{{}, {StartByte: 3, EndByte: 3}, {StartByte: 6, EndByte: 7}, {StartByte: 40, EndByte: 41}} {
		if _, ok := RelevantClosure(f, sp); ok {
			t.Errorf("selected for %+v", sp)
		}
	}
	var none *sitter.Node
	if _, ok := RelevantClosure(SourceFile{Root: none}, analysis.Span{EndByte: 1}); ok {
		t.Error("selected without a tree")
	}
}

func TestMergeSourceExcerpts(t *testing.T) {
	src := []byte("one\ntwo\n\nthree\nfour\nfive\nsix\n")
	at := func(kind string, from, to, line int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Text: string(src[from:to]), SHA256: "s", Span: analysis.Span{File: "a", StartLine: line, EndLine: line + strings.Count(string(src[from:to]), "\n"), StartByte: from, EndByte: to}}
	}
	context := []analysis.Evidence{
		at("handler", 0, 3, 1),
		at(SQLTextSourceExcerptKind, 9, 19, 4),  // three, four
		at(SQLTextSourceExcerptKind, 0, 7, 1),   // one, two: a blank line before three
		at(SQLTextSourceExcerptKind, 25, 28, 7), // six: five lies between
		at(SQLTextSourceExcerptKind, 15, 19, 5), // four: inside
	}
	other := at(SQLTextSourceExcerptKind, 0, 3, 1)
	other.Span.File = "b"
	got := MergeSourceExcerpts(append(context, other), func(file string) (SourceFile, bool) {
		return SourceFile{Src: src}, file == "a"
	})
	var out []string
	for _, e := range got {
		out = append(out, fmt.Sprintf("%s %s:%d-%d %q", e.Kind, e.Span.File, e.Span.StartLine, e.Span.EndLine, e.Text))
	}
	want := []string{`handler a:1-1 "one"`, `source_excerpt a:1-5 "one\ntwo\n\nthree\nfour"`, `source_excerpt a:7-7 "six"`, `source_excerpt b:1-1 "one"`}
	if !slices.Equal(out, want) {
		t.Errorf("merged\n got %q\nwant %q", out, want)
	}
}

// TestRelevantSourceOfAFile: the file without what the place cannot depend on.
// Only a statement that is one function nobody reads, and the statement of
// another entry, are left out.
func TestRelevantSourceOfAFile(t *testing.T) {
	const src = `import sqlite3
# a note
ALLOWED = set()
ALLOWED.add("name")
db = None

def unused():
    return helper_of_unused()

def helper_of_unused():
    return 1

def clean(value):
    return shape(value)

def shape(value):
    return value.strip()

@hook
def before():
    check()

def check():
    pass

class Repo:
    def other(self):
        return 2

def other_entry():
    return db.execute("SELECT 2")

def entry(value):
    return db.execute("SELECT 1" + clean(value))
`
	f := relevantFile(t, src)
	at := strings.LastIndex(src, "db.execute")
	other := strings.Index(src, "def other_entry")
	skip := func(from, to int) bool { return from <= other && other < to }
	blocks, ok := RelevantSource(f, analysis.Span{File: "a.py", StartByte: at, EndByte: at + 10}, skip)
	if !ok {
		t.Fatal("no selection")
	}
	shown := ""
	for _, b := range blocks {
		if b.Text != src[b.Span.StartByte:b.Span.EndByte] || b.Span.StartLine != 1+strings.Count(src[:b.Span.StartByte], "\n") {
			t.Errorf("block %+v is not its source", b.Span)
		}
		shown += b.Text + "\n"
	}
	for _, want := range []string{"import sqlite3", "ALLOWED = set()", `ALLOWED.add("name")`, "db = None", "def clean(value)", "def shape(value)",
		"@hook\ndef before():", "def check():", "class Repo:", "def entry(value)"} {
		if !strings.Contains(shown, want) {
			t.Errorf("left out: %q", want)
		}
	}
	for _, not := range []string{"def unused", "def helper_of_unused", "def other_entry", "# a note"} {
		if strings.Contains(shown, not) {
			t.Errorf("kept: %q", not)
		}
	}
	// What stays is too large: no selection, whatever the size of what is left out.
	large := relevantFile(t, src+"TABLE = [\n"+strings.Repeat("    'a value that the place may depend on',\n", 400)+"]\n")
	if _, ok := RelevantSource(large, analysis.Span{File: "a.py", StartByte: at, EndByte: at + 10}, skip); ok {
		t.Error("a selection over the size limit")
	}
	padded := src
	for i := range 400 {
		padded += fmt.Sprintf("\ndef unused_%03d(text):\n    return text.strip().title()\n", i)
	}
	if blocks, ok := RelevantSource(relevantFile(t, padded), analysis.Span{File: "a.py", StartByte: at, EndByte: at + 10}, skip); !ok || len(padded) < SQLTextExcerptWholeFileLimit {
		t.Errorf("unread functions decide the size: %v, %d blocks, %d bytes", ok, len(blocks), len(padded))
	}
}
