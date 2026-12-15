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
func (p *operandProof) readObservation(label string, names []string) (string, bool) {
	stmts := p.read()
	if len(stmts) == 0 || p.hm == nil {
		return "", false
	}
	m := p.hm
	isName := func(n *sitter.Node) bool {
		t := unwrapParens(n).Utf8Text(m.src)
		for _, name := range names {
			if t == name {
				return true
			}
		}
		return false
	}
	own := map[[2]int]bool{}
	for _, d := range p.use.Dependencies {
		for _, t := range d.Transfers {
			own[[2]int{t.Span.StartByte, t.Span.EndByte}] = true
		}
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
				takes := false
				for _, a := range namedArgs(args) {
					takes = takes || isName(a)
				}
				if takes && conversionCallees[fn.Utf8Text(m.src)] {
					blocked = true
					return
				}
				if takes && !p.allowedCall(x) && !own[[2]int{int(x.StartByte()), int(x.EndByte())}] && !builtinCall(m, fn) {
					note(&calls, x)
				}
			}
		case "if_statement":
			test, cons := x.ChildByFieldName("condition"), x.ChildByFieldName("consequence")
			alt := x.ChildByFieldName("alternative")
			if test != nil && cons != nil && (exitsBlock(m, cons) || (alt != nil && exitsBlock(m, alt))) {
				for _, name := range names {
					for _, use := range mentions(m, test, name) {
						if !emptinessTest(m, use, test) {
							note(&others, test)
						}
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
	if blocked {
		return "", false
	}
	first, last := stmts[0], stmts[len(stmts)-1]
	text := "The handler statements read, lines " + lineOf(first) + " to " + strconv.Itoa(int(last.EndPosition().Row)+1) +
		" (those before the call and the one with it), contain no `typeof` test of `" + label + "` that can stop the request and no conversion of it."
	if len(others) > 0 {
		text += " Other checks there that can stop the request and test it: " + strings.Join(others, "; ") + "."
	}
	if len(calls) > 0 {
		text += " It is passed there to " + strings.Join(calls, "; ") + ", which was not read."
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
	for _, e := range p.use.Context {
		switch e.Kind {
		case "middleware_handler", "validation_control", "validation_schema", "validation_middleware", "http_schema", "http_hook":
			return text + " Route middleware and validation that run before the handler are not covered by this statement.", true
		}
	}
	return text, true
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
			return !exitsBlock(m, cons) && q.ChildByFieldName("alternative") == nil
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
