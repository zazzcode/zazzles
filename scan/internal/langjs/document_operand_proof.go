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
// statements before the call and the statement with the call. It lists other
// checks and calls of the value it saw there, and names what it did not read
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
	res      string // the handler's response parameter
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

// valueRefs tells which syntax in the handler names a value. strict matches
// only a whole identifier or access path that is the value in the handler's own
// scope; it supports sentences that say a statement tests or passes the value.
// may matches anything that could be the value (another name of the field, a
// copy, a computed access, a callback parameter); it decides where an absence
// sentence would not be literally true, so the scanner withholds it.
type valueRefs struct {
	m          *sourceModule
	body       *sitter.Node
	plain      map[string]bool // identifiers bound to the value in the handler scope
	paths      map[string]bool // normalized access paths of the value
	segs       map[string]bool // field names: last segments of the paths and names
	sourceRoot string          // the request object the source starts from (req)
	source     string          // the object the value is read from, or ""
	aliases    map[string]bool // locals assigned something that may be the value
}

func (p *operandProof) refs(v operandValue, stmts []*sitter.Node) *valueRefs {
	r := &valueRefs{m: p.hm, body: p.body, plain: map[string]bool{}, paths: map[string]bool{}, segs: map[string]bool{}, aliases: map[string]bool{}}
	paths, source := valuePaths(v)
	for _, n := range paths {
		t := normText(n)
		if plainName.MatchString(t) {
			r.plain[t] = true
		}
		r.paths[t] = true
		r.segs[lastSeg(t)] = true
	}
	r.source = normText(source)
	r.sourceRoot = pathRoot(normText(v.dep.Source.Text))
	// Locals assigned something that may be the value, in source order.
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if isFunctionNode(x) {
			return
		}
		switch x.Kind() {
		case "variable_declarator":
			name, value := x.ChildByFieldName("name"), x.ChildByFieldName("value")
			if name != nil && name.Kind() == "identifier" && value != nil && r.containsMay(value) {
				r.aliases[name.Utf8Text(r.m.src)] = true
			}
			if name != nil && name.Kind() == "object_pattern" {
				r.patternAliases(name)
			}
		case "assignment_expression":
			left, right := x.ChildByFieldName("left"), x.ChildByFieldName("right")
			if left != nil && left.Kind() == "identifier" && right != nil && r.containsMay(right) {
				r.aliases[left.Utf8Text(r.m.src)] = true
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	for _, st := range stmts {
		walk(st)
	}
	return r
}

// patternAliases adds the locals an object pattern binds from a key that is a
// field name of the value ({ name: n }), and rest elements.
func (r *valueRefs) patternAliases(pat *sitter.Node) {
	var ids func(*sitter.Node)
	ids = func(x *sitter.Node) {
		if x.Kind() == "identifier" || x.Kind() == "shorthand_property_identifier_pattern" {
			r.aliases[x.Utf8Text(r.m.src)] = true
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			ids(x.NamedChild(i))
		}
	}
	for i := uint(0); i < pat.NamedChildCount(); i++ {
		c := pat.NamedChild(i)
		switch c.Kind() {
		case "pair_pattern":
			if k := c.ChildByFieldName("key"); k != nil && r.segs[strings.Trim(k.Utf8Text(r.m.src), "'\"")] {
				ids(c.ChildByFieldName("value"))
			}
		case "rest_pattern":
			ids(c)
		}
	}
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

// takesSource reports the object the value is read from (validate(req.body)).
func (r *valueRefs) takesSource(n *sitter.Node) bool {
	n = unwrapParens(n)
	if r.source == "" || n == nil {
		return false
	}
	return normPath(r.m, n) == r.source
}

// may reports an expression that could be the value.
func (r *valueRefs) may(n *sitter.Node) bool {
	n = unwrapParens(n)
	if n == nil {
		return false
	}
	if hasNonLiteralSubscript(n) || enclosingParameter(r.m, rootIdentifier(n), r.body) {
		return true
	}
	np := normPath(r.m, n)
	if np == "" {
		// Not an access path (a call, an operator): any part may be the value.
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if r.containsMay(n.NamedChild(i)) {
				return true
			}
		}
		return false
	}
	root := pathRoot(np)
	switch {
	case r.paths[np], r.plain[np], r.aliases[root]:
		return true
	case strings.Contains(np, ".") && r.segs[lastSeg(np)] && root != r.sourceRoot:
		return true // another name of the object the field is read from
	}
	return false
}

// containsMay reports a part of n, outside nested functions, that could be the value.
func (r *valueRefs) containsMay(n *sitter.Node) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found || isFunctionNode(x) {
			return
		}
		switch x.Kind() {
		case "identifier", "member_expression", "subscript_expression":
			if r.may(x) {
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

// readObservation describes, for a value, what the read statements contain.
// ok is false when they contain a typeof test that may be of the value (by any
// name, copy or callback parameter), other than in the condition of an if
// statement whose branch only calls methods of the response: then the sentence would
// not be literally true. Nested functions are not read for checks or calls.
func (p *operandProof) readObservation(v operandValue) (string, bool) {
	stmts := p.read()
	if len(stmts) == 0 || p.hm == nil {
		return "", false
	}
	m := p.hm
	r := p.refs(v, stmts)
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
	blocked := false
	var others, calls, exempt []string
	seen := map[string]bool{}
	note := func(list *[]string, n *sitter.Node) {
		t := codeText(m, n) + " (line " + lineOf(n) + ")"
		if !seen[t] {
			seen[t] = true
			*list = append(*list, t)
		}
	}
	// typeofIn withholds the sentence for a typeof test inside a nested function
	// that may be of the value.
	var typeofIn func(*sitter.Node)
	typeofIn = func(x *sitter.Node) {
		if blocked {
			return
		}
		if x.Kind() == "unary_expression" && strings.HasPrefix(x.Utf8Text(m.src), "typeof") && x.NamedChildCount() == 1 && r.may(x.NamedChild(0)) {
			blocked = true
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			typeofIn(x.NamedChild(i))
		}
	}
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if blocked {
			return
		}
		if isFunctionNode(x) {
			typeofIn(x)
			return
		}
		switch x.Kind() {
		case "unary_expression":
			if strings.HasPrefix(x.Utf8Text(m.src), "typeof") && x.NamedChildCount() == 1 && r.may(x.NamedChild(0)) {
				if q := nonStoppingIf(m, x, p.res); q != nil {
					exempt = append(exempt, lineOf(q))
				} else {
					blocked = true
					return
				}
			}
		case "call_expression", "new_expression":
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
					note(&calls, x)
				}
			}
		case "if_statement":
			test, cons := x.ChildByFieldName("condition"), x.ChildByFieldName("consequence")
			alt := x.ChildByFieldName("alternative")
			if test != nil && cons != nil && (mayExit(m, cons) || (alt != nil && mayExit(m, alt))) {
				var walkTest func(*sitter.Node)
				walkTest = func(y *sitter.Node) {
					if isFunctionNode(y) {
						return
					}
					if r.strict(y) {
						if !emptinessTest(m, y, test) {
							note(&others, test)
						}
						return
					}
					for i := uint(0); i < y.NamedChildCount(); i++ {
						walkTest(y.NamedChild(i))
					}
				}
				walkTest(test)
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	for _, st := range stmts {
		walk(st)
	}
	if blocked {
		return "", false
	}
	first, last := stmts[0], stmts[len(stmts)-1]
	text := "The handler statements read, lines " + lineOf(first) + " to " + strconv.Itoa(int(last.EndPosition().Row)+1) +
		" (those before the call and the one with it), contain no `typeof` test of `" + label + "`"
	if lines := slices.Compact(exempt); len(lines) == 1 {
		text += " outside the condition of the if statement at line " + lines[0] + ", whose branch only calls methods of the response `" + p.res + "`"
	} else if len(lines) > 1 {
		text += " outside the conditions of the if statements at lines " + strings.Join(lines, ", ") + ", whose branches only call methods of the response `" + p.res + "`"
	}
	text += "."
	if len(others) > 0 {
		text += " Other checks there that can stop the request and test it: " + capped(others) + "."
	}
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
		text += " The function that holds the call, " + name + " (line " + lineOf(fn) + "), is not covered by this statement."
	}
	if p.routeMiddleware() {
		text += " Route middleware and validation that run before the handler are not covered by this statement."
	}
	return text, true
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

// nonStoppingIf returns the if statement in whose condition n is, when its
// branch only calls response methods and it has no else, or nil.
func nonStoppingIf(m *sourceModule, n *sitter.Node, res string) *sitter.Node {
	for q := n.Parent(); q != nil; q = q.Parent() {
		switch q.Kind() {
		case "if_statement":
			c, cons := q.ChildByFieldName("condition"), q.ChildByFieldName("consequence")
			if c == nil || cons == nil || n.StartByte() < c.StartByte() || n.EndByte() > c.EndByte() {
				return nil
			}
			if q.ChildByFieldName("alternative") == nil && answerOnly(m, cons, res) {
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
