package langjs

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// functionRoots finds the functions that the project does not call itself and that reach a
// dangerous call: a GraphQL resolver, a gRPC method, a job, a hook, in any framework. It
// starts at every dangerous call, also one that a route already records, and goes up to the
// roots and the known entries that lead to it. What the parameters of a
// root receive is outside data until the model says otherwise, so its entry has the limit
// function_origin_unread. A record picker decides which records stay:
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
// It runs after all readers of entries.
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
		return len(u.SensitiveFieldEntries) > 0 || slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "log_protocol_credential" || parse.IsLogWritten(g) })
	}
	return true
}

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
	// each is read once in a scan, whatever definition is asked about.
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

// unfollowed reads, in its own function, each dangerous call that a root or a known entry
// leads to but whose way was not read: the way up was cut by a limit, or the flow of a
// function that the way found did not come to the call (a call by .call or .apply, a helper
// beyond the limit or not resolved). Its record has a work_limit gap, so the model is told.
// It reads so too a call that has no record after the way up, whose way holds a function
// that the language calls (list.forEach(f), stream.forEach(f), bot.catch(f)): the language
// method can stand for a package's, and nothing that was read gives the call a value. Each
// such function on the way is read, also for a call in a helper below it, and each record
// counts in the cap. The call's own function keeps its record too when a caller of it is
// not covered (coveredByLanguage). Its record asks only about the origin of the function
// and shows the statement that hands it over. The model distinguishes a fixed list from
// a stream of messages. One rule
// with no list of receivers, so a dangerous call that takes a parameter does not end
// without a record.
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
		// a stream both call gets a record under each, up to the cap.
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
			// project, stays beside the callback records.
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
	// a caller that is not covered: the callback that was not read is one of its callers.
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
	skipped := 0 // the records left out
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
