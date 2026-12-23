package langpy

import (
	"bytes"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// mapCode says what the syntax of Python does to a dictionary. The rule that uses it is in
// parse/page_maps.go: a form that is not listed here leaves the finding in Review.
func (f *pythonFlow) mapCode() parse.MapCode {
	m := f.module
	return parse.MapCode{
		File:     f.module.file,
		Touch:    f.touch,
		Function: func(n *sitter.Node) bool { return n.Kind() == "function_definition" || n.Kind() == "lambda" },
		Leaves:   func(n *sitter.Node) bool { return n.Kind() == "return_statement" || n.Kind() == "raise_statement" },
		Inner:    pyInner,
		Variable: func(n *sitter.Node) string {
			if n != nil && n.Kind() == "identifier" {
				return pyText(m, n)
			}
			return ""
		},
		Parts: f.dictParts,
		Called: func(call *sitter.Node) (parse.MapCode, *sitter.Node) {
			if call.Kind() != "call" {
				return parse.MapCode{}, nil
			}
			of, key := f.set.resolve(m, pyText(m, call.ChildByFieldName("function")), 0)
			if of == nil || of.funcs[key] == nil || of.funcs[key].Kind() != "function_definition" {
				return parse.MapCode{}, nil
			}
			there := *f
			there.module = of
			return there.mapCode(), of.funcs[key]
		},
		Element: func(n *sitter.Node) (*sitter.Node, string) { return pyElement(m, n) },
		Fixed: func(n *sitter.Node) bool {
			_, text := pyLiteral(m, n)
			return text || slices.Contains([]string{"integer", "float", "true", "false", "none"}, n.Kind())
		},
		Method: func(n *sitter.Node) *sitter.Node {
			member := n.Parent()
			for member != nil && pyInner(member) != member {
				n, member = member, member.Parent()
			}
			if member == nil || member.Kind() != "attribute" || member.ChildByFieldName("object").Id() != n.Id() {
				return nil
			}
			if call := member.Parent(); call != nil && call.Kind() == "call" && call.ChildByFieldName("function").Id() == member.Id() {
				return call
			}
			return nil
		},
		Names: func(call *sitter.Node) (names []string, known bool) {
			args := call.ChildByFieldName("arguments")
			if args == nil || args.Kind() != "argument_list" {
				return nil, false
			}
			for i, a := range pyNamed(args) {
				if text, ok := pyLiteral(m, a); ok {
					names = append(names, text)
				} else if a.Kind() == "keyword_argument" {
					names = append(names, pyText(m, a.ChildByFieldName("name")))
				} else if parts, ok := f.dictParts(a); ok {
					for _, p := range parts {
						if p.Name == "" {
							return nil, false
						}
						names = append(names, p.Name)
					}
				} else if i != 1 || len(names) != 1 { // put('q', value)
					return nil, false
				}
			}
			return names, true
		},
		Target: func(n *sitter.Node) *sitter.Node {
			p := n.Parent()
			for p != nil && pyInner(p) != p {
				p = p.Parent()
			}
			if p != nil && p.Kind() == "assignment" {
				return p.ChildByFieldName("left")
			}
			return nil
		},
	}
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

// pyElement is d and q for d['q'] and d.q.
func pyElement(m *pythonModule, n *sitter.Node) (*sitter.Node, string) {
	var variable *sitter.Node
	name := ""
	switch {
	case n != nil && n.Kind() == "subscript":
		variable = n.ChildByFieldName("value")
		name, _ = pyLiteral(m, n.ChildByFieldName("subscript"))
	case n != nil && n.Kind() == "attribute":
		variable, name = n.ChildByFieldName("object"), pyText(m, n.ChildByFieldName("attribute"))
	}
	if variable == nil || variable.Kind() != "identifier" || name == "" {
		return nil, ""
	}
	return variable, name
}

// dictParts are the parts of a dictionary that the code writes: { 'q': q, **more } and dict(more, q=q).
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
		switch p.Kind() {
		case "pair":
			name, _ := pyLiteral(f.module, p.ChildByFieldName("key"))
			out = append(out, parse.MapPart{Name: name, Value: p.ChildByFieldName("value")})
		case "keyword_argument":
			out = append(out, parse.MapPart{Name: pyText(f.module, p.ChildByFieldName("name")), Value: p.ChildByFieldName("value")})
		default: // **more, or the first argument of dict
			out = append(out, parse.MapPart{Value: p, Spread: true})
		}
	}
	return out, true
}

