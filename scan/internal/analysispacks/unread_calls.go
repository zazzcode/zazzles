package analysispacks

// A record can have calls that get the request value and that the scanner did not follow.
// The questions of the family do not mention them, so a model that sees a raw value answers
// that it is unsafe, also when a call before the operation stops every unsafe value. One
// more closed question asks what the calls let through. It names no language, framework or
// function, so it is the same for the reader of every language.

// UnreadCallsQuestion is the name of the question, a resolution question.
const UnreadCallsQuestion = "resolve_unread_calls"

// UnreadCallsVersion versions the wording and the answers of the question.
const UnreadCallsVersion = "unread-calls-v1"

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
		{"value": CallsLeaveValue, "description": "No listed call stops the request because of the value or replaces what the operation reads. The shown code establishes it, or the call only writes, logs, saves, creates or counts something, and neither its name nor its use suggests a check, a parse, a cleaning or a change of the value."},
		{"value": CallsStillUnsafe, "description": "A listed call does stop the request for some values or change the value, and its shown code establishes that values which are unsafe for the operation still pass."},
		{"value": CallsMakeSafe, "description": "The shown code of a listed call establishes that only values pass which are safe for the operation."},
		{"value": CallsUnknown, "description": "A listed call may check, parse, clean, convert or change the value, and its code, or something that this code depends on, is not shown."},
	}
}
