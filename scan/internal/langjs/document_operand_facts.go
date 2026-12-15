package langjs

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Operand facts of a database package operation.
//
// The decision model that judges these records reads the request in one pass.
// In a judged baseline its remaining misses were steps it did not take on
// source it had: a check that answers the request and does not stop it, a check
// of a converted copy of a value, a sibling value that no check limits, a string
// in an aggregation expression, a catch that keeps the raw value, and a value
// that is the unconverted result of JSON.parse. Each step is a syntax fact the
// scanner can check. A fact names the code it is about and says what the code
// does; it never says whether the call is safe. A record with no such code gets
// no fact, so its request is unchanged.

const (
	maxOperandFacts    = 6
	maxOperandFactCode = 160
)

var plainName = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

// bareTemplate is a template literal that is one substitution and nothing else.
var bareTemplate = regexp.MustCompile("^`\\$\\{[^`]*\\}`$")

// operandValue is one request value that reaches the call: its names bound in
// the handler's own scope, its names bound in the function that holds the
// call, and the transfers it passed through. A name bound in one function says
// nothing about a variable of the same name in another.
type operandValue struct {
	dep       analysis.Dependency
	names     []string // bound in the handler's own scope
	callNames []string // bound in the function that holds the call
	label     string
	conv      string
}

func (s *moduleSet) documentOperandFacts(u *analysis.CandidateUse) {
	if u.Completeness == nil || len(u.Dependencies) == 0 {
		return
	}
	var hm *sourceModule
	var body *sitter.Node
	for _, e := range u.Context {
		if e.Kind != "handler" {
			continue
		}
		if m := s.modules[e.Span.File]; m != nil {
			if n := parse.NodeAt(m.tree.RootNode(), e.Span.StartByte, e.Span.EndByte); n != nil && n.Kind() == "statement_block" {
				hm, body = m, n
			}
		}
		break
	}
	sm := s.modules[u.Sink.Span.File]
	if sm == nil {
		return
	}
	call := parse.NodeAt(sm.tree.RootNode(), u.Sink.Span.StartByte, u.Sink.Span.EndByte)
	if call == nil || call.Kind() != "call_expression" {
		return
	}
	values := s.operandValues(u, hm, body, sm, call)
	var facts []analysis.Evidence
	add := func(m *sourceModule, n *sitter.Node, text string) {
		if len(facts) >= maxOperandFacts {
			return
		}
		e := m.evidence(analysis.DocumentOperandFacts, n)
		e.ModelText = text
		for _, f := range facts {
			if f.ModelText == text {
				return
			}
		}
		facts = append(facts, e)
	}
	p := &operandProof{s: s, use: u, hm: hm, body: body, sm: sm, call: call}
	if hm != nil && body != nil {
		p.prior, p.site, p.siteCall, p.located = operandCallSite(hm, body, sm, call, u.Context)
		p.res = responseName(hm, body)
	}
	// Facts about positions at the call hold wherever the call is.
	for _, f := range expressionPositions(sm, call, values) {
		add(sm, f.node, f.text)
	}
	if len(p.prior) > 0 {
		for _, f := range p.checkFacts(values) {
			add(hm, f.node, f.text)
		}
	}
	for _, f := range p.parsedValueFacts(values) {
		add(f.m, f.node, f.text)
	}
	// Facts about what a value can be at the call, and about helpers whose
	// effect on keys the syntax shows.
	for _, f := range p.valueShapeFacts(values) {
		add(f.m, f.node, f.text)
	}
	if len(facts) == 0 {
		return
	}
	if u.Completeness.Evidence == nil {
		u.Completeness.Evidence = map[string][]analysis.Evidence{}
	}
	u.Completeness.Evidence[analysis.DocumentOperandFacts] = facts
}

type operandFact struct {
	m    *sourceModule
	node *sitter.Node
	text string
}

