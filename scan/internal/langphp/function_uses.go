package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// phpFunctionUse is where the project calls a function and where it hands it over, marks
// it or extends something with it.
type phpFunctionUse struct {
	calls, handed []analysis.Evidence
	// callers are the functions that the calls stand in, "" for the code of a file.
	callers []string
	// callback: the language itself calls this closure, with values that the code around
	// it gives. byName are the lines that give a function of the language this function
	// by its name to call back: call_user_func('run', $d), array_map([$this, 'one'], $rows).
	// The flow follows such a call (namedCallbacks); when no flow has read the function,
	// it is a root.
	callback bool
	byName   []analysis.Evidence
	// byNameIn are the functions in which those lines stand: the way up to the roots
	// goes through them as through callers.
	byNameIn []string
	// data: a call gives an argument that is not a constant, or no argument at all.
	// given and named are the arguments that are not constants; -1 is one whose place is
	// not known (f(...$all)).
	data  bool
	given map[int]bool
	named map[string]bool
}

// onlyConstants reports a function that only the project calls, always with constants.
func (u *phpFunctionUse) onlyConstants() bool {
	return len(u.calls) > 0 && len(u.handed) == 0 && !u.data
}

// calledAt notes a call of a function. A call that stands in the function itself says
// nothing about who calls it first, so it does not count.
func (s *phpSet) calledAt(uses *phpFunctionUses, key string, m *phpModule, call *sitter.Node) {
	caller := ""
	for p := call.Parent(); p != nil; p = p.Parent() {
		if !phpIsFunction(p) {
			continue
		}
		place := phpFunctionPlace(m, p)
		if place == key {
			return
		}
		if caller == "" {
			caller = place
		}
	}
	u := uses.of(key)
	u.calls, u.callers = append(u.calls, m.lineEvidence("function_call", call)), append(u.callers, caller)
	args := phpField(call, "arguments")
	if args == nil {
		args = firstChildOfKind(call, "arguments")
	}
	parts := phpArguments(m, args)
	u.data = u.data || len(parts) == 0
	for i, a := range parts {
		if s.constantValue(m, a.value) {
			continue
		}
		if u.data = true; u.given == nil {
			u.given, u.named = map[int]bool{}, map[string]bool{}
		}
		switch {
		case a.name != "":
			u.named[a.name] = true
		case a.value.Kind() == "variadic_unpacking":
			u.given[-1] = true
		default:
			u.given[i] = true
		}
	}
}

// ring reports a function that is called only by functions that call each other: no code
// that starts by itself reaches it.
func (u *phpFunctionUses) ring(key string) bool {
	seen := map[string]bool{}
	var closed func(key string) bool
	closed = func(key string) bool {
		if seen[key] {
			return true
		}
		seen[key] = true
		use := u.of(key)
		if key == "" || use.callback || len(use.handed) > 0 || len(use.byName) > 0 || len(use.callers) == 0 {
			return false
		}
		for _, caller := range use.callers {
			if !closed(caller) {
				return false
			}
		}
		return true
	}
	return closed(key)
}

func (s *phpSet) constantValue(m *phpModule, n *sitter.Node) bool {
	switch n.Kind() {
	case "integer", "float", "boolean", "null":
		return true
	case "array_creation_expression":
		for _, e := range phpElements(n) {
			if !s.constantValue(m, e.value) {
				return false
			}
		}
		return true
	}
	_, constant := s.textOf(m, n, 0)
	return constant
}

type phpFunctionUses struct {
	// functions are the functions of each file, so that the roots need no walk of their own.
	functions map[string][]*sitter.Node
	uses      map[string]*phpFunctionUse
	// texts are the texts of the project, in which a name can stand: $this->{'list'}().
	texts map[string]bool
	// objects are the lines that make an object of a class and can hand it over, and
	// imports the import lines of a file.
	objects map[*phpClassDecl][]analysis.Evidence
	imports map[string][]*sitter.Node
	// below are the classes that extend a class or have an interface.
	below map[*phpClassDecl][]*phpClassDecl
	// dangerous are the operations that an analyzer of this package can record.
	dangerous []phpDangerNode
}

