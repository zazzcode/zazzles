package langjs

import (
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Owner direction, 2026-12-14: recall first. Operand facts only expose a
// possible weakness; none leans toward data_only or Protected. Owner rule,
// 2026-12-15: an observation says only what the cited lines contain as text.
// A person who sees only those lines, and knows nothing else about the
// program, can check it word for word. No observation states a consequence
// (what a value holds, whether a request stops): the query-language notes and
// the source let the model draw it.

type operandProof struct {
	s       *moduleSet
	use     *analysis.CandidateUse
	hm      *sourceModule // handler module
	body    *sitter.Node  // handler body
	sm      *sourceModule // module of the database call
	call    *sitter.Node  // the database call
	site    *sitter.Node  // handler statement that reaches the call
	prior   []*sitter.Node
	located bool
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
	m     *sourceModule
	body  *sitter.Node
	plain map[string]bool // identifiers bound to the value in the handler scope
	paths map[string]bool // normalized access paths of the value
}

func (p *operandProof) refs(v operandValue) *valueRefs {
	r := &valueRefs{m: p.hm, body: p.body, plain: map[string]bool{}, paths: map[string]bool{}}
	paths := valuePaths(v)
	for _, n := range paths {
		t := normText(n)
		if plainName.MatchString(t) {
			r.plain[t] = true
		}
		r.paths[t] = true
	}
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

// readObservation says what the read statements (the handler statements
// before the call and the one with it) contain as text: no typeof expression,
// or typeof applied only to siblings of the value's own const pattern
// (siblingField). A typeof in the condition of an if statement with no else
// whose branch contains no return, throw, break or continue statement is
// named by line instead. Any other typeof withholds the sentence. Owner rule,
// 2026-12-15: a person who sees only the cited lines can check each word.
func (p *operandProof) readObservation(v operandValue) (string, bool) {
	stmts := p.read()
	if len(stmts) == 0 || p.hm == nil {
		return "", false
	}
	m := p.hm
	r := p.refs(v)
	blocked := false
	var exempt []string
	var siblings []*sitter.Node
	var typeofs func(*sitter.Node)
	typeofs = func(x *sitter.Node) {
		if blocked {
			return
		}
		if x.Kind() == "unary_expression" && strings.HasPrefix(x.Utf8Text(m.src), "typeof") && x.NamedChildCount() == 1 {
			if op := x.NamedChild(0); p.siblingField(v, r, op) {
				siblings = append(siblings, unwrapParens(op))
			} else if q := nonStoppingIf(m, x); q != nil {
				exempt = append(exempt, lineOf(q))
			} else {
				blocked = true
				return
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			typeofs(x.NamedChild(i))
		}
	}
	for _, st := range stmts {
		typeofs(st)
	}
	if blocked {
		return "", false
	}
	first, last := stmts[0], stmts[len(stmts)-1]
	text := "Handler lines " + lineOf(first) + " to " + strconv.Itoa(int(last.EndPosition().Row)+1) + " "
	if len(siblings) == 0 {
		text += "contain no `typeof` expression"
	} else {
		decl := p.valuePattern(v)
		bound := valueBinding(m, decl, r)
		if decl == nil || bound == "" {
			return "", false
		}
		text += "apply `typeof` only to " + siblingWords(m, decl, siblings) + " of the object pattern at line " + lineOf(decl) + " that binds `" + bound + "`"
	}
	if len(siblings) > 0 && len(exempt) > 0 {
		text += ","
	}
	if lines := slices.Compact(exempt); len(lines) == 1 {
		text += " outside the condition of the `if` statement at line " + lines[0]
	} else if len(lines) > 1 {
		text += " outside the conditions of the `if` statements at lines " + strings.Join(lines, ", ")
	}
	return text + ".", true
}

// siblingWords names the sibling bindings: "`a`, another property", "`a`,
// bound by another property (`x`)", or "`a` and `c` (bound by `x`), other
// properties".
func siblingWords(m *sourceModule, decl *sitter.Node, ops []*sitter.Node) string {
	var items []string
	renamed := ""
	for _, op := range ops {
		name := op.Utf8Text(m.src)
		item := "`" + name + "`"
		if key := patternKey(m, decl, name); key != "" && key != name {
			renamed = key
			item += " (bound by `" + key + "`)"
		}
		if !slices.Contains(items, item) {
			items = append(items, item)
		}
	}
	if len(items) == 1 {
		name := ops[0].Utf8Text(m.src)
		if renamed != "" {
			return "`" + name + "`, bound by another property (`" + renamed + "`)"
		}
		return "`" + name + "`, another property"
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

// valuePaths returns the expressions that name the value in the handler: its
// local names, its source path with each field projection (req.body.name for
// const { name } = req.body) or the source itself when the value is the whole
// source.
func valuePaths(v operandValue) []string {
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
		return append(names, source)
	}
	return names
}

// nonStoppingIf returns the if statement in whose condition n is, when it
// has no else and its branch contains no return, throw, break or continue
// statement at any depth, or nil.
func nonStoppingIf(m *sourceModule, n *sitter.Node) *sitter.Node {
	for q := n.Parent(); q != nil; q = q.Parent() {
		switch q.Kind() {
		case "if_statement":
			c, cons := q.ChildByFieldName("condition"), q.ChildByFieldName("consequence")
			if c == nil || cons == nil || n.StartByte() < c.StartByte() || n.EndByte() > c.EndByte() {
				return nil
			}
			if q.ChildByFieldName("alternative") == nil && !containsKind(cons, exitKinds) {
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
