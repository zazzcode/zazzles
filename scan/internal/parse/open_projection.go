package parse

import (
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A projection keeps the identity of one member at a destructuring assignment.
// Unrecognized syntax falls back to the collection's possible input. In
// particular, an absent entry is not evidence of a fixed value.
type openMember struct {
	key   string
	value *sitter.Node
}

func simpleName(n *sitter.Node) bool {
	return n != nil && (n.Kind() == "identifier" || n.Kind() == "variable_name")
}

func (b *openBlock) literal(n *sitter.Node) bool {
	switch n.Kind() {
	case "integer", "float", "number", "true", "false", "boolean", "null", "none":
		return true
	case "string", "encapsed_string":
		s := b.text(n)
		return len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] && !strings.ContainsAny(s, "$\\")
	}
	return false
}

func (b *openBlock) memberKey(n *sitter.Node) string {
	if n == nil {
		return ""
	}
	s := b.text(n)
	switch n.Kind() {
	case "property_identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
		return s
	case "string", "encapsed_string":
		if b.literal(n) {
			return s[1 : len(s)-1]
		}
	}
	return ""
}

// Count delimiters, including holes in a pattern. Match keys only when
// explicit on both sides. Never guess how a spread or computed key expands.
func (b *openBlock) members(n *sitter.Node) ([]openMember, bool) {
	var out []openMember
	slot := 0
	var key string
	named := false
	seen := map[string]bool{}
	for i := uint(0); i < n.ChildCount(); i++ {
		c := n.Child(i)
		b.remaining--
		if b.remaining <= 0 {
			return nil, false
		}
		switch c.Kind() {
		case ",":
			slot++
			continue
		case "comment":
			continue
		case "spread_element", "rest_pattern", "list_splat", "list_splat_pattern", "dictionary_splat", "variadic_unpacking", "by_ref":
			return nil, false
		}
		if !c.IsNamed() {
			continue
		}
		v := c
		switch c.Kind() {
		case "pair", "pair_pattern":
			key = b.memberKey(c.ChildByFieldName("key"))
			v = c.ChildByFieldName("value")
			if key == "" || v == nil {
				return nil, false
			}
		case "shorthand_property_identifier", "shorthand_property_identifier_pattern":
			key = b.memberKey(c)
		case "array_element_initializer":
			if c.NamedChildCount() == 2 {
				key = b.memberKey(c.NamedChild(0))
				if key == "" {
					return nil, false
				}
			} else if c.NamedChildCount() != 1 {
				return nil, false
			}
			v = c.NamedChild(c.NamedChildCount() - 1)
			if v.Kind() == "variadic_unpacking" || v.Kind() == "by_ref" {
				return nil, false
			}
		default:
			// PHP lists put the key and value on either side of an anonymous =>.
			if n.Kind() == "list_literal" && i+1 < n.ChildCount() && n.Child(i+1).Kind() == "=>" {
				key = b.memberKey(c)
				if key == "" {
					return nil, false
				}
				i++
				continue
			}
		}
		if len(out) > 0 && named != (key != "") {
			return nil, false
		}
		named = key != ""
		if !named {
			key = "#" + strconv.Itoa(slot)
		} else {
			key = "." + key
		}
		if seen[key] {
			return nil, false
		}
		seen[key] = true
		out = append(out, openMember{key, v})
		key = ""
	}
	return out, key == ""
}

func bindingStatement(n *sitter.Node) *sitter.Node {
	if n == nil || n.Parent() == nil {
		return nil
	}
	p := n.Parent()
	switch p.Kind() {
	case "expression_statement", "lexical_declaration", "variable_declaration":
		if p.NamedChildCount() == 1 {
			return p
		}
	}
	return nil
}

// Only reuse a construction from the immediately preceding standalone
// binding. An intervening call or alias could have changed the container.
func (b *openBlock) construction(lhs *sitter.Node, v possibleValue) *sitter.Node {
	assign := lhs.Parent()
	if assign == nil {
		return nil
	}
	var rhs *sitter.Node
	switch assign.Kind() {
	case "variable_declarator":
		rhs = assign.ChildByFieldName("value")
	case "assignment_expression", "assignment":
		rhs = assign.ChildByFieldName("right")
	}
	if rhs == nil || v.target == nil {
		return nil
	}
	if SameNode(rhs, v.target) {
		return rhs
	}
	if !simpleName(rhs) {
		return nil
	}
	prior := v.target.Parent()
	stmt := bindingStatement(assign)
	if prior == nil || stmt == nil || !SameNode(stmt.PrevNamedSibling(), bindingStatement(prior)) {
		return nil
	}
	left := prior.ChildByFieldName("left")
	if prior.Kind() == "variable_declarator" {
		left = prior.ChildByFieldName("name")
	}
	if !simpleName(left) || b.text(left) != b.text(rhs) {
		return nil
	}
	return v.target
}

