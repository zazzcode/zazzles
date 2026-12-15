package langjs

import (
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Owner direction, 2026-12-14: recall first. Operand facts only expose a
// possible weakness; none leans toward data_only or Protected. A fact that
// speaks about what is not there says only what the scanner read: the handler
// statements before the call and the statement with the call. It lists calls
// that take the value there, and names what it did not read
// (the function that holds the call, route middleware), so each sentence is
// literally true of the lines it cites.

type operandProof struct {
	s        *moduleSet
	use      *analysis.CandidateUse
	hm       *sourceModule // handler module
	body     *sitter.Node  // handler body
	sm       *sourceModule // module of the database call
	call     *sitter.Node  // the database call
	site     *sitter.Node  // handler statement that reaches the call
	siteCall *sitter.Node  // the handler's call of the function that holds the call
	prior    []*sitter.Node
	located  bool
	chosen   map[string]bool  // values a selection rule chose (valueKey)
	namedIfs map[uintptr]bool // if statements another fact of the record names (node Id)
}

// allowedCall reports the database call and the handler's call of its function.
func (p *operandProof) allowedCall(n *sitter.Node) bool {
	return n.Id() == p.call.Id() || (p.siteCall != nil && n.Id() == p.siteCall.Id())
}

// isHandler reports the handler function itself.
func (p *operandProof) isHandler(fn *sitter.Node) bool {
	b := fn.ChildByFieldName("body")
	return p.body != nil && p.hm == p.sm && b != nil && b.Id() == p.body.Id()
}

// read returns the handler statements the scanner read for an observation:
// those before the call and the statement with it.
func (p *operandProof) read() []*sitter.Node {
	if p.site == nil {
		return nil
	}
	return append(append([]*sitter.Node{}, p.prior...), p.site)
}

// valueRefs tells which syntax in the handler is the value: a whole
// identifier or access path that names it in the handler's own scope.
type valueRefs struct {
	m          *sourceModule
	body       *sitter.Node
	plain      map[string]bool // identifiers bound to the value in the handler scope
	paths      map[string]bool // normalized access paths of the value
	sourceRoot string          // the request object the source starts from (req)
	source     string          // the object the value is read from, or ""
}

func (p *operandProof) refs(v operandValue) *valueRefs {
	r := &valueRefs{m: p.hm, body: p.body, plain: map[string]bool{}, paths: map[string]bool{}}
	paths, source := valuePaths(v)
	for _, n := range paths {
		t := normText(n)
		if plainName.MatchString(t) {
			r.plain[t] = true
		}
		r.paths[t] = true
	}
	r.source = normText(source)
	r.sourceRoot = pathRoot(normText(v.dep.Source.Text))
	return r
}

// strict reports a whole identifier or access path that is the value in the
// handler's own scope, not rebound below it.
func (r *valueRefs) strict(n *sitter.Node) bool {
	n = unwrapParens(n)
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier":
		t := n.Utf8Text(r.m.src)
		return r.plain[t] && !boundBelow(r.m, n, t, r.body)
	case "member_expression", "subscript_expression":
		np := normPath(r.m, n)
		root := rootIdentifier(n)
		return np != "" && r.paths[np] && root != nil && !boundBelow(r.m, root, root.Utf8Text(r.m.src), r.body)
	}
	return false
}

// containsStrict reports the value in n, outside nested functions.
func (r *valueRefs) containsStrict(n *sitter.Node) bool {
	if isFunctionNode(n) {
		return false
	}
	if r.strict(n) {
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if r.containsStrict(n.NamedChild(i)) {
			return true
		}
	}
	return false
}

// takesSource reports the object the value is read from (validate(req.body)).
func (r *valueRefs) takesSource(n *sitter.Node) bool {
	n = unwrapParens(n)
	if r.source == "" || n == nil {
		return false
	}
	return normPath(r.m, n) == r.source
}

