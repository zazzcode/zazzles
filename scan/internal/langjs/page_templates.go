package langjs

import (
	"maps"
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

const (
	maxTemplateSettings = 12
	maxSettingSource    = 4000
	maxPageHelpers      = 12
)

// pageSetting is a word of a call that sets up templates or their escaping, and otherSetting
// one that can do so or belong to something else. The helpers that a page uses are found by
// their name (pageHelpers).
var pageSetting = regexp.MustCompile(`(?i)\.set\(\s*['"](?:view engine|views)['"]|autoescape|noEscape|\.engine\(|setViewEngine|setBaseViewsDir`)
var otherSetting = regexp.MustCompile(`\.configure\(|\.setDefaults\(`)

func (s *moduleSet) pageFinder() *parse.PageTemplates {
	if s.pages == nil {
		s.pages = parse.NewPageTemplates(s.texts(), s.inputs)
	}
	return s.pages
}

// pageSource returns the evidence of the page that this render call names, or nothing, and
// whether a limit cut a setting or a helper of it. root is the template folder that the settings
// of this route give, or "".
// The call is the binding: it is a call of the response of a known route, and it names a page
// that exists.
func (f *flow) pageSource(name, root string, call, locals *sitter.Node) (out []analysis.Evidence, cut bool) {
	if name == "" {
		return nil, false
	}
	s := f.set
	dir := s.packageDir(f.module.file)
	in := parse.PageSearch{From: f.module.file, Top: dir, Root: root}
	page, folder, ok := s.pageFinder().Page(in, name)
	if !ok {
		return nil, false
	}
	out, cut = s.pageEvidence(in, folder, page, f.localNames(locals))
	return append(out, f.module.evidence("render_binding", call)), cut
}

// pageEvidence is a page with its parts and its layout, the helpers that it uses and the settings,
// and whether a limit cut one of the last two. names are those of the values that it gets.
func (s *moduleSet) pageEvidence(in parse.PageSearch, folder string, page analysis.Evidence, names []string) (out []analysis.Evidence, cut bool) {
	of := pageScope{in.Top, parse.TestFile(in.From)}
	settings := s.pageSettings(of)
	out = s.pages.Source(in, folder, page, names)
	// The settings can name a layout that writes values of the page too. It counts in the folder
	// of this page: another application has a layout of its own.
	for _, e := range settings.shown {
		for _, m := range layoutSetting.FindAllStringSubmatch(e.Text, -1) {
			if layout, _, ok := s.pages.Page(parse.PageSearch{From: in.From, Top: folder}, m[1]); ok && !slices.ContainsFunc(out, func(o analysis.Evidence) bool { return o.Span.File == layout.Span.File }) {
				out = append(out, s.pages.Source(in, folder, layout, names)...)
			}
		}
	}
	helpers, more := s.pageHelpers(of, out, names)
	return append(append(out, helpers...), settings.shown...), more || settings.cut
}

// pageScope is a package. What a test sets up says nothing about the application, except when
// the route itself is in such a folder.
type pageScope struct {
	dir   string
	tests bool
}

func (s *moduleSet) inScope(of pageScope, file string, m *sourceModule) bool {
	return m != nil && m.tree != nil && s.packageDir(file) == of.dir && (of.tests || !parse.TestFile(file))
}

// pageSetup is what sets up the pages of a package. cut says that a limit left something out.
type pageSetup struct {
	shown []analysis.Evidence
	cut   bool
	// folders counts the settings of a template folder. A second one can belong to an application
	// inside this one, so then no folder is established for a route.
	folders int
	// engines are the calls that hand the application to a template engine. The engine then uses
	// the folder of that call and not the one of the application.
	engines []engineCall
}

// engineCall hands an application to a template engine. folder is the argument that can name the
// folder of the engine, or nil.
type engineCall struct {
	module *sourceModule
	folder *sitter.Node
}

var engineWord = regexp.MustCompile(`\bexpress\b['"]?\s*[:(]`)

// engineCalls lists the calls of a file that hand it an application: engine.configure('folder',
// {express: app}) and environment.express(app). An imported name is a package and no application.
func engineCalls(m *sourceModule) (out []engineCall) {
	if !engineWord.Match(m.src) {
		return nil
	}
	application := func(n *sitter.Node) bool {
		return n != nil && (n.Kind() == "member_expression" || n.Kind() == "identifier" && m.imports[n.Utf8Text(m.src)].module == "")
	}
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
		if fn == nil || args == nil || args.NamedChildCount() == 0 {
			return
		}
		if prop := fn.ChildByFieldName("property"); prop != nil && prop.Utf8Text(m.src) == "express" && application(args.NamedChild(0)) {
			out = append(out, engineCall{m, nil})
		}
		for i := uint(0); i < args.NamedChildCount(); i++ {
			options := args.NamedChild(i)
			for k := uint(0); options.Kind() == "object" && k < options.NamedChildCount(); k++ {
				if key := options.NamedChild(k).ChildByFieldName("key"); key != nil && strings.Trim(key.Utf8Text(m.src), `"'`) == "express" && application(options.NamedChild(k).ChildByFieldName("value")) {
					out = append(out, engineCall{m, args.NamedChild(0)})
				}
			}
		}
	})
	return out
}

