package langphp

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// twigReader builds the pieces of one template from its regions.
type twigReader struct {
	*twigScope
	source     analysis.Evidence
	regions    []twigRegion
	assigned   [][]string // the names that each region assigns
	template   *twigTemplate
	out        []*twigPiece // of the innermost open tag
	frames     []*twigFrame
	autoescape []string
	text       strings.Builder // literal markup with one character for each field
}

// twigFrame is a tag that is open until its end tag.
type twigFrame struct {
	tag, argument string
	start         int                  // offset of the body
	outer         []*twigPiece         // the pieces around the tag
	branches      [][]*twigPiece       // the bodies before the current one
	data          map[string]twigWrite // what was known before the tag
	changed       map[string]bool      // names that a body sets
	unsure        map[string]bool
	vars, joined  map[string]phpValue
}

func (t *twigScope) scanRegions(source analysis.Evidence) *twigTemplate {
	t.imported = false
	r := &twigReader{twigScope: t, source: source, regions: twigRegions(source.Text), autoescape: []string{t.flow.twigAutoescape()},
		template: &twigTemplate{blocks: map[string][]*twigPiece{}, assigned: map[string]bool{}}}
	for _, region := range r.regions {
		names := region.assigns()
		r.assigned = append(r.assigned, names)
		for _, name := range names {
			r.template.assigned[name] = true
		}
	}
	t.template = r.template
	for i, region := range r.regions {
		if region.unread {
			r.lost()
		}
		switch region.kind {
		case "text":
			r.text.WriteString(region.expression)
			r.put(&twigPiece{kind: twigText, text: region.expression})
			continue
		case "#":
			continue
		}
		text, includes := strings.Join(strings.Fields(region.expression), ""), t.includes
		if strings.Contains(text, "block(") {
			t.render.reused = true
			if len(twigOwnBlock.FindAllString(text, -1)) != strings.Count(text, "block(") {
				t.render.unread = true // block('b', 'other.html.twig') writes a block of another template
			}
		}
		r.forget(region.changes())
		at := parse.TextRange(source, region.start, region.end, "template_output")
		if region.kind == "{" {
			r.put(r.output(region.expression, at))
			r.text.WriteByte('x')
		} else {
			at.Kind = "template_tag"
			r.tag(i, at)
		}
		if strings.Count(text, "include(") != t.includes-includes {
			t.render.unread = true // the reader did not evaluate one of them
		}
	}
	r.template.unread = r.template.unread || len(r.frames) > 0
	t.render.unread = t.render.unread || r.template.unread
	r.template.pieces = r.out
	return r.template
}

func (r *twigReader) put(p *twigPiece) { r.out = append(r.out, p) }

// lost stands for a part that was not read. It can also include a template.
func (r *twigReader) lost() {
	r.put(&twigPiece{})
	r.render.unread = true
}

// tag splits a tag into its name and the rest.
func (r twigRegion) tag() (string, string) {
	tag, rest, _ := strings.Cut(r.expression, " ")
	return tag, strings.TrimSpace(rest)
}

// assigns returns the names that a tag gives a value for the rest of a template.
// The name "" stands for every name.
func (r twigRegion) assigns() []string { return append(r.targets(), r.changes()...) }

var (
	twigString   = regexp.MustCompile(`'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"`)
	twigOwnBlock = regexp.MustCompile(`block\([^,()]*\)`) // a call with one argument
	twigEquals   = regexp.MustCompile(`(\w*)\s*(===|!==|==|!=|<=|>=|=>|=)`)
)

// changes returns the names that the expressions of a tag assign: a name before
// a single "=", which can also be an argument. Anything else there is not read.
func (r twigRegion) changes() (names []string) {
	text := r.expression
	switch tag, rest := r.tag(); {
	case r.kind != "%" && r.kind != "{":
		return nil
	case r.unread:
		return []string{""}
	case r.kind == "%" && tag == "set":
		_, text, _ = strings.Cut(rest, "=")
	}
	for _, m := range twigEquals.FindAllStringSubmatch(twigString.ReplaceAllString(text, "''"), -1) {
		if m[2] == "=" {
			names = append(names, m[1])
		}
	}
	return names
}

// forget takes away what is known about names.
func (t *twigScope) forget(names []string) {
	for _, name := range names {
		t.data[name], t.template.assigned[name] = twigWrite{}, true
		if name == "" {
			t.unsure = twigNames(t.unsure, map[string]bool{"": true})
		}
	}
}

// targets returns the names that a set, a for or an import gives a value.
func (r twigRegion) targets() []string {
	if r.kind != "%" {
		return nil
	}
	tag, names := r.tag()
	switch tag {
	case "set":
		names, _, _ = strings.Cut(names, "=")
	case "for":
		names, _, _ = strings.Cut(names, " in ")
	case "import":
		_, names, _ = strings.Cut(names, " as ")
	default:
		return nil
	}
	out := strings.Split(names, ",")
	for i := range out {
		if out[i] = strings.TrimSpace(out[i]); !twigIdentifier(out[i]) {
			out[i] = ""
		}
	}
	return out
}

