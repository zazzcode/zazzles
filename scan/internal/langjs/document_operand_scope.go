package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Scope and branch rules for operand observations. Each rule is deliberately
// plain: where syntax cannot show a fact, the caller withholds the sentence.

// isFunctionNode reports a nested function, whose body runs at another time
// and has its own bindings.
func isFunctionNode(n *sitter.Node) bool {
	switch n.Kind() {
	case "arrow_function", "function_expression", "function", "function_declaration", "generator_function", "generator_function_declaration", "method_definition", "class_declaration", "class":
		return true
	}
	return false
}

// patternDeclares reports a binding pattern (an identifier, an object or array
// pattern, a default or rest) that binds name.
func patternDeclares(m *sourceModule, p *sitter.Node, name string) bool {
	if p == nil {
		return false
	}
	switch p.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		return p.Utf8Text(m.src) == name
	case "pair_pattern":
		return patternDeclares(m, p.ChildByFieldName("value"), name)
	case "assignment_pattern", "object_assignment_pattern":
		return patternDeclares(m, p.ChildByFieldName("left"), name)
	case "required_parameter", "optional_parameter":
		return patternDeclares(m, p.ChildByFieldName("pattern"), name)
	case "object_pattern", "array_pattern", "rest_pattern", "formal_parameters":
		for i := uint(0); i < p.NamedChildCount(); i++ {
			if patternDeclares(m, p.NamedChild(i), name) {
				return true
			}
		}
	}
	return false
}

// declarationDeclares reports a lexical or variable declaration that binds name.
func declarationDeclares(m *sourceModule, d *sitter.Node, name string) bool {
	if d.Kind() != "lexical_declaration" && d.Kind() != "variable_declaration" {
		return false
	}
	for j := uint(0); j < d.NamedChildCount(); j++ {
		if v := d.NamedChild(j); v.Kind() == "variable_declarator" && patternDeclares(m, v.ChildByFieldName("name"), name) {
			return true
		}
	}
	return false
}

// boundBelow reports a binding of name between n and stop (exclusive): a
// declaration in an enclosing block, a loop or catch binding, or a parameter
// of an enclosing function. Then n does not name the variable bound at stop.
func boundBelow(m *sourceModule, n *sitter.Node, name string, stop *sitter.Node) bool {
	for p := n.Parent(); p != nil && (stop == nil || p.Id() != stop.Id()); p = p.Parent() {
		switch p.Kind() {
		case "statement_block", "switch_body", "switch_case", "switch_default", "program":
			for i := uint(0); i < p.NamedChildCount(); i++ {
				c := p.NamedChild(i)
				if declarationDeclares(m, c, name) {
					return true
				}
				if (c.Kind() == "function_declaration" || c.Kind() == "class_declaration") && c.ChildByFieldName("name") != nil && c.ChildByFieldName("name").Utf8Text(m.src) == name {
					return true
				}
			}
		case "for_statement":
			if i := p.ChildByFieldName("initializer"); i != nil && declarationDeclares(m, i, name) {
				return true
			}
		case "for_in_statement":
			if l := p.ChildByFieldName("left"); l != nil && p.ChildByFieldName("kind") != nil && patternDeclares(m, l, name) {
				return true
			}
		case "catch_clause":
			if patternDeclares(m, p.ChildByFieldName("parameter"), name) {
				return true
			}
		}
		if isFunctionNode(p) {
			if patternDeclares(m, p.ChildByFieldName("parameters"), name) || patternDeclares(m, p.ChildByFieldName("parameter"), name) {
				return true
			}
		}
	}
	return false
}

// responseName is the name of the handler's second parameter (res), or "".
func responseName(m *sourceModule, body *sitter.Node) string {
	if body == nil || body.Parent() == nil {
		return ""
	}
	params := body.Parent().ChildByFieldName("parameters")
	if params == nil {
		return ""
	}
	named := namedArgs(params)
	if len(named) < 2 {
		return ""
	}
	p := named[1]
	if p.Kind() == "required_parameter" || p.Kind() == "optional_parameter" {
		p = p.ChildByFieldName("pattern")
	}
	if p == nil || p.Kind() != "identifier" {
		return ""
	}
	return p.Utf8Text(m.src)
}

// answerChain reports an expression that is a chain of response method calls
// on the response parameter itself: res.status(400).json({}).
func answerChain(m *sourceModule, n *sitter.Node, res string) bool {
	n = unwrapParens(n)
	if n != nil && n.Kind() == "await_expression" && n.NamedChildCount() == 1 {
		n = unwrapParens(n.NamedChild(0))
	}
	calls := 0
	for n != nil {
		switch n.Kind() {
		case "call_expression":
			fn := n.ChildByFieldName("function")
			if fn == nil || fn.Kind() != "member_expression" || !answerMethods[memberName(m, fn)] {
				return false
			}
			calls++
			n = unwrapParens(fn.ChildByFieldName("object"))
		case "identifier":
			return calls > 0 && res != "" && n.Utf8Text(m.src) == res
		default:
			return false
		}
	}
	return false
}

