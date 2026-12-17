package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// functionUse says what the project does with one of its functions.
type functionUse struct {
	// calls are the calls that the value flow follows.
	calls []analysis.Evidence
	// handed are the places that give the function away: an argument, a decorator, a
	// list, a base class. Who calls it there is not read.
	handed []analysis.Evidence
	// unclear is set when a method with this name is used through an object that is not
	// known: handler._run. It can be this one.
	unclear bool
	// module is set when code outside of any function calls it.
	module bool
	// language is set when only the language itself calls it, as sorted(key=f) does.
	language bool
}

// functionGraph has the uses of each function by its key, and the functions that call it.
type functionGraph struct {
	uses    map[string]*functionUse
	callers map[string][]string
	// built are the places that make an object of a class.
	built map[string][]construction
}

// functionUses reads how the project uses its functions, outside of test files.
func (s *pythonSet) functionUses() *functionGraph {
	uses, callers, built := map[string]*functionUse{}, map[string][]string{}, map[string][]construction{}
	of := func(d pythonDefinition) *functionUse {
		u := uses[d.key()]
		if u == nil {
			u = &functionUse{}
			uses[d.key()] = u
		}
		return u
	}
	family := s.methodFamily()
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || testCode(file) || m.tree.RootNode().HasError() {
			continue
		}
		s.walkModule("finding the uses of functions", m, func(n *sitter.Node) {
			if fn := n; fn.Kind() == "function_definition" {
				for _, d := range decorators(fn) {
					if !s.plainDecorator(m, d) {
						u := of(pythonDefinition{m, fn})
						u.handed = append(append(u.handed, m.evidence("function_mark", d.Parent())), m.importOf(d)...)
					}
				}
			}
			if n.Kind() != "identifier" && n.Kind() != "attribute" && n.Kind() != "lambda" {
				return
			}
			use := useOf(n)
			if use == notAUse {
				return
			}
			if use == isCalled && n.Parent().Kind() == "call" {
				s.addConstruction(built, m, n)
			}
			named := s.functionsNamed(m, n, family)
			if len(named) == 0 && n.Kind() == "attribute" {
				// Only a private method needs this; a public one is read anyway.
				if name := pyText(m, n.ChildByFieldName("attribute")); strings.HasPrefix(name, "_") && !strings.HasPrefix(name, "__") {
					for _, o := range family[name] {
						bound := o.methods[name]
						of(pythonDefinition{bound.module, bound.fn}).unclear = true
					}
				}
			}
			for _, d := range named {
				u := of(d)
				switch call := enclosingCall(n); {
				case use == isCalled:
					around := enclosingFunctions(m, n)
					if slices.Contains(around, d.key()) {
						continue // a call inside of itself does not start it
					}
					callers[d.key()] = append(callers[d.key()], around...)
					u.module = u.module || len(around) == 0
					u.calls = append(u.calls, m.evidence("function_call", n.Parent()))
				case use == isArgument && s.languageCallback(m, call):
					u.language = true
				default:
					at := n.Parent()
					for at.Kind() == "attribute" || use == isArgument && at.Kind() != "call" && at.Parent() != nil {
						at = at.Parent() // ping.delay(x), and the call that gets the function
					}
					u.handed = append(append(u.handed, m.evidence("function_reference", at)), m.importOf(at)...)
				}
			}
		})
	}
	return &functionGraph{uses, callers, built}
}

// importOf returns the line that imports the package behind an expression: for
// @tasks.task, for channel.basic_consume(f) where channel is made by a call of a package.
// The model needs it to know who calls the function.
func (m *pythonModule) importOf(n *sitter.Node) []analysis.Evidence {
	for step := 0; n != nil && step < 16; step++ {
		switch n.Kind() {
		case "call":
			n = n.ChildByFieldName("function")
		case "attribute":
			n = n.ChildByFieldName("object")
		case "argument_list", "await", "parenthesized_expression":
			n = n.NamedChild(0)
		case "identifier":
			name := pyText(m, n)
			if imp := m.imports[name]; imp.node != nil {
				return []analysis.Evidence{m.evidence("package_import", imp.node)}
			}
			n = m.vars[name]
		default:
			return nil
		}
	}
	return nil
}

type useKind int

const (
	notAUse useKind = iota
	isCalled
	isArgument
	isValue
)

