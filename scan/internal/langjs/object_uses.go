package langjs

import (
	"maps"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// nameUses says how a function uses a name that can hold an object. A path is the object
// itself, "", or a field in it, ".a.b".
type nameUses struct {
	declared bool
	assigned bool                        // a plain assignment sets a field
	values   map[string]map[uintptr]bool // here the object at a path gets another holder, which can change it
	changed  map[string]bool             // here something that the flow does not read can change it
	anyField bool                        // one of these paths has a key that is not known
}

// closedAt keeps the statement that all fields of an object are known (allFields) when a name
// holds the object at n. It holds only when the function does nothing with the object but read and set its fields: any other
// use can change it where this reading does not see it. The use at n itself is allowed. Where
// it does not hold, a field that an alternative was read not to have can be anything in it.
func (f *flow) closedAt(v value, name string, n *sitter.Node) value {
	var uses *nameUses
	v, _ = f.closedPath(v, "", func() *nameUses {
		if uses == nil {
			uses = f.module.usesOf(name, n)
		}
		return uses
	}, n)
	return v
}

// closedPath does this for the object at a path and those inside it. It reports a change.
func (f *flow) closedPath(v value, path string, uses func() *nameUses, n *sitter.Node) (value, bool) {
	closed := v.allFields
	if v.allFields {
		u := uses()
		others := len(u.values[path])
		if u.values[path][n.Id()] {
			others--
		}
		closed = others == 0 && !u.changed[path] && !(path != "" && u.anyField) && !(u.assigned && f.client != nil)
	}
	var fields map[string]value
	for name, field := range v.fields {
		opened := field.absent && !closed
		if opened {
			field = f.either(field, originsOf(v), n)
			field.absent = false
		}
		next, changed := field, false
		if field.fields != nil {
			next, changed = f.closedPath(field, path+"."+name, uses, n)
		}
		if opened || changed {
			if fields == nil {
				fields = maps.Clone(v.fields)
			}
			fields[name] = next
		}
	}
	changed := fields != nil || closed != v.allFields
	if fields != nil {
		v.fields = fields
	}
	v.allFields = closed
	return v, changed
}

// usesOf finds the uses of a name in the function that declares it, or in the file.
func (m *sourceModule) usesOf(name string, n *sitter.Node) *nameUses {
	for scope := enclosingFunction(n); ; scope = enclosingFunction(scope) {
		at := scope
		if at == nil {
			at = m.tree.RootNode()
		}
		uses, ok := m.objectUses[at.Id()]
		if !ok {
			uses = readUses(at, m.src)
			if m.objectUses == nil {
				m.objectUses = map[uintptr]map[string]*nameUses{}
			}
			m.objectUses[at.Id()] = uses
		}
		if u := uses[name]; scope == nil || u != nil && u.declared {
			if u == nil {
				u = &nameUses{changed: map[string]bool{"": true}, anyField: true}
			}
			return u
		}
	}
}

func readUses(scope *sitter.Node, src []byte) map[string]*nameUses {
	out := map[string]*nameUses{}
	var walk func(n, fn *sitter.Node)
	walk = func(n, fn *sitter.Node) {
		if !sameNode(n, scope) && (isFunction(n) || n.Kind() == "function_declaration" || n.Kind() == "generator_function_declaration" || n.Kind() == "method_definition") {
			fn = n
		}
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
			name := n.Utf8Text(src)
			u := out[name]
			if u == nil {
				u = &nameUses{values: map[string]map[uintptr]bool{}, changed: map[string]bool{}}
				out[name] = u
			}
			u.note(n, sameNode(fn, scope), src)
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i), fn)
		}
	}
	walk(scope, scope)
	return out
}

// note reads one use. own reports that it stands in the function of the name itself and not
// in one inside it, which can run at another time.
func (u *nameUses) note(n *sitter.Node, own bool, src []byte) {
	p := n.Parent()
	is := func(parent, child *sitter.Node, field string) bool {
		return sameNode(parent.ChildByFieldName(field), child)
	}
	if p.Kind() == "member_expression" && is(p, n, "property") {
		return
	}
	top, path, holder := n, "", ""
	for (p.Kind() == "member_expression" || p.Kind() == "subscript_expression") && is(p, top, "object") {
		key := writtenKey(p, src)
		u.anyField = u.anyField || key == ""
		top, holder, path = p, path, path+"."+key
		p = p.Parent()
	}
	switch kind := p.Kind(); {
	case kind == "assignment_expression" && is(p, top, "left"):
		if !own {
			u.changed[holder] = true
		}
		u.assigned = u.assigned || !sameNode(top, n)
	case sameNode(top, n) && bindsName(n):
		u.declared = u.declared || own
	case kind == "augmented_assignment_expression" && is(p, top, "left"), kind == "update_expression",
		kind == "unary_expression" && p.Child(0).Kind() == "delete", kind == "call_expression" && is(p, top, "function") && !sameNode(top, n),
		kind == "for_in_statement" && is(p, top, "left"), kind == "array_pattern", kind == "pair_pattern", kind == "rest_pattern",
		kind == "object_pattern", kind == "assignment_pattern" && is(p, top, "left"), kind == "object_assignment_pattern" && is(p, top, "left"):
		u.changed[holder] = true
	case kind == "spread_element", kind == "call_expression" && is(p, top, "function"):
		// the fields are copied, and the function is not an object with fields here
	default:
		if u.values[path] == nil {
			u.values[path] = map[uintptr]bool{}
		}
		u.values[path][n.Id()] = true
	}
}

// writtenKey is the key that a member or subscript expression names, or "".
func writtenKey(n *sitter.Node, src []byte) string {
	if n.Kind() == "member_expression" {
		return n.ChildByFieldName("property").Utf8Text(src)
	}
	key, _ := stringLiteral(n.ChildByFieldName("index"), src)
	return key
}

// bindsName reports a name that a declaration or a parameter introduces here.
func bindsName(n *sitter.Node) bool {
	for at, p := n, n.Parent(); p != nil; at, p = p, p.Parent() {
		switch p.Kind() {
		case "object_pattern", "array_pattern", "rest_pattern", "pair_pattern", "object_assignment_pattern", "assignment_pattern":
			if left := p.ChildByFieldName("left"); left != nil && !sameNode(left, at) {
				return false
			}
			if key := p.ChildByFieldName("key"); key != nil && sameNode(key, at) {
				return false
			}
		case "variable_declarator":
			return sameNode(p.ChildByFieldName("name"), at)
		case "for_in_statement":
			return p.ChildByFieldName("kind") != nil && sameNode(p.ChildByFieldName("left"), at)
		case "formal_parameters", "required_parameter", "optional_parameter", "catch_clause":
			return true
		case "arrow_function":
			return sameNode(p.ChildByFieldName("parameter"), at)
		case "function_declaration", "class_declaration", "function_expression", "generator_function_declaration":
			return sameNode(p.ChildByFieldName("name"), at)
		default:
			return false
		}
	}
	return false
}
