package main

import (
	"bytes"
	"encoding/json"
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
			var decoded string
			if json.Unmarshal(token, &decoded) == nil {
				value = decoded
				// Newline and carriage return are ordinary layout in decoded text.
				lintHidden(value, func(r rune) {
					if r != '\n' && r != '\r' {
						// Version-query fixtures can preserve terminal bell and escape.
						once(hiddenFinding(r), role == testFixture && (r == '\a' || r == '\x1b'))
					}
				})
			}
		}
		lintPromptValue(value, prompt)
		raw = raw[end+1:]
	}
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
