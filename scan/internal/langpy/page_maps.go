package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// mapCode says what a variable, a function and a dictionary look like in Python, for the rule in parse/page_maps.go.
func (f *pythonFlow) mapCode() parse.MapCode {
	m := f.module
	return parse.MapCode{
		File:     m.file,
		Source:   m.src,
		Mention:  func(n *sitter.Node) parse.Mention { return pyMention(m, n) },
		Function: func(n *sitter.Node) bool { return n.Kind() == "function_definition" || n.Kind() == "lambda" },
		Inner:    pyInner,
		Parts:    f.dictParts,
		Method: func(n *sitter.Node) (*sitter.Node, bool) {
			for n.Parent() != nil && pyInner(n.Parent()).Id() == pyInner(n).Id() {
				n = n.Parent()
			}
			member := n.Parent()
			if member == nil || member.Kind() != "attribute" || member.ChildByFieldName("object").Id() != n.Id() {
				return nil, false
			}
			if call := member.Parent(); call != nil && call.Kind() == "call" && call.ChildByFieldName("function").Id() == member.Id() {
				return call, len(pyNamed(call.ChildByFieldName("arguments"))) > 0
			}
			return nil, false
		},
		Object: func(n *sitter.Node) []string { return pyPath(m, n) },
		Step:   func(n *sitter.Node) parse.Step { return pySteps[n.Kind()] },
	}
}

// pySteps are the statements of Python that parse.MapCode.Step asks for.
var pySteps = map[string]parse.Step{
	"block": parse.Block, "match_statement": parse.Block, "except_clause": parse.Block,
	"if_statement": parse.Branch,
	"elif_clause":  parse.Arm, "else_clause": parse.Arm, "case_clause": parse.Arm,
	"for_statement": parse.Loop, "while_statement": parse.Loop,
	"with_statement":   parse.Catches,
	"try_statement":    parse.Try,
	"finally_clause":   parse.Finally,
	"return_statement": parse.Leaves, "raise_statement": parse.Leaves,
	"break_statement":    parse.Breaks,
	"continue_statement": parse.Again,
}

// pyPath is a variable with the fields behind it: page.data.q and page.data['q'] are page, data, q.
func pyPath(m *pythonModule, n *sitter.Node) []string {
	if n = pyInner(n); n == nil {
		return nil
	}
	name := ""
	var object *sitter.Node
	switch n.Kind() {
	case "identifier":
		return []string{pyText(m, n)}
	case "attribute":
		object, name = n.ChildByFieldName("object"), pyText(m, n.ChildByFieldName("attribute"))
	case "subscript":
		object = n.ChildByFieldName("value")
		name, _ = pyLiteral(m, n.ChildByFieldName("subscript"))
	}
	if path := pyPath(m, object); path != nil && name != "" {
		return append(path, name)
	}
	return nil
}

// nameCode says what a text and a call look like, for the rule in parse/page_names.go.
func (f *pythonFlow) nameCode() parse.NameCode {
	return parse.NameCode{
		MapCode: f.mapCode(),
		Text:    func(n *sitter.Node) (string, bool) { text := pyPageText(f.module, n); return text, text != "" },
		Default: func(n *sitter.Node) *sitter.Node { // name or 'list.html'
			if n != nil && n.Kind() == "boolean_operator" && n.ChildByFieldName("operator").Kind() == "or" {
				return n.ChildByFieldName("right")
			}
			return nil
		},
		Call: func(n *sitter.Node) (on *sitter.Node, arguments []*sitter.Node, fixed, ok bool) {
			if n.Kind() != "call" {
				return nil, nil, false, false
			}
			callee := n.ChildByFieldName("function")
			if callee.Kind() == "attribute" {
				on = callee.ChildByFieldName("object")
			}
			return on, pyValues(n.ChildByFieldName("arguments")), f.ofLanguage(callee, maxPageMakers), true
		},
	}
}

