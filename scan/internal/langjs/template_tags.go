package langjs

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// templatePage is the text of a page and the one list of its tags. The syntax
// tree, the fields and the loop all use this list, so they cannot disagree.
type templatePage struct {
	text string
	ext  string
	tags []templateTag
	read int // the first delimiter that was not read; no markup after it is known
}

type templateTag struct {
	kind       templateTagKind
	start, end int
	from, to   int  // the expression, without the space and the markers around it
	escaped    bool // the engine escapes this output
	repeated   bool // it is in the body of a loop
}

type templateTagKind uint8

const (
	outputTag  templateTagKind = iota
	codeTag                    // EJS code: it can write
	controlTag                 // a Handlebars block: what it writes is not read
	silentTag                  // it writes nothing
)

var (
	handlebarsTag = regexp.MustCompile(`^\{\{(\{?)([^{}]+)\}\}\}?`)
	pugOutput     = regexp.MustCompile(`([!#])\{([^}]+)\}`)
	// The two comment forms of the Handlebars lexer. "{{!--" ends only at
	// "--}}", and each brace pair can have a whitespace marker.
	handlebarsComment = regexp.MustCompile(`^\{\{~?!(?:-?--~?\}\}|--[\s\S]*?--~?\}\}|-?\}\}|-?[^-][\s\S]*?\}\})`)
	// The inside of a tag in which each string is complete.
	handlebarsBody = regexp.MustCompile(`^(?:[^{}'"\[\]\\]|'[^{}'\\]*'|"[^{}"\\]*"|\[[^{}\[\]\\]*\])+$`)
	ejsLoopEnd     = regexp.MustCompile(`^\}\s*\)\s*;?$`)
)

// readTemplate reads the tags of a page from left to right. ok is false for an
// engine without a reader. After the first delimiter that does not belong to a
// known tag the text can be anything: the tags after it are still listed, but
// none counts as a comment, so no output can disappear in one.
//
// A closing delimiter without an opener is text in Handlebars, and inline
// scripts and styles often have one. EJS removes it from the output, so the
// text around it joins to something that the page does not show.
func readTemplate(text, ext string) (page templatePage, ok bool) {
	page = templatePage{text: text, ext: ext, read: len(text)}
	open := "<%"
	switch ext {
	case "ejs":
	case "hbs", "handlebars":
		open = "{{"
	case "pug", "jade":
		for _, at := range pugOutput.FindAllStringSubmatchIndex(text, -1) {
			tag := templateTag{start: at[0], end: at[1], from: at[4], to: at[5], escaped: text[at[2]] == '#'}
			page.tags = append(page.tags, tag.trimmed(text))
		}
		return page, true
	default:
		return page, false
	}
	for at := 0; ; {
		next := strings.Index(text[at:], open)
		if ext == "ejs" {
			if stray := strings.Index(text[at:], "%>"); stray >= 0 && (next < 0 || stray < next) {
				page.read = min(page.read, at+stray)
			}
		}
		if next < 0 {
			return page, true
		}
		at += next
		var tag templateTag
		var found, known bool
		if ext == "ejs" {
			if tag, found, known = ejsTagAt(text[at:]); !found {
				page.read = min(page.read, at) // no tag ends after this
				return page, true
			}
		} else {
			tag, found, known = handlebarsTagAt(text[at:], page.read == len(text) && !strings.HasSuffix(text[:at], "\\"))
		}
		if !known {
			page.read = min(page.read, at)
		}
		if !found {
			at++
			continue
		}
		tag.start, tag.end, tag.from, tag.to = at, at+tag.end, at+tag.from, at+tag.to
		page.tags = append(page.tags, tag.trimmed(text))
		at = tag.end
	}
}

// trimmed takes the space around the expression away, with one set of
// characters for both sides.
func (t templateTag) trimmed(text string) templateTag {
	inside := text[t.from:t.to]
	t.from += len(inside) - len(strings.TrimLeftFunc(inside, unicode.IsSpace))
	t.to = t.from + len(strings.TrimSpace(inside))
	return t
}

// ejsTagAt reads the EJS tag at the start of text. found is false without a
// closing delimiter; known is false when EJS does not read the tag this way.
func ejsTagAt(text string) (tag templateTag, found, known bool) {
	size := strings.Index(text[2:], "%>")
	if size < 0 {
		return tag, false, false
	}
	tag = templateTag{kind: codeTag, end: size + 4, from: 2, to: size + 2}
	known = size > 0 && text[2] != '%' && !strings.Contains(text[2:tag.to], "<%")
	if size > 0 {
		switch text[2] {
		case '#':
			if known {
				tag.kind = silentTag
			}
		case '=', '-':
			tag.kind, tag.escaped, tag.from = outputTag, text[2] == '=', 3
		}
	}
	if last := text[tag.to-1]; tag.to > tag.from && (last == '-' || last == '_') {
		tag.to--
	}
	return tag, true, known
}

