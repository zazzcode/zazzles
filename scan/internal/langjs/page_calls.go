package langjs

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A call that names exactly one page file of the project and hands request values to it is a
// possible render of that page (parse/page_calls.go has the rule; no package is named here):
//
//	reply.view('board', { port, advice })          a call of a package
//	page(ctx, 'lessons/list.mst', { instrument })  a function of the project that gets the name
//	view.set('q', q); view.show('list')            values set first on the object, also as a field:
//	ctx.state.q = q; ctx.render('list')            each is a record of its own (parse/page_values.go)
//	const t = load('list.html'); t.fill({ q })     the page named first
//	const show = make(file('list.pug')); show({ q })  the same, and the page is a function then
//	@Render('list') ... return { q }               a decorator has the name
//	res.render('list', { q })                      a render that the reader knows, for the values
//	                                               that no output which it read writes
//
// Except for the last one, the record has the limit operation_from_name and the contract
// PageCallContract: the model is asked whether the code renders the page.

type pageHanded = parse.PageValue[value]

// pageCall runs after every other path of the call had its turn. values are those of the
// arguments, and start is the number of records before the call.
func (f *flow) pageCall(n, fn, args *sitter.Node, values []value, start int) {
	if !f.readsPages(n) || args == nil || len(values) != int(args.NamedChildCount()) || f.languageCallee(fn) {
		return
	}
	texts := f.pageTexts(args)
	var handed []pageHanded
	var given [][]pageHanded
	var fromOutside []*sitter.Node
	for i, v := range values {
		a := args.NamedChild(uint(i))
		if len(v.deps) > 0 {
			fromOutside = append(fromOutside, a)
		}
		if _, ok := stringLiteral(a, f.module.src); !ok && !isFunction(a) && a.Kind() != "comment" {
			handed = append(handed, f.handedValue(a, v)...)
			given = append(given, f.settle(a, []pageHanded{{Value: v}}, true))
		}
	}
	object, on, since := f.pageObject(fn, false)
	p := pagePlace{at: n, callee: fn, on: on}
	if prop := fn.ChildByFieldName("property"); fn.Kind() == "member_expression" && prop != nil && prop.Utf8Text(f.module.src) == "render" && f.isResponse(fn.ChildByFieldName("object")) {
		p.known = true
		_, on, since = f.pageObject(fn, true)
		p.on = on
		if len(texts[0]) > 0 {
			page := f.knownPage(texts[0][0])
			f.recordPage(p, page, append(handed, f.set.pageSets.Before(on, since, n.StartByte(), page.Page.Span.File)...), start)
		}
		return
	}
	outside := slices.ContainsFunc(handed, func(h pageHanded) bool { return len(h.Value.deps) > 0 }) || len(fromOutside) > 0
	if !outside && !f.set.pageSets.Any(on, since, n.StartByte()) {
		return // most calls hand over no value from outside, and the files are not listed for them
	}
	var page parse.CalledPage
	ok := false
	if len(handed) != 1 || !handed[0].Alone {
		page, ok = f.calledPage(args, parse.ValueNames(handed), fromOutside...)
	}
	set := parse.SetBy(texts[0], handed, given, page.Page.Span.File)
	for _, h := range set {
		if len(h.Value.deps) > 0 {
			h.Given, h.Value = n, f.transfer(h.Value, "call_argument_dependency", n)
			f.set.pageSets.Add(on, h)
		}
	}
	if !f.reachesResponse(n, fn, args) {
		return
	}
	var shown *sitter.Node // the object of a page that this call is on
	if object != nil {
		if made := f.madeBy(object, parse.ValueNames(set)); made != nil {
			if of, found := f.calledPage(made.ChildByFieldName("arguments"), parse.ValueNames(set)); found && (!ok || of.Writes(texts[0])) {
				p.named, page, ok, handed = made, of, true, set
				shown = object
			}
		}
	} else if !ok {
		// show({ q }) after const show = compile('list.pug'). Each call of the function makes a page of its own.
		if made := f.madeFrom(f.set.pageMaps.Only(f.mapCode(), fn), parse.ValueNames(handed)); made != nil {
			page, ok = f.calledPage(made.ChildByFieldName("arguments"), parse.ValueNames(handed))
			p.named = made
		}
	}
	if ok {
		last := f.set.pageMaps.Last(f.mapCode(), shown, n)
		handed = append(handed, f.set.pageSets.Before(on, since, n.StartByte(), page.Page.Span.File)...)
		for i := range handed {
			handed[i].Unsettled = handed[i].Unsettled || !last
		}
		f.recordPage(p, page, handed, start)
	}
}

