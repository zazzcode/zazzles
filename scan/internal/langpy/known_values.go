package langpy

import (
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A branch is left out only when its condition is decided by values that are surely known. A
// known value is a literal of the code that came here through plain names. What any operation,
// call, table or field makes of a literal is not known, so no list of operations is needed: a
// value loses the mark in each expression that knownExpressions does not name.

// knownExpressions hand a literal on as it is.
var knownExpressions = map[string]bool{"identifier": true, "assignment": true, "string": true, "integer": true, "true": true, "false": true, "none": true}

// literalValue is the value of a literal. kind is that of its node.
func literalValue(text, kind string, evidence ...analysis.Evidence) pythonValue {
	return pythonValue{literal: text, constant: true, known: kind, evidence: evidence}
}

// value gives a text of the static reader to a flow.
func (v *pythonStaticValue) value() pythonValue {
	kind := "string"
	if strings.Contains(v.text, `\`) {
		kind = ""
	} else if !v.proofString {
		switch _, err := strconv.Atoi(v.text); {
		case v.text == "True":
			kind = "true"
		case v.text == "False":
			kind = "false"
		case v.text == "None":
			kind = "none"
		case err == nil:
			kind = "integer"
		default:
			kind = ""
		}
	}
	return literalValue(v.text, kind, v.evidence...)
}

// textKind is "string" when a literal has the text that its source shows. An escape and bytes
// are not known.
func textKind(source string) string {
	prefix, _, _ := strings.Cut(strings.ToLower(source), source[len(source)-1:])
	if strings.Contains(source, `\`) || strings.Contains(prefix, "b") {
		return ""
	}
	return "string"
}

// knownAt returns the literal that a name or a literal stands for, or nothing.
func (f *pythonFlow) knownAt(n *sitter.Node) (pythonValue, bool) {
	switch n.Kind() {
	case "string":
		text, ok := pyLiteral(f.module, n)
		v := literalValue(text, textKind(pyText(f.module, n)))
		return v, ok && v.known != ""
	case "integer", "true", "false", "none":
		return literalValue(pyText(f.module, n), n.Kind()), true
	case "identifier":
	default:
		return pythonValue{}, false
	}
	v := f.env[pyText(f.module, n)]
	return v, v.known != "" && f.module.plainAt(n)
}

// plainPlaces are the places of an assignment that the flow reads in the order in which they
// run. In any other place, as a loop, try, with or match, the assignment can run again, or not.
var plainPlaces = map[string]bool{"block": true, "expression_statement": true, "assignment": true, "if_statement": true, "elif_clause": true, "else_clause": true}

type nameIn struct {
	scope uintptr
	name  string
}

// boundPlainly reports a name of a function, or of the file with nil, that only parameters and
// assignments in plain places bind. The value that the flow has for such a name is the one at run time.
func (m *pythonModule) boundPlainly(scope *sitter.Node, name string) bool {
	key := nameIn{0, name}
	if scope != nil {
		key.scope = scope.Id()
	}
	if plain, ok := m.plain[key]; ok {
		return plain
	}
	plain := !slices.ContainsFunc(m.bindingsIn(scope, name), func(b *sitter.Node) bool {
		switch b.Kind() {
		case "parameters", "default_parameter", "typed_parameter", "typed_default_parameter", "lambda_parameters":
			return false
		case "assignment", "augmented_assignment":
		default:
			return true
		}
		for p := b.Parent(); p != nil && p.Kind() != "module" && p.Id() != key.scope; p = p.Parent() {
			if !plainPlaces[p.Kind()] {
				return true
			}
		}
		return false
	})
	if m.plain == nil {
		m.plain = map[nameIn]bool{}
	}
	m.plain[key] = plain
	return plain
}

// plainAt reports whether a name has where it stands the value that the flow has for it. In the
// function that binds it, each binding must be plain. A function, lambda or generator in that
// function can run later, so there the name must have one binding, and so must a name of the
// file. Who calls a lambda sets its names: they are not known.
func (m *pythonModule) plainAt(n *sitter.Node) bool {
	name, later, scope := pyText(m, n), false, scopeAround(n)
	for p := n.Parent(); p != nil && !sameNode(p, scope); p = p.Parent() {
		later = later || p.Kind() == "generator_expression"
	}
	for ; scope != nil; scope = scopeAround(scope) {
		if later && scope.Kind() == "class_definition" {
			continue // a function does not see the names of the class around it
		}
		if b := m.bindingsIn(scope, name); len(b) > 0 {
			return scope.Kind() != "lambda" && m.boundPlainly(scope, name) && (!later || len(b) == 1)
		}
		later = true
	}
	return len(m.bindingsIn(nil, name)) == 1 && m.boundPlainly(nil, name)
}

// callsItself reports a function that uses its own name. Its inner call is not entered, so what
// the first call gives its parameters is not known to be all that they get.
func (m *pythonModule) callsItself(fn *sitter.Node) (found bool) {
	name := pyText(m, fn.ChildByFieldName("name"))
	pyWalk(fn.ChildByFieldName("body"), func(n *sitter.Node) {
		found = found || n.Kind() == "identifier" && pyText(m, n) == name
	})
	return found
}

// number is the value of a known integer.
func (v pythonValue) number() (int64, bool) {
	i, err := strconv.ParseInt(v.literal, 10, 64)
	return i, v.known == "integer" && err == nil
}

// truth is what a known value means as a condition.
func (v pythonValue) truth() (truth, ok bool) {
	switch v.known {
	case "string":
		return v.literal != "", true
	case "integer":
		i, ok := v.number()
		return i != 0, ok
	case "true":
		return true, true
	}
	return false, v.known != ""
}

// sameKnown compares two known values as == does.
func sameKnown(a, b pythonValue) (same, ok bool) {
	i, first := a.number()
	j, second := b.number()
	switch {
	case first && second:
		return i == j, true
	case a.known == b.known && a.known != "integer":
		return a.literal == b.literal, true
	case a.known == "string" || b.known == "string" || a.known == "none" || b.known == "none":
		return false, true
	}
	return false, false // True == 1
}

// constantCondition decides a condition of known values, their comparisons and what and, or and
// not make of them. Every other condition can go either way.
func (f *pythonFlow) constantCondition(n *sitter.Node) (outcome, known bool) {
	if outcome, known := f.methodCondition(n); known {
		return outcome, true
	}
	if n == nil {
		return false, false
	}
	switch n.Kind() {
	case "comparison_operator":
		op := pyText(f.module, n.ChildByFieldName("operators"))
		if n.NamedChildCount() != 2 || op != "==" && op != "!=" {
			return false, false
		}
		a, first := f.knownAt(n.NamedChild(0))
		b, second := f.knownAt(n.NamedChild(1))
		if !first || !second {
			return false, false
		}
		same, ok := sameKnown(a, b)
		return same == (op == "=="), ok
	case "boolean_operator":
		a, first := f.constantCondition(n.ChildByFieldName("left"))
		b, second := f.constantCondition(n.ChildByFieldName("right"))
		if pyText(f.module, n.ChildByFieldName("operator")) == "and" {
			return a && b, first && second
		}
		return a || b, first && second
	case "not_operator":
		truth, ok := f.constantCondition(n.ChildByFieldName("argument"))
		return !truth, ok
	}
	v, ok := f.knownAt(n)
	if !ok {
		return false, false
	}
	return v.truth()
}

// ofLiterals reports a condition in which each name stands for a literal, known or not. When
// constantCondition does not decide it, both of its branches are late, and what follows when one
// of them ends.
func (f *pythonFlow) ofLiterals(n *sitter.Node) bool {
	switch n.Kind() {
	case "identifier":
		return f.env[pyText(f.module, n)].constant
	case "string", "true", "false", "integer":
		return true
	case "comparison_operator", "boolean_operator", "not_operator":
		for i := range n.NamedChildCount() {
			if !f.ofLiterals(n.NamedChild(i)) {
				return false
			}
		}
		return true
	}
	return false
}
