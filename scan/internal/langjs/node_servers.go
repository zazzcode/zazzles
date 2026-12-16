package langjs

import (
	"fmt"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Fastify and Hapi servers: where a server is made, and the functions that get it.
//
// A plugin is a function that the framework calls with the server. So the search
// starts at the calls that make a server and goes to each function that gets it:
// through register, or as an argument of a project function. Names are resolved by
// the resolver of package_origin.go.

const (
	maxServerDepth = 8
	maxNodeServers = 512
)

// nodeServer is a server under the name that one piece of code has for it.
type nodeServer struct {
	framework string
	m         *sourceModule // the module of the name
	name      string
	key       string       // what the name is bound to; see serverKey
	anchor    *sitter.Node // the call that makes the server, or the function that gets it
	binding   []analysis.Evidence

	// parent is the server that this code got, site the call in parent.m or in a
	// module that imports it. plugin is false for an argument of a plain call: both
	// names then mean one server.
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

// serverControl is a call that can change what runs before the routes of a server.
type serverControl struct {
	m    *sourceModule
	call *sitter.Node
}

// serverUse is one call on a server, or one that passes it on.
type serverUse struct {
	call   *sitter.Node
	server *nodeServer
}

type nodeServers struct {
	uses map[string][]serverUse // by file, in the order they were found
	gaps map[string][]analysis.Gap
	all  []*nodeServer
}

// nodeFactory reads a call that makes a server.
func nodeFactory(m *sourceModule, v *sitter.Node) (string, []analysis.Evidence) {
	if v == nil || v.Kind() != "call_expression" {
		return "", nil
	}
	fn := v.ChildByFieldName("function")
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
	if (imp.module == "@hapi/hapi" || imp.module == "hapi") && ((method == "server" && (imp.name == "default" || imp.name == "*")) || (method == "" && imp.name == "server")) {
		framework = "hapi"
	}
	if framework == "" || imp.declaration == nil {
		return "", nil
	}
	return framework, []analysis.Evidence{m.evidence("framework_binding", imp.declaration), m.evidence("framework_instance", v)}
}

// serverKey names what an expression is bound to: a call that makes a server, or a
// parameter. It is empty for anything else.
func (s *moduleSet) serverKey(m *sourceModule, n *sitter.Node, depth int) (key string, in *sourceModule, anchor *sitter.Node) {
	n = unwrapTS(n)
	if n == nil || depth > maxServerDepth {
		return "", nil, nil
	}
	one := func(refs []originRef) (string, *sourceModule, *sitter.Node) {
		if len(refs) != 1 || len(refs[0].fields) > 0 {
			return "", nil, nil
		}
		return s.serverKey(refs[0].m, refs[0].n, depth+1)
	}
	switch n.Kind() {
	case "await_expression":
		if n.NamedChildCount() == 1 {
			return s.serverKey(m, n.NamedChild(0), depth+1)
		}
	case "call_expression":
		if framework, _ := nodeFactory(m, n); framework != "" {
			return fmt.Sprintf("%s:%d", m.file, n.StartByte()), m, n
		}
		// withTypeProvider only changes the TypeScript type of the server.
		if fn, name := memberCall(n); name != nil && name.Utf8Text(m.src) == "withTypeProvider" {
			return s.serverKey(m, fn.ChildByFieldName("object"), depth+1)
		}
	case "identifier":
		defs := s.nameDefs(m, n)
		if len(defs) != 1 {
			return "", nil, nil
		}
		d := defs[0]
		switch {
		case d.param != nil:
			if len(d.ref.fields) > 0 {
				return "", nil, nil
			}
			return parameterKey(m, d.param, d.index), m, d.param
		case d.imp != nil:
			return one(s.importRefs(m, d.imp.module, d.imp.name, nil))
		case d.at != nil && topLevelDeclarator(d.at) && m.bindingWrites().rewritten(n.Utf8Text(m.src)):
			return "", nil, nil // app.get = other
		}
		return one([]originRef{d.ref})
	}
	return "", nil, nil
}

func parameterKey(m *sourceModule, fn *sitter.Node, index int) string {
	return fmt.Sprintf("%s:%d:%d", m.file, fn.StartByte(), index)
}

func topLevelDeclarator(d *sitter.Node) bool {
	p := d.Parent()
	for p != nil && p.Kind() != "program" {
		if p.Kind() != "lexical_declaration" && p.Kind() != "variable_declaration" && p.Kind() != "export_statement" {
			return false
		}
		p = p.Parent()
	}
	return p != nil
}

// findNodeServers follows each server from the call that makes it.
func (s *moduleSet) findNodeServers(selected []string) *nodeServers {
	found := &nodeServers{uses: map[string][]serverUse{}, gaps: map[string][]analysis.Gap{}}
	var files []*sourceModule
	for _, file := range selected {
		if m, err := s.load(file); err == nil && !m.tree.RootNode().HasError() {
			files = append(files, m)
		}
	}
	for _, m := range files {
		if !importsNodeFramework(m) {
			continue
		}
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			framework, binding := nodeFactory(m, call)
			if framework == "" {
				return
			}
			key, _, _ := s.serverKey(m, call, 0)
			found.all = append(found.all, &nodeServer{framework: framework, m: m, name: declaredName(m, call), key: key, anchor: call, binding: binding})
		})
	}
	if len(found.all) == 0 {
		return found
	}
	for i := 0; i < len(found.all); i++ {
		server := found.all[i]
		if server.parent == nil { // a project module can import it
			for _, m := range files {
				if m != server.m {
					s.serverUses(found, server, m)
				}
			}
		}
		s.serverUses(found, server, server.m)
		if server.parent == nil && !server.reached {
			found.gap(server.m, server.anchor, "no route of this server is read")
		}
	}
	return found
}

