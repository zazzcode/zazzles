package parse

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// testCallableLabel names a JavaScript function declaration by its name and
// leaves every other function without one, enough to test the neutral walk.
func testCallableLabel(src []byte) CallableLabel {
	return func(n *sitter.Node) (Callable, bool) {
		c := Callable{Parameters: n.ChildByFieldName("parameters"), Body: n.ChildByFieldName("body")}
		switch n.Kind() {
		case "function_declaration":
			name := n.ChildByFieldName("name")
			c.Label = string(src[name.StartByte():name.EndByte()])
		case "arrow_function", "function_expression":
		default:
			return Callable{}, false
		}
		return c, true
	}
}

// TestAttachFunctions gives the uses of one parsed file their function: two
// operations of one function name one row, a repeated operation reuses its
// look-up, an operation that is the whole function names it, an operation in
// a callback without a name names a row of its own, with the callback's range
// and the label of its file and line, never the function around it. Two
// callbacks on one line are two rows with one label. An operation at the top
// level, in a callback with a syntax error or in a function whose name of 121
// characters cannot be saved names none and adds
// no row, and so does one in another revision of the file, in a file without a
// tree or without a byte range. A use that names a function already and the
// uses before from are left as they are.
func TestAttachFunctions(t *testing.T) {
	src := "const items = [];\nfunction notify(url) {\n  send(url);\n  items.forEach(i => send(i));\n  log(url);\n}\nsend('top');\n" +
		"function " + strings.Repeat("a", 121) + "() { run(x); }\n" +
		"use(() => { one(1); two(2); }, () => { three(3); });\nuse(() => { four(4); let = ; });\n"
	parser, err := OpenParser(js.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	tree := parser.Parse([]byte(src), nil)
	defer tree.Close()
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(src)))
	use := func(id, text, file, sha string) analysis.CandidateUse {
		start := strings.Index(src, text)
		return analysis.CandidateUse{ID: id, Sink: analysis.Evidence{SHA256: sha, Span: analysis.Span{File: file, StartByte: start, EndByte: start + len(text)}}}
	}
	out := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{
		use("before", "send(url)", "lib/notify.js", digest),
		use("first", "send(url)", "lib/notify.js", digest),
		use("again", "send(url)", "lib/notify.js", digest),
		use("second", "log(url)", "lib/notify.js", digest),
		use("callback", "send(i)", "lib/notify.js", digest),
		use("top", "send('top')", "lib/notify.js", digest),
		use("revision", "send(url)", "lib/notify.js", strings.Repeat("0", 64)),
		use("template", "send(url)", "views/page.html", digest),
		use("set", "log(url)", "lib/notify.js", digest),
		{ID: "empty", Sink: analysis.Evidence{SHA256: digest, Span: analysis.Span{File: "lib/notify.js", StartByte: 40, EndByte: 40}}},
		use("unsaveable", "run(x)", "lib/notify.js", digest),
		use("whole", src[strings.Index(src, "function notify"):strings.Index(src, "\nsend('top')")], "lib/notify.js", digest),
		use("one", "one(1)", "lib/notify.js", digest),
		use("two", "two(2)", "lib/notify.js", digest),
		use("three", "three(3)", "lib/notify.js", digest),
		use("broken", "four(4)", "lib/notify.js", digest),
	}}
	out.Uses[8].FunctionID = "fn:v1:kept"
	counts, err := AttachFunctions(out, 1, func(file string) (FunctionSource, bool) {
		if file != "lib/notify.js" {
			return FunctionSource{}, false
		}
		return FunctionSource{Root: tree.RootNode(), SHA256: digest, Label: testCallableLabel([]byte(src))}, true
	})
	if err != nil {
		t.Fatal(err)
	}
	ids, parents := map[string]string{}, map[string]string{}
	for _, f := range out.Functions {
		text := src[f.Span.StartByte:f.Span.EndByte]
		ids[f.Name+" "+text] = f.ID
		if f.ID != analysis.FunctionID("lib/notify.js", digest, f.Span.StartByte, f.Span.EndByte) || f.SHA256 != digest {
			t.Errorf("row %+v", f)
		}
		parents[f.ID] = f.ParentID
	}
	const line9 = "function (no name) (lib/notify.js:9) "
	id := ids["notify "+src[strings.Index(src, "function notify"):strings.Index(src, "\nsend('top')")]]
	callback, first, second := ids["function (no name) (lib/notify.js:4) i => send(i)"], ids[line9+"() => { one(1); two(2); }"], ids[line9+"() => { three(3); }"]
	if len(out.Functions) != 4 || id == "" || callback == "" || first == "" || second == "" || first == second {
		t.Fatalf("rows %+v", out.Functions)
	}
	if parents[callback] != id || parents[id]+parents[first]+parents[second] != "" {
		t.Errorf("functions around the rows: %v, want notify around the callback in it only", parents)
	}
	want := map[string]string{"before": "", "first": id, "again": id, "second": id, "callback": callback, "top": "", "revision": "", "template": "", "set": "fn:v1:kept", "empty": "", "unsaveable": "", "whole": id,
		"one": first, "two": first, "three": second, "broken": ""}
	for _, u := range out.Uses {
		if u.FunctionID != want[u.ID] {
			t.Errorf("%s: function %q, want %q", u.ID, u.FunctionID, want[u.ID])
		}
	}
	if counts.Lookups != 10 || counts.Reused != 1 || counts.Rows != 4 || counts.Nodes == 0 {
		t.Fatalf("counts %+v", counts)
	}
	// The callback of a function entry gets a row, with the function around it, also when the
	// entry reaches only an operation elsewhere. The function of an entry that has none
	// around it gets no row for that.
	entry := func(id, text, signature string) analysis.EntryPoint {
		at := use("", text, "lib/notify.js", digest).Sink
		at.Span.EndByte = at.Span.StartByte + len(signature)
		return analysis.EntryPoint{ID: id, Kind: analysis.FunctionEntryKind, Location: at}
	}
	top := func(entry string) analysis.CandidateUse {
		u := use(entry, "send('top')", "lib/notify.js", digest)
		u.EntryID = entry
		return u
	}
	out = &analysis.AnalysisReport{Entries: []analysis.EntryPoint{entry("callback", "i => send(i)", "i"), entry("function", "function notify", "function notify(url)"), entry("unused", "() => { one(1)", "()")},
		Uses: []analysis.CandidateUse{top("callback"), top("function")}}
	if _, err := AttachFunctions(out, 0, func(string) (FunctionSource, bool) {
		return FunctionSource{Root: tree.RootNode(), SHA256: digest, Label: testCallableLabel([]byte(src))}, true
	}); err != nil {
		t.Fatal(err)
	}
	if len(out.Functions) != 2 || !slices.ContainsFunc(out.Functions, func(f analysis.EnclosingFunction) bool { return f.ID == callback && f.ParentID == id }) {
		t.Errorf("rows for the function entries: %+v, want the callback and notify", out.Functions)
	}
	empty := &analysis.AnalysisReport{}
	if _, err := AttachFunctions(empty, 0, nil); err != nil || empty.Functions == nil {
		t.Fatalf("a report without uses has table %v: %v", empty.Functions, err)
	}
}

