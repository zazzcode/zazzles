package parse

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// A call often does not name its page itself. The name stands in the one place that gives a variable its value,
// or in a call that turns a name into a file, a text or a function:
//
//	const show = compile(viewFile('list.pug'))      then show({ q })
//	page = load(open('web/list.html').read())       then page.fill(q=q)
//	tmpl := template.Must(template.ParseFiles("list.html"))   then tmpl.Execute(w, data)
//
// This file follows a name back to that place, in the same way for every language, with two rules:
//   - a variable is followed only when the code gives it exactly one value. With two, nobody can say which page is
//     meant, and a finding with the wrong page is worse than one without a page;
//   - of a call, all fixed texts count, as if they stood in the page call itself. Exactly one may name a page, so
//     replace('list', 'mail', page) gives nothing.
//
// What a function on the way does with the name is not decided here. A list of the harmless ones would have no end.
// The request shows each place on the way with the code of each function of the project (Way), and the model
// says whether the code renders the page.
//
// name || 'list.pug' counts as list.pug. The page is shown on one path, and a weakness on one path is one.
//
// What the reader of a new language (Java and Go are planned) has to do: write a NameCode, which is a MapCode
// with three more functions. Give PageTemplates.Called the texts of the call, what Follow finds, and the texts of the
// options. Ask Only for what made a function that is called by the name of a variable. Give MadeWith the calls that
// name a page outside of a function, so that the functions that use the variable are read.

// NameCode is what the reader of a language says about texts and calls.
type NameCode struct {
	MapCode
	// Text is a fixed text, or a path that code puts together from fixed parts (JoinedPage).
	Text func(n *sitter.Node) (string, bool)
	// Default is what a value falls back to, or nil: 'list.pug' in name || 'list.pug'.
	Default func(n *sitter.Node) *sitter.Node
	// Call are the parts of a call: what it is called on, or nil, and its arguments. fixed reports a function of
	// the language or of its standard library, such as path.join and open.
	Call func(n *sitter.Node) (on *sitter.Node, arguments []*sitter.Node, fixed, ok bool)
}

// maxNameSteps bounds the way between a call and the name of its page. Each variable and each call is one step.
const maxNameSteps = 8

// Only returns the one value that the code gives a variable, or nil: when there are two, or when it comes from
// somewhere else, as for a parameter or for a variable that belongs to another function. It is nil too when the name
// has a value around the function that owns the variable. A block of JavaScript can own it, and n can stand outside of
// that block: if (x) { const page = 'mail.pug' } show(page).
func (m *PageMaps) Only(c MapCode, n *sitter.Node) *sitter.Node {
	if n = c.Inner(n); n == nil || c.Mention(n).Name == "" {
		return nil
	}
	all, owner := m.variable(c, n)
	if slices.ContainsFunc(m.mentions(c, c.Mention(n).Name, n), func(v mention) bool {
		return (v.Gives || v.Rebinds) && v.fn != owner && v.fn.has(owner)
	}) {
		return nil
	}
	at := slices.IndexFunc(all, func(v mention) bool { return v.at.Id() == n.Id() })
	var gives []mention
	for i, v := range all {
		if i != at && (v.Gives || v.Rebinds) && !(v.Declares && !v.fn.has(all[at].fn)) {
			gives = append(gives, v)
		}
	}
	if len(gives) != 1 {
		return nil
	}
	return gives[0].Value
}

// Way is what leads from a call to the name of its page: the values of the variables, and the other calls.
type Way struct{ Values, Calls []*sitter.Node }

// PageName is a text that can name the page of a call, with the way to it when it does not stand in the call.
type PageName struct {
	Text string
	Way  Way
}

