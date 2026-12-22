package langphp

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file gives step 06 (registered functions,
// .zazz/specifications/report-shared-code-middleware/06-middleware.md) what PHP has of
// its own: the table of the full names of the project's definitions, and the run of the
// scan with registrations. It walks nothing: the collection of value uses
// (value_uses.go) reads the code, parse/registrations.go selects and ties.

// fullNames is the table of the full names of the definitions of the project: the
// namespaced name of a class (App\Http\Trace), of a method (App\Http\Trace::handle) and of
// a function (App\install), without a leading backslash. A full name that two definitions
// share names neither: a lookup is exact and gives one definition or none.
func (s *phpSet) fullNames() map[string]parse.FullName {
	table, shared := map[string]parse.FullName{}, map[string]bool{}
	add := func(name string, m *phpModule, n *sitter.Node, kind string) {
		at := parse.Span(m.file, n)
		if old, ok := table[name]; ok && old.At != at {
			shared[name] = true
		}
		table[name] = parse.FullName{At: at, Kind: kind}
	}
	idx := s.classIndex()
	for _, decls := range idx.byName {
		for _, d := range decls {
			name := strings.TrimPrefix(d.fqn, `\`)
			add(name, d.module, d.node, parse.ValueClass)
			body := phpField(d.node, "body")
			for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
				if c := body.NamedChild(i); c.Kind() == "method_declaration" {
					add(name+"::"+phpText(d.module, phpField(c, "name")), d.module, c, parse.ValueMethod)
				}
			}
		}
	}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil {
			continue
		}
		for name, fn := range m.funcs {
			if ns := idx.namespaceAt(m.file, fn.StartByte()); ns != "" {
				name = ns + `\` + name
			}
			add(name, m, fn, parse.ValueFunction)
		}
	}
	for name := range shared {
		delete(table, name)
	}
	return table
}

// namespaceAt returns the namespace that holds a place of a file, without a leading
// backslash.
func (x *phpClassIndex) namespaceAt(file string, at uint) string {
	for _, sc := range x.scopes[file] {
		if sc.start <= at && at < sc.end {
			return strings.Trim(sc.namespace, `\`)
		}
	}
	return ""
}

// noteText keeps a quoted text that can spell the namespaced name of a class, for
// noteTexts: a text with a backslash that names no function or method (textFunction
// reads those).
func (v *phpValues) noteText(m *phpModule, n *sitter.Node, text string) {
	if strings.Contains(text, `\`) {
		v.texts = append(v.texts, phpQuoted{m, n, strings.TrimPrefix(text, `\`)})
	}
}

// phpQuoted is one quoted text that the walk met.
type phpQuoted struct {
	module *phpModule
	node   *sitter.Node
	text   string
}

// noteTexts adds a use of the site parse.SiteText for each kept text that spells the full
// name of a class of the table exactly. Its line and receiver are read as for any value
// (phpValuePlace).
func (s *phpSet) noteTexts() {
	v := s.values
	if len(v.texts) == 0 {
		return
	}
	table := s.fullNames()
	for _, t := range v.texts {
		name, ok := table[t.text]
		if !ok || name.Kind != parse.ValueClass {
			continue // a function or a method in a text is read by 328 already (textFunction)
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
			line, call, handed := phpValuePlace(t.module, t.node)
			s.addValue(t.module, phpDefinition{d, node}, parse.SiteText, t.node, line, call, handed, false, false)
		}()
	}
}

// RunWithRegistrations builds the report as Run does and collects the registration rows of
// step 06 while the files are open. The report is the same as Run's.
func RunWithRegistrations(inv parse.Inventory, entry string, checks []analysis.Check) (*analysis.AnalysisReport, parse.Registrations, error) {
	if entry == "" && !inv.HasLanguage(lang.PHP) {
		return nil, parse.Registrations{}, nil
	}
	ph, err := openPHPSet(inv)
	if err != nil {
		return nil, parse.Registrations{}, err
	}
	defer ph.close()
	r, uses, err := ph.withValueUses(entry, checks)
	if err != nil {
		return nil, parse.Registrations{}, err
	}
	texts := parse.AddFullNameLines(&uses, ph.fullNames(), inv)
	facts := parse.RegistrationFacts{Called: ph.calledInProject, Name: ph.definitionLabel, Importers: ph.importersOf(), Digest: func(file string) (string, bool) {
		if m := ph.modules[file]; m != nil {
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
func (s *phpSet) definitionLabel(at analysis.Span) *string {
	m := s.modules[at.File]
	if m == nil || m.tree == nil {
		return nil
	}
	return parse.DefinitionLabel(parse.FunctionSource{Root: m.tree.RootNode(), SHA256: m.hash, Label: func(n *sitter.Node) (parse.Callable, bool) {
		return phpCallable(n, m.src)
	}, Decorator: phpAttribute}, m.src, at)
}

// importersOf gives the files of the set that import a file (step 06c, the importer fact
// of a candidate). PHP has no import of a file: a class is loaded by its name. The reader's
// name resolution (classIndex) gives, for a file, the files that can name one of its
// classes: a file whose use clause names a class that only this file declares, and a file
// in the namespace of a class that this file declares, which names it without a use
// clause. A file included by its path is not read here, nor a name written in full in
// code: an importer of the application can so be missing while a test's use clause is
// seen, and the fact then names tests only for a file that the application loads. That is
// why the importers are a fact for the decision model and drop no candidate.
func (s *phpSet) importersOf() func(file string) []string {
	var index map[string][]string
	return func(file string) []string {
		if index != nil {
			return index[file]
		}
		index = map[string][]string{}
		add := func(target, from string) {
			if target != from && !slices.Contains(index[target], from) {
				index[target] = append(index[target], from)
			}
		}
		x := s.classIndex()
		namespaces := map[string][]string{} // lower-cased namespace -> the files with a scope of it
		for _, from := range s.files {
			for _, sc := range x.scopes[from] {
				ns := strings.ToLower(sc.namespace)
				if !slices.Contains(namespaces[ns], from) {
					namespaces[ns] = append(namespaces[ns], from)
				}
				for _, alias := range sortedStrings(sc.uses) {
					if decls := x.byName[strings.ToLower(sc.uses[alias])]; len(decls) == 1 {
						add(decls[0].module.file, from)
					}
				}
			}
		}
		names := make([]string, 0, len(x.byName))
		for name := range x.byName {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			ns := ""
			if i := strings.LastIndex(name, `\`); i >= 0 {
				ns = name[:i]
			}
			for _, d := range x.byName[name] {
				for _, from := range namespaces[ns] {
					add(d.module.file, from)
				}
			}
		}
		return index[file]
	}
}
