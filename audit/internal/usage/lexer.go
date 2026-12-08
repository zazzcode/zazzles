package usage

import (
	"bytes"
	"regexp"
	"sort"
)

// literal is a string literal: its value's offsets in the file, its line, and whether it is a
// template literal with an interpolation (so not a literal for the import and loader forms).
type literal struct {
	start, end int
	line       int
	value      string
	dynamic    bool
}

// lexed is a file prepared for matching: code is the content with comments blanked to spaces
// (line breaks kept, so offsets and lines are unchanged), masked is code with every literal's
// value replaced by '#', so brackets inside strings do not count.
type lexed struct {
	raw, code, masked []byte
	literals          []literal
	lines             []int
}

func newLexed(src []byte) *lexed {
	lx := &lexed{raw: src, code: bytes.Clone(src), lines: []int{0}}
	for i, c := range src {
		if c == '\n' {
			lx.lines = append(lx.lines, i+1)
		}
	}
	return lx
}

// lineOf is the 1-based line of an offset.
func (lx *lexed) lineOf(offset int) int {
	return sort.Search(len(lx.lines), func(i int) bool { return lx.lines[i] > offset })
}

// lineText is the text of a 1-based line in buf.
func (lx *lexed) lineText(buf []byte, line int) string {
	start := lx.lines[line-1]
	end := len(buf)
	if line < len(lx.lines) {
		end = lx.lines[line] - 1
	}
	return string(buf[start:end])
}

func (lx *lexed) blank(from, to int) {
	for i := from; i < to && i < len(lx.code); i++ {
		if lx.code[i] != '\n' {
			lx.code[i] = ' '
		}
	}
}

func (lx *lexed) addLiteral(start, end int, dynamic bool) {
	if end > len(lx.raw) {
		end = len(lx.raw)
	}
	lx.literals = append(lx.literals, literal{start: start, end: end, line: lx.lineOf(start),
		value: string(lx.raw[start:end]), dynamic: dynamic})
}

// finish builds the masked copy once the literals are known.
func (lx *lexed) finish() *lexed {
	lx.masked = bytes.Clone(lx.code)
	for _, l := range lx.literals {
		for i := l.start; i < l.end; i++ {
			if lx.masked[i] != '\n' {
				lx.masked[i] = '#'
			}
		}
	}
	return lx
}

// lexJS blanks // and /* */ comments of JavaScript-family source and records its string,
// template and regular-expression boundaries with a small state machine, so a comment marker
// inside a string, template or regular expression is not a comment.
func lexJS(src []byte) *lexed {
	lx := newLexed(src)
	j := &jsLexer{lx: lx, src: src}
	j.code(0, false)
	return lx.finish()
}

type jsLexer struct {
	lx       *lexed
	src      []byte
	prev     byte
	prevWord string
}

var regexKeywords = map[string]bool{"return": true, "typeof": true, "instanceof": true, "in": true, "of": true, "new": true,
	"delete": true, "void": true, "throw": true, "case": true, "do": true, "else": true, "yield": true, "await": true}

func identByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '$'
}

func spaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

// code lexes code from i; with untilBrace it returns after the } that closes a template
// expression.
func (j *jsLexer) code(i int, untilBrace bool) int {
	src, n := j.src, len(j.src)
	depth := 0
	for i < n {
		c := src[i]
		switch {
		case c == '/' && i+1 < n && src[i+1] == '/':
			end := bytes.IndexByte(src[i:], '\n')
			if end < 0 {
				end = n - i
			}
			j.lx.blank(i, i+end)
			i += end
			continue
		case c == '/' && i+1 < n && src[i+1] == '*' && j.blockComment(i):
			stop := i + 2 + bytes.Index(src[i+2:], []byte("*/")) + 2
			j.lx.blank(i, stop)
			i = stop
			continue
		case c == '\'' || c == '"':
			i = j.quoted(i, c)
			j.prev, j.prevWord = 'a', ""
			continue
		case c == '`':
			i = j.template(i)
			j.prev, j.prevWord = 'a', ""
			continue
		case c == '/' && j.regexAllowed():
			if end, ok := j.regex(i); ok {
				i = end
				j.prev, j.prevWord = 'a', ""
				continue
			}
		case c == '{':
			depth++
		case c == '}':
			if depth == 0 && untilBrace {
				return i + 1
			}
			depth--
		}
		if identByte(c) {
			start := i
			for i < n && identByte(src[i]) {
				i++
			}
			j.prevWord, j.prev = string(src[start:i]), 'a'
			continue
		}
		if !spaceByte(c) {
			j.prev, j.prevWord = c, ""
		}
		i++
	}
	return n
}

// blockComment decides whether /* at i opens a comment. An unterminated one is not a comment,
// and neither is one right after a word or a > (text of a JSX element, such as
// <p>Match /* globs</p>): treating it as code only errs toward referenced.
func (j *jsLexer) blockComment(i int) bool {
	if bytes.Index(j.src[i+2:], []byte("*/")) < 0 {
		return false
	}
	return j.prev != 'a' && j.prev != '>'
}

func (j *jsLexer) regexAllowed() bool {
	if j.prevWord != "" {
		return regexKeywords[j.prevWord]
	}
	return j.prev == 0 || bytes.IndexByte([]byte("(,=:[!&|?{};+-*%<>~^"), j.prev) >= 0
}

// regex reads a regular-expression literal from its opening slash; a line break before the
// closing slash means it was a division after all.
func (j *jsLexer) regex(i int) (int, bool) {
	src, n := j.src, len(j.src)
	class := false
	for k := i + 1; k < n; k++ {
		switch c := src[k]; {
		case c == '\n':
			return i, false
		case c == '\\':
			k++
		case c == '[':
			class = true
		case c == ']':
			class = false
		case c == '/' && !class:
			k++
			for k < n && identByte(src[k]) {
				k++
			}
			return k, true
		}
	}
	return i, false
}

