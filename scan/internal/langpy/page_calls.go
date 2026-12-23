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
//	t = pages.load('list.mako'); t.fill(q=q)      the page named first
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
	name := pyText(f.module, fn)
	if standardName(f.qualified(name)) || !strings.Contains(name, ".") && pyBuiltinNames[name] {
		return // a function of Python itself renders no page from a name
	}
	args := n.ChildByFieldName("arguments")
	texts := f.pageTexts(args)
	var handed []pageHanded
	for i, a := range nodes {
		if _, ok := pyLiteral(f.module, a); !ok && a.Kind() != "keyword_argument" && a.Kind() != "comment" {
			handed = append(handed, f.handedValue("", a, values[i])...)
		}
	}
	for i, a := range kwNodes {
		if _, ok := pyLiteral(f.module, a); !ok && a != nil && a.Parent() != nil {
			handed = append(handed, f.handedValue(pyText(f.module, a.Parent().ChildByFieldName("name")), a, kwValues[i])...)
		}
	}
	p := pagePlace{at: n}
	object, key := f.pageObject(fn)
	if !slices.ContainsFunc(handed, func(h pageHanded) bool { return fromOutside(h.Value) }) && len(f.set.pageSets.Before(key, n.StartByte())) == 0 {
		return // most calls hand over no value from outside, and the files are not listed for them
	}
	page, ok := f.calledPage(texts)
	if !ok && object != nil {
		if p.named = f.madeBy(object); p.named != nil {
			page, ok = f.calledPage(f.pageTexts(p.named.ChildByFieldName("arguments")))
		}
	}
	if name := texts[0]; len(name) == 1 && len(handed) == 1 && handed[0].Name == "" && (!ok || p.named != nil) {
		handed[0].Name = name[0] // put('q', q)
	}
	if key != "" {
		// The name of a value can be the name of a page too, so it is kept in both cases.
		for _, h := range handed {
			if h.Name != "" && len(h.Value.deps) > 0 {
				f.set.pageSets.Add(key, n.StartByte(), pageHanded{Name: h.Name, Value: pyTransfer(h.Value, f.module.evidence("call_argument_dependency", n))})
			}
		}
		if ok {
			handed = append(handed, f.set.pageSets.Before(key, n.StartByte())...)
		}
	}
	if ok {
		f.recordPage(p, page, handed, start)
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
		if page, ok := f.calledPage(f.pageTexts(d.NamedChild(0).ChildByFieldName("arguments"))); ok {
			f.recordPage(pagePlace{at: expr, named: d}, page, f.handedValue("", expr, v), start)
			return
		}
	}
}

// pageRest records the values that a render which the reader knows hands to a page, and that no
// output which it read names: an included part can write them.
func (f *pythonFlow) pageRest(n *sitter.Node, unread []pageHanded, start int) {
	if f.report == nil || len(unread) == 0 {
		return
	}
	in := parse.PageSearch{From: f.module.file, Top: f.set.pageFinder().Application(f.module.file)}
	for _, name := range f.pageTexts(n.ChildByFieldName("arguments"))[0] {
		if page, folder, ok := f.set.pages.Page(in, name); ok {
			f.recordPage(pagePlace{at: n, known: true}, parse.CalledPage{Search: in, Page: page, Folder: folder}, unread, start)
			return
		}
	}
}

// pagePlace is the code that can render a page.
type pagePlace struct {
	at    *sitter.Node // the code that hands the values over
	named *sitter.Node // the code that names the page, where that is other code
	known bool         // a render that the reader knows
}

// recordPage records the values that reach the page and that no other record has.
func (f *pythonFlow) recordPage(p pagePlace, page parse.CalledPage, handed []pageHanded, start int) {
	if !slices.ContainsFunc(handed, func(h pageHanded) bool { return fromOutside(h.Value) }) {
		return
	}
	var names []string
	for _, h := range handed {
		if h.Name != "" {
			names = append(names, h.Name)
		}
	}
	extra := f.set.pages.Source(page.Search, page.Folder, page.Page, names)
	span := parse.Span(f.module.file, p.at)
	recorded, whole := parse.PageRecorded(f.report.Uses[:start], f.report.Uses[start:], span, extra, p.known)
	if whole {
		return
	}
	var all pythonValue
	for _, h := range handed {
		if h.Name != "" && !parse.PageUses(extra, h.Name) {
			continue // the page never names it
		}
		v := h.Value
		v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d pythonDep) bool {
			// Of a render that the reader knows, only a request value itself is recorded. The
			// result of a call that was not read, such as a query, is another value.
			return recorded.Has(d.dep) || p.known && slices.ContainsFunc(d.dep.Transfers, func(t analysis.Evidence) bool { return t.Kind == "call_argument_dependency" })
		})
		all = pyCombine(all, v)
	}
	if !fromOutside(all) {
		return
	}
	extra = append(extra, f.module.evidence("render_binding", p.at))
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
	if f.pageMade == nil {
		f.pageMade = map[string]bool{}
	}
	f.pageMade[u.ID] = true
	if !p.known {
		u.XSS.ContentType = "unknown" // only the answer establishes that the response is a page
		u.APIModel = analysispacks.XSSContract(analysispacks.PageCallContract, "")
		u.Gaps = append(u.Gaps, analysis.OperationFromNameGap(callee, span))
	}
}

