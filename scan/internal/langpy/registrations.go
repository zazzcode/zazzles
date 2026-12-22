package langpy

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file gives step 06 (registered functions,
// .zazz/specifications/report-shared-code-middleware/06-middleware.md) what Python has of
// its own: the table of the full names of the project's definitions, and the run of the
// scan with registrations. It walks nothing: the collection of value uses
// (value_uses.go) reads the code, parse/registrations.go selects and ties.

// fullNames is the table of the full names of the definitions of the project: the dotted
// module path of the file and the name, as an import names it (auth.check_token,
// accounts.middleware.Trace, accounts.middleware.Trace.process). The module path is the
// one that importModule reads: the path of the file, without .py and /__init__, and
// without a leading src/. A full name that two definitions share names neither: a lookup
// is exact and gives one definition or none.
func (s *pythonSet) fullNames() map[string]parse.FullName {
	table, shared := map[string]parse.FullName{}, map[string]bool{}
	add := func(name string, m *pythonModule, n *sitter.Node, kind string) {
		at := parse.Span(m.file, n)
		if old, ok := table[name]; ok && old.At != at {
			shared[name] = true
		}
		table[name] = parse.FullName{At: at, Kind: kind}
	}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || !strings.HasSuffix(file, ".py") || m.tree.RootNode().HasError() {
			continue
		}
		for _, module := range modulePaths(file) {
			for name, fn := range m.funcs {
				add(module+"."+name, m, fn, parse.ValueFunction)
			}
			for name, n := range m.vars {
				if n.Kind() != "class_definition" {
					continue
				}
				add(module+"."+name, m, n, parse.ValueClass)
				for _, fn := range classFunctions(n) {
					add(module+"."+name+"."+pyText(m, fn.ChildByFieldName("name")), m, fn, parse.ValueMethod)
				}
			}
		}
	}
	for name := range shared {
		delete(table, name)
	}
	return table
}

// modulePaths returns the dotted paths that an import gives a file: accounts/middleware.py
// is accounts.middleware, accounts/__init__.py is accounts, src/app/x.py is app.x and
// src.app.x.
func modulePaths(file string) []string {
	path := strings.TrimSuffix(strings.TrimSuffix(file, ".py"), "/__init__")
	if path == "__init__" || path == "" {
		return nil
	}
	out := []string{strings.ReplaceAll(path, "/", ".")}
	if rest, ok := strings.CutPrefix(path, "src/"); ok {
		out = append(out, strings.ReplaceAll(rest, "/", "."))
	}
	return out
}

