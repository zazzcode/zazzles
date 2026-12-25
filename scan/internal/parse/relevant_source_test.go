package parse

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	py "github.com/tree-sitter/tree-sitter-python/bindings/go"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The programs of this file are synthetic. None is modelled on a sample application.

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

// relevantPadding is source of at least size bytes: functions that nothing reads.
func relevantPadding(size int) string {
	var b strings.Builder
	for i := 0; b.Len() < size; i++ {
		fmt.Fprintf(&b, "\ndef padding_%d():\n    return '%s'\n", i, strings.Repeat("x", 1000))
	}
	return b.String()
}

func sentOf(blocks []analysis.Evidence) string {
	out := ""
	for _, b := range blocks {
		out += sentText(b) + "\n"
	}
	return out
}

// TestEntryRoutesApart: two entries are apart only when both routes say so.
func TestEntryRoutesApart(t *testing.T) {
	for _, tt := range []struct {
		a, b  EntryRoute
		apart bool
	}{
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/b"}, true},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "POST", Path: "/a"}, true},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "POST", Path: "*"}, true},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/a"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "A/"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "ALL", Path: "/a"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "", Path: "/b"}, true},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{}, false},
		{EntryRoute{}, EntryRoute{}, false},
		{EntryRoute{"GET", "/a", "r"}, EntryRoute{"GET", "/b", "r"}, true},
		{EntryRoute{"GET", "/a", "r"}, EntryRoute{"GET", "/b", "q"}, false},
		{EntryRoute{"GET", "/a", "r"}, EntryRoute{"GET", "/b", ""}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/:b"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/{b}"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/<b>"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/(a|b)"}, false},
		// A parameter takes any one segment.
		{EntryRoute{Method: "GET", Path: "/items/<id>"}, EntryRoute{Method: "GET", Path: "/section7"}, true},
		{EntryRoute{Method: "GET", Path: "/items/<id>"}, EntryRoute{Method: "GET", Path: "/section/7"}, true},
		{EntryRoute{Method: "GET", Path: "/items/<int:id>"}, EntryRoute{Method: "GET", Path: "/items/new"}, false},
		{EntryRoute{Method: "GET", Path: "/items/:id"}, EntryRoute{Method: "GET", Path: "/users/:id"}, true},
		{EntryRoute{Method: "GET", Path: "/<a>/<b>"}, EntryRoute{Method: "GET", Path: "/x/y"}, false},
		{EntryRoute{Method: "GET", Path: "/{a}/x"}, EntryRoute{Method: "GET", Path: "/y/{b}"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/a/<b>"}, true},
		{EntryRoute{Method: "GET", Path: "/"}, EntryRoute{Method: "GET", Path: "/a/b"}, true},
		{EntryRoute{"GET", "/items/<id>", "r"}, EntryRoute{"GET", "/section7", ""}, false},
		// What can take more than a segment, or none, can take any path.
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "/<path:rest>"}, false},
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "/{rest:path}"}, false},
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "/<own:rest>"}, false},
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "*"}, false},
		{EntryRoute{Method: "GET", Path: "/items"}, EntryRoute{Method: "GET", Path: "/items/:id?"}, false},
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "/:rest(.*)"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/%61"}, false},
	} {
		if tt.a.apart(tt.b) != tt.apart || tt.b.apart(tt.a) != tt.apart {
			t.Errorf("%+v and %+v: apart is not %v", tt.a, tt.b, tt.apart)
		}
	}
}

