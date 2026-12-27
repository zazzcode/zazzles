package langjava

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// A binding is a name and what it stands for. A name without a value is a field
// or a type.
type binding struct {
	name  string
	value *value
}

// A local is a name that a body brought in, with the binding that it had before.
type local struct {
	binding
	pattern bool
}

func (f *flow) declare(name *sitter.Node, v value) {
	f.bind(f.src.text(name), &v, false)
}

func (f *flow) bind(name string, v *value, pattern bool) {
	f.locals = append(f.locals, local{binding{name, f.env[name]}, pattern})
	f.env[name] = v
}

// scope walks the statements of one body, with or without braces. Every body goes
// through it: what a statement brings in ends with the body. It returns the names
// that ended, because the groups of a switch hand on their declarations.
func (f *flow) scope(statements ...*sitter.Node) (declared, patterns []binding) {
	mark := len(f.locals)
	for _, s := range statements {
		f.statement(s)
	}
	return f.leaveScope(mark)
}

// leaveScope gives each name bound since the mark the binding that it had before.
func (f *flow) leaveScope(mark int) (declared, patterns []binding) {
	for _, l := range f.locals[mark:] {
		if last := (binding{l.name, f.env[l.name]}); l.pattern {
			patterns = append(patterns, last)
		} else {
			declared = append(declared, last)
		}
	}
	for _, l := range slices.Backward(f.locals[mark:]) {
		if l.value == nil {
			delete(f.env, l.name)
		} else {
			f.env[l.name] = l.value
		}
	}
	f.locals = f.locals[:mark]
	return declared, patterns
}

// unset gives the names that a group of a switch leaves to the groups below when its
// end is not reached: in scope, and without a value. No way has to reach their
// declarations.
func (f *flow) unset(declared []binding, statements []*sitter.Node) []binding {
	for i, d := range declared {
		declared[i].value = &value{fixed: fixed{kind: d.value.fixed.kind}}
	}
	for _, s := range statements {
		if s.Kind() != "local_variable_declaration" {
			continue
		}
		for _, child := range codeChildren(s) {
			name := f.src.text(child.ChildByFieldName("name"))
			if child.Kind() == "variable_declarator" && !slices.ContainsFunc(declared, func(d binding) bool { return d.name == name }) {
				declared = append(declared, binding{name, &value{fixed: fixed{kind: f.src.kindOf(child)}}})
			}
		}
	}
	return declared
}

// matched reports that a test bound a pattern variable in one of its states.
func (f *flow) matched(state *flow) bool { return len(state.locals) > len(f.locals) }

// completes follows Java's rule for a statement after which the next one can run.
// The rule reads the form of the code and not what a called method does. It decides
// how far a pattern variable reaches.
func (f *flow) completes(n *sitter.Node) bool {
	if n == nil || !f.spend(1) {
		return true
	}
	all := func(nodes []*sitter.Node) bool {
		return !slices.ContainsFunc(nodes, func(s *sitter.Node) bool { return !f.completes(s) })
	}
	body := n.ChildByFieldName("body")
	switch n.Kind() {
	case "return_statement", "throw_statement", "break_statement", "continue_statement", "yield_statement":
		return false
	case "block", "finally_clause", "expression_statement":
		return all(codeChildren(n))
	case "if_statement":
		return f.completes(n.ChildByFieldName("consequence")) || f.completes(n.ChildByFieldName("alternative"))
	case "while_statement", "for_statement":
		return !f.endless(n) || f.left(n, "break_statement")
	case "do_statement":
		again := f.completes(body) || f.left(n, "continue_statement")
		return again && !f.endless(n) || f.left(n, "break_statement")
	case "labeled_statement":
		return all(codeChildren(n)[1:]) || f.left(n, "break_statement")
	case "synchronized_statement":
		return f.completes(body)
	case "switch_expression":
		return f.switchCompletes(n)
	case "try_statement", "try_with_resources_statement":
		some := f.completes(body)
		for _, clause := range codeChildren(n) {
			switch clause.Kind() {
			case "catch_clause":
				some = some || f.completes(clause.ChildByFieldName("body"))
			case "finally_clause":
				some = some && f.completes(clause)
			}
		}
		return some
	}
	return true
}

func (f *flow) switchCompletes(n *sitter.Node) bool {
	groups := codeChildren(n.ChildByFieldName("body"))
	complete := false
	for i, group := range groups {
		runs := true
		for _, child := range codeChildren(group) {
			if child.Kind() == "switch_label" {
				complete = complete || f.defaultLabel(child)
			} else {
				runs = runs && f.completes(child)
			}
		}
		if runs && (group.Kind() == "switch_rule" || i == len(groups)-1) {
			return true
		}
	}
	return !complete || f.left(n, "break_statement")
}

// endless reports a loop whose test is the word true or is left out.
func (f *flow) endless(loop *sitter.Node) bool {
	test := loop.ChildByFieldName("condition")
	for test != nil && test.Kind() == "parenthesized_expression" {
		test = codeChildren(test)[0]
	}
	return test == nil || test.Kind() == "true"
}

// left finds a break or continue that leaves this statement or goes on with it.
func (f *flow) left(target *sitter.Node, kind string) bool {
	label := ""
	if around := target.Parent(); target.Kind() == "labeled_statement" {
		label = f.src.text(codeChildren(target)[0])
	} else if around != nil && around.Kind() == "labeled_statement" {
		label = f.src.text(codeChildren(around)[0])
	}
	var find func(n *sitter.Node, direct bool) bool
	find = func(n *sitter.Node, direct bool) bool {
		if !f.spend(1) {
			return true
		}
		switch n.Kind() {
		case kind:
			if names := codeChildren(n); len(names) > 0 {
				return f.src.text(names[0]) == label
			}
			return direct
		case "while_statement", "for_statement", "enhanced_for_statement", "do_statement":
			direct = false
		case "switch_expression":
			direct = direct && kind == "continue_statement"
		}
		return slices.ContainsFunc(codeChildren(n), func(child *sitter.Node) bool { return find(child, direct) })
	}
	direct := target.Kind() != "labeled_statement"
	return slices.ContainsFunc(codeChildren(target), func(child *sitter.Node) bool { return find(child, direct) })
}
