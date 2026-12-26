package langpy

import (
	"cmp"
	"math"
	"path"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// from lib import * gives each name of lib. It counts as one more import of a name, but only
// when the file it reads gives that name. import_certain.go asks here where a name can come
// from; followed_methods.go and star_routes.go ask what it stands for when only a star says so.

// followStarsOff switches off what follows a star. Only tests set it.
var followStarsOff bool

// pythonWay is one place that a name can come from. Without a module it is in a package.
// own: the module itself gives the name another value than an import.
type pythonWay struct {
	pythonPlace
	own, star bool
}

// pythonWays is the answer of ways.
type pythonWays struct {
	ways []pythonWay
	sure bool
}

// starFile is an import * of a file of the project.
type starFile struct {
	node *sitter.Node
	from *pythonModule
}

// starsOf returns the stars of a module that can run. Of several for one file in one block only
// the last counts: it replaces what the others give.
func (s *pythonSet) starsOf(m *pythonModule) []starFile {
	if m.starFilesReady {
		return m.starFiles
	}
	type place struct {
		block uintptr
		from  *pythonModule
	}
	seen := map[place]bool{}
	for _, star := range slices.Backward(m.stars) {
		from := s.importModule(m, star.module)
		if at := (place{star.node.Parent().Id(), from}); from != nil && from != m && !seen[at] && !onlyForTypes(m, star.node) {
			seen[at] = true
			m.starFiles = append(m.starFiles, starFile{star.node, from})
		}
	}
	m.starFilesReady = true
	return m.starFiles
}

// submodule returns the file of a package with this name.
func (s *pythonSet) submodule(m *pythonModule, name string) *pythonModule {
	if name == "" || path.Base(m.file) != "__init__.py" {
		return nil
	}
	return s.importModule(m, "."+name)
}

// ways returns where a name can come from, the last statement of the module first, without
// those that a later one replaces. It is not sure when a file with a star import that applies
// could not be read whole, or builds its __all__ while it runs.
func (s *pythonSet) ways(at pythonPlace) (ways []pythonWay, sure bool) {
	found, ok := s.waysOf[at]
	if !ok {
		found.ways, found.sure = s.findWays(at)
		if s.waysOf == nil {
			s.waysOf = map[pythonPlace]pythonWays{}
		}
		s.waysOf[at] = found
	}
	return found.ways, found.sure
}

func (s *pythonSet) findWays(at pythonPlace) (ways []pythonWay, sure bool) {
	type statement struct {
		node   *sitter.Node
		way    pythonWay
		unsure bool
		unread bool // the file of a star, which could give any name
	}
	m := at.module
	root, rest, _ := strings.Cut(at.name, ".")
	last, named := m.imports[root]
	own := m.ownBindings(root)
	if !named && len(m.stars) == 0 && (len(own) > 0 || s.submodule(m, root) == nil) {
		return []pythonWay{{pythonPlace: at, own: true}}, true
	}
	var all []statement
	for imp := &last; named && imp != nil; imp = imp.before {
		to, _ := s.importedPlace(m, *imp, rest)
		all = append(all, statement{node: imp.node, way: pythonWay{pythonPlace: to}})
	}
	for _, star := range s.starsOf(m) {
		from := star.from
		if from.tree.RootNode().HasError() {
			all = append(all, statement{node: star.node, unread: true})
		} else if gives, sure := s.gives(from, root, map[*pythonModule]bool{m: true}); gives {
			all = append(all, statement{node: star.node, way: pythonWay{pythonPlace: pythonPlace{from, at.name}, star: true}, unsure: !sure})
		}
	}
	// Beside an import of a package the definition of the file counts, as in resolve.
	if (!named || all[0].way.module == nil) && len(own) > 0 {
		all = append(all, statement{node: wholeStatement(own[len(own)-1]), way: pythonWay{pythonPlace: at, own: true}})
	}
	slices.SortStableFunc(all, func(a, b statement) int { return cmp.Compare(b.node.StartByte(), a.node.StartByte()) })
	sure = true
	unread := false
	replaced := uint(math.MaxUint) // a statement from here on is replaced by a later one
	for i, st := range all {
		types := onlyForTypes(m, st.node)
		if st.node.StartByte() >= replaced || types && i > 0 {
			continue
		}
		if st.unread {
			unread = true
			continue
		}
		ways, sure = append(ways, st.way), sure && !st.unsure
		if !types {
			replaced = min(replaced, blockOf(st.node).StartByte())
		}
	}
	if sub := s.submodule(m, root); len(all) == 0 && sub != nil {
		return []pythonWay{{pythonPlace: pythonPlace{sub, rest}}}, true
	}
	return ways, sure && !(unread && len(ways) > 0 && ways[0].star)
}

// gives reports whether an import * of a module brings a name: those of its __all__, or
// without one each that does not start with _. The module can have it from a star itself.
func (s *pythonSet) gives(m *pythonModule, name string, seen map[*pythonModule]bool) (gives, sure bool) {
	if seen[m] {
		return false, true
	}
	if len(seen) == maxImportPlaces {
		return true, false
	}
	seen[m] = true
	listed, known := m.exported()
	if known && listed == nil && strings.HasPrefix(name, "_") || listed != nil && !slices.Contains(listed, name) {
		return false, true
	}
	if len(m.ownBindings(name)) > 0 {
		return true, known
	}
	if last, ok := m.imports[name]; ok {
		for imp := &last; imp != nil; imp = imp.before {
			if !onlyForTypes(m, imp.node) {
				return true, known
			}
		}
	}
	for _, star := range s.starsOf(m) {
		if gives, sure := s.gives(star.from, name, seen); gives {
			return true, known && sure
		}
	}
	// A listed name is given, also when no statement here shows where it comes from. A file of
	// a package is a name of it when some code has imported it.
	return listed != nil || s.submodule(m, name) != nil, listed != nil
}

// exportedNames is the answer of exported.
type exportedNames struct {
	names []string
	known bool
}

// exported reads __all__: the names of its literal list, nil without one. It is not known when
// the module does anything else with it, so no list of the ways to change it is needed.
func (m *pythonModule) exported() (names []string, known bool) {
	if m.exports == nil {
		m.exports = &exportedNames{}
		m.exports.names, m.exports.known = m.readExported()
	}
	return m.exports.names, m.exports.known
}

func (m *pythonModule) readExported() (names []string, known bool) {
	uses := 0
	pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "identifier" && pyText(m, n) == "__all__" {
			uses++
		}
	})
	if uses == 0 {
		return nil, true
	}
	own := m.ownBindings("__all__")
	if uses > 1 || len(own) != 1 || own[0].Kind() != "assignment" || wholeStatement(own[0]).Parent().Kind() != "module" {
		return nil, false
	}
	list := unwrapped(own[0].ChildByFieldName("right"))
	if list == nil || list.Kind() != "list" && list.Kind() != "tuple" {
		return nil, false
	}
	names = []string{}
	for i := uint(0); i < list.NamedChildCount(); i++ {
		if n := list.NamedChild(i); n.Kind() != "comment" {
			name, ok := pyLiteral(m, n)
			if !ok || strings.Contains(pyText(m, n), "\\") {
				return nil, false
			}
			names = append(names, name)
		}
	}
	return names, true
}

