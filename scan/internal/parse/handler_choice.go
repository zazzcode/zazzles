package parse

import "strings"

// PartKind says what the reader of a language knows about one part of a call that holds a
// path.
type PartKind int

const (
	// NoCallable is no function: a fixed text, a number, a list of verbs, options.
	NoCallable PartKind = iota
	// CallableRead is a function or class of the project.
	CallableRead
	// CallableUnread can be a function, but its definition is not found.
	CallableUnread
)

// HandlerPart is one part of such a call: the name of its argument or its key, if it has
// one, and what it is.
type HandlerPart struct {
	Name string
	Is   PartKind
}

// ChooseHandler returns the index of the part that answers the request, or -1. It is the
// first of these that is there:
//
//  1. a part whose name says that it is the handler (namesHandler)
//  2. a part without a name: of several functions the last one, or the first
//  3. the only function under any other name; two of them name no handler
//
// An unread part in 1 or 2 ends the search when no function stands beside it there. So a
// guard under a name never gets the route of a handler that is not read.
func ChooseHandler(parts []HandlerPart, last bool) int {
	var found [3][]int
	var unread [3]bool
	for i, p := range parts {
		group := 2
		if p.Name == "" {
			group = 1
		} else if namesHandler(p.Name) {
			group = 0
		}
		switch p.Is {
		case CallableRead:
			found[group] = append(found[group], i)
		case CallableUnread:
			unread[group] = true
		}
	}
	for group, functions := range found {
		switch {
		case len(functions) == 1 || len(functions) > 1 && group < 2 && !last:
			return functions[0]
		case len(functions) > 1 && group < 2:
			return functions[len(functions)-1]
		case unread[group]:
			return -1
		}
	}
	return -1
}

// namesHandler reports a word for what answers a request. The list is closed: it finds no
// route by itself. It only chooses between several functions of one call.
func namesHandler(name string) bool {
	switch strings.ToLower(name) {
	case "handler", "view", "endpoint", "callback", "controller":
		return true
	}
	return false
}
