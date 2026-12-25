package langpy

import (
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// This file finds the one method that an object of a project class has, for followed_methods.go.
// It checks definitions, bases, decorators, plain assignments and setattr. Code that replaces a
// method in another way while the program runs is not seen: such ways have no end, and a record
// of the method as it is written hides nothing.

// foundMethod is the one definition of a method in a class, or none. unsure: code that is not
// read can give another one.
type foundMethod struct {
	pythonDefinition
	unsure bool
}

type classMember struct{ class, name string }

// methodIn finds the method that an object of exactly this class has.
func (s *pythonSet) methodIn(class pythonDefinition, name string) foundMethod {
	facts, key := s.classes(), classMember{class.key(), name}
	if found, ok := facts.methods[key]; ok {
		return found
	}
	facts.methods[key] = foundMethod{unsure: true} // for a class that extends itself
	found := s.findMethod(class, name)
	facts.methods[key] = found
	return found
}

func (s *pythonSet) findMethod(class pythonDefinition, name string) foundMethod {
	m, unsure := class.module, foundMethod{unsure: true}
	if s.openClass(class) || declaresName(m, class.node, name) {
		return unsure
	}
	if own := m.bindingsIn(class.node, name); len(own) > 0 {
		d := pythonDefinition{m, own[0]}
		if len(own) == 1 && d.node.Kind() == "function_definition" && standsIn(d.node, class.node) && s.keepsCode(d) {
			return foundMethod{pythonDefinition: d}
		}
		return unsure
	}
	var found foundMethod
	for _, b := range s.basesOf(class) {
		switch b.kind {
		case projectBase:
			next := s.methodIn(b.class, name)
			if !b.certain || next.unsure || found.node != nil && next.node != nil && found.key() != next.key() {
				return unsure // two bases with a method each: their order alone does not decide
			}
			if found.node == nil {
				found = next
			}
		case harmlessBase:
		default:
			if found.node == nil {
				return unsure // it can have the method too
			}
		}
	}
	return found
}

// standsIn reports a function that is a statement of the class itself, and of no if or try in it.
func standsIn(fn, class *sitter.Node) bool {
	at := fn.Parent()
	if at != nil && at.Kind() == "decorated_definition" {
		at = at.Parent()
	}
	return at != nil && at.Parent() != nil && at.Parent().Id() == class.Id()
}

// declaresName reports a field name: type without a value in the class. An object gets it later.
func declaresName(m *pythonModule, class *sitter.Node, name string) bool {
	body := class.ChildByFieldName("body")
	for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
		if c := body.NamedChild(i); c.Kind() == "expression_statement" && c.NamedChildCount() > 0 && declaresOnly(c.NamedChild(0)) &&
			pyText(m, c.NamedChild(0).ChildByFieldName("left")) == name {
			return true
		}
	}
	return false
}

// Decorators that run the code of what they mark: by name, and by the module they come from.
var (
	keepingMarks   = map[string]bool{"staticmethod": true, "classmethod": true, "functools.cache": true, "functools.lru_cache": true, "functools.total_ordering": true}
	keepingModules = map[string]bool{"abc": true, "typing": true, "contextlib": true, "dataclasses": true}
)

// keepsCode reports a function or class whose marks are all known to run its own code.
func (s *pythonSet) keepsCode(d pythonDefinition) bool {
	for _, mark := range decoratorNames(d.module, d.node) {
		q := s.qualified(d.module, mark)
		if !keepingMarks[mark] && !keepingMarks[q] && !keepingModules[strings.Split(q, ".")[0]] {
			return false
		}
	}
	return true
}

// openClass reports a class whose code, or that of a project base, can decide at run time what a
// name of it is or what making an object gives: then no method of it is certain.
func (s *pythonSet) openClass(class pythonDefinition) bool {
	facts, key := s.classes(), class.key()
	if open, ok := facts.open[key]; ok {
		return open
	}
	facts.open[key] = false // for a class that extends itself
	m := class.module
	// A class in a function can use the values of that function, which are not read here.
	open := m.bindingIndex().dynamic || scopeAround(class.node) != nil || !s.keepsCode(class) || len(m.bindingsIn(class.node, "__new__")) > 0 || len(m.bindingsIn(class.node, "__getattribute__")) > 0
	for _, b := range s.basesOf(class) {
		open = open || b.kind == metaBase || b.kind == madeBase || b.kind == projectBase && s.openClass(b.class)
	}
	facts.open[key] = open
	return open
}

// baseKind says what a base of a class can do to its methods.
type baseKind int

