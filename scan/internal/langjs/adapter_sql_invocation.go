package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *moduleSet) sqlSourceFile(file string) parse.SQLSourceFile {
	m := s.modules[file]
	if m == nil {
		return parse.SQLSourceFile{}
	}
	return parse.SQLSourceFile{
		Root:           m.tree.RootNode(),
		Evidence:       m.evidence,
		TrailingBranch: sqlTrailingBranch,
		Bindings:       func(n *sitter.Node) parse.SQLBindings { return s.sqlSourceBindings(m, n) },
	}
}

func (s *moduleSet) sqlSourceBindings(m *sourceModule, n *sitter.Node) parse.SQLBindings {
	var deps parse.SQLBindings
	if !sqlNameRead(n) {
		return deps
	}
	defs := s.nameDefs(m, n)
	for _, d := range defs {
		if d.at != nil {
			deps.Local = append(deps.Local, d.at)
		} else if d.ref.n != nil {
			deps.Local = append(deps.Local, d.ref.n)
		}
	}
	// Local assignments are visible in order in the enclosing block.
	if len(defs) > 1 {
		local := enclosingFunction(n)
		deps.Ambiguous = local == nil || len(deps.Local) == 0
		for _, d := range deps.Local {
			if !sameNode(enclosingFunction(d), local) {
				deps.Ambiguous = true
			}
		}
	}
	parent := n.Parent()
	key := staticModuleMember(parent, m.src)
	if key != "" {
		writes := s.sqlMemberWrites(m, key, defs)
		deps.Local = append(deps.Local, writes...)
		deps.Ambiguous = deps.Ambiguous || len(writes) > 1
	}
	if len(defs) != 1 {
		return deps
	}
	imp, ok := m.imports[n.Utf8Text(m.src)]
	if !ok || !sameNode(defs[0].at, imp.declaration) {
		return deps
	}
	target := s.importModule(m, imp.module)
	if target == nil {
		deps.Incomplete = strings.HasPrefix(imp.module, ".")
		return deps
	}
	name := imp.name
	if name == "*" {
		if key == "" {
			deps.Incomplete = true
			return deps
		}
		name, _ = memberKey(parent, m.src)
	}
	for _, r := range s.exportRefs(target, name, 0) {
		if r.m == nil || r.n == nil {
			deps.Incomplete = true
			continue
		}
		deps.Imported = append(deps.Imported, parse.Span(r.m.file, r.n))
	}
	deps.Incomplete = deps.Incomplete || len(deps.Imported) == 0
	deps.Ambiguous = deps.Ambiguous || len(deps.Imported) > 1
	return deps
}

// A write in a sibling block may name a different object. Compare the
// declarations of the two receivers before including the write.
func (s *moduleSet) sqlMemberWrites(m *sourceModule, key string, defs []originDef) []*sitter.Node {
	candidates := m.bindingWrites().members[key]
	if len(candidates) == 0 {
		return nil
	}
	var writes []*sitter.Node
	for _, lhs := range candidates {
		if s.sqlSameReceiver(m, lhs, defs) {
			writes = append(writes, lhs)
		}
	}
	return writes
}

func (s *moduleSet) sqlSameReceiver(m *sourceModule, lhs *sitter.Node, defs []originDef) bool {
	written := s.nameDefs(m, lhs.ChildByFieldName("object"))
	if len(written) == 0 && len(defs) == 0 {
		return true
	}
	for _, d := range defs {
		if d.at == nil || d.param != nil || enclosingFunction(d.at) != nil {
			continue
		}
		for _, w := range written {
			if sameNode(w.at, d.at) {
				return true
			}
		}
	}
	return false
}

func sqlNameRead(n *sitter.Node) bool {
	if n.Kind() == "shorthand_property_identifier" {
		return true
	}
	if n.Kind() != "identifier" {
		return false
	}
	p := n.Parent()
	for p != nil && jsBindingForms.Through[p.Kind()] {
		n, p = p, p.Parent()
	}
	if p == nil {
		return false
	}
	for i := uint(0); i < p.ChildCount(); i++ {
		if p.Child(i).Id() == n.Id() {
			field := p.FieldNameForChild(uint32(i))
			if p.Kind() == "pair" && field == "key" || p.Kind() == "export_specifier" && field == "alias" {
				return false
			}
			return jsBindingForms.Reads(p.Kind(), field)
		}
	}
	return false
}

// Only an outer helper may be shortened. A nested helper shares its block
// with the caller. Preserve later declarations that may bind earlier reads.
func sqlTrailingBranch(n *sitter.Node) bool {
	if n.Kind() != "if_statement" {
		return false
	}
	body, prev := n.Parent(), n.PrevNamedSibling()
	if prev == nil || prev.Kind() != "expression_statement" || body == nil || body.Kind() != "statement_block" {
		return false
	}
	fn := body.Parent()
	if fn == nil || fn.Kind() != "function_declaration" {
		return false
	}
	parent := fn.Parent()
	if parent != nil && parent.Kind() == "export_statement" {
		parent = parent.Parent()
	}
	if parent == nil || parent.Kind() != "program" {
		return false
	}
	for tail := n.NextNamedSibling(); tail != nil; tail = tail.NextNamedSibling() {
		if tail.Kind() != "expression_statement" {
			return false
		}
	}
	return true
}
