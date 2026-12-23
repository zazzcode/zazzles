package langpy

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// generalRoutes finds the routes that no other reader has found: code that puts the text
// of a path beside a function or a class with methods such as get and post. It has one of
// three forms, and no framework is named:
//
//	@x.get('/a')                                a mark on the function
//	x.add_route('/a', f), Rule('/a', view=f)    a call that gets both
//	('/a', f)                                   a row of a list
//
// What the request is, what runs before the handler and which prefix the path has are not
// known. So each parameter of the handler can hold data from outside, and the entry has
// the gap framework_unknown. JavaScript has the same rule (langjs/general_routes.go).
func (s *pythonSet) generalRoutes(out *analysis.AnalysisReport, known []pythonRoute, entry string) *generalReader {
	g := &generalReader{set: s, taken: map[string]takenPath{}, read: map[string]bool{}, registers: map[string]bool{}, classes: map[string]pythonRoute{}}
	for _, r := range known {
		// The reader of a framework knows the methods: another line adds none.
		g.take(pythonDefinition{r.module, r.fn}, r.route.PathPattern, []string{anyMethod}, "")
		g.read[fmt.Sprintf("%s:%d", r.route.Registration.File, r.route.Registration.StartByte)] = true
	}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || testCode(file) || m.tree.RootNode().HasError() || entry != "" && entry != file {
			continue
		}
		s.walkModule("finding routes by their shape", m, func(n *sitter.Node) { g.visit(m, n) })
	}
	for _, p := range g.later {
		if g.relativeCall(p.module, p.node) || g.registers[p.module.file+":"+pyText(p.module, p.node.ChildByFieldName("function"))] {
			g.add(p.module, p.node, p.paths, methodsOfCall(p.module, p.node), []generalHandler{{}})
		}
	}
	if room := max(0, maxGeneralRoutes-len(g.routes)-len(g.unread)); len(g.further) > room {
		g.tooMany(g.further[room].route.Registration)
		g.further = g.further[:room]
	}
	g.routes = append(g.routes, g.further...)
	// A note that said "this registration is not read" is no longer true.
	out.Gaps = slices.DeleteFunc(out.Gaps, func(gap analysis.Gap) bool {
		return (gap.Kind == "python_registration_unresolved" || gap.Kind == "dynamic_path") && g.read["now:"+fmt.Sprintf("%s:%d", gap.At.File, gap.At.StartByte)]
	})
	return g
}

// maxGeneralRoutes is the limit of routes that are known by their shape.
const maxGeneralRoutes = 3333

type generalReader struct {
	set    *pythonSet
	routes []pythonRoute
	// further are the routes of a further method. They come last, so at the limit they take
	// no place of another handler.
	further []pythonRoute
	// unread are the routes whose handler is inherited from a package or stands in one.
	unread []pythonRoute
	// classes gives the route of a class that answers requests. A package calls its other
	// methods too, so a dangerous call in one of them belongs to this route.
	classes   map[string]pythonRoute
	taken     map[string]takenPath // by handler and path
	read      map[string]bool      // registrations that have been read
	registers map[string]bool      // what is called by a registration that has been read
	later     []unreadCall
	mounts    []pathMount
	mountsSet bool
	full      bool // the limit of routes is reached, and the report says so
}

// takenPath is a path of a handler that has an entry: its methods, and the object that
// registered the first one.
type takenPath struct {
	methods []string
	by      string
}

// unreadCall is a call with a path and something that is not read, such as
// path('login/', LoginView.as_view()). It is a route when the file uses the same call for
// another route, or when the call always makes one.
type unreadCall struct {
	pythonDefinition
	paths []string
}

