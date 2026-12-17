package langjs

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file answers one question for function_roots.go: what does the project do with
// this function? It is asked only for functions on the way to a dangerous call, and only
// names with the text of the function are resolved. To resolve every name of a project
// made the scan of the largest sample more than three times as long.

// nodeKey names a function over all files.
type nodeKey struct {
	file string
	at   uint
}

func keyOf(m *sourceModule, n *sitter.Node) nodeKey { return nodeKey{m.file, n.StartByte()} }

// functionUse says what the project does with one of its functions.
type functionUse struct {
	// calls are the calls that the scanner resolves to the function.
	calls []analysis.Evidence
	// handed are the places that give the function away: an argument, a mark, a list, a
	// base class. Who calls it there is not read.
	handed []analysis.Evidence
	// script is set when code outside of all functions calls it.
	script bool
	// root says that something outside the project can call it with data of its own.
	root bool
	// language is set when only the language itself calls it, as list.map(f) does.
	language bool
	// alone says that nothing but the calls can reach it, so that a script which calls it
	// gives it all its values.
	alone bool
	// next are the functions to read when this one does not lead to a record: those
	// that call it, and the one around it.
	next []originRef
	// users are the functions in which the function is used, by a call or otherwise; a
	// use outside of all functions has none. A function that only code for the browser uses
	// is code for the browser (browserCode).
	users []originRef
	// passed is set when the function is an argument of a call that is not of the
	// language: a package, a module of Node or the project calls it, wherever it stands.
	passed bool
	// unresolved is set for a private method that its class names, where no name was
	// resolved to it: who calls it is not read, so it is no dead code (rule 3).
	unresolved bool
}

// languageCallbacks call a function with data that the project gives them. The list says
// what may be left out, with the one-shot callbacks of fs, zlib, crypto and timers
// (nodeCompletion); a function that is handed to anything else can be a root.
var languageCallbacks = map[string]bool{"map": true, "forEach": true, "filter": true, "some": true, "every": true, "reduce": true, "reduceRight": true, "find": true,
	"findIndex": true, "findLast": true, "findLastIndex": true, "flatMap": true, "sort": true, "toSorted": true, "from": true, "replace": true, "replaceAll": true, "then": true, "catch": true, "finally": true,
	"setTimeout": true, "setInterval": true, "setImmediate": true, "queueMicrotask": true, "nextTick": true, "Promise": true}

// languageCallback reports a call whose callbacks only the language calls, or the browser
// for window.addEventListener(f). A function of the project with such a name is none. arg,
// the argument that holds the callback, may be nil. A one-shot callback of fs, zlib, crypto
// or timers is of the language too (nodeCompletion): fs.writeFile(p, d, (err) => ...). Any
// other callback of a module of Node is not: http.createServer(f), bus.on('job', f) after
// bus = new EventEmitter(), util.deprecate(f), rl.on('line', f). Nor is one of a package or
// of a value of the project.
func (s *moduleSet) languageCallback(m *sourceModule, call, arg *sitter.Node) bool {
	callee := calleeOf(call)
	if callee == nil {
		return false
	}
	if s.nodeCompletion(m, call, arg) {
		return true
	}
	if callee.Kind() == "member_expression" {
		if object := callee.ChildByFieldName("object"); object.Kind() == "identifier" && len(s.nameDefs(m, object)) == 0 {
			if name := object.Utf8Text(m.src); name == "window" || name == "document" {
				return true
			}
		}
		return languageCallbacks[textNode(callee.ChildByFieldName("property"), m.src)] && len(s.functionsOf(m, callee)) == 0 &&
			s.valueReceiver(m, callee.ChildByFieldName("object"), 0)
	}
	return callee.Kind() == "identifier" && languageCallbacks[callee.Utf8Text(m.src)] && len(s.nameDefs(m, callee)) == 0
}

