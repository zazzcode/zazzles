package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// routeRegistration is one call that registers handlers: the direct form
// receiver.verb(path, ...handlers), or one verb of the chain
// receiver.route(path).verb(...handlers).verb(...handlers).
// A registration returns its receiver, so each form can stand behind others:
// receiver.use(gate).verb(path, ...handlers).
//
// In a chain the call node of a verb starts at the receiver and contains the
// handlers of every verb before it. So a reader takes the span, the evidence and
// the handlers from here, not from the call node. The start of the call node is
// right for one thing: what is registered before it runs before the whole chain.
type routeRegistration struct {
	call     *sitter.Node // the call of the verb
	verb     *sitter.Node // the name of the verb
	receiver *sitter.Node // the object that the route is registered on
	path     *sitter.Node // the path argument, nil when there is none
	route    *sitter.Node // the route(path) call of a chain, nil in the direct form
	chained  bool         // whether the call node contains other registrations
	first    uint         // index of the first handler argument of call
	row      *loopRow     // the round of the loop around the call; see rowsOf
	object   routeValue   // the route object of route({ method, path, handler })
	stages   []routeValue // the handlers where they do not stand in the call; see stagesOf
	server   *nodeServer  // the Fastify or Hapi server, nil for Express
}

// readRegistration reads a call of a known Express verb. It looks at the syntax
// only: the caller checks that the receiver is an Express application or router.
func readRegistration(src []byte, call *sitter.Node) (routeRegistration, bool) {
	reg, method := registrationMethod(src, call)
	return reg, method != ""
}

// registrationMethod returns the label with the registration so its caller
// can use both before any links in the chain change. A miss has no label.
func registrationMethod(src []byte, call *sitter.Node) (routeRegistration, string) {
	fn, verb := memberCall(call)
	if verb == nil {
		return routeRegistration{}, ""
	}
	key := verb.Utf8Text(src)
	row, ok := analysispacks.JSExpressVerbs.Get(key)
	if !ok {
		return routeRegistration{}, ""
	}
	if key != analysispacks.JSExpressUse && !startsWithPath(src, call) {
		for link := fn.ChildByFieldName("object"); ; {
			member, name := memberCall(link)
			if name == nil {
				break
			}
			if name.Utf8Text(src) == "route" {
				r := routeRegistration{call: call, verb: verb, receiver: registrationReceiver(src, member.ChildByFieldName("object")), route: link, chained: true}
				if args := namedArgs(link.ChildByFieldName("arguments")); len(args) > 0 {
					r.path = args[0]
				}
				return r, row.Method
			}
			link = member.ChildByFieldName("object")
		}
	}
	object := fn.ChildByFieldName("object")
	r := routeRegistration{call: call, verb: verb, receiver: registrationReceiver(src, object), first: 1}
	r.chained = !sameNode(r.receiver, unwrapTS(object))
	if args := r.arguments(); len(args) > 0 {
		r.path = args[0]
	}
	return r, row.Method
}

// registrationReceiver returns the object behind the direct registrations that
// stand before it: app in app.use(gate).get(path, handler). app.get(name) reads a
// setting and is no registration.
func registrationReceiver(src []byte, n *sitter.Node) *sitter.Node {
	for {
		n = unwrapTS(n)
		fn, name := memberCall(n)
		if name == nil {
			return n
		}
		key := name.Utf8Text(src)
		if _, ok := analysispacks.JSExpressVerbs.Get(key); !ok {
			return n
		}
		if key != analysispacks.JSExpressUse && len(namedArgs(n.ChildByFieldName("arguments"))) < 2 {
			return n
		}
		n = fn.ChildByFieldName("object")
	}
}

// callEvidence is the source of a registration without the calls before it in
// its statement, or the source of any other call.
func (m *sourceModule) callEvidence(kind string, call *sitter.Node) analysis.Evidence {
	if reg, ok := readRegistration(m.src, call); ok {
		return m.registrationEvidence(kind, reg)
	}
	return m.evidence(kind, call)
}

