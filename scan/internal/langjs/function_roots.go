package langjs

import (
	"fmt"
	"maps"
	"slices"
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// functionRoots finds the dangerous calls that no entry reaches: in a GraphQL resolver, a
// gRPC method, a job, a hook, in any framework. It starts at these calls and goes up to
// the nearest function that the project does not call itself (function_uses.go). What the
// parameters of that function receive is outside data until the model says otherwise, so
// the entry has the limit function_origin_unread. A way up that ends in a known route
// gives the record to that route.
//
// It runs after all readers of entries and adds only records for calls that have none.
// No framework is named: .zazz/standards/general-detection.md.
func (s *moduleSet) functionRoots(out *analysis.AnalysisReport, selected []string) {
	if s.lookupOff {
		return // the search finds callers with the lookup
	}
	x := &rootSearch{set: s, out: out, uses: map[nodeKey]*functionUse{}, way: map[nodeKey]bool{}, seen: map[nodeKey]bool{}, made: map[nodeKey]*madeEntry{}, byID: map[string]*madeEntry{}, browser: map[*sourceModule]bool{}, have: map[string]bool{}, resolved: map[uintptr][]originRef{}, targets: map[string]map[nodeKey][]originRef{}}
	for _, file := range selected {
		if m := s.modules[file]; m != nil && !testPath(file) && !m.tree.RootNode().HasError() {
			x.files = append(x.files, m)
		}
	}
	for _, u := range out.Uses {
		x.have[dangerousCall(u)] = true
	}
	x.findKnown()
	open := x.unreached()
	for round := 0; len(open) > 0 && round < maxRootRounds && !x.full; round++ {
		open = x.up(open)
	}
	x.finish(open)
}

// maxFunctionRoots bounds the entries and the functions that are read for them. It is a
// variable so that a test can lower it.
var maxFunctionRoots = analysis.MaxFunctionEntries

const (
	// maxRootRounds bounds the way up from a dangerous call, in functions.
	maxRootRounds = 8
	// maxCallers bounds the callers of one function that are read.
	maxCallers = 32
)

// dangerousKinds are the records of a dangerous call. A field without a check, a log line
// or the HTML of an answer say little about a function that nobody knows.
var dangerousKinds = map[string]bool{"command_execution_candidate": true, "path_traversal_candidate": true, "sql_query_candidate": true, "nosql_query_candidate": true,
	"code_execution_candidate": true, "ssrf_candidate": true, "open_redirect_candidate": true, "prototype_write_candidate": true, "deserialization_candidate": true}

// serverKinds cannot happen in a browser, so the file is not asked.
var serverKinds = map[string]bool{"command_execution_candidate": true, "path_traversal_candidate": true, "sql_query_candidate": true, "nosql_query_candidate": true}

// rootSearch is the state of one search. A flow that holds it reads also the closures in
// a body, which the flow of a known entry leaves out.
type rootSearch struct {
	set       *moduleSet
	out       *analysis.AnalysisReport
	files     []*sourceModule
	have      map[string]bool // the dangerous calls with a record
	uses      map[nodeKey]*functionUse
	places    map[string][]originRef
	targets   map[string]map[nodeKey][]originRef
	importers map[*sourceModule][]importedAs
	resolved  map[uintptr][]originRef
	known     map[nodeKey]analysis.EntryPoint // by the body of the handler
	unread    []analysis.EntryPoint           // the entries whose handler is not read
	browser   map[*sourceModule]bool
	all       bool             // the first look, which reads every function
	seen      map[nodeKey]bool // the closures of the first look
	way       map[nodeKey]bool // the functions on the way up from a dangerous call
	made      map[nodeKey]*madeEntry
	byID      map[string]*madeEntry
	kept      []*madeEntry
	reads     int  // the functions that were read after the first look
	full      bool // the limit of entries or of functions to read is reached
}

// madeEntry is the entry of a function. It is added to the report with its first record.
type madeEntry struct {
	report     *analysis.AnalysisReport
	entry      analysis.EntryPoint
	invocation analysis.InvocationContext
	kept       bool
}

// openCall is a dangerous call without a record.
type openCall struct {
	key     string
	place   analysis.Span
	at      []originRef // the functions to look at next
	seen    map[nodeKey]bool
	way     []originRef // the functions that were looked at, the nearest first
	reached bool        // a root or a known entry leads to it
}

// dangerousCall identifies a call by its place, whatever entry reaches it.
func dangerousCall(u analysis.CandidateUse) string {
	return fmt.Sprintf("%s@%s:%d", u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte)
}

// unreached looks at each function once, as if all its parameters were outside data and
// without the functions that it calls. The families say what a dangerous call is, so
// there is no second list of operations here.
func (x *rootSearch) unreached() []*openCall {
	var open []*openCall
	x.all = true
	for _, m := range x.files {
		if x.inBrowser(m) && len(m.imports) == 0 && !loadsModules(m) {
			continue // a library for the browser, often a very large file
		}
		walkNodes(m.tree.RootNode(), func(n *sitter.Node) {
			if !aFunction(n) || functionAround(n) != nil {
				return
			}
			for _, u := range x.read(m, n, false) {
				key := dangerousCall(u)
				if x.have[key] || !x.counts(m, u) {
					continue
				}
				x.have[key] = true
				if sink := parse.NodeAt(m.tree.RootNode(), u.Sink.Span.StartByte, u.Sink.Span.EndByte); sink != nil {
					if fn := functionAround(sink); fn != nil {
						open = append(open, &openCall{key: key, place: u.Sink.Span, at: []originRef{{m: m, n: fn}}, seen: map[nodeKey]bool{}})
					}
				}
			}
		})
	}
	x.all = false
	for _, c := range open {
		delete(x.have, c.key)
	}
	return open
}

// counts reports a record of a dangerous call in code that does not run in a browser.
func (x *rootSearch) counts(m *sourceModule, u analysis.CandidateUse) bool {
	return dangerousKinds[u.Kind] && len(u.Dependencies) > 0 && (serverKinds[u.Kind] || !x.inBrowser(m))
}

// loadsModules reports a file with a call of require or import.
func loadsModules(m *sourceModule) bool {
	found := false
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		_, loads := moduleLoad(m, call)
		found = found || loads
	})
	return found
}

