package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// mapCode says what a variable, a function and an array look like in PHP, for the rule in parse/page_maps.go.
func (f *phpFlow) mapCode() parse.MapCode {
	return parse.MapCode{
		File:     f.module.file,
		Source:   f.module.src,
		Mention:  f.mention,
		Function: phpIsFunction,
		Inner:    phpInner,
		Parts:    f.arrayParts,
		Method: func(n *sitter.Node) (*sitter.Node, bool) {
			for n.Parent() != nil && phpInner(n.Parent()).Id() == phpInner(n).Id() {
				n = n.Parent()
			}
			call := n.Parent()
			if call == nil || call.Kind() != "member_call_expression" && call.Kind() != "nullsafe_member_call_expression" {
				return nil, false
			}
			if object := phpField(call, "object"); object == nil || object.Id() != n.Id() {
				return nil, false
			}
			return call, len(phpArgs(call)) > 0
		},
	}
}

func phpInner(n *sitter.Node) *sitter.Node {
	for n != nil && n.Kind() == "parenthesized_expression" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

func (f *phpFlow) mention(n *sitter.Node) parse.Mention {
	p := n.Parent()
	if name, ok := phpStringLiteral(f.module, n); ok && p != nil && p.Kind() == "argument" && f.isCompact(p.Parent().Parent()) {
		return parse.Mention{Name: name} // compact('q') is ['q' => $q]
	}
	if p == nil {
		return parse.Mention{}
	}
	assigned := p.Kind() == "assignment_expression" && phpField(p, "left") != nil && phpField(p, "left").Id() == n.Id()
	if n.Kind() != "variable_name" {
		if assigned {
			return parse.Mention{Value: phpField(p, "right")}
		}
		return parse.Mention{}
	}
	out := parse.Mention{Name: phpVarName(f.module, n)}
	switch kind := p.Kind(); {
	case assigned:
		out.Gives, out.Value = true, phpField(p, "right")
	case strings.HasSuffix(kind, "_parameter"), kind == "list_literal", kind == "catch_clause", kind == "unset_statement",
		kind == "foreach_statement" && p.NamedChild(0).Id() != n.Id():
		out.Gives = true
	}
	out.Declares = out.Gives
	return out
}

func (f *phpFlow) isCompact(call *sitter.Node) bool {
	return call != nil && call.Kind() == "function_call_expression" && f.callName(call) == "compact" && f.builtin("compact")
}

// arrayParts are the parts of an array that the code writes: ['q' => $q, ...$more] and compact('q').
func (f *phpFlow) arrayParts(n *sitter.Node) ([]parse.MapPart, bool) {
	out := []parse.MapPart{}
	if f.isCompact(n) {
		for _, a := range phpArgs(n) {
			name, _ := phpStringLiteral(f.module, a)
			out = append(out, parse.MapPart{Name: name, Value: a})
		}
		return out, true
	}
	if n == nil || n.Kind() != "array_creation_expression" {
		return nil, false
	}
	for _, p := range parse.Children(n) {
		if p.Kind() != "array_element_initializer" {
			continue
		}
		value := p.NamedChild(p.NamedChildCount() - 1)
		switch {
		case value != nil && value.Kind() == "variadic_unpacking":
			out = append(out, parse.MapPart{Value: value.NamedChild(0), Spread: true})
		case p.NamedChildCount() == 2:
			name, _ := phpStringLiteral(f.module, p.NamedChild(0))
			out = append(out, parse.MapPart{Name: name, Value: value})
		default: // an element without a key
			out = append(out, parse.MapPart{})
		}
	}
	return out, true
}
