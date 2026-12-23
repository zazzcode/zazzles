package analysispacks

// A record can have calls that get the request value and that the scanner did not follow.
// The questions of the family do not mention them, so a model that sees a raw value answers
// that it is unsafe, also when a call before the operation stops every unsafe value. One
// more closed question asks what the calls let through. It names no language, framework or
// function, so it is the same for the reader of every language.

// UnreadCallsQuestion is the name of the question, a resolution question.
const UnreadCallsQuestion = "resolve_unread_calls"

// UnreadCallsVersion versions the wording and the answers of the question.
const UnreadCallsVersion = "unread-calls-v2"

// The answers of the question.
const (
	CallsLeaveValue  = "value_unchanged"
	CallsStillUnsafe = "still_unsafe"
	CallsMakeSafe    = "made_safe"
	CallsUnknown     = "cannot_tell"
)

// UnreadCallsInstructions is the question.
const UnreadCallsInstructions = "unread_helpers lists calls that receive the request value, or an object that holds it, before the operation, and that the scanner did not follow. Taken together, what do they do to the value that the operation uses? A call can matter in two ways: it stops the request for some values, by an exception, a response or an exit, or it replaces what the operation reads. Judge from the code that the request shows. A name never establishes that a check is complete or that a value is safe."

// UnreadCallsChoices returns the closed answers of the question.
func UnreadCallsChoices() []map[string]string {
	return []map[string]string{
		{"value": CallsLeaveValue, "description": "No listed call stops the request because of the value or replaces what the operation reads. The shown code establishes it, or the call only writes, logs, saves, creates or counts something, or you know that it reports only through its result, a verdict or a changed copy, which nothing uses. A call that converts the value, parses it or constructs something from it is not one of these: it can raise for some values and so stop the request."},
		{"value": CallsStillUnsafe, "description": "A listed call does stop the request for some values or change the value, and its shown code establishes that values which are unsafe for the operation still pass. This includes a check of only the start, the end, a part, the length or the presence of the value. If what passes depends on a list, a pattern or a setting that is not shown, answer cannot_tell."},
		{"value": CallsMakeSafe, "description": "The shown code of a listed call establishes that only values pass which are safe for the operation. The check covers the whole value, from the first to the last character, and its failure stops the request."},
		{"value": CallsUnknown, "description": "A listed call may stop the request for some values or change what the operation reads, and its code, or something that this code depends on, is not shown. This is the answer for a call without shown code that validates, converts or parses the value or constructs something from it, also when nothing uses its result, and for a call that you do not know."},
	}
}