// sliceOf slices a file for the last occurrence of each place. A place is needed
// unless it begins with "~", and it mounts the router when it begins with "^".
func sliceOf(t *testing.T, f SourceFile, entry EntryRoute, limit int, places ...string) (shown string, cut, ok bool) {
	t.Helper()
	var at []sourcePlace
	for _, text := range places {
		text, extra := strings.CutPrefix(text, "~")
		text, mount := strings.CutPrefix(text, "^")
		from := strings.LastIndex(string(f.Src), text)
		if from < 0 {
			t.Fatalf("missing %q", text)
		}
		p := sourcePlace{span: analysis.Span{File: "a.py", StartByte: from, EndByte: from + len(text)}, rank: min(len(at), 1)}
		if extra {
			p.rank = 2
		}
		if mount {
			p.rank, p.kind = 2, "router_mount"
		}
		at = append(at, p)
	}
	f = f.Indexed().opened(at)
	blocks, cut, ok := f.slice("a.py", at, entry, limit)
	size := sentBytes(blocks)
	if line, some := f.notShown("a.py", blocks, nil, SQLTextNamesLimit); ok && some {
		blocks = append(blocks, line)
	}
	end := -1
	for _, b := range blocks {
		if b.Text != string(f.Src[b.Span.StartByte:b.Span.EndByte]) || b.Span.StartLine != 1+strings.Count(string(f.Src[:b.Span.StartByte]), "\n") {
			t.Errorf("block %+v is not its source: %q", b.Span, sentText(b))
		}
		if !strings.HasPrefix(b.ModelText, SQLTextNotShown) {
			if b.Span.StartByte <= end {
				t.Errorf("block %+v overlaps the one before", b.Span)
			}
			end = b.Span.EndByte
		}
	}
	if ok && size > limit {
		t.Errorf("%d bytes, over the limit of %d", size, limit)
	}
	return sentOf(blocks), cut, ok
}

func checkSlice(t *testing.T, shown string, want, not []string) {
	t.Helper()
	for _, text := range want {
		if !strings.Contains(shown, text) {
			t.Errorf("not shown: %q in\n%s", text, shown)
		}
	}
	for _, text := range not {
		if strings.Contains(shown, text) {
			t.Errorf("shown: %q in\n%s", text, shown)
		}
	}
}

// slicedSource has a statement for each reason to send one or not.
const slicedSource = `import sqlite3
# a note
ALLOWED = set()
ALLOWED.add("name")
db = None
SETTINGS = {
    'depth': 1,
}

def unused():
    return helper_of_unused()

def helper_of_unused():
    return 1

def clean(value):
    # a note inside
    return shape(value)

def shape(value):
    return value.strip()

def make(
    first,
):
    app.before(check)
    app.use(db)

def check():
    return 'checked'

@hook
def before():
    ready()

def ready():
    return 'ready'

class Repo:
    limit = 3
    def other(self):
        return db.total
    def another(self):
        return 2

@route("/other")
def other_entry():
    return db.execute("SELECT 2")

@route("/<name>")
def wide_entry():
    # a note in an entry
    return widen(1)

def widen(value):
    return value + 1

def entry(value):
    return db.execute("SELECT 1" + clean(value))
`

const slicedOperation = "db.execute(\"SELECT 1\""

func slicedFile(t *testing.T, src string) SourceFile {
	t.Helper()
	f := relevantFile(t, src)
	f.Comments = SourceComments(f.Root, f.Src, true)
	for _, path := range []string{"/other", "/<name>"} {
		at := strings.Index(src, "@route(\""+path)
		f.Entries = append(f.Entries, EntryStatement{at, at + strings.Index(src[at:], "\n\ndef "), EntryRoute{Method: "GET", Path: path}})
		if next := strings.Index(src[at+1:], "\n\n@route"); path == "/other" && next >= 0 {
			f.Entries[0].To = at + 1 + next
		}
	}
	return f
}

