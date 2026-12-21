package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file is what the grammar of JavaScript and TypeScript gives to the collection of
// value uses (parse/value_uses.go). It walks sites, not definitions: the walk of names of
// the root search (named) also keeps the names of the definitions of the project, the
// classes, the marked methods and the functions written in place, and only places with
// such a name are resolved. A name stands as a value everywhere but at its own definition
// (a name, a parameter, a pattern, the left side of an assignment), in an import or an
// export, and as what a call runs. The language has four readings of "a call": f(x),
// new F(x), f.call(x) with f.apply(x), and <F /> in JSX. A call stands as a value when
// its result is handed over. Marks are the decorators of a method or a class and the
// heritage of a class.
//
// What gets a value is read by one rule (jsValuePlace): the nearest call around the value
// that holds it in its arguments, at any depth of expression, up to the next function
// body. When that call is a decorator, the mark gets the value. Nothing lists the
// expressions that may lie between. The resolvers and the exclusions of the language
// (languageCallback) are those of the root search; nothing here names a framework.

// RunWithValueUses runs the JavaScript and TypeScript scan with the collection of value
// uses switched on. The report is the one Run gives; the collection is read after it, so
// that it cannot change the report. It reads every file of the project, also in a scan of
// one entry: a use in a file that the entry does not reach is a use, and a consumer that
// closes a record on the uses must have seen all of them. The search of functionRoots is
// used again when it walked the same files.
func RunWithValueUses(inv parse.Inventory, entry string, checks []analysis.Check, options parse.Options) (*analysis.AnalysisReport, parse.ValueUses, error) {
	set, selected, err := openJavaScriptSet(inv)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	defer set.close()
	set.valueUses = &jsValueUses{names: map[string]bool{}}
	r, err := set.javascriptReport(slices.Clone(selected), entry, checks, options)
	if err != nil {
		return nil, parse.ValueUses{}, err
	}
	v := set.valueUses
	var files []*sourceModule
	for _, file := range selected {
		if testPath(file) {
			continue
		}
		m, err := set.load(file)
		switch {
		case err != nil:
			v.uses.Unread(file, parse.UnreadLoad)
		case m.tree.RootNode().HasError():
			v.uses.Unread(file, parse.UnreadSyntax)
		default:
			files = append(files, m)
		}
	}
	x := v.search
	if x == nil || !slices.Equal(x.files, files) {
		// The search of the report walked other files (one entry, a part of the project),
		// or did not run: the collection walks all of them with a search of its own.
		set.valueUses = &jsValueUses{names: map[string]bool{}, uses: v.uses}
		v = set.valueUses
		x = &rootSearch{set: set, files: files, uses: map[nodeKey]*functionUse{}, resolved: map[uintptr][]originRef{}, targets: map[string]map[nodeKey][]originRef{}}
	}
	defer set.cacheScopes()() // the scopes of the files, as the search of the report keeps them
	x.collectValues()
	v.uses.Sort()
	return r, v.uses, nil
}

// jsValueUses is the collection while it is filled.
type jsValueUses struct {
	uses parse.ValueUses
	// search is the search of functionRoots, kept for its index of names and its resolved
	// places.
	search *rootSearch
	// names are the names that can stand for a definition of the project. classes,
	// methods and inline are the classes, the methods with a mark and the functions
	// written in place that the walk of names met.
	names          map[string]bool
	classes        []originRef
	methods        []originRef
	inline         []originRef
	resolvedMember map[uintptr]bool
}

// site keeps what the walk of names (named) meets for the collection.
func (v *jsValueUses) site(m *sourceModule, n *sitter.Node) {
	switch n.Kind() {
	case "class_declaration", "class", "abstract_class_declaration":
		v.classes = append(v.classes, originRef{m: m, n: n})
	case "method_definition":
		if len(decoratorsOf(n)) > 0 {
			v.methods = append(v.methods, originRef{m: m, n: n})
		}
	case "arrow_function", "function_expression", "function", "generator_function":
		v.inline = append(v.inline, originRef{m: m, n: n})
	}
	if isFunctionNode(n) {
		if name, _ := callableName(m, n); name != "" {
			v.names[name] = true
		}
	}
}