// pageField keeps a value that code writes to a field of an object, as ctx.state.q = q, for a later call that shows a
// page with this object. n is the assignment and v what it gives.
func (f *flow) pageField(n, left *sitter.Node, v value) {
	if left == nil || len(v.deps) == 0 {
		return
	}
	path, right := jsPath(left, f.module.src), n.ChildByFieldName("right")
	if len(path) < 2 {
		return
	}
	last := len(path) - 1
	given := [][]pageHanded{f.settle(right, []pageHanded{{Value: v}}, true)}
	for _, h := range parse.SetBy(path[last:], f.handedValue(right, v), given, "") {
		if len(h.Value.deps) > 0 {
			h.Given = n
			f.set.pageSets.Add(parse.PageObject{Scope: f.objectScope(n), Path: path[:last]}, h)
		}
	}
}

// reachesResponse reports a call whose result is used, or that gets something of the handler: its
// response, its context, this, or a callback. Any other call, such as log.info('list', { q }) or
// jobs.add('list', { q }), cannot give a page to the browser. What this.view is cannot be seen, so
// a call on it counts, and the question about the operation tells a page from a log.
func (f *flow) reachesResponse(n, fn, args *sitter.Node) bool {
	at := n.Parent()
	for at != nil && (at.Kind() == "await_expression" || at.Kind() == "parenthesized_expression") {
		at = at.Parent()
	}
	if at == nil || at.Kind() != "expression_statement" {
		return true
	}
	src := f.module.src
	given := f.handlerNames(functionAround(n))
	var gets func(callee, args *sitter.Node, depth int) bool
	gets = func(callee, args *sitter.Node, depth int) bool {
		for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
			if a := args.NamedChild(i); isFunction(a) || (a.Kind() == "identifier" || a.Kind() == "this") && given[a.Utf8Text(src)] {
				return true
			}
		}
		root := callee
		for step := 0; root != nil && step < maxValueDepth; step++ {
			switch root.Kind() {
			case "member_expression":
				root = root.ChildByFieldName("object")
			case "call_expression", "new_expression":
				if gets(nil, root.ChildByFieldName("arguments"), depth) {
					return true
				}
				root = calleeOf(root)
			case "await_expression", "parenthesized_expression":
				root = root.NamedChild(0)
			case "this":
				return true
			case "identifier":
				if given[root.Utf8Text(src)] {
					return true
				}
				made := f.given(root)
				if depth == 0 || len(made) != 1 {
					return len(made) > 1
				}
				return gets(made[0], nil, depth-1)
			default:
				return false
			}
		}
		return false
	}
	return gets(fn, args, 2)
}

// handlerNames are the names of what a function and the functions around it get: this, their
// parameters, and variables that are one of these or a part of it, as in const out = res or
// const { page } = res.
func (f *flow) handlerNames(fn *sitter.Node) map[string]bool {
	if fn == nil {
		return map[string]bool{"this": true}
	}
	key := fmt.Sprintf("%s:%d", f.module.file, fn.StartByte())
	if known := f.set.handlerNames[key]; known != nil {
		return known
	}
	names := maps.Clone(f.handlerNames(functionAround(fn)))
	add := func(pattern *sitter.Node) {
		walkNodes(pattern, func(p *sitter.Node) {
			if p.Kind() == "identifier" || p.Kind() == "shorthand_property_identifier_pattern" {
				names[p.Utf8Text(f.module.src)] = true
			}
		})
	}
	add(fn.ChildByFieldName("parameters"))
	add(fn.ChildByFieldName("parameter"))
	walkNodes(fn.ChildByFieldName("body"), func(n *sitter.Node) {
		if v := n.ChildByFieldName("value"); n.Kind() == "variable_declarator" && v != nil && (v.Kind() == "identifier" || v.Kind() == "this") && names[v.Utf8Text(f.module.src)] {
			add(n.ChildByFieldName("name"))
		}
	})
	if f.set.handlerNames == nil {
		f.set.handlerNames = map[string]map[string]bool{}
	}
	f.set.handlerNames[key] = names
	return names
}