// operandValues lists the request values with the local names they take (a
// destructured field, an assigned variable, a property read): names whose
// transfer lies in the handler's own scope, and names whose transfer lies in
// the function that holds the call.
func (s *moduleSet) operandValues(u *analysis.CandidateUse, hm *sourceModule, body *sitter.Node, sm *sourceModule, call *sitter.Node) []operandValue {
	var hfn *sitter.Node
	if body != nil {
		hfn = body.Parent()
	}
	cfn := operandFunction(call)
	var out []operandValue
	for _, d := range u.Dependencies {
		v := operandValue{dep: d}
		for _, t := range d.Transfers {
			name := ""
			switch t.Kind {
			case "field_projection":
				name = t.Text
			case "assignment":
				if left, _, ok := strings.Cut(t.Text, "="); ok {
					name = strings.TrimSpace(left)
				}
			case "property_read":
				name = t.Text
			}
			if name == "" || !(plainName.MatchString(name) || t.Kind == "property_read") {
				continue
			}
			// A field read starts the value itself: names bound before it hold
			// the object the value is read from, not the value.
			if t.Kind == "field_projection" || t.Kind == "property_read" {
				v.names, v.callNames = nil, nil
			}
			if hm != nil && hfn != nil && t.Span.File == hm.file {
				if n := parseNodeAt(hm, t.Span.StartByte, t.Span.EndByte); n != nil && sameNode(operandFunction(n), hfn) {
					v.names = append(v.names, name)
				}
			}
			if t.Span.File == sm.file {
				if n := parseNodeAt(sm, t.Span.StartByte, t.Span.EndByte); n != nil && sameNode(operandFunction(n), cfn) {
					v.callNames = append(v.callNames, name)
				}
			}
		}
		switch {
		case len(v.names) > 0:
			v.label = v.names[len(v.names)-1]
		case len(v.callNames) > 0:
			v.label = v.callNames[len(v.callNames)-1]
		default:
			v.label = d.Source.Text
		}
		v.conv = s.convertedTo(d.Transfers)
		out = append(out, v)
	}
	return out
}

// namedAtCall reports a name of the value bound in the function that holds the call.
func (v operandValue) namedAtCall(name string) bool {
	for _, n := range v.callNames {
		if n == name {
			return true
		}
	}
	return false
}

// converted reports a conversion to a primitive after the last JSON.parse on
// the value's way to the call.
func (v operandValue) converted() bool {
	return v.conv != ""
}

// convertedTo is the primitive type of the last conversion after the last
// JSON.parse on the value's way to the call: string, number, boolean or "". A
// conversion name the module imports or declares is not the native one.
func (s *moduleSet) convertedTo(ts []analysis.Evidence) string {
	typ := ""
	native := func(t analysis.Evidence, name string) bool {
		m := s.modules[t.Span.File]
		if m == nil {
			return true
		}
		_, imported := m.imports[name]
		return !imported && !declaredAtTop(m, name) && !shadowedAnywhere(m, name)
	}
	for _, t := range ts {
		text := strings.TrimSpace(t.Text)
		switch {
		case strings.HasPrefix(text, "JSON.parse("):
			typ = ""
		case strings.HasPrefix(text, "Number(") && native(t, "Number"), strings.HasPrefix(text, "parseInt(") && native(t, "parseInt"), strings.HasPrefix(text, "parseFloat(") && native(t, "parseFloat"):
			typ = "number"
		case strings.HasPrefix(text, "Boolean(") && native(t, "Boolean"):
			typ = "boolean"
		case t.Kind == "string_conversion", bareTemplate.MatchString(text), strings.HasPrefix(text, "String(") && native(t, "String"):
			typ = "string"
		}
	}
	return typ
}

