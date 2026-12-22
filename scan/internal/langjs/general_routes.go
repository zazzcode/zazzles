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
		shape, ok := s.readRouteShape(m, call, "url", "path")
		if !ok {
			return
		}
		if !slices.ContainsFunc(shape.parts, func(p routePart) bool { return p.path != "" }) {
			shape.parts = nil // store.get('', done)
		}
		read := slices.ContainsFunc(shape.parts, func(p routePart) bool { return s.hasBody(s.partHandler(m, p)) }) || s.hasBody(shape.handler)
		if !read && (resultUsed(m, call) || !s.handlerLike(shape.handler)) {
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
		if len(shape.parts) == 0 && !shape.slash {
			// x.get(KEY, done) is a route only when x has another one.
			unread = append(unread, unreadCall{key, gap})
			return
		}
		servers[key] = true
		whole, made, start := shape.whole, 0, len(out.Entries)
		for _, p := range shape.parts {
			if p.path == "" {
				p.path = "/"
			}
			handler := s.partHandler(m, p)
			if whole = whole && s.hasBody(handler); !s.hasBody(handler) {
				continue
			}
			r := analysis.Route{ID: fmt.Sprintf("%s:%s:%s:%s:%d%s", m.file, key.receiver, p.verb, p.path, call.StartByte(), p.choice()), Method: p.verb, PathPattern: p.path, Framework: generalFramework, Registration: m.callSpan(call),
				Steps: []analysis.Step{{Kind: "registration", Symbol: analysis.Symbol{Name: handler.name(), Kind: "function", Span: parse.Span(handler.m.file, handler.n)}}}}
			seeds := s.seedsOf(handler.m, p.reg.row)
			pattern := s.isPattern(p.pathAt(m), p.path)
			for _, place := range s.placesOf(m, shape.receiver) {
				if !s.routeLimits.another(m.file, made) {
					addGap(out, routeLimitGap(gap.At))
					stopped(out.Entries[start:], routeLimitGap(gap.At))
					return
				}
				made++
				before, from, full := len(out.Entries), append(p.reg.row.rowEvidence(), place.evidence()...), place.mounted(r, pattern)
				s.analyzeHTTPHandler(out, m, place.owner(m), full, p.reg, key.receiver, from, p.path, place.prefix, seeds, handler)
				s.analyzePathChainHandlers(out, m, place.owner(m), full, p.reg, key.receiver, from, p.path, place.prefix, seeds)
				place.noteOpen(out, before, r.Registration, nil)
				place.noteUnread(out, before)
			}
		}
		if !whole && !told[gap.At] {
			addNodeGap(out, gap)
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
	receiver *sitter.Node
	parts    []routePart
	slash    bool       // it has the form of a route although no path is read
	handler  routeValue // as the call names it
	whole    bool       // each verb and path is read
}

// readRouteShape reads the forms of a route: x.get('/path', handler),
// x.route('/path').get(handler), x[verb]('/path', handler) and
// x.route({ method, url, handler }), also with path for url or with a list. What x is,
// is not asked.
func (s *moduleSet) readRouteShape(m *sourceModule, call *sitter.Node, pathKeys ...string) (routeShape, bool) {
	fn := unwrapTS(call.ChildByFieldName("function"))
	if fn == nil || fn.Kind() != "member_expression" && fn.Kind() != "subscript_expression" {
		return routeShape{}, false
	}
	args, method := namedArgs(call.ChildByFieldName("arguments")), textNode(fn.ChildByFieldName("property"), m.src)
	shape := routeShape{receiver: fn.ChildByFieldName("object")}
	reg := routeRegistration{call: call, first: 1}
	var verbs func(*loopRow) ([]string, bool)
	switch {
	case method == "route" && len(args) == 1:
		shape.parts, shape.whole = s.objectParts(m, reg, args[0], pathKeys...)
		shape.slash = true
		if len(shape.parts) > 0 {
			shape.handler = s.partHandler(m, shape.parts[0])
			return shape, true
		}
		if args[0].Kind() == "object" && slices.ContainsFunc(pathKeys, func(key string) bool { return property(args[0], key, m.src) != nil }) {
			if n := property(args[0], "handler", m.src); n != nil {
				shape.handler = routeValue{m: m, n: n}
				return shape, true
			}
		}
		return routeShape{}, false
	case method == "all" || httpMethod(method) != "":
		if direct, ok := readRegistration(m.src, call); ok {
			reg, shape.receiver = direct, direct.receiver
		} else if len(args) > 0 {
			reg.path = args[0]
		}
		verb := httpMethod(method)
		if method == "all" {
			verb = "ALL"
		}
		verbs = func(*loopRow) ([]string, bool) { return []string{verb}, true }
	case fn.Kind() == "subscript_expression" && len(args) > 1:
		reg.path = args[0]
		verbs = func(row *loopRow) ([]string, bool) {
			return s.verbsOf(routeValue{m: m, n: fn.ChildByFieldName("index"), row: row})
		}
	default:
		return routeShape{}, false
	}
	handlers := reg.handlers()
	if reg.path == nil || len(handlers) == 0 {
		return routeShape{}, false
	}
	other := false
	if shape.parts, shape.whole, other = s.routeParts(m, reg, verbs); other {
		return routeShape{}, false // cache.get('name', done)
	}
	for i := range shape.parts {
		s.handlerBelow(m, &shape.parts[i].reg)
	}
	shape.handler = s.routeHandler(routeValue{m: m, n: handlers[len(handlers)-1]})
	paths, _, _ := s.pathsOf(routeValue{m: m, n: reg.path})
	shape.slash = strings.Join(paths, "") != "" || reg.path.Kind() == "template_string" && strings.HasPrefix(reg.path.Utf8Text(m.src), "`/")
	return shape, true
}

// handlerBelow reads { handler, config } as the last argument.
func (s *moduleSet) handlerBelow(m *sourceModule, reg *routeRegistration) {
	stages := s.stagesOf(m, *reg)
	last := stages[len(stages)-1]
	if values, whole := s.valuesOf(last); whole && len(values) == 1 && values[0].n.Kind() == "object" {
		if inner := s.memberOf(values[0], "handler"); inner.n != nil {
			reg.object = values[0]
			reg.stages = append(slices.Clone(stages[:len(stages)-1]), s.routeHandler(inner))
		}
	}
}

// hasBody reports a handler whose code is read.
func (s *moduleSet) hasBody(h routeValue) bool {
	if h.n == nil {
		return false
	}
	_, body, _, _ := s.handler(h.m, h.n)
	return body != nil
}

// handlerLike reports an expression that can be a handler although it is not read.
func (s *moduleSet) handlerLike(v routeValue) bool {
	m, n := v.m, unwrapTS(v.n)
	if n == nil {
		return false
	}
	switch n.Kind() {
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

// heldBy is the value of the object that a method call starts from, when it is a name.
func (f *flow) heldBy(fn *sitter.Node) value {
	for fn != nil && fn.Kind() == "member_expression" {
		fn = fn.ChildByFieldName("object")
	}
	if fn == nil || fn.Kind() != "identifier" {
		return value{}
	}
	return f.env[fn.Utf8Text(f.module.src)]
}

// generalRequestCall returns the request value behind a call such as c.req.query('d')
// in a route that is known by its shape only: what a method of a handler parameter
// returns can hold input, whatever the name of the method is.
func (f *flow) generalRequestCall(fn *sitter.Node) (value, bool) {
	if f.outside != nil {
		v := f.heldBy(fn)
		return v, len(v.deps) > 0
	}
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

// routeHandlerName is the name by which the code knows the handler of a route that is known
// by its form: its own name, or the name of what holds it, as in ctrl.show, Ctl.run and
// exports.ping. A function that is written in the call without a name has none.
func routeHandlerName(m *sourceModule, fn *sitter.Node) string {
	name, constructor := callableName(m, fn)
	if name == "" || constructor {
		return name
	}
	holder := fn.Parent()
	switch {
	case fn.Kind() == "method_definition":
		if holder != nil && holder.Kind() == "class_body" {
			holder = holder.Parent()
		}
	case holder != nil && holder.Kind() == "pair":
		holder = holder.Parent()
	case holder != nil && holder.Kind() == "assignment_expression":
		if left := holder.ChildByFieldName("left"); left != nil && left.Kind() == "member_expression" && dottedName(left) {
			return textNode(left, m.src)
		}
		return name
	default:
		return name
	}
	if owner := holderName(m, holder); owner != "" {
		return owner + "." + name
	}
	return name
}

// holderName is the name of a class or an object: its own, or the one it is assigned to.
func holderName(m *sourceModule, n *sitter.Node) string {
	if n == nil {
		return ""
	}
	if id := n.ChildByFieldName("name"); id != nil && (n.Kind() == "class_declaration" || n.Kind() == "class") {
		return textNode(id, m.src)
	}
	switch p := n.Parent(); {
	case p == nil:
	case p.Kind() == "variable_declarator":
		if id := p.ChildByFieldName("name"); id != nil && id.Kind() == "identifier" {
			return textNode(id, m.src)
		}
	case p.Kind() == "assignment_expression":
		if left := p.ChildByFieldName("left"); left != nil && dottedName(left) {
			return textNode(left, m.src)
		}
	}
	return ""
}

// dottedName reports a name such as exports.ping or module.exports.
func dottedName(n *sitter.Node) bool {
	for n != nil && n.Kind() == "member_expression" {
		if p := n.ChildByFieldName("property"); p == nil || p.Kind() != "property_identifier" {
			return false
		}
		n = n.ChildByFieldName("object")
	}
	return n != nil && n.Kind() == "identifier"
}

// describeHandler gives the callable of the last dispatch binding, the handler of a route
// known by its form, its name and its whole function. Its ID stays the one of its body, so
// that no ID of a record changes. A callable that a route of a known framework also has
// keeps its body: the readers of that framework look for the body there.
func describeHandler(out *analysis.AnalysisReport, name string, function analysis.Evidence) {
	if len(out.DispatchBindings) == 0 {
		return
	}
	id := out.DispatchBindings[len(out.DispatchBindings)-1].CallableID
	form := map[string]bool{}
	for _, e := range out.Entries {
		form[e.ID] = e.HTTP != nil && e.HTTP.Framework == generalFramework
	}
	shared := slices.ContainsFunc(out.DispatchBindings, func(b analysis.DispatchBinding) bool { return b.CallableID == id && !form[b.EntryID] })
	for i := range out.Callables {
		if c := &out.Callables[i]; c.ID == id {
			if c.Name == "" {
				c.Name = name
			}
			if !shared {
				c.Definition = function
			}
		}
	}
}
