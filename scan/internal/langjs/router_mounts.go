package langjs

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A router that is handed to a call beside a path carries that path. What is handed
// over decides: a value that has routes of its own, whatever the method is called. The
// mounts are found before the routes are read, so that each route gets its full path
// when it is made. Which login a route has stays a question of guard_order.go.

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

const (
	maxRouterDepth  = 32 // routers on routers
	maxMountSteps   = 100000
	maxFactoryDepth = 3 // functions that return a router of another function
)

// routerOrigin is a router where the code makes it: the call or new expression, or the
// parameter of a function whose callers are not read.
type routerOrigin struct {
	m *sourceModule
	n *sitter.Node
}

type routerID struct {
	file string
	at   uint
}

func (o routerOrigin) id() routerID { return routerID{o.m.file, o.n.StartByte()} }

// routerMount is one call that hands over a router.
type routerMount struct {
	m       *sourceModule
	call    *sitter.Node
	parents []routerOrigin
	router  *sitter.Node // the argument
	path    routeValue   // the argument in front of it, without a node when there is none
	start   int          // where the call starts, in an identity
}

// mountPlace is one way to a router.
type mountPlace struct {
	prefix string
	mounts []*routerMount // outermost first
	open   bool           // a part of the prefix is not read
	cut    *routerMount   // a mount that a limit left out of the ways to the router, nil when there is none
	// unread is the call that hands the outermost object of the way to code that was not read.
	unread *analysis.Evidence
}

// routerWays is what is kept of a router: its ways, and a mount that a limit left out of
// the ways to it, its own or one of a router above it. That a way was lost is a fact of the
// router, also when no way is left: a router below it inherits it.
type routerWays struct {
	places []mountPlace
	cut    *routerMount
}

// routerMounts is what is known about the routers of one scan.
type routerMounts struct {
	routes     map[routerID]bool   // routers with a route
	made       []routerOrigin      // where each of them is made
	makers     map[routerID]string // madeBy, for each object
	of         map[routerID][]*routerMount
	calls      map[uintptr][]*sitter.Node // the arguments of a call that are routers with routes
	prefixes   map[routerID][]routeValue  // what router.prefix(path) gets
	places     map[routerID]routerWays
	modules    map[*sourceModule]bool
	queue      []*sourceModule
	known      map[string][]routerOrigin // by module, function and text
	found      []mountCandidate
	handed     map[routerID]bool // what can be a router and is handed to a call
	tooDeep    []*routerMount
	onlyBy     map[string]bool // mountedOnlyBy, for each file and router
	last       *routerMount    // the mount that was left out last
	cut, steps int             // ways that ended at a limit, and all that were followed
	walked     []*sourceModule // the files whose calls were read, in that order
	unread     map[routerID]analysis.Evidence
	names      map[nameKey]namedObjects
	members    map[nameKey][]routerOrigin
	unreadOn   map[*routerMount]analysis.Evidence // mounts on an object that the project does not make
}

// mountCandidate is a mount when one of its routers has routes.
type mountCandidate struct {
	mount   *routerMount
	row     *loopRow
	on      *sitter.Node   // the object of the call
	routers []routerOrigin // each one with routes is meant
	alone   bool           // without a path beside it
}

// finish reads the object of a mount. Most calls that get an object of the code get no
// router, so it waits until that is known.
func (s *moduleSet) finish(c mountCandidate) *routerMount {
	mount := c.mount
	if mount.parents == nil && c.on != nil {
		mount.parents = []routerOrigin{}
		if parents := s.routersAt(routeValue{m: mount.m, n: registrationReceiver(mount.m.src, c.on), row: c.row}, 0); len(parents) > 0 {
			mount.parents = parents[:1]
		}
	}
	return mount
}