// operandCallSite finds the top-level statements of the handler body that run
// before the statement that reaches the call, that statement, and the
// handler's call that leads to the call when it is in another function. The
// anchor is the database call itself when the handler holds it (directly or in
// a callback passed in that statement), or else the resolved helper call the
// scanner followed from the handler (helper_call context). Without either the
// site is not located.
func operandCallSite(hm *sourceModule, body *sitter.Node, sm *sourceModule, call *sitter.Node, ctx []analysis.Evidence) (prior []*sitter.Node, site, siteCall *sitter.Node, located bool) {
	hfn := body.Parent()
	var target *sitter.Node
	if sm == hm && call.StartByte() >= body.StartByte() && call.EndByte() <= body.EndByte() {
		fn := operandFunction(call)
		if sameNode(fn, hfn) {
			target = call
		} else if fn != nil && fn.Parent() != nil && fn.Parent().Kind() == "arguments" && sameNode(operandFunction(fn), hfn) {
			target = call // a callback passed in the statement
		}
	}
	if target == nil {
		for _, e := range ctx {
			if e.Kind != "helper_call" || e.Span.File != hm.file {
				continue
			}
			n := parseNodeAt(hm, e.Span.StartByte, e.Span.EndByte)
			if n == nil || n.Kind() != "call_expression" || n.StartByte() < body.StartByte() || n.EndByte() > body.EndByte() || !sameNode(operandFunction(n), hfn) {
				continue
			}
			target, siteCall = n, n
			break
		}
	}
	if target == nil {
		return nil, nil, nil, false
	}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		st := body.NamedChild(i)
		if st.StartByte() <= target.StartByte() && st.EndByte() >= target.EndByte() {
			return prior, st, siteCall, true
		}
		prior = append(prior, st)
	}
	return nil, nil, nil, false
}

// enclosingFunctionName is the declared name of the function, method or
// constant function that contains n.
func enclosingFunctionName(m *sourceModule, n *sitter.Node) string {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "function_declaration", "method_definition", "generator_function_declaration":
			if id := p.ChildByFieldName("name"); id != nil {
				return id.Utf8Text(m.src)
			}
			return ""
		case "arrow_function", "function_expression", "function":
			if d := p.Parent(); d != nil && d.Kind() == "variable_declarator" {
				if id := d.ChildByFieldName("name"); id != nil && id.Kind() == "identifier" {
					return id.Utf8Text(m.src)
				}
			}
			if d := p.Parent(); d != nil && d.Kind() == "pair" {
				if k := d.ChildByFieldName("key"); k != nil {
					return k.Utf8Text(m.src)
				}
			}
			return ""
		}
	}
	return ""
}

