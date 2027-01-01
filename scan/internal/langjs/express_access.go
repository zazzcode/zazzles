package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Express entry access (lane decision D-2). Authentication is established by a
// closed list of library contracts on the middleware chain of the route, never
// by a name:
//
//   - express-jwt: the default export and `expressjwt` (documented as the
//     middleware that rejects a request without a valid token, with 401).
//   - passport: `passport.authenticate(strategy, options)` (documented as the
//     middleware that authenticates a request).
//   - express-openid-connect: `requiresAuth()` (documented as the middleware
//     that requires an authenticated session).
//
// A local function that returns one of these calls counts. A local middleware
// that ends the response on one branch and calls next() on another is recorded
// as unresolved with a gap; this scanner does not decide what its condition
// checks (the authorization family lists it as a guard).
var authMiddlewareContracts = map[string]map[string]bool{
	"express-jwt":            {"default": true, "expressjwt": true},
	"passport":               {"authenticate": true},
	"express-openid-connect": {"requiresAuth": true},
}

const maxAuthWrapperDepth = 3

// expressAccess builds the EntryAccess record of one Express route
// registration, for its handler at argument index stage. rel is the route path
// relative to the registering receiver; mounts are the router mount calls
// (outermost first) that carry the route. A pattern, and a path that the call
// does not write as text, are unknownPath: the code can change what a name, a
// member, an import or a row holds, so a use call with a path perhaps covers
// the route.
func (s *moduleSet) expressAccess(m *sourceModule, reg routeRegistration, stage uint, rel string, context []analysis.Evidence) analysis.EntryAccess {
	if reg.path != nil && !writtenPath(m, reg.path) { // a mount without a path keeps the rel it is given
		rel = unknownPath
	}
	return s.accessOf(m, reg.call, reg.receiver, rel, context, 0, 0, s.stagesBefore(m, reg, stage))
}

// expressAccessFor is expressAccess with the middleware arguments of the
// registration call given as the range [from, to). A mount (app.use) passes
// the arguments that precede the middleware it asks about.
func (s *moduleSet) expressAccessFor(m *sourceModule, call *sitter.Node, receiver, rel string, context []analysis.Evidence, from, to uint) analysis.EntryAccess {
	return s.expressAccessForNodes(m, call, receiver, rel, context, from, to, nil)
}

// unknownPath stands for the path of a route that is a regular expression, or that the
// registering call does not write: no path of a middleware is known to cover it.
const unknownPath = ""

// plainRoute reports route text that Express reads as it is written, behind the path of a
// use call: letters, digits, / - _ . ~ %, a :name (with ? at the end of the text) and *.
// Anything else can make it a pattern, such as /admin/?x, which also matches /adminx; then
// the text of the use path does not say that it covers the route.
func plainRoute(text string) bool {
	word := func(c byte) bool {
		return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
	}
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == ':':
			j := i + 1
			for j < len(text) && word(text[j]) {
				j++
			}
			if j == i+1 {
				return false // a : without a name
			}
			if j < len(text) && text[j] == '?' {
				if j+1 < len(text) {
					return false // an optional name before more text
				}
				j++
			}
			i = j - 1
		case word(c) || strings.IndexByte("/-.~%*", c) >= 0:
		default:
			return false
		}
	}
	return true
}

// writtenPath reports a path argument that is text in the call itself: a string, a
// template without a value, a list of them, or a condition between two such paths.
func writtenPath(m *sourceModule, path *sitter.Node) bool {
	if path = unwrapTS(path); path != nil && path.Kind() == "ternary_expression" {
		return writtenPath(m, path.ChildByFieldName("consequence")) && writtenPath(m, path.ChildByFieldName("alternative"))
	}
	paths, dynamic, matched := pathArgs(path, m.src)
	return matched && !dynamic && len(paths) > 0
}

// expressAccessForNodes also reads extra middleware arguments, such as those of earlier registrations of the same method and path.
func (s *moduleSet) expressAccessForNodes(m *sourceModule, call *sitter.Node, receiver, rel string, context []analysis.Evidence, from, to uint, extra []routeValue) analysis.EntryAccess {
	return s.accessOf(m, call, nil, rel, context, from, to, extra, receiver)
}

