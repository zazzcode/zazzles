package langpy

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
//	show('estimate', model=model)                 the call gets the name and the values
//	page.put('q', q); page.show('list.pt')        values set first on the object
//	page.data.q = q; page.show('list.pt')         the same with a field
//	t = pages.load('list.mako'); t.fill(q=q)      the page named first
//	show = make(file('list.pt')); show(q=q)       the same, and the page is a function then
//	@shown(renderer='templates/slot.pt') ... return {'remarks': remarks}
//	                                              a decorator has the name
//	render(request, 'desk/a.html', {'text': text})  a render that the reader knows, for the
//	                                              values that no output it read writes
//
// Except for the last one, the record has the limit operation_from_name and the contract
// PageCallContract: the model is asked whether the code renders the page.

type pageHanded = parse.PageValue[pythonValue]

// inHandler reports code of a function that is read by itself and stands in the handler of a known
// entry. The entry reads that code too, and what a package gives such a function, as the rows of a
// query, is no request value.
func (f *pythonFlow) inHandler(n *sitter.Node) bool {
	if f.route.function == nil {
		return false
	}
	for fn := pyFunctionAround(n); fn != nil; fn = pyFunctionAround(fn) {
		if outer := pyFunctionAround(fn); outer != nil && f.set.handlers[pythonDefinition{f.module, outer}.key()] {
			return true
		}
	}
	return false
}

