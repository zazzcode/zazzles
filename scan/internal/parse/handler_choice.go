package parse

// HandlerPart is one part of a call, a row or a list of options that holds a path.
type HandlerPart struct {
	// Name is the name of its argument or its key. It is empty for a part by position.
	Name string
	// Function is the place of the function or class of the project that it stands for.
	Function string
	// Unread says that it can be a function and that none is found for it.
	Unread bool
}

// HandlerName is the only name that says what a function beside a path is for. Other words,
// such as view and endpoint, mean a template or the name of a route as often.
const HandlerName = "handler"

// ChooseHandler returns the index of the part that answers the request, or -1. It is the
// first of these that is there:
//
//  1. a function under the name handler
//  2. a function by position: of several the last one, or the first
//  3. the only function under other names; two different ones name no handler
//
// A part under the name handler that is not read ends the search, and so does one by
// position without a function by position. So a guard under a name does not get the route
// of a handler that is not read.
func ChooseHandler(parts []HandlerPart, last bool) int {
	var found [3][]int
	var unread [3]bool
	for i, p := range parts {
		group := 2
		switch p.Name {
		case HandlerName:
			group = 0
		case "":
			group = 1
		}
		if p.Function != "" {
			found[group] = append(found[group], i)
		}
		unread[group] = unread[group] || p.Unread
	}
	for group, functions := range found[:2] {
		switch {
		case len(functions) > 0 && last:
			return functions[len(functions)-1]
		case len(functions) > 0:
			return functions[0]
		case unread[group]:
			return -1
		}
	}
	for _, i := range found[2] {
		if parts[i].Function != parts[found[2][0]].Function {
			return -1
		}
	}
	if len(found[2]) == 0 {
		return -1
	}
	return found[2][0]
}
