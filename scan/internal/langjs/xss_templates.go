package langjs

import (
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *moduleSet) readText(file string) (analysis.Evidence, bool) {
	return s.texts().Read(file)
}

func (s *moduleSet) readBounded(file string, limit int64) (analysis.Evidence, bool) {
	return s.texts().ReadBounded(file, limit)
}

// texts returns the set's text sources, created on first use.
func (s *moduleSet) texts() *parse.TextSources {
	if s.text == nil {
		s.text = parse.NewObservedTextSources(s.root, s.inputs, "auxiliary_text")
	}
	return s.text
}

// viewFolder is the template folder that the settings of an application give.
type viewFolder struct {
	path  string // "" when the settings compute it
	fixed bool   // from the folder of the file, not from the one in which the application starts
	set   bool   // a setting names it; else it is the default one
}

// folderOfFile is a path from the folder of the file without a call.
var folderOfFile = regexp.MustCompile("^(?:__dirname\\s*\\+\\s*['\"]/?([\\w./-]+)['\"]|`\\$\\{__dirname\\}/([\\w./-]+)`)$")

// renderSettings returns the engine, the template folder in which the scanner reads pages itself,
// the folder for the search of a page that it does not read, and the calls.
func (f *flow) renderSettings() (string, string, viewFolder, []analysis.Evidence) {
	engine, views, folder := "", "views", viewFolder{path: "views"}
	var evidence []analysis.Evidence
	m := f.registration
	if m == nil {
		return "", "", viewFolder{}, nil
	}
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
		if fn == nil || fn.Kind() != "member_expression" || args == nil || args.NamedChildCount() < 2 {
			return
		}
		obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj == nil || prop == nil || !m.receivers[obj.Utf8Text(m.src)] || prop.Utf8Text(m.src) != "set" {
			return
		}
		key, _ := stringLiteral(args.NamedChild(0), m.src)
		switch key {
		case "view engine":
			engine, _ = stringLiteral(args.NamedChild(1), m.src)
			evidence = append(evidence, m.evidence("template_configuration", call))
		case "views":
			views, folder = readFolder(m, args.NamedChild(1))
			evidence = append(evidence, m.evidence("template_configuration", call))
		}
	})
	return engine, views, folder, evidence
}

// readFolder reads a template folder from a setting: for the pages that the scanner reads itself,
// "" when it does not read them there, and for the search of a page.
func readFolder(m *sourceModule, n *sitter.Node) (string, viewFolder) {
	if path, ok := stringLiteral(n, m.src); ok {
		return path, viewFolder{path, false, true}
	}
	if path, ok := staticPath(m, n); ok {
		return path, viewFolder{path, usesFolderOfFile(m, n), true}
	}
	folder := viewFolder{fixed: true, set: true}
	if at := folderOfFile.FindStringSubmatch(n.Utf8Text(m.src)); at != nil && !topLevelBinding(m, "__dirname") {
		folder.path = filepath.ToSlash(filepath.Join(filepath.Dir(m.file), at[1]+at[2]))
	}
	return "", folder
}

// folderOfSetting is the folder of the application itself: app.get('views').
var folderOfSetting = regexp.MustCompile(`^[\w$.]+\.get\(\s*['"]views['"]\s*\)$`)

// usesFolderOfFile reports a path.join that has the folder of the file in it. Without it the path
// starts in the folder in which the application is started.
func usesFolderOfFile(m *sourceModule, join *sitter.Node) bool {
	args := join.ChildByFieldName("arguments")
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		if args.NamedChild(i).Utf8Text(m.src) == "__dirname" {
			return true // staticPath reads no __dirname of the project
		}
	}
	return false
}

// applications counts the application objects that a file makes. A router has no settings.
func (m *sourceModule) applications() int {
	if m.applicationsRead {
		return m.applicationCount
	}
	m.applicationsRead = true
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn := call.ChildByFieldName("function")
		if fn == nil || !expressConstructor(m, fn) {
			return
		}
		if name := fn.Utf8Text(m.src); !strings.HasSuffix(name, "Router") && m.imports[name].name != "Router" {
			m.applicationCount++
		}
	})
	return m.applicationCount
}

