package langjs

import (
	"regexp"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// What a request value can be when it reaches a database package operation.
//
// The judge answers in one pass. In a measured run it acted on a fact that
// stated the consequence for the value's type ("it can be any JSON value") and
// did not act on facts that left that last step to it ("the check neither
// returns nor throws"). These facts state the shape a value can have at the
// call, or what a helper on its way does to keys, where the syntax settles it:
//
//   - a value of the JSON request body that reaches the call by reads and
//     assignments only, with no check that stops the request and no conversion;
//   - a value that passes through a helper that removes keys that begin with $
//     (at the top level only, or at every depth), or through a JSON.parse
//     reviver that removes such keys or builds regular expressions;
//   - the output of a closed zod object schema of primitive fields;
//   - a lookup in a constant object of literals, guarded by an own-key test,
//     with a literal fallback;
//   - a computed key that is one of the string literals the code lists;
//   - the operand of $in or $nin.
//
// A fact describes the value; it never says whether the call is safe.

var requestBody = regexp.MustCompile(`^[A-Za-z_$][\w$]*\.body\b`)

// plainKinds are transfers that move a value without changing it.
var plainKinds = map[string]bool{"expression": true, "field_projection": true, "assignment": true, "property_read": true, "parameter_binding": true, "await": true}

func (s *moduleSet) valueShapeFacts(hm *sourceModule, prior []*sitter.Node, located bool, sm *sourceModule, call, site *sitter.Node, values []operandValue) []operandFact {
	var out []operandFact
	if hm != nil && located {
		out = append(out, s.bodyValueFacts(hm, prior, sm, call, site, values)...)
	}
	out = append(out, s.helperKeyFacts(values)...)
	if hm != nil {
		var filters []operandValue
		for _, v := range values {
			if !wholeData(sm, call, v) {
				filters = append(filters, v)
			}
		}
		out = append(out, s.schemaFacts(hm, filters)...)
		out = append(out, s.lookupFacts(values)...)
	}
	out = append(out, literalKeyFacts(sm, call)...)
	if site != nil && hm != nil && site.Id() != call.Id() {
		out = append(out, literalKeyFacts(hm, site)...)
	}
	out = append(out, s.setOperandFacts(values)...)
	return out
}

// bodyValueFacts: a body value that reaches the call unchanged, and that no
// check before or around the call tests beyond emptiness, can be any JSON value
// when the request body is JSON.
func (s *moduleSet) bodyValueFacts(m *sourceModule, prior []*sitter.Node, sm *sourceModule, call, site *sitter.Node, values []operandValue) []operandFact {
	if site == nil {
		return nil
	}
	// A call in another function: a check there is not read, so no fact when
	// that function has any branch, throw or try of its own.
	if site.Id() != call.Id() && !(sm == m && call.StartByte() >= site.StartByte() && call.EndByte() <= site.EndByte()) {
		if fn := operandFunction(call); fn == nil || hasControl(fn.ChildByFieldName("body")) {
			return nil
		}
	}
	tests := []*sitter.Node{}
	for _, st := range prior {
		tests = append(tests, stoppingTests(m, st)...)
	}
	// The statement that reaches the call: every condition in it may guard it.
	tests = append(tests, conditions(m, site)...)
	var out []operandFact
	for _, v := range values {
		if !requestBody.MatchString(v.dep.Source.Text) || len(v.names) == 0 || v.converted() {
			continue
		}
		plain := true
		for _, t := range v.dep.Transfers {
			text := strings.TrimSpace(t.Text)
			if t.Kind == "conditional_value" && s.objectChoice(t) {
				continue
			}
			if !s.unchanged(t) || comparedOperand(text) != "" || strings.HasPrefix(text, "$in:") || strings.HasPrefix(text, "$nin:") || strings.HasPrefix(text, "$literal:") {
				plain = false
				break
			}
		}
		if !plain {
			continue
		}
		tested := false
		for _, test := range tests {
			for _, name := range v.names {
				for _, use := range mentions(m, test, name) {
					tested = tested || !emptinessTest(m, use, test)
				}
			}
		}
		if tested || reassigned(m, prior, v.names) {
			continue
		}
		out = append(out, operandFact{m, site, "`" + v.label + "` is read from the request body and reaches the call through reads and assignments only, with no conversion; no check before or around the call tests its type (a test of whether it is empty does not): when the request body is JSON, it can be any JSON value, an object or an array included."})
	}
	return out
}

// conditions lists the if, ternary and switch conditions and the left operands
// of && and || in n, outside nested functions.
func conditions(m *sourceModule, n *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function", "function_declaration":
			return
		case "if_statement", "ternary_expression", "while_statement":
			if c := x.ChildByFieldName("condition"); c != nil {
				out = append(out, c)
			}
		case "switch_statement":
			if v := x.ChildByFieldName("value"); v != nil {
				out = append(out, v)
			}
		case "binary_expression":
			if op := x.ChildByFieldName("operator"); op != nil && (op.Utf8Text(m.src) == "&&" || op.Utf8Text(m.src) == "||") {
				if l := x.ChildByFieldName("left"); l != nil {
					out = append(out, l)
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return out
}

// operandFunction is the function that contains n.
func operandFunction(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "function_declaration", "function_expression", "function", "arrow_function", "method_definition", "generator_function_declaration":
			return p
		}
	}
	return nil
}

// hasControl reports a branch, loop condition, throw or try in n, outside
// nested functions.
func hasControl(n *sitter.Node) bool {
	if n == nil {
		return true
	}
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		switch x.Kind() {
		case "arrow_function", "function_expression", "function", "function_declaration":
			if x.Id() != n.Id() {
				return
			}
		case "if_statement", "ternary_expression", "switch_statement", "throw_statement", "try_statement", "while_statement", "for_statement", "for_in_statement":
			found = true
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return found
}

// unchanged reports a transfer that keeps the value as it is: a field read, an
// assignment or argument binding of the value itself, a default (?? or ||), a
// choice, a return, or a container that holds the value. A call, a constructor,
// a template or another operator may change it.
func (s *moduleSet) unchanged(t analysis.Evidence) bool {
	switch t.Kind {
	case "field_projection", "parameter_binding", "await", "return_value":
		return true
	case "assignment", "expression", "property_read", "conditional_value":
	default:
		return false
	}
	m := s.modules[t.Span.File]
	if m == nil {
		return false
	}
	n := parseNodeAt(m, t.Span.StartByte, t.Span.EndByte)
	if n == nil {
		return false
	}
	switch t.Kind {
	case "property_read":
		// A read of a fixed property keeps request data; C[value] looks the value
		// up in another object and returns what that object holds.
		n = unwrapParens(n)
		if n.Kind() == "subscript_expression" {
			idx := n.ChildByFieldName("index")
			return idx != nil && (idx.Kind() == "string" || idx.Kind() == "number")
		}
		return n.Kind() == "member_expression"
	case "conditional_value":
		return s.objectChoice(t) || nullChoice(m, n)
	}
	switch n.Kind() {
	case "variable_declarator":
		n = n.ChildByFieldName("value")
	case "assignment_expression":
		n = n.ChildByFieldName("right")
	}
	return keepsValue(m, n)
}

// nullChoice reports a conditional whose one branch is null or undefined and
// whose other branch is not a lookup by a computed key: the value or nothing.
func nullChoice(m *sourceModule, n *sitter.Node) bool {
	n = unwrapParens(n)
	if n == nil || n.Kind() != "ternary_expression" {
		return false
	}
	a, b := unwrapParens(n.ChildByFieldName("consequence")), unwrapParens(n.ChildByFieldName("alternative"))
	if a == nil || b == nil {
		return false
	}
	empty := func(x *sitter.Node) bool { return x.Kind() == "null" || x.Utf8Text(m.src) == "undefined" }
	lookup := func(x *sitter.Node) bool {
		if x.Kind() != "subscript_expression" {
			return false
		}
		idx := x.ChildByFieldName("index")
		return idx == nil || (idx.Kind() != "string" && idx.Kind() != "number")
	}
	return (empty(a) && !lookup(b)) || (empty(b) && !lookup(a))
}

// allUnchanged reports a value whose every transfer keeps it as it is.
func (s *moduleSet) allUnchanged(v operandValue) bool {
	for _, t := range v.dep.Transfers {
		if !s.unchanged(t) {
			return false
		}
	}
	return true
}

func keepsValue(m *sourceModule, n *sitter.Node) bool {
	n = unwrapParens(n)
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression", "object", "array", "pair", "spread_element", "ternary_expression":
		return true
	case "await_expression":
		return n.NamedChildCount() == 1 && keepsValue(m, n.NamedChild(0))
	case "binary_expression":
		op := n.ChildByFieldName("operator")
		return op != nil && (op.Utf8Text(m.src) == "??" || op.Utf8Text(m.src) == "||")
	}
	return false
}

// objectChoice reports a conditional transfer that chooses between two object
// literals: the value stays itself inside the chosen object.
func (s *moduleSet) objectChoice(t analysis.Evidence) bool {
	m := s.modules[t.Span.File]
	if m == nil {
		return false
	}
	n := parseNodeAt(m, t.Span.StartByte, t.Span.EndByte)
	if n == nil || n.Kind() != "ternary_expression" {
		return false
	}
	a, b := unwrapParens(n.ChildByFieldName("consequence")), unwrapParens(n.ChildByFieldName("alternative"))
	return a != nil && b != nil && a.Kind() == "object" && b.Kind() == "object"
}

// emptinessTest reports a use of a value in a test that only asks whether it
// is empty: !x, x == null, x === undefined. Objects and arrays pass such a test.
func emptinessTest(m *sourceModule, use, test *sitter.Node) bool {
	if unwrapParens(test).Id() == use.Id() {
		return true // the value itself is the condition
	}
	p := use.Parent()
	for p != nil && p.Kind() == "parenthesized_expression" {
		p = p.Parent()
	}
	if p == nil {
		return false
	}
	switch p.Kind() {
	case "unary_expression":
		return strings.HasPrefix(p.Utf8Text(m.src), "!")
	case "binary_expression":
		op := p.ChildByFieldName("operator")
		if op == nil {
			return false
		}
		other := p.ChildByFieldName("right")
		if other != nil && other.Id() == use.Id() {
			other = p.ChildByFieldName("left")
		}
		switch op.Utf8Text(m.src) {
		case "==", "===", "!=", "!==":
			t := other.Utf8Text(m.src)
			return t == "null" || t == "undefined"
		case "||", "&&":
			return true // the value itself used as a condition
		}
	case "if_statement":
		return true
	}
	return p.Id() == test.Id()
}

// reassigned reports a prior statement that assigns one of names again, so the
// value at the call may not be the one read. A try whose catch neither stops
// the request nor assigns the name still lets the value read through.
func reassigned(m *sourceModule, prior []*sitter.Node, names []string) bool {
	for _, st := range prior {
		for _, name := range names {
			if !assigns(m, st, name) {
				continue
			}
			if st.Kind() == "try_statement" {
				h := st.ChildByFieldName("handler")
				if h != nil && h.ChildByFieldName("body") != nil && !exitsBlock(m, h.ChildByFieldName("body")) && !assigns(m, h, name) && st.ChildByFieldName("finalizer") == nil {
					continue
				}
			}
			return true
		}
	}
	return false
}

// stoppingTests are the tests of if statements in n, at any depth outside
// nested functions, whose consequence returns or throws, and of the try
// statements' catch blocks: any of them may stop the request for a value.
func stoppingTests(m *sourceModule, n *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function", "function_declaration":
			return
		case "if_statement":
			if test, cons := x.ChildByFieldName("condition"), x.ChildByFieldName("consequence"); test != nil && cons != nil && exitsBlock(m, cons) {
				out = append(out, test)
			}
			if alt := x.ChildByFieldName("alternative"); alt != nil {
				// An else that stops leaves the request only when the test holds.
				if test := x.ChildByFieldName("condition"); test != nil && exitsBlock(m, alt) {
					out = append(out, test)
				}
			}
		case "switch_statement":
			if v := x.ChildByFieldName("value"); v != nil {
				out = append(out, v)
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return out
}

// functionNode returns the function a resolved definition names.
func functionNode(n *sitter.Node) *sitter.Node {
	for i := 0; n != nil && i < 4; i++ {
		switch n.Kind() {
		case "function_declaration", "function_expression", "function", "arrow_function", "method_definition":
			return n
		case "variable_declarator":
			n = n.ChildByFieldName("value")
			continue
		case "identifier":
			n = n.Parent()
			continue
		}
		return nil
	}
	return nil
}

// resolveFunction resolves the callee or argument node to a function of the
// repository: a local or module function, or one imported from another module.
func (s *moduleSet) resolveFunction(m *sourceModule, n *sitter.Node) (*sourceModule, *sitter.Node) {
	if n == nil || n.Kind() != "identifier" {
		return nil, nil
	}
	if f := functionNode(n); f != nil {
		return m, f
	}
	for _, r := range s.resolveRefs(m, n, nil, 0) {
		if f := functionNode(r.n); f != nil {
			return r.m, f
		}
	}
	return nil, nil
}

func functionName(m *sourceModule, f *sitter.Node) string {
	if id := f.ChildByFieldName("name"); id != nil {
		return id.Utf8Text(m.src)
	}
	if d := f.Parent(); d != nil && d.Kind() == "variable_declarator" {
		if id := d.ChildByFieldName("name"); id != nil {
			return id.Utf8Text(m.src)
		}
	}
	return ""
}

// keyTest reports a callback body that is exactly a test that the key does not
// begin with $: !k.startsWith('$') or k[0] !== '$', where k is the key.
func keyTest(m *sourceModule, body *sitter.Node, key string) bool {
	body = unwrapParens(body)
	if body == nil {
		return false
	}
	if body.Kind() == "statement_block" {
		if body.NamedChildCount() != 1 || body.NamedChild(0).Kind() != "return_statement" || body.NamedChild(0).NamedChildCount() != 1 {
			return false
		}
		body = unwrapParens(body.NamedChild(0).NamedChild(0))
	}
	text := strings.Join(strings.Fields(body.Utf8Text(m.src)), "")
	for _, q := range []string{"'", "\""} {
		if text == "!"+key+".startsWith("+q+"$"+q+")" || text == key+"[0]!=="+q+"$"+q+"" || text == key+"[0]!="+q+"$"+q+"" {
			return true
		}
	}
	return false
}

// entryPattern returns the names of a callback's first parameter when it is an
// array pattern [key] or [key, value].
func entryPattern(m *sourceModule, cb *sitter.Node) (key, value string, ok bool) {
	if cb == nil || cb.Kind() != "arrow_function" {
		return "", "", false
	}
	params := cb.ChildByFieldName("parameters")
	var p *sitter.Node
	if params != nil {
		if named := namedArgs(params); len(named) == 1 {
			p = named[0]
		}
	} else {
		p = cb.ChildByFieldName("parameter")
	}
	if p == nil || p.Kind() != "array_pattern" {
		return "", "", false
	}
	els := namedArgs(p)
	if len(els) < 1 || len(els) > 2 || els[0].Kind() != "identifier" {
		return "", "", false
	}
	key = els[0].Utf8Text(m.src)
	if len(els) == 2 {
		if els[1].Kind() != "identifier" {
			return "", "", false
		}
		value = els[1].Utf8Text(m.src)
	}
	return key, value, true
}

// methodCall returns the receiver and the single argument of recv.name(arg).
func methodCall(m *sourceModule, n *sitter.Node, name string) (recv, arg *sitter.Node) {
	n = unwrapParens(n)
	if n == nil || n.Kind() != "call_expression" {
		return nil, nil
	}
	fn := n.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" || memberName(m, fn) != name {
		return nil, nil
	}
	a := namedArgs(n.ChildByFieldName("arguments"))
	if len(a) != 1 {
		return nil, nil
	}
	return fn.ChildByFieldName("object"), a[0]
}

// prunedEntries matches Object.fromEntries(Object.entries(P).filter(([k]) =>
// key test)[.map(([k, c]) => [k, self(c)])]) on the function's parameter P. It
// reports whether the filtered entries are mapped through self on the value.
func prunedEntries(m *sourceModule, n *sitter.Node, param, self string) (ok, recursive bool) {
	n = unwrapParens(n)
	if n == nil || n.Kind() != "call_expression" || !nativeCall(m, n, "Object.fromEntries") {
		return false, false
	}
	a := namedArgs(n.ChildByFieldName("arguments"))
	if len(a) != 1 {
		return false, false
	}
	entries := a[0]
	if recv, cb := methodCall(m, entries, "map"); recv != nil {
		k, c, ok := entryPattern(m, cb)
		body := unwrapParens(cb.ChildByFieldName("body"))
		if !ok || c == "" || body == nil || body.Kind() != "array" || self == "" {
			return false, false
		}
		els := namedArgs(body)
		if len(els) != 2 || els[0].Utf8Text(m.src) != k {
			return false, false
		}
		call := unwrapParens(els[1])
		if call.Kind() != "call_expression" {
			return false, false
		}
		callee := call.ChildByFieldName("function")
		args := namedArgs(call.ChildByFieldName("arguments"))
		if callee == nil || callee.Utf8Text(m.src) != self || len(args) != 1 || args[0].Utf8Text(m.src) != c {
			return false, false
		}
		recursive, entries = true, recv
	}
	recv, cb := methodCall(m, entries, "filter")
	if recv == nil {
		return false, false
	}
	k, _, ok := entryPattern(m, cb)
	if !ok || !keyTest(m, cb.ChildByFieldName("body"), k) {
		return false, false
	}
	src, _ := methodCallStatic(m, recv, "Object.entries")
	if src == nil {
		return false, false
	}
	src = unwrapParens(src)
	if src.Kind() == "binary_expression" {
		if op := src.ChildByFieldName("operator"); op != nil && (op.Utf8Text(m.src) == "||" || op.Utf8Text(m.src) == "??") {
			src = unwrapParens(src.ChildByFieldName("left"))
		}
	}
	if src.Utf8Text(m.src) != param {
		return false, false
	}
	return true, recursive
}

// methodCallStatic returns the single argument of a native call name(arg).
func methodCallStatic(m *sourceModule, n *sitter.Node, name string) (*sitter.Node, bool) {
	n = unwrapParens(n)
	if n == nil || !nativeCall(m, n, name) {
		return nil, false
	}
	a := namedArgs(n.ChildByFieldName("arguments"))
	if len(a) != 1 {
		return nil, false
	}
	return a[0], true
}

// keyFilter describes a one-parameter function every return of which is the
// pruned entries of its parameter, the parameter when a typeof test shows it
// is not an object, or its elements mapped through the function itself when it
// is an array. recursive: the pruned entries' values pass through the function.
func keyFilter(m *sourceModule, f *sitter.Node) (filters, recursive bool) {
	params := f.ChildByFieldName("parameters")
	var param string
	if params != nil {
		named := namedArgs(params)
		if len(named) != 1 || named[0].Kind() != "identifier" {
			return false, false
		}
		param = named[0].Utf8Text(m.src)
	} else if p := f.ChildByFieldName("parameter"); p != nil && p.Kind() == "identifier" {
		param = p.Utf8Text(m.src)
	} else {
		return false, false
	}
	self := functionName(m, f)
	body := f.ChildByFieldName("body")
	if body == nil {
		return false, false
	}
	var returns []guardedReturn
	if body.Kind() == "statement_block" {
		for i := uint(0); i < body.NamedChildCount(); i++ {
			st := body.NamedChild(i)
			switch st.Kind() {
			case "return_statement":
				if st.NamedChildCount() != 1 {
					return false, false
				}
				returns = append(returns, guardedReturn{nil, st.NamedChild(0)})
			case "if_statement":
				cons := st.ChildByFieldName("consequence")
				if st.ChildByFieldName("alternative") != nil || cons == nil {
					return false, false
				}
				if cons.Kind() == "statement_block" && cons.NamedChildCount() == 1 {
					cons = cons.NamedChild(0)
				}
				if cons.Kind() != "return_statement" || cons.NamedChildCount() != 1 {
					return false, false
				}
				returns = append(returns, guardedReturn{st.ChildByFieldName("condition"), cons.NamedChild(0)})
			default:
				return false, false
			}
		}
	} else {
		returns = append(returns, guardedReturn{nil, body})
	}
	pruned := false
	recursive = true
	var check func(n, cond *sitter.Node) bool
	check = func(n, cond *sitter.Node) bool {
		n = unwrapParens(n)
		if n == nil {
			return false
		}
		if n.Kind() == "ternary_expression" {
			c := n.ChildByFieldName("condition")
			return check(n.ChildByFieldName("consequence"), c) && check(n.ChildByFieldName("alternative"), nil)
		}
		if ok, rec := prunedEntries(m, n, param, self); ok {
			pruned = true
			recursive = recursive && rec
			return true
		}
		if n.Utf8Text(m.src) == param {
			// The parameter itself, only where a typeof test shows a non-object.
			return cond != nil && notObjectTest(m, cond, param)
		}
		if recv, cb := methodCall(m, n, "map"); recv != nil && recv.Utf8Text(m.src) == param && cond != nil && isArrayTest(m, cond, param) {
			if cb.Utf8Text(m.src) == self && self != "" {
				return true
			}
			if cb.Kind() == "arrow_function" {
				ps := cb.ChildByFieldName("parameters")
				x := ""
				if p := cb.ChildByFieldName("parameter"); p != nil {
					x = p.Utf8Text(m.src)
				} else if ps != nil && len(namedArgs(ps)) == 1 {
					x = namedArgs(ps)[0].Utf8Text(m.src)
				}
				b := unwrapParens(cb.ChildByFieldName("body"))
				if b != nil && b.Kind() == "call_expression" {
					fn, args := b.ChildByFieldName("function"), namedArgs(b.ChildByFieldName("arguments"))
					return fn != nil && fn.Utf8Text(m.src) == self && len(args) == 1 && args[0].Utf8Text(m.src) == x && x != ""
				}
			}
			return false
		}
		return false
	}
	for _, r := range returns {
		if !check(r.ret, r.cond) {
			return false, false
		}
	}
	return pruned, pruned && recursive
}

// guardedReturn is a returned expression and the if test that guards it.
type guardedReturn struct{ cond, ret *sitter.Node }

// notObjectTest reports a test whose truth shows param is not an object:
// typeof param !== 'object', alone or as an || disjunct with param === null.
func notObjectTest(m *sourceModule, cond *sitter.Node, param string) bool {
	typeofSeen := false
	for _, d := range disjuncts(m, cond) {
		t := strings.Join(strings.Fields(d.Utf8Text(m.src)), "")
		switch t {
		case "typeof" + param + "!=='object'", "typeof" + param + "!=\"object\"", "typeof" + param + "!==\"object\"", "typeof" + param + "!='object'":
			typeofSeen = true
		case param + "===null", param + "==null", "!" + param:
		default:
			return false
		}
	}
	return typeofSeen
}

// isArrayTest reports a test that is exactly Array.isArray(param).
func isArrayTest(m *sourceModule, cond *sitter.Node, param string) bool {
	return strings.Join(strings.Fields(unwrapParens(cond).Utf8Text(m.src)), "") == "Array.isArray("+param+")"
}

// reviverDropsDollarKeys reports a reviver (key, value) => key.startsWith('$')
// ? undefined : value, testing its first parameter.
func reviverDropsDollarKeys(m *sourceModule, f *sitter.Node) bool {
	params := f.ChildByFieldName("parameters")
	if params == nil {
		return false
	}
	ps := namedArgs(params)
	if len(ps) != 2 || ps[0].Kind() != "identifier" || ps[1].Kind() != "identifier" {
		return false
	}
	key, value := ps[0].Utf8Text(m.src), ps[1].Utf8Text(m.src)
	body := unwrapParens(f.ChildByFieldName("body"))
	if body != nil && body.Kind() == "statement_block" {
		if body.NamedChildCount() != 1 || body.NamedChild(0).Kind() != "return_statement" || body.NamedChild(0).NamedChildCount() != 1 {
			return false
		}
		body = unwrapParens(body.NamedChild(0).NamedChild(0))
	}
	if body == nil || body.Kind() != "ternary_expression" {
		return false
	}
	cond := strings.Join(strings.Fields(unwrapParens(body.ChildByFieldName("condition")).Utf8Text(m.src)), "")
	a, b := unwrapParens(body.ChildByFieldName("consequence")), unwrapParens(body.ChildByFieldName("alternative"))
	if a == nil || b == nil || a.Utf8Text(m.src) != "undefined" || b.Utf8Text(m.src) != value {
		return false
	}
	return cond == key+".startsWith('$')" || cond == key+".startsWith(\"$\")" || cond == key+"[0]==='$'" || cond == key+"[0]===\"$\""
}

// helperKeyFacts reads the helpers and revivers a value passes through.
func (s *moduleSet) helperKeyFacts(values []operandValue) []operandFact {
	var out []operandFact
	seen := map[*sitter.Node]bool{}
	for _, v := range values {
		for _, t := range v.dep.Transfers {
			m := s.modules[t.Span.File]
			if m == nil {
				continue
			}
			n := parse.NodeAt(m.tree.RootNode(), t.Span.StartByte, t.Span.EndByte)
			if n == nil {
				continue
			}
			var fm *sourceModule
			var f *sitter.Node
			reviver := false
			switch t.Kind {
			case "call_argument_dependency":
				if n.Kind() != "call_expression" {
					continue
				}
				fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
				if fn == nil || args == nil {
					continue
				}
				if fn.Utf8Text(m.src) == "JSON.parse" && nativeCall(m, n, "JSON.parse") {
					if a := namedArgs(args); len(a) == 2 {
						fm, f = s.resolveFunction(m, a[1])
						reviver = true
					}
				} else if fn.Kind() == "identifier" {
					fm, f = s.resolveFunction(m, fn)
				}
			case "parameter_binding":
				for p := n.Parent(); p != nil; p = p.Parent() {
					if fn := functionNode(p); fn != nil {
						fm, f = m, fn
						break
					}
				}
			}
			if f == nil || seen[f] {
				continue
			}
			seen[f] = true
			name := functionName(fm, f)
			if name == "" {
				name = "the function"
			} else {
				name = "`" + name + "`"
			}
			body := f.ChildByFieldName("body")
			if body == nil {
				continue
			}
			if reviver {
				text := body.Utf8Text(fm.src)
				if strings.Contains(text, "new RegExp(") {
					out = append(out, operandFact{fm, f, "The JSON.parse reviver " + name + " (line " + lineOf(f) + ") can return `new RegExp(...)`: the parsed value can hold regular expression objects, which MongoDB matches as patterns where a value is compared."})
				}
				if reviverDropsDollarKeys(fm, f) {
					out = append(out, operandFact{fm, f, "JSON.parse calls the reviver " + name + " (line " + lineOf(f) + ") for every key at every depth of the parsed value, and a key for which it returns undefined is deleted: " + name + " returns undefined for keys that begin with $, so none is left at any depth."})
				}
				continue
			}
			if filters, recursive := keyFilter(fm, f); filters {
				if recursive {
					out = append(out, operandFact{fm, f, name + " (line " + lineOf(f) + ") rebuilds objects without keys that begin with $ and calls itself on every remaining value: no key that begins with $ is left at any depth; strings, numbers and booleans pass unchanged."})
				} else {
					out = append(out, operandFact{fm, f, name + " (line " + lineOf(f) + ") removes keys that begin with $ from the top-level object only: the values of the other keys, nested objects with their own $ keys included, pass unchanged."})
				}
			}
		}
	}
	return out
}

// zodTypes are the zod constructors of primitive values.
var zodTypes = map[string]string{"string": "a string", "number": "a number", "boolean": "a boolean", "bigint": "a bigint", "date": "a Date"}

// zodChecks are zod methods that refine or default a value without changing
// its type to something else.
var zodChecks = map[string]bool{"min": true, "max": true, "length": true, "trim": true, "toLowerCase": true, "toUpperCase": true, "email": true, "url": true, "uuid": true, "cuid": true,
	"regex": true, "startsWith": true, "endsWith": true, "includes": true, "int": true, "positive": true, "negative": true, "nonnegative": true, "nonpositive": true, "finite": true,
	"gt": true, "gte": true, "lt": true, "lte": true, "multipleOf": true, "nonempty": true, "optional": true, "nullable": true, "nullish": true, "default": true, "describe": true, "refine": true}

// zodField returns the type of a zod field schema of primitives, or "".
func zodField(m *sourceModule, z string, n *sitter.Node) string {
	n = unwrapParens(n)
	for n.Kind() == "call_expression" {
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" {
			return ""
		}
		obj, prop := fn.ChildByFieldName("object"), memberName(m, fn)
		root := obj.Utf8Text(m.src)
		if root == z || root == z+".coerce" {
			if t, ok := zodTypes[prop]; ok {
				return t
			}
			args := n.ChildByFieldName("arguments")
			switch prop {
			case "literal":
				if a := namedArgs(args); len(a) == 1 && (a[0].Kind() == "string" || a[0].Kind() == "number" || a[0].Kind() == "true" || a[0].Kind() == "false") {
					return "the literal " + a[0].Utf8Text(m.src)
				}
			case "enum":
				if a := namedArgs(args); len(a) == 1 && a[0].Kind() == "array" {
					for _, el := range namedArgs(a[0]) {
						if el.Kind() != "string" {
							return ""
						}
					}
					return "one of " + strings.Join(strings.Fields(a[0].Utf8Text(m.src)), " ")
				}
			case "union":
				if a := namedArgs(args); len(a) == 1 && a[0].Kind() == "array" {
					var types []string
					for _, el := range namedArgs(a[0]) {
						t := zodField(m, z, el)
						if t == "" {
							return ""
						}
						types = append(types, t)
					}
					return strings.Join(types, " or ")
				}
			}
			return ""
		}
		if !zodChecks[prop] {
			return ""
		}
		n = obj
	}
	return ""
}

