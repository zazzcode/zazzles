package analysis

import "github.com/zazzcode/zazzles/scan/internal/lang"

// MaskComments blanks the comments of a piece of source that goes to the model: a comment
// proves nothing, and it could tell the model what to answer. It reads only the text, so it
// works for every language and needs no parsed tree; the comment marks come from the
// language of the file. Every other byte and each line break keep their place. A file of
// an unknown language, such as a configuration file, has comments that start with "#".
func MaskComments(file, text string) string {
	language, known := lang.Detect(file)
	slashes := known && language != lang.Python
	hash := !known || language == lang.Python || language == lang.PHP
	backtick := language == lang.JavaScript || language == lang.TypeScript || language == lang.Go
	var out []byte
	blank := func(from, to int) {
		if out == nil {
			out = []byte(text)
		}
		for i := from; i < to; i++ {
			if out[i] != '\n' && out[i] != '\r' && out[i] != '\t' {
				out[i] = ' '
			}
		}
	}
	lineEnd := func(i int) int {
		for i < len(text) && text[i] != '\n' {
			i++
		}
		return i
	}
	quote := byte(0)
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case quote != 0:
			if c == '\\' && quote != '`' {
				i++
			} else if c == quote || c == '\n' && quote != '`' {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`' && backtick:
			quote = c
		case slashes && c == '/' && i+1 < len(text) && text[i+1] == '/':
			end := lineEnd(i)
			blank(i, end)
			i = end - 1
		case slashes && c == '/' && i+1 < len(text) && text[i+1] == '*':
			end := len(text)
			for j := i + 2; j+1 < len(text); j++ {
				if text[j] == '*' && text[j+1] == '/' {
					end = j + 2
					break
				}
			}
			blank(i, end)
			i = end - 1
		case hash && c == '#' && hashComment(text, i, known, language):
			end := lineEnd(i)
			blank(i, end)
			i = end - 1
		}
	}
	if out == nil {
		return text
	}
	return string(out)
}

// hashComment says whether "#" starts a comment here. In PHP "#[" starts an attribute, which
// is code. In a file of an unknown language "#" starts a comment only at the start of a line
// or after a space, so that a URL fragment or a color stays.
func hashComment(text string, i int, known bool, language lang.Language) bool {
	if language == lang.PHP {
		return i+1 >= len(text) || text[i+1] != '['
	}
	return known || i == 0 || text[i-1] == ' ' || text[i-1] == '\t' || text[i-1] == '\n'
}
