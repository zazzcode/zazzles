// Package mavenorder is the order of versions of Maven's resolver, and its reading of a version
// requirement. The choice between two versions and the reading of a range depend on it, so the
// package follows the resolver item by item; the tests compare it with the answers of the
// resolver's own classes. It imports nothing but the standard library, so every part of Audit can
// use the one order.
package mavenorder

import (
	"cmp"
	"fmt"
	"strings"
)

// The kinds of an item, in their order. A qualifier and a string are no numbers.
const (
	itemMin       = 0 // "min", below everything
	itemQualifier = 2 // alpha, beta, milestone, rc, snapshot, a release, sp
	itemString    = 3
	itemInt       = 4
	itemBig       = 5 // a number of ten digits or more
	itemMax       = 8 // "max", above everything
)

// versionItem is one part of a version: 1, 2 and "jre" in 1.2-jre.
type versionItem struct {
	kind   int
	number int    // of an int or a qualifier
	text   string // of a string or a big number
}

func (i versionItem) isNumber() bool { return i.kind != itemQualifier && i.kind != itemString }

// compare orders two items. The kind decides first.
func (i versionItem) compare(other versionItem) int {
	if i.kind != other.kind {
		return cmp.Compare(i.kind, other.kind)
	}
	switch i.kind {
	case itemInt, itemQualifier:
		return cmp.Compare(i.number, other.number)
	case itemBig:
		return cmp.Or(cmp.Compare(len(i.text), len(other.text)), cmp.Compare(i.text, other.text))
	case itemString:
		return cmp.Compare(i.text, other.text)
	}
	return 0
}

// sign orders an item against one that a shorter version does not write, which counts as 0 or as
// a release.
func (i versionItem) sign() int {
	switch i.kind {
	case itemMin:
		return -1
	case itemInt, itemQualifier:
		return cmp.Compare(i.number, 0)
	}
	return 1
}

// qualifiers are the words that Maven orders by meaning instead of by letter.
var qualifiers = map[string]int{
	"alpha": -5, "beta": -4, "milestone": -3, "cr": -2, "rc": -2, "snapshot": -1,
	"ga": 0, "final": 0, "release": 0, "sp": 1,
}

// shortQualifiers are the letters that mean a qualifier when a number follows them: 1.0a1.
var shortQualifiers = map[string]int{"a": -5, "b": -4, "m": -3}

// Version is a version text with its items.
type Version struct {
	text  string
	items []versionItem
}

// Parse reads a version. Every text is one.
func Parse(text string) Version {
	rest, items := cmp.Or(text, "0"), []versionItem(nil)
	for rest != "" {
		var item versionItem
		item, rest = nextItem(rest)
		items = append(items, item)
	}
	return Version{text: text, items: trimPadding(items)}
}

// nextItem cuts the first item off a version. A dot, a hyphen and an underscore end an item, and
// so does a change between digits and other characters.
func nextItem(text string) (versionItem, string) {
	end, digits := 0, isDigit(text[0])
	for end < len(text) && !isSeparator(text[end]) && isDigit(text[end]) == digits {
		end++
	}
	token, rest := text[:end], text[end:]
	byNumber := rest != "" && !isSeparator(rest[0])
	if rest != "" && isSeparator(rest[0]) {
		rest = rest[1:]
	}
	switch {
	case token == "":
		return versionItem{kind: itemInt}, rest // Nothing between two separators is 0.
	case digits:
		return numberItem(token), rest
	}
	return wordItem(token, byNumber, rest == ""), rest
}

func isDigit(c byte) bool     { return c >= '0' && c <= '9' }
func isSeparator(c byte) bool { return c == '.' || c == '-' || c == '_' }

// numberItem reads a number without its leading zeros, so that 01 is 1.
func numberItem(token string) versionItem {
	token = strings.TrimLeft(token, "0")
	if len(token) >= 10 {
		return versionItem{kind: itemBig, text: token}
	}
	number := 0
	for _, digit := range []byte(token) {
		number = number*10 + int(digit-'0')
	}
	return versionItem{kind: itemInt, number: number}
}

// wordItem reads what is not a number. byNumber says that a number follows it directly, and last
// that the version ends with it.
func wordItem(token string, byNumber, last bool) versionItem {
	word := strings.ToLower(token)
	switch {
	case last && word == "min":
		return versionItem{kind: itemMin}
	case last && word == "max":
		return versionItem{kind: itemMax}
	}
	if order, ok := shortQualifiers[word]; ok && byNumber {
		return versionItem{kind: itemQualifier, number: order}
	}
	if order, ok := qualifiers[word]; ok {
		return versionItem{kind: itemQualifier, number: order}
	}
	return versionItem{kind: itemString, text: word}
}

// trimPadding removes the items at the end of each run of numbers or of words that say nothing: a
// 0 or a release. 1.0.0 is 1, and 1.0-ga-1 is 1-1.
func trimPadding(items []versionItem) []versionItem {
	end := len(items) - 1
	var number, set bool
	for i := end; i > 0; i-- {
		item := items[i]
		if !set || item.isNumber() != number {
			end, number, set = i, item.isNumber(), true
		}
		endsRun := i == len(items)-1 || items[i-1].isNumber() == item.isNumber()
		if end == i && endsRun && item.sign() == 0 {
			items = append(items[:i], items[i+1:]...)
			end--
		}
	}
	return items
}

// String returns the text of the version.
func (v Version) String() string { return v.text }