func (b *openBlock) bindProjection(lhs *sitter.Node, v possibleValue, depth int) bool {
	switch lhs.Kind() {
	case "array_pattern", "object_pattern", "list_literal", "pattern_list", "tuple_pattern", "list_pattern":
	default:
		return false
	}
	rhs := b.construction(lhs, v)
	if rhs == nil {
		return false
	}
	var args map[string]openArgument
	switch rhs.Kind() {
	case "call_expression", "function_call_expression", "call":
		rhs, args = b.returnedMembers(rhs)
		if rhs == nil {
			return false
		}
	}
	switch rhs.Kind() {
	case "array", "object", "array_creation_expression", "tuple", "list", "expression_list":
	default:
		return false
	}
	left, ok := b.members(lhs)
	if !ok {
		return false
	}
	for _, m := range left {
		if !simpleName(m.value) && m.value.Kind() != "shorthand_property_identifier_pattern" {
			return false
		}
	}
	right, ok := b.members(rhs)
	if !ok {
		return false
	}
	values := map[string]*sitter.Node{}
	for _, m := range right {
		// Evaluating a sibling must not be able to replace a parameter
		// before the selected expression reads it.
		if args != nil && !simpleName(m.value) && !b.literal(m.value) {
			return false
		}
		values[m.key] = m.value
	}
	stmt := bindingStatement(lhs.Parent())
	if stmt == nil {
		return false
	}
	next := stmt.NextNamedSibling()
	for next != nil && (next.Kind() == "empty_statement" || next.Kind() == "comment") {
		next = next.NextNamedSibling()
	}
	if next == nil {
		return false
	}
	for _, m := range left {
		part := v
		part.selection = next
		selected := values[m.key]
		if selected != nil {
			if arg, ok := args[b.text(selected)]; ok && simpleName(selected) {
				part.projection = []analysis.Evidence{
					b.Evidence("actual_argument", arg.actual),
					b.Evidence("formal_parameter", arg.formal),
					b.Evidence("returned_member", selected),
					b.Evidence("assigned_name", m.value),
				}
				selected = arg.actual
			}
			if b.literal(selected) && !b.vars[b.text(m.value)].external {
				part.fixed = true
			}
		}
		b.bind(m.value, part, depth+1)
	}
	return true
}

// A closed local call can contribute a projection only when its sole
// statement constructs the result directly. Match argument positions to
// formal names, never to positions in the returned collection.
type openArgument struct{ formal, actual *sitter.Node }

func (b *openBlock) returnedMembers(call *sitter.Node) (*sitter.Node, map[string]openArgument) {
	name := call.ChildByFieldName("function")
	args := call.ChildByFieldName("arguments")
	if name == nil || args == nil || (name.Kind() != "identifier" && name.Kind() != "name") {
		return nil, nil
	}
	stmt := bindingStatement(call.Parent())
	if stmt == nil {
		return nil, nil
	}
	fn := stmt.PrevNamedSibling()
	for fn != nil && (fn.Kind() == "comment" || fn.Kind() == "empty_statement") {
		fn = fn.PrevNamedSibling()
	}
	if fn == nil || (fn.Kind() != "function_declaration" && fn.Kind() != "function_definition") || b.text(fn.ChildByFieldName("name")) != b.text(name) {
		return nil, nil
	}
	// The declaration must also be the one read by the walk.
	if !SameNode(fn, b.vars[b.text(name)].target) || b.StableFunction != nil && !b.StableFunction(call, fn) {
		return nil, nil
	}
	params, body := fn.ChildByFieldName("parameters"), fn.ChildByFieldName("body")
	if params == nil || body == nil || body.NamedChildCount() != 1 || params.NamedChildCount() != args.NamedChildCount() {
		return nil, nil
	}
	ret := body.NamedChild(0)
	if ret.Kind() != "return_statement" || ret.NamedChildCount() != 1 {
		return nil, nil
	}
	bindings := map[string]openArgument{}
	for i := uint(0); i < params.NamedChildCount(); i++ {
		p, a := params.NamedChild(i), args.NamedChild(i)
		if p.Kind() == "simple_parameter" {
			plain := p.ChildByFieldName("name")
			if b.text(plain) != b.text(p) {
				return nil, nil
			}
			p = plain
		}
		if a.Kind() == "argument" && a.NamedChildCount() == 1 {
			if b.text(a.NamedChild(0)) != b.text(a) {
				return nil, nil
			}
			a = a.NamedChild(0)
		}
		if !simpleName(p) || (!simpleName(a) && !b.literal(a)) {
			return nil, nil
		}
		if _, ok := bindings[b.text(p)]; ok {
			return nil, nil
		}
		bindings[b.text(p)] = openArgument{p, a}
	}
	return ret.NamedChild(0), bindings
}

// freshRead accepts only a use in the next statement. An earlier argument,
// expression or receiver that can execute code invalidates the selection.
// The surrounding walk continues with the original possible input.
func (b *openBlock) freshRead(n, statement *sitter.Node) bool {
	if n.StartByte() < statement.StartByte() || n.EndByte() > statement.EndByte() {
		return false
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "binary_expression", "binary_operator", "argument", "arguments", "argument_list",
			"call_expression", "function_call_expression", "call", "assignment_expression", "assignment",
			"expression_statement", "echo_statement", "return_statement":
		default:
			return false
		}
		for i := uint(0); i < p.NamedChildCount(); i++ {
			c := p.NamedChild(i)
			if c.StartByte() >= n.StartByte() || c.EndByte() > n.StartByte() {
				break
			}
			if simpleName(c) || b.literal(c) || c.Kind() == "name" || c.Kind() == "comment" {
				continue
			}
			if c.Kind() == "argument" && c.NamedChildCount() == 1 && simpleName(c.NamedChild(0)) {
				continue
			}
			if c.Kind() == "member_expression" && simpleName(c.ChildByFieldName("object")) && SameNode(c, p.ChildByFieldName("function")) {
				continue
			}
			return false
		}
		if SameNode(p, statement) {
			return true
		}
	}
	return false
}
