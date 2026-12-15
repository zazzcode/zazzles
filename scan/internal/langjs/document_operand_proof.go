package langjs

import (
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

// readObservation describes, for a value with the given names, what the read
// statements contain. ok is false when they contain a typeof test of the value
// that can stop the request (any typeof test other than the condition of an if
// that neither returns nor throws), or a conversion of the value: then the
// sentence would not be true.
func (p *operandProof) readObservation(v operandValue) (string, bool) {
	stmts := p.read()
	if len(stmts) == 0 || p.hm == nil {
		return "", false
	}
	m := p.hm
	label := v.label
	names, source := valuePaths(v)
	norm := func(t string) string { return strings.ReplaceAll(strings.Join(strings.Fields(t), ""), "?.", ".") }
	isName := func(n *sitter.Node) bool {
		t := norm(unwrapParens(n).Utf8Text(m.src))
		for _, name := range names {
			if t == norm(name) {
				return true
			}
		}
		return false
	}
	// A call that takes the value's source object (validate(req.body)) may
	// check the value too; it is listed, not read.
	takesSource := func(n *sitter.Node) bool {
		return source != "" && norm(unwrapParens(n).Utf8Text(m.src)) == norm(source)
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
	var others, calls []string
	seen := map[string]bool{}
	note := func(list *[]string, n *sitter.Node) {
		t := codeText(m, n) + " (line " + lineOf(n) + ")"
		if !seen[t] {
			seen[t] = true
			*list = append(*list, t)
		}
	}
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if blocked {
			return
		}
		switch x.Kind() {
		case "unary_expression":
			text := x.Utf8Text(m.src)
			if x.NamedChildCount() == 1 && isName(x.NamedChild(0)) {
				if strings.HasPrefix(text, "typeof") && !inNonStoppingTest(m, x) {
					blocked = true
					return
				}
				if strings.HasPrefix(text, "+") {
					blocked = true
					return
				}
			}
		case "template_substitution":
			if x.NamedChildCount() == 1 && isName(x.NamedChild(0)) {
				blocked = true
				return
			}
		case "call_expression", "new_expression":
			fn := x.ChildByFieldName("function")
			if fn == nil {
				fn = x.ChildByFieldName("constructor")
			}
			if args := x.ChildByFieldName("arguments"); fn != nil && args != nil {
				takes, takesSrc := false, false
				for _, a := range namedArgs(args) {
					takes = takes || isName(a)
					takesSrc = takesSrc || takesSource(a)
				}
				if takes && conversionCallees[fn.Utf8Text(m.src)] {
					blocked = true
					return
				}
				if (takes || takesSrc) && !p.allowedCall(x) && !own[[2]int{int(x.StartByte()), int(x.EndByte())}] && !builtinCall(m, fn) && !entered[calleeName(fn)] {
					note(&calls, x)
				}
			}
		case "if_statement":
			test, cons := x.ChildByFieldName("condition"), x.ChildByFieldName("consequence")
			alt := x.ChildByFieldName("alternative")
			if test != nil && cons != nil && (exitsBlock(m, cons) || (alt != nil && exitsBlock(m, alt))) {
				var walkTest func(*sitter.Node)
				walkTest = func(y *sitter.Node) {
					if isName(y) {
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
		" (those before the call and the one with it), contain no `typeof` test of `" + label + "` that can stop the request and no conversion of it."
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
// local names, and its source path with each field projection
// (req.body.name for const { name } = req.body), and the source object.
func valuePaths(v operandValue) ([]string, string) {
	names := append([]string{}, v.names...)
	source := strings.TrimSpace(v.dep.Source.Text)
	path := source
	for _, t := range v.dep.Transfers {
		if t.Kind == "field_projection" && plainName.MatchString(t.Text) {
			path += "." + t.Text
			names = append(names, path)
		}
	}
	if path == source {
		names = append(names, source)
		source = ""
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

// inNonStoppingTest reports a node inside the condition of an if statement
// whose consequence neither returns nor throws and that has no else.
func inNonStoppingTest(m *sourceModule, n *sitter.Node) bool {
	for q := n.Parent(); q != nil; q = q.Parent() {
		switch q.Kind() {
		case "if_statement":
			c, cons := q.ChildByFieldName("condition"), q.ChildByFieldName("consequence")
			if c == nil || cons == nil || n.StartByte() < c.StartByte() || n.EndByte() > c.EndByte() {
				return false
			}
			// A branch that calls anything other than a response method may stop.
			return !exitsBlock(m, cons) && q.ChildByFieldName("alternative") == nil && onlyAnswerCalls(m, cons)
		case "statement_block", "expression_statement", "arrow_function", "function_expression", "function_declaration", "lexical_declaration":
			return false
		}
	}
	return false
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
