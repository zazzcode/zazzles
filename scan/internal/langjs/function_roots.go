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
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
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
// a work_limit gap, so that no such call stays silent. So is a call that the flow came to
// without a record when it entered the call's function with a value it could not read for a
// parameter the call depends on (unsureCall): a stored value, the result of a call that is
// not read, a parameter that is not bound. A function of the project that a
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
		stmtNames: map[uintptr][]string{}, handsFn: map[uintptr]bool{}, stmtWrites: map[uintptr][]string{}, lineStarts: map[*sourceModule][]uint{}}
	for _, file := range selected {
		if m := s.modules[file]; m != nil && !testPath(file) && !m.tree.RootNode().HasError() {
			x.files = append(x.files, m)
		}
	}
	defer s.cacheScopes()()
	defer s.keepSQLText()()
	x.pick = newRecordPicker(out, func(entry string) bool { return x.byID[entry] != nil })
	x.findKnown()
	calls := x.unreached()
	// Many functions can have a call that names a page, and a key, a route or a log can have the
	// name too. The number of functions is limited, so the ways to these calls come last.
	page := func(c *openCall) bool { return c.page }
	for _, group := range [][]*openCall{slices.DeleteFunc(slices.Clone(calls), page), slices.DeleteFunc(slices.Clone(calls), func(c *openCall) bool { return !page(c) })} {
		open := slices.Clone(group)
		for round := 1; len(open) > 0 && round <= maxRootRounds && !x.full; round++ {
			open = x.up(open, round)
		}
		for _, c := range open {
			c.cut = fmt.Sprintf("the way up from this call is longer than %d functions", maxRootRounds)
		}
		x.unfollowed(group)
	}
	x.finish(calls)
	if s.valueUses != nil {
		s.valueUses.search = x // the collection of value uses reads it after the report
	}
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
	// loadedFiles are the files that a file of the project loads (inBrowser).
	loadedFiles map[*sourceModule]bool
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
	// unsure are, by function, the positions of the arguments that a function being read
	// enters it with and that the flow could not read: no value from outside, but a limit of
	// its own (passes).
	unsure map[nodeKey]map[int]bool
	// forced is the function read for calls that no read way came to (unfollowed).
	forced *forcedRead
	// entering are the functions handed to the language that the flow is in.
	entering map[nodeKey]bool
	names    map[nodeKey][]string  // the names in a function (namesIn)
	refs     map[nodeKey]originRef // the functions that were read as a whole
	// stmtNames are the names in the own code of a statement, and lineStarts the places
	// where the lines of a file start (aroundContext).
	stmtNames  map[uintptr][]string
	handsFn    map[uintptr]bool
	stmtWrites map[uintptr][]string // the names that a statement writes (writtenNames)
	lineStarts map[*sourceModule][]uint
	// callPlaces are the places of names that calledInProject has read, with what they
	// call, and defaults the functions that a module exports by default (exportsAlone):
	// each is read once in a scan, whatever definition is asked about (06.P).
	callPlaces map[calledPlaceKey]*callPlace
	defaults   map[*sourceModule][]originRef
	targetsOf  map[calledPlaceKey]resolvedTargets // valueTargets, once for each node
}

// placeKey is the place of a node.
type placeKey struct {
	file       string
	start, end int
}

func spanPlace(at analysis.Span) placeKey { return placeKey{at.File, at.StartByte, at.EndByte} }

// forcedRead is a function read as an entry of its own, with the limit that says why. A
// function that the language calls, whose call no read gave a record, has none: its record
// has the question of its origin only (unfollowed).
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
	call    string // the call alone (operationPlace)
	place   analysis.Span
	fn      originRef   // the function around it
	at      []originRef // the functions to look at next
	seen    map[nodeKey]bool
	way     []originRef // the functions that were looked at, the nearest first
	reached bool        // a root or a known entry leads to it
	page    bool        // it is known only by the page that it names
	// units are the functions read for it: roots and handlers of known entries, as a whole.
	units []nodeKey
	// cut says why its way up was not read to its end; "" when it was.
	cut string
	// unread counts the callers that the limit maxCallers left out on its way up.
	unread int
	// params are the positions of the parameters of fn whose values the call depends on;
	// empty when it depends on none of them, such as on a parameter of a function around.
	params []int
}

// dependedParameters lists the positions of the parameters of fn that a dependency starts at.
func dependedParameters(m *sourceModule, fn *sitter.Node, deps []analysis.Dependency) []int {
	var out []int
	for i, p := range parameterPatterns(fn) {
		if p == nil {
			continue
		}
		at := parse.Span(m.file, p)
		if slices.ContainsFunc(deps, func(d analysis.Dependency) bool {
			s := d.Source.Span
			return s.File == at.File && s.StartByte >= at.StartByte && s.EndByte <= at.EndByte
		}) {
			out = append(out, i)
		}
	}
	return out
}

