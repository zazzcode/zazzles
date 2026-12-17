package langjs

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// functionRoots finds the functions that the project does not call itself and that reach a
// dangerous call: a GraphQL resolver, a gRPC method, a job, a hook, in any framework. It
// starts at every dangerous call, also one that a route already records, and goes up to the
// roots and the known entries that lead to it (function_uses.go). What the parameters of a
// root receive is outside data until the model says otherwise, so its entry has the limit
// function_origin_unread. A record picker (function_records.go) decides which records stay:
// each root keeps its own record at a call unless a record of another entry carries the same
// values, and at most recordsPerCall roots keep one; a work_limit gap counts the others. A
// call that a root or an entry leads to but whose way was not read (a limit of the way up, a
// call by .call or .apply, a helper that is not followed) is read in its own function, with
// a work_limit gap, so that no such call stays silent. A function of the project that a
// call of the language gets by its name (forEach(handle), setTimeout(later, 10, f)) is read
// as a call of the function around that place, and a call from code for the browser is a
// call from outside. A function that only code for the browser uses is code for the browser
// (browserCode). A function handed to a package is a root wherever it stands, also in the
// handler of a known entry (ownRoot).
//
// It runs after all readers of entries. No framework is named:
// .zazz/standards/general-detection.md.
func (s *moduleSet) functionRoots(out *analysis.AnalysisReport, selected []string) {
	if s.lookupOff {
		return // the search finds callers with the lookup
	}
	x := &rootSearch{set: s, out: out, uses: map[nodeKey]*functionUse{}, way: map[nodeKey]bool{}, seen: map[nodeKey]bool{}, made: map[nodeKey]*madeEntry{}, byID: map[string]*madeEntry{},
		browser: map[*sourceModule]bool{}, browserFns: map[nodeKey]bool{}, started: map[string]*openCall{}, resolved: map[uintptr][]originRef{}, targets: map[string]map[nodeKey][]originRef{},
		read1: map[nodeKey]bool{}, stale: map[nodeKey]bool{}, followed: map[nodeKey]map[placeKey]bool{}, sinks: map[placeKey]bool{}, entering: map[nodeKey]bool{}, names: map[nodeKey][]string{}, refs: map[nodeKey]originRef{},
		declared: map[nodeKey]map[string][]*sitter.Node{}}
	for _, file := range selected {
		if m := s.modules[file]; m != nil && !testPath(file) && !m.tree.RootNode().HasError() {
			x.files = append(x.files, m)
		}
	}
	defer s.cacheScopes()()
	defer s.keepSQLText()()
	x.pick = newRecordPicker(out)
	x.findKnown()
	calls := x.unreached()
	open := slices.Clone(calls)
	for round := 1; len(open) > 0 && round <= maxRootRounds && !x.full; round++ {
		open = x.up(open, round)
	}
	for _, c := range open {
		c.cut = fmt.Sprintf("the way up from this call is longer than %d functions", maxRootRounds)
	}
	x.unfollowed(calls)
	x.finish(calls)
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

// dangerousKind reports the records that a function root can give: every kind but a field
// without a check and a log line that holds nothing sensitive, as in Python.
func dangerousKind(u analysis.CandidateUse) bool {
	switch u.Kind {
	case "input_validation_candidate":
		return false
	case "log_sink_candidate":
		return len(u.SensitiveFieldEntries) > 0 || slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "log_protocol_credential" })
	}
	return true
}

// serverKinds cannot happen in a browser, so the file is not asked.
var serverKinds = map[string]bool{"command_execution_candidate": true, "path_traversal_candidate": true, "sql_query_candidate": true, "nosql_query_candidate": true}

// rootSearch is the state of one search. A flow that holds it reads also the closures in
// a body, which the flow of a known entry leaves out.
type rootSearch struct {
	set       *moduleSet
	out       *analysis.AnalysisReport
	files     []*sourceModule
	started   map[string]*openCall // the dangerous calls, by dangerousCall
	uses      map[nodeKey]*functionUse
	places    map[string][]originRef
	targets   map[string]map[nodeKey][]originRef
	importers map[*sourceModule][]importedAs
	resolved  map[uintptr][]originRef
	known     map[nodeKey]analysis.EntryPoint // by the body of the handler
	unread    []analysis.EntryPoint           // the entries whose handler is not read
	browser   map[*sourceModule]bool
	// browserFns are the functions that only code for the browser uses (browserCode).
	browserFns map[nodeKey]bool
	all        bool             // the first look, which reads every function
	seen       map[nodeKey]bool // the closures of the first look
	way        map[nodeKey]bool // the functions on the way up from a dangerous call
	made       map[nodeKey]*madeEntry
	byID       map[string]*madeEntry
	pick       *recordPicker
	reads      int  // the functions that were read after the first look
	full       bool // the limit of entries or of functions to read is reached
	// read1 are the functions that were read as a whole; stale those of them in which a
	// function came on the way after the read.
	read1, stale map[nodeKey]bool
	// followed are, by the function read, the dangerous calls that its flow came to.
	followed map[nodeKey]map[placeKey]bool
	// sinks are the places of the dangerous calls; reached collects those that the flow
	// being read comes to.
	sinks   map[placeKey]bool
	reached map[placeKey]bool
	// forced is the function read for calls that no read way came to (unfollowed).
	forced *forcedRead
	// entering are the functions handed to the language that the flow is in.
	entering map[nodeKey]bool
	names    map[nodeKey][]string  // the names in a function (namesIn)
	refs     map[nodeKey]originRef // the functions that were read as a whole
	// declared are, by function, the statements in it that declare a name (aroundContext).
	declared map[nodeKey]map[string][]*sitter.Node
}

