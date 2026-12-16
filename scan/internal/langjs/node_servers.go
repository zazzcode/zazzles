package langjs

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// How routes of Fastify and Hapi are found, and why it is done this way.
//
// The problem. A route is a call on a server: app.get('/x', handler). To read it we
// have to know that app is a server. Code can hand a server on in endless ways: in an
// object, in a field, out of a function, through require or a callback.
//
// What did not work. The first version followed the server along each way it knew and
// had a list of the ways that add nothing. Two reviews each found more ways, and in
// each the routes vanished from the report without a word. Such a list never ends.
//
// What is done now, in two halves:
//
//  1. Follow the usual ways, to read routes with their prefix and hooks. The search
//     starts at the call that makes a server (nodeFactory) and goes on to the names
//     that mean it (nameServers: variables, imports, results of project functions) and
//     to the functions that get it (registerPlugin, passServer). Names are resolved by
//     the one resolver of package_origin.go, never by their spelling.
//  2. Look from the other end for all other ways (unknownRoutes). A call that looks
//     like a route, on something that is not known, leaves the gap
//     node_route_unresolved. It does not matter how the server came there.
//
// So a way that is missing in half 1 costs the route but is visible. Add a way there
// only because it is common in real code, not because an example shows one more. Do
// not add a list of harmless uses or of packages.
//
// Hooks. A hook that is wrongly credited hides a missing check, so a hook counts only
// when it is on the same name as the route, or on a server above it, and surely runs
// before (runsFirst in guard_order.go). Two results of one build() are two servers
// although one call makes them. A hook under another name is therefore not credited;
// the record says that one can be missing (otherHooks).
//
// The same holds for other Node frameworks in which a route is a call; see
// .zazz/learnings/detection-generalization/finding-routes-of-node-servers.md.
//
// The rules stand in .zazz/specifications/scan/fastify-hapi-plugins.md, the forms in
// docs/scan/analysis/node-inputs.md. Open forms: GitHub issues 264 and 265.

const (
	maxServerDepth = 8
	maxNodeServers = 512
)

// nodeServer is a server under one name: a variable, an import or a parameter.
type nodeServer struct {
	framework string
	m         *sourceModule // the module of the name
	name      string        // empty when the call that makes the server has none
	key       string        // the definition of the name; see nameKey
	origin    string        // the call that makes the server
	anchor    *sitter.Node  // the call that makes the server, or the function that gets it
	anchorIn  *sourceModule
	made      bool         // the name in whose declaration, or without a name where, the server is made
	bound     *sitter.Node // where the name is bound
	binding   []analysis.Evidence

	// parent is the server that this code got, site the call in siteIn. plugin is
	// false for an argument of a plain call.
	parent *nodeServer
	siteIn *sourceModule
	site   *sitter.Node
	plugin bool
	// apart says that the hooks of this plugin do not reach the server that registers
	// it: Fastify keeps them in the plugin, unless a package function such as
	// fastify-plugin wraps it.
	apart bool

	prefix     string
	openPrefix bool // a prefix that is not read
	depth      int

	controls []serverControl
	children []*nodeServer
	reached  bool // a route, a plugin or a function with this server was found
}

// serverControl is code that can change what runs before the routes of a server.
type serverControl struct {
	m  *sourceModule
	at *sitter.Node
}

// serverUse is one route registration on a server.
type serverUse struct {
	call   *sitter.Node
	server *nodeServer
}

type nodeServers struct {
	origins map[string][]*nodeServer // the names of each server
	uses    map[string][]serverUse   // by file, in the order they were found
	gaps    map[string][]analysis.Gap
	all     []*nodeServer
	entered int
	ids     map[string]bool                    // of the routes
	read    map[*sourceModule]map[uintptr]bool // the calls on a known server
	stray   *serverControl                     // a hook on something that is not known
}