// valueReceiver reports what a method named like a callback of the language is called on,
// when that method is the language's: a literal, this, a parameter, a value that a call
// makes from a value that is not fixed (readdir(dir), axios.get(url)), a variable or module
// of the project, or a value of the runtime (Object.keys(o), fetch(u), new Set(l),
// process, readdir('dir') of fs and what zlib, crypto and timers make, as nodeCompletion
// counts them). What a package gives from fixed arguments only is none: stream.forEach(f)
// after stream = require('kafka-streams').getKStream('t'), bot.catch(f) of telegraf,
// agenda.every('5 minutes', f). Then the callback is a root, and the model decides who
// calls it (closed rule, review 4 of pull request 284).
func (s *moduleSet) valueReceiver(m *sourceModule, n *sitter.Node, depth int) bool {
	if n = unwrapTS(n); n == nil || depth > maxValueDepth {
		return false
	}
	switch n.Kind() {
	case "await_expression":
		return n.NamedChildCount() > 0 && s.valueReceiver(m, n.NamedChild(0), depth)
	case "member_expression", "subscript_expression":
		return s.valueReceiver(m, n.ChildByFieldName("object"), depth)
	case "call_expression", "new_expression":
		if path, loads := moduleLoad(m, n); loads {
			return s.projectModule(m, path)
		}
		if module, _ := s.nodeFunctionOf(m, calleeOf(n)); module != "" {
			return true // what fs, zlib, crypto or timers make for the project: readdir('dir')
		}
		if s.notFixed(m, n.ChildByFieldName("arguments"), depth, map[uintptr]bool{}) {
			return true
		}
		return s.valueReceiver(m, calleeOf(n), depth)
	case "identifier":
		for _, d := range s.nameDefs(m, n) { // none: a value of the runtime, such as Object or process
			switch {
			case d.param != nil:
			case d.imp != nil:
				if !s.projectModule(m, d.imp.module) {
					return false
				}
			case d.ref.n != nil:
				if !s.valueReceiver(cmp.Or(d.ref.m, m), d.ref.n, depth+1) {
					return false
				}
			}
		}
	}
	return true // a literal, this, a function, or a value that the project computes
}

// notFixed reports an expression that holds a value that is not fixed in the code: a
// parameter or this, or what is made from them. A literal, a module, a function and a
// value of the runtime are fixed. seen holds the definitions that were looked at.
func (s *moduleSet) notFixed(m *sourceModule, n *sitter.Node, depth int, seen map[uintptr]bool) bool {
	if n == nil || depth > maxValueDepth {
		return false
	}
	switch n.Kind() {
	case "string", "number", "regex", "true", "false", "null", "undefined", "comment":
		return false
	case "this", "super":
		return true
	case "identifier":
		for _, d := range s.nameDefs(m, n) {
			switch {
			case d.param != nil:
				return true
			case d.ref.n != nil && !seen[d.ref.n.Id()]:
				if seen[d.ref.n.Id()] = true; s.notFixed(cmp.Or(d.ref.m, m), d.ref.n, depth+1, seen) {
					return true
				}
			}
		}
		return false
	}
	if isFunction(n) {
		return false
	}
	if n.Kind() == "call_expression" {
		if _, loads := moduleLoad(m, n); loads {
			return false
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if s.notFixed(m, n.NamedChild(i), depth, seen) { // depth counts the names followed
			return true
		}
	}
	return false
}

// projectModule reports a module path of the project, not of a package.
func (s *moduleSet) projectModule(m *sourceModule, path string) bool {
	return strings.HasPrefix(path, ".") || strings.HasPrefix(path, "/") || s.importModule(m, path) != nil
}

// argumentOf is the argument of a call that holds n: n, or what wraps it.
func argumentOf(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; n, p = p, p.Parent() {
		if p.Kind() == "arguments" {
			return n
		}
	}
	return nil
}

func calleeOf(call *sitter.Node) *sitter.Node {
	if n := call.ChildByFieldName("function"); n != nil {
		return unwrapTS(n)
	}
	return unwrapTS(call.ChildByFieldName("constructor"))
}

// aFunction reports any form of a function.
func aFunction(n *sitter.Node) bool {
	return isFunctionNode(n) && !strings.HasPrefix(n.Kind(), "class")
}

// functionAround is the function in which an expression stands.
func functionAround(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if aFunction(p) {
			return p
		}
		if p.Kind() == "class_body" { // a method is called by its class, not by what is around it
			return nil
		}
	}
	return nil
}