// siblingField reports a typeof operand that is another property of the same
// const object pattern that binds the value: a bare identifier that resolves
// to a binding of that pattern, both plain properties of a flat pattern (no
// rest element, computed key, nested pattern or default on either). The
// pattern is a handler statement whose source is a static path or a parsed
// request body (x.json()), possibly with an empty-object default, and no
// earlier handler statement names the source's root object except in a plain
// read of its method. These conditions only decide when the sentence is made
// instead of withheld; they do not prove the two values differ (an alias such
// as res.req.body can join them). The sentence therefore names the sibling and
// says only that typeof is applied to it and not to the value.
func (p *operandProof) siblingField(v operandValue, r *valueRefs, op *sitter.Node) bool {
	m := p.hm
	op = unwrapParens(op)
	if op == nil || op.Kind() != "identifier" {
		return false
	}
	name := op.Utf8Text(m.src)
	if r.plain[name] || boundBelow(m, op, name, p.body) {
		return false
	}
	decl := p.valuePattern(v)
	if decl == nil {
		return false
	}
	d := decl.NamedChild(0)
	pat, src := d.ChildByFieldName("name"), unwrapParens(d.ChildByFieldName("value"))
	plain := map[string]string{} // binding -> property key
	keys := map[string]int{}
	for i := uint(0); i < pat.NamedChildCount(); i++ {
		c := pat.NamedChild(i)
		switch c.Kind() {
		case "shorthand_property_identifier_pattern":
			plain[c.Utf8Text(m.src)] = c.Utf8Text(m.src)
			keys[c.Utf8Text(m.src)]++
		case "pair_pattern":
			k, val := c.ChildByFieldName("key"), c.ChildByFieldName("value")
			if k == nil || val == nil || k.Kind() == "computed_property_name" || val.Kind() != "identifier" {
				return false
			}
			key := strings.Trim(k.Utf8Text(m.src), "'\"")
			plain[val.Utf8Text(m.src)] = key
			keys[key]++
		case "comment":
		case "object_assignment_pattern":
			// A default: that binding is neither the value nor the tested field.
			if l := c.ChildByFieldName("left"); l != nil {
				keys[l.Utf8Text(m.src)]++
			}
		default:
			return false // rest element or anything else
		}
	}
	// Both are plain bindings of different properties, each named once.
	key, ok := plain[name]
	if !ok || keys[key] != 1 {
		return false
	}
	valueBound := false
	for n := range r.plain {
		if vk, ok := plain[n]; ok && vk != key && keys[vk] == 1 {
			valueBound = true
		}
	}
	if !valueBound {
		return false
	}
	// The source: a static path or x.json(), awaited, with an optional {} default.
	if src != nil && src.Kind() == "binary_expression" {
		if right := unwrapParens(src.ChildByFieldName("right")); right != nil && right.Kind() == "object" && right.NamedChildCount() == 0 {
			if op := src.ChildByFieldName("operator"); op != nil && (op.Utf8Text(m.src) == "||" || op.Utf8Text(m.src) == "??") {
				src = unwrapParens(src.ChildByFieldName("left"))
			}
		}
	}
	if src != nil && src.Kind() == "await_expression" && src.NamedChildCount() == 1 {
		src = unwrapParens(src.NamedChild(0))
	}
	if src != nil && src.Kind() == "call_expression" {
		fn, args := src.ChildByFieldName("function"), src.ChildByFieldName("arguments")
		if fn == nil || fn.Kind() != "member_expression" || memberName(m, fn) != "json" || args == nil || args.NamedChildCount() != 0 {
			return false
		}
		src = fn.ChildByFieldName("object")
	}
	root := rootIdentifier(src)
	if src == nil || normPath(m, src) == "" || root == nil {
		return false
	}
	for i := uint(0); i < p.body.NamedChildCount(); i++ {
		st := p.body.NamedChild(i)
		if sameNode(st, decl) {
			return true
		}
		if namesIdentifier(m, st, root.Utf8Text(m.src)) {
			return false
		}
	}
	return false
}

// valuePattern is the const declaration, a statement of the handler body,
// whose object pattern binds the value by a field projection, or nil.
func (p *operandProof) valuePattern(v operandValue) *sitter.Node {
	m := p.hm
	for _, t := range v.dep.Transfers {
		if t.Kind != "field_projection" || t.Span.File != m.file {
			continue
		}
		n := parseNodeAt(m, t.Span.StartByte, t.Span.EndByte)
		for n != nil && n.Kind() != "variable_declarator" && !isFunctionNode(n) {
			n = n.Parent()
		}
		if n == nil || n.Kind() != "variable_declarator" {
			continue
		}
		decl := n.Parent()
		if pat := n.ChildByFieldName("name"); pat == nil || pat.Kind() != "object_pattern" || decl == nil || decl.Kind() != "lexical_declaration" ||
			decl.NamedChildCount() != 1 || !strings.HasPrefix(decl.Utf8Text(m.src), "const") || decl.Parent() == nil || !sameNode(decl.Parent(), p.body) {
			continue
		}
		return decl
	}
	return nil
}

