package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// endsGeneratedDispatch follows a bounded subset of local handlers. Opaque
// calls and explicit exceptions can forward a skip value through an async
// wrapper, so only verified response and storage operations are allowed.
func (s *moduleSet) endsGeneratedDispatch(m *sourceModule, body *sitter.Node, params []string) bool {
	safe := true
	walkNodes(body, func(n *sitter.Node) {
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier":
			name := n.Utf8Text(m.src)
			safe = safe && name != params[2] && name != "arguments"
		case "throw_statement", "assignment_expression", "augmented_assignment_expression", "update_expression",
			"new_expression", "yield_expression", "subscript_expression", "spread_element",
			"arrow_function", "function_expression", "function_declaration", "method_definition":
			safe = false
		case "variable_declarator":
			name := n.ChildByFieldName("name")
			safe = safe && name != nil && name.Kind() == "identifier" && name.Utf8Text(m.src) != params[1]
		case "await_expression":
			arg := unwrapTS(n.NamedChild(0))
			safe = safe && arg != nil && (isLiteralNode(arg) ||
				arg.Kind() == "call_expression" && s.generatedStorageCall(m, arg))
		case "call_expression":
			safe = safe && (generatedResponseCall(m, n, params[1], true) ||
				s.generatedStorageCall(m, n))
		}
	})
	responded, unprovenExit := generatedResponsePaths(m, body, params[1])
	return safe && responded && !unprovenExit
}

func (s *moduleSet) generatedStorageCall(m *sourceModule, call *sitter.Node) bool {
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" {
		return false
	}
	method := memberName(m, fn)
	if _, write := sequelizeStaticWrites[method]; !write {
		switch method {
		case "findByPk", "findOne", "findAll":
		default:
			return false
		}
	}
	receiver := unwrapTS(fn.ChildByFieldName("object"))
	if receiver == nil || receiver.Kind() != "identifier" {
		return false
	}
	name := receiver.Utf8Text(m.src)
	return !shadowed(call, name, m.src) && contractBindingStable(m, name) &&
		strings.HasPrefix(s.modelIdentity(m, name, 0), "sequelize:")
}

// generatedResponseCall verifies a direct Express response or its status
// chain. Calling status alone does not end a response.
func generatedResponseCall(m *sourceModule, call *sitter.Node, response string, allowStatus bool) bool {
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" {
		return false
	}
	obj := fn.ChildByFieldName("object")
	if obj == nil {
		return false
	}
	method := memberName(m, fn)
	if method == "status" {
		return allowStatus && obj.Kind() == "identifier" && obj.Utf8Text(m.src) == response
	}
	switch method {
	case "json", "send", "sendStatus", "end", "redirect":
	default:
		return false
	}
	if obj.Kind() == "identifier" {
		return obj.Utf8Text(m.src) == response
	}
	return obj.Kind() == "call_expression" && memberName(m, obj.ChildByFieldName("function")) == "status" &&
		generatedResponseCall(m, obj, response, true)
}

// generatedResponsePaths distinguishes a block that ends both arms from an
// early return that prevents the later response from running.
func generatedResponsePaths(m *sourceModule, n *sitter.Node, response string) (responded, unprovenExit bool) {
	if n == nil {
		return false, false
	}
	switch n.Kind() {
	case "statement_block":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if ended, unknown := generatedResponsePaths(m, n.NamedChild(i), response); ended || unknown {
				return ended, unknown
			}
		}
	case "if_statement":
		a, aUnknown := generatedResponsePaths(m, n.ChildByFieldName("consequence"), response)
		b, bUnknown := generatedResponsePaths(m, n.ChildByFieldName("alternative"), response)
		return a && b, aUnknown || bUnknown
	case "else_clause":
		return generatedResponsePaths(m, n.NamedChild(0), response)
	case "expression_statement", "return_statement":
		v := unwrapTS(n.NamedChild(0))
		if v != nil && v.Kind() == "call_expression" && generatedResponseCall(m, v, response, false) {
			return true, false
		}
		return false, n.Kind() == "return_statement"
	case "call_expression":
		return generatedResponseCall(m, n, response, false), false
	case "lexical_declaration", "variable_declaration", "comment", "empty_statement":
		return false, false
	default:
		return false, true
	}
	return false, false
}

