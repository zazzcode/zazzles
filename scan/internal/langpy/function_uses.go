package langpy

import (
	"iter"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// functionUse says what the project does with one of its functions.
type functionUse struct {
	// calls are the calls that the value flow follows.
	calls []analysis.Evidence
	// handed are the places that give the function away: an argument, a decorator, a
	// list, a base class. Who calls it there is not read.
	handed []analysis.Evidence
	// unclear is set when a method with this name is used through an object that is not
	// known: handler._run, get_service().run. It can be this one.
	unclear bool
	// module is set when code outside of any function calls it.
	module bool
	// moduleOpen is set when such code calls it with data, also as a decorator with
	// arguments does, or hands it to the language: Thread(target=f, args=(c,)), map(f, items).
	// No code outside of a function is read, so such a function is a root, also when the
	// call passes fixed values: whether they are fixed is the model's question (rule 2 of
	// functions-called-from-outside.md).
	moduleOpen bool
	// unresolved are calls that can name this method or function but are not resolved to
	// it: get_service().run(c), an import inside a function. At most maxUnresolvedLines.
	unresolved []analysis.Evidence
	// language is set when only the language itself calls it, as sorted(key=f) does.
	language bool
}

// nameIndex says which names of a module can stand for a function of the project. A name
// that none of them is cannot, and is not resolved: resolving walks up the tree, and that
// made a line of 2,000 names take half a minute.
type nameIndex struct {
	// defined are the names of the functions and classes in each module, at any depth.
	defined map[*pythonModule]map[string]bool
	// imported are the names that an import binds anywhere in a module, also inside a
	// function, with the module they come from. star are the modules of import *.
	imported map[*pythonModule]map[string]string
	star     map[*pythonModule][]string
	// top are the functions of the project that stand on the level of a module, by name.
	top map[string][]pythonDefinition
	// folders are the folder names and file names of the project: a module that starts
	// with one of them can be the project's own, although it is not resolved.
	folders map[string]bool
}

// functionGraph has the uses of each function by its key, and the functions that call it.
type functionGraph struct {
	uses    map[string]*functionUse
	callers map[string][]string
	// callbacks are the functions that hand each function to the language, as b does with
	// map(run, items): b is the caller on that edge, although b does not call run itself.
	callbacks map[string][]analysis.Span
	// built are the places that make an object of a class.
	built map[string][]construction
}

// functionUses reads how the project uses its functions, outside of test files.
func (s *pythonSet) functionUses() *functionGraph {
	uses, callers, built := map[string]*functionUse{}, map[string][]string{}, map[string][]construction{}
	callbacks := map[string][]analysis.Span{}
	of := func(d pythonDefinition) *functionUse {
		u := uses[d.key()]
		if u == nil {
			u = &functionUse{}
			uses[d.key()] = u
		}
		return u
	}
	family, names := s.methodFamily()
	methodUnclear := map[string]bool{}
	// unresolvedLines keeps the first lines of the calls that are not resolved, by name. They
	// go to the functions of that name at the end: x.get stands in many places. A line of a
	// test file is never a mention (analysis.AddFunctionMentions), so it takes no place here.
	unresolvedLines := map[string][]analysis.Evidence{}
	keepLine := func(name string, m *pythonModule, n *sitter.Node) {
		if len(unresolvedLines[name]) < maxUnresolvedLines && !lang.TestFile(m.file) {
			at := n
			if p := n.Parent(); p != nil && p.Kind() == "call" {
				at = p
			}
			unresolvedLines[name] = append(unresolvedLines[name], m.evidence(analysis.FunctionMentionKind, at))
		}
	}
	unclear := func(name string) {
		for _, d := range names.top[name] {
			of(d).unclear = true
		}
	}
	s.defsIn = map[defInKey]defInResult{}
	defer func() { s.defsIn = nil }()
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || testCode(file) || m.tree.RootNode().HasError() {
			if s.values != nil {
				s.valuesOfSkipped(file, m) // the collection reads a test with an entry, or says why not
			}
			continue
		}
		s.walkModuleScoped("finding the uses of functions", m, func(n *sitter.Node, kind string, at pyPlace) {
			if s.values != nil {
				s.noteValue(m, n, kind, at) // the collection of value uses, beside the uses
			}
			if fn := n; kind == "function_definition" {
				for _, d := range decorators(fn) {
					if !s.plainDecorator(m, d) {
						u := of(pythonDefinition{m, fn})
						u.handed = append(append(u.handed, m.evidence("function_mark", d.Parent())), m.importOf(d)...)
					}
				}
			}
			if kind != "identifier" && kind != "attribute" && kind != "lambda" {
				return
			}
			use := useOfIn(n, at.parent)
			if use == notAUse || kind != "lambda" && !names.mayName(m, n, family) {
				return
			}
			if use == isCalled && at.parent.Kind() == "call" {
				s.addConstruction(built, m, n)
			}
			named := s.functionsNamedIn(m, n, family, &at)
			if len(named) == 0 && n.Kind() == "attribute" {
				// get_service().run(c), registry.get('svc').run(c), svc.run(c) with a
				// parameter svc: each method of that name can be the one, public or private,
				// although the project also calls it with a constant elsewhere.
				if name := pyText(m, n.ChildByFieldName("attribute")); !strings.HasPrefix(name, "__") && family[name] != nil {
					keepLine("."+name, m, n)
					if !methodUnclear[name] {
						methodUnclear[name] = true // once for each name: x.get stands in many places
						for _, o := range family[name] {
							bound := o.methods[name]
							of(pythonDefinition{bound.module, bound.fn}).unclear = true
						}
					}
				}
			}
			if len(named) == 0 && names.ownImport(m, n) {
				// from app.utils import run, an import inside a function, import *: the
				// project can call its own function here, but the name is not resolved.
				unclear(lastName(m, n))
				keepLine(lastName(m, n), m, n)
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
					if len(around) == 0 && openModuleCall(n.Parent()) {
						u.moduleOpen = true
					}
					u.calls = append(u.calls, m.evidence("function_call", n.Parent()))
				case use == isArgument && s.languageCallback(m, call):
					// The language calls it for the function around: Thread(target=f),
					// map(f, items). That function leads to it, although the value flow
					// does not follow the call; see unfollowedCalls. Code outside of any
					// function is not read: there the call is the one that the model sees,
					// as a call of the function itself (openModuleCall).
					u.language = true
					around := enclosingFunctions(m, n)
					if len(around) == 0 {
						u.module, u.moduleOpen = true, true
						u.calls = append(u.calls, m.evidence("function_call", call))
					}
					if !slices.Contains(around, d.key()) {
						callers[d.key()] = append(callers[d.key()], around...)
						if fn := nearestFunction(n); fn != nil {
							callbacks[d.key()] = append(callbacks[d.key()], parse.Span(m.file, fn))
						}
					}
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
	if s.values != nil {
		s.values.read = true
	}
	// The lines of calls that are not resolved go to each function that they can name.
	for name, lines := range unresolvedLines {
		if method, ok := strings.CutPrefix(name, "."); ok {
			for _, o := range family[method] {
				bound := o.methods[method]
				u := of(pythonDefinition{bound.module, bound.fn})
				u.unresolved = appendLines(u.unresolved, lines)
			}
			continue
		}
		for _, d := range names.top[name] {
			u := of(d)
			u.unresolved = appendLines(u.unresolved, lines)
		}
	}
	return &functionGraph{uses, callers, callbacks, built}
}

// maxUnresolvedLines bounds the lines of calls that are not resolved, for one function.
const maxUnresolvedLines = 8

// appendLines adds lines that are not there yet, up to maxUnresolvedLines.
func appendLines(to, lines []analysis.Evidence) []analysis.Evidence {
	for _, l := range lines {
		if len(to) < maxUnresolvedLines && !slices.ContainsFunc(to, func(e analysis.Evidence) bool { return e.Span == l.Span }) {
			to = append(to, l)
		}
	}
	return to
}

// openModuleCall reports a call outside of any function that hands data to the function it
// calls, also as a decorator with arguments does: @register(sys.argv[1]) calls register with
// them. Only a decorator without arguments is no such call: it gets a function and no data.
// Whether a call passes fixed values is not decided here. The code around it can change
// them in many ways (CMD += input(), global CMD, ARGS.append(sys.argv[1]), if and else), and
// a handler that a platform calls often has a local stub that calls it with fixed values.
// The function is a root, and the model reads the call among its project calls.
func openModuleCall(call *sitter.Node) bool {
	return call != nil && call.Kind() == "call"
}

// nearestFunction returns the function or lambda around a node, as enclosingFunctions
// names it first.
func nearestFunction(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "function_definition" || p.Kind() == "lambda" {
			return p
		}
	}
	return nil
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
	return useOfIn(n, n.Parent())
}

// useOfIn is useOf for a node whose parent p is known.
func useOfIn(n, p *sitter.Node) useKind {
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
	if s.languageDecorator(m, d) {
		return true
	}
	if d.Kind() == "call" {
		d = d.ChildByFieldName("function")
	}
	if wrapper, ok := s.definition(m, d); ok {
		// A project function that wraps the function hands it to nobody, unless it also
		// keeps it somewhere: REG[f.__name__] = f.
		return wrapper.node.Kind() == "function_definition" && returnsOwnFunction(wrapper) && !keepsFunction(wrapper)
	}
	return false
}

// languageDecorator reports a decorator of the language itself and of its standard
// modules: it marks nothing. A decorator of the project is a mark even when it only wraps
// the function: the collection of value uses notes it (step 06, the owner's revision of
// 2026-12-21, round 2), while the call graph still reads such a wrapper as handing the
// function to nobody (plainDecorator).
func (s *pythonSet) languageDecorator(m *pythonModule, d *sitter.Node) bool {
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
	return strings.HasSuffix(name, ".setter") || strings.HasSuffix(name, ".getter") || strings.HasSuffix(name, ".deleter")
}

// keepsFunction reports a decorator that does more with the function it gets than call it,
// wrap it or return it: it stores it or hands it on. In a decorator with arguments, the
// function is the parameter of the inner function that is returned.
func keepsFunction(d pythonDefinition) bool {
	m := d.module
	firstParameter := func(fn *sitter.Node) string {
		ps := fn.ChildByFieldName("parameters")
		if ps == nil || ps.NamedChildCount() == 0 {
			return ""
		}
		p := ps.NamedChild(0)
		if p.Kind() == "typed_parameter" && p.NamedChildCount() > 0 {
			p = p.NamedChild(0)
		} else if p.Kind() != "identifier" {
			p = p.ChildByFieldName("name")
		}
		if p == nil || p.Kind() != "identifier" {
			return ""
		}
		return pyText(m, p)
	}
	returnsOwn := func(fn *sitter.Node) bool {
		own := firstParameter(fn)
		found := returnsOwnFunction(pythonDefinition{m, fn})
		pyWalk(pyBody(fn), func(n *sitter.Node) {
			found = found || n.Kind() == "return_statement" && n.NamedChildCount() == 1 && own != "" && pyText(m, n.NamedChild(0)) == own
		})
		return found
	}
	functions := map[string]bool{}
	inner := map[string]*sitter.Node{}
	pyWalk(pyBody(d.node), func(n *sitter.Node) {
		if n.Kind() == "function_definition" {
			inner[pyText(m, n.ChildByFieldName("name"))] = n
		}
	})
	pyWalk(pyBody(d.node), func(n *sitter.Node) {
		if n.Kind() == "return_statement" && n.NamedChildCount() == 1 {
			if fn := inner[pyText(m, n.NamedChild(0))]; fn != nil && returnsOwn(fn) {
				functions[firstParameter(fn)] = true // def task(name): def deco(f): ... return f
			}
		}
	})
	if len(functions) == 0 {
		functions[firstParameter(d.node)] = true
	}
	keeps := false
	pyWalk(pyBody(d.node), func(n *sitter.Node) {
		if keeps || n.Kind() != "identifier" || !functions[pyText(m, n)] {
			return
		}
		p := n.Parent()
		at := func(field string) bool { f := p.ChildByFieldName(field); return f != nil && f.Id() == n.Id() }
		switch p.Kind() {
		case "call":
			keeps = !at("function")
		case "attribute", "return_statement", "parameters", "default_parameter", "typed_parameter", "typed_default_parameter":
		case "argument_list", "keyword_argument":
			call := p
			for call != nil && call.Kind() != "call" {
				call = call.Parent()
			}
			name := ""
			if call != nil {
				name = pyText(m, call.ChildByFieldName("function"))
			}
			keeps = !strings.HasSuffix(name, "wraps") && !strings.HasSuffix(name, "update_wrapper")
		default:
			keeps = true
		}
	})
	return keeps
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
	return s.functionsNamedIn(m, n, family, nil)
}

// functionsNamedIn is functionsNamed for a node of the scoped walk at its place; nil: any node.
func (s *pythonSet) functionsNamedIn(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner, at *pyPlace) []pythonDefinition {
	if n.Kind() == "attribute" {
		object := pyText(m, n.ChildByFieldName("object"))
		if object == "self" || object == "cls" {
			return methodsNamed(m, n, pyText(m, n.ChildByFieldName("attribute")), family)
		}
	}
	d, ok := s.definitionAt(m, n, at)
	if !ok || d.node.Kind() == "class_definition" {
		return nil
	}
	return []pythonDefinition{d}
}

// definitionAt is definitionIn for a node of the scoped walk at its place, and definition
// for any other node (at nil).
func (s *pythonSet) definitionAt(m *pythonModule, n *sitter.Node, at *pyPlace) (pythonDefinition, bool) {
	if at == nil {
		return s.definition(m, n)
	}
	return s.definitionIn(m, n, at.fns)
}

// defInKey is a name in the module and the innermost function around it (0: none).
type defInKey struct {
	module *pythonModule
	fn     uintptr
	name   string
}

type defInResult struct {
	d  pythonDefinition
	ok bool
}

// definitionIn is definition for a node of the scoped walk, with the functions around it
// (outermost first) that definition would find by climbing. The answer for a name in a
// function is kept while functionUses walks (defsIn): what definition reads, the names of
// those functions and of the modules, does not change in a scan (06.P).
func (s *pythonSet) definitionIn(m *pythonModule, n *sitter.Node, fns []*sitter.Node) (pythonDefinition, bool) {
	if n == nil {
		return pythonDefinition{}, false
	}
	switch n.Kind() {
	case "lambda":
		return pythonDefinition{m, n}, true
	case "identifier", "attribute":
	default:
		return pythonDefinition{}, false
	}
	name := pyText(m, n)
	key := defInKey{module: m, name: name}
	if len(fns) > 0 {
		key.fn = fns[len(fns)-1].Id()
	}
	if r, ok := s.defsIn[key]; ok {
		return r.d, r.ok
	}
	d, ok := s.definitionAround(m, name, slices.Backward(fns))
	if s.defsIn != nil {
		s.defsIn[key] = defInResult{d, ok}
	}
	return d, ok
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
	return s.definitionAround(m, pyText(m, n), func(yield func(int, *sitter.Node) bool) {
		for p := n.Parent(); p != nil; p = p.Parent() {
			if p.Kind() == "function_definition" && !yield(0, p) {
				return
			}
		}
	})
}

// definitionAround resolves a name in the functions around it, the innermost first, and
// then in its module.
func (s *pythonSet) definitionAround(m *pythonModule, name string, fns iter.Seq2[int, *sitter.Node]) (pythonDefinition, bool) {
	root := strings.Split(name, ".")[0]
	for _, p := range fns {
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
// defines it and its bases. It also returns the index of the names that can stand for a
// function of the project.
func (s *pythonSet) methodFamily() (map[string][]*pythonOwner, *nameIndex) {
	family := map[string][]*pythonOwner{}
	names := &nameIndex{defined: map[*pythonModule]map[string]bool{}, imported: map[*pythonModule]map[string]string{},
		star: map[*pythonModule][]string{}, top: map[string][]pythonDefinition{}, folders: map[string]bool{}}
	for _, file := range s.files {
		for _, part := range strings.Split(strings.TrimSuffix(file, ".py"), "/") {
			names.folders[part] = true
		}
		m := s.modules[file]
		if m == nil || testCode(file) || m.tree.RootNode().HasError() {
			continue
		}
		s.indexNames(m, family, names, func(visit func(*sitter.Node)) { s.walkModule("finding the classes", m, visit) })
	}
	if s.values != nil {
		s.indexValueNames(family, names) // with the files of tests that the collection reads
	}
	return family, names
}

// indexNames adds the functions, classes, methods and imports of one module to the family
// and to the index of names. walk walks the module.
func (s *pythonSet) indexNames(m *pythonModule, family map[string][]*pythonOwner, names *nameIndex, walk func(func(*sitter.Node))) {
	for name, fn := range m.funcs {
		names.top[name] = append(names.top[name], pythonDefinition{m, fn})
	}
	defined, imported := map[string]bool{}, map[string]string{}
	names.defined[m], names.imported[m] = defined, imported
	walk(func(n *sitter.Node) {
		switch n.Kind() {
		case "function_definition":
			defined[pyText(m, n.ChildByFieldName("name"))] = true
		case "import_statement", "import_from_statement":
			from := n.ChildByFieldName("module_name")
			for i := uint(0); i < n.NamedChildCount(); i++ {
				c := n.NamedChild(i)
				switch {
				case from != nil && c.Id() == from.Id():
				case c.Kind() == "wildcard_import":
					names.star[m] = append(names.star[m], pyText(m, from))
				case c.Kind() == "aliased_import":
					imported[pyText(m, c.ChildByFieldName("alias"))] = pyText(m, from) + "." + pyText(m, c.ChildByFieldName("name"))
				case c.Kind() == "dotted_name" && from != nil:
					imported[pyText(m, c)] = pyText(m, from) + "." + pyText(m, c)
				case c.Kind() == "dotted_name":
					imported[strings.Split(pyText(m, c), ".")[0]] = pyText(m, c)
				}
			}
		case "class_definition":
			defined[pyText(m, n.ChildByFieldName("name"))] = true
			o := s.ownerOf(pythonDefinition{m, n})
			for _, fn := range classFunctions(n) {
				name := pyText(m, fn.ChildByFieldName("name"))
				family[name] = append(family[name], o)
			}
		}
	})
}

// mayName reports a name or a dotted name that can stand for a function of the project:
// its first name is bound by the module, by a function in it, or it is a method name.
func (x *nameIndex) mayName(m *pythonModule, n *sitter.Node, family map[string][]*pythonOwner) bool {
	root := n
	for root.Kind() == "attribute" {
		root = root.ChildByFieldName("object")
	}
	if n.Kind() == "attribute" && family[lastName(m, n)] != nil {
		return true // self.run, and a method of an object that is not known
	}
	if root.Kind() != "identifier" {
		return false
	}
	name := pyText(m, root)
	_, imported := m.imports[name]
	return imported || m.funcs[name] != nil || m.vars[name] != nil || x.defined[m][name] || x.imported[m][name] != "" ||
		len(x.star[m]) > 0 && x.top[name] != nil
}

// ownImport reports a name that is not resolved but comes from a module of the project:
// an import inside a function, a package that is not placed, or import *.
func (x *nameIndex) ownImport(m *pythonModule, n *sitter.Node) bool {
	root := n
	for root.Kind() == "attribute" {
		root = root.ChildByFieldName("object")
	}
	if root.Kind() != "identifier" || x.top[lastName(m, n)] == nil {
		return false
	}
	from := x.imported[m][pyText(m, root)]
	if from == "" && n.Kind() == "identifier" {
		for _, module := range x.star[m] {
			if x.own(module) {
				return true
			}
		}
	}
	return from != "" && x.own(from)
}

// own reports a module that can be the project's: a relative one, or one whose first
// name is a folder or a file of the project.
func (x *nameIndex) own(module string) bool {
	return strings.HasPrefix(module, ".") || x.folders[strings.Split(module, ".")[0]]
}

// lastName is the name itself, or the last name of a dotted one.
func lastName(m *pythonModule, n *sitter.Node) string {
	if n.Kind() == "attribute" {
		return pyText(m, n.ChildByFieldName("attribute"))
	}
	return pyText(m, n)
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
