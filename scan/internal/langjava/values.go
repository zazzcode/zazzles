package langjava

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Past a limit a value keeps what it held first and says so.
const (
	maxValueInputs = 32
	maxValueSteps  = 32
	maxValueGaps   = 16
	maxValueTexts  = 4
	maxTextPieces  = 64
	maxTextBytes   = parse.SQLTextPlacementMaxBytes
)

// A value is what an expression can hold: request inputs, the string as far as
// it was read, and the gaps of code on the way that was not read. A value never
// changes after it was made, so names and branches can share it.
type value struct {
	inputs []heldInput
	// The request object itself. Only a read from it gives an input.
	request bool
	// The different strings that the branches give. None means that nothing
	// of the string is known.
	texts []heldText
	gaps  []analysis.Gap
	// What a name holds on every run. An expression that reads the name gives a
	// value without it. Only an argument has one on its way to a parameter.
	fixed fixed
}

// One way in which an input arrives is enough evidence. A stored value holds an
// input once, so the number of branches does not multiply it.
type heldInput struct {
	source *analysis.Evidence
	steps  *step
	// The name or request that was read in the expression being evaluated. It keeps two
	// occurrences in one argument apart. A step removes it.
	at *sitter.Node
}

type step struct {
	before *step
	count  int
	at     analysis.Evidence
}

type heldText struct {
	pieces []parse.SQLTextPiece
	// A part has neither a literal nor an input that explains it.
	open bool
	// Literal text is missing, so the quotes around a hole are not known.
	partial bool
}

func (h heldInput) transfers() []analysis.Evidence {
	if h.steps == nil {
		return nil
	}
	out := make([]analysis.Evidence, h.steps.count)
	for s := h.steps; s != nil; s = s.before {
		out[s.count-1] = s.at
	}
	return out
}

// A literal that is no text, such as a number, leaves a hole that hides nothing.
func plainValue() value {
	return value{texts: []heldText{{pieces: []parse.SQLTextPiece{{Hole: true}}}}}
}

func (v value) alternatives() []heldText {
	if len(v.texts) > 0 {
		return v.texts
	}
	return []heldText{{pieces: []parse.SQLTextPiece{{Hole: true}}, open: len(v.inputs) == 0}}
}

// read reports that nothing is behind the value but text of the source.
func (v value) read() bool {
	return len(v.inputs) == 0 && len(v.gaps) == 0 && !slices.ContainsFunc(v.alternatives(), func(t heldText) bool { return t.open || t.partial })
}

// holds reports an input or a string of which something is known.
func (v value) holds() bool {
	return len(v.inputs) > 0 || slices.ContainsFunc(v.texts, func(t heldText) bool {
		return t.partial || slices.ContainsFunc(t.pieces, func(p parse.SQLTextPiece) bool { return !p.Hole })
	})
}

func (v *value) addGap(gaps ...analysis.Gap) {
	for _, g := range gaps {
		if len(v.gaps) < maxValueGaps && !slices.Contains(v.gaps, g) {
			v.gaps = append(slices.Clip(v.gaps), g)
		}
	}
}

// union holds the inputs and gaps of its parts and nothing of their text. It is not
// the request object: when a part was, the gap says that something of the request can
// be in the result. Every expression that does not keep the object comes here.
func (w *valueWalk) union(at *sitter.Node, parts ...value) value {
	out := w.combine(at, parts...)
	if slices.ContainsFunc(parts, func(p value) bool { return p.request }) {
		out.addGap(w.gap("java_call_unread", at, "The request object goes into code that is not read. The result can hold a value of the request."))
	}
	return out
}

func (w *valueWalk) combine(at *sitter.Node, parts ...value) value {
	var out value
	for _, p := range parts {
		w.spend(len(p.inputs))
		out.addGap(p.gaps...)
		for _, in := range p.inputs {
			if slices.ContainsFunc(out.inputs, func(o heldInput) bool { return o.source == in.source && samePlace(o.at, in.at) }) {
				continue
			}
			if len(out.inputs) == maxValueInputs {
				w.limit(&out, at, "Java value exceeds the input limit.")
				break
			}
			out.inputs = append(out.inputs, in)
		}
	}
	return out
}

// Two walks of one expression make their own nodes for it.
func samePlace(a, b *sitter.Node) bool {
	return a == b || a != nil && b != nil && a.StartByte() == b.StartByte()
}

// One gap says it. What follows with the same value repeats nothing.
func (w *valueWalk) limit(v *value, at *sitter.Node, detail string) {
	if !slices.ContainsFunc(v.gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" }) {
		// In front, so that the bound on gaps does not drop it.
		v.gaps = append([]analysis.Gap{w.gap("work_limit", at, detail)}, v.gaps[:min(len(v.gaps), maxValueGaps-1)]...)
	}
}

// join is one of its parts, and which one is not known. It stays the
// request object when no other part holds an input or text, as null does not.
func (w *valueWalk) join(at *sitter.Node, parts ...value) value {
	request := slices.ContainsFunc(parts, func(p value) bool { return p.request }) &&
		!slices.ContainsFunc(parts, func(p value) bool { return !p.request && p.holds() })
	combine := w.union
	if request {
		combine = w.combine
	}
	out := combine(at, parts...)
	out.request = request
	for _, p := range parts {
		for _, t := range p.alternatives() {
			out.addText(t)
		}
	}
	return out
}

func (v *value) addText(t heldText) {
	same := func(o heldText) bool {
		return o.open == t.open && o.partial == t.partial && slices.Equal(o.pieces, t.pieces)
	}
	switch {
	case slices.ContainsFunc(v.texts, same):
	case len(v.texts) == maxValueTexts:
		v.texts[maxValueTexts-1].partial = true
	default:
		v.texts = append(v.texts, t)
	}
}

// concat is the string of a followed by that of b.
func (w *valueWalk) concat(at *sitter.Node, a, b value) value {
	out := w.union(at, a, b)
	for _, left := range a.alternatives() {
		for _, right := range b.alternatives() {
			t := heldText{open: left.open || right.open, partial: left.partial || right.partial}
			size := 0
			for _, p := range slices.Concat(left.pieces, right.pieces) {
				last := len(t.pieces) - 1
				size += len(p.Text)
				if size > maxTextBytes || last+1 == maxTextPieces {
					t.partial = true
					break
				}
				if !p.Hole && last >= 0 && !t.pieces[last].Hole {
					t.pieces[last].Text += p.Text
				} else {
					t.pieces = append(t.pieces, p)
				}
			}
			w.spend(size / 64)
			out.addText(t)
		}
	}
	return out
}

// step records the code that carried the inputs of a value.
func (w *valueWalk) step(v value, kind string, at *sitter.Node) value {
	if len(v.inputs) == 0 {
		return v
	}
	carried := w.src.evidence(kind, at)
	inputs := make([]heldInput, 0, len(v.inputs))
	for _, in := range v.inputs {
		if slices.ContainsFunc(inputs, func(o heldInput) bool { return o.source == in.source }) {
			continue
		}
		count := 1
		if in.steps != nil {
			count += in.steps.count
		}
		if count > maxValueSteps {
			w.limit(&v, at, "Java value exceeds the step limit.")
		} else {
			in.steps = &step{before: in.steps, count: count, at: carried}
		}
		in.at = nil
		inputs = append(inputs, in)
	}
	v.inputs = inputs
	return v
}
