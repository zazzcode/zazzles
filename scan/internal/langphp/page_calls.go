package langphp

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
//	render('permit', ['zone' => $zone])                   a function of the project or a package
//	$page->assign('name', $name); $page->display('card.tpl');   values set first on the object
//	$view->name = $name; echo $view->render('card.phtml');      the same with a field
//	view('songs.show')->with('verse', $verse)             the page named first
//	$show = make(file('list.tpl')); $show(['q' => $q])    the same, and the page is a function then
//	#[Page('list.twig')] ... return ['q' => $q];          an attribute has the name
//	$this->render('list.html.twig', ['q' => $q])          a render that the reader knows, for the
//	                                                      values that no output it read writes
//
// Except for the last one, the record has the limit operation_from_name and the contract
// PageCallContract: the model is asked whether the code renders the page.

type pageHanded = parse.PageValue[phpValue]

// inHandler reports code of a function that is read by itself and stands in the handler of a known
// entry. The entry reads that code too, and what a package gives such a function, as the rows of a
// query, is no request value.
func (f *phpFlow) inHandler(n *sitter.Node) bool {
	if f.entry.Kind != analysis.FunctionEntryKind {
		return false
	}
	for fn := phpFunctionAround(n); fn != nil; fn = phpFunctionAround(fn) {
		if outer := phpFunctionAround(fn); outer != nil && f.set.handlers[phpFunctionPlace(f.module, outer)] {
			return true
		}
	}
	return false
}