func (g *generalReader) visit(m *pythonModule, n *sitter.Node) {
	switch n.Kind() {
	case "function_definition", "class_definition":
		for _, d := range decorators(n) {
			if d.Kind() == "call" && !g.set.noRouteCall(m, d) {
				if paths := g.paths(m, d, pyArgs(d)); len(paths) > 0 {
					g.add(m, d.Parent(), paths, methodsOfCall(m, d), g.handlers(pythonDefinition{m, n}, nil))
				}
			}
		}
	case "call":
		if p := n.Parent(); p != nil && p.Kind() == "decorator" || g.set.noRouteCall(m, n) {
			return
		}
		args := callOperands(n)
		paths := g.paths(m, n, args)
		if len(paths) == 0 {
			return
		}
		handlers := g.handlersIn(m, args)
		if len(handlers) == 0 && len(args) > 1 {
			if k := args[1].Kind(); (k == "identifier" || k == "attribute" || k == "call") && !g.mountCall(m, args[1]) {
				g.later = append(g.later, unreadCall{pythonDefinition{m, n}, paths})
			}
			return
		}
		g.add(m, n, paths, methodsOfCall(m, n), handlers)
		g.registers[m.file+":"+pyText(m, n.ChildByFieldName("function"))] = true
	case "tuple":
		var items []*sitter.Node
		for i := uint(0); i < n.NamedChildCount(); i++ {
			items = append(items, n.NamedChild(i))
		}
		if len(items) > 1 {
			if paths := g.paths(m, n, items); len(paths) > 0 {
				g.add(m, n, paths, verbTexts(m, items), g.handlersIn(m, items))
			}
		}
	}
}

// callOperands returns the arguments of a call, those with a name too.
func callOperands(call *sitter.Node) []*sitter.Node {
	out := pyArgs(call)
	if a := call.ChildByFieldName("arguments"); a != nil {
		for i := uint(0); i < a.NamedChildCount(); i++ {
			if c := a.NamedChild(i); c.Kind() == "keyword_argument" {
				out = append(out, c.ChildByFieldName("value"))
			}
		}
	}
	return out
}

// generalHandler is one function that answers requests. verb is set when its name says
// it. Without a node the function is in a package.
type generalHandler struct {
	pythonDefinition
	owner *pythonOwner
	verb  string
}

// handlers returns the functions behind a function or a class. A class answers with its
// methods get, post, on_get, do_POST, with those that a table names for the HTTP methods,
// or when it is called.
func (g *generalReader) handlers(d pythonDefinition, table map[string]string) []generalHandler {
	if d.node.Kind() != "class_definition" {
		return []generalHandler{{pythonDefinition: d, owner: g.set.methodOwner(d)}}
	}
	var out []generalHandler
	o := g.set.ownerOf(d)
	add := func(name, verb string) bool {
		bound := o.methods[name]
		if bound != nil {
			out = append(out, generalHandler{pythonDefinition{bound.module, bound.fn}, o, verb})
		}
		return bound != nil
	}
	for _, verb := range httpVerbs {
		if name := table[verb]; name != "" {
			if !add(name, verb) {
				out = append(out, generalHandler{owner: o, verb: verb})
			}
			continue
		}
		if len(table) > 0 {
			continue
		}
		for _, prefix := range []string{"", "on_", "do_"} {
			add(prefix+strings.ToLower(verb), verb)
			add(prefix+verb, verb)
		}
	}
	if len(out) == 0 && !add("__call__", "") && o.outside {
		out = append(out, generalHandler{owner: o})
	}
	return out
}

// handlersIn reads the handler among the operands beside a path (parse.HandlerRankOf). Of
// several with the same rank the last one counts: what stands before it runs before it.
func (g *generalReader) handlersIn(m *pythonModule, items []*sitter.Node) []generalHandler {
	type operand struct {
		pythonDefinition
		at   *sitter.Node
		rank parse.HandlerRank
	}
	var best, last *operand
	for _, n := range items {
		d, ok := g.handed(m, n, 0)
		if !ok {
			continue
		}
		name := ""
		if p := n.Parent(); p != nil && p.Kind() == "keyword_argument" {
			name = pyText(m, p.ChildByFieldName("name"))
		}
		last = &operand{d, n, parse.HandlerRankOf(name)}
		if best == nil || last.rank <= best.rank {
			best = last
		}
	}
	if best == nil {
		return nil
	}
	out := g.handlers(best.pythonDefinition, verbTable(m, best.at))
	if !slices.ContainsFunc(out, func(h generalHandler) bool { return h.node != nil }) {
		// Item in add('/a', Item, view_func=show) has no method for a request.
		return g.handlers(last.pythonDefinition, verbTable(m, last.at))
	}
	return out
}