// collectValues fills the collection from the index of names and the sites.
func (x *rootSearch) collectValues() {
	v := x.set.valueUses
	v.resolvedMember = map[uintptr]bool{}
	x.named("") // builds the index and meets the sites
	for _, m := range x.files {
		for local, imp := range m.imports {
			if x.set.importModule(m, imp.module) != nil {
				v.names[local] = true // a definition of the project under the name of its import
			}
		}
	}
	names := make([]string, 0, len(v.names))
	for name := range v.names {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		for _, at := range x.named(name) {
			x.noteValue(at)
		}
	}
	for _, c := range v.classes {
		x.noteClassMarks(c.m, c.n)
	}
	for _, fn := range v.methods {
		for _, d := range decoratorsOf(fn.n) {
			x.addMark(fn.m, fn.n, d)
		}
	}
	for _, fn := range v.inline {
		x.noteInline(fn.m, fn.n)
	}
}

// noteValue notes one place with the name of a definition, when it stands as a value or
// is called with a result that is handed over.
func (x *rootSearch) noteValue(at originRef) {
	defer x.set.valueUses.uses.Recover(at.m.file)
	m, expr := at.m, wholeName(at.n)
	e, p := expr, expr.Parent()
	for p != nil && wrapperKind(p.Kind()) {
		e, p = p, p.Parent()
	}
	if p == nil || ownDefinition(p, e) || importedHere(m, e) || exportsIt(m, e) {
		return
	}
	called, result := (*sitter.Node)(nil), false
	switch p.Kind() {
	case "call_expression", "new_expression":
		if !sameNode(calleeOf(p), unwrapTS(e)) && !sameNode(p.ChildByFieldName("function"), e) && !sameNode(p.ChildByFieldName("constructor"), e) {
			break
		}
		called, result = p, true // a call of it: a value only when the result is handed over
	case "member_expression":
		if pp := p.Parent(); pp != nil && pp.Kind() == "call_expression" && sameNode(pp.ChildByFieldName("function"), p) {
			if prop := textNode(p.ChildByFieldName("property"), m.src); prop == "call" || prop == "apply" {
				called, result = pp, true // show.call(this, d)
			}
		}
	}
	// The place is read first, and only a place that stands as a value is resolved.
	var line, holder *sitter.Node
	handed := ""
	switch {
	case called != nil && called.Parent() != nil && called.Parent().Kind() == "decorator":
		line = called.Parent() // @register('x')
	case called != nil:
		if line, holder, handed = jsValuePlace(called); handed == "" {
			return
		}
	case p.Kind() == "decorator":
		line = p // @guard
	default:
		if arg := argumentOf(e); arg != nil && arg.Parent() != nil && x.set.languageCallback(m, arg.Parent().Parent(), arg) {
			return
		}
		line, holder, handed = jsValuePlace(e)
	}
	if op := expr.Parent(); op != nil && op.Kind() == "member_expression" && sameNode(op.ChildByFieldName("object"), expr) && x.memberResolves(m, op) {
		return // Auth in Auth.verify: a part of the name of the method
	}
	targets := x.valueTargets(m, expr)
	for _, t := range targets {
		x.addValue(m, t, parse.SiteValue, line, holder, handed, result)
	}
}

// memberResolves reports a member expression that names a definition, once for each.
func (x *rootSearch) memberResolves(m *sourceModule, n *sitter.Node) bool {
	v := x.set.valueUses
	if known, ok := v.resolvedMember[n.Id()]; ok {
		return known
	}
	known := len(x.valueTargets(m, n)) > 0
	v.resolvedMember[n.Id()] = known
	return known
}

