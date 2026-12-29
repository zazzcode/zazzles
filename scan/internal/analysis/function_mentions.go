package analysis

import (
	"crypto/sha256"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// The model is asked who can set the values of a function that the project does not call.
// A call that the scanner did not resolve can still name the function: a command that is
// started by its name (call_command('export', ...)), a job that is queued by its class, a
// handler that a configuration file names. One plain text search over the project finds
// such lines for every language. It proves nothing; it only shows the lines to the model,
// which decides whether a line starts the function and with what.

// FunctionMentionKind is the kind of the evidence of a mention.
const FunctionMentionKind = "function_mention"

// maxMentionBytes bounds the text of one line.
const maxMentionBytes = 400

// AddFunctionMentions fills the mentions of each function entry. paths are the files of the
// project in a stable order; read is called once for each, and only when there is a function
// entry. Comments are masked before the search.
//
// Searched are the name of a plain function and the class of a method as whole words, and,
// inside quoted text only, the file name of the function when no other file has it, and
// the class name without its last word (ExportCommand gives export). The name of a method
// alone is not searched: run or handle names too many other things. The rarer a name is in
// the project, the better it names this function, so the lines of the name found in the
// fewest files come first (Command names every command of Django, 'export' one). The file
// of the function and the lines that are already listed with it are left out, and so are
// files of another language; a file of no known language can name any function. Mentions
// that the entry already has stay first.
//
// A line of a test file (lang.TestFile) is never a mention, also when the entry already has
// it: a test calls the function with values of its own and could tell the model what to
// answer. Such a file still counts for the choice and the order of the names, so that a
// name does not gain or lose its place by it.
func AddFunctionMentions(entries []EntryPoint, paths []string, read func(path string) ([]byte, error)) {
	var functions []*EntryPoint
	for i := range entries {
		if entries[i].Kind == FunctionEntryKind && entries[i].Function != nil {
			functions = append(functions, &entries[i])
		}
	}
	if len(functions) == 0 {
		return
	}
	stems := map[string]int{}
	for _, p := range paths {
		stems[fileStem(p)]++
	}
	terms := make([][]mentionTerm, len(functions))
	hits := map[mentionTerm]*termHits{}
	for i, e := range functions {
		terms[i] = mentionTerms(e, stems)
		for _, t := range terms[i] {
			hits[t] = &termHits{}
		}
	}
	for _, p := range paths {
		data, err := read(p)
		if err != nil || !utf8.Valid(data) {
			continue
		}
		text, hash := string(data), fmt.Sprintf("%x", sha256.Sum256(data))
		masked := MaskComments(p, text)
		seen, test := map[mentionTerm]bool{}, lang.TestFile(p)
		start := 0
		for number := 1; start <= len(text); number++ {
			end := strings.IndexByte(text[start:], '\n')
			if end < 0 {
				end = len(text)
			} else {
				end += start
			}
			for _, t := range lineTerms(masked[start:end], hits) {
				h := hits[t]
				if !seen[t] {
					seen[t] = true
					h.files++
				}
				if !test && len(h.lines) < maxTermLines {
					h.lines = append(h.lines, mentionLine(p, hash, text, masked, start, end, number))
				}
			}
			start = end + 1
		}
	}
	for i, e := range functions {
		slices.SortStableFunc(terms[i], func(a, b mentionTerm) int { return hits[a].files - hits[b].files })
		declared := declarationStart(e)
		// Lines that the reader of the language gave come first: calls that it did not
		// resolve, the route of a class.
		var out []Evidence
		for _, line := range e.Function.Mentions {
			if len(out) < maxFunctionLines && !lang.TestFile(line.Span.File) {
				out = append(out, line)
			}
		}
		for _, t := range terms[i] {
			for _, line := range hits[t].lines {
				if len(out) < maxFunctionLines && !otherFunctionLine(e, out, line.Span) && (declared == "" || !strings.HasPrefix(line.Text, declared)) {
					out = append(out, line)
				}
			}
		}
		e.Function.Mentions = out
	}
}

// maxTermLines bounds the lines kept for one name; some of them can belong to the function.
const maxTermLines = 2 * maxFunctionLines

// mentionTerm is one name of a function: a whole word, or a word in quoted text, in lower case.
type mentionTerm struct {
	word   string
	quoted bool
}

type termHits struct {
	files int
	lines []Evidence
}

// languageGroup is the language of a file, with TypeScript as JavaScript. A name in a file of
// another language names something else (export in Python is no export of JavaScript); a
// file of no known language, such as a configuration file, can name any.
func languageGroup(file string) lang.Language {
	l, _ := lang.Detect(file)
	if l == lang.TypeScript {
		return lang.JavaScript
	}
	return l
}

// mentionTerms are the words that name the function.
func mentionTerms(e *EntryPoint, stems map[string]int) []mentionTerm {
	var whole, inQuotes []mentionTerm
	add := func(list *[]mentionTerm, term string) {
		t := mentionTerm{term, list == &inQuotes}
		if len(term) >= 3 && !strings.ContainsFunc(term, func(r rune) bool { return !wordRune(r) }) && !slices.Contains(*list, t) {
			*list = append(*list, t)
		}
	}
	if name := strings.TrimPrefix(e.Function.Name, "new "); name != noFunctionName {
		owner, member := name, ""
		for _, sep := range []string{"::", "->", "."} {
			if i := strings.LastIndex(name, sep); i >= 0 {
				owner, member = name[:i], name[i+len(sep):]
				break
			}
		}
		if member == "" {
			owner, member = "", owner
		}
		if i := strings.LastIndexAny(owner, `\.`); i >= 0 {
			owner = owner[i+1:]
		}
		if owner == "" {
			add(&whole, member)
		} else {
			add(&whole, owner)
			add(&inQuotes, strings.ToLower(withoutLastWord(owner)))
		}
	}
	if stem := fileStem(e.Location.Span.File); stems[stem] == 1 {
		add(&inQuotes, stem)
	}
	return append(whole, inQuotes...)
}

func fileStem(file string) string {
	base := path.Base(file)
	if i := strings.IndexByte(base, '.'); i > 0 {
		base = base[:i]
	}
	return strings.ToLower(base)
}

// withoutLastWord drops the last word of a name in camel or snake case, which often says
// what kind of thing it is: ExportCommand, export_task.
func withoutLastWord(name string) string {
	for i := len(name) - 1; i > 0; i-- {
		if name[i] == '_' || name[i] == '-' {
			return name[:i]
		}
		if unicode.IsUpper(rune(name[i])) && unicode.IsLower(rune(name[i-1])) {
			return name[:i]
		}
	}
	return ""
}

func wordRune(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// lineTerms finds the names in a line: a whole word anywhere, and a word in quoted text.
func lineTerms(line string, hits map[mentionTerm]*termHits) []mentionTerm {
	var out []mentionTerm
	found := func(t mentionTerm) {
		if hits[t] != nil && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	quote := byte(0)
	for i := 0; i < len(line); {
		c := line[i]
		r, size := utf8.DecodeRuneInString(line[i:])
		if !wordRune(r) {
			switch {
			case quote != 0 && c == '\\':
				i++
			case quote != 0 && c == quote:
				quote = 0
			case quote == 0 && (c == '"' || c == '\'' || c == '`'):
				quote = c
			}
			i += size
			continue
		}
		j := i
		for j < len(line) {
			r, size := utf8.DecodeRuneInString(line[j:])
			if !wordRune(r) {
				break
			}
			j += size
		}
		found(mentionTerm{line[i:j], false})
		if quote != 0 {
			found(mentionTerm{strings.ToLower(line[i:j]), true})
		}
		i = j
	}
	return out
}

// declarationStart is the start of the function's first line up to its name and the sign
// after it, such as "def run(" or "execute:". A line that starts the same way declares
// another function of the same name (a tool beside it, a copy in another folder) and is
// no mention of this one.
func declarationStart(e *EntryPoint) string {
	first, _, _ := strings.Cut(strings.TrimSpace(e.Location.Text), "\n")
	name := strings.TrimPrefix(e.Function.Name, "new ")
	if i := strings.LastIndexAny(name, ":.>"); i >= 0 {
		name = name[i+1:]
	}
	at := strings.Index(first, name)
	if name == "" || name == noFunctionName || at < 0 {
		return ""
	}
	end := at + len(name)
	for end < len(first) && first[end] == ' ' {
		end++
	}
	if end < len(first) {
		end++
	}
	return first[:end]
}

// otherFunctionLine says whether a line is no mention for this function: it stands in the
// function's own file or in a file of another language, it is already listed with the
// function, or it is in the list.
func otherFunctionLine(e *EntryPoint, list []Evidence, at Span) bool {
	language := languageGroup(at.File)
	if at.File == e.Location.Span.File || language != "" && language != languageGroup(e.Location.Span.File) {
		return true
	}
	for _, l := range [][]Evidence{e.Function.HandedOver, e.Function.ProjectCalls, list} {
		for _, item := range l {
			if item.Span.File == at.File && at.StartLine >= item.Span.StartLine && at.StartLine <= max(item.Span.StartLine, item.Span.EndLine) {
				return true
			}
		}
	}
	return false
}

// mentionLine is the evidence of one line, without its indentation and cut to
// maxMentionBytes. ModelText holds it with comments masked, when there were any.
func mentionLine(file, hash, text, masked string, start, end, line int) Evidence {
	for start < end && (text[start] == ' ' || text[start] == '\t') {
		start++
	}
	for end > start && (text[end-1] == ' ' || text[end-1] == '\t' || text[end-1] == '\r') {
		end--
	}
	if end-start > maxMentionBytes {
		end = start + maxMentionBytes
		for end > start && !utf8.RuneStart(text[end]) {
			end--
		}
	}
	e := Evidence{Kind: FunctionMentionKind, Text: text[start:end], SHA256: hash,
		Span: Span{File: file, StartLine: line, EndLine: line, StartByte: start, EndByte: end}}
	if masked[start:end] != e.Text {
		e.ModelText = masked[start:end]
	}
	return e
}

// FullNameLine is a line of a file that is no program which spells the full name of a
// definition of the project (step 06, registered functions): Name is the full name, Line
// the line, trimmed as a mention is.
type FullNameLine struct {
	Name string
	Line Span
}

// FindFullNames finds, in files of no known language (a configuration or deployment file),
// the lines that spell one of names exactly: a full name is a token of letters, digits,
// "_", ".", "\\" and ":" (Class::method), and the whole token must equal the name, so an equal word that is a
// part of another name or no full name finds nothing. A backslash written twice, as a
// quoted text of JSON or YAML has it, counts once, and a leading one is dropped. Comments
// are masked. The lines come in the order of paths and of the file.
func FindFullNames(names []string, paths []string, read func(path string) ([]byte, error)) []FullNameLine {
	if len(names) == 0 {
		return nil
	}
	wanted := make(map[string]bool, len(names))
	for _, n := range names {
		wanted[n] = true
	}
	var out []FullNameLine
	for _, p := range paths {
		if languageGroup(p) != "" {
			continue // a program: its reader reads its texts
		}
		data, err := read(p)
		if err != nil || !utf8.Valid(data) {
			continue
		}
		text := string(data)
		masked := MaskComments(p, text)
		start := 0
		for number := 1; start <= len(text); number++ {
			end := strings.IndexByte(text[start:], '\n')
			if end < 0 {
				end = len(text)
			} else {
				end += start
			}
			seen := map[string]bool{}
			for _, token := range fullNameTokens(masked[start:end]) {
				if wanted[token] && !seen[token] {
					seen[token] = true
					line := mentionLine(p, "", text, masked, start, end, number).Span
					out = append(out, FullNameLine{Name: token, Line: line})
				}
			}
			start = end + 1
		}
	}
	return out
}

// fullNameTokens splits a line into the tokens that can spell a full name.
func fullNameTokens(line string) []string {
	var out []string
	for _, field := range strings.FieldsFunc(line, func(r rune) bool { return !wordRune(r) && r != '.' && r != '\\' && r != ':' }) {
		field = strings.ReplaceAll(field, `\\`, `\`)
		field = strings.TrimLeft(field, `\:`)
		field = strings.TrimRight(field, `.\:`) // a full stop after a name ends a sentence; a colon ends a key
		if field != "" {
			out = append(out, field)
		}
	}
	return out
}
