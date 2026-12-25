package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// The parts of a route are values: its path, verb and handler can stand in a constant,
// an object, a condition or another file. This file says which expressions stand for an
// expression. It follows names with the one resolver in origin_resolution.go and adds only
// what that leaves out: both sides of a condition, joined text, a member of what a name
// means, and whether the answer is complete.
//
// It is for registrations and names no framework. A form that needs a rule of its own
// does not belong here: the call then keeps its note.

const (
	maxValueDepth = 12
	maxValues     = 128
	maxTextLength = 2048
	maxElements   = maxValues + 1 // one more than is used, so that a longer list is known
	maxHandlers   = 64            // of one argument
)

// routeValue is an expression and the module it is written in.
type routeValue struct {
	m   *sourceModule
	n   *sitter.Node
	row *loopRow // the round of the loop that the expression is read in; see route_rows.go
	// wrapper is the call around the expression that the rules of handler() do not read:
	// wrap(row.handler). What it does before the handler runs is not known.
	wrapper *routeValue
	// partly says that it stands behind a part of the handlers that is not read.
	partly bool
	// named says that the code reaches it through a name: a list in a constant, a member,
	// an import or a row. It is not written in the call that registers the route.
	named bool
}

// valueMemory keeps the answers for an expression in one round of a loop. Without it a
// list that holds another list twice, and so on, is read again for each way to it.
type valueMemory struct{ of, texts, elements map[answerKey]valueAnswer }

type answerKey struct {
	n   uintptr
	row *loopRow
}

type valueAnswer struct {
	values []routeValue
	texts  []string
	whole  bool
}

func (s *moduleSet) memory() *valueMemory {
	if s.values == nil {
		s.values = &valueMemory{map[answerKey]valueAnswer{}, map[answerKey]valueAnswer{}, map[answerKey]valueAnswer{}}
	}
	return s.values
}

// at is another expression of the same module, read in the same round.
func (v routeValue) at(n *sitter.Node) routeValue {
	v.n = n
	return v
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
		out = append(out, routeValue{m: m, n: n})
	}
	return out
}

// valuesOf lists the expressions that v can be. whole is false when v can also be
// something that is not read. A value that the code changes later is not read.
func (s *moduleSet) valuesOf(v routeValue) (out []routeValue, whole bool) {
	return s.unchangedValues(v, 0)
}

func (s *moduleSet) unchangedValues(v routeValue, depth int) (out []routeValue, whole bool) {
	if v.n == nil || depth > maxValueDepth {
		return nil, false
	}
	key := answerKey{v.n.Id(), v.row}
	if known, ok := s.memory().of[key]; ok {
		return slices.Clone(known.values), known.whole
	}
	s.memory().of[key] = valueAnswer{} // a circle comes back here
	defer func() { s.memory().of[key] = valueAnswer{values: slices.Clone(out), whole: whole} }()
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
		left, read := s.valuesAt(v.at(v.n.ChildByFieldName(a)), depth+1)
		right, also := s.valuesAt(v.at(v.n.ChildByFieldName(b)), depth+1)
		return append(left, right...), read && also
	}
	switch v.n.Kind() {
	case "call_expression":
		if args := namedArgs(v.n.ChildByFieldName("arguments")); len(args) == 1 && textNode(v.n.ChildByFieldName("function"), v.m.src) == "Object.freeze" {
			return s.valuesAt(v.at(args[0]), depth+1)
		}
		if path, ok := moduleLoad(v.m, v.n); ok { // require('./routes') where a name could stand
			if refs := s.importRefs(v.m, path, "*", nil); len(refs) > 0 {
				return s.oneValue(v, refs, depth)
			}
		}
	case "ternary_expression":
		return both("consequence", "alternative")
	case "binary_expression":
		if op := textNode(v.n.ChildByFieldName("operator"), v.m.src); op == "||" || op == "??" {
			return both("left", "right")
		}
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression":
		if at, bound := s.inRow(v, 0); bound {
			return s.valuesAt(at, depth+1)
		}
		// What stands before the member can be a condition or a member itself.
		if key, ok := s.keyOf(v, depth); ok {
			objects, read := s.valuesAt(v.at(v.n.ChildByFieldName("object")), depth+1)
			for _, o := range objects {
				members, also := s.membersOf(o, key)
				read = read && also
				for _, member := range members {
					more, also := s.valuesAt(member, depth+1)
					out, read = append(out, more...), read && also
				}
			}
			if len(out) > 0 || slices.ContainsFunc(objects, func(o routeValue) bool { return o.n.Kind() == "object" || o.n.Kind() == "array" }) {
				return out, read
			}
		}
		return s.oneValue(v, s.resolveRefs(v.m, v.n, nil, 0), depth)
	}
	return []routeValue{v}, true
}

