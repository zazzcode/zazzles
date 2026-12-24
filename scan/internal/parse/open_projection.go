package parse

import (
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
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
		values[m.key] = m.value
	}
	for _, m := range left {
		part := v
		if selected := values[m.key]; selected != nil && b.literal(selected) {
			part = possibleValue{target: selected, indirect: true}
		}
		b.bind(m.value, part, depth+1)
	}
	return true
}
