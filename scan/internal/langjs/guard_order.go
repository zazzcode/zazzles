package langjs

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// What guards an Express route: a registration on the same application or router
// that runs before it, or one on a receiver that mounts this router, before the
// mount. Two receivers of one file have nothing to do with each other otherwise.

// receiverPlace is a receiver where a module makes it, and the call through which
// code works on it: the call itself, or for a parameter the call that passes the
// receiver to the function.
type receiverPlace struct {
	object string        // file and name of the receiver
	in     *sourceModule // the module of at
	at     *sitter.Node
	fn     *sitter.Node // the function that gets the receiver as a parameter
}

func placeOf(m *sourceModule, name string, at, fn *sitter.Node) receiverPlace {
	return receiverPlace{m.file + ":" + name, m, at, fn}
}

// receiverPlaces lists what the receiver name means at call. It is empty when the
// name is no verified receiver there.
func receiverPlaces(m *sourceModule, call *sitter.Node, name string) []receiverPlace {
	if !m.receivers[name] {
		return nil
	}
	for _, d := range defsOf(m, call, name) {
		at := d.at
		if d.param != nil {
			if at = d.param; parameterPatterns(d.param)[d.index].Kind() == "identifier" {
				return parameterReceivers(m, call, name)
			}
		}
		if at != nil && d.imp == nil && (d.param != nil || enclosingFunction(at) != nil || at.Parent().Kind() == "for_in_statement") {
			// A variable of a function, or a name taken out of something, as in
			// function setup({ app }). Which receiver it is, is not read; it is the same
			// one wherever this name is meant.
			return []receiverPlace{placeOf(m, fmt.Sprintf("%s:%d", name, at.StartByte()), call, nil)}
		}
	}
	return []receiverPlace{placeOf(m, name, call, nil)}
}

// receiverCall is one use call on a verified receiver.
type receiverCall struct {
	call   *sitter.Node
	places []receiverPlace
}

func (c receiverCall) start() uint {
	if c.call == nil {
		return 0
	}
	return c.call.StartByte()
}

// useCalls lists the use calls of the module, in the order of the walk.
func (m *sourceModule) useCalls() []receiverCall {
	if m.usesRead {
		return m.uses
	}
	m.usesRead = true
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		fn, name := memberCall(call)
		if name == nil || name.Utf8Text(m.src) != "use" {
			return
		}
		on := registrationReceiver(m.src, fn.ChildByFieldName("object"))
		receiver := on.Utf8Text(m.src)
		if d := on.Parent(); on.Kind() == "call_expression" {
			// const r = express.Router().use(login)
			for d != nil && d.Kind() != "variable_declarator" && d.Kind() != "statement_block" {
				d = d.Parent()
			}
			if d != nil && d.Kind() == "variable_declarator" {
				receiver = textNode(d.ChildByFieldName("name"), m.src)
			}
		}
		if places := receiverPlaces(m, call, receiver); len(places) > 0 {
			m.uses = append(m.uses, receiverCall{call, places})
		}
	})
	return m.uses
}

// mountsOf lists the use calls that get the named router, in any argument. read is
// false when the router has a use that is not read here: it can be one more mount.
func (s *moduleSet) mountsOf(m *sourceModule, router string) (mounts []receiverCall, read bool) {
	if m.mounts == nil {
		m.mounts, m.unreadUses = map[string][]receiverCall{}, map[string]bool{}
		uses := map[uintptr]receiverCall{}
		for _, use := range m.useCalls() {
			uses[use.call.Id()] = use
		}
		seen := map[string]bool{}
		for name := range m.receivers {
			for _, id := range m.identifiers(name) {
				use, mounted := mountAround(id, uses)
				places := receiverPlaces(m, id, name)
				plain := len(places) == 0 || mounted || s.plainUse(m, id, nil)
				for _, p := range places {
					if key := fmt.Sprintf("%s in %d", p.object, use.start()); mounted && !seen[key] {
						seen[key] = true
						m.mounts[p.object] = append(m.mounts[p.object], use)
					}
					if !plain {
						m.unreadUses[p.object] = true
					}
				}
			}
		}
	}
	return m.mounts[router], !m.unreadUses[router]
}

