package parse

import "strings"

// HTMLPlacement follows the markup that a template writes and says in which
// HTML context the next field appears. It reads the tokenizer states of the
// HTML standard and nothing of a template language.
//
// A reader gives it one call for each piece of output, in order: Text for
// markup whose characters are known, Escaped for a value that cannot contain
// markup characters, and Lose for output that was not read. Between two
// pieces an engine may remove whitespace or write nothing, so pieces join
// only where that cannot change a tag or a delimiter: in text, inside a
// quoted attribute value, and in the body of a script or style element.
// Anywhere else the placement of every later field is unknown.
type HTMLPlacement struct {
	state  htmlState
	endTag bool
	name   string // tag being read
	attr   string // attribute being read, or the one whose value follows
	quote  byte

	decl    string // "" or "-" after "<!"
	comment int    // characters of the comment so far
	tail    string // its last three characters

	raw     string // script or style, while its body is read
	pending string // a part of the closing tag of raw
	recent  string // the last characters of the body, to see "<!--"
	nested  bool   // the body has "<!--": a later closing tag may not close it

	opaque      string // an element whose body is text in HTML and markup elsewhere
	opaqueEnd   string // a part of its closing tag
	opaqueClean bool   // that closing tag began in text

	lost bool
}

type htmlState uint8

const (
	htmlData htmlState = iota
	htmlTagOpen
	htmlEndTagOpen
	htmlInTagName
	htmlBeforeAttrName
	htmlAttrName
	htmlAfterAttrName
	htmlBeforeAttrValue
	htmlAttrValueQuoted
	htmlAttrValueUnquoted
	htmlAfterAttrValue
	htmlSelfClosing
	htmlMarkupDecl
	htmlComment
	htmlBogusComment
	htmlRawText
)

// Text adds markup whose characters are known.
func (p *HTMLPlacement) Text(markup string) {
	if p.lost {
		return
	}
	if !p.joins() {
		p.lost = true
		return
	}
	for i := 0; i < len(markup) && !p.lost; i++ {
		p.step(markup[i])
	}
}

// Escaped adds a value of unknown content in which the characters < > & and
// both quotes are escaped. The reader decides whether the engine does that.
func (p *HTMLPlacement) Escaped() {
	if !p.joins() {
		p.lost = true
	}
}

// Lose adds output that was not read. It can be any markup.
func (p *HTMLPlacement) Lose() { p.lost = true }

// Context returns the output context of a field at this place. ok is false
// when the placement is unknown.
func (p *HTMLPlacement) Context() (context string, ok bool) {
	if p.lost {
		return "", false
	}
	switch p.state {
	case htmlBeforeAttrName, htmlAttrName, htmlAfterAttrName, htmlAfterAttrValue, htmlSelfClosing:
		return "html_tag", true
	case htmlBeforeAttrValue, htmlAttrValueUnquoted:
		return attributeContext(p.attr, false), true
	}
	if !p.joins() {
		p.lost = true
		return "", false
	}
	switch p.state {
	case htmlRawText:
		return p.raw, true
	case htmlAttrValueQuoted:
		return attributeContext(p.attr, true), true
	}
	return "html_text", true
}

// joins reports whether another piece may follow here.
func (p *HTMLPlacement) joins() bool {
	if p.lost {
		return false
	}
	switch p.state {
	case htmlData, htmlAttrValueQuoted:
		return true
	case htmlRawText:
		return p.pending == "" && !strings.HasSuffix(p.recent, "<") && !strings.HasSuffix(p.recent, "<!") && !strings.HasSuffix(p.recent, "<!-")
	}
	return false
}

func attributeContext(name string, quoted bool) string {
	switch {
	case strings.HasPrefix(name, "on"), name == "srcdoc", name == "style":
		return "active_attribute"
	case name == "href", name == "src", name == "action", name == "formaction":
		return "url"
	case !quoted:
		return "unquoted_attribute"
	}
	return "html_attribute"
}

