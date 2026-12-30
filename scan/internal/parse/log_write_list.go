package parse

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// LogWriteList are the writes that stand in the body of one function, those of the functions in
// it included. The walk of the body notes the writes that it meets (Met). A walk skips some parts
// of a body, and such a part must not count as one without a write: Passed gives each write that
// the walk has passed and not met.
type LogWriteList struct {
	body   analysis.Span
	writes []LogWriteNode // from the place of the walk on
	at     map[uintptr][]LogWriteNode
	met    map[uintptr]bool

	// What the lists of the functions that call this one are made of.
	params []string // the names of the parameters
	syntax LogWriteSyntax
	gives  []logGiven // the writes that a call leads to
	given  map[string]bool
	calls  []*logCall
	set    map[string]uint // where a name of the function gets its first value
	by     []*LogWriteList // the functions that call this one
	any    bool            // it leads to more writes than the limit
	size   int             // the number of writes. Those of its loop count once, whatever call leads to them
	once   map[string]bool // the paths that its loop writes to
	queued bool

	// Functions that call each other have the same loop. number and low find it (Tarjan's algorithm).
	number, low, loop int
}

// logGiven is a write that a call of a function leads to.
type logGiven struct {
	called bool
	path   logPath
}

// logCall is a call of a function of the project, or one that gets such a function (handed). done is
// how many of its writes are listed here, and seen are their paths, each listed once.
type logCall struct {
	to        *LogWriteList
	object    bool
	args      []logArg
	handed    bool
	in        []logPath // what stands in a call that gets the function
	from, end uint
	done      int
	seen      map[string]bool
}

// logArg is an argument, and the name that it is given by, or "".
type logArg struct {
	name  string
	paths []logPath
}

// LogWrite is what a node writes to: a name, a field, or the object of a call whose result nothing
// uses. Name is then the fixed text of the first argument of the call.
type LogWrite struct {
	Target *sitter.Node
	Called bool
	Name   string
}

// LogWriteNode is a write in the code. The code before end runs before it. Inside says that it
// stands in a function inside the one that is read, which can run at any time.
type LogWriteNode struct {
	Called, Inside bool
	paths          []logPath // what the target can stand for
	node           uintptr
	from, end      uint
}

// logPath is a name of the function that is read, and the keys after it. "" is a key that is not a
// fixed text. Without a root nothing is known about the name in front, and it is the first key.
// within says that the path can start at any part of what the name holds, part that the
// path stands in an expression that can give something else, and block that the name is one of a
// block: only the walk of the block knows it. inside is set while an object is searched: the path
// starts at a field of it. under are the keys that lead to this in a literal object, such as q in
// { q: req }.
type logPath struct {
	root                string
	keys, under         []string
	within, part, block bool
	inside              bool
}

// LogWriteSyntax is what LogLists asks the reader of a language.
type LogWriteSyntax interface {
	// Writes returns what a node writes to, itself and not what stands in it.
	Writes(n *sitter.Node) []LogWrite
	// Path returns the name in front of a path and the keys after it, "" for a key that is not a
	// fixed text. Without a name in front the root is "".
	Path(n *sitter.Node) (root string, keys []string)
	// Runs returns the part of a node before which a write in its header runs, and the part of it
	// that runs after all others, such as the update of a for loop. Both can be nil.
	Runs(n *sitter.Node) (before, last *sitter.Node)
	// Scope returns the names that a node has for itself, when it is a function or has such names.
	Scope(n *sitter.Node) LogScope
	// Leads returns the names that a node gives a value.
	Leads(n *sitter.Node) []LogLead
	// Entry returns the key and the value of an entry of a literal object or list. The key is "" when
	// it is not a fixed text.
	Entry(n *sitter.Node) (key string, value *sitter.Node)
	// Function returns the function of the project that a call calls, or that an argument names.
	Function(n *sitter.Node) (LogFunction, bool)
	// Global reports a name that means the same in every function of the project.
	Global(name string) bool
}

// LogFunction is a function of the project. Object says that its first parameter is the object
// that the call is made on.
type LogFunction struct {
	File   string
	Node   *sitter.Node
	Syntax LogWriteSyntax
	Object bool
}

