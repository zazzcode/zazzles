package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *moduleSet) openSource(file string) parse.OpenSource {
	m := s.modules[file]
	if m == nil || m.tree == nil {
		return parse.OpenSource{}
	}
	f := flow{module: m, set: s}
	return parse.OpenSource{StableFunction: m.stableOpenFunction, ResponseOperation: m.openResponseOperation, Indirect: func(call, fn *sitter.Node) bool {
		imp, ok := m.imports[fn.Utf8Text(m.src)]
		return ok && axiosURLMethods[imp.name]
	}, Root: m.tree.RootNode(), Source: m.src, Evidence: m.evidence, Operation: func(call, fn *sitter.Node) (string, int) {
		if fn == nil {
			return "", 0
		}
		if _, _, ok := f.nodeCommandBinding(call, fn); ok {
			return "command_execution_candidate", 0
		}
		if _, ok := f.nodeFSBinding(call, fn); ok {
			return "path_traversal_candidate", 0
		}
		if _, _, _, slot, ok := f.outboundOperation(call, fn, call.ChildByFieldName("arguments")); ok {
			return "ssrf_candidate", slot
		}
		name := fn.Utf8Text(m.src)
		if imp, ok := m.imports[name]; ok && axiosURLMethods[imp.name] && !shadowed(call, name, m.src) && (nodeHTTPModule(imp.module) || imp.module == "axios") {
			return "ssrf_candidate", 0
		}
		if name == "eval" && !shadowed(call, name, m.src) && !topLevelBinding(m, name) {
			return "code_execution_candidate", 0
		}
		if fn.Kind() == "member_expression" {
			switch name[strings.LastIndexByte(name, '.')+1:] {
			case "query", "execute", "raw":
				// A statement can be constructed outside the SQL text reader.
				// Keep the binding as a question in that case.
				return "sql_query_candidate", 0
			}
		}
		return "", 0
	}}
}

// JavaScript hoists declarations. Even an earlier write, or another
// declaration after the call, can replace the adjacent function. Require
// a local declaration with no other mentions of its name in the scope.
// Abandon the optional projection on large or dynamic scopes.
func (m *sourceModule) stableOpenFunction(call, fn *sitter.Node) bool {
	scope := fn.Parent()
	if scope == nil || scope.Kind() != "statement_block" || scope.Parent() == nil || !isFunctionNode(scope.Parent()) {
		return false
	}
	decl, use := fn.ChildByFieldName("name"), call.ChildByFieldName("function")
	name := decl.Utf8Text(m.src)
	cursor := scope.Walk()
	defer cursor.Close()
	for budget := 2048; budget > 0; budget-- {
		n := cursor.Node()
		switch n.Kind() {
		case "with_statement":
			return false
		case "identifier", "shorthand_property_identifier_pattern":
			text := n.Utf8Text(m.src)
			if text == "eval" && n.StartByte() < call.StartByte() || text == name && !parse.SameNode(n, decl) && !parse.SameNode(n, use) {
				return false
			}
		}
		if cursor.GotoFirstChild() {
			continue
		}
		for !cursor.GotoNextSibling() {
			if !cursor.GotoParent() {
				return true
			}
		}
	}
	return false
}

func (m *sourceModule) openResponseOperation(call, fn *sitter.Node) (string, int) {
	if fn.Kind() != "member_expression" {
		return "", 0
	}
	method := memberName(m, fn)
	switch method {
	case "send", "write", "end":
		return "xss_candidate", 0
	case "redirect", "location":
		if args := call.ChildByFieldName("arguments"); method == "redirect" && args != nil && args.NamedChildCount() > 1 && firstArg(args) != nil && firstArg(args).Kind() == "number" {
			return "open_redirect_candidate", 1
		}
		return "open_redirect_candidate", 0
	}
	return "", 0
}
