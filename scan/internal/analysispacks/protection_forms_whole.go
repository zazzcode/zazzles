package analysispacks

import (
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The XSS adapters label some outputs as a whole: an element's assigned HTML,
// a Vue v-html binding, a raw view output. A request value placed inside
// markup built before such an output is labelled html_text wherever it sits,
// for example in an href or an event handler. A server response labels each
// position of its own markup, but not markup built in an earlier variable or
// call. The checks below accept only short lists of known good shapes, read
// from the saved sink and transfer evidence; anything else counts as an
// output context that is not established.

const (
	jsName    = `[A-Za-z_$][\w$]*`
	jsKey     = `(?:'[\w-]+'|"[\w-]+")`
	jsMember  = jsName + `(?:\??\.` + jsName + `|\[(?:` + jsKey + `|\d+)\])*`
	safeQuote = `(?:'[^<"'&=\\]*'|"[^<"'&=\\]*")`
)

// requestRead is a value read that builds no string: a name, a member read,
// or a request accessor call with a plain key.
var requestRead = regexp.MustCompile(`^(?:` + jsMember + `(?:\.get\(` + jsKey + `\))?` +
	`|new URLSearchParams\(` + jsMember + `\)\.get\(` + jsKey + `\)` +
	`|new URL\(` + jsMember + `\)\.searchParams\.get\(` + jsKey + `\))$`)

var (
	defaultValue = regexp.MustCompile(`^(.+?)\s*(?:\?\?|\|\|)\s*` + safeQuote + `$`)
	stringCall   = regexp.MustCompile(`^String\((.+)\)$`)
	trimCall     = regexp.MustCompile(`^(.+)\.trim\(\)$`)
	awaited      = regexp.MustCompile(`^await\s+(.+)$`)
	destructure  = regexp.MustCompile(`^\{\s*` + jsName + `(?:\s*,\s*` + jsName + `)*\s*,?\s*\}$`)
)

// wholeRead reports whether expr is one of the allowed shapes and returns the
// read it wraps: a request read, optionally inside await, String(), .trim(),
// parentheses or a default of a plain string literal.
func wholeRead(expr string) (string, bool) {
	expr = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(expr), ";"))
	for range 8 {
		if requestRead.MatchString(expr) {
			return expr, true
		}
		var m []string
		for _, re := range []*regexp.Regexp{awaited, stringCall, trimCall, defaultValue} {
			if m = re.FindStringSubmatch(expr); m != nil {
				break
			}
		}
		switch {
		case m != nil:
			expr = strings.TrimSpace(m[1])
		case strings.HasPrefix(expr, "(") && strings.HasSuffix(expr, ")") && matchingParen(expr, 0) == len(expr)-1:
			expr = strings.TrimSpace(expr[1 : len(expr)-1])
		default:
			return "", false
		}
	}
	return "", false
}

// wholeTransfer: the transfer's value is an allowed shape. An assignment is
// read by its assigned value, whatever it is stored in; a compound assignment
// never keeps the value whole.
func wholeTransfer(tr analysis.Evidence) bool {
	text := tr.Text
	if tr.Kind == "assignment" {
		i := assignmentOperator(text)
		if i <= 0 || strings.ContainsRune("+-*/%&|^?", rune(text[i-1])) {
			return false
		}
		text = text[i+1:]
	}
	_, ok := wholeRead(text)
	return ok
}

// wholeXSSValue reports positive evidence that the use's request values reach
// its output whole. Angular outputs are labelled per binding and are not
// checked here.
func wholeXSSValue(u analysis.CandidateUse) bool {
	if u.Sink.Kind == "angular_output" {
		return true
	}
	if len(u.Dependencies) == 0 {
		return false
	}
	positioned := u.Sink.Kind == "html_response"
	if !positioned {
		value, ok := sinkValue(u.Sink)
		if !ok {
			return false
		}
		if _, ok := wholeRead(value); !ok {
			return false
		}
	}
	for _, d := range u.Dependencies {
		for _, tr := range d.Transfers {
			if positioned && responseOwn(u, tr) {
				continue // the response's own markup, checked below
			}
			if !wholeTransfer(tr) {
				return false
			}
		}
	}
	if !positioned {
		return true
	}
	pieces, ok := responseMarkup(u)
	if !ok {
		return false
	}
	values := requestValues(u)
	for _, p := range pieces {
		if p.literal {
			continue
		}
		read, ok := wholeRead(p.text)
		if !ok || !values[read] {
			return false
		}
	}
	return true
}

