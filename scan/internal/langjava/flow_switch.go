package langjava

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Each case starts from the state before the switch, and also from the end of
// the case above it when that one falls through.
func (f *flow) choose(n *sitter.Node, discard bool) value {
	groups := codeChildren(n.ChildByFieldName("body"))
	var chosen value
	if slices.ContainsFunc(groups, func(g *sitter.Node) bool { return len(casePatterns(g)) > 0 }) {
		chosen = f.eval(n.ChildByFieldName("condition"))
	} else {
		f.discard(n.ChildByFieldName("condition"))
	}
	leave := &exit{kind: switchExit}
	var ends []*flow
	var above *flow
	complete := false
	for _, group := range groups {
		b := f.clone()
		b.exits = append(slices.Clip(f.exits), leave)
		if above != nil {
			start := *b
			b.merge(group, &start, above)
			b.adopt(above, len(f.locals))
			if above.ended {
				// The names are in scope and have no value yet.
				for _, name := range above.locals[len(f.locals):] {
					b.env[name] = &value{}
				}
			}
		}
		for _, pattern := range casePatterns(group) {
			b.match(pattern, chosen)
		}
		rule := group.Kind() == "switch_rule"
		for _, child := range codeChildren(group) {
			switch {
			case child.Kind() == "switch_label":
				complete = complete || defaultLabel(child)
				for _, part := range codeChildren(child) {
					if part.Kind() == "guard" {
						for _, test := range codeChildren(part) {
							b.discard(test)
						}
					}
				}
			case rule && !discard && child.Kind() == "expression_statement":
				for _, given := range codeChildren(child) {
					leave.yields = append(leave.yields, b.eval(given))
				}
			default:
				b.statement(child)
			}
		}
		if rule {
			ends = append(ends, b)
		} else {
			above = b
		}
	}
	if above != nil {
		ends = append(ends, above)
	}
	if !complete {
		before := *f
		ends = append(ends, &before)
	}
	f.merge(n, append(ends, leave.breaks...)...)
	if discard || len(leave.yields) == 0 {
		return value{}
	}
	return f.join(n, leave.yields...)
}

func casePatterns(group *sitter.Node) (patterns []*sitter.Node) {
	for _, label := range codeChildren(group) {
		if label.Kind() != "switch_label" {
			continue
		}
		for _, part := range codeChildren(label) {
			if part.Kind() == "pattern" {
				patterns = append(patterns, part)
			}
		}
	}
	return patterns
}

// The word itself, not a string or a name that contains it.
func defaultLabel(label *sitter.Node) bool {
	for i := range label.ChildCount() {
		if label.Child(i).Kind() == "default" {
			return true
		}
	}
	return false
}