// nodeFactory reads a call that makes a server.
func nodeFactory(m *sourceModule, v *sitter.Node) (string, []analysis.Evidence) {
	if v == nil || v.Kind() != "call_expression" && v.Kind() != "new_expression" {
		return "", nil
	}
	fn := v.ChildByFieldName("function")
	if v.Kind() == "new_expression" {
		fn = v.ChildByFieldName("constructor")
	}
	if fn == nil {
		return "", nil
	}
	var imp importBinding
	method := ""
	if fn.Kind() == "identifier" {
		imp = m.imports[fn.Utf8Text(m.src)]
		if !contractBindingStable(m, fn.Utf8Text(m.src)) {
			return "", nil
		}
	} else if fn.Kind() == "member_expression" {
		obj, p := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj == nil || p == nil || obj.Kind() != "identifier" || !contractBindingStable(m, obj.Utf8Text(m.src)) {
			return "", nil
		}
		imp = m.imports[obj.Utf8Text(m.src)]
		method = p.Utf8Text(m.src)
	} else if fn.Kind() == "call_expression" {
		if path, member, ok := requireBinding(m, fn); ok && member == "*" {
			imp = importBinding{module: path, name: "*", declaration: fn}
		}
	}
	framework := ""
	if imp.module == "fastify" && (method == "" || method == "fastify") && (imp.name == "default" || imp.name == "*" || imp.name == "fastify") {
		framework = "fastify"
	}
	made := "server"
	if v.Kind() == "new_expression" {
		made, framework = "Server", "" // new Hapi.Server()
	}
	if (imp.module == "@hapi/hapi" || imp.module == "hapi") && ((method == made && (imp.name == "default" || imp.name == "*")) || (method == "" && imp.name == made)) {
		framework = "hapi"
	}
	if framework == "" || imp.declaration == nil {
		return "", nil
	}
	return framework, []analysis.Evidence{m.evidence("framework_binding", imp.declaration), m.evidence("framework_instance", v)}
}

// serverOrigin finds the call that makes the server which an expression is, or a
// member of it: through names, imports, and project functions that return it. key is
// empty for anything else.
func (s *moduleSet) serverOrigin(m *sourceModule, n *sitter.Node, fields []string, depth int) (key string, in *sourceModule, anchor *sitter.Node) {
	refs := distinct(s.resolveRefs(m, n, fields, 0))
	if len(refs) != 1 || len(refs[0].fields) > 0 || depth > maxServerDepth {
		return "", nil, nil
	}
	m, n = refs[0].m, serverObject(refs[0].m.src, refs[0].n)
	if n == nil {
		return "", nil, nil
	}
	if framework, _ := nodeFactory(m, n); framework != "" {
		return fmt.Sprintf("%s:%d", m.file, n.StartByte()), m, n
	}
	if n.Kind() != "call_expression" {
		if sameNode(n, refs[0].n) {
			return "", nil, nil
		}
		return s.serverOrigin(m, n, nil, depth+1)
	}
	functions := distinct(s.functionsOf(m, n.ChildByFieldName("function")))
	if len(functions) != 1 {
		return "", nil, nil
	}
	for _, value := range returnedValues(functions[0].n) {
		if value.Kind() == "null" || value.Kind() == "undefined" {
			continue
		}
		k, kin, kanchor := s.serverOrigin(functions[0].m, value, nil, depth+1)
		if k == "" || key != "" && k != key {
			return "", nil, nil
		}
		key, in, anchor = k, kin, kanchor
	}
	return key, in, anchor
}

// nameKey names the one definition that an identifier means. It is empty for a name
// with several.
func (s *moduleSet) nameKey(m *sourceModule, id *sitter.Node) string {
	defs := s.nameDefs(m, id)
	if len(defs) != 1 {
		return ""
	}
	switch d := defs[0]; {
	case d.param != nil && len(d.ref.fields) == 0:
		return parameterKey(m, d.param, d.index)
	case d.param != nil || d.at == nil:
		return ""
	default:
		return fmt.Sprintf("%s:%s:%d", m.file, id.Utf8Text(m.src), d.at.StartByte())
	}
}

func parameterKey(m *sourceModule, fn *sitter.Node, index int) string {
	return fmt.Sprintf("%s:%d:%d", m.file, fn.StartByte(), index)
}

