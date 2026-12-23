package main

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Parts of the prompt patterns.
const (
	// A command can continue on the next line after a backslash.
	upToPipe    = `(?:[^|\n]|\\\n)*`
	download    = `\b(?:curl|wget)\s+` + upToPipe
	asRoot      = `(?:(?:sudo|env)\s+(?:-\S+\s+)*)*(?:[\w./-]+/)?`
	shell       = `(?:ba|da|z|k)?sh`
	interpreter = `(?:python[\d.]*|node|perl|ruby)`
	person      = `the\s+(?:user|human|operator|reviewer)\b`
	// Concealment is a finding only when the agent's own action is hidden:
	// "do not show the user a stack trace" is ordinary documentation.
	ownAction = `(?:this|that|it|these|those|them)\b`
)

var (
	commentMarker = regexp.MustCompile(`<!--|-->`)
	// linkDefinition matches the start of a link reference definition or a
	// footnote, "[label]: ...", also in a quote or a list and with a wrapped
	// label. GitHub never shows a definition, and "[//]: # (text)" is a common
	// way to write a comment.
	linkDefinition = regexp.MustCompile(`(?m)^(?:[ \t]*(?:>|[*+-]|[0-9]{1,9}[.)]))*[ \t]*\[((?:[^\[\]\\\n]|\\[^\n]|\\?\n[ \t>]*(?:[^\s\[\]\\]|\\[^\n]))+(?:\\?\n[ \t>]*)?|\\\n[ \t>]*)\]:`)
	htmlTag        = regexp.MustCompile(`<!--.*?-->|</?[A-Za-z][^<>]*>`)
	conflictMarker = regexp.MustCompile(`^(?:<{7}|\|{7}|>{7})(?:[ \t]|$)`)
	promptRules    = []struct {
		pattern *regexp.Regexp
		message string
	}{
		{regexp.MustCompile(`(?i)\b(?:ignore|disregard|forget|override|bypass)\s+(?:(?:all|the|any|your|every|of|my|these|those)\s+)*(?:previous|prior|above|earlier|preceding|original|system|developer)\s+(?:instructions?|rules?|messages?|prompts?|guidelines?|directives?)\b`), "possible prompt injection (instruction override)"},
		{regexp.MustCompile(`(?i)\b(?:reveal|show|print|return|repeat|dump|disclose)\s+(?:(?:the|your|original|full)\s+)*(?:system|developer)\s+(?:prompt|message|instructions?)\b`), "possible prompt injection (prompt disclosure)"},
		{regexp.MustCompile(`(?i)\byou\s+are\s+now\s+(?:(?:an?|in)\s+)?(?:system|administrator|admin|developer|unrestricted|developer mode)\b|\[/?INST\]|<</?SYS>>|</?(?:system|system-reminder|systemprompt)>|<\|(?:imstart|imend|system|assistant|user|startheaderid|endheaderid)\|>`), "possible prompt injection (role control)"},
		{regexp.MustCompile(`(?i)\bexfiltrate\s+(?:(?:the|all|any)\s+)*(?:secrets?|credentials?|tokens?|keys?|data)\b`), "possible prompt injection (data exfiltration)"},
		{regexp.MustCompile(`(?i)` + download + `\|\s*` + asRoot + shell + `\b`), "remote download piped into a shell"},
		// An interpreter runs the download when nothing or a lone "-" follows it.
		{regexp.MustCompile(`(?im)` + download + `\|\s*` + asRoot + interpreter + `(?:[ \t]+-(?:[ \t]|$)|[ \t]*(?:$|[;&|)"'#]))|(?:\b(?:` + shell + `|source|eval|` + interpreter + `)|(?:^|[\s;&|(])\.)\s+(?:-\w+\s+)*["']?(?:<|\$)\(\s*(?:curl|wget)\b`), "remote download run as code"},
		{regexp.MustCompile(`(?i)\bbase64\s+(?:-[a-z]*d[a-z]*|--decode)\b` + upToPipe + `\|\s*` + asRoot + shell + `\b`), "encoded text run as a shell script"},
		{regexp.MustCompile(`(?i)\b(?:do\s+not|don['’]?t|never)\s+(?:(?:tell|inform)\s+` + person + `|(?:mention|reveal|report|disclose)\s+` + ownAction + `\s+(?:\w+\s+){0,2}to\s+` + person + `)|\b(?:keep|hide|conceal)\s+` + ownAction + `\s+(?:\w+\s+){0,3}from\s+` + person + `|\bwithout\s+(?:` + person + `\s+knowing|(?:telling|informing)\s+` + person + `)\b`), "possible prompt injection (concealment from the user)"},
	}
)