// dangerousCall identifies a call by its place, whatever entry reaches it.
func dangerousCall(u analysis.CandidateUse) string {
	return parse.OperationKey(u)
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
						c := &openCall{key: key, call: operationPlace(u), place: u.Sink.Span, fn: originRef{m: m, n: fn}, at: []originRef{{m: m, n: fn}}, seen: map[nodeKey]bool{}, params: dependedParameters(m, fn, u.Dependencies), page: u.APIModel != nil && u.APIModel.ID == analysispacks.PageCallContract}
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
// script of the browser, which uses its window or document, loads no module, does not
// export to Node (module.exports or exports outside of its functions) and that no file of
// the project loads. A file that loads modules runs on the server too, also when it checks
// for a window (typeof window === 'undefined'), imports react or next/navigation, or hands
// a function to a headless browser (page.evaluate(() => document.title)); so does a helper
// that the server loads, also when it names window (review 5 of pull request 284). A script
// that exports with export default and that no file loads, such as a service worker, stays
// code for the browser.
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
			known = known && !x.exportsToNode(m) && !x.loaded(m)
		}
		x.browser[m] = known
	}
	return known
}

// exportsToNode reports a file that names module or exports of Node outside of its
// functions: module.exports = f, exports.run = f. A library for the browser that checks for
// them in its wrapper function (typeof module === 'object') does not.
func (x *rootSearch) exportsToNode(m *sourceModule) bool {
	found := false
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if found || aFunction(n) {
			return
		}
		if n.Kind() == "identifier" {
			if name := n.Utf8Text(m.src); (name == "module" || name == "exports") && len(x.set.nameDefs(m, n)) == 0 {
				found = true
			}
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(m.tree.RootNode())
	return found
}

// loaded reports a file that a file of the project loads, by import or require.
func (x *rootSearch) loaded(m *sourceModule) bool {
	if x.loadedFiles == nil {
		x.loadedFiles = map[*sourceModule]bool{}
		for _, at := range x.set.modules {
			for _, imp := range at.imports {
				if target := x.set.importModule(at, imp.module); target != nil && target != at {
					x.loadedFiles[target] = true
				}
			}
			walkCalls(at.tree.RootNode(), func(call *sitter.Node) {
				if path, loads := moduleLoad(at, call); loads {
					if target := x.set.importModule(at, path); target != nil && target != at {
						x.loadedFiles[target] = true
					}
				}
			})
		}
	}
	return x.loadedFiles[m]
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

// passes notes the arguments with which the flow being read enters a function. An argument
// with no value from outside but with a limit of its own is a value the flow could not
// read: a stored row, the result of a call that is not read, a parameter that was not
// bound. Fixed text and values the flow knows have no limit, and the response of the route
// is known to the route: response holds the positions that enterHelper bound to it.
func (x *rootSearch) passes(m *sourceModule, fn *sitter.Node, args []value, response map[int]bool) {
	for i, a := range args {
		if response[i] || len(a.deps) > 0 || len(a.gaps) == 0 {
			continue
		}
		if x.unsure == nil {
			x.unsure = map[nodeKey]map[int]bool{}
		}
		key := keyOf(m, fn)
		if x.unsure[key] == nil {
			x.unsure[key] = map[int]bool{}
		}
		x.unsure[key][i] = true
	}
}

// unsureCall reports a call whose function a read flow entered with a value it could not
// read for a parameter that the call depends on, or for any parameter when the call
// depends on none of them.
func (x *rootSearch) unsureCall(c *openCall) bool {
	unsure := x.unsure[keyOf(c.fn.m, c.fn.n)]
	if len(unsure) == 0 {
		return false
	}
	if len(c.params) == 0 {
		return true
	}
	return slices.ContainsFunc(c.params, func(i int) bool { return unsure[i] })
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
// It reads so too a call that has no record after the way up, whose way holds a function
// that the language calls (list.forEach(f), stream.forEach(f), bot.catch(f)): the language
// method can stand for a package's, and nothing that was read gives the call a value. Each
// such function on the way is read, also for a call in a helper below it, and each record
// counts in the cap (review 6 and pull request 332); the call's own function keeps its
// record too when a caller of it is not covered (coveredByLanguage). Its record has the question of the origin of the function only, and shows the statement that
// hands the function: the model sorts out a fixed list from a stream of messages. One rule
// with no list of receivers, so a dangerous call that takes a parameter does not end
// without a record (review 5 of pull request 284).
func (x *rootSearch) unfollowed(calls []*openCall) {
	have := maps.Clone(x.pick.dropped) // a record left out by the budget is counted already
	for _, f := range x.pick.found {
		have[dangerousCall(f.use)] = true
	}
	why := map[nodeKey]string{}
	var fns []originRef
	wanted := map[placeKey]bool{}
	callsOf := map[nodeKey][]string{}   // the calls for which a function is read
	var below []*openCall               // calls in a helper below a function that the language calls
	readFor := map[string][]originRef{} // the functions that the language calls read for a call
	uncovered := map[nodeKey]bool{}     // own functions with a caller that no callback covers
	add := func(fn originRef, c *openCall, reason string, limit bool) {
		key := keyOf(fn.m, fn.n)
		known, ok := why[key]
		if !ok {
			fns = append(fns, fn)
		}
		if !ok || known == "" && limit {
			why[key] = reason // a limit wins over the question alone
		}
		callsOf[key] = append(callsOf[key], c.key)
	}
	for _, c := range calls {
		reason := c.cut
		for _, unit := range c.units {
			if reason == "" && !x.followed[unit][spanPlace(c.place)] {
				reason = "an entry leads to this function, but its value flow did not come to the dangerous call: a call by .call or .apply, a helper that is not followed or beyond the limit"
			}
		}
		if reason != "" {
			wanted[spanPlace(c.place)] = true
			add(c.fn, c, reason, true)
			continue
		}
		if len(x.pick.existing[c.key]) > 0 || have[c.key] {
			continue
		}
		// The flow came to the call and gave it no record, but it passed the call's function
		// a value that it could not read. The call is read in its own function, as one that
		// the project does not call, so that it does not stay silent.
		if len(c.units) > 0 && x.unsureCall(c) && !slices.ContainsFunc(c.way, func(fn originRef) bool { return x.use(fn.m, fn.n).language }) {
			wanted[spanPlace(c.place)] = true
			add(c.fn, c, "an entry leads to this function and its value flow came to the dangerous call, but passed it a value that the flow could not read: a stored value, the result of a call that is not read, or a parameter that is not bound", true)
			continue
		}
		// The question alone is asked of each function on the way that the language calls:
		// its record shows the statement that hands it, also when the call stands in a helper
		// below it (stream.forEach((msg) => run(msg.value))). A helper that a fixed list and
		// a stream both call gets a record under each, up to the cap (review 6 of pull
		// request 284).
		var languageFns []originRef
		for _, fn := range c.way {
			if x.use(fn.m, fn.n).language {
				languageFns = append(languageFns, fn)
			}
		}
		if len(languageFns) == 0 {
			continue
		}
		wanted[spanPlace(c.place)] = true
		for _, fn := range languageFns {
			add(fn, c, "", false)
		}
		readFor[c.key] = languageFns
		switch {
		case !x.coveredByLanguage(c.fn, map[nodeKey]bool{}, new(int)):
			// A caller that no callback read covers (a plain function that startup code
			// calls): the record under the call's own function, with all the calls of the
			// project, stays beside the callback records (spec rule 6; pull request 332).
			add(c.fn, c, "", false)
			uncovered[keyOf(c.fn.m, c.fn.n)] = true
		case !slices.ContainsFunc(languageFns, func(fn originRef) bool { return keyOf(fn.m, fn.n) == keyOf(c.fn.m, c.fn.n) }):
			below = append(below, c)
		}
	}
	by, ok := x.readOwn(fns, why, callsOf, wanted, have, uncovered)
	if !ok {
		return
	}
	// A call that a read of a function above it did not come to (a helper beyond the limit, a
	// call by .call or .apply) is read in its own function, for that call only. When another
	// callback gave the call a record, the record of the own function stays beside it, as for
	// a caller that is not covered: the callback that was not read is one of its callers
	// (review 2 of pull request 332).
	fns, callsOf, wanted, uncovered = nil, map[nodeKey][]string{}, map[placeKey]bool{}, map[nodeKey]bool{}
	for _, c := range below {
		missed := slices.ContainsFunc(readFor[c.key], func(fn originRef) bool {
			return !slices.ContainsFunc(by[c.key], func(r originRef) bool { return r.m == fn.m && (sameNode(r.n, fn.n) || encloses(r.n, fn.n)) })
		})
		if key := keyOf(c.fn.m, c.fn.n); !have[c.key] || missed {
			if _, ok := callsOf[key]; !ok {
				fns = append(fns, c.fn)
			}
			why[key] = ""
			callsOf[key] = append(callsOf[key], c.key)
			wanted[spanPlace(c.place)] = true
			uncovered[key] = uncovered[key] || have[c.key]
		}
	}
	x.readOwn(fns, why, callsOf, wanted, have, uncovered)
}

// coveredByLanguage reports a function that only functions that the language calls lead
// to: it is one, or each function in next (its callers, and the function around it) is
// covered. A function that code outside of all functions calls, that is handed to code
// that is not read, that has no caller or more than maxCallers, is not; nor is a walk
// longer than maxCovered functions. One closed rule: the callers are compared with the
// callbacks, with no list of kinds of callers.
func (x *rootSearch) coveredByLanguage(fn originRef, seen map[nodeKey]bool, walked *int) bool {
	key := keyOf(fn.m, fn.n)
	if seen[key] {
		return true // a circle adds no caller
	}
	seen[key] = true
	if *walked++; *walked > maxCovered {
		return false
	}
	u := x.use(fn.m, fn.n)
	switch {
	case u.language:
		return true
	case u.script || u.passed || u.unresolved || u.root || len(u.next) == 0 || len(u.next) > maxCallers:
		return false
	}
	for _, next := range u.next {
		if !x.coveredByLanguage(next, seen, walked) {
			return false
		}
	}
	return true
}

// maxCovered bounds the walk of coveredByLanguage.
const maxCovered = 64

// readOwn reads each function of fns as an entry of its own, with the limit that why gives
// for it, for the calls of callsOf, and keeps the records at the places of wanted; have are
// the calls with a record; uncovered are the call's own functions read because a caller is
// not covered. It gives the functions read whose record has each call, and false when the
// limit of functions is reached.
func (x *rootSearch) readOwn(fns []originRef, why map[nodeKey]string, callsOf map[nodeKey][]string, wanted map[placeKey]bool, have map[string]bool, uncovered map[nodeKey]bool) (map[string][]originRef, bool) {
	// A function around another is read first: a callback in a callback whose calls the
	// read of the outer one gave records gets no record of its own.
	slices.SortStableFunc(fns, func(a, b originRef) int {
		return cmp.Or(strings.Compare(a.m.file, b.m.file), cmp.Compare(a.n.StartByte(), b.n.StartByte()))
	})
	by := map[string][]originRef{} // the functions read here whose record has the call
	for _, fn := range fns {
		if x.full {
			return by, false
		}
		key := keyOf(fn.m, fn.n)
		if why[key] == "" && !slices.ContainsFunc(callsOf[key], func(call string) bool {
			return !slices.ContainsFunc(by[call], func(r originRef) bool { return r.m == fn.m && !sameNode(r.n, fn.n) && encloses(r.n, fn.n) })
		}) {
			continue
		}
		if x.reads++; x.reads > maxFunctionRoots {
			x.full = true
			return by, false
		}
		x.onWay(fn.m, fn.n)
		x.forced = &forcedRead{key: key}
		if why[key] != "" {
			x.forced.gap = analysis.Gap{Kind: "work_limit", Detail: why[key], At: parse.Span(fn.m.file, fn.n)}
		}
		x.pick.question, x.pick.uncovered = why[key] == "", uncovered[key]
		before := x.pick.next // the order of the first record of this read
		x.readUnit(fn, 1, 0)
		x.forced, x.pick.question, x.pick.uncovered = nil, false, false
		// Only the calls that no read way came to: the others have their records.
		x.pick.remove(func(f foundRecord) bool {
			return f.n >= before && !wanted[spanPlace(f.use.Sink.Span)]
		})
		for _, f := range x.pick.found {
			if f.n >= before {
				have[dangerousCall(f.use)] = true
				by[dangerousCall(f.use)] = append(by[dangerousCall(f.use)], fn)
			}
		}
	}
	return by, true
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
	budget := x.pick.overBudget
	if !x.full && budget == 0 {
		return
	}
	left := 0
	var at analysis.Span
	counted := map[string]bool{} // a call with a record for one of its values has one
	for _, u := range out.Uses {
		counted[operationPlace(u)] = true
	}
	for _, c := range calls {
		if !counted[c.call] {
			counted[c.call] = true
			if left++; left == 1 {
				at = c.place
			}
		}
	}
	if left+skipped+budget == 0 {
		return
	}
	if left == 0 {
		at = skippedAt
		if skipped == 0 {
			at = x.pick.overAt
		}
	}
	detail := fmt.Sprintf("%d dangerous calls that no known entry reaches have no record", left)
	if skipped+budget > 0 {
		detail += fmt.Sprintf(", and %d records of functions were left out", skipped+budget)
	}
	var limits []string
	if x.full {
		limits = append(limits, fmt.Sprintf("the limit is %d functions", maxFunctionRoots))
	}
	if budget > 0 {
		limits = append(limits, fmt.Sprintf("%d records passed the limit of the text of their evidence, %s for one function and %s for the scan", budget, size(maxEntryEvidence), size(maxScanEvidence)))
	}
	out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: detail + ": " + strings.Join(limits, "; "), At: at})
}

// size writes a number of bytes, in MiB when it is whole.
func size(n int) string {
	if n >= 1<<20 && n%(1<<20) == 0 {
		return fmt.Sprintf("%d MiB", n>>20)
	}
	return fmt.Sprintf("%d bytes", n)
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
		// The records are the root's own: what it inherits is the code around it. A function
		// read in its own function shows the calls of the language that get it by its name.
		var handing []originRef
		if x.forced != nil && x.forced.key == key {
			handing = x.use(m, fn).languageAt
		}
		around, gaps := x.aroundContext(m, fn, f.context, handing)
		child.context = append(around, child.context[len(f.context):]...)
		// The code around a root around it is shown again within this root's budget.
		child.gaps = append(slices.DeleteFunc(slices.Clone(child.gaps), aroundGap), gaps...)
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
	around, gaps := x.aroundContext(m, fn, f.context, nil)
	child.context = append(around, m.evidence("invoked_callable", fn.ChildByFieldName("body")))
	// The limits of the entry are not those of the root.
	child.gaps = append(slices.DeleteFunc(slices.Clone(f.gaps), func(g analysis.Gap) bool { return slices.Contains(f.entry.Gaps, g) || aroundGap(g) }), gaps...)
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

// The code around a root is evidence within one budget, whatever its kind: what the root
// inherits from the flow around it (control statements, helpers, the location and the
// registration of an entry around it), the functions and statements around it, the
// statements that hand it, and the statements of the functions around it that name a name
// that it uses. A part that encloses the root is cut to its head; another part stays whole
// when it fits, else its first line. What the budget cuts or leaves out is named in one
// work_limit gap. The root itself is shown whole. 2,100 handlers in one function, or in one
// try in it, each carried that whole function or statement: 4 GB and 963 MB of findings
// (reviews 4 and 5 of pull request 284).
const (
	aroundLines = 40
	aroundBytes = 4096
)

// aroundBudget collects the evidence of the code around one root.
type aroundBudget struct {
	x            *rootSearch
	lines, bytes int
	out          []analysis.Evidence
	shown        map[placeKey]bool
	cut, left    []analysis.Span // the parts cut to their first line, and left out
}

// put adds the source from start to end of m as evidence: whole when it fits, else its
// first line, else nothing; the gap names what was cut or left out.
func (b *aroundBudget) put(m *sourceModule, kind string, start, end uint) {
	for end > start && (m.src[end-1] == ' ' || m.src[end-1] == '\t' || m.src[end-1] == '\n' || m.src[end-1] == '\r') {
		end--
	}
	if end <= start || b.shown[placeKey{m.file, int(start), int(end)}] {
		return
	}
	for _, e := range b.out { // already shown in a larger part
		if e.Span.File == m.file && e.Span.StartByte <= int(start) && int(end) <= e.Span.EndByte {
			return
		}
	}
	b.shown[placeKey{m.file, int(start), int(end)}] = true
	whole := analysis.Span{File: m.file, StartByte: int(start), EndByte: int(end), StartLine: b.x.rowOf(m, start) + 1, EndLine: b.x.rowOf(m, end) + 1}
	if b.fits(whole) {
		b.out = append(b.out, m.excerpt(kind, start, end, uint(whole.StartLine-1), uint(whole.EndLine-1)))
		return
	}
	if first := min(end, m.lineEnd(start)); first < end {
		line := analysis.Span{File: m.file, StartByte: int(start), EndByte: int(first), StartLine: whole.StartLine, EndLine: whole.StartLine}
		if b.fits(line) {
			b.out = append(b.out, m.excerpt(kind, start, first, uint(line.StartLine-1), uint(line.EndLine-1)))
			b.cut = append(b.cut, whole)
			return
		}
	}
	b.left = append(b.left, whole)
}

func (b *aroundBudget) fits(at analysis.Span) bool {
	lines, size := at.EndLine-at.StartLine+1, at.EndByte-at.StartByte
	if lines > b.lines || size > b.bytes {
		return false
	}
	b.lines, b.bytes = b.lines-lines, b.bytes-size
	return true
}

// putEvidence adds evidence that the flow gave: of the file of the root, or of another one.
func (b *aroundBudget) putEvidence(e analysis.Evidence) {
	if m := b.x.set.modules[e.Span.File]; m != nil && e.Span.EndByte <= len(m.src) && e.Span.StartByte < e.Span.EndByte {
		b.put(m, e.Kind, uint(e.Span.StartByte), uint(e.Span.EndByte))
		return
	}
	if e.Span.EndLine-e.Span.StartLine+1 <= b.lines && len(e.Text) <= b.bytes {
		b.lines, b.bytes = b.lines-(e.Span.EndLine-e.Span.StartLine+1), b.bytes-len(e.Text)
		b.out = append(b.out, e)
		return
	}
	b.left = append(b.left, e.Span)
}

// aroundPrefix starts the gap of the budget of the code around a root.
var aroundPrefix = fmt.Sprintf("the code around this function is shown within %d lines and %d bytes; ", aroundLines, aroundBytes)

// aroundGap reports the gap of the budget of the code around a root.
func aroundGap(g analysis.Gap) bool {
	return g.Kind == "work_limit" && strings.HasPrefix(g.Detail, aroundPrefix)
}

// gap names what the budget cut or left out.
func (b *aroundBudget) gap(m *sourceModule, fn *sitter.Node) []analysis.Gap {
	if len(b.cut)+len(b.left) == 0 {
		return nil
	}
	places := func(spans []analysis.Span) string {
		var out []string
		for i, at := range spans {
			if i == 3 {
				out = append(out, fmt.Sprintf("and %d more", len(spans)-3))
				break
			}
			out = append(out, fmt.Sprintf("%s:%d", at.File, at.StartLine))
		}
		return strings.Join(out, ", ")
	}
	var parts []string
	if len(b.cut) > 0 {
		parts = append(parts, "cut to its first line: "+places(b.cut))
	}
	if len(b.left) > 0 {
		parts = append(parts, "not shown: "+places(b.left))
	}
	return []analysis.Gap{{Kind: "work_limit", At: parse.Span(m.file, fn),
		Detail: aroundPrefix + strings.Join(parts, "; ")}}
}

// aroundContext is the evidence of the code around the root fn, within one budget, and the
// gap of what the budget cut or left out. inherited is what the flow around it gave;
// handing are the calls of the language that get the root by its name. In this order, the
// nearest first: the heads of the functions and statements that enclose the root, the
// statements that hand it, the statements of the functions around it that write a name that
// the root or the statement that hands it uses, the other statements there that use such a
// name that a function around writes, and what the flow gave that does not enclose the
// root. What the flow gave that encloses the root is shown by its head.
func (x *rootSearch) aroundContext(m *sourceModule, fn *sitter.Node, inherited []analysis.Evidence, handing []originRef) ([]analysis.Evidence, []analysis.Gap) {
	b := &aroundBudget{x: x, lines: aroundLines, bytes: aroundBytes, shown: map[placeKey]bool{}}
	// The way down from the file to the root.
	var path []*sitter.Node
	for n := fn; n != nil; n = n.Parent() {
		path = append(path, n)
	}
	slices.Reverse(path)
	marked := func(n *sitter.Node) bool {
		return aFunction(n) || statementNode(n) || n.Kind() == "switch_case" || n.Kind() == "switch_default"
	}
	var heads [][2]uint
	absorbed := map[int]bool{}
	for i := 1; i < len(path)-1; i++ {
		if marked(path[i]) && !absorbed[i] {
			segments, with := x.headOf(m, path, i, marked)
			heads, absorbed[with] = append(heads, segments...), true
		}
	}
	slices.Reverse(heads) // the nearest first, for the budget
	// The statement that holds the root, as handing statement: its names are wanted too.
	var holder *sitter.Node
	for i := len(path) - 2; i >= 1 && holder == nil; i-- {
		if aFunction(path[i]) {
			break
		}
		if statementNode(path[i]) {
			holder = path[i]
		}
	}
	for _, h := range heads {
		kind := "control_statement"
		if holder != nil && h[0] >= holder.StartByte() && h[1] <= holder.EndByte() {
			kind = "function_reference"
		}
		for _, p := range path[:len(path)-1] {
			if aFunction(p) && h[0] <= p.StartByte() && p.StartByte() < h[1] {
				kind = "invoked_callable" // the head of a function around
			}
		}
		b.put(m, kind, h[0], h[1])
	}
	for _, call := range handing {
		if stmt := statementAround(call.n); stmt != nil {
			b.put(call.m, "function_reference", stmt.StartByte(), stmt.EndByte())
		}
	}
	// The statements of the functions around that name a name that is used.
	wanted := map[string]bool{}
	own := map[string]bool{"this": true}
	for _, p := range parameterPatterns(fn) {
		for _, name := range patternNames(p, m.src) {
			own[name] = true
		}
	}
	for _, name := range x.namesIn(m, fn) {
		wanted[name] = !own[name]
	}
	if holder != nil {
		for _, name := range x.ownNames(m, holder, fn) {
			wanted[name] = wanted[name] || !own[name]
		}
	}
	// First the statements that write a wanted name (a declaration or an assignment), then
	// the other uses of a name that a function around writes, the nearest to the root first:
	// a name that no function around writes (exec, logger, console) needs no statement.
	written := map[string]bool{}
	for _, n := range path[:len(path)-1] { // a statement that holds the root: const get = (p) => ...
		if statementNode(n) {
			for _, name := range x.writtenNames(m, n) {
				written[name] = true
			}
		}
	}
	var naming [][]*sitter.Node // by function around, the nearest first
	for p := functionAround(fn); p != nil; p = functionAround(p) {
		for _, pattern := range parameterPatterns(p) {
			for _, name := range patternNames(pattern, m.src) {
				written[name] = true
			}
		}
		stmts := x.namingStatements(m, p, fn, wanted)
		slices.SortStableFunc(stmts, func(a, c *sitter.Node) int { return cmp.Compare(distance(a, fn), distance(c, fn)) })
		for _, stmt := range stmts {
			for _, name := range x.writtenNames(m, stmt) {
				written[name] = true
			}
		}
		naming = append(naming, stmts)
	}
	for _, stmts := range naming {
		for _, stmt := range stmts {
			if slices.ContainsFunc(x.writtenNames(m, stmt), func(name string) bool { return wanted[name] }) {
				b.put(m, "invoked_callable", stmt.StartByte(), stmt.EndByte())
			}
		}
	}
	for _, stmts := range naming {
		for _, stmt := range stmts {
			if slices.ContainsFunc(x.ownNames(m, stmt, nil), func(name string) bool { return wanted[name] && written[name] }) &&
				!slices.ContainsFunc(x.writtenNames(m, stmt), func(name string) bool { return wanted[name] }) {
				b.put(m, "invoked_callable", stmt.StartByte(), stmt.EndByte())
			}
		}
	}
	for _, e := range inherited {
		if e.Span.File == m.file && uint(e.Span.StartByte) <= fn.StartByte() && fn.EndByte() <= uint(e.Span.EndByte) {
			continue // it encloses the root: its head is shown above
		}
		b.putEvidence(e)
	}
	slices.SortStableFunc(b.out, func(a, c analysis.Evidence) int {
		return cmp.Or(cmp.Compare(a.Span.File, c.Span.File), cmp.Compare(a.Span.StartByte, c.Span.StartByte))
	})
	return b.out, b.gap(m, fn)
}

// headOf is the head of path[i], a function or a statement that encloses the root at the
// end of path: a function up to its body, a statement up to its block, or up to the next
// function or statement on the way, with what follows a function on its line, as the
// arguments after a callback. A clause on the way (catch, else, case) adds its own head. A
// function that starts on the first line of the statement is part of its head
// (const handle = async (req) => {, export function setup(opts) {): with is its index.
func (x *rootSearch) headOf(m *sourceModule, path []*sitter.Node, i int, marked func(*sitter.Node) bool) (out [][2]uint, with int) {
	headEnd := func(k int) uint { // of the function path[k], up to its body
		if body := path[k].ChildByFieldName("body"); body != nil && k+1 < len(path) && sameNode(path[k+1], body) {
			if body.Kind() == "statement_block" {
				return body.StartByte() + 1 // with its {
			}
			return body.StartByte()
		}
		return path[k+1].StartByte() // a function in a default value
	}
	n := path[i]
	if aFunction(n) {
		return [][2]uint{{n.StartByte(), headEnd(i)}}, -1
	}
	start := n.StartByte()
	for k := i + 1; k < len(path); k++ {
		c := path[k]
		switch {
		case marked(c) || k == len(path)-1:
			end, with := c.StartByte(), -1
			if aFunction(c) && k < len(path)-1 && x.rowOf(m, start) == x.rowOf(m, c.StartByte()) {
				end, with = headEnd(k), k
			}
			out = append(out, [2]uint{start, end})
			if aFunction(c) { // the rest of its line: the arguments after a callback
				if tail := min(n.EndByte(), m.lineEnd(c.EndByte())); tail > c.EndByte() && strings.Trim(string(m.src[c.EndByte():tail]), " \t\r),;}") != "" {
					out = append(out, [2]uint{c.EndByte(), tail})
				}
			}
			return out, with
		case blockNode(c):
			return append(out, [2]uint{start, c.StartByte() + 1}), -1
		case clauseNode(c):
			out = append(out, [2]uint{start, min(m.lineEnd(start), c.StartByte())})
			start = c.StartByte()
		}
	}
	return out, -1
}

// statementNode reports a statement or a declaration.
func statementNode(n *sitter.Node) bool {
	kind := n.Kind()
	return kind != "statement_block" && (strings.HasSuffix(kind, "_statement") || strings.HasSuffix(kind, "declaration"))
}

func blockNode(n *sitter.Node) bool {
	switch n.Kind() {
	case "statement_block", "class_body", "switch_body", "object", "array":
		return true
	}
	return false
}

func clauseNode(n *sitter.Node) bool {
	switch n.Kind() {
	case "catch_clause", "finally_clause", "else_clause", "switch_case", "switch_default":
		return true
	}
	return false
}

// statementAround is the statement that holds n.
func statementAround(n *sitter.Node) *sitter.Node {
	for ; n != nil; n = n.Parent() {
		if statementNode(n) {
			return n
		}
		if aFunction(n) {
			return nil
		}
	}
	return nil
}

// namingStatements are the statements of the function p, outside of the functions in it
// and of those that enclose the root fn, that name a wanted name in their own code: one
// closed rule for a declaration, a later assignment or any other use. A statement that
// writes a wanted name is taken, also in a function that it declares (function setMode(m)
// { mode = m; }). Another statement that hands a function written in it to a call is left
// out: it is the place of another root, as the other 2,099 handlers of
// bus.on('e1', (m) => ...) beside the root.
func (x *rootSearch) namingStatements(m *sourceModule, p, fn *sitter.Node, wanted map[string]bool) []*sitter.Node {
	var out []*sitter.Node
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			switch {
			case c.StartByte() <= fn.StartByte() && fn.EndByte() <= c.EndByte():
				if !aFunction(c) {
					walk(c) // it encloses the root: the statements in it are of p too
				}
			case statementNode(c) && slices.ContainsFunc(x.writtenNames(m, c), func(name string) bool { return wanted[name] }):
				out = append(out, c) // it writes a wanted name, also in a function that it declares
			case statementNode(c) && !x.handsFunction(c) && slices.ContainsFunc(x.ownNames(m, c, nil), func(name string) bool { return wanted[name] }):
				out = append(out, c)
			}
		}
	}
	if body := p.ChildByFieldName("body"); body != nil {
		walk(body)
	}
	return out
}

