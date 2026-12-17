package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// The parts of a route are values: its path, verb and handler can stand in a constant,
// an object, a condition or another file. This file says which expressions stand for an
// expression. It follows names with the one resolver of package_origin.go and adds only
// what that leaves out: both sides of a condition, joined text, a member of what a name
// means, and whether the answer is complete.
//
// It is for registrations and names no framework. A form that needs a rule of its own
// does not belong here: the call then keeps its note.

const (
	maxValueDepth = 12
	maxValues     = 128
)

// routeValue is an expression and the module it is written in.
type routeValue struct {
	m *sourceModule
	n *sitter.Node
}

// name is how the code names the value: a function by its name.
func (v routeValue) name() string {
	if v.n.Kind() == "function_declaration" || v.n.Kind() == "method_definition" {
		return textNode(v.n.ChildByFieldName("name"), v.m.src)
	}
	return textNode(v.n, v.m.src)
}

// valuesIn gives each expression its module.
func valuesIn(m *sourceModule, nodes []*sitter.Node) []routeValue {
	var out []routeValue
	for _, n := range nodes {
		out = append(out, routeValue{m, n})
	}
	return out
}

// valuesOf lists the expressions that v can be. whole is false when v can also be
// something that is not read. A value that the code changes later is not read.
func (s *moduleSet) valuesOf(v routeValue) (out []routeValue, whole bool) {
	return s.unchangedValues(v, 0)
}

func (s *moduleSet) unchangedValues(v routeValue, depth int) (out []routeValue, whole bool) {
	values, whole := s.valuesAt(v, depth)
	for _, found := range values {
		if changedLater(v, found) || changedLater(found, found) {
			whole = false
		} else {
			out = append(out, found)
		}
	}
	return out, whole
}

func (s *moduleSet) valuesAt(v routeValue, depth int) (out []routeValue, whole bool) {
	v.n = unwrapTS(v.n)
	if v.n == nil || v.m == nil || depth > maxValueDepth {
		return nil, false
	}
	both := func(a, b string) ([]routeValue, bool) {
		left, read := s.valuesAt(routeValue{v.m, v.n.ChildByFieldName(a)}, depth+1)
		right, also := s.valuesAt(routeValue{v.m, v.n.ChildByFieldName(b)}, depth+1)
		return append(left, right...), read && also
	}
	switch v.n.Kind() {
	case "ternary_expression":
		return both("consequence", "alternative")
	case "binary_expression":
		if op := textNode(v.n.ChildByFieldName("operator"), v.m.src); op == "||" || op == "??" {
			return both("left", "right")
		}
	case "identifier", "shorthand_property_identifier":
		return s.oneValue(v, s.resolveRefs(v.m, v.n, nil, 0), depth)
	case "member_expression", "subscript_expression":
		// What stands before the member can be a condition or a member itself.
		if key, ok := memberKey(v.n, v.m.src); ok {
			objects, read := s.valuesAt(routeValue{v.m, v.n.ChildByFieldName("object")}, depth+1)
			for _, o := range objects {
				if o.n.Kind() == "object" && spreadAfter(o, key) {
					return nil, false
				}
				more, also := s.oneValue(v, s.resolveRefs(o.m, o.n, []string{key}, 0), depth)
				out, read = append(out, more...), read && also
			}
			if len(out) > 0 {
				return out, read
			}
		}
		return s.oneValue(v, s.resolveRefs(v.m, v.n, nil, 0), depth)
	}
	return []routeValue{v}, true
}

// spreadAfter reports { key: a, ...other }: the spread can replace the member.
func spreadAfter(object routeValue, key string) bool {
	last := false
	for i := uint(0); i < object.n.NamedChildCount(); i++ {
		switch p := object.n.NamedChild(i); {
		case p.Kind() == "spread_element":
			last = true
		case strings.Trim(textNode(p.ChildByFieldName("key"), object.m.src), "\"'") == key, textNode(p.ChildByFieldName("name"), object.m.src) == key, p.Utf8Text(object.m.src) == key:
			last = false
		}
	}
	return last
}

// oneValue takes what the resolver found for v. With several definitions it is not
// known which one counts, so there is no value.
func (s *moduleSet) oneValue(v routeValue, refs []originRef, depth int) ([]routeValue, bool) {
	refs = distinct(refs)
	if len(refs) != 1 || len(refs[0].fields) > 0 {
		return nil, false
	}
	found := routeValue{refs[0].m, refs[0].n}
	if sameNode(found.n, v.n) && found.m == v.m {
		return []routeValue{found}, true
	}
	return s.valuesAt(found, depth+1)
}

// changedLater reports that the module of v writes to the value that v names, after the
// one assignment that can define it.
func changedLater(v, value routeValue) bool {
	text, by := definedName(value)
	if n := unwrapTS(v.n); n.Kind() == "identifier" || n.Kind() == "member_expression" {
		text = exportedText(n.Utf8Text(v.m.src))
	}
	return text != "" && v.m.writesTo(text, by, value.n.Kind() == "array" || value.n.Kind() == "object")
}

// definedName is the name of a value where it is defined: P.a for '/a' in
// const P = { a: '/a' }. An element of a list has the name of the list. by is the target
// of the assignment that defines it, if one does.
func definedName(v routeValue) (name, by string) {
	for n, p := v.n, v.n.Parent(); p != nil; n, p = p, p.Parent() {
		switch p.Kind() {
		case "variable_declarator":
			return strings.TrimSuffix(textNode(p.ChildByFieldName("name"), v.m.src)+"."+name, "."), ""
		case "assignment_expression":
			by = exportedText(textNode(p.ChildByFieldName("left"), v.m.src))
			if sameNode(p.ChildByFieldName("left"), n) {
				return "", ""
			}
			return exportedText(strings.TrimSuffix(by+"."+name, ".")), by
		case "pair":
			name = strings.TrimSuffix(strings.Trim(textNode(p.ChildByFieldName("key"), v.m.src), "\"'")+"."+name, ".")
		case "array":
			name = ""
		case "object", "parenthesized_expression", "as_expression", "satisfies_expression":
		default:
			return "", ""
		}
	}
	return "", ""
}