// given are the values that the code around a variable assigns to it: those of the nearest function
// that has any, else those of the file. v = v.with('q', q) goes on with the same object.
func (f *flow) given(variable *sitter.Node) []*sitter.Node {
	src := f.module.src
	assigned := func(n *sitter.Node) (string, *sitter.Node) {
		target, v := n.ChildByFieldName("name"), n.ChildByFieldName("value")
		if n.Kind() == "assignment_expression" {
			target, v = n.ChildByFieldName("left"), n.ChildByFieldName("right")
		} else if n.Kind() != "variable_declarator" {
			return "", nil
		}
		if target == nil || v == nil || target.Kind() != "identifier" {
			return "", nil
		}
		root := v
		for root != nil && root.Kind() != "identifier" {
			switch root.Kind() {
			case "call_expression":
				root = root.ChildByFieldName("function")
			case "member_expression":
				root = root.ChildByFieldName("object")
			case "await_expression", "parenthesized_expression":
				root = root.NamedChild(0)
			default:
				root = nil
			}
		}
		name := target.Utf8Text(src)
		if root != nil && root.Utf8Text(src) == name {
			return "", nil
		}
		return name, v
	}
	for around := functionAround(variable); ; around = functionAround(around) {
		scope := around
		if scope == nil {
			scope = f.module.tree.RootNode()
		}
		if given := f.set.given.Given(f.module.file, scope, variable.Utf8Text(src), assigned); len(given) > 0 || around == nil {
			return given
		}
	}
}

// readsPages reports the flow of an entry, or of a function that is read to find out whether it
// holds a dangerous call. A function in a handler is no function of its own here: the entry reads
// it, and what a package gives it, such as the rows of a query, is no request value. Code for the
// browser renders no page of the project.
func (f *flow) readsPages(at *sitter.Node) bool {
	if f.set == nil || f.client != nil {
		return false
	}
	if f.entry.ID != "" || f.outside == nil {
		return f.entry.ID != ""
	}
	for fn := functionAround(at); fn != nil; fn = functionAround(fn) {
		if _, known := f.outside.entryOf(f.module, fn); known {
			return false
		}
	}
	return true
}

// pageReturn is the same for a handler that returns the values, when a decorator of it names the
// page.
func (f *flow) pageReturn(expr *sitter.Node, v value, start int) {
	if expr == nil || !f.readsPages(expr) || f.depth > 0 || len(v.deps) == 0 {
		return
	}
	method := functionAround(expr)
	if method == nil {
		return
	}
	for _, d := range decoratorsOf(method) {
		if call := d.NamedChild(0); call != nil && call.Kind() == "call_expression" {
			handed := f.handedValue(expr, v)
			if page, ok := f.calledPage(call.ChildByFieldName("arguments"), parse.ValueNames(handed)); ok {
				f.recordPage(pagePlace{at: expr, callee: call.ChildByFieldName("function"), named: d}, page, handed, start)
				return
			}
		}
	}
}

// pagePlace is the code that can render a page.
type pagePlace struct {
	at     *sitter.Node     // the code that hands the values over
	callee *sitter.Node     // what is called
	named  *sitter.Node     // the code that names the page, where that is other code
	known  bool             // a render that the reader knows
	on     parse.PageObject // the object that the call is on
}

