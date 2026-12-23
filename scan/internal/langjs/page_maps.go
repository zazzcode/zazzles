package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// mapCode says what the syntax of JavaScript and TypeScript does to an object. The rule that uses it is
// in parse/page_maps.go: a form that is not listed here leaves the finding in Review.
func (f *flow) mapCode() parse.MapCode {
	src := f.module.src
	inner := func(n *sitter.Node) *sitter.Node {
		for n = unwrapTS(n); n != nil && n.Kind() == "await_expression"; {
			n = unwrapTS(n.NamedChild(0))
		}
		return n
	}
	return parse.MapCode{
		File:     f.module.file,
		Touch:    f.touch,
		Function: aFunction,
		Leaves:   func(n *sitter.Node) bool { return n.Kind() == "return_statement" || n.Kind() == "throw_statement" },
		Inner:    inner,
		Variable: func(n *sitter.Node) string {
			if n != nil && (n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier") {
				return n.Utf8Text(src)
			}
			return ""
		},
		Parts: f.objectParts,
		Called: func(call *sitter.Node) (parse.MapCode, *sitter.Node) {
			if call.Kind() != "call_expression" {
				return parse.MapCode{}, nil
			}
			m, fn := f.set.resolveBase(f.module, call.ChildByFieldName("function").Utf8Text(src))
			if m == nil || fn == nil || !aFunction(fn) {
				return parse.MapCode{}, nil
			}
			there := *f
			there.module = m
			return there.mapCode(), fn
		},
		Element: func(n *sitter.Node) (*sitter.Node, string) { return jsElement(n, src) },
		Fixed: func(n *sitter.Node) bool {
			switch n.Kind() {
			case "string", "number", "true", "false", "null", "undefined", "regex", "method_definition":
				return true
			}
			return n.Kind() == "template_string" && !slices.ContainsFunc(namedChildren(n), func(c *sitter.Node) bool { return c.Kind() == "template_substitution" })
		},
		Method: func(n *sitter.Node) *sitter.Node {
			member := n.Parent()
			for member != nil && inner(member) != member {
				n, member = member, member.Parent()
			}
			if member == nil || member.Kind() != "member_expression" || member.ChildByFieldName("object").Id() != n.Id() {
				return nil
			}
			if call := member.Parent(); call != nil && call.Kind() == "call_expression" && call.ChildByFieldName("function").Id() == member.Id() {
				return call
			}
			return nil
		},
		Names: func(call *sitter.Node) (names []string, known bool) {
			for i, a := range namedChildren(call.ChildByFieldName("arguments")) {
				if text, ok := stringLiteral(a, src); ok {
					names = append(names, text)
				} else if parts, ok := f.objectParts(a); ok {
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
			for p != nil && inner(p) != p {
				p = p.Parent()
			}
			if p != nil && p.Kind() == "variable_declarator" {
				return p.ChildByFieldName("name")
			}
			if p != nil && p.Kind() == "assignment_expression" {
				return p.ChildByFieldName("left")
			}
			return nil
		},
	}
}

func namedChildren(n *sitter.Node) (out []*sitter.Node) {
	for _, c := range parse.Children(n) {
		if c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}

// jsElement is d and q for d.q and d['q'].
func jsElement(n *sitter.Node, src []byte) (*sitter.Node, string) {
	if n == nil || n.Kind() != "member_expression" && n.Kind() != "subscript_expression" {
		return nil, ""
	}
	object, name := n.ChildByFieldName("object"), ""
	if p := n.ChildByFieldName("property"); p != nil {
		name = p.Utf8Text(src)
	} else if i := n.ChildByFieldName("index"); i != nil {
		name, _ = stringLiteral(i, src)
	}
	if object == nil || object.Kind() != "identifier" || name == "" {
		return nil, ""
	}
	return object, name
}

// objectParts are the parts of an object that the code writes.
func (f *flow) objectParts(n *sitter.Node) ([]parse.MapPart, bool) {
	if n == nil {
		return nil, false
	}
	out := []parse.MapPart{}
	if args := namedChildren(n.ChildByFieldName("arguments")); f.assigns(n) && len(args) > 0 && args[0].Kind() == "object" {
		for _, a := range args { // Object.assign({}, d, { q }) is { ...d, q }
			out = append(out, parse.MapPart{Value: a, Spread: true})
		}
		return out, true
	}
	if n.Kind() != "object" {
		return nil, false
	}
	for _, p := range namedChildren(n) {
		switch p.Kind() {
		case "pair":
			key := p.ChildByFieldName("key")
			name := strings.Trim(key.Utf8Text(f.module.src), "\"'")
			if key.Kind() == "computed_property_name" {
				name = ""
			}
			out = append(out, parse.MapPart{Name: name, Value: p.ChildByFieldName("value")})
		case "shorthand_property_identifier":
			out = append(out, parse.MapPart{Name: p.Utf8Text(f.module.src), Value: p})
		case "spread_element":
			out = append(out, parse.MapPart{Value: p.NamedChild(0), Spread: true})
		case "method_definition":
			out = append(out, parse.MapPart{Name: p.ChildByFieldName("name").Utf8Text(f.module.src), Value: p})
		default:
			out = append(out, parse.MapPart{})
		}
	}
	return out, true
}

func (f *flow) assigns(call *sitter.Node) bool {
	fn := call.ChildByFieldName("function")
	return call.Kind() == "call_expression" && fn != nil && fn.Utf8Text(f.module.src) == "Object.assign" && f.languageCallee(fn)
}

// touch says what the code does with the variable at n.
func (f *flow) touch(n *sitter.Node) (string, parse.Touch) {
	src := f.module.src
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
	default:
		return "", parse.Touch{}
	}
	name := n.Utf8Text(src)
	// value is the expression that has the map as its value, such as d || {}.
	value, p := n, n.Parent()
	for p != nil {
		op := ""
		if p.Kind() == "binary_expression" {
			op = p.ChildByFieldName("operator").Utf8Text(src)
		}
		if unwrapTS(p) != p && !slices.Contains([]string{"if_statement", "while_statement", "switch_statement"}, kindOf(p.Parent())) || p.Kind() == "await_expression" || op == "||" || op == "&&" || op == "??" ||
			p.Kind() == "ternary_expression" && p.ChildByFieldName("condition").Id() != value.Id() {
			value, p = p, p.Parent()
			continue
		}
		break
	}
	if p == nil {
		return "", parse.Touch{}
	}
	is := func(field string) bool { c := p.ChildByFieldName(field); return c != nil && c.Id() == value.Id() }
	read := parse.Touch{Kind: parse.TouchRead}
	if n.Kind() != "shorthand_property_identifier" {
		if t, ok := f.declares(n, value, p); ok {
			return name, t
		}
	}
	switch p.Kind() {
	case "variable_declarator":
		if left := p.ChildByFieldName("name"); left != nil && left.Kind() != "identifier" {
			return name, read // const { a } = d
		}
	case "assignment_expression":
		if left := p.ChildByFieldName("left"); is("left") {
			return name, parse.Touch{Kind: parse.TouchGives, Line: p, Value: p.ChildByFieldName("right")}
		} else if left != nil && strings.HasSuffix(left.Kind(), "_pattern") {
			return name, read
		}
	case "augmented_assignment_expression":
		if is("left") {
			return name, parse.Touch{Kind: parse.TouchAdds, Line: p}
		}
	case "member_expression", "subscript_expression":
		if is("object") {
			return name, f.elementTouch(p)
		}
		return name, read // rows[i]
	case "spread_element", "return_statement", "throw_statement", "template_substitution", "binary_expression", "unary_expression",
		"parenthesized_expression", "ternary_expression", "expression_statement", "sequence_expression":
		return name, read
	case "call_expression", "new_expression":
		return name, read // d() has no elements
	case "for_in_statement":
		if is("right") {
			return name, read
		}
	}
	if f.onlyReads(value) {
		return name, read
	}
	return name, parse.Touch{}
}

func kindOf(n *sitter.Node) string {
	if n == nil {
		return ""
	}
	return n.Kind()
}

// declares reads the names of a declaration, of parameters and of a pattern.
func (f *flow) declares(n, value, p *sitter.Node) (parse.Touch, bool) {
	block := func(at *sitter.Node, all bool) *sitter.Node { // var is known in the whole function
		for at = at.Parent(); at != nil && !aFunction(at) && (all || at.Kind() != "statement_block" && at.Kind() != "switch_body"); {
			at = at.Parent()
		}
		return at
	}
	top, child := p, value
	for {
		switch top.Kind() {
		case "object_pattern", "array_pattern", "rest_pattern", "required_parameter", "optional_parameter":
		case "pair_pattern":
			if top.ChildByFieldName("value").Id() != child.Id() {
				return parse.Touch{}, false
			}
		case "assignment_pattern", "object_assignment_pattern":
			if left := top.ChildByFieldName("left"); left == nil || left.Id() != child.Id() {
				return parse.Touch{}, false // a default is read
			}
		default:
			goto found
		}
		top, child = top.Parent(), top
	}
found:
	in := func(field string) bool { c := top.ChildByFieldName(field); return c != nil && c.Id() == child.Id() }
	switch {
	case top.Kind() == "variable_declarator" && in("name"):
		t := parse.Touch{Kind: parse.TouchDeclares, Line: top, Scope: block(top, top.Parent().Kind() == "variable_declaration")}
		if child.Kind() == "identifier" {
			t.Value = top.ChildByFieldName("value")
		}
		return t, true
	case top.Kind() == "formal_parameters":
		return parse.Touch{Kind: parse.TouchDeclares, Scope: top.Parent()}, true
	case aFunction(top) && in("parameter"):
		return parse.Touch{Kind: parse.TouchDeclares, Scope: top}, true
	case top.Kind() == "catch_clause" && in("parameter"), top.Kind() == "for_in_statement" && in("left") && top.ChildByFieldName("kind") != nil:
		return parse.Touch{Kind: parse.TouchDeclares, Line: child, Scope: top}, true
	case top.Kind() == "assignment_expression" && in("left") && child.Kind() != "identifier", top.Kind() == "for_in_statement" && in("left"):
		if child.Id() == n.Id() || strings.HasSuffix(child.Kind(), "_pattern") {
			line := top
			if top.Kind() == "for_in_statement" {
				line = child
			}
			return parse.Touch{Kind: parse.TouchGives, Line: line}, true
		}
	}
	return parse.Touch{}, false
}

// elementTouch says what the code does with d.q, where d is the variable.
func (f *flow) elementTouch(member *sitter.Node) parse.Touch {
	src := f.module.src
	_, key := jsElement(member, src)
	kind := func(k parse.TouchKind, line *sitter.Node, value *sitter.Node) parse.Touch {
		if key == "" {
			return parse.Touch{} // d[name] = value can be each key
		}
		return parse.Touch{Kind: k, Line: line, Key: key, Value: value}
	}
	at, deep := member, false
	p := at.Parent()
	for p != nil && (unwrapTS(p) != p || (p.Kind() == "member_expression" || p.Kind() == "subscript_expression") && p.ChildByFieldName("object").Id() == at.Id()) {
		deep = deep || unwrapTS(p) == p
		at, p = p, p.Parent()
	}
	if p == nil {
		return parse.Touch{}
	}
	is := func(field string) bool { c := p.ChildByFieldName(field); return c != nil && c.Id() == at.Id() }
	switch p.Kind() {
	case "assignment_expression":
		if is("left") {
			value := p.ChildByFieldName("right")
			if deep {
				return kind(parse.TouchWrites, p, nil) // d.user.name = 'x' changes d.user
			}
			return kind(parse.TouchWrites, p, value)
		}
	case "augmented_assignment_expression":
		if is("left") {
			return kind(parse.TouchAdds, p, nil)
		}
	case "update_expression":
		return kind(parse.TouchWrites, p, nil)
	case "unary_expression":
		if p.ChildByFieldName("operator").Utf8Text(src) == "delete" {
			return kind(parse.TouchWrites, p, nil)
		}
	case "object_pattern", "array_pattern", "pair_pattern", "assignment_pattern", "rest_pattern", "object_assignment_pattern":
		return kind(parse.TouchWrites, p, nil)
	case "for_in_statement":
		if is("left") {
			return kind(parse.TouchWrites, at, nil)
		}
	case "call_expression":
		if !is("function") {
			break
		}
		if at.Id() != member.Id() { // d.rows.sort(): a line of its own is there for what it changes
			if kindOf(p.Parent()) == "expression_statement" {
				return kind(parse.TouchWrites, p, nil)
			}
			break
		}
		switch key {
		case "push", "unshift":
			if made := f.given(member.ChildByFieldName("object")); len(made) == 1 && made[0].Kind() == "array" {
				return parse.Touch{Kind: parse.TouchAdds, Line: p}
			}
		case "hasOwnProperty", "toString", "toJSON":
			return parse.Touch{Kind: parse.TouchRead}
		}
		return parse.Touch{}
	}
	return parse.Touch{Kind: parse.TouchRead}
}

// onlyReads reports a map in the arguments of a call that names a page, or of a function of the language
// that changes nothing. Any other function can change what it gets.
func (f *flow) onlyReads(value *sitter.Node) bool {
	for p := value.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "object", "array", "pair", "spread_element", "arguments":
			continue
		case "call_expression":
			fn, src := p.ChildByFieldName("function"), f.module.src
			switch text := fn.Utf8Text(src); {
			case text == "String", text == "Boolean", text == "Array.isArray", text == "Object.keys", text == "Object.values", text == "Object.entries",
				strings.HasPrefix(text, "console."), text == "JSON.stringify":
				return f.languageCallee(fn)
			}
			if f.assigns(p) { // it changes its first argument only
				return firstArg(p.ChildByFieldName("arguments")).Id() != value.Id()
			}
			texts := f.pageTexts(p.ChildByFieldName("arguments"))
			_, ok := f.calledPage(texts)
			return ok
		}
		return false
	}
	return false
}