// pageCall runs after every other path of the call had its turn. The nodes and values are those
// of the arguments, and start is the number of records before the call.
func (f *pythonFlow) pageCall(n, fn *sitter.Node, nodes []*sitter.Node, values []pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue, start int) {
	if f.report == nil || fn == nil || f.inHandler(n) {
		return
	}
	if f.ofLanguage(fn, maxPageMakers) {
		return // a function of Python itself renders no page from a name
	}
	args := n.ChildByFieldName("arguments")
	texts := f.pageTexts(args)
	var handed []pageHanded
	var given [][]pageHanded
	var fromRequest []*sitter.Node
	for i, a := range slices.Concat(nodes, kwNodes) {
		if a != nil && fromOutside(slices.Concat(values, kwValues)[i]) {
			fromRequest = append(fromRequest, a)
		}
	}
	for i, a := range nodes {
		if _, ok := pyLiteral(f.module, a); !ok && a.Kind() != "keyword_argument" && a.Kind() != "comment" {
			handed = append(handed, f.handedValue("", a, values[i])...)
			given = append(given, f.settle(a, []pageHanded{{Value: values[i]}}, true))
		}
	}
	for i, a := range kwNodes {
		if _, ok := pyLiteral(f.module, a); !ok && a != nil && a.Parent() != nil {
			handed = append(handed, f.handedValue(pyText(f.module, a.Parent().ChildByFieldName("name")), a, kwValues[i])...)
			given = append(given, f.settle(a, []pageHanded{{Value: kwValues[i]}}, true))
		}
	}
	object, on, since := f.pageObject(fn)
	p := pagePlace{at: n, on: on}
	outside := slices.ContainsFunc(handed, func(h pageHanded) bool { return fromOutside(h.Value) }) || len(fromRequest) > 0
	if !outside && !f.set.pageSets.Any(on, since, n.StartByte()) {
		return // most calls hand over no value from outside, and the files are not listed for them
	}
	var page parse.CalledPage
	ok := false
	if len(handed) != 1 || !handed[0].Alone {
		page, ok = f.calledPage(args, parse.ValueNames(handed), fromRequest...)
	}
	set := parse.SetBy(texts[0], handed, given, page.Page.Span.File)
	for _, h := range set {
		if len(h.Value.deps) > 0 {
			h.Given, h.Value = n, pyTransfer(h.Value, f.module.evidence("call_argument_dependency", n))
			f.set.pageSets.Add(on, h)
		}
	}
	if !f.reachesResponse(n, fn, nodes, kwNodes) {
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
		// show(q=q) after show = compile('list.pt'). Each call of the function makes a page of its own.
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

// maxPageMakers bounds the steps from an object to the call that made it.
const maxPageMakers = 8

// ofLanguage reports a function of Python itself or of its standard library, or a method of an
// object that one of them made: log.info(...) after log = logging.getLogger('list').
func (f *pythonFlow) ofLanguage(fn *sitter.Node, depth int) bool {
	name := pyText(f.module, fn)
	if standardName(f.qualified(name)) || !strings.Contains(name, ".") && pyBuiltinNames[name] {
		return true
	}
	for step := 0; fn != nil && step < maxPageMakers; step++ {
		switch fn.Kind() {
		case "attribute":
			fn = fn.ChildByFieldName("object")
		case "call":
			return depth > 0 && f.ofLanguage(fn.ChildByFieldName("function"), depth-1)
		case "identifier":
			if _, imported := f.module.imports[pyText(f.module, fn)]; imported || depth == 0 {
				return false
			}
			made := f.given(fn)
			return len(made) == 1 && made[0].Kind() == "call" && f.ofLanguage(made[0].ChildByFieldName("function"), depth-1)
		default:
			return false
		}
	}
	return false
}

// reachesResponse reports a call whose result is used, or that gets something of the handler: its
// request, its response, or self. Any other call, such as log.info('list', q=q) or
// queue.send('list', q=q), cannot give a page to the browser. What self.view is cannot be seen, so a
// call on it counts, and the question about the operation tells a page from a log.
func (f *pythonFlow) reachesResponse(n, fn *sitter.Node, nodes, kwNodes []*sitter.Node) bool {
	at := n.Parent()
	for at != nil && (at.Kind() == "await" || at.Kind() == "parenthesized_expression") {
		at = at.Parent()
	}
	if at == nil || at.Kind() != "expression_statement" {
		return true
	}
	given := f.handlerNames(pyFunctionAround(n))
	gives := func(args []*sitter.Node) bool {
		return slices.ContainsFunc(args, func(a *sitter.Node) bool {
			return a != nil && (a.Kind() == "lambda" || a.Kind() == "identifier" && given[pyText(f.module, a)])
		})
	}
	if gives(nodes) || gives(kwNodes) {
		return true
	}
	made := false
	for root, step := fn, 0; root != nil && step < maxPageMakers; step++ {
		switch root.Kind() {
		case "attribute":
			root = root.ChildByFieldName("object")
		case "call":
			var args []*sitter.Node
			for i, list := uint(0), root.ChildByFieldName("arguments"); list != nil && i < list.NamedChildCount(); i++ {
				a := list.NamedChild(i)
				if a.Kind() == "keyword_argument" {
					a = a.ChildByFieldName("value")
				}
				args = append(args, a)
			}
			if gives(args) {
				return true
			}
			root = root.ChildByFieldName("function")
		case "await", "parenthesized_expression":
			root = root.NamedChild(0)
		case "identifier":
			if given[pyText(f.module, root)] {
				return true
			}
			from := f.given(root)
			if made || len(from) != 1 {
				return len(from) > 1
			}
			root, made = from[0], true
		default:
			return false
		}
	}
	return false
}

// handlerNames are the names of what a function and the functions around it get: their parameters,
// and variables that are one of these, as in out = response.
func (f *pythonFlow) handlerNames(fn *sitter.Node) map[string]bool {
	if fn == nil {
		return map[string]bool{}
	}
	key := fmt.Sprintf("%s:%d", f.module.file, fn.StartByte())
	if known := f.set.handlerNames[key]; known != nil {
		return known
	}
	names := maps.Clone(f.handlerNames(pyFunctionAround(fn)))
	pyWalk(fn.ChildByFieldName("parameters"), func(p *sitter.Node) {
		if p.Kind() == "identifier" {
			names[pyText(f.module, p)] = true
		}
	})
	pyWalk(fn.ChildByFieldName("body"), func(n *sitter.Node) {
		if n.Kind() != "assignment" {
			return
		}
		left, v := n.ChildByFieldName("left"), n.ChildByFieldName("right")
		if left != nil && v != nil && left.Kind() == "identifier" && v.Kind() == "identifier" && names[pyText(f.module, v)] {
			names[pyText(f.module, left)] = true
		}
	})
	if f.set.handlerNames == nil {
		f.set.handlerNames = map[string]map[string]bool{}
	}
	f.set.handlerNames[key] = names
	return names
}

// given are the values that the code around a variable assigns to it: those of the nearest function
// that has any, else those of the file. page = page.put('q', q) goes on with the same object.
func (f *pythonFlow) given(variable *sitter.Node) []*sitter.Node {
	m := f.module
	assigned := func(n *sitter.Node) (string, *sitter.Node) {
		if n.Kind() != "assignment" {
			return "", nil
		}
		left, v := n.ChildByFieldName("left"), n.ChildByFieldName("right")
		if left == nil || v == nil || left.Kind() != "identifier" {
			return "", nil
		}
		root := v
		for root != nil && root.Kind() != "identifier" {
			switch root.Kind() {
			case "call":
				root = root.ChildByFieldName("function")
			case "attribute":
				root = root.ChildByFieldName("object")
			case "await", "parenthesized_expression":
				root = root.NamedChild(0)
			default:
				root = nil
			}
		}
		if root != nil && pyText(m, root) == pyText(m, left) {
			return "", nil
		}
		return pyText(m, left), v
	}
	for around := pyFunctionAround(variable); ; around = pyFunctionAround(around) {
		scope := around
		if scope == nil {
			scope = m.tree.RootNode()
		}
		if given := f.set.given.Given(m.file, scope, pyText(m, variable), assigned); len(given) > 0 || around == nil {
			return given
		}
	}
}

// pageReturn is the same for a handler that returns the values, when a decorator of it names the
// page.
func (f *pythonFlow) pageReturn(expr *sitter.Node, v pythonValue, start int) {
	if f.report == nil || f.depth > 0 || len(v.deps) == 0 {
		return
	}
	fn := pyFunctionAround(expr)
	if fn == nil || fn.Parent() == nil || fn.Parent().Kind() != "decorated_definition" {
		return
	}
	for i := uint(0); i < fn.Parent().NamedChildCount(); i++ {
		d := fn.Parent().NamedChild(i)
		if d.Kind() != "decorator" || d.NamedChildCount() == 0 || d.NamedChild(0).Kind() != "call" {
			continue
		}
		handed := f.handedValue("", expr, v)
		if page, ok := f.calledPage(d.NamedChild(0).ChildByFieldName("arguments"), parse.ValueNames(handed)); ok {
			f.recordPage(pagePlace{at: expr, named: d}, page, handed, start)
			return
		}
	}
}

// pageRest records the values that a render which the reader knows hands to a page, and that no
// output which it read has: an included part can write them. The values that earlier lines gave its object are
// recorded too. names are the texts that can name the page. It reports a record of a value that the call hands over.
func (f *pythonFlow) pageRest(n *sitter.Node, names []string, handed []pageHanded, start int) bool {
	if f.report == nil {
		return false
	}
	_, on, since := f.pageObject(n.ChildByFieldName("function"))
	made := len(f.report.Uses)
	in := parse.PageSearch{From: f.module.file, Top: f.set.pageFinder().Application(f.module.file)}
	for _, name := range names {
		if page, folder, ok := f.set.pages.Page(in, name); ok {
			handed = append(handed, f.set.pageSets.Before(on, since, n.StartByte(), page.Span.File)...)
			f.recordPage(pagePlace{at: n, known: true, on: on}, parse.CalledPage{Search: in, Page: page, Folder: folder}, handed, start)
			return slices.ContainsFunc(f.report.Uses[made:], func(u analysis.CandidateUse) bool {
				_, _, earlier := analysis.EarlierValue(u)
				return !earlier && !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageValueUnresolved }) // only a value of an earlier line is held here
			})
		}
	}
	return false
}