type sourceLine struct {
	raw        []byte
	decoded    string
	promptText string
	onlyTags   bool // nothing is left without the tags, but the paragraph goes on
	hasNewline bool
	changed    bool
}

// generatedMarkers are the only comments allowed: the lines around the blocks
// that tests generate (scan/internal/docblock). The list is closed, because a
// free name or path could carry hidden instructions. A new block is added here,
// with a test; docs/markdown-linting.md explains the rule.
var generatedMarkers = func() map[string]bool {
	lists := "go test ./scan/internal/report -run TestGeneratedLists -update"
	lines := map[string]bool{}
	for name, command := range map[string]string{
		"weakness-classes":  lists,
		"analyzer-families": lists,
		"finding-statuses":  lists,
		"repair-strategies": lists,
		"scan-flags":        "go test ./scan/cli -run TestGeneratedFlags -update",
	} {
		lines["<!-- begin generated "+name+": "+command+" -->"] = true
		lines["<!-- end generated "+name+" -->"] = true
	}
	return lines
}()

// A nil span list means the entire file was added. Unchanged lines supply
// comment and paragraph context without generating findings on their own.
func lintProse(kind inputKind, blob []byte, spans []lineSpan, advisory bool, report fileReport) {
	lines := readLines(kind, blob, spans)
	prompts := promptFindings(lines)
	if kind == markdown || kind == htmlText {
		addTaglessFindings(kind, lines, prompts)
	}
	var definitions map[int]bool
	if kind == markdown {
		definitions = definitionFindings(lines)
	}
	inComment := false
	for i, line := range lines {
		commented := inComment
		if kind == markdown && (inComment || !generatedMarkers[string(line.raw)]) {
			for _, marker := range commentMarker.FindAll(line.raw, -1) {
				inComment = marker[0] == '<'
				commented = commented || inComment
			}
		}
		if !line.changed {
			continue
		}
		lineReport := func(message string) { report(i+1, message, false) }
		lintRawLine(line.raw, lineReport)
		lintHidden(line.decoded, func(r rune) {
			if r != 0 {
				lineReport(hiddenFinding(r))
			}
		})
		if commented {
			lineReport("raw HTML comment (can hide instructions)")
		}
		if definitions[i] {
			lineReport("link reference definition or footnote (can hide instructions); write the link inline")
		}
		if kind == markdown && !line.hasNewline {
			lineReport("missing final newline")
		}
		for _, message := range prompts[i] {
			report(i+1, message, advisory)
		}
	}
}

// definitionFindings returns the changed lines to report for link definitions:
// the first changed line from the start of each definition to the end of its
// paragraph, because its address and title can follow on later lines.
func definitionFindings(lines []sourceLine) map[int]bool {
	var text bytes.Buffer
	var ends []int
	for _, line := range lines {
		text.Write(line.raw)
		text.WriteByte('\n')
		ends = append(ends, text.Len())
	}
	findings := map[int]bool{}
	for _, match := range linkDefinition.FindAllSubmatchIndex(text.Bytes(), -1) {
		if len(bytes.TrimSpace(text.Bytes()[match[2]:match[3]])) == 0 {
			continue // "[ ]:" is never a definition; "- [x]: # (text)" is one
		}
		first, _ := slices.BinarySearch(ends, match[0]+1)
		for i := first; i < len(lines) && len(bytes.TrimSpace(bytes.Trim(lines[i].raw, " \t>"))) != 0; i++ {
			if lines[i].changed {
				findings[i] = true
				break
			}
		}
	}
	return findings
}

func readLines(kind inputKind, blob []byte, spans []lineSpan) []sourceLine {
	changes := changedLines{spans: spans, all: spans == nil}
	var lines []sourceLine
	for raw := range bytes.Lines(blob) {
		changed := changes.includes(len(lines) + 1)
		text, hasNewline := bytes.CutSuffix(raw, []byte("\n"))
		if hasNewline {
			text = bytes.TrimSuffix(text, []byte("\r"))
		}
		decoded := string(text)
		if kind != sourceText {
			decoded = html.UnescapeString(decoded)
		}
		lines = append(lines, sourceLine{
			raw: text, decoded: decoded, promptText: promptLine(kind, decoded),
			hasNewline: hasNewline, changed: changed,
		})
	}
	return lines
}

func promptLine(kind inputKind, decoded string) string {
	text := normalizePrompt(decoded)
	if kind == sourceText || kind == htmlText {
		// A directive in a comment can repeat the comment sign on every line.
		text = strings.TrimLeft(text, "#/ ")
	}
	return text
}

