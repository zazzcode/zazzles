package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Historical call_binding evidence includes completed helpers. Compare only
// the ordered snapshots of the frames that were active at the operation.
func (f *pythonFlow) sameSQLInvocation(context []analysis.Evidence) bool {
	i := 0
	for _, e := range context {
		if e.Kind != "sql_invocation" {
			continue
		}
		if i >= len(f.sqlCalls) || e.Span != f.sqlCalls[i].Span {
			return false
		}
		i++
	}
	return i == len(f.sqlCalls)
}

func (s *pythonSet) sqlSourceFile(file string) parse.SQLSourceFile {
	m := s.modules[file]
	if m == nil {
		return parse.SQLSourceFile{}
	}
	return parse.SQLSourceFile{
		Root:     m.tree.RootNode(),
		Evidence: m.evidence,
		TrailingBranch: func(n *sitter.Node) bool {
			body := n.Parent()
			prev := n.PrevNamedSibling()
			return n.NextNamedSibling() == nil && n.Kind() == "if_statement" && prev != nil && prev.Kind() == "expression_statement" && body != nil && body.Kind() == "block" && body.Parent() != nil && body.Parent().Kind() == "function_definition" && scopeAround(body.Parent()) == nil
		},
		Bindings: m.sqlSourceBindings,
		Imported: func(n *sitter.Node) ([]analysis.Span, bool) {
			if n.Kind() != "identifier" && n.Kind() != "attribute" {
				return nil, false
			}
			if n.Kind() == "identifier" {
				if _, ok := m.imports[pyText(m, n)]; !ok {
					return nil, false
				}
			}
			if d, ok := s.boundTo(m, n); ok && d.module != m && d.node.Kind() != "module" {
				return []analysis.Span{parse.Span(d.module.file, d.node)}, false
			}
			return nil, false
		},
	}
}

// Use the same lexical lookup as boundTo, keeping all bindings when its
// single-definition test would fail. A local name shadows the outer scope.
func (m *pythonModule) sqlSourceBindings(n *sitter.Node) ([]*sitter.Node, bool) {
	if n.Kind() == "attribute" {
		obj := pyField(n, "object")
		if obj == nil || obj.Kind() != "identifier" {
			return nil, false
		}
		for scope := scopeAround(n); scope != nil; scope = scopeAround(scope) {
			if len(m.bindingsIn(scope, pyText(m, obj))) > 0 {
				return nil, false
			}
		}
		writes := m.bindingIndex().members[pyText(m, n)]
		return writes, len(writes) > 1
	}
	if n.Kind() != "identifier" {
		return nil, false
	}
	parent := n.Parent()
	if parent == nil {
		return nil, false
	}
	switch parent.Kind() {
	case "dotted_name", "aliased_import", "parameters", "lambda_parameters":
		return nil, false
	case "attribute":
		if !pySameNode(parent.ChildByFieldName("object"), n) {
			return nil, false
		}
	case "keyword_argument":
		if !pySameNode(parent.ChildByFieldName("value"), n) {
			return nil, false
		}
	case "function_definition", "class_definition":
		if pySameNode(parent.ChildByFieldName("name"), n) {
			return nil, false
		}
	}
	name := pyText(m, n)
	for scope := scopeAround(n); ; scope = scopeAround(scope) {
		if scope != nil && scope.Kind() == "class_definition" {
			continue
		}
		bindings := m.bindingsIn(scope, name)
		if scope == nil {
			return bindings, len(bindings) > 1
		}
		if len(bindings) == 0 {
			continue
		}
		// The containing block already shows local assignment order and conditions.
		for _, b := range bindings {
			if b.Kind() == "import_statement" || b.Kind() == "import_from_statement" {
				return bindings, len(bindings) > 1 || m.sqlImportConflict(name, b)
			}
		}
		return bindings, false
	}
}

// The call reader can follow a module import even when the handler hides it.
// Keep the local import, and expose a conflict when its origin differs or the
// local binding cannot be reconciled with the callable the flow followed.
func (m *pythonModule) sqlImportConflict(name string, at *sitter.Node) bool {
	if m.imports[name].node == nil {
		return false
	}
	local := *m
	local.imports = map[string]pythonImport{}
	local.declarations(at, false)
	imp := local.imports[name]
	outer := m.imports[name]
	return imp.module != outer.module || imp.name != outer.name
}
