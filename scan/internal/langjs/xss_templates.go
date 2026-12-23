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

var ejsOutput = regexp.MustCompile(`<%([=-])\s*([\s\S]*?)\s*[-_]?%>`)
var handlebarsOutput = regexp.MustCompile(`\{\{(\{?)([^{}]+)\}\}\}?`)
var pugOutput = regexp.MustCompile(`([!#])\{([^}]+)\}`)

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
			if path, ok := stringLiteral(args.NamedChild(1), m.src); ok {
				views, folder = path, viewFolder{path, false, true}
			} else if path, ok := staticPath(m, args.NamedChild(1)); ok {
				views, folder = path, viewFolder{path, usesFolderOfFile(m, args.NamedChild(1)), true}
			} else {
				views, folder = "", viewFolder{fixed: true, set: true}
				if at := folderOfFile.FindStringSubmatch(args.NamedChild(1).Utf8Text(m.src)); at != nil && !topLevelBinding(m, "__dirname") {
					folder.path = filepath.ToSlash(filepath.Join(filepath.Dir(m.file), at[1]+at[2]))
				}
			}
			evidence = append(evidence, m.evidence("template_configuration", call))
		}
	})
	return engine, views, folder, evidence
}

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
func applications(m *sourceModule) (n int) {
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn := call.ChildByFieldName("function")
		if fn == nil || !expressConstructor(m, fn) {
			return
		}
		if name := fn.Utf8Text(m.src); !strings.HasSuffix(name, "Router") && m.imports[name].name != "Router" {
			n++
		}
	})
	return n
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
// the folder can belong to other routes, and an engine can have a folder of its own, so none is
// established.
func (f *flow) pageRoot(page string, folder viewFolder) string {
	settings, of := 0, map[string]bool{}
	for _, file := range []string{f.registration.file, f.module.file} {
		if dir := f.set.packageDir(file); !of[dir] {
			of[dir] = true
			setup := f.set.pageSettings(pageScope{dir, parse.TestFile(file)})
			if setup.engine {
				return ""
			}
			settings += setup.folders
		}
	}
	if settings > 1 || settings == 1 && !folder.set || applications(f.registration) > 1 {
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
	root := ""
	if len(config) > 0 {
		root = f.pageRoot(page, folder)
	}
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
	pattern := ejsOutput
	switch ext {
	case "ejs":
	case "hbs", "handlebars":
		pattern = handlebarsOutput
	case "pug", "jade":
		pattern = pugOutput
	default:
		needsPage = true // an engine without a reader: the page is all that the record has
		unknown()
		return
	}
	m := f.templateModule(file, ext)
	if m == nil {
		f.gaps = append(f.gaps, f.gap("template_parse_unresolved", "template expressions could not be parsed", call))
		unknown()
		return
	}
	env, bindings := f.templateLocals(m, args.NamedChild(1))
	config = append(config, bindings...)
	for _, match := range pattern.FindAllStringSubmatchIndex(file.Text, -1) {
		mode := file.Text[match[2]:match[3]]
		raw := file.Text[match[4]:match[5]]
		expression := strings.TrimSpace(raw)
		if expression == "else" || strings.HasPrefix(expression, "#") || strings.HasPrefix(expression, "/") {
			continue
		}
		start := match[4] + len(raw) - len(strings.TrimLeft(raw, " \t\r\n"))
		end := start + len(expression)
		node := parse.NodeAt(m.tree.RootNode(), start, end)
		if node == nil {
			f.gaps = append(f.gaps, f.gap("template_expression_unresolved", "template output expression is not resolved", call))
			continue
		}
		v := f.templateExpression(m, args.NamedChild(1), node, env)
		escaped := (ext == "ejs" && mode == "=") || ((ext == "hbs" || ext == "handlebars") && mode == "") || ((ext == "pug" || ext == "jade") && mode == "#")
		context := parse.HTMLOutputContext(file.Text[:match[0]])
		if ext == "pug" || ext == "jade" {
			context = pugOutputContext(file.Text[:match[0]])
		}
		sink := parse.TextRange(file, match[0], match[1], "template_output")
		extra := append(append([]analysis.Evidence{}, config...), f.module.evidence("template_render", call))
		extra = append(extra, parse.RenderMarkup(file, match[0], match[1]))
		before := len(f.uses)
		f.recordXSS(sink, v, context, "text/html", escaped, extra)
		if len(f.uses) > before && escaped && requestRenderOptions(f, args.NamedChild(1)) {
			u := &f.uses[len(f.uses)-1]
			u.XSS.Protection = "unknown"
			u.XSS.ProtectionReason = "Escaped field syntax is observed, but the complete request object also controls render locals/options. Template selection and option effects are unresolved."
			u.Gaps = append(u.Gaps, f.gap("render_options_unresolved", "Request-controlled whole-object render locals can also supply template-engine options.", call))
		}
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
