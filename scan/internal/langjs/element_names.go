package langjs

import (
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// loopItems is the value of what a for...of or for...in loop iterates. The expression
// runs once, whether the body runs or not. The records of a call in it stay as they
// were: only its value, its limits and what it stores are kept.
func (f *flow) loopItems(n *sitter.Node) value {
	if n.Kind() != "for_in_statement" {
		return value{}
	}
	recorded := len(f.uses)
	items := f.eval(n.ChildByFieldName("right"))
	f.uses = f.uses[:recorded]
	return items
}

// loopNames gives the names of a for...of or for...in loop the value of what the loop
// iterates, because an element or a key of request data is request data. A name that
// the loop declares hides an outer one only inside the loop: the returned function ends
// it. For every other statement both do nothing.
func (f *flow) loopNames(n *sitter.Node, items value) (leave func()) {
	left := n.ChildByFieldName("left")
	if n.Kind() != "for_in_statement" || left == nil {
		return func() {}
	}
	outer, request, response := copyValues(f.env), f.request, f.response
	f.bindPattern(left, f.transfer(items, "collection_element", left))
	if kind := n.ChildByFieldName("kind"); kind == nil || kind.Utf8Text(f.module.src) == "var" {
		return func() {}
	}
	return func() {
		for _, name := range patternNames(left, f.module.src) {
			if v, ok := outer[name]; ok {
				f.env[name] = v
			} else {
				delete(f.env, name)
			}
			if name == request {
				f.request = request
			}
			if name == response {
				f.response = response
			}
		}
	}
}

// bindArray binds const [a, b] = list. Against a list written in place, each member of
// the pattern takes the value of its own position. In all other cases every name stands
// for any element. Each expression is evaluated once, and all of them before the first
// name gets its value.
func (f *flow) bindArray(pattern, list *sitter.Node) {
	for _, bind := range f.arrayValues(pattern, list) {
		bind()
	}
}

// arrayValues evaluates a list and returns the steps that give its values to a pattern.
func (f *flow) arrayValues(pattern, list *sitter.Node) (binds []func()) {
	list = unwrapTS(list)
	if list == nil {
		return nil
	}
	if list.Kind() == "array" {
		names, whole := listPositions(pattern)
		values, fixed := listPositions(list)
		if whole && fixed {
			for i := range max(len(names), len(values)) {
				switch {
				case i >= len(names):
					f.eval(values[i])
				case i >= len(values):
					binds = append(binds, func() { f.bindPattern(names[i], value{}) })
				case names[i].Kind() == "array_pattern":
					binds = append(binds, f.arrayValues(names[i], values[i])...)
				default:
					v := f.transfer(f.eval(values[i]), "assignment", names[i])
					binds = append(binds, func() { f.bindPattern(names[i], v) })
				}
			}
			return binds
		}
	}
	v := f.transfer(f.eval(list), "collection_element", pattern)
	return []func(){func() { f.bindPattern(pattern, v) }}
}

// listPositions lists the members of an array or an array pattern by position. ok is
// false when a hole, a spread or a rest moves the positions.
func listPositions(n *sitter.Node) (members []*sitter.Node, ok bool) {
	filled := false
	for i := uint(0); i < n.ChildCount(); i++ {
		switch c := n.Child(i); {
		case c.Kind() == "spread_element" || c.Kind() == "rest_pattern":
			return nil, false
		case c.Kind() == ",":
			if !filled {
				return nil, false
			}
			filled = false
		case c.IsNamed() && c.Kind() != "comment":
			members, filled = append(members, c), true
		}
	}
	return members, true
}

// bindPattern gives every name of a pattern the value v, joined with its default. A name
// that was the request or the response object is no longer that.
func (f *flow) bindPattern(p *sitter.Node, v value) {
	if p == nil {
		return
	}
	switch p.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := p.Utf8Text(f.module.src)
		f.env[name] = v
		if name == f.request {
			f.request = ""
		}
		if name == f.response {
			f.response = ""
		}
	case "assignment_pattern", "object_assignment_pattern":
		fallback := p.ChildByFieldName("right")
		f.bindPattern(p.ChildByFieldName("left"), f.either(v, f.transfer(f.eval(fallback), "assignment", fallback), p))
	case "object_pattern":
		for i := uint(0); i < p.NamedChildCount(); i++ {
			member, field := p.NamedChild(i), v
			if name := propertyOf(member, f.module.src); name != "" && (v.fields != nil || v.model != "" && v.read != nil) {
				field = f.fieldOf(v, name, false, member)
			}
			f.bindPattern(member, field)
		}
	case "pair_pattern":
		f.bindPattern(p.ChildByFieldName("value"), v)
	case "array_pattern", "rest_pattern":
		for i := uint(0); i < p.NamedChildCount(); i++ {
			f.bindPattern(p.NamedChild(i), v)
		}
	}
}

