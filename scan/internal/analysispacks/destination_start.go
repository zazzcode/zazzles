package analysispacks

// A redirect leaves the site when the sender chooses the characters at the start of the
// destination: the whole value, or the text directly after one leading slash (//host and
// /\host are other hosts). The answer path_only of the redirect family does not say which: it
// is also true of a redirect to the path of the request itself, whose start the route fixes.
// One more closed question tells the two apart. It names no language, framework or property,
// so the reader of a new language needs only to record where the input value comes from.

// DestinationStartQuestion is the name of the question, a resolution question.
const DestinationStartQuestion = "resolve_destination_start"

// DestinationStartVersion versions the wording and the answers of the question.
const DestinationStartVersion = "destination-start-v3"

// The answers of the question.
const (
	SenderChoosesStart = "sender_chooses_start"
	StartFixed         = "start_fixed"
	StartUnknown       = "cannot_tell"
)

// DestinationStartInstructions is the question.
const DestinationStartInstructions = "Can the sender of the request choose the characters at the start of the destination that this call receives: the whole value, or the text directly after one leading slash? destination_start names the call, the route that the scanner read and the lines that register it. The sender chooses a value from the query, the body, a header or a cookie, and a part of the path that the route captures. The path or URL of the request itself starts with the text that the registration, or a condition of the shown code that the path must pass before this call runs, must match at its start. Judge that from the registration lines and those conditions, and from what the value holds: the whole path, or only the rest of it after a mount point. values shows what other names of the call hold."

// DestinationStartChoices returns the closed answers of the question.
func DestinationStartChoices() []map[string]string {
	return []map[string]string{
		{"value": SenderChoosesStart, "description": "The sender can choose the first characters, or the characters directly after one leading slash: the value is a free request value, or it is the path or URL of the request and the registration matches any start, such as a wildcard, a capture or an open pattern at the start, a handler for every path, or a prefix that the value does not hold."},
		{"value": StartFixed, "description": "The start is fixed: the code writes the first characters itself, with at least one more character after the leading slash that is no slash and no backslash, or the destination is the path or URL of the request and the registration, or a condition that the path must pass before this call runs, matches fixed text at its start. A condition that matches text elsewhere in the path does not fix the start."},
		{"value": StartUnknown, "description": "The lines shown do not establish what the value holds or what the registration matches."},
	}
}

// ownPathOrigins are the input origins of a value that can hold the request's own path or
// URL, or a part of the path that the route captures. A reader that cannot name the origin
// records unknown.
var ownPathOrigins = map[string]bool{"http.url_path": true, "http.path": true, "http.url": true, "http.original_url": true, "http.base_url": true, "unknown": true}

// CanHoldOwnPath reports an input origin that does not exclude the request's own path or URL.
func CanHoldOwnPath(origin string) bool { return ownPathOrigins[origin] }