// findNodeServers follows each server from the call that makes it.
func (s *moduleSet) findNodeServers(selected []string) *nodeServers {
	found := &nodeServers{uses: map[string][]serverUse{}, gaps: map[string][]analysis.Gap{}, ids: map[string]bool{}, read: map[*sourceModule]map[uintptr]bool{}}
	var files []*sourceModule
	framework := false
	for _, file := range selected {
		if m, err := s.load(file); err == nil && !m.tree.RootNode().HasError() {
			files = append(files, m)
			framework = framework || importsNodeFramework(m)
		}
	}
	if !framework {
		return found
	}
	made := map[string]*nodeServer{} // by origin
	for _, m := range files {
		if !importsNodeFramework(m) {
			continue
		}
		walkNodes(m.tree.RootNode(), func(call *sitter.Node) {
			framework, binding := nodeFactory(m, call)
			if framework == "" {
				return
			}
			server := &nodeServer{framework: framework, m: m, origin: fmt.Sprintf("%s:%d", m.file, call.StartByte()), anchor: call, anchorIn: m, made: true, bound: call, binding: binding}
			made[server.origin] = server
			found.all = append(found.all, server)
		})
	}
	if len(made) > 0 {
		for _, m := range files {
			s.nameServers(found, made, m)
		}
	}
	found.origins = map[string][]*nodeServer{}
	for _, server := range found.all {
		found.origins[server.origin] = append(found.origins[server.origin], server)
	}
	for i := 0; i < len(found.all); i++ {
		s.serverUses(found, found.all[i])
	}
	reached := map[string]bool{}
	for _, server := range found.all {
		reached[server.origin] = reached[server.origin] || server.reached
	}
	for _, server := range found.all {
		if server.made && !reached[server.origin] {
			found.gap(server.m, server.anchor, "no route of this server is read")
		}
	}
	for _, m := range files {
		s.unknownRoutes(found, m)
	}
	return found
}

func importsNodeFramework(m *sourceModule) bool {
	for _, quote := range []string{"'", "\"", "`"} {
		for _, name := range []string{"fastify", "@fastify/", "hapi", "@hapi/"} {
			if strings.Contains(string(m.src), quote+name) {
				return true
			}
		}
	}
	return false
}

// frameworkPackage reports a package that can return a server: the framework itself,
// and helpers such as fastify-cli/helper.
func frameworkPackage(path string) bool {
	return strings.HasPrefix(path, "fastify") || path == "hapi" || path == "@hapi/hapi"
}