// accessOf is expressAccessForNodes for the route that a registration on the name on makes.
func (s *moduleSet) accessOf(m *sourceModule, call, on *sitter.Node, rel string, context []analysis.Evidence, from, to uint, extra []routeValue, name ...string) analysis.EntryAccess {
	receiver := textNode(on, m.src)
	if len(name) > 0 {
		receiver = name[0]
	}
	access := analysis.EntryAccess{Authentication: analysis.AccessNone, Sources: []analysis.Evidence{}}
	var required []analysis.Evidence
	var guarded []analysis.Evidence
	var gaps []analysis.Gap

	note := func(item chainItem) {
		switch item.kind {
		case chainPerhaps:
			guarded = append(guarded, item.evidence...)
			gaps = append(gaps, analysis.Gap{Kind: uncertainGuard, Detail: "There is more than one way to read whether this middleware runs before this route: a condition, several routers in one call, a path pattern, or the route's path is not written as text in the call", At: item.evidence[0].Span})
		case chainAuth:
			required = append(required, item.evidence...)
		case chainGuard:
			guarded = append(guarded, item.evidence...)
			gaps = append(gaps, analysis.Gap{Kind: "access_guard_unmodeled", Detail: "A local middleware ends the response on one branch and calls next() on another; its condition is not modeled as an authentication contract", At: item.evidence[0].Span})
		case chainPattern:
			guarded = append(guarded, item.evidence...)
			gaps = append(gaps, analysis.Gap{Kind: "middleware_mount_unresolved", Detail: "Middleware mounted on a path pattern; whether it covers this route requires a framework path model", At: item.evidence[0].Span})
		}
	}

	// The mount that carries this route, then the earlier app.use calls that
	// guard it (guard_order.go), then the route call's own middleware arguments.
	if mm, mount, router, credited := s.creditedMount(context, m, on); mount.call != nil {
		unread := s.firstUnread(mm, mount.call)
		for _, item := range s.useChain(mm, mount.call, "", true) {
			if credited && item.arg < router && item.arg < unread {
				note(item)
			} else {
				note(item.perhaps()) // it stands behind the router or a part that is not read, or the call is not read in one way
			}
		}
	}
	for _, use := range s.usesBefore(m, call, receiver) {
		for _, item := range s.useChain(m, use.call, rel, false) {
			note(item)
		}
	}
	for _, use := range s.usesPerhapsBefore(m, call, receiver) {
		for _, item := range s.useChain(m, use.call, rel, false) {
			if len(item.evidence) > 0 {
				guarded = append(guarded, item.evidence...)
				gaps = append(gaps, analysis.Gap{Kind: uncertainGuard, Detail: "Middleware is registered in a condition or in a function; whether it runs before this route is not known", At: item.evidence[0].Span})
			}
		}
	}
	if args := call.ChildByFieldName("arguments"); args != nil {
		for i := from; i < to && i < args.NamedChildCount(); i++ {
			for _, item := range s.chainItems(m, args.NamedChild(i), call) {
				note(item)
			}
		}
	}

	for _, at := range extra {
		items := s.chainItems(at.m, at.n, call)
		for _, item := range items {
			if at.partly || at.named {
				item = item.perhaps()
			}
			note(item)
		}
		if len(items) > 0 || s.hasBody(at) {
			continue
		}
		for _, way := range s.everyHandler(at) { // more than one way to read it
			for _, item := range s.chainItems(way.m, way.n, call) {
				note(item.perhaps())
			}
		}
	}
	switch {
	case len(required) > 0:
		access.Authentication = analysis.AccessRequired
		access.Sources = required
		for _, ev := range required {
			if ev.Kind == accessRejectsAll {
				access.RejectsAll = true
			}
		}
	case len(guarded) > 0:
		access.Authentication = analysis.AccessUnresolved
		access.Sources = guarded
		access.Gaps = gaps
	}
	return access
}

// firstUnread is the place from which the arguments of a mounting call stand behind a part
// that is not read: a spread, or a call that is not a listed login. What that part hands
// on is not known, perhaps the router itself, so a login behind it perhaps runs after the
// routes of the router. A list is read as its elements, as Express reads it.
func (s *moduleSet) firstUnread(m *sourceModule, call *sitter.Node) int {
	args := unwrappedCallArgs(call)
	for i, arg := range args {
		if arg.Kind() == "array" && slices.ContainsFunc(namedArgs(arg), func(e *sitter.Node) bool { return s.unreadPart(m, unwrapTS(e)) }) {
			return i
		}
		if s.unreadPart(m, arg) {
			return i + 1
		}
	}
	return len(args)
}

// unreadPart reports a spread, or a call that is not a listed login.
func (s *moduleSet) unreadPart(m *sourceModule, n *sitter.Node) bool {
	switch n.Kind() {
	case "spread_element":
		return true
	case "call_expression":
		_, login := s.authMiddleware(m, n, 0)
		return !login
	}
	return false
}

