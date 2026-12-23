package parse

import (
	"cmp"
	"maps"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A page gets its values in a map, and code can fill, change and copy a map in more ways than a list of
// the dangerous ones can have: each list that was tried missed one, and a value that was replaced before
// the page got it was reported. So this file lists the few cases in which a value is certain to arrive:
//   - the call writes the map itself, as in show('list', { q });
//   - the map is in a variable that only reads and writes of a fixed key touch before the call, and the
//     last write of the key has the value.
//
// Everything else is not certain, and the finding stays in Review. A form that nobody thought of is then
// held back, and not reported wrongly. The reader of a language says in MapCode what its syntax means, and
// the rule itself is here, once.

// TouchKind is what one mention of a variable does to the map in it.
type TouchKind int

const (
	TouchOther    TouchKind = iota // anything that is none of the kinds below: it can change every value
	TouchRead                      // changes nothing: d.q, { ...d }, if (d)
	TouchDeclares                  // makes the variable: const d = { q }, a parameter
	TouchGives                     // gives a known variable another value: d = { q }
	TouchWrites                    // sets or removes one fixed key: d.q = q, delete d.q
	TouchAdds                      // adds to what is there and replaces nothing: d.q += q, rows.push(q)
)

// Touch is one mention of a variable.
type Touch struct {
	Kind  TouchKind
	Line  *sitter.Node // what a value passes that arrives by this: the assignment, not only its target
	Key   string       // of TouchWrites, and of TouchAdds for a key
	Value *sitter.Node // what is assigned, or nil where the code does not say it
	Scope *sitter.Node // of TouchDeclares: where the variable is known, nil for the whole file

	at           *sitter.Node
	start        uint    // of at: each question to the tree library costs time, and a name can have thousands of mentions
	line         stretch // of Line
	fn           stretch // the function around it
	endsAt       uint    // the end of the return that it stands in, or 0
	declaredHere stretch
}

type stretch struct{ start, end uint }

func (p stretch) has(at uint) bool     { return p.start <= at && at < p.end }
func stretchOf(n *sitter.Node) stretch { return stretch{n.StartByte(), n.EndByte()} }
func spanWithin(s analysis.Span, p stretch) bool {
	return p.start <= uint(s.StartByte) && uint(s.EndByte) <= p.end
}

// MapPart is one part of a map that the code writes: a key with its value, another map whose keys it
// takes (Spread), or, without a name, a key that is not known.
type MapPart struct {
	Name   string
	Value  *sitter.Node // nil where the name alone says what the value is: compact('q')
	Spread bool
}

// MapCode is what the reader of a language says about its syntax.
type MapCode struct {
	File string
	// Touch says what a mention of a variable does. name is "" for a node that is no variable.
	Touch func(n *sitter.Node) (name string, t Touch)
	// Function reports a function.
	Function func(n *sitter.Node) bool
	// Leaves reports a return or a throw: what stands in it reaches no later line.
	Leaves func(n *sitter.Node) bool
	// Inner is the value without brackets, await and type casts.
	Inner func(n *sitter.Node) *sitter.Node
	// Variable is the name of a plain variable, or "".
	Variable func(n *sitter.Node) string
	// Parts are the parts of a map that the code writes at this node.
	Parts func(n *sitter.Node) ([]MapPart, bool)
	// Called is the function of the project that a call calls, with the code of its file, or nil.
	Called func(call *sitter.Node) (MapCode, *sitter.Node)
	// Element is d and q for d.q and d['q'].
	Element func(n *sitter.Node) (variable *sitter.Node, key string)
	// Fixed reports a literal.
	Fixed func(n *sitter.Node) bool
	// Method is the call of a method on this value, or nil.
	Method func(n *sitter.Node) *sitter.Node
	// Names are the names that a call can set on its object. known is false when an argument can hold any name.
	Names func(call *sitter.Node) (names []string, known bool)
	// Target is the variable that gets this value, or nil.
	Target func(n *sitter.Node) *sitter.Node
}

// PageMaps keeps the touches of each file, which is walked once.
type PageMaps struct {
	files map[string]map[string]*mentions
}

// mentions are the touches of one name in a file, by the variable that they mean: two functions can have
// a variable with the same name.
type mentions struct {
	owner map[uint]stretch // by the start of the mention
	own   map[stretch][]Touch
}

func (m *PageMaps) mentions(c MapCode, root *sitter.Node, name string) *mentions {
	if names, known := m.files[c.File]; known {
		return names[name]
	}
	names := map[string][]Touch{}
	all := stretch{0, root.EndByte() + 1}
	var walk func(n *sitter.Node, fn stretch, endsAt uint)
	walk = func(n *sitter.Node, fn stretch, endsAt uint) {
		if variable, t := c.Touch(n); variable != "" {
			if t.Line == nil {
				t.Line = n
			}
			t.at, t.start, t.line, t.fn, t.endsAt = n, n.StartByte(), stretchOf(t.Line), fn, endsAt
			if t.Kind == TouchDeclares {
				t.declaredHere = all
				if t.Scope != nil {
					t.declaredHere = stretchOf(t.Scope)
				}
			}
			names[variable] = append(names[variable], t)
		}
		if c.Function(n) {
			fn, endsAt = stretchOf(n), 0
		}
		if c.Leaves(n) {
			endsAt = n.EndByte()
		}
		for _, child := range Children(n) {
			walk(child, fn, endsAt)
		}
	}
	walk(root, all, 0)
	if m.files == nil {
		m.files = map[string]map[string]*mentions{}
	}
	m.files[c.File] = make(map[string]*mentions, len(names))
	for name, touches := range names {
		m.files[c.File][name] = byVariable(touches, all)
	}
	return m.files[c.File][name]
}

// byVariable goes over the mentions once, from the first to the last, and keeps the scopes that are open:
// a file can mention a name thousands of times.
func byVariable(touches []Touch, all stretch) *mentions {
	var scopes, open []stretch
	for _, t := range touches {
		if t.Kind == TouchDeclares {
			scopes = append(scopes, t.declaredHere)
		}
	}
	slices.SortFunc(scopes, func(a, b stretch) int { return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(b.end, a.end)) })
	slices.SortStableFunc(touches, func(a, b Touch) int { return cmp.Compare(a.start, b.start) })
	out := &mentions{owner: map[uint]stretch{}, own: map[stretch][]Touch{}}
	for _, t := range touches {
		here := t.start
		for ; len(scopes) > 0 && scopes[0].start <= here; scopes = scopes[1:] {
			for len(open) > 0 && !open[len(open)-1].has(scopes[0].start) {
				open = open[:len(open)-1]
			}
			open = append(open, scopes[0])
		}
		for len(open) > 0 && !open[len(open)-1].has(here) {
			open = open[:len(open)-1]
		}
		scope := all
		if len(open) > 0 {
			scope = open[len(open)-1]
		}
		out.owner[here] = scope
		out.own[scope] = append(out.own[scope], t)
	}
	return out
}