// exportedText drops exports in front of a name, which the module has without it too.
func exportedText(text string) string {
	return strings.TrimPrefix(strings.TrimPrefix(text, "module."), "exports.")
}

// readingMethods are the methods that leave a list or an object as it is.
var readingMethods = map[string]bool{"forEach": true, "map": true, "filter": true, "concat": true, "slice": true, "find": true, "some": true, "every": true,
	"includes": true, "indexOf": true, "join": true, "keys": true, "values": true, "entries": true, "flat": true, "flatMap": true, "reduce": true, "at": true}

// writesTo reports an assignment to the name or member, to a part of it or to what it
// is a part of, without the one assignment to by. For a list or an object also a method
// that can change it: rows.push(row).
func (m *sourceModule) writesTo(text, by string, methods bool) bool {
	if m.written == nil {
		m.written = map[string]int{}
		for _, target := range m.bindingWrites().targets {
			m.written[exportedText(target.Utf8Text(m.src))]++
		}
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			if fn, name := memberCall(call); name != nil && !readingMethods[name.Utf8Text(m.src)] {
				m.written[exportedText(fn.ChildByFieldName("object").Utf8Text(m.src))+"()"]++
			}
		})
	}
	if methods && m.written[text+"()"] > 0 {
		return true
	}
	for at, times := range m.written {
		if at == by && times == 1 {
			continue
		}
		if !strings.HasSuffix(at, "()") && (at == text || strings.HasPrefix(at, text+".") || strings.HasPrefix(at, text+"[") || strings.HasPrefix(text, at+".")) {
			return true
		}
	}
	return false
}

// textsOf lists the texts that v can be: a string, a number, joined text, and a regular
// expression as it is written.
func (s *moduleSet) textsOf(v routeValue, depth int) (out []string, whole bool) {
	values, whole := s.unchangedValues(v, depth)
	for _, at := range values {
		texts, read := s.textsAt(at, depth+1)
		out, whole = append(out, texts...), whole && read
	}
	return out, whole
}

func (s *moduleSet) textsAt(v routeValue, depth int) ([]string, bool) {
	var parts []*sitter.Node
	switch v.n.Kind() {
	case "string":
		text, ok := stringLiteral(v.n, v.m.src)
		return []string{text}, ok
	case "number", "regex":
		return []string{v.n.Utf8Text(v.m.src)}, true
	case "template_string":
		return s.templateTexts(v, depth)
	case "binary_expression":
		if textNode(v.n.ChildByFieldName("operator"), v.m.src) != "+" {
			return nil, false
		}
		parts = []*sitter.Node{v.n.ChildByFieldName("left"), v.n.ChildByFieldName("right")}
	default:
		return nil, false
	}
	out, whole := []string{""}, true
	for _, part := range parts {
		texts, read := s.textsOf(routeValue{v.m, part}, depth)
		out, whole = joinTexts(out, texts), whole && read
	}
	return out, whole && len(out) < maxValues
}

func (s *moduleSet) templateTexts(v routeValue, depth int) ([]string, bool) {
	out, whole := []string{""}, true
	at, end := v.n.StartByte()+1, v.n.EndByte()-1
	for i := uint(0); i < v.n.NamedChildCount(); i++ {
		part := v.n.NamedChild(i)
		if part.Kind() != "template_substitution" {
			continue
		}
		texts, read := s.textsOf(routeValue{v.m, part.NamedChild(0)}, depth)
		out, whole = joinTexts(joinTexts(out, []string{string(v.m.src[at:part.StartByte()])}), texts), whole && read
		at = part.EndByte()
	}
	return joinTexts(out, []string{string(v.m.src[at:end])}), whole && len(out) < maxValues
}

// joinTexts puts each text of after behind each text of before.
func joinTexts(before, after []string) []string {
	var out []string
	for _, a := range before {
		for _, b := range after {
			if len(out) < maxValues {
				out = append(out, a+b)
			}
		}
	}
	return out
}

// pathsOf lists the paths that v can be. other says that v is known to be something
// else: cache.get('name', done).
func (s *moduleSet) pathsOf(v routeValue) (paths []string, whole, other bool) {
	values, whole := s.valuesOf(v)
	for _, at := range values {
		texts, read := s.textsAt(at, 0)
		whole = whole && read
		for _, text := range texts {
			if !strings.HasPrefix(text, "/") && text != "*" {
				return nil, whole, true
			}
			if !slices.Contains(paths, text) {
				paths = append(paths, text)
			}
		}
	}
	return paths, whole, false
}

// handlerValue gives the function that stands for a handler which the rules of
// handler() do not read where the route names it: a member of an object or of an
// instance, or a function defined beside the registration.
func (s *moduleSet) handlerValue(v routeValue) routeValue {
	v.n = unwrapTS(v.n)
	if v.n == nil || v.n.Kind() != "identifier" && v.n.Kind() != "member_expression" && v.n.Kind() != "subscript_expression" {
		return v
	}
	if _, body, _, _ := s.handler(v.m, v.n); body != nil {
		return v
	}
	if values, whole := s.valuesOf(v); whole && len(values) == 1 {
		if _, body, _, _ := s.handler(values[0].m, values[0].n); body != nil {
			return values[0]
		}
	}
	return v
}
