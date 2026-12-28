package langjava

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// discard evaluates an expression whose value goes nowhere, such as a statement
// or a condition. A call that is not read then leaves no value to mark.
func (f *flow) discard(n *sitter.Node) {
	if n == nil || f.ended || !f.spend(1) {
		return
	}
	switch n.Kind() {
	case "parenthesized_expression":
		for _, child := range codeChildren(n) {
			f.discard(child)
		}
	case "binary_expression", "unary_expression", "instanceof_expression":
		yes, no := f.answers(n, storedAnswer)
		f.merge(n, yes, no)
	case "ternary_expression":
		f.arms(n, func(b *flow, arm *sitter.Node) { b.discard(arm) })
	case "method_invocation":
		f.call(n, true)
	case "object_creation_expression":
		f.arguments(n)
	case "switch_expression":
		f.choose(n, valueExit, true)
	default:
		f.eval(n)
	}
}

// condition evaluates a test and gives the state when it is true and the state
// when it is false. A pattern variable is a name only in the state in which it
// matched: a merge of the two does not keep it.
func (f *flow) condition(n *sitter.Node) (yes, no *flow) { return f.answers(n, branchTest) }

// answerUse says what the answer of an expression decides.
type answerUse uint8

const (
	storedAnswer answerUse = iota // It is stored or passed on, and decides nothing.
	branchTest                    // It decides which code runs.
	// It decides whether another round runs. The walk goes through a loop once, so the
	// two states stand for the test in every round, and neither can be left out.
	loopTest
)

// answers does the work of condition. Only the test of a branch can be settled.
func (f *flow) answers(n *sitter.Node, use answerUse) (yes, no *flow) {
	kind, operator := "", ""
	if n != nil {
		kind, operator = n.Kind(), f.src.text(n.ChildByFieldName("operator"))
	}
	switch {
	case kind == "parenthesized_expression":
		return f.answers(codeChildren(n)[0], use)
	case kind == "unary_expression" && operator == "!":
		yes, no = f.answers(n.ChildByFieldName("operand"), use)
		return no, yes
	case kind == "binary_expression" && (operator == "&&" || operator == "||"):
		left := branchTest // It decides whether the right side runs.
		if use == loopTest {
			left = loopTest
		}
		run, skip := f.answers(n.ChildByFieldName("left"), left)
		if operator == "||" {
			run, skip = skip, run
		}
		yes, no = run.answers(n.ChildByFieldName("right"), use)
		same := no // The answer that the left side gives when the right does not run.
		if operator == "||" {
			same = yes
		}
		joined := f.clone()
		joined.merge(n, skip, same)
		if operator == "||" {
			return joined, no
		}
		return yes, joined
	case kind == "instanceof_expression" && (n.ChildByFieldName("name") != nil || n.ChildByFieldName("pattern") != nil):
		held := f.eval(n.ChildByFieldName("left"))
		yes, no = f.clone(), f.clone()
		yes.match(n, held)
		return yes, no
	case kind == "instanceof_expression":
		f.discard(n.ChildByFieldName("left"))
	case kind == "unary_expression":
		f.discard(n.ChildByFieldName("operand"))
	case kind == "binary_expression":
		f.discard(n.ChildByFieldName("left"))
		f.discard(n.ChildByFieldName("right"))
	default:
		f.discard(n)
	}
	yes, no = f.clone(), f.clone()
	if use == branchTest {
		f.settle(n, yes, no)
	}
	return yes, no
}

// arms walks both arms of a conditional expression, each in its own state.
func (f *flow) arms(n *sitter.Node, walk func(*flow, *sitter.Node)) {
	yes, no := f.condition(n.ChildByFieldName("condition"))
	walk(yes, n.ChildByFieldName("consequence"))
	walk(no, n.ChildByFieldName("alternative"))
	f.merge(n, yes, no)
}