// LogScope are the own names of a node. Early says that a function can run before the place where
// it stands, and Skip that the reader enters it by a call only.
type LogScope struct {
	Function, Early, Skip bool
	Names                 map[string]LogName
}

// LogName is an own name. A parameter has the number of its argument, from 1, and the keys that
// lead to its value from there. Reference says that a write to it is one to the argument, and Copy
// that the name holds what the same name outside held.
type LogName struct {
	Argument        int
	Keys            []string
	Reference, Copy bool
}

// LogLead is a name that the code gives the value of From, or the part of it behind Keys. Item
// says that it is one of the values in From.
type LogLead struct {
	Name string
	From *sitter.Node
	Keys []string
	Item bool
}

// LogWriteTo is a write to a name that a reader finds itself.
func LogWriteTo(name string) LogWriteNode { return LogWriteNode{paths: []logPath{{root: name}}} }

// Where a list is cut, any field can be written, so the record stays open:
//
//   - maxLogPaths is how many things a name can stand for,
//   - maxLogWrites how many writes stand in a function, and maxLogListed how many it leads to with
//     those of the functions that it calls. A function that calls one above the limit is above it too,
//   - maxLogKeys how many keys the path of a write in a called function has. logBelow stands for the
//     others.
const (
	maxLogPaths  = 32
	maxLogWrites = 4096
	maxLogListed = 8192
	maxLogKeys   = 8
)

// logBelow is a key that stands for any keys, one or more. No text of the code is equal to it.
const logBelow = "\x00"

// LogLists are the lists of the functions of a project, each read once.
type LogLists struct {
	lists map[analysis.Span]*LogWriteList
	added []*LogWriteList // not finished
	stack []*LogWriteList // those whose loop is not known yet
	count int
}

// Of returns the writes in the body of a function, from its start on. Functions can call each other,
// so the list and those of all functions behind it are finished together: no list is used before.
func (ls *LogLists) Of(file string, body *sitter.Node, syntax LogWriteSyntax) *LogWriteList {
	if body == nil {
		return nil
	}
	l := ls.list(file, body, syntax)
	added := ls.added
	ls.added = nil
	for i := len(added) - 1; i >= 0; i-- { // the called ones first
		added[i].queued = true
	}
	for queue := added; len(queue) > 0; {
		f := queue[len(queue)-1]
		if queue = queue[:len(queue)-1]; f.take() {
			for _, by := range f.by {
				if !by.queued {
					by.queued = true
					queue = append(queue, by)
				}
			}
		}
	}
	for _, f := range added {
		f.calls, f.given, f.set, f.by, f.once = nil, nil, nil, nil, nil
		slices.SortStableFunc(f.writes, func(a, b LogWriteNode) int { return cmp.Compare(a.end, b.end) })
	}
	return l.Clone()
}

// list reads a function and those that it calls. The writes behind the calls are not listed yet.
func (ls *LogLists) list(file string, body *sitter.Node, syntax LogWriteSyntax) *LogWriteList {
	at := Span(file, body)
	if l := ls.lists[at]; l != nil {
		return l
	}
	if ls.lists == nil {
		ls.lists = map[analysis.Span]*LogWriteList{}
	}
	l := &LogWriteList{body: at, syntax: syntax, at: map[uintptr][]LogWriteNode{}, given: map[string]bool{}, set: map[string]uint{}, once: map[string]bool{}}
	ls.count++
	l.number, l.low = ls.count, ls.count
	ls.lists[at], ls.added, ls.stack = l, append(ls.added, l), append(ls.stack, l)
	c := logWriteCollector{lists: ls, list: l, syntax: syntax, names: map[string][]*logName{}, calls: map[string][]*sitter.Node{}}
	c.callsIn(body)
	if fn := body.Parent(); fn != nil {
		if scope := syntax.Scope(fn); scope.Function || scope.Skip {
			for name, own := range scope.Names {
				if own.Argument > 0 {
					c.names[name] = []*logName{{free: true, reference: own.Reference, paths: []logPath{{root: logArgument(own.Argument), keys: own.Keys}}}}
					l.params = append(l.params, make([]string, max(0, own.Argument-len(l.params)))...)
					l.params[own.Argument-1] = name
				}
			}
		}
	}
	c.collect(body, 0, 0)
	for _, w := range c.writes {
		if !w.Inside {
			l.at[w.node], l.writes = append(l.at[w.node], w), append(l.writes, w)
		}
		for _, p := range w.paths {
			l.add(w, p, w.Inside)
		}
	}
	l.any, l.size = len(c.writes) > maxLogWrites, len(l.writes)
	l.limit()
	for l.low == l.number && l.loop == 0 {
		last := len(ls.stack) - 1
		ls.stack[last].loop, ls.stack = l.number, ls.stack[:last]
	}
	return l
}