// propertyOf is the property that a member of an object pattern reads, or "".
func propertyOf(member *sitter.Node, src []byte) string {
	switch member.Kind() {
	case "shorthand_property_identifier_pattern":
		return member.Utf8Text(src)
	case "object_assignment_pattern":
		return propertyOf(member.ChildByFieldName("left"), src)
	case "pair_pattern":
		if key := member.ChildByFieldName("key"); key.Kind() == "property_identifier" {
			return key.Utf8Text(src)
		}
	}
	return ""
}

// loopValueGap is the limit on a value that an earlier round of a loop can have set.
const loopValueGap = "loop_value_unresolved"

// carriedNames marks each name that a loop writes: at the start of a round it can hold what an
// earlier round left there, which a single reading of the body does not see. The limit goes
// where the value goes, bars a protection and ends when the round gives the name a new value.
func (f *flow) carriedNames(loop *sitter.Node) {
	switch loop.Kind() {
	case "for_statement", "for_in_statement", "while_statement", "do_statement":
	default:
		return
	}
	writes := loopWrites(loop, f.module.src)
	for _, name := range slices.Sorted(maps.Keys(writes)) {
		at := writes[name]
		limit := f.gap(loopValueGap, "an earlier round of the loop can leave another value here", at)
		f.env[name] = withLimit(f.eval(at), limit)
	}
}

// withLimit adds a limit to a value and to each field of it.
func withLimit(v value, limit analysis.Gap) value {
	v.gaps = append(slices.Clip(v.gaps), limit)
	if len(v.fields) > 0 {
		v.fields = maps.Clone(v.fields)
		for key, field := range v.fields {
			v.fields[key] = withLimit(field, limit)
		}
	}
	return v
}

// originsOf is what one value takes over from another that it can come from: the origins, and
// the limits that stand for an origin that was not followed.
func originsOf(v value) value { return value{deps: v.deps, gaps: loopLimits(v)} }

// withoutOrigin reports a value that comes from nowhere outside, as far as the code was read.
// A value with the limit of a loop is not one of them.
func withoutOrigin(v value) bool { return len(v.deps) == 0 && len(loopLimits(v)) == 0 }

// loopLimits lists the limits that a loop left on a value.
func loopLimits(v value) (limits []analysis.Gap) {
	for _, g := range v.gaps {
		if g.Kind == loopValueGap {
			limits = append(limits, g)
		}
	}
	return limits
}