// Follow returns the texts that arguments get from a variable or from another call. A call that is not of the
// language counts only when it gets nothing but such texts: show('list.html', data) in the arguments of another
// call shows a page of its own. handed are the arguments that carry a value of the request. They are what the page
// gets, and a text in them is a key: 'q' in request.args.get('q'). Only one that falls back to a file is followed:
// request.args.get('view') or 'list.html'.
func (m *PageMaps) Follow(c NameCode, arguments, handed []*sitter.Node) (names []PageName) {
	// follow reports that n is made of fixed texts. It adds them to names, and else it adds nothing.
	var follow func(n *sitter.Node, steps int) bool
	follow = func(n *sitter.Node, steps int) bool {
		if n = c.Inner(n); n == nil || steps == 0 {
			return false
		}
		if text, ok := c.Text(n); ok {
			names = append(names, PageName{Text: text})
			return true
		}
		if other := c.Default(n); other != nil {
			return follow(other, steps-1)
		}
		before := len(names)
		if given := m.Only(c.MapCode, n); given != nil {
			ok := follow(given, steps-1)
			for i := range names[before:] {
				way := &names[before+i].Way
				way.Values = append(way.Values, given.Parent()) // page = 'list.pug'
			}
			return ok
		}
		on, inside, fixed, ok := c.Call(n)
		if !ok {
			return false
		}
		follow(on, steps-1)
		for _, a := range inside {
			if !follow(a, steps-1) && !fixed {
				names = names[:before]
				return false
			}
		}
		for i := range names[before:] {
			way := &names[before+i].Way
			way.Calls = append(way.Calls, n)
		}
		return len(names) > before
	}
	file := func(n *sitter.Node) bool {
		if n = c.Default(c.Inner(n)); n == nil {
			return false
		}
		text, _ := c.Text(n)
		return path.Ext(text) != ""
	}
	for _, a := range arguments {
		if file(a) || !slices.ContainsFunc(handed, func(h *sitter.Node) bool { return h.Id() == a.Id() }) {
			follow(a, maxNameSteps)
		}
	}
	return names
}

// join adds the places of another way that this one does not have.
func (w *Way) join(o Way) {
	add := func(list *[]*sitter.Node, more []*sitter.Node) {
		for _, n := range more {
			if !slices.ContainsFunc(*list, func(k *sitter.Node) bool { return k.Id() == n.Id() }) {
				*list = append(*list, n)
			}
		}
	}
	add(&w.Values, o.Values)
	add(&w.Calls, o.Calls)
}

// MadeWith returns the places that mention the variable which gets the result of this call, also through the
// calls around it: show in const show = compile(viewFile('list.pug')).
func (m *PageMaps) MadeWith(c MapCode, call *sitter.Node) (places []*sitter.Node) {
	at := call
	for range maxNameSteps {
		p := at.Parent()
		if p == nil {
			return nil
		}
		for _, child := range Children(p) {
			if v := c.Mention(child); v.Name != "" && v.Value != nil && v.Value.Id() == at.Id() {
				all, _ := m.variable(c, child)
				for _, other := range all {
					if other.at.Id() != child.Id() {
						places = append(places, other.at)
					}
				}
				return places
			}
		}
		at = p
	}
	return nil
}

// pageMarks are the signs that can stand on both sides of a name. The signs of a text, a table or an address are not
// among them: name="q", (q), |q| and /list/q/ stand in pages that no value is written to.
const pageMarks = "%$#@"

// BetweenMarks reports that a page has one of the names between marks, as in [[q]], [[+q]], <<q>> or %q%. No engine is
// known that has these marks, but the page has a place for exactly this value.
func BetweenMarks(page string, names []string) bool {
	word := func(b byte) bool { return b == '_' || b >= '0' && b <= '9' || b|0x20 >= 'a' && b|0x20 <= 'z' }
	return slices.ContainsFunc(names, func(name string) bool {
		if name == "" {
			return false
		}
		name = regexp.QuoteMeta(name)
		if regexp.MustCompile(`\[\[[^\w\[\]]*` + name + `(?:\W[^\[\]\n]*)?\]\]|<<[^\w<>]*` + name + `(?:\W[^<>\n]*)?>>`).MatchString(page) {
			return true
		}
		for _, at := range regexp.MustCompile(`([`+pageMarks+`])`+name+`([`+pageMarks+`])`).FindAllStringIndex(page, -1) {
			open, end := page[at[0]], page[at[1]-1]
			before := strings.TrimRight(page[:at[0]], string(open))
			after := strings.TrimLeft(page[at[1]:], string(end))
			if open == end && (before == "" || !word(before[len(before)-1])) && (after == "" || !word(after[0])) {
				return true
			}
		}
		return false
	})
}
