package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"strings"
)

type pathHandlerTarget struct {
	module *sourceModule
	node   *sitter.Node
	index  int
}

// pathHandler resolves an explicit local export list without widening the shared
// resolver's historical records. The export clause itself must name the binding.
func (s *moduleSet) pathHandler(m *sourceModule, h *sitter.Node) (*sourceModule, *sitter.Node) {
	if hm, body, _, _ := s.handler(m, h); body != nil {
		return hm, body.Parent()
	}
	if h == nil || h.Kind() != "identifier" || shadowed(h, h.Utf8Text(m.src), m.src) {
		return nil, nil
	}
	imp, ok := m.imports[h.Utf8Text(m.src)]
	if !ok || !strings.HasPrefix(imp.module, ".") || bindingReassigned(m, h.Utf8Text(m.src)) {
		return nil, nil
	}
	target := s.importModule(m, imp.module)
	if target == nil || target.tree.RootNode().HasError() {
		return nil, nil
	}
	root := target.tree.RootNode()
	for i := uint(0); i < root.NamedChildCount(); i++ {
		n := root.NamedChild(i)
		if n.Kind() != "export_statement" || n.ChildByFieldName("source") != nil {
			continue
		}
		for j := uint(0); j < n.NamedChildCount(); j++ {
			clause := n.NamedChild(j)
			if clause.Kind() != "export_clause" {
				continue
			}
			for k := uint(0); k < clause.NamedChildCount(); k++ {
				item := clause.NamedChild(k)
				name, alias := item.ChildByFieldName("name"), item.ChildByFieldName("alias")
				if name == nil {
					continue
				}
				exported := name.Utf8Text(target.src)
				if alias != nil {
					exported = alias.Utf8Text(target.src)
				}
				if exported == imp.name && !bindingReassigned(target, name.Utf8Text(target.src)) {
					if fn := target.funcs[name.Utf8Text(target.src)]; fn != nil {
						return target, fn
					}
				}
			}
		}
	}
	return nil, nil
}

// appendPathAcquisition merges a nonfinal Express stage's analysis into the
// shared report. Every family keeps its uses (SQL/command/XSS/…); path-only
// filtering was the pre-E4 gap that hid middleware sinks.
func appendPathAcquisition(out, extra *analysis.AnalysisReport) {
	if len(extra.Uses) == 0 {
		return
	}
	out.Entries = append(out.Entries, extra.Entries...)
	out.Registrations = append(out.Registrations, extra.Registrations...)
	out.DispatchBindings = append(out.DispatchBindings, extra.DispatchBindings...)
	out.Callables = append(out.Callables, extra.Callables...)
	out.InvocationContexts = append(out.InvocationContexts, extra.InvocationContexts...)
	out.Uses = append(out.Uses, extra.Uses...)
}