func importsNodeFramework(m *sourceModule) bool {
	text := string(m.src)
	return strings.Contains(text, "fastify") || strings.Contains(text, "hapi")
}

// declaredName is the variable that holds the result of a call.
func declaredName(m *sourceModule, call *sitter.Node) string {
	for p := call.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "variable_declarator":
			return textNode(p.ChildByFieldName("name"), m.src)
		case "await_expression", "member_expression", "call_expression", "as_expression", "satisfies_expression", "non_null_expression", "parenthesized_expression":
		default:
			return ""
		}
	}
	return ""
}

// serverNames lists the names that module m has for a server.
func (s *moduleSet) serverNames(server *nodeServer, m *sourceModule) map[string]bool {
	names := map[string]bool{}
	if m == server.m {
		names[server.name] = true
	} else {
		for name, imp := range m.imports {
			if !strings.HasPrefix(imp.module, ".") {
				continue
			}
			if refs := s.importRefs(m, imp.module, imp.name, nil); len(refs) == 1 && len(refs[0].fields) == 0 {
				if key, _, _ := s.serverKey(refs[0].m, refs[0].n, 0); key == server.key {
					names[name] = true
				}
			}
		}
	}
	if len(names) == 0 {
		return nil
	}
	for _, d := range m.declarators() { // const app = server.withTypeProvider()
		v := d.ChildByFieldName("value")
		for {
			v = unwrapTS(v)
			fn, name := memberCall(v)
			if name == nil || name.Utf8Text(m.src) != "withTypeProvider" {
				break
			}
			v = fn.ChildByFieldName("object")
		}
		if v != nil && v.Kind() == "identifier" && names[v.Utf8Text(m.src)] {
			names[textNode(d.ChildByFieldName("name"), m.src)] = true
		}
	}
	return names
}

