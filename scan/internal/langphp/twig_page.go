package langphp

import (
	"html"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// twigPage follows what a template writes. The placement walk gives the place
// of the next field. The text has the literal markup and one character for
// each field: it shows the attribute around a field, and where a raw field
// stands when the walk has no place.
type twigPage struct {
	place parse.HTMLPlacement
	text  strings.Builder
	// opened is set when a field wrote markup. evidence is then the offset of
	// the source line of the first such field.
	opened   bool
	evidence int
}

func (p *twigPage) literal(text string) {
	p.place.Text(text)
	p.text.WriteString(text)
}

// child starts a template that is written at this place. Its records show only
// its own markup, so it has a place only where the parent is in plain text
// that no field opened.
func (p *twigPage) child() *twigPage {
	place := p.place
	if context, ok := place.Context(); !ok || p.opened || context != "html_text" {
		return lostTwigPage()
	}
	return &twigPage{place: place}
}

func lostTwigPage() *twigPage {
	p := &twigPage{}
	p.place.Lose()
	return p
}

// context returns the place of a field and the markup that shows it. ok is
// false without a known place, and when the field that opened the markup is
// too far away for the bounded excerpt.
func (p *twigPage) context(source, at analysis.Evidence) (string, analysis.Evidence, bool) {
	markup := parse.RenderMarkup(source, at.Span.StartByte, at.Span.EndByte)
	context, ok := p.place.Context()
	if !ok || !p.opened || p.evidence >= markup.Span.StartByte {
		return context, markup, ok
	}
	if at.Span.StartByte-p.evidence > 1024 {
		return "", markup, false
	}
	return context, parse.TextRange(source, p.evidence, markup.Span.EndByte, markup.Kind), true
}

// twigWrite is what the reader knows about the text that an expression writes.
// Its zero value is output that was not read.
type twigWrite struct {
	text  string
	known bool // text has the exact characters
	plain bool // a string or a number, never a Twig\Markup object: autoescape escapes it
	final bool // autoescape leaves it as it is: a string in the template, raw, or an explicit escape
	clean bool // it has no markup character
	input bool // it is one request value and nothing else, so the field has a record of its own
}

const twigMarkupCharacters = `<>&"'`

// field tells the page what an output writes. strategy is the autoescape
// strategy that is in force for it: html, off, or another one.
func (p *twigPage) field(w twigWrite, strategy string, source, at analysis.Evidence) {
	p.text.WriteByte('x')
	switch {
	case w.known && (strategy == "html" || strategy == "off"):
		text := w.text
		if strategy == "html" && !w.final {
			text = html.EscapeString(text)
		}
		p.place.Text(text)
		if !p.opened && text == w.text && strings.ContainsAny(text, twigMarkupCharacters) {
			p.opened, p.evidence = true, parse.RenderMarkup(source, at.Span.StartByte, at.Span.EndByte).Span.StartByte
		}
	case w.clean, w.plain && !w.final && strategy == "html":
		p.place.Escaped()
	case w.input:
		// Each request value is assessed on its own: a raw one is reported at
		// its field, and does not move the fields after it.
		p.place.Escaped()
	default:
		p.place.Lose()
	}
}

// twigStrategy resolves the strategy "name", which goes by the file name.
func twigStrategy(autoescape, file string) string {
	if autoescape == "name" && strings.HasSuffix(file, ".html.twig") {
		return "html"
	}
	return autoescape
}

// twigPlainValue reports a value that is a string or a number: a literal or a
// value of the request or the storage, without code that was not read. That
// code can return a Twig\Markup object, and a session can store one.
func twigPlainValue(v phpValue) bool {
	return !v.unknown && len(v.gaps) == 0 && (v.constant || len(v.deps) > 0) && !slices.ContainsFunc(v.deps, func(d phpDep) bool {
		return d.protection == "unknown" || strings.HasPrefix(d.dep.StorageKey, "php-session:")
	})
}

// fromRender reports a property of a value that the render call gives. A value
// that the template made can hold the markup of a macro.
func (t *twigScope) fromRender(node *twigNode) bool {
	for node.kind == "property" || node.kind == "method" {
		node = node.args[0]
	}
	_, made := t.data[node.text]
	return node.kind == "variable" && !made
}

// twigValueWrite is what a value of the render call writes.
func twigValueWrite(v phpValue) twigWrite {
	plain := twigPlainValue(v)
	return twigWrite{plain: plain, input: plain && len(v.deps) > 0 && len(v.literals) == 0 && !v.built && !slices.ContainsFunc(v.deps, func(d phpDep) bool {
		return d.dep.Source.Kind != "input_source" || d.dep.StorageKey != "" || slices.ContainsFunc(d.dep.Transfers, func(e analysis.Evidence) bool { return e.Kind != "assignment" && e.Kind != "value_reference" })
	})}
}

// twigLiterals reads the strings that a render call writes directly in its
// array. A part without a literal key can replace any name before it.
func (f *phpFlow) twigLiterals(call *sitter.Node, index int) map[string]twigWrite {
	out := map[string]twigWrite{}
	args := phpArgs(call)
	if index >= len(args) || args[index].Kind() != "array_creation_expression" {
		return out
	}
	parts, _ := f.arrayParts(args[index])
	for _, part := range parts {
		text, ok := phpStringLiteral(f.module, part.Value)
		switch {
		case part.Spread || part.Name == "" || strings.Contains(part.Name, `\`):
			clear(out)
		case ok && !strings.Contains(text, `\`):
			out[part.Name] = twigWrite{text: text, known: true, plain: true}
		default:
			delete(out, part.Name)
		}
	}
	return out
}

// twigCombined is a value built from others: a branch, a list or a filter
// result. A part that is written without autoescaping must have no markup.
func twigCombined(parts ...twigResult) twigWrite {
	out := twigWrite{plain: true, clean: len(parts) > 0, input: len(parts) > 0}
	for _, part := range parts {
		w := part.write
		out.plain = out.plain && w.plain && (!w.final || w.clean)
		out.clean = out.clean && w.clean
		out.input = out.input && (w.input || w.clean)
	}
	return out
}

// callWrite is what a filter or a function writes. Only the operations here
// are known. r is the result that the value reader gives for the call.
func (t *twigScope) callWrite(node *twigNode, args []twigResult, r twigResult) twigWrite {
	if _, project := t.flow.twigExtensions()[node.kind+":"+node.text]; project {
		return twigWrite{plain: r.mode == "" && twigPlainValue(r.value)}
	}
	combined := twigCombined(args...)
	combined.clean, combined.input = false, false
	switch node.kind + " " + node.text {
	case "filter raw":
		if len(args) == 1 {
			w := args[0].write
			w.final = true
			return w
		}
	case "filter e", "filter escape":
		// An explicit escape also escapes a Twig\Markup object.
		if len(args) <= 2 && r.mode != "unknown" {
			w := args[0].write
			return twigWrite{text: html.EscapeString(w.text), known: w.known && r.mode == "html", plain: true, final: true, clean: true}
		}
	case "filter spaceless":
		if len(args) == 1 {
			return twigWrite{final: true, input: args[0].write.input}
		}
	case "filter date", "filter length", "filter number_format", "filter url_encode",
		"function path", "function url", "function asset", "function absolute_url", "function csrf_token", "function date":
		return twigWrite{plain: true} // always a string or a number
	case "filter upper", "filter lower", "filter capitalize", "filter title", "filter trim", "filter default",
		"filter first", "filter last", "filter join", "filter slice", "filter reverse", "filter replace", "filter striptags", "filter trans":
		return combined
	}
	return twigWrite{}
}
