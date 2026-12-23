package langjs

import (
	"cmp"
	"maps"
	"path/filepath"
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
// that it cannot change the report. It reads the files that the report takes as the
// application (parse.ValueScope), also in a scan of one entry: a use in a file that the
// entry does not reach is a use, and a consumer that closes a record on the uses must
// have seen all of them. A file of tests in which the report has no entry, and a file
// that the project itself excludes (outOfScope), are listed with their own reasons and
// are not read. The search of functionRoots is used again for the files that it walked.
func RunWithValueUses(inv parse.Inventory, entry string, checks []analysis.Check, options parse.Options) (*analysis.AnalysisReport, parse.ValueUses, error) {
	return runValueUses(inv, entry, checks, options, nil)
}

// runValueUses is RunWithValueUses with a step that runs while the files are still open:
// while gets the report, the collection and called, which says whether the project calls a
// definition (calledInProject). Added for step 06.
func runValueUses(inv parse.Inventory, entry string, checks []analysis.Check, options parse.Options, while func(*analysis.AnalysisReport, *parse.ValueUses, parse.RegistrationFacts)) (*analysis.AnalysisReport, parse.ValueUses, error) {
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
	if entry != "" {
		entry = filepath.ToSlash(filepath.Clean(entry)) // as the report reads it
	}
	v := set.valueUses
	scope := parse.ScopeOfReport(r, entry)
	var files []*sourceModule
	for _, file := range selected {
		if set.outOfScope(file, entry, &v.uses) {
			continue // listed as out of scope
		}
		if !v.uses.InScope(scope, file, testPath(file)) {
			continue // listed as a test without an entry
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
	// The search of the report walked a part of these files: all but the tests with an
	// entry in a whole scan, the entry alone in a scan of one entry. It is used again for
	// them, with its index of names and its resolved places, and a second search walks
	// the others.
	var searches []*rootSearch
	rest := files
	if x := v.search; x != nil && len(x.files) > 0 && !slices.ContainsFunc(x.files, func(m *sourceModule) bool { return !slices.Contains(files, m) }) {
		searches = append(searches, x)
		rest = slices.DeleteFunc(slices.Clone(files), func(m *sourceModule) bool { return slices.Contains(x.files, m) })
	} else {
		// The search of the report did not run, or walked a file that the collection does
		// not read: what it met is dropped.
		set.valueUses = &jsValueUses{names: map[string]bool{}, uses: v.uses}
		v = set.valueUses
	}
	if len(rest) > 0 || len(searches) == 0 {
		searches = append(searches, &rootSearch{set: set, files: rest, uses: map[nodeKey]*functionUse{}, resolved: map[uintptr][]originRef{}, targets: map[string]map[nodeKey][]originRef{}})
	}
	defer set.cacheScopes()() // the scopes of the files, as the search of the report keeps them
	set.defsMemo = map[calledPlaceKey][]originDef{}
	defer func() { set.defsMemo = nil }()
	collectValues(set, searches)
	noteCallValues(set, searches)
	v.uses.Sort()
	if while != nil {
		while(r, &v.uses, parse.RegistrationFacts{Called: func(def, line analysis.Span) bool { return calledInProject(set, searches, def, line) }, Unit: set.packageDir,
			Name: set.definitionLabel, Source: set.functionSource, Digest: set.fileDigest, Readers: set.passReaderFacts, Importers: set.importersOf(selected)})
	}
	return r, v.uses, nil
}

// outOfScope reports a file that the collection does not read: the configuration of its
// own project excludes it (scopeExcluded, the scan's one decision about its scope), and
// it is not the file that --entry names, which the report always reads. Such a file is no
// part of the collection, in a whole scan and in a scan of one entry alike: it is not
// walked, and no name resolves into it. The report of an entry scan does not apply the
// exclusion of the project, so the collection applies it here, after the report is built,
// and it keeps every excluded file, the one that --entry names too: for an entry in such
// a file, the excluded files beside it are files that the report read and the collection
// did not (parse.ValueUses.FilesHidingUsesOf). The path of a file decides nothing here: a
// file of tests is read or not by the rule of parse.ValueScope.
func (s *moduleSet) outOfScope(file, entry string, uses *parse.ValueUses) bool {
	if !s.scopeExcluded(file) {
		return false
	}
	uses.OutOfScope(file, file == entry)
	if file == entry {
		return false
	}
	delete(s.allowed, file)
	return true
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
	// family are the methods of the classes of the project by name: what a method of an
	// object that is not known can be.
	family map[string][]originRef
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
		if p := n.Parent(); p != nil && p.Kind() == "object" {
			v.inline = append(v.inline, originRef{m: m, n: n}) // { key(req) { … } }: a function written in place
		}
		if p := n.Parent(); p != nil && p.Kind() == "class_body" {
			if name, constructor := callableName(m, n); name != "" && !constructor {
				if v.family == nil {
					v.family = map[string][]originRef{}
				}
				v.family[name] = append(v.family[name], originRef{m: m, n: n})
			}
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

// collectValues fills the collection from the index of names and the sites of the
// searches. Each search walks its own files; together they walk every file that the
// collection reads. The resolvers are those of the set, so a place resolves alike in
// each of them.
func collectValues(set *moduleSet, searches []*rootSearch) {
	v := set.valueUses
	v.resolvedMember = map[uintptr]bool{}
	for _, x := range searches {
		x.named("") // builds the index and meets the sites
		for _, m := range x.files {
			for local, imp := range m.imports {
				if set.importModule(m, imp.module) != nil {
					v.names[local] = true // a definition of the project under the name of its import
				}
			}
		}
	}
	names := make([]string, 0, len(v.names))
	for name := range v.names {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, x := range searches {
		for _, name := range names {
			for _, at := range x.named(name) {
				x.noteValue(at)
			}
		}
	}
	x := searches[0]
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
		if !x.markObject(m, line) {
			handed = parse.HandedMark // the decorator's own name: a value that the mark gets
		}
	case called != nil:
		if line, holder, handed = jsValuePlace(m, called); !parse.Handed(handed) {
			return // a call of it, also when only a part of its result is handed
		}
	case p.Kind() == "decorator":
		line = p // @guard
		if !x.markObject(m, line) {
			handed = parse.HandedMark
		}
	default:
		if arg := argumentOf(e); arg != nil && arg.Parent() != nil && x.set.languageCallback(m, arg.Parent().Parent(), arg) {
			return
		}
		line, holder, handed = jsValuePlace(m, e)
	}
	if op := expr.Parent(); op != nil && op.Kind() == "member_expression" && sameNode(op.ChildByFieldName("object"), expr) && x.memberResolves(m, op) {
		return // Auth in Auth.verify: a part of the name of the method
	}
	targets, unclear := x.valueTargets(m, expr)
	value := expr
	if result {
		value = called
	}
	for _, t := range targets {
		x.addValue(m, t, parse.SiteValue, value, line, holder, handed, result, unclear)
	}
}

// memberResolves reports a member expression that names a definition, once for each.
func (x *rootSearch) memberResolves(m *sourceModule, n *sitter.Node) bool {
	v := x.set.valueUses
	if known, ok := v.resolvedMember[n.Id()]; ok {
		return known
	}
	targets, unclear := x.valueTargets(m, n)
	known := len(targets) > 0 && !unclear
	v.resolvedMember[n.Id()] = known
	return known
}

// valueTargets resolves an expression to the functions, methods and classes of the project
// that it names. A method of an object that is not known can be each method of that name:
// then unclear is set, and nothing is dropped.
func (x *rootSearch) valueTargets(m *sourceModule, n *sitter.Node) ([]originRef, bool) {
	// One reading for each node in a scan (06.P): a member expression was resolved by
	// memberResolves and again by noteValue, and a call again for each definition of its
	// name. The index of names, and the family of methods it fills, are complete before
	// the first question, so the answer for a node does not change within the scan. A
	// reading that fails is not kept.
	key := calledPlaceKey{m, n.Id()}
	if t, ok := x.targetsOf[key]; ok {
		return t.targets, t.unclear
	}
	out, unclear := x.resolveValueTargets(m, n)
	if x.targetsOf == nil {
		x.targetsOf = map[calledPlaceKey]resolvedTargets{}
	}
	x.targetsOf[key] = resolvedTargets{out, unclear}
	return out, unclear
}

// resolvedTargets is one answer of valueTargets.
type resolvedTargets struct {
	targets []originRef
	unclear bool
}

func (x *rootSearch) resolveValueTargets(m *sourceModule, n *sitter.Node) (out []originRef, unclear bool) {
	if fns := x.functionsAt(m, n); len(fns) > 0 {
		return fns, false
	}
	if n.Kind() == "member_expression" {
		// Auth.verify: a member of a class of the project, by its class. Auth.prototype.check
		// is the language's own name of a method of the class.
		key, object := textNode(n.ChildByFieldName("property"), m.src), unwrapTS(n.ChildByFieldName("object"))
		if object != nil && object.Kind() == "member_expression" && textNode(object.ChildByFieldName("property"), m.src) == "prototype" {
			object = unwrapTS(object.ChildByFieldName("object"))
		}
		known := false
		for _, class := range x.set.resolveRefs(m, object, nil, 0) {
			if class.n == nil || !classNode(class.n) {
				continue
			}
			known = true
			for _, r := range classMembers(class.m, class.n.ChildByFieldName("body"), key) {
				if aFunction(r.n) {
					out = append(out, r)
				}
			}
		}
		if len(out) > 0 {
			return out, false
		}
		if family := x.set.valueUses.family[key]; !known && object != nil && object.Kind() != "this" && object.Kind() != "super" && len(family) > 0 {
			return family, true // g.check with a parameter g
		}
	}
	for _, r := range x.set.resolveRefs(m, n, nil, 0) {
		if r.n != nil && classNode(r.n) && !slices.ContainsFunc(out, func(o originRef) bool { return o.m == r.m && sameNode(o.n, r.n) }) {
			out = append(out, r)
		}
	}
	return out, false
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
			x.addUse(m, parse.ValueUse{Definition: parse.Span(m.file, t), DefinitionKind: jsValueKind(t), Site: parse.SiteBase, Line: parse.Span(m.file, heritage)}, heritage)
		}
		walkNodes(heritage, func(n *sitter.Node) {
			if n.Kind() != "identifier" && n.Kind() != "type_identifier" {
				return
			}
			for _, c := range x.classesNamed(m, n) {
				x.addValue(m, c, parse.SiteValue, n, heritage, nil, "", false, false)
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
	u.MarkObject = x.markObject(m, d)
	x.addUse(m, u, d)
}

// markObject reports a decorator that reads a member of its leftmost name, a name bound
// to an object of the project that names no definition of the project: bus in
// @bus.before (parse.ValueUse.MarkObject).
func (x *rootSearch) markObject(m *sourceModule, d *sitter.Node) bool {
	if d == nil || d.NamedChildCount() == 0 {
		return false
	}
	n := unwrapTS(d.NamedChild(0))
	if n != nil && n.Kind() == "call_expression" {
		n = unwrapTS(calleeOf(n))
	}
	if n == nil || n.Kind() != "member_expression" {
		return false
	}
	id := jsLeftmostName(n)
	if id == nil || x.binding(m, id) == nil {
		return false
	}
	targets, _ := x.valueTargets(m, id)
	return len(targets) == 0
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
	line, holder, handed := jsValuePlace(m, fn)
	x.addValue(m, originRef{m: m, n: fn}, parse.SiteInline, fn, line, holder, handed, false, false)
}

// addValue adds one use of a definition at a line, with what gets it and its receiver: the
// object of the call, the leftmost name of the decorator, or the field that the value is
// assigned to. value is the value itself; holder is what jsValuePlace returns.
func (x *rootSearch) addValue(m *sourceModule, d originRef, site string, value, line, holder *sitter.Node, handed string, result, unclear bool) {
	u := parse.ValueUse{Definition: parse.Span(d.m.file, d.n), DefinitionKind: jsValueKind(d.n), Site: site, HandedTo: handed, Line: parse.Span(m.file, line), ResultHanded: result,
		Value: parse.Span(m.file, value)}
	switch handed {
	case parse.HandedCall:
		u.Receiver, u.ReceiverAt = x.callReceiver(m, holder)
	case parse.HandedMark:
		u.Receiver, u.ReceiverAt = x.leftmostReceiver(m, holder)
		u.MarkSubject = site != parse.SiteInline && jsMarkSubject(value)
		u.MarkSelf = holder == nil
	case parse.HandedPart:
		if d := holder.Parent(); d != nil && d.Kind() == "decorator" {
			u.Receiver, u.ReceiverAt = x.leftmostReceiver(m, holder)
		} else {
			u.Receiver, u.ReceiverAt = x.callReceiver(m, holder)
		}
	default:
		if holder != nil {
			u.Receiver = jsAssignedTo(m, holder) // bus.onError = helper
		}
	}
	if unclear {
		u.Limits = []string{parse.LimitUnclear}
	}
	x.addUse(m, u, line)
}

// jsMarkSubject reports a value that a decorator gets that is what the decorator is or is
// about (parse.ValueUse.MarkSubject): its own name or call, or a value standing by itself
// as an argument of the decorator's call. The caller leaves out a function written there.
func jsMarkSubject(value *sitter.Node) bool {
	p := value.Parent()
	for p != nil && wrapperKind(p.Kind()) {
		p = p.Parent()
	}
	if p != nil && p.Kind() == "decorator" {
		return true // @guard, @register('x')
	}
	if p == nil || p.Kind() != "arguments" {
		return false // a value inside another value: an object literal, an array
	}
	c := p.Parent()
	return c != nil && c.Kind() == "call_expression" && c.Parent() != nil && c.Parent().Kind() == "decorator"
}

// addUse adds a use with the facts that step 06 reads about its line: whether the line
// stands in a branch, a loop or an exception handler, and whether its receiver is a name
// of a package.
func (x *rootSearch) addUse(m *sourceModule, u parse.ValueUse, line *sitter.Node) {
	u.Conditional = jsConditional(line)
	if fn := jsWithin(line); fn != nil {
		u.Within = parse.Span(m.file, fn)
	}
	u.ReceiverPackage = u.Receiver != "" && u.ReceiverAt == nil && x.set.packageName(m, u.Receiver)
	x.set.valueUses.uses.Add(u)
}

// callReceiver returns the object that a call is made on: bus in bus.before(f), this.bus
// in this.bus.before(f), and the object that a chain starts on: app in
// app.route('/x').get(f), this.bus in this.bus.route('/x').get(f). A call on anything else
// (an element, the result of a function) has that object as its text, without a binding:
// app.items[0] in app.items[0].use(f), make() in make().use(f). For a call of a name that
// is no definition of the project, it is what the result is bound to (jsBoundResult).
func (x *rootSearch) callReceiver(m *sourceModule, call *sitter.Node) (string, *analysis.Span) {
	callee := calleeOf(call)
	if callee == nil {
		return "", nil
	}
	if callee.Kind() == "member_expression" {
		object := jsChainStart(unwrapTS(callee.ChildByFieldName("object")))
		if object == nil {
			return "", nil
		}
		if object.Kind() == "identifier" {
			return textNode(object, m.src), x.binding(m, object)
		}
		return textNode(object, m.src), nil
	}
	if callee.Kind() != "identifier" {
		return "", nil
	}
	if targets, _ := x.valueTargets(m, callee); len(targets) > 0 {
		return "", nil
	}
	return jsBoundResult(m, call)
}

// jsBoundResult returns what the result of a call is bound to: server in
// const server = makeServer(f) and in server = await makeServer(f). A plain name is a
// binding of the project; anything else (this.server) is given as its text.
func jsBoundResult(m *sourceModule, call *sitter.Node) (string, *analysis.Span) {
	target, bound := jsBoundTarget(call)
	if target == nil {
		return "", nil
	}
	if target.Kind() != "identifier" {
		return textNode(target, m.src), nil
	}
	at := parse.Span(m.file, bound)
	return textNode(target, m.src), &at
}

// jsBoundTarget returns the target that an expression is bound to, with the binding: the
// nearest declaration or assignment around the expression whose value holds it, up to the
// arguments of another call or the next function body.
func jsBoundTarget(value *sitter.Node) (target, bound *sitter.Node) {
	for at, p := value, value.Parent(); p != nil && p.Kind() != "arguments" && !jsPlaceEnds(p); at, p = p, p.Parent() {
		switch {
		case p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("value"), at):
			// The declarator is the binding, as for every other use of the name
			// (declarationOf): const server = make(f) and server.on(g) name one object.
			target, bound = p.ChildByFieldName("name"), p
		case (p.Kind() == "assignment_expression" || p.Kind() == "augmented_assignment_expression") && sameNode(p.ChildByFieldName("right"), at):
			target, bound = p.ChildByFieldName("left"), p
		default:
			continue
		}
		if target == nil {
			return nil, nil
		}
		return target, bound
	}
	return nil, nil
}

// jsAssignedTo returns the target of the assignment whose value holds a value that no call
// and no mark gets, when the target is a field or an element of an object: bus.onError in
// bus.onError = helper, this.hooks in this.hooks = [helper]. The object takes the value
// as a call on it would. A plain name only names the value and is no receiver, and neither
// is an export of the module (module.exports = { handlers: [f] }).
func jsAssignedTo(m *sourceModule, value *sitter.Node) string {
	if target, _ := jsBoundTarget(value); target != nil && (target.Kind() == "member_expression" || target.Kind() == "subscript_expression") {
		if text := textNode(target, m.src); !exportTarget(text) {
			return text
		}
	}
	return ""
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
// another file of the project that it is imported from, by import or by require. A
// parameter, the name of a loop and an import of a package have none. An object imported
// from another file is one object (06, D16): the place is the declaration that binds it in
// its own file (const router = Router()), the same that a name there resolves to, also
// when the module exports it by its name (module.exports = router).
func (x *rootSearch) binding(m *sourceModule, id *sitter.Node) *analysis.Span {
	defs := x.set.nameDefs(m, id)
	if len(defs) != 1 {
		return nil
	}
	d := defs[0]
	if d.param != nil {
		return x.parameterBinding(m, d)
	}
	imp := d.imp
	if imp == nil && d.at != nil {
		// const sub = require('./sub'): the module keeps it as an import of that name.
		if i, ok := m.imports[textNode(id, m.src)]; ok && i.declaration != nil && d.at.StartByte() >= i.declaration.StartByte() && d.at.EndByte() <= i.declaration.EndByte() && x.set.importModule(m, i.module) != nil {
			imp = &i
		}
	}
	if imp != nil {
		refs := x.set.importRefs(m, imp.module, imp.name, nil)
		if len(refs) != 1 || refs[0].n == nil {
			return nil
		}
		at := parse.Span(refs[0].m.file, x.declarationOf(refs[0].m, refs[0].n))
		return &at
	}
	n := d.at
	if n == nil {
		n = d.ref.n
	}
	if n == nil {
		return nil
	}
	if p := n.Parent(); p != nil && p.Kind() == "for_in_statement" && sameNode(p.ChildByFieldName("right"), n) {
		return nil // the name of a loop stands for each element: no one object
	}
	at := parse.Span(m.file, x.declarationOf(m, n))
	return &at
}

// parameterBinding returns the binding of a parameter, a plain name that the body of its
// function does not assign again: one binding inside that body (06, the owner's revision of
// 2026-12-21). A pattern, and a name assigned again, have none.
func (x *rootSearch) parameterBinding(m *sourceModule, d originDef) *analysis.Span {
	params := parameterPatterns(d.param)
	if len(d.ref.fields) > 0 || d.index >= len(params) || params[d.index] == nil {
		return nil
	}
	return x.parameterAt(m, d.param, params[d.index])
}

// parameterAt returns the binding of the parameter p of the function fn: p itself, when it
// is a plain name that the body does not assign again.
func (x *rootSearch) parameterAt(m *sourceModule, fn, p *sitter.Node) *analysis.Span {
	if p == nil || p.Kind() != "identifier" {
		return nil
	}
	for _, a := range m.originIndex().assigned[textNode(p, m.src)] {
		if a.StartByte() >= fn.StartByte() && a.EndByte() <= fn.EndByte() {
			return nil
		}
	}
	at := parse.Span(m.file, p)
	if v := x.set.valueUses; v != nil {
		v.uses.AddParameter(at)
	}
	return &at
}

// declarationOf returns the declaration that binds a value in its own file: the
// declarator of const router = Router() for the value Router() and for an exported name
// router. Anything else is returned as it is.
func (x *rootSearch) declarationOf(m *sourceModule, n *sitter.Node) *sitter.Node {
	if n.Kind() == "identifier" {
		if defs := x.set.nameDefs(m, n); len(defs) == 1 && defs[0].param == nil && defs[0].imp == nil {
			if defs[0].at != nil {
				n = defs[0].at
			} else if defs[0].ref.n != nil {
				n = defs[0].ref.n
			}
		}
	}
	v := n
	for p := v.Parent(); p != nil && wrapperKind(p.Kind()); p = v.Parent() {
		v = p
	}
	if p := v.Parent(); p != nil && p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("value"), v) {
		return p
	}
	return n
}

// jsValuePlace returns the line of a value and what gets it, by one rule: the nearest call
// around the value that holds it in its arguments, at any depth of expression, up to the
// next function body. Then handed is parse.HandedCall, and line and holder are that call.
// When the call is a decorator, the mark gets the value: handed is parse.HandedMark, line
// is the decorator and holder its expression. Without such a call the line is the
// heritage of a class, or the statement that holds the value, handed is empty and holder
// is the value itself.
//
// The value itself must be what the call holds. Where the code around takes something
// from it (jsTakenFrom), the nearest call or mark gets a part of it: handed is
// parse.HandedPart, with the same line and holder. Without such a call the line is the
// statement, or the heritage, and holder is nil.
func jsValuePlace(m *sourceModule, n *sitter.Node) (line, holder *sitter.Node, handed string) {
	holder = n
	for at, p := n, n.Parent(); p != nil && !jsPlaceEnds(p); at, p = p, p.Parent() {
		if holder != nil && jsTakenFrom(p, at) {
			// helper.bind(obj): the bound function is the value. The way to bind is read on
			// the definition itself, not on the result of a call.
			if bound := jsBoundFunction(m, p); bound != nil && n.Kind() != "call_expression" && n.Kind() != "new_expression" {
				p = bound
				continue
			}
			holder = nil
		}
		switch p.Kind() {
		case "arguments":
			c := p.Parent()
			if c == nil || c.Kind() != "call_expression" && c.Kind() != "new_expression" {
				continue
			}
			line, handed = c, parse.HandedCall
			if d := c.Parent(); d != nil && d.Kind() == "decorator" {
				line, handed = d, parse.HandedMark
			}
			if holder == nil {
				handed = parse.HandedPart
			}
			return line, c, handed
		case "class_heritage":
			return p, nil, ""
		}
	}
	at := n
	for at.Parent() != nil && !statementKind(at.Kind()) {
		at = at.Parent()
	}
	return at, holder, ""
}

// jsTakenFrom reports that p takes something from its child at and does not pass it on: at
// is the object of a member or of an element, or what a call runs. In
// render({ users: Guard.objects.all() }), bus.use(new Guard().check) and
// bus.use(limit(10).x) the call gets what is read off the class or the result, not the
// class or the result.
func jsTakenFrom(p, at *sitter.Node) bool {
	switch p.Kind() {
	case "member_expression", "subscript_expression":
		return sameNode(p.ChildByFieldName("object"), at)
	case "call_expression":
		return sameNode(p.ChildByFieldName("function"), at)
	case "new_expression":
		return sameNode(p.ChildByFieldName("constructor"), at)
	}
	return false
}

// jsBoundFunction returns the call f.bind(obj) when member is its f.bind: the language's
// own way to bind a function to an object, whose result is that function.
func jsBoundFunction(m *sourceModule, member *sitter.Node) *sitter.Node {
	if member.Kind() != "member_expression" || textNode(member.ChildByFieldName("property"), m.src) != "bind" {
		return nil
	}
	if c := member.Parent(); c != nil && c.Kind() == "call_expression" && sameNode(c.ChildByFieldName("function"), member) {
		return c
	}
	return nil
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
	if strings.HasSuffix(p.Kind(), "assignment_pattern") && sameNode(p.ChildByFieldName("right"), e) {
		return false // the default of a pattern is an expression: { h = helper }, (handler = helper)
	}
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
		return sameNode(p.ChildByFieldName("right"), n) && exportTarget(textNode(p.ChildByFieldName("left"), m.src))
	}
	return false
}

// exportTarget reports the target of an assignment that gives a value out of the module:
// module.exports or exports as the whole object, alone or with a member or an element
// (module.exports, exports.f, exports['f']). A name that only starts so is another name.
func exportTarget(text string) bool {
	for _, object := range []string{"module.exports", "exports"} {
		if rest, ok := strings.CutPrefix(text, object); ok && (rest == "" || rest[0] == '.' || rest[0] == '[') {
			return true
		}
	}
	return false
}

// jsChainStart returns the object that a chain of calls starts on: app in
// app.route('/x').get, this.bus in this.bus.route('/x').sub.get. An expression that is no
// such chain is returned as it is.
func jsChainStart(object *sitter.Node) *sitter.Node {
	for n := object; n != nil && !namesOnly(n); {
		switch n.Kind() {
		case "call_expression":
			if n = calleeOf(n); n == nil || n.Kind() != "member_expression" {
				return object
			}
			n = unwrapTS(n.ChildByFieldName("object"))
		case "member_expression":
			n = unwrapTS(n.ChildByFieldName("object"))
		default:
			return object
		}
		if namesOnly(n) {
			return n
		}
	}
	return object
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
// an assignment or a field is named by it. A method written in an object literal is a
// function written in place, like the value of a key.
func jsValueKind(n *sitter.Node) string {
	switch n.Kind() {
	case "method_definition":
		if p := n.Parent(); p != nil && p.Kind() == "object" {
			return parse.ValueInline // a method written in an object literal, as key: function () {} is
		}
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

// The facts below were added for step 06 (registered functions,
// .zazz/specifications/report-shared-code-middleware/06-middleware.md, section 2). Each is
// read by its own rule from the sites and the resolvers that exist, and changes no report.

// jsConditional reports a line that stands in a branch, a loop or an exception handler: an
// ancestor between the line and the next function body, or the top of the file, that the
// grammar calls a conditional, a loop or an exception handler. What lies inside the line
// (a ternary, a short-circuit) is no branch of the line.
func jsConditional(line *sitter.Node) bool {
	for p := line.Parent(); p != nil; p = p.Parent() {
		if aFunction(p) {
			return false
		}
		switch p.Kind() {
		case "if_statement", "switch_statement", "ternary_expression", // conditionals
			"for_statement", "for_in_statement", "while_statement", "do_statement", // loops
			"catch_clause": // exception handlers
			return true
		}
	}
	return false
}

// jsWithin returns the innermost function whose body holds a line: a decorator, a
// parameter and a class header are outside the function they belong to.
func jsWithin(line *sitter.Node) *sitter.Node {
	for at, p := line, line.Parent(); p != nil; at, p = p, p.Parent() {
		if aFunction(p) && sameNode(p.ChildByFieldName("body"), at) {
			return p
		}
	}
	return nil
}

// packageName reports a name, or a member of one, whose leftmost name is an import from
// outside the project: Guarded in @Guarded(AdminGuard), cors in cors.allow.
func (s *moduleSet) packageName(m *sourceModule, name string) bool {
	first := name
	if i := strings.IndexAny(name, ".[("); i >= 0 {
		first = name[:i]
	}
	imp, ok := m.imports[first]
	return ok && s.importModule(m, imp.module) == nil
}

// jsGrammarLiteral reports a literal of the grammar: a text, a number, a constant, a regular
// expression, or an array or an object written in place. A definition in it is a use of
// the collection already.
func jsGrammarLiteral(n *sitter.Node) bool {
	switch n.Kind() {
	case "string", "template_string", "number", "true", "false", "null", "undefined", "regex", "array", "object":
		return true
	}
	return false
}

// jsLeftmostName returns the name that a value starts with: cors in cors(), in cors.allow
// and in cors.allow['x']; hooks in ...hooks.
func jsLeftmostName(n *sitter.Node) *sitter.Node {
	for n = unwrapTS(n); n != nil; n = unwrapTS(n) {
		switch n.Kind() {
		case "identifier":
			return n
		case "call_expression", "new_expression":
			n = calleeOf(n)
		case "member_expression", "subscript_expression":
			n = n.ChildByFieldName("object")
		case "spread_element", "await_expression", "parenthesized_expression":
			n = n.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}

// noteCallValues reads the values on calls (parse.CallValue): the direct arguments of a
// call made on an object that a use of the collection has as its receiver, and a name of
// such an object handed to a call on another binding of the project. The calls are found
// through the places of the names of those objects, in the index of names that the
// searches keep: where the name starts the chain of a call, is a direct argument, or is
// bound to the result of a call.
func noteCallValues(set *moduleSet, searches []*rootSearch) {
	v := set.valueUses
	objects, names := map[analysis.Span]bool{}, map[string]bool{}
	held := map[string][]analysis.Span{}
	for _, u := range v.uses.Uses {
		if u.ReceiverAt != nil {
			objects[*u.ReceiverAt] = true
			first := u.Receiver
			if i := strings.IndexAny(first, ".[("); i >= 0 {
				first = first[:i]
			}
			names[first] = true
		}
		if u.Value.File != "" {
			held[u.Value.File] = append(held[u.Value.File], u.Value)
		}
	}
	for file := range held {
		slices.SortFunc(held[file], func(a, b analysis.Span) int { return a.StartByte - b.StartByte })
	}
	sorted := slices.Sorted(maps.Keys(names))
	type callAt struct {
		file  string
		start uint
	}
	for _, x := range searches {
		seen := map[callAt]bool{}
		for _, name := range sorted {
			for _, at := range x.named(name) {
				for _, call := range callsAround(at.n) {
					if key := (callAt{at.m.file, call.StartByte()}); !seen[key] {
						seen[key] = true
						func() {
							defer v.uses.Recover(at.m.file)
							x.noteValuesOf(at.m, call, objects, held[at.m.file])
						}()
					}
				}
			}
		}
	}
	slices.SortFunc(v.uses.Values, func(a, b parse.CallValue) int {
		return cmp.Or(strings.Compare(a.Line.File, b.Line.File), a.Line.StartByte-b.Line.StartByte, a.Value.StartByte-b.Value.StartByte)
	})
}

// callsAround returns the calls that a place of a name can have values on: each call of
// the chain that the name starts (app in app.route('/x').get(f)), the call that has the
// name as a direct argument, and the call whose result the name is bound to.
func callsAround(id *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	at, member := id, false
	for {
		p := at.Parent()
		for p != nil && wrapperKind(p.Kind()) {
			at, p = p, p.Parent()
		}
		if p == nil {
			break
		}
		if p.Kind() == "member_expression" && sameNode(unwrapTS(p.ChildByFieldName("object")), unwrapTS(at)) {
			at, member = p, true
			continue
		}
		if member && (p.Kind() == "call_expression" || p.Kind() == "new_expression") && sameNode(calleeOf(p), unwrapTS(at)) {
			out = append(out, p)
			at = p
			continue
		}
		break
	}
	if p := id.Parent(); p != nil && p.Kind() == "arguments" && p.Parent() != nil {
		out = append(out, p.Parent())
	}
	if p := id.Parent(); p != nil && (p.Kind() == "variable_declarator" && sameNode(p.ChildByFieldName("name"), id) || p.Kind() == "assignment_expression" && sameNode(p.ChildByFieldName("left"), id)) {
		value := p.ChildByFieldName("value")
		if value == nil {
			value = p.ChildByFieldName("right")
		}
		for value != nil && (wrapperKind(value.Kind()) || value.Kind() == "await_expression") {
			value = value.NamedChild(0)
		}
		if value != nil && (value.Kind() == "call_expression" || value.Kind() == "new_expression") {
			out = append(out, value)
		}
	}
	return out
}

// noteValuesOf reads the values on one call.
func (x *rootSearch) noteValuesOf(m *sourceModule, call *sitter.Node, objects map[analysis.Span]bool, held []analysis.Span) {
	list := call.ChildByFieldName("arguments")
	if list == nil || list.Kind() != "arguments" || list.NamedChildCount() == 0 {
		return
	}
	x.noteObjectsToParameters(m, call, list, objects)
	receiver, at := x.callReceiver(m, call)
	if at == nil {
		return
	}
	known := objects[*at]
	for i := uint(0); i < list.NamedChildCount(); i++ {
		a := list.NamedChild(i)
		if a.Kind() == "comment" || jsGrammarLiteral(unwrapTS(a)) || holdsUse(held, parse.Span(m.file, a)) {
			continue
		}
		value := parse.CallValue{Value: parse.Span(m.file, a), Line: parse.Span(m.file, call), Receiver: receiver, ReceiverAt: at, Conditional: jsConditional(call)}
		if id := unwrapTS(a); id.Kind() == "identifier" {
			if object := x.binding(m, id); object != nil && objects[*object] {
				value.Kind, value.Object = parse.CallValueObject, object
				x.set.valueUses.uses.Values = append(x.set.valueUses.uses.Values, value)
				continue
			}
		}
		if !known {
			continue
		}
		value.Kind = parse.CallValueUnresolved
		if first := jsLeftmostName(a); first != nil && x.set.packageName(m, textNode(first, m.src)) {
			value.Kind = parse.CallValuePackage
		}
		x.set.valueUses.uses.Values = append(x.set.valueUses.uses.Values, value)
	}
}

// noteObjectsToParameters reads a call of one function of the project that passes an
// object of the collection to a parameter: the object is handed over to the parameter's
// binding (parameterBinding), one step (06, the owner's revision of 2026-12-21).
func (x *rootSearch) noteObjectsToParameters(m *sourceModule, call, list *sitter.Node, objects map[analysis.Span]bool) {
	callee := unwrapTS(calleeOf(call))
	if callee == nil || callee.Kind() != "identifier" || call.Kind() != "call_expression" {
		return
	}
	targets, unclear := x.valueTargets(m, callee)
	if unclear || len(targets) != 1 || !aFunction(targets[0].n) {
		return
	}
	fn := targets[0]
	params := parameterPatterns(fn.n)
	for i := uint(0); i < list.NamedChildCount() && int(i) < len(params); i++ {
		id, p := unwrapTS(list.NamedChild(i)), params[i]
		if id == nil || id.Kind() != "identifier" || p == nil || p.Kind() != "identifier" {
			continue
		}
		object := x.binding(m, id)
		if object == nil || !objects[*object] {
			continue
		}
		param := x.parameterAt(fn.m, fn.n, p)
		if param == nil {
			continue
		}
		x.set.valueUses.uses.Values = append(x.set.valueUses.uses.Values, parse.CallValue{Kind: parse.CallValueObject, Value: parse.Span(m.file, id), Line: parse.Span(m.file, call),
			Receiver: textNode(p, fn.m.src), ReceiverAt: param, Object: object, Conditional: jsConditional(call)})
	}
}

// holdsUse reports a value that holds the value of a use: such a value names a
// definition of the project. held is sorted by start.
func holdsUse(held []analysis.Span, value analysis.Span) bool {
	i, _ := slices.BinarySearchFunc(held, value.StartByte, func(h analysis.Span, start int) int { return h.StartByte - start })
	for ; i < len(held) && held[i].StartByte < value.EndByte; i++ {
		if held[i].EndByte <= value.EndByte {
			return true
		}
	}
	return false
}

// calledInProject reports whether the project calls a definition: a function or a method
// that a call or new resolves to, also by .call or .apply, a class that new makes. The
// places of its name are those of the index of names, with the names of its imports; they
// are resolved here, for the definitions asked for only. A call of a method of an object
// that is not known can be it (unclear): unknown counts as called. A call inside the
// definition itself does not start it, and neither does a call inside line, the row's own
// line: there the factory call whose result is handed over is the registration.
func calledInProject(set *moduleSet, searches []*rootSearch, def, line analysis.Span) (called bool) {
	m := set.modules[def.File]
	if m == nil {
		return true
	}
	defer func() {
		if recover() != nil {
			called = true // unknown counts as called
		}
	}()
	fn := m.tree.RootNode().NamedDescendantForByteRange(uint(def.StartByte), uint(def.EndByte))
	for fn != nil && (int(fn.StartByte()) != def.StartByte || int(fn.EndByte()) != def.EndByte || !isFunctionNode(fn) && !classNode(fn)) {
		fn = fn.Parent()
	}
	if fn == nil {
		return true
	}
	name, _ := callableName(m, fn)
	if classNode(fn) {
		if id := fn.ChildByFieldName("name"); id != nil {
			name = textNode(id, m.src)
		}
	}
	if name == "" {
		return false // a function written in place has no name to be called by
	}
	for _, x := range searches {
		places := slices.Concat(x.named(name), x.renamed(m, fn, name))
		for _, at := range places {
			if at.m == m && int(at.n.StartByte()) >= def.StartByte && int(at.n.EndByte()) <= def.EndByte {
				continue
			}
			if at.m.file == line.File && int(at.n.StartByte()) >= line.StartByte && int(at.n.EndByte()) <= line.EndByte {
				continue // the call at the row's own line is the registration
			}
			if slices.ContainsFunc(x.callTargets(at), func(t originRef) bool { return t.m == m && sameNode(t.n, fn) }) {
				return true
			}
		}
	}
	return false
}

// calledPlaceKey is one node of one module.
type calledPlaceKey struct {
	m  *sourceModule
	id uintptr
}

// callPlace is what a place of a name calls: nothing when the place is no call.
type callPlace struct{ targets []originRef }

// callTargets gives the definitions that the place of a name calls: a call or new of the
// name, or its .call or .apply. Each place is read once in a scan, at the first question
// that reaches it (06.P: the places of a common name were resolved again for each
// definition of that name). A place whose reading fails is not kept, so that every
// question that reaches it fails as before.
func (x *rootSearch) callTargets(at originRef) []originRef {
	key := calledPlaceKey{at.m, at.n.Id()}
	if c, ok := x.callPlaces[key]; ok {
		return c.targets
	}
	c := &callPlace{}
	e := wholeName(at.n)
	for e.Parent() != nil && wrapperKind(e.Parent().Kind()) {
		e = e.Parent()
	}
	if p := e.Parent(); p != nil {
		isCall := (p.Kind() == "call_expression" || p.Kind() == "new_expression") && sameNode(calleeOf(p), unwrapTS(e))
		if p.Kind() == "member_expression" {
			if prop := textNode(p.ChildByFieldName("property"), at.m.src); prop == "call" || prop == "apply" {
				isCall = p.Parent() != nil && p.Parent().Kind() == "call_expression"
			}
		}
		if isCall {
			c.targets, _ = x.valueTargets(at.m, wholeName(at.n))
		}
	}
	if x.callPlaces == nil {
		x.callPlaces = map[calledPlaceKey]*callPlace{}
	}
	x.callPlaces[key] = c
	return c.targets
}
