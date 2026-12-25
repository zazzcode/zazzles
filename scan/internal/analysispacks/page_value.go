package analysispacks

import "strings"

// Code often gives a page a value on one line and shows the page on another. A line between them can replace the value,
// and each library has its own rule for that. A record about such a value is about one name that one line
// gives, and one more closed question asks whether the page still has this value. The scanner supplies the lines and
// decides nothing. The question names no language, library or template engine.

// PageValueQuestion is the name of the question, a resolution question.
const PageValueQuestion = "resolve_page_value"

// PageValueVersion versions the wording and the answers of the question, and of the output question for one value.
const PageValueVersion = "page-value-v1"

// The answers of the question.
const (
	PageValueArrives  = "arrives"
	PageValueReplaced = "replaced"
	PageValueNotHere  = "not_this_page"
	PageValueUnknown  = "cannot_tell"
)

// PageValueInstructions is the question about the value of one name.
func PageValueInstructions(name string) string {
	return strings.ReplaceAll("page_value is about one value: the one that given_by gives an object under the name `NAME`. shown_by shows a page later. Does the page still have this value under this name when shown_by shows it? Go through lines_between in their order: they are all lines between the two that name the object. When given_by has name_stands_inside, decide first what the call does with that text: when it is the name of a value, the page gets the data under that text, and `NAME` alone is not this value; when it names a page, the data went to that page. One with gives_this_name gives the same name again, so its value replaces the earlier one, unless a branch can skip it. A value that shown_by itself hands over under the name replaces it too. When a branch can be skipped, both ways are possible, and one way on which the value is still there is enough. Use what the shown code and the library that it imports do with values that were set earlier. When a line hands the object to a function of the project whose code is not shown, nobody can say what the page has: that is cannot_tell. Judge only whether this value is there, not whether it is safe.", "NAME", name)
}

// PageValueChoices returns the closed answers of the question.
func PageValueChoices() []map[string]string {
	return []map[string]string{
		{"value": PageValueArrives, "description": "On at least one way through the code, the page has the value of given_by under this name."},
		{"value": PageValueReplaced, "description": "On every way, the name has another value by then: a later line or shown_by itself gives it one, also one that is made from this value, or a line removes or resets the values."},
		{"value": PageValueNotHere, "description": "The value of given_by does not go to the page that shown_by shows: it was handed to another page or another object, or it stands under another name or inside of another value."},
		{"value": PageValueUnknown, "description": "The shown code does not say which value the page has."},
	}
}

// RenderOutputInstructionsFor is the question about the output for a record of one value: about this value, and not
// about the least protected one of the page.
func RenderOutputInstructionsFor(name string) string {
	return strings.Replace(RenderOutputInstructions, leastProtectedValue, "Answer only for the one that page_value.given_by gives the page under the name `"+name+"`; when the page writes it at several places, for the least protected one.", 1)
}
