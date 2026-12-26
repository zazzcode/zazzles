package intake

import (
	"path"
	"strings"
	"unicode"
)

// at returns the path at which the commit holds something for a name: the name itself, or the link, file
// or submodule that a directory of it is. It is "" when the commit holds nothing there. A disk can take
// two paths for one, so the path can differ from the name in letter case or in its Unicode form.
func (s *committedSnapshot) at(name string) string {
	if s.folded == nil {
		s.folded = map[string][]string{}
		for object := range s.objects {
			key := foldedPath(object)
			s.folded[key] = append(s.folded[key], object)
		}
	}
	found := ""
	for at := name; at != "." && at != "/"; at = path.Dir(at) {
		for _, object := range s.folded[foldedPath(at)] {
			switch {
			case at != name && !s.holds(object), !samePath(at, object): // A directory that the name goes through, or another path.
			case object == at:
				return at
			case found == "" || object < found:
				found = object
			}
		}
	}
	return found
}

// samePath reports whether a disk can take two paths with the same folded form for one: they differ in
// letter case only, or one of them writes a character in parts.
func samePath(a, b string) bool {
	return strings.EqualFold(a, b) || strings.ContainsFunc(a, isPart) || strings.ContainsFunc(b, isPart)
}

// isPart reports an accent, or a part of a Korean syllable. Unicode has one character for many of these
// together with what stands before them.
func isPart(r rune) bool { return unicode.IsMark(r) || r >= 0x1100 && r <= 0x11ff }

// foldedPath returns one form for all ways to write a path that differ in letter case or in Unicode
// normalization. Go's standard library does not normalize. So a row of characters outside ASCII, each with or
// without accents, becomes one sign, and a letter of ASCII with an accent does too. Different names
// can have the same form.
func foldedPath(name string) string {
	const other = unicode.ReplacementChar
	var key []rune
	for _, r := range name {
		if last := len(key) - 1; unicode.IsMark(r) && last >= 0 && key[last] != '/' {
			key = key[:last]
		}
		lowest := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			lowest = min(lowest, next)
		}
		if lowest > unicode.MaxASCII {
			lowest = other
		}
		if lowest != other || len(key) == 0 || key[len(key)-1] != other {
			key = append(key, lowest)
		}
	}
	return string(key)
}
