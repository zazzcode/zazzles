package langpy

import (
	"fmt"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// find returns the function or class behind a name. The second reading of a registration, in
// starRoutes, looks through import * too.
func (g *generalReader) find(m *pythonModule, n *sitter.Node) (pythonDefinition, bool) {
	d, ok := g.set.definition(m, n)
	if ok || !g.stars {
		return d, ok
	}
	found := g.set.starredAt(m, n)
	d = found.pythonDefinition
	return d, found.star && d.node != nil && (d.node.Kind() == "function_definition" || d.node.Kind() == "class_definition" || d.node.Kind() == "lambda")
}

// starRoutes reads the registrations again that have no handler, now through import *. Every
// other record is finished, so none of them can change. An entry that said that the handler
// is not read gives way to the one with the handler.
func (s *pythonSet) starRoutes(out *analysis.AnalysisReport, g *generalReader) error {
	if !s.hasStars || followStarsOff {
		return nil
	}
	g.stars, g.further = true, nil
	before, gaps := len(g.routes), len(s.gaps)
	found, replaced := map[analysis.Span][]generalHandler{}, map[analysis.Span]bool{}
	for _, p := range g.unhandled {
		s.contain("finding handlers through import *", p.module, func() {
			at := parse.Span(p.module.file, p.node)
			found[at] = slices.DeleteFunc(g.handlersIn(p.module, operandsOf(p.node)), func(h generalHandler) bool { return h.node == nil })
			replaced[at] = len(found[at]) > 0
		})
	}
	// The entries that go make room in the limit of routes.
	g.unread = slices.DeleteFunc(g.unread, func(r pythonRoute) bool { return replaced[r.route.Registration] })
	for _, p := range g.unhandled {
		verbs := verbTexts(p.module, operandsOf(p.node))
		if p.node.Kind() == "call" {
			verbs = methodsOfCall(p.module, p.node)
		}
		g.add(p.module, p.node, p.paths, verbs, found[parse.Span(p.module.file, p.node)])
	}
	defer func() {
		for _, gap := range s.gaps[gaps:] {
			if gap.Kind == "work_limit" || gap.Kind == "python_analysis_failed" {
				out.Gaps = append(out.Gaps, gap)
			}
		}
	}()
	routes := append(slices.Clone(g.routes[before:]), g.further...)
	if g.full {
		// At the limit an entry goes only when another one stands in its place.
		for at := range replaced {
			replaced[at] = slices.ContainsFunc(routes, func(r pythonRoute) bool { return r.route.Registration == at })
		}
	}
	g.dropRead(out)
	dropUnhandled(out, replaced)
	s.noteEntries(routes) // as generalEntries does
	files := map[string]bool{}
	for _, file := range s.text.Files() {
		files[file] = true
	}
	uses := len(out.Uses)
	for _, r := range routes {
		s.analyzeEntry(out, r)
	}
	if err := s.browserTemplates(out, files); err != nil {
		return err
	}
	added := &analysis.AnalysisReport{Entries: out.Entries, InvocationContexts: out.InvocationContexts, Uses: out.Uses[uses:]}
	s.linkStorage(added)
	parse.AssembleXSSClaims(added)
	s.assemblePythonInputs(added)
	return nil
}

// dropUnhandled takes out the entries without a handler at these registrations. Such an entry
// is never read, so it has no record.
func dropUnhandled(out *analysis.AnalysisReport, at map[analysis.Span]bool) {
	gone := map[string]bool{}
	out.Entries = slices.DeleteFunc(out.Entries, func(e analysis.EntryPoint) bool {
		if at[e.Location.Span] && slices.ContainsFunc(e.Gaps, func(g analysis.Gap) bool { return g.Kind == "unresolved_handler" }) {
			gone[e.ID] = true
		}
		return gone[e.ID]
	})
	out.Registrations = slices.DeleteFunc(out.Registrations, func(r analysis.EntryRegistration) bool { return gone[r.EntryID] })
	out.DispatchBindings = slices.DeleteFunc(out.DispatchBindings, func(b analysis.DispatchBinding) bool { return gone[b.EntryID] })
	out.InvocationContexts = slices.DeleteFunc(out.InvocationContexts, func(c analysis.InvocationContext) bool { return gone[c.EntryID] })
}

// dropRead takes out the notes "this registration is not read" that are no longer true.
func (g *generalReader) dropRead(out *analysis.AnalysisReport) {
	out.Gaps = slices.DeleteFunc(out.Gaps, func(gap analysis.Gap) bool {
		return (gap.Kind == "python_registration_unresolved" || gap.Kind == "dynamic_path") && g.read["now:"+fmt.Sprintf("%s:%d", gap.At.File, gap.At.StartByte)]
	})
}

// doubtHandlers gives an entry the limit of an uncertain import when a later import * can
// replace the handler of its registration, or a function around it. The entry keeps the
// handler that it has.
func (s *pythonSet) doubtHandlers(out *analysis.AnalysisReport, routes []pythonRoute) {
	if !s.hasStars {
		return
	}
	doubt := map[analysis.Span]analysis.Gap{}
	for _, r := range routes {
		m, at := r.registeredIn(), r.decorator
		if at == nil || len(m.stars) == 0 || at.Kind() != "call" && at.Kind() != "tuple" {
			continue
		}
		for _, item := range operandsOf(at) {
			pyWalk(item, func(n *sitter.Node) {
				if d, ok := s.definition(m, n); ok && n.Kind() != "lambda" {
					if found := s.starredAt(m, n); found.star && found.node != nil && found.node.Id() != d.node.Id() {
						doubt[r.route.Registration] = importGap(pyText(m, n), parse.Span(m.file, n))
					}
				}
			})
		}
	}
	for i := range out.Entries {
		if gap, ok := doubt[out.Entries[i].Location.Span]; ok {
			out.Entries[i].Gaps = pythonMergeGaps(out.Entries[i].Gaps, []analysis.Gap{gap})
		}
	}
}

// operandsOf returns what a call or a row of a table hands over.
func operandsOf(n *sitter.Node) []*sitter.Node {
	if n.Kind() == "tuple" {
		return tupleItems(n)
	}
	return callOperands(n)
}

func tupleItems(n *sitter.Node) []*sitter.Node {
	var items []*sitter.Node
	for i := uint(0); i < n.NamedChildCount(); i++ {
		items = append(items, n.NamedChild(i))
	}
	return items
}