// use reads what the project does with a function, once.
func (x *rootSearch) use(m *sourceModule, fn *sitter.Node) *functionUse {
	key := keyOf(m, fn)
	if u := x.uses[key]; u != nil {
		return u
	}
	u := &functionUse{}
	x.uses[key] = u
	method := fn.Kind() == "method_definition"
	around := functionAround(fn)
	placed := method && !privateMethod(m, fn) || !method && x.placed(m, fn, u)
	placed = x.references(m, fn, u) || placed
	if method && privateMethod(m, fn) && len(u.calls)+len(u.handed)+len(u.users) == 0 && !u.language {
		u.unresolved = x.namedInClass(m, fn)
	}
	given := len(u.handed) > 0 || method && len(decoratorsOf(fn)) > 0
	own := len(parameterPatterns(fn)) > 0 || x.readsConstructor(m, fn)
	u.root = own && (given || len(u.calls) == 0 && !u.language && placed)
	u.alone = !own || !placed || u.language || u.script
	// What marks the class says who can call the method. It is no use of the method itself.
	u.handed = append(u.handed, marksOf(m, fn)...)
	if around != nil {
		u.next = append(u.next, originRef{m: m, n: around})
	}
	return u
}

// namedInClass reports a method whose name stands in its class elsewhere: this.#run or
// this.run, also where the name was not resolved to the method.
func (x *rootSearch) namedInClass(m *sourceModule, fn *sitter.Node) bool {
	name, _ := callableName(m, fn)
	class := fn.Parent()
	if name == "" || class == nil {
		return false
	}
	for _, at := range x.named(name) {
		if at.m == m && at.n.StartByte() >= class.StartByte() && at.n.EndByte() <= class.EndByte() && !sameNode(at.n, fn.ChildByFieldName("name")) {
			return true
		}
	}
	return false
}

// privateMethod reports a method that only its class can call.
func privateMethod(m *sourceModule, fn *sitter.Node) bool {
	if name := fn.ChildByFieldName("name"); name != nil && name.Kind() == "private_property_identifier" {
		return true
	}
	for i := uint(0); i < fn.NamedChildCount(); i++ {
		if c := fn.NamedChild(i); c.Kind() == "accessibility_modifier" {
			return c.Utf8Text(m.src) == "private"
		}
	}
	return false
}

// placed looks at the place where the function is written. It reports one that code
// outside the file or the object can reach by its name.
func (x *rootSearch) placed(m *sourceModule, fn *sitter.Node, u *functionUse) bool {
	inObject := false
	for n, p := fn, fn.Parent(); p != nil; n, p = p, p.Parent() {
		switch p.Kind() {
		case "parenthesized_expression", "as_expression", "satisfies_expression", "await_expression", "array", "ternary_expression", "spread_element":
		case "pair", "object":
			inObject = true
		case "arguments":
			call := p.Parent()
			if !inObject && x.set.languageCallback(m, call, n) {
				u.language = true
				return false
			}
			u.handed = append(append(u.handed, m.before("function_reference", call, fn)), x.importOf(m, calleeOf(call))...)
			u.passed = true
			return true
		case "call_expression":
			u.language = sameNode(p.ChildByFieldName("function"), n) // called where it is written
			return false
		case "variable_declarator":
			return inObject || p.Parent() != nil && p.Parent().Parent() != nil && p.Parent().Parent().Kind() == "export_statement"
		case "assignment_expression":
			left := p.ChildByFieldName("left")
			return inObject || left != nil && left.Kind() != "identifier"
		case "export_statement", "field_definition", "public_field_definition", "return_statement", "arrow_function", "jsx_expression":
			return true
		default:
			return inObject
		}
	}
	return inObject
}

