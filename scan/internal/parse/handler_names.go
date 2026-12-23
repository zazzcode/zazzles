package parse

import "strings"

// NamesHandler reports a word for what answers a request, as the name of an argument. The
// list is closed: it finds no route by itself. It only chooses between several functions of
// one call, for each language in which an argument can have a name.
func NamesHandler(name string) bool {
	switch strings.ToLower(name) {
	case "handler", "view", "endpoint", "callback", "controller":
		return true
	}
	return false
}
