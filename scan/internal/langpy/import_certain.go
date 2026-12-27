package langpy

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A name can have several imports, as in if and else, or try and except. resolve takes the last
// one, and its function is followed. This file answers one more question where the value flow
// enters that function: can another import give other code? Then the entry has the limit
// analysis.ImportUncertain, and none of its records is Protected. An import * counts as an
// import of each name that its file gives (star_imports.go).

// addImport notes an import of a name. The last one is the import of the name, with the earlier
// ones behind it.
func (m *pythonModule) addImport(alias string, imp pythonImport) {
	if before, ok := m.imports[alias]; ok {
		imp.before = &before
	}
	m.imports[alias] = imp
}

// pythonPlace is a name of a module of the project.
type pythonPlace struct {
	module *pythonModule
	name   string
}

// certain reports that no other import on the way leads to other code of the project than what
// resolve gives for a name. A name that gives nothing of the project has nothing to follow.
func (s *pythonSet) certain(m *pythonModule, name string) bool {
	certain, known := m.certain[name]
	if !known {
		target, key := s.resolve(m, name, 0)
		certain = target == nil || s.leadsOnlyTo(pythonPlace{target, key}, pythonPlace{m, name}, false, map[pythonPlace]bool{})
		if m.certain == nil {
			m.certain = map[string]bool{}
		}
		m.certain[name] = certain
	}
	return certain
}

// certainFunction asks the same only of a name that gives a function.
func (s *pythonSet) certainFunction(m *pythonModule, name string) bool {
	target, key := s.resolve(m, name, 0)
	return target == nil || target.funcs[key] == nil || s.certain(m, name)
}

// maxImportPlaces limits the search behind one name, which each caller of a chain of modules
// starts again. A name with more places counts as not certain, so the entry shows a gap.
const maxImportPlaces = 64

// leadsOnlyTo follows each import that can apply, and each place once. It stops at the first one
// that ends elsewhere. An import of a package ends nowhere in the project: resolve decides it.
// But resolve does not look through import *. So behind a star a package function, or code that
// is not found, is other code than a function of the project. star: the way here had one.
func (s *pythonSet) leadsOnlyTo(want, at pythonPlace, star bool, seen map[pythonPlace]bool) bool {
	key := at
	if star {
		key.name += " *" // the answer behind a star can be another one
	}
	if seen[key] {
		return true
	}
	if len(seen) == maxImportPlaces {
		return false
	}
	seen[key] = true
	if at == want && at.module.imports[at.name].node == nil && len(at.module.ownBindings(at.name)) == 0 {
		return true // nothing here has the name, so nothing is followed that another import can replace
	}
	ways, sure := s.ways(at)
	if star && at != want && (len(ways) == 0 || ways[0].module == nil) && !want.onlyImported() {
		return false
	}
	for _, way := range ways {
		if way.own && at != want || !way.own && way.module != nil && !s.leadsOnlyTo(want, way.pythonPlace, star || way.star, seen) {
			return false
		}
	}
	return sure
}

// onlyImported reports a name that its module has from imports alone, as a package function.
func (p pythonPlace) onlyImported() bool {
	root, _, _ := strings.Cut(p.name, ".")
	return p.module.imports[root].node != nil && len(p.module.ownBindings(root)) == 0
}

// blockOf returns the block in which a statement always runs: its own, or the one around a try
// when it stands in finally. The body of a with is a block of its own: what the with opens can
// end the body early and go on, as suppress(ImportError) does.
func blockOf(n *sitter.Node) *sitter.Node {
	block := n.Parent()
	for p := block.Parent(); p != nil && p.Kind() == "finally_clause"; p = block.Parent() {
		block = p.Parent().Parent()
	}
	return block
}

// onlyForTypes reports a statement in the body of if TYPE_CHECKING, which never runs.
func onlyForTypes(m *pythonModule, n *sitter.Node) bool {
	for p := n.Parent(); p != nil; n, p = p, p.Parent() {
		body, condition := p.ChildByFieldName("consequence"), unwrapped(p.ChildByFieldName("condition"))
		if body == nil || body.Id() != n.Id() || condition == nil {
			continue
		}
		if condition.Kind() == "attribute" {
			condition = condition.ChildByFieldName("attribute")
		}
		if condition.Kind() == "identifier" && pyText(m, condition) == "TYPE_CHECKING" {
			return true
		}
	}
	return false
}

// importedPlace returns what an import names in the project, as one step of resolve does.
func (s *pythonSet) importedPlace(m *pythonModule, imp pythonImport, rest string) (pythonPlace, bool) {
	if imp.name != "" {
		path := imp.module
		if !strings.HasSuffix(path, ".") {
			path += "."
		}
		if target := s.importModule(m, path+imp.name); target != nil {
			return pythonPlace{target, rest}, true
		}
	}
	target := s.importModule(m, imp.module)
	return pythonPlace{target, strings.Trim(imp.name+"."+rest, ".")}, target != nil
}

// importOpen reports, for a call or a name that is handed over, that another import can give
// another function. The function of the last import is followed all the same.
func (f *pythonFlow) importOpen(n, name *sitter.Node) bool {
	open := !f.set.certainFunction(f.module, pyText(f.module, name))
	if open {
		f.openGap(n, pyText(f.module, name))
	}
	return open
}

// openGap gives the entry the gap of a name with several imports, also when no value gets there.
func (f *pythonFlow) openGap(n *sitter.Node, name string) {
	f.keepGaps([]analysis.Gap{importGap(name, parse.Span(f.module.file, n))})
}

// importGap is the limit of an entry: none of its records is Protected.
func importGap(name string, at analysis.Span) analysis.Gap {
	return analysis.Gap{Kind: analysis.ImportUncertain, Detail: "more than one import can give this name, the last one is followed: " + name, At: at}
}

func uncertainImport(g analysis.Gap) bool { return g.Kind == analysis.ImportUncertain }
