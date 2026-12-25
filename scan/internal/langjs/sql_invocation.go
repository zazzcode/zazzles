package langjs

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The provisional use ID identifies the entry and operation. Distinct calls
// can reach it before check assembly, even through the same inner call.
type sqlTextKey struct{ id, path string }

func sqlTextKeyFor(id string, calls []analysis.Evidence) sqlTextKey {
	var key strings.Builder
	for _, call := range calls {
		sp := call.Span
		fmt.Fprintf(&key, "/%q:%d:%d", sp.File, sp.StartByte, sp.EndByte)
	}
	return sqlTextKey{id: id, path: key.String()}
}

func sqlHelperCalls(use analysis.CandidateUse) []analysis.Evidence {
	var calls []analysis.Evidence
	for _, e := range use.Context {
		if e.Kind == "helper_call" {
			calls = append(calls, e)
		}
	}
	return calls
}

func (s *moduleSet) sqlInvocationSources(use *analysis.CandidateUse, info *sqlTextInfo) {
	calls := info.calls
	if len(calls) == 0 {
		return
	}
	refs := append([]analysis.Span{}, info.defs...)
	for _, e := range use.Context {
		if e.Kind == "route_registration" {
			refs = append(refs, e.Span)
		}
	}
	parse.SQLInvocationSources(use, calls, refs, s.sqlSourceFile)
}

// Read the specific export for a name bound by a local import. Reuse the
// same lookup for imported helpers, checks and receiver initializers.
func (s *moduleSet) sqlImports(m *sourceModule, n *sitter.Node) ([]analysis.Span, bool) {
	if !sqlNameRead(n) {
		return nil, false
	}
	imp, ok := m.imports[n.Utf8Text(m.src)]
	if !ok {
		return nil, false
	}
	defs := s.nameDefs(m, n)
	if len(defs) != 1 || !sameNode(defs[0].at, imp.declaration) {
		return nil, false
	}
	target := s.importModule(m, imp.module)
	if target == nil || target == m || imp.name == "*" {
		return nil, false
	}
	var refs []analysis.Span
	for _, r := range s.exportRefs(target, imp.name, 0) {
		if r.m != nil && r.n != nil {
			refs = append(refs, parse.Span(r.m.file, r.n))
		}
	}
	return refs, len(refs) != 1
}

// Reads of module object properties may depend on writes outside the
// initializer. A parameter or local of the same name is a separate object.
func (s *moduleSet) sqlMembers(m *sourceModule, n *sitter.Node) ([]*sitter.Node, bool) {
	obj := n.ChildByFieldName("object")
	if obj == nil || obj.Kind() != "identifier" {
		return nil, false
	}
	for _, d := range s.nameDefs(m, obj) {
		if d.param != nil || d.at != nil && enclosingFunction(d.at) != nil {
			return nil, false
		}
	}
	text := n.Utf8Text(m.src)
	writes := m.bindingWrites()
	if !writes.written[text] {
		return nil, false
	}
	var nodes []*sitter.Node
	for _, lhs := range writes.targets {
		if lhs.Utf8Text(m.src) == text && enclosingFunction(lhs) == nil {
			nodes = append(nodes, lhs)
		}
	}
	return nodes, len(nodes) > 1
}

func (s *moduleSet) sqlSourceFile(file string) parse.SQLSourceFile {
	m := s.modules[file]
	if m == nil {
		return parse.SQLSourceFile{}
	}
	return parse.SQLSourceFile{
		Root:           m.tree.RootNode(),
		Evidence:       m.evidence,
		TrailingBranch: sqlTrailingBranch,
		Imported:       func(n *sitter.Node) ([]analysis.Span, bool) { return s.sqlImports(m, n) },
		Bindings: func(n *sitter.Node) ([]*sitter.Node, bool) {
			if n.Kind() == "member_expression" {
				return s.sqlMembers(m, n)
			}
			if !sqlNameRead(n) {
				return nil, false
			}
			defs := s.nameDefs(m, n)
			var nodes []*sitter.Node
			for _, d := range defs {
				if d.at != nil {
					nodes = append(nodes, d.at)
				} else if d.ref.n != nil {
					nodes = append(nodes, d.ref.n)
				}
			}
			// Local assignments are already visible in their enclosing
			// handler. Only competing external declarations need a limit.
			competing := len(defs) > 1
			if competing && len(nodes) > 0 {
				local := enclosingFunction(n)
				if local != nil {
					competing = false
					for _, node := range nodes {
						competing = competing || !sameNode(enclosingFunction(node), local)
					}
				}
			}
			return nodes, competing
		},
	}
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
