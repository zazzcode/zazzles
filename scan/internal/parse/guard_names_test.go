package parse

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The layout of the test file: view holds inner, and helper stands beside them.
var guardNameCallables = map[string][2]int{"view": {100, 400}, "inner": {200, 300}, "helper": {500, 700}}

// testCallables holds a place by the innermost callable of the layout.
func testCallables(file string) Callables {
	return func(place analysis.Span) analysis.Span {
		best := WholeFile(place.File)
		if place.File != file {
			return best
		}
		for _, c := range guardNameCallables {
			if c[0] <= place.StartByte && place.EndByte <= c[1] && c[1]-c[0] < best.EndByte-best.StartByte {
				best = analysis.Span{File: file, StartByte: c[0], EndByte: c[1]}
			}
		}
		return best
	}
}

// A guard counts for a path only through a name that the path has where the guard stands.
func TestGuardCountsThroughANameOfItsOwnCallable(t *testing.T) {
	at := func(file string, start int) analysis.Span {
		return analysis.Span{File: file, StartByte: start, EndByte: start + 5}
	}
	type binding struct {
		kind, text, file string
		start            int
	}
	for _, tc := range []struct {
		name      string
		bound     []binding
		guardFile string
		guardAt   int
		guard     string
		derived   map[string][]string // callable, or "" for the whole file, to names
		want      string
	}{
		{"bound in the callable of the guard", []binding{{"assignment", "item = source", "", 110}}, "", 150, "item not in LIST", nil, "guarded"},
		{"bound as a parameter of the callable of the guard", []binding{{"argument_to_parameter", "item", "", 510}}, "", 550, "item not in LIST", nil, "guarded"},
		{"bound only in another callable", []binding{{"assignment", "other = source", "", 110}, {"argument_to_parameter", "item", "", 510}}, "", 150, "item not in LIST", nil, "raw"},
		{"bound only in a later callable of the path", []binding{{"argument_to_parameter", "item", "", 510}, {"value_reference", "item", "", 520}}, "", 150, "item not in LIST", nil, "raw"},
		{"bound in the callable around the guard", []binding{{"assignment", "item = source", "", 110}}, "", 250, "item not in LIST", nil, "guarded"},
		{"bound in a callable inside, and the guard stands outside", []binding{{"assignment", "item = source", "", 210}}, "", 150, "item not in LIST", nil, "raw"},
		{"bound outside every callable", []binding{{"assignment", "item = source", "", 10}}, "", 550, "item not in LIST", nil, "guarded"},
		{"bound in another file", []binding{{"assignment", "item = source", "other", 110}}, "", 150, "item not in LIST", nil, "raw"},
		{"guard in a file that was not parsed", []binding{{"assignment", "item = source", "other", 110}}, "other", 150, "item not in LIST", nil, "guarded"},
		{"guard that names another value", []binding{{"assignment", "item = source", "", 110}}, "", 150, "other not in LIST", nil, "raw"},
		{"a field of an object, bound in another callable", []binding{{"assignment", "self.item = source", "", 510}}, "", 150, "self.item not in LIST", nil, "guarded"},
		{"a field of an object, bound in another file", []binding{{"assignment", "box->item = source", "other", 110}}, "", 150, "box->item not in LIST", nil, "guarded"},
		{"an element, bound in another callable", []binding{{"assignment", "row[0] = source", "", 510}}, "", 150, "row[0] not in LIST", nil, "guarded"},
		{"a field with a space before the member", []binding{{"assignment", "self . item = source", "", 510}}, "", 150, "self . item not in LIST", nil, "guarded"},
		{"a field with a line break before the member", []binding{{"value_reference", "box\n  .item", "", 510}}, "", 150, "box\n  .item not in LIST", nil, "guarded"},
		{"an expression that starts with a keyword", []binding{{"value_reference", "await item", "", 510}}, "", 150, "await item", nil, "guarded"},
		{"a variable with a type and a default, bound in another callable", []binding{{"argument_to_parameter", "item: str = None", "", 510}}, "", 150, "item not in LIST", nil, "raw"},
		{"one variable of several, bound in another callable", []binding{{"assignment", "item, other = source", "", 510}}, "", 150, "item not in LIST", nil, "raw"},
		{"a request input that another callable reads again", []binding{{"field_projection", "request.args['item']", "", 510}}, "", 150, "request.args['item'] not in LIST", nil, "guarded"},
		{"derived in the scope of the guard", []binding{{"assignment", "item = source", "", 110}}, "", 150, "clean not in LIST", map[string][]string{"view": {"clean"}}, "guarded"},
		{"derived in another scope", []binding{{"assignment", "item = source", "", 110}}, "", 150, "clean not in LIST", map[string][]string{"helper": {"clean"}}, "raw"},
		{"derived in a scope around the guard", []binding{{"assignment", "item = source", "", 110}}, "", 250, "clean not in LIST", map[string][]string{"view": {"clean"}}, "guarded"},
		{"derived for the whole file", []binding{{"assignment", "item = source", "", 10}}, "", 550, "clean not in LIST", map[string][]string{"": {"clean"}}, "guarded"},
	} {
		// The same facts give the same answer under the file name of each language.
		for _, ext := range []string{".py", ".js", ".ts", ".php", ".java"} {
			file := "app" + ext
			named := func(f string) string {
				if f == "" {
					return file
				}
				return f + ext
			}
			dep := analysis.Dependency{Source: analysis.Evidence{Kind: "input_source", Text: "request.input", Span: at(file, 20)}}
			for _, b := range tc.bound {
				dep.Transfers = append(dep.Transfers, analysis.Evidence{Kind: b.kind, Text: b.text, Span: at(named(b.file), b.start)})
			}
			var scopes []ScopeNames
			for callable, names := range tc.derived {
				scope := WholeFile(file)
				if c, ok := guardNameCallables[callable]; ok {
					scope = analysis.Span{File: file, StartByte: c[0], EndByte: c[1]}
				}
				scopes = append(scopes, ScopeNames{Scope: scope, Names: names})
			}
			u := &analysis.CandidateUse{Dependencies: []analysis.Dependency{dep}}
			paths := []analysis.CommandPath{{Dependency: 0, Operand: "operand", Protection: "raw"}}
			c := &analysis.Completeness{Evidence: map[string][]analysis.Evidence{}}
			guards := []analysis.Evidence{{Kind: "branch_false_precondition", Text: tc.guard, Span: at(named(tc.guardFile), tc.guardAt)}}
			counts := FinishOperandPaths(u, paths, c, guards, []int{7}, [][]ScopeNames{scopes}, GapTouchesDependency, testCallables(file))
			if len(counts) != 1 || counts[0] != (tc.want == "guarded") {
				t.Errorf("%s, %s: the guard counts %v with protection %q", tc.name, ext, counts, tc.want)
			}
			if paths[0].Protection != tc.want {
				t.Errorf("%s, %s: protection %q, want %q", tc.name, ext, paths[0].Protection, tc.want)
			}
			if controls := len(paths[0].Controls); (controls == 1) != (tc.want == "guarded") {
				t.Errorf("%s, %s: %d controls with protection %q", tc.name, ext, controls, tc.want)
			}
			if len(c.Evidence["guard"]) != 1 {
				t.Errorf("%s, %s: the guard is no longer shown as evidence", tc.name, ext)
			}
		}
	}
}