// mentions lists the identifiers named name in n, outside nested functions.
func mentions(m *sourceModule, n *sitter.Node, name string) []*sitter.Node {
	var out []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function", "function_declaration":
			return
		case "identifier", "shorthand_property_identifier":
			if x.Utf8Text(m.src) == name {
				out = append(out, x)
			}
		case "member_expression":
			if x.Utf8Text(m.src) == name {
				out = append(out, x)
				return
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return out
}

var answerMethods = map[string]bool{"status": true, "sendStatus": true, "json": true, "send": true, "end": true, "writeHead": true}

// answers reports a call in n that answers the request (res.status(400) and the like).
func answers(m *sourceModule, n *sitter.Node) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		if x.Kind() == "call_expression" {
			if fn := x.ChildByFieldName("function"); fn != nil && fn.Kind() == "member_expression" && answerMethods[memberName(m, fn)] {
				found = true
				return
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return found
}

func codeText(m *sourceModule, n *sitter.Node) string {
	t := strings.Join(strings.Fields(n.Utf8Text(m.src)), " ")
	if len(t) > maxOperandFactCode {
		t = t[:maxOperandFactCode] + " …"
	}
	return "`" + t + "`"
}

func lineOf(n *sitter.Node) string {
	return strconv.Itoa(int(n.StartPosition().Row) + 1)
}

// typeofGuard reports a test that is, or has as a top-level || disjunct, a
// comparison of typeof name with a primitive type name by !== or != (the
// failing arm of a type check). Only then does the stopping branch run for
// every value of another type.
func typeofGuard(m *sourceModule, test *sitter.Node, name string) bool {
	for _, x := range disjuncts(m, test) {
		if x.Kind() != "binary_expression" {
			continue
		}
		op := x.ChildByFieldName("operator")
		left, right := x.ChildByFieldName("left"), x.ChildByFieldName("right")
		if op == nil || left == nil || right == nil || (op.Utf8Text(m.src) != "!==" && op.Utf8Text(m.src) != "!=") {
			continue
		}
		for _, pair := range [][2]*sitter.Node{{left, right}, {right, left}} {
			u, lit := unwrapParens(pair[0]), unwrapParens(pair[1])
			if u.Kind() != "unary_expression" || !strings.HasPrefix(u.Utf8Text(m.src), "typeof") || u.NamedChildCount() != 1 || lit.Kind() != "string" {
				continue
			}
			if unwrapParens(u.NamedChild(0)).Utf8Text(m.src) != name {
				continue
			}
			switch strings.Trim(lit.Utf8Text(m.src), "'\"`") {
			case "string", "number", "boolean", "bigint":
				return true
			}
		}
	}
	return false
}

// disjuncts splits a test into its top-level || operands.
func disjuncts(m *sourceModule, n *sitter.Node) []*sitter.Node {
	n = unwrapParens(n)
	if n == nil {
		return nil
	}
	if n.Kind() == "binary_expression" {
		if op := n.ChildByFieldName("operator"); op != nil && op.Utf8Text(m.src) == "||" {
			return append(disjuncts(m, n.ChildByFieldName("left")), disjuncts(m, n.ChildByFieldName("right"))...)
		}
	}
	return []*sitter.Node{n}
}

func unwrapParens(n *sitter.Node) *sitter.Node {
	for n != nil && n.Kind() == "parenthesized_expression" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

// checkFacts reads the if and try statements that run before the call.
func (p *operandProof) checkFacts(values []operandValue) []operandFact {
	m, prior := p.hm, p.prior
	var out []operandFact
	for si, st := range prior {
		switch st.Kind() {
		case "if_statement":
			test, cons := st.ChildByFieldName("condition"), st.ChildByFieldName("consequence")
			if test == nil || cons == nil {
				continue
			}
			// The value's refs over the statements read up to this check.
			var refs []*valueRefs
			named := false
			for _, v := range values {
				r := p.refs(v, prior[:si+1])
				refs = append(refs, r)
				named = named || r.containsMay(test)
			}
			if !named {
				continue
			}
			// A branch that only calls response methods has no return, throw,
			// break or continue; it stops the request only if one of those calls throws.
			if st.ChildByFieldName("alternative") == nil && answerOnly(m, cons, p.res) && answers(m, cons) {
				out = append(out, operandFact{m, st, codeText(m, st) + " (line " + lineOf(st) + ") neither returns nor throws: its branch only calls methods of the response `" + p.res + "`, so when its test is true this statement stops the request only if one of those calls throws."})
				continue
			}
			if !mayExit(m, cons) || hasFunction(test) {
				continue
			}
			// A test of a converted copy (String(x).length) does not limit x: every
			// part of the test that may be the value is an argument of a native
			// conversion.
			for i, v := range values {
				if v.converted() || len(v.names) == 0 {
					continue
				}
				r := refs[i]
				var copyCall *sitter.Node
				all := true
				var walk func(*sitter.Node)
				walk = func(x *sitter.Node) {
					if !all {
						return
					}
					switch x.Kind() {
					case "identifier", "member_expression", "subscript_expression":
						if normPath(m, x) != "" && r.may(x) {
							c := conversionCallAround(m, x, test)
							if c == nil {
								all = false
								return
							}
							copyCall = c
							return
						}
					}
					for i := uint(0); i < x.NamedChildCount(); i++ {
						walk(x.NamedChild(i))
					}
				}
				walk(test)
				name := v.names[len(v.names)-1]
				if all && copyCall != nil && !typeofGuard(m, test, name) {
					out = append(out, operandFact{m, test, "The check " + codeText(m, test) + " (line " + lineOf(st) + ") tests " + codeText(m, copyCall) + ", a converted copy, not `" + name + "` itself, and the steps read from `" + name + "` to the call do not apply that conversion to it."})
				}
			}
		case "try_statement":
			out = append(out, p.catchFacts(st, prior[:si], values)...)
		}
	}
	return out
}

// hasFunction reports a nested function in n.
func hasFunction(n *sitter.Node) bool {
	if isFunctionNode(n) {
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if hasFunction(n.NamedChild(i)) {
			return true
		}
	}
	return false
}

var conversionCallees = map[string]bool{"String": true, "Number": true, "Boolean": true, "parseInt": true, "parseFloat": true, "JSON.stringify": true}

// conversionCallAround is the call of an unshadowed native conversion inside
// test whose argument list holds n, or nil.
func conversionCallAround(m *sourceModule, n, test *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil && p.Id() != test.Id(); p = p.Parent() {
		if p.Kind() == "arguments" {
			c := p.Parent()
			if c != nil && c.Kind() == "call_expression" && nativeConversion(m, c) {
				return c
			}
			return nil
		}
	}
	return nil
}

// catchKeeps reports a try statement after which name may still hold the
// value it had before it: name is assigned once in the try block, the catch
// block does not assign it and has no return, throw, break, continue or call
// other than a response call, and there is no finally block that assigns it.
// conv is the assigned call; quiet reports an empty catch block.
func (p *operandProof) catchKeeps(st *sitter.Node, name string) (conv *sitter.Node, quiet, ok bool) {
	m := p.hm
	block, handler := st.ChildByFieldName("body"), st.ChildByFieldName("handler")
	if block == nil || handler == nil {
		return nil, false, false
	}
	cbody := handler.ChildByFieldName("body")
	quiet = emptyBlock(cbody)
	if cbody == nil || !(quiet || answerOnly(m, cbody, p.res)) || assigns(m, cbody, name) {
		return nil, false, false
	}
	if f := st.ChildByFieldName("finalizer"); f != nil && assigns(m, f, name) {
		return nil, false, false
	}
	count := 0
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if isFunctionNode(x) {
			return
		}
		switch x.Kind() {
		case "assignment_expression", "augmented_assignment_expression", "update_expression":
			if assignsTarget(m, x, name) {
				count++
				if x.Kind() == "assignment_expression" {
					r := unwrapParens(x.ChildByFieldName("right"))
					if r != nil && r.Kind() == "await_expression" && r.NamedChildCount() == 1 {
						r = unwrapParens(r.NamedChild(0))
					}
					if r != nil && (r.Kind() == "call_expression" || r.Kind() == "new_expression") && len(mentions(m, r, name)) > 0 && !boundBelow(m, x, name, p.body) {
						conv = r
					}
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(block)
	if count != 1 || conv == nil {
		return nil, false, false
	}
	return conv, quiet, true
}

// catchFacts: a try that converts a value in place, with a catch that does
// not replace the value and cannot stop the request except by a response call
// that throws, lets the value through.
func (p *operandProof) catchFacts(st *sitter.Node, before []*sitter.Node, values []operandValue) []operandFact {
	m := p.hm
	handler := st.ChildByFieldName("handler")
	var out []operandFact
	for _, v := range values {
		for _, name := range v.names {
			if !plainName.MatchString(name) {
				continue
			}
			conv, quiet, ok := p.catchKeeps(st, name)
			if !ok {
				continue
			}
			// The value before the try is the request value when it was bound by
			// a plain read and not assigned again.
			held := "the value it had before the try statement"
			if requestRead(m, before, name) {
				held = "the request value"
			}
			text := "If " + codeText(m, conv) + " throws, the catch block (line " + lineOf(handler) + ") neither stops the request nor replaces `" + name + "`, so after it `" + name + "` still holds " + held + "."
			if !quiet {
				text = "If " + codeText(m, conv) + " throws, the catch block (line " + lineOf(handler) + ") only calls response methods and does not replace `" + name + "`, so unless one of those calls throws, after it `" + name + "` still holds " + held + "."
			}
			out = append(out, operandFact{m, st, text})
		}
	}
	return out
}

// requestRead reports that the statements bind name once, at top level, by a
// plain read with no default (let key = req.body.id, let { id } = req.body),
// and do not assign it again.
func requestRead(m *sourceModule, before []*sitter.Node, name string) bool {
	bound := false
	for _, st := range before {
		if assigns(m, st, name) {
			return false
		}
		if !declarationDeclares(m, st, name) {
			continue
		}
		for j := uint(0); j < st.NamedChildCount(); j++ {
			d := st.NamedChild(j)
			if d.Kind() != "variable_declarator" || !patternDeclares(m, d.ChildByFieldName("name"), name) {
				continue
			}
			id, value := d.ChildByFieldName("name"), unwrapParens(d.ChildByFieldName("value"))
			if value == nil || bound {
				return false
			}
			switch value.Kind() {
			case "member_expression", "identifier":
			default:
				return false
			}
			if id.Kind() != "identifier" && !plainPattern(m, id, name) {
				return false
			}
			bound = true
		}
	}
	return bound
}

// plainPattern reports an object pattern that binds name by shorthand, with no default.
func plainPattern(m *sourceModule, pat *sitter.Node, name string) bool {
	if pat.Kind() != "object_pattern" {
		return false
	}
	for i := uint(0); i < pat.NamedChildCount(); i++ {
		c := pat.NamedChild(i)
		if c.Kind() == "shorthand_property_identifier_pattern" && c.Utf8Text(m.src) == name {
			return true
		}
	}
	return false
}

// assignsTarget reports an assignment, compound assignment or update of name.
func assignsTarget(m *sourceModule, x *sitter.Node, name string) bool {
	switch x.Kind() {
	case "assignment_expression", "augmented_assignment_expression":
		left := unwrapParens(x.ChildByFieldName("left"))
		return left != nil && (left.Utf8Text(m.src) == name || patternDeclares(m, left, name))
	case "update_expression":
		arg := x.ChildByFieldName("argument")
		return arg != nil && unwrapParens(arg).Utf8Text(m.src) == name
	}
	return false
}

// assigns reports an assignment, compound assignment or update of name in n,
// at any depth.
func assigns(m *sourceModule, n *sitter.Node, name string) bool {
	if assignsTarget(m, n, name) {
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if assigns(m, n.NamedChild(i), name) {
			return true
		}
	}
	return false
}

// expressionStages are aggregation stages whose values are expressions.
var expressionStages = map[string]bool{"$addFields": true, "$set": true, "$project": true, "$replaceWith": true, "$replaceRoot": true, "$group": true}

var updateMethods = map[string]bool{"updateOne": true, "updateMany": true, "findOneAndUpdate": true, "update": true}

// expressionPositions finds request values that sit, in the call's own literal
// arguments, where MongoDB reads a string that begins with $ as a field path:
// inside $expr, or in an expression stage of an update or aggregation pipeline.
func expressionPositions(m *sourceModule, call *sitter.Node, values []operandValue) []operandFact {
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || args == nil {
		return nil
	}
	method := ""
	if fn.Kind() == "member_expression" {
		method = memberName(m, fn)
	}
	var out []operandFact
	operands := namedArgs(args)
	for ai, arg := range operands {
		pipeline := arg.Kind() == "array" && ((ai == 1 && updateMethods[method]) || (ai == 0 && method == "aggregate"))
		var walk func(x *sitter.Node, keys []string)
		walk = func(x *sitter.Node, keys []string) {
			switch x.Kind() {
			case "arrow_function", "function_expression", "function", "string", "template_string", "number":
				return
			case "pair":
				k := x.ChildByFieldName("key")
				v := x.ChildByFieldName("value")
				if k == nil || v == nil {
					return
				}
				walk(v, append(slices.Clone(keys), strings.Trim(k.Utf8Text(m.src), "'\"")))
				return
			case "identifier", "shorthand_property_identifier", "member_expression":
				text := x.Utf8Text(m.src)
				hit := false
				for _, v := range values {
					if v.conv == "number" || v.conv == "boolean" {
						continue
					}
					// A name bound in the function that holds the call and not
					// rebound below it, or the value's own source at the call.
					named := v.namedAtCall(text) && !(x.Kind() == "identifier" && boundBelow(m, x, text, scopeOf(call)))
					src := v.dep.Source.Span.File == m.file && v.dep.Source.Span.StartByte == int(x.StartByte()) && v.dep.Source.Span.EndByte == int(x.EndByte())
					hit = hit || named || src
				}
				if !hit {
					if x.Kind() == "member_expression" {
						break
					}
					return
				}
				for _, k := range keys {
					if k == "$literal" {
						return
					}
				}
				where := ""
				for _, k := range keys {
					if k == "$expr" {
						where = "inside `$expr` (an aggregation expression)"
						break
					}
				}
				if where == "" && pipeline {
					for _, k := range keys {
						if expressionStages[k] {
							kind := "an update pipeline (the update is an array)"
							if method == "aggregate" {
								kind = "an aggregation pipeline"
							}
							where = "a value of a `" + k + "` stage of " + kind
							break
						}
					}
				}
				if where != "" {
					out = append(out, operandFact{m, x, "`" + text + "` (line " + lineOf(x) + ") is " + where + ": there a string that begins with $ is read as a field path or variable, not as data; only `$literal` keeps it data."})
				}
				return
			}
			for i := uint(0); i < x.NamedChildCount(); i++ {
				walk(x.NamedChild(i), keys)
			}
		}
		walk(arg, nil)
	}
	return out
}

// parsedValueFacts: a value whose last step that decides its type is JSON.parse
// with no reviver can be any JSON value, an object or an array included.
// assignsParse reports an assignment whose value is exactly the parse call.
func assignsParse(t, call analysis.Evidence) bool {
	if t.Kind != "assignment" {
		return false
	}
	_, right, ok := strings.Cut(t.Text, "=")
	return ok && strings.TrimSpace(right) == strings.TrimSpace(call.Text)
}

func (p *operandProof) parsedValueFacts(values []operandValue) []operandFact {
	s := p.s
	var out []operandFact
	for _, v := range values {
		var parsed *analysis.Evidence
		conv := false
		for i, t := range v.dep.Transfers {
			if strings.HasPrefix(strings.TrimSpace(t.Text), "JSON.parse(") {
				parsed, conv = &v.dep.Transfers[i], false
			} else if parsed != nil {
				// Only reads, assignments, returns and choices keep the parsed value
				// as it is; a call, a constructor or an operator may change it.
				conv = conv || !(s.unchanged(t) || assignsParse(t, *parsed))
			}
		}
		if parsed == nil || conv {
			continue
		}
		m := s.modules[parsed.Span.File]
		if m == nil {
			continue
		}
		n := parse.NodeAt(m.tree.RootNode(), parsed.Span.StartByte, parsed.Span.EndByte)
		if n == nil || n.Kind() != "call_expression" {
			continue
		}
		args := n.ChildByFieldName("arguments")
		if args == nil || len(namedArgs(args)) != 1 {
			continue
		}
		read, ok := p.readObservation(v)
		if !ok {
			continue
		}
		out = append(out, operandFact{m, n, "`" + v.label + "` comes from " + codeText(m, n) + " (line " + lineOf(n) + ") and reaches the call without a conversion: " + unchangedSteps + " " + read + " JSON.parse returns any JSON value, an object or an array included."})
	}
	return out
}

// unchangedSteps names the steps unchanged accepts, so a sentence that relies
// on it says exactly what was traced.
const unchangedSteps = "each step traced after it is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields."

// nativeCall reports a call of the named native function (Number,
// JSON.stringify) whose root name is not shadowed at the call.
func nativeCall(m *sourceModule, c *sitter.Node, name string) bool {
	if c == nil || c.Kind() != "call_expression" {
		return false
	}
	fn := c.ChildByFieldName("function")
	if fn == nil || fn.Utf8Text(m.src) != name {
		return false
	}
	root := strings.Split(name, ".")[0]
	if _, imported := m.imports[root]; imported {
		return false
	}
	return !shadowed(c, root, m.src) && !shadowedAnywhere(m, root) && !declaredAtTop(m, root)
}

// declaredAtTop reports a module-level declaration or function of name.
func declaredAtTop(m *sourceModule, name string) bool {
	root := m.tree.RootNode()
	for i := uint(0); i < root.NamedChildCount(); i++ {
		st := root.NamedChild(i)
		if st.Kind() == "export_statement" {
			if d := st.ChildByFieldName("declaration"); d != nil {
				st = d
			}
		}
		switch st.Kind() {
		case "lexical_declaration", "variable_declaration":
			for j := uint(0); j < st.NamedChildCount(); j++ {
				if d := st.NamedChild(j); d.Kind() == "variable_declarator" {
					if id := d.ChildByFieldName("name"); id != nil && id.Utf8Text(m.src) == name {
						return true
					}
				}
			}
		case "function_declaration", "class_declaration":
			if id := st.ChildByFieldName("name"); id != nil && id.Utf8Text(m.src) == name {
				return true
			}
		}
	}
	return false
}
