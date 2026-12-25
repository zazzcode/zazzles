package parse

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Code often gives a page its values on one line and shows it on another: view.set('q', q); view.show('list'). A line
// between the two can replace the value, and each library has its own rule for that. So the scanner does not decide
// whether the value arrives. It makes one record for one value, which is one name that one line gives, and collects the lines in
// between that name the object. The model is asked whether this value is still there (judge/page_value.go).
//
// One record for one value is the point of it: a fact about a whole call next to an answer about one name once
// confirmed safe pages (.zazz/learnings/page-calls/which-value-a-page-has.md).
//
// The reader of a language only says what an object with its fields looks like (MapCode.Object) and which names a call
// gives (MapCode.Names). In Java the object is the parameter that takes the values, also when the handler
// shows the page by returning its name. In Go it is the map that the page call gets.

// maxPageLines bounds the lines of one value. With more of them the finding stays in Review.
const maxPageLines = 40

// PageObject is an object that gives a page its values: a variable and the fields behind it, as ctx and state in
// ctx.state. Scope is one call of one function.
type PageObject struct {
	Scope string
	Path  []string
}

func (o PageObject) variable() string { return o.Scope + "\x00" + o.Path[0] }

// Near reports that one of the two is the other or a part of it: ctx.state and ctx. this.log and this.view only
// share a variable.
func (o PageObject) Near(path []string) bool {
	n := min(len(o.Path), len(path))
	return n > 0 && slices.Equal(o.Path[:n], path[:n])
}

// PageLine is a statement that names the object of a page. Again says that it gives the name of the record once more.
type PageLine struct {
	At    *sitter.Node
	Again bool
}

// objectUse is one place where the code names a variable with the fields behind it.
type objectUse struct {
	at, statement *sitter.Node
	path          []string // with the name of a method that is called, or "()"
	inner         bool     // in a function that this one writes
	value         bool     // the object itself is used: prepare(view)
	kept          bool     // and not only as an argument, so that the code can have a second name for it: s = ctx.state || {}
	gives         []givenNames
}

type givenNames struct {
	end   uint
	names []string
}

// Between returns the statements between the line that gave a value and the page call that name the variable of its object. It is
// not ok when these lines do not show what can happen to the object: other code gets it, it has a second name, or a
// function names it that the handler writes elsewhere. shown is the object that the page call is on.
func (m *PageMaps) Between(c MapCode, given, show *sitter.Node, object, shown PageObject, name string) (lines []PageLine, ok bool) {
	from, to := given.EndByte(), show.StartByte()
	for _, u := range m.objectUses(c, show, object.Path[0]) {
		at := u.at.StartByte()
		between := from <= at && at < to
		itself := u.value && (holds(u.path, object) || holds(u.path, shown))
		fluent := slices.ContainsFunc(u.gives, func(g givenNames) bool { return g.end == from }) // w = view.set('q', q)
		again := slices.ContainsFunc(u.gives, func(g givenNames) bool { return from < g.end && slices.Contains(g.names, name) })
		switch {
		case between && itself, at < to && u.kept && (itself || fluent), !between && at < from && again,
			!between && u.inner && (object.Near(u.path) || shown.Near(u.path)):
			return nil, false
		case !between:
			continue
		}
		if last := len(lines) - 1; last >= 0 && lines[last].At.Id() == u.statement.Id() {
			lines[last].Again = lines[last].Again || again
			continue
		}
		if len(lines) == maxPageLines {
			return nil, false
		}
		lines = append(lines, PageLine{u.statement, again})
	}
	return lines, true
}

// holds reports that a path is the object or something that the object is a part of.
func holds(path []string, object PageObject) bool {
	return len(path) <= len(object.Path) && object.Near(path)
}

type objectPlace struct {
	file     string
	fn       stretch
	variable string
}

// objectUses are the places in the function around a node that name a variable, in the order of the code. A function is
// walked once for each variable.
func (m *PageMaps) objectUses(c MapCode, around *sitter.Node, variable string) (out []objectUse) {
	fn := around
	for fn.Parent() != nil {
		if fn = fn.Parent(); c.Function(fn) {
			break
		}
	}
	key := objectPlace{c.File, stretch{fn.StartByte(), fn.EndByte()}, variable}
	if known, ok := m.objects[key]; ok {
		return known
	}
	var walk func(n, statement *sitter.Node, inner bool)
	walk = func(n, statement *sitter.Node, inner bool) {
		if aStatement(n) {
			statement = n
		}
		if path := c.Object(n); path != nil {
			if path[0] == variable {
				out = append(out, objectUseAt(c, n, statement, path, inner))
			}
			return
		}
		inner = inner || n.Id() != fn.Id() && c.Function(n)
		for _, child := range Children(n) {
			walk(child, statement, inner)
		}
	}
	walk(fn, fn, false)
	if m.objects == nil {
		m.objects = map[objectPlace][]objectUse{}
	}
	m.objects[key] = out
	return out
}