// useOf classifies the place in which an expression names a function.
func useOf(n *sitter.Node) useKind {
	p := n.Parent()
	if p == nil {
		return notAUse
	}
	field := func(name string) bool { f := p.ChildByFieldName(name); return f != nil && f.Id() == n.Id() }
	switch p.Kind() {
	case "call":
		return isCalled
	case "attribute":
		if field("attribute") {
			return notAUse
		}
		return isValue // ping.delay(x), ping.__name__
	case "function_definition", "class_definition":
		if n.Kind() != "lambda" {
			return notAUse
		}
	case "keyword_argument":
		if field("name") {
			return notAUse
		}
		return isArgument
	case "argument_list":
		return isArgument
	case "assignment", "augmented_assignment":
		if field("left") {
			return notAUse
		}
	case "decorator":
		return isCalled // what runs is the decorator, with a function and no data
	case "parameters", "lambda_parameters", "default_parameter", "typed_parameter", "typed_default_parameter", "type", "dotted_name", "aliased_import",
		"import_from_statement", "import_statement", "for_statement", "for_in_clause", "global_statement", "nonlocal_statement", "list_splat_pattern", "dictionary_splat_pattern":
		return notAUse
	}
	return isValue
}

// enclosingCall returns the call that takes n as an argument.
func enclosingCall(n *sitter.Node) *sitter.Node {
	p := n.Parent()
	for p != nil && (p.Kind() == "keyword_argument" || p.Kind() == "argument_list") {
		p = p.Parent()
	}
	if p != nil && p.Kind() == "call" {
		return p
	}
	return nil
}

// languageCallbacks call a function with data that the project gives them. The list says
// what may be left out; a function that is handed to anything else stays an entry.
var languageCallbacks = map[string]bool{"map": true, "filter": true, "sorted": true, "min": true, "max": true, "iter": true, "isinstance": true, "callable": true,
	"functools.reduce": true, "functools.cmp_to_key": true, "functools.wraps": true, "functools.update_wrapper": true, "itertools.groupby": true, "re.sub": true, "re.subn": true, "heapq.nlargest": true, "heapq.nsmallest": true,
	"threading.Thread": true, "threading.Timer": true, "multiprocessing.Process": true, "asyncio.to_thread": true, "atexit.register": true, "signal.signal": true}

func (s *pythonSet) languageCallback(m *pythonModule, call *sitter.Node) bool {
	if call == nil {
		return false
	}
	fn := call.ChildByFieldName("function")
	name := pyText(m, fn)
	if fn.Kind() == "attribute" && pyText(m, fn.ChildByFieldName("attribute")) == "sort" {
		return true
	}
	if q := s.qualified(m, name); q != "" {
		return languageCallbacks[q]
	}
	return languageCallbacks[name] && m.funcs[name] == nil && m.vars[name] == nil
}

// plainDecorator reports a mark that hands the function to nobody outside the project:
// one of the language, or a function of the project that wraps it.
func (s *pythonSet) plainDecorator(m *pythonModule, d *sitter.Node) bool {
	if d.Kind() == "call" {
		d = d.ChildByFieldName("function")
	}
	name := pyText(m, d)
	switch name {
	case "property", "staticmethod", "classmethod":
		return true
	}
	switch strings.Split(s.qualified(m, name), ".")[0] {
	case "functools", "contextlib", "abc", "typing", "atexit":
		return true
	}
	if strings.HasSuffix(name, ".setter") || strings.HasSuffix(name, ".getter") || strings.HasSuffix(name, ".deleter") {
		return true
	}
	if wrapper, ok := s.definition(m, d); ok {
		// A project function that keeps the function in a table registers it.
		return wrapper.node.Kind() == "function_definition" && returnsOwnFunction(wrapper)
	}
	return false
}

// returnsOwnFunction reports a function that returns a function which it defines.
func returnsOwnFunction(d pythonDefinition) bool {
	names, found := map[string]bool{}, false
	pyWalk(pyBody(d.node), func(n *sitter.Node) {
		switch n.Kind() {
		case "function_definition":
			names[pyText(d.module, n.ChildByFieldName("name"))] = true
		case "return_statement":
			found = found || n.NamedChildCount() == 1 && names[pyText(d.module, n.NamedChild(0))]
		}
	})
	return found
}

// functionsNamed resolves an expression to the functions of the project that it names.
func (s *pythonSet) functionsNamed(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner) []pythonDefinition {
	if n.Kind() == "attribute" {
		object := pyText(m, n.ChildByFieldName("object"))
		if object == "self" || object == "cls" {
			return methodsNamed(m, n, pyText(m, n.ChildByFieldName("attribute")), family)
		}
	}
	d, ok := s.definition(m, n)
	if !ok || d.node.Kind() == "class_definition" {
		return nil
	}
	return []pythonDefinition{d}
}

