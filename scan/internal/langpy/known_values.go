package langpy

import (
	"strconv"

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
	if !v.proofString {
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

// knownAt returns the literal that a name or a literal stands for, or nothing. The flow reads
// assignments and parameters in their order. A name that anything else can bind is not known,
// nor is one that a loop around this place sets: it can hold the value of an earlier round.
func (f *pythonFlow) knownAt(n *sitter.Node) (pythonValue, bool) {
	switch n.Kind() {
	case "string":
		text, ok := pyLiteral(f.module, n)
		return literalValue(text, "string"), ok
	case "integer", "true", "false", "none":
		return literalValue(pyText(f.module, n), n.Kind()), true
	case "identifier":
	default:
		return pythonValue{}, false
	}
	name := pyText(f.module, n)
	v := f.env[name]
	if v.known == "" {
		return pythonValue{}, false
	}
	scope := scopeAround(n)
	if scope == nil {
		return pythonValue{}, false
	}
	for _, b := range f.module.bindingsIn(scope, name) {
		switch b.Kind() {
		case "parameters", "default_parameter", "typed_parameter", "typed_default_parameter", "lambda_parameters":
			continue
		case "assignment", "augmented_assignment":
		default:
			return pythonValue{}, false
		}
		for p := b.Parent(); p != nil && p.Id() != scope.Id(); p = p.Parent() {
			if k := p.Kind(); (k == "for_statement" || k == "while_statement") && p.StartByte() <= n.StartByte() && n.EndByte() <= p.EndByte() {
				return pythonValue{}, false
			}
		}
	}
	return v, true
}

// captured is the value that a function in a function has of a name around it. The function can
// run later, so a name with more than one binding is not known in it.
func (f *pythonFlow) captured(fn *sitter.Node, name string, v pythonValue) pythonValue {
	if v.known != "" && len(f.module.bindingsIn(scopeAround(fn), name)) != 1 {
		v.known = ""
	}
	return v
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