// inBrowser reports a file that says it is for the browser, or that uses its window or
// document.
func (x *rootSearch) inBrowser(m *sourceModule) bool {
	known, asked := x.browser[m]
	if !asked {
		known = reactClientModule(m)
		for _, name := range []string{"window", "document"} {
			for _, id := range m.identifiers(name) {
				known = known || len(x.set.nameDefs(m, id)) == 0
			}
		}
		x.browser[m] = known
	}
	return known
}

// up goes one step from each call to the functions that lead to it, reads those that are
// roots or handlers of known entries, and returns the calls that still have no record.
func (x *rootSearch) up(open []*openCall) []*openCall {
	units, order := map[nodeKey]originRef{}, []nodeKey{}
	for _, c := range open {
		var next []originRef
		for _, fn := range c.at {
			key := keyOf(fn.m, fn.n)
			if c.seen[key] {
				continue
			}
			c.seen[key], x.way[key] = true, true
			c.way = append(c.way, fn)
			u := x.use(fn.m, fn.n)
			_, known := x.entryOf(fn.m, fn.n)
			if known || u.root {
				c.reached = true
				for p := functionAround(fn.n); p != nil; p = functionAround(p) {
					fn.n = p
					x.way[keyOf(fn.m, p)] = true
				}
				if unit := keyOf(fn.m, fn.n); units[unit].n == nil {
					units[unit] = fn
					order = append(order, unit)
				}
			}
			if !known { // nothing above a handler says more about it
				next = append(next, u.next[:min(len(u.next), maxCallers)]...)
			}
		}
		if c.at = slices.DeleteFunc(next, func(r originRef) bool { return c.seen[keyOf(r.m, r.n)] }); len(c.at) == 0 && !c.reached {
			x.circle(c)
		}
	}
	wanted := map[string]bool{}
	for _, c := range open {
		wanted[c.key] = true
	}
	for _, unit := range order {
		if x.reads++; x.reads > maxFunctionRoots {
			x.full = true
		}
		if x.full {
			break
		}
		for _, u := range x.read(units[unit].m, units[unit].n, true) {
			if key := dangerousCall(u); wanted[key] && len(u.Dependencies) > 0 && x.keep(u) {
				delete(wanted, key)
				x.have[key] = true
			}
		}
	}
	return slices.DeleteFunc(open, func(c *openCall) bool { return !wanted[c.key] || len(c.at) == 0 && !x.full })
}

// circle makes the nearest function a root when all functions on the way call only each
// other, as one that calls itself does. Then the project starts none of them. One that
// nobody calls would be such a start, with the values that it gives.
func (x *rootSearch) circle(c *openCall) {
	var start originRef
	for _, fn := range c.way {
		u := x.use(fn.m, fn.n)
		if u.script || u.language || len(u.next) == 0 {
			return
		}
		if start.n == nil && !u.alone {
			start = fn
		}
	}
	if start.n != nil {
		x.use(start.m, start.n).root, c.reached, c.at = true, true, []originRef{start}
		delete(c.seen, keyOf(start.m, start.n))
	}
}

// keep adds the record, and with the first one its entry.
func (x *rootSearch) keep(u analysis.CandidateUse) bool {
	if u.EntryID == "" {
		return false
	}
	if e := x.byID[u.EntryID]; e != nil && !e.kept {
		if len(x.kept) >= maxFunctionRoots {
			x.full = true
			return false
		}
		e.kept = true
		x.kept = append(x.kept, e)
	}
	x.out.Uses = append(x.out.Uses, u)
	return true
}

