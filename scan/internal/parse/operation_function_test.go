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
	return func(n *sitter.Node) (bool, string) {
		switch n.Kind() {
		case "function_declaration":
			name := n.ChildByFieldName("name")
			return true, string(src[name.StartByte():name.EndByte()])
		case "arrow_function", "function_expression":
			return true, ""
		}
		return false, ""
	}
}

// TestAttachFunctions gives the uses of one parsed file their function: two
// operations of one function name one row, a repeated operation reuses its
// look-up, an operation in an unnamed callback or at the top level names
// none, and so does one in another revision of the file, in a file without a
// tree or without a byte range. A use that names a function already and the
// uses before from are left as they are.
func TestAttachFunctions(t *testing.T) {
	src := "const items = [];\nfunction notify(url) {\n  send(url);\n  items.forEach(i => send(i));\n  log(url);\n}\nsend('top');\n"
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
	want := map[string]string{"before": "", "first": id, "again": id, "second": id, "callback": "", "top": "", "revision": "", "template": "", "set": "fn:v1:kept", "empty": ""}
	for _, u := range out.Uses {
		if u.FunctionID != want[u.ID] {
			t.Errorf("%s: function %q, want %q", u.ID, u.FunctionID, want[u.ID])
		}
	}
	if counts.Lookups != 4 || counts.Reused != 1 || counts.Rows != 1 || counts.Nodes == 0 {
		t.Fatalf("counts %+v", counts)
	}
	empty := &analysis.AnalysisReport{}
	if _, err := AttachFunctions(empty, 0, nil); err != nil || empty.Functions == nil {
		t.Fatalf("a report without uses has table %v: %v", empty.Functions, err)
	}
}
