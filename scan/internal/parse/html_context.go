package parse

import (
	"html"
	"regexp"
	"strings"
)

var htmlAttribute = regexp.MustCompile(`(?i)([a-z_:][a-z0-9_:.-]*)\s*=\s*(["']?)[^"']*$`)

// HTMLOutputContext classifies the HTML output context that follows prefix.
func HTMLOutputContext(prefix string) string {
	lower := strings.ToLower(prefix)
	if strings.LastIndex(lower, "<script") > strings.LastIndex(lower, "</script") && strings.LastIndex(lower, ">") > strings.LastIndex(lower, "<script") {
		return "script"
	}
	if strings.LastIndex(lower, "<style") > strings.LastIndex(lower, "</style") && strings.LastIndex(lower, ">") > strings.LastIndex(lower, "<style") {
		return "style"
	}
	open := strings.LastIndex(prefix, "<")
	if open > strings.LastIndex(prefix, ">") {
		match := htmlAttribute.FindStringSubmatch(prefix[open:])
		if len(match) == 0 {
			return "html_tag"
		}
		attribute := strings.ToLower(match[1])
		if strings.HasPrefix(attribute, "on") || attribute == "srcdoc" || attribute == "style" {
			return "active_attribute"
		}
		if attribute == "href" || attribute == "src" || attribute == "action" || attribute == "formaction" {
			return "url"
		}
		if match[2] == "" {
			return "unquoted_attribute"
		}
		return "html_attribute"
	}
	return "html_text"
}

var (
	htmlAttributeValue = regexp.MustCompile(`(?i)([a-z_:][a-z0-9_:.-]*)\s*=\s*(["']?)([^"']*)$`)
	htmlTagName        = regexp.MustCompile(`^<\s*([A-Za-z][A-Za-z0-9-]*)`)
)

// HTMLAttributeValue describes the attribute value that prefix ends inside:
// its element, attribute name, quote character and the literal text the value
// already holds. ok is false outside a tag's attribute value.
func HTMLAttributeValue(prefix string) (tag, attribute, quote, value string, ok bool) {
	open := strings.LastIndex(prefix, "<")
	if open < 0 || open < strings.LastIndex(prefix, ">") {
		return "", "", "", "", false
	}
	match := htmlAttributeValue.FindStringSubmatch(prefix[open:])
	name := htmlTagName.FindStringSubmatch(prefix[open:])
	if len(match) == 0 || len(name) == 0 {
		return "", "", "", "", false
	}
	return strings.ToLower(name[1]), strings.ToLower(match[1]), match[2], match[3], true
}

// RenderedHTML keeps the text emitted before the next field. Readers own
// template syntax, binding and escaping. A raw value of unknown content can
// change the placement of every later field. Never parse it as template code.
type RenderedHTML struct {
	text       strings.Builder
	unresolved bool
}

// Literal adds markup outside template expressions.
func (h *RenderedHTML) Literal(text string) {
	if h.unresolved {
		return
	}
	// Substituting the same literal repeatedly can amplify a short source.
	const limit = 1 << 20
	if len(text) > limit-h.text.Len() {
		h.unresolved = true
		return
	}
	h.text.WriteString(text)
}

// Field adds an output, after its filters. An escaped field cannot introduce
// markup in HTML text or close a quoted attribute. In a partial tag even
// plain letters can change which tag or attribute is being written.
func (h *RenderedHTML) Field(text string, known, escaped bool) {
	if h.unresolved {
		return
	}
	if !known {
		if escaped {
			switch HTMLOutputContext(h.text.String()) {
			case "html_text", "html_attribute", "url", "active_attribute", "script", "style":
				h.Literal("x")
				return
			}
		}
		h.unresolved = true
		return
	}
	// A raw field inside a tag can contain quoted delimiters. They must
	// not look like a tag boundary to the prefix classifier.
	if !escaped {
		prefix := h.text.String()
		inTag := strings.LastIndex(prefix, "<") > strings.LastIndex(prefix, ">")
		if inTag && strings.ContainsAny(text, "<>") || strings.ContainsAny(text, "\\\"'") {
			h.unresolved = true
			return
		}
	}
	// The context classifier is not an HTML tokenizer. In particular it
	// cannot prove that an apparent closing tag really ends an active
	// element. A field must never be the reason we assume one closed.
	if !escaped && (strings.Contains(text, "</") || strings.Contains(text, "/") && strings.HasSuffix(h.text.String(), "<")) {
		h.unresolved = true
		return
	}
	if escaped {
		text = html.EscapeString(text)
	}
	h.Literal(text)
}

// HTMLOutputContext looks for the last script and style delimiter. A
// lookalike, or an incomplete delimiter split over multiple fields, can
// change that answer. Check the assembled text before trusting placement.
var ambiguousActiveTag = regexp.MustCompile(`(?i)</?(?:script|style)(?:[^\t\n\f\r />]|$)`)

// Prefix returns the emitted prefix only when its placement is usable.
func (h *RenderedHTML) Prefix() (string, bool) {
	if h.unresolved {
		return "", false
	}
	prefix := h.text.String()
	if ambiguousActiveTag.MatchString(prefix) {
		return "", false
	}
	return prefix, true
}