// references finds the places that name the function, in all files. It reports a function
// that its file exports, so that other code can reach it by its name.
func (x *rootSearch) references(m *sourceModule, fn *sitter.Node, u *functionUse) bool {
	name, constructor := callableName(m, fn)
	if name == "" {
		return false
	}
	given, target := false, fn
	if constructor {
		target = fn.Parent().Parent() // the class
	}
	places := slices.Clip(x.placesOf(name)[keyOf(m, target)])
	for _, at := range x.renamed(m, fn, name) {
		if slices.ContainsFunc(x.standsFor(at), func(r originRef) bool { return keyOf(r.m, r.n) == keyOf(m, target) }) {
			places = append(places, at)
		}
	}
	for _, at := range places {
		expr := wholeName(at.n)
		kind := useOf(at.m, expr)
		if kind == notAUse {
			given = given || at.m == m && exported(m, expr)
			continue
		}
		if constructor != (kind == isConstructed) {
			continue
		}
		u.users = append(u.users, originRef{m: at.m, n: functionAround(expr)})
		holder := expr.Parent()
		for holder.Kind() == "member_expression" || holder.Kind() == "non_null_expression" || holder.Kind() == "parenthesized_expression" {
			holder = holder.Parent()
		}
		switch {
		case (kind == isCalled || kind == isConstructed) && at.m != m && x.inBrowser(at.m) && !x.inBrowser(m):
			// Code for the browser runs where its user can change it: it calls from outside.
			u.handed = append(u.handed, at.m.evidence("function_call", holder))
			continue
		case kind == isCalled, kind == isConstructed:
			u.calls = append(u.calls, at.m.evidence("function_call", holder))
		case kind == isArgument && x.set.languageCallback(at.m, holder.Parent(), argumentOf(expr)):
			u.language = true
		case kind == isArgument:
			u.handed = append(append(u.handed, at.m.evidence("function_reference", holder.Parent())), x.importOf(at.m, calleeOf(holder.Parent()))...)
			u.passed = true
			continue
		default:
			if call := holder.Parent(); holder.Kind() == "call_expression" && call != nil && call.Kind() == "arguments" {
				arg := holder
				holder = call.Parent() // on(show.bind(this))
				u.handed = append(u.handed, x.importOf(at.m, calleeOf(holder))...)
				u.passed = u.passed || !x.set.languageCallback(at.m, holder, arg)
			}
			u.handed = append(u.handed, at.m.evidence("function_reference", holder))
			continue
		}
		if around := functionAround(expr); around != nil {
			u.next = append(u.next, originRef{m: at.m, n: around})
		} else {
			u.script = true
		}
	}
	return given
}

// wholeName is files.show for the name show in it.
func wholeName(n *sitter.Node) *sitter.Node {
	if p := n.Parent(); p.Kind() == "member_expression" && sameNode(p.ChildByFieldName("property"), n) {
		return p
	}
	return n
}

// standsFor resolves a place to the functions, or to the classes, that it names.
func (x *rootSearch) standsFor(at originRef) []originRef {
	expr := wholeName(at.n)
	kind := useOf(at.m, expr)
	if kind == notAUse && !exported(at.m, expr) {
		return nil
	}
	if kind != isConstructed {
		if fns := x.functionsAt(at.m, expr); len(fns) > 0 {
			return fns
		}
	}
	return x.set.resolveRefs(at.m, expr, nil, 0)
}

// placesOf sorts the places with a name by the function or class that they stand for.
// Many functions can have the same name, so this is done once for a name.
func (x *rootSearch) placesOf(name string) map[nodeKey][]originRef {
	known := x.targets[name]
	if known == nil {
		known = map[nodeKey][]originRef{}
		for _, at := range x.named(name) {
			for _, r := range distinct(x.standsFor(at)) {
				known[keyOf(r.m, r.n)] = append(known[keyOf(r.m, r.n)], at)
			}
		}
		x.targets[name] = known
	}
	return known
}

// functionsAt resolves an expression to functions of the project, once: many functions
// can have the same name.
func (x *rootSearch) functionsAt(m *sourceModule, n *sitter.Node) []originRef {
	if known, ok := x.resolved[n.Id()]; ok {
		return known
	}
	out := distinct(x.set.functionsOf(m, n))
	if len(out) == 0 {
		out = distinct(x.set.typedMethods(m, n))
	}
	x.resolved[n.Id()] = out
	return out
}