// recordPage records the values that reach the page and that no other record has.
func (f *flow) recordPage(p pagePlace, page parse.CalledPage, handed []pageHanded, start int) {
	if page.Page.Text == "" || !slices.ContainsFunc(handed, func(h pageHanded) bool { return len(h.Value.deps) > 0 }) {
		return
	}
	s, names := f.set, parse.ValueNames(handed)
	extra, cut := s.pageEvidence(page.Search, page.Folder, page.Page, names)
	span := parse.Span(f.module.file, p.at)
	recorded, whole := parse.PageRecorded(f.uses[:start], f.uses[start:], span, extra, p.known)
	shownWhole := func(h pageHanded) bool {
		return s.pageMaps.Shown(f.mapCode(), h.Given, p.at, h.Object, p.on)
	}
	for _, r := range parse.PageRecords(handed, extra, pageDeps, withDeps, shownWhole) {
		if !whole || r.Earlier && p.known { // the output of a known render has no value that an earlier line gave
			f.recordValues(p, page, r, extra, cut, recorded)
		}
	}
}

// recordValues makes one record of the values.
func (f *flow) recordValues(p pagePlace, page parse.CalledPage, r parse.PageRecord[value], extra []analysis.Evidence, cut bool, recorded parse.ValueOrigins) {
	s, span := f.set, parse.Span(f.module.file, p.at)
	var all value
	for _, h := range r.Values {
		if h.Name != "" && !parse.PageUses(extra, h.Name) || h.Alone && !p.known {
			continue // the page never names it
		}
		v := h.Value
		v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d analysis.Dependency) bool {
			// Of a render that the reader knows, only a request value itself is recorded. The
			// result of a call that was not read, such as a query, is another value.
			return recorded.Has(d) || p.known && slices.ContainsFunc(d.Transfers, func(t analysis.Evidence) bool {
				return t.Kind == "call_argument_dependency" && (h.Given == nil || t.Span != parse.Span(f.module.file, h.Given))
			})
		})
		all = combine(all, v)
	}
	if !slices.ContainsFunc(all.deps, func(d analysis.Dependency) bool { return d.Source.Kind == "input_source" }) {
		return // what the database gives is no request value
	}
	if cut {
		all.gaps = append(slices.Clone(all.gaps), f.gap(analysis.PageSetupCut, "the page has more settings or helpers than a request shows", p.at))
	}
	extra = append(slices.Clone(extra), f.module.evidence("render_binding", p.at))
	extra = append(extra, parse.EarlierEvidence(&f.set.pageMaps, f.mapCode(), r, p.at, f.module.evidence)...)
	contentType := "text/html"
	if !p.known {
		contentType = "unknown" // only the answer establishes that the response is a page
		extra = append(extra, f.calleeImport(p.callee)...)
		if hm, helper := s.resolveBase(f.module, p.callee.Utf8Text(f.module.src)); hm != nil && helper != nil {
			extra = append(extra, hm.evidence("helper_definition", helper))
		}
		if p.named != nil {
			extra = append(extra, f.module.evidence(parse.PageCallKind, p.named))
		}
	}
	for _, n := range page.Way.Values {
		extra = append(extra, f.module.evidence(parse.PageCallKind, n))
	}
	for _, call := range page.Way.Calls {
		extra = append(extra, f.module.evidence(parse.PageNameCallKind, call))
		if hm, helper := s.resolveCall(f.module, call); hm != nil && helper != nil {
			shown := hm.evidence("helper_definition", helper)
			if !parse.InContext(f.context, shown) {
				extra = append(extra, shown)
			}
		}
	}
	before := len(f.uses)
	f.recordXSS(f.module.evidence(analysis.TemplateRender, p.at), all, "unknown", contentType, false, extra)
	if len(f.uses) == before {
		return
	}
	u := &f.uses[before]
	u.ID += ":page" // another record can have the same place
	if r.Earlier {
		u.ID += r.ID()
	}
	if r.Held {
		u.ID += ":held"
		u.Gaps = append(u.Gaps, analysis.PageValueGap(span))
	}
	if !p.known {
		u.APIModel = analysispacks.XSSContract(analysispacks.PageCallContract, "")
		u.Gaps = append(u.Gaps, analysis.OperationFromNameGap(p.callee.Utf8Text(f.module.src), span))
	}
}