// schemaFacts: a value that is the data of a closed zod object schema of
// primitive fields has only those keys, each a primitive.
func (s *moduleSet) schemaFacts(m *sourceModule, values []operandValue) []operandFact {
	var out []operandFact
	for _, v := range values {
		found := -1
		for i, t := range v.dep.Transfers {
			if t.Kind == "validated_parse" && t.Span.File == m.file {
				found = i
			}
		}
		if found < 0 {
			continue
		}
		if updateData(v) {
			// In update data the keys name the fields that change. The request
			// chooses which of the listed fields it sends, so a statement that the
			// value has only listed primitive keys says less than the call does.
			continue
		}
		vp := v.dep.Transfers[found]
		call := parseNodeAt(m, vp.Span.StartByte, vp.Span.EndByte)
		if call == nil || call.Kind() != "call_expression" {
			continue
		}
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" {
			continue
		}
		method := memberName(m, fn)
		if method != "safeParse" && method != "parse" {
			continue
		}
		if !s.wholeOutput(v.dep.Transfers[found+1:], method) {
			continue
		}
		schemaID := fn.ChildByFieldName("object")
		if schemaID == nil || schemaID.Kind() != "identifier" {
			continue
		}
		// The schema name as the call sees it: one const declaration in scope.
		defs := s.nameDefs(m, schemaID)
		if len(defs) != 1 || defs[0].imp != nil || defs[0].param != nil || defs[0].at == nil || defs[0].at.Kind() != "variable_declarator" || len(defs[0].ref.fields) != 0 {
			continue
		}
		decl := defs[0].at
		if id := decl.ChildByFieldName("name"); id == nil || id.Kind() != "identifier" {
			continue
		}
		if p := decl.Parent(); p == nil || p.Kind() != "lexical_declaration" || !strings.HasPrefix(p.Utf8Text(m.src), "const") {
			continue
		}
		value := unwrapParens(decl.ChildByFieldName("value"))
		if value == nil {
			continue
		}
		zname := zodRoot(m, value)
		if zname == "" {
			continue
		}
		// z.object({...}) with optional .strict(); passthrough and catchall keep unknown keys.
		obj := value
		if obj.Kind() == "call_expression" {
			if f := obj.ChildByFieldName("function"); f != nil && f.Kind() == "member_expression" && memberName(m, f) == "strict" {
				obj = f.ChildByFieldName("object")
			}
		}
		if obj.Kind() != "call_expression" {
			continue
		}
		f := obj.ChildByFieldName("function")
		if f == nil || f.Utf8Text(m.src) != zname+".object" {
			continue
		}
		a := namedArgs(obj.ChildByFieldName("arguments"))
		if len(a) != 1 || a[0].Kind() != "object" {
			continue
		}
		var fields []string
		ok := true
		for i := uint(0); i < a[0].NamedChildCount() && ok; i++ {
			p := a[0].NamedChild(i)
			if p.Kind() != "pair" {
				ok = false
				break
			}
			k, val := p.ChildByFieldName("key"), p.ChildByFieldName("value")
			t := zodField(m, zname, val)
			if k == nil || t == "" {
				ok = false
				break
			}
			fields = append(fields, "`"+strings.Trim(k.Utf8Text(m.src), "'\"")+"`: "+t)
		}
		if !ok || len(fields) == 0 {
			continue
		}
		sort.Strings(fields)
		out = append(out, operandFact{m, decl, "`" + v.label + "` is the output of the zod schema `" + schemaID.Utf8Text(m.src) + "` (line " + lineOf(decl) + ") after a successful `" + method + "`: `" + zname + ".object` keeps only the keys it lists and drops unknown keys, so the value has only these keys, each a primitive: " + strings.Join(fields, "; ") + "."})
	}
	return out
}