// valueTargets resolves an expression to the functions, methods and classes of the project
// that it names.
func (x *rootSearch) valueTargets(m *sourceModule, n *sitter.Node) []originRef {
	if fns := x.functionsAt(m, n); len(fns) > 0 {
		return fns
	}
	var out []originRef
	if n.Kind() == "member_expression" {
		// Auth.verify: a member of a class of the project, by its class.
		key := textNode(n.ChildByFieldName("property"), m.src)
		for _, class := range x.set.resolveRefs(m, n.ChildByFieldName("object"), nil, 0) {
			if class.n == nil || !classNode(class.n) {
				continue
			}
			for _, r := range classMembers(class.m, class.n.ChildByFieldName("body"), key) {
				if aFunction(r.n) {
					out = append(out, r)
				}
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	for _, r := range x.set.resolveRefs(m, n, nil, 0) {
		if r.n != nil && classNode(r.n) && !slices.ContainsFunc(out, func(o originRef) bool { return o.m == r.m && sameNode(o.n, r.n) }) {
			out = append(out, r)
		}
	}
	return out
}

// noteClassMarks notes the decorators and the heritage of a class, for the class and for
// each of its methods. A class of the project named in the heritage stands as a value.
func (x *rootSearch) noteClassMarks(m *sourceModule, class *sitter.Node) {
	defer x.set.valueUses.uses.Recover(m.file)
	targets := []*sitter.Node{class}
	if body := class.ChildByFieldName("body"); body != nil {
		for i := uint(0); i < body.NamedChildCount(); i++ {
			if c := body.NamedChild(i); c.Kind() == "method_definition" {
				targets = append(targets, c)
			}
		}
	}
	for _, d := range decoratorsOf(class) {
		for _, t := range targets {
			x.addMark(m, t, d)
		}
	}
	for i := uint(0); i < class.NamedChildCount(); i++ {
		heritage := class.NamedChild(i)
		if heritage.Kind() != "class_heritage" {
			continue
		}
		for _, t := range targets {
			x.set.valueUses.uses.Add(parse.ValueUse{Definition: parse.Span(m.file, t), DefinitionKind: jsValueKind(t), Site: parse.SiteBase, Line: parse.Span(m.file, heritage)})
		}
		walkNodes(heritage, func(n *sitter.Node) {
			if n.Kind() != "identifier" && n.Kind() != "type_identifier" {
				return
			}
			for _, c := range x.classesNamed(m, n) {
				x.addValue(m, c, parse.SiteValue, heritage, nil, "", false)
			}
		})
	}
}

// classesNamed resolves a name, also the name of a type, to the classes of the project.
func (x *rootSearch) classesNamed(m *sourceModule, n *sitter.Node) []originRef {
	var out []originRef
	for _, d := range x.set.nameDefs(m, n) {
		refs := []originRef{d.ref}
		if d.imp != nil {
			refs = x.set.importRefs(m, d.imp.module, d.imp.name, nil)
		}
		for _, r := range refs {
			if r.n != nil && r.n.Kind() == "identifier" {
				r = first(x.set.resolveRefs(r.m, r.n, nil, 0))
			}
			if r.n != nil && classNode(r.n) {
				out = append(out, r)
			}
		}
	}
	return out
}

// addMark notes a decorator as a mark of a method or a class. Its receiver is the leftmost
// name of the decorator: bus in @bus.before.
func (x *rootSearch) addMark(m *sourceModule, target, d *sitter.Node) {
	u := parse.ValueUse{Definition: parse.Span(m.file, target), DefinitionKind: jsValueKind(target), Site: parse.SiteMark, HandedTo: parse.HandedMark, Line: parse.Span(m.file, d)}
	if d.NamedChildCount() > 0 {
		u.Receiver, u.ReceiverAt = x.leftmostReceiver(m, d.NamedChild(0))
	}
	x.set.valueUses.uses.Add(u)
}

// noteInline notes a function written in place. It is none where it is the value of a
// declaration, an assignment or a field that names it, exported, called where it is
// written, or given to a callback of the language.
func (x *rootSearch) noteInline(m *sourceModule, fn *sitter.Node) {
	defer x.set.valueUses.uses.Recover(m.file)
	if jsValueKind(fn) != parse.ValueInline || exportsIt(m, fn) {
		return
	}
	e, p := fn, fn.Parent()
	for p != nil && wrapperKind(p.Kind()) {
		e, p = p, p.Parent()
	}
	if p == nil || p.Kind() == "call_expression" && sameNode(p.ChildByFieldName("function"), e) {
		return
	}
	if arg := argumentOf(fn); arg != nil && arg.Parent() != nil && x.set.languageCallback(m, arg.Parent().Parent(), arg) {
		return
	}
	line, holder, handed := jsValuePlace(fn)
	x.addValue(m, originRef{m: m, n: fn}, parse.SiteInline, line, holder, handed, false)
}

// addValue adds one use of a definition at a line, with what gets it and its receiver: the
// object of the call, or the leftmost name of the decorator.
func (x *rootSearch) addValue(m *sourceModule, d originRef, site string, line, holder *sitter.Node, handed string, result bool) {
	u := parse.ValueUse{Definition: parse.Span(d.m.file, d.n), DefinitionKind: jsValueKind(d.n), Site: site, HandedTo: handed, Line: parse.Span(m.file, line), ResultHanded: result}
	switch handed {
	case parse.HandedCall:
		u.Receiver, u.ReceiverAt = x.callReceiver(m, holder)
	case parse.HandedMark:
		u.Receiver, u.ReceiverAt = x.leftmostReceiver(m, holder)
	}
	x.set.valueUses.uses.Add(u)
}

// callReceiver returns the object that a call is made on: bus in bus.before(f), this.bus
// in this.bus.before(f), app in app.route('/x').get(f). For a call of a name that is no
// definition of the project, it is what the result is bound to (jsBoundResult).
func (x *rootSearch) callReceiver(m *sourceModule, call *sitter.Node) (string, *analysis.Span) {
	callee := calleeOf(call)
	if callee == nil {
		return "", nil
	}
	if callee.Kind() == "member_expression" {
		object := unwrapTS(callee.ChildByFieldName("object"))
		if namesOnly(object) {
			if object.Kind() == "identifier" {
				return textNode(object, m.src), x.binding(m, object)
			}
			return textNode(object, m.src), nil
		}
		return x.leftmostReceiver(m, object)
	}
	if callee.Kind() != "identifier" || len(x.valueTargets(m, callee)) > 0 {
		return "", nil
	}
	return jsBoundResult(m, call)
}

// jsBoundResult returns what the result of a call is bound to: server in
// const server = makeServer(f) and in server = await makeServer(f). The binding is the
// nearest declaration or assignment around the call whose value holds it, up to the
// arguments of another call or the next function body. A plain name is a binding of the
// project; anything else (this.server) is given as its text.
func jsBoundResult(m *sourceModule, call *sitter.Node) (string, *analysis.Span) {
	for at, p := call, call.Parent(); p != nil && p.Kind() != "arguments" && !jsPlaceEnds(p); at, p = p, p.Parent() {
		var target, bound *sitter.Node
		switch {
		case p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("value"), at):
			if target, bound = p.ChildByFieldName("name"), p; p.Parent() != nil {
				bound = p.Parent()
			}
		case p.Kind() == "assignment_expression" && sameNode(p.ChildByFieldName("right"), at):
			target, bound = p.ChildByFieldName("left"), p
		default:
			continue
		}
		if target == nil {
			return "", nil
		}
		if target.Kind() != "identifier" {
			return textNode(target, m.src), nil
		}
		at := parse.Span(m.file, bound)
		return textNode(target, m.src), &at
	}
	return "", nil
}

// leftmostReceiver returns the leftmost name of an expression, with its binding.
func (x *rootSearch) leftmostReceiver(m *sourceModule, n *sitter.Node) (string, *analysis.Span) {
	for n = unwrapTS(n); n != nil; n = unwrapTS(n) {
		switch n.Kind() {
		case "call_expression", "new_expression":
			n = calleeOf(n)
		case "member_expression":
			n = n.ChildByFieldName("object")
		case "identifier":
			return textNode(n, m.src), x.binding(m, n)
		case "this":
			return "this", nil
		default:
			return "", nil
		}
	}
	return "", nil
}

// binding returns the place that binds a name in the project: its declaration, also in
// another file of the project that it is imported from. A parameter and an import of a
// package have none.
func (x *rootSearch) binding(m *sourceModule, id *sitter.Node) *analysis.Span {
	defs := x.set.nameDefs(m, id)
	if len(defs) != 1 || defs[0].param != nil {
		return nil
	}
	d := defs[0]
	if d.imp != nil {
		refs := x.set.importRefs(m, d.imp.module, d.imp.name, nil)
		if len(refs) != 1 || refs[0].n == nil {
			return nil
		}
		at := parse.Span(refs[0].m.file, refs[0].n)
		return &at
	}
	n := d.at
	if n == nil {
		n = d.ref.n
	}
	if n == nil {
		return nil
	}
	at := parse.Span(m.file, n)
	return &at
}

// jsValuePlace returns the line of a value and what gets it, by one rule: the nearest call
// around the value that holds it in its arguments, at any depth of expression, up to the
// next function body. Then handed is parse.HandedCall, and line and holder are that call.
// When the call is a decorator, the mark gets the value: handed is parse.HandedMark, line
// is the decorator and holder its expression. Without such a call the line is the
// heritage of a class, or the statement that holds the value, and handed is empty.
func jsValuePlace(n *sitter.Node) (line, holder *sitter.Node, handed string) {
	for p := n.Parent(); p != nil && !jsPlaceEnds(p); p = p.Parent() {
		switch p.Kind() {
		case "arguments":
			c := p.Parent()
			if c == nil || c.Kind() != "call_expression" && c.Kind() != "new_expression" {
				continue
			}
			if d := c.Parent(); d != nil && d.Kind() == "decorator" {
				return d, c, parse.HandedMark
			}
			return c, c, parse.HandedCall
		case "class_heritage":
			return p, nil, ""
		}
	}
	at := n
	for at.Parent() != nil && !statementKind(at.Kind()) {
		at = at.Parent()
	}
	return at, nil, ""
}

// jsPlaceEnds reports where the way up from a value ends: a function body, a statement, a
// declaration, a decorator.
func jsPlaceEnds(p *sitter.Node) bool {
	return aFunction(p) || statementKind(p.Kind())
}

func statementKind(kind string) bool {
	switch kind {
	case "decorator", "public_field_definition", "field_definition":
		return true
	}
	return strings.HasSuffix(kind, "_statement") || strings.HasSuffix(kind, "_declaration")
}

// wrapperKind reports an expression that only wraps another: parentheses and types.
func wrapperKind(kind string) bool {
	switch kind {
	case "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression", "type_assertion":
		return true
	}
	return false
}

// ownDefinition reports a name at a place that binds it: the name of a declaration, a
// parameter, a pattern, the left side of an assignment. Such a place is no expression.
// The name of a JSX element (<Panel />) is the name of that element too: the element
// shows the component, which is a call of it and no value.
func ownDefinition(p, e *sitter.Node) bool {
	if p.Kind() == "formal_parameters" || strings.HasSuffix(p.Kind(), "_pattern") {
		return true
	}
	for _, field := range []string{"name", "pattern", "parameter", "label", "alias"} {
		if sameNode(p.ChildByFieldName(field), e) {
			return true
		}
	}
	switch p.Kind() {
	case "assignment_expression", "augmented_assignment_expression", "for_in_statement":
		return sameNode(p.ChildByFieldName("left"), e)
	}
	return false
}

// importedHere reports a name in an import, also in const run = require('./x').run. A
// require anywhere else gives a value: bus.use(require('./x').run).
func importedHere(m *sourceModule, e *sitter.Node) bool {
	for p := e.Parent(); p != nil && !strings.HasSuffix(p.Kind(), "_statement"); p = p.Parent() {
		if p.Kind() == "import_clause" || p.Kind() == "import_specifier" || p.Kind() == "namespace_import" {
			return true
		}
	}
	object := e
	for object.Kind() == "member_expression" {
		object = unwrapTS(object.ChildByFieldName("object"))
	}
	if object.Kind() != "call_expression" {
		return false
	}
	if callee := calleeOf(object); callee == nil || callee.Kind() != "identifier" || textNode(callee, m.src) != "require" {
		return false
	}
	p := e.Parent()
	for p != nil && wrapperKind(p.Kind()) {
		e, p = p, p.Parent()
	}
	return p != nil && p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("value"), e)
}

// exportsIt reports a name, or a function written in place, that an export gives out:
// export { f }, export default f, module.exports = f, exports.f = f, and a direct member
// of the object that is exported (module.exports = { f }, export default { run: f }).
// Anything deeper in an exported value, such as a list of handlers, is handed over with
// that value and stands as a value.
func exportsIt(m *sourceModule, e *sitter.Node) bool {
	up := func(n *sitter.Node) (*sitter.Node, *sitter.Node) {
		p := n.Parent()
		for p != nil && wrapperKind(p.Kind()) {
			n, p = p, p.Parent()
		}
		return n, p
	}
	n, p := up(e)
	if p != nil && p.Kind() == "export_specifier" {
		return true
	}
	if p != nil && p.Kind() == "pair" && sameNode(p.ChildByFieldName("value"), n) {
		n, p = up(p)
	}
	if p != nil && p.Kind() == "object" {
		n, p = up(p)
	}
	if p == nil {
		return false
	}
	switch p.Kind() {
	case "export_statement":
		return true
	case "assignment_expression":
		text := textNode(p.ChildByFieldName("left"), m.src)
		return sameNode(p.ChildByFieldName("right"), n) && (strings.HasPrefix(text, "module.exports") || strings.HasPrefix(text, "exports"))
	}
	return false
}

// namesOnly reports a name or a chain of names: bus, this.bus.
func namesOnly(n *sitter.Node) bool {
	for n != nil && n.Kind() == "member_expression" {
		n = unwrapTS(n.ChildByFieldName("object"))
	}
	return n != nil && (n.Kind() == "identifier" || n.Kind() == "this")
}

func classNode(n *sitter.Node) bool {
	switch n.Kind() {
	case "class_declaration", "class", "abstract_class_declaration":
		return true
	}
	return false
}

// jsValueKind says what a definition is. A function written as the value of a declaration,
// an assignment or a field is named by it.
func jsValueKind(n *sitter.Node) string {
	switch n.Kind() {
	case "method_definition":
		return parse.ValueMethod
	case "class_declaration", "class", "abstract_class_declaration":
		return parse.ValueClass
	case "function_declaration", "generator_function_declaration":
		return parse.ValueFunction
	}
	p := n.Parent()
	for p != nil && wrapperKind(p.Kind()) {
		p = p.Parent()
	}
	if p != nil {
		switch p.Kind() {
		case "variable_declarator", "assignment_expression", "public_field_definition", "field_definition":
			return parse.ValueFunction
		}
	}
	return parse.ValueInline
}