// TestSliceOfAFile: what is sent and what is named, for a small file and for a large
// one.
func TestSliceOfAFile(t *testing.T) {
	entry := EntryRoute{Method: "GET", Path: "/x"}
	small, cut, ok := sliceOf(t, slicedFile(t, slicedSource), entry, SQLTextExcerptWholeFileLimit, slicedOperation)
	if !ok || cut {
		t.Fatalf("no whole slice: %v %v", ok, cut)
	}
	// The table of these tests does not know the members of a class (Reads).
	const names = SQLTextNotShown + "sqlite3, SETTINGS, unused, helper_of_unused, make, check, Repo, limit, other, another, other_entry"
	checkSlice(t, small, []string{
		// Whole: the place, what it reads, what runs, and the entry that may run.
		"def entry(value):\n    return db.execute(\"SELECT 1\" + clean(value))", "db = None", "def clean(value):\n", "    return shape(value)\n\ndef shape(value):\n    return value.strip()",
		"ALLOWED = set()\nALLOWED.add(\"name\")", "@hook\ndef before():\n    ready()\n\ndef ready():\n    return 'ready'",
		"@route(\"/<name>\")\ndef wide_entry():\n", "    return widen(1)\n\ndef widen(value):\n    return value + 1",
		names + "]\n"},
		[]string{"import sqlite3", "'depth'", "def unused", "SELECT 2", "a note", "'checked'", "def make", "class Repo", "/other"})
	large, cut, ok := sliceOf(t, slicedFile(t, slicedSource+relevantPadding(3*SQLTextExcerptWholeFileLimit)), entry, SQLTextExcerptWholeFileLimit, slicedOperation)
	padding := ""
	for i := range strings.Count(relevantPadding(3*SQLTextExcerptWholeFileLimit), "def ") {
		padding += fmt.Sprintf(", padding_%d", i)
	}
	if !ok || cut || strings.Replace(large, padding, "", 1) != small {
		t.Errorf("the size of the file decides: %v %v\n%s", ok, cut, large)
	}
	// A record with no known route can share its request with every entry.
	unknown, _, _ := sliceOf(t, slicedFile(t, slicedSource), EntryRoute{}, SQLTextExcerptWholeFileLimit, slicedOperation)
	checkSlice(t, unknown, []string{"SELECT 2", "return widen(1)"}, nil)
	// Two places: the statement of each is whole.
	both, _, _ := sliceOf(t, slicedFile(t, slicedSource), entry, SQLTextExcerptWholeFileLimit, slicedOperation, "helper_of_unused()\n")
	checkSlice(t, both, []string{"return helper_of_unused()", "SELECT 1", SQLTextNotShown + "sqlite3, SETTINGS, make, check, Repo, limit, other, another, other_entry]\n"}, nil)
	// No selection.
	if _, _, ok := sliceOf(t, slicedFile(t, slicedSource+"def broken(:\n"), entry, SQLTextExcerptWholeFileLimit, slicedOperation); ok {
		t.Error("a selection of a file with a syntax error")
	}
	if _, _, ok := sliceOf(t, slicedFile(t, slicedSource), entry, SQLTextExcerptWholeFileLimit, slicedOperation, "# a note\n"); ok {
		t.Error("a selection without the statement of a place")
	}
}

// TestSliceBudget: what a limit leaves out first: from the end of the order in which each
// statement is followed by what it reads. Each step is named.
func TestSliceBudget(t *testing.T) {
	entry := EntryRoute{Method: "GET", Path: "/x"}
	src := slicedSource // with a body of 500 bytes in the functions that a step cuts
	for _, line := range []string{"    # a note in an entry\n", "    ready()\n", "    # a note inside\n", "    return value.strip()\n", "    return value + 1\n"} {
		src = strings.Replace(src, line, line+"    '"+strings.Repeat("x", 500)+"'\n", 1)
	}
	seen := map[string]bool{}
	for limit := 5000; limit > 0; limit -= 5 {
		shown, cut, ok := sliceOf(t, slicedFile(t, src), entry, limit, slicedOperation, "~def shape")
		if !ok {
			if limit > 1500 {
				t.Errorf("no selection at %d bytes", limit)
			}
			break
		}
		if !strings.Contains(shown, "SELECT 1") || strings.Contains(shown, "a note") {
			t.Fatalf("at %d:\n%s", limit, shown)
		}
		_, names, _ := strings.Cut(shown, SQLTextNotShown)
		state := ""
		for _, part := range []struct{ name, text, label string }{
			{"widen", "    return value + 1", "widen"}, {"entry", "return widen(1)", "wide_entry"}, {"ready", "return 'ready'", "ready"},
			{"hook", "    ready()", "before"}, {"clean", "    return shape(value)", "clean"}, {"shape", "return value.strip()", "shape"}} {
			whole := strings.Contains(shown, part.text)
			if whole {
				state += part.name + " "
			}
			if named := strings.Contains(names, part.label+",") || strings.Contains(names, part.label+"]"); named == whole {
				t.Errorf("at %d %s is whole %v and named %v:\n%s", limit, part.name, whole, named, names)
			}
		}
		seen[state] = true
		if cut == strings.Contains(state, "widen") {
			t.Errorf("at %d cut is %v: %s", limit, cut, state)
		}
	}
	for _, want := range []string{"widen entry ready hook clean shape ", "entry ready hook clean shape ", "ready hook clean shape ", "hook clean shape ", "clean shape ", "clean ", ""} {
		if !seen[want] {
			t.Errorf("no limit leaves %q in %v", want, seen)
		}
	}
	// A needed statement is never cut, however small the limit.
	if _, cut, ok := sliceOf(t, slicedFile(t, src), entry, 100, slicedOperation, "def make("); ok || !cut {
		t.Errorf("needed statements in 100 bytes: %v %v", ok, cut)
	}
}

