package langjs

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// A router that is handed to a call beside a path carries that path. What is handed
// over decides: a value that has routes of its own, whatever the method is called. The
// mounts are found before the routes are read, so that each route gets its full path
// when it is made.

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
		method, args := textNode(fn.ChildByFieldName("property"), m.src), unwrappedCallArgs(call)
		found = method == "route" && len(args) > 0 ||
			(httpMethod(method) != "" || method == "all" || fn.Kind() == "subscript_expression") && len(args) > 1 ||
			useMountCall(m, call, fn.ChildByFieldName("object"), method, args)
	})
	return found
}

// useMountCall reports a .use(...) registration whose receiver may carry middleware or
// directory listings that need mount prefix propagation: any path-scoped .use('/...', ...)
// (slash path literal or path array, general across frameworks) or any pathless .use(...)
// on a verified Express receiver. Kept separate from routeReceiver so findHandovers still
// detects unread wrappers inside .use(...).
func useMountCall(m *sourceModule, call, object *sitter.Node, method string, args []*sitter.Node) bool {
	if method != "use" || object == nil || len(args) == 0 {
		return false
	}
	if len(args) > 1 && hasSlashPathArg(m, args[0]) {
		return true
	}
	recv := registrationReceiver(m.src, object)
	return recv != nil && recv.Kind() == "identifier" && receiverUsable(m, call, recv.Utf8Text(m.src))
}

func hasSlashPathArg(m *sourceModule, arg *sitter.Node) bool {
	arg = unwrapTS(arg)
	if arg == nil {
		return false
	}
	if p, ok := pathLiteral(arg, m.src); ok {
		return strings.HasPrefix(p, "/")
	}
	if arg.Kind() == "array" {
		for i := uint(0); i < arg.NamedChildCount(); i++ {
			if p, ok := pathLiteral(arg.NamedChild(i), m.src); ok && strings.HasPrefix(p, "/") {
				return true
			}
		}
	}
	return false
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
		for _, call := range m.originIndex().calls[analysispacks.JSRequire] {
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
		} else if useMountCall(m, call, object, method, args) {
			if found := s.routersAt(routeValue{m: m, n: registrationReceiver(m.src, object)}, 0); len(found) > 0 {
				s.mounts.hold(found[0])
			}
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
	if v.n.Kind() == "array" {
		return []string{""}, !s.isMiddlewareArray(v.m, v.n)
	}
	return []string{""}, !s.isMiddleware(v.m, v.n, 0)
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