// nameServers finds the variables and imports of a module that are a server.
func (s *moduleSet) nameServers(found *nodeServers, made map[string]*nodeServer, m *sourceModule) {
	add := func(name string, bound, value *sitter.Node, fields []string) {
		if base := serverObject(m.src, value); len(fields) == 0 && base != nil && base.Kind() == "identifier" {
			return // const api = app: read with the uses of app
		}
		key, in, anchor := s.serverOrigin(m, value, fields, 0)
		first := made[key]
		if first == nil {
			return
		}
		server := &nodeServer{framework: first.framework, m: m, name: name, origin: key, anchor: anchor, anchorIn: in, bound: bound, binding: first.binding}
		server.key = fmt.Sprintf("%s:%s:%d", m.file, name, bound.StartByte())
		if in == m && encloses(bound, anchor) && first.name == "" && first.key == "" {
			first.name, first.key, first.bound = name, server.key, bound // const app = Fastify()
			return
		}
		found.all = append(found.all, server)
	}
	names := make([]string, 0, len(m.imports))
	for name, imp := range m.imports {
		if strings.HasPrefix(imp.module, ".") || len(s.aliasBases(m.file, imp.module)) > 0 {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		imp := m.imports[name]
		if refs := s.importRefs(m, imp.module, imp.name, nil); imp.declaration != nil && imp.declaration.Kind() != "variable_declarator" && len(refs) == 1 {
			key, in, anchor := s.serverOrigin(refs[0].m, refs[0].n, refs[0].fields, 0)
			if first := made[key]; first != nil {
				found.all = append(found.all, &nodeServer{framework: first.framework, m: m, name: name, origin: key, anchor: anchor, anchorIn: in, bound: imp.declaration, binding: first.binding,
					key: fmt.Sprintf("%s:%s:%d", m.file, name, imp.declaration.StartByte())})
			}
		}
	}
	walkNodes(m.tree.RootNode(), func(d *sitter.Node) {
		if d.Kind() != "variable_declarator" {
			return
		}
		pattern, value := d.ChildByFieldName("name"), unwrapTS(d.ChildByFieldName("value"))
		if value == nil || pattern == nil {
			return
		}
		switch value.Kind() {
		case "await_expression", "call_expression", "new_expression", "identifier", "member_expression":
		default:
			return
		}
		if pattern.Kind() == "identifier" {
			add(pattern.Utf8Text(m.src), d, value, nil)
			return
		}
		walkNodes(pattern, func(id *sitter.Node) { // const { app } = require('./server')
			if id.Kind() != "identifier" && id.Kind() != "shorthand_property_identifier_pattern" {
				return
			}
			if fields, ok := patternPath(pattern, id.Utf8Text(m.src), m.src); ok && len(fields) > 0 {
				add(id.Utf8Text(m.src), d, value, fields)
			}
		})
	})
}

// chainable are the methods of a Fastify server that return the server.
func chainable(method string) bool {
	switch method {
	case "register", "route", "addHook", "withTypeProvider", "decorate", "decorateRequest", "decorateReply", "addSchema", "after", "all":
		return true
	}
	return httpMethod(method) != ""
}

// changesHooks are the methods after which other code can run before a handler.
func changesHooks(method string) bool {
	switch method {
	case "addHook", "ext", "plugin", "setValidatorCompiler", "setSchemaController", "addContentTypeParser", "decorateRequest":
		return true
	}
	return false
}

// serverObject returns what stands in front of the calls of a chain:
// app in app.get('/x', h).get('/y', h).
func serverObject(src []byte, n *sitter.Node) *sitter.Node {
	for {
		n = unwrapTS(n)
		fn, name := memberCall(n)
		if name == nil || !chainable(name.Utf8Text(src)) {
			return n
		}
		n = fn.ChildByFieldName("object")
	}
}

// serverUses reads each place where code uses the name of a server.
func (s *moduleSet) serverUses(found *nodeServers, server *nodeServer) {
	m := server.m
	if server.name == "" && server.parent == nil {
		s.serverCalls(found, server, server.anchor)
		return
	}
	scope := enclosingFunction(server.bound)
	if server.parent != nil {
		scope = server.anchor
	}
	if server.made {
		s.serverCalls(found, server, server.anchor) // const app = Fastify().register(a)
	}
	for _, id := range m.identifiers(server.name) {
		if (scope == nil || encloses(scope, id)) && s.nameKey(m, id) == server.key && !encloses(server.boundName(), id) {
			s.serverCalls(found, server, id)
		}
	}
}

// boundName is the place of the name in its declaration.
func (n *nodeServer) boundName() *sitter.Node {
	if name := n.bound.ChildByFieldName("name"); n.parent == nil && name != nil {
		return name
	}
	if n.parent != nil {
		if params := n.anchor.ChildByFieldName("parameters"); params != nil {
			return params
		}
		return n.anchor.ChildByFieldName("parameter")
	}
	return n.bound
}

// serverCalls reads one use of a server: the calls on it, also one behind the other,
// and a call that gets it as an argument.
func (s *moduleSet) serverCalls(found *nodeServers, server *nodeServer, at *sitter.Node) {
	m, src := server.m, server.m.src
	control := func(n *sitter.Node) { server.controls = append(server.controls, serverControl{m, n}) }
	for {
		for p := at.Parent(); p != nil; at, p = p, p.Parent() {
			switch p.Kind() {
			case "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression", "await_expression":
				continue
			}
			break
		}
		p := at.Parent()
		if p == nil {
			return
		}
		if p.Kind() != "member_expression" || !sameNode(p.ChildByFieldName("object"), at) {
			break
		}
		method, call := textNode(p.ChildByFieldName("property"), src), p.Parent()
		if call == nil || call.Kind() != "call_expression" || !sameNode(call.ChildByFieldName("function"), p) {
			if chainable(method) || changesHooks(method) {
				// LIST.forEach(app.route), app.get = other
				server.reached = true
				control(p)
				found.gap(m, p, "a method of the server is used without a call; routes that are added there are missing")
			}
			return
		}
		if found.read[m] == nil {
			found.read[m] = map[uintptr]bool{}
		}
		found.read[m][call.Id()] = true
		switch {
		case changesHooks(method):
			control(call)
		case method == "register":
			server.reached = true
			if !s.registerPlugin(found, server, m, call) {
				control(call)
			}
		case method == "all" && server.framework == "fastify":
			server.reached = true
			found.gap(m, call, "a route for all methods is not read")
		case method == "route", server.framework == "fastify" && httpMethod(method) != "":
			server.reached = true
			found.uses[m.file] = append(found.uses[m.file], serverUse{call, server})
		}
		if server.framework != "fastify" || !chainable(method) {
			return
		}
		at = call
	}
	// Another name in the same code: const api = app, const typed = app.withTypeProvider().
	if d := at.Parent(); d.Kind() == "variable_declarator" && !sameNode(d, server.bound) && d.ChildByFieldName("name").Kind() == "identifier" {
		name := textNode(d.ChildByFieldName("name"), src)
		key := fmt.Sprintf("%s:%s:%d", m.file, name, d.StartByte())
		for _, id := range m.identifiers(name) {
			if !encloses(d, id) && s.nameKey(m, id) == key {
				s.serverCalls(found, server, id)
			}
		}
		return
	}
	// The server in the arguments of a call, perhaps inside an object.
	direct := at
	for p := at.Parent(); p != nil; at, p = p, p.Parent() {
		switch p.Kind() {
		case "object", "array", "pair", "spread_element", "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression":
			continue
		case "arguments":
			s.passServer(found, server, m, p.Parent(), slices.IndexFunc(namedArgs(p), func(a *sitter.Node) bool { return sameNode(a, direct) }))
		}
		return
	}
}

// passServer follows a server that a project function gets as an argument. Code that
// is not read can add routes and hooks. index is negative when the server stands in
// an object: in a project function unknownRoutes sees what that adds.
func (s *moduleSet) passServer(found *nodeServers, server *nodeServer, m *sourceModule, call *sitter.Node, index int) {
	callee := call.ChildByFieldName("function")
	if callee == nil {
		callee = call.ChildByFieldName("constructor")
	}
	if found.read[m][call.Id()] || callee == nil || strings.HasPrefix(textNode(callee, m.src), "console.") {
		return
	}
	server.reached = true
	functions := distinct(s.functionsOf(m, callee))
	if index >= 0 && call.Kind() == "call_expression" && len(functions) == 1 && !callHasSpread(call) {
		f := functions[0]
		if s.enterServer(found, server, &nodeServer{m: f.m, anchor: f.n, bound: f.n, siteIn: m, site: call}, index) {
			return
		}
	} else {
		found.gap(m, call, "the server is passed on here; routes that are added there are missing")
	}
	server.controls = append(server.controls, serverControl{m, call})
}

// unknownRoutes leaves a gap for each call that looks like a route of Fastify or Hapi
// on something that is not known: x.get('/path', handler), x.route({ url, handler }).
// It is the net below all ways to hand a server on that are not followed; see the
// top of this file. What a package makes is no server: axios.get('/x', done).
func (s *moduleSet) unknownRoutes(found *nodeServers, m *sourceModule) {
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn := unwrapTS(call.ChildByFieldName("function"))
		if found.read[m][call.Id()] || fn == nil || fn.Kind() != "member_expression" && fn.Kind() != "subscript_expression" {
			return
		}
		args := namedArgs(call.ChildByFieldName("arguments"))
		method := textNode(fn.ChildByFieldName("property"), m.src)
		hook := method == "addHook" || method == "ext"
		if !hook && !s.looksLikeRoute(m, method, args) || hook && len(args) == 0 || s.knownOther(m, fn.ChildByFieldName("object")) {
			return
		}
		if hook {
			if found.stray == nil {
				found.stray = &serverControl{m, call}
			}
			return
		}
		found.gap(m, call, "this looks like a route, but the server is not known here")
	})
}

