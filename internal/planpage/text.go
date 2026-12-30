package planpage

import (
	"fmt"
	"strings"
)

// This file has what the statements of words.go are put together with. It has no words of its own.

// noun is what a number counts.
type noun struct{ one, many string }

func (n noun) count(value int) string {
	if value == 1 {
		return "1 " + n.one
	}
	return fmt.Sprintf("%d %s", value, n.many)
}

// of gives the noun for a number, without the number.
func (n noun) of(value int) string {
	if value == 1 {
		return n.one
	}
	return n.many
}

// plural is a statement that has another form for one than for several.
type plural struct{ one, many string }

// of gives the statement for a number. Its places are filled with the values, which name the number only where the
// statement does.
func (s plural) of(n int, values ...any) string {
	if n == 1 {
		return fmt.Sprintf(s.one, values...)
	}
	return fmt.Sprintf(s.many, values...)
}

// sentences puts statements one after the other. An empty one is left out.
func sentences(statements ...string) string {
	var out []string
	for _, s := range statements {
		if s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, " ")
}

// withCode marks what a text of the record has between two backticks as code.
func withCode(text string) string {
	parts := strings.Split(text, "`")
	for i := 1; i < len(parts)-1; i += 2 {
		parts[i] = code(parts[i])
	}
	return strings.Join(parts, "")
}

// names are what a statement lists, with the noun that counts them when the list is folded.
type names struct {
	Of    noun
	Items []string
}

func (n names) Title() string { return fmt.Sprintf(allOf, n.Of.count(len(n.Items))) }

// identifierMark stands before and after each technical identifier in a text of the page: a path, a
// version, a package, an ID. The template "text" sets what stands between two of them in code.
const identifierMark = "\x01"

func code(identifier string) string {
	if identifier == "" {
		return ""
	}
	return identifierMark + strings.ReplaceAll(identifier, identifierMark, "") + identifierMark
}

func codes(identifiers []string) []string {
	var out []string
	for _, identifier := range identifiers {
		out = append(out, code(identifier))
	}
	return out
}

// span is a piece of a text, in code or not.
type span struct {
	Code bool
	Text string
}

func spans(text string) []span {
	var out []span
	for i, piece := range strings.Split(text, identifierMark) {
		if piece != "" {
			out = append(out, span{i%2 == 1, piece})
		}
	}
	return out
}

// words finds the statement for a word of the record. A word without one is an error of the page: it
// must not be drawn with a hole.
type words struct{ err error }

func (w *words) missing(set string, word any) {
	if w.err == nil {
		w.err = fmt.Errorf(noWordsFor, set, fmt.Sprint(word))
	}
}

func say[K comparable, V any](w *words, set string, from map[K]V, word K) V {
	text, ok := from[word]
	if !ok {
		w.missing(set, word)
	}
	return text
}

// capital and lowerFirst change the first letter. A text is empty when the page has no words for a word of the record,
// which Write says.
func capital(text string) string {
	if text == "" {
		return ""
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

func lowerFirst(text string) string {
	if text == "" {
		return ""
	}
	return strings.ToLower(text[:1]) + text[1:]
}

// listed joins texts as a person does: a, b and c.
func listed(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	last := len(items) - 1
	return fmt.Sprintf(andLast, inRow(items[:last]), items[last])
}

// inRow joins texts without a word before the last one.
func inRow(items []string) string { return strings.Join(items, ", ") }

// inGroups joins texts that can have a comma of their own.
func inGroups(items []string) string { return strings.Join(items, "; ") }

// distinct gives each text once, in their order.
func distinct(items []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}
