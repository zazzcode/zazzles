package langjs

import (
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A list gives one route for each element. This file reads the loop around a
// registration row by row: path, verb and handler are read with the same row, so they
// never come from two elements.

// loopRow is one round of a loop: the element that its variable stands for.
type loopRow struct {
	m       *sourceModule
	loop    *sitter.Node // the for...of statement, or the function given to forEach or map
	pattern *sitter.Node // the variable, or the names that are taken out of the element
	value   routeValue
	up      *loopRow // the row of the loop around this one
}

// rowsOf lists the rounds of the loops around a call. Without a loop there is one round
// without a row. whole is false when a list has more elements than are read.
func (s *moduleSet) rowsOf(m *sourceModule, call *sitter.Node) (rows []*loopRow, whole bool) {
	type loop struct{ at, pattern, list *sitter.Node }
	var loops []loop
	for p := call.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "for_in_statement" && textNode(p.ChildByFieldName("operator"), m.src) == "of" {
			loops = append(loops, loop{p, p.ChildByFieldName("left"), p.ChildByFieldName("right")})
		}
		if !scopeFunction(p) {
			continue
		}
		fn, name := memberCall(p.Parent().Parent())
		patterns := parameterPatterns(p)
		if name == nil || len(patterns) == 0 || name.Utf8Text(m.src) != "forEach" && name.Utf8Text(m.src) != "map" {
			break
		}
		loops = append(loops, loop{p, patterns[0], fn.ChildByFieldName("object")})
	}
	slices.Reverse(loops)
	rows, whole = []*loopRow{nil}, true
	for _, l := range loops {
		var next []*loopRow
		for _, up := range rows {
			elements, read := s.elementsOf(routeValue{m: m, n: l.list, row: up}, 0)
			whole = whole && read
			if len(elements) == 0 {
				next = append(next, up) // the variable has no value; the rest can be read
			}
			for _, e := range elements {
				if len(next) > maxValues {
					whole = false
					break
				}
				next = append(next, &loopRow{m: m, loop: l.at, pattern: l.pattern, value: e, up: up})
			}
		}
		rows = next
	}
	return rows, whole
}

// elementsOf lists the elements of a list, with those of a spread and of concat.
func (s *moduleSet) elementsOf(v routeValue, depth int) (out []routeValue, whole bool) {
	if v.n == nil || depth > maxValueDepth {
		return nil, false
	}
	key := answerKey{v.n.Id(), v.row}
	if known, ok := s.memory().elements[key]; ok {
		return slices.Clone(known.values), known.whole
	}
	s.memory().elements[key] = valueAnswer{} // a circle comes back here
	defer func() {
		if len(out) > maxElements {
			out, whole = out[:maxElements], false
		}
		s.memory().elements[key] = valueAnswer{values: slices.Clone(out), whole: whole}
	}()
	lists, whole := s.unchangedValues(v, depth)
	add := func(v routeValue) {
		more, read := s.elementsOf(v, depth+1)
		out, whole = append(out, more...), whole && read
	}
	for _, list := range lists {
		fn, name := memberCall(list.n)
		switch {
		case list.n.Kind() == "array":
			for _, e := range namedArgs(list.n) {
				if e.Kind() == "spread_element" {
					add(list.at(e.NamedChild(0)))
				} else {
					out = append(out, list.at(e))
				}
			}
		case name != nil && name.Utf8Text(list.m.src) == "concat":
			add(list.at(fn.ChildByFieldName("object")))
			for _, e := range namedArgs(list.n.ChildByFieldName("arguments")) {
				if values, read := s.unchangedValues(list.at(e), depth+1); read && len(values) == 1 && values[0].n.Kind() == "object" {
					out = append(out, values[0])
				} else {
					add(list.at(e))
				}
			}
		default:
			whole = false
		}
	}
	return out, whole
}

