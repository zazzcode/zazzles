package langpy

import (
	"maps"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// What a request can change is not settled (settled_paths.go): a name or an attribute that a
// function of the project assigns, and a parameter of a function that something reaches in a way
// that the reader does not follow. The code of tests does not run during a request.

// functionWrites returns what the functions of the project assign through an object, in each form
// of a target that Python has, and with setattr: "attribute:" and the name of the attribute, and for
// a file of the project "set:", the file and the name in it, which is empty when it is not read.
func (s *pythonSet) functionWrites() map[string]bool {
	if s.written != nil {
		return s.written
	}
	s.written = map[string]bool{}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || testCode(file) {
			continue
		}
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			switch n.Kind() {
			case "attribute":
				if assignedAt(n) {
					s.noteWrite(m, n, n.ChildByFieldName("object"), pyText(m, n.ChildByFieldName("attribute")))
				}
			case "call":
				if args := pyArgs(n); len(args) > 1 && pyText(m, n.ChildByFieldName("function")) == "setattr" {
					name, _ := pyLiteral(m, args[1])
					s.noteWrite(m, n, args[0], name)
				}
			}
		})
	}
	return s.written
}

// assignedAt reports that a statement gives the expression n a value or deletes it.
func assignedAt(n *sitter.Node) bool {
	for p := n.Parent(); p != nil; n, p = p, p.Parent() {
		switch p.Kind() {
		case "tuple", "list", "expression_list", "parenthesized_expression", "tuple_pattern", "list_pattern", "pattern_list", "list_splat_pattern", "list_splat":
			continue
		case "assignment", "augmented_assignment", "for_statement", "for_in_clause":
			return sameNode(p.ChildByFieldName("left"), n) && !declaresOnly(p)
		case "as_pattern_target", "delete_statement":
			return true
		}
		return false
	}
	return false
}

// noteWrite notes that the code at a place sets an attribute of an object. An import inside the
// functions around the place counts like one of the file.
func (s *pythonSet) noteWrite(m *pythonModule, at, object *sitter.Node, name string) {
	object = unwrapped(object)
	start := leftmostName(object)
	fn := scopeAround(at)
	if fn == nil {
		return
	}
	if start == nil || !ownObject(m, fn, start, object) {
		s.written["attribute:"+name] = true
	}
	key := pyText(m, object)
	if file := s.importModule(m, key); file != nil {
		s.written["set:"+file.file+":"+name] = true
	}
	if name != "" {
		key += "." + name
	}
	resolved := func(from *pythonModule) {
		if target, key := s.resolve(from, key, 0); target != nil {
			s.written["set:"+target.file+":"+key] = true
		}
	}
	resolved(m)
	for ; fn != nil; fn = scopeAround(fn) {
		for _, bound := range m.bindingsByScope(pyText(m, start)).in[fn.Id()] {
			local := *m
			local.imports = map[string]pythonImport{}
			local.declarations(bound, false)
			resolved(&local)
		}
	}
}

// ownObject reports the object of the method fn, as self. No object of a class of the project
// is read as an application.
func ownObject(m *pythonModule, fn, start, object *sitter.Node) bool {
	class := scopeAround(fn)
	params := fn.ChildByFieldName("parameters")
	if class == nil || class.Kind() != "class_definition" || fn.Kind() != "function_definition" || len(decorators(fn)) > 0 {
		return false
	}
	name := pyText(m, start)
	bound, _ := m.boundIn(fn, name)
	return sameNode(start, object) && len(bound) == 1 && pyText(m, params.NamedChild(0)) == name
}

// rebinds reports that an import * gives a name of a file another meaning than the binding before
// it. An import * of a package shows no names: assigned says what the binding before it is, and only an
// assignment counts as replaced then.
func (s *pythonSet) rebinds(m *pythonModule, star pythonImport, name string, assigned bool) bool {
	from := s.importModule(m, star.module)
	if from == nil {
		return assigned
	}
	if gives, _ := s.gives(from, name, map[*pythonModule]bool{m: true}); !gives && !from.tree.RootNode().HasError() {
		return false
	}
	if imp, ok := from.imports[name]; ok && imp.before == nil && len(from.ownBindings(name)) == 0 {
		target, key := s.resolve(from, name, 0)
		q := s.qualified(from, name)
		return !(target == m && key == name || q != "" && q == s.qualified(m, name))
	}
	return true
}