// owned are the touches of the variable that this mention means.
func (m *PageMaps) owned(c MapCode, variable *sitter.Node) (own []Touch, self Touch) {
	all := m.mentions(c, rootOf(variable), c.Variable(variable))
	if all == nil {
		return nil, self
	}
	start := variable.StartByte()
	own = all.own[all.owner[start]]
	if i := slices.IndexFunc(own, func(t Touch) bool { return t.start == start }); i >= 0 {
		return own, own[i]
	}
	return nil, self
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

func rootOf(n *sitter.Node) *sitter.Node {
	for n.Parent() != nil {
		n = n.Parent()
	}
	return n
}

// mapState is what the code did to a variable before a place.
type mapState struct {
	given  *Touch // the last value that it got
	again  bool   // it had another one before, which a branch can keep
	gives  lines
	writes map[string][]Touch // by key: the last write, and what was added after it
	other  bool               // something else touched it
	moved  bool               // a function that can run at any time gives it another value
}

func (m *PageMaps) state(c MapCode, variable *sitter.Node, at uint) mapState {
	own, self := m.owned(c, variable)
	s := mapState{writes: map[string][]Touch{}}
	count, apart, start := 0, false, variable.StartByte()
	for i := range own {
		t := &own[i]
		here := t.start
		if t.Kind == TouchRead || here == start || here >= at && self.fn.has(here) {
			continue
		}
		if t.Kind != TouchOther && t.line.has(at) {
			continue // d = { ...d, q }: the line is still computing its value
		}
		if !t.fn.has(at) {
			// A function can run at any time, so a line in another one has no order with this one: it still
			// counts when the variable got a new value here.
			apart, s.moved = true, s.moved || t.Kind == TouchGives || t.Kind == TouchDeclares
			continue
		}
		switch t.Kind {
		case TouchDeclares, TouchGives:
			count++
			s.given, s.again, s.other, s.writes = t, count > 1, false, map[string][]Touch{}
			s.gives = append(s.gives, passage{c.File, t.line})
		case TouchWrites:
			s.writes[t.Key] = []Touch{*t}
		case TouchAdds:
			if t.Key == "" {
				s.gives = append(s.gives, passage{c.File, t.line})
			} else if len(s.writes[t.Key]) > 0 {
				s.writes[t.Key] = append(s.writes[t.Key], *t)
			}
		default:
			s.other = s.other || t.endsAt == 0 || t.endsAt > at
		}
	}
	s.other = s.other || apart
	return s
}

// lines are the places of which a value has to have passed one. None means that nothing has to be shown.
type lines []passage

type passage struct {
	file string
	at   stretch
}

func (c MapCode) passage(n *sitter.Node) passage { return passage{c.File, stretchOf(n)} }

// SureNames says which names of a map are certain to have the value that the reader found.
type SureNames struct {
	names   map[string]lines // certain to have what passed these places
	written map[string]bool  // all names that the code writes or removes
	rest    lines            // for a value without a name
	changed bool             // something can have changed the values without a name
}

// set notes what a key has now, whatever it had before.
func (s SureNames) set(name string, l lines, certain bool) {
	s.written[name] = true
	delete(s.names, name)
	if certain {
		s.names[name] = l
	}
}

// Sure reads what the code says about a map that a call hands over here.
func (m *PageMaps) Sure(c MapCode, n *sitter.Node) SureNames {
	return m.sure(c, n, n.StartByte(), n.StartByte(), 8)
}

// sure looks at the map as it is at one place. used is where the page gets it: what a value of the map refers
// to can still change until then.
func (m *PageMaps) sure(c MapCode, n *sitter.Node, at, used uint, depth int) SureNames {
	out := SureNames{names: map[string]lines{}, written: map[string]bool{}}
	n = c.Inner(n)
	if n == nil || depth <= 0 {
		out.changed = true
		return out
	}
	if parts, ok := c.Parts(n); ok {
		opened := false
		for _, p := range parts {
			switch {
			case p.Spread:
				sub := m.sure(c, p.Value, p.Value.StartByte(), used, depth-1)
				if v := c.Inner(p.Value); !m.known(c, v, sub) {
					clear(out.names) // it can have each name that stands before it
					clear(out.written)
					if opened { // { ...req.query, ...more() }: what is certain is from the last one
						out.rest, sub.rest = nil, append(sub.rest, c.passage(p.Value))
						if c.Variable(v) != "" {
							if given := m.state(c, v, v.StartByte()).given; given != nil {
								sub.rest = append(sub.rest, passage{c.File, given.line})
							}
						}
					}
					opened = true
				}
				for name := range sub.written {
					l, certain := sub.names[name]
					out.set(name, l, certain)
				}
				out.rest, out.changed = append(out.rest, sub.rest...), out.changed || sub.changed
			case p.Name == "":
				clear(out.names)
				out.changed = true
			default:
				l, ok := m.inside(c, p.Value, used, depth-1)
				out.set(p.Name, l, ok && (p.Value == nil || !c.Fixed(p.Value)))
			}
		}
		return out
	}
	if c.Variable(n) == "" {
		if of, fn := c.Called(n); fn != nil {
			if given := onlyReturn(of, fn); given != nil { // def context(user): return {'name': user.name}
				return m.sure(of, given, given.StartByte(), given.StartByte(), depth-1)
			}
		}
		return out // what another call or the request gives has names that the code does not say
	}
	s := m.state(c, n, at)
	if s.other || s.given != nil && s.given.Value != nil && c.Variable(c.Inner(s.given.Value)) != "" {
		out.changed = true // two variables can have the same map
		return out
	}
	if s.given != nil && s.given.Value != nil {
		out = m.sure(c, s.given.Value, s.given.Value.StartByte(), used, depth-1)
		if s.again {
			for name, l := range out.names {
				out.names[name] = append(l, passage{c.File, s.given.line})
			}
			out.rest = append(out.rest, passage{c.File, s.given.line})
		}
	}
	for key, writes := range s.writes {
		var l lines
		for _, w := range writes {
			l = append(l, passage{c.File, w.line})
		}
		_, ok := m.inside(c, writes[len(writes)-1].Value, used, depth-1)
		out.set(key, l, ok) // a fixed value, or none, has passed no line
	}
	return out
}

// Value says the same of one value that a call hands over by itself: put('user', user).
func (m *PageMaps) Value(c MapCode, n *sitter.Node) SureNames {
	rest, ok := m.inside(c, n, n.StartByte(), 8)
	return SureNames{rest: rest, changed: !ok}
}

// Copied are the variables whose maps this one is made of, as d in { ...d, title }.
func (m *PageMaps) Copied(c MapCode, n *sitter.Node) []*sitter.Node {
	return m.copied(c, n, 8)
}

func (m *PageMaps) copied(c MapCode, n *sitter.Node, depth int) (out []*sitter.Node) {
	if depth == 0 {
		return nil
	}
	at := n.StartByte()
	for step := 0; step < 8; step++ {
		if n = c.Inner(n); n == nil || c.Variable(n) == "" {
			break
		}
		given := m.state(c, n, at).given
		if given == nil || given.Value == nil {
			return nil
		}
		n, at = given.Value, given.Value.StartByte()
	}
	if n == nil {
		return nil
	}
	parts, _ := c.Parts(n)
	for _, p := range parts {
		if v := c.Inner(p.Value); p.Spread && c.Variable(v) != "" {
			out = append(append(out, v), m.copied(c, v, depth-1)...)
		}
	}
	return out
}

// onlyReturn is the value that a function returns, when one place says it.
func onlyReturn(c MapCode, fn *sitter.Node) *sitter.Node {
	body := fn.ChildByFieldName("body")
	if body == nil {
		return nil
	}
	if _, ok := c.Parts(c.Inner(body)); ok {
		return body // (user) => ({ name: user.name })
	}
	var found []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if c.Function(n) {
			return
		}
		if n.Kind() == "return_statement" {
			found = append(found, n)
		}
		for _, child := range Children(n) {
			walk(child)
		}
	}
	walk(body)
	if len(found) != 1 || found[0].NamedChildCount() != 1 {
		return nil
	}
	return found[0].NamedChild(0)
}