// findMounts reads the calls of the selected files, and of each file that a router comes from.
func (s *moduleSet) findMounts(selected []string) {
	s.mounts = &routerMounts{routes: map[routerID]bool{}, of: map[routerID][]*routerMount{}, calls: map[uintptr][]*sitter.Node{}, prefixes: map[routerID][]routeValue{}, places: map[routerID]routerWays{}, modules: map[*sourceModule]bool{}, known: map[string][]routerOrigin{}, handed: map[routerID]bool{}}
	loaded, loads := map[string]bool{}, map[*sourceModule][]string{}
	for _, file := range selected {
		if m, err := s.load(file); err == nil {
			s.mounts.add(m)
			loads[m] = s.loadsOf(m)
			for _, other := range loads[m] {
				loaded[other] = true
			}
		}
	}
	for i := 0; i < len(s.mounts.queue); i++ {
		m := s.mounts.queue[i]
		files, read := loads[m]
		if !read {
			files = s.loadsOf(m)
		}
		if loaded[m.file] || len(files) > 0 || s.holdsRouters(m) {
			s.mounts.walked = append(s.mounts.walked, m)
			walkCalls(m.tree.RootNode(), func(call *sitter.Node) { s.readMount(m, call) })
		}
	}
	// A router that only holds other routers is known when one of them is.
	left := s.mounts.found
	for again := true; again; {
		again = false
		var next []mountCandidate
		for _, c := range left {
			with := slices.DeleteFunc(slices.Clone(c.routers), func(o routerOrigin) bool { return !s.mounts.routes[o.id()] })
			if len(with) == 0 || c.alone && !s.isRouter(s.finish(c)) {
				next = append(next, c)
				continue
			}
			again = true
			s.finish(c)
			for _, o := range with { // each router of a condition
				s.mounts.of[o.id()] = append(s.mounts.of[o.id()], c.mount)
			}
			if c.routers = slices.DeleteFunc(slices.Clone(c.routers), func(o routerOrigin) bool { return s.mounts.routes[o.id()] }); len(c.routers) > 0 {
				next = append(next, c) // one that gets routes later
			}
			if at := c.mount.call.Id(); !slices.ContainsFunc(s.mounts.calls[at], func(n *sitter.Node) bool { return sameNode(n, c.mount.router) }) {
				s.mounts.calls[at] = append(s.mounts.calls[at], c.mount.router)
			}
			for _, p := range c.mount.parents {
				s.mounts.hold(p)
			}
		}
		left = next
	}
	// The search asks for the ways of routers before the routes do. Where a limit cuts the
	// ways, what is kept depends on who asks first, so what the search kept and counted is
	// put back: the routes find the ways, and the limits, as without the search.
	x := s.mounts
	places, tooDeep, last, cut, steps := maps.Clone(x.places), slices.Clone(x.tooDeep), x.last, x.cut, x.steps
	s.findHandovers()
	x.places, x.tooDeep, x.last, x.cut, x.steps = places, tooDeep, last, cut, steps
}