type useKind int

const (
	notAUse useKind = iota
	isCalled
	isConstructed
	isArgument
	isValue
)

// useOf classifies the place in which an expression names a function.
func useOf(m *sourceModule, n *sitter.Node) useKind {
	p := n.Parent()
	for p != nil && (p.Kind() == "parenthesized_expression" || p.Kind() == "non_null_expression" || p.Kind() == "as_expression") {
		n, p = p, p.Parent()
	}
	field := func(name string) bool { return sameNode(p.ChildByFieldName(name), n) }
	switch p.Kind() {
	case "call_expression":
		return isCalled
	case "new_expression":
		return isConstructed
	case "jsx_opening_element", "jsx_self_closing_element":
		return isCalled // a component that the project shows
	case "member_expression":
		switch {
		case !field("object"):
			return notAUse
		case p.Parent().Kind() != "call_expression":
			return notAUse // show.name
		}
		switch textNode(p.ChildByFieldName("property"), m.src) {
		case "call", "apply":
			return isCalled
		}
		return isValue // show.bind(x)
	case "arguments":
		return isArgument
	case "pair", "assignment_expression", "variable_declarator":
		if !field("value") && !field("right") {
			return notAUse
		}
	case "arrow_function":
		if !field("body") {
			return notAUse
		}
	case "array", "object", "return_statement", "ternary_expression", "spread_element", "jsx_expression", "decorator", "await_expression":
	case "binary_expression":
		if op := textNode(p.ChildByFieldName("operator"), m.src); op != "||" && op != "&&" && op != "??" {
			return notAUse
		}
	default:
		return notAUse
	}
	if exported(m, n) {
		return notAUse // who takes it from the file is looked at there
	}
	return isValue
}

// named lists the places with a name, in all files that count.
func (x *rootSearch) named(name string) []originRef {
	if x.places == nil {
		x.places = map[string][]originRef{}
		for _, m := range x.files {
			walkNodes(m.tree.RootNode(), func(n *sitter.Node) {
				switch n.Kind() {
				case "identifier", "shorthand_property_identifier":
				case "property_identifier", "private_property_identifier": // this.#run(job) like this.run(job)
					if n.Parent().Kind() != "member_expression" {
						return
					}
				default:
					return
				}
				text := n.Utf8Text(m.src)
				x.places[text] = append(x.places[text], originRef{m: m, n: n})
			})
		}
	}
	return x.places[name]
}

// renamed lists the places that name the function otherwise: a default import, or
// import { run as start }.
func (x *rootSearch) renamed(m *sourceModule, fn *sitter.Node, name string) []originRef {
	if x.importers == nil {
		x.importers = map[*sourceModule][]importedAs{}
		for _, at := range x.files {
			// In the order of the file, so that the callers, their order and the records
			// that the cap keeps are the same scan after scan.
			for _, local := range importOrder(at) {
				imp := at.imports[local]
				if target := x.set.importModule(at, imp.module); target != nil {
					x.importers[target] = append(x.importers[target], importedAs{at, local, imp.name})
				}
			}
		}
	}
	whole := x.exportsAlone(m, fn)
	var out []originRef
	for _, i := range x.importers[m] {
		if i.local == name || i.name != name && (!whole || i.name != "default" && i.name != "*") {
			continue
		}
		for _, at := range x.named(i.local) {
			if p := at.n.Parent(); at.m == i.m && (p.Kind() != "member_expression" || i.name == name) {
				out = append(out, at) // the function in files.show is found by its own name
			}
		}
	}
	return out
}

// importOrder lists the names that a file imports by the place of their declaration, then
// by name.
func importOrder(m *sourceModule) []string {
	at := func(name string) uint {
		if d := m.imports[name].declaration; d != nil {
			return d.StartByte()
		}
		return 0
	}
	return slices.SortedFunc(maps.Keys(m.imports), func(a, b string) int {
		return cmp.Or(cmp.Compare(at(a), at(b)), cmp.Compare(a, b))
	})
}

