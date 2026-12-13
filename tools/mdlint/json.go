package main

import (
	"bytes"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// JSON strings cannot cross a physical line. This also lets JSON Lines and
// incomplete specimens use the same checks without requiring a valid document.
func lintJSON(blob []byte, spans []lineSpan, role fileRole, report fileReport) {
	changes := changedLines{spans: spans, all: spans == nil}
	number := 0
	for raw := range bytes.Lines(blob) {
		number++
		if !changes.includes(number) {
			continue
		}
		if text, ended := bytes.CutSuffix(raw, []byte("\n")); ended {
			raw = bytes.TrimSuffix(text, []byte("\r"))
		}
		lintJSONLine(raw, role, func(message string, advisory bool) { report(number, message, advisory) })
	}
}

func lintJSONLine(raw []byte, role fileRole, report func(string, bool)) {
	var reported map[string]bool
	once := func(message string, advisory bool) {
		if reported[message] {
			return
		}
		if reported == nil {
			reported = make(map[string]bool)
		}
		reported[message] = true
		report(message, advisory)
	}
	blocking := func(message string) { once(message, false) }
	prompt := func(message string) { once(message, role != guidance) }
	lintRawLine(raw, blocking)
	lintHidden(string(raw), func(r rune) {
		if r != 0 {
			blocking(hiddenFinding(r))
		}
	})

	for len(raw) != 0 {
		start := bytes.IndexByte(raw, '"')
		if start < 0 {
			lintPromptValue(string(raw), prompt)
			return
		}
		lintPromptValue(string(raw[:start]), prompt)
		raw = raw[start:]
		end := stringEnd(raw)
		if end < 0 {
			lintPromptValue(string(raw[1:]), prompt)
			return
		}
		token := raw[:end+1]
		value := string(token[1:end])
		if bytes.IndexByte(token, '\\') >= 0 {
			value = decodeJSONString(token[1:end])
			// Newline and carriage return are ordinary layout in decoded text.
			lintHidden(value, func(r rune) {
				if r != '\n' && r != '\r' {
					// Version-query fixtures can preserve terminal bell and escape.
					once(hiddenFinding(r), role == testFixture && (r == '\a' || r == '\x1b'))
				}
			})
		}
		lintPromptValue(value, prompt)
		raw = raw[end+1:]
	}
}

// decodeJSONString decodes JSON escapes once without requiring a valid string.
// A strict decoder rejects the whole string for one raw tab or unknown escape,
// which would leave every other escape in that string unchecked. Unknown
// escapes keep their source text, and unpaired surrogates become U+FFFD.
func decodeJSONString(body []byte) string {
	var out strings.Builder
	out.Grow(len(body))
	for i := 0; i < len(body); i++ {
		c := body[i]
		if c != '\\' || i+1 == len(body) {
			out.WriteByte(c)
			continue
		}
		i++
		switch body[i] {
		case '"', '\\', '/':
			out.WriteByte(body[i])
		case 'b':
			out.WriteByte('\b')
		case 'f':
			out.WriteByte('\f')
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		case 'u':
			r, ok := hexRune(body[i+1:])
			if !ok {
				out.WriteString(`\u`)
				continue
			}
			i += 4
			if utf16.IsSurrogate(r) {
				rest := body[i+1:]
				if bytes.HasPrefix(rest, []byte(`\u`)) {
					if low, ok := hexRune(rest[2:]); ok {
						if pair := utf16.DecodeRune(r, low); pair != utf8.RuneError {
							out.WriteRune(pair)
							i += 6
							continue
						}
					}
				}
				r = utf8.RuneError
			}
			out.WriteRune(r)
		default:
			out.WriteByte('\\')
			out.WriteByte(body[i])
		}
	}
	return out.String()
}

func hexRune(digits []byte) (rune, bool) {
	if len(digits) < 4 {
		return 0, false
	}
	var r rune
	for _, c := range digits[:4] {
		switch {
		case '0' <= c && c <= '9':
			c -= '0'
		case 'a' <= c && c <= 'f':
			c -= 'a' - 10
		case 'A' <= c && c <= 'F':
			c -= 'A' - 10
		default:
			return 0, false
		}
		r = r<<4 | rune(c)
	}
	return r, true
}

func stringEnd(token []byte) int {
	for i := 1; i < len(token); i++ {
		switch token[i] {
		case '\\':
			i++
		case '"':
			return i
		}
	}
	return -1
}

func lintPromptValue(value string, report func(string)) {
	if len(value) < len("[INST]") {
		return
	}
	text := normalizePrompt(value)
	for _, rule := range promptRules {
		if rule.pattern.MatchString(text) {
			report(rule.message)
		}
	}
}