func (m *sourceModule) declarators() []*sitter.Node {
	var out []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n.Kind() == "variable_declarator" {
			out = append(out, n)
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(m.tree.RootNode())
	return out
}

// serverUses reads the calls of module m that work on a server or pass it on.
func (s *moduleSet) serverUses(found *nodeServers, server *nodeServer, m *sourceModule) {
	names := s.serverNames(server, m)
	if len(names) == 0 {
		return
	}
	is := func(n *sitter.Node) bool {
		if n == nil || n.Kind() != "identifier" || !names[n.Utf8Text(m.src)] {
			return false
		}
		key, _, _ := s.serverKey(m, n, 0)
		return key == server.key
	}
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		if fn, name := memberCall(call); name != nil {
			object, behind := serverObject(m.src, fn.ChildByFieldName("object"))
			method := name.Utf8Text(m.src)
			if is(object) {
				switch {
				case method == "addHook", method == "ext", method == "plugin", method == "setValidatorCompiler", method == "setSchemaController", method == "addContentTypeParser", method == "decorateRequest":
					server.controls = append(server.controls, serverControl{m: m, call: call})
				case method != "route" && method != "register" && (server.framework != "fastify" || httpMethod(method) == ""):
				case behind:
					server.reached = true
					if method == "register" { // it can add hooks
						server.controls = append(server.controls, serverControl{m, call})
					}
					found.gap(m, call, "the registration stands behind another call on the server")
				case method == "register":
					server.reached = true
					if !s.registerPlugin(found, server, m, call) {
						server.controls = append(server.controls, serverControl{m, call})
					}
				default:
					server.reached = true
					found.uses[m.file] = append(found.uses[m.file], serverUse{call, server})
				}
				return
			}
		}
		args := call.ChildByFieldName("arguments")
		if args == nil {
			return
		}
		for i, arg := range namedArgs(args) {
			if is(unwrapTS(arg)) {
				s.passServer(found, server, m, call, i)
			}
		}
	})
}

// serverObject returns the name at the start of the calls in front of a method.
func serverObject(src []byte, n *sitter.Node) (object *sitter.Node, behind bool) {
	for {
		n = unwrapTS(n)
		fn, name := memberCall(n)
		if name == nil {
			return n, behind
		}
		behind = behind || name.Utf8Text(src) != "withTypeProvider"
		n = fn.ChildByFieldName("object")
	}
}

func (f *nodeServers) gap(m *sourceModule, call *sitter.Node, detail string) {
	gap := analysis.Gap{Kind: "node_route_unresolved", Detail: detail, At: parse.Span(m.file, call)}
	for _, g := range f.gaps[m.file] {
		if g == gap {
			return
		}
	}
	f.gaps[m.file] = append(f.gaps[m.file], gap)
}

// passServer follows a server that a project function gets as an argument.
func (s *moduleSet) passServer(found *nodeServers, server *nodeServer, m *sourceModule, call *sitter.Node, index int) {
	callee := call.ChildByFieldName("function")
	if callHasSpread(call) {
		return
	}
	server.reached = true
	functions := s.functionsOf(m, callee)
	if len(functions) == 0 {
		// It can add hooks; a function of the project can add routes as well.
		server.controls = append(server.controls, serverControl{m: m, call: call})
		if imp, ok := m.imports[textNode(callee, m.src)]; ok && strings.HasPrefix(imp.module, ".") {
			found.gap(m, call, "a function that gets the server is not read")
		}
	}
	for _, f := range functions {
		if !s.enterServer(found, server, &nodeServer{m: f.m, anchor: f.n, siteIn: m, site: call}, index) {
			server.controls = append(server.controls, serverControl{m: m, call: call})
		}
	}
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
		next.prefix, next.openPrefix = pluginPrefix(m, options, server.framework)
		if o := objectOf(m, plugin); server.framework == "hapi" && o != nil && property(o, "plugin", m.src) != nil {
			next.prefix, next.openPrefix = pluginPrefix(m, o, server.framework)
			plugin = property(o, "plugin", m.src)
		}
		functions, shared := s.pluginFunctions(m, plugin, 0)
		if len(functions) == 0 {
			found.gap(m, call, "the plugin is not read; routes that it adds are missing")
			read = false
			continue
		}
		for _, f := range functions {
			n := next
			n.m, n.anchor, n.apart = f.m, f.n, server.framework == "fastify" && !shared
			read = s.enterServer(found, server, &n, 0) && read
		}
	}
	return read
}