// pagePlace is the code that can render a page.
type pagePlace struct {
	at    *sitter.Node     // the code that hands the values over
	named *sitter.Node     // the code that names the page, where that is other code
	known bool             // a render that the reader knows
	on    parse.PageObject // the object that the call is on
}

// recordPage records the values that reach the page and that no other record has.
func (f *pythonFlow) recordPage(p pagePlace, page parse.CalledPage, handed []pageHanded, start int) {
	if !slices.ContainsFunc(handed, func(h pageHanded) bool { return fromOutside(h.Value) }) {
		return
	}
	extra := f.set.pages.Source(page.Search, page.Folder, page.Page, parse.ValueNames(handed))
	for _, n := range page.Way.Values {
		extra = append(extra, f.module.evidence(parse.PageCallKind, n))
	}
	for _, call := range page.Way.Calls {
		extra = append(append(extra, f.module.evidence(parse.PageNameCallKind, call)), f.projectFunction(call)...)
	}
	span := parse.Span(f.module.file, p.at)
	recorded, whole := parse.PageRecorded(f.report.Uses[:start], f.report.Uses[start:], span, extra, p.known)
	asked := func(h pageHanded) bool {
		return f.set.pageMaps.Asked(f.mapCode(), h.Given, p.at, h.Object, p.on)
	}
	for _, r := range parse.PageRecords(handed, extra, pyPageDeps, pyWithDeps, asked) {
		if !whole {
			f.recordValues(p, r, extra, recorded)
		}
	}
}