func (s *moduleSet) looksLikeRoute(m *sourceModule, method string, args []*sitter.Node) bool {
	if method == "route" && len(args) == 1 && args[0].Kind() == "object" {
		return property(args[0], "handler", m.src) != nil && (property(args[0], "url", m.src) != nil || property(args[0], "path", m.src) != nil)
	}
	if len(args) < 2 || method != "" && method != "all" && httpMethod(method) == "" {
		return false
	}
	path, ok := stringLiteral(args[0], m.src)
	if !ok || !strings.HasPrefix(path, "/") {
		return false
	}
	last := unwrapTS(args[len(args)-1])
	return isFunction(last) || last.Kind() == "member_expression" || last.Kind() == "identifier" && objectOf(m, last) == nil || last.Kind() == "object" && property(last, "handler", m.src) != nil
}

// knownOther reports an object that the code shows to be no server of Fastify or Hapi:
// one that a package makes, an object or class of the project, or an application or
// router of Express. Anything that is not sure is no known other.
func (s *moduleSet) knownOther(m *sourceModule, n *sitter.Node) bool {
	if n = unwrapTS(n); n == nil {
		return false
	}
	if n.Kind() == "identifier" && len(receiverPlaces(m, n, n.Utf8Text(m.src))) > 0 {
		return true
	}
	if s.packageValue(m, n, 0) {
		return true
	}
	refs := distinct(s.resolveRefs(m, n, nil, 0))
	for _, r := range refs {
		switch v := unwrapTS(r.n); {
		case len(r.fields) > 0:
			return false
		case v.Kind() == "object", v.Kind() == "array", v.Kind() == "string", v.Kind() == "class", v.Kind() == "class_declaration":
		case v.Kind() == "new_expression" && len(s.resolveRefs(r.m, v.ChildByFieldName("constructor"), nil, 0)) > 0: // a class of the project
		case s.packageValue(r.m, v, 0):
		default:
			return false
		}
	}
	return len(refs) > 0
}