// uncertainGuard is the gap of a login that stands before a route and perhaps does
// not run.
const uncertainGuard = "access_guard_uncertain"

// perhapsOpen reports an entry without a login, or with one that perhaps does not run.
func perhapsOpen(access analysis.EntryAccess) bool {
	return access.Authentication == analysis.AccessNone || access.Authentication == analysis.AccessUnresolved && len(access.Gaps) > 0 &&
		!slices.ContainsFunc(access.Gaps, func(g analysis.Gap) bool { return g.Kind != uncertainGuard })
}

type chainKind int

const (
	chainNone chainKind = iota
	chainAuth
	chainGuard
	chainPattern
	chainPerhaps // it stands before the route, and perhaps does not run
)

type chainItem struct {
	kind     chainKind
	evidence []analysis.Evidence
	arg      int // the place of its argument in a mounting call
}

func (i chainItem) perhaps() chainItem {
	if i.kind != chainNone {
		i.kind = chainPerhaps
	}
	return i
}

// useChain returns the chain items of one app.use or router mount call. With
// unconditional set the mount path always applies (the route was reached
// through it). Otherwise the literal path must cover rel.
func (s *moduleSet) useChain(m *sourceModule, use *sitter.Node, rel string, unconditional bool) []chainItem {
	args := unwrappedArgs(use)
	first := 0
	kind := chainAuth // the kind a covering mount keeps; pattern mounts downgrade it
	path, read := s.usePath(m, use)
	switch {
	case read == unreadPath && !unconditional:
		// Middleware of a path that is not read is never credited to another path.
		return nil
	case path != "":
		first = 1
		if !unconditional {
			switch {
			case path == rel:
				// The same pattern text matches the same requests.
			case path != "/" && rel == unknownPath:
				kind = chainPerhaps
			case strings.ContainsAny(path, "*:?()+[]"):
				prefix := path
				for i, c := range path {
					if strings.ContainsRune("*:?()+[]", c) {
						prefix = path[:i]
						break
					}
				}
				if prefix != "" && !strings.HasPrefix(rel, prefix) {
					return nil
				}
				kind = chainPattern
			case path != "/" && rel != path && !strings.HasPrefix(rel, strings.TrimRight(path, "/")+"/"):
				return nil
			case path != "/" && !plainRoute(rel[len(strings.TrimRight(path, "/")):]):
				// The text starts with the use path, and the rest is perhaps a pattern.
				kind = chainPerhaps
			}
		}
	case read == readPath:
		// A path array is not modeled; a middleware behind it is unresolved.
		first = 1
		kind = chainPattern
	}
	var out []chainItem
	for i, arg := range args[first:] {
		for _, item := range s.chainItems(m, arg, use) {
			item.arg = first + i
			switch {
			case kind == chainPerhaps:
				item = item.perhaps()
			case item.kind == chainAuth && kind == chainPattern:
				item.kind = chainPattern
			}
			if item.kind == chainAuth {
				item.evidence = append([]analysis.Evidence{m.callEvidence("access_registration", use)}, item.evidence...)
			}
			out = append(out, item)
		}
	}
	return out
}

// chainItems classifies one middleware argument (an array contributes each
// element).
func (s *moduleSet) chainItems(m *sourceModule, arg, registration *sitter.Node) []chainItem {
	if arg == nil {
		return nil
	}
	if arg.Kind() == "array" {
		var out []chainItem
		for i := uint(0); i < arg.NamedChildCount(); i++ {
			out = append(out, s.chainItems(m, arg.NamedChild(i), registration)...)
		}
		return out
	}
	if evidence, ok := s.authMiddleware(m, arg, 0); ok {
		return []chainItem{{kind: chainAuth, evidence: append([]analysis.Evidence{m.evidence("access_middleware", arg)}, evidence...)}}
	}
	if arg.Kind() == "identifier" && !shadowed(arg, arg.Utf8Text(m.src), m.src) && !bindingReassigned(m, arg.Utf8Text(m.src)) {
		// A constant bound to a listed middleware call.
		if v := unwrapTS(topVariable(m, arg.Utf8Text(m.src))); v != nil {
			if evidence, ok := s.authMiddleware(m, v, 0); ok {
				return []chainItem{{kind: chainAuth, evidence: append([]analysis.Evidence{m.evidence("access_middleware", arg)}, evidence...)}}
			}
		}
	}
	if s.respondsOrContinues(m, arg) {
		return []chainItem{{kind: chainGuard, evidence: []analysis.Evidence{m.evidence("access_middleware", arg)}}}
	}
	return nil
}

