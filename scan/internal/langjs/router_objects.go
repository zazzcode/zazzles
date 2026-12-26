package langjs

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

func expressConstructor(m *sourceModule, fn *sitter.Node) bool {
	// require('express')() and require('express').Router() name the module where they call it.
	if path, member, ok := requireBinding(m, fn); ok {
		return path == "express" && (member == "*" || member == "Router")
	}
	if fn.Kind() == "identifier" {
		imp := m.imports[fn.Utf8Text(m.src)]
		return m.express[fn.Utf8Text(m.src)] || (imp.module == "express" && imp.name == "Router")
	}
	if fn.Kind() == "member_expression" {
		obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj != nil && prop != nil && prop.Utf8Text(m.src) == "Router" {
			imp := m.imports[obj.Utf8Text(m.src)]
			return imp.module == "express" && (imp.name == "*" || imp.name == "default") && !bindingReassigned(m, obj.Utf8Text(m.src))
		}
	}
	return false
}

// madeBy is the package or file whose export makes an object: the module behind the name
// that its call or new expression starts with, as third in third.Router() and in
// new Router() after import { Router } from 'third', also through another name for it.
// It is "" for any other object.
func (s *moduleSet) madeBy(o routerOrigin) (path string) {
	// Read once for each object: the same few stand in many calls.
	if known, ok := s.mounts.makers[o.id()]; ok {
		return known
	}
	defer func() { s.mounts.makers[o.id()] = path }()
	n := registrationReceiver(o.m.src, o.n)
	for depth := 0; n != nil && depth < maxValueDepth; depth++ {
		switch n = unwrapTS(n); n.Kind() {
		case "call_expression":
			if path, ok := moduleLoad(o.m, n); ok {
				return path
			}
			n = n.ChildByFieldName("function")
		case "new_expression":
			n = n.ChildByFieldName("constructor")
		case "member_expression":
			n = n.ChildByFieldName("object")
		case "identifier":
			defs := s.nameDefs(o.m, n)
			if len(defs) != 1 {
				return ""
			}
			if defs[0].imp != nil {
				return defs[0].imp.module
			}
			n = defs[0].ref.n // nothing for a parameter
		default:
			return ""
		}
	}
	return ""
}

// receiverOf is the expression that a call is made on: app in app.register(a), and
// wrap(app) in wrap(app).attach(a).
func receiverOf(call *sitter.Node) *sitter.Node {
	fn := call.ChildByFieldName("function")
	if fn == nil {
		fn = call.ChildByFieldName("constructor")
	}
	if fn = unwrapTS(fn); fn == nil {
		return nil
	}
	return fn.ChildByFieldName("object")
}

// names counts the names in an expression, up to a limit. A member, as this.app, is one
// name. A function inside it is code of its own.
func names(n *sitter.Node, limit int) int {
	if n == nil || isFunctionNode(n) {
		return 0
	}
	if n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier" || n.Kind() == "member_expression" {
		return 1
	}
	count := 0
	for i := uint(0); i < n.NamedChildCount() && count < limit; i++ {
		count += names(n.NamedChild(i), limit-count)
	}
	return count
}

// namedObjects is what a name stands for in one function: where its value is made, and
// the lists and objects of the code that it names.
type namedObjects struct {
	origins []routerOrigin
	lists   []routeValue
}

type nameKey struct {
	file  string
	scope uintptr
	text  string
}

// named reads what a name stands for, once for each function that names it: the names in
// the arguments of the calls of one function are mostly the same few. A name that a loop
// gives its value is read for the row.
func (s *moduleSet) named(m *sourceModule, scope uintptr, row *loopRow, n *sitter.Node) namedObjects {
	v := routeValue{m: m, n: n, row: row}
	if s.rowBound(&v) {
		return s.readNamed(v)
	}
	key := nameKey{m.file, scope, n.Utf8Text(m.src)}
	if known, ok := s.mounts.names[key]; ok {
		return known
	}
	out := s.readNamed(v)
	s.mounts.names[key] = out
	return out
}

// rowBound reports that the value of an expression depends on the row of a loop, and takes
// the row away when it does not.
func (s *moduleSet) rowBound(v *routeValue) bool {
	if v.row == nil {
		return false
	}
	if _, bound := s.inRow(*v, 0); bound {
		return true
	}
	v.row = nil
	return false
}

