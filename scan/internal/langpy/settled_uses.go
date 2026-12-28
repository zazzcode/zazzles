package langpy

import (
	"slices"
	"strings"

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
	if start == nil || !s.ownObject(m, fn, start, object) {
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

// ownObject reports the object of the method fn, as self, when it is no application: each base
// class is read and stands in the project. A class of a package can extend Flask.
func (s *pythonSet) ownObject(m *pythonModule, fn, start, object *sitter.Node) bool {
	if fn.Kind() != "function_definition" || len(decorators(fn)) > 0 || !sameNode(start, object) {
		return false
	}
	name := pyText(m, start)
	bound, _ := m.boundIn(fn, name)
	if len(bound) != 1 || pyText(m, fn.ChildByFieldName("parameters").NamedChild(0)) != name {
		return false
	}
	owner := s.methodOwner(pythonDefinition{m, fn})
	return owner != nil && !owner.outside && owner.doubt == nil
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

// unrootedPath is a path record without its framework root.
type unrootedPath struct {
	use       analysis.CandidateUse
	parameter bool // a parameter decides the directory of that root
}

// leavesCall notes that this entry has a call that the reader does not follow. It can reach any
// function with any argument, so no directory that a parameter decides counts in the entry.
func (s *pythonSet) leavesCall(entry analysis.InvocationContext) {
	if s.left == nil {
		s.left = map[string]bool{}
	}
	s.left[entry.ID] = true
}

// opensRoot notes that a way of calls brings an open directory to the operation with this record ID.
func (s *pythonSet) opensRoot(id string) {
	if s.opened == nil {
		s.opened = map[string]bool{}
	}
	s.opened[id] = true
}

// dropRoots takes the framework root from the records of a report: from each record of an operation
// that another way of calls reaches with an open directory, and in an entry with a call that is not
// followed from those whose directory a parameter decides. All calls are read by then, so their order
// does not matter.
func (s *pythonSet) dropRoots(out *analysis.AnalysisReport) {
	for i, u := range out.Uses {
		if unrooted := s.unrooted[u.Path]; unrooted != nil && (s.opened[u.ID] || unrooted.parameter && s.left[u.InvocationContextID]) {
			added := u.Added
			out.Uses[i] = unrooted.use
			out.Uses[i].Added = added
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
		if at.node.Kind() == "identifier" && sameNode(scopeAround(at.node), class) {
			return true // it stands where the function is defined
		}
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
		return at.module.canName(at.node, d.node)
	})
}

// canName reports that an expression can stand for a function that it does not certainly name: an import
// or the function binds the name that it starts with, or nothing that is read binds a plain name.
func (m *pythonModule) canName(n, fn *sitter.Node) bool {
	bound := m.startBindings(n)
	return len(bound) == 0 && n.Kind() == "identifier" || slices.ContainsFunc(bound, func(at *sitter.Node) bool { return isImport(at) || sameNode(at, fn) })
}

// startBindings returns what binds the name that an expression starts with.
func (m *pythonModule) startBindings(n *sitter.Node) []*sitter.Node {
	if start := leftmostName(n); start != nil {
		return m.bindingsOf(start)
	}
	return nil
}

func isImport(at *sitter.Node) bool {
	return at.Kind() == "import_statement" || at.Kind() == "import_from_statement"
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
			if strings.HasSuffix(n.Parent().Kind(), "default_parameter") {
				use = isValue // a default. The parameter itself binds its own name
			}
			if use == isCalled && n.Parent().Kind() == "call" {
				if !slices.ContainsFunc(m.startBindings(n), func(at *sitter.Node) bool { return isImport(at) && scopeAround(at) != nil }) {
					continue // the reader follows it
				}
			}
			if use != notAUse {
				s.taken[name] = append(places, pythonDefinition{m, n})
			}
		}
	})
}
