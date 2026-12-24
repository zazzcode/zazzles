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
// This file follows a name back to that place, in the same way for every language. It follows a variable only
// when the code gives it exactly one value: with two, nobody can say which page is meant, and a finding with the
// wrong page is worse than one without a page.
//
// What the reader of a new language (Java and Go are planned) has to do: write a NameCode, which is a MapCode
// with two more functions. Look for the page in the texts of the call first, and with Follow only when these name
// none. Ask Only for what made a function that is called by the name of a variable. Give MadeWith the calls that
// name a page outside of a function, so that the functions that use the variable are read.

// NameCode is what the reader of a language says about texts and calls.
type NameCode struct {
	MapCode
	// Text is a fixed text, or a path that code puts together from fixed parts (JoinedPage).
	Text func(n *sitter.Node) (string, bool)
	// Call are the parts of a call: what it is called on, or nil, and its arguments. fixed reports a function of
	// the language or of its standard library, such as path.join and open.
	Call func(n *sitter.Node) (on *sitter.Node, arguments []*sitter.Node, fixed, ok bool)
}

// maxNameSteps bounds the variables and the calls between a call and the name of its page.
const maxNameSteps = 8

// Only returns the one value that the code gives a variable, or nil: when there are two, or when it comes from
// somewhere else, as for a parameter.
func (m *PageMaps) Only(c MapCode, n *sitter.Node) *sitter.Node {
	if n = c.Inner(n); n == nil || c.Mention(n).Name == "" {
		return nil
	}
	all, _ := m.variable(c, n)
	var gives []mention
	for _, v := range all {
		if v.Gives {
			gives = append(gives, v)
		}
	}
	if len(gives) != 1 {
		return nil
	}
	return gives[0].Value
}

// Follow returns the texts that arguments get from a variable or from another call, and the values of the
// variables that it followed. A text out of a call counts only with the extension of a file, and only when no other
// text stands before it. A call that is not of the language counts only when it gets nothing but texts:
// show('list.html', data) in the arguments of another call shows a page of its own.
func (m *PageMaps) Follow(c NameCode, arguments []*sitter.Node) (texts []string, through []*sitter.Node) {
	var follow func(n *sitter.Node, inCall bool, steps int) []string
	follow = func(n *sitter.Node, inCall bool, steps int) []string {
		if n = c.Inner(n); n == nil || steps == 0 {
			return nil
		}
		if text, ok := c.Text(n); ok {
			if inCall && path.Ext(text) == "" {
				return nil
			}
			return []string{text}
		}
		if given := m.Only(c.MapCode, n); given != nil {
			out := follow(given, inCall, steps-1)
			if len(out) > 0 {
				through = append(through, given)
			}
			return out
		}
		on, inside, fixed, ok := c.Call(n)
		if !ok {
			return nil
		}
		// What the call is called on comes first: Path('list.html').read_text('utf8') is the page. A bare text gives
		// nothing, because 'list.html'.replace('list', 'mail') is another name.
		var out []string
		if given := m.Only(c.MapCode, on); given != nil {
			on = given
		}
		if on = c.Inner(on); on != nil {
			if text, ok := c.Text(on); !ok || strings.Trim(on.Utf8Text(c.Source), "\"'`") != text {
				out = follow(on, true, steps-1)
			}
		}
		for _, a := range inside {
			found := follow(a, true, steps-1)
			_, text := c.Text(c.Inner(a))
			if len(found) == 0 && (text && len(out) == 0 || !text && !fixed) {
				return nil // replace('list', 'mail', page) makes another name, and read('list.html', 'utf8') does not
			}
			out = append(out, found...)
		}
		return out
	}
	for _, a := range arguments {
		texts = append(texts, follow(a, false, maxNameSteps)...)
	}
	return texts, through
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

// markedText is a text in double brackets, and pageMarks are the signs that can stand on both sides of a name.
// Quotes and the signs of a text or of an address are not among them: name="q", /list/q/ and (q) stand in
// pages that no value is written to.
var markedText = regexp.MustCompile(`\[\[[^\[\]\n]*\]\]|<<[^<>\n]*>>`)

const pageMarks = "%$#@|~^"

// BetweenMarks reports that a page has one of the names between marks, as in [[q]], [[+q]] or %q%. No engine is
// known that has these marks, but the page has a place for exactly this value.
func BetweenMarks(page string, names []string) bool {
	return slices.ContainsFunc(names, func(name string) bool {
		if name == "" {
			return false
		}
		if slices.ContainsFunc(markedText.FindAllString(page, -1), func(text string) bool { return hasWord(text, name) }) {
			return true
		}
		for rest := page; ; {
			before, after, found := strings.Cut(rest, name)
			if !found {
				return false
			}
			before, after = strings.TrimRight(before, " "), strings.TrimLeft(after, " ")
			if before != "" && after != "" && before[len(before)-1] == after[0] && strings.IndexByte(pageMarks, after[0]) >= 0 {
				return true
			}
			rest = after
		}
	})
}
