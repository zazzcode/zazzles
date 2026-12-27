package langpy

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

var pythonJinjaOutput = regexp.MustCompile(`(?s)\{\{\s*(.*?)\s*\}\}`)

// Comments and block tags emit no text. A minus sign at either end
// also consumes the adjacent whitespace.
var pythonJinjaComment = regexp.MustCompile(`(?s)(?:\s*\{#-|\{#).*?(?:-#\}\s*|#\})`)
var pythonJinjaBlock = regexp.MustCompile(`(?s)(?:\s*\{%-|\{%).*?(?:-%\}\s*|%\})`)
var pythonJinjaTag = regexp.MustCompile(`(?s)\{%\s*(.*?)\s*%\}`)

func (f *pythonFlow) recordXSS(sink analysis.Evidence, v pythonValue, context string, extra []analysis.Evidence) {
	if len(v.deps) == 0 {
		return
	}
	var placements []string
	if context == "html_text" {
		context, placements = f.expressionContext(v, context)
	}
	v.gaps = append(v.gaps, f.guardGaps(v)...)
	deps := []analysis.Dependency{}
	paths := []analysis.XSSPath{}
	hasRaw, hasUnknown := false, false
	stored := false
	for i, d := range v.deps {
		pathContext := context
		if d.dep.OutputContext != "" {
			if placements != nil {
				pathContext = placements[i]
			}
			d.dep.OutputContext = pathContext
		}
		p := d.protection
		if p == "text_encoded" {
			if pathContext == "html_text" {
				p = "encoded"
			} else {
				p = "unknown"
			}
		}
		if p == "numeric" || p == "non_content" {
			p = "encoded"
		}
		if (p == "encoded" || p == "sanitized") && pathContext != "html_text" && pathContext != "html_attribute" {
			p = "unknown"
		}
		if p == "" {
			p = "raw"
		}
		hasRaw = hasRaw || p == "raw"
		hasUnknown = hasUnknown || p == "unknown"
		stored = stored || d.dep.StorageKey != ""
		deps = append(deps, d.dep)
		paths = append(paths, analysis.XSSPath{Dependency: len(deps) - 1, Protection: p, OutputContext: d.dep.OutputContext})
	}
	p, reason := "encoded", "Every modeled source path is HTML-escaped in HTML text or a quoted non-active attribute."
	if hasUnknown {
		p, reason = "unknown", "A source transformation, renderer contract or output context remains unresolved."
	}
	if hasRaw {
		p, reason = "raw", "A supported source path reaches HTML without context-appropriate escaping; unknown siblings remain explicit."
	}
	// An output that escapes what it writes protects it in plain text and quoted
	// attributes, whatever else in the function was not read. The value's own way is
	// not skipped: a part of it that was not read (a helper past the limit) can mark it
	// as markup, so its limits keep the output unknown.
	escapes := f.outputEscapes && p == "encoded" && (context == "html_text" || context == "html_attribute")
	for i, g := range append(append([]analysis.Gap{}, f.gaps...), v.gaps...) {
		if escapes && (i < len(f.gaps) || !pyValueLimit(g.Kind)) {
			continue
		}
		switch g.Kind {
		case "python_decorator_unresolved", "route_mount_unresolved", "render_configuration_unresolved", "template_parse_unresolved", "python_loop_unresolved", "dependency_limit", "transfer_limit", "work_limit", "input_helper_unresolved", "python_finally_unresolved":
			p, reason = "unknown", "A relevant Python control, registration or renderer contract is unresolved."
		}
	}
	if escapes && p == "encoded" && f.settledQuiet {
		// Settled where it is written: the output escapes it, and no value is marked as
		// markup. A record would only ask the model to repeat that.
		return
	}
	if v.unknown && !hasRaw {
		p = "unknown"
		reason = "A value definition or output alternative is unresolved; source availability does not establish a complete value path."
	}
	if context == "mixed" || context == "unknown" {
		p = "unknown"
	}
	kind := "reflected"
	if stored {
		kind = "stored"
	}
	u := analysis.CandidateUse{ID: "use:" + f.invocation.ID + ":" + sink.Span.File + ":" + fmtInt(sink.Span.StartByte) + ":xss", EntryID: f.invocation.EntryID, InvocationContextID: f.invocation.ID, Kind: "xss_candidate", Sink: sink, Dependencies: deps, Context: append(append([]analysis.Evidence{}, f.context...), extra...), Gaps: append(append([]analysis.Gap{}, f.gaps...), v.gaps...), Assessment: analysis.Assessment{Status: "not_run"}, CallPath: f.path, XSS: &analysis.XSSFacts{Type: kind, EntryKind: "server", OutputContext: context, ContentType: "text/html", Protection: p, ProtectionReason: reason, OriginResolved: !stored, Paths: paths}, APIModel: analysispacks.XSSContract("python-html-output-v1", f.route.route.Framework)}
	if sink.Kind == namedHTMLKind {
		u.APIModel = analysispacks.XSSContract(analysispacks.NamedHTMLContract, generalFramework)
	}
	if p == "unknown" {
		setup := f.set.pageSetupFor(f.module.file)
		u.Context = append(u.Context, setup.shown...)
		shown := append(slices.Clone(extra), sink)
		for i := range shown {
			if shown[i].Kind != analysis.TemplateSource {
				shown[i].Kind, shown[i].ModelText = analysis.TemplateSource, shown[i].Text
			}
		}
		helpers, cut := setup.pageHelpers(shown)
		u.Context = append(append(u.Context, helpers...), f.passedImports(u.Dependencies)...)
		// The code that writes HTML itself has no template settings that could be missing.
		if cut || setup.cut && writesTemplate(sink, extra) {
			u.Gaps = append(u.Gaps, analysis.Gap{Kind: analysis.PageSetupCut, Detail: "the page has more settings or helpers than a request shows", At: sink.Span})
		}
	}
	u.Context = append(u.Context, f.route.registeredIn().evidence("render_binding", f.route.decorator))
	f.report.Uses = append(f.report.Uses, u)
}