// known reports a map whose names the code says, so that it cannot replace others.
func (m *PageMaps) known(c MapCode, n *sitter.Node, s SureNames) bool {
	if _, written := c.Parts(n); written {
		return true
	}
	return c.Variable(n) != "" && !s.changed && len(s.written) > 0
}

// inside looks at the value of one key. The value can be a map or an object itself, which other lines change.
func (m *PageMaps) inside(c MapCode, n *sitter.Node, used uint, depth int) (lines, bool) {
	if n = c.Inner(n); n == nil {
		return nil, true
	}
	if parts, ok := c.Parts(n); ok {
		var all lines
		for _, p := range parts {
			l, ok := m.inside(c, p.Value, used, depth-1)
			if !ok {
				return nil, false
			}
			all = append(all, l...)
		}
		return all, true
	}
	if variable, key := c.Element(n); variable != nil {
		s := m.state(c, variable, n.StartByte())
		if s.given == nil || s.given.Value == nil {
			return nil, true
		}
		if _, ok := c.Parts(c.Inner(s.given.Value)); !ok {
			return nil, true
		}
		l, ok := m.sure(c, variable, n.StartByte(), used, depth-1).names[key]
		return l, ok
	}
	if c.Variable(n) == "" {
		return nil, true
	}
	s := m.state(c, n, used)
	if s.given == nil || s.given.Value == nil {
		return nil, true
	}
	if _, ok := c.Parts(c.Inner(s.given.Value)); ok {
		var l lines
		for _, writes := range s.writes {
			for _, w := range writes {
				l = append(l, passage{c.File, w.line})
			}
		}
		return l, !s.other
	}
	if s.other {
		// A text, or an object with methods. What came with an assignment is still in a text, and what only
		// a method can have put into an object can be replaced by the next one.
		return s.gives, !s.moved
	}
	return nil, true
}