// wholeOutput reports transfers after a parse that keep its whole output: an
// assignment of the parse result, the .data of a safeParse result, bindings and
// containers. A destructured field or another property is not the output.
func (s *moduleSet) wholeOutput(after []analysis.Evidence, method string) bool {
	data := false
	for _, t := range after {
		switch t.Kind {
		case "assignment", "parameter_binding", "await":
			if t.Kind == "assignment" && !s.unchanged(t) && !strings.Contains(t.Text, "."+method+"(") {
				return false
			}
		case "property_read":
			if method != "safeParse" || data || !strings.HasSuffix(strings.TrimSpace(t.Text), ".data") {
				return false
			}
			data = true
		case "expression":
			if !s.unchanged(t) {
				return false
			}
		default:
			return false
		}
	}
	return method == "parse" || data
}

// zodRoot returns the local name of the zod import that a schema expression
// is built from (z in z.object(...)), or "".
func zodRoot(m *sourceModule, n *sitter.Node) string {
	for n != nil && n.Kind() == "call_expression" {
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" {
			return ""
		}
		n = fn.ChildByFieldName("object")
	}
	if n == nil || n.Kind() != "identifier" {
		return ""
	}
	name := n.Utf8Text(m.src)
	if imp, ok := m.imports[name]; ok && imp.module == "zod" && (imp.name == "z" || imp.name == "default" || imp.name == "*") {
		return name
	}
	return ""
}