// eval gives the value of any expression. One that it does not know holds what
// its parts hold.
func (f *flow) eval(n *sitter.Node) value {
	if n == nil || f.ended || !f.spend(1) {
		return value{}
	}
	switch n.Kind() {
	case "identifier":
		held := f.env[f.src.text(n)]
		if held == nil {
			return value{}
		}
		v := *held
		v.fixed = fixed{}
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
		var parts []value
		f.arms(n, func(b *flow, arm *sitter.Node) {
			if !b.ended {
				parts = append(parts, b.eval(arm))
			}
		})
		return f.join(n, parts...)
	case "binary_expression":
		return f.binary(n)
	case "instanceof_expression":
		f.discard(n)
		return plainValue()
	case "update_expression":
		return f.update(n)
	case "unary_expression":
		if f.src.text(n.ChildByFieldName("operator")) == "!" {
			f.discard(n)
			return plainValue()
		}
		return f.number(n, f.eval(n.ChildByFieldName("operand")))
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
		return f.choose(n, valueExit, false)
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
		return value{gaps: v.gaps} // A later round of a loop can have brought one.
	}
	if !f.markedInside(n.ChildByFieldName("object"), v) && !slices.ContainsFunc(parts, func(p value) bool { return p.request }) {
		v.addGap(f.gap("java_call_unread", n, detail))
	}
	return f.step(v, "unread_call", n)
}

// The links of a chain share the gap of the first one that is not read.
func (f *flow) markedInside(object *sitter.Node, v value) bool {
	return object != nil && slices.ContainsFunc(v.gaps, func(g analysis.Gap) bool {
		return g.Kind == "java_call_unread" && g.At.StartByte >= int(object.StartByte()) && g.At.EndByte <= int(object.EndByte())
	})
}

// match gives every name of a pattern the value that it is matched against.
func (f *flow) match(pattern *sitter.Node, v value) {
	bind := func(name *sitter.Node) {
		held := f.step(v, "assignment", pattern)
		f.bind(f.src.text(name), &held, true)
	}
	switch pattern.Kind() {
	case "instanceof_expression":
		if name := pattern.ChildByFieldName("name"); name != nil {
			bind(name)
			return
		}
		pattern = pattern.ChildByFieldName("pattern")
	case "type_pattern", "record_pattern_component":
		for _, child := range codeChildren(pattern) {
			if child.Kind() == "identifier" {
				bind(child)
			}
		}
		return
	}
	if pattern.Kind() == "record_pattern" {
		v = f.union(pattern, v) // A name holds one part of the record.
	}
	for _, child := range codeChildren(pattern) {
		switch child.Kind() {
		case "record_pattern", "type_pattern", "record_pattern_body", "record_pattern_component":
			f.match(child, v)
		}
	}
}

func (f *flow) update(n *sitter.Node) value {
	child := codeChildren(n)[0]
	v := f.number(n, f.eval(child))
	if child.Kind() == "identifier" {
		f.assign(n, f.src.text(child), f.step(v, "assignment", n))
	}
	return v
}

// number is the result of an operator other than the one that joins strings. It
// keeps the inputs, and is as known as its parts.
func (f *flow) number(n *sitter.Node, parts ...value) value {
	if slices.ContainsFunc(parts, func(p value) bool { return !p.read() }) {
		return f.union(n, parts...)
	}
	return plainValue()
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
	return f.number(n, left, right)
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
		v = f.number(n, before, v)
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
	inner.returns, inner.exits, inner.loops, inner.tries = &returns, nil, nil, nil
	params := n.ChildByFieldName("parameters")
	if params.Kind() == "identifier" {
		inner.declare(params, value{})
	} else {
		for _, p := range codeChildren(params) {
			if p.Kind() != "identifier" {
				_, name := parameterParts(f.src, p)
				inner.bind(name, &value{}, false)
				continue
			}
			inner.declare(p, value{})
		}
	}
	if body := n.ChildByFieldName("body"); body.Kind() == "block" {
		inner.scope(body)
	} else {
		returns = append(returns, inner.eval(body))
	}
	return f.unreadExpression(n, returns...)
}
