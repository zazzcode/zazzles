package langpy

import (
	"regexp"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pageSetting is a statement that sets up templates or their escaping.
var pageSetting = regexp.MustCompile(`autoescape|jinja_env\b|jinja_options\b|default_filters|template_filter`)

const maxPageSettings = 6

// pageSource returns the page that a render call names, when its settings or its place are
// not known to the reader, for the decision step (judge/render_output.go).
func (f *pythonFlow) pageSource(n *sitter.Node, name string) []analysis.Evidence {
	s := f.set
	page, dir, ok := s.pageFinder().Near(f.module.file, ".", name)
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
	return s.pages.Source(dir, ".", page, names)
}

// pageSettings returns the statements of the project that set up templates, in file order.
func (s *pythonSet) pageSettings() []analysis.Evidence {
	if s.pageSetup != nil {
		return s.pageSetup
	}
	s.pageSetup = []analysis.Evidence{}
	files := []string{}
	for file, m := range s.modules {
		if pageSetting.Match(m.src) && !parse.TestFile(file) {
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
			if node == nil || slices.Contains([]string{"comment", "module", "block"}, node.Kind()) || seen[uint(node.StartByte())] || len(s.pageSetup) >= maxPageSettings {
				continue
			}
			seen[uint(node.StartByte())] = true
			s.pageSetup = append(s.pageSetup, m.evidence(analysis.TemplateSetting, node))
		}
	}
	return s.pageSetup
}

// helperFile is a file that gives filters, tags or globals to templates.
var helperFile = regexp.MustCompile(`\bLibrary\(|template_filter|template_global|context_processor|\.filters\b|\.globals\b|mark_safe|\bMarkup\b`)

const maxPageHelpers = 6

// pageHelpers returns the code of the filters and tags of the project that these template
// parts use. A name with two definitions shows none.
func (s *pythonSet) pageHelpers(page []analysis.Evidence) []analysis.Evidence {
	var out []analysis.Evidence
	for _, name := range parse.NamesUsed(page) {
		if defs := s.helperIndex()[name]; len(defs) == 1 && len(out) < maxPageHelpers {
			out = append(out, defs[0].module.evidence("helper_definition", defs[0].node))
		}
	}
	return out
}

// helperDefinition is a function that a template can call under its name.
type helperDefinition struct {
	module *pythonModule
	node   *sitter.Node
}

// helperIndex lists the filters and tags of the project by name, read once.
func (s *pythonSet) helperIndex() map[string][]helperDefinition {
	if s.helpers != nil {
		return s.helpers
	}
	s.helpers = map[string][]helperDefinition{}
	for _, m := range s.modules {
		if !helperFile.Match(m.src) {
			continue
		}
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() != "function_definition" {
				return
			}
			name := pyText(m, pyField(n, "name"))
			if p := n.Parent(); p != nil && p.Kind() == "decorated_definition" {
				n = p
			}
			s.helpers[name] = append(s.helpers[name], helperDefinition{m, n})
		})
	}
	return s.helpers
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
