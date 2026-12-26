package parse

import (
	"regexp"
	"slices"
	"strings"
)

// EntryRoute is what the reader of an entry states about the requests that reach
// it. Path is "" unless the source has it as literal text, and Method is "" or
// "ALL" when it is not limited. Router names the router of a path whose prefix was
// not read: two such paths can be compared only when they are on the same one.
type EntryRoute struct{ Method, Path, Router string }

// EntryStatement is the byte range of a top-level statement that is an entry, such
// as a route with its handler, and nothing more. A statement with several routes
// has one for each.
type EntryStatement struct {
	From, To int
	EntryRoute
}

// pathParameter is a path segment that takes any one segment of a request: :id,
// <id>, <int:id>, {id}. A converter that is not listed can take a slash too.
var pathParameter = regexp.MustCompile(`^(:\w+|<((string|str|int|float|uuid|slug):)?\w+>|\{\w+(:(str|int|float|uuid))?\})$`)

// apart reports that no request reaches both entries: the methods differ, or the
// paths have another number of segments or another literal one at the same place.
// Whatever is not known counts as reached.
func (a EntryRoute) apart(b EntryRoute) bool {
	limited := func(method string) bool { return method != "" && method != "ALL" }
	if limited(a.Method) && limited(b.Method) && a.Method != b.Method {
		return true
	}
	if a.Router != b.Router || a.Path == "" || b.Path == "" {
		return false
	}
	// Frameworks differ on case and on a slash at the end, so neither makes two
	// paths differ here.
	split := func(path string) []string { return strings.Split(strings.ToLower(strings.Trim(path, "/")), "/") }
	as, bs := split(a.Path), split(b.Path)
	// Any other sign that a framework reads as a pattern can take any path.
	open := func(segment string) bool {
		return strings.ContainsAny(segment, "*:<>{}()[]?+|^$\\%#") && !pathParameter.MatchString(segment)
	}
	if slices.ContainsFunc(as, open) || slices.ContainsFunc(bs, open) {
		return false
	}
	return !slices.EqualFunc(as, bs, func(a, b string) bool {
		return a == b || pathParameter.MatchString(a) || pathParameter.MatchString(b)
	})
}