// pyValues are the values of arguments, with those that have a name.
func pyValues(arguments *sitter.Node) []*sitter.Node {
	out := pyNamed(arguments)
	for i, a := range out {
		if a.Kind() == "keyword_argument" {
			out[i] = a.ChildByFieldName("value")
		}
	}
	return out
}

func pyNamed(n *sitter.Node) (out []*sitter.Node) {
	for _, c := range parse.Children(n) {
		if c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}

// pyInner is the value without brackets, await, and the stars of show(**data).
func pyInner(n *sitter.Node) *sitter.Node {
	for n != nil && slices.Contains([]string{"parenthesized_expression", "await", "dictionary_splat"}, n.Kind()) && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

func pyMention(m *pythonModule, n *sitter.Node) parse.Mention {
	p := n.Parent()
	if p == nil {
		return parse.Mention{}
	}
	is := func(field string) bool { c := p.ChildByFieldName(field); return c != nil && c.Id() == n.Id() }
	if n.Kind() != "identifier" {
		if p.Kind() == "assignment" && is("left") {
			return parse.Mention{Value: p.ChildByFieldName("right")}
		}
		return parse.Mention{}
	}
	kind := p.Kind()
	if kind == "attribute" && is("attribute") || kind == "keyword_argument" && is("name") {
		return parse.Mention{} // the name of a member or of a parameter
	}
	out := parse.Mention{Name: pyText(m, n)}
	switch {
	case kind == "assignment" && is("left"):
		out.Gives, out.Value = true, p.ChildByFieldName("right")
	case (kind == "function_definition" || kind == "class_definition") && is("name"), kind == "delete_statement", kind == "global_statement", kind == "nonlocal_statement", kind == "augmented_assignment" && is("left"), kind == "named_expression" && is("name"), kind == "aliased_import", kind == "dotted_name" && strings.HasPrefix(p.Parent().Kind(), "import_"):
		out.Rebinds = true
	case strings.HasSuffix(kind, "_parameter") && (is("name") || p.ChildByFieldName("name") == nil), strings.HasSuffix(kind, "_pattern") && !(kind == "as_pattern" && p.NamedChild(0).Id() == n.Id()), strings.HasSuffix(kind, "parameters"),
		kind == "pattern_list", kind == "as_pattern_target", (kind == "for_statement" || kind == "for_in_clause") && is("left"):
		out.Gives = true
	}
	if out.Declares = out.Gives; out.Gives && inClassBody(p) {
		return parse.Mention{} // a field of the class, which the functions in it do not see under this name
	}
	return out
}

func inClassBody(n *sitter.Node) bool {
	for ; n != nil; n = n.Parent() {
		switch n.Kind() {
		case "function_definition", "lambda":
			return false
		case "class_definition":
			return true
		}
	}
	return false
}

// dictParts are the parts of a dictionary that the code writes: { 'q': q, **more } and dict(q=q).
func (f *pythonFlow) dictParts(n *sitter.Node) ([]parse.MapPart, bool) {
	if n == nil {
		return nil, false
	}
	parts := n
	if n.Kind() == "call" && pyText(f.module, n.ChildByFieldName("function")) == "dict" && f.ofLanguage(n.ChildByFieldName("function"), maxPageMakers) {
		parts = n.ChildByFieldName("arguments")
	} else if n.Kind() != "dictionary" {
		return nil, false
	}
	out := []parse.MapPart{}
	for _, p := range pyNamed(parts) {
		if parts != n && p.Kind() != "keyword_argument" {
			return nil, false // dict(row, q=q) has names that the code does not say
		}
		switch p.Kind() {
		case "pair":
			name, _ := pyLiteral(f.module, p.ChildByFieldName("key"))
			out = append(out, parse.MapPart{Name: name, Value: p.ChildByFieldName("value")})
		case "keyword_argument":
			out = append(out, parse.MapPart{Name: pyText(f.module, p.ChildByFieldName("name")), Value: p.ChildByFieldName("value")})
		default: // **more
			out = append(out, parse.MapPart{Value: p, Spread: true})
		}
	}
	return out, true
}
