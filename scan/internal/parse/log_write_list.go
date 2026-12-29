package parse

import (
	"cmp"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// LogWriteList are the writes that stand in the body of one function, those of the functions in
// it included. The walk of the body notes the writes that it meets (Met). A walk skips some parts
// of a body, and such a part must not count as one without a write: Passed gives each write that
// the walk has passed and not met.
type LogWriteList struct {
	body   analysis.Span
	writes []LogWriteNode
	met    map[uintptr]bool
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
	LogWrite
	Inside bool
	node   *sitter.Node
	end    uint
	// field is set for a write through a name that such a function has for itself.
	field *logField
}

type logField struct {
	object LogPlace
	name   string
}

// LogWriteSyntax is what CollectLogWrites asks the reader of a language.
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
	// skip says that the reader enters it by a call only.
	Scope(n *sitter.Node) (own map[string]*LogName, function, skip bool)
	// Leads returns the names that a node gives to a path.
	Leads(n *sitter.Node) []LogLead
	// Outer returns the part of the request that a name of the function around leads to.
	Outer(name string) (LogPlace, bool)
	// Part returns the part of the request that a field of the request is.
	Part(field string) string
}

// LogName is a name of a function inside the body. At is the part of the request that it leads to,
// or nil. A parameter can get the request from a call, so it leads to it. Copy says that the name
// holds what the same name outside held: the name is another one, and an object behind it the same.
type LogName struct {
	At        *LogPlace
	Parameter bool
	Copy      bool
}

// LogLead is a name that the code gives to the path From, such as const { Keys } = From.
type LogLead struct {
	Name string
	From *sitter.Node
	Keys []string
}

// CollectLogWrites lists the writes in the body of a function.
func CollectLogWrites(file string, body *sitter.Node, syntax LogWriteSyntax) *LogWriteList {
	if body == nil {
		return &LogWriteList{}
	}
	c := logWriteCollector{syntax: syntax, own: map[string][]*LogName{}}
	c.collect(body, 0, 0)
	slices.SortStableFunc(c.writes, func(a, b LogWriteNode) int { return cmp.Compare(a.end, b.end) })
	return &LogWriteList{body: Span(file, body), writes: c.writes}
}

type logWriteCollector struct {
	syntax LogWriteSyntax
	writes []LogWriteNode
	own    map[string][]*LogName // the innermost last
}

