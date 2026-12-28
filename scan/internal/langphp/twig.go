package langphp

import (
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"gopkg.in/yaml.v3"
)

type twigInventory struct {
	files      map[string]bool
	text       *parse.TextSources
	extensions map[*symfonyProject]map[string]twigExtension
	declared   map[string]bool
	// unplaced has the records of raw fields without a known place, for linkStorage.
	unplaced map[string]bool
}

func newTwigInventory(files []string, root string, inputs *analysis.InputRecorder) twigInventory {
	allowed := make(map[string]bool, len(files))
	for _, file := range files {
		allowed[file] = true
	}
	return twigInventory{files: allowed, text: parse.NewObservedTextSources(root, inputs, "template"), extensions: map[*symfonyProject]map[string]twigExtension{}, unplaced: map[string]bool{}}
}

type twigScope struct {
	flow     *phpFlow
	call     *sitter.Node
	vars     map[string]phpValue
	data     map[string]twigWrite // what is known about a name
	unsure   map[string]bool      // names whose value is not known here; "" stands for every name
	imported bool                 // a function can be an imported macro
	whole    *twigNode            // the expression whose result the current tag writes
	included *twigTemplate        // the template that this expression includes
	includes int                  // the include functions that were evaluated
	template *twigTemplate        // the template that is read
	render   *twigRender
	visiting map[string]bool
	recorded map[analysis.Span]int
}

// twigRender is one render call: its fields in the order of evaluation.
type twigRender struct {
	fields []*twigField
	reused bool // a block function can write a block at a second place
	// unread is set when an include, or a part that can hold one, was not read.
	// It can write any template at a second place.
	unread bool
	inside map[string]bool // the files that are written inside themselves
}

func (f *phpFlow) renderTwig(call *sitter.Node, name phpValue, context phpValue, index int) {
	data, whole := f.twigGiven(call, index)
	t := twigScope{flow: f, call: call, vars: maps.Clone(context.fields), data: data, render: &twigRender{inside: map[string]bool{}}, visiting: map[string]bool{}, recorded: map[analysis.Span]int{}}
	// Repeated rendering of one template in this entry adds paths to the
	// existing interpolation rather than duplicating its sink identity.
	for i, use := range f.report.Uses {
		if use.EntryID == f.entry.ID && use.APIModel != nil && use.APIModel.ID == "twig-html-output-v1" {
			t.recorded[use.Sink.Span] = i
		}
	}
	if t.vars == nil {
		t.vars = map[string]phpValue{}
	}
	_, given := data["app"]
	t.vars["app"] = phpValue{binding: "twig_app"}
	if whole && !given {
		data["app"] = twigWrite{app: true}
	}
	cfg := f.symfony.configs[path.Join(f.symfony.root, "config/packages/twig.yaml")]
	globals := symfonyYAMLValue(symfonyYAMLValue(cfg.value, "twig"), "globals")
	if globals != nil && globals.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(globals.Content); i += 2 {
			name, node := globals.Content[i].Value, globals.Content[i+1]
			if node.Kind != yaml.ScalarNode {
				continue
			}
			if class, service := strings.CutPrefix(node.Value, "@"); service {
				t.vars[name] = f.autowireSymfony(class, call)
			} else if _, given := t.vars[name]; !given { // a name of the render call replaces a global
				t.vars[name] = twigLiteral(node.Value)
				if whole {
					data[name] = twigWrite{plain: true}
				}
			}
		}
	}
	prior := len(f.context)
	f.context = append(f.context, f.module.evidence("render_binding", call))
	page := t.scan(name, f.module.evidence("template_render", call))
	if index == 1 { // a render of one block starts at a place that is not read here
		layout := twigLayout{read: t.render}
		layout.render(page)
	}
	for _, field := range t.render.fields {
		t.settle(field)
	}
	f.context = f.context[:prior]
}

func (t *twigScope) templateGap(at analysis.Evidence, detail string) {
	t.flow.gaps = append(t.flow.gaps, analysis.Gap{Kind: "twig_template_unresolved", Detail: detail, At: at.Span})
}

// missing stands for a template that was not read.
func (t *twigScope) missing() *twigTemplate {
	t.render.unread = true
	return &twigTemplate{unread: true}
}

