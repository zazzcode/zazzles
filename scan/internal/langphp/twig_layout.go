package langphp

import (
	"html"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// twigTemplate is what a template writes, in order. The reader evaluates each
// template once and builds it. twigLayout then puts the templates of a render
// together and gives each field its place.
type twigTemplate struct {
	pieces   []*twigPiece
	blocks   map[string][]*twigPiece // the blocks that it defines
	parent   *twigTemplate
	extends  bool
	unread   bool            // its structure was not read
	assigned map[string]bool // the names that it and its parents can set
}

// twigPiece is one part of the output.
type twigPiece struct {
	kind  twigPieceKind
	text  string // literal markup, or the name of a block
	field *twigField
	// branches has the bodies of an if, or the one body of a loop.
	branches [][]*twigPiece
	template *twigTemplate                               // an included template
	after    map[parse.HTMLPlacement]parse.HTMLPlacement // the place after a loop, for a place before it
}

type twigPieceKind uint8

const (
	twigLost twigPieceKind = iota // output that was not read
	twigText
	twigOutput
	twigBlock
	twigInclude
	twigBranches
	twigLoop
)

// twigLayout walks the pieces of a render in the order of the output.
type twigLayout struct {
	place  parse.HTMLPlacement
	blocks map[string]twigBlockBody
	active map[string]bool // a block inside itself, in a template that Twig refuses
	file   *twigTemplate   // the template whose text is walked
	hidden bool            // the records of this template cannot show their place
	// opened is set when a field left markup open. evidence is then the offset
	// of the source line of the first such field.
	opened   bool
	evidence int
	read     *twigRender // what the reader found in the templates of this render
	// tag is the text of the open tag that is written for sure. twigUnsure stands
	// for a body that may write.
	tag string
}

const twigUnsure = "\x00"

type twigBlockBody struct {
	file   *twigTemplate
	pieces []*twigPiece
}

// render walks a template from its topmost parent. A block has the body that
// the template nearest to the rendered one gives it.
func (w *twigLayout) render(t *twigTemplate) {
	w.blocks, w.active = map[string]twigBlockBody{}, map[string]bool{}
	for ; t != nil && !t.unread; t = t.parent {
		for name, pieces := range t.blocks {
			if _, ok := w.blocks[name]; !ok {
				w.blocks[name] = twigBlockBody{t, pieces}
			}
		}
		if !t.extends {
			w.file = t
			w.run(t.pieces)
			return
		}
	}
	w.place.Lose()
}

func (w *twigLayout) run(pieces []*twigPiece) {
	for _, p := range pieces {
		switch p.kind {
		case twigText:
			w.text(p.text)
		case twigOutput:
			w.output(p.field)
		case twigBlock:
			w.block(p.text)
		case twigInclude:
			w.other(func(inner *twigLayout) {
				// An included template has a place only when every include was read.
				inner.hidden = inner.hidden || w.read.unread
				inner.render(p.template)
			})
		case twigBranches:
			tag := w.tag
			for _, body := range p.branches {
				start := w.place
				w.tag = tag
				w.run(body)
				if !twigReturns(start, w.place) {
					w.place.Lose()
				}
			}
			w.tag = tag + twigUnsure
		case twigLoop:
			w.loop(p)
		default:
			w.place.Lose()
		}
	}
}

// loop walks a body that runs any number of times. It must leave the place as
// it was, or start and end in plain text each time.
func (w *twigLayout) loop(p *twigPiece) {
	start, tag, body := w.place, w.tag, p.branches[0]
	defer func() { w.tag = tag + twigUnsure }()
	if end, ok := p.after[start]; ok {
		w.place = end // the fields of the body have this place already
		return
	}
	try := func(place *parse.HTMLPlacement) {
		inner := *w
		inner.place = *place
		inner.run(body)
		*place = inner.place
	}
	once := start
	if try(&once); !once.SamePlace(start) && !start.Repeats(try) {
		w.place.Lose()
	}
	w.run(body)
	p.after[start] = w.place
}

// text writes literal markup.
func (w *twigLayout) text(text string) {
	w.place.Text(text)
	if at := strings.LastIndexAny(text, "<>"); at >= 0 {
		w.tag = text[at:]
	} else if strings.HasPrefix(w.tag, "<") {
		w.tag += text
	}
}

// local reports that the text before a field fixes the scheme of its address.
func (w *twigLayout) local(f *twigField) bool {
	_, _, _, prefix, _ := parse.HTMLAttributeValue(w.tag)
	prefix, _, unsure := strings.Cut(prefix, twigUnsure)
	if !unsure {
		prefix += f.value.prefix
	}
	return twigLocalURL(prefix)
}

func (w *twigLayout) block(name string) {
	body := w.blocks[name]
	if w.active[name] {
		w.place.Lose()
		return
	}
	w.active[name] = true
	defer delete(w.active, name)
	run := func(inner *twigLayout) {
		inner.hidden = inner.hidden || w.read.reused
		inner.file = body.file
		inner.run(body.pieces)
	}
	if body.file == w.file {
		inner := *w
		run(&inner)
		w.place, w.opened, w.evidence, w.tag = inner.place, inner.opened, inner.evidence, inner.tag
		return
	}
	w.other(run)
}

// other walks text of another template. Its records show only that text, so
// they have a place only where it starts in plain text that no field opened.
// For the same reason the place after it is known only when it comes back.
func (w *twigLayout) other(run func(*twigLayout)) {
	start, inner := w.place, *w
	context, _ := inner.place.Context()
	inner.hidden = w.hidden || w.opened || context != "html_text"
	inner.place = start
	run(&inner)
	w.place, w.tag = inner.place, w.tag+twigUnsure
	if !twigReturns(start, w.place) {
		w.place.Lose()
	}
}

// twigReturns reports that output between two places changed nothing for the
// output after it: the place is the same, or both are plain text.
func twigReturns(before, after parse.HTMLPlacement) bool {
	plain := func(p parse.HTMLPlacement) bool { return p.Repeats(func(*parse.HTMLPlacement) {}) }
	return before.SamePlace(after) || plain(before) && plain(after)
}

// output gives a field its place, and then follows what it writes.
func (w *twigLayout) output(f *twigField) {
	context, markup, ok := w.context(f)
	if f.visited && f.context != context {
		f.placed, f.context = false, "" // the page has it at two different places
	} else {
		f.visited, f.placed, f.context, f.markup, f.local = true, ok, context, markup, w.local(f)
	}
	start := w.place
	switch t := f.write; {
	case t.known && (f.strategy == "html" || f.strategy == "off"):
		text := t.text
		if f.strategy == "html" && !t.final {
			text = html.EscapeString(text)
		}
		w.text(text)
		if !w.opened && !twigReturns(start, w.place) {
			w.opened, w.evidence = true, f.line().Span.StartByte
		}
	case t.clean, t.plain && !t.final && f.strategy == "html":
		w.place.Escaped()
	case t.elements && (f.strategy == "html" || f.strategy == "off") && twigReturns(w.place, parse.HTMLPlacement{}):
		// Complete elements, or none, leave plain text as it was.
	default:
		w.place.Lose()
	}
}

// context returns the place of a field and the markup that shows it. ok is
// false without a known place, and when the field that opened the markup is
// too far away for the bounded excerpt.
func (w *twigLayout) context(f *twigField) (string, analysis.Evidence, bool) {
	markup, place := f.line(), w.place
	context, ok := place.Context()
	if !ok || w.hidden || w.read.inside[f.at.Span.File] {
		return "", markup, false
	}
	if !w.opened || w.evidence >= markup.Span.StartByte {
		return context, markup, true
	}
	if f.at.Span.StartByte-w.evidence > 1024 {
		return "", markup, false
	}
	return context, parse.TextRange(f.source, w.evidence, markup.Span.EndByte, markup.Kind), true
}
