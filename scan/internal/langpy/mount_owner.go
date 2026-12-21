package langpy

import (
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The object that a mount is made on is read where the mount stands: a parameter is not
// known, a local name is what its one assignment makes, and any other name is the name of
// the file. An application counts as the outermost object of a way only when no call that
// is not read has it together with a second object that holds routes: such a call can hang
// it on that object, below a path that nothing reads.

// pyLocal is what the body of one function or class does with a name.
type pyLocal struct {
	value *sitter.Node // the right side of an assignment to the plain name
	binds int          // how often the body gives the name a value, in any form; 0 for a parameter
}

// pyScopes lists the functions around a node, innermost first. A class counts only when
// the node stands in its body: a function inside a class does not see the names of the class.
func pyScopes(n *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "function_definition", "lambda":
			out = append(out, p)
		case "class_definition":
			if len(out) == 0 {
				out = append(out, p)
			}
		}
	}
	return out
}

// pyInner is the list of scopes inside a function or a class that stands in scopes.
func pyInner(scope *sitter.Node, scopes []*sitter.Node) []*sitter.Node {
	if len(scopes) > 0 && scopes[0].Kind() == "class_definition" {
		scopes = scopes[1:]
	}
	return append([]*sitter.Node{scope}, scopes...)
}

// boundIn reads once the names that a function or a class binds itself, each with how it
// gets its value. The code of a function or class inside it binds names of its own.
func (m *pythonModule) boundIn(scope *sitter.Node) map[string]*pyLocal {
	if known := m.bound[scope.Id()]; known != nil {
		return known
	}
	out := map[string]*pyLocal{}
	at := func(name string) *pyLocal {
		if out[name] == nil {
			out[name] = &pyLocal{}
		}
		return out[name]
	}
	var target func(n, value *sitter.Node)
	target = func(n, value *sitter.Node) {
		switch {
		case n == nil || n.Kind() == "attribute" || n.Kind() == "subscript":
		case n.Kind() == "identifier":
			l := at(pyText(m, n))
			l.binds, l.value = l.binds+1, value
		default: // a pattern: each name in it gets a part of the value
			for i := uint(0); i < n.NamedChildCount(); i++ {
				target(n.NamedChild(i), nil)
			}
		}
	}
	for _, name := range pyParameterNames(m, scope.ChildByFieldName("parameters")) {
		at(name)
	}
	var look func(n *sitter.Node)
	look = func(n *sitter.Node) {
		for i := uint(0); n != nil && i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			switch c.Kind() {
			case "function_definition", "class_definition":
				target(c.ChildByFieldName("name"), nil)
				continue
			case "lambda", "for_in_clause":
				continue // names of their own
			case "assignment":
				if right := c.ChildByFieldName("right"); right != nil {
					target(c.ChildByFieldName("left"), right)
				}
			case "augmented_assignment", "for_statement":
				target(c.ChildByFieldName("left"), nil)
			case "named_expression":
				target(c.ChildByFieldName("name"), nil)
			case "as_pattern":
				target(c.ChildByFieldName("alias"), nil)
			case "aliased_import":
				target(c.ChildByFieldName("alias"), nil)
				continue
			case "import_statement", "import_from_statement":
				for j := uint(0); j < c.NamedChildCount(); j++ {
					if d := c.NamedChild(j); d.Kind() == "dotted_name" && !sameNode(d, c.ChildByFieldName("module_name")) {
						at(strings.Split(pyText(m, d), ".")[0]).binds++
					}
				}
			case "global_statement", "nonlocal_statement":
				// The name belongs to code outside, which this function changes.
				for j := uint(0); j < c.NamedChildCount(); j++ {
					at(pyText(m, c.NamedChild(j))).binds += 2
				}
				continue
			}
			look(c)
		}
	}
	if scope.Kind() != "lambda" {
		look(pyBody(scope))
	}
	if m.bound == nil {
		m.bound = map[uintptr]map[string]*pyLocal{}
	}
	m.bound[scope.Id()] = out
	return out
}

func sameNode(a, b *sitter.Node) bool { return a != nil && b != nil && a.Id() == b.Id() }

// valueIn is the expression that a name stands for where it is used, with the module and
// the scopes that the expression stands in. It is nil for a parameter, for a local name
// that the function binds in any other way than one plain assignment, and for a member of
// a local name.
func (s *pythonSet) valueIn(m *pythonModule, scopes []*sitter.Node, name string) (*pythonModule, *sitter.Node, []*sitter.Node) {
	root, _, member := strings.Cut(name, ".")
	for i, scope := range scopes {
		l := m.boundIn(scope)[root]
		if l == nil {
			continue
		}
		if member || l.binds != 1 || l.value == nil {
			return nil, nil, nil
		}
		return m, l.value, scopes[i:]
	}
	target, key := s.resolve(m, name, 0)
	if target == nil {
		return nil, nil, nil
	}
	return target, target.vars[key], nil
}