// loopWrites maps each name that a loop writes, or writes a part of, to its first write. Two
// kinds of names are left out because a later round learns nothing from them: one that only
// ever gets constants, and one that the loop only adds to and does not read, as in
// out += part. What an earlier round added there, this round adds in the same way.
func loopWrites(loop *sitter.Node, src []byte) map[string]*sitter.Node {
	mentions, adds := map[string]int{}, map[string]int{}
	written, carries, varies := map[string]*sitter.Node{}, map[string]bool{}, map[string]bool{}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
			mentions[n.Utf8Text(src)]++
		case "variable_declarator":
			if p := n.Parent(); p.Kind() != "variable_declaration" || n.ChildByFieldName("value") == nil {
				break // let and const are new in each round
			}
			for _, root := range writtenNames(n.ChildByFieldName("name")) {
				name := root.Utf8Text(src)
				if written[name] == nil {
					written[name] = root
				}
				carries[name] = carries[name] || !constantNode(unwrapTS(n.ChildByFieldName("value")))
			}
		case "assignment_expression", "augmented_assignment_expression", "for_in_statement":
			if kind := n.ChildByFieldName("kind"); n.Kind() == "for_in_statement" && kind != nil && kind.Utf8Text(src) != "var" {
				break // a name of its own in each round
			}
			left, right := n.ChildByFieldName("left"), unwrapTS(n.ChildByFieldName("right"))
			for _, root := range writtenNames(left) {
				name := root.Utf8Text(src)
				if written[name] == nil {
					written[name] = root
				}
				own, constant := addsTo(n, name, src), right != nil && constantNode(right)
				adds[name] += own
				varies[name] = varies[name] || own > 0 && !constant
				carries[name] = carries[name] || own == 0 && !constant
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	for _, part := range []string{"condition", "body", "increment"} {
		if n := loop.ChildByFieldName(part); n != nil {
			walk(n)
		}
	}
	for name := range written {
		if !carries[name] && (!varies[name] || adds[name] == mentions[name]) {
			delete(written, name)
		}
	}
	return written
}

// addsTo returns how often a write that only adds to a plain name mentions it: once in
// out += part, twice in out = out + part, and 0 for every other write. An addition whose
// own value is used, as in f(out += part), also reads the name.
func addsTo(write *sitter.Node, name string, src []byte) int {
	left, right := write.ChildByFieldName("left"), write.ChildByFieldName("right")
	step := write.Parent() != nil && write.Parent().Kind() == "for_statement"
	if left.Kind() != "identifier" || !step && !valueUnused(write) {
		return 0
	}
	if write.Kind() == "augmented_assignment_expression" {
		if op := write.ChildByFieldName("operator"); op != nil && op.Utf8Text(src) == "+=" {
			return 1
		}
		return 0
	}
	first := right
	for first != nil && first.Kind() == "binary_expression" && first.ChildByFieldName("operator").Utf8Text(src) == "+" {
		first = first.ChildByFieldName("left")
	}
	if first != nil && first != right && first.Kind() == "identifier" && first.Utf8Text(src) == name {
		return 2
	}
	return 0
}

func constantNode(n *sitter.Node) bool {
	return slices.Contains([]string{"string", "number", "true", "false", "null", "undefined"}, n.Kind())
}

// writtenNames lists the names at the root of a written place or of each place in a pattern.
func writtenNames(place *sitter.Node) (names []*sitter.Node) {
	for place != nil && (place.Kind() == "member_expression" || place.Kind() == "subscript_expression") {
		place = unwrapTS(place.ChildByFieldName("object"))
	}
	if place == nil {
		return nil
	}
	switch place.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		return []*sitter.Node{place}
	case "array_pattern", "object_pattern", "pair_pattern", "rest_pattern", "assignment_pattern", "object_assignment_pattern":
		for i := uint(0); i < place.NamedChildCount(); i++ {
			names = append(names, writtenNames(place.NamedChild(i))...)
		}
	}
	return names
}

// hoist starts a function body: a name that it declares with var is its own from the first
// statement on, wherever the declaration stands, and no longer the outer one.
func (f *flow) hoist(body *sitter.Node) {
	fn := body.Parent()
	if fn == nil || !sameNode(fn, enclosingFunction(body)) {
		return
	}
	own := patternNames(fn.ChildByFieldName("parameters"), f.module.src)
	own = append(own, patternNames(fn.ChildByFieldName("parameter"), f.module.src)...)
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if strings.Contains(n.Kind(), "function") || n.Kind() == "method_definition" || n.Kind() == "class_static_block" {
			return // its names are its own
		}
		var names []string
		if kind := n.ChildByFieldName("kind"); n.Kind() == "for_in_statement" && kind != nil && kind.Utf8Text(f.module.src) == "var" {
			names = patternNames(n.ChildByFieldName("left"), f.module.src)
		} else if n.Kind() == "variable_declarator" && n.Parent().Kind() == "variable_declaration" {
			if p := n.ChildByFieldName("name"); p.Kind() != "object_pattern" {
				names = patternNames(p, f.module.src)
			} else {
				for i := uint(0); i < p.NamedChildCount(); i++ {
					// The flow does not bind the other forms, so an outer value stays.
					if c := p.NamedChild(i); c.Kind() == "shorthand_property_identifier_pattern" || c.Kind() == "object_assignment_pattern" {
						names = append(names, patternNames(c, f.module.src)...)
					}
				}
			}
		}
		for _, name := range names {
			if _, set := f.env[name]; set && !slices.Contains(own, name) {
				f.env[name] = value{}
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
}
