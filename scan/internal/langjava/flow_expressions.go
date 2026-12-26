package langjava

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// discard evaluates an expression whose value goes nowhere, such as a statement
// or a condition. A call that is not read then leaves no value to mark.
func (f *flow) discard(n *sitter.Node) {
	if n == nil || !f.spend(1) {
		return
	}
	switch n.Kind() {
	case "parenthesized_expression", "binary_expression", "unary_expression":
		for _, child := range codeChildren(n) {
			f.discard(child)
		}
	case "method_invocation":
		f.call(n, true)
	case "object_creation_expression":
		f.arguments(n)
	case "switch_expression":
		f.choose(n, true)
	default:
		f.eval(n)
	}
}

// eval gives the value of any expression. One that it does not know holds what
// its parts hold.
func (f *flow) eval(n *sitter.Node) value {
	if n == nil || !f.spend(1) {
		return value{}
	}
	switch n.Kind() {
	case "identifier":
		held := f.env[f.src.text(n)]
		if held == nil {
			return value{}
		}
		v := *held
		v.inputs = slices.Clone(v.inputs)
		for i := range v.inputs {
			v.inputs[i].at = n
		}
		return v
	case "string_literal":
		return value{texts: []heldText{f.literal(n)}}
	case "character_literal":
		return value{texts: []heldText{{pieces: []parse.SQLTextPiece{{Hole: true}}, partial: true}}}
	case "decimal_integer_literal", "hex_integer_literal", "octal_integer_literal", "binary_integer_literal",
		"decimal_floating_point_literal", "hex_floating_point_literal", "true", "false", "null_literal":
		return plainValue()
	case "this", "super", "class_literal":
		return value{}
	case "parenthesized_expression":
		var v value
		for _, child := range codeChildren(n) {
			v = f.eval(child)
		}
		return v
	case "cast_expression":
		return f.eval(n.ChildByFieldName("value"))
	case "ternary_expression":
		f.discard(n.ChildByFieldName("condition"))
		return f.join(n, f.eval(n.ChildByFieldName("consequence")), f.eval(n.ChildByFieldName("alternative")))
	case "binary_expression":
		return f.binary(n)
	case "instanceof_expression":
		f.discard(n.ChildByFieldName("left"))
		return plainValue()
	case "unary_expression":
		if f.src.text(n.ChildByFieldName("operator")) == "!" {
			f.discard(n.ChildByFieldName("operand"))
			return plainValue()
		}
		return f.union(n, f.eval(n.ChildByFieldName("operand")))
	case "assignment_expression":
		return f.assignment(n)
	case "field_access":
		return f.unreadExpression(n, f.eval(n.ChildByFieldName("object")))
	case "method_reference":
		return f.unreadExpression(n, f.eval(codeChildren(n)[0]))
	case "method_invocation":
		return f.call(n, false)
	case "object_creation_expression":
		_, args := f.arguments(n)
		return f.unreadExpression(n, args...)
	case "lambda_expression":
		return f.lambda(n)
	case "switch_expression":
		return f.choose(n, false)
	}
	var parts []value
	for _, child := range codeChildren(n) {
		parts = append(parts, f.eval(child))
	}
	if n.Kind() == "array_creation_expression" || n.Kind() == "array_initializer" {
		return f.union(n, parts...)
	}
	return f.unreadExpression(n, parts...)
}

func (f *flow) unreadExpression(n *sitter.Node, parts ...value) value {
	return f.unreadValue(n, "Java "+strings.ReplaceAll(n.Kind(), "_", " ")+" is not read. Its value keeps the inputs of its parts.", parts...)
}

// A value that went through code that was not read keeps its inputs, is marked,
// and has no known text.
func (f *flow) unreadValue(n *sitter.Node, detail string, parts ...value) value {
	v := f.union(n, parts...)
	if len(v.inputs) == 0 {
		return value{}
	}
	v.addGap(f.gap("java_call_unread", n, detail))
	return f.step(v, "unread_call", n)
}

// An escape or a text block leaves a hole whose quotes are not known.
func (f *flow) literal(n *sitter.Node) heldText {
	raw := f.src.raw[n.StartByte():n.EndByte()]
	if len(raw) < 2 || raw[0] != '"' || slices.ContainsFunc(raw[1:len(raw)-1], func(c byte) bool {
		return c == '\\' || c == '"' || c == '\r' || c == '\n' || c == 0
	}) {
		return heldText{pieces: []parse.SQLTextPiece{{Hole: true}}, partial: true}
	}
	raw = raw[1 : len(raw)-1]
	f.spend(min(len(raw), maxTextBytes) / 64)
	t := heldText{partial: len(raw) > maxTextBytes}
	if text := excerptOf(raw, maxTextBytes); text != "" {
		t.pieces = []parse.SQLTextPiece{{Text: text}}
	}
	return t
}

// A comparison or a logical operator gives a truth value, which holds no
// request text.
func (f *flow) binary(n *sitter.Node) value {
	operator := f.src.text(n.ChildByFieldName("operator"))
	switch operator {
	case "==", "!=", "<", ">", "<=", ">=", "&&", "||":
		f.discard(n)
		return plainValue()
	}
	left, right := f.eval(n.ChildByFieldName("left")), f.eval(n.ChildByFieldName("right"))
	if operator == "+" {
		return f.concat(n, left, right)
	}
	return f.union(n, left, right)
}

func (f *flow) assignment(n *sitter.Node) value {
	left := n.ChildByFieldName("left")
	name := ""
	var before value
	if left.Kind() == "identifier" {
		name = f.src.text(left)
	} else {
		before = f.eval(left)
	}
	operator := f.src.text(n.ChildByFieldName("operator"))
	if name != "" && operator != "=" {
		before = f.eval(left)
	}
	v := f.eval(n.ChildByFieldName("right"))
	switch operator {
	case "=":
	case "+=":
		v = f.concat(n, before, v)
	default:
		v = f.union(n, before, v)
	}
	if name != "" {
		f.assign(n, name, f.step(v, "assignment", n))
	}
	return v
}

// The body of a lambda can run later or not at all. Its calls are read, and
// nothing that it does changes the values around it.
func (f *flow) lambda(n *sitter.Node) value {
	inner := f.clone()
	var returns []value
	inner.returns, inner.exits, inner.tries = &returns, nil, nil
	params := n.ChildByFieldName("parameters")
	if params.Kind() == "identifier" {
		inner.declare(params, value{})
	} else {
		for _, p := range codeChildren(params) {
			if p.Kind() != "identifier" {
				_, name := parameterParts(f.src, p)
				inner.env[name] = &value{}
				continue
			}
			inner.declare(p, value{})
		}
	}
	if body := n.ChildByFieldName("body"); body.Kind() == "block" {
		inner.statement(body)
	} else {
		returns = append(returns, inner.eval(body))
	}
	return f.unreadExpression(n, returns...)
}

// Each case starts from the state before the switch, and also from the end of
// the case above it when that one falls through.
func (f *flow) choose(n *sitter.Node, discard bool) value {
	f.discard(n.ChildByFieldName("condition"))
	leave := &exit{kind: switchExit}
	var ends []*flow
	var above *flow
	complete := false
	for _, group := range codeChildren(n.ChildByFieldName("body")) {
		b := f.clone()
		b.exits = append(slices.Clip(f.exits), leave)
		if above != nil {
			start := *b
			b.merge(group, &start, above)
		}
		rule := group.Kind() == "switch_rule"
		for _, child := range codeChildren(group) {
			switch {
			case child.Kind() == "switch_label":
				complete = complete || strings.Contains(f.src.text(child), "default")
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
