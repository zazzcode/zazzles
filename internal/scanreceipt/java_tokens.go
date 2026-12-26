package scanreceipt

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Selection and saved readers check the same bounded Java excerpts.
// Token positions count bytes in the original source. Comments separate
// identifiers, and a comment marker in a quoted value stays in that value.
type javaToken struct {
	text  string
	start int
}
type javaSequence []javaToken

func lexJava(text string) javaSequence {
	if len(text) > 256 {
		return nil
	}
	var tokens javaSequence
	for i := 0; i < len(text); {
		start := i
		r, n := utf8.DecodeRuneInString(text[i:])
		i += n
		switch {
		case r == '/':
			if end := javaCommentEnd(text, start); end > start {
				i = end
				continue
			}
		case unicode.IsSpace(r):
			continue
		case r == '"' || r == '\'':
			i = javaQuotedEnd(text, start)
		case javaNamePart(r):
			for i < len(text) {
				r, n = utf8.DecodeRuneInString(text[i:])
				if !javaNamePart(r) {
					break
				}
				i += n
			}
		case r == ':' && i < len(text) && text[i] == ':':
			i++
		}
		tokens = append(tokens, javaToken{text[start:i], start})
	}
	return tokens
}

// The Java grammar permits Unicode identifiers with '_' and '$', plus
// U+00A2 as a continuation.
func javaInitial(r rune) bool {
	return r == '$' || r == '_' || unicode.IsLetter(r) || unicode.In(r, unicode.Nl, unicode.Other_ID_Start)
}

func javaNamePart(r rune) bool {
	return r == '¢' || javaInitial(r) || unicode.In(r, unicode.Mn, unicode.Mc, unicode.Nd, unicode.Pc, unicode.Other_ID_Continue)
}

func (t *javaSequence) take(words ...string) bool {
	if len(*t) < len(words) {
		return false
	}
	for i, w := range words {
		if (*t)[i].text != w {
			return false
		}
	}
	*t = (*t)[len(words):]
	return true
}

func (t *javaSequence) name() string {
	if len(*t) == 0 {
		return ""
	}
	name := (*t)[0].text
	r, _ := utf8.DecodeRuneInString(name)
	if !javaInitial(r) {
		return ""
	}
	*t = (*t)[1:]
	return name
}

func (t javaToken) end() int { return t.start + len(t.text) }

// Match relative offsets only after establishing whole parent and child
// ranges. The report-wide comparison checks line numbers and overlapping
// text as well.
func (t javaSequence) cites(parent, child Site) bool {
	if len(t) == 0 || !parent.contains(child) || parent.Start < 0 || len(parent.Text) != parent.End-parent.Start {
		return false
	}
	first, last := t[0].start, t[len(t)-1].end()
	return child.Start-parent.Start == first && child.End-parent.Start == last && child.Text == parent.Text[first:last]
}

// A truncated comment consumes the rest of the excerpt. A slash on
// its own is an ordinary token.
func javaCommentEnd(text string, start int) int {
	switch {
	case strings.HasPrefix(text[start:], "//"):
		if n := strings.IndexAny(text[start+2:], "\r\n"); n >= 0 {
			return start + 2 + n
		}
	case strings.HasPrefix(text[start:], "/*"):
		if n := strings.Index(text[start+2:], "*/"); n >= 0 {
			return start + 4 + n
		}
	default:
		return start
	}
	return len(text)
}

// Consume each escape together with the next byte. Only an unescaped
// closing delimiter ends the token. A truncated token hides the rest.
func javaQuotedEnd(text string, start int) int {
	delimiter := text[start : start+1]
	if strings.HasPrefix(text[start:], `"""`) {
		delimiter = `"""`
	}
	for i := start + len(delimiter); i < len(text); i++ {
		if text[i] == '\\' {
			i++
		} else if strings.HasPrefix(text[i:], delimiter) {
			return i + len(delimiter)
		}
	}
	return len(text)
}

func (t *javaSequence) path() bool {
	if t.name() == "" {
		return false
	}
	for t.take(".") {
		if t.name() == "" {
			return false
		}
	}
	return true
}

// A simple type requires an import. The source reader accepts qualified
// names only when the package and type form one contiguous source range.
func (t *javaSequence) typeName(full string) (simple, ok bool) {
	parts := strings.Split(full, ".")
	if t.take(parts[len(parts)-1]) {
		return true, true
	}
	if len(*t) == 0 {
		return false, false
	}
	start := (*t)[0].start
	for i, p := range parts {
		if i > 0 && !t.take(".") || len(*t) == 0 {
			return false, false
		}
		end := (*t)[0].end()
		if !t.take(p) {
			return false, false
		}
		if i == len(parts)-1 {
			return false, end-start == len(full)
		}
	}
	return false, false
}

// Consume one annotation including nested calls. Quoted parentheses
// and comment text never take part in matching the closing delimiter.
func (t *javaSequence) annotation() bool {
	if !t.take("@") || !t.path() {
		return false
	}
	if !t.take("(") {
		return true
	}
	for depth := 1; depth > 0; {
		if len(*t) == 0 {
			return false
		}
		switch (*t)[0].text {
		case "(":
			depth++
		case ")":
			depth--
		}
		*t = (*t)[1:]
	}
	return true
}

type javaModifiers struct{ private, final, static bool }

func (t *javaSequence) modifiers() javaModifiers {
	var m javaModifiers
	for len(*t) > 0 {
		switch (*t)[0].text {
		case "@":
			if !t.annotation() {
				*t = nil
				return m
			}
			continue
		case "private":
			m.private = true
		case "final":
			m.final = true
		case "static":
			m.static = true
		case "public", "protected", "synchronized", "strictfp", "transient", "volatile":
		default:
			return m
		}
		*t = (*t)[1:]
	}
	return m
}

// Leave the cursor at the start of the parameters. Return types may
// themselves carry type arguments, array dimensions and annotations.
func (t *javaSequence) instanceHelper(name string) bool {
	m := t.modifiers()
	if m.static || !m.private && !m.final || t.name() == "" {
		return false
	}
	for len(*t) > 0 {
		switch {
		case t.take(name, "("):
			return true
		case t.take("."):
			for len(*t) > 0 && (*t)[0].text == "@" {
				if !t.annotation() {
					return false
				}
			}
			if t.name() == "" {
				return false
			}
		case t.take("[", "]"):
		case (*t)[0].text == "@":
			if !t.annotation() {
				return false
			}
		case t.genericArguments():
		default:
			return false
		}
	}
	return false
}

func (t *javaSequence) genericArguments() bool {
	rest := *t
	if !rest.take("<") {
		return false
	}
	for depth := 1; depth > 0; {
		if len(rest) == 0 {
			return false
		}
		switch rest[0].text {
		case "<":
			depth++
		case ">":
			depth--
		case ";", "=":
			return false
		case "@":
			if !rest.annotation() {
				return false
			}
			continue
		}
		rest = rest[1:]
	}
	*t = rest
	return true
}

func (t *javaSequence) takeParameterModifiers() {
	final := false
	for len(*t) > 0 {
		if !final && t.take("final") {
			final = true
			continue
		}
		if (*t)[0].text != "@" {
			return
		}
		if !t.annotation() {
			*t = nil
			return
		}
	}
}