// TestSliceOfAFunctionThatMounts: which parts of a function are sent for the mount of a
// router in it. Synthetic.
func TestSliceOfAFunctionThatMounts(t *testing.T) {
	const src = "limit = 9\n\ndef unused():\n    return limit\n\n@hook\ndef make(app, size=limit):\n    spare = 1\n    kept = 2\n    app.use(kept)\n    # a note\n    app.mount(one)\n    app.use(two)\n    app.mount(three)\n    app.use(four)\n\nclass Setup:\n    def other(self):\n        return 1\n    def run(self, app):\n        app.use(five)\n        app.mount(six)\n        app.use(seven)\n    def last(self):\n        return 2\n"
	const setup = "class Setup:\n    def other(self):\n        return 1\n    def run(self, app):\n        app.use(five)\n        app.mount(six)\n"
	const run = "    kept = 2\n    app.use(kept)\n    app.mount(one)\n"
	for _, tt := range []struct {
		name   string
		places []string
		want   string
	}{
		{"the first mount", []string{"^app.mount(one)"}, "limit = 9\n@hook\ndef make(app, size=limit):\n" + run + SQLTextNotShown + "unused, make, spare, app.use(two), app.mount(three), app.use(four), Setup, other, run, last]\n"},
		{"the last of two mounts", []string{"^app.mount(one)", "^app.mount(three)"}, "limit = 9\n@hook\ndef make(app, size=limit):\n" + run + "    app.use(two)\n    app.mount(three)\n" + SQLTextNotShown + "unused, make, spare, app.use(four), Setup, other, run, last]\n"},
		{"a middleware after it", []string{"^app.mount(one)", "~app.use(four)"}, ""},
		{"two functions", []string{"^app.mount(one)", "^app.mount(six)"}, "limit = 9\n@hook\ndef make(app, size=limit):\n" + run + setup + "    def last(self):\n        return 2\n" +
			SQLTextNotShown + "unused, make, spare, app.use(two), app.mount(three), app.use(four), Setup, other, run, last, app.use(seven)]\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := relevantFile(t, src)
			f.Comments = SourceComments(f.Root, f.Src, true)
			shown, cut, ok := sliceOf(t, f, EntryRoute{}, SQLTextExcerptWholeFileLimit, tt.places...)
			if tt.want == "" { // a place that is no mount and has no kind keeps the function whole
				checkSlice(t, shown, []string{"    spare = 1\n", "    app.use(four)\n"}, nil)
			} else if shown != tt.want || cut || !ok {
				t.Errorf("%v %v\n got %q\nwant %q", cut, ok, shown, tt.want)
			}
		})
	}
	// Middleware evidence keeps its own statement, wherever it stands. This pins a known
	// limit: here it stands after the mount, where it may not run for the record.
	f := relevantFile(t, src).Indexed()
	place := func(kind, text string) sourcePlace {
		at := strings.Index(src, text)
		return sourcePlace{span: analysis.Span{File: "a.py", StartByte: at, EndByte: at + len(text)}, rank: 2, kind: kind}
	}
	places := []sourcePlace{place("middleware_registration", "app.use(four)"), place("mount_binding", "app.mount(one)")}
	f = f.opened(places)
	blocks, _, _ := f.slice("a.py", places, EntryRoute{}, SQLTextExcerptWholeFileLimit)
	checkSlice(t, sentOf(blocks), []string{run, "    app.use(four)\n"}, []string{"spare", "app.use(two)", "app.mount(three)"})
	// A limit counts what is sent, and leaves out the last of the parts first.
	shown, cut, ok := sliceOf(t, relevantFile(t, src), EntryRoute{}, 400, "^app.mount(three)")
	if !ok || cut {
		t.Errorf("the part does not fit: %v %v\n%s", ok, cut, shown)
	}
	shown, cut, ok = sliceOf(t, relevantFile(t, src), EntryRoute{}, 330, "^app.mount(three)")
	if _, names, _ := strings.Cut(shown, SQLTextNotShown); !ok || !cut || !strings.Contains(shown, "    app.mount(three)\n") || !strings.Contains(names, "app.use(two)") {
		t.Errorf("cut %v %v\n%s", ok, cut, shown)
	}
}

