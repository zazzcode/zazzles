package parse

import (
	"strings"
	"testing"
	"unsafe"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Keep the language-specific input and operation readers out of this test.
// The same transfer must work through all three grammars.
func TestOpenCalls(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		grammar                           unsafe.Pointer
		input, transfer, fixed, ambiguous string
	}{
		{"js", js.Language(), "outside", "let [dst]=[outside]; if(flag){dst='a'}; consume(dst)", "const [dst]=['a',outside]; consume(dst)", "const [dst]=[...outside]; consume(dst)"},
		{"php", php.LanguagePHP(), "$outside", "<?php [$dst]=[$outside]; if($flag){$dst='a';} consume($dst);", "<?php [$dst]=['a',$outside]; consume($dst);", "<?php [$dst]=[...$outside]; consume($dst);"},
		{"py", python.Language(), "outside", "dst,tail=outside,1\nif flag: dst='a'\nconsume(dst)", "dst,tail='a',outside\nconsume(dst)", "dst,tail=[*outside]\nconsume(dst)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parser, err := OpenParser(tc.grammar)
			if err != nil {
				t.Fatal(err)
			}
			defer parser.Close()
			scan := func(program string) analysis.AnalysisReport {
				t.Helper()
				src := []byte(program)
				tree := parser.Parse(src, nil)
				defer tree.Close()
				root := tree.RootNode()
				if root.HasError() {
					t.Fatalf("invalid program: %s", program)
				}
				evidence := func(kind string, n *sitter.Node) analysis.Evidence {
					return analysis.Evidence{Kind: kind, Text: n.Utf8Text(src), SHA256: "snapshot", Span: analysis.Span{File: tc.name, StartByte: int(n.StartByte()), EndByte: int(n.EndByte())}}
				}
				r := analysis.AnalysisReport{
					Entries:            []analysis.EntryPoint{{ID: "route", Kind: "http", Location: evidence("entry", root), HTTP: &analysis.HTTPEntryMetadata{Framework: "test"}}},
					DispatchBindings:   []analysis.DispatchBinding{{ID: "dispatch", CallableID: "callable"}},
					Callables:          []analysis.Callable{{ID: "callable", Definition: evidence("body", root)}},
					InvocationContexts: []analysis.InvocationContext{{ID: "context", EntryID: "route", DispatchBindingID: "dispatch"}},
				}
				FindOpenCalls(&r, func(string) OpenSource {
					return OpenSource{Root: root, Source: src, Evidence: evidence,
						Input: func(n *sitter.Node) bool { return n.Utf8Text(src) == tc.input },
						Operation: func(call, fn *sitter.Node) (string, int) {
							if fn != nil && fn.Utf8Text(src) == "consume" {
								return "command_execution_candidate", 0
							}
							return "", 0
						},
					}
				})
				return r
			}
			for _, program := range []string{tc.transfer, tc.ambiguous} {
				r := scan(program)
				if len(r.Uses) != 1 || !r.Uses[0].OpenCall() || r.Uses[0].InputFacts == nil || r.Uses[0].InputFacts.Validate(r.Uses[0].Dependencies) != nil {
					t.Fatalf("%s: %d uses or missing facts", program, len(r.Uses))
				}
			}
			if r := scan(tc.fixed); len(r.Uses) != 0 {
				t.Fatal("a fixed projection created a use")
			}
			deep := strings.Repeat("(", 140) + tc.input + strings.Repeat(")", 140)
			if tc.name == "php" {
				deep = "<?php " + deep + ";"
			}
			if r := scan(deep); len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" {
				t.Fatalf("limit gaps %+v", r.Gaps)
			}
		})
	}
}