func (p *HTMLPlacement) step(c byte) {
	if p.opaque != "" {
		p.stepOpaque(c)
	}
	for {
		switch p.state {
		case htmlData:
			if c == '<' {
				p.state = htmlTagOpen
			}
		case htmlTagOpen:
			switch {
			case c == '!':
				p.state, p.decl = htmlMarkupDecl, ""
			case c == '/':
				p.state = htmlEndTagOpen
			case htmlLetter(c):
				p.state, p.name, p.endTag = htmlInTagName, string(htmlLower(c)), false
			case c == '?':
				p.state = htmlBogusComment
			default:
				p.state = htmlData
				continue
			}
		case htmlEndTagOpen:
			switch {
			case htmlLetter(c):
				p.state, p.name, p.endTag = htmlInTagName, string(htmlLower(c)), true
			case c == '>':
				p.state = htmlData
			default:
				p.state = htmlBogusComment
			}
		case htmlInTagName:
			switch {
			case htmlSpace(c):
				p.state = htmlBeforeAttrName
			case c == '/':
				p.state = htmlSelfClosing
			case c == '>':
				p.closeTag()
			default:
				p.name = htmlAppend(p.name, c)
			}
		case htmlBeforeAttrName, htmlAfterAttrName:
			switch {
			case htmlSpace(c):
			case c == '/':
				p.state = htmlSelfClosing
			case c == '>':
				p.closeTag()
			case c == '=' && p.state == htmlAfterAttrName:
				p.state = htmlBeforeAttrValue
			default:
				p.state, p.attr = htmlAttrName, string(htmlLower(c))
			}
		case htmlAttrName:
			switch {
			case htmlSpace(c):
				p.state = htmlAfterAttrName
			case c == '/':
				p.state = htmlSelfClosing
			case c == '=':
				p.state = htmlBeforeAttrValue
			case c == '>':
				p.closeTag()
			default:
				p.attr = htmlAppend(p.attr, c)
			}
		case htmlBeforeAttrValue:
			switch {
			case htmlSpace(c):
			case c == '"' || c == '\'':
				p.state, p.quote = htmlAttrValueQuoted, c
			case c == '>':
				p.closeTag()
			default:
				p.state = htmlAttrValueUnquoted
			}
		case htmlAttrValueQuoted:
			if c == p.quote {
				p.state = htmlAfterAttrValue
			}
		case htmlAttrValueUnquoted:
			if htmlSpace(c) {
				p.state = htmlBeforeAttrName
			} else if c == '>' {
				p.closeTag()
			}
		case htmlAfterAttrValue, htmlSelfClosing:
			if c == '>' {
				p.closeTag()
			} else if c != '/' || p.state == htmlSelfClosing {
				p.state = htmlBeforeAttrName
				continue
			} else {
				p.state = htmlSelfClosing
			}
		case htmlMarkupDecl:
			switch {
			case c == '-' && p.decl == "":
				p.decl = "-"
			case c == '-':
				p.state, p.comment, p.tail = htmlComment, 0, ""
			case c == '[' && p.decl == "":
				// A CDATA section ends at "]]>" in SVG and MathML, and at
				// the first ">" in HTML. Which one applies is not read.
				p.lost = true
			default:
				p.state = htmlBogusComment
				continue
			}
		case htmlComment:
			if c == '>' && (p.comment == 0 || p.comment == 1 && p.tail == "-" || strings.HasSuffix(p.tail, "--") || strings.HasSuffix(p.tail, "--!")) {
				p.state = htmlData
				break
			}
			p.comment++
			p.tail = lastBytes(p.tail+string(c), 3)
		case htmlBogusComment:
			if c == '>' {
				p.state = htmlData
			}
		case htmlRawText:
			p.stepRawText(c)
		}
		return
	}
}

// closeTag handles the ">" of a tag.
func (p *HTMLPlacement) closeTag() {
	name, end := p.name, p.endTag
	p.state, p.name, p.attr, p.endTag = htmlData, "", "", false
	if end {
		return
	}
	switch name {
	case "script", "style":
		p.state, p.raw, p.pending, p.recent, p.nested = htmlRawText, name, "", "", false
	case "plaintext":
		p.lost = true // it never ends in HTML
	case "title", "textarea", "xmp", "iframe", "noembed", "noframes", "noscript":
		if p.opaque == "" {
			p.opaque, p.opaqueEnd = name, ""
		}
	}
}

// stepRawText reads the body of a script or style element up to its closing
// tag. After "<!--" a script can hold a second script whose closing tag does
// not end the first, so a closing tag after it loses the placement.
func (p *HTMLPlacement) stepRawText(c byte) {
	p.recent = lastBytes(p.recent+string(c), 4)
	if p.recent == "<!--" {
		p.nested = true
	}
	if closes, part := closingTagStep(p.pending, p.raw, c); closes {
		if p.nested {
			p.lost = true
		}
		p.state, p.name, p.endTag, p.raw, p.pending = htmlBeforeAttrName, p.raw, true, "", ""
		if c == '>' {
			p.closeTag()
		} else if c == '/' {
			p.state = htmlSelfClosing
		}
	} else {
		p.pending = part
	}
}

// stepOpaque watches for the closing tag of an element such as title or
// textarea. Its body is text in HTML, and markup inside SVG and MathML. The
// body is read as markup, and both readings must agree where it ends.
func (p *HTMLPlacement) stepOpaque(c byte) {
	closes, part := closingTagStep(p.opaqueEnd, p.opaque, c)
	if closes {
		if !p.opaqueClean {
			p.lost = true
		}
		p.opaque, p.opaqueEnd = "", ""
		return
	}
	if part == "<" {
		p.opaqueClean = p.state == htmlData
	}
	p.opaqueEnd = part
}

// closingTagStep advances a match of "</name" by one character. closes is
// true at the character after the complete name that ends it.
func closingTagStep(part, name string, c byte) (closes bool, next string) {
	target := "</" + name
	if part == target {
		if htmlSpace(c) || c == '/' || c == '>' {
			return true, ""
		}
	} else if part != "" && htmlLower(c) == target[len(part)] {
		return false, target[:len(part)+1]
	}
	if c == '<' {
		return false, "<"
	}
	return false, ""
}

func htmlSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' }

func htmlLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func htmlLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

// htmlAppend keeps a name short. No name that matters is longer.
func htmlAppend(name string, c byte) string {
	if len(name) >= 32 {
		return name
	}
	return name + string(htmlLower(c))
}

func lastBytes(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}