const (
	projectBase  baseKind = iota // a class of the project
	harmlessBase                 // it has no method that code calls, as object, ABC or an option True
	packageBase                  // a class of a package or of the language, which can have any method
	unknownBase                  // a name that can stand for any class
	madeBase                     // the result of a call: any class, with any metaclass
	metaBase                     // no base but the metaclass or another option, which can change every method
)

type classBase struct {
	kind  baseKind
	class pythonDefinition // of projectBase
	name  string
	// certain: the name has one binding. Without it the class only counts as one that can extend.
	certain bool
}

func (s *pythonSet) basesOf(class pythonDefinition) []classBase {
	var out []classBase
	m, list := class.module, class.node.ChildByFieldName("superclasses")
	for i := uint(0); list != nil && i < list.NamedChildCount(); i++ {
		if n := list.NamedChild(i); n.Kind() != "comment" {
			out = append(out, s.baseOf(m, n))
		}
	}
	return out
}

func (s *pythonSet) baseOf(m *pythonModule, n *sitter.Node) classBase {
	if n.Kind() == "keyword_argument" {
		value := n.ChildByFieldName("value")
		if value == nil {
			return classBase{kind: metaBase}
		}
		if k := value.Kind(); k == "true" || k == "false" || k == "none" || strings.HasPrefix(s.qualified(m, pyText(m, value)), "abc.") {
			return classBase{kind: harmlessBase}
		}
		return classBase{kind: metaBase}
	}
	if n.Kind() == "subscript" {
		n = n.ChildByFieldName("value") // Generic[T]
	}
	if d, ok := s.definition(m, n); ok && d.node.Kind() == "class_definition" {
		one, sure := s.boundTo(m, n)
		return classBase{class: d, name: functionName(d), certain: sure && one.key() == d.key()}
	}
	text, called := pyText(m, n), n.Kind() != "identifier" && n.Kind() != "attribute"
	if called {
		text = pyText(m, n.ChildByFieldName("function"))
	}
	q := s.qualified(m, text)
	b := classBase{kind: unknownBase, name: q[strings.LastIndexByte(q, '.')+1:]}
	switch {
	case !called && (text == "object" || plainBases[strings.Split(q, ".")[0]]):
		b.kind = harmlessBase
	case q == "collections.namedtuple", called && plainBases[strings.Split(q, ".")[0]]:
		b.kind = packageBase
	case called:
		b.kind = madeBase
	case s.outsideBase(m, n, q != ""):
		b.kind = packageBase
	}
	return b
}

// outsideBase reports a base that is certainly a class of a package or of the language: a name
// that is imported once from no file of the project, a name that nothing binds, or what a call of
// a package gave that got no class of the project: Base = declarative_base(), db.Model.
func (s *pythonSet) outsideBase(m *pythonModule, n *sitter.Node, imported bool) bool {
	dotted := n.Kind() == "attribute"
	for n.Kind() == "attribute" {
		n = n.ChildByFieldName("object")
	}
	if n.Kind() != "identifier" || (pyLine{f: &pythonFlow{module: m}}).bindings().Opened(0) {
		return false
	}
	named := m.bindingsIn(nil, pyText(m, n))
	if len(named) != 1 {
		return len(named) == 0 && !dotted
	}
	if imported {
		return true
	}
	d, ok := s.boundTo(m, n)
	if !ok || d.node.Kind() != "call" || s.qualified(d.module, pyText(d.module, d.node.ChildByFieldName("function"))) == "" {
		return false
	}
	project := false
	pyWalk(d.node.ChildByFieldName("arguments"), func(a *sitter.Node) {
		given, ok := s.definition(d.module, a)
		project = project || ok && given.node.Kind() == "class_definition"
	})
	return !project
}

// classFacts are the classes of the project outside its tests, and what its code writes to them.
type classFacts struct {
	methods map[classMember]foundMethod
	open    map[string]bool // see openClass
	// below keeps whether a class below one can have another method; see replacedBelow.
	below map[classMember]bool
	// extends are the classes below a class, by its key, and below the name of a package's class,
	// which can be a file of the project that was not found.
	extends, named map[string][]pythonDefinition
	// loose are the classes with a base that is not known: it can be any class.
	loose []pythonDefinition
	// written are the names of attributes that any file sets on an object, and replaced those
	// that it sets on another one than self.
	written, replaced map[string]bool
	// unread are the files that the parser could not read whole. anything: a class can exist that
	// no statement shows.
	unread   []*pythonModule
	anything bool
}