func (t *twigScope) scan(name phpValue, at analysis.Evidence) *twigTemplate {
	f := t.flow
	file, ok := phpSQLText(name)
	if !ok || file == "" || strings.Contains(file, "\\") {
		t.templateGap(at, "Template name is not a literal path")
		return t.missing()
	}
	cfg := f.symfony.configs[path.Join(f.symfony.root, "config/packages/twig.yaml")]
	dir := symfonyYAMLString(symfonyYAMLValue(symfonyYAMLValue(cfg.value, "twig"), "default_path"))
	if dir == "" {
		dir = "templates"
	}
	dir = strings.TrimPrefix(dir, "%kernel.project_dir%/")
	if !safePHPPath(dir) || !safePHPPath(strings.TrimPrefix(file, "/")) {
		t.templateGap(at, "Template path is outside the project inventory")
		return t.missing()
	}
	file = path.Join(f.symfony.root, dir, strings.TrimPrefix(file, "/"))
	if !f.set.twig.files[file] {
		t.templateGap(at, "Template is absent from the walk inventory")
		return t.missing()
	}
	if t.visiting[file] {
		t.render.inside[file] = true
	}
	if t.visiting[file] || len(t.visiting) >= phpHelperDepthLimit+1 {
		t.templateGap(at, "Template expansion reaches a cycle or depth bound")
		return t.missing()
	}
	source, ok := f.set.twig.text.Read(file)
	if !ok {
		t.templateGap(at, "Template cannot be read inside the project")
		return t.missing()
	}
	t.visiting[file] = true
	defer delete(t.visiting, file)
	return t.scanRegions(source)
}

// twigRegion is a piece of a template: text, or a tag with its first delimiter
// character as its kind. unread marks one that Twig can end at another place.
type twigRegion struct {
	kind, expression string
	start, end       int
	unread           bool
}

func twigRegions(src string) []twigRegion {
	var regions []twigRegion
	start := 0
	for i := 0; i+1 < len(src); i++ {
		if src[i] != '{' {
			continue
		}
		kind, end := src[i+1], byte(0)
		switch kind {
		case '{':
			end = '}'
		case '%':
			end = '%'
		case '#':
			end = '#'
		default:
			continue
		}
		last, unread := twigRegionEnd(src, i+2, end, kind)
		if last < 0 {
			break
		}
		if i > start {
			regions = append(regions, twigRegion{kind: "text", expression: src[start:i], start: start, end: i})
		}
		expr := strings.TrimSpace(src[i+2 : last])
		if expr != "" && strings.ContainsRune("-~", rune(src[i+2])) {
			expr = strings.TrimSpace(expr[1:])
		}
		if expr != "" && strings.ContainsRune("-~", rune(src[last-1])) {
			expr = strings.TrimSpace(expr[:len(expr)-1])
		}
		regions = append(regions, twigRegion{kind: string(kind), expression: expr, start: i, end: last + 2, unread: unread})
		i = last + 1
		start = i + 1
	}
	if start < len(src) {
		rest := src[start:]
		// Without a last tag, a delimiter in the rest opens a tag that never ends.
		unread := strings.Contains(rest, "{{") || strings.Contains(rest, "{%") || strings.Contains(rest, "{#")
		regions = append(regions, twigRegion{kind: "text", expression: rest, start: start, end: len(src), unread: unread})
	}
	return regions
}