// namesIdentifier reports any identifier named name in n, nested functions
// included, other than the object of a plain read of its method (req.method).
func namesIdentifier(m *sourceModule, n *sitter.Node, name string) bool {
	if (n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier") && n.Utf8Text(m.src) == name {
		return !methodRead(m, n)
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if namesIdentifier(m, n.NamedChild(i), name) {
			return true
		}
	}
	return false
}

// readObservation describes, for a value, what the read lines contain: the
// handler lines from the first statement to the end of the statement with
// the call. ok (selection, unchanged) is false when the read statements
// contain any typeof, at any depth, other than one of a sibling field of the
// value's own const pattern (siblingField) or one in the condition of an if
// statement with no else whose branch contains no return, throw, break or
// continue statement outside nested functions. The sentence itself is checked against every node that
// touches those lines (parameters and neighbours on the same line included);
// when that finds another typeof, text is "" and the caller states the value's
// source without this sentence. A sibling test is named as syntax, never as
// the absence of a test of the value. ref is the module of the fact: a line in
// another file is named with its file. Nested functions are not read for calls.
func (p *operandProof) readObservation(v operandValue, ref *sourceModule) (string, bool) {
	stmts := p.read()
	if len(stmts) == 0 || p.hm == nil {
		return "", false
	}
	m := p.hm
	r := p.refs(v)
	label := v.label
	if len(v.names) > 0 {
		label = v.names[len(v.names)-1]
	} else if paths, _ := valuePaths(v); len(paths) > 0 {
		label = paths[len(paths)-1] // a name of the helper is not the handler's
	}
	own := map[[2]int]bool{}
	for _, d := range p.use.Dependencies {
		for _, t := range d.Transfers {
			own[[2]int{t.Span.StartByte, t.Span.EndByte}] = true
		}
	}
	// Functions the value's own steps pass through were read for those steps.
	entered := map[string]bool{}
	for _, t := range v.dep.Transfers {
		if t.Kind != "parameter_binding" {
			continue
		}
		if tm := p.s.modules[t.Span.File]; tm != nil {
			if n := parseNodeAt(tm, t.Span.StartByte, t.Span.EndByte); n != nil {
				if name := enclosingFunctionName(tm, n); name != "" {
					entered[name] = true
				}
			}
		}
	}
	calleeName := func(fn *sitter.Node) string {
		if fn.Kind() == "member_expression" {
			return memberName(m, fn)
		}
		return fn.Utf8Text(m.src)
	}
	var calls []string
	seen := map[string]bool{}
	// scan applies the typeof rules to the nodes visit reaches.
	scan := func(visit func(func(*sitter.Node))) (blocked bool, exempt []string, siblings []*sitter.Node) {
		visit(func(x *sitter.Node) {
			if blocked || x.Kind() != "unary_expression" || !strings.HasPrefix(x.Utf8Text(m.src), "typeof") || x.NamedChildCount() != 1 {
				return
			}
			if op := x.NamedChild(0); p.siblingField(v, r, op) {
				siblings = append(siblings, unwrapParens(op))
			} else if q := nonStoppingIf(m, x); q != nil {
				exempt = append(exempt, lineOf(q))
			} else {
				blocked = true
			}
		})
		return blocked, exempt, siblings
	}
	first, last := stmts[0], stmts[len(stmts)-1]
	fromRow, toRow := first.StartPosition().Row, last.EndPosition().Row
	inStatements := func(f func(*sitter.Node)) {
		var rec func(*sitter.Node)
		rec = func(x *sitter.Node) {
			f(x)
			for i := uint(0); i < x.NamedChildCount(); i++ {
				rec(x.NamedChild(i))
			}
		}
		for _, st := range stmts {
			rec(st)
		}
	}
	onLines := func(f func(*sitter.Node)) {
		var rec func(*sitter.Node)
		rec = func(x *sitter.Node) {
			if x.EndPosition().Row < fromRow || x.StartPosition().Row > toRow {
				return
			}
			f(x)
			for i := uint(0); i < x.NamedChildCount(); i++ {
				rec(x.NamedChild(i))
			}
		}
		rec(m.tree.RootNode())
	}
	// Selection: a typeof whose operand is spelled as a name or a dot path of
	// the value (in any scope), outside an if exempted above, withholds the
	// fact when the handler itself holds the call. A typeof by another
	// spelling (req.body["name"]), or before a call in another function, is
	// quoted instead and the fact stays: agent-scan-packet (3bd4741e) gave
	// such records a fact, and the quote shows the check itself.
	selBlocked := false
	callInHandler := false
	if fn := operandFunction(p.call); fn != nil {
		callInHandler = p.isHandler(fn) || (p.hm == p.sm && fn.Parent() != nil && fn.Parent().Kind() == "arguments" && sameNode(operandFunction(fn), p.body.Parent()))
	}
	inStatements(func(x *sitter.Node) {
		if selBlocked || x.Kind() != "unary_expression" || !strings.HasPrefix(x.Utf8Text(m.src), "typeof") || x.NamedChildCount() != 1 {
			return
		}
		op := unwrapParens(x.NamedChild(0))
		if op.Kind() == "subscript_expression" {
			return
		}
		if t := normText(op.Utf8Text(m.src)); (r.paths[t] || r.plain[t]) && !selectionExempt(m, x) {
			selBlocked = true
		}
	})
	if selBlocked && callInHandler {
		return "", false
	}
	if selBlocked {
		// The value is type-tested: the fact stays, and the test is quoted.
		return typeofQuotes(m, onLines, ref), true
	}
	blocked, exempt, siblings := scan(onLines)
	if decl := p.valuePattern(v); blocked || (len(siblings) > 0 && (decl == nil || valueBinding(m, decl, r) == "")) {
		// The sentence about typeof cannot be stated: say what is there.
		return typeofQuotes(m, onLines, ref), true
	}
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if isFunctionNode(x) {
			return
		}
		if x.Kind() == "call_expression" || x.Kind() == "new_expression" {
			fn := x.ChildByFieldName("function")
			if fn == nil {
				fn = x.ChildByFieldName("constructor")
			}
			if args := x.ChildByFieldName("arguments"); fn != nil && args != nil {
				takes := false
				for _, a := range namedArgs(args) {
					takes = takes || r.strict(a) || r.takesSource(a)
				}
				if takes && !p.allowedCall(x) && !own[[2]int{int(x.StartByte()), int(x.EndByte())}] && !builtinCall(m, fn) && !nativeConversion(m, x) && !entered[calleeName(fn)] {
					t := codeText(m, x) + " (line " + lineOf(x) + ")"
					if !seen[t] {
						seen[t] = true
						calls = append(calls, t)
					}
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	for _, st := range stmts {
		walk(st)
	}
	text := "The handler statements read, lines " + lineOf(first) + " to " + strconv.Itoa(int(toRow)+1) + inFile(m, ref) +
		" (those before the call and the one with it), "
	if decl := p.valuePattern(v); len(siblings) > 0 && decl != nil && valueBinding(m, decl, r) != "" {
		// Syntax only: which names typeof is applied to. However the values
		// were assigned, the words stay true.
		text += "apply `typeof` to " + siblingWords(m, decl, siblings) + " of the object pattern at line " + lineOf(decl) + " that binds `" + valueBinding(m, decl, r) + "`, and not to `" + label + "`"
	} else {
		text += "contain no `typeof` test of `" + label + "`"
	}
	if lines := slices.Compact(exempt); len(lines) == 1 {
		text += " outside the condition of the if statement at line " + lines[0]
	} else if len(lines) > 1 {
		text += " outside the conditions of the if statements at lines " + strings.Join(lines, ", ")
	}
	text += "."
	if len(calls) > 0 {
		text += " It or its source is passed there to " + capped(calls) + ", which was not read."
	}
	if fn := operandFunction(p.call); fn != nil && !p.isHandler(fn) {
		name := functionName(p.sm, fn)
		if name == "" {
			name = "the function"
		} else {
			name = "`" + name + "`"
		}
		text += " The function that holds the call, " + name + " (line " + lineOf(fn) + inFile(p.sm, ref) + "), is not covered by this statement."
	}
	if p.routeMiddleware() {
		text += " Route middleware and validation that run before the handler are not covered by this statement."
	}
	return text, true
}

// valueBinding is the binding of the const object pattern decl that names
// the value, or "".
func valueBinding(m *sourceModule, decl *sitter.Node, r *valueRefs) string {
	if decl == nil {
		return ""
	}
	pat := decl.NamedChild(0).ChildByFieldName("name")
	for i := uint(0); pat != nil && i < pat.NamedChildCount(); i++ {
		c := pat.NamedChild(i)
		id := c
		if c.Kind() == "pair_pattern" {
			id = c.ChildByFieldName("value")
		}
		if id != nil && (id.Kind() == "shorthand_property_identifier_pattern" || id.Kind() == "identifier") && r.plain[id.Utf8Text(m.src)] {
			return id.Utf8Text(m.src)
		}
	}
	return ""
}

// andList joins items as "a", "a and b" or "a, b and c".
func andList(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// selectionExempt reports a typeof in the condition of an if statement with
// no else whose branch contains no return or throw statement outside nested
// functions and only calls response methods (selection only, as on
// 3bd4741e: a break or continue there leaves a loop, not the request).
func selectionExempt(m *sourceModule, n *sitter.Node) bool {
	for q := n.Parent(); q != nil; q = q.Parent() {
		switch q.Kind() {
		case "if_statement":
			c, cons := q.ChildByFieldName("condition"), q.ChildByFieldName("consequence")
			if c == nil || cons == nil || n.StartByte() < c.StartByte() || n.EndByte() > c.EndByte() {
				return false
			}
			return q.ChildByFieldName("alternative") == nil && !containsKindOutside(cons, catchExitKinds) && onlyAnswerCalls(m, cons)
		case "statement_block", "expression_statement", "lexical_declaration", "variable_declaration":
			return false
		}
		if isFunctionNode(q) {
			return false
		}
	}
	return false
}

// typeofQuotes quotes each typeof the lines contain, by line: "A `typeof`
// test is at line N: `<statement>`." It says nothing about what the test
// covers. At most maxListed lines are quoted; the rest are listed by number.
func typeofQuotes(m *sourceModule, visit func(func(*sitter.Node)), ref *sourceModule) string {
	var out []string
	seen := map[string]bool{}
	var more []string
	visit(func(x *sitter.Node) {
		if x.Kind() != "unary_expression" || !strings.HasPrefix(x.Utf8Text(m.src), "typeof") || x.NamedChildCount() != 1 {
			return
		}
		st := x
		for st.Parent() != nil && !strings.HasSuffix(st.Kind(), "_statement") && st.Kind() != "lexical_declaration" && st.Kind() != "variable_declaration" {
			st = st.Parent()
		}
		line := lineOf(x)
		if seen[line] {
			return
		}
		seen[line] = true
		if len(out) == maxListed {
			more = append(more, line)
			return
		}
		out = append(out, "A `typeof` test is at line "+line+inFile(m, ref)+": "+codeTextNaming(m, st, "typeof")+".")
	})
	if len(more) > 0 {
		out = append(out, "Lines "+strings.Join(more, ", ")+inFile(m, ref)+" also contain a `typeof` test.")
	}
	return strings.Join(out, " ")
}

// inFile is " of `file`" when m is not the module ref of the fact, else "".
func inFile(m, ref *sourceModule) string {
	if m == nil || ref == nil || m == ref {
		return ""
	}
	return " of `" + m.file + "`"
}

// siblingWords names the sibling bindings: "`a`, another property", "`a`,
// bound by another property (`x`)", or "`a` (bound by `x`) and `c`, other
// properties".
func siblingWords(m *sourceModule, decl *sitter.Node, ops []*sitter.Node) string {
	var items, names []string
	renamed := ""
	for _, op := range ops {
		name := op.Utf8Text(m.src)
		if slices.Contains(names, name) {
			continue
		}
		names = append(names, name)
		item := "`" + name + "`"
		if key := patternKey(m, decl, name); key != "" && key != name {
			renamed = key
			item += " (bound by `" + key + "`)"
		}
		items = append(items, item)
	}
	if len(items) == 1 {
		if renamed != "" {
			return "`" + names[0] + "`, bound by another property (`" + renamed + "`)"
		}
		return "`" + names[0] + "`, another property"
	}
	return andList(items) + ", other properties"
}

// patternKey is the property key that the const object pattern decl binds
// name from, or "".
func patternKey(m *sourceModule, decl *sitter.Node, name string) string {
	pat := decl.NamedChild(0).ChildByFieldName("name")
	for i := uint(0); pat != nil && i < pat.NamedChildCount(); i++ {
		c := pat.NamedChild(i)
		switch c.Kind() {
		case "shorthand_property_identifier_pattern":
			if c.Utf8Text(m.src) == name {
				return name
			}
		case "pair_pattern":
			if k, val := c.ChildByFieldName("key"), c.ChildByFieldName("value"); k != nil && val != nil && val.Utf8Text(m.src) == name {
				return strings.Trim(k.Utf8Text(m.src), "'\"")
			}
		}
	}
	return ""
}

// maxListed bounds the checks and calls a sentence lists.
const maxListed = 5

func capped(items []string) string {
	if len(items) <= maxListed {
		return strings.Join(items, "; ")
	}
	return strings.Join(items[:maxListed], "; ") + "; and " + strconv.Itoa(len(items)-maxListed) + " more"
}

// valuePaths returns the expressions that name the value in the handler: its
// local names, its source path with each field projection (req.body.name for
// const { name } = req.body) or the source itself when the value is the whole
// source; and the object the value is read from, when it is a field of it.
func valuePaths(v operandValue) ([]string, string) {
	names := append([]string{}, v.names...)
	source := strings.TrimSpace(v.dep.Source.Text)
	path := source
	field := false
	for _, t := range v.dep.Transfers {
		switch t.Kind {
		case "field_projection":
			field = true
			if plainName.MatchString(t.Text) {
				path += "." + t.Text
				names = append(names, path)
			}
		case "property_read":
			field = true
		}
	}
	if !field {
		return append(names, source), ""
	}
	return names, source
}

// routeMiddleware reports route middleware or validation evidence on the
// record, or a route registration that passes callables before its handler
// (app.post('/x', check, handler)).
func (p *operandProof) routeMiddleware() bool {
	for _, e := range p.use.Context {
		switch e.Kind {
		case "middleware_handler", "middleware_registration", "validation_control", "validation_schema", "validation_middleware", "http_schema", "http_hook":
			return true
		case "route_registration", "registration":
			m := p.s.modules[e.Span.File]
			if m == nil {
				continue
			}
			n := parseNodeAt(m, e.Span.StartByte, e.Span.EndByte)
			for n != nil && n.Kind() != "call_expression" && n.Parent() != nil && n.Kind() != "program" {
				if n.Kind() == "expression_statement" && n.NamedChildCount() == 1 {
					n = n.NamedChild(0)
					break
				}
				n = n.Parent()
			}
			if n == nil || n.Kind() != "call_expression" {
				continue
			}
			args := namedArgs(n.ChildByFieldName("arguments"))
			for i := 0; i+1 < len(args); i++ {
				switch unwrapParens(args[i]).Kind() {
				case "string", "template_string", "array", "object", "number", "regex":
				default:
					return true
				}
			}
		}
	}
	return false
}

// nonStoppingIf returns the if statement in whose condition n is, when it
// has no else and its branch contains no return, throw, break or continue
// statement outside nested functions, or nil (selection only: the sentence
// names the line and says nothing about the branch).
func nonStoppingIf(m *sourceModule, n *sitter.Node) *sitter.Node {
	for q := n.Parent(); q != nil; q = q.Parent() {
		switch q.Kind() {
		case "if_statement":
			c, cons := q.ChildByFieldName("condition"), q.ChildByFieldName("consequence")
			if c == nil || cons == nil || n.StartByte() < c.StartByte() || n.EndByte() > c.EndByte() {
				return nil
			}
			if q.ChildByFieldName("alternative") == nil && !containsKindOutside(cons, exitKinds) {
				return q
			}
			return nil
		case "statement_block", "expression_statement", "lexical_declaration", "variable_declaration":
			return nil
		}
		if isFunctionNode(q) {
			return nil
		}
	}
	return nil
}

// nativeConversion reports a call of a native conversion (String(x),
// Number(x)) whose name is not shadowed: there is nothing to read.
func nativeConversion(m *sourceModule, c *sitter.Node) bool {
	fn := c.ChildByFieldName("function")
	return fn != nil && conversionCallees[fn.Utf8Text(m.src)] && nativeCall(m, c, fn.Utf8Text(m.src))
}

// builtinCall reports a callee of the JavaScript standard library (Object.keys,
// Array.isArray, a regular expression's test): its behaviour is known, so it
// is not listed as unread code.
func builtinCall(m *sourceModule, fn *sitter.Node) bool {
	if fn.Kind() != "member_expression" {
		return false
	}
	obj := unwrapParens(fn.ChildByFieldName("object"))
	if obj == nil {
		return false
	}
	if obj.Kind() == "regex" {
		return true
	}
	switch obj.Utf8Text(m.src) {
	case "Object", "Array", "JSON", "Number", "String", "Math", "Reflect":
		_, imported := m.imports[obj.Utf8Text(m.src)]
		return !imported && !declaredAtTop(m, obj.Utf8Text(m.src))
	}
	return false
}

// methodRead reports an identifier that is the object of a non-computed
// .method read whose value is only used: not an assignment, update or delete
// target, not a callee, and not the object of a further member access.
func methodRead(m *sourceModule, id *sitter.Node) bool {
	mem := id.Parent()
	if mem == nil || mem.Kind() != "member_expression" || !sameNode(mem.ChildByFieldName("object"), id) {
		return false
	}
	if prop := mem.ChildByFieldName("property"); prop == nil || prop.Kind() != "property_identifier" || prop.Utf8Text(m.src) != "method" {
		return false
	}
	q := mem.Parent()
	for q != nil && q.Kind() == "parenthesized_expression" {
		q = q.Parent()
	}
	if q == nil {
		return true
	}
	switch q.Kind() {
	case "member_expression", "subscript_expression", "update_expression":
		return false
	case "call_expression", "new_expression":
		return !sameNode(unwrapParens(q.ChildByFieldName("function")), mem) && !sameNode(unwrapParens(q.ChildByFieldName("constructor")), mem)
	case "assignment_expression", "augmented_assignment_expression":
		return !sameNode(unwrapParens(q.ChildByFieldName("left")), mem)
	case "unary_expression":
		return !strings.HasPrefix(q.Utf8Text(m.src), "delete")
	}
	return true
}

// alsoTests quotes the if statements in the handler lines before the call
// whose condition tests the value: "The handler also tests `x` at line N:
// `<if statement>`." It is a quote: it never says that the check stops the
// request, covers the value or is enough. A reference counts when the value
// (a name or access path in the handler's scope, not rebound below it) is an
// operand of a comparison, in or instanceof, under a negation, a truth test
// of the condition or of a && or || operand, the object of a property or
// method access that is itself tested, or the argument of a call whose
// result is compared, negated or the whole condition (if (save(x))). A
// reference only as an index (cache[x]) or in a call inside a && or ||
// operand (other === 1 && log(x)) does not. An if whose condition holds a
// typeof, or that another fact of the record names, is left out. At most
// maxListed are quoted, then the line numbers.
func (p *operandProof) alsoTests(v operandValue, ref *sourceModule) string {
	m := p.hm
	if m == nil || p.body == nil || len(p.prior) == 0 && p.site == nil {
		return ""
	}
	r := p.refs(v)
	callStart := -1
	if p.sm == m {
		callStart = int(p.call.StartByte())
	}
	var out, more []string
	seen := map[string]bool{}
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if callStart >= 0 && int(x.StartByte()) >= callStart {
			return
		}
		if isFunctionNode(x) {
			return // a return there leaves the nested function, not the handler
		}
		if x.Kind() == "if_statement" && (callStart < 0 || int(x.EndByte()) <= callStart) && !p.namedIfs[x.Id()] && p.unconditionalIf(x) {
			if c := x.ChildByFieldName("condition"); c != nil && !containsTypeof(m, c) {
				if name := testedRef(m, r, unwrapParens(c)); name != "" {
					line := lineOf(x)
					if !seen[line] {
						seen[line] = true
						if len(out) < maxListed {
							out = append(out, "The handler also tests `"+name+"` at line "+line+inFile(m, ref)+": "+codeTextNaming(m, x, name)+".")
						} else {
							more = append(more, line)
						}
					}
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	for _, st := range p.read() {
		walk(st)
	}
	if len(more) > 0 {
		out = append(out, "Lines "+strings.Join(more, ", ")+inFile(m, ref)+" also test it.")
	}
	return strings.Join(out, " ")
}

// unconditionalIf reports an if statement that the handler reaches without
// another condition: between it and the handler body there are only plain
// blocks, loop bodies, labels and try blocks (not an if, else, switch case,
// ternary, catch or finally), and no earlier statement in an enclosing loop
// holds a break or continue statement outside nested functions.
func (p *operandProof) unconditionalIf(n *sitter.Node) bool {
	child := n
	for q := n.Parent(); q != nil && !sameNode(q, p.body); child, q = q, q.Parent() {
		switch q.Kind() {
		case "statement_block", "labeled_statement":
		case "for_statement", "for_in_statement", "while_statement", "do_statement":
			if !sameNode(q.ChildByFieldName("body"), child) {
				return false
			}
			if earlierBreak(n, q) {
				return false
			}
		case "try_statement":
			if !sameNode(q.ChildByFieldName("body"), child) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// earlierBreak reports a break or continue statement, outside nested
// functions, in a statement of loop's body that comes before n.
func earlierBreak(n, loop *sitter.Node) bool {
	jumps := map[string]bool{"break_statement": true, "continue_statement": true}
	for c := n; c != nil && !sameNode(c, loop); c = c.Parent() {
		q := c.Parent()
		if q == nil || q.Kind() != "statement_block" {
			continue
		}
		for i := uint(0); i < q.NamedChildCount(); i++ {
			s := q.NamedChild(i)
			if s.StartByte() >= c.StartByte() {
				break
			}
			if containsKindOutside(s, jumps) {
				return true
			}
		}
	}
	return false
}

// containsTypeof reports a typeof expression in n.
func containsTypeof(m *sourceModule, n *sitter.Node) bool {
	if n.Kind() == "unary_expression" && strings.HasPrefix(n.Utf8Text(m.src), "typeof") {
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if containsTypeof(m, n.NamedChild(i)) {
			return true
		}
	}
	return false
}

// testedRef returns the text of the first reference to the value in cond
// that the condition tests (see alsoTests), or "".
func testedRef(m *sourceModule, r *valueRefs, cond *sitter.Node) string {
	found := ""
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found != "" || isFunctionNode(x) {
			return
		}
		if r.strict(x) {
			if testedIn(m, x, cond, true) {
				found = unwrapParens(x).Utf8Text(m.src)
			}
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(cond)
	return found
}

var comparisonOps = map[string]bool{"===": true, "!==": true, "==": true, "!=": true, "<": true, ">": true, "<=": true, ">=": true, "in": true, "instanceof": true}

// testedIn reports that the condition cond tests the expression e: e is the
// condition, an operand of a comparison, under a negation, a && or ||
// operand (when logical is true), the object of a tested member or index
// read, or the argument of a call that is itself tested without being a
// && or || operand.
func testedIn(m *sourceModule, e, cond *sitter.Node, logical bool) bool {
	for {
		if sameNode(e, cond) {
			return true
		}
		q := e.Parent()
		if q == nil {
			return false
		}
		switch q.Kind() {
		case "parenthesized_expression":
			e = q
			continue
		case "binary_expression":
			op := q.ChildByFieldName("operator")
			if op == nil {
				return false
			}
			switch o := op.Utf8Text(m.src); {
			case comparisonOps[o]:
				return true
			case (o == "&&" || o == "||") && logical:
				e = q
				continue
			}
			return false
		case "unary_expression":
			return strings.HasPrefix(q.Utf8Text(m.src), "!")
		case "member_expression", "subscript_expression":
			if !sameNode(q.ChildByFieldName("object"), e) {
				return false
			}
			e = q
			continue
		case "call_expression":
			// A method call on the value (x.includes(...)): the call is tested.
			if !sameNode(q.ChildByFieldName("function"), e) {
				return false
			}
			e = q
			continue
		case "arguments":
			call := q.Parent()
			if call == nil || call.Kind() != "call_expression" {
				return false
			}
			e, logical = call, false
			continue
		}
		return false
	}
}