// keyOf is the name or the number in object.name, object['name'] and object[KEY].
func (s *moduleSet) keyOf(v routeValue, depth int) (string, bool) {
	if v.n.ChildByFieldName("object") == nil || v.n.Kind() != "member_expression" && v.n.Kind() != "subscript_expression" {
		return "", false
	}
	if key, ok := memberKey(v.n, v.m.src); ok {
		return key, true
	}
	keys, whole := s.textsOf(v.at(v.n.ChildByFieldName("index")), depth+1)
	if !whole || len(keys) != 1 {
		return "", false
	}
	return keys[0], true
}

// oneValue takes what the resolver found for v. With several definitions it is not
// known which one counts, so there is no value.
func (s *moduleSet) oneValue(v routeValue, refs []originRef, depth int) ([]routeValue, bool) {
	refs = distinct(refs)
	if len(refs) != 1 || len(refs[0].fields) > 0 {
		return nil, false
	}
	found := routeValue{m: refs[0].m, n: refs[0].n}
	if found.m == v.m {
		found.row = v.row
		if sameNode(found.n, v.n) {
			return []routeValue{found}, true
		}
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
	if v.n == nil || depth > maxValueDepth {
		return nil, false
	}
	key := answerKey{v.n.Id(), v.row}
	if known, ok := s.memory().texts[key]; ok {
		return slices.Clone(known.texts), known.whole
	}
	s.memory().texts[key] = valueAnswer{} // a circle comes back here
	defer func() { s.memory().texts[key] = valueAnswer{texts: slices.Clone(out), whole: whole} }()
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
		texts, read := s.textsOf(v.at(part), depth)
		joined := joinTexts(out, texts)
		out, whole = joined, whole && read && len(joined) == len(out)*len(texts)
	}
	return out, whole
}

func (s *moduleSet) templateTexts(v routeValue, depth int) ([]string, bool) {
	out, whole := []string{""}, true
	at, end := v.n.StartByte()+1, v.n.EndByte()-1
	for i := uint(0); i < v.n.NamedChildCount(); i++ {
		part := v.n.NamedChild(i)
		if part.Kind() != "template_substitution" {
			continue
		}
		texts, read := s.textsOf(v.at(part.NamedChild(0)), depth)
		joined := joinTexts(joinTexts(out, []string{string(v.m.src[at:part.StartByte()])}), texts)
		out, whole = joined, whole && read && len(joined) == len(out)*len(texts)
		at = part.EndByte()
	}
	return joinTexts(out, []string{string(v.m.src[at:end])}), whole
}

// joinTexts puts each text of after behind each text of before.
func joinTexts(before, after []string) []string {
	var out []string
	for _, a := range before {
		for _, b := range after {
			if len(out) < maxValues && len(a)+len(b) <= maxTextLength {
				out = append(out, a+b)
			}
		}
	}
	return out
}