// recordValues makes one record of the values.
func (f *pythonFlow) recordValues(p pagePlace, r parse.PageRecord[pythonValue], extra []analysis.Evidence, recorded parse.ValueOrigins) {
	p.known = p.known && !r.Earlier // whoever shows the page, the question about such a value is the same
	span := parse.Span(f.module.file, p.at)
	var all pythonValue
	for _, h := range r.Values {
		if h.Name != "" && !parse.PageUses(extra, h.Name) || h.Alone && !p.known {
			continue // the page never names it
		}
		v := h.Value
		read := p.known && !v.guessed // the function of a guessed value was read, and another one can apply
		v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d pythonDep) bool {
			return h.Skipped(d.dep, recorded, read)
		})
		all = pyCombine(all, v)
	}
	if !fromOutside(all) {
		return
	}
	extra = append(slices.Clone(extra), f.module.evidence("render_binding", p.at))
	extra = append(extra, parse.EarlierEvidence(&f.set.pageMaps, f.mapCode(), r, p.at, f.module.evidence)...)
	callee := ""
	if p.named != nil {
		extra = append(extra, f.module.evidence(parse.PageCallKind, p.named))
		callee = pyText(f.module, p.named)
		call := p.named
		if call.Kind() == "decorator" {
			call = call.NamedChild(0)
		}
		extra = append(extra, f.calleeEvidence(call)...)
	} else {
		callee = pyText(f.module, p.at.ChildByFieldName("function"))
		extra = append(extra, f.calleeEvidence(p.at)...)
	}
	before := len(f.report.Uses)
	f.recordXSS(f.module.evidence(analysis.TemplateRender, p.at), pyProtect(all, "unknown"), "unknown", extra)
	if len(f.report.Uses) == before {
		return
	}
	u := &f.report.Uses[before]
	u.ID += ":page" // another record can have the same place: the text that the handler returns
	if r.Earlier {
		u.ID += r.ID()
	}
	if r.Held {
		u.ID += ":held"
		u.Gaps = append(u.Gaps, analysis.PageValueGap(span))
	}
	if !p.known {
		u.XSS.ContentType = "unknown" // only the answer establishes that the response is a page
		u.APIModel = analysispacks.XSSContract(analysispacks.PageCallContract, "")
		u.Gaps = append(u.Gaps, analysis.OperationFromNameGap(callee, span))
	}
}

// calleeEvidence shows what a call calls: the function of the project, or the import.
func (f *pythonFlow) calleeEvidence(call *sitter.Node) []analysis.Evidence {
	if out := f.projectFunction(call); len(out) > 0 {
		return out
	}
	for step := 0; call != nil && step < maxPageMakers; step++ {
		if line := f.module.importOf(call); len(line) > 0 {
			return line
		}
		for call != nil && call.Kind() != "identifier" { // the import of what made the object
			switch call.Kind() {
			case "call":
				call = call.ChildByFieldName("function")
			case "attribute":
				call = call.ChildByFieldName("object")
			case "await", "parenthesized_expression":
				call = call.NamedChild(0)
			default:
				return nil
			}
		}
		if call == nil {
			return nil
		}
		given := f.given(call)
		if len(given) != 1 {
			return nil
		}
		call = given[0]
	}
	return nil
}