// Compare orders two versions as Maven's resolver does: negative when v is lower, zero when Maven
// takes the two for the same version, positive when v is higher.
func (v Version) Compare(other Version) int {
	number := true
	for i := 0; ; i++ {
		switch {
		case i >= len(v.items) && i >= len(other.items):
			return 0
		case i >= len(v.items):
			return -paddingSign(other.items[i:], nil)
		case i >= len(other.items):
			return paddingSign(v.items[i:], nil)
		}
		a, b := v.items[i], other.items[i]
		if a.isNumber() != b.isNumber() {
			if number == a.isNumber() {
				return paddingSign(v.items[i:], &number)
			}
			return -paddingSign(other.items[i:], &number)
		}
		if order := a.compare(b); order != 0 {
			return order
		}
		number = a.isNumber()
	}
}

// paddingSign orders the rest of a version against nothing. With a kind, only the items of that
// kind count, and the others are passed over.
func paddingSign(items []versionItem, number *bool) int {
	for _, item := range items {
		if number != nil && *number != item.isNumber() {
			continue
		}
		if sign := item.sign(); sign != 0 {
			return sign
		}
	}
	return 0
}

// Compare orders two version texts as Maven's resolver does: negative when a is lower, zero when
// Maven takes them for the same version, positive when a is higher. 1.0 and 1.0.0 are the same
// version, and so are 2.01 and 2.1.
func Compare(a, b string) int { return Parse(a).Compare(Parse(b)) }

// versionRange is one range of a requirement, such as [1.0,2.0).
type versionRange struct {
	lower, upper         *Version // nil for an open end
	lowerOpen, upperOpen bool     // the bound itself is outside
}

func (r versionRange) contains(v Version) bool {
	if r.lower != nil {
		if order := r.lower.Compare(v); order > 0 || order == 0 && r.lowerOpen {
			return false
		}
	}
	if r.upper != nil {
		if order := r.upper.Compare(v); order < 0 || order == 0 && r.upperOpen {
			return false
		}
	}
	return true
}

// Constraint is the version text of a requirement. A plain version is a wish, which a nearer
// requirement overrules. Ranges are hard: the version that is chosen must be inside one of them.
type Constraint struct {
	text   string
	ranges []versionRange
}

// String returns the text of the requirement.
func (c Constraint) String() string { return c.text }

// Hard reports whether the requirement is one or more ranges.
func (c Constraint) Hard() bool { return len(c.ranges) > 0 }

// Open reports whether a range of the requirement has no upper end.
func (c Constraint) Open() bool {
	for _, r := range c.ranges {
		if r.upper == nil {
			return true
		}
	}
	return false
}

// Contains reports whether a version satisfies the requirement. A wish is satisfied by its own
// version only.
func (c Constraint) Contains(v Version) bool {
	if !c.Hard() {
		return Parse(c.text).Compare(v) == 0
	}
	for _, r := range c.ranges {
		if r.contains(v) {
			return true
		}
	}
	return false
}

// ParseConstraint reads a version text as Maven's resolver does. Every text that does not start
// with a bracket is a wish for that version.
func ParseConstraint(text string) (Constraint, error) {
	c := Constraint{text: text}
	rest := text
	for strings.HasPrefix(rest, "[") || strings.HasPrefix(rest, "(") {
		end := strings.IndexAny(rest, ")]")
		if end < 0 {
			return c, fmt.Errorf("the version range %s has no end", text)
		}
		r, err := parseRange(rest[:end+1])
		if err != nil {
			return c, fmt.Errorf("the version range %s cannot be read: %w", text, err)
		}
		c.ranges = append(c.ranges, r)
		rest = strings.TrimSpace(rest[end+1:])
		rest = strings.TrimSpace(strings.TrimPrefix(rest, ","))
	}
	if rest != "" && c.Hard() {
		return c, fmt.Errorf("the version range %s is followed by %s", text, rest)
	}
	return c, nil
}

func parseRange(text string) (versionRange, error) {
	r := versionRange{lowerOpen: text[0] == '(', upperOpen: text[len(text)-1] == ')'}
	inner := text[1 : len(text)-1]
	lower, upper, two := strings.Cut(inner, ",")
	lower, upper = strings.TrimSpace(lower), strings.TrimSpace(upper)
	switch {
	case !two && (r.lowerOpen || r.upperOpen):
		return r, fmt.Errorf("a single version stands in [ and ]")
	case !two && strings.HasSuffix(lower, ".*"):
		prefix := strings.TrimSuffix(lower, "*")
		low, high := Parse(prefix+"min"), Parse(prefix+"max")
		r.lower, r.upper = &low, &high
		return r, nil
	case !two:
		only := Parse(lower)
		r.lower, r.upper = &only, &only
		return r, nil
	case strings.Contains(upper, ","):
		return r, fmt.Errorf("it has more than two bounds")
	}
	if lower != "" {
		low := Parse(lower)
		r.lower = &low
	}
	if upper != "" {
		high := Parse(upper)
		r.upper = &high
	}
	if r.lower != nil && r.upper != nil && r.upper.Compare(*r.lower) < 0 {
		return r, fmt.Errorf("its lower bound is above its upper bound")
	}
	return r, nil
}

// Only returns the one version of a requirement that is a single range with the same inclusive
// bound at both ends, such as [1.0] or [1.0,1.0]. Maven takes that version as it is written and
// does not ask which versions exist.
func (c Constraint) Only() (string, bool) {
	if len(c.ranges) != 1 || c.ranges[0].lower == nil || c.ranges[0].upper == nil {
		return "", false
	}
	r := c.ranges[0]
	if r.lowerOpen || r.upperOpen || r.lower.Compare(*r.upper) != 0 {
		return "", false
	}
	return r.lower.String(), true
}
