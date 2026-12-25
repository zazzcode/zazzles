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

// relevantPadding is source of at least size bytes: functions that nothing reads,
// with first lines that count for little.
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

// TestRelevantSourceOfAFile: a file up to the limit comes whole. In a larger one
// the statement of a function nobody reads and that of another entry are cut to
// their first lines, and say so.
func TestRelevantSourceOfAFile(t *testing.T) {
	const src = `import sqlite3
# a note
ALLOWED = set()
ALLOWED.add("name")
db = None

def unused():
    return helper_of_unused()

def helper_of_unused(
    first,
):
    return 1

def short(): return 1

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

@route("/other")
@guard(key=1)
def other_entry():
    return db.execute("SELECT 2")

def entry(value):
    return db.execute("SELECT 1" + clean(value))
`
	place := func(src, text string) []analysis.Span {
		at := strings.LastIndex(src, text)
		return []analysis.Span{{File: "a.py", StartByte: at, EndByte: at + len(text)}}
	}
	entries := func(f SourceFile) SourceFile {
		at := strings.Index(string(f.Src), "@route")
		f.Entries = [][2]int{{at, at + strings.Index(string(f.Src[at:]), "\n\ndef entry")}}
		return f
	}
	const operation = "db.execute(\"SELECT 1\""
	blocks, ok := RelevantSource(entries(relevantFile(t, src)), "a.py", place(src, operation), SQLTextExcerptWholeFileLimit)
	if !ok || len(blocks) != 1 || blocks[0].Text != src || blocks[0].ModelText != "" {
		t.Errorf("a small file does not come whole: %v %+v", ok, blocks)
	}
	large := src + relevantPadding(SQLTextExcerptWholeFileLimit)
	blocks, ok = RelevantSource(entries(relevantFile(t, large)), "a.py", place(large, operation), SQLTextExcerptWholeFileLimit)
	if !ok {
		t.Fatal("no selection")
	}
	for i, b := range blocks {
		text, marked := strings.CutSuffix(sentText(b), " "+SQLTextBodyLeftOut)
		if b.Text != large[b.Span.StartByte:b.Span.EndByte] || b.Span.StartLine != 1+strings.Count(large[:b.Span.StartByte], "\n") || text != b.Text {
			t.Errorf("block %+v is not its source: %q", b.Span, sentText(b))
		}
		if i > 0 && blocks[i-1].Span.EndByte >= b.Span.StartByte {
			t.Errorf("block %+v overlaps the one before", b.Span)
		}
		if strings.Contains(text, "padding_") && !marked {
			t.Errorf("cut without a mark: %q", text)
		}
	}
	shown := sentOf(blocks)
	for _, want := range []string{"import sqlite3", "ALLOWED = set()\nALLOWED.add(\"name\")\ndb = None", "def clean(value):\n    return shape(value)\n\ndef shape(value):\n    return value.strip()",
		"@hook\ndef before():\n    check()\n\ndef check():\n    pass", "class Repo:\n    def other(self):\n        return 2", "def entry(value):\n    return db.execute(\"SELECT 1\" + clean(value))",
		"def unused(): [body left out]\n", "def helper_of_unused( [body left out]\n", "def short(): return 1\n", "@route(\"/other\")\n@guard(key=1)\ndef other_entry(): [body left out]\n", "def padding_3(): [body left out]\n"} {
		if !strings.Contains(shown, want) {
			t.Errorf("not shown: %q in\n%s", want, shown)
		}
	}
	for _, not := range []string{"return helper_of_unused()", "SELECT 2", "# a note", "xxx", "return 1 " + SQLTextBodyLeftOut} {
		if strings.Contains(shown, not) {
			t.Errorf("shown: %q", not)
		}
	}
	// What has to stay is too large, or the first lines are.
	for name, more := range map[string]string{
		"statements":  "TABLE = [\n" + strings.Repeat("    'a value that the place may depend on',\n", 400) + "]\n",
		"first lines": strings.Repeat("\ndef f():\n    return 1\n", 700),
	} {
		if _, ok := RelevantSource(relevantFile(t, src+more), "a.py", place(src, operation), SQLTextExcerptWholeFileLimit); ok {
			t.Errorf("%s: a selection over the size limit", name)
		}
	}
	// Two places: the statement of each stays.
	blocks, ok = RelevantSource(relevantFile(t, large), "a.py", append(place(large, operation), place(large, "helper_of_unused()")...), SQLTextExcerptWholeFileLimit)
	if shown := sentOf(blocks); !ok || !strings.Contains(shown, "    return helper_of_unused()") || !strings.Contains(shown, "SELECT 1") {
		t.Errorf("not both places: %v\n%s", ok, shown)
	}
}

