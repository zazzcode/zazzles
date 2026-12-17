package langjs

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// generalFramework is the framework of a route that is known only by its shape.
const generalFramework = "unknown"

// generalRoutes reads each call that looks like a route and that no other reader has
// read: x.get('/path', handler) and x.route({ method, url, handler }). No framework is
// named. What the request is, what runs before the handler and which prefix the path
// has are not known. So each parameter of the handler can hold input, and the entry has
// the gap framework_unknown. When the handler is not read, the call leaves a gap.
//
// Why there is a rule without names: .zazz/standards/general-detection.md, and
// .zazz/learnings/detection-generalization/finding-routes-of-node-servers.md.
//
// It runs after the other readers. They give more precise results, and this one takes
// what they left. Files of tests are left out: a mock of a server looks the same.
func (s *moduleSet) generalRoutes(out *analysis.AnalysisReport, selected []string) {
	known, told := map[analysis.Span]bool{}, map[analysis.Span]bool{}
	for _, e := range out.Entries {
		if e.HTTP != nil {
			known[e.Location.Span] = true
		}
	}
	for _, g := range out.Gaps {
		told[g.At] = true
	}
	for _, file := range selected {
		if m := s.modules[file]; m != nil && !testPath(file) && !m.tree.RootNode().HasError() {
			s.generalModuleRoutes(out, m, known, told)
		}
	}
}

func (s *moduleSet) generalModuleRoutes(out *analysis.AnalysisReport, m *sourceModule, known, told map[analysis.Span]bool) {
	// One name means one thing in a block, so it is looked up once there.
	type place struct {
		receiver string
		block    uintptr
	}
	possible, servers := map[place]bool{}, map[place]bool{}
	type unreadCall struct {
		key place
		gap analysis.Gap
	}
	var unread []unreadCall
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		if s.servers.read[m][call.Id()] || known[m.callSpan(call)] {
			return
		}
		shape, ok := s.readRouteShape(m, call)
		if !ok {
			return
		}
		hm, handler, body := s.shapeHandler(m, shape.handler)
		if body == nil && (resultUsed(m, call) || !s.handlerLike(m, shape.handler)) {
			return // return api.post('/login', body): a request, not a route
		}
		key := place{receiver: textNode(shape.receiver, m.src)}
		for p := call.Parent(); p != nil; p = p.Parent() {
			if k := p.Kind(); k == "statement_block" || k == "class_body" || isFunction(p) {
				key.block = p.Id()
				break
			}
		}
		if _, asked := possible[key]; !asked {
			possible[key] = s.canBeServer(m, shape.receiver)
		}
		if !possible[key] {
			return
		}
		gap := analysis.Gap{Kind: "node_route_unresolved", Detail: "this looks like a route, but its handler, path or method is not read", At: m.callSpan(call)}
		if shape.path == "" && !shape.slash {
			// x.get(KEY, done) is a route only when x has another one.
			unread = append(unread, unreadCall{key, gap})
			return
		}
		servers[key] = true
		if body == nil || shape.path == "" || len(shape.methods) == 0 {
			if !told[gap.At] {
				addNodeGap(out, gap)
			}
			return
		}
		for _, verb := range shape.methods {
			r := analysis.Route{ID: fmt.Sprintf("%s:%s:%s:%s:%d", m.file, key.receiver, verb, shape.path, call.StartByte()), Method: verb, PathPattern: shape.path, Framework: generalFramework, Registration: m.callSpan(call),
				Steps: []analysis.Step{{Kind: "registration", Symbol: analysis.Symbol{Name: textNode(shape.handler, m.src), Kind: "function", Span: parse.Span(m.file, shape.handler)}}}}
			s.analyzeHTTPHandler(out, m, hm, r, shape.reg, key.receiver, nil, shape.path, "", nil, handler)
			s.analyzePathChainHandlers(out, m, hm, r, shape.reg, key.receiver, nil, shape.path, "", nil)
		}
	})
	for _, u := range unread {
		if servers[u.key] && !told[u.gap.At] {
			addNodeGap(out, u.gap)
		}
	}
}