// projectFunction shows the function of the project that a call calls.
func (f *pythonFlow) projectFunction(call *sitter.Node) []analysis.Evidence {
	if fn := call.ChildByFieldName("function"); fn != nil {
		if m, key := f.set.resolve(f.module, pyText(f.module, fn), 0); m != nil && m.funcs[key] != nil {
			return []analysis.Evidence{m.evidence("helper_definition", m.funcs[key])}
		}
	}
	return nil
}

// pageTexts are the fixed texts of arguments that can name a page: first those of the call, then
// those of its options, as in show({'page': 'list', 'data': data}).
func (f *pythonFlow) pageTexts(args *sitter.Node) [2][]string { return pageTextsOf(f.module, args) }

func pageTextsOf(m *pythonModule, args *sitter.Node) (out [2][]string) {
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if a.Kind() == "keyword_argument" {
			a = a.ChildByFieldName("value")
		}
		if a == nil {
			continue
		}
		if text := pyPageText(m, a); text != "" {
			out[0] = append(out[0], text)
		}
		for j := uint(0); a.Kind() == "dictionary" && j < a.NamedChildCount(); j++ {
			if v := a.NamedChild(j).ChildByFieldName("value"); v != nil {
				if text, ok := pyLiteral(m, v); ok {
					out[1] = append(out[1], text)
				}
			}
		}
	}
	return out
}

// pyPageText is a fixed text, or the path that code puts together:
// os.path.join(BASE, 'web', 'list.pt'), BASE / 'web/list.pt'.
func pyPageText(m *pythonModule, a *sitter.Node) string {
	if text, ok := pyLiteral(m, a); ok {
		return text
	}
	var parts []string
	add := func(n *sitter.Node) {
		if text, ok := pyLiteral(m, n); ok {
			parts = append(parts, text)
		}
	}
	switch a.Kind() {
	case "binary_operator": // ROOT / 'list.html'
		add(a.ChildByFieldName("right"))
	case "call":
		if name := pyText(m, a.ChildByFieldName("function")); name == "join" || strings.HasSuffix(name, ".join") {
			for i, args := uint(0), a.ChildByFieldName("arguments"); args != nil && i < args.NamedChildCount(); i++ {
				add(args.NamedChild(i))
			}
		}
	}
	return parse.JoinedPage(parts)
}

// calledPage is the page that the arguments of a call name. values are the names of what the call hands over, and
// fromRequest the arguments with a value of the request, which name no page.
func (f *pythonFlow) calledPage(args *sitter.Node, values []string, fromRequest ...*sitter.Node) (parse.CalledPage, bool) {
	in := parse.PageSearch{From: f.module.file, Top: f.set.pageFinder().Application(f.module.file)}
	texts := f.pageTexts(args)
	return f.set.pages.Called(in, parse.CallNames{Texts: texts[0], Followed: f.set.pageMaps.Follow(f.nameCode(), pyValues(args), fromRequest), Options: texts[1]}, values)
}

// namesPage reports arguments with a text that names a page of the project.
func (s *pythonSet) namesPage(m *pythonModule, args *sitter.Node) bool {
	in := parse.PageSearch{From: m.file, Top: s.pageFinder().Application(m.file)}
	texts := pageTextsOf(m, args)
	if s.pages.NamesPage(in, texts[0]) || s.pages.NamesPage(in, texts[1]) {
		return true
	}
	return slices.ContainsFunc(s.pageMaps.Follow((&pythonFlow{set: s, module: m}).nameCode(), pyValues(args), nil), func(n parse.PageName) bool {
		return s.pages.NamesPage(in, []string{n.Text})
	})
}

// pageObject is the object that a method is called on, what is known by its name (nothing for an object that a call
// gives), and where its variable got the object.
func (f *pythonFlow) pageObject(fn *sitter.Node) (object *sitter.Node, on parse.PageObject, since uint) {
	if fn.Kind() == "call" {
		return fn, on, 0 // load('list')(q=q)
	}
	object = pyField(fn, "object")
	if fn.Kind() != "attribute" || object == nil {
		return object, on, 0
	}
	if on = f.objectOf(object); on.Path == nil {
		return object, parse.UnreadObject(on.Scope, pyText(f.module, object)), 0
	}
	return object, on, parse.LastBefore(f.given(object), fn.StartByte())
}