// TestAttachSQLTextSourceLimits: the files beside that of the operation share one
// limit. A file on the call path is served before one that is not, then the name
// decides, never the order of the context. What did not fit is stated.
func TestAttachSQLTextSourceLimits(t *testing.T) {
	const filler = "SETTING = 'a value that stays in the file'\n"
	route := "def route(value):\n    # a note\n    return middle(value)\n"
	middle := "def middle(value):\n    return read(value)\n"
	sources := map[string]string{
		"store.py": "def read(value):\n    return run(value)\n",
		// 10,000 bytes each: one fits whole.
		"z_route.py": route + relevantPadding(10000-len(route)),
		"b_check.py": "def check():\n    return 1\n" + strings.Repeat(filler, 230),
		"a_check.py": middle + relevantPadding(10000-len(middle)),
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
	run := func(context []analysis.Evidence, path ...analysis.Evidence) ([]analysis.Evidence, []analysis.Gap) {
		use := analysis.CandidateUse{Sink: at("sink", "store.py", "run(value)"), Context: slices.Clone(context), CallPath: path}
		gaps := AttachSQLTextSource(&use, nil, func(name string) (SourceFile, bool) { f, ok := files[name]; return f, ok })
		return use.Context[len(context):], gaps
	}
	of := func(blocks []analysis.Evidence, file string) []analysis.Evidence {
		return slices.DeleteFunc(slices.Clone(blocks), func(e analysis.Evidence) bool { return e.Span.File != file })
	}
	stated := func(gaps []analysis.Gap) (out []string) {
		for _, g := range gaps {
			if g.Kind != "evidence_omitted_for_size" || !strings.HasPrefix(g.Detail, "The source of "+g.At.File+" was not sent whole") {
				t.Errorf("gap %+v", g)
			}
			out = append(out, g.At.File)
		}
		return out
	}
	path := at("helper_call", "z_route.py", "middle(value)")
	blocks, gaps := run(context, path)
	reversed := slices.Clone(context)
	slices.Reverse(reversed)
	if again, more := run(reversed, path); !reflect.DeepEqual(blocks, again) || !slices.Equal(gaps, more) {
		t.Errorf("the order of the context decides:\n%+v\n%+v", gaps, more)
	}
	if got := of(blocks, "store.py"); len(got) != 1 || got[0].Text != sources["store.py"] {
		t.Errorf("file of the operation: %+v", got)
	}
	if got := of(blocks, "z_route.py"); len(got) != 1 || got[0].Text != sources["z_route.py"] || strings.Contains(got[0].ModelText, "note") {
		t.Errorf("the file on the call path does not come whole with its comments blanked: %d blocks", len(got))
	}
	if shown := sentOf(of(blocks, "a_check.py")); !strings.Contains(shown, middle) || !strings.Contains(shown, "def padding_0(): "+SQLTextBodyLeftOut) || strings.Contains(shown, "xxx") {
		t.Errorf("the second file is not cut to first lines:\n%s", shown)
	}
	// Its statements do not fit. What its place depends on by name still does.
	if shown := sentOf(of(blocks, "b_check.py")); shown != "def check():\n    return 1\n" {
		t.Errorf("the third file:\n%s", shown)
	}
	if got := stated(gaps); !slices.Equal(got, []string{"a_check.py", "b_check.py"}) {
		t.Errorf("stated for %v", got)
	}
	total := 0
	for _, b := range blocks {
		if b.Span.File != "store.py" {
			total += len(sentText(b))
		}
	}
	if total > SQLTextExcerptWholeFileLimit {
		t.Errorf("%d bytes of other files", total)
	}
	// Without the path the names decide: a_check.py comes whole.
	blocks, gaps = run(context)
	if got := of(blocks, "a_check.py"); len(got) != 1 || got[0].Text != sources["a_check.py"] {
		t.Errorf("the first file by name does not come whole: %d blocks", len(got))
	}
	if got := stated(gaps); !slices.Equal(got, []string{"b_check.py", "z_route.py"}) {
		t.Errorf("stated for %v", got)
	}
	// A place that no other evidence shows keeps the lines around it.
	files["wide.py"] = relevantFile(t, "TABLE = [\n"+strings.Repeat("    'a value',\n", 2000)+"]\n")
	sources["wide.py"] = string(files["wide.py"].Src)
	place := at("helper_call", "wide.py", "'a value'")
	place.Span.StartByte += 1000 * len("    'a value',\n")
	place.Span.EndByte, place.Span.StartLine, place.Span.EndLine = place.Span.StartByte+9, 1002, 1002
	blocks, gaps = run(context, place)
	if got := of(blocks, "wide.py"); len(got) != 1 || got[0].Span.StartLine != 942 || got[0].Span.EndLine != 1062 {
		t.Errorf("no lines around the call: %+v", got)
	}
	if got := stated(gaps); !slices.Contains(got, "wide.py") {
		t.Errorf("stated for %v", got)
	}
}
