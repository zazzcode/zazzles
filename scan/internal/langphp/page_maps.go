package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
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
		Object: f.phpPath,
		Step: func(n *sitter.Node) parse.Step {
			if phpExitCall(f.module, n) || n.Kind() == "expression_statement" && strings.EqualFold(phpText(f.module, n.NamedChild(0)), analysispacks.PHPDie) {
				return parse.Leaves // die("x"); die;
			}
			return phpSteps[n.Kind()]
		},
	}
}

// phpSteps are the statements of PHP that parse.MapCode.Step asks for.
var phpSteps = map[string]parse.Step{
	"compound_statement": parse.Block, "colon_block": parse.Block, "expression_statement": parse.Block, "catch_clause": parse.Block,
	"if_statement": parse.Branch,
	"else_clause":  parse.Arm, "else_if_clause": parse.Arm,
	"for_statement": parse.Loop, "foreach_statement": parse.Loop, "while_statement": parse.Loop, "do_statement": parse.Loop,
	"switch_statement": parse.Switch,
	"try_statement":    parse.Try,
	"finally_clause":   parse.Finally,
	"return_statement": parse.Leaves, "throw_expression": parse.Leaves, "exit_statement": parse.Leaves,
	"break_statement": parse.Breaks, "goto_statement": parse.Breaks,
	"continue_statement": parse.Again,
}

// phpPath is a variable with the fields behind it: $this->view->q and $this->view['q'] are $this, view, q.
func (f *phpFlow) phpPath(n *sitter.Node) []string {
	if n = phpInner(n); n == nil {
		return nil
	}
	name := ""
	var object *sitter.Node
	switch n.Kind() {
	case "variable_name":
		return []string{phpText(f.module, n)}
	case "member_access_expression", "nullsafe_member_access_expression":
		object, name = phpField(n, "object"), phpText(f.module, phpField(n, "name"))
	case "subscript_expression":
		var index *sitter.Node
		object, index = phpSubscriptParts(n)
		name, _ = phpStringLiteral(f.module, index)
	}
	if path := f.phpPath(object); path != nil && name != "" {
		return append(path, name)
	}
	return nil
}

// nameCode says what a text and a call look like, for the rule in parse/page_names.go.
func (f *phpFlow) nameCode() parse.NameCode {
	return parse.NameCode{
		MapCode: f.mapCode(),
		Text:    func(n *sitter.Node) (string, bool) { text := phpPageText(f.module, n); return text, text != "" },
		Default: func(n *sitter.Node) *sitter.Node { return phpDefault(f.module, n) },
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

// phpDefault is $b in $a ?? $b and $a ?: $b, or nil. In PHP, $a || $b is true or false.
func phpDefault(m *phpModule, n *sitter.Node) *sitter.Node {
	switch {
	case n == nil:
	case n.Kind() == "binary_expression" && phpText(m, phpField(n, "operator")) == "??":
		return phpField(n, "right")
	case n.Kind() == "conditional_expression" && phpField(n, "body") == nil:
		return phpField(n, "alternative")
	}
	return nil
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
	case strings.HasSuffix(kind, "_parameter"), kind == "list_literal", kind == "catch_clause", kind == "unset_statement",
		kind == "foreach_statement" && p.NamedChild(0).Id() != n.Id():
		out.Gives = true
	case kind == "augmented_assignment_expression", kind == "reference_assignment_expression", kind == "by_ref", kind == "global_declaration", kind == "argument",
		kind == "pair" && p.Parent().Kind() == "foreach_statement":
		out.Rebinds = true // choose($page) can take it by reference, and which functions do is not always in the project
	}
	out.Declares = out.Gives
	return out
}

// phpConstant stands before the name of a constant, which is another name than that of a variable.
const phpConstant = "const "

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
