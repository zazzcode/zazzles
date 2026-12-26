package langjs

import (
	"path/filepath"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The JavaScript and TypeScript collection of value uses walks sites, not definitions.
// The root search (named) keeps the names of project definitions, classes, marked methods
// and functions written in place. Only places with such a name are resolved. A name
// stands as a value everywhere but at its own definition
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
// definition (calledInProject).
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
			Name: set.definitionLabel, Digest: set.fileDigest, Readers: set.passReaderFacts, Importers: set.importersOf(selected)})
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
	// One reading for each node in a scan: a member expression was resolved by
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