// identifiers lists the identifiers with a text, in the order of the source.
func (m *sourceModule) identifiers(text string) []*sitter.Node {
	if m.identNodes == nil {
		m.identNodes = map[string][]*sitter.Node{}
		walkNodes(m.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier" {
				m.identNodes[n.Utf8Text(m.src)] = append(m.identNodes[n.Utf8Text(m.src)], n)
			}
		})
	}
	return m.identNodes[text]
}

// mountAround returns the use call that has the identifier in its arguments.
func mountAround(id *sitter.Node, uses map[uintptr]receiverCall) (receiverCall, bool) {
	for p := id.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "arguments" {
			if use, ok := uses[p.Parent().Id()]; ok {
				return use, true
			}
		}
	}
	return receiverCall{}, false
}

// plainUse reports a use of the router by name that is surely no mount: a
// registration on it, its declaration, a type, and a call that passes it to a function in
// which each use is plain too. Everything else can be a mount that is not read, also
// admin.listen(80) and an export: another file can mount the router. seen holds the
// functions that are already being read.
func (s *moduleSet) plainUse(m *sourceModule, id *sitter.Node, seen map[string]bool) bool {
	p := id.Parent()
	switch p.Kind() {
	case "member_expression":
		// The result of a registration is the router again. So the chain of
		// registrations has to be a statement: r.get('/a', h).listen(80) opens it.
		for p.Kind() == "member_expression" {
			call := p.Parent()
			if call.Kind() != "call_expression" || !sameNode(call.ChildByFieldName("function"), p) || !registersOn(textNode(p.ChildByFieldName("property"), m.src)) {
				return false
			}
			p = call.Parent()
		}
		return p.Kind() == "expression_statement"
	case "variable_declarator":
		declaration := p.Parent()
		return sameNode(p.ChildByFieldName("name"), id) && (declaration == nil || declaration.Parent() == nil || declaration.Parent().Kind() != "export_statement")
	case "assignment_expression":
		return sameNode(p.ChildByFieldName("left"), id)
	case "arrow_function":
		return sameNode(p.ChildByFieldName("parameter"), id)
	case "formal_parameters", "required_parameter", "optional_parameter", "import_specifier", "import_clause", "expression_statement", "type_query":
		return true
	case "arguments":
		call := p.Parent()
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "identifier" || callHasSpread(call) {
			return false
		}
		index := slices.IndexFunc(namedArgs(p), func(arg *sitter.Node) bool { return sameNode(arg, id) })
		targets := s.functionsOf(m, fn)
		return index >= 0 && len(targets) == 1 && s.plainParameter(targets[0].m, targets[0].n, index, seen)
	}
	return false
}

// registersOn reports a method that adds a handler to a router and opens it nowhere.
func registersOn(method string) bool {
	return httpMethod(method) != "" || method == "all" || method == "use" || method == "route" || method == "param"
}

// plainParameter reports that each use of a parameter is a plain use. A function that
// is already being read adds nothing new.
func (s *moduleSet) plainParameter(m *sourceModule, fn *sitter.Node, index int, seen map[string]bool) bool {
	key := fmt.Sprintf("%s:%d:%d", m.file, fn.StartByte(), index)
	if seen[key] {
		return true
	}
	if known, ok := s.plainParameters[key]; ok {
		return known
	}
	params := parameterPatterns(fn)
	if index >= len(params) || params[index] == nil || params[index].Kind() != "identifier" {
		return false
	}
	first := seen == nil
	if first {
		seen = map[string]bool{}
	}
	seen[key] = true
	inside := func(id *sitter.Node) bool { return encloses(fn, id) }
	plain := !slices.ContainsFunc(m.identifiers("arguments"), inside) &&
		!slices.ContainsFunc(m.identifiers(params[index].Utf8Text(m.src)), func(id *sitter.Node) bool { return inside(id) && !s.plainUse(m, id, seen) })
	if first || !plain { // the answer for a function in a circle is known only at its end
		if s.plainParameters == nil {
			s.plainParameters = map[string]bool{}
		}
		s.plainParameters[key] = plain
	}
	return plain
}

