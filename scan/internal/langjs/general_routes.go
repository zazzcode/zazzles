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
// what they left.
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
		if m := s.modules[file]; m != nil && !m.tree.RootNode().HasError() {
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
	type answer struct{ made, possible bool }
	receivers := map[place]answer{}
	serverLike := func(call, object *sitter.Node) answer {
		key := place{receiver: textNode(object, m.src)}
		for p := call.Parent(); p != nil; p = p.Parent() {
			if k := p.Kind(); k == "statement_block" || k == "class_body" || isFunction(p) {
				key.block = p.Id()
				break
			}
		}
		a, ok := receivers[key]
		if !ok {
			a.made, a.possible = s.serverLike(m, object)
			receivers[key] = a
		}
		return a
	}
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn := unwrapTS(call.ChildByFieldName("function"))
		if fn == nil || fn.Kind() != "member_expression" && fn.Kind() != "subscript_expression" || s.servers.read[m][call.Id()] || known[m.callSpan(call)] {
			return
		}
		args := namedArgs(call.ChildByFieldName("arguments"))
		method := textNode(fn.ChildByFieldName("property"), m.src)
		if !s.looksLikeRoute(m, method, args) {
			return
		}
		pathNode, handler, methods := args[0], args[len(args)-1], []string{httpMethod(method)}
		switch method {
		case "all":
			methods = []string{"ALL"}
		case "route":
			handler, pathNode = property(args[0], "handler", m.src), property(args[0], "url", m.src)
			if pathNode == nil {
				pathNode = property(args[0], "path", m.src)
			}
			methods = nodeMethods(property(args[0], "method", m.src), m.src)
		}
		hm := m
		if handler.Kind() == "identifier" {
			if local, refs := s.localFunction(m, handler); local && len(refs) == 1 {
				hm, handler = refs[0].m, refs[0].n
			}
		}
		_, body, _, _ := s.handler(hm, handler)
		if body == nil && resultUsed(m, call) {
			return // return api.post('/login', body): a request, not a route
		}
		receiver := serverLike(call, fn.ChildByFieldName("object"))
		if !receiver.possible {
			return
		}
		path, ok := stringLiteral(pathNode, m.src)
		if body == nil || !ok || len(methods) == 0 || methods[0] == "" {
			if (!receiver.made || body != nil) && !told[m.callSpan(call)] {
				// api.post('/login', body) on what a package made is a request, not a route.
				addNodeGap(out, analysis.Gap{Kind: "node_route_unresolved", Detail: "this looks like a route, but its handler, path or method is not read", At: m.callSpan(call)})
			}
			return
		}
		name := textNode(fn.ChildByFieldName("object"), m.src)
		for _, verb := range methods {
			r := analysis.Route{ID: fmt.Sprintf("%s:%s:%s:%s:%d", m.file, name, verb, path, call.StartByte()), Method: verb, PathPattern: path, Framework: generalFramework, Registration: m.callSpan(call),
				Steps: []analysis.Step{{Kind: "registration", Symbol: analysis.Symbol{Name: textNode(handler, hm.src), Kind: "function", Span: parse.Span(hm.file, handler)}}}}
			reg := routeRegistration{call: call, first: 1}
			s.analyzeHTTPHandler(out, m, hm, r, reg, name, nil, path, "", nil, handler)
			if method != "route" {
				s.analyzePathChainHandlers(out, m, hm, r, reg, name, nil, path, "", nil)
			}
		}
	})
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

// looksLikeRoute reports the shape of a route: a verb with a path and a last argument
// that can be a handler, or route with an object that has both.
func (s *moduleSet) looksLikeRoute(m *sourceModule, method string, args []*sitter.Node) bool {
	if method == "route" && len(args) == 1 && args[0].Kind() == "object" {
		return property(args[0], "handler", m.src) != nil && (property(args[0], "url", m.src) != nil || property(args[0], "path", m.src) != nil)
	}
	if len(args) < 2 || method != "" && method != "all" && httpMethod(method) == "" {
		return false
	}
	if !strings.HasPrefix(strings.TrimLeft(textNode(args[0], m.src), "'\"`"), "/") {
		return false // also `/${version}/a`, but no regular expression
	}
	if args[0].Kind() != "string" && args[0].Kind() != "template_string" {
		return false
	}
	last := unwrapTS(args[len(args)-1])
	if last.Kind() == "call_expression" && s.wrappedHandler(m, last.ChildByFieldName("function"), last.ChildByFieldName("arguments")) != nil {
		return true
	}
	return isFunction(last) || last.Kind() == "member_expression" || last.Kind() == "identifier" && objectOf(m, last) == nil || last.Kind() == "object" && property(last, "handler", m.src) != nil
}

// serverLike reports that an object can be a server or router. made says that a package
// made it: createServer(), new Router(). Not possible are the object that a package
// itself is (axios.get, $.get), a name that the code does not define, and an object or class
// of the project.
func (s *moduleSet) serverLike(m *sourceModule, n *sitter.Node) (made, possible bool) {
	if n = unwrapTS(n); n == nil {
		return false, false
	}
	if n.Kind() == "identifier" {
		defs := s.nameDefs(m, n)
		if len(defs) == 0 {
			return false, false
		}
		for _, d := range defs {
			if d.imp != nil && !strings.HasPrefix(d.imp.module, ".") && len(s.aliasBases(m.file, d.imp.module)) == 0 {
				return false, false
			}
		}
	}
	for _, r := range append(distinct(s.resolveRefs(m, n, nil, 0)), originRef{m: m, n: n}) {
		if v := unwrapTS(r.n); (v.Kind() == "call_expression" || v.Kind() == "new_expression") && s.packageValue(r.m, v, 0) {
			return true, true
		}
	}
	return false, !s.knownOther(m, n)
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