// The innermost callable holds a place, a callable is held from outside, and
// what no callable holds belongs to the whole file.
func TestCallableIndexFindsTheHolder(t *testing.T) {
	for name, tt := range map[string]struct {
		language *sitter.Language
		source   string
		kinds    string
		want     map[string]string // text of a place to the first line of its holder
	}{
		"python": {sitter.NewLanguage(python.Language()),
			"top = 1\ndef outer(a):\n    mid = a\n    def nested(b):\n        deep = b\n    run = lambda c: last(c)\n",
			"function_definition lambda",
			map[string]string{"top = 1": "", "mid = a": "def outer(a):", "deep = b": "def nested(b):", "last(c)": "lambda c: last(c)",
				"def nested(b):\n        deep = b": "def outer(a):", "lambda c: last(c)": "def outer(a):"}},
		"javascript": {sitter.NewLanguage(js.Language()),
			"const top = 1;\nfunction outer(a) {\n  const mid = a;\n  const nested = (b) => { const deep = b; };\n}\nclass Box { open(c) { const held = c; } }\n",
			"function_declaration arrow_function method_definition",
			map[string]string{"top = 1": "", "mid = a": "function outer(a) {", "deep = b": "(b) => { const deep = b; }", "held = c": "open(c) { const held = c; }",
				"(b) => { const deep = b; }": "function outer(a) {"}},
	} {
		t.Run(name, func(t *testing.T) {
			parser := sitter.NewParser()
			defer parser.Close()
			if err := parser.SetLanguage(tt.language); err != nil {
				t.Fatal(err)
			}
			tree := parser.Parse([]byte(tt.source), nil)
			defer tree.Close()
			callable := func(n *sitter.Node) bool { return strings.Contains(" "+tt.kinds+" ", " "+n.Kind()+" ") }
			index := NewCallableIndex("f", tree.RootNode(), callable)
			for place, want := range tt.want {
				start := strings.Index(tt.source, place)
				if start < 0 {
					t.Fatalf("%q is not in the source", place)
				}
				got := index.At(analysis.Span{File: "f", StartByte: start, EndByte: start + len(place)})
				if want == "" {
					if got != WholeFile("f") {
						t.Errorf("%q is held by %+v, want the whole file", place, got)
					}
					continue
				}
				if text := tt.source[got.StartByte:min(got.EndByte, len(tt.source))]; !strings.HasPrefix(text, want) {
					t.Errorf("%q is held by %q, want %q", place, text, want)
				}
			}
			// A place that reaches past the end of the file is in no callable.
			if got := index.At(analysis.Span{File: "f", StartByte: 0, EndByte: len(tt.source) + 9}); got != WholeFile("f") {
				t.Errorf("a place past the end of the file is held by %+v", got)
			}
		})
	}
}