func (s *moduleSet) readNamed(v routeValue) namedObjects {
	values, _ := s.valuesAt(v, 0)
	out := namedObjects{origins: s.routersOf(v, values, 0)}
	if len(out.origins) == 0 {
		for _, v := range values {
			if v.n != nil && (v.n.Kind() == "array" || v.n.Kind() == "object") {
				out.lists = append(out.lists, v)
			}
		}
	}
	return out
}

// functionAt is the function that a node stands in, as an identity.
func functionAt(n *sitter.Node) uintptr {
	if fn := enclosingFunction(n); fn != nil {
		return fn.Id()
	}
	return 0
}

// member reads where the value of a member is made, and gives the expression that the
// member is taken from. Nothing is known of a member of a parameter. The answer is kept
// for each function and text, as named keeps it: req.query.a stands in many calls.
func (s *moduleSet) member(m *sourceModule, scope uintptr, row *loopRow, n *sitter.Node) (origins []routerOrigin, start *sitter.Node) {
	for start = n; start != nil && start.Kind() == "member_expression"; {
		start = unwrapTS(start.ChildByFieldName("object"))
	}
	v := routeValue{m: m, n: n, row: row}
	bound := s.rowBound(&v)
	key := nameKey{m.file, scope, n.Utf8Text(m.src)}
	if !bound {
		if known, ok := s.mounts.members[key]; ok {
			return known, start
		}
		defer func() { s.mounts.members[key] = origins }()
	}
	if start != nil && start.Kind() == "identifier" {
		if at := s.named(m, scope, v.row, start).origins; len(at) > 0 && !slices.ContainsFunc(at, func(o routerOrigin) bool { return o.n.Kind() != "identifier" }) {
			return nil, start
		}
	}
	return s.routersAt(v, 0), start
}

// objectsIn visits what each name inside an expression is made as, wherever the name
// stands: in an object, a list, a condition, a spread or a call. A name for a list or an
// object stands for the names inside it. A function inside the expression is code of its
// own and is not entered. scope is the function that the expression stands in, and row the
// round of the loops around it.
func (s *moduleSet) objectsIn(m *sourceModule, scope uintptr, row *loopRow, n *sitter.Node, depth int, visit func(*sourceModule, *sitter.Node, routerOrigin)) {
	if n == nil || isFunctionNode(n) {
		return
	}
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier":
		found := s.named(m, scope, row, n)
		for _, o := range found.origins {
			visit(m, n, o)
		}
		for _, v := range found.lists {
			if depth < maxFactoryDepth {
				s.objectsIn(v.m, functionAt(v.n), v.row, v.n, depth+1, visit)
			}
		}
		return
	case "member_expression":
		origins, start := s.member(m, scope, row, n)
		for _, o := range origins {
			visit(m, n, o)
		}
		if len(origins) == 0 {
			s.objectsIn(m, scope, row, start, depth, visit)
		}
		return
	}
	// A function that is called is not handed over: what it is called on and what it gets are.
	var called *sitter.Node
	if n.Kind() == "call_expression" || n.Kind() == "new_expression" {
		if called = n.ChildByFieldName("function"); called == nil {
			called = n.ChildByFieldName("constructor")
		}
		s.objectsIn(m, scope, row, receiverOf(n), depth, visit)
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if c := n.NamedChild(i); !sameNode(c, called) {
			s.objectsIn(m, scope, row, c, depth, visit)
		}
	}
}

// walkHandovers visits each call and new expression, in source order, with the function
// that it stands in. looped says that rowsOf finds a loop around it (loopAt): only then
// are the rounds read, which costs a walk to the top of the file for each call.
func walkHandovers(m *sourceModule, node *sitter.Node, scope uintptr, looped bool, visit func(*sitter.Node, uintptr, bool)) {
	if node == nil {
		return
	}
	_, _, loop := loopAt(m, node)
	switch node.Kind() {
	case "call_expression", "new_expression":
		visit(node, scope, looped)
	case "function_declaration", "function_expression", "arrow_function", "method_definition", "function", "generator_function_declaration":
		scope = node.Id() // as enclosingFunction
		looped = loop
	default:
		looped = looped || loop
	}
	for i := uint(0); i < node.NamedChildCount(); i++ {
		walkHandovers(m, node.NamedChild(i), scope, looped, visit)
	}
}