// add lists a write to a path for the functions that call this one, and for the walk of this one.
func (l *LogWriteList) add(w LogWriteNode, p logPath, walk bool) {
	if p.root == "" { // the name of a part of the request decides (LogWrites.unknown)
		if p.keys = p.keys[logPartAt(p.keys):]; len(p.keys) == 0 {
			return
		}
	}
	if p.root == logAnything {
		p = logPath{root: logAnything}
	}
	argument := strings.HasPrefix(p.root, "#")
	if argument || p.root == "" || p.root == logAnything || l.syntax.Global(p.root) {
		if id := p.id(w.Called); !l.given[id] {
			l.given[id], l.gives = true, append(l.gives, logGiven{w.Called, p})
		}
	}
	if walk && !argument { // the walk knows a parameter by its name, and the write is listed for that too
		w.paths, w.end = []logPath{p}, max(w.end, l.set[p.root]) // a function that stands before the value of the name
		l.writes = append(l.writes, w)
	}
}

// full reports more writes than the limit. A longer list than an entry looks at says no more either.
func (l *LogWriteList) full() bool { return l.size > maxLogListed || len(l.writes) > maxLogWork }

// limit gives a function that leads to too many writes one to any field, from its start on.
func (l *LogWriteList) limit() {
	if l.any = l.any || l.full(); l.any {
		l.writes, l.at, l.gives, l.calls = []LogWriteNode{{Inside: true, paths: []logPath{{root: logAnything}}}}, nil, nil, nil
	}
}

// take lists the writes behind the calls that are not listed yet. It reports whether the functions
// that call this one have something to take.
func (l *LogWriteList) take() bool {
	l.queued = false
	if l.any {
		return false // the functions that call it have seen that
	}
	before := len(l.gives)
	for _, call := range l.calls {
		loop := call.to.loop == l.loop
		l.any = l.any || call.to.any
		for ; call.done < len(call.to.gives) && !l.any; call.done++ {
			write := call.to.gives[call.done]
			for _, p := range call.paths(write.path) {
				p, called := p.short(write.called, loop)
				if id := p.id(called); !call.seen[id] {
					call.seen[id] = true
					listed := len(l.writes)
					l.add(LogWriteNode{Called: called, Inside: true, from: call.from, end: call.end}, p, true)
					if len(l.writes) > listed && !(loop && l.once[id]) {
						l.size++
						if loop {
							l.once[id] = true
						}
					}
				}
			}
			l.any = l.full()
		}
	}
	l.limit()
	return l.any || len(l.gives) > before
}

// paths gives what a path of the called function is in this one.
func (k *logCall) paths(p logPath) (out []logPath) {
	number, argument := strings.CutPrefix(p.root, "#")
	if !argument {
		return []logPath{p}
	}
	i, _ := strconv.Atoi(number)
	name := k.to.params[i-1]
	if k.object {
		i--
	}
	if k.handed {
		if len(p.keys) > 0 {
			out = itemPaths(k.in, p.keys)
		}
	} else {
		position := 0
		for _, arg := range k.args {
			if arg.name == "" {
				position++
			}
			if arg.name == name && name != "" || arg.name == "" && position == i {
				out = behind(arg.paths, p.keys)
				break
			}
		}
	}
	out = slices.DeleteFunc(out, func(to logPath) bool { return len(to.under) > 0 })
	for i := range out {
		out[i].within = out[i].within || p.within
	}
	return out
}