// objectOf is a variable with its fields, in one call of the function around it.
func (f *pythonFlow) objectOf(n *sitter.Node) parse.PageObject {
	if n == nil {
		return parse.PageObject{}
	}
	at := uint(0)
	if around := pyFunctionAround(n); around != nil {
		at = around.StartByte()
	}
	// The first walk gets no value that the second one gave an object.
	return parse.PageObject{Scope: fmt.Sprintf("%s\x00%t\x00%s:%d", f.invocation.ID, f.route.second, f.module.file, at), Path: pyPath(f.module, n)}
}

// pageField keeps a value that code writes to a field of an object or to a key of a dictionary, as page.data.q = q and
// data['q'] = q, for a later call that shows a page with this object or gets the dictionary. n is the assignment and
// v what it gives.
func (f *pythonFlow) pageField(n, left *sitter.Node, v pythonValue) {
	if f.report == nil || left == nil || left.Kind() == "identifier" || !fromOutside(v) {
		return
	}
	on, right := f.objectOf(left), n.ChildByFieldName("right")
	last := len(on.Path) - 1
	if last < 1 {
		return
	}
	name := on.Path[last:]
	on.Path = on.Path[:last]
	given := [][]pageHanded{f.settle(right, []pageHanded{{Value: v}}, true)}
	for _, h := range parse.SetBy(name, f.handedValue("", right, v), given, "") {
		if fromOutside(h.Value) {
			h.Given, h.Element = n, left.Kind() == "subscript" && h.Name == name[0]
			f.set.pageSets.Add(on, h)
		}
	}
}

// madeBy is the call that made an object: the object itself, or what its only assignment gives it. In load('list').put('q', q) that is load('list').
func (f *pythonFlow) madeBy(object *sitter.Node, values []string) *sitter.Node {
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
func (f *pythonFlow) madeFrom(object *sitter.Node, values []string) *sitter.Node {
	for object != nil {
		switch object.Kind() {
		case "await", "parenthesized_expression":
			object = object.NamedChild(0)
		case "call":
			fn := object.ChildByFieldName("function")
			if _, ok := f.calledPage(object.ChildByFieldName("arguments"), values); ok || fn == nil || fn.Kind() != "attribute" {
				return object
			}
			object = fn.ChildByFieldName("object") // load('list').put('a', a).put('b', b)
		default:
			return nil
		}
	}
	return nil
}

func pyFunctionAround(n *sitter.Node) *sitter.Node {
	for n = n.Parent(); n != nil && n.Kind() != "function_definition" && n.Kind() != "lambda"; {
		n = n.Parent()
	}
	return n
}

// handedValue gives each field of a dictionary under its key, and what has no known key without a
// name. A dictionary under a keyword gives its fields too: context={'q': q}. A parameter of the
// handler that is handed over as it is, such as request=request, is no value of the page.
func (f *pythonFlow) handedValue(name string, a *sitter.Node, v pythonValue) []pageHanded {
	var parts, whole []pageHanded
	for _, h := range f.valuesOf(name, a, v) {
		if h.Name == name && name != "" {
			whole = append(whole, pageHanded{Value: h.Value, Alone: h.Alone})
		} else {
			parts = append(parts, h)
		}
	}
	whole = f.settle(a, whole, true)
	for i := range whole {
		whole[i].Name = name
	}
	return append(f.settle(a, parts, false), whole...)
}

// settle asks what the code around the call says about the values: see parse/page_maps.go. one says that the
// argument is one value under one name, and no dictionary of them.
func (f *pythonFlow) settle(a *sitter.Node, handed []pageHanded, one bool) []pageHanded {
	if !slices.ContainsFunc(handed, func(h pageHanded) bool { return len(h.Value.deps) > 0 }) {
		return handed
	}
	return parse.Settle(&f.set.pageMaps, f.mapCode(), a, handed, one, func(v pythonValue) bool { return slices.ContainsFunc(v.deps, pyWholeInput) })
}

func pyPageDeps(v pythonValue) (out []analysis.Dependency) {
	for _, d := range v.deps {
		out = append(out, d.dep)
	}
	return out
}

func pyWithDeps(v pythonValue, keep func(analysis.Dependency) bool) pythonValue {
	v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d pythonDep) bool { return !keep(d.dep) })
	return v
}