func objectUseAt(c MapCode, n, statement *sitter.Node, path []string, inner bool) objectUse {
	u := objectUse{at: n, statement: statement, path: path, inner: inner}
	call, _ := c.Method(n) // $view->set(...), where the name of the method is no part of the path
	if call != nil {
		u.path = append(slices.Clone(path), "()")
	} else if children := Children(n); len(children) > 0 {
		call, _ = c.Method(children[0]) // view.set(...)
	}
	if call != nil {
		for ; call != nil; call, _ = c.Method(call) { // view.set('a', a).set('b', b)
			u.gives = append(u.gives, givenNames{call.EndByte(), c.Names(call)})
			n = call
		}
		_, u.kept = usedAsValue(c, n)
		return u
	}
	whole := outermost(c, n)
	p := whole.Parent()
	if p == nil {
		return u
	}
	if v := c.Mention(whole); v.Gives || v.Value != nil { // view.q = q, or a new value of the variable
		if v.Value != nil {
			names := path[1:]
			if len(names) > 0 {
				names = names[len(names)-1:]
			}
			u.gives = []givenNames{{p.EndByte(), append(slices.Clone(names), partNames(c, v.Value)...)}}
		}
		return u
	}
	u.value, u.kept = usedAsValue(c, n)
	return u
}

// outermost is a node with the brackets around it, and what else the language puts around a value.
func outermost(c MapCode, n *sitter.Node) *sitter.Node {
	inner := n.Id()
	for p := n.Parent(); p != nil && c.Inner(p) != nil && c.Inner(p).Id() == inner; p = p.Parent() {
		n = p
	}
	return n
}

// usedAsValue reports that code does something with a value and not only returns it, and that it does not only hand it to a call. It
// goes by the names that the grammars of all languages use.
func usedAsValue(c MapCode, n *sitter.Node) (value, kept bool) {
	p := outermost(c, n).Parent()
	if p == nil || aStatement(p) && !strings.HasPrefix(p.Kind(), "for") {
		return false, false
	}
	return true, !strings.HasPrefix(p.Kind(), "argument")
}

// partNames are the names in a map that the code writes at this node.
func partNames(c MapCode, n *sitter.Node) (names []string) {
	parts, _ := c.Parts(c.Inner(n))
	for _, p := range parts {
		if p.Name != "" {
			names = append(names, p.Name)
		}
	}
	return names
}

// CallNamesOf are the names that a call gives to its object: its first text, when a value stands next to it, and the
// names in the maps of its arguments. text reads a fixed text.
func (c MapCode) CallNamesOf(arguments []*sitter.Node, text func(*sitter.Node) (string, bool)) (names []string) {
	for i, a := range arguments {
		if t, ok := text(a); ok && i == 0 && len(arguments) > 1 {
			names = append(names, t)
		}
		names = append(names, partNames(c, a)...)
	}
	return names
}

// aStatement goes by the names that the grammars of all languages use.
func aStatement(n *sitter.Node) bool {
	kind := n.Kind()
	return strings.HasSuffix(kind, "_statement") && kind != "compound_statement" || strings.HasSuffix(kind, "_declaration")
}

// ID is the part of the ID of a record that tells the values of one page call apart.
func (r PageRecord[V]) ID() string {
	return fmt.Sprintf(":value:%d:%s", r.Values[0].Given.EndByte(), r.Values[0].Name)
}

// EarlierEvidence is what a record of an earlier value keeps for the question: the name, the line that gives it, and the
// lines up to the page call. evidence shows a node of the file.
func EarlierEvidence[V any](r PageRecord[V], evidence func(kind string, n *sitter.Node) analysis.Evidence) []analysis.Evidence {
	if !r.Earlier {
		return nil
	}
	given := r.Values[0].Given
	name := evidence(analysis.PageValueName, given)
	name.Text, name.ModelText = r.Values[0].Name, r.Values[0].Name
	line := given
	for !aStatement(line) && line.Parent() != nil {
		line = line.Parent()
	}
	out := []analysis.Evidence{name, evidence(analysis.PageValueGiven, line)}
	if text := r.Values[0].Inside; text != "" {
		beside := evidence(analysis.PageValueInside, given)
		beside.Text, beside.ModelText = text, text
		out = append(out, beside)
	}
	for _, l := range r.Lines {
		kind := analysis.PageValueLine
		if l.Again {
			kind = analysis.PageValueAgain
		}
		out = append(out, evidence(kind, l.At))
	}
	return out
}