// sinkValue is the HTML value an output writes, without its receiver: the
// value assigned to innerHTML or outerHTML, the last argument of a writing
// call, React's __html value, or a view's or v-html's expression.
func sinkValue(sink analysis.Evidence) (string, bool) {
	text := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(sink.Text), ";"))
	switch sink.Kind {
	case "vue_output":
		m := regexp.MustCompile(`^v-html="([^"]*)"$`).FindStringSubmatch(text)
		if m == nil {
			return "", false
		}
		return m[1], true
	case "template_output":
		for _, re := range []string{`^<%-(.*)%>$`, `^\{\{\{(.*)\}\}\}$`} {
			if m := regexp.MustCompile(re).FindStringSubmatch(text); m != nil {
				return m[1], true
			}
		}
		return "", false
	case "browser_output":
		if i := strings.Index(text, "__html:"); i >= 0 && strings.HasSuffix(text, "}}") {
			return strings.TrimSpace(strings.TrimSuffix(text[i+len("__html:"):], "}}")), true
		}
		if i := assignmentOperator(text); i > 0 {
			if strings.ContainsRune("+-*/%&|^?", rune(text[i-1])) {
				return "", false
			}
			return text[i+1:], true
		}
		if strings.HasSuffix(text, ")") {
			open := strings.LastIndex(text, "(")
			for open >= 0 && matchingParen(text, open) != len(text)-1 {
				open = strings.LastIndex(text[:open], "(")
			}
			if open < 0 {
				return "", false
			}
			args := splitTopLevel(text[open+1:len(text)-1], ',')
			return args[len(args)-1], len(args) > 0
		}
	}
	return "", false
}

// responseOwn: an expression transfer that is part of the response's own
// markup.
func responseOwn(u analysis.CandidateUse, tr analysis.Evidence) bool {
	return tr.Kind == "expression" && tr.Text != "" && strings.Contains(u.Sink.Text, tr.Text)
}

// requestValues are the names and reads the saved evidence shows holding a
// request value: sources, transfers outside the response, assigned names
// and names bound by destructuring.
func requestValues(u analysis.CandidateUse) map[string]bool {
	values := map[string]bool{}
	for _, d := range u.Dependencies {
		values[strings.TrimSpace(d.Source.Text)] = true
		for _, tr := range d.Transfers {
			if responseOwn(u, tr) {
				continue
			}
			text := strings.TrimSpace(tr.Text)
			if i := assignmentOperator(text); tr.Kind == "assignment" && i > 0 {
				left := strings.TrimSpace(text[:i])
				if destructure.MatchString(left) {
					for _, name := range regexp.MustCompile(jsName).FindAllString(left, -1) {
						values[name] = true
					}
					continue
				}
				text = left
			}
			if read, ok := wholeRead(text); ok {
				values[read] = true
			}
		}
	}
	return values
}

// markupPiece is one operand of a response's markup: literal text, or an
// expression the response writes.
type markupPiece struct {
	text    string
	literal bool
}

