package maven

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// element is an XML element with its place in the file. The bytes of its content are
// [inner:closing], and those of the whole element are [start:end].
type element struct {
	name                       string
	start, inner, closing, end int
	children                   []*element
	text                       string // its character data, trimmed
	marked                     bool   // it holds a comment or an instruction
}

// parseTree reads a file of the project into elements: one well-formed XML document whose only
// root is a project. That is all that a file must be to be read.
func parseTree(data []byte) (*element, error) {
	document, err := parseDocument(data)
	if err != nil {
		return nil, err
	}
	if root := document.children[0]; root.name != "project" {
		return nil, fmt.Errorf("its root element is <%s> and not <project>", root.name)
	}
	return document.children[0], nil
}

// parseDocument reads a POM into elements and returns the document, which holds its one root.
// Maven reads the POM of a package whatever its root is called.
func parseDocument(data []byte) (*element, error) {
	data = readableBytes(data) // the bytes that the decoder reads, with their places
	decoder := newDecoder(data)
	document := &element{}
	open := []*element{document}
	texts := [][]byte{nil} // of the open elements
	for {
		start := int(decoder.InputOffset())
		token, err := decoder.Token()
		end := int(decoder.InputOffset())
		current := open[len(open)-1]
		if errors.Is(err, io.EOF) {
			return document, oneRoot(document, texts[0])
		}
		if err != nil {
			return nil, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			child := &element{name: writtenName(data, start, t.Name.Local), start: start, inner: end}
			current.children = append(current.children, child)
			open, texts = append(open, child), append(texts, nil)
		case xml.EndElement:
			last := len(open) - 1
			current.closing, current.end, current.text = start, end, strings.TrimSpace(string(texts[last]))
			open, texts = open[:last], texts[:last]
		case xml.CharData:
			texts[len(texts)-1] = append(texts[len(texts)-1], t...)
		default:
			current.marked = true
		}
	}
}

// writtenName returns the name of an element as the file writes it at a place: with its prefix,
// when it has one. Maven's reader knows no name spaces, so <z:version> is not <version> for it,
// whatever the prefix stands for, and it passes over such an element with all that it holds.
func writtenName(data []byte, start int, local string) string {
	rest := data[min(start, len(data)):]
	if len(rest) == 0 || rest[0] != '<' {
		return local
	}
	end := bytes.IndexAny(rest, " \t\r\n/>")
	if end < 0 {
		return local
	}
	if written := string(rest[1:end]); strings.Contains(written, ":") {
		return written
	}
	return local
}

// prefixed reports whether an element is written with a prefix.
func (e *element) prefixed() bool { return strings.Contains(e.name, ":") }

// oneRoot says why a document is not one element and nothing else, or nil. A byte order mark
// before the element is no text.
func oneRoot(document *element, outside []byte) error {
	switch roots := document.children; {
	case len(roots) == 0:
		return errors.New("it holds no element")
	case len(roots) > 1:
		return fmt.Errorf("the element <%s> stands after the end of the project", roots[1].name)
	case len(bytes.TrimSpace(bytes.ReplaceAll(outside, utf8Mark, nil))) > 0:
		return errors.New("text stands outside the project")
	}
	return nil
}

// all returns the elements that this path of names leads to.
func (e *element) all(names ...string) []*element {
	found := []*element{e}
	for _, name := range names {
		var next []*element
		for _, parent := range found {
			for _, child := range parent.children {
				if child.name == name {
					next = append(next, child)
				}
			}
		}
		found = next
	}
	return found
}

// child returns the last child with a name, as the reader takes the last of two, or nil.
func (e *element) child(name string) *element {
	if found := e.all(name); len(found) > 0 {
		return found[len(found)-1]
	}
	return nil
}

func (e *element) childText(name string) string {
	if child := e.child(name); child != nil {
		return child.text
	}
	return ""
}

// textAt returns the place of the element's text without the space around it.
func (e *element) textAt(data []byte) (start, end int) {
	content := data[e.inner:e.closing]
	start = e.inner + len(content) - len(bytes.TrimLeft(content, xmlSpace))
	return start, max(start, e.inner+len(bytes.TrimRight(content, xmlSpace)))
}

