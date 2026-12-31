package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// componentReducer recognizes a pure string helper whose every return is the
// original string or a substring. Its branch tests and indices cannot mutate
// the input; unsupported commands or outputs discard the proof.
func componentReducer(m *sourceModule, helper *sitter.Node, name string) bool {
	body := helper.ChildByFieldName("body")
	if body == nil {
		return false
	}
	if body.Kind() != "statement_block" {
		return componentResult(m, body, name)
	}
	if !m.jsAlwaysExits(body) {
		return false
	}
	return componentReducerStatement(m, body, name)
}

func componentReducerStatement(m *sourceModule, n *sitter.Node, name string) bool {
	if n == nil {
		return true
	}
	switch n.Kind() {
	case "statement_block", "else_clause":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if !componentReducerStatement(m, n.NamedChild(i), name) {
				return false
			}
		}
		return true
	case "comment":
		return true
	case "return_statement":
		return n.NamedChildCount() == 1 && componentResult(m, n.NamedChild(0), name)
	case "if_statement":
		return componentPureExpression(m, n.ChildByFieldName("condition"), name, 0) &&
			componentReducerStatement(m, n.ChildByFieldName("consequence"), name) &&
			componentReducerStatement(m, n.ChildByFieldName("alternative"), name)
	case "lexical_declaration":
		return n.NamedChildCount() == 1 && componentLiteralBinding(m, n.NamedChild(0), name)
	}
	return false
}

func componentLiteralBinding(m *sourceModule, decl *sitter.Node, name string) bool {
	key, val := decl.ChildByFieldName("name"), decl.ChildByFieldName("value")
	if key == nil || val == nil || key.Kind() != "identifier" || key.Utf8Text(m.src) == name {
		return false
	}
	return val.Kind() == "string" || val.Kind() == "number"
}

func componentResult(m *sourceModule, n *sitter.Node, name string) bool {
	n = unwrapTS(n)
	return n != nil && (n.Kind() == "identifier" && n.Utf8Text(m.src) == name || substringOf(m, n, name))
}

func substringOf(m *sourceModule, n *sitter.Node, name string) bool {
	if n.Kind() != "call_expression" {
		return false
	}
	fn := n.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" {
		return false
	}
	obj, method := fn.ChildByFieldName("object"), memberName(m, fn)
	if obj == nil || obj.Utf8Text(m.src) != name || method != analysispacks.JSSlice && method != "substring" {
		return false
	}
	for _, arg := range namedArgs(n.ChildByFieldName("arguments")) {
		if !componentPureExpression(m, arg, name, 0) {
			return false
		}
	}
	return true
}

func componentPureExpression(m *sourceModule, n *sitter.Node, name string, depth int) bool {
	n = unwrapTS(n)
	if n == nil || depth > 6 {
		return false
	}
	switch n.Kind() {
	case "string", "number", "true", "false":
		return true
	case "identifier":
		return n.Utf8Text(m.src) == name || localConstBefore(m, n) != nil &&
			componentPureExpression(m, localConstBefore(m, n), name, depth+1)
	case "parenthesized_expression", "unary_expression":
		op := n.ChildByFieldName("operator")
		if op != nil && op.Utf8Text(m.src) == "delete" {
			return false
		}
		return n.NamedChildCount() == 1 && componentPureExpression(m, n.NamedChild(0), name, depth+1)
	case "binary_expression":
		return componentPureExpression(m, n.ChildByFieldName("left"), name, depth+1) &&
			componentPureExpression(m, n.ChildByFieldName("right"), name, depth+1)
	case "call_expression":
		fn := n.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" {
			return false
		}
		obj := fn.ChildByFieldName("object")
		method := memberName(m, fn)
		if obj == nil || obj.Kind() != "identifier" || obj.Utf8Text(m.src) != name ||
			(method != analysispacks.JSIncludes && method != analysispacks.JSIndexOf && method != "lastIndexOf") {
			return false
		}
		for _, arg := range namedArgs(n.ChildByFieldName("arguments")) {
			if !componentPureExpression(m, arg, name, depth+1) {
				return false
			}
		}
		return true
	}
	return false
}
