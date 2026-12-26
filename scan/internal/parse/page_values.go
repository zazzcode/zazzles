package parse

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Code often gives a page its values on one line and shows it on another: view.set('q', q); view.show('list'). Code between
// the two can replace the value, and each library has its own rule for that. So the scanner does not decide
// whether the value arrives. It makes one record for one value, which is one name that one line gives, and the model is
// asked whether this value is still there (judge/page_value.go).
//
// One record for one value is the point of it: a fact about a whole call next to an answer about one name once
// confirmed safe pages (.zazz/learnings/page-calls/which-value-a-page-has.md).
//
// The request shows all code from the line that gives the value to the page call, and not a choice of it. The first version chose
// the lines that name the object. Code can reach an object in more ways than any list has, and the model
// took the list for complete.
//
// The reader of a language only says what an object with its fields looks like (MapCode.Object). In Java the object
// is the parameter that takes the values, also when the handler shows the page by returning its name. In Go it is
// the map that the page call gets.

// maxPageCode bounds the code of one value, in bytes. With more of it the finding stays in Review.
const maxPageCode = 8000

// PageObject is an object that gives a page its values: a variable and the fields behind it, as ctx and state in
// ctx.state. Scope is one call of one function.
type PageObject struct {
	Scope string
	Path  []string
	// Unread: the object is found by its text only, as registry.get('x').view. Nobody can say what other code does to it.
	Unread bool
}

// UnreadObject is an object that a reader cannot follow to a variable.
func UnreadObject(scope, text string) PageObject {
	return PageObject{Scope: scope, Path: []string{text}, Unread: true}
}

func (o PageObject) variable() string { return o.Scope + "\x00" + o.Path[0] }

// Near reports that one of the two is the other or a part of it: ctx.state and ctx. this.log and this.view only
// share a variable.
func (o PageObject) Near(path []string) bool {
	n := min(len(o.Path), len(path))
	return n > 0 && slices.Equal(o.Path[:n], path[:n])
}

// holds reports that a path is the object or something that the object is a part of.
func (o PageObject) holds(path []string) bool { return len(path) <= len(o.Path) && o.Near(path) }

// objectUse is one place where the code uses an object itself, and does not call it or write to it.
type objectUse struct {
	at   uint
	path []string
}

// Asked reports that the model is asked about the value that a line gave. It is not when the line cannot reach the page call, when the
// code between the two is too long, when nobody can say which object it is, or when other code gets the object itself in between:
// prepare(view). shown is the object that the page call is on.
func (m *PageMaps) Asked(c MapCode, given, show *sitter.Node, object, shown PageObject) bool {
	from, to := given.EndByte(), show.StartByte()
	if object.Unread || show.EndByte() > given.StartByte()+maxPageCode || !m.Reaches(c, given, show) && !m.runsAgain(c, given, object) {
		return false
	}
	uses := m.objectUses(c, show)
	first, _ := slices.BinarySearchFunc(uses, from, func(u objectUse, at uint) int { return int(u.at) - int(at) })
	for _, u := range uses[first:] {
		if u.at >= to {
			break
		}
		if object.holds(u.path) || shown.holds(u.path) {
			return false
		}
	}
	return true
}

// runsAgain reports a function inside another one that uses an object from outside, as in rows.forEach((row) => { … }). The code around
// it can call it again with the same object, and then a line that has ended its call still has given the value.
func (m *PageMaps) runsAgain(c MapCode, given *sitter.Node, object PageObject) bool {
	fn := c.functionAround(given)
	if !c.Function(fn) || !c.Function(c.functionAround(fn)) {
		return false
	}
	variable := c.variableOf(given, object.Path[0])
	return variable == nil || !slices.ContainsFunc(m.mentions(c, c.Mention(variable).Name, given), func(v mention) bool { return v.Declares && v.fn == stretchOf(fn) })
}

// variableOf is the place in a node that names a variable, or nil: this is no variable, and no function owns it.
func (c MapCode) variableOf(n *sitter.Node, name string) *sitter.Node {
	if path := c.Object(n); path != nil && path[0] == name && c.Mention(n).Name != "" {
		return n
	}
	for _, child := range Children(n) {
		if found := c.variableOf(child, name); found != nil {
			return found
		}
	}
	return nil
}

type functionPlace struct {
	file string
	fn   stretch
}