var folderSetting = regexp.MustCompile(`\.set\(\s*['"\x60]views['"\x60]`)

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

// pageSettings returns the code of one package that sets up templates: first each function that
// replaces the render call, then the calls, in file order. A limit that leaves out a call that
// can be about something else cuts nothing.
func (s *moduleSet) pageSettings(of pageScope) pageSetup {
	if found, ok := s.pageSetups[of]; ok {
		return found
	}
	files := slices.DeleteFunc(slices.Sorted(maps.Keys(s.modules)), func(file string) bool { return !s.inScope(of, file, s.modules[file]) })
	out := pageSetup{}
	for _, file := range files {
		out.folders += len(folderSetting.FindAllIndex(s.modules[file].src, -1))
		out.engines = append(out.engines, engineCalls(s.modules[file])...)
	}
	seen := map[analysis.Span]bool{}
	var add func(m *sourceModule, n *sitter.Node, certain bool)
	add = func(m *sourceModule, n *sitter.Node, certain bool) {
		if n == nil || seen[parse.Span(m.file, n)] {
			return
		}
		seen[parse.Span(m.file, n)] = true
		size := n.EndByte() - n.StartByte()
		if args := n.ChildByFieldName("arguments"); certain && args != nil && size > maxSettingSource {
			settingEntries(args, 0, func(entry *sitter.Node) { add(m, entry, true) })
			return
		}
		if len(out.shown) < maxTemplateSettings && size <= maxSettingSource {
			out.shown = append(out.shown, m.evidence(analysis.TemplateSetting, n))
		} else if certain {
			out.cut = true
		}
	}
	for _, file := range files {
		if m := s.modules[file]; renderReplaced.Match(m.src) {
			walkReplacedRender(m, m.tree.RootNode(), func(n *sitter.Node) { add(m, n, true) })
		}
	}
	for _, words := range []*regexp.Regexp{pageSetting, otherSetting} {
		for _, file := range files {
			m := s.modules[file]
			for _, at := range words.FindAllIndex(m.src, -1) {
				add(m, settingAround(m, at[0], at[1]), words == pageSetting)
			}
		}
	}
	if s.pageSetups == nil {
		s.pageSetups = map[pageScope]pageSetup{}
	}
	s.pageSetups[of] = out
	return out
}

// settingAround is the whole call around a word, inside the function that the word stands in.
func settingAround(m *sourceModule, start, end int) (call *sitter.Node) {
	for n := m.tree.RootNode().NamedDescendantForByteRange(uint(start), uint(end)); n != nil && n.ChildByFieldName("body") == nil; n = n.Parent() {
		switch n.Kind() {
		case "comment":
			return nil
		case "call_expression":
			call = n
		}
	}
	return call
}

// settingEntries gives the entries of the options of a call that is too long to show whole. The
// functions deeper in the options are helpers, which are found by name (pageHelpers).
func settingEntries(options *sitter.Node, depth int, add func(*sitter.Node)) {
	for i := uint(0); options != nil && i < options.NamedChildCount(); i++ {
		n := options.NamedChild(i)
		value := n
		if v := n.ChildByFieldName("value"); v != nil {
			value = v
		}
		switch {
		case value.Kind() == "object":
			settingEntries(value, depth+1, add)
		case value.ChildByFieldName("body") == nil || depth < 2:
			add(n)
		}
	}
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

// helperFile is a file that gives helpers or filters to templates.
var helperFile = regexp.MustCompile(`SafeString|registerHelper|addFilter|addGlobal|setFilter|\bhelpers\b|\bfilters\b|\.locals\b`)

// pageHelpers returns the code of the helpers of the project that the page uses. A name that
// two definitions have, or that the call hands to the page itself, shows none: the code of
// the wrong helper would answer the question.
func (s *moduleSet) pageHelpers(of pageScope, page []analysis.Evidence, locals []string) (out []analysis.Evidence, cut bool) {
	defined := s.helperIndex(of)
	for _, name := range parse.NamesUsed(page) {
		if defs := defined[name]; len(defs) != 1 || slices.Contains(locals, name) {
			continue
		} else if len(out) == maxPageHelpers {
			return out, true
		} else {
			out = append(out, defs[0].module.evidence("helper_definition", defs[0].node))
		}
	}
	return out, false
}

// helperDefinition is a function that a template can call under a name.
type helperDefinition struct {
	module *sourceModule
	node   *sitter.Node
}

// helperIndex lists the helpers of a package by name, read once: a package can have hundreds of
// pages.
func (s *moduleSet) helperIndex(of pageScope) map[string][]helperDefinition {
	if found, ok := s.helpersOf[of]; ok {
		return found
	}
	out := map[string][]helperDefinition{}
	for file, m := range s.modules {
		if !s.inScope(of, file, m) || !helperFile.Match(m.src) {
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
		s.helpersOf = map[pageScope]map[string][]helperDefinition{}
	}
	s.helpersOf[of] = out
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