// routeReceiver is the router that a call registers a route on, as the mount reader reads
// it: a route method with a path and a handler, or route(path), on an object that the
// project makes.
func (s *moduleSet) routeReceiver(m *sourceModule, call *sitter.Node) (on routerOrigin, ok bool) {
	fn := unwrapTS(call.ChildByFieldName("function"))
	if call.Kind() != "call_expression" || fn == nil || fn.ChildByFieldName("object") == nil {
		return on, false
	}
	method := textNode(fn.ChildByFieldName("property"), m.src)
	verb := httpMethod(method) != "" || method == "all" || fn.Kind() == "subscript_expression"
	if verb && len(unwrappedCallArgs(call)) > 1 || method == "route" {
		if found := s.routersAt(routeValue{m: m, n: registrationReceiver(m.src, fn.ChildByFieldName("object"))}, 0); len(found) > 0 {
			return found[0], true
		}
	}
	return on, false
}

// mountedBy reports that the mount reader takes a call of module m as a mount of the
// router, and gives the mount when the router has routes of its own. Without them the
// call is read as a mount once it has, when it is made on an object that the project
// makes; on any other object nothing reads where the router is hung.
func (s *moduleSet) mountedBy(id routerID, m *sourceModule, call *sitter.Node) (mount *routerMount, mounted bool) {
	for _, c := range s.mounts.found {
		if c.mount.m != m || !sameNode(c.mount.call, call) || c.alone && !s.isRouter(s.finish(c)) ||
			!slices.ContainsFunc(c.routers, func(o routerOrigin) bool { return o.id() == id }) {
			continue
		}
		if slices.Contains(s.mounts.of[id], c.mount) {
			return c.mount, true
		}
		mounted = mounted || len(s.finish(c).parents) > 0
	}
	return nil, mounted
}

// mountsAlone reports a call that the mount reader takes as a mount without a path on a
// router of the project, as app.use(r).
func (s *moduleSet) mountsAlone(m *sourceModule, call *sitter.Node) bool {
	return slices.ContainsFunc(s.mounts.found, func(c mountCandidate) bool {
		return c.mount.m == m && sameNode(c.mount.call, call) && c.alone && s.isRouter(s.finish(c))
	})
}

// followed reads the functions of the project that a call hands its argument i to. The
// parameters are the router inside those functions. reads says that the scanner reads what
// they do with it: every place where the body names the parameter is the object of a
// member access, as s in s.get(path, handler). Anywhere else the function hands the router on: as an argument, by
// another name, in a value, with return.
func (s *moduleSet) followed(m *sourceModule, call *sitter.Node, i int) (params []routerOrigin, reads bool) {
	fn := unwrapTS(call.ChildByFieldName("function"))
	if call.Kind() != "call_expression" || fn == nil {
		return nil, false
	}
	targets := s.functionsOf(m, fn)
	reads = len(targets) > 0
	for _, t := range targets {
		patterns := parameterPatterns(t.n)
		if i >= len(patterns) || patterns[i] == nil || patterns[i].Kind() != "identifier" {
			reads = false
			continue
		}
		params = append(params, routerOrigin{m: t.m, n: patterns[i]})
		name := patterns[i].Utf8Text(t.m.src)
		reads = reads && onlyMemberObject(t.n.ChildByFieldName("body"), name, t.m.src)
	}
	return params, reads
}

// onlyMemberObject reports that every place where code names a value is the object of a
// member access.
func onlyMemberObject(n *sitter.Node, name string, src []byte) bool {
	if n == nil {
		return false
	}
	if (n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier") && n.Utf8Text(src) == name {
		p := n.Parent()
		return p != nil && (p.Kind() == "member_expression" || p.Kind() == "subscript_expression") && sameNode(p.ChildByFieldName("object"), n)
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if !onlyMemberObject(n.NamedChild(i), name, src) {
			return false
		}
	}
	return true
}
