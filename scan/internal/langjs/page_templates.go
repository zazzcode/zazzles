package langjs

import (
	"path/filepath"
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
	if s.pages == nil {
		s.pages = parse.NewPageTemplates(s.texts(), s.inputs)
	}
	dir := s.packageDir(f.module.file)
	page, near, ok := s.pages.Near(f.module.file, dir, name)
	if !ok {
		return nil
	}
	names, settings := f.localNames(locals), s.pageSettings(dir)
	out := s.pages.Source(near, page, names)
	// The settings can name a layout that writes values of the page too.
	for _, e := range settings {
		for _, m := range layoutSetting.FindAllStringSubmatch(e.Text, -1) {
			if layout, ok := s.pages.Find(near, m[1]); ok && !slices.ContainsFunc(out, func(o analysis.Evidence) bool { return o.Span.File == layout.Span.File }) {
				out = append(out, s.pages.Source(near, layout, names)...)
			}
		}
	}
	out = append(append(out, s.pageHelpers(dir, out, names)...), settings...)
	return append(out, f.module.evidence("render_binding", call))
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
	var files []string
	for file, m := range s.modules {
		if m != nil && m.tree != nil && s.packageDir(file) == dir && pageSetting.Match(m.src) {
			files = append(files, file)
		}
	}
	slices.Sort(files)
	out := []analysis.Evidence{}
	for _, file := range files {
		m := s.modules[file]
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

// settingsOwner is the module whose settings count for a page of this route: the one that
// registers it, or else the only module of the package that sets up its pages. An application
// that replaces the render call of the response has no settings that count.
func (f *flow) settingsOwner() *sourceModule {
	s, m := f.set, f.registration
	if m == nil {
		return nil
	}
	dir := s.packageDir(f.module.file)
	owner, ok := s.pageOwner[dir]
	if !ok {
		var owners []*sourceModule
		wrapped := false
		for file, other := range s.modules {
			if other == nil || other.tree == nil || filepath.Ext(file) == "" || s.packageDir(file) != dir {
				continue
			}
			wrapped = wrapped || renderReplaced.Match(other.src)
			if len(viewCalls(other, true)) > 0 {
				owners = append(owners, other)
			}
		}
		switch {
		case wrapped || len(owners) > 1:
		case len(owners) == 1:
			owner = owners[0]
		default:
			owner = m // no settings at all: the defaults of the framework count
		}
		if s.pageOwner == nil {
			s.pageOwner, s.renderWrapped = map[string]*sourceModule{}, map[string]bool{}
		}
		s.pageOwner[dir], s.renderWrapped[dir] = owner, wrapped
	}
	if owner == nil && !s.renderWrapped[dir] && len(viewCalls(m, false)) > 0 {
		return m
	}
	return owner
}

var renderReplaced = regexp.MustCompile(`\.render\s*=[^=]`)

// viewCall is app.set(name, value) for the pages, or app.engine(extension, function).
type viewCall struct {
	method, key string
	value, call *sitter.Node
}

// viewCalls lists the calls of a module that set up its pages. With anywhere, the receiver
// can be any name that the module gives to an application inside a function.
func viewCalls(m *sourceModule, anywhere bool) (out []viewCall) {
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
		if fn == nil || fn.Kind() != "member_expression" || args == nil || args.NamedChildCount() < 2 {
			return
		}
		obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj == nil || prop == nil || obj.Kind() != "identifier" || !m.receivers[obj.Utf8Text(m.src)] && !(anywhere && constructsApplication(m, call, obj)) {
			return
		}
		key, _ := stringLiteral(args.NamedChild(0), m.src)
		method := prop.Utf8Text(m.src)
		if method == "engine" || method == "set" && (key == "views" || key == "view engine") {
			out = append(out, viewCall{method, strings.TrimPrefix(key, "."), args.NamedChild(1), call})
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
	used := parse.NamesUsed(page)
	found := map[string][]analysis.Evidence{}
	for file, m := range s.modules {
		if m == nil || m.tree == nil || s.packageDir(file) != dir || !helperFile.Match(m.src) {
			continue
		}
		add := func(name, fn *sitter.Node) {
			if name == nil || fn == nil {
				return
			}
			n := strings.Trim(name.Utf8Text(m.src), `"'`)
			if slices.Contains(used, n) && !slices.Contains(locals, n) {
				found[n] = append(found[n], m.evidence("helper_definition", fn))
			}
		}
		walkHelpers(m, m.tree.RootNode(), add)
	}
	var out []analysis.Evidence
	for _, name := range used {
		if defs := found[name]; len(defs) == 1 && len(out) < maxPageHelpers {
			out = append(out, defs[0])
		}
	}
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