// quoted reads a quoted string, which ends at its quote or at the line break.
func (j *jsLexer) quoted(i int, quote byte) int {
	src, n := j.src, len(j.src)
	k := i + 1
	for k < n && src[k] != quote && src[k] != '\n' {
		if src[k] == '\\' {
			k++
		}
		k++
	}
	end := min(k, n)
	j.lx.addLiteral(i+1, end, false)
	if k < n && src[k] == quote {
		return k + 1
	}
	return end
}

// template reads a template literal; an interpolation's expression is lexed as code.
func (j *jsLexer) template(i int) int {
	src, n := j.src, len(j.src)
	dynamic := false
	k := i + 1
	for k < n && src[k] != '`' {
		switch {
		case src[k] == '\\':
			k += 2
		case src[k] == '$' && k+1 < n && src[k+1] == '{':
			dynamic = true
			saved, savedWord := j.prev, j.prevWord
			j.prev, j.prevWord = '(', ""
			k = j.code(k+2, true)
			j.prev, j.prevWord = saved, savedWord
		default:
			k++
		}
	}
	end := min(k, n)
	j.lx.addLiteral(i+1, end, dynamic)
	return min(end+1, n)
}

// lexHash blanks text after an unquoted # that starts a word (YAML, shell, Makefile,
// Dockerfile, TOML), and records quoted strings. Quotes reset at each line break.
func lexHash(src []byte) *lexed {
	lx := newLexed(src)
	var quote byte
	start := 0
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case c == '\n':
			quote = 0
		case quote != 0:
			if c == '\\' && quote == '"' {
				i++
			} else if c == quote {
				lx.addLiteral(start, i, false)
				quote = 0
			}
		case c == '\'' || c == '"':
			quote, start = c, i+1
		case c == '#' && (i == 0 || spaceByte(src[i-1])):
			end := bytes.IndexByte(src[i:], '\n')
			if end < 0 {
				end = len(src) - i
			}
			lx.blank(i, i+end)
			i += end - 1
		}
	}
	return lx.finish()
}

// lexHTML blanks <!-- --> comments and records quoted attribute values.
func lexHTML(src []byte) *lexed {
	lx := newLexed(src)
	for i := 0; i < len(src); {
		open := bytes.Index(src[i:], []byte("<!--"))
		if open < 0 {
			break
		}
		open += i
		end := bytes.Index(src[open+4:], []byte("-->"))
		stop := len(src)
		if end >= 0 {
			stop = open + 4 + end + 3
		}
		lx.blank(open, stop)
		i = stop
	}
	quotedLiterals(lx)
	return lx.finish()
}

// lexCSS blanks /* */ comments, and with slashes a // that starts a word (Sass, Less,
// Stylus), and records quoted strings.
func lexCSS(src []byte, slashes bool) *lexed {
	lx := newLexed(src)
	var quote byte
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case c == '\n':
			quote = 0
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := bytes.Index(src[i+2:], []byte("*/"))
			stop := len(src)
			if end >= 0 {
				stop = i + 2 + end + 2
			}
			lx.blank(i, stop)
			i = stop - 1
		case slashes && c == '/' && i+1 < len(src) && src[i+1] == '/' && (i == 0 || spaceByte(src[i-1])):
			end := bytes.IndexByte(src[i:], '\n')
			if end < 0 {
				end = len(src) - i
			}
			lx.blank(i, i+end)
			i += end - 1
		}
	}
	quotedLiterals(lx)
	return lx.finish()
}

// lexPlain blanks nothing and records quoted strings.
func lexPlain(src []byte) *lexed {
	lx := newLexed(src)
	quotedLiterals(lx)
	return lx.finish()
}

// quotedLiterals records the quoted strings of the blanked code, line by line.
func quotedLiterals(lx *lexed) {
	code := lx.code
	var quote byte
	start := 0
	for i := 0; i < len(code); i++ {
		c := code[i]
		switch {
		case c == '\n':
			quote = 0
		case quote != 0:
			if c == quote {
				lx.addLiteral(start, i, false)
				quote = 0
			}
		case c == '\'' || c == '"':
			quote, start = c, i+1
		}
	}
}

// sfcScript finds the script blocks of a single-file component (.vue, .svelte, .astro) and
// an Astro frontmatter block.
var sfcScript = regexp.MustCompile(`(?is)<script\b[^>]*>(.*?)</script\s*>`)

// splitSFC returns a single-file component twice, offsets unchanged: with only its script
// blocks (and Astro frontmatter) kept, to lex as code, and with those blocks blanked, to read
// as markup.
func splitSFC(src []byte) (script, markup []byte) {
	script, markup = bytes.Clone(src), bytes.Clone(src)
	keep := make([]bool, len(src))
	for _, m := range sfcScript.FindAllSubmatchIndex(src, -1) {
		for i := m[2]; i < m[3]; i++ {
			keep[i] = true
		}
	}
	trimmed := bytes.TrimLeft(src, " \t\r\n")
	if bytes.HasPrefix(trimmed, []byte("---")) {
		start := len(src) - len(trimmed) + 3
		if end := bytes.Index(src[start:], []byte("\n---")); end >= 0 {
			for i := start; i < start+end; i++ {
				keep[i] = true
			}
		}
	}
	for i, k := range keep {
		if src[i] == '\n' {
			continue
		}
		if k {
			markup[i] = ' '
		} else {
			script[i] = ' '
		}
	}
	return script, markup
}