// placeKey is the place of a node.
type placeKey struct {
	file       string
	start, end int
}

func spanPlace(at analysis.Span) placeKey { return placeKey{at.File, at.StartByte, at.EndByte} }

// forcedRead is a function read as an entry of its own, with the limit that says why.
type forcedRead struct {
	key nodeKey
	gap analysis.Gap
}

// madeEntry is the entry of a function. It is added to the report with its first record.
type madeEntry struct {
	report     *analysis.AnalysisReport
	entry      analysis.EntryPoint
	invocation analysis.InvocationContext
}

// openCall is a dangerous call.
type openCall struct {
	key     string
	place   analysis.Span
	fn      originRef   // the function around it
	at      []originRef // the functions to look at next
	seen    map[nodeKey]bool
	way     []originRef // the functions that were looked at, the nearest first
	reached bool        // a root or a known entry leads to it
	// units are the functions read for it: roots and handlers of known entries, as a whole.
	units []nodeKey
	// cut says why its way up was not read to its end; "" when it was.
	cut string
	// unread counts the callers that the limit maxCallers left out on its way up.
	unread int
}

// dangerousCall identifies a call by its place, whatever entry reaches it.
func dangerousCall(u analysis.CandidateUse) string {
	return fmt.Sprintf("%s@%s:%d", u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte)
}

// unreached looks at each function once, as if all its parameters were outside data and
// without the functions that it calls. The families say what a dangerous call is, so
// there is no second list of operations here. It returns every dangerous call, also one
// that a route records.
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
				if x.started[key] != nil {
					continue
				}
				if sink := parse.NodeAt(m.tree.RootNode(), u.Sink.Span.StartByte, u.Sink.Span.EndByte); sink != nil {
					if fn := functionAround(sink); fn != nil && x.counts(m, fn, u) {
						c := &openCall{key: key, place: u.Sink.Span, fn: originRef{m: m, n: fn}, at: []originRef{{m: m, n: fn}}, seen: map[nodeKey]bool{}}
						x.started[key], x.sinks[spanPlace(u.Sink.Span)] = c, true
						open = append(open, c)
					}
				}
			}
		})
	}
	x.all = false
	return open
}

// counts reports a record of a dangerous call in code that does not run in a browser.
func (x *rootSearch) counts(m *sourceModule, fn *sitter.Node, u analysis.CandidateUse) bool {
	return dangerousKind(u) && len(u.Dependencies) > 0 && (serverKinds[u.Kind] || !x.browserCode(m, fn))
}

// browserCode reports code for the browser: a file that says so, or a function, or one
// around it, that only code for the browser uses, as the shared lib/api.ts wrappers of
// fetch that only 'use client' files call. A function that nothing in the project uses
// keeps the rule of its file; a known entry, such as a server action, is no browser code.
func (x *rootSearch) browserCode(m *sourceModule, fn *sitter.Node) bool {
	if x.inBrowser(m) {
		return true
	}
	for ; fn != nil; fn = functionAround(fn) {
		key := keyOf(m, fn)
		known, asked := x.browserFns[key]
		if !asked {
			x.browserFns[key] = false // a function that its own users reach again is not
			known = x.usedInBrowser(m, fn)
			x.browserFns[key] = known
		}
		if known {
			return true
		}
	}
	return false
}