// listed gives the elements when v is a list, and else v itself.
func (s *moduleSet) listed(v routeValue) ([]routeValue, bool) {
	values, whole := s.valuesOf(v)
	if len(values) == 1 && whole && values[0].n.Kind() != "array" && values[0].n.Kind() != "call_expression" {
		return values, true
	}
	if elements, read := s.elementsOf(v, 0); len(elements) > 0 {
		return elements, read
	}
	return values, whole
}

// inRow replaces a name that a loop gives a value, or a member of it, by the expression
// in the row. bound says that v depends on a loop. The result has no node when the row
// is not known.
func (s *moduleSet) inRow(v routeValue, depth int) (out routeValue, bound bool) {
	v.n = unwrapTS(v.n)
	if v.n == nil || depth > maxValueDepth {
		return v, false
	}
	switch v.n.Kind() {
	case "identifier", "shorthand_property_identifier":
		name := v.n.Utf8Text(v.m.src)
		for r := v.row; r != nil; r = r.up {
			if r.m == v.m && inside(v.n, r.loop) {
				if _, ok := patternPath(r.pattern, name, v.m.src); ok {
					return s.picked(r.m, r.pattern, name, r.value), true
				}
			}
		}
		for p := v.n.Parent(); p != nil; p = p.Parent() {
			if p.Kind() == "for_in_statement" && !inside(v.n, p.ChildByFieldName("right")) {
				if _, ok := patternPath(p.ChildByFieldName("left"), name, v.m.src); ok {
					return routeValue{m: v.m}, true
				}
			}
		}
		// const { path, handler } = row, written inside the loop
		if defs := s.nameDefs(v.m, v.n); v.row != nil && len(defs) == 1 && defs[0].imp == nil && defs[0].param == nil && defs[0].ref.n != nil && defs[0].ref.m == v.m && !sameNode(defs[0].ref.n, v.n) {
			if at, bound := s.inRow(v.at(defs[0].ref.n), depth+1); bound {
				for _, key := range defs[0].ref.fields {
					at = s.memberOf(at, key)
				}
				return at, true
			}
		}
	case "member_expression", "subscript_expression":
		object, bound := s.inRow(v.at(v.n.ChildByFieldName("object")), depth+1)
		if !bound {
			return v, false
		}
		if key, ok := memberKey(v.n, v.m.src); ok {
			return s.memberOf(object, key), true
		}
		return routeValue{m: v.m}, true
	}
	return v, false
}

func inside(n, outer *sitter.Node) bool {
	return outer != nil && outer.StartByte() <= n.StartByte() && n.EndByte() <= outer.EndByte()
}

// picked is what a name of a pattern in m gets from a value.
func (s *moduleSet) picked(m *sourceModule, pattern *sitter.Node, name string, value routeValue) routeValue {
	has := func(p *sitter.Node) bool { _, ok := patternPath(p, name, m.src); return ok }
	switch pattern.Kind() {
	case "identifier":
		return value
	case "object_pattern":
		for _, p := range namedArgs(pattern) {
			switch {
			case !has(p):
			case p.Kind() == "shorthand_property_identifier_pattern":
				return s.memberOf(value, name)
			case p.Kind() == "pair_pattern":
				return s.picked(m, p.ChildByFieldName("value"), name, s.memberOf(value, strings.Trim(textNode(p.ChildByFieldName("key"), m.src), `"'`)))
			}
		}
	case "array_pattern":
		i := 0
		for c := uint(0); c < pattern.ChildCount(); c++ {
			switch p := pattern.Child(c); {
			case p.Kind() == ",":
				i++
			case p.IsNamed() && p.Kind() != "comment" && has(p):
				return s.picked(m, p, name, s.memberOf(value, strconv.Itoa(i)))
			}
		}
	}
	return routeValue{m: value.m} // a default or a rest
}