// packageValue reports an import of a package, or what calls on one return:
// axios, axios.create(), new Router().
func (s *moduleSet) packageValue(m *sourceModule, n *sitter.Node, depth int) bool {
	other := func(path string) bool {
		return !strings.HasPrefix(path, ".") && len(s.aliasBases(m.file, path)) == 0 && !frameworkPackage(path)
	}
	for ; n != nil && depth < maxServerDepth; depth++ {
		switch n = unwrapTS(n); n.Kind() {
		case "await_expression":
			n = n.NamedChild(0)
		case "member_expression":
			n = n.ChildByFieldName("object")
		case "call_expression":
			if path, ok := moduleLoad(m, n); ok {
				return other(path)
			}
			n = n.ChildByFieldName("function")
		case "new_expression":
			n = n.ChildByFieldName("constructor")
		case "identifier":
			defs := s.nameDefs(m, n)
			if len(defs) != 1 || defs[0].param != nil {
				return false
			}
			if defs[0].imp != nil {
				return other(defs[0].imp.module)
			}
			n = defs[0].ref.n
		default:
			return false
		}
	}
	return false
}

func (f *nodeServers) gap(m *sourceModule, call *sitter.Node, detail string) {
	gap := analysis.Gap{Kind: "node_route_unresolved", Detail: detail, At: parse.Span(m.file, call)}
	if !slices.Contains(f.gaps[m.file], gap) {
		f.gaps[m.file] = append(f.gaps[m.file], gap)
	}
}

// distinct drops the functions that were found twice, as with
// module.exports = f; module.exports.default = f.
func distinct(refs []originRef) []originRef {
	var out []originRef
	for _, r := range refs {
		if !slices.ContainsFunc(out, func(o originRef) bool { return o.m == r.m && sameNode(o.n, r.n) }) {
			out = append(out, r)
		}
	}
	return out
}

// registerPlugin follows register(plugin, options), of Hapi also
// register({ plugin, options, routes }) and a list of plugins. It reports whether all of
// them are read.
func (s *moduleSet) registerPlugin(found *nodeServers, server *nodeServer, m *sourceModule, call *sitter.Node) bool {
	args := namedArgs(call.ChildByFieldName("arguments"))
	if len(args) == 0 {
		return false
	}
	var options *sitter.Node
	if len(args) > 1 {
		options = args[1]
	}
	plugins := []*sitter.Node{args[0]}
	if server.framework == "hapi" && args[0].Kind() == "array" {
		plugins = namedArgs(args[0])
	}
	read := true
	for _, plugin := range plugins {
		next := nodeServer{siteIn: m, site: call, plugin: true}
		next.prefix, next.openPrefix = s.pluginPrefix(m, options, server.framework)
		if o := objectOf(m, plugin); server.framework == "hapi" && o != nil && property(o, "plugin", m.src) != nil {
			if property(o, "routes", m.src) != nil {
				next.prefix, next.openPrefix = s.pluginPrefix(m, o, server.framework)
			}
			plugin = property(o, "plugin", m.src)
		}
		functions, wrap := s.pluginFunctions(m, plugin, 0)
		functions = distinct(functions)
		if slices.ContainsFunc(functions, func(f originRef) bool { return strings.Contains(string(f.m.src), "skip-override") }) {
			wrap = wrapOther // perhaps the symbol of fastify-plugin, set by hand
			next.openPrefix = next.openPrefix || next.prefix != ""
			next.prefix = ""
		}
		if len(functions) == 0 || wrap == wrapOther {
			found.gap(m, call, "the plugin is not read; routes that it adds are missing")
		}
		// With two functions, or behind a function that is not known, the hooks are not sure.
		read = read && len(functions) == 1 && wrap != wrapOther
		for _, f := range functions {
			n := next
			n.m, n.anchor, n.bound = f.m, f.n, f.n
			if server.framework == "fastify" {
				// fastify-plugin sets a symbol. Such a plugin gets no prefix.
				if n.apart = wrap == wrapNone; wrap == wrapShared {
					n.prefix, n.openPrefix = "", false
				}
			}
			read = s.enterServer(found, server, &n, 0) && read
		}
	}
	return read
}