// usedInBrowser reports a function each of whose uses stands in code for the browser.
func (x *rootSearch) usedInBrowser(m *sourceModule, fn *sitter.Node) bool {
	if _, known := x.entryOf(m, fn); known {
		return false
	}
	u := x.use(m, fn)
	if len(u.users) == 0 {
		return false
	}
	for _, at := range u.users {
		if at.n == nil && !x.inBrowser(at.m) || at.n != nil && !x.browserCode(at.m, at.n) {
			return false
		}
	}
	return true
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

// inBrowser reports a file for the browser: one that says so with 'use client', or a plain
// script of the browser, which uses its window or document and loads no module. A file
// that loads modules runs on the server too, also when it checks for a window
// (typeof window === 'undefined'), imports react or next/navigation, or hands a function to
// a headless browser (page.evaluate(() => document.title)).
func (x *rootSearch) inBrowser(m *sourceModule) bool {
	known, asked := x.browser[m]
	if !asked {
		known = moduleDirective(m) == "use client"
		if !known && len(m.imports) == 0 && !loadsModules(m) {
			for _, name := range []string{"window", "document"} {
				for _, id := range m.identifiers(name) {
					known = known || len(x.set.nameDefs(m, id)) == 0
				}
			}
		}
		x.browser[m] = known
	}
	return known
}

// onWay notes a function on the way up from a dangerous call. A function read before
// without it is read again.
func (x *rootSearch) onWay(m *sourceModule, fn *sitter.Node) {
	if key := keyOf(m, fn); !x.way[key] {
		x.way[key] = true
		if unit := keyOf(m, outermost(fn)); x.read1[unit] {
			x.stale[unit] = true
		}
	}
}

// outermost is the function that a function stands in, or itself.
func outermost(fn *sitter.Node) *sitter.Node {
	for p := functionAround(fn); p != nil; p = functionAround(p) {
		fn = p
	}
	return fn
}

// up goes one step from each call to the functions that lead to it, reads those that are
// roots or handlers of known entries, and returns the calls whose way goes on.
func (x *rootSearch) up(open []*openCall, round int) []*openCall {
	units, order, callsOf := map[nodeKey]originRef{}, []nodeKey{}, map[nodeKey][]*openCall{}
	for _, c := range open {
		var next []originRef
		for _, fn := range c.at {
			key := keyOf(fn.m, fn.n)
			if c.seen[key] {
				continue
			}
			c.seen[key] = true
			x.onWay(fn.m, fn.n)
			c.way = append(c.way, fn)
			u := x.use(fn.m, fn.n)
			if u.unresolved && c.cut == "" {
				c.cut = "a private method that its class names, but whose call was not resolved to it"
			}
			_, known := x.entryOf(fn.m, fn.n)
			if known || u.root {
				c.reached = true
				for p := functionAround(fn.n); p != nil; p = functionAround(p) {
					fn.n = p
					x.onWay(fn.m, p)
				}
				unit := keyOf(fn.m, fn.n)
				x.refs[unit] = fn
				if !slices.Contains(c.units, unit) {
					c.units = append(c.units, unit)
					callsOf[unit] = append(callsOf[unit], c)
				}
				if units[unit].n == nil {
					units[unit] = fn
					order = append(order, unit)
				}
			}
			if !known { // nothing above a handler says more about it
				if len(u.next) > maxCallers {
					if c.cut == "" {
						c.cut = fmt.Sprintf("a function on the way up from this call has %d callers; the first %d were read", len(u.next), maxCallers)
					}
					c.unread += len(u.next) - maxCallers
				}
				next = append(next, u.next[:min(len(u.next), maxCallers)]...)
			}
		}
		if c.at = slices.DeleteFunc(next, func(r originRef) bool { return c.seen[keyOf(r.m, r.n)] }); len(c.at) == 0 && !c.reached {
			x.circle(c)
		}
	}
	stale := slices.SortedFunc(maps.Keys(x.stale), func(a, b nodeKey) int { return cmp.Or(cmp.Compare(a.file, b.file), cmp.Compare(a.at, b.at)) })
	for _, unit := range stale { // a function came on the way in one that was read
		if units[unit].n == nil {
			if ref, ok := x.unitRef(unit); ok {
				units[unit] = ref
				order = append(order, unit)
			}
		}
	}
	for _, unit := range order {
		if x.read1[unit] && !x.stale[unit] || x.knownRead(unit, callsOf[unit]) {
			continue
		}
		if x.reads++; x.reads > maxFunctionRoots {
			x.full = true
			break
		}
		x.readUnit(units[unit], 0, round)
	}
	return slices.DeleteFunc(open, func(c *openCall) bool { return len(c.at) == 0 })
}

// unitRef is the function of a key that was on a way.
func (x *rootSearch) unitRef(key nodeKey) (originRef, bool) {
	ref, ok := x.refs[key]
	return ref, ok
}

// knownRead reports the handler of a known entry whose records are there already: each
// call that it leads to has a record of that entry. Its flow came to them.
func (x *rootSearch) knownRead(unit nodeKey, calls []*openCall) bool {
	if x.read1[unit] {
		return false
	}
	ref, ok := x.unitRef(unit)
	if !ok {
		return false
	}
	entry, known := x.entryOf(ref.m, ref.n)
	if !known || len(calls) == 0 {
		return false
	}
	for _, c := range calls {
		if !slices.ContainsFunc(x.pick.existing[c.key], func(u analysis.CandidateUse) bool { return u.EntryID == entry.ID }) {
			return false
		}
		// A function in the handler that a package gets is a root of its own (ownRoot).
		if slices.ContainsFunc(c.way, func(fn originRef) bool {
			u := x.use(fn.m, fn.n)
			return u.root && u.passed && fn.m == ref.m && fn.n.StartByte() > ref.n.StartByte() && fn.n.EndByte() <= ref.n.EndByte()
		}) {
			return false
		}
	}
	followed := x.followedBy(unit)
	for _, c := range calls {
		followed[spanPlace(c.place)] = true
	}
	return true
}

func (x *rootSearch) followedBy(unit nodeKey) map[placeKey]bool {
	if x.followed[unit] == nil {
		x.followed[unit] = map[placeKey]bool{}
	}
	return x.followed[unit]
}

// readUnit reads a function as a whole and gives its records to the picker. phase 0 is a
// root or a known entry, phase 1 a function read for a call that no read way came to.
func (x *rootSearch) readUnit(fn originRef, phase, round int) {
	key := keyOf(fn.m, fn.n)
	x.read1[key], x.refs[key] = true, fn
	delete(x.stale, key)
	x.reached = map[placeKey]bool{}
	uses := x.read(fn.m, fn.n, true)
	followed := x.followedBy(key)
	for at := range x.reached {
		followed[at] = true
	}
	x.reached = nil
	browser := x.browserCode(fn.m, fn.n)
	for _, u := range uses {
		followed[spanPlace(u.Sink.Span)] = true
		if x.started[dangerousCall(u)] == nil || u.EntryID == "" || !dangerousKind(u) || len(u.Dependencies) == 0 {
			continue
		}
		if browser && !serverKinds[u.Kind] {
			continue // a function that only code for the browser uses, on a way that other code uses too
		}
		x.pick.add(u, phase, round, !inSpan(u.Sink.Span, parse.Span(fn.m.file, fn.n)))
	}
}

// note marks a dangerous call that the flow being read comes to.
func (x *rootSearch) note(m *sourceModule, n *sitter.Node) {
	if at := (placeKey{m.file, int(n.StartByte()), int(n.EndByte())}); x.sinks[at] {
		x.reached[at] = true
	}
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

// unfollowed reads, in its own function, each dangerous call that a root or a known entry
// leads to but whose way was not read: the way up was cut by a limit, or the flow of a
// function that the way found did not come to the call (a call by .call or .apply, a helper
// beyond the limit or not resolved). Its record has a work_limit gap, so the model is told.
func (x *rootSearch) unfollowed(calls []*openCall) {
	why := map[nodeKey]string{}
	var fns []originRef
	wanted := map[placeKey]bool{}
	for _, c := range calls {
		reason := c.cut
		for _, unit := range c.units {
			if reason == "" && !x.followed[unit][spanPlace(c.place)] {
				reason = "an entry leads to this function, but its value flow did not come to the dangerous call: a call by .call or .apply, a helper that is not followed or beyond the limit"
			}
		}
		if reason == "" {
			continue
		}
		wanted[spanPlace(c.place)] = true
		key := keyOf(c.fn.m, c.fn.n)
		if _, ok := why[key]; !ok {
			why[key] = reason
			fns = append(fns, c.fn)
		}
	}
	for _, fn := range fns {
		if x.full {
			return
		}
		if x.reads++; x.reads > maxFunctionRoots {
			x.full = true
			return
		}
		key := keyOf(fn.m, fn.n)
		x.onWay(fn.m, fn.n)
		x.forced = &forcedRead{key: key, gap: analysis.Gap{Kind: "work_limit", Detail: why[key], At: parse.Span(fn.m.file, fn.n)}}
		before := len(x.pick.found)
		x.readUnit(fn, 1, 0)
		x.forced = nil
		// Only the calls that no read way came to: the others have their records.
		x.pick.found = slices.DeleteFunc(x.pick.found, func(f foundRecord) bool {
			return f.n >= before && !wanted[spanPlace(f.use.Sink.Span)]
		})
	}
}

// finish adds the chosen records with their entries, and the gaps of the limits.
func (x *rootSearch) finish(calls []*openCall) {
	out := x.out
	chosen, over := x.pick.commit()
	kept, keptOrder := map[string]bool{}, []string{}
	recorded, skipped := map[string]bool{}, 0 // the calls with a record; the records left out
	var skippedAt analysis.Span
	for _, u := range chosen {
		if e := x.byID[u.EntryID]; e != nil && !kept[u.EntryID] {
			if len(kept) >= maxFunctionRoots {
				x.full = true
				if skipped++; skipped == 1 {
					skippedAt = u.Sink.Span
				}
				continue
			}
			kept[u.EntryID] = true
			keptOrder = append(keptOrder, u.EntryID)
		}
		recorded[dangerousCall(u)] = true
		out.Uses = append(out.Uses, u)
	}
	for _, id := range keptOrder {
		e := x.byID[id]
		out.Entries = append(out.Entries, e.report.Entries...)
		out.Registrations = append(out.Registrations, e.report.Registrations...)
		out.DispatchBindings = append(out.DispatchBindings, e.report.DispatchBindings...)
		out.Callables = append(out.Callables, e.report.Callables...)
		out.InvocationContexts = append(out.InvocationContexts, e.report.InvocationContexts...)
	}
	unread := map[string]int{}
	for _, c := range calls {
		unread[c.key] = c.unread
	}
	for _, key := range slices.Sorted(maps.Keys(over)) { // in one order, scan after scan
		o, more := over[key], ""
		if unread[key] > 0 {
			more = fmt.Sprintf(", and %d more callers on its way up were not read", unread[key])
		}
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d more functions that the project does not call reach this dangerous call%s; each of %d other routes or functions has a record", o.left, more, o.others), At: o.at})
	}
	if !x.full {
		return
	}
	left := 0
	var at analysis.Span
	for _, c := range calls {
		if len(x.pick.existing[c.key]) == 0 && !recorded[c.key] {
			if left++; left == 1 {
				at = c.place
			}
		}
	}
	switch {
	case skipped > 0:
		if left == 0 {
			at = skippedAt
		}
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d dangerous calls that no known entry reaches have no record, and %d records of functions were left out: the limit is %d functions", left, skipped, maxFunctionRoots), At: at})
	case left > 0:
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d dangerous calls that no known entry reaches have no record: the limit is %d functions", left, maxFunctionRoots), At: at})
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
func (f *flow) enterClosure(fn *sitter.Node, from value) { f.enterClosureAs(fn, from, false) }

// enterClosureAs is enterClosure. errorFirst says that the first parameter is the error of a
// completion callback of Node (nodeErrorFirst), which gets none of from.
func (f *flow) enterClosureAs(fn *sitter.Node, from value, errorFirst bool) {
	x, m, body := f.outside, f.module, fn.ChildByFieldName("body")
	key := keyOf(m, fn)
	if body == nil || x.all && x.seen[key] || !x.all && !x.way[key] {
		return
	}
	x.seen[key] = true
	child := *f
	child.env, child.uses, child.returns, child.conditions, child.work = x.closureEnv(f.env, m, fn), nil, nil, nil, 0
	child.context = append(slices.Clip(f.context), m.evidence("invoked_callable", body))
	child.gaps = slices.Clip(f.gaps)
	x.bind(&child, fn, from)
	if !x.all && child.entry.ID != f.entry.ID && child.entry.Kind == analysis.FunctionEntryKind {
		child.context = x.aroundContext(m, fn, child.context) // the records are the root's own
	}
	if errorFirst {
		child.withoutError(fn)
	}
	child.statements(body)
	f.uses = append(f.uses, child.uses...)
	if x.ownRoot(f, fn) {
		f.uses = append(f.uses, x.readOwnRoot(f, fn, from)...)
	}
}

// ownRoot reports a function in the handler of a known entry that is handed to a package:
// bus.on('job', (msg) => ...) in a route, a resolver or a gRPC method. The package calls it
// with data of its own, whenever, so it is a root of its own, as it is anywhere else. The
// entry reads it too, with its own values; those records stay as they are.
func (x *rootSearch) ownRoot(f *flow, fn *sitter.Node) bool {
	if x.all || f.entry.ID == "" || f.entry.Kind == analysis.FunctionEntryKind {
		return false
	}
	if _, known := x.entryOf(f.module, fn); known {
		return false
	}
	u := x.use(f.module, fn)
	return u.root && u.passed
}

// readOwnRoot reads a function that ownRoot reports as its own root. It keeps the values
// that it takes from the function around it, but a record of the root needs a value of its
// own parameters: one with values of the entry only is the entry's record.
func (x *rootSearch) readOwnRoot(f *flow, fn *sitter.Node, from value) []analysis.CandidateUse {
	m := f.module
	child := *f
	child.entry, child.invocation = analysis.EntryPoint{}, analysis.InvocationContext{}
	child.env, child.uses, child.returns, child.conditions, child.work = x.closureEnv(f.env, m, fn), nil, nil, nil, 0
	child.context = append(slices.Clip(x.aroundContext(m, fn, f.context)), m.evidence("invoked_callable", fn.ChildByFieldName("body")))
	// The limits of the entry are not those of the root.
	child.gaps = slices.DeleteFunc(slices.Clone(f.gaps), func(g analysis.Gap) bool { return slices.Contains(f.entry.Gaps, g) })
	x.bind(&child, fn, from)
	child.statements(fn.ChildByFieldName("body"))
	own := child.entry.ID
	return slices.DeleteFunc(child.uses, func(u analysis.CandidateUse) bool {
		return u.EntryID == own && !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool {
			return d.Source.Kind == "input_source" && x.pick.claims[own][spanPlace(d.Source.Span)]
		})
	})
}

// enterHanded reads a function of the project that a call of the language gets, as
// items.forEach(handle) and setTimeout(later, 10, file) do: the function around the call
// leads to it as a call would. from is what it is called with.
func (f *flow) enterHanded(call *sitter.Node, ref originRef, from value, errorFirst bool) {
	x, body := f.outside, ref.n.ChildByFieldName("body")
	key := keyOf(ref.m, ref.n)
	if body == nil || !x.way[key] || x.entering[key] {
		return
	}
	if f.helpers != nil {
		if f.helpers.budget <= 0 {
			f.gaps = append(f.gaps, f.gap("helper_call_limit", "helper call expansion reached its depth or count limit: "+call.Utf8Text(f.module.src), call))
			return
		}
		f.helpers.budget--
	}
	x.entering[key] = true
	defer delete(x.entering, key)
	var conditions []modeledCondition
	child := flow{loggingReport: f.loggingReport, configuredLogs: f.configuredLogs, client: f.client, registration: f.registration, module: ref.m, set: f.set,
		entry: f.entry, invocation: f.invocation, env: map[string]value{}, depth: f.depth + 1, helpers: f.helpers, facts: f.facts, web: f.web, outside: x, conditions: &conditions}
	if ref.m == f.module && functionAround(ref.n) != nil {
		child.env = x.closureEnv(f.env, ref.m, ref.n) // a function written in the one that is read
	}
	child.context = append(slices.Clip(f.context), f.module.evidence("helper_call", call), ref.m.evidence("invoked_callable", body))
	child.gaps = slices.Clip(f.gaps)
	x.bind(&child, ref.n, from)
	if errorFirst {
		child.withoutError(ref.n)
	}
	child.statements(body)
	f.uses = append(f.uses, child.uses...)
}

// withoutError takes from the first parameter of a completion callback of Node the values
// that bind gave it: it is the error of the call, so fs.writeFile(p, d, (err) => res.json({
// ok: !err })) sends none of p and d.
func (f *flow) withoutError(fn *sitter.Node) {
	if params := parameterPatterns(fn); len(params) > 0 && params[0] != nil && params[0].Kind() == "identifier" {
		f.env[params[0].Utf8Text(f.module.src)] = value{}
	}
}

// The evidence of the functions around a root is bounded: their head, and the statements
// in them that declare a name that the root uses, at most aroundLines lines and aroundBytes
// bytes for all of them. The root itself is shown whole. 2,100 handlers in one function each
// carried that whole function, twice: 18 s, 4 GB and 556 MB of findings (review 4 of pull
// request 284).
const (
	aroundLines = 40
	aroundBytes = 4096
)

// aroundContext is context with the body of each function around the root fn bounded:
// the record of a root is about the values of its own parameters, and the model needs from
// the code around it only where the names that it uses come from.
func (x *rootSearch) aroundContext(m *sourceModule, fn *sitter.Node, context []analysis.Evidence) []analysis.Evidence {
	bodies := map[placeKey]*sitter.Node{} // the function, by its place and that of its body
	for p := functionAround(fn); p != nil; p = functionAround(p) {
		if body := p.ChildByFieldName("body"); body != nil {
			bodies[placeKey{m.file, int(body.StartByte()), int(body.EndByte())}] = p
			bodies[placeKey{m.file, int(p.StartByte()), int(p.EndByte())}] = p
		}
	}
	if len(bodies) == 0 {
		return context
	}
	lines, size := aroundLines, aroundBytes
	add := func(out []analysis.Evidence, kind string, start, end uint, startRow, endRow uint) []analysis.Evidence {
		n := int(endRow-startRow) + 1
		if n > lines || int(end-start) > size {
			return out
		}
		lines, size = lines-n, size-int(end-start)
		return append(out, m.excerpt(kind, start, end, startRow, endRow))
	}
	out := make([]analysis.Evidence, 0, len(context))
	shown := map[*sitter.Node]bool{}
	for _, e := range context {
		around := bodies[spanPlace(e.Span)]
		if around == nil || e.Kind != "invoked_callable" && e.Kind != "handler" && e.Kind != "function_definition" || e.Span.File != m.file {
			out = append(out, e)
			continue
		}
		if shown[around] { // its body, and its place as the entry of an outer root
			continue
		}
		shown[around] = true
		body := around.ChildByFieldName("body")
		head, headRow := body.StartByte(), body.StartPosition().Row
		if body.Kind() == "statement_block" {
			head++ // with its {
		}
		if line := m.lineEnd(around.StartByte()); line < head {
			head, headRow = line, around.StartPosition().Row // the first line of a long head
		}
		out = add(out, "invoked_callable", around.StartByte(), head, around.StartPosition().Row, headRow)
		declared := x.declarations(m, around)
		var stmts []*sitter.Node
		for _, name := range x.namesIn(m, fn) {
			for _, stmt := range declared[name] {
				if !(stmt.StartByte() <= fn.StartByte() && fn.EndByte() <= stmt.EndByte()) && !slices.ContainsFunc(stmts, func(s *sitter.Node) bool { return sameNode(s, stmt) }) {
					stmts = append(stmts, stmt)
				}
			}
		}
		slices.SortFunc(stmts, func(a, b *sitter.Node) int { return cmp.Compare(a.StartByte(), b.StartByte()) })
		for _, stmt := range stmts {
			out = add(out, "invoked_callable", stmt.StartByte(), stmt.EndByte(), stmt.StartPosition().Row, stmt.EndPosition().Row)
		}
	}
	return out
}

// declarations indexes, once for a function, the statements in it that declare a name: a
// variable, a function or a class, outside of the functions in it.
func (x *rootSearch) declarations(m *sourceModule, fn *sitter.Node) map[string][]*sitter.Node {
	key := keyOf(m, fn)
	if known, ok := x.declared[key]; ok {
		return known
	}
	out := map[string][]*sitter.Node{}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch n.Kind() {
		case "lexical_declaration", "variable_declaration":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if d := n.NamedChild(i); d.Kind() == "variable_declarator" {
					walkNodes(d.ChildByFieldName("name"), func(id *sitter.Node) {
						if id.Kind() == "identifier" || id.Kind() == "shorthand_property_identifier_pattern" {
							out[id.Utf8Text(m.src)] = append(out[id.Utf8Text(m.src)], n)
						}
					})
				}
			}
		case "function_declaration", "generator_function_declaration", "class_declaration":
			if id := n.ChildByFieldName("name"); id != nil {
				out[id.Utf8Text(m.src)] = append(out[id.Utf8Text(m.src)], n)
			}
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); !aFunction(c) {
				walk(c)
			}
		}
	}
	if body := fn.ChildByFieldName("body"); body != nil {
		walk(body)
	}
	x.declared[key] = out
	return out
}

