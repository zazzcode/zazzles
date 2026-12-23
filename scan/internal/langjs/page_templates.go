package langjs

import (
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

// pageSetting is a line that sets up templates or their escaping. The helpers that a page uses
// are found by their name (pageHelpers).
var pageSetting = regexp.MustCompile(`(?i)view engine|['"]views['"]|autoescape|noEscape|\.engine\(|setViewEngine|setBaseViewsDir|\.configure\(|\.setDefaults\(`)

// pageSource returns the evidence of the page that this render call names, or nothing, and
// whether a limit cut a setting or a helper of it.
// The call is the binding: it is a call of the response of a known route, and it names a page
// that exists.
func (f *flow) pageSource(name string, call, locals *sitter.Node) (out []analysis.Evidence, cut bool) {
	if name == "" {
		return nil, false
	}
	s := f.set
	if s.pages == nil {
		s.pages = parse.NewPageTemplates(s.texts(), s.inputs)
	}
	// The settings of the folder and the engine can belong to another application of the
	// package, so they do not choose the page: its name has to fit one file of the package.
	dir := s.packageDir(f.module.file)
	page, ok := s.pages.Find(dir, name)
	if !ok {
		return nil, false
	}
	of := pageScope{dir, parse.TestFile(f.module.file)}
	folder, names, settings := parse.PageFolder(page.Span.File, name), f.localNames(locals), s.pageSettings(of)
	out = s.pages.Source(folder, dir, page, names)
	// The settings can name a layout that writes values of the page too. It counts in the folder
	// of this page: another application has a layout of its own.
	for _, e := range settings.shown {
		for _, m := range layoutSetting.FindAllStringSubmatch(e.Text, -1) {
			if layout, ok := s.pages.Find(folder, m[1]); ok && !slices.ContainsFunc(out, func(o analysis.Evidence) bool { return o.Span.File == layout.Span.File }) {
				out = append(out, s.pages.Source(folder, dir, layout, names)...)
			}
		}
	}
	helpers, more := s.pageHelpers(of, out, names)
	out = append(append(out, helpers...), settings.shown...)
	return append(out, f.module.evidence("render_binding", call)), more || settings.cut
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

// pageSettings returns the code of one package that sets up templates: first each function that
// replaces the render call, then the calls, in file order.
func (s *moduleSet) pageSettings(of pageScope) pageSetup {
	if found, ok := s.pageSetups[of]; ok {
		return found
	}
	var files []string
	for file, m := range s.modules {
		if s.inScope(of, file, m) && (pageSetting.Match(m.src) || renderReplaced.Match(m.src)) {
			files = append(files, file)
		}
	}
	slices.Sort(files)
	out := pageSetup{}
	add := func(m *sourceModule, n *sitter.Node) {
		if len(out.shown) >= maxTemplateSettings || n.EndByte()-n.StartByte() > maxSettingSource {
			out.cut = true
			return
		}
		out.shown = append(out.shown, m.evidence(analysis.TemplateSetting, n))
	}
	for _, file := range files {
		m := s.modules[file]
		if renderReplaced.Match(m.src) {
			walkReplacedRender(m, m.tree.RootNode(), func(n *sitter.Node) { add(m, n) })
		}
	}
	for _, file := range files {
		m, end := s.modules[file], uint(0)
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
			if fn == nil || args == nil || call.EndByte() <= end {
				return // a call inside a setting that is shown
			}
			if prop := fn.ChildByFieldName("property"); prop != nil {
				fn = prop
			}
			// The words of a function inside the call are the settings of its own calls.
			if at := pageSetting.FindStringIndex("." + string(m.src[fn.StartByte():args.EndByte()])); at != nil && !insideFunction(args, fn.StartByte()+uint(max(at[0]-1, 0))) {
				add(m, call)
				end = call.EndByte()
			}
		})
	}
	if s.pageSetups == nil {
		s.pageSetups = map[pageScope]pageSetup{}
	}
	s.pageSetups[of] = out
	return out
}

// insideFunction reports a position in a function that a call gets as an argument.
func insideFunction(args *sitter.Node, at uint) bool {
	for i := uint(0); i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if a.StartByte() <= at && at < a.EndByte() {
			return a.ChildByFieldName("body") != nil
		}
	}
	return false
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