// callSpan is the place of callEvidence.
func (m *sourceModule) callSpan(call *sitter.Node) analysis.Span {
	if reg, ok := readRegistration(m.src, call); ok {
		return reg.span(m.file)
	}
	return parse.Span(m.file, call)
}

// runsBefore reports whether call runs before the registration or call at reg.
// Calls of one chain start at the same byte, so their names are compared.
func runsBefore(call, reg *sitter.Node) bool {
	if call.StartByte() != reg.StartByte() {
		return call.StartByte() < reg.StartByte()
	}
	_, a := memberCall(call)
	_, b := memberCall(reg)
	return a != nil && b != nil && a.StartByte() < b.StartByte()
}

// startsWithPath reports a call whose first argument is a literal path. It names
// its own path, also behind a route() call: in Hono, route(path, router) mounts
// a router and returns the application.
func startsWithPath(src []byte, call *sitter.Node) bool {
	args := namedArgs(call.ChildByFieldName("arguments"))
	if len(args) == 0 {
		return false
	}
	paths, dynamic, _ := pathArgs(args[0], src)
	return len(paths) > 0 && !dynamic
}

// memberCall returns the callee and the method name of a call object.name(...).
func memberCall(n *sitter.Node) (fn, name *sitter.Node) {
	if n == nil || n.Kind() != "call_expression" || n.ChildByFieldName("arguments") == nil {
		return nil, nil
	}
	fn = n.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" || fn.ChildByFieldName("object") == nil {
		return nil, nil
	}
	return fn, fn.ChildByFieldName("property")
}

// registrationAt finds the registration that a saved span names. A call that is
// no Express verb, such as one that generates endpoints, has its handlers where
// the direct form has them.
func (m *sourceModule) registrationAt(span analysis.Span) (routeRegistration, bool) {
	root := m.tree.RootNode()
	if n := parse.NodeAt(root, span.StartByte, span.EndByte); n != nil {
		r, ok := readRegistration(m.src, n)
		if !ok {
			r = routeRegistration{call: n, first: 1}
		}
		return r, true
	}
	// The span of a verb in a chain starts at its name, so no node has it.
	verb := root.NamedDescendantForByteRange(uint(span.StartByte), uint(span.StartByte)+1)
	if verb == nil || verb.Parent() == nil {
		return routeRegistration{}, false
	}
	r, ok := readRegistration(m.src, verb.Parent().Parent())
	return r, ok && r.chained && r.span(m.file) == span
}

// registrationOf is the registration of an entry. One call can make several routes, so
// the one that the entry was made with knows more than the place in the code.
func (s *moduleSet) registrationOf(m *sourceModule, e analysis.EntryPoint) (routeRegistration, bool) {
	if c := s.nodeHTTP[e.ID]; c != nil && c.registration == m && (c.route.row != nil || c.route.stages != nil) {
		return c.route, true
	}
	return m.registrationAt(e.Location.Span)
}

// span is the place of the registration: the call, or in a chain the name of
// the verb with its arguments.
func (r routeRegistration) span(file string) analysis.Span {
	span := parse.Span(file, r.call)
	if r.chained {
		at := parse.Span(file, r.verb)
		span.StartLine, span.StartByte = at.StartLine, at.StartByte
	}
	return span
}

// registrationEvidence is the source of the registration, without the other
// verbs of its chain. routeCallEvidence adds the path of a chain.
func (m *sourceModule) registrationEvidence(kind string, r routeRegistration) analysis.Evidence {
	e := m.evidence(kind, r.call)
	if r.chained {
		e.Span = r.span(m.file)
		e.Text = string(m.src[e.Span.StartByte:e.Span.EndByte])
		e.ModelText = parse.ModelSource(m.src, uint(e.Span.StartByte), uint(e.Span.EndByte), m.comments)
	}
	return e
}

// routeCallEvidence shows the route(path) call that the verb of a chain belongs
// to. The direct form has none: its registration shows the path.
func (m *sourceModule) routeCallEvidence(r routeRegistration) []analysis.Evidence {
	if r.route == nil {
		return nil
	}
	return []analysis.Evidence{m.evidence("route_registration", r.route)}
}