// exported reports a name in an export, in module.exports or in exports.
func exported(m *sourceModule, id *sitter.Node) bool {
	for n, p := id, id.Parent(); p != nil; n, p = p, p.Parent() {
		switch p.Kind() {
		case "export_statement", "export_specifier":
			return true
		case "object", "array", "pair", "parenthesized_expression", "as_expression", "satisfies_expression":
		case "assignment_expression":
			left := p.ChildByFieldName("left")
			text := textNode(left, m.src)
			if !sameNode(left, n) && (strings.HasPrefix(text, "module.exports") || strings.HasPrefix(text, "exports")) {
				return true
			}
		default:
			return false
		}
	}
	return false
}

// maxMountDepth bounds routers that are mounted on routers.
const maxMountDepth = 4

// usesBefore lists the use calls that guard the registration at target on the
// named receiver.
func (s *moduleSet) usesBefore(m *sourceModule, target *sitter.Node, receiver string) []receiverCall {
	var out []receiverCall
	places := receiverPlaces(m, target, receiver)
	for _, c := range m.useCalls() {
		if runsBefore(c.call, target) && s.guardsPlaces(m, c, target, places, maxMountDepth, true) {
			out = append(out, c)
		}
	}
	return out
}

// usesPerhapsBefore lists the use calls on the named receiver that stand before
// the registration but do not surely run before it: in a condition, in a callback,
// or in a function whose call is later or not known. So does one before each mount
// that is read, when the router has another use that can be a mount.
func (s *moduleSet) usesPerhapsBefore(m *sourceModule, target *sitter.Node, receiver string) []receiverCall {
	var out []receiverCall
	places := receiverPlaces(m, target, receiver)
	for _, c := range m.useCalls() {
		if runsBefore(c.call, target) && !s.guardsPlaces(m, c, target, places, maxMountDepth, true) &&
			(c.sharesObject(places) || s.guardsPlaces(m, c, target, places, maxMountDepth, false)) {
			out = append(out, c)
		}
	}
	return out
}

func (c receiverCall) sharesObject(places []receiverPlace) bool {
	for _, p := range places {
		for _, q := range c.places {
			if p.object == q.object {
				return true
			}
		}
	}
	return false
}

func (s *moduleSet) guardsPlaces(m *sourceModule, c receiverCall, target *sitter.Node, places []receiverPlace, depth int, sure bool) bool {
	for _, p := range places {
		if !s.before(m, c, target, p) && !s.guardsMounts(m, c, p.object, depth, sure) {
			return false
		}
	}
	return len(places) > 0
}

// before reports that c works on the receiver of the place p of target, surely earlier.
func (s *moduleSet) before(m *sourceModule, c receiverCall, target *sitter.Node, p receiverPlace) bool {
	for _, q := range c.places {
		switch {
		case q.object != p.object || q.in != p.in:
		case sameNode(q.at, p.at):
			if s.runsFirst(m, c.call, target) {
				return true
			}
		case q.fn != nil: // a function gets the receiver: it has to reach c, at that call
			if out, waits := m.leaves(c.call); out != nil && sameNode(out, q.fn) && (!waits || awaited(q.at)) && s.runsFirst(q.in, q.at, p.at) {
				return true
			}
		case s.runsFirst(q.in, q.at, p.at):
			return true
		}
	}
	return false
}

// guardsMounts reports that c runs before every mount of the router in this file.
// Below a mount path the paths of both receivers differ, so a use call that has a
// path of its own is not taken over. With sure, the router has no use that is not read,
// it is made in this file, and every mount that the scan knows of it, also one that a limit
// left out, is one of these: a mount in another file perhaps opens it without c.
func (s *moduleSet) guardsMounts(m *sourceModule, c receiverCall, router string, depth int, sure bool) bool {
	if depth == 0 {
		return false
	}
	mounts, read := s.mountsOf(m, router)
	if sure && (!read || !s.mountedOnlyBy(m, router, mounts)) {
		return false
	}
	for _, mount := range mounts {
		if s.limitedToPath(m, c) && s.limitedToPath(m, mount) || !s.guardsPlaces(m, c, mount.call, mount.places, depth-1, sure) {
			return false
		}
	}
	return len(mounts) > 0
}