// pageCall runs after every other path of the call had its turn. The nodes and values are those
// of the arguments, result is what the reader takes the call to return, expanded says that it read a
// function of the project for it, and start is the number of records before the call.
func (f *phpFlow) pageCall(n *sitter.Node, nodes []*sitter.Node, values []phpValue, result phpValue, expanded bool, start int) {
	if f.report == nil || f.inHandler(n) || len(values) < len(nodes) || n.Kind() == "function_call_expression" && phpBuiltinFunction(f.callName(n)) && f.builtin(strings.TrimPrefix(f.callName(n), `\`)) {
		return // a function of PHP itself renders no page from a name
	}
	if f.languageObject(n, maxPageMakers) {
		return
	}
	texts := f.pageTexts(phpField(n, "arguments"))
	var handed []pageHanded
	var given [][]pageHanded
	var fromOutside []*sitter.Node
	for i, a := range nodes {
		if phpTextFromOutside(values[i]) {
			fromOutside = append(fromOutside, a)
		}
		if _, ok := phpStringLiteral(f.module, a); !ok && !phpIsClosure(a) && a.Kind() != "comment" {
			handed = append(handed, f.handedValue(a, values[i])...)
			given = append(given, f.settle(a, []pageHanded{{Value: values[i]}}, true))
		}
	}
	// Only the reader's own path to a render says that a call is one. A redirect gives a response too.
	p := pagePlace{at: n, known: f.rendered == n.Id()}
	if result.binding == "symfony_response" && !p.known && !expanded {
		return // the reader knows the call, and it is no render
	}
	object, on, since := f.pageObject(n)
	p.on = on
	outside := slices.ContainsFunc(handed, func(h pageHanded) bool { return phpTextFromOutside(h.Value) }) || len(fromOutside) > 0
	if !outside && !f.set.pageSets.Any(on, since, n.StartByte()) {
		return // most calls hand over no value from outside, and the files are not listed for them
	}
	var page parse.CalledPage
	ok := false
	if len(handed) != 1 || !handed[0].Alone {
		page, ok = f.calledPage(phpField(n, "arguments"), parse.ValueNames(handed), fromOutside...)
	}
	set := parse.SetBy(texts[0], handed, given, page.Page.Span.File)
	for _, h := range set {
		if phpTextFromOutside(h.Value) {
			h.Given, h.Value = n, phpTransfer(h.Value, f.module.evidence("call_argument_dependency", n))
			f.set.pageSets.Add(on, h)
		}
	}
	if at := n.Parent(); len(nodes) > 0 && !phpTakesValue(nodes) && at != nil && at.Kind() == "expression_statement" && !f.set.pageSets.Has(on, since, n.StartByte(), texts[0]) {
		// $view->cacheFor(60) only sets something: the value stays at the call that hands it over.
		// $view->with('q', 'all') after $view->with('q', $q) can replace it.
		object = nil
	}
	var shown *sitter.Node // the object of a page that this call is on
	if object != nil {
		if made := f.madeBy(object, parse.ValueNames(set)); made != nil {
			if of, found := f.calledPage(phpField(made, "arguments"), parse.ValueNames(set)); found && (!ok || of.Writes(texts[0])) {
				p.named, page, ok, handed = made, of, true, set
				shown = object
			}
		}
	} else if !ok {
		// $show(['q' => $q]) after $show = compile('list.tpl'). Each call of the function makes a page of its own.
		if made := f.madeFrom(f.set.pageMaps.Only(f.mapCode(), phpField(n, "function")), parse.ValueNames(handed)); made != nil {
			page, ok = f.calledPage(phpField(made, "arguments"), parse.ValueNames(handed))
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

// maxPageMakers bounds the steps from an object to the class that made it.
const maxPageMakers = 8

// languageObject reports a method of a class of PHP itself, as after $db = new PDO(...), or of an
// object that such a method gives, as $db->prepare('list'): what it does is fixed.
func (f *phpFlow) languageObject(n *sitter.Node, depth int) bool {
	class := phpField(n, "scope") // Name::method(...)
	if object := phpField(n, "object"); object != nil {
		if object.Kind() == "variable_name" {
			given := f.given(object)
			if len(given) != 1 {
				return false
			}
			object = given[0]
		}
		for object.Kind() == "parenthesized_expression" {
			object = object.NamedChild(0)
		}
		if depth > 0 && slices.Contains([]string{"member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression"}, object.Kind()) {
			return f.languageObject(object, depth-1)
		}
		if object.Kind() != "object_creation_expression" {
			return false
		}
		class = phpClassNode(object)
	}
	return class != nil && phpBuiltinClass(f.set.classIndex().qualify(f.module, phpText(f.module, class), class.StartByte()))
}

// setElement keeps $data['q'] = $q for an array that the code never made before: PHP makes it then,
// and a page call can hand it over.
func (f *phpFlow) setElement(array, at *sitter.Node, name string, v phpValue) {
	if f.report == nil || name == "" || !phpTextFromOutside(v) {
		return
	}
	f.set.pageSets.Add(f.objectOf(array), pageHanded{Name: name, Value: phpTransfer(v, f.module.evidence("assignment", at)), Given: at.Parent(), Element: true})
}

// pageField keeps a value that code writes to a field of an object, as $view->q = $q, for a later call that shows a page
// with this object. n is the assignment and v what it gives.
func (f *phpFlow) pageField(n, left *sitter.Node, v phpValue) {
	if f.report == nil || !phpTextFromOutside(v) || f.inHandler(n) {
		return
	}
	on, right := f.objectOf(left), phpField(n, "right")
	last := len(on.Path) - 1
	if last < 1 || right == nil {
		return
	}
	name := on.Path[last:]
	on.Path = on.Path[:last]
	given := [][]pageHanded{f.settle(right, []pageHanded{{Value: v}}, true)}
	for _, h := range parse.SetBy(name, f.handedValue(right, v), given, "") {
		if phpTextFromOutside(h.Value) {
			h.Given = n
			f.set.pageSets.Add(on, h)
		}
	}
}

// pageReturn is the same for a handler that returns the values, when an attribute of it names the
// page.
func (f *phpFlow) pageReturn(expr *sitter.Node, v phpValue, start int) {
	if f.report == nil || f.depth > 0 || f.include > 0 || !phpTextFromOutside(v) {
		return
	}
	fn := phpFunctionAround(expr)
	if fn == nil {
		return
	}
	for i := uint(0); i < fn.NamedChildCount(); i++ {
		if !phpAttribute(fn.NamedChild(i)) {
			continue
		}
		var named *sitter.Node
		var page parse.CalledPage
		handed := f.handedValue(expr, v)
		phpWalk(fn.NamedChild(i), func(n *sitter.Node) {
			if n.Kind() == "attribute" && named == nil {
				if found, ok := f.calledPage(phpField(n, "parameters"), parse.ValueNames(handed)); ok {
					named, page = n, found
				}
			}
		})
		if named != nil {
			f.recordPage(pagePlace{at: expr, named: named}, page, handed, start)
			return
		}
	}
}

// pagePlace is the code that can render a page.
type pagePlace struct {
	at    *sitter.Node     // the code that hands the values over
	named *sitter.Node     // the code that names the page, where that is other code
	known bool             // a render that the reader knows
	on    parse.PageObject // the object that the call is on
}

// recordPage records the values that reach the page and that no other record has.
func (f *phpFlow) recordPage(p pagePlace, page parse.CalledPage, handed []pageHanded, start int) {
	if !slices.ContainsFunc(handed, func(h pageHanded) bool { return phpTextFromOutside(h.Value) }) {
		return
	}
	m := f.module
	shown := f.set.pageFinder().Source(page.Search, page.Folder, page.Page, parse.ValueNames(handed))
	for _, n := range page.Way.Values {
		shown = append(shown, m.evidence(parse.PageCallKind, n))
	}
	for _, call := range page.Way.Calls {
		shown = append(append(shown, m.evidence(parse.PageNameCallKind, call)), f.projectFunction(call)...)
	}
	span := parse.Span(m.file, p.at)
	recorded, whole := parse.PageRecorded(f.report.Uses[:start], f.report.Uses[start:], span, shown, p.known)
	between := func(h pageHanded) ([]parse.PageLine, bool) {
		return f.set.pageMaps.Between(f.mapCode(), h.Given, p.at, h.Object, p.on, h.Name)
	}
	for _, r := range parse.PageRecords(handed, shown, phpPageDeps, phpWithDeps, between) {
		if !whole || r.Earlier && p.known { // the output of a known render has no value that an earlier line gave
			f.recordValues(p, r, shown, recorded)
		}
	}
}

// projectFunction shows the function of the project that a call calls. One that was read for a value is in the context.
func (f *phpFlow) projectFunction(call *sitter.Node) []analysis.Evidence {
	if call.Kind() != "function_call_expression" {
		return nil
	}
	name, at := f.callName(call), &phpBoundCallable{module: f.module}
	if at.fn = f.module.funcs[name]; at.fn == nil {
		at = f.uniqueFunction(name)
	}
	if at == nil {
		return nil
	}
	if e := at.module.evidence("helper_definition", at.fn); !parse.InContext(f.context, e) {
		return []analysis.Evidence{e}
	}
	return nil
}

// recordValues makes one record of the values.
func (f *phpFlow) recordValues(p pagePlace, r parse.PageRecord[phpValue], shown []analysis.Evidence, recorded parse.ValueOrigins) {
	m, span := f.module, parse.Span(f.module.file, p.at)
	var all phpValue
	for _, h := range r.Values {
		if h.Name != "" && !parse.PageUses(shown, h.Name) || h.Alone && !p.known {
			continue // the page never names it
		}
		v := h.Value
		v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d phpDep) bool {
			// Of a render that the reader knows, only a request value itself is recorded. The
			// result of a call that was not read, such as a query, is another value.
			return recorded.Has(d.dep) || p.known && slices.ContainsFunc(d.dep.Transfers, func(t analysis.Evidence) bool {
				return t.Kind == "call_argument_dependency" && (h.Given == nil || t.Span != parse.Span(m.file, h.Given))
			})
		})
		all = phpCombine(all, v)
	}
	if !phpTextFromOutside(all) || !slices.ContainsFunc(all.deps, func(d phpDep) bool { return d.dep.StorageKey == "" }) {
		return
	}
	extra, cut := f.set.pageSetupFor(m.file, shown)
	extra = append(slices.Clone(shown), extra...)
	if cut {
		all.gaps = append(slices.Clone(all.gaps), f.gap(analysis.PageSetupCut, "the page has more settings or helpers than a request shows", p.at))
	}
	before := len(f.report.Uses)
	f.recordXSS(m.evidence(analysis.TemplateRender, p.at), phpProtect(all, "unknown"), "unknown", nil)
	if len(f.report.Uses) == before {
		return
	}
	u := &f.report.Uses[before]
	u.ID += ":page" // another record can have the same place
	if r.Earlier {
		u.ID += r.ID()
	}
	if r.Held {
		u.ID += ":held"
		u.Gaps = append(u.Gaps, analysis.PageValueGap(span))
	}
	u.XSS.ProtectionReason = "What the page does with the value was not read."
	u.Context = append(append(u.Context, extra...), parse.EarlierEvidence(r, m.evidence)...)
	if p.known {
		u.APIModel = analysispacks.XSSContract("twig-html-output-v1", "")
		return
	}
	callee := f.callName(p.at)
	if p.named != nil {
		u.Context = append(u.Context, m.evidence(parse.PageCallKind, p.named))
		callee = phpText(m, p.named)
	}
	u.Context = append(u.Context, f.calleeImports(p)...)
	u.XSS.ContentType = "unknown" // only the answer establishes that the response is a page
	u.APIModel = analysispacks.XSSContract(analysispacks.PageCallContract, "")
	u.Gaps = append(u.Gaps, analysis.OperationFromNameGap(callee, span))
}

// calleeImports are the import lines of what is called: a function, a class, or the type that
// the declaration of the object gives. The code of a function of the project is in the context.
func (f *phpFlow) calleeImports(p pagePlace) []analysis.Evidence {
	m, at := f.module, p.at
	if p.named != nil {
		at = p.named
	}
	text := phpText(m, phpCallee(at))
	if at.Kind() == "attribute" {
		text = phpText(m, at.NamedChild(0))
	}
	if scope := phpField(at, "scope"); scope != nil {
		text = phpText(m, scope)
	}
	if object := phpField(at, "object"); object != nil {
		name := phpText(m, object)
		name = "$" + strings.TrimLeft(name[strings.LastIndexAny(name, ">:")+1:], "$")
		text = f.set.calledNames(m).made[name]
	}
	words := strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(` \?|&()`, r) })
	var out []analysis.Evidence
	for _, imported := range f.set.calledNames(m).imports {
		if slices.ContainsFunc(words, func(w string) bool { return slices.Contains(imported.words, w) }) {
			out = append(out, m.evidence("package_import", imported.at))
		}
	}
	return out
}

// phpCalledNames says where the names of a file come from. A file can have thousands of page calls,
// so it is read once.
type phpCalledNames struct {
	// made are, by a variable or a property, the types that its declarations and the classes that its
	// assignments give it.
	made    map[string]string
	imports []phpImportLine
}

type phpImportLine struct {
	words []string
	at    *sitter.Node
}

func (s *phpSet) calledNames(m *phpModule) *phpCalledNames {
	if known := s.called[m.file]; known != nil {
		return known
	}
	names := &phpCalledNames{made: map[string]string{}}
	phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
		switch n.Kind() {
		case "simple_parameter", "property_promotion_parameter":
			names.made[phpText(m, phpField(n, "name"))] += " " + phpText(m, phpField(n, "type"))
		case "property_declaration":
			for _, w := range strings.Fields(strings.Trim(phpText(m, n), ";")) {
				if strings.HasPrefix(w, "$") {
					names.made[w] += " " + phpText(m, phpField(n, "type"))
				}
			}
		case "assignment_expression":
			if made := phpField(n, "right"); made != nil && made.Kind() == "object_creation_expression" {
				left := phpText(m, phpField(n, "left"))
				if at := strings.LastIndex(left, "->"); at >= 0 {
					left = "$" + left[at+2:] // $this->view
				}
				names.made[left] += " " + phpText(m, phpClassNode(made))
			}
		case "namespace_use_declaration":
			words := strings.FieldsFunc(phpText(m, n), func(r rune) bool { return strings.ContainsRune(" \\,{};\n\t", r) })
			names.imports = append(names.imports, phpImportLine{words, n})
		}
	})
	if s.called == nil {
		s.called = map[string]*phpCalledNames{}
	}
	s.called[m.file] = names
	return names
}

// pageTexts are the fixed texts of arguments that can name a page: first those of the call, then
// those of its options, as in show(['page' => 'list', 'data' => $data]).
func (f *phpFlow) pageTexts(args *sitter.Node) [2][]string { return phpPageTexts(f.module, args) }

func phpPageTexts(m *phpModule, args *sitter.Node) (out [2][]string) {
	for _, a := range phpArguments(m, args) {
		if text := phpPageText(m, a.value); text != "" {
			out[0] = append(out[0], text)
		}
		for i := uint(0); a.value.Kind() == "array_creation_expression" && i < a.value.NamedChildCount(); i++ {
			if e := a.value.NamedChild(i); e.NamedChildCount() == 2 {
				if text, ok := phpStringLiteral(m, e.NamedChild(1)); ok {
					out[1] = append(out[1], text)
				}
			}
		}
	}
	return out
}

// phpPageText is a fixed text, or the path that code puts together: __DIR__ . '/web/list.tpl'.
func phpPageText(m *phpModule, n *sitter.Node) string {
	text, ok := phpStringLiteral(m, n)
	if !ok && n.Kind() == "binary_expression" && phpDefault(m, n) == nil { // __DIR__ . '/list.tpl'
		if text, ok = phpStringLiteral(m, phpField(n, "right")); ok {
			text = parse.JoinedPage([]string{text})
		}
	}
	return text
}

func (s *phpSet) pageFinder() *parse.PageTemplates {
	if s.pages == nil {
		s.pages = parse.NewPageTemplates(parse.NewObservedTextSources(s.root, s.acquisition, "template"), s.acquisition)
	}
	return s.pages
}

// calledPage is the page that the arguments of a call name: by a text, or by a variable or another call that
// gives the text. values are the names of what the call hands over.
func (f *phpFlow) calledPage(args *sitter.Node, values []string, fromOutside ...*sitter.Node) (parse.CalledPage, bool) {
	pages, texts := f.set.pageFinder(), f.pageTexts(args)
	in := parse.PageSearch{From: f.module.file, Top: pages.Application(f.module.file)}
	var nodes []*sitter.Node
	for _, a := range phpArguments(f.module, args) {
		nodes = append(nodes, a.value)
	}
	return pages.Called(in, parse.CallNames{Texts: texts[0], Followed: f.set.pageMaps.Follow(f.nameCode(), nodes, fromOutside), Options: texts[1]}, values)
}

// namesPage reports arguments with a text that names a page of the project.
func (s *phpSet) namesPage(m *phpModule, args *sitter.Node) bool {
	pages := s.pageFinder()
	in := parse.PageSearch{From: m.file, Top: pages.Application(m.file)}
	texts := phpPageTexts(m, args)
	if pages.NamesPage(in, texts[0]) || pages.NamesPage(in, texts[1]) {
		return true
	}
	var nodes []*sitter.Node
	for _, a := range phpArguments(m, args) {
		nodes = append(nodes, a.value)
	}
	return slices.ContainsFunc(s.pageMaps.Follow((&phpFlow{set: s, module: m}).nameCode(), nodes, nil), func(n parse.PageName) bool {
		return pages.NamesPage(in, []string{n.Text})
	})
}

// pageObject is the object that a method is called on, what is known by its name (nothing for an object that a call
// gives), and where its variable got the object.
func (f *phpFlow) pageObject(n *sitter.Node) (object *sitter.Node, on parse.PageObject, since uint) {
	object = phpField(n, "object")
	if on = f.objectOf(object); on.Path == nil {
		return object, on, 0
	}
	variable := object
	for variable.Kind() != "variable_name" {
		variable = variable.NamedChild(0)
	}
	return object, on, parse.LastBefore(f.given(variable), n.StartByte())
}

// objectOf is a variable with its fields, in one call of the function around it.
func (f *phpFlow) objectOf(n *sitter.Node) parse.PageObject {
	path := f.phpPath(n)
	if path == nil {
		return parse.PageObject{}
	}
	at := uint(0)
	if around := phpFunctionAround(n); around != nil {
		at = around.StartByte()
	}
	return parse.PageObject{Scope: fmt.Sprintf("%s\x00%s:%d", f.invocation.ID, f.module.file, at), Path: path}
}

// given are the values that the code around a variable assigns to it, in its function or in the
// file. $page = $page->with('q', $q) goes on with the same object.
func (f *phpFlow) given(variable *sitter.Node) []*sitter.Node {
	m, scope := f.module, phpFunctionAround(variable)
	if scope == nil {
		scope = f.module.tree.RootNode() // the code of a file is one scope
	}
	return f.set.given.Given(m.file, scope, phpText(m, variable), func(n *sitter.Node) (string, *sitter.Node) {
		left, v := phpField(n, "left"), phpField(n, "right")
		if n.Kind() != "assignment_expression" || left == nil || left.Kind() != "variable_name" {
			return "", nil
		}
		root := v
		for root != nil && phpField(root, "object") != nil {
			root = phpField(root, "object")
		}
		if root != nil && phpText(m, root) == phpText(m, left) {
			return "", nil
		}
		return phpText(m, left), v
	})
}

// madeBy is the call that made an object: the object itself, or what its only assignment gives it. In view('list')->with('q', $q) that is view('list').
func (f *phpFlow) madeBy(object *sitter.Node, values []string) *sitter.Node {
	if object.Kind() == "variable_name" {
		given := f.given(object)
		if len(given) != 1 {
			return nil
		}
		object = given[0]
	}
	return f.madeFrom(object, values)
}

// madeFrom is the call in a value that names a page, or else the first one. values are the names of what the page gets.
func (f *phpFlow) madeFrom(object *sitter.Node, values []string) *sitter.Node {
	for object != nil {
		switch object.Kind() {
		case "parenthesized_expression":
			object = object.NamedChild(0)
		case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
			if _, ok := f.calledPage(phpField(object, "arguments"), values); ok || phpField(object, "object") == nil {
				return object
			}
			object = phpField(object, "object") // view('list')->with('a', $a)->with('b', $b)
		default:
			return nil
		}
	}
	return nil
}

func phpFunctionAround(n *sitter.Node) *sitter.Node {
	for n = n.Parent(); n != nil && !phpIsFunction(n); {
		n = n.Parent()
	}
	return n
}

// handedValue gives each element of an array under its key, each variable that compact names
// under its name, and what has no known key without a name. A parameter of the handler that is
// handed over as it is, such as the request, is no value of the page.
func (f *phpFlow) handedValue(a *sitter.Node, v phpValue) []pageHanded {
	return f.settle(a, f.valuesOf(a, v), false)
}

// settle asks what the code around the call says about the values: see parse/page_maps.go. one says that the
// argument is one value under one name, and no array of them.
func (f *phpFlow) settle(a *sitter.Node, handed []pageHanded, one bool) []pageHanded {
	if !slices.ContainsFunc(handed, func(h pageHanded) bool { return len(h.Value.deps) > 0 }) {
		return handed
	}
	return parse.Settle(&f.set.pageMaps, f.mapCode(), a, handed, one, func(v phpValue) bool { return slices.ContainsFunc(v.deps, phpWholeInput) })
}

func phpPageDeps(v phpValue) (out []analysis.Dependency) {
	for _, d := range v.deps {
		out = append(out, d.dep)
	}
	return out
}

func phpWithDeps(v phpValue, keep func(analysis.Dependency) bool) phpValue {
	v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d phpDep) bool { return !keep(d.dep) })
	return v
}

func (f *phpFlow) valuesOf(a *sitter.Node, v phpValue) []pageHanded {
	var out []pageHanded
	if a.Kind() == "function_call_expression" && f.callName(a) == "compact" && f.builtin("compact") {
		for _, arg := range phpArgs(a) {
			name, ok := phpStringLiteral(f.module, arg)
			if !ok {
				return []pageHanded{{Value: v}}
			}
			out = append(out, pageHanded{Name: name, Value: f.env[name]})
		}
		return out
	}
	if a.Kind() == "variable_name" && len(v.fields) == 0 && len(v.deps) == 0 {
		return f.set.pageSets.Elements(f.objectOf(a), parse.LastBefore(f.given(a), a.StartByte()), a.StartByte()) // setElement
	}
	if len(v.fields) == 0 {
		if text := phpText(f.module, a); a.Kind() == "variable_name" && !slices.ContainsFunc(v.deps, func(d phpDep) bool { return !strings.HasSuffix(d.dep.Source.Text, text) || phpWholeInput(d) }) {
			return nil
		}
		return []pageHanded{{Value: v, Alone: !slices.ContainsFunc(v.deps, phpWholeInput)}}
	}
	named := parse.ValueOrigins{}
	for _, key := range slices.Sorted(maps.Keys(v.fields)) {
		for _, d := range v.fields[key].deps {
			named.Add(d.dep)
		}
		name := key
		if strings.Trim(key, "0123456789") == "" {
			name = "" // an element without a key
		}
		out = append(out, pageHanded{Name: name, Value: v.fields[key]})
	}
	rest := v
	rest.fields = nil
	rest.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d phpDep) bool { return named.Has(d.dep) })
	if len(rest.deps) > 0 {
		out = append(out, pageHanded{Value: rest})
	}
	return out
}

// phpWholeInput reports a value that is a whole part of the request, such as $_GET or
// $request->all(): its elements can have the names that the page uses.
func phpWholeInput(d phpDep) bool {
	return phpWholeBag(d) || d.key == "" && phpRequestContainer(d.container)
}
