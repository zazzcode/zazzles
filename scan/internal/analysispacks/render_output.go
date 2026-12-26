package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

// A page is often written by a template or a helper whose effect on the value the scanner
// did not establish. The questions of the family then have no fact to agree with. One more
// closed question asks what the shown code does with the value where it writes it. It names
// no language, framework or template engine, so it is the same for the reader of every
// language.

// RenderOutputQuestion is the name of the question, a resolution question.
const RenderOutputQuestion = "resolve_render_output"

// RenderOutputVersion versions the wording and the answers of the question.
const RenderOutputVersion = "render-output-v1"

// The answers of the question.
const (
	OutputWrittenRaw = "written_raw"
	OutputNotEnough  = "escaped_not_enough"
	OutputCleaned    = "cleaned_before"
	OutputMadeSafe   = "made_safe"
	OutputNotWritten = "not_written"
	OutputUnknown    = "cannot_tell"
)

// UnsafeOutput returns the protection that an unsafe answer of the question establishes, in
// the words of analysis.XSSFacts: "raw" or "ineffective". Every other answer, and a record
// that was not asked, gives "".
func UnsafeOutput(resolutions []analysis.Resolution) string {
	for _, r := range resolutions {
		if r.Question != RenderOutputQuestion {
			continue
		}
		switch r.Answer {
		case OutputWrittenRaw:
			return "raw"
		case OutputNotEnough:
			return "ineffective"
		}
	}
	return ""
}

// leastProtectedValue says which value the question is about, when a record can have several
// (RenderOutputInstructionsFor).
const leastProtectedValue = "When the page writes several request values, answer for the least protected one."

// RenderOutputInstructions is the question.
const RenderOutputInstructions = "render_output names the operation that produces the page and, where a template produces it, the template source and the settings that the scanner found. What happens to the request value between the request and the place where the shown code writes it into the page? Follow it in two steps. First the code before the output: the handler, the helpers that it calls and the packages that they import. Then the output itself, under the name that the page uses for the value. Read the output syntax: many template languages have one form that escapes and another that does not, and a setting, a filter or a type of the value can switch escaping off. When what is written is the result of a function or method of the project whose code is not shown, nothing says whether it holds the request value or markup at all: that is cannot_tell, whatever the output does. " + leastProtectedValue + " A comment or the purpose of the page never establishes what happens."

// RenderOutputChoices returns the closed answers of the question.
func RenderOutputChoices() []map[string]string {
	return []map[string]string{
		{"value": OutputWrittenRaw, "description": "The shown code writes a request value into the page as markup, and no step before or at the output escapes, cleans, checks or converts it: an unescaped output form, escaping that a shown setting switches off, a value marked as trusted markup, or text joined into the page."},
		{"value": OutputNotEnough, "description": "A step escapes, cleans or checks a request value, and the shown code establishes that an unsafe value still works at the place where it is written: inside a script or a style, in an attribute without quotes, in an event attribute, as the whole address of a link or a frame with no check of its scheme, or after a change that removes only some unsafe characters."},
		{"value": OutputCleaned, "description": "The output itself does not protect the value at that place, but the value passes a step before it whose job is to clean, encode, serialize or restrict it, such as a call of a sanitizer or serializer package or a check of an address, and the shown code does not establish that an unsafe value gets through."},
		{"value": OutputMadeSafe, "description": "Every request value that the shown code writes is escaped or cleaned in a way that fits the place, or can only be a number or one of a fixed set."},
		{"value": OutputNotWritten, "description": "The shown code never writes a request value into the page: it only compares, counts or passes it, or the page does not use the name."},
		{"value": OutputUnknown, "description": "What decides it is not shown: the project function whose result is written, the template, the helper that builds the markup, an included part that writes the value, or the setting on which the output form depends."},
	}
}