// receiverIn reads a name as receiver does, in the scopes that it is used in.
func (s *pythonSet) receiverIn(m *pythonModule, scopes []*sitter.Node, name string, depth int) pythonReceiver {
	if len(scopes) == 0 {
		return s.receiver(m, name, depth)
	}
	target, value, rest := s.valueIn(m, scopes, name)
	if target == nil {
		return pythonReceiver{}
	}
	return s.receiverOf(target, value, rest, depth)
}

// readMount reports a call that mountsOf reads as a mount.
func readMount(m *pythonModule, call *sitter.Node) bool {
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "attribute" || len(pyArgs(call)) == 0 {
		return false
	}
	method := pyText(m, fn.ChildByFieldName("attribute"))
	return method == "register_blueprint" || method == "include_router"
}

// handedOver lists the objects that hold routes and that some call has together with a
// second one, inside its arguments or as the object that the call is made on. Such a call
// can hang one on the other below a path, as a call that mounts an application does, and
// no method name says which. The mounts that are read do not count. A call that gets one
// such object alone, as a web server or an extension that gets the application, hangs it
// on nothing of the project. The list is read once, and only when a router has two mounts
// on an application.
func (s *pythonSet) handedOver() map[string]bool {
	if s.handed == nil {
		s.handed, s.stood = map[string]bool{}, map[string][]string{}
		for _, file := range s.files {
			if m := s.modules[file]; m != nil {
				s.handedIn(m, m.tree.RootNode(), nil)
			}
		}
	}
	return s.handed
}

func (s *pythonSet) handedIn(m *pythonModule, n *sitter.Node, scopes []*sitter.Node) {
	switch n.Kind() {
	case "function_definition", "lambda", "class_definition":
		scopes = pyInner(n, scopes)
	case "call":
		if !readMount(m, n) {
			found := map[string]bool{}
			s.stoodFor(m, scopes, calledOn(n), 0, found)
			s.stoodFor(m, scopes, n.ChildByFieldName("arguments"), 0, found)
			if len(found) > 1 {
				for made := range found {
					s.handed[made] = true
				}
			}
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		s.handedIn(m, n.NamedChild(i), scopes)
	}
}

// calledOn is the object that a call is made on, nil for a call of a plain name.
func calledOn(call *sitter.Node) *sitter.Node {
	if fn := call.ChildByFieldName("function"); fn != nil && fn.Kind() == "attribute" {
		return fn.ChildByFieldName("object")
	}
	return nil
}

// stoodFor collects the objects that hold routes and that an expression names, wherever
// the name stands in it: in a list, a dictionary, a condition or a call. A name stands for
// what its value names, and a call of a function of the project for what the function
// returns. A function written inside the expression is code of its own.
func (s *pythonSet) stoodFor(m *pythonModule, scopes []*sitter.Node, n *sitter.Node, depth int, found map[string]bool) {
	if n == nil || depth > 8 {
		return
	}
	switch n.Kind() {
	case "identifier", "attribute":
		name := pyText(m, n)
		if r := s.receiverIn(m, scopes, name, 0); r.kind != "" {
			found[r.made] = true
		} else if n.Kind() == "attribute" {
			s.stoodFor(m, scopes, n.ChildByFieldName("object"), depth, found)
		} else if target, value, rest := s.valueIn(m, scopes, name); value != nil && value.Kind() != "class_definition" {
			// The value of a name is read once: a table can stand in many calls.
			key := target.file + ":" + parse.Itoa(int(value.StartByte()))
			known, ok := s.stood[key]
			if !ok {
				inside := map[string]bool{}
				s.stoodFor(target, rest, value, depth+1, inside)
				known = slices.Collect(maps.Keys(inside))
				s.stood[key] = known
			}
			for _, made := range known {
				found[made] = true
			}
		}
		return
	case "call":
		if def, ok := s.definition(m, n.ChildByFieldName("function")); ok && def.node.Kind() == "function_definition" {
			eachReturn(pyBody(def.node), func(value *sitter.Node) {
				s.stoodFor(def.module, pyScopes(value), value, depth+1, found)
			})
		}
		s.stoodFor(m, scopes, calledOn(n), depth, found)
		s.stoodFor(m, scopes, n.ChildByFieldName("arguments"), depth, found)
		return
	case "keyword_argument":
		s.stoodFor(m, scopes, n.ChildByFieldName("value"), depth, found)
		return
	case "lambda", "function_definition", "class_definition":
		return
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		s.stoodFor(m, scopes, n.NamedChild(i), depth, found)
	}
}

// eachReturn visits the values that a function body returns itself.
func eachReturn(n *sitter.Node, visit func(*sitter.Node)) {
	for i := uint(0); n != nil && i < n.NamedChildCount(); i++ {
		switch c := n.NamedChild(i); c.Kind() {
		case "function_definition", "class_definition", "lambda":
		case "return_statement":
			if c.NamedChildCount() > 0 {
				visit(c.NamedChild(0))
			}
		default:
			eachReturn(c, visit)
		}
	}
}