// mountedOnlyBy reports that the router is made in this file and that every mount the scan
// knows of it, also one that a limit left out, is one of the calls of this file. The router is
// found from the names in the arguments of each call; a router that comes from a parameter or
// an import is made elsewhere, where other code can hand it on without these calls, and the
// answer is no. When a call leads to no router, the answer is no too. A call that mounts it through a function that calls it,
// (q, s, n) => r(q, s, n), is no mount of the scan; its router is still found. The answer is
// kept for each file and router.
func (s *moduleSet) mountedOnlyBy(m *sourceModule, router string, calls []receiverCall) bool {
	if s.mounts == nil || len(calls) == 0 {
		return false
	}
	key := m.file + "\x00" + router
	if known, ok := s.mounts.onlyBy[key]; ok {
		return known
	}
	guarded := map[uintptr]bool{}
	for _, c := range calls {
		guarded[c.call.Id()] = true
	}
	only := true
	for _, c := range calls {
		matched := false
		args := c.call.ChildByFieldName("arguments")
		if args == nil {
			only = false
			break
		}
		walkNodes(args, func(id *sitter.Node) {
			if id.Kind() != "identifier" || !slices.ContainsFunc(receiverPlaces(m, id, id.Utf8Text(m.src)), func(p receiverPlace) bool { return p.object == router }) {
				return
			}
			for _, o := range s.routersAt(routeValue{m: m, n: id}, 0) {
				matched = true
				only = only && o.m.file == m.file
				for _, mount := range s.mounts.of[o.id()] {
					only = only && mount.m == m && guarded[mount.call.Id()]
				}
			}
		})
		if only = only && matched; !only {
			break
		}
	}
	if s.mounts.onlyBy == nil {
		s.mounts.onlyBy = map[string]bool{}
	}
	s.mounts.onlyBy[key] = only
	return only
}

func (s *moduleSet) limitedToPath(m *sourceModule, c receiverCall) bool {
	path, read := s.usePath(m, c.call)
	return read != noPath && path != "/" && path != "*"
}

// runsFirst reports that a surely runs, and before b. It accepts one shape and
// needs no list of the ways in which code can skip a call: a is a plain statement,
// and a statement of the same list that comes later holds b. A function that a
// plain statement calls by its name stands for that call, for a and for b.
func (s *moduleSet) runsFirst(m *sourceModule, a, b *sitter.Node) bool {
	key := [2]uintptr{a.Id(), b.Id()}
	if known, ok := m.order[key]; ok {
		return known
	}
	if m.order == nil {
		m.order = map[[2]uintptr]bool{}
	}
	m.order[key] = false // for functions that call each other
	m.order[key] = s.surelyFirst(m, a, b)
	return m.order[key]
}

func (s *moduleSet) surelyFirst(m *sourceModule, a, b *sitter.Node) bool {
	list, _ := plainStatement(a)
	if list == nil {
		return false
	}
	// The outermost function that holds b and not a runs where it is called.
	var around *sitter.Node
	for p := b.Parent(); p != nil && !encloses(p, a); p = p.Parent() {
		if scopeFunction(p) {
			around = p
		}
	}
	sites, others := s.callSites(m, around)
	sites = append(sites, others...)
	if len(sites) > 0 && !slices.ContainsFunc(sites, func(site *sitter.Node) bool { return !s.runsFirst(m, a, site) }) {
		return true
	}
	if encloses(list, b) {
		return len(sites) == 0 && runsBefore(a, b)
	}
	fn, waits := m.leaves(a)
	sites, _ = s.callSites(m, fn)
	return slices.ContainsFunc(sites, func(site *sitter.Node) bool { return (!waits || awaited(site)) && s.runsFirst(m, site, b) })
}

