package analysispacks

import (
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The XSS adapters label some outputs as a whole: an element's assigned HTML,
// a Vue v-html binding, a raw view output. A request value placed inside
// markup built from strings before such an output is labelled html_text
// wherever it sits, for example in an href or an event handler. A server
// response labels each position of its own markup, but not markup built in
// an earlier variable. wholeXSSValue establishes, from the saved sink and
// transfer evidence alone, that every request value reaches the output with
// no markup built around it on the way; when it cannot, the output context
// counts as not established.

// keyLiteral is the content of a string literal that cannot carry markup: an
// argument such as 'q', '#preview' or 'beforeend'.
var keyLiteral = regexp.MustCompile(`^[\w.#/ -]*$`)

// wholeXSSValue reports positive evidence that the use's request values reach
// its output whole. Angular outputs are labelled per binding and are not
// checked here.
func wholeXSSValue(u analysis.CandidateUse) bool {
	if u.Sink.Kind == "angular_output" {
		return true
	}
	positioned := u.Sink.Kind == "html_response"
	if u.Sink.Kind == "browser_output" && !pureExpression(u.Sink.Text) {
		return false
	}
	composition := ""
	for _, d := range u.Dependencies {
		for _, tr := range d.Transfers {
			if positioned && tr.Text != "" && strings.Contains(u.Sink.Text, tr.Text) {
				// The response's own markup, whose positions the classifier labels.
				if len(tr.Text) > len(composition) {
					composition = tr.Text
				}
				continue
			}
			if !pureTransfer(tr) {
				return false
			}
		}
	}
	return composition == "" || literalComposition(u, composition)
}

// pureTransfer: an assignment's value, or any other transfer's text, builds
// no string.
func pureTransfer(tr analysis.Evidence) bool {
	text := tr.Text
	if strings.Contains(text, "+=") {
		return false
	}
	if tr.Kind == "assignment" {
		if i := assignmentOperator(text); i >= 0 {
			text = text[i+1:]
		}
	}
	return pureExpression(text)
}

// pureExpression: no concatenation, template literal, joining or formatting
// call, and no string literal that could carry markup.
func pureExpression(text string) bool {
	for _, call := range []string{".concat(", ".join(", "format(", ".repeat(", ".padStart(", ".padEnd("} {
		if strings.Contains(text, call) {
			return false
		}
	}
	for i := 0; i < len(text); i++ {
		switch c := text[i]; c {
		case '`':
			return false
		case '$':
			if i+1 < len(text) && text[i+1] == '{' {
				return false
			}
		case '+':
			if i+1 < len(text) && text[i+1] == '+' {
				i++
				continue
			}
			return false
		case '\'', '"':
			end := closingQuote(text, i)
			if end < 0 || !keyLiteral.MatchString(text[i+1:end]) {
				return false
			}
			i = end
		}
	}
	return true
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

// literalComposition: in the response's own markup, every operand that is not
// a string literal or template text is one of the use's request values, so
// the classifier saw all the markup around each value.
func literalComposition(u analysis.CandidateUse, expression string) bool {
	values := map[string]bool{}
	for _, d := range u.Dependencies {
		values[strings.TrimSpace(d.Source.Text)] = true
		for _, tr := range d.Transfers {
			if strings.Contains(u.Sink.Text, tr.Text) {
				continue
			}
			text := strings.TrimSpace(tr.Text)
			if i := assignmentOperator(text); tr.Kind == "assignment" && i >= 0 {
				text = strings.TrimSpace(text[:i])
			}
			values[text] = true
		}
	}
	operands, ok := compositionOperands(strings.TrimSpace(expression))
	if !ok {
		return false
	}
	for _, op := range operands {
		if !values[op] {
			return false
		}
	}
	return true
}

// compositionOperands returns the non-literal operands of a template literal
// (its interpolations) or of a top-level + chain; ok is false for any other
// shape.
func compositionOperands(expr string) ([]string, bool) {
	if strings.HasPrefix(expr, "`") && strings.HasSuffix(expr, "`") && len(expr) > 1 {
		var out []string
		body := expr[1 : len(expr)-1]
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
				out = append(out, strings.TrimSpace(body[i+2:end]))
				i = end
			}
		}
		return out, true
	}
	var out []string
	depth, start := 0, 0
	for i := 0; i <= len(expr); i++ {
		if i == len(expr) || depth == 0 && expr[i] == '+' {
			operand := strings.TrimSpace(expr[start:i])
			if operand == "" {
				return nil, false
			}
			if !stringLiteral(operand) {
				if strings.ContainsAny(operand, "`") {
					return nil, false
				}
				out = append(out, operand)
			}
			start = i + 1
			continue
		}
		switch expr[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '\'', '"', '`':
			end := closingQuote(expr, i)
			if end < 0 {
				return nil, false
			}
			i = end
		}
	}
	return out, true
}