// findHandovers notes, for each router with routes, the first call or new expression of a
// read file that can hang it on another object and is not read: a name of the router
// stands inside its arguments, and the call gets a second object of the project that holds
// routes, inside its arguments too or as the object that the call is made on. A prefix
// exists only where a router is hung on another object, so a call that gets one object
// alone, as a web server that gets the application, says nothing about the path. The routes
// of a router without a read way then can lack a prefix. A read mount of the router and a
// call that the mount reader reads as a route do not count, and neither does a call of a
// function of the project that reads the router (followed). A parameter of a function of
// the project is the router that the call passes: routes written on it get the fact of
// that router. It works the other way too: a parameter holds routes when an object that
// is passed for it does, and a call that hands the parameter over hands over each router
// that is passed for it. A name that a loop gives its value is read row by row, as the
// mount reader reads the router of a mount. An object holds routes when a route is
// registered on it or a router with routes is mounted on it, and when the package that
// makes it makes such an object (madeBy): an application without a route of its own.
func (s *moduleSet) findHandovers() {
	s.mounts.unread, s.mounts.names, s.mounts.unreadOn = map[routerID]analysis.Evidence{}, map[nameKey]namedObjects{}, map[*routerMount]analysis.Evidence{}
	s.mounts.members, s.mounts.makers = map[nameKey][]routerOrigin{}, map[routerID]string{}
	type pass struct{ arg, param routerOrigin }
	type candidate struct {
		m     *sourceModule
		call  *sitter.Node
		scope uintptr
		rows  []*loopRow
		read  map[routerID]bool // routers that a function of the project reads
	}
	var passes []pass
	var calls []candidate
	for _, m := range s.mounts.walked {
		walkHandovers(m, m.tree.RootNode(), 0, false, func(call *sitter.Node, scope uintptr, looped bool) {
			args := call.ChildByFieldName("arguments")
			if args == nil {
				return
			}
			rows := []*loopRow{nil}
			if looped {
				// A list with more elements than are read: the routers past the limit get no
				// fact, as they get no prefix from a read mount in such a loop (pinned limit).
				rows, _ = s.rowsOf(m, call)
			}
			var read map[routerID]bool
			for i, arg := range namedArgs(args) {
				if arg = unwrapTS(arg); arg == nil || arg.Kind() != "identifier" && arg.Kind() != "member_expression" {
					continue
				}
				var origins []routerOrigin
				for _, row := range rows {
					if arg.Kind() == "identifier" {
						origins = append(origins, s.named(m, scope, row, arg).origins...)
					} else {
						found, _ := s.member(m, scope, row, arg)
						origins = append(origins, found...)
					}
				}
				if len(origins) == 0 {
					continue
				}
				params, reads := s.followed(m, call, i)
				for _, o := range origins {
					for _, param := range params {
						passes = append(passes, pass{o, param})
					}
					if reads {
						if read == nil {
							read = map[routerID]bool{}
						}
						read[o.id()] = true
					}
				}
			}
			// One name alone is no second object. A member counts as a name, as objectsIn reads it.
			if inside := names(args, 2); inside > 0 && inside+names(receiverOf(call), 2) > 1 {
				calls = append(calls, candidate{m, call, scope, rows, read})
			}
		})
	}
	// A router holds routes also when they are written on a parameter that stands for it.
	holds := maps.Clone(s.mounts.routes)
	for range passes {
		changed := false
		for _, p := range passes {
			if holds[p.param.id()] && !holds[p.arg.id()] {
				holds[p.arg.id()], changed = true, true
			}
		}
		if !changed {
			break
		}
	}
	// An object that the package of an object with routes makes holds routes too, as an
	// application without a route of its own beside a router of its package.
	makers := map[string]bool{}
	for _, o := range s.mounts.made {
		makers[s.madeBy(o)] = true
	}
	for _, p := range passes {
		if holds[p.arg.id()] {
			makers[s.madeBy(p.arg)] = true
		}
	}
	delete(makers, "")
	// A parameter stands for each object that a call passes for it, also through the
	// parameter of another function.
	stands := map[routerID][]routerOrigin{}
	for _, p := range passes {
		stands[p.param.id()] = append(stands[p.param.id()], p.arg)
	}
	var passedFor func(o routerOrigin, depth int, visit func(routerOrigin))
	passedFor = func(o routerOrigin, depth int, visit func(routerOrigin)) {
		for _, arg := range stands[o.id()] {
			visit(arg)
			if depth < maxFactoryDepth {
				passedFor(arg, depth+1, visit)
			}
		}
	}
	// held is an object that holds routes in a call. names are the names of the call that
	// stand for it, each as the place where its value is made: the object itself, or a
	// parameter that it is passed for. Two objects under one name only are never both there.
	type held struct {
		o      routerOrigin
		names  []routerID
		inside bool // inside the arguments
	}
	var later []routerID // routers that a call gets through a parameter, in the order of the calls
	through := map[routerID]analysis.Evidence{}
	for _, c := range calls {
		m, call := c.m, c.call
		// The objects of the project that hold routes: those inside the arguments, and
		// those that the call is made on.
		var objects []*held
		handed := false
		hold := func(inside bool) func(*sourceModule, *sitter.Node, routerOrigin) {
			return func(nm *sourceModule, name *sitter.Node, named routerOrigin) {
				add := func(o routerOrigin) {
					if !holds[o.id()] && !makers[s.madeBy(o)] {
						return
					}
					i := slices.IndexFunc(objects, func(h *held) bool { return h.o.id() == o.id() })
					if i < 0 {
						i, objects = len(objects), append(objects, &held{o: o})
					}
					if !slices.Contains(objects[i].names, named.id()) {
						objects[i].names = append(objects[i].names, named.id())
					}
					objects[i].inside, handed = objects[i].inside || inside, handed || inside
				}
				add(named)
				passedFor(named, 0, add)
			}
		}
		for _, row := range c.rows {
			s.objectsIn(m, c.scope, row, call.ChildByFieldName("arguments"), 0, hold(true))
		}
		if !handed {
			continue
		}
		for _, row := range c.rows {
			s.objectsIn(m, c.scope, row, receiverOf(call), 0, hold(false))
		}
		if _, route := s.routeReceiver(m, call); route {
			continue
		}
		for _, x := range objects {
			id := x.o.id()
			// The call needs another object that this one can be hung on: one under another
			// name, and not a router that is mounted below this one, which cannot carry it.
			second := slices.ContainsFunc(objects, func(h *held) bool {
				other := slices.ContainsFunc(h.names, func(name routerID) bool { return len(x.names) > 1 || x.names[0] != name })
				return other && h.o.id() != id && !s.below(h.o, id)
			})
			if !x.inside || !second || c.read[id] {
				continue
			}
			direct := slices.Contains(x.names, id)
			// A mount of a parameter that stands for the router is read as a mount of the
			// parameter only: the router does not get its prefix, so the call counts (M.3).
			mount, mounted := s.mountedBy(id, m, call)
			_, known := s.mounts.unread[id]
			_, seen := through[id]
			switch {
			case mount != nil && len(mount.parents) == 0:
				// A mount on an object that the project does not make: the prefix of that
				// object is not read, and the call gets a second object besides.
				s.mounts.unreadOn[mount] = m.evidence(analysis.RouterHandoverEvidence, call)
			case mounted:
			case s.mountsAlone(m, call):
				// The call is read, and it adds no prefix: the path is whole.
			case direct && !known:
				s.mounts.unread[id] = m.evidence(analysis.RouterHandoverEvidence, call)
			case !direct && !seen:
				through[id] = m.evidence(analysis.RouterHandoverEvidence, call)
				later = append(later, id)
			}
		}
	}
	// A call that names the router itself comes first, as before parameters were followed.
	for _, id := range later {
		if _, known := s.mounts.unread[id]; !known {
			s.mounts.unread[id] = through[id]
		}
	}
	// The parameter is the router that the call passes, and can be passed on again: repeat
	// until nothing changes, at most once for each pass.
	for range passes {
		changed := false
		for _, p := range passes {
			if _, known := s.mounts.unread[p.param.id()]; known {
				continue
			}
			if handed := s.handoverOf(p.arg); handed != nil {
				s.mounts.unread[p.param.id()], changed = *handed, true
			}
		}
		if !changed {
			break
		}
	}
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

// handoverOf is the call that hands the outermost object of one of the ways to a router to
// code that was not read.
func (s *moduleSet) handoverOf(o routerOrigin) *analysis.Evidence {
	places, _ := s.placesAt(o, nil)
	for _, p := range places {
		if handed := s.wayHandover(o, p); handed != nil {
			return handed
		}
	}
	return nil
}

// wayHandover is the call that hands the outermost object of a way to code that was not
// read: the router itself when nothing mounts it, else the object that the outermost
// mount is made on. Then no read mount gives the way its first prefix. An outermost mount
// on an object that the project does not make is such a call itself, when it gets a second
// object of the project. A way with a part
// that is not read says so already (noteOpen).
func (s *moduleSet) wayHandover(o routerOrigin, p mountPlace) *analysis.Evidence {
	if p.open {
		return nil
	}
	top := o
	if len(p.mounts) > 0 {
		if len(p.mounts[0].parents) == 0 {
			if handed, ok := s.mounts.unreadOn[p.mounts[0]]; ok {
				return &handed
			}
			return nil
		}
		top = p.mounts[0].parents[0]
	}
	if handed, ok := s.mounts.unread[top.id()]; ok {
		return &handed
	}
	return nil
}

// below reports that a read way to a router leads over the object with the given ID.
func (s *moduleSet) below(o routerOrigin, id routerID) bool {
	places, _ := s.placesAt(o, nil)
	return slices.ContainsFunc(places, func(p mountPlace) bool {
		return slices.ContainsFunc(p.mounts, func(mount *routerMount) bool { return len(mount.parents) > 0 && mount.parents[0].id() == id })
	})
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

// holdsRouters reports a file that registers routes. Such a file can mount a router, and so
// can one that loads a file of the project or is loaded by one. A bundled library that a
// page loads does none of it, and its names cost more to follow than those of the whole
// application.
func (s *moduleSet) holdsRouters(m *sourceModule) bool {
	found := false
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn := unwrapTS(call.ChildByFieldName("function"))
		if found || fn == nil || fn.ChildByFieldName("object") == nil {
			return
		}
		method, args := textNode(fn.ChildByFieldName("property"), m.src), len(unwrappedCallArgs(call))
		found = method == "route" && args > 0 || (httpMethod(method) != "" || method == "all" || fn.Kind() == "subscript_expression") && args > 1
	})
	return found
}