// responseMarkup splits the response's own markup, a template literal or a
// + chain of operands, into pieces.
func responseMarkup(u analysis.CandidateUse) ([]markupPiece, bool) {
	expr := ""
	for _, d := range u.Dependencies {
		for _, tr := range d.Transfers {
			if responseOwn(u, tr) && len(tr.Text) > len(expr) {
				expr = strings.TrimSpace(tr.Text)
			}
		}
	}
	if strings.HasPrefix(expr, "`") && strings.HasSuffix(expr, "`") && len(expr) > 1 {
		body := expr[1 : len(expr)-1]
		var pieces []markupPiece
		last := 0
		for i := 0; i < len(body); i++ {
			switch {
			case body[i] == '\\':
				i++
			case body[i] == '`':
				return nil, false
			case body[i] == '$' && i+1 < len(body) && body[i+1] == '{':
				end := matchingBrace(body, i+1)
				if end < 0 {
					return nil, false
				}
				pieces = append(pieces, markupPiece{body[last:i], true}, markupPiece{strings.TrimSpace(body[i+2 : end]), false})
				last, i = end+1, end
			}
		}
		return append(pieces, markupPiece{body[last:], true}), len(pieces) > 0
	}
	operands := splitTopLevel(expr, '+')
	if len(operands) < 2 {
		return nil, false
	}
	var pieces []markupPiece
	for _, op := range operands {
		if op == "" || strings.ContainsRune(op, '`') {
			return nil, false
		}
		if stringLiteral(op) {
			pieces = append(pieces, markupPiece{op[1 : len(op)-1], true})
		} else {
			pieces = append(pieces, markupPiece{op, false})
		}
	}
	return pieces, true
}

// valueMarkup returns, for each written value, the markup before and after
// it. Earlier and later written values appear as NUL, so no allowed shape
// matches across them.
func valueMarkup(u analysis.CandidateUse) (before, after []string, ok bool) {
	switch u.Sink.Kind {
	case "template_output":
		for _, e := range u.Context {
			if e.Kind != "render_markup_context" || e.Span.File != u.Sink.Span.File {
				continue
			}
			start, end := u.Sink.Span.StartByte-e.Span.StartByte, u.Sink.Span.EndByte-e.Span.StartByte
			if start < 0 || end > len(e.Text) || start > end {
				return nil, nil, false
			}
			return []string{e.Text[:start]}, []string{e.Text[end:]}, true
		}
	case "html_response":
		pieces, ok := responseMarkup(u)
		if !ok {
			return nil, nil, false
		}
		text := func(ps []markupPiece) string {
			var b strings.Builder
			for _, p := range ps {
				if p.literal {
					b.WriteString(p.text)
				} else {
					b.WriteString("\x00")
				}
			}
			return b.String()
		}
		for i, p := range pieces {
			if !p.literal {
				before, after = append(before, text(pieces[:i])), append(after, text(pieces[i+1:]))
			}
		}
		return before, after, len(before) > 0
	}
	return nil, nil, false
}

var attributeBefore = regexp.MustCompile(`(?:^|[\s"'])([A-Za-z][-A-Za-z0-9_]*)\s*=\s*(["'])[^"'<>=\x00]*$`)

// safeAttributes are attributes whose quoted value a browser reads as plain
// text: entity encoding protects them.
var safeAttributes = []string{"title", "alt", "value", "placeholder", "label", "class", "id", "name", "lang", "dir",
	"aria-label", "aria-description", "summary", "abbr"}

// attributeContextShown: each value sits in a quoted attribute from
// safeAttributes, closed by the same quote after the
// value with no markup in between.
func attributeContextShown(u analysis.CandidateUse) bool {
	before, after, ok := valueMarkup(u)
	if !ok {
		return false
	}
	for i, b := range before {
		m := attributeBefore.FindStringSubmatch(b)
		if m == nil {
			return false
		}
		name := strings.ToLower(m[1])
		if !slices.Contains(safeAttributes, name) {
			return false
		}
		closing := strings.IndexByte(after[i], m[2][0])
		if closing < 0 || strings.ContainsAny(after[i][:closing], "<>\x00") {
			return false
		}
	}
	return true
}

var (
	urlBefore      = regexp.MustCompile(`=\s*(["'])([^"'<>\x00]*)$`)
	unquotedBefore = regexp.MustCompile(`\s([A-Za-z][-A-Za-z0-9_]*)=$`)
)