// collect lists what stands under n. end is the place after which it runs, or 0, and depth the
// number of functions around it.
func (c *logWriteCollector) collect(n *sitter.Node, end uint, depth int) {
	if depth > 0 {
		c.lead(n)
	}
	before, last := c.syntax.Runs(n)
	for _, write := range c.syntax.Writes(n) {
		w := LogWriteNode{LogWrite: write, Inside: depth > 0, node: n, end: max(end, n.EndByte())}
		if before != nil {
			w.end = max(end, before.StartByte())
		}
		if c.resolve(&w) {
			c.writes = append(c.writes, w)
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		child, at, inner := n.NamedChild(i), end, depth
		if last != nil && last.Id() == child.Id() {
			at = max(end, n.EndByte())
		}
		own, function, skip := c.syntax.Scope(child)
		if skip {
			continue
		}
		if function {
			inner++
		}
		for name, to := range own {
			c.own[name] = append(c.own[name], to)
		}
		c.collect(child, at, inner)
		for name := range own {
			c.own[name] = c.own[name][:len(c.own[name])-1]
		}
	}
}

// resolve sets the field of a write through a name of an inner function. It reports whether the
// write can be one to a value that is logged.
func (c *logWriteCollector) resolve(w *LogWriteNode) bool {
	root, keys := c.syntax.Path(w.Target)
	own := c.find(root)
	if own == nil || own.Copy && (len(keys) > 0 || w.Called) {
		return true
	}
	if own.At == nil || len(keys) == 0 && !w.Called || own.Parameter && *own.At == (LogPlace{}) && (len(keys) == 0 || keys[0] == "") {
		return false // rows.forEach((r) => { r[key] = 1; }): nothing says that r is a request
	}
	w.field = &logField{object: *own.At, name: w.Name}
	if !w.Called {
		w.field.name = keys[len(keys)-1]
		keys = keys[:len(keys)-1]
	}
	for _, key := range keys {
		if key == "" {
			w.field.name = ""
			break
		}
		w.field.object = c.part(w.field.object, key)
	}
	return true
}

func (c *logWriteCollector) part(p LogPlace, name string) LogPlace {
	if p == (LogPlace{}) {
		return LogPlace{Container: c.syntax.Part(name)}
	}
	return p.Part(name)
}

func (c *logWriteCollector) find(name string) *LogName {
	if own := c.own[name]; len(own) > 0 {
		return own[len(own)-1]
	}
	return nil
}

func (c *logWriteCollector) lead(n *sitter.Node) {
	for _, l := range c.syntax.Leads(n) {
		to := c.find(l.Name)
		root, keys := c.syntax.Path(l.From)
		if to == nil || root == "" {
			continue
		}
		at, ok := LogPlace{}, false
		if from := c.find(root); from == nil || from.Copy {
			at, ok = c.syntax.Outer(root)
		} else if from.At != nil {
			at, ok = *from.At, true
		}
		for _, key := range slices.Concat(keys, l.Keys) {
			ok = ok && key != ""
			at = c.part(at, key)
		}
		if ok {
			to.At = &at
		}
	}
}

// Clone is the list for another walk of the code from here on.
func (l *LogWriteList) Clone() *LogWriteList {
	if l == nil {
		return nil
	}
	c := &LogWriteList{body: l.body, writes: l.writes, met: map[uintptr]bool{}}
	for id := range l.met {
		c.met[id] = true
	}
	return c
}

// Met notes that the walk itself has noted a write.
func (l *LogWriteList) Met(n *sitter.Node) {
	if l == nil || len(l.writes) == 0 {
		return
	}
	if l.met == nil {
		l.met = map[uintptr]bool{}
	}
	l.met[n.Id()] = true
}

// Passed returns the writes up to this place that the walk did not meet, each of them once.
// Those through a name of an inner function are noted in w and not returned. A place in other
// code, such as the default value of a parameter of a function that is called, passes none.
func (l *LogWriteList) Passed(file string, at uint, w *LogWrites) []LogWriteNode {
	if l == nil || file != l.body.File || at < uint(l.body.StartByte) || at > uint(l.body.EndByte) {
		return nil
	}
	var out []LogWriteNode
	for len(l.writes) > 0 && l.writes[0].end <= at {
		n := l.writes[0]
		l.writes = l.writes[1:]
		switch {
		case n.field != nil:
			w.Places(w.Note(n.Called, []LogValue{{At: n.field.object}}, nil, n.field.name, false))
		case n.Inside || !l.met[n.node.Id()]:
			out = append(out, n)
		}
	}
	return out
}

// unreadLogWrites are the writes of the functions that the reader does not enter, by their place.
type unreadLogWrites struct {
	lists map[analysis.Span]*LogWriteList
	work  int
}

// maxUnreadWrites is how many writes of such functions one entry looks at.
const maxUnreadWrites = 4096

// Unread returns the writes of a function that the reader does not enter, each time that the code
// calls it. Beyond the limit any part of the request can be written.
func (w *LogWrites) Unread(at analysis.Span, collect func() *LogWriteList) []LogWriteNode {
	if w.unread.lists == nil {
		w.unread.lists = map[analysis.Span]*LogWriteList{}
	}
	l := w.unread.lists[at]
	if l == nil {
		l = collect()
		w.unread.lists[at] = l
	}
	if w.unread.work += len(l.writes); w.unread.work > maxUnreadWrites {
		w.anyOf(analysis.Span{})
		return nil
	}
	return (&LogWriteList{body: l.body, writes: l.writes}).Passed(l.body.File, uint(l.body.EndByte), w)
}

// Part is the place of a field of this one.
func (p LogPlace) Part(name string) LogPlace {
	switch {
	case p.Container == "":
		return LogPlace{Container: name}
	case p.Key == "":
		p.Key = name
	}
	return p
}