// TestSliceOfANestedMount pins a known limit: a function whose mount is not a statement
// of its own block, or with mounts in two blocks, stays whole, also what follows the
// mount. Synthetic.
func TestSliceOfANestedMount(t *testing.T) {
	for name, src := range map[string]string{
		"a condition":           "def make(app):\n    spare = 1\n    if app.ready:\n        app.mount(one)\n    app.use(late)\n",
		"a try":                 "def make(app):\n    spare = 1\n    try:\n        app.mount(one)\n    except ValueError:\n        pass\n    app.use(late)\n",
		"a loop":                "def make(app):\n    spare = 1\n    for one in app.all:\n        app.mount(one)\n    app.use(late)\n",
		"a callback":            "def make(app):\n    spare = 1\n    def run():\n        app.mount(one)\n    app.use(late)\n",
		"two nested blocks":     "def make(app):\n    spare = 1\n    if app.ready:\n        app.mount(one)\n    else:\n        app.mount(two)\n    app.use(late)\n",
		"its block and another": "def make(app):\n    spare = 1\n    app.mount(one)\n    if app.ready:\n        app.mount(two)\n    app.use(late)\n",
		"two methods":           "class Setup:\n    def make(self, app):\n        app.mount(one)\n        app.use(late)\n    def more(self, app):\n        app.mount(two)\n        app.use(late)\n",
	} {
		t.Run(name, func(t *testing.T) {
			places := []string{"^app.mount(one)"}
			if strings.Contains(src, "app.mount(two)") {
				places = append(places, "^app.mount(two)")
			}
			if shown, cut, ok := sliceOf(t, relevantFile(t, src), EntryRoute{}, SQLTextExcerptWholeFileLimit, places...); shown != src || cut || !ok {
				t.Errorf("%v %v\n got %q\nwant %q", cut, ok, shown, src)
			}
		})
	}
}

// TestSliceIsMonotonic: functions that share a name with the record change only the
// line of names, up to its limit. The hook that decides the answer stays.
func TestSliceIsMonotonic(t *testing.T) {
	whole, last := "", 0
	for n := range 301 {
		src := slicedSource
		for i := range n {
			src += fmt.Sprintf("\ndef helper_%03d():\n    return db.total\n", i)
		}
		shown, cut, ok := sliceOf(t, slicedFile(t, src), EntryRoute{Method: "GET", Path: "/x"}, SQLTextExcerptWholeFileLimit, slicedOperation)
		code, names, _ := strings.Cut(shown, SQLTextNotShown)
		if n == 0 {
			whole = code
		}
		if !ok || cut || code != whole || !strings.Contains(code, "    ready()") {
			t.Fatalf("%d helpers change the source: %v %v\n%s", n, ok, cut, code)
		}
		if grows := len(shown) - last; n > 0 && (grows < 0 || grows > len(", helper_000")+len(", … +1")) || len(names) > SQLTextNamesLimit+20 {
			t.Errorf("%d helpers: %d bytes more, %d bytes of names", n, grows, len(names))
		}
		if n == 140 && strings.Contains(names, "…") {
			t.Errorf("140 names do not fit: %s", names)
		}
		if n == 300 && !strings.Contains(names, ", … +") {
			t.Errorf("the others are not counted: %s", names)
		}
		last = len(shown)
	}
}

// TestSliceNames: a name is an identifier, a route or code before the first string,
// never text of a string or comment, and never long.
func TestSliceNames(t *testing.T) {
	src := "\"\"\"SAFE: a docstring\"\"\"\nimport path, json\nx.note = 'SAFE'\nx.checked = \\\n  'SAFE' # SAFE\nx." + strings.Repeat("long", 30) + " = 1\nrun(1)\n"
	f := relevantFile(t, src)
	f.Comments = SourceComments(f.Root, f.Src, true)
	shown, _, ok := sliceOf(t, f, EntryRoute{}, SQLTextExcerptWholeFileLimit, "run(1)")
	if want := "run(1)\n" + SQLTextNotShown + "path, json, x.note =, x.checked = \\, x." + strings.Repeat("long", 14) + "lo]\n"; !ok || shown != want {
		t.Errorf("got  %q\nwant %q", shown, want)
	}
}

