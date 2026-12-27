package langjs

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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