// notOwn are the uses in the list of bindingsIn that give the name no value of the module.
var notOwn = map[string]bool{"import_statement": true, "import_from_statement": true, "decorator": true, "await": true, "dictionary_splat": true}

// ownBindings returns the statements that bind a name in the module, without the imports.
func (m *pythonModule) ownBindings(name string) []*sitter.Node {
	var out []*sitter.Node
	for _, b := range m.bindingsIn(nil, name) {
		// A binding before a star stands in the list twice.
		if !notOwn[b.Kind()] && (len(out) == 0 || out[len(out)-1].Id() != b.Id()) {
			out = append(out, b)
		}
	}
	return out
}

// wholeStatement returns the statement of a binding, with the marks of a function.
func wholeStatement(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil && (p.Kind() == "decorated_definition" || p.Kind() == "expression_statement"); p = n.Parent() {
		n = p
	}
	return n
}

// starred is what a name stands for in a file with an import *.
type starred struct {
	pythonDefinition
	// star: its last import goes through a star.
	star bool
	// sure: no other import leads to other code. once: on the way each module has one
	// statement that gives it.
	sure, once bool
	// full: the limit of places was reached before the end.
	full bool
}

// starredAt answers for a name or a dotted name in the code. A name of a function around it
// comes from no star.
func (s *pythonSet) starredAt(m *pythonModule, n *sitter.Node) starred {
	if n == nil || n.Kind() != "identifier" && n.Kind() != "attribute" || followStarsOff || !s.hasStars {
		return starred{}
	}
	name := pyText(m, n)
	root, _, _ := strings.Cut(name, ".")
	if m.localName(n, root) {
		return starred{}
	}
	at := pythonPlace{m, name}
	found, ok := s.starredNames[at]
	if !ok {
		found = s.throughStar(at)
		if s.starredNames == nil {
			s.starredNames = map[pythonPlace]starred{}
		}
		s.starredNames[at] = found
	}
	return found
}