// TestNameTarget pins the two bounds of a name target: a label of 120
// characters is a name and one of 121 is none, and a target past 480 bytes
// is given up at that point, so a long target costs no more than a short one.
func TestNameTarget(t *testing.T) {
	parser, err := OpenParser(js.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	left := func(src string) (*sitter.Node, *sitter.Tree) {
		tree := parser.Parse([]byte(src), nil)
		return tree.RootNode().Child(0).Child(0).ChildByFieldName("left"), tree
	}
	name := func(kind, _ string) bool { return kind == "identifier" || kind == "property_identifier" || kind == "." }
	for _, c := range []struct {
		target, want string
	}{
		{strings.Repeat("a", 120), strings.Repeat("a", 120)},
		{strings.Repeat("a", 121), ""},
		{"o." + strings.Repeat("b", 118), "o." + strings.Repeat("b", 118)},
		{"o." + strings.Repeat("b", 119), ""},
	} {
		src := c.target + " = () => {};"
		n, tree := left(src)
		got, ok := NameTarget(n, []byte(src), name)
		tree.Close()
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%d characters: %q %v, want %q", len(c.target), got, ok, c.want)
		}
	}
	src := strings.Repeat("o.", 1000) + "x = () => {};"
	n, tree := left(src)
	defer tree.Close()
	tokens := 0
	if got, ok := NameTarget(n, []byte(src), func(kind, prev string) bool { tokens++; return name(kind, prev) }); ok || got != "" {
		t.Fatalf("a target of 2001 tokens: %q", got)
	}
	if tokens > nameTargetBytes+1 {
		t.Fatalf("a target of 2001 tokens read %d of them, past the bound of %d bytes", tokens, nameTargetBytes)
	}
}