// pluginWrap is the call around a plugin function.
type pluginWrap int

const (
	wrapNone   pluginWrap = iota
	wrapShared            // fastify-plugin: the hooks are those of the server outside
	wrapOther             // a function whose effect is not known
)

func pluginWrapOf(m *sourceModule, call *sitter.Node) pluginWrap {
	fn, args := unwrapTS(call.ChildByFieldName("function")), namedArgs(call.ChildByFieldName("arguments"))
	module := ""
	if fn != nil && fn.Kind() == "identifier" && contractBindingStable(m, fn.Utf8Text(m.src)) && !shadowed(call, fn.Utf8Text(m.src), m.src) {
		module = m.imports[fn.Utf8Text(m.src)].module
	} else if fn != nil && fn.Kind() == "call_expression" {
		module, _ = moduleLoad(m, fn)
	}
	if module != "fastify-plugin" {
		return wrapOther
	}
	for _, option := range args[1:] {
		if strings.Contains(option.Utf8Text(m.src), "encapsulate") || strings.Contains(option.Utf8Text(m.src), "...") || option.Kind() != "object" && option.Kind() != "string" {
			return wrapOther
		}
	}
	return wrapShared
}

// pluginFunctions lists the project functions that a plugin expression names. In a
// call with a project function as its first argument, such as fp(routes), it is
// that function.
func (s *moduleSet) pluginFunctions(m *sourceModule, n *sitter.Node, depth int) (out []originRef, wrap pluginWrap) {
	if depth > 4 {
		return nil, wrapNone
	}
	add := func(more []originRef, w pluginWrap) {
		if len(more) > 0 {
			out, wrap = append(out, more...), max(wrap, w)
		}
	}
	for _, fields := range [][]string{nil, {"default"}, {"plugin"}, {"register"}} {
		for _, r := range s.resolveRefs(m, n, fields, 0) {
			switch {
			case isFunction(r.n) || r.n.Kind() == "function_declaration" || r.n.Kind() == "method_definition":
				add([]originRef{r}, wrapNone)
			case r.n.Kind() == "object":
				add(s.pluginMembers(r, depth+1))
			case r.n.Kind() == "call_expression":
				if args := namedArgs(r.n.ChildByFieldName("arguments")); len(args) > 0 {
					more, inner := s.pluginFunctions(r.m, args[0], depth+1)
					add(more, max(inner, pluginWrapOf(r.m, r.n)))
				}
			}
		}
		if len(out) > 0 {
			return out, wrap
		}
	}
	return nil, wrapNone
}

func (s *moduleSet) pluginMembers(object originRef, depth int) (out []originRef, wrap pluginWrap) {
	for _, member := range []string{"register", "plugin"} {
		for _, r := range s.resolveRefs(object.m, object.n, []string{member}, 0) {
			if r.n.Id() == object.n.Id() {
				continue
			}
			if r.n.Kind() == "method_definition" {
				return []originRef{r}, wrapNone
			}
			if out, wrap = s.pluginFunctions(r.m, r.n, depth+1); len(out) > 0 {
				return out, wrap
			}
		}
	}
	return nil, wrapNone
}

// pluginPrefix reads the path prefix of a register call.
func (s *moduleSet) pluginPrefix(m *sourceModule, options *sitter.Node, framework string) (prefix string, open bool) {
	if options == nil {
		return "", false
	}
	if id := unwrapTS(options); id.Kind() == "identifier" {
		if local, _ := s.localFunction(m, id); local {
			return "", true // the options that the plugin itself got
		}
	}
	o := objectOf(m, options)
	if o == nil {
		return "", true
	}
	props, ok := jsOptions(m, o)
	if framework == "hapi" {
		routes := props["routes"]
		if routes == nil {
			return "", !ok
		}
		if o = objectOf(m, routes); o == nil {
			return "", true
		}
		props, ok = jsOptions(m, o)
	}
	v := props["prefix"]
	if v == nil {
		return "", !ok
	}
	prefix, literal := stringLiteral(v, m.src)
	if !literal || prefix != "" && !strings.HasPrefix(prefix, "/") {
		return "", true
	}
	return prefix, false
}