func stringLiteral(s string) bool {
	if len(s) < 2 || (s[0] != '\'' && s[0] != '"') {
		return false
	}
	return closingQuote(s, 0) == len(s)-1
}

func matchingBrace(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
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

// valueMarkup returns the markup text right before and after each request
// value in the output, when the saved evidence holds it: the response's own
// template or concatenation, or a view's render-markup excerpt.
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
		expr := ""
		for _, d := range u.Dependencies {
			for _, tr := range d.Transfers {
				if tr.Text != "" && strings.Contains(u.Sink.Text, tr.Text) && len(tr.Text) > len(expr) {
					expr = strings.TrimSpace(tr.Text)
				}
			}
		}
		return markupAround(expr)
	}
	return nil, nil, false
}

// markupAround splits a template literal or a + chain into the literal text
// on each side of every non-literal operand.
func markupAround(expr string) (before, after []string, ok bool) {
	if strings.HasPrefix(expr, "`") && strings.HasSuffix(expr, "`") && len(expr) > 1 {
		body := expr[1 : len(expr)-1]
		var texts []string
		last := 0
		for i := 0; i < len(body); i++ {
			switch {
			case body[i] == '\\':
				i++
			case body[i] == '$' && i+1 < len(body) && body[i+1] == '{':
				end := matchingBrace(body, i+1)
				if end < 0 {
					return nil, nil, false
				}
				texts = append(texts, body[last:i])
				last, i = end+1, end
			}
		}
		texts = append(texts, body[last:])
		for i := 0; i+1 < len(texts); i++ {
			before, after = append(before, texts[i]), append(after, texts[i+1])
		}
		return before, after, len(before) > 0
	}
	var operands []string
	depth, start := 0, 0
	for i := 0; i <= len(expr); i++ {
		if i == len(expr) || depth == 0 && expr[i] == '+' {
			operands = append(operands, strings.TrimSpace(expr[start:i]))
			start = i + 1
			continue
		}
		switch expr[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '\'', '"', '`':
			end := closingQuote(expr, i)
			if end < 0 {
				return nil, nil, false
			}
			i = end
		}
	}
	literal := func(i int) string {
		if i < 0 || i >= len(operands) || !stringLiteral(operands[i]) {
			return ""
		}
		return operands[i][1 : len(operands[i])-1]
	}
	for i, op := range operands {
		if !stringLiteral(op) {
			before, after = append(before, literal(i-1)), append(after, literal(i+1))
		}
	}
	return before, after, len(operands) > 1 && len(before) > 0
}

var attributeBefore = regexp.MustCompile(`([A-Za-z_:][-A-Za-z0-9_:.]*)\s*=\s*["']?[^"'<>=]*$`)

// unsafeAttribute names attributes whose quoted value a browser reads as a
// URL, script, style or document; entity encoding does not protect them.
func unsafeAttribute(name string) bool {
	name = strings.ToLower(name)
	return strings.HasPrefix(name, "on") || slices.Contains([]string{"href", "src", "srcset", "srcdoc", "action", "formaction", "data",
		"xlink:href", "values", "from", "to", "by", "content", "style", "background", "poster", "codebase", "cite", "ping",
		"manifest", "archive", "classid", "lowsrc", "dynsrc", "longdesc", "usemap", "icon", "profile"}, name)
}

// attributeContextShown: each value sits in a quoted attribute whose name the
// markup shows and which holds no URL, script, style or document.
func attributeContextShown(u analysis.CandidateUse) bool {
	before, after, ok := valueMarkup(u)
	if !ok {
		return false
	}
	for i, b := range before {
		m := attributeBefore.FindStringSubmatch(b)
		if m == nil || unsafeAttribute(m[1]) {
			return false
		}
		// The attribute value is quoted, and the same quote closes it after the value.
		opened := strings.TrimSpace(b[strings.LastIndex(b, "=")+1:])
		if opened == "" || opened[0] != '"' && opened[0] != '\'' {
			return false
		}
		closing := strings.IndexByte(after[i], opened[0])
		if closing < 0 || strings.ContainsAny(after[i][:closing], "<>") {
			return false
		}
	}
	return true
}

// scriptExpressionShown: each value stands as a whole JavaScript expression in
// the script, not inside a string, template or comment the markup opens.
func scriptExpressionShown(u analysis.CandidateUse) bool {
	before, after, ok := valueMarkup(u)
	if !ok {
		return false
	}
	for i, b := range before {
		b, a := strings.TrimSpace(b), strings.TrimSpace(after[i])
		if b == "" || a == "" || !strings.ContainsRune("=(,[:?", rune(b[len(b)-1])) || !strings.ContainsRune(";),]}", rune(a[0])) {
			return false
		}
		if strings.Count(b, "\"")%2 == 1 || strings.Count(b, "'")%2 == 1 || strings.Contains(b, "//") || strings.Count(b, "/*") > strings.Count(b, "*/") {
			return false
		}
	}
	return true
}
