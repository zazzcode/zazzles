package langjs

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file gives step 06 (registered functions,
// .zazz/specifications/report-shared-code-middleware/06-middleware.md) the run of the scan
// with registrations. It walks nothing: the collection of value uses (value_uses.go) reads
// the code, parse/registrations.go selects and ties. JavaScript and TypeScript have no full
// name of a definition that a text could spell (a module is imported by its path, not by a
// dotted name), so there is no table of full names here (re-check D10): such a line is not
// covered, and the user guide says so.

// RunWithRegistrations builds the report as Run does and collects the registration rows of
// step 06 while the files are open. The report is the same as Run's.
func RunWithRegistrations(inv parse.Inventory, entry string, checks []analysis.Check, options parse.Options) (*analysis.AnalysisReport, parse.Registrations, error) {
	var regs parse.Registrations
	r, _, err := runValueUses(inv, entry, checks, options, func(r *analysis.AnalysisReport, uses *parse.ValueUses, facts parse.RegistrationFacts) {
		regs = parse.CollectRegistrations(r, uses, facts)
		if facts.Readers != nil {
			facts.Readers(r, &regs)
		}
		parse.SavedRegistrations(r, regs, facts)
	})
	return r, regs, err
}

// definitionLabel is the display label of a definition of the project (step 06): the label
// of its function row, or the name of its class.
func (s *moduleSet) definitionLabel(at analysis.Span) *string {
	m := s.modules[at.File]
	if m == nil || m.tree == nil {
		return nil
	}
	return parse.DefinitionLabel(parse.FunctionSource{Root: m.tree.RootNode(), SHA256: m.hash, Label: func(n *sitter.Node) (parse.Callable, bool) {
		return jsCallable(n, m.src)
	}, Decorator: jsDecorator}, m.src, at)
}

// fileDigest is the SHA-256 of a file that the set parsed.
func (s *moduleSet) fileDigest(file string) (string, bool) {
	if m := s.modules[file]; m != nil {
		return m.hash, true
	}
	return "", false
}

// importersOf gives the files of files that import a file, by the module resolution of the
// set (moduleSpecifiers and moduleCandidates): a static import, an export-from statement
// a require call or an import() call of a literal specifier that resolves to the file (step
// 06c, the importer fact of a candidate). The index is built once, when it is first asked,
// from the modules that the scan has loaded: it loads none, so it reads no input that the
// scan did not read. A whole scan loads every file of the language; a file that a scan of
// one entry did not load, a file with a syntax error and a specifier that is no literal
// import nothing here. The importers are therefore a fact for the decision model and drop
// no candidate.
func (s *moduleSet) importersOf(files []string) func(file string) []string {
	var index map[string][]string
	return func(file string) []string {
		if index == nil {
			index = map[string][]string{}
			for _, from := range files {
				m := s.modules[from]
				if m == nil || m.tree == nil || m.tree.RootNode().HasError() {
					continue
				}
				for _, spec := range moduleSpecifiers(m, true) {
					for _, p := range s.moduleCandidates(m, spec) {
						if s.allowed[p] {
							if p != from && !slices.Contains(index[p], from) {
								index[p] = append(index[p], from)
							}
							break
						}
					}
				}
			}
		}
		return index[file]
	}
}