// definition resolves a name, a dotted name or a lambda to what the project defines.
// A name that stands for a parameter or a local value is not resolved.
func (s *pythonSet) definition(m *pythonModule, n *sitter.Node) (pythonDefinition, bool) {
	if n == nil {
		return pythonDefinition{}, false
	}
	if n.Kind() == "lambda" {
		return pythonDefinition{m, n}, true
	}
	if n.Kind() != "identifier" && n.Kind() != "attribute" {
		return pythonDefinition{}, false
	}
	name := pyText(m, n)
	root := strings.Split(name, ".")[0]
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Kind() != "function_definition" {
			continue
		}
		names := m.localNamesOf(p)
		if found := names.functions[root]; found != nil && name == root {
			return pythonDefinition{m, found}, true
		} else if found != nil || names.others[root] {
			return pythonDefinition{}, false
		}
	}
	target, key := s.resolve(m, name, 0)
	if target == nil || key == "" {
		return pythonDefinition{}, false
	}
	if fn := target.funcs[key]; fn != nil {
		return pythonDefinition{target, fn}, true
	}
	if v := target.vars[key]; v != nil && (v.Kind() == "class_definition" || v.Kind() == "lambda") {
		return pythonDefinition{target, v}, true
	}
	return pythonDefinition{}, false
}

// localNames are the names that one function binds.
type localNames struct {
	functions map[string]*sitter.Node // functions and classes that stand in it
	others    map[string]bool         // parameters and assigned names
}

// localNamesOf reads the names of a function once.
func (m *pythonModule) localNamesOf(fn *sitter.Node) *localNames {
	if names := m.locals[fn.Id()]; names != nil {
		return names
	}
	names := &localNames{functions: map[string]*sitter.Node{}, others: map[string]bool{}}
	bind := func(target *sitter.Node) {
		pyWalk(target, func(n *sitter.Node) {
			if n.Kind() == "identifier" {
				names.others[pyText(m, n)] = true
			}
		})
	}
	bind(fn.ChildByFieldName("parameters"))
	var look func(*sitter.Node)
	look = func(n *sitter.Node) {
		for i := uint(0); n != nil && i < n.NamedChildCount(); i++ {
			switch c := n.NamedChild(i); c.Kind() {
			case "function_definition", "class_definition":
				names.functions[pyText(m, c.ChildByFieldName("name"))] = c
			case "assignment", "for_statement":
				if left := c.ChildByFieldName("left"); left != nil && left.Kind() != "attribute" && left.Kind() != "subscript" {
					bind(left)
				}
				look(c)
			case "lambda":
			default:
				look(c)
			}
		}
	}
	look(pyBody(fn))
	if m.locals == nil {
		m.locals = map[uintptr]*localNames{}
	}
	m.locals[fn.Id()] = names
	return names
}

// methodFamily groups the methods of the project by name, each with the class that
// defines it and its bases.
func (s *pythonSet) methodFamily() map[string][]*pythonOwner {
	family := map[string][]*pythonOwner{}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || testCode(file) || m.tree.RootNode().HasError() {
			continue
		}
		s.walkModule("finding the classes", m, func(n *sitter.Node) {
			if n.Kind() != "class_definition" {
				return
			}
			o := s.ownerOf(pythonDefinition{m, n})
			for _, fn := range classFunctions(n) {
				name := pyText(m, fn.ChildByFieldName("name"))
				family[name] = append(family[name], o)
			}
		})
	}
	return family
}

// methodsNamed returns the methods that self.name can mean: those of the class, of its
// bases and of the classes that extend it.
func methodsNamed(m *pythonModule, n *sitter.Node, name string, family map[string][]*pythonOwner) []pythonDefinition {
	class := n.Parent()
	for class != nil && class.Kind() != "class_definition" {
		class = class.Parent()
	}
	if class == nil {
		return nil
	}
	var here *pythonOwner
	own := pythonDefinition{m, class}.key()
	contains := func(o *pythonOwner, key string) bool {
		for _, c := range o.classes {
			if c.key() == key {
				return true
			}
		}
		return false
	}
	if cached := m.owners[class.Id()]; cached != nil {
		here = cached
	}
	var out []pythonDefinition
	for _, o := range family[name] {
		if contains(o, own) || here != nil && contains(here, o.classes[0].key()) {
			for _, fn := range classFunctions(o.classes[0].node) {
				if pyText(o.classes[0].module, fn.ChildByFieldName("name")) == name {
					out = append(out, pythonDefinition{o.classes[0].module, fn})
				}
			}
		}
	}
	return out
}

// ownerOf is owner, read once for each class.
func (s *pythonSet) ownerOf(class pythonDefinition) *pythonOwner {
	if class.module.owners == nil {
		class.module.owners = map[uintptr]*pythonOwner{}
	}
	o := class.module.owners[class.node.Id()]
	if o == nil {
		o = s.owner(class)
		class.module.owners[class.node.Id()] = o
	}
	return o
}