type importedAs struct {
	m           *sourceModule
	local, name string
}

// exportsAlone reports a function that is all that its file exports, or its default export.
func (x *rootSearch) exportsAlone(m *sourceModule, fn *sitter.Node) bool {
	for _, r := range x.set.exportRefs(m, "default", 0) {
		for _, at := range append(x.set.functionsOf(r.m, r.n), r) {
			if at.m == m && sameNode(at.n, fn) {
				return true
			}
		}
	}
	return false
}

// marksOf returns the marks of a method and of its class, and what the class extends or
// implements, each with the line that imports it.
func marksOf(m *sourceModule, fn *sitter.Node) []analysis.Evidence {
	if fn.Kind() != "method_definition" || fn.Parent().Kind() != "class_body" {
		return nil
	}
	var out []analysis.Evidence
	for _, d := range decoratorsOf(fn) {
		out = append(append(out, m.evidence("function_mark", d)), m.importLine(d.NamedChild(0))...)
	}
	class := fn.Parent().Parent()
	for _, d := range decoratorsOf(class) {
		out = append(append(out, m.evidence("function_mark", d)), m.importLine(d.NamedChild(0))...)
	}
	for i := uint(0); i < class.NamedChildCount(); i++ {
		if c := class.NamedChild(i); c.Kind() == "class_heritage" {
			out = append(out, m.evidence("base_class", c))
			walkNodes(c, func(n *sitter.Node) {
				if n.Kind() == "identifier" || n.Kind() == "type_identifier" {
					out = append(out, m.importLine(n)...)
				}
			})
		}
	}
	return out
}

// decoratorsOf lists the decorators of a class or of a member of a class.
func decoratorsOf(n *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	add := func(c *sitter.Node) bool {
		if c != nil && c.Kind() == "decorator" {
			out = append(out, c)
		}
		return c != nil && (c.Kind() == "decorator" || c.Kind() == "comment")
	}
	for c := n.PrevNamedSibling(); add(c); c = c.PrevNamedSibling() {
	}
	for i := uint(0); i < n.NamedChildCount() && n.Kind() != "method_definition"; i++ {
		add(n.NamedChild(i))
	}
	return out
}

// importLine is the line that imports the package behind a name.
func (m *sourceModule) importLine(n *sitter.Node) []analysis.Evidence {
	for n != nil {
		switch n.Kind() {
		case "call_expression", "member_expression", "new_expression":
			next := calleeOf(n)
			if n.Kind() == "member_expression" {
				next = n.ChildByFieldName("object")
			}
			n = next
		case "identifier", "type_identifier":
			if imp, ok := m.imports[n.Utf8Text(m.src)]; ok && imp.declaration != nil {
				return []analysis.Evidence{m.evidence("package_import", imp.declaration)}
			}
			return nil
		default:
			return nil
		}
	}
	return nil
}

// importOf is importLine for an object that a call or a name of the file gives: server in
// server.tool(f) after const server = new Server(). The model needs the package to know
// who calls the function.
func (x *rootSearch) importOf(m *sourceModule, n *sitter.Node) []analysis.Evidence {
	for step := 0; n != nil && step < maxValueDepth; step++ {
		if line := m.importLine(n); line != nil {
			return line
		}
		for n != nil && n.Kind() != "identifier" {
			next := calleeOf(n)
			if n.Kind() == "member_expression" {
				next = unwrapTS(n.ChildByFieldName("object"))
			}
			n = next
		}
		if n == nil {
			return nil
		}
		defs := x.set.nameDefs(m, n)
		if len(defs) == 0 || defs[0].param == nil && defs[0].ref.n == nil {
			return nil
		}
		if d := defs[0]; d.param != nil {
			return m.importLine(parameterType(d.param, d.index))
		}
		n = unwrapTS(defs[0].ref.n)
		if n.Kind() == "await_expression" {
			n = n.NamedChild(0)
		}
	}
	return nil
}