// Settle marks each value that is not certain to be the one that the page gets. value gives the dependencies
// of a value, and with only the ones that keep accepts. all are those of the whole map, and whole reports a
// value that is a whole part of the request, whose names the page can use.
func Settle[V any](sure SureNames, handed []PageValue[V], all []analysis.Dependency, deps func(V) []analysis.Dependency, with func(V, func(analysis.Dependency) bool) V, whole func(V) bool) (out []PageValue[V]) {
	passed := func(d analysis.Dependency, l lines) bool {
		return slices.ContainsFunc(l, func(p passage) bool {
			in := func(s analysis.Span) bool { return s.File == p.file && spanWithin(s, p.at) }
			return in(d.Source.Span) || slices.ContainsFunc(d.Transfers, func(t analysis.Evidence) bool { return in(t.Span) })
		})
	}
	for _, h := range handed {
		l, ok := sure.names[h.Name]
		if h.Name == "" {
			l, ok = sure.rest, !sure.changed && whole(h.Value)
			h.Beside = slices.Sorted(maps.Keys(sure.written))
		}
		if h.Unsettled || !ok {
			h.Unsettled = true
			out = append(out, h)
			continue
		}
		if len(l) == 0 {
			out = append(out, h)
			continue
		}
		arrives := func(d analysis.Dependency) bool {
			return passed(d, l) || slices.ContainsFunc(all, func(a analysis.Dependency) bool { return valueOrigin(a) == valueOrigin(d) && passed(a, l) })
		}
		if h.Name == "" {
			h.Unsettled = !slices.ContainsFunc(deps(h.Value), arrives)
			out = append(out, h)
			continue
		}
		if slices.ContainsFunc(deps(h.Value), arrives) {
			certain := h
			certain.Value = with(h.Value, arrives)
			out = append(out, certain)
		}
		if h.Value = with(h.Value, func(d analysis.Dependency) bool { return !arrives(d) }); len(deps(h.Value)) > 0 {
			h.Unsettled = true
			out = append(out, h)
		}
	}
	return out
}

