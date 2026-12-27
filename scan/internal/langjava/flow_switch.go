package langjava

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Each case starts from the state before the switch, and also from the end of
// the case above it when that one falls through.
func (f *flow) choose(n *sitter.Node, kind exitKind, discard bool) value {
	groups := codeChildren(n.ChildByFieldName("body"))
	var chosen value
	if slices.ContainsFunc(groups, func(g *sitter.Node) bool { return len(casePatterns(g)) > 0 }) {
		chosen = f.eval(n.ChildByFieldName("condition"))
	} else {
		f.discard(n.ChildByFieldName("condition"))
	}
	leave := &exit{kind: kind}
	var ends []*flow
	var above *flow
	var declared []binding // By the groups above, for the groups below.
	complete := false
	for _, group := range groups {
		b := f.clone()
		b.exits = append(slices.Clip(f.exits), leave)
		if above != nil {
			start := *b
			b.merge(group, &start, above)
		}
		for _, d := range declared {
			b.bind(d.name, d.value, false)
		}
		for _, pattern := range casePatterns(group) {
			b.match(pattern, chosen)
		}
		b = f.guard(group, b)
		rule := group.Kind() == "switch_rule"
		var statements []*sitter.Node
		for _, child := range codeChildren(group) {
			switch {
			case child.Kind() == "switch_label":
				complete = complete || f.defaultLabel(child)
			case rule && !discard && child.Kind() == "expression_statement":
				for _, given := range codeChildren(child) {
					leave.yields = append(leave.yields, yielded{b.eval(given), b})
				}
			default:
				statements = append(statements, child)
			}
		}
		own, _ := b.scope(statements...)
		if rule {
			ends = append(ends, b)
			continue
		}
		above = b
		for i, d := range declared {
			declared[i].value = b.env[d.name]
		}
		declared = append(declared, own...)
		if b.ended {
			for i := range declared {
				declared[i].value = &value{} // In scope below, and not set.
			}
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
	var given []value
	for _, y := range leave.yields {
		if !y.way.ended {
			given = append(given, y.value)
		}
	}
	if discard || len(given) == 0 {
		return value{}
	}
	return f.join(n, given...)
}

// guard evaluates the guards of a case. When one is false, the cases below it are
// tried in the state that it left.
func (f *flow) guard(group *sitter.Node, b *flow) *flow {
	for _, label := range codeChildren(group) {
		if label.Kind() != "switch_label" {
			continue
		}
		for _, part := range codeChildren(label) {
			if part.Kind() == "guard" {
				yes, no := b.condition(codeChildren(part)[0])
				before := *f
				f.merge(part, &before, no)
				b = yes
			}
		}
	}
	return b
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

// The word itself, not a string or a name that contains it. After "case null," the
// grammar gives it as an identifier, which no other label can have.
func (f *flow) defaultLabel(label *sitter.Node) bool {
	for i := range label.ChildCount() {
		child := label.Child(i)
		if kind := child.Kind(); kind == "default" || kind == "identifier" && f.src.text(child) == "default" {
			return true
		}
	}
	return false
}