// pathsOf lists the paths that v can be, also those of a list. The empty path is the
// place that a router is mounted at. other says that v is known to be something else, and
// no path: cache.get('name', done).
func (s *moduleSet) pathsOf(v routeValue) (paths []string, whole, other bool) {
	values, whole := s.listed(v)
	for _, at := range values {
		texts, read := s.textsOf(at, 0)
		whole = whole && read
		for _, text := range texts {
			if text != "" && !strings.HasPrefix(text, "/") && text != "*" {
				other = true
			} else if !slices.Contains(paths, text) {
				paths = append(paths, text)
			}
		}
	}
	return paths, whole && !other && len(paths) > 0, other && len(paths) == 0
}

// isPattern reports that a path stands for a regular expression in the code. Its text says
// nothing about which other path covers it: /admin/ also matches /shop/admin.
func (s *moduleSet) isPattern(v routeValue, path string) bool {
	if v.n == nil {
		return false
	}
	values, _ := s.listed(v)
	return slices.ContainsFunc(values, func(at routeValue) bool {
		found, _ := s.valuesOf(at)
		return slices.ContainsFunc(found, func(n routeValue) bool { return n.n.Kind() == "regex" && n.n.Utf8Text(n.m.src) == path })
	})
}

// verbsOf lists the HTTP methods that v can be, also those of a list; ALL is every one.
func (s *moduleSet) verbsOf(v routeValue) (verbs []string, whole bool) {
	if fn, name := memberCall(unwrapTS(v.n)); name != nil {
		if text := name.Utf8Text(v.m.src); text == "toLowerCase" || text == "toUpperCase" {
			v = v.at(fn.ChildByFieldName("object")) // the case says nothing about the verb
		}
	}
	values, whole := s.listed(v)
	for _, at := range values {
		texts, read := s.textsOf(at, 0)
		whole = whole && read
		for _, text := range texts {
			verb := httpMethod(text)
			if text == "*" || strings.EqualFold(text, "all") {
				verb = "ALL"
			}
			if verb == "" {
				whole = false
			} else if !slices.Contains(verbs, verb) {
				verbs = append(verbs, verb)
			}
		}
	}
	return verbs, whole && len(verbs) > 0
}

// handlersOf lists the functions that stand for one handler argument: a list is all of its
// functions in their order. A list is opened only when there is exactly one way to read it.
// A part with more ways, such as ...(test ? [login] : []), stays in its place as it is
// written. A function that the call reaches through a name is named: the code can change
// a list under its name in many ways, so a login there perhaps does not run.
func (s *moduleSet) handlersOf(v routeValue) []routeValue {
	var out []routeValue
	var open func(v routeValue, depth int, named bool)
	open = func(v routeValue, depth int, named bool) {
		if v.n = unwrapTS(v.n); v.n == nil || len(out) > maxHandlers {
			return
		}
		list := v
		if v.n.Kind() == "spread_element" {
			list = v.at(v.n.NamedChild(0))
		} else {
			if _, bound := s.inRow(v, 0); bound {
				named = true // a part of a row
			}
			v = s.handlerValue(v)
			list = v
		}
		v.named = v.named || named
		values, whole := s.valuesOf(list)
		if !whole || len(values) != 1 || depth > maxValueDepth || otherName(values[0]) {
			out = append(out, v)
			return
		}
		// A list that is not written where the call reads it is reached through a name.
		named = named || values[0].m != list.m || !inside(values[0].n, list.n)
		list = values[0]
		fn, name := memberCall(list.n)
		switch {
		case list.n.Kind() == "array":
			for _, e := range namedArgs(list.n) {
				open(list.at(e), depth+1, named)
			}
		case name != nil && name.Utf8Text(list.m.src) == "concat":
			for _, e := range append([]*sitter.Node{fn.ChildByFieldName("object")}, namedArgs(list.n.ChildByFieldName("arguments"))...) {
				open(list.at(e), depth+1, named)
			}
		default:
			out = append(out, v)
		}
	}
	if open(v, 0, false); len(out) > maxHandlers {
		s.routeLimits.note(v.m.file, v.n, "more than 64 handlers in one argument of a route are not read")
		return []routeValue{v}
	}
	return out
}