// unrootedPath is a path record without its framework root, and the functions whose parameters
// decide the directory of that root.
type unrootedPath struct {
	use analysis.CandidateUse
	by  []string
}

// functionsGiving returns the functions on the way to a settled directory when a parameter decides
// it, and whether this entry followed each call of them so far.
func (f *pythonFlow) functionsGiving(directory *sitter.Node) (by []string, followed bool) {
	if f.settledPath(f.module, directory, 0, nil) {
		return nil, true
	}
	by = slices.Collect(maps.Keys(f.stack))
	return by, !slices.ContainsFunc(by, func(function string) bool { return f.set.left[f.invocation.ID+" "+function] })
}

// leavesCall notes that the reader does not follow a call of a function in this entry. The
// framework root of a directory that comes through that function does not count any more.
func (f *pythonFlow) leavesCall(function string) {
	if f.set.left == nil {
		f.set.left = map[string]bool{}
	}
	f.set.left[f.invocation.ID+" "+function] = true
	if len(f.set.unrooted) == 0 {
		return
	}
	for i, u := range f.report.Uses {
		if unrooted, ok := f.set.unrooted[u.ID]; ok && u.InvocationContextID == f.invocation.ID && slices.Contains(unrooted.by, function) {
			f.report.Uses[i] = unrooted.use
		}
	}
}

// onlyCalled reports a function that nothing but calls by its name reaches: no mark can put another
// function in its place, and no place can take it without calling it, as to store it, to hand it over,
// to return it or to mark a function with it. A call by a name that a function imports counts as such a
// place, because the reader does not follow it.
func (s *pythonSet) onlyCalled(d pythonDefinition) bool {
	if !s.runsAsWritten(d) {
		return false
	}
	if s.taken == nil {
		s.findTaken()
	}
	class := scopeAround(d.node)
	return !slices.ContainsFunc(s.taken[functionName(d)], func(at pythonDefinition) bool {
		if named, ok := s.definition(at.module, at.node); ok {
			return named.key() == d.key()
		}
		if at.node.Kind() == "attribute" {
			if s.qualified(at.module, pyText(at.module, at.node)) != "" {
				return false // of a package
			}
			if class != nil && class.Kind() == "class_definition" {
				return true
			}
		}
		imported, _ := at.module.importsStart(at.node)
		return imported
	})
}

// importsStart reports that an import binds the name that an expression starts with, and whether one
// inside a function does.
func (m *pythonModule) importsStart(n *sitter.Node) (imported, inside bool) {
	if start := leftmostName(n); start != nil {
		for _, bound := range m.bindingsOf(start) {
			if bound.Kind() == "import_statement" || bound.Kind() == "import_from_statement" {
				imported, inside = true, inside || scopeAround(bound) != nil
			}
		}
	}
	return imported, inside
}

// findTaken lists the places of onlyCalled by the name of the function.
func (s *pythonSet) findTaken() {
	s.taken = map[string][]pythonDefinition{}
	aliases := map[string][]string{} // the names of functions that import x as y gives another name
	each := func(visit func(*pythonModule, *sitter.Node)) {
		for _, file := range s.files {
			if m := s.modules[file]; m != nil && !testCode(file) {
				pyWalk(m.tree.RootNode(), func(n *sitter.Node) { visit(m, n) })
			}
		}
	}
	each(func(m *pythonModule, n *sitter.Node) {
		switch n.Kind() {
		case "function_definition":
			s.taken[functionName(pythonDefinition{m, n})] = nil
		case "aliased_import":
			alias := pyText(m, n.ChildByFieldName("alias"))
			aliases[alias] = append(aliases[alias], pyText(m, n.ChildByFieldName("name")))
		}
	})
	each(func(m *pythonModule, n *sitter.Node) {
		name := n
		switch n.Kind() {
		case "identifier":
		case "attribute":
			name = n.ChildByFieldName("attribute")
		default:
			return
		}
		for _, name := range append([]string{pyText(m, name)}, aliases[pyText(m, name)]...) {
			places, ok := s.taken[name]
			if !ok {
				continue
			}
			use := useOf(n)
			if use == isCalled && n.Parent().Kind() == "call" {
				if _, inside := m.importsStart(n); !inside {
					continue
				}
			}
			if use != notAUse {
				s.taken[name] = append(places, pythonDefinition{m, n})
			}
		}
	})
}
