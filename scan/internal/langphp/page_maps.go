package langphp

import (
	"bytes"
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

// nameCode says what a text and a call look like, for the rule in parse/page_names.go.
func (f *phpFlow) nameCode() parse.NameCode {
	return parse.NameCode{
		MapCode: f.mapCode(),
		Text:    func(n *sitter.Node) (string, bool) { text := phpPageText(f.module, n); return text, text != "" },
		Call: func(n *sitter.Node) (on *sitter.Node, arguments []*sitter.Node, fixed, ok bool) {
			switch n.Kind() {
			case "function_call_expression":
				name := f.callName(n)
				fixed = phpBuiltinFunction(name) && f.builtin(strings.TrimPrefix(name, `\`))
			case "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
				fixed = f.languageObject(n, maxPageMakers)
			default:
				return nil, nil, false, false
			}
			for _, a := range phpArguments(f.module, phpField(n, "arguments")) {
				arguments = append(arguments, a.value)
			}
			return phpField(n, "object"), arguments, fixed, true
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
	if name, ok := phpStringLiteral(f.module, n); ok && p != nil && p.Kind() == "argument" {
		switch call := p.Parent().Parent(); {
		case f.isCompact(call):
			return parse.Mention{Name: name} // compact('q') is ['q' => $q]
		case f.callName(call) == "define" && phpArgs(call)[0].Id() == n.Id() && len(phpArgs(call)) > 1:
			return parse.Mention{Name: phpConstant + name, Gives: true, Value: phpArgs(call)[1]}
		}
	}
	if p == nil {
		return parse.Mention{}
	}
	assigned := p.Kind() == "assignment_expression" && phpField(p, "left") != nil && phpField(p, "left").Id() == n.Id()
	if n.Kind() == "name" && p.Kind() != "variable_name" { // PAGE after const PAGE = 'list.tpl'
		out := parse.Mention{Name: phpConstant + phpText(f.module, n)}
		if p.Kind() == "const_element" && p.NamedChild(0).Id() == n.Id() {
			if p.Parent().Parent().Kind() == "declaration_list" {
				return parse.Mention{} // of a class
			}
			out.Gives, out.Value = true, p.NamedChild(1)
		}
		return out
	}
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
	case (kind == "augmented_assignment_expression" || kind == "reference_assignment_expression") && phpField(p, "left") != nil && phpField(p, "left").Id() == n.Id(),
		strings.HasSuffix(kind, "_parameter"), kind == "list_literal", kind == "catch_clause", kind == "unset_statement",
		kind == "foreach_statement" && p.NamedChild(0).Id() != n.Id(), kind == "pair" && p.Parent().Kind() == "foreach_statement":
		out.Gives = true
	case kind == "by_ref", kind == "reference_assignment_expression", kind == "argument" && f.set.takesReference(f.callName(p.Parent().Parent())):
		out.Rebinds = true
	}
	out.Declares = out.Gives
	return out
}

// phpConstant stands before the name of a constant, which is another name than that of a variable.
const phpConstant = "const "

// takesReference reports the name of a function or a method of the project that takes a parameter by reference, as in
// function choose(&$page), so that it can give the variable of the call another value.
func (s *phpSet) takesReference(name string) bool {
	if s.byReference == nil {
		s.byReference = map[string]bool{}
		for _, m := range s.modules {
			if !bytes.Contains(m.src, []byte("&")) {
				continue
			}
			phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
				if n.Kind() != "reference_modifier" {
					return
				}
				if name := phpField(n.Parent().Parent().Parent(), "name"); name != nil {
					s.byReference[phpText(m, name)] = true
				}
			})
		}
	}
	return s.byReference[name[strings.LastIndexByte(name, '\\')+1:]]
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