// tag reads one tag. A tag that is not named here can write anything.
func (r *twigReader) tag(i int, at analysis.Evidence) {
	region := r.regions[i]
	tag, rest := region.tag()
	switch tag {
	case "autoescape":
		r.autoescape = append(r.autoescape, twigAutoescapeTag(rest))
	case "endautoescape":
		if len(r.autoescape) > 1 {
			r.autoescape = r.autoescape[:len(r.autoescape)-1]
		}
	case "macro":
		// A macro body renders with its own arguments and returns safe
		// markup. Its outputs are outside the modeled render subset.
		r.templateGap(at, "Twig macro "+rest+" is not analyzed")
		r.open(tag, rest, region.end)
	case "import":
		r.macros(rest)
		for _, alias := range region.targets() {
			if alias != "" {
				r.vars[alias] = phpValue{binding: "twig_macros"}
			}
		}
		r.forget(region.targets())
	case "from":
		r.macros(rest)
		r.imported = true
	case "include":
		r.put(&twigPiece{kind: twigInclude, template: r.includeTag(rest, at)})
	case "extends":
		r.extend(rest, at)
	case "use":
		r.template.unread = true
	case "set":
		r.set(region, at)
	case "for":
		r.loop(i, rest, at)
	case "block":
		r.openBlock(rest, region)
	case "with":
		r.open(tag, rest, region.end)
		if rest != "" {
			r.with(rest)
		}
	case "if", "apply", "embed", "spaceless", "verbatim":
		r.open(tag, rest, region.end)
	case "else", "elseif":
		r.branch(region.changes())
	default:
		if name, ends := strings.CutPrefix(tag, "end"); ends && r.close(name, region.start) {
			return
		}
		r.lost()
	}
}

// macros notes that the macros of another file were not read. The own ones were.
func (r *twigReader) macros(rest string) {
	if file, _, _ := strings.Cut(rest, " "); file != "_self" {
		r.render.unread = true
	}
}

// extend reads the parent. The text of this template outside its blocks runs
// first, then the parent, and a block runs with the names of both.
func (r *twigReader) extend(rest string, at analysis.Evidence) {
	if r.template.extends || len(r.frames) > 0 {
		r.template.unread = true
		r.parentTag(rest, at) // Twig refuses this, but the parent keeps its records
		return
	}
	own, depth := maps.Clone(r.unsure), 0
	if own == nil {
		own = map[string]bool{}
	}
	for i, region := range r.regions {
		switch tag, rest := region.tag(); {
		case region.kind == "%" && tag == "block" && !strings.Contains(rest, " "):
			depth++
		case region.kind == "%" && tag == "endblock":
			depth--
		case depth == 0:
			for _, name := range r.assigned[i] {
				own[name] = true
			}
		}
	}
	r.unsure = own
	r.template.extends, r.template.parent = true, r.parentTag(rest, at)
	r.unsure = twigNames(own, r.template.parent.assigned)
	r.template.assigned = twigNames(r.template.assigned, r.template.parent.assigned)
}

func twigNames(a, b map[string]bool) map[string]bool {
	out := map[string]bool{}
	maps.Copy(out, a)
	maps.Copy(out, b)
	return out
}

func (r *twigReader) set(region twigRegion, at analysis.Evidence) {
	_, rest := region.tag()
	name, value, assigns := strings.Cut(rest, "=")
	name = strings.TrimSpace(name)
	switch {
	case !assigns:
		r.open("set", rest, region.end)
	case twigIdentifier(name):
		v := r.eval(value, at, false)
		r.vars[name] = v.value
		v.write.final = false // the name has a value, not an escaped output
		r.data[name] = v.write
	default:
		r.forget(region.targets())
	}
}

// loop opens a for. A name that its body sets can have the value of the last
// run at any place in the body.
func (r *twigReader) loop(at int, rest string, tag analysis.Evidence) {
	_, expr, ok := strings.Cut(rest, " in ")
	items := twigResult{}
	if ok {
		items = r.eval(expr, tag, false)
	}
	r.open("for", rest, r.regions[at].end)
	r.data["loop"] = twigWrite{loop: true}
	for depth, i := 1, at+1; i < len(r.regions) && depth > 0; i++ {
		if r.regions[i].kind == "%" {
			switch name, _ := r.regions[i].tag(); name {
			case "for":
				depth++
			case "endfor":
				depth--
			}
		}
		r.forget(r.assigned[i])
	}
	bindings := r.regions[at].targets()
	r.forget(bindings)
	if name := bindings[len(bindings)-1]; ok && name != "" {
		r.vars[name] = items.value
		w := items.write
		r.data[name] = twigWrite{plain: w.plain, clean: w.clean}
	}
}