// localName reports a name that a function around it binds. The names of a class are not seen in
// its functions.
func (m *pythonModule) localName(n *sitter.Node, name string) bool {
	for scope := scopeAround(n); scope != nil; scope = scopeAround(scope) {
		if scope.Kind() != "class_definition" && len(m.bindingsIn(scope, name)) > 0 {
			return true
		}
	}
	return false
}

// starReplaces reports that a name can stand for other code than for want, and that an import *
// stands on one of the ways.
func (s *pythonSet) starReplaces(want, at pythonPlace) bool {
	return s.hasStars && s.viaStar(at, map[pythonPlace]bool{}) && !s.leadsOnlyTo(want, at, false, map[pythonPlace]bool{})
}

// replacedHere asks the same for a name or a dotted name in the code.
func (s *pythonSet) replacedHere(m *pythonModule, n *sitter.Node) bool {
	if !s.hasStars || n == nil || n.Kind() != "identifier" && n.Kind() != "attribute" {
		return false
	}
	name := pyText(m, n)
	root, _, _ := strings.Cut(name, ".")
	target, key := s.resolve(m, name, 0)
	return target != nil && !m.localName(n, root) && s.starReplaces(pythonPlace{target, key}, pythonPlace{m, name})
}

func (s *pythonSet) viaStar(at pythonPlace, seen map[pythonPlace]bool) bool {
	if seen[at] || len(seen) == maxImportPlaces {
		return false
	}
	seen[at] = true
	ways, _ := s.ways(at)
	return slices.ContainsFunc(ways, func(w pythonWay) bool {
		return w.star || !w.own && w.module != nil && s.viaStar(w.pythonPlace, seen)
	})
}

// throughStar follows the last import of a name from file to file.
func (s *pythonSet) throughStar(start pythonPlace) starred {
	at, star, once, seen := start, false, true, map[pythonPlace]bool{}
	for !seen[at] {
		if len(seen) == maxImportPlaces {
			return starred{full: star}
		}
		seen[at] = true
		ways, _ := s.ways(at)
		if len(ways) == 0 || ways[0].module == nil {
			return starred{}
		}
		once = once && len(ways) == 1
		if !ways[0].own {
			root, _, _ := strings.Cut(at.name, ".")
			once = once && len(at.module.ownBindings(root)) == 0
			at, star = ways[0].pythonPlace, star || ways[0].star
			continue
		}
		own := at.module.ownBindings(at.name)
		if len(own) == 0 {
			return starred{}
		}
		d, ok := s.boundBy(at.module, at.name, own[len(own)-1:], 0, false)
		if !ok {
			return starred{}
		}
		return starred{pythonDefinition: d, star: star, sure: s.leadsOnlyTo(at, start, false, map[pythonPlace]bool{}), once: once && len(own) == 1}
	}
	return starred{}
}