// touch says what the code does with the variable at n.
func (f *pythonFlow) touch(n *sitter.Node) (string, parse.Touch) {
	if n.Kind() != "identifier" || n.Parent() == nil {
		return "", parse.Touch{}
	}
	name := pyText(f.module, n)
	// value is the expression that has the dictionary as its value, such as d or {}.
	value, p := n, n.Parent()
	for p != nil && (p.Kind() == "parenthesized_expression" || p.Kind() == "await" || p.Kind() == "boolean_operator" ||
		p.Kind() == "conditional_expression" && p.NamedChild(1).Id() != value.Id()) {
		value, p = p, p.Parent()
	}
	if p == nil {
		return "", parse.Touch{}
	}
	is := func(field string) bool { c := p.ChildByFieldName(field); return c != nil && c.Id() == value.Id() }
	read := parse.Touch{Kind: parse.TouchRead}
	if p.Kind() == "attribute" && is("attribute") || p.Kind() == "keyword_argument" && is("name") {
		return "", parse.Touch{} // the name of a member or of a parameter
	}
	if t, ok := f.declares(value, p); ok {
		return name, t
	}
	switch p.Kind() {
	case "assignment":
		if left := p.ChildByFieldName("left"); left != nil && (left.Kind() == "pattern_list" || left.Kind() == "tuple_pattern" || left.Kind() == "list_pattern") {
			return name, read
		}
	case "augmented_assignment":
		if op := p.ChildByFieldName("operator"); is("left") && op != nil && pyText(f.module, op) != "|=" {
			return name, parse.Touch{Kind: parse.TouchAdds, Line: p}
		} else if is("right") {
			return name, read
		}
	case "attribute":
		return name, f.elementTouch(p)
	case "subscript":
		if is("value") {
			return name, f.elementTouch(p)
		}
		return name, read // rows[i]
	case "return_statement", "raise_statement", "interpolation", "comparison_operator", "not_operator", "binary_operator", "unary_operator", "conditional_expression",
		"expression_statement", "if_statement", "elif_clause", "while_statement", "assert_statement", "if_clause", "dictionary_splat", "list_splat", "for_statement", "for_in_clause":
		return name, read
	case "call":
		return name, read // d() has no elements
	}
	if f.onlyReads(value) {
		return name, read
	}
	return name, parse.Touch{}
}

// declares reads the targets of an assignment, of a loop and of with, and parameters.
func (f *pythonFlow) declares(value, p *sitter.Node) (parse.Touch, bool) {
	top, child := p, value
	for top != nil && slices.Contains([]string{"pattern_list", "tuple_pattern", "list_pattern", "list_splat_pattern", "dictionary_splat_pattern", "as_pattern_target", "typed_parameter"}, top.Kind()) {
		top, child = top.Parent(), top
	}
	if top == nil {
		return parse.Touch{}, false
	}
	in := func(field string) bool { c := top.ChildByFieldName(field); return c != nil && c.Id() == child.Id() }
	t := parse.Touch{Kind: parse.TouchDeclares, Line: top, Scope: pyScopeOf(f.module, value)}
	switch top.Kind() {
	case "assignment":
		if in("left") && child.Id() == value.Id() {
			t.Value = top.ChildByFieldName("right")
		}
		return t, in("left")
	case "named_expression":
		if in("name") {
			t.Value = top.ChildByFieldName("value")
		}
		return t, in("name")
	case "default_parameter", "typed_default_parameter":
		return t, in("name")
	case "for_statement":
		t.Line = child
		return t, in("left")
	case "for_in_clause": // the variable of a comprehension is known in it alone
		t.Scope = top.Parent()
		return t, in("left")
	case "as_pattern":
		t.Line = child
		return t, child.Kind() == "as_pattern_target"
	case "parameters", "lambda_parameters":
		t.Line = child
		return t, true
	}
	return parse.Touch{}, false
}