// calleeImport is the import of what is called, or of what made the object that is called.
func (f *flow) calleeImport(n *sitter.Node) []analysis.Evidence {
	for step := 0; n != nil && step < maxValueDepth; step++ {
		for n != nil && n.Kind() != "identifier" {
			switch n.Kind() {
			case "call_expression", "new_expression":
				n = calleeOf(n)
			case "member_expression":
				n = n.ChildByFieldName("object")
			case "await_expression", "parenthesized_expression":
				n = n.NamedChild(0)
			default:
				return nil
			}
		}
		if n == nil {
			return nil
		}
		if line := f.module.importLine(n); len(line) > 0 {
			return line
		}
		given := f.given(n)
		if len(given) != 1 {
			return nil
		}
		n = given[0]
	}
	return nil
}

// pageTexts are the fixed texts of arguments that can name a page: first those of the call, then
// those of its options, as in show({ page: 'list', data }).
func (f *flow) pageTexts(args *sitter.Node) (out [2][]string) {
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if text := f.pageText(a); text != "" {
			out[0] = append(out[0], text)
		}
		for j := uint(0); a.Kind() == "object" && j < a.NamedChildCount(); j++ {
			if v := a.NamedChild(j).ChildByFieldName("value"); v != nil {
				if text, ok := stringLiteral(v, f.module.src); ok {
					out[1] = append(out[1], text)
				}
			}
		}
	}
	return out
}

// pageText is a fixed text, or the path that code puts together: path.join(root, 'web', 'list.ejs').
func (f *flow) pageText(a *sitter.Node) string {
	if text, ok := stringLiteral(a, f.module.src); ok {
		return text
	}
	if a.Kind() == "template_string" { // with a value in it, it is no name
		return strings.Trim(a.Utf8Text(f.module.src), "`")
	}
	var parts []string
	add := func(n *sitter.Node) {
		if text, ok := stringLiteral(n, f.module.src); ok {
			parts = append(parts, text)
		}
	}
	switch a.Kind() {
	case "binary_expression": // root + '/list.ejs'
		if jsDefault(a, f.module.src) == nil {
			add(a.ChildByFieldName("right"))
		}
	case "call_expression":
		if fn := a.ChildByFieldName("function"); fn != nil && f.languageCallee(fn) {
			for i, args := uint(0), a.ChildByFieldName("arguments"); args != nil && i < args.NamedChildCount(); i++ {
				add(args.NamedChild(i))
			}
		}
	}
	return parse.JoinedPage(parts)
}

// calledPage is the page that the arguments of a call name. values are the names of what the call hands over, and
// fromOutside the arguments with a value of the request, which name no page.
func (f *flow) calledPage(args *sitter.Node, values []string, fromOutside ...*sitter.Node) (parse.CalledPage, bool) {
	pages, texts := f.set.pageFinder(), f.pageTexts(args)
	names := parse.CallNames{Texts: texts[0], Followed: f.set.pageMaps.Follow(f.nameCode(), namedChildren(args), fromOutside), Options: texts[1]}
	if !pages.CanNamePage(names) {
		return parse.CalledPage{}, false // the package of the file is not read for it
	}
	return pages.Called(parse.PageSearch{From: f.module.file, Top: f.set.packageDir(f.module.file)}, names, values)
}

// showsPageIn reports a callback that names a page, as in db.find(id, (err, row) => pages.show(res, 'list', { q })).
// It can write the response through a function that the reader does not know.
func (f *flow) showsPageIn(callback *sitter.Node) bool {
	if f.set == nil || f.entry.ID == "" {
		return false
	}
	found := false
	walkCalls(callback, func(call *sitter.Node) {
		if fn := call.ChildByFieldName("function"); !found && fn != nil && fn.Kind() != "import" && fn.Utf8Text(f.module.src) != "require" {
			_, found = f.calledPage(call.ChildByFieldName("arguments"), nil)
		}
	})
	return found
}

// knownPage is the page of a render that the reader knows: the settings of its application count.
func (f *flow) knownPage(name string) parse.CalledPage {
	_, _, folder, config := f.renderSettings()
	in := parse.PageSearch{From: f.module.file, Top: f.set.packageDir(f.module.file), Root: f.pageRoot(name, folder, len(config) > 0)}
	page, at, _ := f.set.pageFinder().Page(in, name)
	return parse.CalledPage{Search: in, Page: page, Folder: at}
}