// writesTemplate reports an output of a template: a call that names one, or a line in one.
func writesTemplate(sink analysis.Evidence, extra []analysis.Evidence) bool {
	return sink.Kind == analysis.TemplateRender || filepath.Ext(sink.Span.File) != ".py" ||
		slices.ContainsFunc(extra, func(e analysis.Evidence) bool { return e.Kind == analysis.TemplateSource })
}

// pyValueLimit is a limit on the way of a value: a part of it that was not read.
func pyValueLimit(kind string) bool {
	return kind == "work_limit" || kind == "dependency_limit" || kind == "transfer_limit"
}

func fmtInt(n int) string { return strconv.Itoa(n) }
func (f *pythonFlow) renderTemplate(n *sitter.Node) map[string]pythonValue {
	args := pyArgs(n)
	if len(args) == 0 {
		return nil
	}
	name, ok := pyLiteral(f.module, args[0])
	folder := f.route.receiver.templates
	if !ok || folder == "" {
		v := f.evalChildren(n.ChildByFieldName("arguments"))
		v.gaps = append(v.gaps, f.gap("template_parse_unresolved", "template path/configuration is not statically resolved", n))
		f.recordXSS(f.module.evidence("template_render", n), pyProtect(v, "unknown"), "unknown", f.pageSource(n, name))
		return nil
	}
	file, found := f.set.text.Read(filepath.ToSlash(filepath.Join(folder, name)))
	if !found {
		v := f.evalChildren(n.ChildByFieldName("arguments"))
		v.gaps = append(v.gaps, f.gap("template_parse_unresolved", "template could not be read inside target", n))
		f.recordXSS(f.module.evidence("template_render", n), pyProtect(v, "unknown"), "unknown", f.pageSource(n, name))
		return nil
	}
	locals := f.templateLocals(n)
	auto := false
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html", ".htm", ".xml", ".xhtml", ".svg":
		auto = true
	}
	f.templateOutputs(n, file, locals, auto)
	return locals
}
func (f *pythonFlow) templateLocals(n *sitter.Node) map[string]pythonValue {
	locals := map[string]pythonValue{}
	args := n.ChildByFieldName("arguments")
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if a.Kind() == "keyword_argument" {
			locals[pyText(f.module, a.ChildByFieldName("name"))] = f.eval(a.ChildByFieldName("value"))
		}
	}
	return locals
}
func (f *pythonFlow) renderInline(n *sitter.Node, text string) {
	args := pyArgs(n)
	if len(args) == 0 {
		return
	}
	file := f.module.evidence("inline_template", args[0])
	file.Text = text
	f.templateOutputs(n, file, f.templateLocals(n), true)
}
func (f *pythonFlow) templateOutputs(call *sitter.Node, file analysis.Evidence, locals map[string]pythonValue, auto bool) {
	matches := pythonJinjaOutput.FindAllStringSubmatchIndex(file.Text, -1)
	configUnknown := f.rendererUnknown()
	for _, match := range matches {
		expr := pyTagCommand(file.Text[match[2]:match[3]]) // {{- q -}} is {{ q }}
		parts := strings.Split(expr, "|")
		field := strings.TrimSpace(parts[0])
		if !parse.SimpleTemplateField.MatchString(field) {
			if !strings.HasPrefix(field, "url_for(") {
				f.report.Gaps = append(f.report.Gaps, analysis.Gap{Kind: "template_output_unresolved", Detail: "Jinja output expression is outside the bounded field subset", At: parse.TextRange(file, match[0], match[1], "template_output").Span})
			}
			continue
		}
		keys := strings.Split(field, ".")
		v, ok := locals[keys[0]]
		if ok && f.templateUsed != nil {
			f.templateUsed[keys[0]] = true
		}
		if !ok {
			f.report.Gaps = append(f.report.Gaps, analysis.Gap{Kind: "template_binding_unresolved", Detail: "No supported render-local/loop/global binding for " + keys[0], At: parse.TextRange(file, match[0], match[1], "template_output").Span})
			continue
		}
		for _, key := range keys[1:] {
			v = f.projectValue(v, key, call)
		}
		if len(v.deps) == 0 {
			continue
		}
		v, context, escapes := f.jinjaOutput(call, file.Text, match[0], parts[1:], v, auto, configUnknown)
		markup := parse.RenderMarkup(file, match[0], match[1])
		sourceContext := file
		sink := parse.TextRange(file, match[0], match[1], "template_output")
		if file.Kind == "inline_template" {
			sink = f.module.evidence("template_output", pyArgs(call)[0])
			markup = f.module.evidence("render_markup_context", pyArgs(call)[0])
			sourceContext = f.module.evidence("inline_template", pyArgs(call)[0])
		}
		f.outputEscapes = escapes
		f.recordXSS(sink, v, context, []analysis.Evidence{f.module.evidence("render_binding", call), markup, sourceContext})
		f.outputEscapes = false
	}
}