// verbTable reads {'get': 'list', 'post': 'create'}: which method answers which request.
func verbTable(m *pythonModule, n *sitter.Node) map[string]string {
	out := map[string]string{}
	pyWalk(n, func(p *sitter.Node) {
		if p.Kind() != "pair" {
			return
		}
		verb, ok := pyLiteral(m, p.ChildByFieldName("key"))
		if name, text := pyLiteral(m, p.ChildByFieldName("value")); ok && text && slices.Contains(httpVerbs, strings.ToUpper(verb)) {
			out[strings.ToUpper(verb)] = name
		}
	})
	return out
}

// handed finds the function or class in an operand: view, module.view, View.as_view(),
// Resource(db), login_required(view).
func (g *generalReader) handed(m *pythonModule, n *sitter.Node, depth int) (pythonDefinition, bool) {
	if d, ok := g.set.definition(m, n); ok {
		return d, true
	}
	if n == nil || n.Kind() != "call" || depth > 2 {
		return pythonDefinition{}, false
	}
	fn := n.ChildByFieldName("function")
	if d, ok := g.set.definition(m, fn); ok && d.node.Kind() == "class_definition" {
		return d, true
	}
	if fn.Kind() == "attribute" {
		if d, ok := g.set.definition(m, fn.ChildByFieldName("object")); ok && d.node.Kind() == "class_definition" {
			return d, true
		}
	}
	if g.set.noRouteCall(m, n) {
		return pythonDefinition{}, false
	}
	for _, a := range pyArgs(n) {
		if d, ok := g.handed(m, a, depth+1); ok {
			return d, true
		}
	}
	return pythonDefinition{}, false
}

// methodOwner returns the class of a method that is handed over by itself.
func (s *pythonSet) methodOwner(d pythonDefinition) *pythonOwner {
	body := d.node.Parent()
	if body != nil && body.Kind() == "decorated_definition" {
		body = body.Parent()
	}
	if body == nil || body.Parent() == nil || body.Parent().Kind() != "class_definition" {
		return nil
	}
	return s.ownerOf(pythonDefinition{d.module, body.Parent()})
}

func (g *generalReader) add(m *pythonModule, at *sitter.Node, paths, verbs []string, handlers []generalHandler) {
	site := fmt.Sprintf("%s:%d", m.file, at.StartByte())
	if len(handlers) == 0 || g.read[site] {
		return
	}
	if len(verbs) == 0 {
		verbs = []string{anyMethod}
	}
	for _, path := range paths {
		for _, h := range handlers {
			methods := verbs
			if h.verb != "" {
				methods = []string{h.verb}
			}
			further := false
			if h.node != nil {
				if methods, further = g.take(h.pythonDefinition, path, methods, g.registrar(m, at, site)); len(methods) == 0 {
					continue
				}
			}
			if !further && len(g.routes)+len(g.unread) >= maxGeneralRoutes {
				g.tooMany(parse.Span(m.file, at))
				return
			}
			g.read["now:"+site] = true
			for _, verb := range methods {
				r := generalRoute(m, at, path, verb, h)
				switch {
				case h.node == nil:
					g.unread = append(g.unread, r)
				case further:
					g.further = append(g.further, r)
				default:
					g.routes = append(g.routes, r)
				}
				g.remember(h.owner, r)
			}
		}
	}
}

func (g *generalReader) tooMany(at analysis.Span) {
	if !g.full {
		g.full = true
		g.set.gaps = append(g.set.gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("more than %d routes are known by their shape; the rest is not read", maxGeneralRoutes), At: at})
	}
}

