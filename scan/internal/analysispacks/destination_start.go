package analysispacks

import (
	"regexp"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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

// IsPath reports an input origin that is the path of the request, or a part of it, and nothing
// else: never a scheme and a host.
func IsPath(origin string) bool { return origin == "http.url_path" || origin == "http.path" }

// CanHoldOwnPath reports an input origin that does not exclude the request's own path or URL.
func CanHoldOwnPath(origin string) bool { return ownPathOrigins[origin] }

// A reader records two facts about the destination that need no model. Both are evidence in
// the context of the record, so the reader of a new language (Java and Go are planned) gets
// the rules below by recording the same two kinds.
const (
	// DestinationLiteralStart is the fixed text that the code writes directly at the start of
	// the destination, as it stands in the source, when more follows it.
	DestinationLiteralStart = "redirect_literal_start"
	// DestinationOwnAddress is the place where the destination takes the full address of the
	// request itself, with its scheme and host, and nothing that can replace them.
	DestinationOwnAddress = "redirect_own_address"
)

// What the fixed text at the start of a destination settles.
const (
	// StartKeepsHost: whatever follows the text, a browser stays on the host that the text
	// names, or on this site when it names none.
	StartKeepsHost = "keeps_host"
	// StartLeavesHost: a value that follows the text can name another host.
	StartLeavesHost = "leaves_host"
)

// hostProbes are values that an attacker writes after the fixed text to name a host.
var hostProbes = []string{"h.invalid", "/h.invalid", "//h.invalid", `\h.invalid`, `/\h.invalid`, `\\h.invalid`, "\t/h.invalid", "@h.invalid", ".h.invalid", ":0@h.invalid", "https://h.invalid", "https:h.invalid"}

// LiteralStart computes what the fixed text at the start of a destination settles: it reads
// the text with each probe after it the way a browser reads a Location. It returns "" when
// the text is no form that this reading covers exactly; then there is no fact.
func LiteralStart(text string) string {
	base, ok := browserHost(text)
	if !ok || text == "" {
		return ""
	}
	for _, probe := range hostProbes {
		host, ok := browserHost(text + probe)
		if !ok {
			return ""
		}
		if host != base {
			return StartLeavesHost
		}
	}
	return StartKeepsHost
}

// browserHost returns the host that a browser takes from a destination, "" for the host of
// the page itself. It reports false for a scheme other than http and https, and for text
// with a character that browsers treat in ways this reading does not cover.
func browserHost(s string) (string, bool) {
	s = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(strings.TrimLeft(s, " \t\n\r\f"))
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == '%' {
			return "", false
		}
	}
	s = strings.ReplaceAll(s, `\`, "/")
	if i := strings.IndexAny(s, ":/?#"); i > 0 && s[i] == ':' && schemeName(s[:i]) {
		if scheme := strings.ToLower(s[:i]); scheme != "http" && scheme != "https" {
			return "", false
		}
		// A browser takes the host after any number of slashes, also after none.
		return authorityHost(strings.TrimLeft(s[i+1:], "/")), true
	}
	if strings.HasPrefix(s, "//") {
		return authorityHost(strings.TrimLeft(s, "/")), true
	}
	return "", true
}

func schemeName(s string) bool {
	for i, r := range s {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
		if !letter && (i == 0 || !(r >= '0' && r <= '9' || r == '+' || r == '-' || r == '.')) {
			return false
		}
	}
	return s != ""
}

// authorityHost returns the host of the text after the slashes: what stands before the first
// slash, question mark or hash, without user information and port.
func authorityHost(s string) string {
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndex(s, "@"); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.Index(s, ":"); i >= 0 {
		s = s[:i]
	}
	return strings.ToLower(s)
}

// textOpens matches what may stand between the start of an operand, or the name of a header,
// and its first fixed text: the opening of a text, with a short prefix in some languages.
var textOpens = regexp.MustCompile("^[\\s(]*[A-Za-z]{0,3}['\"`]{0,3}\\s*$")

// LiteralStartEvidence returns the evidence of the fixed text at the start of a destination.
// literal is the text as the reader read it; it must stand in the operand exactly so, at or
// after the byte from, on the first line, as the first thing that the operand writes. An
// escaped or computed text, and a text that another line defines, give no evidence.
func LiteralStartEvidence(operand analysis.Evidence, from int, literal string) (analysis.Evidence, bool) {
	if literal == "" || from < 0 || from > len(operand.Text) || strings.ContainsAny(literal, "\\\n") {
		return analysis.Evidence{}, false
	}
	at := strings.Index(operand.Text[from:], literal)
	if at < 0 || strings.Contains(operand.Text[:from+at], "\n") || !textOpens.MatchString(operand.Text[from:from+at]) {
		return analysis.Evidence{}, false
	}
	e := analysis.Evidence{Kind: DestinationLiteralStart, Text: literal, Span: operand.Span, SHA256: operand.SHA256}
	e.Span.StartByte += from + at
	e.Span.EndByte, e.Span.EndLine = e.Span.StartByte+len(literal), e.Span.StartLine
	return e, true
}