// arguments returns the arguments of the call, without comments and without the
// parentheses and type assertions around them.
func (r routeRegistration) arguments() []*sitter.Node {
	args := r.call.ChildByFieldName("arguments")
	if args == nil {
		return nil
	}
	out := namedArgs(args)
	for i, arg := range out {
		out[i] = unwrapTS(arg)
	}
	return out
}

// handlers returns the arguments of the call from the first handler on, as they are
// written. stagesOf gives what they mean.
func (r routeRegistration) handlers() []*sitter.Node {
	args := r.arguments()
	return args[min(int(r.first), len(args)):]
}

type stageKey struct {
	call uintptr
	row  *loopRow
}

// stagesOf returns the handlers of a registration in the order they run, each with the
// module it is written in.
func (s *moduleSet) stagesOf(m *sourceModule, r routeRegistration) []routeValue {
	if r.stages != nil || r.call == nil {
		return r.stages
	}
	key := stageKey{r.call.Id(), r.row}
	if known, ok := m.stages[key]; ok {
		return known
	}
	out := []routeValue{}
	for _, h := range r.handlers() {
		out = append(out, s.handlersOf(routeValue{m: m, n: h, row: r.row})...)
	}
	afterUnread(out)
	if len(out) > 0 {
		out[len(out)-1] = s.routeHandler(out[len(out)-1])
	}
	if m.stages == nil {
		m.stages = map[stageKey][]routeValue{}
	}
	m.stages[key] = out
	return out
}

// lastStage is the index of the last handler: first plus its position in stagesOf.
func (s *moduleSet) lastStage(m *sourceModule, r routeRegistration) uint {
	if n := uint(len(s.stagesOf(m, r))); n > 0 {
		return r.first + n - 1
	}
	return r.first
}

// stagesBefore returns the handlers of this route that run before the handler at
// an index: those of the earlier calls of the chain that match the verb,
// then the earlier arguments of the call.
func (s *moduleSet) stagesBefore(m *sourceModule, r routeRegistration, index uint) []routeValue {
	var out []routeValue
	for _, e := range r.earlier(m.src) {
		out = append(out, s.stagesOf(m, e)...)
	}
	for i, h := range s.stagesOf(m, r) {
		if r.first+uint(i) < index {
			out = append(out, h)
		}
	}
	return out
}

// earlier returns the calls of the same chain whose handlers run before this
// verb, in the order they run: earlier calls of all and of the same verb. A call
// of another verb never runs for this one, and a later call runs after it.
func (r routeRegistration) earlier(src []byte) []routeRegistration {
	if r.route == nil {
		return nil
	}
	var out []routeRegistration
	verb := r.verb.Utf8Text(src)
	for link := r.call; ; {
		link = link.ChildByFieldName("function").ChildByFieldName("object")
		if sameNode(link, r.route) {
			slices.Reverse(out)
			return out
		}
		_, name := memberCall(link)
		if text := name.Utf8Text(src); (text == "all" || text == verb) && !startsWithPath(src, link) {
			e := r
			e.call, e.verb, e.stages = link, name, nil
			out = append(out, e)
		}
	}
}

