package langphp

import (
	"bytes"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// mapCode says what the syntax of PHP does to an array. The rule that uses it is in parse/page_maps.go: a
// form that is not listed here leaves the finding in Review.
func (f *phpFlow) mapCode() parse.MapCode {
	m := f.module
	return parse.MapCode{
		File:     f.module.file,
		Touch:    f.touch,
		Function: phpIsFunction,
		Leaves: func(n *sitter.Node) bool {
			return n.Kind() == "return_statement" || n.Kind() == "throw_expression" || n.Kind() == "exit_statement"
		},
		Inner: phpInner,
		Variable: func(n *sitter.Node) string {
			if n != nil && n.Kind() == "variable_name" {
				return phpVarName(m, n)
			}
			return ""
		},
		Parts: f.arrayParts,
		Called: func(call *sitter.Node) (parse.MapCode, *sitter.Node) {
			if call.Kind() != "function_call_expression" {
				return parse.MapCode{}, nil
			}
			name := f.callName(call)
			fn := &phpBoundCallable{module: m, fn: f.helperFunction(name)}
			if fn.fn == nil {
				if fn = f.uniqueFunction(name); fn == nil || fn.fn == nil {
					return parse.MapCode{}, nil
				}
			}
			there := *f
			there.module = fn.module
			return there.mapCode(), fn.fn
		},
		Element: func(n *sitter.Node) (*sitter.Node, string) { return phpElementOf(m, n) },
		Fixed: func(n *sitter.Node) bool {
			_, text := phpStringLiteral(m, n)
			return text || slices.Contains([]string{"integer", "float", "boolean", "null"}, n.Kind())
		},
		Method: func(n *sitter.Node) *sitter.Node {
			call := n.Parent()
			for call != nil && phpInner(call) != call {
				n, call = call, call.Parent()
			}
			if call == nil || call.Kind() != "member_call_expression" && call.Kind() != "nullsafe_member_call_expression" {
				return nil
			}
			if object := phpField(call, "object"); object == nil || object.Id() != n.Id() {
				return nil
			}
			return call
		},
		Names: func(call *sitter.Node) (names []string, known bool) {
			for i, a := range phpArguments(m, phpField(call, "arguments")) {
				if a.name != "" {
					names = append(names, a.name)
				} else if text, ok := phpStringLiteral(m, a.value); ok {
					names = append(names, text)
				} else if parts, ok := f.arrayParts(a.value); ok {
					for _, p := range parts {
						if p.Name == "" {
							return nil, false
						}
						names = append(names, p.Name)
					}
				} else if a.value.Kind() != "integer" && (i != 1 || len(names) != 1) { // with('q', $value), cacheFor(60)
					return nil, false
				}
			}
			return names, true
		},
		Target: func(n *sitter.Node) *sitter.Node {
			p := n.Parent()
			for p != nil && phpInner(p) != p {
				p = p.Parent()
			}
			if p != nil && p.Kind() == "assignment_expression" {
				return phpField(p, "left")
			}
			return nil
		},
	}
}

func phpInner(n *sitter.Node) *sitter.Node {
	for n != nil && (n.Kind() == "parenthesized_expression" || n.Kind() == "clone_expression") && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

// phpElementOf is $d and q for $d['q'] and $d->q.
func phpElementOf(m *phpModule, n *sitter.Node) (*sitter.Node, string) {
	var variable *sitter.Node
	name := ""
	switch {
	case n != nil && n.Kind() == "subscript_expression":
		var index *sitter.Node
		variable, index = phpSubscriptParts(n)
		name, _ = phpStringLiteral(m, index)
	case n != nil && (n.Kind() == "member_access_expression" || n.Kind() == "nullsafe_member_access_expression"):
		variable = phpField(n, "object")
		if member := phpField(n, "name"); member != nil && member.Kind() == "name" {
			name = phpText(m, member)
		}
	}
	if variable == nil || variable.Kind() != "variable_name" || name == "" {
		return nil, ""
	}
	return variable, name
}

// arrayParts are the parts of an array that the code writes: ['q' => $q, ...$more], compact('q') and
// array_merge($more, ['q' => $q]), where a later part wins.
func (f *phpFlow) arrayParts(n *sitter.Node) ([]parse.MapPart, bool) {
	if n == nil {
		return nil, false
	}
	out := []parse.MapPart{}
	if n.Kind() == "function_call_expression" && f.builtin(f.callName(n)) {
		switch strings.TrimPrefix(f.callName(n), `\`) {
		case "compact":
			for _, a := range phpArgs(n) {
				name, _ := phpStringLiteral(f.module, a) // the variable stands in no place of its own
				out = append(out, parse.MapPart{Name: name})
			}
			return out, true
		case "array_merge", "array_replace":
			for _, a := range phpArgs(n) {
				out = append(out, parse.MapPart{Value: a, Spread: true})
			}
			return out, true
		}
	}
	if n.Kind() != "array_creation_expression" {
		return nil, false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		p := n.NamedChild(i)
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
		default: // an element without a key takes no name away
		}
	}
	return out, true
}

// touch says what the code does with the variable at n.
func (f *phpFlow) touch(n *sitter.Node) (string, parse.Touch) {
	if n.Kind() != "variable_name" || n.Parent() == nil {
		return "", parse.Touch{}
	}
	name := phpVarName(f.module, n)
	// value is the expression that has the array as its value, such as $d ?? [].
	value, p := n, n.Parent()
	for p != nil {
		if p.Kind() == "parenthesized_expression" && !slices.Contains([]string{"if_statement", "else_if_clause", "while_statement", "switch_statement"}, p.Parent().Kind()) ||
			p.Kind() == "binary_expression" && phpText(f.module, phpField(p, "operator")) == "??" ||
			p.Kind() == "conditional_expression" && (phpField(p, "condition") == nil || phpField(p, "condition").Id() != value.Id()) {
			value, p = p, p.Parent()
			continue
		}
		break
	}
	if p == nil {
		return "", parse.Touch{}
	}
	is := func(field string) bool { c := phpField(p, field); return c != nil && c.Id() == value.Id() }
	read := parse.Touch{Kind: parse.TouchRead}
	if t, ok := f.declares(value, p); ok {
		return name, t
	}
	switch p.Kind() {
	case "augmented_assignment_expression":
		if is("left") {
			return name, parse.Touch{Kind: parse.TouchAdds, Line: p}
		}
		return name, read
	case "subscript_expression":
		if array, _ := phpSubscriptParts(p); array != nil && array.Id() == value.Id() {
			return name, f.elementTouch(p)
		}
		return name, read // $rows[$i]
	case "member_access_expression", "nullsafe_member_access_expression":
		if is("object") {
			return name, f.elementTouch(p)
		}
		return name, read
	case "foreach_statement":
		if !slices.ContainsFunc(phpDirect(p), func(c *sitter.Node) bool {
			return c.Kind() == "by_ref" || c.Kind() == "pair" && strings.Contains(phpText(f.module, c), "&")
		}) {
			return name, read
		}
	case "echo_statement", "return_statement", "encapsed_string", "heredoc_body", "binary_expression", "unary_op_expression", "conditional_expression", "parenthesized_expression",
		"variadic_unpacking", "anonymous_function_use_clause", "expression_statement", "cast_expression", "print_intrinsic":
		return name, read
	}
	if f.onlyReads(value) {
		return name, read
	}
	return name, parse.Touch{}
}

func phpDirect(n *sitter.Node) (out []*sitter.Node) {
	for i := uint(0); i < n.NamedChildCount(); i++ {
		out = append(out, n.NamedChild(i))
	}
	return out
}

// declares reads the targets of an assignment and of a loop, and parameters. A variable is known in its
// whole function.
func (f *phpFlow) declares(value, p *sitter.Node) (parse.Touch, bool) {
	t := parse.Touch{Kind: parse.TouchDeclares, Line: p, Scope: phpScopeOf(f.module, value)}
	switch p.Kind() {
	case "assignment_expression":
		if left := phpField(p, "left"); left != nil && left.Id() == value.Id() {
			t.Value = phpField(p, "right")
			return t, true
		}
	case "simple_parameter", "variadic_parameter", "property_promotion_parameter":
		return t, true
	case "catch_clause":
		t.Line = value
		return t, true
	case "list_literal":
		return t, true
	case "unset_statement":
		return t, true
	case "pair", "foreach_statement":
		loop := p
		if p.Kind() == "pair" {
			loop = p.Parent()
		}
		if loop == nil || loop.Kind() != "foreach_statement" || loop.NamedChild(0).Id() == value.Id() || loop.NamedChildCount() < 2 {
			return parse.Touch{}, false
		}
		t.Line = loop.NamedChild(1)
		return t, true
	}
	return parse.Touch{}, false
}

// phpScopeOf is the function that an assigned variable belongs to, or nil for one that `global $d` takes from the file.
func phpScopeOf(m *phpModule, variable *sitter.Node) *sitter.Node {
	fn := phpFunctionAround(variable)
	if fn == nil || !bytes.Contains(m.src, []byte("global ")) {
		return fn
	}
	for _, s := range parse.Children(phpField(fn, "body")) {
		if s.Kind() == "global_declaration" && slices.ContainsFunc(parse.Children(s), func(n *sitter.Node) bool { return phpVarName(m, n) == phpVarName(m, variable) }) {
			return nil
		}
	}
	return fn
}

// elementTouch says what the code does with $d['q'] or $d->q, where $d is the variable.
func (f *phpFlow) elementTouch(member *sitter.Node) parse.Touch {
	_, key := phpElementOf(f.module, member)
	kind := func(k parse.TouchKind, line, value *sitter.Node) parse.Touch {
		if key == "" {
			return parse.Touch{} // $d[$name] = $value can be each key
		}
		return parse.Touch{Kind: k, Line: line, Key: key, Value: value}
	}
	part := func(p, at *sitter.Node) bool {
		if p.Kind() == "subscript_expression" {
			array, _ := phpSubscriptParts(p)
			return array != nil && array.Id() == at.Id()
		}
		object := phpField(p, "object")
		return p.Kind() == "member_access_expression" && object != nil && object.Id() == at.Id()
	}
	at, p := member, member.Parent()
	for p != nil && part(p, at) {
		at, p = p, p.Parent()
	}
	if p == nil {
		return parse.Touch{}
	}
	is := func(field string) bool { c := phpField(p, field); return c != nil && c.Id() == at.Id() }
	switch p.Kind() {
	case "assignment_expression":
		if is("left") {
			if array, index := phpSubscriptParts(member); member.Kind() == "subscript_expression" && array != nil && index == nil {
				return parse.Touch{Kind: parse.TouchAdds, Line: p} // $d[] = $value
			}
			value := phpField(p, "right")
			if at.Id() != member.Id() {
				value = nil // $d['user']['name'] = 'x' changes $d['user']
			}
			return kind(parse.TouchWrites, p, value)
		}
	case "augmented_assignment_expression":
		if is("left") {
			return kind(parse.TouchAdds, p, nil)
		}
	case "update_expression", "unset_statement", "list_literal", "by_ref", "reference_assignment_expression":
		return kind(parse.TouchWrites, p, nil)
	case "foreach_statement":
		if p.NamedChild(0).Id() != at.Id() {
			return kind(parse.TouchWrites, at, nil)
		}
	case "pair":
		return kind(parse.TouchWrites, p, nil)
	case "member_call_expression", "nullsafe_member_call_expression":
		if is("object") && p.Parent() != nil && p.Parent().Kind() == "expression_statement" {
			return kind(parse.TouchWrites, p, nil) // $d['user']->rename('x');
		}
	case "argument":
		if !f.onlyReads(at) && !f.passesValue(p) {
			return kind(parse.TouchWrites, p, nil) // sort($d['rows'])
		}
	}
	return parse.Touch{Kind: parse.TouchRead}
}

// passesValue reports an argument of a function of the project or of a package. One of PHP itself can take
// it by reference, as sort does.
func (f *phpFlow) passesValue(argument *sitter.Node) bool {
	call := argument.Parent().Parent()
	return call == nil || call.Kind() != "function_call_expression" || !phpByReference[strings.ToLower(strings.TrimPrefix(f.callName(call), `\`))]
}

// phpByReference are the functions of PHP that change the variable they get.
var phpByReference = func() map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields("sort rsort usort uasort uksort asort arsort ksort krsort shuffle natsort natcasesort array_multisort array_push array_pop array_shift array_unshift array_splice array_walk array_walk_recursive settype preg_match preg_match_all str_replace str_ireplace similar_text parse_str end reset next prev each") {
		out[name] = true
	}
	return out
}()

// onlyReads reports an array in the arguments of a call that names a page, or of a function of PHP that
// changes nothing. Any other function can take it by reference.
func (f *phpFlow) onlyReads(value *sitter.Node) bool {
	for p := value.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "array_creation_expression", "array_element_initializer", "argument", "arguments", "variadic_unpacking", "parenthesized_expression":
			continue
		case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression", "object_creation_expression":
			if name := strings.TrimPrefix(f.callName(p), `\`); p.Kind() == "function_call_expression" && f.builtin(name) {
				switch name {
				case "count", "isset", "empty", "json_encode", "var_dump", "print_r", "var_export", "error_log", "array_merge", "array_replace", "array_keys", "array_values",
					"array_key_exists", "in_array", "is_array", "implode", "strlen", "trim", "htmlspecialchars":
					return true
				}
			}
			return f.set.namesPage(f.module, phpField(p, "arguments"))
		}
		return false
	}
	return false
}
