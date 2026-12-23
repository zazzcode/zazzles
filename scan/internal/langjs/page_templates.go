package langjs

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The page that a render call names is often set up far from the route: the main file sets the
// folder and the engine, or the code wraps the render call itself. When the reader can not
// establish what the page does with a value, it adds the source of the page and the lines that
// set up its engine to the record, and the decision step asks about them
// (judge/render_output.go).

const maxTemplateSettings = 8

// pageSetting is a line that sets up templates or their escaping.
var pageSetting = regexp.MustCompile(`(?i)view engine|['"]views['"]|autoescape|noEscape|\.engine\(|setViewEngine|setBaseViewsDir|registerHelper|SafeString|\.configure\(|\.setDefaults\(`)

// pageSource returns the evidence of the page that this render call names, or nothing.
// The call is the binding: it is a call of the response of a known route, and it names a page
// that exists.
func (f *flow) pageSource(name string, call, locals *sitter.Node) []analysis.Evidence {
	if name == "" {
		return nil
	}
	s := f.set
	dir := s.packageDir(f.module.file)
	page, near, ok := s.pageNamed(f.module.file, dir, name)
	if !ok {
		return nil
	}
	names, settings := f.localNames(locals), s.pageSettings(dir)
	out := s.pages.Source(near, dir, page, names)
	// The settings can name a layout that writes values of the page too.
	for _, e := range settings {
		for _, m := range layoutSetting.FindAllStringSubmatch(e.Text, -1) {
			if layout, _, ok := s.pages.Near(near+"/-", dir, m[1]); ok && !slices.ContainsFunc(out, func(o analysis.Evidence) bool { return o.Span.File == layout.Span.File }) {
				out = append(out, s.pages.Source(near, dir, layout, names)...)
			}
		}
	}
	out = append(append(out, s.pageHelpers(dir, out, names)...), settings...)
	return append(out, f.module.evidence("render_binding", call))
}

// viewSetup is what the modules of one package say about the place of its pages.
type viewSetup struct {
	folders, engines []string
	open             bool // a folder is set to a value that is not known
}

func (s *moduleSet) viewSetupOf(dir string) *viewSetup {
	if found := s.viewSetups[dir]; found != nil {
		return found
	}
	v := &viewSetup{}
	add := func(list *[]string, item string) {
		if !slices.Contains(*list, item) {
			*list = append(*list, item)
		}
	}
	for _, file := range s.pageFiles(dir) {
		m := s.modules[file]
		for _, c := range viewCalls(m) {
			text, literal := stringLiteral(c.value, m.src)
			switch {
			case c.key == "view engine" && literal:
				add(&v.engines, strings.TrimPrefix(text, "."))
			case c.key == "view engine":
				add(&v.engines, "")
			case literal: // relative to the folder where the application starts
				add(&v.folders, path.Join(dir, text))
				add(&v.folders, path.Clean(text))
			default:
				if folder, ok := staticPath(m, c.value); ok {
					add(&v.folders, path.Clean(folder))
				} else {
					v.open = true
				}
			}
		}
	}
	if s.viewSetups == nil {
		s.viewSetups = map[string]*viewSetup{}
	}
	s.viewSetups[dir] = v
	return v
}

// pageFiles are the modules of one package that can set up pages, sorted. What a test sets up
// says nothing about the application.
func (s *moduleSet) pageFiles(dir string) (out []string) {
	for file, m := range s.modules {
		if m != nil && m.tree != nil && s.packageDir(file) == dir && !parse.TestFile(file) && (pageSetting.Match(m.src) || renderReplaced.Match(m.src)) {
			out = append(out, file)
		}
	}
	slices.Sort(out)
	return out
}

// pageNamed returns the page that a call in file names, and the folder where the search for its
// parts starts. The settings of the package narrow the search, and are never a fact about the
// page: they can belong to another application of the package, so a file in the default folder
// counts beside them, and two files give none.
func (s *moduleSet) pageNamed(file, dir, name string) (analysis.Evidence, string, bool) {
	if s.pages == nil {
		s.pages = parse.NewPageTemplates(s.texts(), s.inputs)
	}
	v := s.viewSetupOf(dir)
	if path.Ext(name) == "" && len(v.engines) == 1 && v.engines[0] != "" {
		name += "." + v.engines[0]
	}
	if len(v.folders) == 0 || v.open {
		return s.pages.Near(file, dir, name)
	}
	found, folder := "", ""
	for _, at := range append(slices.Clone(v.folders), path.Join(dir, "views")) {
		page := path.Join(at, name)
		if !s.pages.Has(page) || page == found {
			continue
		}
		if found != "" {
			return analysis.Evidence{}, "", false
		}
		found, folder = page, at
	}
	if found == "" {
		// The folders are not the ones of this application: only a name that one page has counts.
		page, ok := s.pages.Find(dir, name)
		return page, path.Dir(page.Span.File), ok
	}
	page, ok := s.pages.Find("", found)
	return page, folder, ok
}