// pluginFunctions lists the project functions that a plugin expression names. A
// call of a package function with a project function as its argument, such as
// fastify-plugin, gives that function.
func (s *moduleSet) pluginFunctions(m *sourceModule, n *sitter.Node, depth int) (out []originRef, shared bool) {
	if depth > 4 {
		return nil, false
	}
	for _, fields := range [][]string{nil, {"default"}, {"plugin"}, {"register"}} {
		for _, r := range s.resolveRefs(m, n, fields, 0) {
			switch {
			case isFunction(r.n) || r.n.Kind() == "function_declaration" || r.n.Kind() == "method_definition":
				out = append(out, r)
			case r.n.Kind() == "object":
				more, wrapped := s.pluginMembers(r, depth+1)
				out, shared = append(out, more...), shared || wrapped
			case r.n.Kind() == "call_expression":
				if args := namedArgs(r.n.ChildByFieldName("arguments")); len(args) > 0 {
					more, _ := s.pluginFunctions(r.m, args[0], depth+1)
					out, shared = append(out, more...), shared || len(more) > 0
				}
			}
		}
		if len(out) > 0 {
			return out, shared
		}
	}
	return nil, false
}

func (s *moduleSet) pluginMembers(object originRef, depth int) (out []originRef, shared bool) {
	for _, member := range []string{"register", "plugin"} {
		for _, r := range s.resolveRefs(object.m, object.n, []string{member}, 0) {
			if r.n.Id() == object.n.Id() {
				continue
			}
			if r.n.Kind() == "method_definition" {
				return []originRef{r}, false
			}
			if out, shared = s.pluginFunctions(r.m, r.n, depth+1); len(out) > 0 {
				return out, shared
			}
		}
	}
	return nil, false
}

// pluginPrefix reads the path prefix of a register call.
func pluginPrefix(m *sourceModule, options *sitter.Node, framework string) (prefix string, open bool) {
	if options == nil {
		return "", false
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
	return prefix, !literal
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
	next.framework, next.parent, next.depth = parent.framework, parent, parent.depth+1
	next.name = params[index].Utf8Text(next.m.src)
	next.key = parameterKey(next.m, next.anchor, index)
	for p := parent; p != nil; p = p.parent {
		if p.key == next.key {
			return true // a plugin that registers itself
		}
	}
	if next.depth > maxServerDepth || len(found.all) >= maxNodeServers {
		found.gap(next.siteIn, next.site, "limit of nested plugins reached")
		return false
	}
	next.prefix = parent.prefix + strings.TrimRight(next.prefix, "/")
	next.openPrefix = next.openPrefix || parent.openPrefix
	next.binding = append(append([]analysis.Evidence{}, parent.binding...), next.siteIn.evidence("plugin_registration", next.site))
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
	return []analysis.Evidence{n.m.evidence("framework_binding", made)}
}

// id tells the routes of two registrations of one plugin apart. It is empty for a
// server that a module holds itself.
func (n *nodeServer) id() string {
	id := ""
	for p := n; p != nil; p = p.parent {
		switch {
		case p.site != nil:
			id = fmt.Sprintf(":%s:%d", p.siteIn.file, p.site.StartByte()) + id
		case enclosingFunction(p.anchor) != nil:
			id = fmt.Sprintf(":%d", p.anchor.StartByte()) + id
		}
	}
	return id
}

// runsWith reports that a call runs whenever the server is there: no condition,
// loop or other function stands between them.
func (n *nodeServer) runsWith(m *sourceModule, call *sitter.Node) bool {
	for p := call.Parent(); p != nil; p = p.Parent() {
		if m == n.m && p.StartByte() <= n.anchor.StartByte() && n.anchor.EndByte() <= p.EndByte() {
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
