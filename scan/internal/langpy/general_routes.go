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
	g := &generalReader{set: s, taken: map[string]bool{}, read: map[string]bool{}, registers: map[string]bool{}, classes: map[string]pythonRoute{}}
	for _, r := range known {
		g.taken[pythonDefinition{r.module, r.fn}.key()+"|"+strings.Trim(r.route.PathPattern, "/")] = true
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
	// A note that said "this registration is not read" is no longer true.
	out.Gaps = slices.DeleteFunc(out.Gaps, func(gap analysis.Gap) bool {
		return (gap.Kind == "python_registration_unresolved" || gap.Kind == "dynamic_path") && g.read["now:"+fmt.Sprintf("%s:%d", gap.At.File, gap.At.StartByte)]
	})
	return g
}

type generalReader struct {
	set    *pythonSet
	routes []pythonRoute
	// unread are the routes whose handler is inherited from a package or stands in one.
	unread []pythonRoute
	// classes gives the route of a class that answers requests. A package calls its other
	// methods too, so a dangerous call in one of them belongs to this route.
	classes   map[string]pythonRoute
	taken     map[string]bool // handler and path that have an entry
	read      map[string]bool // registrations that have been read
	registers map[string]bool // what is called by a registration that has been read
	later     []unreadCall
	mounts    []pathMount
	mountsSet bool
	full      bool // the limit of routes is reached, and the report says so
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

// handlersIn reads the handler among the operands beside a path (parse.ChooseHandler). Of
// several operands without a name the last one counts: what stands before it runs before it.
func (g *generalReader) handlersIn(m *pythonModule, items []*sitter.Node) []generalHandler {
	parts, found := make([]parse.HandlerPart, len(items)), make([]pythonDefinition, len(items))
	var data []int // schema=Item: no function, when another name has one
	answers := false
	for i, n := range items {
		if p := n.Parent(); p != nil && p.Kind() == "keyword_argument" {
			parts[i].Name = pyText(m, p.ChildByFieldName("name"))
		}
		d, ok := g.handed(m, n, 0)
		if !ok {
			parts[i].Unread = g.set.canBeCallable(m, n)
			continue
		}
		parts[i].Function, found[i] = d.key(), d
		if name := parts[i].Name; name == "" || name == parse.HandlerName {
			continue
		}
		if g.answers(m, n, d) {
			answers = true
		} else {
			data = append(data, i)
		}
	}
	if answers {
		for _, i := range data {
			parts[i].Function = ""
		}
	}
	i := parse.ChooseHandler(parts, true)
	if i < 0 {
		return nil
	}
	return g.handlers(found[i], verbTable(m, items[i]))
}

// answers reports a function, a class with a method for a request, and what a call makes of
// a class (Edit.as_view()). A class without such a method and an object of it, Item and
// Item(), hold data.
func (g *generalReader) answers(m *pythonModule, n *sitter.Node, d pythonDefinition) bool {
	if n.Kind() == "call" {
		if made, ok := g.set.definition(m, n.ChildByFieldName("function")); !ok || made.key() != d.key() {
			return true
		}
	}
	return slices.ContainsFunc(g.handlers(d, nil), func(h generalHandler) bool { return h.node != nil })
}

// writtenValues are the kinds of expressions whose value is no function.
var writtenValues = map[string]bool{"string": true, "concatenated_string": true, "integer": true, "float": true, "true": true, "false": true, "none": true,
	"list": true, "tuple": true, "set": true, "dictionary": true, "list_comprehension": true, "set_comprehension": true, "dictionary_comprehension": true,
	"generator_expression": true, "binary_operator": true, "unary_operator": true, "not_operator": true, "comparison_operator": true, "comment": true, "dictionary_splat": true}

// canBeCallable reports an operand that no definition is found for and that can still be a
// function: everything but a written value, a fixed text, and a name that the module binds
// to a written value.
func (s *pythonSet) canBeCallable(m *pythonModule, n *sitter.Node) bool {
	if writtenValues[n.Kind()] {
		return false
	}
	if _, ok := s.textOf(m, n); ok {
		return false
	}
	if n.Kind() != "identifier" && n.Kind() != "attribute" {
		return true
	}
	name := pyText(m, n)
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "function_definition" && m.localNamesOf(p).others[strings.Split(name, ".")[0]] {
			return true
		}
	}
	target, key := s.resolve(m, name, 0)
	return target == nil || target.vars[key] == nil || !writtenValues[target.vars[key].Kind()]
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
	if n != nil && n.Kind() == "parenthesized_expression" {
		n = n.NamedChild(0)
	}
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
			if h.node != nil {
				key := h.key() + "|" + strings.Trim(path, "/")
				if g.taken[key] {
					continue
				}
				g.taken[key] = true
			}
			if len(g.routes)+len(g.unread) >= 3333 {
				if !g.full {
					g.full = true
					g.set.gaps = append(g.set.gaps, analysis.Gap{Kind: "work_limit", Detail: "more than 3333 routes are known by their shape; the rest is not read", At: parse.Span(m.file, at)})
				}
				return
			}
			g.read["now:"+site] = true
			for _, verb := range methods {
				r := generalRoute(m, at, path, verb, h)
				if h.node == nil {
					g.unread = append(g.unread, r)
				} else {
					g.routes = append(g.routes, r)
				}
				g.remember(h.owner, r)
			}
		}
	}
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