// layoutSetting names the page around every page in the settings of an engine.
var layoutSetting = regexp.MustCompile(`(?i)layout['"]?\s*[:,]\s*['"]([\w./-]+)['"]`)

// localNames are the names that the page gets.
func (f *flow) localNames(locals *sitter.Node) []string {
	var names []string
	if locals == nil || locals.Kind() != "object" {
		return nil
	}
	for i := uint(0); i < locals.NamedChildCount(); i++ {
		p := locals.NamedChild(i)
		if key := p.ChildByFieldName("key"); key != nil {
			names = append(names, strings.Trim(key.Utf8Text(f.module.src), `"'`))
		} else if p.Kind() == "shorthand_property_identifier" {
			names = append(names, p.Utf8Text(f.module.src))
		}
	}
	return names
}

// pageSettings returns the calls of one package that set up templates, in file order.
func (s *moduleSet) pageSettings(dir string) []analysis.Evidence {
	if found, ok := s.pageSetup[dir]; ok {
		return found
	}
	out := []analysis.Evidence{}
	for _, file := range s.pageFiles(dir) {
		m := s.modules[file]
		if renderReplaced.Match(m.src) {
			walkReplacedRender(m, m.tree.RootNode(), func(n *sitter.Node) {
				if len(out) < maxTemplateSettings {
					out = append(out, m.evidence(analysis.TemplateSetting, n))
				}
			})
		}
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
			if fn == nil || args == nil || len(out) >= maxTemplateSettings || args.EndByte()-args.StartByte() > 600 {
				return
			}
			if prop := fn.ChildByFieldName("property"); prop != nil {
				fn = prop
			}
			if pageSetting.MatchString("." + string(m.src[fn.StartByte():args.EndByte()])) {
				out = append(out, m.evidence(analysis.TemplateSetting, call))
			}
		})
	}
	if s.pageSetup == nil {
		s.pageSetup = map[string][]analysis.Evidence{}
	}
	s.pageSetup[dir] = out
	return out
}

// renderReplaced finds a file that can give the response a render function of its own.
var renderReplaced = regexp.MustCompile(`\.render\s*=[^=]`)

const maxReplacedRender = 1500

// walkReplacedRender gives each function that replaces the render function of a response that a
// function gets as a parameter: it can change the values on their way to the page.
func walkReplacedRender(m *sourceModule, n *sitter.Node, add func(*sitter.Node)) {
	if n.Kind() == "assignment_expression" {
		left := n.ChildByFieldName("left")
		if left != nil && left.Kind() == "member_expression" && left.ChildByFieldName("property").Utf8Text(m.src) == "render" {
			name := left.ChildByFieldName("object").Utf8Text(m.src)
			for at := n.Parent(); at != nil; at = at.Parent() {
				params := at.ChildByFieldName("parameters")
				if params == nil || !slices.Contains(templateWord.FindAllString(params.Utf8Text(m.src), -1), name) {
					continue
				}
				if at.EndByte()-at.StartByte() <= maxReplacedRender {
					add(at)
				} else {
					add(n)
				}
				break
			}
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		walkReplacedRender(m, n.NamedChild(i), add)
	}
}

var templateWord = regexp.MustCompile(`[\w$]+`)

// viewCall is app.set(name, value) for the pages.
type viewCall struct {
	key   string
	value *sitter.Node
}

// viewCalls lists the calls of a module that set the folder and the engine of its pages. The
// receiver can be any name that the module gives to an application, inside a function too.
func viewCalls(m *sourceModule) (out []viewCall) {
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
		if fn == nil || fn.Kind() != "member_expression" || args == nil || args.NamedChildCount() < 2 {
			return
		}
		obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj == nil || prop == nil || obj.Kind() != "identifier" || !m.receivers[obj.Utf8Text(m.src)] && !constructsApplication(m, call, obj) {
			return
		}
		key, _ := stringLiteral(args.NamedChild(0), m.src)
		if prop.Utf8Text(m.src) == "set" && (key == "views" || key == "view engine") {
			out = append(out, viewCall{key, args.NamedChild(1)})
		}
	})
	return out
}