func encloses(outer, inner *sitter.Node) bool {
	return outer.StartByte() <= inner.StartByte() && inner.EndByte() <= outer.EndByte()
}

// plainStatement returns the statement list of a call that is a statement of its
// own, or the start of a chain in one, and the statement. The list is nil when
// anything else stands around the call. In an arrow function without braces the
// function is the list.
func plainStatement(call *sitter.Node) (list, statement *sitter.Node) {
	n := call
	for p := n.Parent(); p != nil; n, p = p, p.Parent() {
		switch p.Kind() {
		case "program", "statement_block":
			return p, n
		case "arrow_function":
			if body := p.ChildByFieldName("body"); body != nil && sameNode(body, n) {
				return p, n
			}
			return nil, nil
		case "call_expression":
			if fn := p.ChildByFieldName("function"); fn == nil || !sameNode(fn, n) {
				return nil, nil
			}
		case "member_expression", "await_expression", "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression",
			"assignment_expression", "expression_statement", "return_statement", "variable_declarator", "lexical_declaration", "variable_declaration", "export_statement":
		default:
			return nil, nil
		}
	}
	return nil, nil
}

// leaves returns the function that surely reaches the call when it is called: the
// call is a plain statement of it, and no return stands before it. An exception
// before it also stops a caller that calls the function in a plain statement.
// waits says that this holds only for a caller that waits: the function is async.
func (m *sourceModule) leaves(call *sitter.Node) (fn *sitter.Node, waits bool) {
	list, _ := plainStatement(call)
	if list == nil {
		return nil, false
	}
	fn = list
	if list.Kind() == "statement_block" {
		fn = list.Parent()
	}
	if fn == nil || !scopeFunction(fn) || strings.Contains(fn.Kind(), "generator") {
		return nil, false
	}
	ends := false
	var read func(*sitter.Node)
	read = func(n *sitter.Node) {
		if scopeFunction(n) || n.StartByte() >= call.StartByte() {
			return
		}
		ends = ends || n.Kind() == "return_statement" && !encloses(n, call)
		for i := uint(0); i < n.NamedChildCount(); i++ {
			read(n.NamedChild(i))
		}
	}
	for i := uint(0); list.Kind() == "statement_block" && i < list.NamedChildCount(); i++ {
		read(list.NamedChild(i))
	}
	if ends {
		return nil, false
	}
	return fn, asyncFunction(fn)
}

func awaited(call *sitter.Node) bool {
	p := call.Parent()
	return p != nil && p.Kind() == "await_expression"
}

// callSites lists the calls of a function by its own name, and the call of a
// function that is called where it is written. others are the other places that use
// its name, such as run(add) or new Routes(): the function can run from there on. Its
// export is none of them.
func (s *moduleSet) callSites(m *sourceModule, fn *sitter.Node) (calls, others []*sitter.Node) {
	if fn == nil {
		return nil, nil
	}
	outer := fn
	for outer.Parent() != nil && outer.Parent().Kind() == "parenthesized_expression" {
		outer = outer.Parent()
	}
	if p := outer.Parent(); p != nil && p.Kind() == "call_expression" && sameNode(p.ChildByFieldName("function"), outer) {
		return []*sitter.Node{p}, nil
	}
	name := fn.ChildByFieldName("name")
	if p := outer.Parent(); p != nil && p.Kind() == "variable_declarator" {
		name = p.ChildByFieldName("name")
	}
	if name == nil || fn.Kind() == "method_definition" {
		return nil, nil
	}
	for _, id := range m.identifiers(name.Utf8Text(m.src)) {
		if sameNode(id, name) || exported(m, id) {
			continue
		}
		defs := s.nameDefs(m, id)
		if !slices.ContainsFunc(defs, func(d originDef) bool { return d.ref.n != nil && sameNode(unwrapTS(d.ref.n), fn) }) {
			continue
		}
		if p := id.Parent(); len(defs) == 1 && p.Kind() == "call_expression" && sameNode(p.ChildByFieldName("function"), id) {
			calls = append(calls, p)
		} else {
			others = append(others, id)
		}
	}
	return calls, others
}