// short cuts a path with too many keys. The last part of the request that it names stays, because it
// decides when nothing is known about the name in front. In a loop of calls many ways lead to one
// write, and a path grows with each round. There only the field stays, at any depth.
func (p logPath) short(called, loop bool) (logPath, bool) {
	n := slices.Index(p.keys, logBelow)
	if n > 0 && p.keys[n-1] == "" { // one of the keys that logBelow stands for
		n--
		p.keys = slices.Delete(slices.Clone(p.keys), n, n+1)
	} else if n < 0 {
		n = len(p.keys)
	}
	field := len(p.keys) - 1
	if called && loop && field > 0 && p.keys[field-1] == "" { // a call on any field
		called = false
		p.keys = append(append(slices.Clone(p.keys[:field-1]), logBelow), p.keys[field])
	} else if called {
		field-- // the last key is the first argument of the call
	}
	switch {
	case p.root == "":
	case loop && field > 0:
		part := logPartAt(p.keys)
		var keys []string
		if part > 0 {
			keys = append(keys, logBelow)
		}
		if part < field {
			keys = append(keys, p.keys[part])
		}
		if part < field-1 {
			keys = append(keys, logBelow)
		}
		p.keys = append(keys, p.keys[field:]...)
	case n > maxLogKeys:
		first, last := maxLogKeys-1, []string{""}
		if part := max(logPartAt(p.keys), first); part < len(p.keys) {
			if last = p.keys[part:]; len(last) > 3 && last[1] == logBelow {
				last = []string{last[0], logBelow, last[len(last)-1]}
			} else if len(last) > 3 {
				last = []string{last[0], last[1], logBelow, last[len(last)-1]}
			}
		}
		p.keys, called = append(append(slices.Clone(p.keys[:first]), logBelow), last...), false
	}
	return p, called
}

// logPartAt is the place of the last key that names a part of the request, or the number of keys.
func logPartAt(keys []string) int {
	for i := len(keys) - 1; i >= 0; i-- {
		if class, _, _ := LogDataClass(nil, keys[i], ""); class == "container" {
			return i
		}
	}
	return len(keys)
}

// id is the same for two writes that say the same.
func (p logPath) id(called bool) string {
	return fmt.Sprintf("%t%t%t%t%q%q", called, p.within, p.part, p.block, p.root, p.keys)
}

// logArgument is the root that stands for an argument of a call, from 1, and logAnything the one
// of a write that can be to any part of the request.
func logArgument(i int) string { return "#" + Itoa(i) }

const logAnything = "*"

// logName is a name in the code that is listed. free: it is one of the function that is read, so
// the reader can know it too.
type logName struct {
	free, block, copy, reference bool
	paths                        []logPath
}

type logWriteCollector struct {
	lists  *LogLists
	list   *LogWriteList
	syntax LogWriteSyntax
	writes []LogWriteNode
	names  map[string][]*logName     // the innermost last
	calls  map[string][]*sitter.Node // by the name of a function: calls of it, and calls that get it
}

// callsIn finds the calls in which a function is named, for the values of its parameters.
func (c *logWriteCollector) callsIn(n *sitter.Node) {
	if strings.Contains(n.Kind(), "call") {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			for _, part := range append([]*sitter.Node{n.NamedChild(i)}, logArguments(n.NamedChild(i))...) {
				if root, keys := c.syntax.Path(part); root != "" && len(keys) == 0 {
					c.calls[root] = append(c.calls[root], n)
				}
			}
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c.callsIn(n.NamedChild(i))
	}
}

// logArguments are the arguments when n is a list of them.
func logArguments(n *sitter.Node) (out []*sitter.Node) {
	if !strings.HasPrefix(n.Kind(), "argument") {
		return nil
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if a := n.NamedChild(i); a.Kind() == "argument" && a.NamedChildCount() > 0 {
			out = append(out, a.NamedChild(a.NamedChildCount()-1))
		} else if a.Kind() != "comment" {
			out = append(out, a)
		}
	}
	return out
}