// Kept reports that nothing after this call can replace a value that it sets on its object under this name:
// view('list').with('q', q). Each later call on the object, in the same chain or on the variable that holds
// it, has to say which names it sets, and has to set others. made is the call that made the object.
func (m *PageMaps) Kept(c MapCode, made, call *sitter.Node, name string) bool {
	end, kept := m.chain(c, call, name)
	if !kept {
		return false
	}
	object := calledOn(c, call)
	for object != nil && object.Id() != made.Id() && c.Variable(object) == "" {
		object = calledOn(c, object)
	}
	for _, variable := range []*sitter.Node{object, c.Target(end)} {
		if variable == nil || c.Variable(variable) == "" {
			continue
		}
		own, self := m.owned(c, variable)
		at, start, chain := call.StartByte(), variable.StartByte(), stretchOf(end)
		for i := range own {
			t := &own[i]
			here, last := t.start, i == len(own)-1 && t.fn == self.fn
			if t.Kind == TouchRead || chain.has(here) || here == start || t.fn.has(at) && here < at {
				continue
			}
			if method := c.Method(t.at); method != nil {
				// view.html() at the end gives the page, and view.reset() before it can empty it.
				if _, kept := m.chain(c, method, name); kept && !replaces(c, method, name) && (last || !emptyCall(method)) {
					continue
				}
				return false
			}
			if t.Kind == TouchWrites && t.Key != name && t.Value != nil {
				continue
			}
			if t.Kind == TouchOther && last {
				continue // response.send(view): nothing else can change it any more
			}
			return false
		}
	}
	return true
}

// chain follows the calls after this one, as in open('list').put('q', q).put('n', n), to the last one.
func (m *PageMaps) chain(c MapCode, call *sitter.Node, name string) (end *sitter.Node, kept bool) {
	for next := c.Method(call); next != nil; next = c.Method(call) {
		if replaces(c, next, name) {
			return next, false
		}
		call = next
	}
	return call, true
}

func replaces(c MapCode, call *sitter.Node, name string) bool {
	names, known := c.Names(call)
	// A call without arguments, as render() at the end of a chain, sets nothing. In the middle it can be reset().
	return !known || slices.Contains(names, name) || len(names) == 0 && c.Method(call) != nil && emptyCall(call)
}

func emptyCall(call *sitter.Node) bool {
	args := call.ChildByFieldName("arguments")
	return args == nil || args.NamedChildCount() == 0
}

// calledOn is what a method is called on.
func calledOn(c MapCode, call *sitter.Node) *sitter.Node {
	object := call.ChildByFieldName("object")
	if fn := call.ChildByFieldName("function"); object == nil && fn != nil {
		object = fn.ChildByFieldName("object")
	}
	if object == nil {
		return nil
	}
	return c.Inner(object)
}