// phpDangerNode is a dangerous operation, with the order in which its function is read.
type phpDangerNode struct {
	phpModuleNode
	order phpDangerOrder
}

// phpDangerOrder is the order in which functionRoots reads the functions. The number of functions
// is limited, so a less certain sign must not take the place of a more certain one. Many functions
// can name a page, and each names it as a key, a route or a log can too: they come last.
type phpDangerOrder int

const (
	phpDangerByName phpDangerOrder = iota
	phpDangerByWords
	phpDangerByPage
)

// phpModuleNode is a node of a module.
type phpModuleNode struct {
	m *phpModule
	n *sitter.Node
}

func (u *phpFunctionUses) of(key string) *phpFunctionUse {
	if u.uses[key] == nil {
		u.uses[key] = &phpFunctionUse{}
	}
	return u.uses[key]
}

// phpLanguageCallback reports a function of PHP itself that calls the function it gets.
// It is the list of what may be left out: a function that is not here hands over.
func phpLanguageCallback(name string) bool {
	switch strings.ToLower(strings.TrimPrefix(name, `\`)) {
	case analysispacks.PHPArrayMap, analysispacks.PHPArrayFilter, analysispacks.PHPArrayWalk,
		analysispacks.PHPArrayWalkRecursive, analysispacks.PHPArrayReduce, analysispacks.PHPArrayFind,
		analysispacks.PHPArrayFindKey, analysispacks.PHPArrayAny, analysispacks.PHPArrayAll,
		analysispacks.PHPUSort, analysispacks.PHPUASort, analysispacks.PHPUKSort, analysispacks.PHPArrayDiffUKey,
		analysispacks.PHPArrayUDiff, analysispacks.PHPArrayUDiffAssoc, analysispacks.PHPArrayUDiffUAssoc,
		analysispacks.PHPArrayDiffUAssoc, analysispacks.PHPArrayUIntersect, analysispacks.PHPArrayUIntersectAssoc,
		analysispacks.PHPArrayUIntersectUAssoc, analysispacks.PHPArrayIntersectUAssoc,
		analysispacks.PHPArrayIntersectUKey, analysispacks.PHPCallUserFunc, analysispacks.PHPCallUserFuncArray,
		analysispacks.PHPForwardStaticCall, analysispacks.PHPForwardStaticCallArray,
		analysispacks.PHPIteratorApply, analysispacks.PHPPregReplaceCallback,
		analysispacks.PHPPregReplaceCallbackArray, analysispacks.PHPMBEregReplaceCallback,
		analysispacks.PHPOBStart, analysispacks.PHPSPLAutoloadRegister, analysispacks.PHPRegisterShutdownFunction,
		analysispacks.PHPRegisterTickFunction, analysispacks.PHPSetErrorHandler,
		analysispacks.PHPSetExceptionHandler, analysispacks.PHPHeaderRegisterCallback:
		return true
	}
	return false
}

// functionUses reads once how the project uses its functions. Files of tests do not count:
// what only a test calls is not called by the project.
func (s *phpSet) functionUses() *phpFunctionUses {
	if s.uses != nil {
		return s.uses
	}
	u := &phpFunctionUses{functions: map[string][]*sitter.Node{}, uses: map[string]*phpFunctionUse{}, texts: map[string]bool{}, objects: map[*phpClassDecl][]analysis.Evidence{}, imports: map[string][]*sitter.Node{}, below: map[*phpClassDecl][]*phpClassDecl{}}
	s.uses = u
	// A call can mean a method of a class below, so the calls are read after the classes.
	type call struct {
		m *phpModule
		n *sitter.Node
	}
	var calls []call
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || phpTestFile(file) || m.tree.RootNode().HasError() {
			if s.values != nil {
				s.values.skipped = append(s.values.skipped, file) // read once the report has its entries
			}
			continue
		}
		phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
			kind := n.Kind()
			if s.values != nil {
				s.noteValue(m, n, kind) // the collection of value uses, beside the uses
			}
			switch kind {
			case "function_definition", "method_declaration", "anonymous_function", "arrow_function":
				if phpField(n, "body") != nil {
					u.functions[file] = append(u.functions[file], n)
				}
			}
			if dangerous, byWords := s.phpDangerousNode(m, n, kind); dangerous {
				order := phpDangerByName
				if byWords {
					order = phpDangerByWords
				}
				u.dangerous = append(u.dangerous, phpDangerNode{phpModuleNode{m, n}, order})
			} else if s.phpNamesPage(m, n, kind) {
				u.dangerous = append(u.dangerous, phpDangerNode{phpModuleNode{m, n}, phpDangerByPage})
			}
			switch kind {
			case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
				calls = append(calls, call{m, n})
			case "base_clause", "class_interface_clause":
				s.noteAbove(u, m, n)
			case "object_creation_expression":
				s.noteCreation(u, m, n)
			case "anonymous_function", "arrow_function":
				s.noteClosure(u, m, n)
			case "array_creation_expression":
				s.noteHanded(u, m, n)
			case "string", "encapsed_string":
				if text, ok := phpStringLiteral(m, n); ok && len(text) < 200 {
					u.texts[strings.ToLower(text)] = true
					if k := phpPartOf(n).Kind(); k == "argument" || k == "array_element_initializer" {
						s.noteHanded(u, m, n)
					}
				}
			case "class_constant_access_expression":
				if phpText(m, n.NamedChild(1)) == "class" && phpPartOf(n).Kind() == "argument" {
					s.noteHanded(u, m, n)
				}
			case "method_declaration", "function_definition":
				s.noteMarks(u, m, n)
			case "namespace_use_declaration":
				u.imports[file] = append(u.imports[file], n)
			}
		})
	}
	for _, c := range calls {
		s.noteCall(u, c.m, c.n)
	}
	if s.values != nil {
		s.values.read = true
	}
	return u
}

// phpPartOf returns the argument, the array element or the other code that a value is part of.
func phpPartOf(n *sitter.Node) *sitter.Node {
	p := n.Parent()
	for p != nil && p.Kind() == "parenthesized_expression" {
		p = p.Parent()
	}
	if p == nil {
		return n
	}
	return p
}

// noteAbove notes the classes and interfaces that a class names as its parents.
func (s *phpSet) noteAbove(u *phpFunctionUses, m *phpModule, n *sitter.Node) {
	d := s.classAt(m, n)
	for i := uint(0); d != nil && i < n.NamedChildCount(); i++ {
		if above, _ := s.classIndex().resolve(m, phpText(m, n.NamedChild(i)), n.StartByte()); above != nil {
			u.below[above] = append(u.below[above], d)
		}
	}
}

func (s *phpSet) noteCall(u *phpFunctionUses, m *phpModule, call *sitter.Node) {
	h := s.calledFunction(m, call)
	if h == nil {
		s.noteObject(u, m, call)
		return
	}
	if phpCallablePlaceholder(call) {
		use := u.of(h.key())
		use.handed = append(use.handed, m.lineEvidence("function_handed_over", phpHandingCall(call)))
		return
	}
	s.calledAt(u, h.key(), m, call)
	// The object can be of a class below, with a method of its own.
	name := phpText(h.module, phpField(h.fn, "name"))
	seen := map[*phpClassDecl]bool{}
	var visit func(d *phpClassDecl)
	visit = func(d *phpClassDecl) {
		for _, sub := range u.below[d] {
			if seen[sub] {
				continue
			}
			seen[sub] = true
			if fn := phpOwnMethod(sub, name); fn != nil {
				s.calledAt(u, phpFunctionPlace(sub.module, fn), m, call)
			}
			visit(sub)
		}
	}
	if h.class != nil && h.fn.Kind() == "method_declaration" {
		visit(h.class)
	}
}

func (s *phpSet) noteCreation(u *phpFunctionUses, m *phpModule, n *sitter.Node) {
	if d := s.classOf(m, n, 0); d != nil {
		if ctor := s.methodOf(d, "__construct"); ctor != nil {
			s.calledAt(u, ctor.key(), m, n)
			s.noteObject(u, m, n)
		}
	}
}

// phpHandingCall returns the call, array or statement that gets a function.
func phpHandingCall(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch {
		case strings.HasSuffix(p.Kind(), "call_expression"), p.Kind() == "object_creation_expression", strings.HasSuffix(p.Kind(), "_statement"):
			return p
		case phpIsFunction(p), strings.HasSuffix(p.Kind(), "_declaration"):
			return n
		}
	}
	return n
}

// phpCallbackOf reports a value that a function of the language gets to call back.
func phpCallbackOf(m *phpModule, n *sitter.Node) bool {
	p := phpPartOf(n)
	if p.Kind() != "argument" || p.Parent() == nil || p.Parent().Parent() == nil {
		return false
	}
	call := p.Parent().Parent()
	return call.Kind() == "function_call_expression" && phpLanguageCallback(phpText(m, phpField(call, "function")))
}

func (s *phpSet) noteHanded(u *phpFunctionUses, m *phpModule, n *sitter.Node) {
	h := s.functionOf(m, n, 0)
	if h == nil {
		return
	}
	use, line := u.of(h.key()), m.lineEvidence("function_handed_over", phpHandingCall(n))
	if phpCallbackOf(m, n) {
		use.byName = append(use.byName, line)
		for p := n.Parent(); p != nil; p = p.Parent() {
			if phpIsFunction(p) {
				use.byNameIn = append(use.byNameIn, phpFunctionPlace(m, p))
				break
			}
		}
		return
	}
	use.handed = append(use.handed, line)
}

// noteClosure reads what happens to a closure: it is called where it stands, it is a
// callback of the language, it goes into a variable that is only called, or it is handed over.
func (s *phpSet) noteClosure(u *phpFunctionUses, m *phpModule, n *sitter.Node) {
	use := u.of(phpFunctionPlace(m, n))
	if phpCallbackOf(m, n) {
		use.callback = true
		return
	}
	p := phpPartOf(n)
	switch p.Kind() {
	case "function_call_expression":
		s.calledAt(u, phpFunctionPlace(m, n), m, p)
		return
	case "assignment_expression":
		left := phpField(p, "left")
		if left == nil || left.Kind() != "variable_name" {
			break
		}
		name, handed := phpText(m, left), false
		phpWalk(phpVariableScope(p), func(v *sitter.Node) {
			if v.Kind() != "variable_name" || v.Id() == left.Id() || phpText(m, v) != name {
				return
			}
			if q := phpPartOf(v); q.Kind() == "function_call_expression" {
				s.calledAt(u, phpFunctionPlace(m, n), m, q)
			} else if phpCallbackOf(m, v) {
				use.callback = true
			} else if q.Kind() != "anonymous_function_use_clause" && q.Kind() != "by_ref" {
				use.handed, handed = append(use.handed, m.lineEvidence("function_handed_over", phpHandingCall(v))), true
			}
		})
		if len(use.calls) > 0 || use.callback || handed {
			return
		}
	}
	use.handed = append(use.handed, m.lineEvidence("function_handed_over", phpHandingCall(n)))
}

// noteMarks reads what marks a function or its class for other code: an attribute, a base
// class and an interface.
func (s *phpSet) noteMarks(u *phpFunctionUses, m *phpModule, fn *sitter.Node) {
	use := u.of(phpFunctionPlace(m, fn))
	if attributes := phpField(fn, "attributes"); attributes != nil {
		use.handed = append(use.handed, m.evidence("function_mark", attributes))
	}
}
