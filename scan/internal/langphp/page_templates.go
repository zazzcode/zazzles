package langphp

import (
	"regexp"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pageSetting is a word of code that sets up the escaping of templates, for every engine. The
// filters and functions that a page uses are found by their name.
var pageSetting = regexp.MustCompile(`(?i)auto_?escape|escape_?html|default_?modifiers|['"]escape['"]\s*=>`)

// pageFunction is a call inside the code of a page that is itself PHP.
var pageFunction = regexp.MustCompile(`([A-Za-z_]\w*)\s*\(`)
var pageCode = regexp.MustCompile(`(?s)<\?.*?(?:\?>|$)`)

const maxPageSettings, maxPageHelpers = 12, 12

// pageSetup is what sets up the pages of a project. What a test sets up says nothing about the
// application, except when the route itself is in such a folder; so there is one for each case.
type pageSetup struct {
	shown   []analysis.Evidence
	cut     bool // a limit left something out
	helpers map[string][]phpModuleNode
}

// pageSetupFor returns the code that sets up templates and the helpers that these template parts
// use, for a route of this file, and whether a limit left one out. A name with two definitions
// shows none.
func (s *phpSet) pageSetupFor(route string, page []analysis.Evidence) (out []analysis.Evidence, cut bool) {
	tests := parse.TestFile(route)
	setup := s.pageSetups[tests]
	if setup == nil {
		setup = s.readPageSetup(tests)
		if s.pageSetups == nil {
			s.pageSetups = map[bool]*pageSetup{}
		}
		s.pageSetups[tests] = setup
	}
	names := parse.NamesUsed(page)
	for _, e := range page {
		for _, code := range pageCode.FindAllString(e.ModelText, -1) {
			for _, call := range pageFunction.FindAllStringSubmatch(code, -1) {
				names = append(names, call[1])
			}
		}
	}
	slices.Sort(names)
	cut = setup.cut
	for _, name := range slices.Compact(names) {
		if found := setup.helpers[name]; len(found) == 1 {
			if len(out) == maxPageHelpers {
				cut = true
				break
			}
			out = append(out, found[0].m.evidence("helper_definition", found[0].n))
		}
	}
	return append(out, setup.shown...), cut
}

func (s *phpSet) readPageSetup(tests bool) *pageSetup {
	out := &pageSetup{helpers: map[string][]phpModuleNode{}}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || !tests && parse.TestFile(file) {
			continue
		}
		phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
			switch n.Kind() {
			case "function_definition":
				name := phpText(m, phpField(n, "name"))
				out.helpers[name] = append(out.helpers[name], phpModuleNode{m, n})
			case "function_call_expression", "member_call_expression", "scoped_call_expression", "object_creation_expression":
				// new Filter('shout', fn ($s) => ...): a text and a function make a helper.
				args := phpField(n, "arguments")
				if args == nil {
					args = firstChildOfKind(n, "arguments")
				}
				name, function := "", false
				for _, a := range phpArguments(m, args) {
					if text, ok := phpStringLiteral(m, a.value); ok {
						name = text // the last one: register('modifier', 'shout', $f)
					}
					function = function || phpIsClosure(a.value)
				}
				if name != "" && function {
					out.helpers[name] = append(out.helpers[name], phpModuleNode{m, n})
				}
			}
		})
		seen := map[uint]bool{}
		for _, at := range pageSetting.FindAllIndex(m.src, -1) {
			node := parse.NodeAt(m.tree.RootNode(), at[0], at[1])
			// The statement around the word says what is set.
			for node != nil && !slices.Contains([]string{"expression_statement", "return_statement", "property_declaration", "comment", "text", "program", "compound_statement", "declaration_list"}, node.Kind()) {
				node = node.Parent()
			}
			if node == nil || slices.Contains([]string{"comment", "text", "program", "compound_statement", "declaration_list"}, node.Kind()) || seen[node.StartByte()] {
				continue
			}
			seen[node.StartByte()] = true
			if len(out.shown) == maxPageSettings {
				out.cut = true
				break
			}
			out.shown = append(out.shown, m.evidence(analysis.TemplateSetting, node))
		}
	}
	return out
}
