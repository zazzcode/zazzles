package usage

import (
	"regexp"
	"strings"
)

// anchors start an expression anchored to a file location.
var anchors = []string{"__dirname", "__filename", "import.meta.url", "import.meta.dirname"}

// anchorCall is a path-building call whose first argument may be anchored.
var anchorCall = regexp.MustCompile(`^(?:path\.join|path\.resolve|join|resolve|new\s+URL|fileURLToPath)\s*\(`)

// piece is one part of a concatenated path argument: literal text, or an expression.
type piece struct {
	literal bool
	text    string
}

// anchoredArgument reports whether code[a:b], a non-literal argument of a loading call, is
// anchored to a file location and so cannot resolve a bare package name. It is when it starts
// with __dirname, __filename, import.meta.url or import.meta.dirname, with a path.join,
// path.resolve, join, resolve, new URL or fileURLToPath call whose first argument starts with
// one of those, or with a string or template literal beginning ./, ../ or /; and when, with
// adjacent literal pieces joined, (a) no literal text contains node_modules, and (b) the
// literal text after the anchor and before the first expression holds a named directory
// segment (not empty, . or ..). An argument whose pieces after the anchor are all literal
// needs only (a).
func anchoredArgument(lx *lexed, a, b int) bool {
	if strings.Contains(string(lx.code[a:b]), "node_modules") {
		return false
	}
	parts := plusParts(lx, a, b)
	if len(parts) == 0 {
		return false
	}
	first := strings.TrimSpace(string(lx.code[parts[0][0]:parts[0][1]]))
	var seq []piece
	switch {
	case anchorWord(first) != "":
		seq = afterAnchor(lx, parts[0][0], parts[0][1])
	case anchorCall.MatchString(first):
		var ok bool
		if seq, ok = anchoredCall(lx, parts[0][0], parts[0][1]); !ok {
			return false
		}
	case len(first) > 1 && strings.ContainsRune("'\"`", rune(first[0])):
		value := first[1:]
		if !strings.HasPrefix(value, "./") && !strings.HasPrefix(value, "../") && !strings.HasPrefix(value, "/") {
			return false
		}
		seq = pieces(lx, parts[0][0], parts[0][1])
	default:
		return false
	}
	for _, p := range parts[1:] {
		seq = append(seq, pieces(lx, p[0], p[1])...)
	}
	return pathAnchored(seq)
}

// pathAnchored applies rules (a) and (b) to the pieces after the anchor.
func pathAnchored(seq []piece) bool {
	run, prefix, prefixDone, allLiteral := "", "", false, true
	for _, p := range seq {
		if !p.literal {
			if strings.Contains(run, "node_modules") {
				return false
			}
			run, prefixDone, allLiteral = "", true, false
			continue
		}
		run += p.text
		if !prefixDone {
			prefix += p.text
		}
	}
	if strings.Contains(run, "node_modules") {
		return false
	}
	if allLiteral {
		return true
	}
	for _, segment := range strings.Split(prefix, "/") {
		if segment != "" && segment != "." && segment != ".." {
			return true
		}
	}
	return false
}

func anchorWord(text string) string {
	for _, anchor := range anchors {
		if rest, ok := strings.CutPrefix(text, anchor); ok && (rest == "" || !identByte(rest[0])) {
			return anchor
		}
	}
	return ""
}

// afterAnchor is what follows the anchor inside one + part: nothing, or an expression.
func afterAnchor(lx *lexed, a, b int) []piece {
	text := strings.TrimSpace(string(lx.code[a:b]))
	if rest := strings.TrimSpace(strings.TrimPrefix(text, anchorWord(text))); rest != "" {
		return []piece{{text: rest}}
	}
	return nil
}

// anchoredCall reads a path-building call whose first argument must be anchored: the pieces
// after that anchor, then each further argument after a "/", then anything after the call
// as an expression.
func anchoredCall(lx *lexed, a, b int) ([]piece, bool) {
	for a < b && spaceByte(lx.masked[a]) {
		a++
	}
	m := anchorCall.FindIndex(lx.masked[a:b])
	if m == nil {
		return nil, false
	}
	open := a + m[1] - 1
	close, ok := matchParen(lx.masked, open)
	if !ok || close >= b {
		return nil, false
	}
	args := arguments(lx.masked, open+1, close)
	if len(args) == 0 {
		return nil, false
	}
	inner := plusParts(lx, args[0][0], args[0][1])
	if len(inner) == 0 || anchorWord(strings.TrimSpace(string(lx.code[inner[0][0]:inner[0][1]]))) == "" {
		return nil, false
	}
	seq := afterAnchor(lx, inner[0][0], inner[0][1])
	for _, p := range inner[1:] {
		seq = append(seq, pieces(lx, p[0], p[1])...)
	}
	for _, arg := range args[1:] {
		seq = append(seq, piece{literal: true, text: "/"})
		for _, p := range plusParts(lx, arg[0], arg[1]) {
			seq = append(seq, pieces(lx, p[0], p[1])...)
		}
	}
	if rest := strings.TrimSpace(string(lx.code[close+1 : b])); rest != "" {
		seq = append(seq, piece{text: rest})
	}
	return seq, true
}

// plusParts splits masked[a:b] at its top-level + signs into trimmed spans.
func plusParts(lx *lexed, a, b int) [][2]int {
	var out [][2]int
	depth, start := 0, a
	emit := func(end int) {
		s, e := start, end
		for s < e && spaceByte(lx.masked[s]) {
			s++
		}
		for e > s && spaceByte(lx.masked[e-1]) {
			e--
		}
		if s < e {
			out = append(out, [2]int{s, e})
		}
	}
	for i := a; i < b; i++ {
		switch lx.masked[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '+':
			if depth == 0 {
				emit(i)
				start = i + 1
			}
		}
	}
	emit(b)
	return out
}

// pieces turns one + part into pieces: a string literal's text; a template literal's static
// text and its interpolations as expressions; anything else one expression.
func pieces(lx *lexed, a, b int) []piece {
	text := string(lx.code[a:b])
	if len(text) < 2 || !strings.ContainsRune("'\"`", rune(text[0])) || text[len(text)-1] != text[0] {
		return []piece{{text: text}}
	}
	if string(lx.masked[a+1:b-1]) != strings.Repeat("#", b-a-2) && text[0] != '`' {
		return []piece{{text: text}}
	}
	body := text[1 : len(text)-1]
	if text[0] != '`' {
		return []piece{{literal: true, text: body}}
	}
	var out []piece
	for {
		i := strings.Index(body, "${")
		if i < 0 {
			if body != "" {
				out = append(out, piece{literal: true, text: body})
			}
			return out
		}
		if i > 0 {
			out = append(out, piece{literal: true, text: body[:i]})
		}
		depth, j := 0, i+2
		for ; j < len(body); j++ {
			if body[j] == '{' {
				depth++
			} else if body[j] == '}' {
				if depth == 0 {
					break
				}
				depth--
			}
		}
		out = append(out, piece{text: body[i:min(j+1, len(body))]})
		if j >= len(body) {
			return out
		}
		body = body[j+1:]
	}
}