// testPath reports a file of tests by its folder or its ending.
func testPath(file string) bool {
	for _, part := range strings.Split(file, "/") {
		switch part {
		case "test", "tests", "__tests__", "__mocks__":
			return true
		}
	}
	return strings.Contains(file, ".test.") || strings.Contains(file, ".spec.")
}

// routeShape is what the form of a call says about a route. It is the same for every
// framework in which a route is a call.
type routeShape struct {
	reg      routeRegistration
	receiver *sitter.Node
	methods  []string // empty when the verb is not read
	path     string   // empty when it is not read
	slash    bool     // the path starts with / although it is not read as a whole
	handler  *sitter.Node
}

// readRouteShape reads the forms of a route: x.get('/path', handler),
// x.route('/path').get(handler), x[verb]('/path', handler) and
// x.route({ method, url, handler }), also with path for url. What x is, is not asked.
func (s *moduleSet) readRouteShape(m *sourceModule, call *sitter.Node) (routeShape, bool) {
	fn := unwrapTS(call.ChildByFieldName("function"))
	if fn == nil || fn.Kind() != "member_expression" && fn.Kind() != "subscript_expression" {
		return routeShape{}, false
	}
	args, method := namedArgs(call.ChildByFieldName("arguments")), textNode(fn.ChildByFieldName("property"), m.src)
	shape := routeShape{reg: routeRegistration{call: call, first: 1}, receiver: fn.ChildByFieldName("object")}
	var path *sitter.Node
	switch {
	case method == "route" && len(args) == 1 && args[0].Kind() == "object":
		shape.handler, path = property(args[0], "handler", m.src), property(args[0], "url", m.src)
		if other := property(args[0], "path", m.src); path == nil {
			path = other
		} else if other != nil && textNode(other, m.src) != textNode(path, m.src) {
			path = args[0] // two different paths: not read
		}
		if path == nil {
			return routeShape{}, false
		}
		if n := property(args[0], "method", m.src); n != nil {
			shape.methods = nodeMethods(n, m.src)
		}
		shape.slash = true
	case method == "all" || httpMethod(method) != "":
		reg, ok := readRegistration(m.src, call)
		if !ok {
			reg = routeRegistration{call: call, first: 1}
			if len(args) > 0 {
				reg.path = args[0]
			}
		} else {
			shape.receiver = reg.receiver
		}
		handlers := reg.handlers()
		if reg.path == nil || len(handlers) == 0 {
			return routeShape{}, false
		}
		shape.reg, path, shape.handler = reg, reg.path, handlers[len(handlers)-1]
		shape.methods = []string{strings.ToUpper(method)}
	case fn.Kind() == "subscript_expression" && len(args) > 1:
		path, shape.handler = args[0], args[len(args)-1]
	default:
		return routeShape{}, false
	}
	if shape.handler == nil {
		return routeShape{}, false
	}
	if shape.handler.Kind() == "object" { // { handler, config } as the last argument
		if inner := property(shape.handler, "handler", m.src); inner != nil {
			shape.handler = inner
		}
	}
	read := path
	if path.Kind() != "string" && path.Kind() != "template_string" {
		if refs := distinct(s.resolveRefs(m, path, nil, 0)); len(refs) == 1 && len(refs[0].fields) == 0 {
			read, m = refs[0].n, refs[0].m // a path from a constant
		}
	}
	if text, ok := stringLiteral(read, m.src); ok {
		if !strings.HasPrefix(text, "/") && text != "*" {
			return routeShape{}, false // cache.get('name', done)
		}
		shape.path, shape.slash = text, true
	} else if read.Kind() == "template_string" {
		shape.slash = shape.slash || strings.HasPrefix(read.Utf8Text(m.src), "`/")
	}
	return shape, true
}

// shapeHandler resolves the handler of a route, also one that the code around the
// registration defines. body is nil when it is not read.
func (s *moduleSet) shapeHandler(m *sourceModule, n *sitter.Node) (in *sourceModule, handler, body *sitter.Node) {
	if n.Kind() == "identifier" {
		if local, refs := s.localFunction(m, n); local && len(refs) == 1 {
			m, n = refs[0].m, refs[0].n
		}
	}
	_, body, _, _ = s.handler(m, n)
	return m, n, body
}