func parseNodeAt(m *sourceModule, start, end int) *sitter.Node {
	return parse.NodeAt(m.tree.RootNode(), start, end)
}

var updateOperatorOperand = regexp.MustCompile(`^\$(set|setOnInsert|inc|mul|min|max|push|addToSet|pull|pullAll|unset|rename|currentDate)\s*:`)

// updateData reports a value that reaches an update operator's operand, or
// that is passed whole as the update, replacement or stored document.
func updateData(v operandValue) bool {
	for _, t := range v.dep.Transfers {
		if updateOperatorOperand.MatchString(strings.TrimSpace(t.Text)) {
			return true
		}
	}
	return false
}

// wholeData reports a value passed whole as the update, replacement or stored
// document of the call.
func wholeData(m *sourceModule, call *sitter.Node, v operandValue) bool {
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || args == nil || fn.Kind() != "member_expression" {
		return false
	}
	first := 1
	switch memberName(m, fn) {
	case "updateOne", "updateMany", "findOneAndUpdate", "update", "replaceOne", "findOneAndReplace":
	case "insertOne", "insertMany", "insert":
		first = 0
	default:
		return false
	}
	for i, a := range namedArgs(args) {
		if i >= first && i <= 1 && (a.Utf8Text(m.src) == v.label || v.named(a.Utf8Text(m.src))) {
			return true
		}
	}
	return false
}