// loadsOf are the files of the project that a file can load.
func (s *moduleSet) loadsOf(m *sourceModule) []string {
	var out []string
	for _, imp := range m.imports {
		out = append(out, s.moduleCandidates(m, imp.module)...)
	}
	load := func(call *sitter.Node) {
		if path, ok := moduleLoad(m, call); ok {
			out = append(out, s.moduleCandidates(m, path)...)
		}
	}
	if bytes.Contains(m.src, []byte("import(")) {
		walkCalls(m.tree.RootNode(), load)
	} else {
		for _, call := range m.originIndex().calls["require"] {
			load(call)
		}
	}
	return out
}

// hold notes a router with a route.
func (x *routerMounts) hold(o routerOrigin) {
	if !x.routes[o.id()] {
		x.routes[o.id()] = true
		x.made = append(x.made, o)
	}
}

func (x *routerMounts) add(m *sourceModule) {
	if !x.modules[m] {
		x.modules[m] = true
		x.queue = append(x.queue, m)
	}
}

// isRouter reports that the object of a call is a router too, as app in app.use(router).
func (s *moduleSet) isRouter(mount *routerMount) bool {
	fn, _ := memberCall(mount.call)
	if fn == nil {
		return false
	}
	return receiverUsable(mount.m, mount.call, registrationReceiver(mount.m.src, fn.ChildByFieldName("object")).Utf8Text(mount.m.src)) ||
		slices.ContainsFunc(mount.parents, func(o routerOrigin) bool { return s.mounts.routes[o.id()] || s.mounts.handed[o.id()] })
}

