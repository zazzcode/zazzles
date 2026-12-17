// Package sensitivefields reads, checks and matches the project's list of
// sensitive field names. Code Scan and the remediation Agent both use it, so it
// imports neither of them.
package sensitivefields

import (
	"regexp"
	"strings"
	"unicode"
)

// Group is the part of the list that holds an entry.
type Group string

const (
	Credentials Group = "credentials"
	Identifiers Group = "identifiers"
	TaxIDs      Group = "tax_ids"
)

const (
	maxEntries     = 1000
	maxEntryLength = 64
)

// edge says what may stand before or after the letters of an entry.
type edge uint8

const (
	nameEdge edge = iota // the name ends here
	wordEdge             // a word ends here
	anyEdge              // anything
)

// pattern is what an entry matches. Entries that differ only in spelling have
// the same pattern.
type pattern struct {
	letters       string
	before, after edge
}

type entry struct {
	text  string
	group Group
	pattern
}

// List is a checked list of names, ready to match. It does not change after it
// was built, so concurrent readers can share it. A nil List is the foundation list.
type List struct {
	entries []entry // credentials first, because a credential wins
	nodes   []node
	summary Summary
}

// node is one step of the index over the letters of all entries. It keeps the
// cost of a match independent of the number of entries.
type node struct {
	next [36]int32
	ends []int32
}

// Match is the entry that found a name.
type Match struct {
	Group Group
	Entry string
}

var entryText = regexp.MustCompile(`^\*?[A-Za-z0-9_-]+\*?$`)

func parseEntry(text string) (pattern, bool) {
	if len(text) > maxEntryLength || !entryText.MatchString(text) {
		return pattern{}, false
	}
	var p pattern
	core, leading := strings.CutPrefix(text, "*")
	core, trailing := strings.CutSuffix(core, "*")
	if leading {
		p.before = starEdge(core[0])
	}
	if trailing {
		p.after = starEdge(core[len(core)-1])
	}
	p.letters = strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(core))
	if p.letters == "" || (leading || trailing) && len(p.letters) < 3 {
		return pattern{}, false
	}
	return p, true
}

func starEdge(beside byte) edge {
	if beside == '_' || beside == '-' {
		return wordEdge
	}
	return anyEdge
}

func newList(entries []entry) *List {
	l := &List{nodes: make([]node, 1)}
	for _, group := range []Group{Credentials, Identifiers, TaxIDs} {
		for _, e := range entries {
			if e.group == group {
				l.add(e)
			}
		}
	}
	return l
}

func (l *List) add(e entry) {
	at := int32(0)
	for _, r := range e.letters {
		k := letter(r)
		if l.nodes[at].next[k] == 0 {
			l.nodes[at].next[k] = int32(len(l.nodes))
			l.nodes = append(l.nodes, node{})
		}
		at = l.nodes[at].next[k]
	}
	l.nodes[at].ends = append(l.nodes[at].ends, int32(len(l.entries)))
	l.entries = append(l.entries, e)
}

// letter is the index of a lower-case letter or digit in a node, or -1.
func letter(r rune) int8 {
	switch {
	case r >= 'a' && r <= 'z':
		return int8(r - 'a')
	case r >= '0' && r <= '9':
		return int8(r-'0') + 26
	}
	return -1
}

// Match returns the first entry that finds name. Entries of the credentials
// group come before the others.
func (l *List) Match(name string) (Match, bool) {
	if l == nil {
		l = Foundation()
	}
	letters, starts := split(name)
	best := int32(len(l.entries))
	for from := range letters {
		at := int32(0)
		for to := from; to < len(letters) && letters[to] >= 0; {
			if at = l.nodes[at].next[letters[to]]; at == 0 {
				break
			}
			to++
			for _, i := range l.nodes[at].ends {
				if i < best && l.entries[i].fits(from, to, starts) {
					best = i
				}
			}
		}
	}
	if int(best) == len(l.entries) {
		return Match{}, false
	}
	return Match{Group: l.entries[best].group, Entry: l.entries[best].text}, true
}

func (p pattern) fits(from, to int, starts []bool) bool {
	end := len(starts) - 1
	return (p.before == anyEdge || from == 0 || p.before == wordEdge && starts[from]) &&
		(p.after == anyEdge || to == end || p.after == wordEdge && starts[to])
}

// split joins the words of a name in lower case and marks where each word
// starts. Both results have one element for each character that is not a
// separator; starts has one more, for the end of the name. Every character that is
// not an ASCII letter or digit separates, so email[] and email: are the word email.
func split(name string) (letters []int8, starts []bool) {
	letters, starts = make([]int8, 0, len(name)), make([]bool, 0, len(name)+1)
	runes := []rune(name)
	word := true
	for i, r := range runes {
		k := letter(unicode.ToLower(r))
		if r > unicode.MaxASCII || k < 0 {
			word = true
			continue
		}
		if unicode.IsUpper(r) && (i > 0 && (unicode.IsLower(runes[i-1]) || unicode.IsDigit(runes[i-1])) ||
			i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
			word = true
		}
		letters, starts = append(letters, k), append(starts, word)
		word = false
	}
	return letters, append(starts, true)
}