// finish adds the entries that have a record. open are the calls that still have none.
func (x *rootSearch) finish(open []*openCall) {
	out := x.out
	for _, e := range x.kept {
		out.Entries = append(out.Entries, e.report.Entries...)
		out.Registrations = append(out.Registrations, e.report.Registrations...)
		out.DispatchBindings = append(out.DispatchBindings, e.report.DispatchBindings...)
		out.Callables = append(out.Callables, e.report.Callables...)
		out.InvocationContexts = append(out.InvocationContexts, e.report.InvocationContexts...)
	}
	if x.full && len(open) > 0 {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d dangerous calls that no known entry reaches have no record: the limit is %d functions", len(open), maxFunctionRoots), At: open[0].place})
	}
}

// read follows one function with the closures in it. What the flow stores for other
// entries is taken back: a record of another entry must not change because of it.
func (x *rootSearch) read(m *sourceModule, fn *sitter.Node, helpers bool) []analysis.CandidateUse {
	s := x.set
	defer func(restore func(), pending int) {
		restore()
		s.disclosurePending = s.disclosurePending[:pending]
	}(s.sharedFlowState(), len(s.disclosurePending))
	f := &flow{module: m, set: s, registration: m, env: map[string]value{}, facts: newInputFacts(), outside: x}
	if helpers {
		f.helpers = &helperExpansion{budget: 24, stack: map[string]bool{}}
	}
	f.enterClosure(fn, value{})
	return f.uses
}

// enterClosure reads a function that stands in the body, with the values around it. from
// is what the call works on that gets the function: the list of list.map(f).
func (f *flow) enterClosure(fn *sitter.Node, from value) {
	x, m, body := f.outside, f.module, fn.ChildByFieldName("body")
	key := keyOf(m, fn)
	if body == nil || x.all && x.seen[key] || !x.all && !x.way[key] {
		return
	}
	x.seen[key] = true
	child := *f
	child.env, child.uses, child.returns, child.conditions, child.work = maps.Clone(f.env), nil, nil, nil, 0
	child.context = append(slices.Clip(f.context), m.evidence("invoked_callable", body))
	child.gaps = slices.Clip(f.gaps)
	x.bind(&child, fn, from)
	child.statements(body)
	f.uses = append(f.uses, child.uses...)
}

// bind gives the parameters of a function their values. Those of a root hold outside
// data. A known entry stays the entry of what stands in its handler.
func (x *rootSearch) bind(f *flow, fn *sitter.Node, from value) {
	m, body := f.module, fn.ChildByFieldName("body")
	inputs := generalInputs(m, body)
	outside := x.all
	if !x.all {
		u := x.use(m, fn)
		entry, known := x.entryOf(m, fn)
		switch {
		case known:
			f.entry, outside = entry, true
			f.invocation = x.invocationOf(entry)
			f.gaps = append(f.gaps, entry.Gaps...)
			f.context = append(f.context, entry.Location)
		case f.entry.ID != "" && f.entry.Kind != analysis.FunctionEntryKind:
			if len(u.handed) > 0 {
				f.gaps = append(f.gaps, analysis.FunctionOrigin(parse.Span(m.file, fn)))
			}
		case u.root:
			e := x.make(m, fn, u, inputs)
			f.entry, f.invocation, outside = e.entry, e.invocation, true
			f.gaps = append(f.gaps, e.entry.Gaps...)
			f.context = append(append(f.context, e.entry.Location), u.handed...)
		}
	}
	for _, input := range inputs {
		f.env[input.Parameter] = from
	}
	if outside {
		requested := f.invocation.Inputs
		if f.entry.HTTP != nil && slices.ContainsFunc(requested, func(i analysis.InputBinding) bool { return i.Role == "http.request" }) && !nextFramework(f.entry.HTTP.Framework) {
			f.seedInvocation() // the fields of the request are known
			return
		}
		f.invocation.Inputs = inputs
		f.seedInvocation()
	}
}

func (x *rootSearch) make(m *sourceModule, fn *sitter.Node, u *functionUse, inputs []analysis.InputBinding) *madeEntry {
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
	handler := m.evidence("handler", fn.ChildByFieldName("body"))
	e.invocation = parse.RegisterInvocation(e.report, e.entry, &handler, "called_from_outside", inputs, e.entry.Gaps)
	x.made[key], x.byID[e.entry.ID] = e, e
	return e
}

// findKnown notes the entries that are there by the code of their handlers.
func (x *rootSearch) findKnown() {
	x.known = map[nodeKey]analysis.EntryPoint{}
	entries, bodies, read := map[string]analysis.EntryPoint{}, map[string]analysis.Span{}, map[string]bool{}
	for _, e := range x.out.Entries {
		entries[e.ID] = e
	}
	for _, c := range x.out.Callables {
		bodies[c.ID] = c.Definition.Span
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