// readMount notes a call on a router that can register a route, and a call that gets a
// value that can be a router.
func (s *moduleSet) readMount(m *sourceModule, call *sitter.Node) {
	fn := unwrapTS(call.ChildByFieldName("function"))
	args := unwrappedCallArgs(call)
	if fn == nil || len(args) == 0 {
		return
	}
	method := textNode(fn.ChildByFieldName("property"), m.src)
	object := fn.ChildByFieldName("object")
	if object != nil {
		verb := httpMethod(method) != "" || method == "all" || fn.Kind() == "subscript_expression"
		if on, ok := s.routeReceiver(m, call); ok {
			s.mounts.hold(on)
		}
		if method == "prefix" && len(args) == 1 {
			for _, o := range s.routersAt(routeValue{m: m, n: object}, 0) {
				s.mounts.prefixes[o.id()] = append(s.mounts.prefixes[o.id()], routeValue{m: m, n: args[0]})
			}
		}
		if verb {
			return
		}
	} else if call.Parent().Kind() != "arguments" {
		return // a function alone: mount('/a', router) has to be handed to a router
	}
	alone := len(args) == 1
	if !alone && args[0].Kind() == "string" {
		if text, ok := stringLiteral(args[0], m.src); ok && text != "" && !strings.HasPrefix(text, "/") {
			return
		}
	}
	rows, _ := s.rowsOf(m, call)
	for _, row := range rows {
		for i, arg := range args {
			if i == 0 && !alone && arg.Kind() != "identifier" && arg.Kind() != "call_expression" {
				continue
			}
			for _, v := range s.routerArguments(routeValue{m: m, n: arg, row: row}) {
				routers := s.routersAt(v, 0)
				if len(routers) == 0 {
					continue
				}
				found := mountCandidate{mount: &routerMount{m: m, call: call, router: arg}, row: row, routers: routers, alone: alone || i == 0}
				if !alone && i > 0 {
					found.mount.path = routeValue{m: m, n: args[0], row: row}
				}
				on := object
				for p := call.Parent(); on == nil && p != nil && p.Kind() != "expression_statement"; p = p.Parent() {
					if outer, _ := memberCall(p); outer != nil {
						on = outer.ChildByFieldName("object")
					}
				}
				found.on = on
				s.mounts.found = append(s.mounts.found, found)
				for _, o := range routers {
					s.mounts.handed[o.id()] = true
					s.mounts.add(o.m)
				}
			}
		}
	}
}

func unwrappedCallArgs(call *sitter.Node) []*sitter.Node {
	if call.ChildByFieldName("arguments") == nil {
		return nil
	}
	return unwrappedArgs(call)
}

// routerArguments lists the expressions of an argument that can be a router.
func (s *moduleSet) routerArguments(v routeValue) []routeValue {
	switch v.n.Kind() {
	case "identifier", "member_expression", "subscript_expression", "call_expression", "new_expression", "binary_expression", "ternary_expression":
		return []routeValue{v}
	case "array":
		elements, _ := s.elementsOf(v, 0)
		return elements
	}
	return nil
}

// mountPaths reads the argument in front of a router. Middleware there is no path, and a
// regular expression is no prefix that can be shown.
func (s *moduleSet) mountPaths(v routeValue) (paths []string, open bool) {
	paths, whole, _ := s.pathsOf(v)
	texts := len(paths)
	paths = slices.DeleteFunc(paths, func(path string) bool { return s.isPattern(v, path) })
	if len(paths) > 0 {
		return paths, !whole || len(paths) < texts
	}
	return []string{""}, v.n.Kind() != "array" && !s.isMiddleware(v.m, v.n, 0)
}

// routersAt lists where the value of an expression is made. For r.routes() that is the
// call, and then r. A call of a function of the project is what the function returns.
func (s *moduleSet) routersAt(v routeValue, depth int) (out []routerOrigin) {
	if v.n = unwrapTS(v.n); v.n == nil || depth > maxFactoryDepth {
		return nil
	}
	if v.row == nil && depth == 0 {
		scope := uintptr(0)
		if fn := enclosingFunction(v.n); fn != nil {
			scope = fn.Id()
		}
		key := fmt.Sprintf("%s:%d:%s", v.m.file, scope, v.n.Utf8Text(v.m.src))
		if known, ok := s.mounts.known[key]; ok {
			return known
		}
		defer func() { s.mounts.known[key] = out }()
	}
	values, _ := s.valuesAt(v, 0)
	return s.routersOf(v, values, depth)
}