func staticPath(m *sourceModule, n *sitter.Node) (string, bool) {
	if n == nil || n.Kind() != "call_expression" {
		return "", false
	}
	fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
	if fn == nil || fn.Kind() != "member_expression" || args == nil {
		return "", false
	}
	obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
	if obj == nil || prop == nil || prop.Utf8Text(m.src) != "join" {
		return "", false
	}
	imp, ok := m.imports[obj.Utf8Text(m.src)]
	if !ok || (imp.module != "path" && imp.module != "node:path") || shadowed(n, obj.Utf8Text(m.src), m.src) {
		return "", false
	}
	parts := []string{}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		arg := args.NamedChild(i)
		if arg.Utf8Text(m.src) == "__dirname" && !topLevelBinding(m, "__dirname") {
			parts = append(parts, filepath.Dir(m.file))
		} else if part, ok := stringLiteral(arg, m.src); ok {
			parts = append(parts, part)
		} else {
			return "", false
		}
	}
	return filepath.ToSlash(filepath.Join(parts...)), len(parts) > 0
}

// pageRoot is the template folder that the settings of the application of this route give for a
// page, or "" when they give none. A relative folder starts where the application is started:
// its package, or a folder on the way from there to the file with the settings. With a second
// application object in the file, or a second folder in the package of that file or of the route,
// the folder can belong to other routes, so none is established. An engine that gets the
// application uses its own folder, which counts instead when the same file names it.
func (f *flow) pageRoot(page string, folder viewFolder, hasSettings bool) string {
	if f.registration == nil {
		return ""
	}
	settings, of, engines := 0, map[string]bool{}, []engineCall{}
	for _, file := range []string{f.registration.file, f.module.file} {
		if dir := f.set.packageDir(file); !of[dir] {
			of[dir] = true
			// What a test sets up counts for a route of a test only.
			setup := f.set.pageSettings(pageScope{dir, parse.TestFile(f.module.file)})
			settings += setup.folders
			engines = append(engines, setup.engines...)
		}
	}
	if f.registration.applications() > 1 || len(engines) > 1 {
		return ""
	}
	own := len(engines) == 0 // the engine uses the folder of the application
	if !own {
		at := engines[0]
		if at.module != f.registration || at.folder == nil {
			return ""
		}
		own = folderOfSetting.MatchString(at.folder.Utf8Text(at.module.src))
		if !own {
			_, folder = readFolder(at.module, at.folder)
		}
	}
	if own && (!hasSettings || settings > 1 || settings == 1 && !folder.set) {
		return ""
	}
	if folder.fixed {
		return folder.path
	}
	top, found := f.set.packageDir(f.registration.file), ""
	for dir := path.Dir(f.registration.file); ; dir = path.Dir(dir) {
		if at := path.Join(dir, folder.path); f.set.pageFinder().InFolder(at, page) {
			if found != "" {
				return ""
			}
			found = at
		}
		if dir == top || dir == "." || dir == "/" {
			break
		}
	}
	if found == "" && folder.set {
		return path.Join(top, folder.path) // it has no such page, and no other folder counts
	}
	return found
}

func (f *flow) renderTemplate(call, args *sitter.Node) {
	if args == nil || args.NamedChildCount() < 2 {
		return
	}
	page, ok := stringLiteral(args.NamedChild(0), f.module.src)
	name := page
	engine, views, folder, config := f.renderSettings()
	// Not established: the source of the page goes with the record.
	root := f.pageRoot(page, folder, len(config) > 0)
	needsPage := false
	unknown := func() {
		shown, cut := f.pageSource(page, root, call, args.NamedChild(1))
		if needsPage && len(shown) == 0 {
			return
		}
		v := f.eval(args.NamedChild(1))
		if cut {
			v.gaps = append(slices.Clone(v.gaps), f.gap(analysis.PageSetupCut, "the page has more settings or helpers than a request shows", call))
		}
		f.recordXSS(f.module.evidence(analysis.TemplateRender, call), v, "unknown", "text/html", false, append(slices.Clone(config), shown...))
	}
	if !ok || views == "" {
		unknown()
		return
	}
	ext := strings.TrimPrefix(filepath.Ext(name), ".")
	if ext == "" {
		ext = engine
		name += "." + ext
	}
	file, found := f.set.readText(filepath.ToSlash(filepath.Join(views, name)))
	if !found {
		unknown()
		return
	}
	if !f.verifiedTemplateEngine(ext) {
		unknown()
		return
	}
	tags, ok := readTemplate(file.Text, ext)
	if !ok {
		needsPage = true // an engine without a reader: the page is all that the record has
		unknown()
		return
	}
	m := f.templateModule(file, tags)
	if m == nil {
		f.gaps = append(f.gaps, f.gap("template_parse_unresolved", "template expressions could not be parsed", call))
		unknown()
		return
	}
	if ext == "ejs" {
		tags.readLoop(m)
	}
	if !f.renderFields(m, file, tags, call, args.NamedChild(1), config) {
		unknown()
	}
}

