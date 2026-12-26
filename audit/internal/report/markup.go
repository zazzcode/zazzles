package report

import (
	"crypto/sha256"
	"fmt"
	"html/template"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
)

// markup builds escaped HTML from plain text and code fragments.
type markup struct{ b strings.Builder }

// escapeText is html/template's own text escaper.
func escapeText(s string) string { return template.HTMLEscapeString(s) }

func (m *markup) text(s string) *markup {
	m.b.WriteString(escapeText(s))
	return m
}

func (m *markup) code(s string) *markup {
	m.b.WriteString("<code>" + escapeText(s) + "</code>")
	return m
}

func (m *markup) html() template.HTML { return template.HTML(m.b.String()) }

// inline converts a line of digest Markdown to HTML: code spans become code elements, bold
// marks strong elements, and escaped pipes plain pipes; everything else is escaped text. The
// digest writes no backtick inside a code span, so splitting at backticks is exact.
func inline(s string) template.HTML {
	s = strings.ReplaceAll(s, `\|`, "|")
	var b strings.Builder
	for i, part := range strings.Split(s, "`") {
		if i%2 == 1 {
			b.WriteString("<code>" + escapeText(part) + "</code>")
			continue
		}
		for j, piece := range strings.Split(part, "**") {
			if j%2 == 1 {
				b.WriteString("<strong>" + escapeText(piece) + "</strong>")
			} else {
				b.WriteString(escapeText(piece))
			}
		}
	}
	return template.HTML(b.String())
}

// outcome is inline for an outcome paragraph, with links to the places on this page that it points to.
func outcome(s string) template.HTML {
	const packages = "Affected packages"
	s = strings.ReplaceAll(s, digest.FindingsPlace, packages+" and `findings.json`")
	return template.HTML(strings.NewReplacer(digest.LimitsPlace, `<a href="#limits">`+digest.LimitsPlace+`</a>`,
		packages, `<a href="#packages">`+packages+`</a>`).Replace(string(inline(s))))
}

// plain is a line of digest Markdown without its marks, for data attributes.
func plain(s string) string {
	return strings.NewReplacer("`", "", "**", "", `\|`, "|").Replace(s)
}

// tableCells splits a Markdown table row at its unescaped pipes.
func tableCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(strings.TrimSuffix(line, "|"), "|")
	var cells []string
	var cell strings.Builder
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line) && line[i+1] == '|':
			cell.WriteString(`\|`)
			i++
		case line[i] == '|':
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
		default:
			cell.WriteByte(line[i])
		}
	}
	return append(cells, strings.TrimSpace(cell.String()))
}

// tableRows returns the body rows of the first Markdown table in a section.
func tableRows(section string) [][]string {
	var rows [][]string
	header := 0
	for _, line := range strings.Split(section, "\n") {
		if !strings.HasPrefix(line, "| ") {
			if header > 0 {
				break
			}
			continue
		}
		header++
		if header <= 2 {
			continue
		}
		rows = append(rows, tableCells(line))
	}
	return rows
}

// anchor makes an element ID from an arbitrary key: letters, digits, '.' and '-' are kept and
// every other byte is written as '_' and two hex digits, so distinct keys never collide and a
// fragment link never looks like a URL scheme. A key longer than 64 bytes keeps its first 64
// and a digest of the whole.
func anchor(prefix, key string) string {
	const hex = "0123456789abcdef"
	var b strings.Builder
	b.WriteString(prefix)
	suffix := ""
	if len(key) > 64 {
		sum := sha256.Sum256([]byte(key))
		suffix, key = fmt.Sprintf("-%x", sum[:6]), key[:64]
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '.', c == '-':
			b.WriteByte(c)
		default:
			b.WriteByte('_')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String() + suffix
}

// shortAnchor makes a short element ID from a key: the prefix and ten hex digits of the key's
// SHA-256, for the first screen's many row links.
func shortAnchor(prefix, key string) string {
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%s%x", prefix, sum[:5])
}

// listCap is the most rows a list or table shows outside a collapsed element.
const listCap = 30

// capped is a list cut at listCap: the rows shown and the collapsed remainder.
type capped[T any] struct {
	Shown, Rest []T
}

func capList[T any](items []T) capped[T] {
	if len(items) <= listCap {
		return capped[T]{Shown: items}
	}
	return capped[T]{Shown: items[:listCap], Rest: items[listCap:]}
}