// before is the evidence for a call up to the function that stands in its arguments.
func (m *sourceModule) before(kind string, call, fn *sitter.Node) analysis.Evidence {
	e := m.evidence(kind, call)
	e.Span.EndByte, e.Span.EndLine = int(fn.StartByte()), int(fn.StartPosition().Row)+1
	e.Text = string(m.src[e.Span.StartByte:e.Span.EndByte])
	e.ModelText = parse.ModelSource(m.src, uint(e.Span.StartByte), uint(e.Span.EndByte), m.comments)
	return e
}

// parameterType is the name of the type that a parameter of a function is declared with.
func parameterType(fn *sitter.Node, index int) *sitter.Node {
	params := fn.ChildByFieldName("parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		if p := params.NamedChild(i); p.Kind() != "comment" {
			if index == 0 {
				return typeName(p)
			}
			index--
		}
	}
	return nil
}

func typeName(n *sitter.Node) *sitter.Node {
	if t := n.ChildByFieldName("type"); t != nil && t.NamedChildCount() == 1 && t.NamedChild(0).Kind() == "type_identifier" {
		return t.NamedChild(0)
	}
	return nil
}

// typedMethods resolves a call on an object whose class only its declared type gives:
// this.files.list(d) after constructor(private files: FilesService).
func (s *moduleSet) typedMethods(m *sourceModule, callee *sitter.Node) []originRef {
	if callee = unwrapTS(callee); callee == nil || callee.Kind() != "member_expression" {
		return nil
	}
	var declared *sitter.Node
	switch object := unwrapTS(callee.ChildByFieldName("object")); object.Kind() {
	case "identifier":
		if defs := s.nameDefs(m, object); len(defs) == 1 && defs[0].param != nil && len(defs[0].ref.fields) == 0 {
			declared = parameterType(defs[0].param, defs[0].index)
		}
	case "member_expression":
		if object.ChildByFieldName("object").Kind() == "this" {
			declared = memberType(m, enclosingClass(object), textNode(object.ChildByFieldName("property"), m.src))
		}
	}
	if declared == nil {
		return nil
	}
	var out []originRef
	for _, d := range s.nameDefs(m, declared) {
		classes := []originRef{d.ref}
		if d.imp != nil {
			classes = s.importRefs(m, d.imp.module, d.imp.name, nil)
		}
		for _, class := range classes {
			if class.n == nil {
				continue
			}
			if class.n.Kind() == "identifier" {
				class = first(s.resolveRefs(class.m, class.n, nil, 0))
			}
			for _, r := range classMembers(class.m, instanceBodyOf(class.n), textNode(callee.ChildByFieldName("property"), m.src)) {
				if aFunction(r.n) {
					out = append(out, r)
				}
			}
		}
	}
	return out
}

func first(refs []originRef) originRef {
	if len(refs) == 0 {
		return originRef{}
	}
	return refs[0]
}

func instanceBodyOf(n *sitter.Node) *sitter.Node {
	if n == nil {
		return nil
	}
	if n.Kind() == "abstract_class_declaration" {
		return n.ChildByFieldName("body")
	}
	return instanceBody(n)
}

// memberType is the declared type of a member of a class: of a field, or of a parameter
// of the constructor that is a member too.
func memberType(m *sourceModule, body *sitter.Node, name string) *sitter.Node {
	for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
		c := body.NamedChild(i)
		if c.Kind() == "public_field_definition" && textNode(c.ChildByFieldName("name"), m.src) == name {
			return typeName(c)
		}
		if c.Kind() != "method_definition" || textNode(c.ChildByFieldName("name"), m.src) != "constructor" {
			continue
		}
		params := c.ChildByFieldName("parameters")
		for j := uint(0); j < params.NamedChildCount(); j++ {
			p := params.NamedChild(j)
			if textNode(p.ChildByFieldName("pattern"), m.src) == name && memberParameter(p) {
				return typeName(p)
			}
		}
	}
	return nil
}

// methodsOf resolves the callee of a call to methods and functions of the project.
func (x *rootSearch) methodsOf(m *sourceModule, call *sitter.Node) []originRef {
	callee := calleeOf(call)
	if callee == nil {
		return nil
	}
	return x.functionsAt(m, callee)
}