// renderFields records each field of a page. The placement walk gives the
// context of a field from what the page writes before it. It returns false
// when an output has no expression in the syntax tree.
func (f *flow) renderFields(m *sourceModule, file analysis.Evidence, page templatePage, call, locals *sitter.Node, config []analysis.Evidence) bool {
	env, literals, bindings := f.templateLocals(m, locals)
	config = append(config, bindings...)
	var markup parse.HTMLPlacement
	cursor, complete := 0, true
	for _, tag := range page.tags {
		page.write(&markup, cursor, tag.start)
		cursor = tag.end
		if tag.kind == silentTag {
			continue
		}
		if tag.kind != outputTag {
			markup.Lose()
			continue
		}
		node := parse.NodeAt(m.tree.RootNode(), tag.from, tag.to)
		if node == nil {
			markup.Lose()
			complete = false
			f.gaps = append(f.gaps, f.gap("template_expression_unresolved", "template output expression is not resolved", call))
			continue
		}
		v := f.templateExpression(m, locals, node, env)
		context, limit := "", ""
		if page.ext == "pug" || page.ext == "jade" {
			context = pugOutputContext(file.Text[:tag.start])
		} else {
			placed := false
			if context, placed = markup.Context(); !placed {
				context, limit = parse.HTMLOutputContext(file.Text[:tag.start]), unplacedOutput
				if tag.escaped {
					limit = unplacedEscape
				}
			}
			f.writeField(&markup, page, tag, node, v, literals)
		}
		sink := parse.TextRange(file, tag.start, tag.end, "template_output")
		if limit != "" {
			v.gaps = append(slices.Clip(v.gaps), analysis.Gap{Kind: "render_protection_unresolved", Detail: limit, At: sink.Span})
		}
		extra := append(append([]analysis.Evidence{}, config...), f.module.evidence("template_render", call))
		extra = append(extra, parse.RenderMarkup(file, tag.start, tag.end))
		before := len(f.uses)
		f.recordXSS(sink, v, context, "text/html", tag.escaped, extra)
		if len(f.uses) > before && tag.escaped && requestRenderOptions(f, locals) {
			u := &f.uses[len(f.uses)-1]
			u.XSS.Protection = "unknown"
			u.XSS.ProtectionReason = "Escaped field syntax is observed, but the complete request object also controls render locals/options. Template selection and option effects are unresolved."
			u.Gaps = append(u.Gaps, f.gap("render_options_unresolved", "Request-controlled whole-object render locals can also supply template-engine options.", call))
		}
	}
	return complete
}

// writeField tells the placement walk what a field writes. Only a raw EJS
// output outside a loop writes the literal of a local: in a loop it can write
// it any number of times, and a parameter can have the same name.
func (f *flow) writeField(markup *parse.HTMLPlacement, page templatePage, tag templateTag, node *sitter.Node, v value, literals map[string]string) {
	name := page.text[tag.from:tag.to]
	text, known := literals[name]
	switch {
	case tag.escaped && (page.ext == "ejs" || f.handlebarsEscapes(name, node, v, known)):
		markup.Escaped()
	case known && page.ext == "ejs" && !tag.escaped && !tag.repeated && len(v.deps) == 0:
		markup.Text(text)
	default:
		markup.Lose()
	}
	if node.Kind() != "identifier" {
		clear(literals) // the expression can assign a local
	}
}