// pyScopeOf is the function that an assigned variable belongs to: `global d` and `nonlocal d` take it from outside.
func pyScopeOf(m *pythonModule, variable *sitter.Node) *sitter.Node {
	fn := pyFunctionAround(variable)
	if fn == nil || !bytes.Contains(m.src, []byte("global ")) && !bytes.Contains(m.src, []byte("nonlocal ")) {
		return fn
	}
	for _, s := range pyNamed(fn.ChildByFieldName("body")) {
		if s.Kind() == "global_statement" || s.Kind() == "nonlocal_statement" {
			if slices.ContainsFunc(pyNamed(s), func(n *sitter.Node) bool { return pyText(m, n) == pyText(m, variable) }) {
				return nil
			}
		}
	}
	return fn
}

// elementTouch says what the code does with d['q'] or d.q, where d is the variable.
func (f *pythonFlow) elementTouch(member *sitter.Node) parse.Touch {
	_, key := pyElement(f.module, member)
	kind := func(k parse.TouchKind, line, value *sitter.Node) parse.Touch {
		if key == "" {
			return parse.Touch{} // d[name] = value can be each key
		}
		return parse.Touch{Kind: k, Line: line, Key: key, Value: value}
	}
	at, p := member, member.Parent()
	for p != nil && (p.Kind() == "attribute" && p.ChildByFieldName("object").Id() == at.Id() || p.Kind() == "subscript" && p.ChildByFieldName("value").Id() == at.Id()) {
		at, p = p, p.Parent()
	}
	if p == nil {
		return parse.Touch{}
	}
	is := func(field string) bool { c := p.ChildByFieldName(field); return c != nil && c.Id() == at.Id() }
	switch p.Kind() {
	case "assignment":
		if is("left") {
			value := p.ChildByFieldName("right")
			if at.Id() != member.Id() {
				value = nil // d['user']['name'] = 'x' changes d['user']
			}
			return kind(parse.TouchWrites, p, value)
		}
	case "augmented_assignment":
		if is("left") {
			return kind(parse.TouchAdds, p, nil)
		}
	case "delete_statement", "expression_list", "pattern_list", "tuple_pattern", "list_pattern", "list_splat_pattern", "as_pattern_target":
		if p.Kind() != "expression_list" || p.Parent() != nil && p.Parent().Kind() == "delete_statement" {
			return kind(parse.TouchWrites, p, nil)
		}
	case "for_statement", "for_in_clause":
		if is("left") {
			return kind(parse.TouchWrites, at, nil)
		}
	case "call":
		if !is("function") {
			break
		}
		if at.Id() != member.Id() { // d['rows'].sort(): a line of its own is there for what it changes
			if p.Parent() != nil && p.Parent().Kind() == "expression_statement" {
				return kind(parse.TouchWrites, p, nil)
			}
			break
		}
		switch key {
		case "append", "extend", "insert":
			if made := f.given(member.ChildByFieldName("object")); len(made) == 1 && made[0].Kind() == "list" {
				return parse.Touch{Kind: parse.TouchAdds, Line: p}
			}
		case "get", "items", "keys", "values", "copy":
			return parse.Touch{Kind: parse.TouchRead}
		}
		return parse.Touch{}
	}
	return parse.Touch{Kind: parse.TouchRead}
}

// onlyReads reports a dictionary in the arguments of a call that names a page, or of a function of the
// language that changes nothing. Any other function can change what it gets.
func (f *pythonFlow) onlyReads(value *sitter.Node) bool {
	for p := value.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "dictionary", "list", "tuple", "pair", "argument_list", "dictionary_splat", "list_splat", "keyword_argument", "parenthesized_expression":
			continue
		case "call":
			fn := p.ChildByFieldName("function")
			switch pyText(f.module, fn) {
			case "len", "print", "str", "repr", "bool", "isinstance", "sorted", "list", "dict", "json.dumps":
				return f.ofLanguage(fn, maxPageMakers)
			}
			return f.set.namesPage(f.module, p.ChildByFieldName("arguments"))
		}
		return false
	}
	return false
}