// Only the spacing between the autoescape keyword and its flag is
// insignificant. Keep literal paths in other directives intact.
func jinjaDirective(tag string) string {
	command := pyTagCommand(tag)
	if fields := strings.Fields(command); len(fields) > 0 && fields[0] == "autoescape" {
		if len(fields) == 2 {
			switch fields[1] {
			case "True", "False":
				return "autoescape " + strings.ToLower(fields[1])
			}
		}
		return strings.Join(fields, " ")
	}
	return command
}

// jinjaOutput applies the block settings, filters and markup context for
// one substitution. A constructed template uses its own environment.
func (f *pythonFlow) jinjaOutput(call *sitter.Node, text string, at int, filters []string, v pythonValue, auto, configUnknown bool) (pythonValue, string, bool) {
	escaped := auto
	markedSafe, force := false, false
	for _, d := range v.deps {
		markedSafe = markedSafe || pythonMarkupPath(d.dep)
	}
	stack := []bool{}
	unsupported := false
	context := parse.HTMLOutputContext(text[:at])
	for _, tag := range pythonJinjaTag.FindAllStringSubmatch(text[:at], -1) {
		command := jinjaDirective(tag[1])
		switch {
		case command == "autoescape false" || command == "autoescape off":
			stack = append(stack, escaped)
			escaped = false
		case command == "autoescape true" || command == "autoescape on":
			stack = append(stack, escaped)
			escaped = true
		case command == "endautoescape":
			if len(stack) > 0 {
				escaped = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
		case strings.HasPrefix(command, "autoescape "):
			unsupported = true
		case strings.HasPrefix(command, "extends "):
			// The output is written where the parents place its block.
			if c, ok := f.parentContext(command, text, at); ok {
				context = c
			} else {
				unsupported = true
			}
		case strings.HasPrefix(command, "include ") || strings.HasPrefix(command, "macro ") || strings.HasPrefix(command, "set "):
			unsupported = true
		}
	}
	for _, filter := range filters {
		switch strings.TrimSpace(filter) {
		case "safe":
			escaped = false
			markedSafe = true

		case "escape", "e":
			escaped = !markedSafe
		case "forceescape":
			escaped = true
			force = true
			markedSafe = false
		default:
			unsupported = true
		}
	}
	if escaped {
		v.deps = append([]pythonDep{}, v.deps...)
		for i := range v.deps {
			// The output escapes what it writes, whatever the value went through, as a
			// Twig output does; only a value marked as markup passes unescaped.
			if force || (!markedSafe && !pythonMarkupPath(v.deps[i].dep)) {
				v.deps[i].protection = "encoded"
			}
		}
	}
	if unsupported || configUnknown {
		v = pyProtect(v, "unknown")
		v.gaps = append(v.gaps, f.gap("render_configuration_unresolved", "custom Jinja settings, tags or filters require review", call))
	}
	return v, context, escaped && !unsupported && !configUnknown
}

// templateArguments gives the source operand to both the interpreter and
// the output reader. Keep the already evaluated value for a named source.
func (m *pythonModule) templateArguments(call *sitter.Node, nodes []*sitter.Node, values []pythonValue, keys []*sitter.Node, named []pythonValue) ([]*sitter.Node, []pythonValue) {
	if source := pyKeywordIn(m, call, "source"); source != nil {
		for i, key := range keys {
			if sameNode(key, source) {
				return []*sitter.Node{key}, []pythonValue{named[i]}
			}
		}
	}
	return pyOperandArguments(nodes, values)
}

// jinjaArguments keeps render() as a value until it reaches a response.
// Reuse the arguments already evaluated by the caller. Substitution can
// escape one of them and write another one unchanged.
func (f *pythonFlow) jinjaArguments(call *sitter.Node, page, all pythonValue, values []pythonValue, keys []*sitter.Node, named []pythonValue) pythonValue {
	if len(all.deps) == 0 {
		return all
	}
	unknown := func(detail string) pythonValue {
		v := pyProtect(all, "unknown")
		v.gaps = append(slices.Clone(v.gaps), f.gap("template_output_unresolved", detail, call))
		return v
	}
	if !page.constant || page.unknown || page.unreadText || page.built || page.unnamed != nil || len(page.choices) > 0 || len(page.gaps) > 0 {
		return unknown("Jinja template text is not resolved")
	}
	if page.templateEscape == "unknown" {
		return unknown("Jinja constructor options are not resolved")
	}
	// A tag that changes the bindings can write any input, even if the
	// names in the visible substitutions only refer to one of them.
	page.literal = pythonJinjaComment.ReplaceAllString(page.literal, "")
	for _, tag := range pythonJinjaTag.FindAllStringSubmatch(page.literal, -1) {
		switch jinjaDirective(tag[1]) {
		case "autoescape true", "autoescape false", "endautoescape":
			// Only literal booleans are flags here. Jinja can resolve
			// names such as on and off from the render arguments.
		default:
			return unknown("Jinja block may change the render bindings")
		}
	}
	locals := map[string]pythonValue{}
	for _, value := range values {
		if value.fields == nil && len(value.deps) > 0 {
			return unknown("Jinja render mapping is not resolved")
		}
		for key, v := range value.fields {
			locals[key] = v
		}
	}
	for i, node := range keys {
		locals[pyText(f.module, node.Parent().ChildByFieldName("name"))] = named[i]
	}
	// Each output checks the preceding tags and markup.
	const limit = 128
	matches := pythonJinjaOutput.FindAllStringSubmatchIndex(page.literal, limit+1)
	if len(matches) > limit {
		return unknown("Jinja render output limit reached")
	}
	var out pythonValue
	var unresolved string
	for _, match := range matches {
		parts := strings.Split(pyTagCommand(page.literal[match[2]:match[3]]), "|")
		field := strings.TrimSpace(parts[0])
		if !parse.SimpleTemplateField.MatchString(field) {
			unresolved = "Jinja output is outside the supported field subset"
			continue
		}
		path := strings.Split(field, ".")
		v, ok := locals[path[0]]
		if !ok {
			unresolved = "Jinja render binding is not resolved for " + path[0]
			continue
		}
		for _, key := range path[1:] {
			v = f.projectValue(v, key, call)
		}
		gaps := len(v.gaps)
		v, _, _ = f.jinjaOutput(call, page.literal, match[0], parts[1:], v, page.templateEscape == "encoded", false)
		markup := pythonJinjaBlock.ReplaceAllString(page.literal[:match[0]], "")
		context := parse.HTMLOutputContext(markup)
		if len(v.gaps) > gaps {
			unresolved = "Jinja filter may use other render inputs"
		}
		if len(v.deps) == 0 {
			continue
		}
		v.deps = slices.Clone(v.deps)
		for i := range v.deps {
			v.deps[i].dep.OutputContext = context
		}
		out = pyCombine(out, v)
	}
	if unresolved != "" {
		return pyCombine(out, unknown(unresolved))
	}
	if len(out.deps) == 0 {
		return unknown("No Jinja output could be linked to the render data")
	}
	return out
}

func pythonMarkupPath(d analysis.Dependency) bool {
	for _, e := range d.Transfers {
		if e.Kind == "trusted_html_wrapper" {
			return true
		}
	}
	return false
}

// pyAutoescapeOff is code that turns escaping off for a renderer: 'autoescape': False in
// the template settings of Django, autoescape=False for a Jinja environment.
var pyAutoescapeOff = regexp.MustCompile(`(?:['"]autoescape['"]\s*:|\bautoescape\s*=)\s*False\b`)

// rendererUnknown reports code of the project that changes how templates escape. It is
// read once for the scan.
func (f *pythonFlow) rendererUnknown() bool {
	s := f.set
	if !s.forms.rendererRead {
		s.forms.rendererRead = true
		for _, m := range s.modules {
			text := string(m.src)
			if strings.Contains(text, "jinja_env") || strings.Contains(text, "jinja_options") || strings.Contains(text, "select_jinja_autoescape") || pyAutoescapeOff.MatchString(text) {
				s.forms.rendererOff = true
				break
			}
		}
	}
	return s.forms.rendererOff
}

func pyStaticString(m *pythonModule, n *sitter.Node) (string, bool) {
	if text, ok := pyLiteral(m, n); ok {
		return text, true
	}
	if n != nil && n.Kind() == "binary_operator" && pyText(m, n.ChildByFieldName("operator")) == "+" {
		// The right side first, and no further when it is not a text: 'x' + a + a + ...
		// nests to the left, and reading the left side at each level was quadratic.
		b, bok := pyStaticString(m, n.ChildByFieldName("right"))
		if !bok {
			return "", false
		}
		a, aok := pyStaticString(m, n.ChildByFieldName("left"))
		return a + b, aok
	}
	return "", false
}

// Return the common context as well as the effective placement of each
// substitution. A response may embed rendered text in a script or URL.
func (f *pythonFlow) expressionContext(v pythonValue, fallback string) (string, []string) {
	contexts := map[string]bool{}
	var placements []string
	for i, d := range v.deps {
		context := fallback
		for _, e := range d.dep.Transfers {
			m := f.set.modules[e.Span.File]
			if m == nil {
				continue
			}
			n := m.tree.RootNode().NamedDescendantForByteRange(uint(e.Span.StartByte), uint(e.Span.EndByte))
			if n == nil {
				continue
			}
			if e.Kind == "string_interpolation" && n.Kind() == "interpolation" {
				for parent := n.Parent(); parent != nil; parent = parent.Parent() {
					if parent.Kind() == "string" {
						prefix := string(m.src[parent.StartByte():n.StartByte()])
						context = parse.HTMLOutputContext(prefix)
						break
					}
				}
			}
			if e.Kind == "expression" && n.Kind() == "binary_operator" {
				if prefix, ok := pyStaticString(m, n.ChildByFieldName("left")); ok && strings.Contains(prefix, "<") {
					context = parse.HTMLOutputContext(prefix)
				}
			}
		}
		if d.dep.OutputContext != "" {
			if placements == nil {
				placements = make([]string, len(v.deps))
			}
			if context == "html_text" || context == "html_attribute" && d.dep.OutputContext != "html_text" {
				context = d.dep.OutputContext
			}
			placements[i] = context
		}
		contexts[context] = true
	}
	if len(contexts) > 1 {
		return "mixed", placements
	}
	for c := range contexts {
		return c, placements
	}
	return fallback, placements
}
