package langjs

import (
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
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

// loopAt reads a node as a loop: a for...of statement, or a function that forEach or map
// of a list calls with each element. It is the one place that knows the loops whose
// rounds are read; walkHandovers asks it too.
func loopAt(m *sourceModule, p *sitter.Node) (pattern, list *sitter.Node, ok bool) {
	if p.Kind() == "for_in_statement" {
		return p.ChildByFieldName("left"), p.ChildByFieldName("right"), textNode(p.ChildByFieldName("operator"), m.src) == "of"
	}
	if !scopeFunction(p) || p.Parent() == nil {
		return nil, nil, false
	}
	fn, name := memberCall(p.Parent().Parent())
	patterns := parameterPatterns(p)
	if name == nil || len(patterns) == 0 || name.Utf8Text(m.src) != analysispacks.JSForEach && name.Utf8Text(m.src) != analysispacks.JSMap {
		return nil, nil, false
	}
	return patterns[0], fn.ChildByFieldName("object"), true
}

// rowsOf lists the rounds of the loops around a call. Without a loop there is one round
// without a row. whole is false when a list has more elements than are read.
func (s *moduleSet) rowsOf(m *sourceModule, call *sitter.Node) (rows []*loopRow, whole bool) {
	type loop struct{ at, pattern, list *sitter.Node }
	var loops []loop
	for p := call.Parent(); p != nil; p = p.Parent() {
		pattern, list, ok := loopAt(m, p)
		if ok {
			loops = append(loops, loop{p, pattern, list})
		} else if scopeFunction(p) {
			break
		}
	}
	slices.Reverse(loops)
	rows, whole = []*loopRow{nil}, true
	for _, l := range loops {
		var next []*loopRow
		for _, up := range rows {
			if len(next) > maxValues {
				whole = false
				break
			}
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
		case name != nil && name.Utf8Text(list.m.src) == analysispacks.JSConcat:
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
		if v.row == nil {
			return v, false
		}
		// const { path, handler } = row, written inside the loop
		if defs := s.nameDefs(v.m, v.n); len(defs) == 1 && defs[0].imp == nil && defs[0].param == nil && defs[0].ref.n != nil && defs[0].ref.m == v.m && !sameNode(defs[0].ref.n, v.n) {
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

// partOf is memberOf for a part of a route object. With whole unset the object perhaps has
// another value there: { handler: show, ...options }. The route is still one to show.
func (s *moduleSet) partOf(v routeValue, key string) (part routeValue, whole bool) {
	if v.n != nil {
		if objects, read := s.valuesOf(v); read && len(objects) == 1 {
			if members, read := s.membersOf(objects[0], key); len(members) == 1 {
				return members[0], read
			}
		}
	}
	return routeValue{m: v.m}, false
}

// membersOf lists what an object or list has at key, as it is written there. whole is
// false when that can be replaced by a spread that is not read.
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
		found, whole := s.writtenAt(o, key, 0)
		return found, whole && len(found) > 0
	}
	refs := distinct(s.resolveRefs(o.m, o.n, []string{key}, 0))
	if len(refs) != 1 || len(refs[0].fields) > 0 {
		return nil, false
	}
	return []routeValue{{m: refs[0].m, n: refs[0].n}}, true
}

// writtenAt reads the members of an object literal in their order: a later one replaces an
// earlier one, also when it comes from a spread. whole with no value says that the object
// does not have the key.
func (s *moduleSet) writtenAt(o routeValue, key string, depth int) (found []routeValue, whole bool) {
	whole = true
	for i := uint(0); i < o.n.NamedChildCount(); i++ {
		var at *sitter.Node
		switch p := o.n.NamedChild(i); p.Kind() {
		case "spread_element":
			below, read := s.valuesOf(o.at(p.NamedChild(0)))
			if !read || len(below) != 1 || below[0].n.Kind() != "object" || depth > maxValueDepth {
				whole = false
				continue
			}
			if more, read := s.writtenAt(below[0], key, depth+1); !read {
				whole = false
			} else if len(more) > 0 {
				found, whole = more, true
			}
			continue
		case "pair":
			if strings.Trim(textNode(p.ChildByFieldName("key"), o.m.src), `"'`) == key {
				at = p.ChildByFieldName("value")
			}
		case "method_definition":
			if textNode(p.ChildByFieldName("name"), o.m.src) == key {
				at = p
			}
		case "shorthand_property_identifier":
			if p.Utf8Text(o.m.src) == key {
				at = p
			}
		}
		if at != nil {
			found, whole = []routeValue{o.at(at)}, true
		}
	}
	return found, whole
}

// routePart is one route that a call makes.
type routePart struct {
	verb, path string
	reg        routeRegistration // with the row and the handlers of this route
	index      int               // the round of the loops
	option     int               // the choice of the handler
}

// pathAt is the path as this route reads it.
func (p routePart) pathAt(m *sourceModule) routeValue {
	return routeValue{m: m, n: p.reg.path, row: p.reg.row}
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
	others := 0
	for i, row := range rows {
		names, read := verbs(row)
		paths, also, not := s.pathsOf(routeValue{m: m, n: reg.path, row: row})
		if not {
			others++ // one row says nothing about the other ones
			whole = false
			continue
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
	return parts, whole, others == len(rows)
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
				handler, one := s.partOf(object, "handler")
				for _, below := range []string{"options", "config"} {
					if handler.n == nil {
						options, read := s.partOf(object, below)
						handler, one = s.partOf(options, "handler")
						one = one && read
					}
				}
				whole = whole && one
				var path routeValue
				for _, key := range pathKeys {
					if p, one := s.partOf(object, key); p.n != nil {
						whole = whole && one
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
				method, one := s.partOf(object, "method")
				verbs, read := s.verbsOf(method)
				paths, also, _ := s.pathsOf(path)
				whole = whole && one && read && also
				reg.row, reg.object = row, object
				for o, choice := range s.choicesOf(s.routeHandler(handler)) {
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

// passedOn gives the handler of the row for a function of the loop that only calls it with
// its own parameters: (req, res) => row.handler(req, res).
func (s *moduleSet) passedOn(v routeValue) routeValue {
	if v.row == nil || v.n == nil || !isFunction(v.n) || !inside(v.n, v.row.loop) {
		return v
	}
	body := v.n.ChildByFieldName("body")
	for body != nil && body.NamedChildCount() == 1 && (body.Kind() == "statement_block" || body.Kind() == "return_statement" || body.Kind() == "expression_statement" || body.Kind() == "await_expression") {
		body = body.NamedChild(0)
	}
	if body == nil || body.Kind() != "call_expression" {
		return v
	}
	parameters, args := plainParameters(v.n, v.m.src), namedArgs(body.ChildByFieldName("arguments"))
	if len(args) == 0 || len(args) > len(parameters) {
		return v
	}
	for i, arg := range args {
		if arg.Utf8Text(v.m.src) != parameters[i] {
			return v
		}
	}
	if called, bound := s.inRow(v.at(body.ChildByFieldName("function")), 0); bound && called.n != nil {
		if handler := s.handlerValue(called); s.hasBody(handler) {
			return handler
		}
	}
	return v
}

// unreadRowCalls says that a function written in a loop calls something of its row, which is
// read only where the function does nothing else; see passedOn.
func (s *moduleSet) unreadRowCalls(h routeValue) (gaps []analysis.Gap) {
	if h.row == nil || h.n == nil || !inside(h.n, h.row.loop) {
		return nil
	}
	walkCalls(h.n, func(call *sitter.Node) {
		fn := call.ChildByFieldName("function")
		if at, bound := s.inRow(h.at(fn), 0); len(gaps) == 0 && bound && (at.n == nil || s.hasBody(s.handlerValue(at))) {
			gaps = append(gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "the handler calls a function of the row, which is not read here", At: parse.Span(h.m.file, call)})
		}
	})
	return gaps
}

// seedsIn leaves the seeds that a handler reads: it is written inside the loop, and the name
// is none of its own parameters. For const c of list says nothing about (c) => c.query.
func (r *loopRow) seedsIn(m *sourceModule, body *sitter.Node, seeds registrationSeeds) registrationSeeds {
	if r == nil || body == nil {
		return seeds
	}
	out := registrationSeeds{}
	for name, node := range seeds {
		for at := r; at != nil; at = at.up {
			if _, ok := patternPath(at.pattern, name, at.m.src); !ok {
				continue
			}
			own := slices.ContainsFunc(parameterPatterns(body.Parent()), func(p *sitter.Node) bool { _, ok := patternPath(p, name, m.src); return ok })
			if at.m == m && inside(body, at.loop) && !own {
				out[name] = node
			}
			break
		}
	}
	return out
}

// rowEvidence shows the loops and the elements that a route comes from.
func (r *loopRow) rowEvidence() []analysis.Evidence {
	var out []analysis.Evidence
	for ; r != nil; r = r.up {
		out = append(out, r.m.evidence("generation_site", r.loop), r.value.m.evidence("generation_row", r.value.n))
	}
	return out
}