// TestSliceNamesCounted: a name that stands for several statements has their number, and
// a name that does not fit counts each of them. Synthetic.
func TestSliceNamesCounted(t *testing.T) {
	f := relevantFile(t, "run(1)\na = 1\nuse('x')\na = 2\nb = 1\nuse('y')\nuse('z')\n").Indexed()
	blocks := f.blocks("a.py", []sourceLines{{0, len("run(1)")}})
	const all = "a ×2, use( ×3, b, "
	for limit, want := range map[int]string{
		len(all):      "a ×2, use( ×3, b]",
		len(all) - 1:  "a ×2, use( ×3, … +1]",
		len("a ×2, "): "a ×2, … +4]",
		0:             "… +6]",
	} {
		if line, ok := f.notShown("a.py", blocks, nil, limit); !ok || line.ModelText != SQLTextNotShown+want {
			t.Errorf("%d: got %q, want %q", limit, line.ModelText, want)
		}
	}
}

// TestAttachSQLTextSourceLimits: the files beside that of the operation share one
// limit. A file on the call path is served before one that is not, then the name
// decides, never the order of the context. What did not fit is stated.
func TestAttachSQLTextSourceLimits(t *testing.T) {
	const route = "def route(value):\n    # a note\n    return middle(value)\n"
	const middle = "def middle(value):\n    return read(value)\n"
	used := func(size int) string { // statements that run, so that they stay
		out := ""
		for i := 0; len(out) < size; i++ {
			out += fmt.Sprintf("\nnote(\n    'the value %d stays in the file, as this one line does not',\n    # a note\n    'more')\n", i)
		}
		return out
	}
	sources := map[string]string{
		"store.py":   "def read(value):\n    return run(value)\n",
		"z_route.py": route + used(9000),
		"b_check.py": "def check():\n    return 1\n" + used(9000),
		"a_check.py": middle + used(9000),
		"wide.py":    "TABLE = [\n" + strings.Repeat("    'a value', # a note\n", 2000) + "]\n\ndef other():\n    return 1\n",
	}
	files := map[string]SourceFile{}
	for name, src := range sources {
		f := relevantFile(t, src)
		f.Comments = SourceComments(f.Root, f.Src, true)
		files[name] = f
	}
	at := func(kind, file, text string) analysis.Evidence {
		from := strings.Index(sources[file], text)
		if from < 0 {
			t.Fatalf("missing %q in %s", text, file)
		}
		return analysis.Evidence{Kind: kind, Text: text, Span: analysis.Span{File: file, StartLine: 1 + strings.Count(sources[file][:from], "\n"), StartByte: from, EndByte: from + len(text)}}
	}
	context := []analysis.Evidence{at("middleware_handler", "b_check.py", "return 1"), at("helper_definition", "a_check.py", middle[:len(middle)-1]),
		at("handler", "z_route.py", route[:len(route)-1]), at("helper_definition", "store.py", "def read(value):\n    return run(value)")}
	run := func(context []analysis.Evidence, path ...analysis.Evidence) (map[string]string, []string) {
		use := analysis.CandidateUse{Sink: at("sink", "store.py", "run(value)"), Context: slices.Clone(context), CallPath: path}
		gaps := AttachSQLTextSource(&use, nil, EntryRoute{}, func(name string) (SourceFile, bool) { f, ok := files[name]; return f, ok })
		shown, others := map[string]string{}, 0
		for _, b := range use.Context[len(context):] {
			shown[b.Span.File] += sentText(b) + "\n"
			if b.Span.File != "store.py" && b.Text != "" {
				others += sentBytes([]analysis.Evidence{b})
			}
		}
		if others > SQLTextExcerptWholeFileLimit && shown["wide.py"] == "" { // the lines around a place come on top
			t.Errorf("%d bytes of other files", others)
		}
		var stated []string
		for _, g := range gaps {
			if g.Kind != "evidence_omitted_for_size" || !strings.HasPrefix(g.Detail, "The source of "+g.At.File+" was cut to fit") {
				t.Errorf("gap %+v", g)
			}
			stated = append(stated, g.At.File)
		}
		if strings.Contains(fmt.Sprint(shown), "a note") {
			t.Errorf("a comment is shown")
		}
		return shown, stated
	}
	path := at("helper_call", "z_route.py", "middle(value)")
	shown, stated := run(context, path)
	reversed := slices.Clone(context)
	slices.Reverse(reversed)
	if again, more := run(reversed, path); !reflect.DeepEqual(shown, again) || !slices.Equal(stated, more) {
		t.Errorf("the order of the context decides: %v %v", stated, more)
	}
	const more = "\n    'more')"
	if !strings.Contains(shown["z_route.py"], more) || strings.Contains(shown["z_route.py"], SQLTextNotShown) || !strings.Contains(shown["store.py"], "run(value)") {
		t.Errorf("the file on the call path is cut:\n%s", shown["z_route.py"])
	}
	checkSlice(t, shown["a_check.py"], []string{middle[:len(middle)-1]}, nil)
	checkSlice(t, shown["b_check.py"], []string{fmt.Sprintf("%scheck, note( ×%d]\n", SQLTextNotShown, strings.Count(sources["b_check.py"], "\nnote("))}, []string{more})
	if !slices.Equal(stated, []string{"a_check.py", "b_check.py"}) {
		t.Errorf("stated for %v", stated)
	}
	// Without the path the names decide.
	shown, stated = run(context)
	if strings.Contains(shown["a_check.py"], SQLTextNotShown) || !slices.Equal(stated, []string{"b_check.py", "z_route.py"}) {
		t.Errorf("the first file by name is cut; stated for %v", stated)
	}
	// A place that no other evidence shows keeps the lines around it. The statement
	// that they are part of is named with the others.
	place := at("helper_call", "wide.py", "'a value'")
	const line = len("    'a value', # a note\n")
	place.Span.StartByte += 1000 * line
	place.Span.EndByte, place.Span.StartLine, place.Span.EndLine = place.Span.StartByte+9, 1002, 1002
	shown, stated = run(context, place)
	if got := strings.Count(shown["wide.py"], "'a value'"); got != 121 || !strings.HasSuffix(shown["wide.py"], "\n"+SQLTextNotShown+"TABLE, other]\n") {
		t.Errorf("%d lines around the call:\n%s", got, shown["wide.py"])
	}
	if !slices.Contains(stated, "wide.py") {
		t.Errorf("stated for %v", stated)
	}
}