// authMiddleware reports whether n is a call of a listed authentication
// contract, directly or through local functions that return one.
func (s *moduleSet) authMiddleware(m *sourceModule, n *sitter.Node, depth int) ([]analysis.Evidence, bool) {
	if n == nil || n.Kind() != "call_expression" || depth > maxAuthWrapperDepth {
		return nil, false
	}
	fn := n.ChildByFieldName("function")
	if fn == nil {
		return nil, false
	}
	switch fn.Kind() {
	case "identifier":
		name := fn.Utf8Text(m.src)
		if shadowed(n, name, m.src) {
			return nil, false
		}
		if imp, ok := m.imports[name]; ok && authContract(imp.module, imp.name) {
			return libraryCallEvidence(m, n, imp.module), true
		}
	case "member_expression":
		obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj != nil && prop != nil && obj.Kind() == "identifier" && !shadowed(n, obj.Utf8Text(m.src), m.src) {
			if imp, ok := m.imports[obj.Utf8Text(m.src)]; ok && (imp.name == "default" || imp.name == "*") && authContract(imp.module, prop.Utf8Text(m.src)) && !bindingReassigned(m, obj.Utf8Text(m.src)) {
				return libraryCallEvidence(m, n, imp.module), true
			}
		}
	default:
		return nil, false
	}
	if args := n.ChildByFieldName("arguments"); args != nil && args.NamedChildCount() > 0 {
		// A wrapper call with arguments is not followed: the argument could
		// select a different middleware.
		return nil, false
	}
	name := fn.Utf8Text(m.src)
	if shadowed(n, strings.Split(name, ".")[0], m.src) {
		return nil, false
	}
	target, wrapper := s.resolve(m, name)
	if target == nil || wrapper == nil || !isFunction(wrapper) && wrapper.Kind() != "function_declaration" {
		return nil, false
	}
	returned := returnedCall(wrapper)
	if returned == nil {
		return nil, false
	}
	evidence, ok := s.authMiddleware(target, returned, depth+1)
	if !ok {
		return nil, false
	}
	return evidence, true
}

// accessRejectsAll is the evidence kind of a listed middleware call that can
// accept no request.
const accessRejectsAll = "access_rejects_all"

// libraryCallEvidence is the evidence of a listed authentication call. An
// express-jwt middleware verifies a token against its `secret` option (README,
// "Options": "the secret for HMAC algorithms, or the PEM encoded public key").
// When that option is computed inline from a random source each time the
// middleware is built, no signer holds the value, so no token verifies and the
// middleware rejects every request. That is recorded as a second evidence.
func libraryCallEvidence(m *sourceModule, call *sitter.Node, module string) []analysis.Evidence {
	out := []analysis.Evidence{m.evidence("access_library_call", call)}
	if module != "express-jwt" {
		return out
	}
	opts := objectOf(m, firstArg(call.ChildByFieldName("arguments")))
	if opts == nil {
		return out
	}
	secret := property(opts, "secret", m.src)
	if secret == nil || !inlineRandom(m, secret) {
		return out
	}
	ev := m.evidence(accessRejectsAll, secret)
	ev.ModelText = "The verification secret is a fresh random value each time this middleware is built, so no token verifies and every request is rejected."
	return append(out, ev)
}

