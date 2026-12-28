package langjava

import (
	"bytes"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A javaToken is a piece of the text as the lexical rules of Java divide it. A number
// is a word here, or several.
type javaToken struct {
	kind       javaTokenKind
	start, end int
}

type javaTokenKind uint8

const (
	javaComment javaTokenKind = iota
	javaLiteral               // A string, a text block or a character.
	javaWord
	javaOperator // Also a separator.
)

// javaText is what the tokens of a file say.
type javaText struct {
	// The comments and literals of the syntax tree stand where Java has them, so code
	// is code in both. A Unicode escape is not translated, so a file with one differs.
	alike bool
	// The names that something assigns, by place.
	assigned []javaToken
}

// javaReading divides the file once.
func (s *source) javaReading() *javaText {
	if s.reading == nil {
		tokens, whole := javaTokens(s.raw)
		s.reading = &javaText{assigned: assignedNames(s.raw, tokens)}
		s.reading.alike = whole && !bytes.Contains(s.raw, []byte(`\u`)) && slices.Equal(javaMarks(tokens), s.treeMarks(s.root, nil))
	}
	return s.reading
}

// Java takes the longest operator that fits. Only those are listed that this reader
// has to tell from a shorter one.
var javaOperators = []string{">>>=", "<<=", ">>=", ">>>", "++", "--", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "==", "<=", ">=", "!=", "<<", ">>", "&&", "||", "->"}

// javaTokens reads a text by the rules of the Java Language Specification, chapter 3.
// The second result is false for a comment or literal that does not end.
func javaTokens(raw []byte) (tokens []javaToken, whole bool) {
	for i := 0; i < len(raw); {
		rest := raw[i:]
		kind, size := javaOperator, 1
		switch c := rest[0]; {
		case c == ' ' || c == '\t' || c == '\f' || c == '\n' || c == '\r':
			i++
			continue
		case bytes.HasPrefix(rest, []byte("//")):
			if kind, size = javaComment, bytes.IndexAny(rest, "\r\n"); size < 0 {
				size = len(rest)
			}
		case bytes.HasPrefix(rest, []byte("/*")):
			kind, size = javaComment, bytes.Index(rest[2:], []byte("*/"))+4
			if size < 4 {
				return tokens, false
			}
		case c == '"' || c == '\'':
			kind, size = javaLiteral, javaLiteralSize(rest)
			if size == 0 {
				return tokens, false
			}
		case javaWordByte(c):
			for kind = javaWord; size < len(rest) && javaWordByte(rest[size]); {
				size++
			}
		default:
			if at := slices.IndexFunc(javaOperators, func(o string) bool { return bytes.HasPrefix(rest, []byte(o)) }); at >= 0 {
				size = len(javaOperators[at])
			}
		}
		tokens = append(tokens, javaToken{kind, i, i + size})
		i += size
	}
	return tokens, true
}

// Every byte of a character outside ASCII counts. The grammar refuses a file in which
// such a character is no part of a name.
func javaWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// javaLiteralSize gives the length of the literal at the start of a text, or none when
// Java refuses it: a string or character does not go over the end of a line, the opening
// of a text block ends its line, and a backslash starts one of a few escapes.
func javaLiteralSize(text []byte) int {
	quote, i := text[:1], 1
	block := bytes.HasPrefix(text, []byte(`"""`))
	if block {
		quote, i = text[:3], 3
		for i < len(text) && (text[i] == ' ' || text[i] == '\t' || text[i] == '\f') {
			i++
		}
		if i == len(text) || text[i] != '\n' && text[i] != '\r' {
			return 0
		}
	}
	for i < len(text) {
		if bytes.HasPrefix(text[i:], quote) {
			return i + len(quote)
		}
		lineEnd := text[i] == '\n' || text[i] == '\r'
		if text[i] == '\\' {
			i++ // What follows does not end the literal.
			lineEnd = i < len(text) && (text[i] == '\n' || text[i] == '\r')
			if i < len(text) && !lineEnd && !bytes.ContainsRune([]byte(`bstnfr"'\01234567`), rune(text[i])) {
				return 0
			}
		}
		if lineEnd && !block {
			return 0
		}
		i++
	}
	return 0
}

// javaMarks are the tokens that hide code: comments and literals.
func javaMarks(tokens []javaToken) (marks []javaToken) {
	for _, t := range tokens {
		if t.kind == javaComment || t.kind == javaLiteral {
			marks = append(marks, t)
		}
	}
	return marks
}

// treeMarks lists the comments and literals of the syntax tree in the order of the text.
// One inside another is listed too, as Java has none.
func (s *source) treeMarks(n *sitter.Node, marks []javaToken) []javaToken {
	if n == nil {
		return marks
	}
	start, end := int(n.StartByte()), int(n.EndByte())
	switch n.Kind() {
	case "line_comment":
		// The grammar ends the line at the line feed and keeps a carriage return in front.
		if s.raw[end-1] == '\r' {
			end--
		}
		marks = append(marks, javaToken{javaComment, start, end})
	case "block_comment":
		marks = append(marks, javaToken{javaComment, start, end})
	case "string_literal", "character_literal":
		marks = append(marks, javaToken{javaLiteral, start, end})
	}
	for _, child := range parse.Children(n) {
		marks = s.treeMarks(child, marks)
	}
	return marks
}

// assignedNames finds each name with ++ or -- at a side, or in front of an assignment
// operator. Java can put only parentheses between them. What stands around that, such as
// a sign or a cast, plays no part. A field or an element can be among them.
func assignedNames(raw []byte, tokens []javaToken) (names []javaToken) {
	tokens = slices.DeleteFunc(slices.Clone(tokens), func(t javaToken) bool { return t.kind == javaComment })
	// beside gives the first token that is no parenthesis on the way.
	beside := func(i, way int, parenthesis string) string {
		for i += way; i >= 0 && i < len(tokens); i += way {
			if text := string(raw[tokens[i].start:tokens[i].end]); text != parenthesis {
				return text
			}
		}
		return ""
	}
	for i, t := range tokens {
		if t.kind != javaWord {
			continue
		}
		before, after := beside(i, -1, "("), beside(i, 1, ")")
		if before == "++" || before == "--" || after == "++" || after == "--" || javaAssigns(after) {
			names = append(names, t)
		}
	}
	return names
}

func javaAssigns(operator string) bool {
	switch operator {
	case "==", "<=", ">=", "!=":
		return false
	}
	return strings.HasSuffix(operator, "=")
}
