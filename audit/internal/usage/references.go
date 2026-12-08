package usage

import (
	"bytes"
	"regexp"
	"strings"
)

var (
	// chainPattern is an identifier or a member chain such as grunt.loadNpmTasks.
	chainPattern = regexp.MustCompile(`[A-Za-z_$][A-Za-z0-9_$]*(?:\s*\??\.\s*[A-Za-z_$][A-Za-z0-9_$]*)*`)
	// bindingPatterns are spans whose names are bindings, not values: import and export
	// lists and names, function and arrow parameter lists, and destructuring declarations.
	bindingPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?s)\b(?:import|export)\s+(?:type\s+)?\{[^}]*\}`),
		regexp.MustCompile(`\bimport\s+(?:\*\s+as\s+)?[A-Za-z_$][A-Za-z0-9_$]*`),
		regexp.MustCompile(`\bexport\s+(?:default\s+)?(?:async\s+)?(?:function\*?|class|const|let|var)\s+[A-Za-z_$][A-Za-z0-9_$]*`),
		regexp.MustCompile(`(?s)\bfunction\b\*?\s*[A-Za-z_$]*\s*\([^)]*\)`),
		regexp.MustCompile(`(?s)\([^()]*\)\s*(?::[^=]*)?=>`),
		regexp.MustCompile(`[A-Za-z_$][A-Za-z0-9_$]*\s*=>`),
		regexp.MustCompile(`(?s)\b(?:const|let|var)\s*[{\[][^=;]*=`),
		regexp.MustCompile(`\b(?:const|let|var|class|function)\s+[A-Za-z_$][A-Za-z0-9_$]*`),
	}
)

// loadReference reports a load function used as a value: require, require.resolve, or an
// identifier or member whose last name contains load or plugin, passed or stored instead of
// called (list.forEach(grunt.loadNpmTasks), names.map(require)). A call, a declaration or
// parameter, a property key being defined, an assignment target, an import or export binding
// name, a member being indexed and, in TypeScript, a capitalized type after a colon are not
// value uses.
// In a minified file only require and require.resolve count.
func loadReference(name string, lx *lexed, minified bool) bool {
	masked := lx.masked
	bound := make([]bool, len(masked)+1)
	for _, p := range bindingPatterns {
		for _, m := range p.FindAllIndex(masked, -1) {
			for i := m[0]; i < m[1]; i++ {
				bound[i] = true
			}
		}
	}
	for _, m := range methodPattern.FindAllSubmatchIndex(masked, -1) {
		if close, ok := matchParen(masked, m[1]-1); ok && declaration(masked, m[2], close, false) {
			for i := m[1]; i < close; i++ {
				bound[i] = true
			}
		}
	}
	ts := strings.Contains(extension(name), "ts")
	for _, m := range chainPattern.FindAllIndex(masked, -1) {
		chain := strings.Join(strings.Fields(strings.ReplaceAll(string(masked[m[0]:m[1]]), "?.", ".")), "")
		last := chain[strings.LastIndexByte(chain, '.')+1:]
		lower := strings.ToLower(last)
		requireLike := last == "require" || chain == "require.resolve"
		if !requireLike && (minified || !strings.Contains(lower, "load") && !strings.Contains(lower, "plugin")) || bound[m[0]] {
			continue
		}
		before := bytes.TrimRight(masked[:m[0]], " \t\r\n")
		after := bytes.TrimLeft(masked[m[1]:], " \t\r\n")
		next := byte(0)
		if len(after) > 0 {
			next = after[0]
		}
		switch {
		case next == '(' || next == '`' || next == '[' || next == '.':
			continue
		case next == ':' && (len(after) < 2 || after[1] != ':'):
			continue
		case next == '=' && (len(after) < 2 || after[1] != '=' && after[1] != '>'):
			continue
		case bytes.HasSuffix(before, []byte(".")) || bytes.HasSuffix(before, []byte("#")):
			continue
		case ts && bytes.HasSuffix(before, []byte(":")) && last[0] >= 'A' && last[0] <= 'Z':
			continue
		case hasWordSuffix(before, "new", "typeof", "instanceof", "interface", "type", "extends", "implements", "as", "get", "set", "static", "async"):
			continue
		}
		return true
	}
	return false
}

func hasWordSuffix(text []byte, words ...string) bool {
	for _, w := range words {
		if bytes.HasSuffix(text, []byte(w)) && (len(text) == len(w) || !identByte(text[len(text)-len(w)-1])) {
			return true
		}
	}
	return false
}

// methodPattern is a name followed by a parameter list, for method shorthand declarations.
var methodPattern = regexp.MustCompile(`([A-Za-z_$][A-Za-z0-9_$]*)\s*\(`)

// matchParen finds the parenthesis closing the one at open.
func matchParen(masked []byte, open int) (int, bool) {
	depth := 0
	for i := open; i < len(masked); i++ {
		switch masked[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return 0, false
}