// answerOnly reports a branch whose every statement is a response call chain
// on the response parameter, or that is empty. Such a branch has no return,
// throw, break or continue, and stops the request only if one of its response
// calls throws.
func answerOnly(m *sourceModule, n *sitter.Node, res string) bool {
	if n == nil || res == "" {
		return false
	}
	switch n.Kind() {
	case "statement_block":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if !answerOnly(m, n.NamedChild(i), res) {
				return false
			}
		}
		return true
	case "expression_statement":
		return n.NamedChildCount() == 1 && answerChain(m, n.NamedChild(0), res)
	case "empty_statement", "comment":
		return true
	}
	return false
}

// emptyBlock reports a block with no statements.
func emptyBlock(n *sitter.Node) bool {
	if n == nil || n.Kind() != "statement_block" {
		return false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if k := n.NamedChild(i).Kind(); k != "comment" && k != "empty_statement" {
			return false
		}
	}
	return true
}

// mayExit reports a return or throw at any depth outside nested functions, or
// a Next.js navigation exit: the statement can stop the request.
func mayExit(m *sourceModule, n *sitter.Node) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found || isFunctionNode(x) {
			return
		}
		switch x.Kind() {
		case "return_statement", "throw_statement":
			found = true
			return
		case "call_expression":
			if nextNavigationExit(m, x) {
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

// normPath is an access path without whitespace, optional chaining or string
// subscripts: req.body?.["name"] is req.body.name.
func normPath(m *sourceModule, n *sitter.Node) string {
	n = unwrapParens(n)
	if n == nil {
		return ""
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier", "this":
		return n.Utf8Text(m.src)
	case "member_expression":
		obj, prop := n.ChildByFieldName("object"), n.ChildByFieldName("property")
		if obj == nil || prop == nil {
			return ""
		}
		if o := normPath(m, obj); o != "" {
			return o + "." + prop.Utf8Text(m.src)
		}
	case "subscript_expression":
		obj, idx := n.ChildByFieldName("object"), unwrapParens(n.ChildByFieldName("index"))
		if obj == nil || idx == nil || idx.Kind() != "string" {
			return ""
		}
		if o := normPath(m, obj); o != "" {
			return o + "." + strings.Trim(idx.Utf8Text(m.src), "'\"")
		}
	}
	return ""
}

// normText normalizes a recorded path text the same way.
func normText(t string) string {
	t = strings.ReplaceAll(strings.Join(strings.Fields(t), ""), "?.", ".")
	for _, q := range []string{"\"", "'"} {
		for {
			i := strings.Index(t, "["+q)
			if i < 0 {
				break
			}
			j := strings.Index(t[i+2:], q+"]")
			if j < 0 {
				break
			}
			t = t[:i] + "." + t[i+2:i+2+j] + t[i+2+j+2:]
		}
	}
	return strings.ReplaceAll(t, "..", ".")
}

// pathRoot is the first segment of a normalized path.
func pathRoot(p string) string {
	root, _, _ := strings.Cut(p, ".")
	return root
}

// lastSeg is the last segment of a normalized path.
func lastSeg(p string) string {
	if i := strings.LastIndex(p, "."); i >= 0 {
		return p[i+1:]
	}
	return p
}

// hasNonLiteralSubscript reports a computed access in n (x[key]): it may read
// any field.
func hasNonLiteralSubscript(n *sitter.Node) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		if x.Kind() == "subscript_expression" {
			if idx := unwrapParens(x.ChildByFieldName("index")); idx == nil || (idx.Kind() != "string" && idx.Kind() != "number") {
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

// rootIdentifier is the identifier an access path starts from, or nil.
func rootIdentifier(n *sitter.Node) *sitter.Node {
	n = unwrapParens(n)
	for n != nil {
		switch n.Kind() {
		case "identifier":
			return n
		case "member_expression", "subscript_expression":
			n = unwrapParens(n.ChildByFieldName("object"))
		case "call_expression":
			n = unwrapParens(n.ChildByFieldName("function"))
		case "non_null_expression":
			n = unwrapParens(n.NamedChild(0))
		default:
			return nil
		}
	}
	return nil
}

// enclosingParameter reports that root is a parameter of a nested function
// between it and stop.
func enclosingParameter(m *sourceModule, root, stop *sitter.Node) bool {
	if root == nil {
		return false
	}
	name := root.Utf8Text(m.src)
	for p := root.Parent(); p != nil && (stop == nil || p.Id() != stop.Id()); p = p.Parent() {
		if isFunctionNode(p) && (patternDeclares(m, p.ChildByFieldName("parameters"), name) || patternDeclares(m, p.ChildByFieldName("parameter"), name)) {
			return true
		}
	}
	return false
}

// scopeOf is the block of the function that holds n (or the function itself
// for an expression body, or nil at module level): the scope its names are
// bound in.
func scopeOf(n *sitter.Node) *sitter.Node {
	fn := operandFunction(n)
	if fn == nil {
		return nil
	}
	if b := fn.ChildByFieldName("body"); b != nil && b.Kind() == "statement_block" {
		return b
	}
	return fn
}