// topConst returns the declarator of a module-level const of name.
func topConst(m *sourceModule, name string) *sitter.Node {
	root := m.tree.RootNode()
	for i := uint(0); i < root.NamedChildCount(); i++ {
		st := root.NamedChild(i)
		if st.Kind() == "export_statement" {
			if d := st.ChildByFieldName("declaration"); d != nil {
				st = d
			}
		}
		if st.Kind() != "lexical_declaration" || !strings.HasPrefix(st.Utf8Text(m.src), "const") {
			continue
		}
		for j := uint(0); j < st.NamedChildCount(); j++ {
			d := st.NamedChild(j)
			if d.Kind() != "variable_declarator" {
				continue
			}
			if id := d.ChildByFieldName("name"); id != nil && id.Kind() == "identifier" && id.Utf8Text(m.src) == name {
				return d
			}
		}
	}
	return nil
}

// literalObject returns the literal values of a module-level const object of
// string, number or boolean literals that the module never writes to.
func literalObject(m *sourceModule, name string) (*sitter.Node, map[string]string) {
	d := topConst(m, name)
	if d == nil {
		return nil, nil
	}
	v := unwrapParens(d.ChildByFieldName("value"))
	if v == nil || v.Kind() != "object" {
		return nil, nil
	}
	out := map[string]string{}
	for i := uint(0); i < v.NamedChildCount(); i++ {
		p := v.NamedChild(i)
		if p.Kind() != "pair" {
			return nil, nil
		}
		k, val := p.ChildByFieldName("key"), p.ChildByFieldName("value")
		if k == nil || val == nil || (k.Kind() != "property_identifier" && k.Kind() != "string") {
			return nil, nil
		}
		switch val.Kind() {
		case "string", "number", "true", "false":
		default:
			return nil, nil
		}
		out[strings.Trim(k.Utf8Text(m.src), "'\"")] = val.Utf8Text(m.src)
	}
	// A write through the name, or a call that can change it, keeps no fact;
	// so does any use that could hand the object to other code: an export, an
	// alias, an argument other than of Object.hasOwn.
	if writesThrough(m, name) || exported(m, d, name) || !onlyRead(m, d, name) {
		return nil, nil
	}
	return d, out
}

