package langjs

import sitter "github.com/tree-sitter/go-tree-sitter"

// loopNames gives the names of a for...of or for...in loop the value of what the loop
// iterates, because an element or a key of request data is request data. A name that
// the loop declares hides an outer one only inside the loop: the returned function ends
// it. For every other statement both do nothing.
func (f *flow) loopNames(n *sitter.Node, items value) (leave func()) {
	left := n.ChildByFieldName("left")
	if n.Kind() != "for_in_statement" || left == nil {
		return func() {}
	}
	switch left.Kind() {
	case "identifier", "object_pattern", "array_pattern":
	default: // a write to a member, which the body does not read as a name
		return func() {}
	}
	outer, request, response := copyValues(f.env), f.request, f.response
	names := f.bindElements(left, items)
	if kind := n.ChildByFieldName("kind"); kind == nil || kind.Utf8Text(f.module.src) == "var" {
		return func() {}
	}
	return func() {
		for _, name := range names {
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

// loopItems is the value of what a for...of or for...in loop iterates.
func (f *flow) loopItems(n *sitter.Node) value {
	if n.Kind() != "for_in_statement" {
		return value{}
	}
	return f.peek(n.ChildByFieldName("right"))
}

// peek reads an expression on a copy that records nothing, so the records of a call in
// it stay as they are.
func (f *flow) peek(n *sitter.Node) value {
	probe := *f
	probe.report, probe.facts, probe.helpers, probe.conditions = nil, nil, nil, nil
	probe.env = copyValues(f.env)
	probe.context, probe.gaps, probe.uses, probe.returns, probe.heapWrites = nil, nil, nil, nil, nil
	if f.set != nil {
		defer f.set.sharedFlowState()()
	}
	return probe.eval(n)
}

// bindArrayPattern binds const [a, b] = list. Names that stand against a list written in
// place take the value of their own position, all others stand for any element.
func (f *flow) bindArrayPattern(pattern, list *sitter.Node, items value) {
	if list != nil && list.Kind() == "array" {
		names, whole := listPositions(pattern)
		values, fixed := listPositions(list)
		if whole && fixed && len(names) <= len(values) {
			for i, name := range names {
				f.bindElements(name, f.peek(values[i]))
			}
			return
		}
	}
	f.bindElements(pattern, items)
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

// bindElements gives every name of a pattern the value of the collection that it takes
// an element of, and returns the names. A name that was the request or the response
// object is no longer that.
func (f *flow) bindElements(pattern *sitter.Node, items value) []string {
	names := patternNames(pattern, f.module.src)
	item := f.transfer(items, "collection_element", pattern)
	for _, name := range names {
		f.env[name] = item
		if name == f.request {
			f.request = ""
		}
		if name == f.response {
			f.response = ""
		}
	}
	return names
}