// twigRegionEnd finds the end of a tag. unread is true for a line comment in a
// tag and for an interpolated string: Twig can then end the tag elsewhere.
func twigRegionEnd(src string, start int, end, kind byte) (last int, unread bool) {
	var quote byte
	depth := 0
	for i := start; i+1 < len(src); i++ {
		c := src[i]
		if kind == '#' {
			if c == end && src[i+1] == '}' {
				return i, false
			}
			continue
		}
		if c == '#' && (quote == 0 || quote == '"' && src[i+1] == '{') {
			unread = true
		}
		if quote != 0 {
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if depth == 0 && c == end && src[i+1] == '}' {
			return i, unread
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		}
	}
	return -1, true
}

func (t *twigScope) includeTag(expr string, at analysis.Evidence) *twigTemplate {
	p := newTwigParser(expr)
	name := twigTemplateName(p)
	locals := maps.Clone(t.vars)
	var added map[string]phpValue
	whole := true
	if p.take("with") {
		extra := p.expression(0)
		if extra != nil {
			added = t.value(extra, at).value.fields
			maps.Copy(locals, added)
		}
		_, whole = twigMapNames(extra)
	} else if p.take("ignore") {
		p.take("missing")
	}
	p.take("only")
	whole = whole && p.at == len(p.tokens) // nothing else gives names
	return t.include(name, locals, added, whole, at)
}

// parentTag reads a parent. It has the names of the template that extends it.
func (t *twigScope) parentTag(expr string, at analysis.Evidence) *twigTemplate {
	parent := *t
	parent.vars, parent.data = maps.Clone(t.vars), maps.Clone(t.data)
	return parent.scan(twigTemplateName(newTwigParser(expr)), at)
}

func twigTemplateName(p *twigParser) phpValue {
	if x := p.expression(0); x != nil && x.kind == "literal" {
		return twigLiteral(x.text)
	}
	return phpValue{}
}

// include reads a template that is written at one place of this one. Nothing is
// known there about the added names, and an "only" can take away the other ones.
// Unless whole is true, the added names were not all read.
func (t *twigScope) include(name phpValue, vars, added map[string]phpValue, whole bool, at analysis.Evidence) *twigTemplate {
	child := *t
	child.vars, child.data = vars, map[string]twigWrite{}
	child.unsure = map[string]bool{"": !whole || t.unsure[""]}
	for name, w := range t.data {
		w.known = false
		child.data[name] = w
	}
	for name := range added {
		child.data[name] = twigWrite{}
	}
	for name := range t.unsure {
		child.data[name] = twigWrite{}
	}
	return child.scan(name, at)
}

// twigAutoescape is the project's default strategy from twig.yaml: "name"
// (by template file name, the default), "html", "off" or "unknown".
// https://symfony.com/doc/6.4/reference/configuration/twig.html#autoescape
func (f *phpFlow) twigAutoescape() string {
	cfg := f.symfony.configs[path.Join(f.symfony.root, "config/packages/twig.yaml")]
	twig := symfonyYAMLValue(cfg.value, "twig")
	if symfonyYAMLValue(twig, "autoescape_service") != nil {
		return "unknown"
	}
	node := symfonyYAMLValue(twig, "autoescape")
	if node == nil {
		return "name"
	}
	if node.Kind != yaml.ScalarNode {
		return "unknown"
	}
	switch strings.ToLower(node.Value) {
	case "name", "html":
		return strings.ToLower(node.Value)
	case "false":
		return "off"
	}
	return "unknown"
}

// twigAutoescapeTag reads the strategy of an {% autoescape %} block.
// https://twig.symfony.com/doc/3.x/tags/autoescape.html
func twigAutoescapeTag(argument string) string {
	switch strings.Trim(argument, `'" `) {
	case "", "html", "true":
		return "html"
	case "false":
		return "off"
	}
	return "unknown"
}

// twigLocalURL reports a literal URL prefix that fixes the scheme of whatever
// follows it: a relative reference with a path, query or fragment delimiter
// before any colon, or an http(s) URL whose host is complete.
func twigLocalURL(prefix string) bool {
	if strings.HasPrefix(prefix, "//") {
		return false
	}
	lower := strings.ToLower(prefix)
	for _, scheme := range []string{"http://", "https://"} {
		if host, ok := strings.CutPrefix(lower, scheme); ok {
			return strings.Contains(host, "/")
		}
	}
	delimiter := strings.IndexAny(prefix, "/?#")
	colon := strings.Index(prefix, ":")
	return delimiter >= 0 && (colon < 0 || delimiter < colon)
}

// twigURLProtection judges HTML-escaped output in a URL attribute. HTML
// escaping keeps the value inside its quoted attribute but does not choose
// the URL scheme, so the answer depends on the literal text before the value.
func twigURLProtection(markup, expressionPrefix string) (protection, reason string) {
	tag, attribute, quote, literal, ok := parse.HTMLAttributeValue(markup)
	if !ok || quote == "" || parse.HTMLOutputContext(markup) != "url" {
		return "unknown", ""
	}
	prefix := literal + expressionPrefix
	switch tag {
	case "a", "area", "img", "video", "audio", "source", "track", "form", "button", "input":
		if twigLocalURL(prefix) {
			return "encoded", "The Twig output is HTML-escaped inside a quoted URL attribute, after the literal prefix " + strconv.Quote(prefix) + " that fixes the URL scheme."
		}
	}
	if prefix != "" {
		return "unknown", ""
	}
	switch {
	case attribute == "href" && (tag == "a" || tag == "area"), attribute == "action" && tag == "form",
		attribute == "formaction", attribute == "src" && (tag == "iframe" || tag == "frame" || tag == "script" || tag == "embed"):
		return "raw", "The value is the whole URL of a " + tag + " " + attribute + " attribute. HTML escaping does not restrict its scheme, so a script URL runs."
	}
	return "unknown", ""
}

// twigField is an output tag: what it writes, and its record.
type twigField struct {
	write      twigWrite
	strategy   string
	source, at analysis.Evidence

	value            phpValue
	mode, autoescape string
	text             string // the markup before it, with one character for each field
	use, from, to    int    // its record or -1, and its paths there
	created          bool   // the record is new

	visited, placed bool
	local           bool // the text that is written for sure fixes the scheme of its address
	context         string
	markup          analysis.Evidence
}

// line is the bounded markup around the field.
func (f *twigField) line() analysis.Evidence {
	return parse.RenderMarkup(f.source, f.at.Span.StartByte, f.at.Span.EndByte)
}

// output evaluates an output tag and starts the record of its value.
func (r *twigReader) output(expr string, at analysis.Evidence) *twigPiece {
	t := r.twigScope
	autoescape := r.autoescape[len(r.autoescape)-1]
	t.included = nil
	v := t.eval(expr, at, true)
	t.flow.diagnosticTemplateOutput(at, t.call, v.value)
	if t.included != nil {
		return &twigPiece{kind: twigInclude, template: t.included}
	}
	v.value.deps = slices.DeleteFunc(slices.Clone(v.value.deps), phpTypedStorageField)
	f := &twigField{write: v.write, strategy: twigStrategy(autoescape, at.Span.File), source: r.source, at: at,
		value: v.value, mode: v.mode, autoescape: autoescape, text: r.text.String(), use: -1}
	if len(v.value.deps) > 0 {
		t.record(f)
	}
	return &twigPiece{kind: twigOutput, field: f}
}

const twigUnplaced = "The markup before this field does not establish where this escaped value appears."

// record adds the value of a field to the report. settle decides its context
// and its protection when the whole render was read.
func (t *twigScope) record(f *twigField) {
	v, at := f.value, f.at
	t.flow.noteAuthzOutput(at, t.call, v)
	shown := parse.HTMLOutputContext(f.text)
	protection, _, limit := f.protection(shown)
	if limit != "" {
		v.gaps = append(v.gaps, analysis.Gap{Kind: "render_protection_unresolved", Detail: limit, At: at.Span})
	}
	for _, gap := range v.gaps {
		if gap.Kind == "doctrine_naming_unresolved" {
			v.gaps = append(v.gaps, analysis.Gap{Kind: "storage_origin_unresolved", Detail: "Doctrine field storage key is unresolved", At: at.Span})
			break
		}
	}
	uses := &t.flow.report.Uses
	prior, repeated := t.recorded[at.Span]
	if repeated {
		// The same inclusion can render more than once under this action. Preserve
		// all dependencies and protections in its one source-backed sink record.
		u := &(*uses)[prior]
		f.from = len(u.XSS.Paths)
		for _, dep := range v.deps {
			u.XSS.Paths = append(u.XSS.Paths, analysis.XSSPath{Dependency: len(u.Dependencies), Protection: protection, OutputContext: shown})
			u.Dependencies = append(u.Dependencies, dep.dep)
		}
		u.Context = phpMergeEvidence(u.Context, t.flow.context)
		u.Gaps = phpMergeGaps(u.Gaps, v.gaps)
	} else {
		prior = len(*uses)
		t.flow.recordXSS(at, phpProtect(v, protection), shown, nil)
		if len(*uses) == prior {
			return
		}
		t.recorded[at.Span] = prior
		(*uses)[prior].APIModel = analysispacks.XSSContract("twig-html-output-v1", "")
		f.created = true
	}
	f.use, f.to = prior, len((*uses)[prior].XSS.Paths)
	t.render.fields = append(t.render.fields, f)
}

// settle writes the context and the protection of a field into its record. The
// record speaks for its weakest path.
func (t *twigScope) settle(f *twigField) {
	context := parse.HTMLOutputContext(f.text)
	protection, reason, _ := f.protection(context)
	markup := f.markup
	if !f.placed {
		markup = f.line()
	} else if p, r, _ := f.protection(f.context); p == "raw" || protection != "raw" {
		context, protection, reason = f.context, p, r
	} // else the text shows the whole URL of a link, and that finding stays
	u := &t.flow.report.Uses[f.use]
	// Escaping protects only in a known place. An output that is not escaped,
	// or not known to be, keeps the context that the text before it shows.
	escaped := f.mode != "raw" && f.mode != "unknown" && !(f.mode == "auto" && f.autoescape == "off")
	if !f.placed && escaped && protection != "raw" {
		context, protection, reason = "unknown", "unknown", twigUnplaced
		u.Gaps = phpMergeGaps(u.Gaps, []analysis.Gap{{Kind: "render_protection_unresolved", Detail: twigUnplaced, At: f.at.Span}})
	}
	if !f.placed && protection == "raw" {
		t.flow.set.twig.unplaced[u.ID] = true
	}
	for i := f.from; i < f.to; i++ {
		u.XSS.Paths[i].Protection, u.XSS.Paths[i].OutputContext = protection, context
	}
	if f.created || twigWeaker(protection, u.XSS.Protection) {
		u.XSS.Protection, u.XSS.OutputContext, u.XSS.ProtectionReason = protection, context, reason
	}
	// The interpolation alone does not show where it lands. The surrounding
	// markup is the evidence for the output context.
	u.Context = phpMergeEvidence(u.Context, []analysis.Evidence{markup})
	if f.created && context == "url" && f.value.prefix != "" {
		u.Context = append(u.Context, analysis.Evidence{Kind: "render_literal_prefix", Text: f.value.prefix, Span: f.at.Span, SHA256: f.at.SHA256})
	}
}

// twigWeaker orders raw before unknown before a protected value.
func twigWeaker(a, b string) bool {
	return a == "raw" && b != "raw" || a == "unknown" && b != "raw" && b != "unknown"
}

func twigReason(protection string) string {
	switch protection {
	case "encoded":
		return "The Twig output uses encoding for the established output context."
	case "unknown":
		return "The Twig operation or output context leaves encoding unresolved."
	}
	return phpRawReason
}

// protection judges an output in its context. limit says why the escaping
// strategy of the template is not known.
func (f *twigField) protection(context string) (protection, reason, limit string) {
	mode, autoescape := f.mode, f.autoescape
	protection = "unknown"
	switch {
	case f.strategy == "name":
		limit = "Template does not establish HTML autoescaping"
	case autoescape == "off" && mode == "auto" || mode == "raw":
		protection = "raw"
	case autoescape == "unknown" && mode == "auto":
		limit = "The Twig autoescape strategy is not HTML or is unresolved"
	case mode == "unknown":
	case mode == "js" && context == "script", mode == "css" && context == "style",
		mode == "url" && context == "url", mode == "html_attr" && context == "html_attribute":
		protection = "encoded"
	case (mode == "html" || mode == "auto") && (context == "html_text" || context == "html_attribute"):
		protection = "encoded"
	case (mode == "html" || mode == "auto") && context == "url":
		protection, reason = twigURLProtection(f.text, f.value.prefix)
		if protection == "encoded" && !f.local {
			protection, reason = "unknown", "" // the page can have another text there than the template shows
		}
	}
	if reason == "" {
		reason = twigReason(protection)
	}
	return protection, reason, limit
}