// routeObjectGaps reports each route(path) call on an Express receiver whose
// handlers are not all read: its path is not literal, or the route object is kept
// for later use instead of being chained to the end. expanded holds the calls
// whose path a literal table gave. A file is reported once, also when it is
// selected and mounted. It also reports a call app[verb](path, handler), whose verb
// is not read.
func (s *moduleSet) routeObjectGaps(out *analysis.AnalysisReport, m *sourceModule, expanded map[uintptr]bool) {
	if s.routeObjects[m.file] {
		return
	}
	s.routeObjects[m.file] = true
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		if fn := call.ChildByFieldName("function"); fn != nil && fn.Kind() == "subscript_expression" {
			if len(namedArgs(call.ChildByFieldName("arguments"))) > 1 || callHasSpread(call) {
				if !expanded[call.Id()] && m.behindReceiver(call, fn.ChildByFieldName("object")) {
					addGap(out, analysis.Gap{Kind: "dynamic_registration_unresolved", Detail: "the verb of the registration is not a name in the code", At: parse.Span(m.file, call)})
				}
			}
			return
		}
		fn, name := memberCall(call)
		if name == nil || name.Utf8Text(m.src) != "route" {
			return
		}
		receiver := registrationReceiver(m.src, fn.ChildByFieldName("object"))
		if receiver.Kind() != "identifier" || !receiverUsable(m, call, receiver.Utf8Text(m.src)) {
			return
		}
		end := call
		for {
			member := end.Parent()
			if member == nil || member.Kind() != "member_expression" || member.Parent().Kind() != "call_expression" {
				break
			}
			end = member.Parent()
		}
		var path *sitter.Node
		if args := namedArgs(call.ChildByFieldName("arguments")); len(args) > 0 {
			path = args[0]
		}
		paths, _, _ := pathArgs(path, m.src)
		switch {
		case end != call && len(paths) == 0:
			if !expanded[call.Id()] {
				out.Gaps = append(out.Gaps, analysis.Gap{Kind: "dynamic_path", Detail: "path of the route chain is not a string literal starting with /", At: parse.Span(m.file, call)})
			}
		case !valueUnused(end):
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "route_object_unresolved", Detail: "the route object is stored, passed or returned; handlers added to it later are not read", At: parse.Span(m.file, call)})
		}
	})
}

// registrationGap reports a registration on an Express receiver that gives no
// route: its path is not read, a loop makes it, or it stands behind a call that
// is no registration. A call is reported once, also when its file is selected and
// mounted.
func (s *moduleSet) registrationGap(out *analysis.AnalysisReport, m *sourceModule, reg routeRegistration) {
	use := reg.verb.Utf8Text(m.src) == analysispacks.JSExpressUse
	spread := callHasSpread(reg.call)
	if reg.route != nil || !use && len(reg.arguments()) < 2 && !spread {
		return
	}
	loop := inLoop(reg.call, m.src)
	if use && !loop && !spread {
		if _, path := s.usePath(m, reg.call); path == noPath || len(reg.arguments()) < 2 {
			return // middleware for every path
		}
	}
	if !m.behindReceiver(reg.call, reg.receiver) {
		return
	}
	gap := analysis.Gap{Kind: "dynamic_path", Detail: "path is not a string literal starting with /", At: reg.span(m.file)}
	switch {
	case loop:
		gap.Kind, gap.Detail = "dynamic_registration_unresolved", "the list of the loop, or what a round takes from it, is not read"
	case reg.receiver.Kind() != "identifier":
		gap.Kind, gap.Detail = "dynamic_registration_unresolved", "the registration stands behind a call that is not read"
	}
	addGap(out, gap)
}

func addGap(out *analysis.AnalysisReport, gap analysis.Gap) {
	if !slices.ContainsFunc(out.Gaps, func(g analysis.Gap) bool { return g.Kind == gap.Kind && g.At == gap.At }) {
		out.Gaps = append(out.Gaps, gap)
	}
}

// behindReceiver reports that the calls in front of a registration start at a
// verified receiver or at the call that makes one: app.disable(name).get(path, h).
// What app.get(name) returns is a setting.
func (m *sourceModule) behindReceiver(call, n *sitter.Node) bool {
	for {
		n = registrationReceiver(m.src, n)
		fn, name := memberCall(n)
		switch {
		case n.Kind() == "identifier":
			return receiverUsable(m, call, n.Utf8Text(m.src))
		case n.Kind() == "call_expression" && expressConstructor(m, n.ChildByFieldName("function")):
			return true
		case name == nil || name.Utf8Text(m.src) == "get":
			return false
		}
		n = fn.ChildByFieldName("object")
	}
}

type usePathKind int

const (
	noPath     usePathKind = iota // the arguments are middleware
	readPath                      // a literal path, or a list of them
	unreadPath                    // a path whose text is not read
)

type usePathResult struct {
	path string
	kind usePathKind
}

// unwrappedArgs returns the arguments without comments, parentheses and TypeScript
// assertions.
func unwrappedArgs(call *sitter.Node) []*sitter.Node {
	args := namedArgs(call.ChildByFieldName("arguments"))
	for i, arg := range args {
		args[i] = unwrapTS(arg)
	}
	return args
}