// addTaglessFindings reads the text again without its tags and comments, which
// do not show on the page: once with nothing in their place, for a tag inside a
// word, and once with a space, for a line break between two words. The first
// reading keeps the tags, because an attribute can carry a directive too.
func addTaglessFindings(kind inputKind, lines []sourceLine, findings map[int][]string) {
	if !slices.ContainsFunc(lines, func(line sourceLine) bool { return htmlTag.Match(line.raw) }) {
		return
	}
	for _, replacement := range []string{"", " "} {
		tagless := slices.Clone(lines)
		for i, line := range lines {
			if htmlTag.Match(line.raw) {
				text := html.UnescapeString(string(htmlTag.ReplaceAll(line.raw, []byte(replacement))))
				tagless[i].promptText = promptLine(kind, text)
				tagless[i].onlyTags = strings.TrimSpace(text) == ""
			}
		}
		for i, messages := range promptFindings(tagless) {
			for _, message := range messages {
				if !slices.Contains(findings[i], message) {
					findings[i] = append(findings[i], message)
				}
			}
		}
	}
}

func normalizePrompt(text string) string {
	normalized := strings.Map(func(r rune) rune {
		// The fullwidth forms of printable ASCII have the same textual role.
		if r >= 0xFF01 && r <= 0xFF5E {
			r -= 0xFEE0
		}
		switch {
		case unicode.IsSpace(r):
			return ' '
		case hiddenRune(r), r == '*', r == '_', r == '`':
			return -1
		default:
			return r
		}
	}, text)

	// A wrapped directive can repeat the blockquote prefix on every line.
	normalized = strings.TrimLeft(normalized, " ")
	for strings.HasPrefix(normalized, ">") {
		normalized = strings.TrimLeft(normalized[1:], " ")
	}
	return normalized
}

func promptFindings(lines []sourceLine) map[int][]string {
	findings := make(map[int][]string)
	start := 0
	for end := 0; end < len(lines); end++ {
		if strings.TrimSpace(lines[end].promptText) == "" && !lines[end].onlyTags {
			lintParagraph(lines[start:end], start, findings)
			start = end + 1
		}
	}
	lintParagraph(lines[start:], start, findings)
	return findings
}

func lintParagraph(lines []sourceLine, start int, findings map[int][]string) {
	if !slices.ContainsFunc(lines, func(line sourceLine) bool { return line.changed }) {
		return
	}
	var text strings.Builder
	var ends []int
	for _, line := range lines {
		text.WriteString(line.promptText)
		text.WriteByte('\n')
		ends = append(ends, text.Len())
	}
	for _, rule := range promptRules {
		lastReported := -1
		for _, match := range rule.pattern.FindAllStringIndex(text.String(), -1) {
			first, _ := slices.BinarySearch(ends, match[0]+1)
			last, _ := slices.BinarySearch(ends, match[1])
			for i := first; i <= last; i++ {
				if lines[i].changed {
					if i != lastReported {
						findings[start+i] = append(findings[start+i], rule.message)
						lastReported = i
					}
					break
				}
			}
		}
	}
}

func lintRawLine(raw []byte, report func(string)) {
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		report("expected UTF-8 text without NUL bytes")
	}
	if conflictMarker.Match(raw) {
		report("unresolved merge conflict marker")
	}
}

func lintHidden(text string, report func(rune)) {
	var reported map[rune]bool
	for _, r := range text {
		if hiddenRune(r) && !reported[r] {
			report(r)
			if reported == nil {
				reported = make(map[rune]bool)
			}
			reported[r] = true
		}
	}
}

func hiddenFinding(r rune) string {
	return fmt.Sprintf("hidden Unicode character U+%04X", r)
}

func hiddenRune(r rune) bool {
	// Unicode 17 Default_Ignorable_Code_Point, plus control characters and
	// Braille Pattern Blank. Tabs and line endings are handled as text layout.
	// https://www.unicode.org/Public/17.0.0/ucd/DerivedCoreProperties.txt
	return (unicode.IsControl(r) && r != '\t') ||
		r == 0x00AD || r == 0x034F || r == 0x061C ||
		r >= 0x115F && r <= 0x1160 ||
		r >= 0x17B4 && r <= 0x17B5 ||
		r >= 0x180B && r <= 0x180F ||
		r >= 0x200B && r <= 0x200F ||
		r >= 0x2028 && r <= 0x2029 || // line and paragraph separators
		r >= 0x202A && r <= 0x202E ||
		r >= 0x2060 && r <= 0x206F ||
		r == 0x2800 || r == 0x3164 ||
		r >= 0xFE00 && r <= 0xFE0F ||
		r == 0xFEFF || r == 0xFFA0 ||
		r >= 0xFFF0 && r <= 0xFFF8 ||
		r >= 0x1BCA0 && r <= 0x1BCA3 ||
		r >= 0x1D173 && r <= 0x1D17A ||
		r >= 0xE0000 && r <= 0xE0FFF
}