// afterUnread marks each handler that stands behind a part that is not read: what that
// part holds, and so where a later function stands, is not known.
func afterUnread(stages []routeValue) {
	unread := false
	for i := range stages {
		stages[i].partly = stages[i].partly || unread
		unread = unread || stages[i].n != nil && stages[i].n.Kind() == "spread_element"
	}
}

// otherName reports a list that gets a second name. The code can change the list under that
// name, so it is not known what it holds when a route reads it.
func otherName(list routeValue) bool {
	name, _ := definedName(list)
	if list.n.Kind() != "array" || name == "" || strings.Contains(name, ".") {
		return false
	}
	return slices.ContainsFunc(list.m.identifiers(name), func(id *sitter.Node) bool {
		switch p := id.Parent(); p.Kind() {
		case "variable_declarator":
			return sameNode(p.ChildByFieldName("value"), id)
		case "assignment_expression":
			return sameNode(p.ChildByFieldName("right"), id) && p.ChildByFieldName("left").Kind() == "identifier"
		}
		return false
	})
}

// everyHandler lists each function that a handler argument can be or hold, whatever way the
// code takes.
func (s *moduleSet) everyHandler(v routeValue) []routeValue {
	if v.n = unwrapTS(v.n); v.n != nil && v.n.Kind() == "spread_element" {
		v.n = v.n.NamedChild(0)
	}
	out, _ := s.valuesOf(v)
	elements, _ := s.elementsOf(v, 0)
	return append(out, elements...)
}

// choicesOf lists the handlers of a condition when each of them is read.
func (s *moduleSet) choicesOf(v routeValue) []routeValue {
	values, whole := s.valuesOf(v)
	if !whole || len(values) < 2 {
		return []routeValue{v}
	}
	for _, at := range values {
		if _, body, _, _ := s.handler(at.m, at.n); body == nil {
			return []routeValue{v}
		}
	}
	return values
}

// handlerValue gives the function that stands for a handler which the rules of
// handler() do not read where the route names it: a member of an object or of an
// instance, a function defined beside the registration, or require('./show').
func (s *moduleSet) handlerValue(v routeValue) routeValue {
	v.n = unwrapTS(v.n)
	if at, bound := s.inRow(v, 0); bound && at.n != nil {
		v = at // not a function of the module that has the name of the variable
		v.n = unwrapTS(v.n)
	}
	if v.n == nil {
		return v
	}
	switch v.n.Kind() {
	case "identifier", "member_expression", "subscript_expression":
	case "call_expression":
		if _, ok := moduleLoad(v.m, v.n); !ok {
			return v
		}
	default:
		return v
	}
	if s.hasBody(v) {
		return v
	}
	if values, whole := s.valuesOf(v); whole && len(values) == 1 && s.hasBody(values[0]) {
		return values[0]
	}
	return v
}

// routeHandler is handlerValue for the last function of a route. It also looks into a call
// that gets the handler of a row: wrap(row.handler). The rules of handler() do that when
// the argument is a function or its name.
func (s *moduleSet) routeHandler(v routeValue) routeValue {
	v = s.passedOn(s.handlerValue(v))
	if v.n == nil || v.n.Kind() != "call_expression" || s.hasBody(v) {
		return v
	}
	args := namedArgs(v.n.ChildByFieldName("arguments"))
	if len(args) == 0 {
		return v
	}
	last := v.at(args[len(args)-1])
	if _, bound := s.inRow(last, 0); !bound {
		return v
	}
	if inner := s.handlerValue(last); s.hasBody(inner) && inner.n.Kind() != "call_expression" {
		inner.wrapper = &v
		return inner
	}
	return v
}