// A prior callback on the same registration may skip the whole route. Plain
// calls to its bound next parameter advance only to the next callback.
func (s *moduleSet) generatedChainCannotSkip(m *sourceModule, target *sitter.Node, chain []*sitter.Node) bool {
	for _, arg := range chain {
		if arg.StartByte() >= target.StartByte() || !sameGeneratedRoute(m, arg, target) {
			continue
		}
		hm, body, _, gaps := s.handler(m, arg)
		if body == nil || len(gaps) != 0 {
			return false
		}
		params := plainParameters(body.Parent(), hm.src)
		if len(params) < 1 || len(params) > 3 {
			return false
		}
		safe := true
		walkNodes(body, func(n *sitter.Node) {
			if n.Kind() == "throw_statement" {
				safe = false
			}
			if n.Kind() != "identifier" && n.Kind() != "shorthand_property_identifier" {
				return
			}
			name := n.Utf8Text(hm.src)
			if name == "arguments" || name == "eval" {
				safe = false
			}
			if len(params) != 3 || name != params[2] {
				return
			}
			p := n.Parent()
			safe = safe && p.Kind() == "call_expression" && sameNode(n, p.ChildByFieldName("function")) &&
				len(namedArgs(p.ChildByFieldName("arguments"))) == 0
		})
		if !safe {
			return false
		}
	}
	return true
}

func sameGeneratedRoute(m *sourceModule, a, b *sitter.Node) bool {
	if sameNode(a.Parent(), b.Parent()) {
		return true
	}
	// app.route(path).all(...).delete(...) shares one Express route.
	base := func(arg *sitter.Node) *sitter.Node {
		for call := arg.Parent().Parent(); call != nil && call.Kind() == "call_expression"; {
			fn := call.ChildByFieldName("function")
			if fn == nil || fn.Kind() != "member_expression" {
				return nil
			}
			if memberName(m, fn) == "route" {
				return call
			}
			call = fn.ChildByFieldName("object")
		}
		return nil
	}
	first := base(a)
	return first != nil && sameNode(first, base(b))
}

// An intervening error middleware can resume ordinary dispatch after a
// handled exception. Keep the generated candidate if recovery is unresolved.
func (s *moduleSet) generatedDispatchMayRecover(m *sourceModule, target, resource *sitter.Node, app generatedApp, path string, chain []*sitter.Node) bool {
	recovery := func(arg *sitter.Node) bool {
		hm, body, _, gaps := s.handler(m, arg)
		if body == nil || len(gaps) > 0 {
			return true
		}
		n := len(plainParameters(body.Parent(), hm.src))
		return n == 0 || n >= 4
	}
	for _, arg := range chain {
		if arg.StartByte() > target.StartByte() && sameGeneratedRoute(m, arg, target) && recovery(arg) {
			return true
		}
	}
	possible := false
	path = strings.ToLower(path) // Express literal paths are case insensitive by default.
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		if possible || call.StartByte() <= target.EndByte() || call.StartByte() >= resource.StartByte() ||
			!sameNode(enclosingFunction(call), app.scope) {
			return
		}
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" || memberName(m, fn) != "use" ||
			textNode(fn.ChildByFieldName("object"), m.src) != app.name {
			return
		}
		mount := call.ChildByFieldName("arguments")
		if mount == nil {
			return
		}
		callbacks := namedArgs(mount)
		if len(callbacks) == 0 {
			return
		}
		if prefix, ok := stringLiteral(callbacks[0], m.src); ok {
			// A patterned mount can be excluded only by its static prefix,
			// and expressions that are not literal strings remain unresolved.
			prefix = strings.ToLower(prefix)
			if i := strings.IndexAny(prefix, "*:?()+[]|^$"); i >= 0 {
				if prefix[i] == ':' && strings.HasSuffix(prefix[:i], "/") &&
					!strings.ContainsAny(prefix[i:], "|") && !strings.HasPrefix(path, prefix[:i]) {
					return
				}
			} else if prefix != "/" && path != prefix && !strings.HasPrefix(path, strings.TrimRight(prefix, "/")+"/") {
				return
			}
			callbacks = callbacks[1:]
		}
		for _, arg := range callbacks {
			if recovery(arg) {
				possible = true
				return
			}
		}
	})
	return possible
}
