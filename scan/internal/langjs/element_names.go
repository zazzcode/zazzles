package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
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
// for any element. Each expression is evaluated once.
func (f *flow) bindArray(pattern, list *sitter.Node) {
	list = unwrapTS(list)
	if list == nil {
		return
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
					f.bindPattern(names[i], value{})
				case names[i].Kind() == "array_pattern":
					f.bindArray(names[i], values[i])
				default:
					f.bindPattern(names[i], f.transfer(f.eval(values[i]), "assignment", names[i]))
				}
			}
			return
		}
	}
	f.bindPattern(pattern, f.transfer(f.eval(list), "collection_element", pattern))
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

// maxEarlierRounds bounds the rounds that are read before the one that records.
const maxEarlierRounds = 3

// earlierRounds gives the outer names that a loop reads and also sets the values that an
// earlier round can leave in them. The body is read on a side copy that records nothing,
// one round for each such name, because a value can go from one to the next. A loop inside
// the copy is read once, so the work does not grow with the depth.
func (f *flow) earlierRounds(loop *sitter.Node, items value) {
	names := f.carriedNames(loop)
	body := loop.ChildByFieldName("body")
	if len(names) == 0 || body == nil || f.sideRound || f.set == nil || f.helpers == nil {
		return
	}
	defer f.set.sharedFlowState()()
	for range min(len(names), maxEarlierRounds) {
		round := f.sideCopy()
		round.sideRound = true
		round.loopNames(loop, items)
		round.statement(body)
		for _, name := range names {
			f.env[name] = combine(f.env[name], round.env[name])
		}
	}
}

// carriedNames lists the names from outside a loop that it reads and also sets to another
// value than a written one. A name that only collects (out += part) is not one of them.
func (f *flow) carriedNames(loop *sitter.Node) []string {
	switch loop.Kind() {
	case "for_statement", "for_in_statement", "while_statement", "do_statement":
	default:
		return nil
	}
	src := f.module.src
	set, inside, reads := map[string]bool{}, map[string]bool{}, map[string]bool{}
	var walk func(n *sitter.Node, collects string)
	walk = func(n *sitter.Node, collects string) {
		if n == nil {
			return
		}
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier":
			if name := n.Utf8Text(src); name != collects {
				reads[name] = true
			}
			return
		case "variable_declarator":
			for _, name := range patternNames(n.ChildByFieldName("name"), src) {
				inside[name] = true
			}
			walk(n.ChildByFieldName("value"), collects)
			return
		case "assignment_expression", "augmented_assignment_expression":
			left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
			if left != nil && left.Kind() == "identifier" {
				name := left.Utf8Text(src)
				set[name] = set[name] || !fixedLiteral(right)
				walk(right, name)
				return
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i), collects)
		}
	}
	walk(loop, "")
	if loop.ChildByFieldName("kind") != nil {
		for _, name := range patternNames(loop.ChildByFieldName("left"), src) {
			inside[name] = true
		}
	}
	var names []string
	for name, changes := range set {
		if changes && reads[name] && !inside[name] {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// fixedLiteral reports a value that is written out in full.
func fixedLiteral(n *sitter.Node) bool {
	n = unwrapTS(n)
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "string", "number", "true", "false", "null", "undefined":
		return true
	case "template_string":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if strings.Contains(n.NamedChild(i).Kind(), "substitution") {
				return false
			}
		}
		return true
	}
	return false
}