// lineEnd is the end of the line in which at stands.
func (m *sourceModule) lineEnd(at uint) uint {
	if i := bytes.IndexByte(m.src[at:], '\n'); i >= 0 {
		return at + uint(i)
	}
	return uint(len(m.src))
}

// excerpt is the evidence of the source from start to end, on the lines (rows from 0) of
// both.
func (m *sourceModule) excerpt(kind string, start, end, startRow, endRow uint) analysis.Evidence {
	if !m.commentsReady {
		m.comments = parse.SourceComments(m.tree.RootNode(), m.src, false)
		m.commentsReady = true
	}
	return analysis.Evidence{Kind: kind, Text: string(m.src[start:end]), ModelText: parse.ModelSource(m.src, start, end, m.comments), SHA256: m.hash,
		Span: analysis.Span{File: m.file, StartByte: int(start), EndByte: int(end), StartLine: int(startRow) + 1, EndLine: int(endRow) + 1}}
}

// closureEnv is the part of env that a function can use: the names that stand in it.
// A copy of all names for each closure made the scan of a large file quadratic.
func (x *rootSearch) closureEnv(env map[string]value, m *sourceModule, fn *sitter.Node) map[string]value {
	out := map[string]value{}
	if len(env) == 0 {
		return out
	}
	for _, name := range x.namesIn(m, fn) {
		if v, ok := env[name]; ok {
			out[name] = v
		}
	}
	return out
}

