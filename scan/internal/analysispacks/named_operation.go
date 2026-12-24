package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

// A call that the scanner knows by its name only, or a value that a handler of an
// unknown framework returns, may not be the operation that its contract names:
// data.get(key) on a dictionary, audit.record_redirect(url), a dictionary that the
// framework sends as JSON. The request of such a record gets one more closed question,
// asked beside the questions of its family: is this the operation? The family's questions
// keep judging the operation when it is. Only the contracts below get the question, so
// every other request keeps its bytes.

// NamedOperationQuestion is the name of the question. It is a resolution question: its
// answer is saved as a resolution, apart from the answers of the family.
const NamedOperationQuestion = "resolve_named_operation"

// NamedOperationVersion versions the wording and the answers of the question.
const NamedOperationVersion = "named-operation-v1"

// The answers that are the same for every contract. Each contract has one more, which
// says that the call is its operation.
const (
	NotThisOperation = "not_this_operation"
	OperationUnknown = "unknown"
)

type namedOperation struct {
	basis, question, is, isText, notText string
	// knownFramework is the basis of a record of a framework that the scanner knows, when
	// it differs from basis, which then says that the framework is not known.
	knownFramework string
}

// namedOperations are the contracts whose operation is known by a name only. Each one
// is shared by every language, except php-named-file-v1, which is PHP's until a second
// language uses it. The texts name no package.
var namedOperations = map[string]namedOperation{
	PackageHTTPClientContract: {
		basis:    "The scanner took this call for a network request from its name and from the name of what made or imported its object, as the sink_binding evidence shows; the code of that package was not read.",
		question: "Does this call send a network request, such as an HTTP request, whose URL or host is the operand that the request value reaches?",
		is:       "sends_request",
		isText:   "The call sends a network request, or makes the connection for one, and the operand is its URL, host or base URL.",
		notText:  "The call sends no network request to this operand: it reads a dictionary, a cache, settings or data that a response already returned, or it does something else.",
	},
	NamedRedirectContract: {
		basis:    "The scanner took this call for a redirect from its name; the code of that package was not read.",
		question: "Does this call send the client a redirect whose destination is the operand that the request value reaches?",
		is:       "sends_redirect",
		isText:   "The call makes or sends a redirect response, a Location header or a navigation of the client, and the operand is its destination.",
		notText:  "The call sends no redirect to this operand: it logs, records, checks, compares or stores the value, redirects an output stream, or does something else.",
	},
	NamedHTMLContract: {
		basis:          "The handler belongs to a framework that the scanner does not know. The scanner took this value for HTML output because the handler returns it or hands it to a response, and it holds markup or the response has HTML in its name; the code of the framework was not read.",
		knownFramework: "The scanner took this value for HTML because a call named after a response gets it and it holds markup; the code of that call was not read.",
		question:       "Is this value written to the HTTP response as HTML that the browser renders?",
		is:             "writes_html",
		isText:         "The value becomes the body of a response that the browser renders as HTML: the framework sends text as HTML, or the source sets an HTML content type.",
		notText:        "The value does not reach the browser as HTML: it is sent as JSON, as plain text or with another content type, it is written to a file or a log, or it is not sent in a response.",
	},
	PageCallContract: {
		basis:    "The scanner took this code for the rendering of a page because it names exactly one page or template file of the project, whose source render_output shows, and request values are handed to it; the code that it calls was not read as a renderer.",
		question: "Does this code produce the response from that file, with the request values as data of the page?",
		is:       "renders_page",
		isText:   "The call, or the function, decorator or attribute that holds the name, loads that file as a page or template and produces the response from it, and the request values that are handed over, set before or returned are data that the page can write.",
		notText:  "The code does not render that file with these values: the name is a route, the address of a redirect or a link, a key, a field, a message or another file, the file is only read, linked or sent as it is, or the values go elsewhere.",
	},
	PHPNamedFileContract: {
		basis:    "The scanner took this call for a use of a file from its name and from the name of its object; the code of that package was not read.",
		question: "Does this call read, write, open, delete or send to the client a file in the file system whose path is the operand that the request value reaches?",
		is:       "uses_file_path",
		isText:   "The call reads, writes, opens, deletes or sends to the client a file in the file system, and the operand is its path or a part of its path.",
		notText:  "The call uses no file in the file system at this operand: it reads or writes a cache, a key or bucket of a storage service, settings or a log, the operand is a name that is only shown to the browser, or it does something else.",
	},
}