// routersOf is routersAt for an expression whose values are read.
func (s *moduleSet) routersOf(v routeValue, values []routeValue, depth int) (out []routerOrigin) {
	if len(values) == 0 && v.n.Kind() == "identifier" {
		return s.passedRouters(v, depth)
	}
	for _, at := range values {
		n := registrationReceiver(at.m.src, at.n)
		switch {
		case n.Kind() == "new_expression":
			out = append(out, routerOrigin{at.m, n})
		case n.Kind() == "identifier" && !sameNode(n, v.n):
			out = append(out, s.routersAt(at.at(n), depth+1)...)
		case n.Kind() == "call_expression":
			if made := s.functionsOf(at.m, n.ChildByFieldName("function")); len(made) == 1 {
				for _, value := range returnedValues(made[0].n) {
					out = append(out, s.routersAt(routeValue{m: made[0].m, n: value}, depth+1)...)
				}
				continue
			}
			out = append(out, routerOrigin{at.m, n})
			if fn, _ := memberCall(n); fn != nil && len(namedArgs(n.ChildByFieldName("arguments"))) == 0 {
				out = append(out, s.routersAt(at.at(fn.ChildByFieldName("object")), depth+1)...)
			}
		}
	}
	return out
}

// passedRouters lists what the calls of a function pass for a parameter, or the
// parameter itself when they are not read.
func (s *moduleSet) passedRouters(v routeValue, depth int) (out []routerOrigin) {
	for _, d := range s.nameDefs(v.m, v.n) {
		if d.param == nil {
			continue
		}
		for _, place := range v.m.passedReceivers[d.param.Id()][v.n.Utf8Text(v.m.src)] {
			if args := unwrappedCallArgs(place.at); place.at.Kind() == "call_expression" && d.index < len(args) {
				out = append(out, s.routersAt(routeValue{m: place.in, n: args[d.index]}, depth+1)...)
			}
		}
		if len(out) == 0 {
			out = append(out, routerOrigin{v.m, parameterPatterns(d.param)[d.index]})
		}
	}
	return out
}

// placesOf lists the ways to the router that a registration names. A router that is
// mounted nowhere has one, with no prefix but its own.
func (s *moduleSet) placesOf(m *sourceModule, receiver *sitter.Node) []mountPlace {
	var out []mountPlace
	lost := false        // each way to the router ended at a limit
	var cut *routerMount // a limit left out a way to one of the routers
	var origins []routerOrigin
	if s.mounts != nil && receiver != nil {
		origins = s.routersAt(routeValue{m: m, n: receiver}, 0)
		for _, o := range origins {
			places, left := s.placesAt(o, nil)
			if cut == nil {
				cut = left
			}
			lost = lost || len(places) == 0
			for _, p := range places {
				p.unread = s.wayHandover(o, p)
				// A function that gets two applications registers its route once.
				if i := slices.IndexFunc(out, func(q mountPlace) bool { return p.suffix() == q.suffix() }); i < 0 {
					out = append(out, p)
				} else if out[i].unread == nil {
					out[i].unread = p.unread
				}
			}
		}
	}
	if len(out) == 0 {
		place := mountPlace{open: lost}
		if lost {
			if place.cut = cut; cut == nil {
				place.cut = s.mounts.last
			}
		}
		return []mountPlace{place}
	}
	for i := range out {
		if out[i].cut == nil {
			out[i].cut = cut
		}
	}
	return out
}

// placesAt also gives a mount of the router, or of one above it, that a limit left out.
func (s *moduleSet) placesAt(o routerOrigin, way []routerID) (out []mountPlace, left *routerMount) {
	id := o.id()
	if known, ok := s.mounts.places[id]; ok {
		return known.places, known.cut
	}
	own, ownOpen := s.ownPrefix(o)
	cut := s.mounts.cut
	leave := func(mount *routerMount) {
		if s.mounts.leaveOut(mount); left == nil {
			left = mount
		}
	}
	for _, mount := range s.mounts.of[id] {
		if s.mounts.steps++; slices.Contains(way, id) || len(way) >= maxRouterDepth || s.mounts.steps > maxMountSteps {
			s.mounts.leaveOut(mount)
			s.mounts.cut++
			return nil, mount
		}
		above := []mountPlace{{}}
		if len(mount.parents) > 0 {
			var lost *routerMount
			// A way above ended at a limit, also when no way above is left.
			if above, lost = s.placesAt(mount.parents[0], append(slices.Clone(way), id)); left == nil {
				left = lost
			}
		}
		paths, open := []string{""}, false
		if mount.path.n != nil {
			paths, open = s.mountPaths(mount.path)
		}
		mount.start = mount.m.callSpan(mount.call).StartByte
		for _, p := range above {
			if len(p.mounts) >= maxRouterDepth {
				leave(mount) // found on a short way, from a router that was read before
				continue
			}
			for _, path := range paths {
				if len(out) == maxValues {
					leave(mount)
					break
				}
				out = append(out, mountPlace{prefix: joinPath(joinPath(p.prefix, path), own), mounts: append(slices.Clone(p.mounts), mount), open: p.open || open || ownOpen})
			}
		}
	}
	if len(s.mounts.of[id]) == 0 {
		out = []mountPlace{{prefix: own, open: ownOpen}}
	}
	// Each way that is kept has lost a twin, perhaps one without a login (see stopped).
	for i := range out {
		out[i].cut = left
	}
	// What a circle cut off here can be whole on another way.
	if len(way) == 0 || cut == s.mounts.cut {
		s.mounts.places[id] = routerWays{places: out, cut: left}
	}
	return out, left
}