// namesIn lists the names that stand in a function, once.
func (x *rootSearch) namesIn(m *sourceModule, fn *sitter.Node) []string {
	key := keyOf(m, fn)
	if names, ok := x.names[key]; ok {
		return names
	}
	seen := map[string]bool{}
	var names []string
	walkNodes(fn, func(n *sitter.Node) {
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier", "this":
			if text := n.Utf8Text(m.src); !seen[text] {
				seen[text] = true
				names = append(names, text)
			}
		}
	})
	x.names[key] = names
	return names
}

// bind gives the parameters of a function their values. Those of a root hold outside
// data. A known entry stays the entry of what stands in its handler.
func (x *rootSearch) bind(f *flow, fn *sitter.Node, from value) {
	m, body := f.module, fn.ChildByFieldName("body")
	inputs := generalInputs(m, body)
	// As in a route known by its shape, the second parameter can be the response.
	var response []analysis.InputBinding
	if name := handlerParameter(body, 1, m.src); name != "" {
		response = []analysis.InputBinding{parse.HTTPInput("http.response", name, parameterEvidence(m, body, 1))}
	}
	outside := x.all
	if !x.all {
		u := x.use(m, fn)
		entry, known := x.entryOf(m, fn)
		forced := x.forced != nil && x.forced.key == keyOf(m, fn)
		switch {
		case known:
			f.entry, outside = entry, true
			f.invocation = x.invocationOf(entry)
			f.gaps = append(f.gaps, entry.Gaps...)
			f.context = append(f.context, entry.Location)
			if entry.HTTP != nil {
				// The settings of the application, such as its templates, stand where the
				// route is registered.
				if file, _, ok := strings.Cut(entry.InstanceID, ":"); ok {
					if owner := f.set.modules[file]; owner != nil {
						f.registration = owner
					}
				}
				// The route knows its response: it is no outside data.
				name := ""
				if len(response) > 0 {
					name = response[0].Parameter
				}
				for _, i := range f.invocation.Inputs {
					if i.Role == "http.response" {
						name, response = i.Parameter, nil
					}
				}
				inputs = slices.DeleteFunc(inputs, func(i analysis.InputBinding) bool { return i.Parameter == name })
				response = slices.DeleteFunc(response, func(i analysis.InputBinding) bool { return i.Parameter != name })
			}
		case forced:
			// The parameters of the functions around it can hold outside data too.
			inputs = append(closureInputs(m, fn), inputs...)
			e := x.make(m, fn, u, inputs, x.forced.gap)
			f.entry, f.invocation, outside = e.entry, e.invocation, true
			f.gaps = append(f.gaps, e.entry.Gaps...)
			if !slices.Contains(f.gaps, x.forced.gap) {
				f.gaps = append(f.gaps, x.forced.gap)
			}
			f.context = append(append(f.context, e.entry.Location), u.handed...)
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
		f.invocation.Inputs = append(inputs, response...)
		f.seedInvocation()
		if f.entry.ID != "" && !x.all {
			x.pick.claim(f.entry.ID, inputs)
		}
	}
}

// closureInputs are the parameters of the functions around a function.
func closureInputs(m *sourceModule, fn *sitter.Node) []analysis.InputBinding {
	var around []*sitter.Node
	for p := functionAround(fn); p != nil; p = functionAround(p) {
		around = append(around, p)
	}
	var out []analysis.InputBinding
	for i := len(around) - 1; i >= 0; i-- {
		if body := around[i].ChildByFieldName("body"); body != nil {
			out = append(out, generalInputs(m, body)...)
		}
	}
	return out
}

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

// enterHandedArguments reads the functions of the project that a call of the language gets,
// by their names or written in place (handed are their places in values). They are called
// with what the call works on and with its other arguments: f in setTimeout((f) => ..., 10,
// file) gets file, out in zlib.inflate(buf, (err, out) => ...) gets buf.
func (f *flow) enterHandedArguments(call, fn, args *sitter.Node, chained value, values []value, handed []int) {
	errorFirst := f.set.nodeErrorFirst(f.module, call)
	from := chained
	if fn.Kind() == "member_expression" && len(chained.deps) == 0 {
		from = f.eval(fn.ChildByFieldName("object"))
	}
	for i, v := range values {
		if !slices.Contains(handed, i) {
			from = combine(from, v)
		}
	}
	for _, i := range handed {
		if arg := args.NamedChild(uint(i)); isFunction(arg) {
			f.enterClosureAs(arg, from, errorFirst)
			continue
		}
		for _, ref := range f.outside.functionsAt(f.module, args.NamedChild(uint(i))) {
			f.enterHanded(call, ref, from, errorFirst)
		}
	}
}

// handedByName runs the step of enterHandedArguments for a call that templateCall models
// whole, such as fs.readFile(p, after): its value is returned before the arguments are read,
// so a function handed to it by its name would not be read under the function around it.
// The function gets the other arguments, as for any other call of the language.
func (f *flow) handedByName(call, fn, args *sitter.Node) {
	if f.outside == nil || f.outside.all || args == nil {
		return
	}
	var handed []int
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if arg := args.NamedChild(i); (arg.Kind() == "identifier" || arg.Kind() == "member_expression") && f.set.languageCallback(f.module, call, arg) && len(f.outside.functionsAt(f.module, arg)) > 0 {
			handed = append(handed, int(i))
		}
	}
	if len(handed) == 0 {
		return
	}
	values := make([]value, args.NamedChildCount())
	for i := range values {
		if !slices.Contains(handed, i) {
			values[i] = f.eval(args.NamedChild(uint(i)))
		}
	}
	f.enterHandedArguments(call, fn, args, value{}, values, handed)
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