// take returns the methods that a handler has no entry for on a path yet, and notes them.
// further says that the path had one before. Then only the object that registered the first
// adds a method: cache.delete('/a', show) is no route. A route without a method and one with
// a method are the same: the first one stays.
func (g *generalReader) take(d pythonDefinition, path string, methods []string, by string) (free []string, further bool) {
	key := d.key() + "|" + strings.Trim(path, "/")
	known, further := g.taken[key]
	if further && known.by != by {
		return nil, true
	}
	known.by = by
	for _, method := range methods {
		if len(known.methods) > 0 && (method == anyMethod || slices.Contains(known.methods, anyMethod) || slices.Contains(known.methods, method)) {
			continue
		}
		known.methods, free = append(known.methods, method), append(free, method)
	}
	g.taken[key] = known
	return free, further
}

// registrar names what a registration is called on: app in app.get and in @app.post,
// self.app in the methods of one class. Rows have the same one in one list, and calls
// without an object, Route('/a', show) and kit.Route('/a', show) of a module, when they call
// the same function. When the code does not say what it is, as in kit.App().get, the
// registration has a name of its own (site).
func (g *generalReader) registrar(m *pythonModule, at *sitter.Node, site string) string {
	if at.Kind() == "decorator" {
		at = at.NamedChild(0)
	}
	if at.Kind() == "tuple" {
		if p := at.Parent(); p.Kind() == "list" || p.Kind() == "tuple" || p.Kind() == "set" {
			return fmt.Sprintf("rows %s:%d", m.file, p.StartByte())
		}
		return site
	}
	object, kind := at.ChildByFieldName("function"), "function "
	if object.Kind() == "attribute" {
		of := object.ChildByFieldName("object")
		if imp, ok := m.imports[pyText(m, of)]; !ok || imp.name != "" { // else import kit: a module
			object, kind = of, "object "
		}
	}
	root := object
	for root.Kind() == "attribute" {
		root = root.ChildByFieldName("object")
	}
	if root.Kind() != "identifier" {
		return site
	}
	name, first := pyText(m, object), pyText(m, root)
	for p := at.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "lambda":
			return site
		case "class_definition":
			if first == "self" {
				return fmt.Sprintf("%s%s:%d:%s", kind, m.file, p.StartByte(), name)
			}
		case "function_definition":
			if first != "self" && m.localNamesOf(p).others[first] {
				return fmt.Sprintf("%s%s:%d:%s", kind, m.file, p.StartByte(), name)
			}
		}
	}
	if q := g.set.qualified(m, name); q != "" {
		return kind + q
	}
	target, key := g.set.resolve(m, name, 0)
	if target == nil {
		return site
	}
	return kind + target.file + ":" + key
}

// remember keeps the first route of a class, for the class itself and then for its bases.
func (g *generalReader) remember(o *pythonOwner, r pythonRoute) {
	if o == nil || !o.outside {
		return
	}
	for _, c := range o.classes {
		if _, ok := g.classes[c.key()]; !ok {
			g.classes[c.key()] = r
		}
	}
}

func generalRoute(m *pythonModule, at *sitter.Node, path, verb string, h generalHandler) pythonRoute {
	span := parse.Span(m.file, at)
	r := analysis.Route{ID: fmt.Sprintf("route:%s:%d:%s:%s", m.file, at.StartByte(), verb, path), Method: verb, PathPattern: path, Framework: generalFramework, Registration: span}
	pr := pythonRoute{route: r, decorator: at, site: m,
		gaps: []analysis.Gap{{Kind: "framework_unknown", Detail: "the route is known by its shape only: each parameter of the handler can hold input, and what runs before the handler is not read", At: span}}}
	if h.node == nil {
		pr.gaps = append(pr.gaps, analysis.Gap{Kind: "unresolved_handler", Detail: "the handler of this route is inherited from a package or stands in one; its code is not read", At: span})
		return pr
	}
	return pr.handledBy(h.pythonDefinition, h.owner)
}