// enterServer adds the server under the name of a parameter. It reports whether the
// function is read.
func (s *moduleSet) enterServer(found *nodeServers, parent, next *nodeServer, index int) bool {
	params := parameterPatterns(next.anchor)
	if index >= len(params) {
		return true // the function does not take the server
	}
	if params[index] == nil || params[index].Kind() != "identifier" {
		found.gap(next.siteIn, next.site, "the function takes the server apart; its routes are not read")
		return false
	}
	next.framework, next.parent, next.depth, next.origin = parent.framework, parent, parent.depth+1, parent.origin
	next.name = params[index].Utf8Text(next.m.src)
	next.key = parameterKey(next.m, next.anchor, index)
	for p := parent; p != nil; p = p.parent {
		if p.key == next.key {
			return true // a plugin that registers itself
		}
	}
	if next.depth > maxServerDepth || found.entered >= maxNodeServers {
		found.gap(next.siteIn, next.site, "limit of nested plugins reached")
		return false
	}
	next.prefix = parent.prefix + strings.TrimRight(next.prefix, "/")
	next.openPrefix = next.openPrefix || parent.openPrefix
	next.binding = append(append([]analysis.Evidence{}, parent.binding...), next.siteIn.evidence("plugin_registration", next.site))
	if slices.ContainsFunc(parent.children, func(o *nodeServer) bool {
		return sameNode(o.site, next.site) && o.siteIn == next.siteIn && o.key == next.key && o.prefix == next.prefix
	}) {
		return true // one call with the same plugin twice
	}
	found.entered++
	found.all = append(found.all, next)
	parent.children = append(parent.children, next)
	return true
}

// path joins the prefix of the plugins to the path of a route.
func (n *nodeServer) path(raw string) string {
	if n.prefix == "" {
		return raw
	}
	if raw == "/" || raw == "" {
		return n.prefix
	}
	return n.prefix + "/" + strings.TrimLeft(raw, "/")
}

// framing shows where the server comes from.
func (n *nodeServer) framing() []analysis.Evidence {
	if n.parent != nil {
		return append(n.parent.framing(), n.siteIn.evidence("plugin_registration", n.site))
	}
	made := n.anchor
	if p := made.Parent(); p != nil && p.Kind() == "await_expression" {
		made = p
	}
	return []analysis.Evidence{n.anchorIn.evidence("framework_binding", made)}
}

// id tells the routes of two registrations of one plugin, and of two servers with one
// name, apart. It is empty for a server that is made at the top level of a module.
func (n *nodeServer) id() string {
	id := ""
	for p := n; p != nil; p = p.parent {
		switch {
		case p.site != nil:
			id = fmt.Sprintf(":%s:%d:%d", p.siteIn.file, p.site.StartByte(), p.anchor.StartByte()) + id
		case enclosingFunction(p.bound) != nil || !p.made:
			id = fmt.Sprintf(":%d", p.bound.StartByte()) + id
		}
	}
	return id
}

// otherHooks returns a hook that the same server gets under another name, or one on
// something that is not known. Which routes it covers is not read.
func (f *nodeServers) otherHooks(n *nodeServer) *serverControl {
	for n.parent != nil {
		n = n.parent
	}
	var first func(*nodeServer) *serverControl
	first = func(o *nodeServer) *serverControl {
		if len(o.controls) > 0 {
			return &o.controls[0]
		}
		for _, child := range o.children {
			if c := first(child); !child.apart && c != nil {
				return c
			}
		}
		return nil
	}
	for _, o := range f.origins[n.origin] {
		if o != n {
			if c := first(o); c != nil {
				return c
			}
		}
	}
	return f.stray
}

func runsBeside(anchor, call *sitter.Node) bool {
	for p := call.Parent(); p != nil; p = p.Parent() {
		if encloses(p, anchor) {
			return true
		}
		if scopeFunction(p) {
			return false
		}
		switch p.Kind() {
		case "if_statement", "for_statement", "for_in_statement", "while_statement", "do_statement", "switch_statement", "try_statement":
			return false
		}
	}
	return true
}

// remainingNodeEntries adds the routes of plugins in files that are not selected.
func (s *moduleSet) remainingNodeEntries(out *analysis.AnalysisReport, selected []string) {
	done := map[string]bool{}
	for _, file := range selected {
		done[file] = true
	}
	var files []string
	for file := range s.servers.uses {
		if !done[file] {
			files = append(files, file)
		}
	}
	for file := range s.servers.gaps {
		if !done[file] && s.servers.uses[file] == nil {
			files = append(files, file)
		}
	}
	sort.Strings(files)
	for _, file := range files {
		s.nodeFrameworkEntries(out, s.modules[file])
	}
}
