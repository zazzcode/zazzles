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
var pythonJinjaTag = regexp.MustCompile(`(?s)\{%\s*(.*?)\s*%\}`)

func (f *pythonFlow) recordXSS(sink analysis.Evidence, v pythonValue, context string, extra []analysis.Evidence) {
	if len(v.deps) == 0 {
		return
	}
	if context == "html_text" {
		context = f.expressionContext(v, context)
	}
	v.gaps = append(v.gaps, f.guardGaps(v)...)
	deps := []analysis.Dependency{}
	paths := []analysis.XSSPath{}
	hasRaw, hasUnknown := false, false
	stored := false
	for _, d := range v.deps {
		p := d.protection
		if p == "text_encoded" {
			if context == "html_text" {
				p = "encoded"
			} else {
				p = "unknown"
			}
		}
		if p == "numeric" || p == "non_content" {
			p = "encoded"
		}
		if (p == "encoded" || p == "sanitized") && context != "html_text" && context != "html_attribute" {
			p = "unknown"
		}
		if p == "" {
			p = "raw"
		}
		hasRaw = hasRaw || p == "raw"
		hasUnknown = hasUnknown || p == "unknown"
		stored = stored || d.dep.StorageKey != ""
		deps = append(deps, d.dep)
		paths = append(paths, analysis.XSSPath{Dependency: len(deps) - 1, Protection: p})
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

// inlineTemplate reads arguments once. The compiler and the HTML reader
// must see the same source, independent of keyword order and unpacking.
func (f *pythonFlow) inlineTemplate(n, fn *sitter.Node, nodes []*sitter.Node, values []pythonValue, all pythonValue, keywords []*sitter.Node, named []pythonValue) {
	m := f.module
	var source *sitter.Node
	var v pythonValue
	locals := map[string]pythonValue{}
	unresolved := false
	for i, node := range nodes {
		switch {
		case node.IsExtra():
		case node.Kind() == "dictionary_splat":
			ctx := values[i]
			open := !f.inlineMapping(node, ctx)
			unresolved = unresolved || open
			for name, value := range ctx.fields {
				if open {
					value.unknown = true
				}
				locals[name] = value
			}
		case node.Kind() == "list_splat":
			// Keep the earlier broad source flow when the first argument
			// is expanded from a sequence.
			unresolved = true
			if source == nil {
				source, v = node, values[i]
			}
		case source == nil:
			source, v = node, values[i]
		}
	}
	for i, node := range keywords {
		key := pyText(m, node.Parent().ChildByFieldName("name"))
		if key == "source" {
			source, v = node, named[i]
		} else {
			locals[key] = named[i]
		}
	}
	if source == nil {
		if value, ok := locals["source"]; ok {
			source, v = n, value
			delete(locals, "source")
		}
	}
	if unresolved || source == nil {
		f.keepGaps([]analysis.Gap{f.gap("template_binding_unresolved", "Inline template argument mapping is not resolved", n)})
	}
	if source == nil {
		return
	}
	f.interpreterOperation(n, fn, []*sitter.Node{source}, []pythonValue{v})
	if len(v.deps) > 0 {
		f.recordXSS(m.evidence("template_source", source), v, "html_text", []analysis.Evidence{m.evidence("render_binding", n)})
	} else if v.unnamed != nil {
		// The template comes from a name whose value is not known, and it decides whether
		// the page escapes its data. A number or no content holds no markup in any template.
		all.deps = slices.DeleteFunc(slices.Clone(all.deps), func(d pythonDep) bool {
			return d.protection == "numeric" || d.protection == "non_content"
		})
		page := pyProtect(all, "unknown")
		page.gaps = append(slices.Clone(page.gaps), *v.unnamed)
		f.recordXSS(m.evidence("template_source", source), page, "unknown", []analysis.Evidence{m.evidence("render_binding", n)})
	} else if v.constant {
		file := m.evidence("inline_template", source)
		file.Text = v.literal
		f.templateOutputs(n, file, locals, true)
	}
}

// inlineMapping requires a visible set of string keys. Keep available
// fields even when an unpacked or computed key leaves the mapping open.
func (f *pythonFlow) inlineMapping(splat *sitter.Node, v pythonValue) bool {
	if v.fields == nil || v.unknown || len(v.gaps) > 0 {
		return false
	}
	n := splat.NamedChild(0)
	if n != nil && n.Kind() == "identifier" {
		n = f.module.inlineDefinition(n)
		if n == nil || f.module.inlineMapChanges(n) {
			return false
		}
	}
	if n == nil || n.Kind() != "dictionary" {
		return false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		item := n.NamedChild(i)
		if item.IsExtra() {
			continue
		}
		if key, ok := pyLiteral(f.module, pyField(item, "key")); !ok || strings.Contains(key, "\\") {
			return false
		}
	}
	return true
}

// inlineScope starts lookup where the expression runs. A parameter name
// belongs to its function, but its default uses the defining namespace.
// Resolve this before grouping references to a mapping by scope.
func inlineScope(n *sitter.Node) *sitter.Node {
	for child := n; child != nil; {
		p := child.Parent()
		if p == nil {
			return nil
		}
		switch p.Kind() {
		case "function_definition", "lambda", "class_definition":
			return p
		case "default_parameter", "typed_default_parameter":
			if sameNode(child, pyField(p, "value")) {
				child = scopeAround(p)
				continue
			}
		}
		child = p
	}
	return nil
}

// inlineDefinition returns the single dictionary assigned to this
// lexical binding. A use in a child can refer to the same dictionary,
// but a parameter or local assignment in that child hides it.
func (m *pythonModule) inlineDefinition(id *sitter.Node) *sitter.Node {
	name := pyText(m, id)
	for scope := inlineScope(id); ; scope = inlineScope(scope) {
		var places []*sitter.Node
		if scope == nil {
			places = m.bindingsIn(nil, name)
		} else {
			if scope.Kind() == "class_definition" {
				continue
			}
			var global bool
			places, global = m.boundIn(scope, name)
			if global {
				return nil
			}
		}
		var definition *sitter.Node
		for _, at := range places {
			if at.Kind() == "dictionary_splat" {
				continue
			}
			if definition != nil || at.Kind() != "assignment" || pyText(m, pyField(at, "left")) != name {
				return nil
			}
			definition = pyField(at, "right")
			if definition == nil || definition.Kind() != "dictionary" {
				return nil
			}
		}
		if definition != nil || scope == nil {
			return definition
		}
	}
}

// Index escaping and mutable references by their definition. Within one
// scope a name has the same binding at all these uses.
func (m *pythonModule) inlineMapChanges(definition *sitter.Node) bool {
	if m.inlineMapOpen == nil {
		m.inlineMapOpen = map[uintptr]bool{}
		type local struct {
			scope uintptr
			name  string
		}
		seen := map[local]bool{}
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() != "identifier" {
				return
			}
			p := n.Parent()
			if p == nil || p.Kind() == "dictionary_splat" ||
				p.Kind() == "assignment" && sameNode(pyField(p, "left"), n) ||
				p.Kind() == "attribute" && sameNode(pyField(p, "attribute"), n) ||
				p.Kind() == "keyword_argument" && sameNode(pyField(p, "name"), n) ||
				pyTableRead(m, n, false) {
				return
			}
			key := local{name: pyText(m, n)}
			if scope := inlineScope(n); scope != nil {
				key.scope = scope.Id()
			}
			if !seen[key] {
				seen[key] = true
				if def := m.inlineDefinition(n); def != nil {
					m.inlineMapOpen[def.Id()] = true
				}
			}
		})
	}
	return m.inlineMapOpen[definition.Id()]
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
			if file.Kind == "inline_template" && hasSplat(call.ChildByFieldName("arguments")) {
				f.keepGaps([]analysis.Gap{f.gap("template_binding_unresolved", "Inline template argument mapping is not resolved", call)})
			}
			f.report.Gaps = append(f.report.Gaps, analysis.Gap{Kind: "template_binding_unresolved", Detail: "No supported render-local/loop/global binding for " + keys[0], At: parse.TextRange(file, match[0], match[1], "template_output").Span})
			continue
		}
		for _, key := range keys[1:] {
			v = f.projectValue(v, key, call)
		}
		if len(v.deps) == 0 {
			continue
		}
		escaped := auto
		markedSafe, force := false, false
		for _, d := range v.deps {
			markedSafe = markedSafe || pythonMarkupPath(d.dep)
		}
		stack := []bool{}
		unsupported := false
		context := parse.HTMLOutputContext(file.Text[:match[0]])
		for _, tag := range pythonJinjaTag.FindAllStringSubmatch(file.Text[:match[0]], -1) {
			command := pyTagCommand(tag[1])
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
				if c, ok := f.parentContext(command, file.Text, match[0]); ok {
					context = c
				} else {
					unsupported = true
				}
			case strings.HasPrefix(command, "include ") || strings.HasPrefix(command, "macro ") || strings.HasPrefix(command, "set "):
				unsupported = true
			}
		}
		for _, filter := range parts[1:] {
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
		markup := parse.RenderMarkup(file, match[0], match[1])
		sourceContext := file
		sink := parse.TextRange(file, match[0], match[1], "template_output")
		if file.Kind == "inline_template" {
			// The expression can be named or unpacked. Its original span
			// remains the evidence even when the text was read elsewhere.
			sourceContext.Text = string(f.module.src[file.Span.StartByte:file.Span.EndByte])
			sink, markup = sourceContext, sourceContext
			sink.Kind, markup.Kind = "template_output", "render_markup_context"
		}
		f.outputEscapes = escaped && !unsupported && !configUnknown
		f.recordXSS(sink, v, context, []analysis.Evidence{f.module.evidence("render_binding", call), markup, sourceContext})
		f.outputEscapes = false
	}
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
func (f *pythonFlow) expressionContext(v pythonValue, fallback string) string {
	contexts := map[string]bool{}
	for _, d := range v.deps {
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
		contexts[context] = true
	}
	if len(contexts) > 1 {
		return "mixed"
	}
	for c := range contexts {
		return c
	}
	return fallback
}
