package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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
		Bindings: func(n *sitter.Node) parse.SQLBindings { return s.sqlSourceBindings(m, n) },
	}
}

// Resolve the object once, whether a name is read directly or as the base
// of a static attribute. Function-local imports shadow module declarations.
func (s *pythonSet) sqlSourceBindings(m *pythonModule, n *sitter.Node) parse.SQLBindings {
	var deps parse.SQLBindings
	if n.Kind() != "identifier" {
		return deps
	}
	parent := n.Parent()
	if parent == nil {
		return deps
	}
	switch parent.Kind() {
	case "dotted_name", "aliased_import", "parameters", "lambda_parameters":
		return deps
	case "attribute":
		if !pySameNode(parent.ChildByFieldName("object"), n) {
			return deps
		}
	case "keyword_argument":
		if !pySameNode(parent.ChildByFieldName("value"), n) {
			return deps
		}
	case "function_definition", "class_definition":
		if pySameNode(parent.ChildByFieldName("name"), n) {
			return deps
		}
	}

	name := pyText(m, n)
	scope := scopeAround(n)
	for ; ; scope = scopeAround(scope) {
		if scope != nil && scope.Kind() == "class_definition" {
			continue
		}
		deps.Local = m.bindingsIn(scope, name)
		if scope == nil || len(deps.Local) > 0 {
			break
		}
	}
	// The enclosing block shows the order of local assignments.
	deps.Ambiguous = scope == nil && len(deps.Local) > 1
	member := m.moduleMember(parent)
	for _, at := range deps.Local {
		if at.Kind() == "import_statement" || at.Kind() == "import_from_statement" {
			var attr string
			if member != "" {
				attr = pyText(m, pyField(parent, "attribute"))
			}
			s.sqlImport(m, at, name, attr, &deps)
		}
	}
	if scope == nil && member != "" {
		writes := m.bindingIndex().members[member]
		deps.Ambiguous = deps.Ambiguous || len(writes) > 1
		deps.Local = append(deps.Local, writes...)
	}
	return deps
}

// Use the binding at the read site, including a function-local alias.
// Follow re-exports through the same resolver used for ordinary calls.
// If no unique definition exists, keep every visible local candidate.
func (s *pythonSet) sqlImport(m *pythonModule, at *sitter.Node, name, attr string, deps *parse.SQLBindings) {
	local := *m
	local.imports = map[string]pythonImport{}
	local.declarations(at, false)
	imp, ok := local.imports[name]
	if !ok {
		deps.Incomplete = true
		return
	}
	outer := m.imports[name]
	if len(deps.Local) > 1 || outer.node != nil && (outer.module != imp.module || outer.name != imp.name) {
		deps.Ambiguous = true
	}
	var target *pythonModule
	field := imp.name
	if d, found := s.boundBy(m, name, []*sitter.Node{at}, 0); found {
		if d.node.Kind() != "module" {
			deps.Imported = append(deps.Imported, parse.Span(d.module.file, d.node))
			return
		}
		if attr == "" {
			return
		}
		target = d.module
		field = attr
	} else {
		target = s.importModule(m, imp.module)
		if target == nil {
			return
		}
	}
	bindings := target.bindingsIn(nil, field)
	if len(bindings) == 0 || target.tree.RootNode().HasError() || target.bindingIndex().dynamic {
		deps.Incomplete = true
		return
	}
	deps.Ambiguous = deps.Ambiguous || len(bindings) > 1
	for _, b := range bindings {
		deps.Imported = append(deps.Imported, parse.Span(target.file, b))
	}
}