const xmlSpace = " \t\r\n"

// layout is how a file is laid out: its line end, or "" when elements share a line, and one step
// of indentation.
type layout struct{ newline, step string }

func layoutOf(data []byte, project *element) layout {
	if len(project.children) == 0 {
		return layout{"\n", "  "}
	}
	first := project.children[0]
	if !bytes.Contains(data[project.inner:first.start], []byte("\n")) {
		return layout{}
	}
	l := layout{"\n", strings.TrimPrefix(indentOf(data, first), indentOf(data, project))}
	if bytes.Contains(data[project.inner:first.start], []byte("\r\n")) {
		l.newline = "\r\n"
	}
	if l.step == "" {
		l.step = "  "
	}
	return l
}

// indentOf returns the space between the start of a line and the element.
func indentOf(data []byte, e *element) string {
	line := data[bytes.LastIndexByte(data[:e.start], '\n')+1 : e.start]
	return string(line[:len(line)-len(bytes.TrimLeft(line, " \t"))])
}

// part is an element that is added: a text or children.
type part struct {
	name, text string
	children   []part
}

func (l layout) write(out *bytes.Buffer, p part, indent string) {
	out.WriteString("<" + p.name + ">")
	if p.children == nil {
		// A buffer takes every write.
		_ = xml.EscapeText(out, []byte(p.text))
	}
	for _, child := range p.children {
		out.WriteString(l.lineStart(indent + l.step))
		l.write(out, child, indent+l.step)
	}
	if p.children != nil {
		out.WriteString(l.lineStart(indent))
	}
	out.WriteString("</" + p.name + ">")
}

func (l layout) lineStart(indent string) string {
	if l.newline == "" {
		return ""
	}
	return l.newline + indent
}

// appended returns the file with a part as the last child of an element.
func (l layout) appended(data []byte, parent *element, p part) []byte {
	var out bytes.Buffer
	if len(parent.children) > 0 {
		last := parent.children[len(parent.children)-1]
		// After a comment that follows the last child, and before the space of the closing tag.
		at := last.end + len(bytes.TrimRight(data[last.end:parent.closing], xmlSpace))
		indent := indentOf(data, last)
		out.WriteString(l.lineStart(indent))
		l.write(&out, p, indent)
		return slices.Concat(data[:at], out.Bytes(), data[at:])
	}
	own := indentOf(data, parent)
	out.WriteString(l.lineStart(own + l.step))
	l.write(&out, p, own+l.step)
	if parent.closing == parent.end { // <name/>
		out.WriteString(l.lineStart(own) + "</" + parent.name + ">")
		tag := bytes.TrimRight(bytes.TrimSuffix(data[parent.start:parent.inner], []byte("/>")), xmlSpace)
		return slices.Concat(data[:parent.start], tag, []byte(">"), out.Bytes(), data[parent.end:])
	}
	at := parent.inner + len(bytes.TrimRight(data[parent.inner:parent.closing], xmlSpace))
	rest := data[at:]
	if !bytes.Contains(data[at:parent.closing], []byte("\n")) {
		out.WriteString(l.lineStart(own))
		rest = data[parent.closing:]
	}
	return slices.Concat(data[:at], out.Bytes(), rest)
}

// inserted returns the file with a part before the first child of the project that is one of
// these, or as its last child.
func (l layout) inserted(data []byte, project *element, p part, before []string) []byte {
	next := slices.IndexFunc(project.children, func(e *element) bool { return slices.Contains(before, e.name) })
	if next < 0 {
		return l.appended(data, project, p)
	}
	at, indent := project.inner, indentOf(data, project.children[next])
	if next > 0 {
		at = project.children[next-1].end
	}
	var out bytes.Buffer
	out.WriteString(l.lineStart(indent))
	l.write(&out, p, indent)
	return slices.Concat(data[:at], out.Bytes(), data[at:])
}