// memberOf is the one value that an object or list has at key, or no node.
func (s *moduleSet) memberOf(v routeValue, key string) routeValue {
	none := routeValue{m: v.m}
	if v.n == nil {
		return none
	}
	objects, whole := s.valuesOf(v)
	if !whole || len(objects) != 1 {
		return none
	}
	if members, read := s.membersOf(objects[0], key); read && len(members) == 1 {
		return members[0]
	}
	return none
}

// membersOf lists what an object or list has at key, as it is written there.
func (s *moduleSet) membersOf(o routeValue, key string) ([]routeValue, bool) {
	switch o.n.Kind() {
	case "array":
		i, err := strconv.Atoi(key)
		elements, whole := s.elementsOf(o, 0)
		if err != nil || !whole || i < 0 || i >= len(elements) || strings.Contains(strings.ReplaceAll(o.n.Utf8Text(o.m.src), " ", ""), ",,") {
			return nil, false
		}
		return elements[i : i+1], true
	case "object":
		var found *sitter.Node
		for i := uint(0); i < o.n.NamedChildCount(); i++ {
			switch p := o.n.NamedChild(i); p.Kind() {
			case "spread_element":
				found = nil // it can replace what stands before it
			case "pair":
				if strings.Trim(textNode(p.ChildByFieldName("key"), o.m.src), `"'`) == key {
					found = p.ChildByFieldName("value")
				}
			case "method_definition":
				if textNode(p.ChildByFieldName("name"), o.m.src) == key {
					found = p
				}
			case "shorthand_property_identifier":
				if p.Utf8Text(o.m.src) == key {
					found = p
				}
			}
		}
		if found == nil {
			return nil, false
		}
		return []routeValue{o.at(found)}, true
	}
	refs := distinct(s.resolveRefs(o.m, o.n, []string{key}, 0))
	if len(refs) != 1 || len(refs[0].fields) > 0 {
		return nil, false
	}
	return []routeValue{{m: refs[0].m, n: refs[0].n}}, true
}

// routePart is one route that a call makes.
type routePart struct {
	verb, path string
	reg        routeRegistration // with the row and the handlers of this route
	index      int               // the round of the loops
	option     int               // the choice of the handler
}

// choice tells the routes apart that a condition gives one call.
func (p routePart) choice() string {
	if p.option == 0 {
		return ""
	}
	return ":choice:" + strconv.Itoa(p.option)
}

// partHandler is the last function of the route.
func (s *moduleSet) partHandler(m *sourceModule, p routePart) routeValue {
	stages := s.stagesOf(m, p.reg)
	return stages[len(stages)-1]
}

// routeParts lists the routes of receiver.verb(path, ...handlers): one for each row,
// path, verb and choice of handler. verbs reads the verb in a row. other says that
// the call is known to be no route.
func (s *moduleSet) routeParts(m *sourceModule, reg routeRegistration, verbs func(*loopRow) ([]string, bool)) (parts []routePart, whole, other bool) {
	if reg.path == nil || len(reg.handlers()) == 0 {
		return nil, false, false
	}
	rows, whole := s.rowsOf(m, reg.call)
	for i, row := range rows {
		names, read := verbs(row)
		paths, also, not := s.pathsOf(routeValue{m: m, n: reg.path, row: row})
		if not {
			return nil, false, true
		}
		whole = whole && read && also
		reg.row, reg.stages = row, nil
		stages := s.stagesOf(m, reg)
		if len(stages) == 0 {
			whole = false
			continue
		}
		choices := s.choicesOf(stages[len(stages)-1])
		for _, verb := range names {
			for _, path := range paths {
				for o, choice := range choices {
					if len(parts) == maxValues {
						return parts, false, false
					}
					p := routePart{verb: verb, path: path, reg: reg, index: i, option: o}
					if len(choices) > 1 {
						p.reg.stages = append(slices.Clone(stages[:len(stages)-1]), choice)
					}
					if row == nil || !slices.ContainsFunc(parts, func(q routePart) bool { return s.sameRoute(m, p, q) }) {
						parts = append(parts, p)
					}
				}
			}
		}
	}
	return parts, whole, false
}

