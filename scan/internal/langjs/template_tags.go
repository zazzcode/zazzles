package langjs

import (
	"regexp"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// templatePage is the text of an EJS or Handlebars page after its tags were
// read from left to right. visible has the length of the page, so offsets are
// the same in both. In it, NUL bytes stand for each tag that writes nothing.
type templatePage struct {
	visible string
	read    int      // here is the first delimiter that was not read, or code that can write
	code    [][2]int // the EJS tags with code before that
}

var (
	// The two comment forms of the Handlebars lexer. "{{!--" ends only at
	// "--}}", and each brace pair can have a whitespace marker.
	handlebarsComment = regexp.MustCompile(`^\{\{~?!(?:-?--~?\}\}|--[\s\S]*?--~?\}\}|-?\}\}|-?[^-][\s\S]*?\}\})`)
	// An output or block tag in which each string is complete.
	handlebarsTag = func() *regexp.Regexp {
		body := `(?:[^{}'"\[\]\\]|'[^{}'\\]*'|"[^{}"\\]*"|\[[^{}\[\]\\]*\])+`
		return regexp.MustCompile(`^(?:\{\{\{` + body + `\}\}\}|\{\{` + body + `\}\})`)
	}()
	handlebarsNote = regexp.MustCompile(`^\{\{~?!`)
	ejsLoopEnd     = regexp.MustCompile(`^<%\s*\}\s*\)\s*;?\s*[-_]?%>$`)
)

type templateTagKind uint8

const (
	unreadTag templateTagKind = iota
	outputTag                 // also a Handlebars block
	commentTag
	codeTag
)

// readTemplate reads the tags of a page. It stops at the first delimiter that
// does not belong to a tag it knows: what follows can be text, a comment or a
// tag, so nothing after it is taken for a comment.
//
// A closing delimiter without an opener is text in Handlebars, and inline
// scripts and styles often have one. EJS removes it from the output, so the
// text around it joins to something that the page does not show.
func readTemplate(text, ext string) templatePage {
	page := templatePage{visible: text, read: len(text)}
	open, tagAt := "<%", ejsTagAt
	switch ext {
	case "ejs":
	case "hbs", "handlebars":
		open, tagAt = "{{", handlebarsTagAt
	default:
		return page
	}
	visible := []byte(text)
	for at := 0; ; {
		next := strings.Index(text[at:], open)
		if stray := strings.Index(text[at:], "%>"); ext == "ejs" && stray >= 0 && (next < 0 || stray < next) {
			page.read = at + stray
			break
		}
		if next < 0 {
			break
		}
		at += next
		kind, size := tagAt(text[at:])
		if kind == unreadTag || ext != "ejs" && at > 0 && text[at-1] == '\\' {
			page.read = at
			break
		}
		switch kind {
		case commentTag:
			clear(visible[at : at+size])
		case codeTag:
			page.code = append(page.code, [2]int{at, at + size})
		}
		at += size
	}
	page.visible = string(visible)
	return page
}

func ejsTagAt(text string) (templateTagKind, int) {
	size := strings.Index(text[2:], "%>")
	if size <= 0 || text[2] == '%' || strings.Contains(text[2:2+size], "<%") {
		return unreadTag, 0
	}
	switch text[2] {
	case '#':
		return commentTag, size + 4
	case '=', '-':
		return outputTag, size + 4
	}
	return codeTag, size + 4
}

func handlebarsTagAt(text string) (templateTagKind, int) {
	if handlebarsNote.MatchString(text) {
		if at := handlebarsComment.FindStringIndex(text); at != nil {
			return commentTag, at[1]
		}
		return unreadTag, 0
	}
	if at := handlebarsTag.FindStringIndex(text); at != nil {
		return outputTag, at[1]
	}
	return unreadTag, 0
}

// templateControl reports a tag that is no output of a value: a block, or a
// Handlebars comment in a part of the page that was not read.
func templateControl(expression, ext string) bool {
	return expression == "else" || strings.HasPrefix(expression, "#") || strings.HasPrefix(expression, "/") ||
		(ext == "hbs" || ext == "handlebars") && strings.HasPrefix(strings.TrimLeft(expression, "~ \t\r\n"), "!")
}

// write gives the page between two output tags to the placement walk, each run
// of markup as its own piece.
func (p templatePage) write(markup *parse.HTMLPlacement, from, to int) {
	if to >= p.read {
		markup.Lose()
		return
	}
	for _, piece := range strings.FieldsFunc(p.visible[from:to], func(r rune) bool { return r == 0 }) {
		markup.Text(piece)
	}
}

// templateField is one output tag.
type templateField struct {
	start, end       int
	mode, expression string
	node             *sitter.Node // nil when the expression is not in the syntax tree
}

func fieldAt(m *sourceModule, match []int) templateField {
	raw := string(m.src[match[4]:match[5]])
	field := templateField{start: match[0], end: match[1], mode: string(m.src[match[2]:match[3]]), expression: strings.TrimSpace(raw)}
	start := match[4] + len(raw) - len(strings.TrimLeft(raw, " \t\r\n"))
	field.node = parse.NodeAt(m.tree.RootNode(), start, start+len(field.expression))
	return field
}

// placeCode ends the part of an EJS page that was read at its first code,
// because code can write. The one exception is a first loop over a collection
// whose body starts and ends in plain text, also when it runs again. Its two
// tags write nothing, and each field of the body has one place. A raw output
// is allowed only by itself: when its value is protected, each run writes a
// protected value, and when it is not, its own record says so.
func placeCode(m *sourceModule, page templatePage) templatePage {
	if len(page.code) > 1 && iteratorStart(m, page.code[0]) && ejsLoopEnd.Match(m.src[page.code[1][0]:page.code[1][1]]) {
		start, end := page.code[0], page.code[1]
		fields := ejsOutput.FindAllStringSubmatchIndex(page.visible[:end[0]], -1)
		var markup parse.HTMLPlacement
		page.write(&markup, 0, start[0])
		if markup.Repeats(func(body *parse.HTMLPlacement) {
			cursor := start[1]
			for _, match := range fields {
				page.write(body, cursor, match[0])
				cursor = match[1]
				if m.src[match[2]] == '=' || len(fields) == 1 {
					body.Escaped()
				} else {
					body.Lose()
				}
			}
			page.write(body, cursor, end[0])
		}) {
			visible := []byte(page.visible)
			clear(visible[start[0]:start[1]])
			clear(visible[end[0]:end[1]])
			page.visible, page.code = string(visible), page.code[2:]
		}
	}
	if len(page.code) > 0 {
		page.read = min(page.read, page.code[0][0])
	}
	return page
}

// iteratorStart recognizes the simple collection callback whose parameter
// templateExpression binds: a single opening statement with no computed
// receiver, extra calls, default arguments or prior code.
func iteratorStart(m *sourceModule, tag [2]int) bool {
	start := tag[0] + len("<%")
	end := start + len(strings.TrimRight(string(m.src[start:tag[1]-len("%>")]), " \r\t\n-_"))
	node := m.tree.RootNode().NamedChild(0)
	if node == nil || node.Kind() != "expression_statement" {
		return false
	}
	call := node.NamedChild(0)
	if call == nil || call.Kind() != "call_expression" || int(call.StartByte()) < start {
		return false
	}
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || fn.Kind() != "member_expression" || args == nil || args.NamedChildCount() != 1 {
		return false
	}
	obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
	if obj == nil || obj.Kind() != "identifier" || prop == nil || (prop.Utf8Text(m.src) != "forEach" && prop.Utf8Text(m.src) != "map") {
		return false
	}
	callback := args.NamedChild(0)
	if !isFunction(callback) {
		return false
	}
	params, body := callback.ChildByFieldName("parameters"), callback.ChildByFieldName("body")
	return params != nil && params.NamedChildCount() == 1 && params.NamedChild(0).Kind() == "identifier" && body != nil && body.Kind() == "statement_block" && int(body.StartByte())+1 == end
}
