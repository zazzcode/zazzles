package analysispacks

import (
	"fmt"
	"strings"
)

// Code often gives a page its values by calls that stand before the one that shows it:
// view.set('q', q); view.show('list'). Which of these values the page has at the end differs between
// libraries, and a rule for it mixed pages or lost them. So one more closed question lets the model
// choose the call that gave the value. The scanner knows which of the calls hands over a request
// value, and reads the answer with that fact. It names no language, framework or template engine.

// PageValueQuestion is the name of the question, a resolution question.
const PageValueQuestion = "resolve_page_value"

// PageValueVersion versions the wording and the answers of the question.
const PageValueVersion = "page-value-v1"

// The answers of the question beside the calls (PageValueCall).
const (
	PageValueOperation = "operation"
	PageValueNone      = "none"
	PageValueUnknown   = "cannot_tell"
)

// PageValueCall is the answer for the call at this place of the list.
func PageValueCall(i int) string { return fmt.Sprintf("call_%d", i+1) }

// PageValueInstructions is the question about the names that the page writes.
func PageValueInstructions(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = "`" + name + "`"
	}
	which := "The page writes the name " + quoted[0] + "."
	if len(names) > 1 {
		which = "The page writes the names " + strings.Join(quoted, ", ") + ". Answer for the one whose value comes from the request, if one is left."
	}
	return "page_value.entries lists, in the order of the code, the calls on one object that stand before the operation that shows the page, and the operation itself. " + which +
		" Which entry gave the value that the page has under exactly this name at the moment when the operation shows it? An entry gives a name when it stands there as the first text of the call or as a key of the data, in either form. When several entries give the same name, the last one replaces the others, and a value that the operation itself hands over replaces an earlier one. Only an entry in a branch that can be skipped leaves the earlier value possible: then answer with the entry that hands over data of the request. A value inside of another value, under another name or handed to another page is not the value of this name."
}

// PageValueChoices returns the closed answers for a list of calls. at and code are the place and the
// text of each.
func PageValueChoices(at, code []string) []map[string]string {
	out := []map[string]string{}
	for i := range at {
		out = append(out, map[string]string{"value": PageValueCall(i), "description": "The page still has the value that this call gives, and nothing after it replaces it: " + code[i] + " (" + at[i] + ")."})
	}
	return append(out,
		map[string]string{"value": PageValueOperation, "description": "The page has the value that the operation itself hands over under this name."},
		map[string]string{"value": PageValueNone, "description": "No entry gives a value under the name that the page writes: the values have other names, stand inside of other values or were handed to another page."},
		map[string]string{"value": PageValueUnknown, "description": "The shown code does not say which value the page has."},
	)
}