func (x *routerMounts) leaveOut(mount *routerMount) {
	x.last = mount
	if !slices.Contains(x.tooDeep, mount) {
		x.tooDeep = append(x.tooDeep, mount)
	}
}

// ownPrefix is the path that a router has itself: new Router({ prefix: '/a' }), or
// router.prefix('/a').
func (s *moduleSet) ownPrefix(o routerOrigin) (prefix string, open bool) {
	var given []routeValue
	if args := unwrappedCallArgs(o.n); len(args) > 0 {
		if v := s.memberOf(routeValue{m: o.m, n: args[0]}, "prefix"); v.n != nil {
			given = append(given, v)
		}
	}
	given = append(given, s.mounts.prefixes[o.id()]...)
	if len(given) == 0 {
		return "", false
	}
	if len(given) > 1 {
		return "", true
	}
	v := given[0]
	if paths, whole, other := s.pathsOf(v); whole && !other && len(paths) == 1 {
		return paths[0], false
	}
	return "", true
}

// joinPath puts a path behind a prefix. The empty path and / are the prefix itself.
func joinPath(prefix, path string) string {
	if prefix = strings.TrimRight(prefix, "/"); prefix == "" {
		return path
	}
	return strings.TrimRight(prefix+"/"+strings.TrimLeft(path, "/"), "/")
}

// mounted gives a route the path of a place, and an identity of its own. The last / of a
// pattern belongs to it.
func (p mountPlace) mounted(r analysis.Route, pattern bool) analysis.Route {
	end := ""
	if pattern && strings.HasSuffix(r.PathPattern, "/") && strings.Trim(p.prefix, "/") != "" {
		end = "/"
	}
	r.PathPattern = joinPath(p.prefix, r.PathPattern) + end
	r.ID += p.suffix()
	return r
}

func (p mountPlace) suffix() string {
	if len(p.mounts) == 0 {
		return ""
	}
	at := p.mounts[len(p.mounts)-1]
	return fmt.Sprintf(":mount:%s:%d:%s", at.m.file, at.start, p.prefix)
}

// evidence shows the calls that mount the router, outermost first.
func (p mountPlace) evidence() []analysis.Evidence {
	var out []analysis.Evidence
	for _, mount := range p.mounts {
		out = append(out, mount.m.callEvidence("router_mount", mount.call))
		if imp, ok := mount.m.imports[mount.router.Utf8Text(mount.m.src)]; ok && imp.declaration != nil {
			out = append(out, mount.m.evidence("router_import", imp.declaration))
		}
	}
	return out
}

// creditedMount is the mount that carries a route: the innermost one. router is the place of
// the argument that hands on the router of the route, on the name on of module m. credited
// says that the middleware in front of that argument counts as the login of the route. That
// needs one way to read the call: the router is of another file, named by its import, and
// the call is made on a name that its file makes an application or router. Any other login
// of the call perhaps runs before the route.
func (s *moduleSet) creditedMount(context []analysis.Evidence, m *sourceModule, on *sitter.Node) (mm *sourceModule, mount routeRegistration, router int, credited bool) {
	for i := len(context) - 1; i >= 0; i-- {
		if context[i].Kind != "router_mount" {
			continue
		}
		mm = s.modules[context[i].Span.File]
		if mm == nil {
			break
		}
		mount, ok := mm.registrationAt(context[i].Span)
		if !ok || mount.receiver == nil {
			break
		}
		args := unwrappedCallArgs(mount.call)
		router = s.routerPlace(mm, mount.call, args, m, on)
		if router < 0 {
			return mm, mount, len(args), false
		}
		name := mount.receiver.Utf8Text(mm.src)
		imp, imported := mm.imports[args[router].Utf8Text(mm.src)]
		return mm, mount, router, imported && (imp.name == "*" || imp.name == "default") && mm.receivers[name] && !shadowed(mount.call, name, mm.src)
	}
	return nil, routeRegistration{}, 0, false
}

// routerPlace is the place of the argument of a mounting call that hands on the router that
// the name on stands for, or -1 when that is not one place.
func (s *moduleSet) routerPlace(mm *sourceModule, call *sitter.Node, args []*sitter.Node, m *sourceModule, on *sitter.Node) int {
	if on == nil || s.mounts == nil {
		return -1
	}
	at := -1
	for _, o := range s.routersAt(routeValue{m: m, n: on}, 0) {
		for _, mount := range s.mounts.of[o.id()] {
			if mount.m != mm || !sameNode(mount.call, call) {
				continue
			}
			i := slices.IndexFunc(args, func(a *sitter.Node) bool { return sameNode(a, mount.router) })
			if i < 0 || at >= 0 && i != at {
				return -1
			}
			at = i
		}
	}
	return at
}

