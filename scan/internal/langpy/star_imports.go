package langpy

import (
	"cmp"
	"math"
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

// ways returns where a name can come from, the last statement of the module first, without
// those that a later one replaces. It is not sure when a file with a star import that applies
// could not be read whole, or builds its __all__ while it runs.
func (s *pythonSet) ways(at pythonPlace) (ways []pythonWay, sure bool) {
	type statement struct {
		node   *sitter.Node
		way    pythonWay
		unsure bool
		unread bool // the file of a star, which could give any name
	}
	m := at.module
	root, rest, _ := strings.Cut(at.name, ".")
	last, named := m.imports[root]
	if !named && len(m.stars) == 0 {
		return []pythonWay{{pythonPlace: at, own: true}}, true
	}
	var all []statement
	for imp := &last; named && imp != nil; imp = imp.before {
		to, _ := s.importedPlace(m, *imp, rest)
		all = append(all, statement{node: imp.node, way: pythonWay{pythonPlace: to}})
	}
	for _, star := range m.stars {
		from := s.importModule(m, star.module)
		if from == nil || from == m {
			continue
		}
		if from.tree.RootNode().HasError() {
			all = append(all, statement{node: star.node, unread: true})
		} else if gives, sure := s.gives(from, root, map[*pythonModule]bool{m: true}); gives {
			all = append(all, statement{node: star.node, way: pythonWay{pythonPlace: pythonPlace{from, at.name}, star: true}, unsure: !sure})
		}
	}
	if own := m.ownBindings(root); !named && len(own) > 0 {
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
	if _, ok := m.imports[name]; ok || len(m.ownBindings(name)) > 0 {
		return true, known
	}
	for _, star := range m.stars {
		if from := s.importModule(m, star.module); from != nil {
			if gives, sure := s.gives(from, name, seen); gives {
				return true, known && sure
			}
		}
	}
	return false, true
}

// exported reads __all__: the names of its literal list, nil without one. It is not known when
// the module builds it in another way.
func (m *pythonModule) exported() (names []string, known bool) {
	own := m.ownBindings("__all__")
	if len(own) == 0 {
		return nil, true
	}
	if len(own) > 1 || own[0].Kind() != "assignment" {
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
			if !ok {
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

// starred is what a name stands for when its last import goes through a star.
type starred struct {
	pythonDefinition
	// sure: no other import leads to other code. once: its module gives it one value.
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
	for scope := scopeAround(n); scope != nil; scope = scopeAround(scope) {
		if len(m.bindingsIn(scope, root)) > 0 {
			return starred{}
		}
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

// throughStar follows the last import of a name from file to file.
func (s *pythonSet) throughStar(start pythonPlace) starred {
	at, star, seen := start, false, map[pythonPlace]bool{}
	for !seen[at] {
		if len(seen) == maxImportPlaces {
			return starred{full: star}
		}
		seen[at] = true
		ways, _ := s.ways(at)
		if len(ways) == 0 || ways[0].module == nil {
			return starred{}
		}
		if !ways[0].own {
			at, star = ways[0].pythonPlace, star || ways[0].star
			continue
		}
		own := at.module.ownBindings(at.name)
		if !star || len(own) == 0 {
			return starred{}
		}
		d, ok := s.boundBy(at.module, at.name, own[len(own)-1:], 0, false)
		if !ok {
			return starred{}
		}
		return starred{pythonDefinition: d, sure: s.leadsOnlyTo(at, start, map[pythonPlace]bool{}), once: len(own) == 1}
	}
	return starred{}
}
