package parse

import (
	"slices"
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A value that code replaces before the page gets it makes a safe page look weak. Code can do that in more
// ways than any list has: the lists that were tried each missed some, in every language. So this file does not
// ask what a line does. It counts. A value is certain to reach the page only in these cases:
//   - the call writes the map itself, as in show('list', { q });
//   - the map is in a variable that the code mentions exactly twice: where it gets the map, and where the
//     call hands it over. Nothing else can have touched it;
//   - the call hands over a whole part of the request, and the code mentions that part nowhere else.
//
// Everything else stays in Review. That holds back real findings, and it cannot confirm a safe page because of
// a form that nobody thought of. Before you add a case, read .zazz/learnings/page-calls/which-value-a-page-has.md.

// Mention is one place where the code names a variable.
type Mention struct {
	Name string // "" for a node that names no variable
	// Gives: the variable gets a value here. Value is that value, or nil where it is not written here, as for a
	// parameter. Declares: the function around this place owns the variable. An assignment does that in Python
	// and PHP, and not in JavaScript.
	// A place that is no variable, as in v.page = value, has a Value and no Name.
	Gives, Declares bool
	Value           *sitter.Node
	// Rebinds: the name can have another value because of this place, and it is no plain assignment: name += 'x', a
	// function, a class or an import of the same name, or an argument of PHP, which a function can take by reference.
	// Only a name that is followed asks for it (PageMaps.Only).
	Rebinds bool
}

// MapPart is one part of a map that the code writes: a key with its value, or all keys of another map (Spread).
// Without a name, the key is not known.
type MapPart struct {
	Name   string
	Value  *sitter.Node
	Spread bool
}

// MapCode is what the reader of a language says about its syntax: what a variable, a function and a map look
// like. It says nothing about what a line does.
type MapCode struct {
	File     string
	Source   []byte
	Mention  func(n *sitter.Node) Mention
	Function func(n *sitter.Node) bool
	// Inner is the value without brackets, await and type casts.
	Inner func(n *sitter.Node) *sitter.Node
	// Parts are the parts of a map that the code writes at this node.
	Parts func(n *sitter.Node) (parts []MapPart, ok bool)
	// Method is the call of a method on this value, or nil.
	Method func(n *sitter.Node) (call *sitter.Node, arguments bool)
	// Object is a variable with the fields behind it, as ctx and state in ctx.state, or nil for any other node. A key
	// that is a fixed text is a field.
	Object func(n *sitter.Node) []string
	// Step says how the program goes through a statement, or 0 (page_reach.go). A kind that is missing here only costs a question,
	// except one that jumps: break, continue and goto must be here.
	Step func(n *sitter.Node) Step
}

// PageMaps keeps the mentions of each file, which is walked once.
type PageMaps struct {
	files   map[string]map[string][]mention
	objects map[functionPlace][]objectUse
	texts   map[functionPlace]analysis.Evidence
	reach   map[functionPlace]*reach
}

type mention struct {
	Mention
	at    *sitter.Node
	order int
	*mentionScope
}

// The file walk visits every function's mentions, including its nested functions,
// in one interval. Each name's list is a subsequence of that same walk.
type mentionScope struct {
	fn         stretch
	parent     *mentionScope
	start, end int
	last       map[string]int // one-based order of the last declaration here
}

type stretch struct{ start, end uint }

func (s stretch) has(o stretch) bool { return s.start <= o.start && o.end <= s.end }

func (m *PageMaps) mentions(c MapCode, name string, any *sitter.Node) []mention {
	if names, known := m.files[c.File]; known {
		return names[name]
	}
	for any.Parent() != nil {
		any = any.Parent()
	}
	names := map[string][]mention{}
	order := 0
	var walk func(n *sitter.Node, scope *mentionScope)
	walk = func(n *sitter.Node, scope *mentionScope) {
		if v := c.Mention(n); v.Name != "" {
			names[v.Name] = append(names[v.Name], mention{v, n, order, scope})
			order++
			if v.Declares {
				if scope.last == nil {
					scope.last = make(map[string]int)
				}
				scope.last[v.Name] = order
			}
		}
		function := c.Function(n)
		if function {
			scope = &mentionScope{fn: stretchOf(n), parent: scope, start: order}
		}
		for _, child := range Children(n) {
			walk(child, scope)
		}
		if function {
			scope.end = order
		}
	}
	file := &mentionScope{fn: stretch{0, any.EndByte() + 1}}
	walk(any, file)
	file.end = order
	if m.files == nil {
		m.files = map[string]map[string][]mention{}
	}
	m.files[c.File] = names
	return names[name]
}

// variable returns the mentions of the variable at n in the function that owns it, with the functions inside
// of that one. Another variable of the same name in there counts too, which holds a finding back. One that a
// block of JavaScript declares makes the function around the block the owner: `alone` can then miss a mention.
// The result shares the file index and must be read only.
func (m *PageMaps) variable(c MapCode, n *sitter.Node) (all []mention, owner stretch) {
	name := c.Mention(n).Name
	all = m.mentions(c, name, n)
	if len(all) == 0 {
		return nil, owner
	}
	// Nodes can start at the same byte. Only the original node is a match.
	start := n.StartByte()
	i := sort.Search(len(all), func(i int) bool { return all[i].at.StartByte() >= start })
	for i < len(all) && all[i].at.StartByte() == start && all[i].at.Id() != n.Id() {
		i++
	}
	if i == len(all) || all[i].at.Id() != n.Id() {
		return nil, owner
	}
	// A later declaration in an outer function wins over an earlier inner one.
	var found *mentionScope
	last := 0
	for scope := all[i].mentionScope; scope != nil; scope = scope.parent {
		if at := scope.last[name]; at > last {
			found, last = scope, at
		}
	}
	if found == nil {
		return slices.Clip(all), stretch{0, ^uint(0)}
	}
	lo := sort.Search(len(all), func(j int) bool { return all[j].order >= found.start })
	hi := sort.Search(len(all), func(j int) bool { return all[j].order >= found.end })
	return all[lo:hi:hi], found.fn
}

// once returns what a variable got, when the code mentions it only there and at n.
func (m *PageMaps) once(c MapCode, n *sitter.Node) *sitter.Node {
	all, _ := m.variable(c, n)
	if len(all) != 2 {
		return nil
	}
	if all[0].at.Id() == n.Id() {
		return all[1].Value
	}
	return all[0].Value
}

// arrives reports that the page gets the value that this map has under the name. Without a name, it is a whole
// part of the request.
func (m *PageMaps) arrives(c MapCode, n *sitter.Node, name string, whole bool) bool {
	if n = c.Inner(n); n == nil {
		return false
	}
	if parts, ok := c.Parts(n); ok {
		var from *sitter.Node
		for _, p := range parts {
			switch {
			case p.Spread && name != "", p.Name == "" && !p.Spread:
				from = nil // it can have the name, and it wins
			case p.Name == name:
				if from != nil {
					return false // two of them can have it
				}
				from = p.Value
			}
		}
		if name == "" {
			return m.arrives(c, from, "", whole)
		}
		return m.steady(c, from, whole)
	}
	if given := m.once(c, n); given != nil {
		return m.arrives(c, given, name, whole)
	}
	return whole && m.alone(c, n)
}

// steady reports that nothing changes one value between its place in the code and the page. A text cannot
// change, and the reader follows each new text that its variable gets, unless another function gives it one. A
// map can change by every mention, so a variable with a map counts as one that is handed over by itself.
func (m *PageMaps) steady(c MapCode, n *sitter.Node, whole bool) bool {
	if n = c.Inner(n); n == nil {
		return false
	}
	if c.Mention(n).Name != "" {
		all, owner := m.variable(c, n)
		isMap := whole
		for _, v := range all {
			if v.Gives && v.fn != owner {
				return false
			}
			if v.Value != nil {
				_, written := c.Parts(c.Inner(v.Value))
				isMap = isMap || written
			}
		}
		if !isMap {
			return true
		}
		if given := m.once(c, n); given != nil {
			return m.steady(c, given, whole)
		}
		return whole && m.alone(c, n)
	}
	if whole {
		return m.alone(c, n)
	}
	return !slices.ContainsFunc(Children(n), func(child *sitter.Node) bool { return !m.steady(c, child, false) })
}

// alone reports a part of the request that is mentioned only here in the function that owns its variable: after
// req.query.q = 'x' the page gets another req.query, also in a callback. The code of a part names one variable and
// writes no map: merge(req.query, { q: 'x' }) and merge(req.query, defaults) can replace a value.
func (m *PageMaps) alone(c MapCode, n *sitter.Node) bool {
	var names []*sitter.Node
	var look func(*sitter.Node)
	look = func(at *sitter.Node) {
		if _, ok := c.Parts(at); ok || c.Mention(at).Name != "" {
			names = append(names, at)
		}
		for _, child := range Children(at) {
			look(child)
		}
	}
	if look(n); len(names) != 1 {
		return false
	}
	text, count := n.Utf8Text(c.Source), 0
	_, owner := m.variable(c, names[0])
	around := n
	for around.Parent() != nil && (around.StartByte() > owner.start || around.EndByte() < owner.end) {
		around = around.Parent()
	}
	var walk func(*sitter.Node)
	walk = func(at *sitter.Node) {
		if at.EndByte()-at.StartByte() < uint(len(text)) || count > 1 {
			return
		}
		if at.Utf8Text(c.Source) == text && at.Kind() == n.Kind() {
			count++
			return
		}
		for _, child := range Children(at) {
			walk(child)
		}
	}
	walk(around)
	return count == 1
}

// Settle marks each value of an argument that is not certain to be the one that the page gets. one says that
// the argument is one value, and no map of them. whole reports a whole part of the request, whose names the
// page can use.
func Settle[V any](m *PageMaps, c MapCode, argument *sitter.Node, handed []PageValue[V], one bool, whole func(V) bool) []PageValue[V] {
	parts, _ := c.Parts(c.Inner(argument))
	for i, h := range handed {
		if one {
			handed[i].Unsettled = h.Unsettled || !m.steady(c, argument, whole(h.Value))
			continue
		}
		handed[i].Unsettled = h.Unsettled || !m.arrives(c, argument, h.Name, whole(h.Value))
		if h.Name == "" {
			for _, p := range parts {
				if p.Name != "" {
					handed[i].Beside = append(handed[i].Beside, p.Name)
				}
			}
		}
	}
	return handed
}

// Last reports that nothing can replace what this call gave its page: view('list').with('q', q). The object that
// it is called on, and the variable that gets its result, are mentioned nowhere else, and only a call
// without arguments may follow, as in render(). A result in a place that is no variable can be changed from
// anywhere. object is nil for a call on no object of a page.
func (m *PageMaps) Last(c MapCode, object, call *sitter.Node) bool {
	if object = c.Inner(object); object != nil && c.Mention(object).Name != "" && m.once(c, object) == nil {
		return false
	}
	ends := func(n *sitter.Node) bool {
		next, arguments := c.Method(n)
		if next == nil {
			return true
		}
		after, _ := c.Method(next)
		return !arguments && after == nil
	}
	if next, _ := c.Method(call); next != nil {
		return ends(call)
	}
	result := call
	for p := call.Parent(); p != nil && c.Inner(p) != nil && c.Inner(p).Id() == call.Id(); p = p.Parent() {
		result = p
	}
	if p := result.Parent(); p != nil {
		for _, child := range Children(p) {
			if v := c.Mention(child); v.Value != nil && v.Value.Id() == result.Id() {
				all, _ := m.variable(c, child) // none without a name
				return len(all) == 2 && !slices.ContainsFunc(all, func(v mention) bool { return !ends(v.at) })
			}
		}
	}
	return true
}

// Children are the named children of a node. The library finds the child with an index from the first one on,
// so a loop over the index takes quadratic time in a function or a map with thousands of lines.
func Children(n *sitter.Node) []*sitter.Node {
	if n == nil {
		return nil
	}
	count := n.NamedChildCount()
	out := make([]*sitter.Node, 0, count)
	if count < 16 {
		for i := range count {
			out = append(out, n.NamedChild(i))
		}
		return out
	}
	cursor := n.Walk()
	defer cursor.Close()
	nodes := n.NamedChildren(cursor)
	for i := range nodes {
		out = append(out, &nodes[i])
	}
	return out
}