// sameRoute reports two rounds that register the same handler again. A function written
// in the loop is another one each round.
func (s *moduleSet) sameRoute(m *sourceModule, p, q routePart) bool {
	if p.verb != q.verb || p.path != q.path {
		return false
	}
	a, b := s.partHandler(m, p), s.partHandler(m, q)
	return p.index == q.index && a.m == b.m && sameNode(a.n, b.n) || p.index != q.index && a.m == b.m && sameNode(a.n, b.n) && !inside(a.n, p.reg.row.loop)
}

// objectParts lists the routes of receiver.route(x), where x is a route object
// { method, path or url, handler } or a list of them. The handler can stand one object
// below, in options or config.
func (s *moduleSet) objectParts(m *sourceModule, reg routeRegistration, arg *sitter.Node, pathKeys ...string) (parts []routePart, whole bool) {
	rows, whole := s.rowsOf(m, reg.call)
	for i, row := range rows {
		objects, read := s.listed(routeValue{m: m, n: arg, row: row})
		whole = whole && read
		for _, at := range objects {
			values, read := s.valuesOf(at)
			whole = whole && read && len(values) > 0
			for _, object := range values {
				if object.n.Kind() != "object" {
					whole = false
					continue
				}
				handler := s.memberOf(object, "handler")
				for _, below := range []string{"options", "config"} {
					if handler.n == nil {
						handler = s.memberOf(s.memberOf(object, below), "handler")
					}
				}
				var path routeValue
				for _, key := range pathKeys {
					if p := s.memberOf(object, key); p.n != nil {
						if path.n != nil && textNode(p.n, p.m.src) != textNode(path.n, path.m.src) {
							path.n = nil // two different paths
							break
						}
						path = p
					}
				}
				if handler.n == nil || path.n == nil {
					whole = false
					continue
				}
				verbs, read := s.verbsOf(s.memberOf(object, "method"))
				paths, also, other := s.pathsOf(path)
				whole = whole && read && also && !other
				reg.row, reg.object = row, object
				for o, choice := range s.choicesOf(s.handlerValue(handler)) {
					reg.stages = []routeValue{choice}
					for _, verb := range verbs {
						for _, path := range paths {
							if len(parts) == maxValues {
								return parts, false
							}
							parts = append(parts, routePart{verb: verb, path: path, reg: reg, index: i, option: o})
						}
					}
				}
			}
		}
	}
	return parts, whole
}

// seedsOf gives the variables of the loops to a handler that is written inside them:
// what the code of the handler reads there is the value of this round.
func (s *moduleSet) seedsOf(m *sourceModule, row *loopRow) registrationSeeds {
	if row == nil {
		return nil
	}
	seeds := registrationSeeds{}
	for r := row; r != nil; r = r.up {
		walkNodes(r.pattern, func(n *sitter.Node) {
			name := n.Utf8Text(r.m.src)
			if k := n.Kind(); k != "identifier" && k != "shorthand_property_identifier_pattern" || seeds[name] != nil {
				return
			}
			v := s.picked(r.m, r.pattern, name, r.value)
			if v.n == nil || v.m != m || m.writesTo(name, "", true) {
				return
			}
			if literalRegistrationValue(v.n) || isFunction(v.n) || v.n.Kind() == "identifier" && m.funcs[v.n.Utf8Text(m.src)] != nil && !m.writesTo(v.n.Utf8Text(m.src), "", true) {
				seeds[name] = v.n
			}
		})
	}
	return seeds
}

// rowEvidence shows the loops and the elements that a route comes from.
func (r *loopRow) rowEvidence() []analysis.Evidence {
	var out []analysis.Evidence
	for ; r != nil; r = r.up {
		out = append(out, r.m.evidence("generation_site", r.loop), r.value.m.evidence("generation_row", r.value.n))
	}
	return out
}
