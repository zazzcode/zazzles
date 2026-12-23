package langpy

import (
	"regexp"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pageSetting is a statement that sets up templates or their escaping. The filters that a page
// uses are found by their name (pageHelpers).
var pageSetting = regexp.MustCompile(`autoescape|jinja_options\b|default_filters`)

const maxPageSettings, maxPageHelpers = 12, 12

// pageSource returns the page that a render call names, when its settings or its place are
// not known to the reader, for the decision step (judge/render_output.go).
func (f *pythonFlow) pageSource(n *sitter.Node, name string) []analysis.Evidence {
	s := f.set
	pages := s.pageFinder()
	in := parse.PageSearch{From: f.module.file, Top: pages.Application(f.module.file)}
	page, folder, ok := pages.Page(in, name)
	if !ok {
		return nil
	}
	var names []string
	args := n.ChildByFieldName("arguments")
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		if a := args.NamedChild(i); a.Kind() == "keyword_argument" {
			names = append(names, pyText(f.module, a.ChildByFieldName("name")))
		}
	}
	return pages.Source(in, folder, page, names)
}

// pageSetup is what sets up the pages of a project. What a test sets up says nothing about the
// application, except when the route itself is in such a folder; so there is one for each case.
type pageSetup struct {
	shown   []analysis.Evidence
	cut     bool // a limit left something out
	helpers map[string][]helperDefinition
}

// pageSetupFor returns the statements that set up templates, in file order, and the helpers by
// name, for a route of this file.
func (s *pythonSet) pageSetupFor(route string) *pageSetup {
	tests := parse.TestFile(route)
	if found := s.pageSetups[tests]; found != nil {
		return found
	}
	out := &pageSetup{helpers: s.helperIndex(tests)}
	files := []string{}
	for file, m := range s.modules {
		if pageSetting.Match(m.src) && (tests || !parse.TestFile(file)) {
			files = append(files, file)
		}
	}
	slices.Sort(files)
	for _, file := range files {
		m := s.modules[file]
		seen := map[uint]bool{}
		for _, at := range pageSetting.FindAllIndex(m.src, -1) {
			node := parse.NodeAt(m.tree.RootNode(), at[0], at[1])
			// The smallest call, assignment or table entry around the word says what is set.
			for node != nil && !slices.Contains([]string{"call", "assignment", "pair", "decorator", "comment", "module", "block"}, node.Kind()) {
				node = node.Parent()
			}
			if node == nil || slices.Contains([]string{"comment", "module", "block"}, node.Kind()) || seen[uint(node.StartByte())] {
				continue
			}
			if len(out.shown) == maxPageSettings {
				out.cut = true
				break
			}
			seen[uint(node.StartByte())] = true
			out.shown = append(out.shown, m.evidence(analysis.TemplateSetting, node))
		}
	}
	if s.pageSetups == nil {
		s.pageSetups = map[bool]*pageSetup{}
	}
	s.pageSetups[tests] = out
	return out
}

// helperFile is a file that gives filters, tags or globals to templates.
var helperFile = regexp.MustCompile(`\bLibrary\(|template_filter|template_global|context_processor|\.filters\b|\.globals\b|mark_safe|\bMarkup\b`)

// pageHelpers returns the code of the filters and tags of the project that these template
// parts use, and whether a limit left one out. A name with two definitions shows none.
func (p *pageSetup) pageHelpers(page []analysis.Evidence) (out []analysis.Evidence, cut bool) {
	for _, name := range parse.NamesUsed(page) {
		if defs := p.helpers[name]; len(defs) != 1 {
			continue
		} else if len(out) >= maxPageHelpers {
			return out, true
		} else {
			out = append(out, defs[0].module.evidence("helper_definition", defs[0].node))
			if code := p.helpers[defs[0].of]; len(code) == 1 && defs[0].of != name {
				out = append(out, code[0].module.evidence("helper_definition", code[0].node))
			}
		}
	}
	return out, false
}

// helperDefinition is a function that a template can call under its name.
type helperDefinition struct {
	module *pythonModule
	node   *sitter.Node
	of     string // the function that an entry of the filters names
}

// helperName is the name that a decorator gives, and helperEntry the one of an entry.
var helperName = regexp.MustCompile(`^@[\w.]*(?:filter|global|tag)\(\s*(?:name\s*=\s*)?['"](\w+)['"]`)
var helperEntry = regexp.MustCompile(`\.(?:filters|globals)\[['"](\w+)['"]\]$`)

// helperIndex lists the filters and tags of the project by name.
func (s *pythonSet) helperIndex(tests bool) map[string][]helperDefinition {
	out := map[string][]helperDefinition{}
	for file, m := range s.modules {
		if !tests && parse.TestFile(file) || !helperFile.Match(m.src) {
			continue
		}
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() == "assignment" {
				// env.filters['name'] = function
				if given := helperEntry.FindStringSubmatch(pyText(m, pyField(n, "left"))); given != nil {
					out[given[1]] = append(out[given[1]], helperDefinition{m, n, pyText(m, pyField(n, "right"))})
				}
				return
			}
			if n.Kind() != "function_definition" {
				return
			}
			name := pyText(m, pyField(n, "name"))
			if p := n.Parent(); p != nil && p.Kind() == "decorated_definition" {
				n = p
				if given := helperName.FindStringSubmatch(pyText(m, p)); given != nil && given[1] != name {
					out[given[1]] = append(out[given[1]], helperDefinition{module: m, node: n})
				}
			}
			out[name] = append(out[name], helperDefinition{module: m, node: n})
		})
	}
	return out
}

// passedImports are the import lines of the packages whose functions the values pass.
func (f *pythonFlow) passedImports(deps []analysis.Dependency) []analysis.Evidence {
	var out []analysis.Evidence
	for _, d := range deps {
		for _, t := range d.Transfers {
			m := f.set.modules[t.Span.File]
			if m == nil || t.Kind != "call_argument_dependency" {
				continue
			}
			n := parse.NodeAt(m.tree.RootNode(), t.Span.StartByte, t.Span.EndByte)
			if n == nil || n.Kind() != "call" {
				continue
			}
			for _, e := range m.importOf(n) {
				if !slices.ContainsFunc(out, func(o analysis.Evidence) bool { return o.Span == e.Span }) {
					out = append(out, e)
				}
			}
		}
	}
	return out
}

func (s *pythonSet) pageFinder() *parse.PageTemplates {
	if s.pages == nil {
		s.pages = parse.NewPageTemplates(s.text, s.acquisition)
	}
	return s.pages
}