// urlContextShown: a browser output whose whole assigned value is the URL, or
// a quoted attribute whose literal text around the value holds no ':' or '&',
// so no scheme can be formed around a value of letters, digits, '_' and '-'.
func urlContextShown(u analysis.CandidateUse) bool {
	if u.Sink.Kind == "browser_output" {
		return true // wholeXSSValue showed the assigned value is the request value
	}
	before, after, ok := valueMarkup(u)
	if !ok {
		return false
	}
	for i, b := range before {
		m := urlBefore.FindStringSubmatch(b)
		if m == nil || strings.ContainsAny(m[2], ":&") {
			return false
		}
		closing := strings.IndexByte(after[i], m[1][0])
		if closing < 0 || strings.ContainsAny(after[i][:closing], ":&<>\x00") {
			return false
		}
	}
	return true
}

// unquotedContextShown: an unquoted attribute from safeAttributes whose value
// is the request value alone, ended by whitespace or the end of the tag.
func unquotedContextShown(u analysis.CandidateUse) bool {
	before, after, ok := valueMarkup(u)
	if !ok {
		return false
	}
	for i, b := range before {
		m := unquotedBefore.FindStringSubmatch(b)
		if m == nil || !slices.Contains(safeAttributes, strings.ToLower(m[1])) {
			return false
		}
		if a := after[i]; a == "" || !strings.ContainsRune(" \t\n>/", rune(a[0])) {
			return false
		}
	}
	return true
}

var (
	scriptStatement = regexp.MustCompile(`(?i)^<script(?:\s[^<>\x00]*)?>\s*(?:(?:var|let|const)\s+` + jsName + `|window\.` + jsName + `)\s*=\s*\(?\s*$`)
	scriptEnd       = regexp.MustCompile(`(?i)^\s*\)?\s*(?:;|</script>)`)
)

// scriptExpressionShown accepts one shape only: the script element holds
// nothing before the value but `var|let|const NAME = ` or `window.NAME = `,
// with an optional opening parenthesis, and after the value comes an
// optional closing parenthesis and then `;` or the end of the script.
func scriptExpressionShown(u analysis.CandidateUse) bool {
	if u.Sink.Kind != "html_response" {
		return false
	}
	before, after, ok := valueMarkup(u)
	if !ok {
		return false
	}
	for i, b := range before {
		start := strings.LastIndex(strings.ToLower(b), "<script")
		if start < 0 || !scriptStatement.MatchString(b[start:]) || !scriptEnd.MatchString(after[i]) {
			return false
		}
	}
	return true
}

// assignmentOperator is the index of the first "=" outside string literals
// that is not part of ==, ===, !=, <=, >= or =>; -1 when there is none.
func assignmentOperator(text string) int {
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\'', '"', '`':
			end := closingQuote(text, i)
			if end < 0 {
				return -1
			}
			i = end
		case '=':
			prev, next := byte(0), byte(0)
			if i > 0 {
				prev = text[i-1]
			}
			if i+1 < len(text) {
				next = text[i+1]
			}
			if next == '=' || next == '>' || strings.IndexByte("=!<>", prev) >= 0 {
				continue
			}
			return i
		}
	}
	return -1
}

func closingQuote(text string, start int) int {
	for i := start + 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case text[start]:
			return i
		}
	}
	return -1
}

// splitTopLevel splits at sep outside brackets and quotes, trimming each part.
func splitTopLevel(expr string, sep byte) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i <= len(expr); i++ {
		if i == len(expr) || depth == 0 && expr[i] == sep {
			out = append(out, strings.TrimSpace(expr[start:i]))
			start = i + 1
			continue
		}
		switch expr[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '\'', '"', '`':
			if end := closingQuote(expr, i); end >= 0 {
				i = end
			}
		}
	}
	return out
}

func stringLiteral(s string) bool {
	if len(s) < 2 || (s[0] != '\'' && s[0] != '"') {
		return false
	}
	return closingQuote(s, 0) == len(s)-1
}

func matchingBrace(s string, open int) int {
	return matchingPair(s, open, '{', '}')
}

func matchingParen(s string, open int) int {
	return matchingPair(s, open, '(', ')')
}

func matchingPair(s string, open int, l, r byte) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case l:
			depth++
		case r:
			depth--
			if depth == 0 {
				return i
			}
		case '\'', '"', '`':
			end := closingQuote(s, i)
			if end < 0 {
				return -1
			}
			i = end
		}
	}
	return -1
}