// exported reports a declaration in an export statement or a name listed in
// an export clause or module.exports.
func exported(m *sourceModule, decl *sitter.Node, name string) bool {
	for p := decl.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "export_statement" {
			return true
		}
	}
	return false
}

// onlyRead reports that every use of name outside its declaration is the
// object of a member read or subscript read, or the first argument of
// Object.hasOwn. Writes are refused separately.
func onlyRead(m *sourceModule, decl *sitter.Node, name string) bool {
	ok := true
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if !ok {
			return
		}
		if (x.Kind() == "identifier" || x.Kind() == "shorthand_property_identifier") && x.Utf8Text(m.src) == name {
			if id := decl.ChildByFieldName("name"); id != nil && id.Id() == x.Id() {
				return
			}
			p := x.Parent()
			switch {
			case p == nil:
				ok = false
			case (p.Kind() == "member_expression" || p.Kind() == "subscript_expression") && p.ChildByFieldName("object") != nil && p.ChildByFieldName("object").Id() == x.Id():
			case p.Kind() == "arguments" && p.Parent() != nil && nativeCall(m, p.Parent(), "Object.hasOwn") && namedArgs(p)[0].Id() == x.Id():
			default:
				ok = false
			}
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(m.tree.RootNode())
	return ok
}

// writesThrough reports an assignment, update or delete through name.x or
// name[k], or a call of Object.assign or Object.defineProperty on name.
func writesThrough(m *sourceModule, name string) bool {
	through := func(n *sitter.Node) bool {
		n = unwrapParens(n)
		if n == nil || (n.Kind() != "member_expression" && n.Kind() != "subscript_expression") {
			return false
		}
		o := unwrapParens(n.ChildByFieldName("object"))
		return o != nil && o.Kind() == "identifier" && o.Utf8Text(m.src) == name
	}
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		switch x.Kind() {
		case "assignment_expression", "augmented_assignment_expression":
			found = through(x.ChildByFieldName("left"))
		case "update_expression":
			found = through(x.ChildByFieldName("argument"))
		case "unary_expression":
			found = strings.HasPrefix(x.Utf8Text(m.src), "delete") && x.NamedChildCount() == 1 && through(x.NamedChild(0))
		case "call_expression":
			if fn := x.ChildByFieldName("function"); fn != nil && (fn.Utf8Text(m.src) == "Object.assign" || fn.Utf8Text(m.src) == "Object.defineProperty" || fn.Utf8Text(m.src) == "Object.setPrototypeOf") {
				if a := namedArgs(x.ChildByFieldName("arguments")); len(a) > 0 && a[0].Utf8Text(m.src) == name {
					found = true
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount() && !found; i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(m.tree.RootNode())
	return found
}

// lookupFacts: a value set from C[k] behind an own-key test of C and k, with a
// literal or C.x fallback, is one of C's literal values. The fact names the
// variable the conditional is assigned to and holds only while later transfers
// move that variable unchanged.
func (s *moduleSet) lookupFacts(values []operandValue) []operandFact {
	var out []operandFact
	for _, v := range values {
		for i, t := range v.dep.Transfers {
			if t.Kind != "conditional_value" {
				continue
			}
			m := s.modules[t.Span.File]
			if m == nil {
				continue
			}
			n := parseNodeAt(m, t.Span.StartByte, t.Span.EndByte)
			if n == nil || n.Kind() != "ternary_expression" {
				continue
			}
			name, ok := s.carriedName(n, v.dep.Transfers[i+1:])
			if !ok {
				continue
			}
			cond, cons, alt := unwrapParens(n.ChildByFieldName("condition")), unwrapParens(n.ChildByFieldName("consequence")), unwrapParens(n.ChildByFieldName("alternative"))
			if cond == nil || cons == nil || alt == nil || cond.Kind() != "call_expression" || cons.Kind() != "subscript_expression" {
				continue
			}
			args := namedArgs(cond.ChildByFieldName("arguments"))
			if len(args) != 2 || !nativeCall(m, cond, "Object.hasOwn") {
				continue
			}
			obj, idx := cons.ChildByFieldName("object"), cons.ChildByFieldName("index")
			if obj == nil || idx == nil || obj.Utf8Text(m.src) != args[0].Utf8Text(m.src) || idx.Utf8Text(m.src) != args[1].Utf8Text(m.src) || obj.Kind() != "identifier" {
				continue
			}
			// The object as the code sees it: the module-level constant, not a local.
			defs := s.nameDefs(m, obj)
			decl, lits := literalObject(m, obj.Utf8Text(m.src))
			if decl == nil || len(lits) == 0 || len(defs) != 1 || defs[0].at == nil || defs[0].at.Id() != decl.Id() {
				continue
			}
			fallback := ""
			switch alt.Kind() {
			case "string", "number", "true", "false":
				fallback = alt.Utf8Text(m.src)
			case "member_expression":
				if o := alt.ChildByFieldName("object"); o != nil && o.Utf8Text(m.src) == obj.Utf8Text(m.src) {
					fallback = lits[memberName(m, alt)]
				}
			}
			if fallback == "" {
				continue
			}
			set := []string{fallback}
			for _, l := range lits {
				set = append(set, l)
			}
			set = uniqueSorted(set)
			out = append(out, operandFact{m, n, "`" + name + "` is set by " + codeText(m, n) + " (line " + lineOf(n) + "): an own key of the constant `" + obj.Utf8Text(m.src) + "` (line " + lineOf(decl) + "), which the code only reads, selects one of its literal values, else the fallback; `" + name + "` is always one of " + strings.Join(set, ", ") + "."})
		}
	}
	return out
}

// carriedName returns the variable a conditional is assigned to, when every
// later transfer moves that same value unchanged: an assignment of the name,
// an argument binding, or a container or property that holds the name itself.
func (s *moduleSet) carriedName(ternary *sitter.Node, after []analysis.Evidence) (string, bool) {
	if len(after) == 0 || after[0].Kind != "assignment" {
		return "", false
	}
	m := s.modules[after[0].Span.File]
	if m == nil {
		return "", false
	}
	a := parseNodeAt(m, after[0].Span.StartByte, after[0].Span.EndByte)
	var left, right *sitter.Node
	switch {
	case a == nil:
		return "", false
	case a.Kind() == "variable_declarator":
		left, right = a.ChildByFieldName("name"), a.ChildByFieldName("value")
	case a.Kind() == "assignment_expression":
		left, right = a.ChildByFieldName("left"), a.ChildByFieldName("right")
	}
	if left == nil || right == nil || left.Kind() != "identifier" || unwrapParens(right).Id() != ternary.Id() {
		return "", false
	}
	name := left.Utf8Text(m.src)
	current := name
	for _, t := range after[1:] {
		tm := s.modules[t.Span.File]
		if tm == nil {
			return "", false
		}
		n := parseNodeAt(tm, t.Span.StartByte, t.Span.EndByte)
		if n == nil {
			return "", false
		}
		switch t.Kind {
		case "parameter_binding":
			if n.Kind() != "identifier" {
				return "", false
			}
			current = n.Utf8Text(tm.src)
		case "assignment":
			var l, r *sitter.Node
			if n.Kind() == "variable_declarator" {
				l, r = n.ChildByFieldName("name"), n.ChildByFieldName("value")
			} else if n.Kind() == "assignment_expression" {
				l, r = n.ChildByFieldName("left"), n.ChildByFieldName("right")
			}
			if l == nil || r == nil || l.Kind() != "identifier" || unwrapParens(r).Utf8Text(tm.src) != current {
				return "", false
			}
			current = l.Utf8Text(tm.src)
		case "expression":
			if !holdsName(tm, n, current) {
				return "", false
			}
		default:
			return "", false
		}
	}
	return name, true
}

// holdsName reports a node that is the name, a property whose value is the
// name, or an object or array literal with the name as a direct value.
func holdsName(m *sourceModule, n *sitter.Node, name string) bool {
	n = unwrapParens(n)
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier":
		return n.Utf8Text(m.src) == name
	case "pair":
		v := n.ChildByFieldName("value")
		return v != nil && unwrapParens(v).Kind() == "identifier" && unwrapParens(v).Utf8Text(m.src) == name
	case "object", "array":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			if (c.Kind() == "identifier" || c.Kind() == "shorthand_property_identifier") && c.Utf8Text(m.src) == name {
				return true
			}
			if c.Kind() == "pair" && holdsName(m, c, name) {
				return true
			}
		}
	}
	return false
}

// literalKeyFacts: a computed key in an object literal argument whose
// expression is a conditional of string literals is one of those literals.
func literalKeyFacts(m *sourceModule, call *sitter.Node) []operandFact {
	args := call
	if call.Kind() == "call_expression" {
		args = call.ChildByFieldName("arguments")
	}
	if args == nil {
		return nil
	}
	var out []operandFact
	var literals func(*sitter.Node) ([]string, bool)
	literals = func(n *sitter.Node) ([]string, bool) {
		n = unwrapParens(n)
		switch n.Kind() {
		case "string":
			return []string{n.Utf8Text(m.src)}, true
		case "ternary_expression":
			a, ok1 := literals(n.ChildByFieldName("consequence"))
			b, ok2 := literals(n.ChildByFieldName("alternative"))
			return append(a, b...), ok1 && ok2
		}
		return nil, false
	}
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function":
			return
		case "computed_property_name":
			if x.NamedChildCount() == 1 {
				e := unwrapParens(x.NamedChild(0))
				if e.Kind() == "ternary_expression" {
					if lits, ok := literals(e); ok {
						out = append(out, operandFact{m, x, "The computed key " + codeText(m, x) + " (line " + lineOf(x) + ") is always one of the string literals the code lists: " + strings.Join(uniqueSorted(lits), ", ") + "."})
					}
				}
			}
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(args)
	return out
}

// comparedOperators take one value that MongoDB compares; an object operand is
// a document to compare, not operators.
var comparedOperators = []string{"$eq", "$ne", "$gt", "$gte", "$lt", "$lte"}

// comparedOperand returns the operator of a transfer text "$op: operand".
func comparedOperand(text string) string {
	for _, op := range comparedOperators {
		if strings.HasPrefix(text, op+":") {
			return op
		}
	}
	return ""
}

// setOperandFacts: a value used as the whole operand of $in or $nin.
func (s *moduleSet) setOperandFacts(values []operandValue) []operandFact {
	var out []operandFact
	for _, v := range values {
		reviver := false
		for _, t := range v.dep.Transfers {
			text := strings.TrimSpace(t.Text)
			if strings.HasPrefix(text, "JSON.parse(") && strings.Count(text, ",") > 0 {
				reviver = true
			}
		}
		for _, t := range v.dep.Transfers {
			text := strings.TrimSpace(t.Text)
			// A scalar comparison operand gets no sentence: the query-language note
			// already says it is a compared value, and restating it moved safe
			// answers away from data_only in a measured run. An array built in
			// code is compared element by element, which the note does not spell out.
			for _, op := range []string{"$in", "$nin"} {
				rest, ok := strings.CutPrefix(text, op+":")
				if !ok {
					continue
				}
				operand := strings.TrimSpace(rest)
				if operand != v.label && !v.named(operand) {
					continue
				}
				fact := "`" + operand + "` is the whole operand of `" + op + "`: MongoDB compares each element of the array as a value; an object element other than a regular expression is compared as a whole document, not read as operators."
				if !reviver && s.allUnchanged(v) {
					// Only a value that reaches the call unchanged from the request is
					// known to hold no regular expression.
					fact += " This value comes from request data unchanged, and JSON or query-string data cannot hold a regular expression object."
				}
				m := s.modules[t.Span.File]
				if m == nil {
					continue
				}
				if n := parseNodeAt(m, t.Span.StartByte, t.Span.EndByte); n != nil {
					out = append(out, operandFact{m, n, fact})
				}
			}
		}
	}
	return out
}