// handlerLike reports an expression that can be a handler although it is not read.
func (s *moduleSet) handlerLike(m *sourceModule, n *sitter.Node) bool {
	switch n = unwrapTS(n); n.Kind() {
	case "member_expression", "call_expression":
		return true
	case "identifier":
		return objectOf(m, n) == nil && len(s.nameDefs(m, n)) > 0
	}
	return isFunction(n)
}

// resultUsed reports that the code does something with what a call returns: await, return,
// an assignment, .then(). The result of a registration is used only for the next call of a
// chain, or it is the body of a short function that gets the server: (app) => app.get(...).
func resultUsed(m *sourceModule, call *sitter.Node) bool {
	for n := call; ; {
		p := n.Parent()
		if p == nil || p.Kind() == "expression_statement" {
			return false
		}
		if p.Kind() == "member_expression" && p.Parent() != nil && p.Parent().Kind() == "call_expression" {
			switch verb := textNode(p.ChildByFieldName("property"), m.src); {
			case httpMethod(verb) != "", verb == "all", verb == "use", verb == "route":
				n = p.Parent()
				continue
			}
			return true
		}
		if p.Kind() == "arrow_function" {
			root := call
			for root != nil && root.Kind() != "identifier" {
				next := root.ChildByFieldName("function")
				if next == nil {
					next = root.ChildByFieldName("object")
				}
				root = next
			}
			return root == nil || !slices.ContainsFunc(defsOf(m, root, root.Utf8Text(m.src)), func(d originDef) bool { return d.param != nil && sameNode(d.param, p) })
		}
		return p.Kind() != "parenthesized_expression" && p.Kind() != "unary_expression"
	}
}

// canBeServer reports that an object can be a server or router. It can not be what a
// package itself is (axios.get, $.get), a name that the code does not define, or an object
// or class of the project. What a package makes, as createServer() or new Router(), can.
func (s *moduleSet) canBeServer(m *sourceModule, n *sitter.Node) bool {
	if n = unwrapTS(n); n == nil {
		return false
	}
	if n.Kind() == "identifier" {
		defs := s.nameDefs(m, n)
		if len(defs) == 0 {
			return false
		}
		for _, d := range defs {
			if d.imp != nil && !strings.HasPrefix(d.imp.module, ".") && len(s.aliasBases(m.file, d.imp.module)) == 0 {
				return false
			}
		}
	}
	for _, r := range append(distinct(s.resolveRefs(m, n, nil, 0)), originRef{m: m, n: n}) {
		if v := unwrapTS(r.n); (v.Kind() == "call_expression" || v.Kind() == "new_expression") && s.packageValue(r.m, v, 0) {
			return true
		}
	}
	return !s.knownOther(m, n)
}

// generalInputs binds each name of the parameters of a handler as a value that can
// hold input: req and res, ctx, or the names in ({ query, body }).
func generalInputs(m *sourceModule, body *sitter.Node) []analysis.InputBinding {
	inputs := []analysis.InputBinding{}
	for _, p := range parameterPatterns(body.Parent()) {
		walkNodes(p, func(n *sitter.Node) {
			if n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier_pattern" {
				inputs = append(inputs, parse.HTTPInput("http.value", n.Utf8Text(m.src), m.evidence("input_binding", n)))
			}
		})
	}
	return inputs
}

// generalRequestCall returns the request value behind a call such as c.req.query('d')
// in a route that is known by its shape only: what a method of a handler parameter
// returns can hold input, whatever the name of the method is.
func (f *flow) generalRequestCall(fn *sitter.Node) (value, bool) {
	if f.entry.HTTP == nil || f.entry.HTTP.Framework != generalFramework || fn.Kind() != "member_expression" {
		return value{}, false
	}
	root := fn.ChildByFieldName("object")
	for root != nil && root.Kind() == "member_expression" {
		root = root.ChildByFieldName("object")
	}
	if root == nil || root.Kind() != "identifier" {
		return value{}, false
	}
	for _, input := range f.invocation.Inputs {
		if input.Role == "http.value" && input.Parameter == root.Utf8Text(f.module.src) {
			return f.eval(root), true
		}
	}
	return value{}, false
}
