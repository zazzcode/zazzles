package parse

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// NameWrites are the places of one function, with the functions inside it, that
// bind a name or can change the object that it names. An adapter asks them
// before it calls a logged value known: its flow reads plain assignments in
// order, and a write in any other form would leave an older value in place. A
// form that an adapter does not tell apart makes the name unknown, so a mistake
// leads to a review and not to a claim.
type NameWrites struct {
	functions []*nameFunction
	writes    map[string][]NameWrite
	bound     map[string]bool
	known     map[string]bool
}

// NameWrite is one place that binds a name or can change its object.
type NameWrite struct {
	Name string
	// At is the place from which the write counts.
	At uint
	// Values are the expressions that the name or its object gets. Without one the
	// value is unknown.
	Values []*sitter.Node
	// Number marks a value that is a number, for example the counter of a loop.
	Number bool
	// Read marks a form that the flow reads where it stands.
	Read bool
	// Mutable marks a value that can be changed in place, for example a list.
	Mutable bool
	// Object marks a change of the object, for example x[k] = v. It counts only for
	// a name that has a mutable value.
	Object bool
	// Shadow marks a binding that matters only when the name has another one.
	Shadow bool
	// From and To limit the write to a part of the source, for example the body of
	// a catch clause. To is 0 for all of the function that declares the name.
	From, To uint

	function *nameFunction
	loop     uint
	anytime  bool
	handlers [][2]uint
}

// EveryName is the name of a write that can set each name, for example extract
// of PHP.
const EveryName = "*"

type nameFunction struct {
	from, to uint
	parent   *nameFunction
	declared map[string]bool
}

// NameScope is the part of a function that a walk is in.
type NameScope struct {
	writes   *NameWrites
	function *nameFunction
	loop     uint
	anytime  bool
	handlers [][2]uint
}

// NewNameWrites starts the list for a function.
func NewNameWrites(fn *sitter.Node) (*NameWrites, NameScope) {
	w := &NameWrites{writes: map[string][]NameWrite{}, bound: map[string]bool{}}
	return w, NameScope{writes: w}.Function(fn)
}

// Function is the scope of a function inside this one. It can run at any time.
func (s NameScope) Function(fn *sitter.Node) NameScope {
	f := &nameFunction{from: fn.StartByte(), to: fn.EndByte(), parent: s.function, declared: map[string]bool{}}
	s.writes.functions = append(s.writes.functions, f)
	return NameScope{writes: s.writes, function: f}
}

// Loop is the scope of the statements that a loop repeats.
func (s NameScope) Loop(n *sitter.Node) NameScope {
	if s.loop == 0 {
		s.loop = n.StartByte()
	}
	return s
}

// Try is the scope of the body of a try statement. Its catch clauses can run
// after a part of it, so they see each of its writes.
func (s NameScope) Try(statement, body *sitter.Node) NameScope {
	s.handlers = append(s.handlers[:len(s.handlers):len(s.handlers)], [2]uint{body.EndByte(), statement.EndByte()})
	return s
}

// Anytime is the scope of statements that the flow does not read in order.
func (s NameScope) Anytime() NameScope {
	s.anytime = true
	return s
}

// Declare says that the name belongs to this function.
func (s NameScope) Declare(name string) {
	s.function.declared[name], s.writes.bound[name] = true, true
}

// Add adds a write of this scope.
func (s NameScope) Add(w NameWrite) {
	if w.Name == "" {
		return
	}
	w.function, w.loop, w.anytime, w.handlers = s.function, s.loop, s.anytime, s.handlers
	s.writes.writes[w.Name] = append(s.writes.writes[w.Name], w)
}

// Resolve decides which names hold only known content. plain reports whether an
// expression is built of literals and derived facts alone; it asks name for the
// names in it.
func (w *NameWrites) Resolve(plain func(n *sitter.Node, name func(string) bool) bool) {
	w.known = map[string]bool{}
	every := w.writes[EveryName]
	delete(w.writes, EveryName)
	for name := range w.writes {
		w.writes[name] = append(w.writes[name], every...)
	}
	users := map[string][]string{}
	var unknown []string
	fail := func(name string) {
		if w.known[name] {
			w.known[name] = false
			unknown = append(unknown, name)
		}
	}
	for name, writes := range w.writes {
		bound, changes := 0, false
		for _, x := range writes {
			if x.Object {
				continue
			}
			bound++
			changes = changes || x.Mutable
		}
		kept := writes[:0]
		for _, x := range writes {
			if bound == 0 || x.Object && !changes || x.Shadow && bound == 1 {
				continue
			}
			for f := x.function; x.To == 0 && f != nil; f = f.parent {
				if f.declared[name] {
					x.From, x.To = f.from, f.to
				}
			}
			kept = append(kept, x)
		}
		w.writes[name] = kept
		w.known[name] = len(kept) > 0
	}
	for name, writes := range w.writes {
		for _, x := range writes {
			ok := len(x.Values) > 0 || x.Number
			for _, v := range x.Values {
				ok = ok && plain(v, func(used string) bool {
					if len(w.writes[used]) == 0 {
						return false
					}
					users[used] = append(users[used], name)
					return true
				})
			}
			if !ok {
				fail(name)
			}
		}
	}
	for len(unknown) > 0 {
		name := unknown[len(unknown)-1]
		unknown = unknown[:len(unknown)-1]
		for _, user := range users[name] {
			fail(user)
		}
	}
	for name, writes := range w.writes {
		if w.known[name] {
			continue
		}
		risky := writes[:0]
		for _, x := range writes {
			ok := len(x.Values) > 0 || x.Number
			for _, v := range x.Values {
				ok = ok && plain(v, func(used string) bool { return w.known[used] })
			}
			if !ok {
				risky = append(risky, x)
			}
		}
		w.writes[name] = risky
	}
}

// State returns what the writes tell about a name that is read at a place:
// known, unknown, or unstated when the value of the flow is right.
func (w *NameWrites) State(name string, at uint) Content {
	if w == nil {
		return ContentUnstated
	}
	if w.known[name] {
		return ContentKnown
	}
	writes := w.writes[name]
	if len(writes) == 0 {
		return ContentUnstated
	}
	var reader *nameFunction
	for _, f := range w.functions {
		if f.from <= at && at < f.to && (reader == nil || f.from >= reader.from) {
			reader = f
		}
	}
	for _, x := range writes {
		switch {
		case x.To != 0 && (at < x.From || at >= x.To):
		case x.anytime, at < x.function.from || at >= x.function.to:
			return ContentUnknown
		case at >= x.At:
			if !x.Read || slices.ContainsFunc(x.handlers, func(h [2]uint) bool { return h[0] <= at && at < h[1] }) {
				return ContentUnknown
			}
		case reader != x.function, x.loop != 0 && x.loop <= at:
			return ContentUnknown
		}
	}
	return ContentUnstated
}

// Binds reports whether the function binds the name itself.
func (w *NameWrites) Binds(name string) bool { return w.bound[name] }