// collect lists what stands under n. end is the place after which it runs, or 0, and depth the
// number of functions around it.
func (c *logWriteCollector) collect(n *sitter.Node, end uint, depth int) {
	for _, l := range c.syntax.Leads(n) {
		if depth == 0 && c.list.set[l.Name] == 0 {
			c.list.set[l.Name] = n.EndByte()
		}
		c.lead(l)
	}
	if strings.Contains(n.Kind(), "call") {
		c.called(n, end)
	}
	before, last := c.syntax.Runs(n)
	for _, write := range c.syntax.Writes(n) {
		w := LogWriteNode{Called: write.Called, Inside: depth > 0, node: n.Id(), from: n.StartByte(), end: max(end, n.EndByte())}
		if before != nil {
			w.end = max(end, before.StartByte())
		}
		if end == logEarly {
			w.end = 0
		}
		root, keys := c.syntax.Path(write.Target)
		if write.Called {
			keys = append(keys, write.Name)
		}
		switch {
		case root != "":
			w.paths = c.target(root, keys)
		case write.Called:
		default: // a field of an expression, such as (request.headers or {})[key]
			w.paths = c.into(write.Target)
		}
		if len(w.paths) > 0 || !w.Inside {
			c.writes = append(c.writes, w)
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		child, at, inner := n.NamedChild(i), end, depth
		if last != nil && last.Id() == child.Id() && end != logEarly {
			at = max(end, n.EndByte())
		}
		scope := c.syntax.Scope(child)
		if scope.Skip {
			continue
		}
		if scope.Function {
			if inner++; scope.Early {
				at = logEarly
			}
		}
		own := c.scoped(child, scope)
		for name, to := range own {
			c.names[name] = append(c.names[name], to)
		}
		c.collect(child, at, inner)
		for name := range own {
			c.names[name] = c.names[name][:len(c.names[name])-1]
		}
	}
}

// called notes the functions of the project that a call runs or gets. The walk enters some of these
// calls itself, and to note a write twice changes nothing.
func (c *logWriteCollector) called(call *sitter.Node, end uint) {
	args := c.argumentsOf(call)
	add := func(n *sitter.Node, k logCall) *logCall {
		fn, ok := c.syntax.Function(n)
		body := c.list.body
		if !ok || fn.File == body.File && fn.Node.StartByte() >= uint(body.StartByte) && fn.Node.EndByte() <= uint(body.EndByte) && !c.syntax.Scope(fn.Node).Skip {
			return nil // listed where it stands
		}
		at := fn.Node.ChildByFieldName("body")
		if at == nil {
			return nil
		}
		k.to, k.object, k.seen = c.lists.list(fn.File, at, fn.Syntax), fn.Object, map[string]bool{}
		if k.from, k.end = call.StartByte(), max(end, call.EndByte()); end == logEarly {
			k.end = 0
		}
		if k.to.loop == 0 {
			c.list.low = min(c.list.low, k.to.low)
		}
		k.to.by, c.list.calls = append(k.to.by, c.list), append(c.list.calls, &k)
		return &k
	}
	if k := add(call, logCall{}); k != nil {
		for _, arg := range args {
			name, value := "", arg
			if strings.HasPrefix(arg.Kind(), "keyword") {
				name, value = c.syntax.Entry(arg)
			}
			k.args = append(k.args, logArg{name, c.values(value)})
		}
	}
	for _, arg := range args {
		if root, keys := c.syntax.Path(arg); root == "" || len(keys) > 0 {
			continue
		}
		if k := add(arg, logCall{handed: true}); k != nil {
			k.in = c.pathsIn(call, arg)
		}
	}
}

// anyOf gives what stands behind these keys in any part of a call but one.
func (c *logWriteCollector) anyOf(call, without *sitter.Node, keys []string) []logPath {
	return itemPaths(c.pathsIn(call, without), keys)
}

// itemPaths gives what stands behind these keys in any part of what the paths lead to.
func itemPaths(paths []logPath, keys []string) (out []logPath) {
	for _, p := range paths {
		p.keys, p.under, p.within = append(slices.Clip(p.keys), keys...), nil, true
		out = addLogPaths(out, p)
	}
	return out
}

// logEarly is the end of what stands in a function that can run before its place.
const logEarly = ^uint(0)

// scoped gives the names of a scope what they can stand for: a parameter what the calls give it.
func (c *logWriteCollector) scoped(n *sitter.Node, scope LogScope) map[string]*logName {
	out := map[string]*logName{}
	var given func(argument int, name string, keys []string) []logPath
	for name, own := range scope.Names {
		to := &logName{block: !scope.Function, copy: own.Copy}
		if out[name] = to; own.Argument > 0 {
			if given == nil {
				given = c.given(n)
			}
			to.paths = given(own.Argument, name, own.Keys)
		}
	}
	return out
}

// given finds the calls that can run a function: the one that it is written in, and those that name
// it. In a call of the function a parameter has its argument. A call that gets the function can give
// it anything that stands in the call, or something that is not known.
func (c *logWriteCollector) given(fn *sitter.Node) func(int, string, []string) []logPath {
	var direct [][]*sitter.Node
	var all []*sitter.Node
	name := ""
	at, around := fn, fn.Parent()
	for around != nil && (strings.Contains(around.Kind(), "argument") || around.Kind() == "parenthesized_expression") {
		at, around = around, around.Parent()
	}
	switch {
	case around == nil:
	case strings.Contains(around.Kind(), "call") && at.Id() == fn.Id() || strings.Contains(around.Kind(), "call") && at.Kind() == "parenthesized_expression":
		direct = append(direct, c.argumentsOf(around))
	case strings.Contains(around.Kind(), "call"):
		all = append(all, around)
	default:
		if id := fn.ChildByFieldName("name"); id != nil {
			name, _ = c.syntax.Path(id)
		} else {
			for _, field := range []string{"name", "left"} {
				if id := around.ChildByFieldName(field); id != nil && name == "" {
					name, _ = c.syntax.Path(id)
				}
			}
		}
	}
	if name != "" {
		for _, call := range c.calls[name] {
			if root, keys := c.syntax.Path(call.NamedChild(0)); root == name && len(keys) == 0 {
				direct = append(direct, c.argumentsOf(call))
			} else {
				all = append(all, call)
			}
		}
	}
	return func(argument int, name string, keys []string) (out []logPath) {
		if len(direct) == 0 || len(all) > 0 {
			if out = []logPath{{keys: keys}}; len(keys) == 0 {
				out[0].keys = []string{name}
			}
		}
		for _, args := range direct {
			if argument <= len(args) {
				out = addLogPaths(out, c.from(args[argument-1], keys)...)
			}
		}
		for _, call := range all {
			out = addLogPaths(out, c.anyOf(call, fn, keys)...)
		}
		return out
	}
}

func (c *logWriteCollector) argumentsOf(call *sitter.Node) (out []*sitter.Node) {
	for i := uint(0); i < call.NamedChildCount(); i++ {
		out = append(out, logArguments(call.NamedChild(i))...)
	}
	return out
}

// addLogPaths joins paths and keeps each once.
func addLogPaths(to []logPath, more ...logPath) []logPath {
	for _, p := range more {
		if slices.ContainsFunc(to, func(o logPath) bool {
			return o.root == p.root && o.within == p.within && o.part == p.part && slices.Equal(o.keys, p.keys) && slices.Equal(o.under, p.under)
		}) {
			continue
		}
		if p.root == logAnything || len(to) == maxLogPaths {
			return []logPath{{root: logAnything}}
		}
		to = append(to, p)
	}
	return to
}

// target gives what the target of a write can be: the last key of each object that it can be a
// field of, or a name.
func (c *logWriteCollector) target(root string, keys []string) (out []logPath) {
	if i := slices.Index(keys, ""); i >= 0 {
		keys = keys[:i+1] // it can name any field, so nothing after it says more
	}
	if last := len(keys) - 1; last >= 0 {
		for _, p := range c.object(root, keys[:last]) {
			if len(p.under) == 0 {
				p.keys = append(slices.Clip(p.keys), keys[last])
				out = append(out, p)
			}
		}
		return out
	}
	own := c.own(root)
	if own == nil || own.free || own.block {
		out = append(out, logPath{root: root, block: own != nil && own.block})
	}
	if own != nil && own.reference {
		out = addLogPaths(out, own.paths...)
	}
	return out
}

// object gives what a path can stand for: itself, when the reader can know its name, and what the
// name was given.
func (c *logWriteCollector) object(root string, keys []string) (out []logPath) {
	own := c.own(root)
	if own == nil {
		return []logPath{{root: root, keys: keys}}
	}
	if own.free || own.block || own.copy {
		out = append(out, logPath{root: root, keys: keys, block: own.block})
	}
	return addLogPaths(out, behind(own.paths, keys)...)
}

// own is the innermost name in the code that is listed, or nil.
func (c *logWriteCollector) own(name string) *logName {
	if stack := c.names[name]; len(stack) > 0 {
		return stack[len(stack)-1]
	}
	return nil
}

// lead notes what a name was given.
func (c *logWriteCollector) lead(l LogLead) {
	var paths []logPath
	if l.Item {
		paths = itemPaths(c.pathsIn(l.From, nil), l.Keys)
	} else {
		paths = c.from(l.From, l.Keys)
	}
	paths = slices.DeleteFunc(paths, func(p logPath) bool { return p.root == l.Name && len(p.keys) == 0 })
	if len(paths) == 0 {
		return
	}
	to := c.own(l.Name)
	if to == nil {
		to = &logName{free: true}
		c.names[l.Name] = []*logName{to}
	}
	to.paths = addLogPaths(to.paths, paths...)
}

// from gives what the part of an expression behind these keys can stand for.
func (c *logWriteCollector) from(n *sitter.Node, keys []string) []logPath {
	return behind(c.values(n), keys)
}

// behind gives what the paths lead to behind these keys.
func behind(paths []logPath, keys []string) (out []logPath) {
	for _, p := range paths {
		if cut := slices.Index(keys, logBelow); cut >= 0 && cut < len(p.under) {
			front, under := slices.Clip(p.keys), p.under
			for _, rest := range restsBehind(under, keys) {
				p.keys, p.under = append(front, rest...), nil
				out = append(out, p)
			}
		} else if n := len(p.under); n <= len(keys) && slices.EqualFunc(p.under, keys[:n], sameField) {
			p.keys, p.under = append(slices.Clip(p.keys), keys[n:]...), nil
			out = append(out, p)
		} else if n > len(keys) && slices.EqualFunc(p.under[:len(keys)], keys, sameField) {
			p.under = p.under[len(keys):]
			out = append(out, p)
		}
	}
	return out
}

// restsBehind gives what can be left of keys behind other keys, when logBelow stands for some of them.
func restsBehind(under, keys []string) (out [][]string) {
	at := map[int]bool{0: true} // the places in keys that can come next
	for _, key := range under {
		next := map[int]bool{}
		for i := range at {
			if i < len(keys) && keys[i] == logBelow {
				next[i] = true
				i++ // or it ends here
			}
			if i < len(keys) && keys[i] != logBelow && sameField(key, keys[i]) {
				next[i+1] = true
			}
		}
		at = next
	}
	for i := range len(keys) + 1 {
		if at[i] || i > 0 && at[i-1] && keys[i-1] == logBelow {
			out = append(out, keys[i:])
		}
	}
	return out
}

// values gives what an expression can stand for.
func (c *logWriteCollector) values(n *sitter.Node) (out []logPath) {
	if n == nil {
		return nil
	}
	if root, keys := c.syntax.Path(n); root != "" {
		return c.object(root, keys)
	}
	if strings.Contains(n.Kind(), "call") { // it can give back what it gets
		for _, p := range c.pathsIn(n, nil) {
			p.part = true
			out = addLogPaths(out, p)
		}
		return out
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		child := n.NamedChild(i)
		if logChoices[n.Kind()] {
			out = addLogPaths(out, c.values(child)...)
		} else if logSpread[child.Kind()] { // the same keys, and other places of a list
			for _, p := range c.values(child.NamedChild(0)) {
				if len(p.under) > 0 && isIndex(p.under[0]) {
					p.under = append([]string{""}, p.under[1:]...)
				}
				out = addLogPaths(out, p)
			}
		} else if key, value := c.syntax.Entry(child); value != nil {
			for _, p := range c.values(value) {
				p.under = append([]string{key}, p.under...)
				out = addLogPaths(out, p)
			}
		}
	}
	return out
}

// logChoices are the expressions that give one of the values in them.
var logChoices = map[string]bool{"ternary_expression": true, "conditional_expression": true, "binary_expression": true, "boolean_operator": true,
	"parenthesized_expression": true, "await_expression": true, "await": true, "as_expression": true, "non_null_expression": true, "satisfies_expression": true, "by_ref": true,
	"reference_modifier": true}

// pathsIn gives what the paths in an expression can stand for, without those in a function.
func (c *logWriteCollector) pathsIn(n, without *sitter.Node) (out []logPath) {
	if n == nil || without != nil && n.Id() == without.Id() || c.syntax.Scope(n).Function {
		return nil
	}
	if root, _ := c.syntax.Path(n); root != "" {
		return c.values(n)
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		out = addLogPaths(out, c.pathsIn(n.NamedChild(i), without)...)
	}
	return out
}

// into takes a write to a field of an expression, such as (request.headers or {})[key], as one to
// any field of each object that stands in it. The request itself does not count there: what
// get_user(request) returns is rarely a part of it.
func (c *logWriteCollector) into(n *sitter.Node) (out []logPath) {
	for _, p := range c.pathsIn(n, nil) {
		p.keys, p.under, p.part = append(slices.Clip(p.keys), ""), nil, true
		out = append(out, p)
	}
	return out
}

// LogIndex is the place of an item in a list, or "" when another list stands before it or it is far
// behind.
func LogIndex(n *sitter.Node) string {
	list := n.Parent()
	for i := uint(0); list != nil && i < min(list.NamedChildCount(), 64); i++ {
		item := list.NamedChild(i)
		if item.Id() == n.Id() {
			return Itoa(int(i))
		}
		if first := item.NamedChild(0); logSpread[item.Kind()] || first != nil && logSpread[first.Kind()] {
			return ""
		}
	}
	return ""
}

var logSpread = map[string]bool{"spread_element": true, "list_splat": true, "dictionary_splat": true, "variadic_unpacking": true}

// LogResultUnused reports a call whose result nothing uses: such a call is there for its effect.
func LogResultUnused(call *sitter.Node) bool {
	for n, p := call, call.Parent(); p != nil; n, p = p, p.Parent() {
		kind, test := p.Kind(), p.ChildByFieldName("condition")
		if test == nil {
			test = p.ChildByFieldName("left")
		}
		if test == nil && kind == "conditional_expression" { // a if test else b
			test = p.NamedChild(1)
		}
		switch {
		case test != nil && test.Id() == n.Id():
			return false
		case kind == "expression_statement" || kind == "for_statement" && p.ChildByFieldName("right") == nil:
			return true
		case !logChoices[kind] && !logUnused[kind]:
			return false
		}
	}
	return false
}

// logUnused are more expressions that only pass on what stands in them.
var logUnused = map[string]bool{"unary_expression": true, "unary_op_expression": true, "not_operator": true, "error_suppression_expression": true,
	"sequence_expression": true, "expression_list": true, "tuple": true}

// Clone is the list for another walk of the code from here on.
func (l *LogWriteList) Clone() *LogWriteList {
	if l == nil {
		return nil
	}
	c := *l
	if c.met = map[uintptr]bool{}; l.met != nil {
		c.met = maps.Clone(l.met)
	}
	return &c
}

// Met returns the writes of a node that the walk notes itself.
func (l *LogWriteList) Met(n *sitter.Node) []LogWriteNode {
	if l == nil || len(l.at[n.Id()]) == 0 {
		return nil
	}
	if l.met == nil {
		l.met = map[uintptr]bool{}
	}
	l.met[n.Id()] = true
	return l.at[n.Id()]
}

// Passed notes the writes up to this place that the walk did not meet, each of them once. A place
// in other code, such as the default value of a parameter of a function that is called, passes none.
func (w *LogWrites) Passed(l *LogWriteList, file string, at uint, names LogNames) {
	if w == nil || l == nil || file != l.body.File || at < uint(l.body.StartByte) || at > uint(l.body.EndByte) {
		return
	}
	for len(l.writes) > 0 && l.writes[0].end <= at {
		n := l.writes[0]
		l.writes = l.writes[1:]
		if n.Inside || !l.met[n.node] {
			w.look(n, names)
		}
	}
}