// inlineRandom reports whether an expression calls Math.random or a random
// generator of node:crypto on every evaluation. A call under ||, ??, && or a
// conditional expression is a fallback: with the other operand set, the value
// is not random, so it is not counted.
func inlineRandom(m *sourceModule, n *sitter.Node) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if x == nil || found || isFunction(x) || x.Kind() == "ternary_expression" {
			return
		}
		if x.Kind() == "binary_expression" {
			if op := x.ChildByFieldName("operator"); op != nil {
				switch op.Kind() {
				case "||", "&&", "??":
					return
				}
			}
		}
		if x.Kind() == "call_expression" {
			if fn := x.ChildByFieldName("function"); fn != nil {
				switch fn.Kind() {
				case "member_expression":
					obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
					if obj != nil && prop != nil && obj.Kind() == "identifier" && !shadowed(x, obj.Utf8Text(m.src), m.src) {
						name, member := obj.Utf8Text(m.src), prop.Utf8Text(m.src)
						if _, imported := m.imports[name]; name == analysispacks.JSMath && member == analysispacks.JSMathRandom && !imported {
							found = true
						}
						if imp, ok := m.imports[name]; ok && cryptoModule(imp.module) && randomGenerators[member] {
							found = true
						}
					}
				case "identifier":
					if imp, ok := m.imports[fn.Utf8Text(m.src)]; ok && cryptoModule(imp.module) && randomGenerators[imp.name] && !shadowed(x, fn.Utf8Text(m.src), m.src) {
						found = true
					}
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return found
}

var randomGenerators = map[string]bool{"randomBytes": true, "randomUUID": true, "randomInt": true}

func cryptoModule(module string) bool { return module == "crypto" || module == "node:crypto" }

func authContract(module, name string) bool {
	names := authMiddlewareContracts[module]
	return names != nil && names[name]
}

// returnedCall returns the call expression a function returns as its whole
// result: an arrow with an expression body, or a block that is one return.
func returnedCall(fn *sitter.Node) *sitter.Node {
	body := fn.ChildByFieldName("body")
	if body == nil {
		return nil
	}
	if body.Kind() == "call_expression" {
		return body
	}
	if body.Kind() == "parenthesized_expression" && body.NamedChildCount() == 1 {
		inner := body.NamedChild(0)
		if inner.Kind() == "as_expression" && inner.NamedChildCount() > 0 {
			inner = inner.NamedChild(0)
		}
		if inner.Kind() == "call_expression" {
			return inner
		}
	}
	if body.Kind() == "statement_block" && body.NamedChildCount() == 1 {
		r := body.NamedChild(0)
		if r.Kind() == "return_statement" && r.NamedChildCount() == 1 && r.NamedChild(0).Kind() == "call_expression" {
			return r.NamedChild(0)
		}
	}
	return nil
}

var responseEnders = map[string]bool{"send": true, "json": true, "end": true, "sendStatus": true, "redirect": true, "sendFile": true, "render": true}

// respondsOrContinues reports whether arg resolves to a local middleware that
// ends the response on one branch and calls next() on another.
func (s *moduleSet) respondsOrContinues(m *sourceModule, arg *sitter.Node) bool {
	if arg == nil || (arg.Kind() != "identifier" && arg.Kind() != "member_expression" && arg.Kind() != "call_expression" && !isFunction(arg)) {
		return false
	}
	hm, body, _, gaps := s.handler(m, arg)
	if body == nil || len(gaps) > 0 || body.Parent() == nil {
		return false
	}
	params := plainParameters(body.Parent(), hm.src)
	if len(params) != 3 {
		return false
	}
	res, next := params[1], params[2]
	ends, continues := false, false
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil || (n != body && isFunction(n)) {
			return
		}
		if n.Kind() == "call_expression" {
			fn := n.ChildByFieldName("function")
			args := n.ChildByFieldName("arguments")
			if fn != nil && fn.Kind() == "identifier" && fn.Utf8Text(hm.src) == next && args != nil && args.NamedChildCount() == 0 {
				continues = true
			}
			if fn != nil && fn.Kind() == "member_expression" {
				if prop := fn.ChildByFieldName("property"); prop != nil && responseEnders[prop.Utf8Text(hm.src)] && chainRoot(fn, hm.src) == res {
					ends = true
				}
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	return ends && continues
}

// chainRoot returns the identifier at the base of a member/call chain.
func chainRoot(n *sitter.Node, src []byte) string {
	for n != nil {
		switch n.Kind() {
		case "identifier":
			return n.Utf8Text(src)
		case "member_expression":
			n = n.ChildByFieldName("object")
		case "call_expression":
			n = n.ChildByFieldName("function")
		default:
			return ""
		}
	}
	return ""
}

// expressEntryAccess returns the D-2 access record of an HTTP entry. For an
// Express entry whose chain holds no listed authentication middleware and no
// guard-like local middleware (authentication none) the report stores no
// record, so the serialized report of such an entry is the one the scanner
// produced before D-2; this function reads that absence as none. Entries of
// other frameworks have no access record (ok is false).
func expressEntryAccess(e analysis.EntryPoint) (analysis.EntryAccess, bool) {
	if e.Access != nil {
		return *e.Access, true
	}
	if e.HTTP != nil && e.HTTP.Framework == "express" && e.HTTP.Method != "USE" {
		return analysis.EntryAccess{Authentication: analysis.AccessNone, Sources: []analysis.Evidence{}}, true
	}
	return analysis.EntryAccess{}, false
}

// receiverUsable reports whether name is a verified Express receiver at call:
// not shadowed, or a parameter that every call of its declaring function binds
// (the rule route analysis uses for the same receiver).
func receiverUsable(m *sourceModule, call *sitter.Node, name string) bool {
	return m.receivers[name] && (!shadowed(call, name, m.src) || parameterReceiver(m, call, name))
}
