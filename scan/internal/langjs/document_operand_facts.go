package langjs

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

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
	}
	// Facts about positions at the call hold wherever the call is.
	p.chosen = map[string]bool{}
	for _, f := range expressionPositions(sm, call, values) {
		add(sm, f.node, f.text)
		for _, v := range values {
			for _, name := range append(append([]string{}, v.names...), v.callNames...) {
				if strings.HasPrefix(f.text, "`"+name+"` (line") {
					p.choose(v)
				}
			}
		}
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
	// A value that another fact names, but whose own sentence could not be
	// stated, still gets a true sentence about where it comes from.
	for _, f := range p.provenanceFacts(values, facts) {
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

// codeText quotes n in backticks; a long quote is shortened with an
// ellipsis outside the backticks.
func codeText(m *sourceModule, n *sitter.Node) string {
	return codeTextNaming(m, n, "")
}

// codeTextNaming quotes n like codeText; when it must be shortened, it keeps
// the part around the first whole-word occurrence of name.
func codeTextNaming(m *sourceModule, n *sitter.Node, name string) string {
	t := strings.Join(strings.Fields(n.Utf8Text(m.src)), " ")
	if len(t) <= maxOperandFactCode {
		return "`" + t + "`"
	}
	start := 0
	if name != "" {
		if loc := regexp.MustCompile(`(^|[^\w$.])` + regexp.QuoteMeta(name) + `($|[^\w$])`).FindStringIndex(t); loc != nil && loc[1] > maxOperandFactCode {
			start = loc[0] - maxOperandFactCode/2
			if start < 0 {
				start = 0
			}
		}
	}
	end := start + maxOperandFactCode
	if end > len(t) {
		end = len(t)
	}
	for start > 0 && !utf8.RuneStart(t[start]) {
		start++
	}
	for end < len(t) && !utf8.RuneStart(t[end]) {
		end--
	}
	out := "`" + t[start:end] + "`"
	if start > 0 {
		out = "…" + out
	}
	if end < len(t) {
		out += "…"
	}
	return out
}

func lineOf(n *sitter.Node) string {
	return strconv.Itoa(int(n.StartPosition().Row) + 1)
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
	for _, st := range prior {
		switch st.Kind() {
		case "if_statement":
			test, cons := st.ChildByFieldName("condition"), st.ChildByFieldName("consequence")
			if test == nil || cons == nil {
				continue
			}
			var refs []*valueRefs
			named := false
			for _, v := range values {
				r := p.refs(v)
				refs = append(refs, r)
				named = named || r.containsStrict(test)
			}
			if !named {
				continue
			}
			// A branch with no else that does not end in a return or throw and
			// only calls response methods chooses the values its test names
			// (selection only, as on 3bd4741e).
			answerOnlyBranch := st.ChildByFieldName("alternative") == nil && onlyAnswerCalls(m, cons)
			if answerOnlyBranch && !exitsBlock(m, cons) {
				for i, v := range values {
					if refs[i].containsStrict(test) {
						p.choose(v)
					}
				}
			}
			// Selected: such a branch that answers the request (res.status(400))
			// and contains no statement that leaves it. The sentence says what
			// the branch contains, then a rule of JavaScript.
			if answerOnlyBranch && !containsKindOutside(cons, exitKinds) && answers(m, cons) {
				label := ""
				for i, v := range values {
					if refs[i].containsStrict(test) && label == "" && len(v.names) > 0 {
						label = v.names[len(v.names)-1]
					}
				}
				p.nameIf(st)
				out = append(out, operandFact{m, st, "The `if` statement at line " + lineOf(st) + " tests " + codeTextNaming(m, unwrapParens(test), label) + "; its branch contains no `return`, `throw`, `break` or `continue` statement" + outsideFunctions(inFunctions(cons, func(f *sitter.Node) bool { return containsKind(f, exitKinds) })) + ". " + ruleBranchContinues})
				continue
			}
			if !mayExit(m, cons) || hasFunction(test) {
				continue
			}
			for i, v := range values {
				if copyCall := convertedCopy(m, refs[i], test); copyCall != nil && !v.converted() && len(v.names) > 0 {
					p.choose(v)
					if assignsAny(m, p.read(), v.names) {
						continue // the value's own provenance sentence stands in
					}
					// Name what is inside the conversion; speak of the traced
					// steps only when it is the value's own name.
					inner := copyCall
					if args := namedArgs(copyCall.ChildByFieldName("arguments")); len(args) > 0 {
						inner = unwrapParens(args[0])
					}
					innerText := inner.Utf8Text(m.src)
					text := "The check " + codeTextNaming(m, test, innerText) + " (line " + lineOf(st) + ") tests " + codeText(m, copyCall) + ", not `" + innerText + "` itself."
					if inner.Kind() == "identifier" && slices.Contains(v.names, innerText) && p.movesUnchanged(v.dep) {
						text += " The steps the scanner traced from `" + innerText + "` to the call contain no conversion."
					}
					p.nameIf(st)
					out = append(out, operandFact{m, test, text})
				}
			}
		case "try_statement":
			out = append(out, p.catchFacts(st, values)...)
		}
	}
	return out
}

// convertedCopy returns the native conversion call of the value in test when
// the test has no identifier outside native conversion calls (so it reads
// nothing but converted copies), or nil.
func convertedCopy(m *sourceModule, r *valueRefs, test *sitter.Node) *sitter.Node {
	var copyCall *sitter.Node
	other := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if other {
			return
		}
		if x.Kind() == "call_expression" && nativeConversion(m, x) {
			if r.containsStrict(x.ChildByFieldName("arguments")) {
				copyCall = x
			}
			return
		}
		if x.Kind() == "identifier" {
			other = true
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(test)
	if other {
		return nil
	}
	return copyCall
}

// assignsAny reports an assignment of one of names in the statements.
func assignsAny(m *sourceModule, stmts []*sitter.Node, names []string) bool {
	for _, st := range stmts {
		for _, name := range names {
			if assigns(m, st, name) {
				return true
			}
		}
	}
	return false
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

// onlyAnswerCalls reports a branch whose every call is a response method by
// name (res.status(400).json(...)); selection only.
func onlyAnswerCalls(m *sourceModule, n *sitter.Node) bool {
	ok := true
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if !ok {
			return
		}
		if x.Kind() == "call_expression" || x.Kind() == "new_expression" {
			fn := x.ChildByFieldName("function")
			if fn == nil || fn.Kind() != "member_expression" || !answerMethods[memberName(m, fn)] {
				ok = false
				return
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return ok
}

// catchShape reports a try statement whose block writes name and whose catch
// block, outside nested functions, contains no write of name and either no
// return or throw statement or each one only inside the consequence of an if
// statement with no else (catchExitIfs). It selects the catch fact.
func catchShape(m *sourceModule, st *sitter.Node, name string) bool {
	block, handler := st.ChildByFieldName("body"), st.ChildByFieldName("handler")
	if block == nil || handler == nil || !writesNameText(m, block, name) {
		return false
	}
	cbody := handler.ChildByFieldName("body")
	if cbody == nil || writesNameOutside(m, cbody, name) {
		return false
	}
	_, _, ok := catchExitIfs(cbody)
	return ok
}

// catchKeepsValue reports a try statement that does not count as a
// reassignment of name for the body-value fact (selection only): the catch
// shape above, or a catch block that does not end in a return or throw and
// does not assign name, with no finally block.
func catchKeepsValue(m *sourceModule, st *sitter.Node, name string) bool {
	if catchShape(m, st, name) {
		return true
	}
	h := st.ChildByFieldName("handler")
	return h != nil && h.ChildByFieldName("body") != nil && !exitsBlock(m, h.ChildByFieldName("body")) && !assigns(m, h, name) && st.ChildByFieldName("finalizer") == nil
}

var catchExitKinds = map[string]bool{"return_statement": true, "throw_statement": true}

// catchExitIfs finds the return and throw statements of cbody outside nested
// functions. ok is false when one is not inside the consequence of an if
// statement of cbody, or when the nearest such if has an else. ifs are those
// if statements in order; kinds are the exit statements found.
func catchExitIfs(cbody *sitter.Node) (ifs []*sitter.Node, kinds map[string]bool, ok bool) {
	kinds = map[string]bool{}
	ok = true
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if !ok || isFunctionNode(x) {
			return
		}
		if catchExitKinds[x.Kind()] {
			kinds[x.Kind()] = true
			var q *sitter.Node
			for a := x.Parent(); a != nil && !sameNode(a, cbody); a = a.Parent() {
				if a.Kind() == "if_statement" {
					q = a
					break
				}
			}
			cons := (*sitter.Node)(nil)
			if q != nil {
				cons = q.ChildByFieldName("consequence")
			}
			if q == nil || q.ChildByFieldName("alternative") != nil || cons == nil || x.StartByte() < cons.StartByte() || x.EndByte() > cons.EndByte() {
				ok = false
				return
			}
			if !slices.ContainsFunc(ifs, func(n *sitter.Node) bool { return sameNode(n, q) }) {
				ifs = append(ifs, q)
			}
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(cbody)
	return ifs, kinds, ok
}

// outsideFunctions qualifies a "contains no" sentence when nested functions
// in the block contain what the sentence names.
func outsideFunctions(nested bool) string {
	if nested {
		return " outside nested functions"
	}
	return ""
}

// catchFacts: a try whose block writes a name of the value, with a catch
// block of the catch shape. The sentence says what the block contains, then
// a rule of JavaScript; nothing about what the name holds.
func (p *operandProof) catchFacts(st *sitter.Node, values []operandValue) []operandFact {
	m := p.hm
	handler := st.ChildByFieldName("handler")
	var out []operandFact
	for _, v := range values {
		for _, name := range v.names {
			if !plainName.MatchString(name) || !catchShape(m, st, name) {
				continue
			}
			p.choose(v)
			if f := st.ChildByFieldName("finalizer"); f != nil && containsKindOutside(f, catchExitKinds) {
				continue // a finally block that returns or throws: the source sentence stands in
			}
			cbody := handler.ChildByFieldName("body")
			nested := inFunctions(cbody, func(f *sitter.Node) bool { return containsKind(f, catchExitKinds) || writesNameText(m, f, name) })
			ifs, kinds, _ := catchExitIfs(cbody)
			if len(ifs) == 0 {
				out = append(out, operandFact{m, st, "The catch block at line " + lineOf(handler) + " contains no `return` or `throw` statement and no assignment to `" + name + "`" + outsideFunctions(nested) + ". " + ruleCatchContinues})
				continue
			}
			exit := "a `return`"
			switch {
			case kinds["return_statement"] && kinds["throw_statement"]:
				exit = "a `return` or `throw`"
			case kinds["throw_statement"]:
				exit = "a `throw`"
			}
			var lines, tests []string
			for _, q := range ifs {
				p.nameIf(q)
				lines = append(lines, lineOf(q))
				tests = append(tests, codeTextNaming(m, unwrapParens(q.ChildByFieldName("condition")), name))
			}
			where, rule := "the `if` statement at line "+lines[0]+", which tests "+tests[0], ruleCatchWhenFalse
			if len(ifs) > 1 {
				where, rule = "the `if` statements at lines "+andList(lines)+", which test "+andList(tests)+" in that order", ruleCatchWhenAllFalse
			}
			text := "The catch block at line " + lineOf(handler) + " contains " + exit + " only inside " + where + ", and no assignment to `" + name + "`. " + rule
			if nested {
				text = "Outside nested functions, the catch block at line " + lineOf(handler) + " contains " + exit + " only inside " + where + ", and no assignment to `" + name + "`. " + rule
			}
			out = append(out, operandFact{m, st, text})
		}
	}
	return out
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
		// A stage is the top-level key of an element of a pipeline array: the
		// call's own pipeline argument, a $lookup or $unionWith pipeline, or a
		// $facet output field. stage is the stage the walk is under, or "".
		// pipe marks a pipeline array, elem an element of one, facet the
		// object of a $facet stage.
		var walk func(x *sitter.Node, keys []string, stage string, pipe, elem, facet bool)
		walk = func(x *sitter.Node, keys []string, stage string, pipe, elem, facet bool) {
			switch x.Kind() {
			case "arrow_function", "function_expression", "function", "string", "template_string", "number":
				return
			case "array":
				for i := uint(0); i < x.NamedChildCount(); i++ {
					walk(x.NamedChild(i), keys, stage, false, pipe, false)
				}
				return
			case "object":
				for i := uint(0); i < x.NamedChildCount(); i++ {
					c := x.NamedChild(i)
					if c.Kind() != "pair" {
						walk(c, keys, stage, false, false, false)
						continue
					}
					k, v := c.ChildByFieldName("key"), c.ChildByFieldName("value")
					if k == nil || v == nil {
						continue
					}
					key := strings.Trim(k.Utf8Text(m.src), "'\"")
					next := stage
					if elem {
						next = key
					}
					nextPipe := facet || (key == "pipeline" && !elem && (stage == "$lookup" || stage == "$unionWith") && len(keys) > 0 && keys[len(keys)-1] == stage)
					walk(v, append(slices.Clone(keys), key), next, nextPipe, false, elem && key == "$facet")
				}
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
				// $expr is an aggregation expression only in the filter or the
				// pipeline, the call's first argument; not in options.
				for _, k := range keys {
					if k == "$expr" && ai == 0 {
						where = "inside `$expr` (an aggregation expression)"
						break
					}
				}
				// Only a stage is named; a value deeper under a stage whose
				// values are not expressions gets no sentence.
				if where == "" && expressionStages[stage] {
					kind := "an update pipeline (the update is an array)"
					if method == "aggregate" {
						kind = "an aggregation pipeline"
					}
					where = "a value of a `" + stage + "` stage of " + kind
				}
				if where != "" {
					out = append(out, operandFact{m, x, "`" + text + "` (line " + lineOf(x) + ") is " + where + ": " + ruleFieldPath})
				}
				return
			}
			for i := uint(0); i < x.NamedChildCount(); i++ {
				walk(x.NamedChild(i), keys, stage, false, false, false)
			}
		}
		walk(arg, nil, "", pipeline, false, false)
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
		read, ok := p.readObservation(v, m)
		if !ok {
			continue
		}
		out = append(out, operandFact{m, n, "`" + v.label + "` comes from " + codeText(m, n) + " (line " + lineOf(n) + "). " + tracedSteps + spaced(p.alsoAssigns(v, m)) + spaced(read) + spaced(p.alsoTests(v, m)) + " " + ruleParseAny})
	}
	return out
}

// namedChangingStep is the first step of dep the scanner does not count as
// unchanged, skipping an argument list (the value passed as an argument), or
// nil.
func (p *operandProof) namedChangingStep(dep analysis.Dependency) *analysis.Evidence {
	for {
		t := p.firstChangingStep(dep)
		if t == nil {
			return nil
		}
		tm := p.s.modules[t.Span.File]
		if tm == nil {
			return t
		}
		if n := parseNodeAt(tm, t.Span.StartByte, t.Span.EndByte); n == nil || n.Kind() != "arguments" {
			return t
		}
		rest := dep
		for i := range dep.Transfers {
			if &dep.Transfers[i] == t {
				rest.Transfers = dep.Transfers[i+1:]
			}
		}
		dep = rest
	}
}

// alsoAssigns says which other lines of the handler body assign a name of
// the value: "Line M also assigns `x`: `<statement>`." Every assignment,
// compound assignment, update, var declaration and for-in/of target outside
// the traced steps counts, nested and hoisted functions included; at most
// maxListed are quoted, then the line numbers. It says nothing about which
// path runs.
func (p *operandProof) alsoAssigns(v operandValue, ref *sourceModule) string {
	m := p.hm
	if m == nil || p.body == nil {
		return ""
	}
	traced := func(n *sitter.Node) bool {
		for _, t := range v.dep.Transfers {
			if t.Span.File != m.file {
				continue
			}
			if (t.Span.StartByte >= int(n.StartByte()) && t.Span.EndByte <= int(n.EndByte())) || (int(n.StartByte()) >= t.Span.StartByte && int(n.EndByte()) <= t.Span.EndByte) {
				return true
			}
		}
		return false
	}
	var out, more []string
	seen := map[string]bool{}
	for _, name := range v.names {
		if !plainName.MatchString(name) {
			continue
		}
		var walk func(*sitter.Node)
		walk = func(x *sitter.Node) {
			hit := false
			switch x.Kind() {
			case "assignment_expression", "augmented_assignment_expression", "update_expression":
				hit = assignsTarget(m, x, name)
			case "for_in_statement":
				k := x.ChildByFieldName("kind")
				hit = (k == nil || k.Utf8Text(m.src) == "var") && patternDeclares(m, unwrapParens(x.ChildByFieldName("left")), name)
			case "variable_declarator":
				d := x.Parent()
				hit = d != nil && d.Kind() == "variable_declaration" && patternDeclares(m, x.ChildByFieldName("name"), name)
			}
			// A variable of that name bound below the handler body (a nested
			// function's parameter or variable, a block or catch binding) is
			// another variable. A var declaration binds the variable of the
			// function it is in: it is another variable inside a nested
			// function.
			if hit {
				if x.Kind() == "variable_declarator" || (x.Kind() == "for_in_statement" && x.ChildByFieldName("kind") != nil) {
					hit = !functionBetween(x, p.body)
				} else {
					hit = !boundBelow(m, x, name, p.body)
				}
			}
			if hit && !traced(x) {
				line := lineOf(x)
				if key := name + "@" + line; !seen[key] {
					seen[key] = true
					if len(out) < maxListed {
						out = append(out, "Line "+line+inFile(m, ref)+" also assigns `"+name+"`: "+codeTextNaming(m, statementOf(x), name)+".")
					} else {
						more = append(more, line)
					}
				}
			}
			for i := uint(0); i < x.NamedChildCount(); i++ {
				walk(x.NamedChild(i))
			}
		}
		walk(p.body)
	}
	// A write to the source path, or to a prefix of it, before the value is
	// read from it (req.body.email = …; const { email } = req.body).
	if v.dep.Source.Span.File == m.file {
		src := normText(strings.TrimSpace(v.dep.Source.Text))
		paths := []string{src}
		for _, t := range v.dep.Transfers {
			if t.Kind == "field_projection" && plainName.MatchString(t.Text) {
				paths = append(paths, paths[len(paths)-1]+"."+t.Text)
			}
		}
		var walk func(*sitter.Node)
		walk = func(x *sitter.Node) {
			if int(x.StartByte()) >= v.dep.Source.Span.StartByte {
				return
			}
			var left *sitter.Node
			switch x.Kind() {
			case "assignment_expression", "augmented_assignment_expression":
				left = unwrapParens(x.ChildByFieldName("left"))
			case "update_expression":
				left = unwrapParens(x.ChildByFieldName("argument"))
			}
			if left != nil && (left.Kind() == "member_expression" || left.Kind() == "subscript_expression") && !traced(x) {
				lp := normPath(m, left)
				root := rootIdentifier(left)
				hit := false
				for _, path := range paths {
					hit = hit || (lp != "" && (lp == path || strings.HasPrefix(path, lp+".")))
				}
				if hit && root != nil && !boundBelow(m, root, root.Utf8Text(m.src), p.body) {
					line := lineOf(x)
					if key := lp + "@" + line; !seen[key] {
						seen[key] = true
						if len(out) < maxListed {
							out = append(out, "Line "+line+inFile(m, ref)+" also assigns `"+left.Utf8Text(m.src)+"`: "+codeTextNaming(m, statementOf(x), root.Utf8Text(m.src))+".")
						} else {
							more = append(more, line)
						}
					}
				}
			}
			for i := uint(0); i < x.NamedChildCount(); i++ {
				walk(x.NamedChild(i))
			}
		}
		walk(p.body)
	}
	if len(more) > 0 {
		out = append(out, "Lines "+strings.Join(more, ", ")+inFile(m, ref)+" also contain such an assignment.")
	}
	return strings.Join(out, " ")
}

// functionBetween reports a function node between n and stop.
func functionBetween(n, stop *sitter.Node) bool {
	for q := n.Parent(); q != nil && !sameNode(q, stop); q = q.Parent() {
		if isFunctionNode(q) {
			return true
		}
	}
	return false
}

// requestOrigin names where a request source comes from, or "".
func requestOrigin(source string) string {
	switch {
	case requestBody.MatchString(source):
		return "the request body"
	case requestQuery.MatchString(source):
		return "the request query"
	case requestParams.MatchString(source):
		return "the route parameters"
	}
	return ""
}

var (
	requestQuery  = regexp.MustCompile(`^[A-Za-z_$][\w$]*\.query\b`)
	requestParams = regexp.MustCompile(`^[A-Za-z_$][\w$]*\.params\b`)
)

// valueKey identifies a value of the record.
func valueKey(v operandValue) string {
	return v.dep.Source.Span.File + ":" + strconv.Itoa(v.dep.Source.Span.StartByte) + ":" + v.label + ":" + strconv.Itoa(len(v.dep.Transfers))
}

// nameIf records an if statement that a fact of the record names.
func (p *operandProof) nameIf(st *sitter.Node) {
	if p.namedIfs == nil {
		p.namedIfs = map[uintptr]bool{}
	}
	p.namedIfs[st.Id()] = true
}

// choose records that a selection rule (a check, catch, converted-copy or
// position fact) chose the value.
func (p *operandProof) choose(v operandValue) {
	if p.chosen != nil {
		p.chosen[valueKey(v)] = true
	}
}

// inFunctions reports a function nested in n for which f is true.
func inFunctions(n *sitter.Node, f func(*sitter.Node) bool) bool {
	if n == nil {
		return false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		if isFunctionNode(c) {
			if f(c) {
				return true
			}
			continue
		}
		if inFunctions(c, f) {
			return true
		}
	}
	return false
}

// parseTransfer is the last JSON.parse transfer of dep, or nil.
func parseTransfer(dep analysis.Dependency) *analysis.Evidence {
	var parsed *analysis.Evidence
	for i, t := range dep.Transfers {
		if strings.HasPrefix(strings.TrimSpace(t.Text), "JSON.parse(") {
			parsed = &dep.Transfers[i]
		}
	}
	return parsed
}

// statementOf is the innermost statement or declaration that holds n.
func statementOf(n *sitter.Node) *sitter.Node {
	st := n
	for st.Parent() != nil && !strings.HasSuffix(st.Kind(), "_statement") && st.Kind() != "lexical_declaration" && st.Kind() != "variable_declaration" {
		st = st.Parent()
	}
	return st
}

// provenanceFacts gives a value of known origin (request body, query, route
// parameters, or JSON.parse) a sentence on where it comes from when another
// fact of the record names it and its own value sentence was not stated
// (gate: a selection rule already chose the value). It says only what was
// traced: the statement with the source, and the first traced step that is
// not a read or an assignment of the value itself, or a later assignment of
// its name. It never says the value reaches the call without a conversion.
func (p *operandProof) provenanceFacts(values []operandValue, facts []analysis.Evidence) []operandFact {
	var out []operandFact
	done := map[string]bool{}
	for _, v := range values {
		if len(v.names) == 0 {
			continue
		}
		own := false
		for _, f := range facts {
			own = own || strings.HasPrefix(f.ModelText, "`"+v.label+"` is read from the request body") || strings.HasPrefix(f.ModelText, "`"+v.label+"` comes from")
		}
		if own || !p.chosen[valueKey(v)] {
			continue
		}
		sm := p.s.modules[v.dep.Source.Span.File]
		if sm == nil {
			continue
		}
		src := parseNodeAt(sm, v.dep.Source.Span.StartByte, v.dep.Source.Span.EndByte)
		if src == nil {
			continue
		}
		steps := v.dep
		if parsed := parseTransfer(v.dep); parsed != nil {
			for i := range v.dep.Transfers {
				if &v.dep.Transfers[i] == parsed {
					steps.Source, steps.Transfers = *parsed, v.dep.Transfers[i+1:]
				}
			}
		}
		step := p.namedChangingStep(steps)
		var text string
		if origin := requestOrigin(strings.TrimSpace(v.dep.Source.Text)); origin != "" {
			if p.firstChangingStep(v.dep) == nil {
				text = "`" + v.label + "` is read from " + origin + " at line " + lineOf(src) + ": " + codeTextNaming(sm, statementOf(src), v.names[0]) + "."
			} else {
				text = "`" + v.label + "` is traced back to " + origin + ", read at line " + lineOf(src) + ": " + codeTextNaming(sm, statementOf(src), v.names[0]) + "."
			}
		} else if parsed := parseTransfer(v.dep); parsed != nil {
			pm := p.s.modules[parsed.Span.File]
			if pm == nil {
				continue
			}
			pn := parseNodeAt(pm, parsed.Span.StartByte, parsed.Span.EndByte)
			if pn == nil {
				continue
			}
			sm, src = pm, pn
			verb := "comes from "
			if p.firstChangingStep(steps) != nil {
				verb = "is traced back to "
			}
			text = "`" + v.label + "` " + verb + codeText(pm, pn) + " at line " + lineOf(pn) + ": " + codeTextNaming(pm, statementOf(pn), "JSON.parse") + "."
		} else {
			continue
		}
		if step != nil {
			if tm := p.s.modules[step.Span.File]; tm != nil {
				if n := parseNodeAt(tm, step.Span.StartByte, step.Span.EndByte); n != nil {
					text += " A step the scanner does not count as unchanged is at line " + lineOf(n) + inFile(tm, sm) + ": " + codeText(tm, n) + "."
				}
			}
		}
		text += spaced(p.alsoAssigns(v, sm))
		if done[v.label] {
			continue // one fallback per value
		}
		done[v.label] = true
		out = append(out, operandFact{sm, src, text})
	}
	return out
}

// Rules of JavaScript, JSON and MongoDB that hold in any program. A sentence
// about the cited lines may be followed by one; they are the only sentences
// that are not about the lines (owner rule, 2026-12-15), and
// TestOperandRulesPinned pins this list.
const (
	ruleBodyJSON          = "A field of a JSON request body can hold any JSON value, an object or an array included."
	ruleParseAny          = "JSON.parse returns any JSON value, an object or an array included."
	ruleFieldPath         = "there a string that begins with $ is read as a field path or variable, not as data; only `$literal` keeps it data."
	ruleBranchContinues   = "When the branch runs to its end, the statements after the `if` statement run next."
	ruleCatchContinues    = "When the block and any `finally` block run to their end, the statements after the try statement run next."
	ruleReviver           = "What a reviver returns replaces the parsed value, and MongoDB matches a regular expression object in a query filter as a pattern."
	ruleCatchWhenFalse    = "When that condition is false and the block and any `finally` block run to their end, the statements after the try statement run next."
	ruleCatchWhenAllFalse = "When those conditions are false and the block and any `finally` block run to their end, the statements after the try statement run next."
)

var operandRules = []string{ruleBodyJSON, ruleParseAny, ruleFieldPath, ruleBranchContinues, ruleCatchContinues, ruleReviver, ruleCatchWhenFalse, ruleCatchWhenAllFalse}

// spaced is " "+s, or "" for an empty s.
func spaced(s string) string {
	if s == "" {
		return ""
	}
	return " " + s
}

// tracedSteps says what the scanner traced from the source to the call, never
// what every run of the program does.
const tracedSteps = "The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields."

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
