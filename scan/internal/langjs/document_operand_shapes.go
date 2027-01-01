package langjs

import (
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Observations about a request value on its way to a database package
// operation: a request-body value that reaches the call unchanged, and helpers
// or revivers on its way that leave keys or build patterns. Each sentence says
// what the cited lines show; none leans toward data_only (owner direction,
// 2026-12-14: recall first).

// requestBody is a request body source: req.body, or the parsed JSON body of a
// Web Request (await request.json()).
var requestBody = regexp.MustCompile(`^[A-Za-z_$][\w$]*\.(body\b|json\(\)$)`)

func (p *operandProof) valueShapeFacts(values []operandValue) []operandFact {
	var out []operandFact
	if p.hm != nil && p.located {
		out = append(out, p.bodyValueFacts(values)...)
	}
	return append(out, p.helperKeyFacts(values)...)
}

// bodyValueFacts observes a request body value that reaches the call by reads
// and assignments only, when the handler statements read before the call and
// the statement with the call contain no type test of it that returns or throws
// and no conversion of it. It says what was read, not that nothing checks it.
func (p *operandProof) bodyValueFacts(values []operandValue) []operandFact {
	m, site := p.hm, p.site
	if site == nil {
		return nil
	}
	var out []operandFact
	for _, v := range values {
		if !requestBody.MatchString(v.dep.Source.Text) || (len(v.names) == 0 && len(v.callNames) == 0) || v.converted() || !p.movesUnchanged(v.dep) {
			continue
		}
		if p.reassigned(v.names) {
			continue
		}
		read, ok := p.readObservation(v, m)
		if !ok {
			continue
		}
		srcLine := ""
		if sm := p.s.modules[v.dep.Source.Span.File]; sm != nil {
			if src := parseNodeAt(sm, v.dep.Source.Span.StartByte, v.dep.Source.Span.EndByte); src != nil {
				srcLine = " (line " + lineOf(src) + inFile(sm, m) + ")"
			}
		}
		out = append(out, operandFact{m, site, "`" + v.label + "` is read from the request body" + srcLine + ". " + tracedSteps + spaced(p.alsoAssigns(v, m)) + spaced(read) + spaced(p.alsoTests(v, m)) + " " + ruleBodyJSON})
	}
	return out
}

// movesUnchanged reports transfers that keep the value as it is, and that do
// not place it under a comparison operator, $in, $nin or $literal. A read of
// a field of the value itself by a computed key (req.body?.[field], or
// body[k] where body holds the value) is a read: the value is the object
// read from, not the key. A lookup by the value in another object
// (TABLE[value]) is not.
func (p *operandProof) movesUnchanged(dep analysis.Dependency) bool {
	return p.firstChangingStep(dep) == nil
}

// firstChangingStep is the first transfer of dep that does not keep the
// value as it is, or nil.
func (p *operandProof) firstChangingStep(dep analysis.Dependency) *analysis.Evidence {
	carriers := []string{normText(dep.Source.Text)}
	for i, t := range dep.Transfers {
		text := strings.TrimSpace(t.Text)
		if t.Kind == "conditional_value" && p.s.objectChoice(t) {
			continue
		}
		if comparedOperand(text) != "" || strings.HasPrefix(text, "$in:") || strings.HasPrefix(text, "$nin:") || strings.HasPrefix(text, "$literal:") {
			return &dep.Transfers[i]
		}
		if !p.s.unchanged(t) && !p.s.computedReadOf(t, carriers) {
			return &dep.Transfers[i]
		}
		switch t.Kind {
		case "assignment":
			if left, _, ok := strings.Cut(t.Text, "="); ok {
				carriers = append(carriers, normText(strings.TrimSpace(left)))
			}
		case "field_projection", "property_read":
			carriers = append(carriers, normText(t.Text))
		}
	}
	return nil
}

// computedReadOf reports an assignment or read whose value is a computed-key
// read (x[k]) that is the source itself, or whose object is one of carriers
// (the source and the names the value took).
func (s *moduleSet) computedReadOf(t analysis.Evidence, carriers []string) bool {
	if t.Kind != "assignment" && t.Kind != "property_read" && t.Kind != "expression" {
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
	switch n.Kind() {
	case "variable_declarator":
		n = n.ChildByFieldName("value")
	case "assignment_expression":
		n = n.ChildByFieldName("right")
	}
	n = unwrapParens(n)
	if n == nil || n.Kind() != "subscript_expression" {
		return false
	}
	if len(carriers) > 0 && normText(n.Utf8Text(m.src)) == carriers[0] {
		return true // the read is the source itself
	}
	obj := normText(unwrapParens(n.ChildByFieldName("object")).Utf8Text(m.src))
	return slices.Contains(carriers, obj)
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

// unchanged reports a transfer that keeps the value as it is: a field read, an
// assignment or argument binding of the value itself, a default (?? or ||), a
// choice, a return, or a container that holds the value. A call, a constructor,
// a template or another operator may change it.
func (s *moduleSet) unchanged(t analysis.Evidence) bool {
	switch t.Kind {
	case "field_projection", "parameter_binding", "await", "await_request_read", "return_value":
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

func keepsValue(m *sourceModule, n *sitter.Node) bool {
	n = unwrapParens(n)
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier", "member_expression", "object", "array", "pair", "spread_element":
		return true
	case "subscript_expression":
		// C[value] returns what C holds; only a fixed key reads the value.
		idx := unwrapParens(n.ChildByFieldName("index"))
		return idx != nil && (idx.Kind() == "string" || idx.Kind() == "number")
	case "ternary_expression":
		return nullChoice(m, n) // the value or nothing; any other choice may pick another value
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

// reassigned reports a prior statement that assigns one of names again, so the
// value at the call may not be the one read. A try after which the name may
// still hold its earlier value (catchShape: the catch block contains no
// return, throw or write of the name) does not count.
func (p *operandProof) reassigned(names []string) bool {
	for _, st := range p.prior {
		for _, name := range names {
			if !p.assignsValueName(st, name) {
				continue
			}
			if st.Kind() == "try_statement" {
				if catchKeepsValue(p.hm, st, name) {
					continue
				}
			}
			return true
		}
	}
	return false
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
	if n == nil || n.Kind() != "call_expression" || !nativeCall(m, n, analysispacks.JSObject+".fromEntries") {
		return false, false
	}
	a := namedArgs(n.ChildByFieldName("arguments"))
	if len(a) != 1 {
		return false, false
	}
	entries := a[0]
	if recv, cb := methodCall(m, entries, analysispacks.JSMap); recv != nil {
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
	recv, cb := methodCall(m, entries, analysispacks.JSFilter)
	if recv == nil {
		return false, false
	}
	k, _, ok := entryPattern(m, cb)
	if !ok || !keyTest(m, cb.ChildByFieldName("body"), k) {
		return false, false
	}
	src, _ := methodCallStatic(m, recv, analysispacks.JSObject+".entries")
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
		if recv, cb := methodCall(m, n, analysispacks.JSMap); recv != nil && recv.Utf8Text(m.src) == param && cond != nil && isArrayTest(m, cond, param) {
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
	return strings.Join(strings.Fields(unwrapParens(cond).Utf8Text(m.src)), "") == analysispacks.JSArray+".isArray("+param+")"
}

// helperKeyFacts reads the helpers and revivers a value passes through.
func (p *operandProof) helperKeyFacts(values []operandValue) []operandFact {
	s := p.s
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
			var revArg *sitter.Node
			switch t.Kind {
			case "call_argument_dependency":
				if n.Kind() != "call_expression" {
					continue
				}
				fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
				if fn == nil || args == nil {
					continue
				}
				if fn.Utf8Text(m.src) == analysispacks.JSJSON+".parse" && nativeCall(m, n, analysispacks.JSJSON+".parse") {
					if a := namedArgs(args); len(a) == 2 {
						fm, f = s.resolveFunction(m, a[1])
						reviver, revArg = true, a[1]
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
				if constructsRegExp(fm, body) {
					callFile, fnFile := "", ""
					if m != fm {
						callFile, fnFile = " of `"+m.file+"`", " of `"+fm.file+"`"
					}
					out = append(out, operandFact{fm, f, "`JSON.parse` at line " + lineOf(n) + callFile + " is passed " + codeText(m, revArg) + "; the function at line " + lineOf(f) + fnFile + " contains the expression `new RegExp(...)`. " + ruleReviver})
				}
				continue
			}
			if filters, recursive := keyFilter(fm, f); filters {
				if !recursive {
					out = append(out, operandFact{fm, f, name + " (line " + lineOf(f) + ") removes keys that begin with $ only at the level of the object it is given: it does not call itself on the values of the remaining keys, so a nested object keeps its own keys that begin with $."})
				}
			}
		}
	}
	return out
}

func parseNodeAt(m *sourceModule, start, end int) *sitter.Node {
	return parse.NodeAt(m.tree.RootNode(), start, end)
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

// constructsRegExp reports a new RegExp(...) expression in n, as text.
func constructsRegExp(m *sourceModule, n *sitter.Node) bool {
	if n.Kind() == "new_expression" {
		if c := n.ChildByFieldName("constructor"); c != nil && c.Utf8Text(m.src) == analysispacks.JSRegExp {
			return true
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if constructsRegExp(m, n.NamedChild(i)) {
			return true
		}
	}
	return false
}

// assignsValueName reports an assignment, compound assignment or update of
// name in n, at any depth, that writes the handler's own variable: a write
// to a variable of that name bound below the handler body (a nested
// function's parameter or variable, a block or catch binding) is another
// variable and does not count.
func (p *operandProof) assignsValueName(n *sitter.Node, name string) bool {
	if assignsTarget(p.hm, n, name) && !boundBelow(p.hm, n, name, p.body) {
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if p.assignsValueName(n.NamedChild(i), name) {
			return true
		}
	}
	return false
}
