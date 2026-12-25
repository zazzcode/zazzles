package langjs

import (
	"maps"
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (x *rootSearch) make(m *sourceModule, fn *sitter.Node, u *functionUse, inputs []analysis.InputBinding, extra ...analysis.Gap) *madeEntry {
	key := keyOf(m, fn)
	if e := x.made[key]; e != nil {
		return e
	}
	name, constructor := callableName(m, fn)
	if constructor {
		name = "new " + name
	} else if class := fn.Parent(); fn.Kind() == "method_definition" && class.Kind() == "class_body" {
		if id := class.Parent().ChildByFieldName("name"); id != nil {
			name = id.Utf8Text(m.src) + "." + name
		}
	}
	location := m.evidence("function_definition", fn)
	instance := m.file + ":" + m.hash
	e := &madeEntry{report: &analysis.AnalysisReport{}, entry: analysis.NewFunctionEntry(parse.SnapshotID("entry", location, instance, "function"), instance, name, location, u.handed, u.calls)}
	e.entry.Gaps = append(e.entry.Gaps, extra...)
	handler := m.evidence("handler", fn.ChildByFieldName("body"))
	e.invocation = parse.RegisterInvocation(e.report, e.entry, &handler, "called_from_outside", inputs, e.entry.Gaps)
	x.made[key], x.byID[e.entry.ID] = e, e
	return e
}

// findKnown notes the entries that are there by the code of their handlers.
func (x *rootSearch) findKnown() {
	x.known = map[nodeKey]analysis.EntryPoint{}
	entries, bodies, read := map[string]analysis.EntryPoint{}, map[string]analysis.Span{}, map[string]bool{}
	form, formOnly := map[string]bool{}, map[string]bool{}
	for _, e := range x.out.Entries {
		entries[e.ID] = e
		form[e.ID] = e.HTTP != nil && e.HTTP.Framework == generalFramework
	}
	// Only a handler that routes known by their form alone have is described by its whole
	// function (describeHandler, the same condition); any other keeps its body.
	for _, b := range x.out.DispatchBindings {
		only, seen := formOnly[b.CallableID]
		formOnly[b.CallableID] = (only || !seen) && form[b.EntryID]
	}
	for _, c := range x.out.Callables {
		bodies[c.ID] = c.Definition.Span
		if formOnly[c.ID] {
			bodies[c.ID] = x.handlerBody(c.Definition.Span)
		}
	}
	for _, b := range x.out.DispatchBindings {
		if at, ok := bodies[b.CallableID]; ok {
			read[b.EntryID] = true
			if key := (nodeKey{at.File, uint(at.StartByte)}); x.known[key].ID == "" {
				x.known[key] = entries[b.EntryID]
			}
		}
	}
	for _, e := range x.out.Entries {
		if !read[e.ID] && e.Kind != "browser" {
			x.unread = append(x.unread, e)
		}
	}
	// The smallest place around a function is the best answer.
	sort.SliceStable(x.unread, func(i, j int) bool {
		a, b := x.unread[i].Location.Span, x.unread[j].Location.Span
		return a.EndByte-a.StartByte < b.EndByte-b.StartByte
	})
}

// handlerBody is the span by which a handler is known: its body. The handler of a route
// that is known by its form only is described by its whole function (describeHandler), so
// that the question about who calls it shows the function with its name; it is still known
// by its body here, and so gets no record of its own beside the route's. Any other handler
// is described by its body already, and a body can itself be a function
// ((req, res) => function inner(x) {...}), so it must not be mapped.
func (x *rootSearch) handlerBody(at analysis.Span) analysis.Span {
	m := x.set.modules[at.File]
	if m == nil || at.EndByte <= at.StartByte || at.EndByte > len(m.src) {
		return at
	}
	n := m.tree.RootNode().NamedDescendantForByteRange(uint(at.StartByte), uint(at.EndByte))
	if n == nil || !aFunction(n) || n.StartByte() != uint(at.StartByte) || n.EndByte() != uint(at.EndByte) {
		return at
	}
	if body := n.ChildByFieldName("body"); body != nil {
		at.StartByte, at.EndByte = int(body.StartByte()), int(body.EndByte())
	}
	return at
}

// entryOf returns the known entry of a function: the one that it is the handler of, or one
// whose handler was not read and that the function stands in.
func (x *rootSearch) entryOf(m *sourceModule, fn *sitter.Node) (analysis.EntryPoint, bool) {
	body := fn.ChildByFieldName("body")
	if body == nil {
		return analysis.EntryPoint{}, false
	}
	if e, ok := x.known[keyOf(m, body)]; ok {
		return e, true
	}
	for _, e := range x.unread {
		if at := e.Location.Span; e.HTTP != nil && at.File == m.file && uint(at.StartByte) <= fn.StartByte() && fn.EndByte() <= uint(at.EndByte) && len(parameterPatterns(fn)) > 0 {
			return e, true
		}
		if e.GraphQL != nil && resolverOf(m, fn, e.GraphQL.Type, e.GraphQL.Field) {
			return e, true
		}
	}
	return analysis.EntryPoint{}, false
}

// resolverOf reports a function that stands at type and field of a resolver map.
func resolverOf(m *sourceModule, fn *sitter.Node, of, field string) bool {
	name, _ := callableName(m, fn)
	holder := fn.Parent()
	if holder != nil && holder.Kind() == "pair" {
		holder = holder.Parent()
	}
	if name != field || holder == nil || holder.Kind() != "object" || holder.Parent() == nil {
		return false
	}
	name, _ = callableName(m, holder) // the name that the object stands at
	return name == of
}

func (x *rootSearch) invocationOf(e analysis.EntryPoint) analysis.InvocationContext {
	for _, c := range x.out.InvocationContexts {
		if c.EntryID == e.ID {
			return c
		}
	}
	return analysis.InvocationContext{EntryID: e.ID}
}

// keepSQLText keeps what the SQL text records of the readers of entries hold. A known
// entry that is read again makes the same records, with the same ids, in another setting;
// the picker keeps the first ones, so their SQL text stays too.
func (s *moduleSet) keepSQLText() func() {
	s.sqlText.mu.Lock()
	saved := maps.Clone(s.sqlText.infos)
	s.sqlText.mu.Unlock()
	return func() {
		s.sqlText.mu.Lock()
		defer s.sqlText.mu.Unlock()
		for id, info := range saved {
			s.sqlText.infos[id] = info
		}
	}
}