// constructsApplication reports a name that a function binds once to a new application.
func constructsApplication(m *sourceModule, at, name *sitter.Node) bool {
	v := definitionAt(m, at, name.Utf8Text(m.src))
	if v == nil || v.Kind() != "call_expression" || bindingReassigned(m, name.Utf8Text(m.src)) {
		return false
	}
	fn := v.ChildByFieldName("function")
	return fn != nil && expressConstructor(m, fn)
}

// helperFile is a file that gives helpers or filters to templates.
var helperFile = regexp.MustCompile(`SafeString|registerHelper|addFilter|addGlobal|setFilter|\bhelpers\b|\bfilters\b|\.locals\b`)

const maxPageHelpers = 6

// pageHelpers returns the code of the helpers of the project that the page uses. A name that
// two definitions have, or that the call hands to the page itself, shows none: the code of
// the wrong helper would answer the question.
func (s *moduleSet) pageHelpers(dir string, page []analysis.Evidence, locals []string) []analysis.Evidence {
	defined := s.helperIndex(dir)
	var out []analysis.Evidence
	for _, name := range parse.NamesUsed(page) {
		if defs := defined[name]; len(defs) == 1 && !slices.Contains(locals, name) && len(out) < maxPageHelpers {
			out = append(out, defs[0].module.evidence("helper_definition", defs[0].node))
		}
	}
	return out
}

// helperDefinition is a function that a template can call under a name.
type helperDefinition struct {
	module *sourceModule
	node   *sitter.Node
}

// helperIndex lists the helpers of a package by name, read once: a package can have hundreds of
// pages.
func (s *moduleSet) helperIndex(dir string) map[string][]helperDefinition {
	if found, ok := s.helpersOf[dir]; ok {
		return found
	}
	out := map[string][]helperDefinition{}
	for file, m := range s.modules {
		if m == nil || m.tree == nil || s.packageDir(file) != dir || !helperFile.Match(m.src) {
			continue
		}
		walkHelpers(m, m.tree.RootNode(), func(name, fn *sitter.Node) {
			if name != nil && fn != nil {
				n := strings.Trim(name.Utf8Text(m.src), `"'`)
				out[n] = append(out[n], helperDefinition{m, fn})
			}
		})
	}
	if s.helpersOf == nil {
		s.helpersOf = map[string]map[string][]helperDefinition{}
	}
	s.helpersOf[dir] = out
	return out
}

// walkHelpers gives each function with the name under which a template can call it.
func walkHelpers(m *sourceModule, n *sitter.Node, add func(name, fn *sitter.Node)) {
	isFunction := func(n *sitter.Node) bool {
		return n != nil && (n.Kind() == "arrow_function" || n.Kind() == "function_expression" || n.Kind() == "function")
	}
	switch n.Kind() {
	case "function_declaration", "method_definition":
		add(n.ChildByFieldName("name"), n)
	case "pair":
		if isFunction(n.ChildByFieldName("value")) {
			add(n.ChildByFieldName("key"), n)
		}
	case "variable_declarator":
		if isFunction(n.ChildByFieldName("value")) {
			add(n.ChildByFieldName("name"), n)
		}
	case "call_expression":
		// engine.registerHelper('name', function)
		if args := n.ChildByFieldName("arguments"); args != nil && args.NamedChildCount() >= 2 && args.NamedChild(0).Kind() == "string" && isFunction(args.NamedChild(1)) {
			add(args.NamedChild(0), n)
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		walkHelpers(m, n.NamedChild(i), add)
	}
}

// passedImports are the import lines of the packages whose functions the values pass on
// their way. The name of a cleaner says little without the package that it comes from.
func (f *flow) passedImports(deps []analysis.Dependency) []analysis.Evidence {
	var out []analysis.Evidence
	for _, d := range deps {
		for _, t := range d.Transfers {
			m := f.set.modules[t.Span.File]
			if t.Kind != "call_argument_dependency" || m == nil || m.tree == nil {
				continue
			}
			if _, code := lang.Detect(t.Span.File); !code {
				continue // a template has the imports of its application, whose lines are not in it
			}
			for _, e := range m.importLine(parse.NodeAt(m.tree.RootNode(), t.Span.StartByte, t.Span.EndByte)) {
				if !slices.ContainsFunc(out, func(o analysis.Evidence) bool { return o.Span == e.Span }) {
					out = append(out, e)
				}
			}
		}
	}
	return out
}
