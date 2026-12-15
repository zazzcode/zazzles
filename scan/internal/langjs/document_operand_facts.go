package langjs

import (
	"regexp"
	"unicode/utf8"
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
			// Selected: a branch with no else that answers the request
			// (res.status(400)) and contains no statement that leaves it. The
			// sentence says what the branch contains, then a rule of JavaScript.
			if st.ChildByFieldName("alternative") == nil && !containsKindOutside(cons, exitKinds) && answers(m, cons) {
				label := ""
				for i, v := range values {
					if refs[i].containsStrict(test) && len(v.names) > 0 {
						label = v.names[len(v.names)-1]
						break
					}
				}
				out = append(out, operandFact{m, st, "The `if` statement at line " + lineOf(st) + " tests " + codeTextNaming(m, unwrapParens(test), label) + "; its branch contains no `return`, `throw`, `break` or `continue` statement" + outsideFunctions(containsKind(cons, exitKinds)) + ". " + ruleBranchContinues})
				continue
			}
			if !mayExit(m, cons) || hasFunction(test) {
				continue
			}
			for i, v := range values {
				if copyCall := convertedCopy(m, refs[i], test); copyCall != nil && !v.converted() && len(v.names) > 0 && !assignsAny(m, p.read(), v.names) {
					name := v.names[len(v.names)-1]
					out = append(out, operandFact{m, test, "The check " + codeTextNaming(m, test, name) + " (line " + lineOf(st) + ") tests " + codeText(m, copyCall) + ", a converted copy, not the identifier `" + name + "` itself, and the steps read from `" + name + "` to the call do not apply that conversion to it."})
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

// catchShape reports a try statement whose block writes name and whose catch
// block contains no return or throw statement and no write of name outside
// nested functions, as text. It selects the catch fact and keeps such a try
// from counting as a reassignment of the value. It accepts every try that the
// earlier rule (one assignment by a call, a catch block that is empty or only
// calls response methods) accepted.
func catchShape(m *sourceModule, st *sitter.Node, name string) bool {
	block, handler := st.ChildByFieldName("body"), st.ChildByFieldName("handler")
	if block == nil || handler == nil || !writesNameText(m, block, name) {
		return false
	}
	cbody := handler.ChildByFieldName("body")
	return cbody != nil && !containsKindOutside(cbody, catchExitKinds) && !writesNameOutside(m, cbody, name)
}

var catchExitKinds = map[string]bool{"return_statement": true, "throw_statement": true}

// outsideFunctions qualifies a "contains no" sentence when nested functions
// in the block contain what the sentence names.
func outsideFunctions(nested bool) string {
	if nested {
		return " outside nested functions"
	}
	return ""
}

// catchFacts: a try whose block writes a name of the value, with a catch
// block that contains no return or throw statement and no write of that name.
// The sentence says what the block contains, then a rule of JavaScript;
// nothing about what the name holds.
func (p *operandProof) catchFacts(st *sitter.Node, values []operandValue) []operandFact {
	m := p.hm
	handler := st.ChildByFieldName("handler")
	var out []operandFact
	for _, v := range values {
		for _, name := range v.names {
			if !plainName.MatchString(name) || !catchShape(m, st, name) {
				continue
			}
			cbody := handler.ChildByFieldName("body")
			nested := containsKind(cbody, catchExitKinds) || writesNameText(m, cbody, name)
			out = append(out, operandFact{m, st, "The catch block at line " + lineOf(handler) + " contains no `return` or `throw` statement and no assignment to `" + name + "`" + outsideFunctions(nested) + ". " + ruleCatchContinues})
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
				for _, k := range keys {
					if k == "$expr" {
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
		out = append(out, operandFact{m, n, "`" + v.label + "` comes from " + codeText(m, n) + " (line " + lineOf(n) + ") and reaches the call without a conversion: " + unchangedSteps + spaced(read) + " " + ruleParseAny})
	}
	return out
}

// Rules of JavaScript, JSON and MongoDB that hold in any program. A sentence
// about the cited lines may be followed by one; they are the only sentences
// that are not about the lines (owner rule, 2026-12-15), and
// TestOperandRulesPinned pins this list.
const (
	ruleBodyJSON        = "A field of a JSON request body can hold any JSON value, an object or an array included."
	ruleParseAny        = "JSON.parse returns any JSON value, an object or an array included."
	ruleFieldPath       = "there a string that begins with $ is read as a field path or variable, not as data; only `$literal` keeps it data."
	ruleBranchContinues = "After a branch without such a statement, the statements that follow run as well, unless a call in the branch throws or ends the process."
	ruleCatchContinues  = "After such a block the statements that follow the try statement run as well, unless a call in the block throws or ends the process."
	ruleReviver         = "What a reviver returns replaces the parsed value, and MongoDB matches a regular expression object as a pattern."
)

var operandRules = []string{ruleBodyJSON, ruleParseAny, ruleFieldPath, ruleBranchContinues, ruleCatchContinues, ruleReviver}

// spaced is " "+s, or "" for an empty s.
func spaced(s string) string {
	if s == "" {
		return ""
	}
	return " " + s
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