// handlebarsTagAt reads the Handlebars tag at the start of text, in the same
// way. read is false after a delimiter that was not read, a backslash included.
func handlebarsTagAt(text string, read bool) (tag templateTag, found, known bool) {
	if read {
		if at := handlebarsComment.FindStringIndex(text); at != nil {
			return templateTag{kind: silentTag, end: at[1]}, true, true
		}
	}
	at := handlebarsTag.FindStringSubmatchIndex(text)
	if at == nil {
		return tag, false, false
	}
	raw := at[2] != at[3]
	tag = templateTag{end: at[1], from: at[4], to: at[5], escaped: !raw}
	known = read && raw == strings.HasSuffix(text[:at[1]], "}}}") && handlebarsBody.MatchString(text[at[4]:at[5]])
	if text[tag.from] == '~' {
		tag.from++
	}
	if tag.to > tag.from && text[tag.to-1] == '~' {
		tag.to--
	}
	switch expression := strings.TrimSpace(text[tag.from:tag.to]); {
	case strings.HasPrefix(expression, "!"):
		tag.kind, known = controlTag, false // a comment without its end
	case expression == "else", strings.HasPrefix(expression, "#"), strings.HasPrefix(expression, "/"):
		tag.kind = controlTag
	}
	return tag, true, known
}

// skeleton keeps the expressions and the code of the page at their offsets and
// blanks the rest, so that it can be parsed as a script. A carriage return ends
// a line comment in a tag and adds no line.
func (p templatePage) skeleton() []byte {
	out := []byte(p.text)
	for i, c := range out {
		if c != '\n' && c != '\r' {
			out[i] = ' '
		}
	}
	for _, tag := range p.tags {
		if tag.kind != outputTag && tag.kind != codeTag {
			continue
		}
		copy(out[tag.from:tag.to], p.text[tag.from:tag.to])
		out[tag.to] = ';'
		if tag.end-1 > tag.to {
			out[tag.end-1] = '\r'
		}
	}
	return out
}

// write gives the text between two tags to the placement walk.
func (p templatePage) write(markup *parse.HTMLPlacement, from, to int) {
	if to >= p.read {
		markup.Lose()
	} else if from < to {
		markup.Text(p.text[from:to])
	}
}

// readLoop finds a first loop over a collection whose body starts and ends in
// plain text, also when it runs again. Its two tags then write nothing, and
// each output of the body has one place. All of them must be escaped, or there
// is only one: a raw output by itself. If its value is protected, each run
// writes a protected value, and if not, its own record says so.
func (p templatePage) readLoop(m *sourceModule) {
	first := 0
	for first < len(p.tags) && p.tags[first].kind == silentTag {
		first++
	}
	last := first + 1
	for last < len(p.tags) && p.tags[last].kind != codeTag {
		last++
	}
	if last >= len(p.tags) || p.tags[first].kind != codeTag || !iteratorStart(m, p.tags[first]) || !ejsLoopEnd.MatchString(p.text[p.tags[last].from:p.tags[last].to]) {
		return
	}
	body, outputs, raw := p.tags[first+1:last], 0, 0
	for _, tag := range body {
		if tag.kind == outputTag {
			outputs++
			if !tag.escaped {
				raw++
			}
		}
	}
	var before parse.HTMLPlacement
	cursor := 0
	for _, tag := range p.tags[:first+1] {
		p.write(&before, cursor, tag.start)
		cursor = tag.end
	}
	if raw > 0 && outputs > 1 || !before.Repeats(func(markup *parse.HTMLPlacement) {
		cursor := p.tags[first].end
		for _, tag := range p.tags[first+1 : last+1] {
			p.write(markup, cursor, tag.start)
			cursor = tag.end
			if tag.kind == outputTag {
				markup.Escaped()
			}
		}
	}) {
		return
	}
	p.tags[first].kind, p.tags[last].kind = silentTag, silentTag
	for i := range body {
		body[i].repeated = true
	}
}

// iteratorStart recognizes the simple collection callback whose parameter
// templateExpression binds: a single opening statement with no computed
// receiver, extra calls, default arguments or prior code.
func iteratorStart(m *sourceModule, tag templateTag) bool {
	node := m.tree.RootNode().NamedChild(0)
	if node == nil || node.Kind() != "expression_statement" {
		return false
	}
	call := node.NamedChild(0)
	if call == nil || call.Kind() != "call_expression" || int(call.StartByte()) != tag.from {
		return false
	}
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || fn.Kind() != "member_expression" || args == nil || args.NamedChildCount() != 1 {
		return false
	}
	obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
	if obj == nil || obj.Kind() != "identifier" || prop == nil || (prop.Utf8Text(m.src) != analysispacks.JSForEach && prop.Utf8Text(m.src) != analysispacks.JSMap) {
		return false
	}
	callback := args.NamedChild(0)
	if !isFunction(callback) {
		return false
	}
	params, body := callback.ChildByFieldName("parameters"), callback.ChildByFieldName("body")
	return params != nil && params.NamedChildCount() == 1 && params.NamedChild(0).Kind() == "identifier" && body != nil && body.Kind() == "statement_block" && int(body.StartByte())+1 == tag.to
}