// owner is the module of the application that the route ends at.
func (p mountPlace) owner(m *sourceModule) *sourceModule {
	if len(p.mounts) > 0 {
		return p.mounts[0].m
	}
	return m
}

// noteUnread gives the newest entries the fact that their path can lack a prefix: their
// router is handed to code that was not read, and no way to it is read.
func (p mountPlace) noteUnread(out *analysis.AnalysisReport, before int) {
	for i := before; p.unread != nil && i < len(out.Entries); i++ {
		if handed := *p.unread; out.Entries[i].HTTP != nil {
			out.Entries[i].HTTP.PrefixUnread = &handed
		}
	}
}

// noteOpen says that the path of the newest entries lacks a prefix that is not read, and
// that a limit left a mount of the router out: then a way to the route is not followed,
// perhaps one without a login, and a login of these entries is not credited unless
// everyWay says that it runs on every way to the router (nil: none does).
func (p mountPlace) noteOpen(out *analysis.AnalysisReport, before int, at analysis.Span, everyWay func(*analysis.EntryAccess) bool) {
	for i := before; p.open && i < len(out.Entries); i++ {
		out.Entries[i].Gaps = append(out.Entries[i].Gaps, analysis.Gap{Kind: "dynamic_path", Detail: "the path that the router is mounted at is not read; the path is shown without it", At: at})
	}
	if p.cut != nil {
		gap := mountLimitGap(p.cut.m.callSpan(p.cut.call))
		for i := before; i < len(out.Entries); i++ {
			if everyWay != nil && everyWay(out.Entries[i].Access) {
				out.Entries[i].Gaps = append(out.Entries[i].Gaps, gap)
			} else {
				stopped(out.Entries[i:i+1], gap)
			}
		}
	}
}

// loginOnEveryWay reports a required login of the route of call, on the router receiver, that
// runs on each way to the router, also on one that a limit left out: a login in the call
// itself, or of a use call that surely runs before it, on the same router or before every
// mount of the router that the scan knows (guardsMounts; a mount that a limit left out is one
// of them). The login of a mount call is perhaps not on the way that is left out.
func (s *moduleSet) loginOnEveryWay(m *sourceModule, call *sitter.Node, receiver string) func(*analysis.EntryAccess) bool {
	return func(access *analysis.EntryAccess) bool {
		if access == nil || access.Authentication != analysis.AccessRequired {
			return false
		}
		var uses []receiverCall
		for i, ev := range access.Sources {
			if ev.Kind != "access_middleware" || ev.Span.File != m.file {
				continue
			}
			if int(call.StartByte()) <= ev.Span.StartByte && ev.Span.EndByte <= int(call.EndByte()) {
				return true
			}
			// A login of a use call follows the evidence of that call.
			if use := access.Sources[max(i-1, 0)]; i > 0 && use.Kind == "access_registration" && use.Span.File == m.file {
				if uses == nil {
					uses = s.usesBefore(m, call, receiver)
				}
				if slices.ContainsFunc(uses, func(c receiverCall) bool {
					return int(c.call.StartByte()) <= use.Span.StartByte && use.Span.EndByte == int(c.call.EndByte())
				}) {
					return true
				}
			}
		}
		return false
	}
}

// mountLimitGap says that a mount of a router is not followed.
func mountLimitGap(at analysis.Span) analysis.Gap {
	return analysis.Gap{Kind: "router_mount_limit", Detail: mountLimitDetail + "; this route is not made for that mount", At: at}
}

const mountLimitDetail = "Router mount nesting is cyclic, or exceeds 32 levels or 128 places"

// mountGaps reports the limits that were reached, and the mounts that are not followed: for
// those one note for each file, at the first place, with the number of places.
func (s *moduleSet) mountGaps(out *analysis.AnalysisReport) {
	for _, gap := range s.routeLimits.notes {
		addGap(out, gap)
	}
	count := map[string]int{}
	var first []*routerMount
	for _, mount := range s.mounts.tooDeep {
		if count[mount.m.file]++; count[mount.m.file] == 1 {
			first = append(first, mount)
		}
	}
	for _, mount := range first {
		detail := mountLimitDetail
		if n := count[mount.m.file]; n > 1 {
			detail += fmt.Sprintf(" (%d mounts in this file)", n)
		}
		addGap(out, analysis.Gap{Kind: "router_mount_limit", Detail: detail, At: mount.m.callSpan(mount.call)})
	}
}