func (s *pythonSet) classes() *classFacts {
	if s.methods.facts != nil {
		return s.methods.facts
	}
	facts := &classFacts{methods: map[classMember]foundMethod{}, open: map[string]bool{}, below: map[classMember]bool{}, extends: map[string][]pythonDefinition{},
		named: map[string][]pythonDefinition{}, written: map[string]bool{}, replaced: map[string]bool{}}
	s.methods.facts = facts
	for _, file := range s.files {
		m := s.modules[file]
		if testCode(file) || !strings.HasSuffix(file, ".py") {
			continue
		}
		if m == nil {
			facts.anything = true
			continue
		}
		if m.tree.RootNode().HasError() {
			facts.unread = append(facts.unread, m)
		}
		maps.Copy(facts.written, m.bindingIndex().attributes)
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) { facts.read(s, m, n) })
	}
	return facts
}

func (facts *classFacts) read(s *pythonSet, m *pythonModule, n *sitter.Node) {
	switch n.Kind() {
	case "class_definition":
		class := pythonDefinition{m, n}
		loose := false
		for _, b := range s.basesOf(class) {
			switch b.kind {
			case projectBase:
				facts.extends[b.class.key()] = append(facts.extends[b.class.key()], class)
				loose = loose || !b.certain
			case packageBase:
				facts.named[b.name] = append(facts.named[b.name], class)
			case unknownBase, madeBase:
				loose = true
			}
		}
		if loose {
			facts.loose = append(facts.loose, class)
		}
	case "assignment":
		pyWalk(n.ChildByFieldName("left"), func(t *sitter.Node) {
			if t.Kind() == "attribute" && pyText(m, t.ChildByFieldName("object")) != "self" {
				facts.replaced[pyText(m, t.ChildByFieldName("attribute"))] = true
			}
		})
	case "call":
		args := pyArgs(n)
		switch name := pyText(m, n.ChildByFieldName("function")); {
		case name == "type" && len(args) == 3:
			facts.anything = true
		case name == "setattr" && len(args) > 1:
			if name, ok := pyLiteral(m, args[1]); ok {
				facts.written[name], facts.replaced[name] = true, true
			} else if d, ok := s.definition(m, args[0]); ok && d.node.Kind() == "class_definition" {
				facts.open[d.key()] = true
			}
		}
	}
}

// replaced reports a method that other code can put in the place of this one: an assignment in
// any file, or for an object of a class below, the method that this class has.
func (s *pythonSet) replaced(r methodReceiver, name string, method foundMethod) bool {
	facts := s.classes()
	if facts.written[name] || facts.written[functionName(r.class)] {
		return true
	}
	if !r.below {
		return false
	}
	key := classMember{r.class.key(), name}
	other, ok := facts.below[key]
	if !ok {
		other = s.replacedBelow(r.class, name, method)
		facts.below[key] = other
	}
	return other
}

// replacedBelow reports that a class below can exist that has not certainly the same method.
func (s *pythonSet) replacedBelow(class pythonDefinition, name string, method foundMethod) bool {
	facts := s.classes()
	if facts.anything || slices.ContainsFunc(facts.unread, func(m *pythonModule) bool { return strings.Contains(string(m.src), name) }) {
		return true
	}
	// The classes that certainly extend it have the same method, and those that can extend it
	// have none of their own, also not from another base.
	seen, next := map[string]bool{class.key(): true}, slices.Clone(facts.extends[class.key()])
	for i := 0; i < len(next); i++ {
		if d := next[i]; !seen[d.key()] {
			seen[d.key()] = true
			next = append(next, facts.extends[d.key()]...)
			if other := s.methodIn(d, name); other.unsure || other.node == nil || other.key() != method.key() {
				return true
			}
		}
	}
	return s.anyHas(slices.Concat(facts.loose, facts.named[functionName(class)]), seen, name, method)
}

// anyHas reports a class of the list, or below one, with a method of this name that is another.
func (s *pythonSet) anyHas(list []pythonDefinition, seen map[string]bool, name string, method foundMethod) bool {
	facts := s.classes()
	for i := 0; i < len(list); i++ {
		d := list[i]
		if seen[d.key()] {
			continue
		}
		seen[d.key()] = true
		list = append(list, facts.extends[d.key()]...)
		if len(d.module.bindingsIn(d.node, name)) > 0 && d.key() != (pythonDefinition{method.module, scopeAround(method.node)}).key() {
			return true
		}
		for _, b := range s.basesOf(d) {
			if b.kind == projectBase {
				if other := s.methodIn(b.class, name); other.node != nil && other.key() != method.key() {
					return true
				}
			}
		}
	}
	return false
}
