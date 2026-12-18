package parse

import (
	"crypto/sha256"
	"fmt"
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
// look-up, an operation that is the whole function names it, an operation
// in an unnamed callback, at the top level or in a
// function whose name of 121 characters cannot be saved names none and adds
// no row, and so does one in another revision of the file, in a file without a
// tree or without a byte range. A use that names a function already and the
// uses before from are left as they are.
func TestAttachFunctions(t *testing.T) {
	src := "const items = [];\nfunction notify(url) {\n  send(url);\n  items.forEach(i => send(i));\n  log(url);\n}\nsend('top');\n" +
		"function " + strings.Repeat("a", 121) + "() { run(x); }\n"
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
	if len(out.Functions) != 1 || out.Functions[0].Name != "notify" || out.Functions[0].Span.StartLine != 2 || out.Functions[0].Span.EndLine != 6 ||
		!strings.HasPrefix(src[out.Functions[0].Span.StartByte:], "function notify") {
		t.Fatalf("rows %+v", out.Functions)
	}
	id := out.Functions[0].ID
	want := map[string]string{"before": "", "first": id, "again": id, "second": id, "callback": "", "top": "", "revision": "", "template": "", "set": "fn:v1:kept", "empty": "", "unsaveable": "", "whole": id}
	for _, u := range out.Uses {
		if u.FunctionID != want[u.ID] {
			t.Errorf("%s: function %q, want %q", u.ID, u.FunctionID, want[u.ID])
		}
	}
	if counts.Lookups != 6 || counts.Reused != 1 || counts.Rows != 1 || counts.Nodes == 0 {
		t.Fatalf("counts %+v", counts)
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