// TestAttachSQLTextSourceStatesOnlyWhatIsMissing: a file has the gap only when code of
// it is in no excerpt. A file with a syntax error is not cut into statements, but a short
// one is still there whole. Blank lines and comments, whose prose the model never gets,
// are no missing code. The gap says that a file was cut to fit only when size decided.
func TestAttachSQLTextSourceStatesOnlyWhatIsMissing(t *testing.T) {
	const store = "def read(value):\n    return run(value)\n"
	const broken = "def broken(:\n"
	far := strings.Repeat("\n", SQLTextExcerptWindowLines+5)
	long := "\ndef other():\n    return 1\n"
	big := strings.Repeat("\nnote(\n    'a value that takes some bytes of the limit of the file')\n", 400)
	for _, c := range []struct{ name, src, want string }{
		{"parsed", store, ""},
		{"parsed, a statement left out by relevance", store + long, ""},
		{"a syntax error, all shown", store + broken, ""},
		{"a syntax error, blank lines and a comment outside", broken + store + far + "# a note\n\n", ""},
		{"a syntax error, a statement outside", broken + store + far + long, "Only a part of store.py is in the excerpts"},
		{"cut to fit", store + big, "The source of store.py was cut to fit"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := relevantFile(t, c.src)
			f.Comments = SourceComments(f.Root, f.Src, true)
			from := strings.Index(c.src, "run(value)")
			line := 1 + strings.Count(c.src[:from], "\n")
			use := analysis.CandidateUse{Sink: analysis.Evidence{Text: "run(value)", Span: analysis.Span{File: "store.py", StartLine: line, EndLine: line, StartByte: from, EndByte: from + len("run(value)")}}}
			gaps := AttachSQLTextSource(&use, nil, EntryRoute{}, func(string) (SourceFile, bool) { return f, true })
			if c.want == "" && len(gaps) > 0 || c.want != "" && (len(gaps) != 1 || !strings.HasPrefix(gaps[0].Detail, c.want) || gaps[0].Kind != "evidence_omitted_for_size") {
				t.Errorf("gaps %+v, want %q", gaps, c.want)
			}
		})
	}
}