// pageObject is the object that a method is called on, what is known by its name (nothing for an object that a call
// gives), and where its variable got the object. Every method of a response gives the same response:
// res.status(200).render('list').
func (f *flow) pageObject(fn *sitter.Node, response bool) (object *sitter.Node, on parse.PageObject, since uint) {
	if fn.Kind() == "call_expression" {
		return fn, on, 0 // load('list')({ q })
	}
	if fn.Kind() != "member_expression" {
		return nil, on, 0
	}
	object = fn.ChildByFieldName("object")
	for response && calleeOf(object) != nil && calleeOf(object).Kind() == "member_expression" {
		object = calleeOf(object).ChildByFieldName("object")
	}
	on.Path = jsPath(object, f.module.src)
	on.Scope = f.objectScope(fn)
	if on.Path == nil {
		if object != nil {
			on = parse.UnreadObject(on.Scope, object.Utf8Text(f.module.src))
		}
		return object, on, 0
	}
	variable := object
	for c := parse.Children(variable); len(c) > 0; c = parse.Children(variable) {
		variable = c[0]
	}
	if variable.Kind() == "identifier" {
		since = parse.LastBefore(f.given(variable), fn.StartByte())
	}
	return object, on, since
}

// objectScope is one call of the function around a node.
func (f *flow) objectScope(n *sitter.Node) string {
	at := uint(0)
	if around := functionAround(n); around != nil {
		at = around.StartByte()
	}
	return fmt.Sprintf("%s\x00%s\x00%s:%d", f.entry.ID, f.invocation.ID, f.module.file, at)
}

// madeBy is the call that made an object: the object itself, or what its only declaration gives it. In load('list').with('q', q) that is load('list').
func (f *flow) madeBy(object *sitter.Node, values []string) *sitter.Node {
	if object.Kind() == "identifier" {
		given := f.given(object)
		if len(given) != 1 {
			return nil
		}
		object = given[0]
	}
	return f.madeFrom(object, values)
}

// madeFrom is the call in a value that names a page, or else the first one. values are the names of what the page gets.
func (f *flow) madeFrom(object *sitter.Node, values []string) *sitter.Node {
	for object = jsInner(object); object != nil; object = jsInner(object) {
		switch object.Kind() {
		case "call_expression":
			fn := object.ChildByFieldName("function")
			if fn != nil && (fn.Kind() == "import" || fn.Utf8Text(f.module.src) == "require") {
				return nil // require('./user') is the module user.js, and no use of the page user.html
			}
			if _, ok := f.calledPage(object.ChildByFieldName("arguments"), values); ok || fn == nil || fn.Kind() != "member_expression" {
				return object
			}
			object = fn.ChildByFieldName("object") // load('list').with('a', a).with('b', b)
		default:
			return nil
		}
	}
	return nil
}

// handedValue gives each field of an object under its key, and what has no known key without a
// name. A parameter of the handler that is handed over as it is, such as the request, is no
// value of the page.
func (f *flow) handedValue(a *sitter.Node, v value) []pageHanded {
	return f.settle(a, f.valuesOf(a, v), false)
}

// settle asks what the code around the call says about the values: see parse/page_maps.go. one says that the
// argument is one value under one name, and no map of them.
func (f *flow) settle(a *sitter.Node, handed []pageHanded, one bool) []pageHanded {
	if f.set == nil || !slices.ContainsFunc(handed, func(h pageHanded) bool { return len(h.Value.deps) > 0 }) {
		return handed
	}
	return parse.Settle(&f.set.pageMaps, f.mapCode(), a, handed, one, func(v value) bool { return slices.ContainsFunc(v.deps, wholePart) })
}

func pageDeps(v value) []analysis.Dependency { return v.deps }

func withDeps(v value, keep func(analysis.Dependency) bool) value {
	v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d analysis.Dependency) bool { return !keep(d) })
	return v
}