// usePath reads the path of a use call. In front of other arguments, everything
// that is not known to be middleware counts as a path that is not read.
func (s *moduleSet) usePath(m *sourceModule, call *sitter.Node) (string, usePathKind) {
	if r, ok := m.usePaths[call.Id()]; ok {
		return r.path, r.kind
	}
	r := usePathResult{}
	if args := unwrappedArgs(call); len(args) > 0 {
		text, literal := pathLiteral(args[0], m.src)
		switch {
		case literal && (strings.HasPrefix(text, "/") || text == "*"):
			r = usePathResult{text, readPath}
		case literal:
			r.kind = unreadPath
		case args[0].Kind() == "array":
			if paths, dynamic, _ := pathArgs(args[0], m.src); len(paths) > 0 && !dynamic {
				r.kind = readPath
			} else if !s.isMiddlewareArray(m, args[0]) {
				r.kind = unreadPath
			}
		case len(args) > 1 && !s.isMiddleware(m, args[0], 0):
			r.kind = unreadPath
		}
	}
	if m.usePaths == nil {
		m.usePaths = map[uintptr]usePathResult{}
	}
	m.usePaths[call.Id()] = r
	return r.path, r.kind
}

// An array before a router can hold paths. It establishes a pathless mount
// only when it is nonempty and every element is known middleware.
func (s *moduleSet) isMiddlewareArray(m *sourceModule, array *sitter.Node) bool {
	items := namedArgs(array)
	for _, item := range items {
		if !s.isMiddleware(m, item, 0) {
			return false
		}
	}
	return len(items) > 0
}

// isMiddleware reports an expression that is known to be a function: one of the
// project, what a call of one returns, or middleware of a package that this
// analysis knows. Another package call can make a path: config.get('adminPath').
func (s *moduleSet) isMiddleware(m *sourceModule, n *sitter.Node, depth int) bool {
	n = unwrapTS(n)
	if n == nil || depth > 4 {
		return false
	}
	if isFunction(n) || n.Kind() == "function_declaration" || transportMiddleware(m, n) {
		return true
	}
	if slices.ContainsFunc(s.chainItems(m, n, n), func(item chainItem) bool { return item.kind == chainAuth }) {
		return true
	}
	switch n.Kind() {
	case "call_expression":
		for _, f := range s.functionsOf(m, n.ChildByFieldName("function")) {
			for _, r := range returnedValues(f.n) {
				if s.isMiddleware(f.m, r, depth+1) {
					return true
				}
			}
		}
	case "identifier", "member_expression":
		if len(s.functionsOf(m, n)) > 0 {
			return true
		}
		for _, r := range s.resolveRefs(m, n, nil, 0) {
			if r.n.Kind() == "call_expression" && s.isMiddleware(r.m, r.n, depth+1) {
				return true
			}
		}
	}
	return false
}

// returnedValues lists what a function returns itself.
func returnedValues(fn *sitter.Node) []*sitter.Node {
	body := fn.ChildByFieldName("body")
	if body == nil {
		return nil
	}
	if body.Kind() != "statement_block" {
		return []*sitter.Node{body}
	}
	var out []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n.Kind() == "return_statement" && n.NamedChildCount() > 0 {
			out = append(out, n.NamedChild(0))
			return
		}
		if n != body && scopeFunction(n) {
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	return out
}

// inLoop reports a statement of a loop, or of the function that forEach or map gets.
func inLoop(n *sitter.Node, src []byte) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "for_statement", "for_in_statement", "while_statement", "do_statement":
			return true
		case "function_declaration", "method_definition":
			return false
		}
		if isFunction(p) {
			_, name := memberCall(p.Parent().Parent())
			return name != nil && (name.Utf8Text(src) == analysispacks.JSForEach || name.Utf8Text(src) == analysispacks.JSMap)
		}
	}
	return false
}

// valueUnused reports an expression whose value no other code receives.
func valueUnused(n *sitter.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "parenthesized_expression", "sequence_expression", "binary_expression", "ternary_expression", "unary_expression":
		default:
			return p.Kind() == "expression_statement"
		}
	}
	return false
}
