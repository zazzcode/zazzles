package langjs

import (
	"fmt"
	"maps"
	"slices"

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
		f.bindPattern(p.ChildByFieldName("left"), combine(v, f.transfer(f.eval(fallback), "assignment", fallback)))
	case "pair_pattern":
		f.bindPattern(p.ChildByFieldName("value"), v)
	case "array_pattern", "object_pattern", "rest_pattern":
		for i := uint(0); i < p.NamedChildCount(); i++ {
			f.bindPattern(p.NamedChild(i), v)
		}
	}
}

// earlierRounds gives each name the values that an earlier round of a loop can leave in it.
// The body is read on side copies, whose records and limits are dropped, until no name gets
// a new source. A value moves on by one write in each round, so the number of writes bounds
// the rounds, and a loop without one leaves nothing behind. A loop inside a side copy is
// read once.
func (f *flow) earlierRounds(loop *sitter.Node, items value) {
	body := loop.ChildByFieldName("body")
	switch loop.Kind() {
	case "for_statement", "for_in_statement", "while_statement", "do_statement":
	default:
		return
	}
	if body == nil || f.sideRound || f.set == nil {
		return
	}
	writes, still := loopWrites(loop, f.module.src)
	for range writes {
		restore := f.set.sharedFlowState()
		round := f.sideCopy()
		round.sideRound, round.outside = true, nil
		leave := round.loopNames(loop, items)
		round.statement(body)
		round.eval(loop.ChildByFieldName("increment"))
		leave()
		restore()
		changed := false
		for name, after := range round.env {
			if before := f.env[name]; !still[name] && len(newSources(before, after)) > 0 {
				f.env[name], changed = joinRounds(before, after), true
			}
		}
		if !changed {
			return
		}
	}
}

// loopWrites counts the writes of a loop that a later round can see, and lists the names
// that carry nothing to it. There are two kinds of such names. The loop only collects into
// one: every mention is the left side of name += part, and what an earlier round added, this
// round adds in the same way. Of the other it only sets the element of the round, as in
// list[i] = part, and the next round has another element.
func loopWrites(loop *sitter.Node, src []byte) (writes int, still map[string]bool) {
	mentions, collects, elements, others := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		left := n.ChildByFieldName("left")
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
			mentions[n.Utf8Text(src)]++
		case "variable_declaration":
			writes++
		case "assignment_expression", "augmented_assignment_expression", "for_in_statement":
			name, element := writtenElement(left, src)
			switch {
			case element:
				elements[name]++
			case left != nil && left.Kind() == "identifier" && n.Kind() == "augmented_assignment_expression":
				collects[name]++
			default:
				others[name]++
				writes++
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	for _, part := range []string{"body", "increment"} {
		if n := loop.ChildByFieldName(part); n != nil {
			walk(n)
		}
	}
	still = map[string]bool{}
	for name, n := range collects {
		if still[name] = n == mentions[name]; !still[name] {
			writes += n
		}
	}
	for name := range elements {
		still[name] = others[name]+collects[name] == 0
	}
	return writes, still
}

// writtenElement returns the name at the root of a written place, and whether the place is
// an element that a name chooses: list[i], or a field of it.
func writtenElement(place *sitter.Node, src []byte) (name string, element bool) {
	for place != nil && (place.Kind() == "member_expression" || place.Kind() == "subscript_expression") {
		if index := place.ChildByFieldName("index"); index != nil && index.Kind() == "identifier" {
			element = true
		}
		place = place.ChildByFieldName("object")
	}
	if place == nil || place.Kind() != "identifier" {
		return "", false
	}
	return place.Utf8Text(src), element
}

// newSources lists the sources of b, each on its way through the code, that a does not have.
// A way that only reads and assigns more often than a known one is not new.
func newSources(a, b value) []analysis.Dependency {
	known := map[analysis.Span][]map[string]bool{}
	for _, d := range a.deps {
		known[d.Source.Span] = append(known[d.Source.Span], waySteps(d))
	}
	var out []analysis.Dependency
	for _, d := range b.deps {
		way := waySteps(d)
		if !slices.ContainsFunc(known[d.Source.Span], func(old map[string]bool) bool { return sameWay(old, way) }) {
			known[d.Source.Span] = append(known[d.Source.Span], way)
			out = append(out, d)
		}
	}
	return out
}

// waySteps lists the steps of a value from its source, each once. The value of a step says
// that it can change the text. A read of a field and an assignment cannot.
func waySteps(d analysis.Dependency) map[string]bool {
	steps := map[string]bool{}
	for _, e := range d.Transfers {
		plain := slices.Contains([]string{"assignment", "collection_element", "property_read"}, e.Kind)
		steps[fmt.Sprintf("%s:%s:%d:%d", e.Kind, e.Span.File, e.Span.StartByte, e.Span.EndByte)] = !plain
	}
	return steps
}

// sameWay reports that way has every changing step of old and no other one.
func sameWay(old, way map[string]bool) bool {
	for step, changes := range old {
		if _, ok := way[step]; changes && !ok {
			return false
		}
	}
	for step, changes := range way {
		if _, ok := old[step]; changes && !ok {
			return false
		}
	}
	return true
}

// joinRounds adds to the value a what is new in the value b of a later round, and the same
// for each field of an object.
func joinRounds(a, b value) value {
	b.deps = newSources(a, b)
	b.gaps = slices.DeleteFunc(slices.Clone(b.gaps), func(g analysis.Gap) bool { return slices.Contains(a.gaps, g) })
	out := combine(a, b)
	if len(b.fields) == 0 {
		return out
	}
	out.fields = maps.Clone(a.fields)
	if out.fields == nil {
		out.fields = map[string]value{}
	}
	for key, field := range b.fields {
		out.fields[key] = joinRounds(a.fields[key], field)
	}
	return out
}