// objectUses are the uses of objects in the function around a node, in the order of the code. A function is walked once.
func (m *PageMaps) objectUses(c MapCode, around *sitter.Node) (out []objectUse) {
	fn := c.functionAround(around)
	key := functionPlace{c.File, stretch{fn.StartByte(), fn.EndByte()}}
	if known, ok := m.objects[key]; ok {
		return known
	}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if path := c.Object(n); path != nil {
			if !c.changes(n) {
				out = append(out, objectUse{n.StartByte(), path})
			}
			return
		}
		for _, child := range Children(n) {
			walk(child)
		}
	}
	walk(fn)
	if m.objects == nil {
		m.objects = map[functionPlace][]objectUse{}
	}
	m.objects[key] = out
	return out
}

// functionAround is the function around a node, or the file.
func (c MapCode) functionAround(n *sitter.Node) *sitter.Node {
	for n.Parent() != nil {
		if n = n.Parent(); c.Function(n) {
			break
		}
	}
	return n
}

// changes reports an object that the code only calls or writes to at this node: view.set('q', q), view.q = q, view = load().
func (c MapCode) changes(n *sitter.Node) bool {
	call, _ := c.Method(n)
	return call != nil || c.Mention(n).Value != nil
}

// ID is the part of the ID of a record that tells the values of one page call apart.
func (r PageRecord[V]) ID() string {
	return fmt.Sprintf(":value:%d:%s", r.Values[0].Given.EndByte(), r.Values[0].Name)
}

// EarlierEvidence is what a record of an earlier value keeps for the question: the name, the code that gives it, and all
// code from there to the page call. evidence shows a node of the file.
func EarlierEvidence[V any](m *PageMaps, c MapCode, r PageRecord[V], show *sitter.Node, evidence func(kind string, n *sitter.Node) analysis.Evidence) []analysis.Evidence {
	if !r.Earlier {
		return nil
	}
	value := r.Values[0]
	given := value.Given
	word := func(kind, text string) analysis.Evidence {
		e := evidence(kind, given)
		e.Text, e.ModelText = text, text
		return e
	}
	out := []analysis.Evidence{word(analysis.PageValueName, value.Name), word(analysis.PageValueObject, value.Object.Path[0]), evidence(analysis.PageValueGiven, given)}
	if value.Inside != "" {
		out = append(out, word(analysis.PageValueInside, value.Inside))
	}
	from, to := given.StartByte(), show.EndByte()
	if fn := c.functionAround(show); fn.StartByte() < from {
		whole, start := m.textOf(c, fn, evidence), fn.StartByte()
		if to > start+maxPageCode { // the last lines of it
			start = to - maxPageCode
			if line := strings.IndexByte(whole.Text[start-fn.StartByte():from-fn.StartByte()], '\n'); line >= 0 {
				start += uint(line) + 1
			} else {
				start = from
			}
		}
		before := cutEvidence(whole, analysis.PageValueBefore, start, from)
		if start > fn.StartByte() {
			before.ModelText = "[earlier code of this function is left out] " + cmp.Or(before.ModelText, before.Text)
		}
		out = append(out, before)
	}
	around := show
	for around.StartByte() > from && around.Parent() != nil {
		around = around.Parent()
	}
	return append(out, cutEvidence(m.textOf(c, around, evidence), analysis.PageValueCode, from, to))
}

// textOf is the evidence of a node, usually a function. All records of its values share this one text.
func (m *PageMaps) textOf(c MapCode, n *sitter.Node, evidence func(kind string, n *sitter.Node) analysis.Evidence) analysis.Evidence {
	key := functionPlace{c.File, stretch{n.StartByte(), n.EndByte()}}
	e, known := m.texts[key]
	if !known {
		if m.texts == nil {
			m.texts = map[functionPlace]analysis.Evidence{}
		}
		e = evidence(analysis.PageValueCode, n)
		m.texts[key] = e
	}
	return e
}

// cutEvidence is the part of the code from one place to another.
func cutEvidence(e analysis.Evidence, kind string, from, to uint) analysis.Evidence {
	e.Kind = kind
	start := uint(e.Span.StartByte)
	line := func(at uint) int { return e.Span.StartLine + strings.Count(e.Text[:at-start], "\n") }
	first, last := line(from), line(to)
	if e.ModelText != "" { // the same code without its comments
		e.ModelText = e.ModelText[from-start : to-start]
	}
	e.Text = e.Text[from-start : to-start]
	e.Span.StartLine, e.Span.EndLine, e.Span.StartByte, e.Span.EndByte = first, last, int(from), int(to)
	return e
}