func (f *pythonFlow) valuesOf(name string, a *sitter.Node, v pythonValue) []pageHanded {
	var out []pageHanded
	if d := pyInner(a); d.Kind() == "identifier" {
		out = f.set.pageSets.Elements(f.objectOf(d), parse.LastBefore(f.given(d), d.StartByte()), d.StartByte()) // data['q'] = q
		if len(out) > 0 && len(v.fields) == 0 && len(v.deps) == 0 {
			return out
		}
	}
	if v.fields == nil {
		if text := pyText(f.module, a); name == "" && a.Kind() == "identifier" && !slices.ContainsFunc(v.deps, func(d pythonDep) bool { return d.dep.Source.Text != text || pyWholeInput(d) }) {
			return nil
		}
		if fields := f.dictFields(a, v); len(fields) > 0 {
			return fields
		}
		return []pageHanded{{Name: name, Value: v, Alone: name == "" && !slices.ContainsFunc(v.deps, pyWholeInput)}}
	}
	named := parse.ValueOrigins{}
	for _, key := range slices.Sorted(maps.Keys(v.fields)) {
		for _, d := range v.fields[key].deps {
			named.Add(d.dep)
		}
		out = append(out, pageHanded{Name: key, Value: v.fields[key]})
	}
	if name != "" && len(v.deps) > 0 {
		// cart={'note': note} is the name of the page as well as note.
		return append(out, pageHanded{Name: name, Value: v})
	}
	rest := v
	rest.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d pythonDep) bool { return named.Has(d.dep) })
	if len(rest.deps) > 0 {
		out = append(out, pageHanded{Value: rest})
	}
	return out
}

// dictFields gives the values of dict(q=q) under their names: each has a step inside its argument.
func (f *pythonFlow) dictFields(a *sitter.Node, v pythonValue) (out []pageHanded) {
	if a.Kind() != "call" || pyText(f.module, a.ChildByFieldName("function")) != "dict" {
		return nil
	}
	for i, args := uint(0), a.ChildByFieldName("arguments"); args != nil && i < args.NamedChildCount(); i++ {
		arg := args.NamedChild(i)
		if arg.Kind() != "keyword_argument" {
			return nil // dict(row, q=q) has names that are not known
		}
		in := func(e analysis.Evidence) bool {
			return e.Span.File == f.module.file && uint(e.Span.StartByte) >= arg.StartByte() && uint(e.Span.EndByte) <= arg.EndByte()
		}
		field := v
		field.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d pythonDep) bool { return !in(d.dep.Source) && !slices.ContainsFunc(d.dep.Transfers, in) })
		if len(field.deps) > 0 {
			out = append(out, pageHanded{Name: pyText(f.module, arg.ChildByFieldName("name")), Value: field})
		}
	}
	return out
}

// pyWholeInput reports a value that is a whole part of the request, such as request.args: its
// fields can have the names that the page uses.
func pyWholeInput(d pythonDep) bool {
	return pyWholePart(d) != "" || d.key == "" && pythonInputOrigin(d.container, "") != "unknown"
}

// pyBuiltinNames are the functions that Python has without an import.
var pyBuiltinNames = func() map[string]bool {
	out := map[string]bool{
		analysispacks.PythonOpen: true,
		analysispacks.PythonMap:  true, analysispacks.PythonFilter: true, analysispacks.PythonSorted: true,
		analysispacks.PythonMin: true, analysispacks.PythonMax: true, analysispacks.PythonIter: true,
		analysispacks.PythonIsInstance: true, analysispacks.PythonCallable: true,
	}
	for _, name := range strings.Fields("abs all any ascii bin bool bytearray bytes chr dict dir divmod enumerate float format frozenset getattr hasattr hash hex id int issubclass len list next oct ord pow " + analysispacks.PythonPrint + " range repr reversed round set setattr slice str sum super tuple type vars zip") {
		out[name] = true
	}
	return out
}()