// dottedName is the form of a full name: names joined by dots, at least two.
var dottedName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)+$`)

// noteText keeps a quoted text that can spell a full name, for noteTexts. A text that is
// a whole statement (a docstring) stands as no value.
func (v *pythonValues) noteText(m *pythonModule, n *sitter.Node) {
	if p := n.Parent(); p != nil && p.Kind() == "expression_statement" {
		return
	}
	if text, ok := pyLiteral(m, n); ok && dottedName.MatchString(text) {
		v.texts = append(v.texts, pyQuoted{m, n, text})
	}
}

// pyQuoted is one quoted text that the walk met.
type pyQuoted struct {
	module *pythonModule
	node   *sitter.Node
	text   string
}

// noteTexts adds a use of the site parse.SiteText for each kept text that spells a full
// name of the table exactly. Its line and receiver are read as for any value (valuePlace).
func (s *pythonSet) noteTexts() {
	v := s.values
	if len(v.texts) == 0 {
		return
	}
	table := s.fullNames()
	for _, t := range v.texts {
		name, ok := table[t.text]
		if !ok {
			continue
		}
		func() {
			defer v.uses.Recover(t.module.file)
			at := name.At
			d := s.modules[at.File]
			node := d.tree.RootNode().NamedDescendantForByteRange(uint(at.StartByte), uint(at.EndByte))
			for node != nil && (int(node.StartByte()) != at.StartByte || int(node.EndByte()) != at.EndByte) {
				node = node.Parent()
			}
			if node == nil {
				return
			}
			line, call, handed := valuePlace(t.module, t.node)
			s.addValue(t.module, pythonDefinition{d, node}, parse.SiteText, t.node, line, call, handed, false, false)
		}()
	}
}

// RunWithRegistrations builds the report as Run does and collects the registration rows of
// step 06 while the files are open. The report is the same as Run's.
func RunWithRegistrations(inv parse.Inventory, entry string, checks []analysis.Check) (*analysis.AnalysisReport, parse.Registrations, error) {
	if entry == "" && !inv.HasLanguage(lang.Python) {
		return nil, parse.Registrations{}, nil
	}
	py, err := openPythonSet(inv)
	if err != nil {
		return nil, parse.Registrations{}, err
	}
	defer py.close()
	r, uses, err := py.withValueUses(entry, checks)
	if err != nil {
		return nil, parse.Registrations{}, err
	}
	texts := parse.AddFullNameLines(&uses, py.fullNames(), inv)
	// A Python decorator applies to what the decorator below it returns: one written above
	// the decorator that registers a route wraps the function after it was registered.
	facts := parse.RegistrationFacts{Called: py.calledInProject, Name: py.definitionLabel, MarksWrapUpward: true, Importers: py.importersOf(), Digest: func(file string) (string, bool) {
		if m := py.modules[file]; m != nil {
			return m.hash, true
		}
		sha, ok := texts[file]
		return sha, ok
	}}
	g := parse.CollectRegistrations(r, &uses, facts)
	parse.SavedRegistrations(r, g, facts)
	return r, g, nil
}

// definitionLabel is the display label of a definition of the project (step 06): the label
// of its function row, or the name of its class.
func (s *pythonSet) definitionLabel(at analysis.Span) *string {
	m := s.modules[at.File]
	if m == nil || m.tree == nil {
		return nil
	}
	return parse.DefinitionLabel(parse.FunctionSource{Root: m.tree.RootNode(), SHA256: m.hash, Label: func(n *sitter.Node) (parse.Callable, bool) {
		return pyCallable(n, m.src)
	}}, m.src, at)
}

// importersOf gives the files of the set that import a file, by the module resolution of
// the set (importModule): each import statement of a module's import table, the module it
// names and, for an import from a module, each name that is a module itself; an import of
// a dotted name imports each package on its way (step 06c, the importer fact of a
// candidate). The index is built once, when it is first asked. An import that the import
// table does not hold (one inside a function, a module loaded by its name in text) is not
// seen: the importers are a fact for the decision model and drop no candidate.
func (s *pythonSet) importersOf() func(file string) []string {
	var index map[string][]string
	return func(file string) []string {
		if index != nil {
			return index[file]
		}
		index = map[string][]string{}
		add := func(from string, target *pythonModule) {
			if target != nil && target.file != from && !slices.Contains(index[target.file], from) {
				index[target.file] = append(index[target.file], from)
			}
		}
		for _, from := range s.files {
			m := s.modules[from]
			if m == nil {
				continue // a module with a syntax error has no import table (the loader omits it)
			}
			var statements []*sitter.Node
			for _, imp := range m.imports {
				if imp.node != nil && !slices.ContainsFunc(statements, func(n *sitter.Node) bool { return sameNode(n, imp.node) }) {
					statements = append(statements, imp.node)
				}
			}
			slices.SortFunc(statements, func(a, b *sitter.Node) int { return cmp.Compare(a.StartByte(), b.StartByte()) })
			for _, n := range statements {
				module := n.ChildByFieldName("module_name")
				base := pyText(m, module)
				if module != nil {
					add(from, s.importModule(m, base))
				}
				for i := uint(0); i < n.NamedChildCount(); i++ {
					c := n.NamedChild(i)
					if module != nil && sameNode(c, module) {
						continue
					}
					name := c
					if c.Kind() == "aliased_import" {
						name = c.ChildByFieldName("name")
					} else if c.Kind() != "dotted_name" {
						continue
					}
					dotted := pyText(m, name)
					if module == nil {
						parts := strings.Split(dotted, ".")
						for j := range parts {
							add(from, s.importModule(m, strings.Join(parts[:j+1], ".")))
						}
						continue
					}
					path := base
					if !strings.HasSuffix(path, ".") {
						path += "."
					}
					add(from, s.importModule(m, path+dotted))
				}
			}
		}
		return index[file]
	}
}
