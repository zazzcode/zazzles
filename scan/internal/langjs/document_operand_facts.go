package langjs

import (
	"regexp"
	"slices"
	"sort"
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

// operandValue is one request value that reaches the call: its names in the
// handler and the transfers it passed through.
type operandValue struct {
	dep   analysis.Dependency
	names []string
	label string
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
	values := operandValues(u, hm, sm)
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
	// Facts about positions at the call hold wherever the call is.
	for _, f := range expressionPositions(sm, call, values) {
		add(sm, f.node, f.text)
	}
	for _, f := range textSubstitutions(sm, call, values) {
		add(sm, f.node, f.text)
	}
	var prior []*sitter.Node
	var site *sitter.Node
	located := false
	if hm != nil && body != nil {
		prior, site, located = operandCallSite(hm, body, sm, call, u.Sink.Span)
		if len(prior) > 0 {
			// The sibling fact compares values that move unchanged or through a
			// conversion to a primitive; any other step leaves it unstated.
			allPlain := true
			for _, v := range values {
				for _, t := range v.dep.Transfers {
					allPlain = allPlain && (s.unchanged(t) || primitiveConversion(t))
				}
			}
			for _, f := range checkFacts(hm, prior, values, allPlain) {
				add(hm, f.node, f.text)
			}
		}
	}
	for _, f := range parsedValueFacts(s, values) {
		add(f.m, f.node, f.text)
	}
	// Facts about what a value can be at the call, and about helpers whose
	// effect on keys the syntax shows.
	for _, f := range s.valueShapeFacts(hm, prior, located, sm, call, site, values) {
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

// operandValues lists the request values with the local names they take in the
// handler (a destructured field, an assigned variable) and in the sink module.
func operandValues(u *analysis.CandidateUse, hm, sm *sourceModule) []operandValue {
	var out []operandValue
	for _, d := range u.Dependencies {
		v := operandValue{dep: d, label: d.Source.Text}
		for _, t := range d.Transfers {
			if (hm == nil || t.Span.File != hm.file) && t.Span.File != sm.file {
				continue
			}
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
			if name != "" && (plainName.MatchString(name) || t.Kind == "property_read") {
				v.names = append(v.names, name)
				v.label = name
			}
		}
		out = append(out, v)
	}
	return out
}

func (v operandValue) named(name string) bool {
	for _, n := range v.names {
		if n == name {
			return true
		}
	}
	return false
}

// converted reports a conversion to a primitive after the last JSON.parse on
// the value's way to the call.
func (v operandValue) converted() bool {
	return v.convertedTo() != ""
}

// convertedTo is the primitive type of the last conversion after the last
// JSON.parse on the value's way to the call: string, number, boolean or "".
func (v operandValue) convertedTo() string {
	typ := ""
	for _, t := range v.dep.Transfers {
		text := strings.TrimSpace(t.Text)
		switch {
		case strings.HasPrefix(text, "JSON.parse("):
			typ = ""
		case strings.HasPrefix(text, "Number("), strings.HasPrefix(text, "parseInt("), strings.HasPrefix(text, "parseFloat("):
			typ = "number"
		case strings.HasPrefix(text, "Boolean("):
			typ = "boolean"
		case t.Kind == "string_conversion", bareTemplate.MatchString(text), strings.HasPrefix(text, "String("):
			typ = "string"
		}
	}
	return typ
}

// plain reports a value that reaches the call by reads, assignments and
// expressions only: not through the result of another call, such as a stored
// document a query returned.
func (v operandValue) plain() bool {
	for _, t := range v.dep.Transfers {
		switch t.Kind {
		case "field_projection", "assignment", "expression", "property_read", "parameter_binding", "await", "conditional_value", "string_conversion":
		default:
			return false
		}
	}
	return true
}

// primitiveConversion reports a transfer that converts the value to a string
// or a number: String(x), Number(x), `${x}` and their parts.
func primitiveConversion(t analysis.Evidence) bool {
	text := strings.TrimSpace(t.Text)
	if t.Kind == "string_conversion" || bareTemplate.MatchString(text) || (strings.HasPrefix(text, "${") && strings.HasSuffix(text, "}")) {
		return true
	}
	for _, p := range []string{"String(", "Number(", "parseInt(", "parseFloat("} {
		if strings.HasPrefix(text, p) && strings.HasSuffix(text, ")") {
			return true
		}
	}
	return false
}

// operandCallSite finds the top-level statements of the handler body that run before
// the statement that reaches the call, and that statement. The call is in the
// handler, or the handler calls the function or method that contains it.
// located is false when the statement is not found.
func operandCallSite(hm *sourceModule, body *sitter.Node, sm *sourceModule, call *sitter.Node, sink analysis.Span) ([]*sitter.Node, *sitter.Node, bool) {
	anchor := -1
	stmts := []*sitter.Node{}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		stmts = append(stmts, body.NamedChild(i))
	}
	if sm == hm && uint(sink.StartByte) >= body.StartByte() && uint(sink.EndByte) <= body.EndByte() {
		for i, st := range stmts {
			if st.StartByte() <= uint(sink.StartByte) && st.EndByte() >= uint(sink.EndByte) {
				anchor = i
				break
			}
		}
	} else {
		name := enclosingFunctionName(sm, call)
		if name == "" {
			return nil, nil, false
		}
		for i, st := range stmts {
			if callsName(hm, st, name) {
				anchor = i
				break
			}
		}
	}
	if anchor < 0 {
		return nil, nil, false
	}
	return stmts[:anchor], stmts[anchor], true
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

// callsName reports a call in n whose callee is name or a member named name.
func callsName(m *sourceModule, n *sitter.Node, name string) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		if x.Kind() == "call_expression" {
			if fn := x.ChildByFieldName("function"); fn != nil {
				if (fn.Kind() == "identifier" && fn.Utf8Text(m.src) == name) || (fn.Kind() == "member_expression" && memberName(m, fn) == name) {
					found = true
					return
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return found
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

func quoteNames(names []string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = "`" + n + "`"
	}
	return strings.Join(q, ", ")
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
func checkFacts(m *sourceModule, prior []*sitter.Node, values []operandValue, allPlain bool) []operandFact {
	var out []operandFact
	limited := map[int]string{}
	// checked: values another stopping check tests (an allow-list, a pattern):
	// the sibling fact leaves them out rather than call them unlimited.
	checked := map[int]bool{}
	for si, st := range prior {
		switch st.Kind() {
		case "if_statement":
			test, cons := st.ChildByFieldName("condition"), st.ChildByFieldName("consequence")
			if test == nil || cons == nil {
				continue
			}
			var named []string
			for _, v := range values {
				for _, name := range v.names {
					if len(mentions(m, test, name)) > 0 {
						named = append(named, name)
						break
					}
				}
			}
			if len(named) == 0 {
				continue
			}
			stops := exitsBlock(m, cons)
			if !stops && st.ChildByFieldName("alternative") == nil && answers(m, cons) {
				out = append(out, operandFact{m, st, codeText(m, st) + " (line " + lineOf(st) + ") answers the request but neither returns nor throws: the statements after it, including the call, still run when its test is true."})
				continue
			}
			if !stops {
				continue
			}
			for i, v := range values {
				for _, name := range v.names {
					if typeofGuard(m, test, name) {
						limited[i] = "a `typeof` check that returns (line " + lineOf(st) + ")"
					}
					for _, use := range mentions(m, test, name) {
						if !emptinessTest(m, use, test) {
							checked[i] = true
						}
					}
				}
			}
			// A test of a converted copy (String(x).length) does not limit x.
			for _, v := range values {
				if v.converted() {
					continue
				}
				for _, name := range v.names {
					uses := mentions(m, test, name)
					if len(uses) == 0 {
						continue
					}
					var copyCall *sitter.Node
					all := true
					for _, n := range uses {
						c := conversionCallAround(m, n, test)
						if c == nil {
							all = false
							break
						}
						copyCall = c
					}
					if all && copyCall != nil && !typeofGuard(m, test, name) {
						out = append(out, operandFact{m, test, "The check " + codeText(m, test) + " (line " + lineOf(st) + ") tests " + codeText(m, copyCall) + ", a converted copy, not `" + name + "` itself: it does not limit the type of `" + name + "`, which reaches the call without that conversion."})
					}
				}
			}
		case "try_statement":
			out = append(out, catchFacts(m, st, prior[si+1:], values)...)
		}
	}
	// A value whose type is limited next to one that is not.
	for i, v := range values {
		if _, ok := limited[i]; !ok && v.converted() {
			limited[i] = "a conversion on the way"
		}
	}
	if allPlain && len(limited) > 0 && len(limited) < len(values) {
		var lim, open []string
		how := map[string]bool{}
		for i, v := range values {
			if l, ok := limited[i]; ok {
				lim = append(lim, v.label)
				how[l] = true
			} else if !checked[i] {
				open = append(open, v.label)
			}
		}
		lim, open = uniqueSorted(lim), uniqueSorted(open)
		open = slices.DeleteFunc(open, func(n string) bool { return slices.Contains(lim, n) })
		hows := make([]string, 0, len(how))
		for h := range how {
			hows = append(hows, h)
		}
		sort.Strings(hows)
		if len(open) > 0 && len(lim) > 0 {
			verb := " also reaches the call, and no `typeof` check or conversion before the call limits its type."
			if len(open) > 1 {
				verb = " also reach the call, and no `typeof` check or conversion before the call limits their type."
			}
			out = append(out, operandFact{m, prior[len(prior)-1], "Before the call, the type of " + quoteNames(lim) + " is limited by " + strings.Join(hows, " and ") + ". " + quoteNames(open) + verb})
		}
	}
	return out
}

func uniqueSorted(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

var conversionCallees = map[string]bool{"String": true, "Number": true, "Boolean": true, "parseInt": true, "parseFloat": true, "JSON.stringify": true}

// conversionCallAround is the call of a native conversion inside test whose
// argument list holds n, or nil.
func conversionCallAround(m *sourceModule, n, test *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil && p.Id() != test.Id(); p = p.Parent() {
		if p.Kind() == "arguments" {
			c := p.Parent()
			if c != nil && c.Kind() == "call_expression" {
				if fn := c.ChildByFieldName("function"); fn != nil && conversionCallees[fn.Utf8Text(m.src)] {
					return c
				}
			}
			return nil
		}
	}
	return nil
}

// catchFacts: a try that converts a value in place, with a catch that neither
// stops the request nor replaces the value, lets the raw value through.
func catchFacts(m *sourceModule, st *sitter.Node, later []*sitter.Node, values []operandValue) []operandFact {
	block, handler := st.ChildByFieldName("body"), st.ChildByFieldName("handler")
	if block == nil || handler == nil {
		return nil
	}
	cbody := handler.ChildByFieldName("body")
	if cbody == nil || exitsBlock(m, cbody) {
		return nil
	}
	var out []operandFact
	for _, v := range values {
		for _, name := range v.names {
			if !plainName.MatchString(name) {
				continue
			}
			var conv *sitter.Node
			var walk func(*sitter.Node)
			walk = func(x *sitter.Node) {
				if conv != nil {
					return
				}
				if x.Kind() == "assignment_expression" {
					left, right := x.ChildByFieldName("left"), x.ChildByFieldName("right")
					if left != nil && right != nil && left.Utf8Text(m.src) == name {
						r := unwrapParens(right)
						if r.Kind() == "await_expression" && r.NamedChildCount() == 1 {
							r = r.NamedChild(0)
						}
						if (r.Kind() == "call_expression" || r.Kind() == "new_expression") && len(mentions(m, r, name)) > 0 {
							conv = r
							return
						}
					}
				}
				for i := uint(0); i < x.NamedChildCount(); i++ {
					walk(x.NamedChild(i))
				}
			}
			walk(block)
			if conv == nil || assigns(m, cbody, name) || testedLater(m, later, name) {
				continue
			}
			out = append(out, operandFact{m, st, "If " + codeText(m, conv) + " throws, the catch block (line " + lineOf(handler) + ") neither stops the request nor replaces `" + name + "`: the call can receive the request value unconverted."})
		}
	}
	return out
}

// testedLater reports a stopping check in later statements that tests name
// beyond whether it is empty (instanceof, typeof, a pattern).
func testedLater(m *sourceModule, later []*sitter.Node, name string) bool {
	for _, st := range later {
		for _, test := range stoppingTests(m, st) {
			for _, use := range mentions(m, test, name) {
				if !emptinessTest(m, use, test) {
					return true
				}
			}
		}
	}
	return false
}

func assigns(m *sourceModule, n *sitter.Node, name string) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		if x.Kind() == "assignment_expression" {
			if left := x.ChildByFieldName("left"); left != nil && left.Utf8Text(m.src) == name {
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
					if typ := v.convertedTo(); typ == "number" || typ == "boolean" {
						continue
					}
					hit = hit || v.named(text) || v.dep.Source.Text == text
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
func parsedValueFacts(s *moduleSet, values []operandValue) []operandFact {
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
				conv = conv || !(s.unchanged(t) || assignsCall(t, *parsed))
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
		out = append(out, operandFact{m, n, "`" + v.label + "` comes from " + codeText(m, n) + " (line " + lineOf(n) + ") with no conversion after it: it can be any JSON value, an object or an array included."})
	}
	return out
}

// assignsCall reports an assignment whose value is exactly the given call.
func assignsCall(t, call analysis.Evidence) bool {
	if t.Kind != "assignment" {
		return false
	}
	_, right, ok := strings.Cut(t.Text, "=")
	return ok && strings.TrimSpace(right) == strings.TrimSpace(call.Text)
}

// textSubstitutions reads the template literals in the call's own arguments
// (JavaScript text such as $where, or any other string) for request values that
// enter the text as a number or as JSON. Neither can end a literal or add code.
func textSubstitutions(m *sourceModule, call *sitter.Node, values []operandValue) []operandFact {
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return nil
	}
	isValue := func(n *sitter.Node) bool {
		text := n.Utf8Text(m.src)
		for _, v := range values {
			if v.named(text) || v.dep.Source.Text == text {
				return true
			}
		}
		return false
	}
	native := func(c *sitter.Node, name string) bool {
		return nativeCall(m, c, name)
	}
	var out []operandFact
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function":
			return
		case "template_substitution":
			if x.NamedChildCount() != 1 {
				return
			}
			e := unwrapParens(x.NamedChild(0))
			switch {
			case e.Kind() == "identifier" && isValue(e) && numericConst(m, e):
				out = append(out, operandFact{m, x, "`" + e.Utf8Text(m.src) + "` is a constant set from `Number`, `parseInt` or `parseFloat` and is placed in this text (line " + lineOf(x) + "): the text receives a JavaScript numeric literal, NaN or Infinity, never quotes or operators."})
			case e.Kind() == "call_expression" && (native(e, "Number") || native(e, "parseInt") || native(e, "parseFloat")):
				if a := e.ChildByFieldName("arguments"); a != nil {
					for _, arg := range namedArgs(a) {
						if isValue(arg) {
							out = append(out, operandFact{m, x, codeText(m, e) + " is placed in this text (line " + lineOf(x) + "): the text receives a JavaScript numeric literal, NaN or Infinity, never quotes or operators."})
							break
						}
					}
				}
			case e.Kind() == "call_expression" && native(e, "JSON.stringify") && !insideQuotes(m, x):
				if a := e.ChildByFieldName("arguments"); a != nil && len(namedArgs(a)) == 1 {
					arg := unwrapParens(namedArgs(a)[0])
					if isValue(arg) {
						out = append(out, operandFact{m, x, codeText(m, e) + " is placed in this text (line " + lineOf(x) + "): JSON text is one JavaScript literal value (a string, number, boolean, null, array or object literal) with quotes and backslashes inside strings escaped, so it cannot end the literal or add code."})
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

// insideQuotes reports a template substitution that may sit inside a quoted
// literal of the template's own text: an odd number of ' or " in the text
// before it, or a backslash there, which makes the count unreliable.
func insideQuotes(m *sourceModule, sub *sitter.Node) bool {
	tpl := sub.Parent()
	if tpl == nil || tpl.Kind() != "template_string" {
		return true
	}
	var text strings.Builder
	at := tpl.StartByte() + 1
	for i := uint(0); i < tpl.NamedChildCount(); i++ {
		c := tpl.NamedChild(i)
		if c.Kind() != "template_substitution" {
			continue
		}
		if c.StartByte() >= sub.StartByte() {
			break
		}
		// The code of an earlier substitution is not template text.
		text.Write(m.src[at:c.StartByte()])
		at = c.EndByte()
	}
	text.Write(m.src[at:sub.StartByte()])
	before := text.String()
	return strings.Contains(before, "\\") || strings.Count(before, "'")%2 == 1 || strings.Count(before, "\"")%2 == 1
}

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

// numericConst reports an identifier declared, in the function that contains
// it, by a const whose value is a native Number, parseInt or parseFloat call.
func numericConst(m *sourceModule, id *sitter.Node) bool {
	name := id.Utf8Text(m.src)
	var fn *sitter.Node
	for p := id.Parent(); p != nil && fn == nil; p = p.Parent() {
		switch p.Kind() {
		case "arrow_function", "function_expression", "function", "function_declaration", "method_definition":
			fn = p
		}
	}
	if fn == nil {
		return false
	}
	body := fn.ChildByFieldName("body")
	if body == nil {
		return false
	}
	count, numeric := 0, false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function", "function_declaration":
			if x.Id() != fn.Id() {
				return
			}
		case "variable_declarator":
			if n := x.ChildByFieldName("name"); n != nil && n.Kind() == "identifier" && n.Utf8Text(m.src) == name {
				count++
				decl := x.Parent()
				v := x.ChildByFieldName("value")
				if decl != nil && decl.Kind() == "lexical_declaration" && strings.HasPrefix(decl.Utf8Text(m.src), "const") && v != nil {
					v = unwrapParens(v)
					numeric = nativeCall(m, v, "Number") || nativeCall(m, v, "parseInt") || nativeCall(m, v, "parseFloat")
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(body)
	return count == 1 && numeric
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