func (f *flow) valuesOf(a *sitter.Node, v value) []pageHanded {
	if v.fields == nil {
		if text := a.Utf8Text(f.module.src); a.Kind() == "identifier" && !slices.ContainsFunc(v.deps, func(d analysis.Dependency) bool { return d.Source.Text != text || wholePart(d) }) {
			return nil
		}
		return []pageHanded{{Value: v, Alone: !slices.ContainsFunc(v.deps, wholePart)}}
	}
	var out []pageHanded
	named := parse.ValueOrigins{}
	for _, key := range slices.Sorted(maps.Keys(v.fields)) {
		field := v.fields[key]
		for _, d := range field.deps {
			named.Add(d)
		}
		name := strings.Trim(key, "\"'`")
		if strings.HasPrefix(name, "[") {
			name = "" // a computed key
		}
		out = append(out, pageHanded{Name: name, Value: field})
	}
	rest := v
	rest.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d analysis.Dependency) bool { return named.Has(d) })
	if len(rest.deps) > 0 {
		out = append(out, pageHanded{Value: rest})
	}
	return out
}

// wholePart reports a value that is a whole part of the request, such as req.query: its fields can
// have the names that the page uses.
func wholePart(d analysis.Dependency) bool {
	read := d.Source.Text
	for _, t := range d.Transfers {
		if t.Kind == "property_read" || t.Kind == "field_projection" {
			read = t.Text
		}
	}
	return requestContainers[read[strings.LastIndexByte(read, '.')+1:]]
}

// nodeStandard are the modules of Node itself, from require('module').builtinModules. What
// their functions do is fixed, and none of them renders a page from a name.
var nodeStandard = func() map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields("assert async_hooks buffer child_process cluster console constants crypto dgram diagnostics_channel dns domain events fs http http2 https inspector module net os path perf_hooks process punycode querystring readline repl stream string_decoder sys timers tls trace_events tty url util v8 vm wasi worker_threads zlib") {
		out[name] = true
	}
	return out
}()

// languageGlobals are the objects of the language and of Node that need no import.
var languageGlobals = func() map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields("JSON Object Array String Number Math Promise console process Buffer URL URLSearchParams Date RegExp Map Set WeakMap Reflect Symbol Error Intl BigInt encodeURIComponent encodeURI escape require fetch setTimeout parseInt parseFloat Boolean structuredClone") {
		out[name] = true
	}
	return out
}()

// languageCallee reports a function of the language or of a module of Node itself, or a method of an
// object that one of them made: bus.emit(...) after const bus = new EventEmitter().
func (f *flow) languageCallee(fn *sitter.Node) bool { return f.ofLanguage(fn, maxValueDepth) }

func (f *flow) ofLanguage(fn *sitter.Node, depth int) bool {
	if fn == nil || depth == 0 {
		return false
	}
	root := fn
	for root.Kind() == "member_expression" && root.ChildByFieldName("object") != nil {
		root = root.ChildByFieldName("object")
	}
	standard := func(module string) bool {
		return nodeStandard[strings.Split(strings.TrimPrefix(module, "node:"), "/")[0]]
	}
	if root.Kind() == "call_expression" { // require('path').join(...)
		module, _ := stringLiteral(firstArg(root.ChildByFieldName("arguments")), f.module.src)
		if root.ChildByFieldName("function").Utf8Text(f.module.src) == "require" {
			return standard(module)
		}
		return f.ofLanguage(root.ChildByFieldName("function"), depth-1)
	}
	if root.Kind() != "identifier" {
		return false
	}
	name := root.Utf8Text(f.module.src)
	if imp, ok := f.module.imports[name]; ok {
		return standard(imp.module)
	}
	if languageGlobals[name] && !shadowed(fn, name, f.module.src) {
		return true
	}
	if made := f.given(root); len(made) == 1 && (made[0].Kind() == "call_expression" || made[0].Kind() == "new_expression") {
		callee := calleeOf(made[0])
		if callee != nil && callee.Utf8Text(f.module.src) == "require" {
			module, _ := stringLiteral(firstArg(made[0].ChildByFieldName("arguments")), f.module.src)
			return standard(module)
		}
		return f.ofLanguage(callee, depth-1)
	}
	return false
}