// distance is the number of bytes between a statement and the root fn.
func distance(stmt, fn *sitter.Node) uint {
	if stmt.EndByte() <= fn.StartByte() {
		return fn.StartByte() - stmt.EndByte()
	}
	return stmt.StartByte() - fn.EndByte()
}

// writtenNames lists, once for a statement, the names that its own code writes: those that
// it declares (const allow = ..., let mode, function run() {}) or assigns (mode = ...,
// ({ a } = o), n++), not in the functions in it but in the one that it declares
// (function setMode(m) { mode = m; }).
func (x *rootSearch) writtenNames(m *sourceModule, stmt *sitter.Node) []string {
	if names, ok := x.stmtWrites[stmt.Id()]; ok {
		return names
	}
	var names []string
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch n.Kind() {
		case "variable_declarator":
			names = append(names, patternNames(n.ChildByFieldName("name"), m.src)...)
		case "assignment_expression", "augmented_assignment_expression":
			names = append(names, assignedNames(n.ChildByFieldName("left"), m.src)...)
		case "update_expression":
			names = append(names, assignedNames(n.ChildByFieldName("argument"), m.src)...)
		case "function_declaration", "generator_function_declaration", "class_declaration":
			if id := n.ChildByFieldName("name"); id != nil {
				names = append(names, id.Utf8Text(m.src))
			}
		}
		if aFunction(n) && !sameNode(n, stmt) {
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(stmt)
	x.stmtWrites[stmt.Id()] = names
	return names
}

// assignedNames are the names that the left side of an assignment writes: a name, or the
// names in a pattern; not a member (o.mode = ...).
func assignedNames(left *sitter.Node, src []byte) []string {
	if left == nil {
		return nil
	}
	switch left.Kind() {
	case "parenthesized_expression":
		return assignedNames(left.NamedChild(0), src)
	case "identifier", "object_pattern", "array_pattern":
		return patternNames(left, src)
	}
	return nil
}

// ownNames lists, once for a node, the names in its own code: not in the functions in it,
// nor in skip. A declaration of a function or a class names itself.
func (x *rootSearch) ownNames(m *sourceModule, n, skip *sitter.Node) []string {
	if skip == nil {
		if names, ok := x.stmtNames[n.Id()]; ok {
			return names
		}
	}
	seen := map[string]bool{}
	var names []string
	var walk func(c *sitter.Node)
	walk = func(c *sitter.Node) {
		if skip != nil && sameNode(c, skip) {
			return
		}
		if aFunction(c) || strings.HasPrefix(c.Kind(), "class") {
			if id := c.ChildByFieldName("name"); id != nil && !seen[id.Utf8Text(m.src)] {
				seen[id.Utf8Text(m.src)] = true
				names = append(names, id.Utf8Text(m.src))
			}
			if aFunction(c) {
				return
			}
		}
		switch c.Kind() {
		case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
			if text := c.Utf8Text(m.src); !seen[text] {
				seen[text] = true
				names = append(names, text)
			}
		}
		for i := uint(0); i < c.NamedChildCount(); i++ {
			walk(c.NamedChild(i))
		}
	}
	walk(n)
	if skip == nil {
		x.stmtNames[n.Id()] = names
	}
	return names
}

// handsFunction reports, once for a statement, a function written as an argument of a
// call in its own code.
func (x *rootSearch) handsFunction(stmt *sitter.Node) bool {
	if known, ok := x.handsFn[stmt.Id()]; ok {
		return known
	}
	found := false
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		for i := uint(0); i < n.NamedChildCount() && !found; i++ {
			c := n.NamedChild(i)
			if aFunction(c) {
				found = n.Kind() == "arguments"
				continue
			}
			walk(c)
		}
	}
	walk(stmt)
	x.handsFn[stmt.Id()] = found
	return found
}

// rowOf is the row (from 0) of a place in m.
func (x *rootSearch) rowOf(m *sourceModule, at uint) int {
	starts, ok := x.lineStarts[m]
	if !ok {
		starts = []uint{0}
		for i, c := range m.src {
			if c == '\n' {
				starts = append(starts, uint(i+1))
			}
		}
		x.lineStarts[m] = starts
	}
	row, _ := slices.BinarySearch(starts, at+1)
	return row - 1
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
			var limit []analysis.Gap
			if x.forced.gap.Kind != "" {
				limit = append(limit, x.forced.gap)
			}
			e := x.make(m, fn, u, inputs, limit...)
			f.entry, f.invocation, outside = e.entry, e.invocation, true
			f.gaps = append(f.gaps, e.entry.Gaps...)
			for _, g := range limit {
				if !slices.Contains(f.gaps, g) {
					f.gaps = append(f.gaps, g)
				}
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