// handledBy returns the route with a function of the project as its handler.
func (r pythonRoute) handledBy(d pythonDefinition, o *pythonOwner) pythonRoute {
	handler := analysis.Symbol{Name: functionName(d), Kind: "function", Span: parse.Span(d.module.file, d.node)}
	r.route.ID += ":" + d.key()
	r.route.Handler = handler
	r.route.Steps = []analysis.Step{{Kind: "registration", Symbol: analysis.Symbol{Name: handler.Name, Kind: "function", Span: r.route.Registration}}, {Kind: "handler", Symbol: handler}}
	r.module, r.fn, r.owner, r.gaps = d.module, d.node, o, r.gaps[:1:1]
	if o != nil {
		r.methods = o.methods
	}
	return r
}

func functionName(d pythonDefinition) string {
	return pyText(d.module, d.node.ChildByFieldName("name"))
}

var httpVerbs = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

// methodsOfCall reads the HTTP methods of a registration: from the name of the call
// (x.get, add_post), else from an argument: method='POST', methods=['GET', 'POST'].
func methodsOfCall(m *pythonModule, call *sitter.Node) []string {
	name := pyText(m, call.ChildByFieldName("function"))
	last := strings.ToUpper(name[strings.LastIndexAny(name, "._")+1:])
	if slices.Contains(httpVerbs, last) {
		return []string{last}
	}
	return verbTexts(m, callOperands(call))
}

// verbTexts returns the operands that are the name of an HTTP method, also in a list.
func verbTexts(m *pythonModule, items []*sitter.Node) []string {
	var out []string
	for _, n := range items {
		switch n.Kind() {
		case "string":
			if text, ok := pyLiteral(m, n); ok && slices.Contains(httpVerbs, strings.ToUpper(text)) {
				out = append(out, strings.ToUpper(text))
			}
		case "list", "tuple", "set":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if text, ok := pyLiteral(m, n.NamedChild(i)); ok && slices.Contains(httpVerbs, strings.ToUpper(text)) {
					out = append(out, strings.ToUpper(text))
				}
			}
		}
	}
	return out
}

// languageModules and clientModules take a path and sometimes a function, and register
// nothing: os.path.join('/a', f), session.post('/a', hook).
var (
	languageModules = map[string]bool{"os": true, "io": true, "shutil": true, "pathlib": true, "posixpath": true, "glob": true, "subprocess": true, "re": true, "functools": true, "threading": true, "logging": true, "tempfile": true, "open": true, "print": true}
	clientModules   = map[string]bool{"requests": true, "httpx": true, "urllib": true, "urllib3": true}
)

func (s *pythonSet) noRouteCall(m *pythonModule, call *sitter.Node) bool {
	fn := call.ChildByFieldName("function")
	if p := call.Parent(); fn == nil || p != nil && p.Kind() == "await" {
		return true // await client.get('/a', f)
	}
	name := pyText(m, fn)
	root := strings.Split(name, ".")[0]
	if q := s.qualified(m, name); q != "" {
		root = strings.Split(q, ".")[0]
	} else if d, ok := s.definition(m, fn); ok && d.node.Kind() == "function_definition" && (call.Parent() == nil || call.Parent().Kind() != "decorator") {
		return true // a function of the project: what it does with the path is in its code
	}
	if languageModules[root] || clientModules[root] {
		return true
	}
	if fn.Kind() != "attribute" {
		return false
	}
	return m.clientObjects()[root]
}

// clientObjects are the names that get an object of a client anywhere in the file:
// session = requests.Session().
func (m *pythonModule) clientObjects() map[string]bool {
	if m.clients != nil {
		return m.clients
	}
	m.clients = map[string]bool{}
	var locals []string
	for local, imp := range m.imports {
		if clientModules[strings.Split(imp.module, ".")[0]] {
			locals = append(locals, local)
		}
	}
	if len(locals) == 0 {
		return m.clients
	}
	pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() != "assignment" {
			return
		}
		right := n.ChildByFieldName("right")
		for right != nil && (right.Kind() == "call" || right.Kind() == "attribute") {
			if right.Kind() == "call" {
				right = right.ChildByFieldName("function")
			} else {
				right = right.ChildByFieldName("object")
			}
		}
		if slices.Contains(locals, pyText(m, right)) {
			m.clients[pyText(m, n.ChildByFieldName("left"))] = true
		}
	})
	return m.clients
}