// handlebarsEscapes reports that a {{field}} writes its value escaped. A helper
// and a SafeString are not escaped, so the field must be a plain name or path
// that no helper of the project has. Its value must be a literal or a request
// value without a limit: a limit says that some code was not read. This decides
// the place of later fields, not the credit of the field itself (issue 804).
func (f *flow) handlebarsEscapes(name string, node *sitter.Node, v value, literal bool) bool {
	switch node.Kind() {
	case "identifier":
		if f.set.helperIndex(pageScope{f.set.packageDir(f.module.file), parse.TestFile(f.module.file)})[name] != nil {
			return false
		}
	case "member_expression":
	default:
		return false
	}
	return (literal || len(v.deps) > 0) && len(v.gaps) == 0 && !slices.ContainsFunc(v.deps, f.handlebarsSafeString)
}

// These limits also mark the record of a field until settleFields.
const (
	unplacedOutput = "The markup before this field does not establish where this value appears."
	unplacedEscape = "The markup before this field does not establish where this escaped value appears."
)

// settleFields decides the template fields without a known place, after the
// writes of stored values are linked. An encoder protects only in some places,
// so here none is credited. No place protects a raw value: it stays raw, in the
// context that the text of the page before it shows.
func settleFields(report *analysis.AnalysisReport) {
	for i := range report.Uses {
		u := &report.Uses[i]
		at := slices.IndexFunc(u.Gaps, func(g analysis.Gap) bool {
			return g.Detail == unplacedOutput || g.Detail == unplacedEscape
		})
		if at < 0 || u.XSS == nil {
			continue
		}
		limit, protection := u.Gaps[at].Detail, u.XSS.Protection
		if protection == "raw" || protection == "ineffective" || protection == "unknown" && limit == unplacedOutput {
			u.Gaps = slices.Delete(slices.Clone(u.Gaps), at, at+1)
			continue
		}
		u.XSS.OutputContext, u.XSS.Protection, u.XSS.Paths, u.XSS.ProtectionReason = "unknown", "unknown", nil, limit
	}
}

func requestRenderOptions(f *flow, locals *sitter.Node) bool {
	if locals.Kind() == "object" {
		for i := uint(0); i < locals.NamedChildCount(); i++ {
			if locals.NamedChild(i).Kind() == "spread_element" {
				return len(f.eval(locals.NamedChild(i)).deps) > 0
			}
		}
		return false
	}
	for _, dependency := range f.eval(locals).deps {
		if dependency.Source.Kind == "input_source" {
			return true
		}
	}
	return false
}

func pugOutputContext(prefix string) string {
	lines := strings.Split(prefix, "\n")
	current := lines[len(lines)-1]
	if open := strings.LastIndex(current, "("); open >= 0 {
		return parse.HTMLOutputContext("<x " + current[open+1:])
	}
	indent := len(current) - len(strings.TrimLeft(current, " \t"))
	for i := len(lines) - 2; i >= 0; i-- {
		line := lines[i]
		level := len(line) - len(strings.TrimLeft(line, " \t"))
		if strings.TrimSpace(line) == "" || level >= indent {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "script") {
			return "script"
		}
		if strings.HasPrefix(strings.TrimSpace(line), "style") {
			return "style"
		}
		break
	}
	if strings.HasPrefix(strings.TrimSpace(current), "script ") {
		return "script"
	}
	return "html_text"
}

func (f *flow) verifiedTemplateEngine(extension string) bool {
	verified := true
	m := f.registration
	if m == nil {
		return false
	}
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
		if fn == nil || fn.Kind() != "member_expression" || args == nil || args.NamedChildCount() < 2 {
			return
		}
		obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj == nil || prop == nil || !m.receivers[obj.Utf8Text(m.src)] || prop.Utf8Text(m.src) != "engine" {
			return
		}
		ext, _ := stringLiteral(args.NamedChild(0), m.src)
		if ext != extension {
			return
		}
		engine := args.NamedChild(1)
		name := strings.Split(engine.Utf8Text(m.src), ".")[0]
		imp, ok := m.imports[name]
		method := ""
		if engine.Kind() == "member_expression" {
			if prop := engine.ChildByFieldName("property"); prop != nil {
				method = prop.Utf8Text(m.src)
			}
		}
		verified = ok && !bindingReassigned(m, name) && !shadowed(call, name, m.src) &&
			((extension == "ejs" && ((imp.module == "ejs-locals" && engine.Kind() == "identifier") || (imp.module == "ejs" && (method == "__express" || method == "renderFile")))) ||
				(extension == "hbs" && imp.module == "hbs" && method == "__express") || (extension == "pug" && imp.module == "pug" && method == "renderFile"))
	})
	return verified
}
