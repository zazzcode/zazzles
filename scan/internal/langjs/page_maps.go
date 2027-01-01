package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// mapCode says what a variable, a function and an object look like in JavaScript and TypeScript, for the rule in
// parse/page_maps.go.
func (f *flow) mapCode() parse.MapCode {
	src := f.module.src
	return parse.MapCode{
		File:     f.module.file,
		Source:   src,
		Mention:  func(n *sitter.Node) parse.Mention { return jsMention(n, src) },
		Function: aFunction,
		Inner:    jsInner,
		Parts:    func(n *sitter.Node) ([]parse.MapPart, bool) { return objectParts(n, src) },
		Method: func(n *sitter.Node) (*sitter.Node, bool) {
			for n.Parent() != nil && n.Parent().Kind() != "member_expression" && jsInner(n.Parent()).Id() == jsInner(n).Id() {
				n = n.Parent()
			}
			member := n.Parent()
			if member == nil || member.Kind() != "member_expression" || member.ChildByFieldName("object").Id() != n.Id() {
				return nil, false
			}
			if call := member.Parent(); call != nil && call.Kind() == "call_expression" && call.ChildByFieldName("function").Id() == member.Id() {
				return call, len(namedChildren(call.ChildByFieldName("arguments"))) > 0
			}
			return nil, false
		},
		Object: func(n *sitter.Node) []string { return jsPath(n, src) },
		Step:   func(n *sitter.Node) parse.Step { return jsSteps[n.Kind()] },
	}
}

// jsSteps are the statements of JavaScript that parse.MapCode.Step asks for.
var jsSteps = map[string]parse.Step{
	"labeled_statement": parse.Block, "statement_block": parse.Block, "catch_clause": parse.Block,
	"if_statement":  parse.Branch,
	"else_clause":   parse.Arm,
	"for_statement": parse.Loop, "for_in_statement": parse.Loop, "while_statement": parse.Loop, "do_statement": parse.Loop,
	"switch_statement": parse.Switch,
	"try_statement":    parse.Try,
	"finally_clause":   parse.Finally,
	"return_statement": parse.Leaves, "throw_statement": parse.Leaves,
	"break_statement":    parse.Breaks,
	"continue_statement": parse.Again,
}

// jsPath is a variable or this with the fields behind it: ctx.state.q and ctx.state['q'] are ctx, state, q.
func jsPath(n *sitter.Node, src []byte) []string {
	if n = unwrapTS(n); n == nil {
		return nil
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier", "this":
		return []string{n.Utf8Text(src)}
	case "member_expression", "subscript_expression":
		path := jsPath(n.ChildByFieldName("object"), src)
		if path == nil {
			return nil
		}
		if property := n.ChildByFieldName("property"); property != nil {
			return append(path, property.Utf8Text(src))
		}
		if text, ok := stringLiteral(n.ChildByFieldName("index"), src); ok {
			return append(path, text)
		}
	}
	return nil
}

// nameCode says what a text and a call look like, for the rule in parse/page_names.go.
func (f *flow) nameCode() parse.NameCode {
	module := func(callee *sitter.Node) bool { // the name of a module is no page
		return callee != nil && (callee.Kind() == "import" || callee.Utf8Text(f.module.src) == analysispacks.JSRequire)
	}
	return parse.NameCode{
		MapCode: f.mapCode(),
		Text: func(n *sitter.Node) (string, bool) {
			text := f.pageText(n)
			return text, text != "" && !module(calleeOf(n))
		},
		Default: func(n *sitter.Node) *sitter.Node { return jsDefault(n, f.module.src) },
		Call: func(n *sitter.Node) (on *sitter.Node, arguments []*sitter.Node, fixed, ok bool) {
			callee := calleeOf(n)
			if n.Kind() != "call_expression" && n.Kind() != "new_expression" || callee == nil || module(callee) {
				return nil, nil, false, false
			}
			if callee.Kind() == "member_expression" {
				on = callee.ChildByFieldName("object")
			}
			if on != nil && f.request != "" && on.Utf8Text(f.module.src) == f.request {
				return nil, nil, false, false // req.get('list') reads a header, which the reader does not count as a request value
			}
			return on, namedChildren(n.ChildByFieldName("arguments")), f.languageCallee(callee), true
		},
	}
}

// jsDefault is b in a || b and a ?? b, or nil.
func jsDefault(n *sitter.Node, src []byte) *sitter.Node {
	if n != nil && n.Kind() == "binary_expression" {
		if op := n.ChildByFieldName("operator").Utf8Text(src); op == "||" || op == "??" {
			return n.ChildByFieldName("right")
		}
	}
	return nil
}

func jsInner(n *sitter.Node) *sitter.Node {
	for n = unwrapTS(n); n != nil && n.Kind() == "await_expression"; {
		n = unwrapTS(n.NamedChild(0))
	}
	return n
}

func namedChildren(n *sitter.Node) (out []*sitter.Node) {
	for _, c := range parse.Children(n) {
		if c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}

func jsMention(n *sitter.Node, src []byte) parse.Mention {
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
	default:
		if p := n.Parent(); p != nil && (p.Kind() == "assignment_expression" || p.Kind() == "variable_declarator") && p.NamedChild(0).Id() == n.Id() {
			return parse.Mention{Value: p.NamedChild(p.NamedChildCount() - 1)}
		}
		return parse.Mention{}
	}
	out, p := parse.Mention{Name: n.Utf8Text(src)}, n.Parent()
	if p == nil {
		return out
	}
	is := func(field string) bool { c := p.ChildByFieldName(field); return c != nil && c.Id() == n.Id() }
	switch kind := p.Kind(); {
	case kind == "variable_declarator" && is("name"):
		out.Gives, out.Declares, out.Value = true, true, p.ChildByFieldName("value")
	case kind == "assignment_expression" && is("left"):
		out.Gives, out.Value = true, p.ChildByFieldName("right")
	case kind == "augmented_assignment_expression" && is("left"), (kind == "function_declaration" || kind == "class_declaration") && is("name"), strings.HasPrefix(kind, "import_"):
		out.Rebinds = true
	case strings.HasSuffix(kind, "_pattern"), strings.HasSuffix(kind, "_parameter"), kind == "formal_parameters", aFunction(p) && is("parameter"),
		kind == "catch_clause", kind == "for_in_statement" && is("left"):
		out.Gives, out.Declares = true, true
	}
	return out
}

// objectParts are the parts of an object that the code writes.
func objectParts(n *sitter.Node, src []byte) ([]parse.MapPart, bool) {
	if n == nil || n.Kind() != "object" {
		return nil, false
	}
	out := []parse.MapPart{}
	for _, p := range namedChildren(n) {
		switch p.Kind() {
		case "pair":
			key, part := p.ChildByFieldName("key"), parse.MapPart{Value: p.ChildByFieldName("value")}
			if slices.Contains([]string{"property_identifier", "string", "number"}, key.Kind()) {
				part.Name = strings.Trim(key.Utf8Text(src), "\"'")
			}
			out = append(out, part)
		case "shorthand_property_identifier":
			out = append(out, parse.MapPart{Name: p.Utf8Text(src), Value: p})
		case "spread_element":
			out = append(out, parse.MapPart{Value: p.NamedChild(0), Spread: true})
		default: // a method, or [name]() { }
			out = append(out, parse.MapPart{})
		}
	}
	return out, true
}
