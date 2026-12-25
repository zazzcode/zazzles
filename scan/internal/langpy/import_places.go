package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// addImport notes an import of a name. It replaces an earlier one that stands in its own block or
// deeper, because it runs after it. Of two in different branches, either can apply.
func (m *pythonModule) addImport(alias string, imp pythonImport) {
	old, ok := m.imports[alias]
	if ok {
		oldTypes, types := onlyForTypes(m, old.node), onlyForTypes(m, imp.node)
		if types && !oldTypes {
			return
		}
		if block := imp.node.Parent(); block != nil && types == oldTypes {
			for _, o := range append(slices.Clone(old.others), old) {
				if o.node.StartByte() < block.StartByte() || o.node.EndByte() > block.EndByte() {
					o.others = nil
					imp.others = append(imp.others, o)
				}
			}
		}
	}
	m.imports[alias] = imp
}

// onlyForTypes reports a statement in the body of if TYPE_CHECKING, which never runs.
func onlyForTypes(m *pythonModule, n *sitter.Node) bool {
	for p := n.Parent(); p != nil; n, p = p, p.Parent() {
		if body := p.ChildByFieldName("consequence"); p.Kind() == "if_statement" && body != nil && body.Id() == n.Id() {
			name := pyText(m, p.ChildByFieldName("condition"))
			if name[strings.LastIndexByte(name, '.')+1:] == "TYPE_CHECKING" {
				return true
			}
		}
	}
	return false
}

// pythonPlace is a name of a module of the project. outside marks one that the module imports
// from elsewhere: its code is not in the project.
type pythonPlace struct {
	module  *pythonModule
	name    string
	outside bool
}

// places returns everything that a name can stand for through the imports of the project, the last
// import last. It returns nothing when an import is still open after 8 steps.
func (s *pythonSet) places(m *pythonModule, name string, depth int) []pythonPlace {
	at := []pythonPlace{{module: m, name: name}}
	for ; depth <= 8; depth++ {
		var next []pythonPlace
		moved := false
		add := func(p pythonPlace) {
			// Two ways to one place are one, so the places grow with the names and not with the ways.
			next = append(slices.DeleteFunc(next, func(q pythonPlace) bool { return q == p }), p)
		}
		for _, p := range at {
			root, rest, _ := strings.Cut(p.name, ".")
			imp, ok := p.module.imports[root]
			if !ok || p.outside {
				add(p)
				continue
			}
			for _, one := range append(slices.Clone(imp.others), imp) {
				to, inProject := s.importedPlace(p.module, one, rest)
				if !inProject {
					to = pythonPlace{module: p.module, name: p.name, outside: true}
				}
				moved = moved || inProject
				add(to)
			}
		}
		if at = next; !moved {
			return at
		}
	}
	return nil
}

// importedPlace returns what an import names in the project: rest in a file, or a name of a file.
func (s *pythonSet) importedPlace(m *pythonModule, imp pythonImport, rest string) (pythonPlace, bool) {
	if imp.name != "" {
		path := imp.module
		if !strings.HasSuffix(path, ".") {
			path += "."
		}
		if target := s.importModule(m, path+imp.name); target != nil {
			return pythonPlace{module: target, name: rest}, true
		}
	}
	target := s.importModule(m, imp.module)
	if target == nil {
		return pythonPlace{}, false
	}
	return pythonPlace{module: target, name: strings.Trim(imp.name+"."+rest, ".")}, true
}