// openBlock opens a block, or reads the short form with one string.
func (r *twigReader) openBlock(rest string, region twigRegion) {
	name, value, short := strings.Cut(rest, " ")
	if !short {
		r.open("block", name, region.end)
		return
	}
	f := &twigField{at: parse.TextRange(r.source, region.start, region.end, "template_tag"), source: r.source, strategy: "html", use: -1}
	p := newTwigParser(value)
	if x := p.expression(0); x != nil && !p.bad && p.at == len(p.tokens) && x.kind == "literal" && !x.inexact {
		f.write = twigWrite{text: x.text, known: true, final: true}
	}
	r.define(name, []*twigPiece{{kind: twigOutput, field: f}})
}

// define adds a block to the template and writes it at this place.
func (r *twigReader) define(name string, body []*twigPiece) {
	for _, f := range r.frames {
		switch f.tag {
		case "embed", "verbatim": // not a block of this template
			return
		case "set":
			r.render.reused = true // the name has its text, too
		}
	}
	r.template.blocks[name] = body
	r.put(&twigPiece{kind: twigBlock, text: name})
}

// with opens names for its body. Without a list of all of them, and with an
// "only", nothing is known about any name there.
func (r *twigReader) with(rest string) {
	p := newTwigParser(rest)
	names, ok := twigMapNames(p.expression(0))
	if !ok || p.at != len(p.tokens) {
		names = []string{""}
	}
	r.forget(names)
}

func (r *twigReader) open(tag, argument string, start int) {
	r.frames = append(r.frames, &twigFrame{tag: tag, argument: argument, start: start, outer: r.out, data: maps.Clone(r.data), changed: map[string]bool{}, unsure: r.unsure, vars: maps.Clone(r.vars)})
	r.out = nil
}

// branch ends one body of an if or a for and starts the next.
func (r *twigReader) branch(changed []string) {
	if len(r.frames) == 0 {
		r.lost()
		return
	}
	f := r.frames[len(r.frames)-1]
	for _, name := range changed {
		f.data[name] = twigWrite{} // by the condition of an elseif
	}
	f.end(r)
	f.joined = phpJoinProps(f.joined, r.vars)
	r.vars = maps.Clone(f.vars)
	r.data = maps.Clone(f.data)
}

// end keeps the body that was read and the names that it changed.
func (f *twigFrame) end(r *twigReader) {
	f.branches = append(f.branches, r.out)
	r.out = nil
	for name, w := range r.data {
		if prior, ok := f.data[name]; !ok || prior != w {
			f.changed[name] = true
		}
	}
}

// close ends the innermost open tag. It returns false when that is another one.
func (r *twigReader) close(tag string, end int) bool {
	last := len(r.frames) - 1
	if tag == "verbatim" {
		for last >= 0 && r.frames[last].tag != tag {
			last-- // a tag in the literal text
		}
	}
	if last < 0 || r.frames[last].tag != tag {
		return false
	}
	f := r.frames[last]
	f.end(r)
	r.frames, r.out = r.frames[:last], f.outer
	if tag == "with" {
		r.unsure = f.unsure
	}
	if tag == "if" || tag == "for" {
		r.vars = maps.Clone(phpJoinProps(phpJoinProps(f.joined, f.vars), r.vars))
	}
	// After the tag the value of a changed name is one of several.
	r.data = f.data
	for name := range f.changed {
		r.data[name] = twigWrite{}
	}
	r.place(f, end)
	return true
}

// place puts what a closed tag writes.
func (r *twigReader) place(f *twigFrame, end int) {
	switch f.tag {
	case "macro": // a definition writes nothing
	case "set":
		r.data[f.argument] = twigWrite{} // the captured text is a Twig\Markup object
	case "if":
		r.put(&twigPiece{kind: twigBranches, branches: f.branches})
	case "for":
		r.put(&twigPiece{kind: twigLoop, branches: f.branches[:1], after: map[parse.HTMLPlacement]parse.HTMLPlacement{}})
		if len(f.branches) > 1 {
			r.put(&twigPiece{kind: twigBranches, branches: f.branches[1:]})
		}
	case "block":
		r.define(f.argument, f.branches[0])
	case "verbatim":
		text := r.source.Text[f.start:end]
		if strings.Contains(text, "endverbatim") {
			r.lost()
			return
		}
		r.put(&twigPiece{kind: twigText, text: text})
	case "with", "spaceless":
		r.out = append(slices.Clip(r.out), f.branches[0]...)
	case "apply":
		if f.argument == "spaceless" {
			r.out = append(slices.Clip(r.out), f.branches[0]...)
			return
		}
		r.lost()
	default:
		r.lost()
	}
}