// NamedOperation reports a contract whose operation is known by a name only.
func NamedOperation(contract string) bool {
	_, ok := namedOperations[contract]
	return ok
}

// NamedOperationInstructions returns the question of a contract. frameworkUnknown is a
// record whose route is known by its form only (the gap framework_unknown).
func NamedOperationInstructions(contract string, frameworkUnknown bool) string {
	op, ok := namedOperations[contract]
	if !ok {
		return ""
	}
	basis := op.basis
	if !frameworkUnknown && op.knownFramework != "" {
		basis = op.knownFramework
	}
	return "named_operation is the code that this record is about. " + basis + " " + op.question +
		" Decide from that code, the lines that make or import what it uses, and the rest of the source. Judge only what the code does, not whether it is safe."
}

// NamedOperationChoices returns the closed answers of the question of a contract.
func NamedOperationChoices(contract string) []map[string]string {
	op, ok := namedOperations[contract]
	if !ok {
		return nil
	}
	return []map[string]string{
		{"value": op.is, "description": op.isText},
		{"value": NotThisOperation, "description": op.notText},
		{"value": OperationUnknown, "description": "The supplied source does not show what the code or its object is."},
	}
}

// PageNameQuestion adds to the question of a page call what to do with calls that get the name of the page first, as
// themed('list.html') does. The scanner found the file by the text in such a call and does not judge what the call
// does with it. When another name comes back, render_output shows the wrong page, and only unknown is right.
func PageNameQuestion(instructions string, choices []map[string]string) (string, []map[string]string) {
	for _, c := range choices {
		if c["value"] == OperationUnknown {
			c["description"] += " Or the calls of page_name_goes_through turn the name into the name of another file, so that this code renders another page than render_output shows."
		}
	}
	return instructions + " The scanner took the file from a text inside of the calls of page_name_goes_through. First follow that text through them, with the code of the functions that the source shows. A call that adds a folder or an extension, or that finds, reads, loads or compiles the file, keeps it. A call that replaces the name or a part of it, or that uses it as a key to look something up, gives another file. When the code of a function is not shown, go by its name.", choices
}

// IsNamedOperation reports the answer that says that the code is the operation of the
// contract.
func IsNamedOperation(contract, answer string) bool {
	op, ok := namedOperations[contract]
	return ok && answer == op.is
}

// What the saved answer of a judged record settles. Every step that gives a status follows
// it: the policy of the judge and the scanner's own rules in the report.
const (
	// NamedOperationHolds: the code is the operation, so the family and the rules decide.
	NamedOperationHolds = "operation"
	// NamedOperationNotIt: not_this_operation at the floor of the judge; the claim does not apply.
	NamedOperationNotIt = NotThisOperation
	// NamedOperationOpen: another answer, a rejected one or none; nothing holds beyond Review.
	NamedOperationOpen = "open"
)

// NamedOperationOutcome returns what the answer of a completed assessment of a named
// contract settles, and "" for any other record. The judge rejects a not_this_operation
// that is too weak (Resolution.Rejection), so only an accepted one closes the record.
func NamedOperationOutcome(contract string, a analysis.Assessment) string {
	if !NamedOperation(contract) || a.Status != "completed" {
		return ""
	}
	for _, r := range a.Resolutions {
		if r.Question != NamedOperationQuestion {
			continue
		}
		if IsNamedOperation(contract, r.Answer) {
			return NamedOperationHolds
		}
		if r.Answer == NotThisOperation && r.Rejection == "" {
			return NamedOperationNotIt
		}
		return NamedOperationOpen
	}
	return NamedOperationOpen
}