// calleeEvidence shows what a call calls: the function of the project, or the import.
func (f *pythonFlow) calleeEvidence(call *sitter.Node) []analysis.Evidence {
	if fn := call.ChildByFieldName("function"); fn != nil {
		if m, key := f.set.resolve(f.module, pyText(f.module, fn), 0); m != nil && m.funcs[key] != nil {
			return []analysis.Evidence{m.evidence("helper_definition", m.funcs[key])}
		}
	}
	return f.module.importOf(call)
}

// pageSettle runs when a return statement was read. A page call whose values the return itself
// records, as the text that the handler returns, gives no second record.
func (f *pythonFlow) pageSettle(start int) {
	if f.report == nil || len(f.pageMade) == 0 || start >= len(f.report.Uses) {
		return
	}
	covered := parse.ValueOrigins{}
	for _, u := range f.report.Uses[start:] {
		if u.Kind == "xss_candidate" && u.InvocationContextID == f.invocation.ID && !f.pageMade[u.ID] {
			for _, d := range u.Dependencies {
				covered.Add(d)
			}
		}
	}
	kept := f.report.Uses[:start:start]
	for _, u := range f.report.Uses[start:] {
		if !f.pageMade[u.ID] || slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return !covered.Has(d) }) {
			kept = append(kept, u)
		}
	}
	f.report.Uses = kept
	f.pageMade = nil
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
		if text, ok := pyLiteral(m, a); ok {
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

func (f *pythonFlow) calledPage(texts [2][]string) (parse.CalledPage, bool) {
	in := parse.PageSearch{From: f.module.file, Top: f.set.pageFinder().Application(f.module.file)}
	for _, list := range texts {
		if page, ok := f.set.pages.Called(in, list); ok {
			return page, true
		}
	}
	return parse.CalledPage{}, false
}

// namesPage reports arguments with a text that names a page of the project.
func (s *pythonSet) namesPage(m *pythonModule, args *sitter.Node) bool {
	in := parse.PageSearch{From: m.file, Top: s.pageFinder().Application(m.file)}
	texts := pageTextsOf(m, args)
	return s.pages.NamesPage(in, texts[0]) || s.pages.NamesPage(in, texts[1])
}

// pageObject is the object that a method is called on, and the key of what is set on it. An
// object that a call gives has no key.
func (f *pythonFlow) pageObject(fn *sitter.Node) (object *sitter.Node, key string) {
	object = pyField(fn, "object")
	if fn.Kind() != "attribute" || object == nil || object.Kind() != "identifier" && object.Kind() != "attribute" {
		return object, ""
	}
	at := uint(0)
	if around := pyFunctionAround(object); around != nil {
		at = around.StartByte()
	}
	return object, fmt.Sprintf("%s\x00%s:%d\x00%s", f.invocation.ID, f.module.file, at, pyText(f.module, object))
}

// madeBy is the call that made an object: the object itself, or what its only assignment in the
// function gives it. In load('list').put('q', q) that is load('list').
func (f *pythonFlow) madeBy(object *sitter.Node) *sitter.Node {
	if object.Kind() == "identifier" {
		name, around := pyText(f.module, object), pyFunctionAround(object)
		if around == nil {
			return nil
		}
		var given []*sitter.Node
		pyWalk(around, func(n *sitter.Node) {
			if n.Kind() == "assignment" && pyText(f.module, n.ChildByFieldName("left")) == name && n.ChildByFieldName("right") != nil {
				given = append(given, n.ChildByFieldName("right"))
			}
		})
		if len(given) != 1 {
			return nil
		}
		object = given[0]
	}
	for object != nil {
		switch object.Kind() {
		case "await", "parenthesized_expression":
			object = object.NamedChild(0)
		case "call":
			fn := object.ChildByFieldName("function")
			if _, ok := f.calledPage(f.pageTexts(object.ChildByFieldName("arguments"))); ok || fn == nil || fn.Kind() != "attribute" {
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
// handler that is handed over as it is, such as the request, is no value of the page.
func (f *pythonFlow) handedValue(name string, a *sitter.Node, v pythonValue) []pageHanded {
	if v.fields == nil {
		if text := pyText(f.module, a); name == "" && a.Kind() == "identifier" && !slices.ContainsFunc(v.deps, func(d pythonDep) bool { return d.dep.Source.Text != text }) {
			return nil
		}
		return []pageHanded{{Name: name, Value: v}}
	}
	var out []pageHanded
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

// pyBuiltinNames are the functions that Python has without an import.
var pyBuiltinNames = func() map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields("abs all any ascii bin bool bytearray bytes callable chr dict dir divmod enumerate filter float format frozenset getattr hasattr hash hex id int isinstance issubclass iter len list map max min next oct open ord pow print range repr reversed round set setattr slice sorted str sum super tuple type vars zip") {
		out[name] = true
	}
	return out
}()
