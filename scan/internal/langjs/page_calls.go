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
//	view.set('q', q); view.show('list')            values set first on the object
//	const t = load('list.html'); t.fill({ q })     the page named first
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
	for i, v := range values {
		a := args.NamedChild(uint(i))
		if _, ok := stringLiteral(a, f.module.src); !ok && !isFunction(a) && a.Kind() != "comment" {
			handed = append(handed, f.handedValue(a, v)...)
		}
	}
	p := pagePlace{at: n, callee: fn}
	if prop := fn.ChildByFieldName("property"); fn.Kind() == "member_expression" && prop != nil && prop.Utf8Text(f.module.src) == "render" && f.isResponse(fn.ChildByFieldName("object")) {
		p.known = true
		if len(texts[0]) > 0 {
			f.recordPage(p, f.knownPage(texts[0][0]), handed, start)
		}
		return
	}
	object, key := f.pageObject(fn)
	if !slices.ContainsFunc(handed, func(h pageHanded) bool { return len(h.Value.deps) > 0 }) && len(f.set.pageSets.Before(key, n.StartByte())) == 0 {
		return // most calls hand over no value from outside, and the files are not listed for them
	}
	page, ok := f.calledPage(texts)
	if !ok && object != nil {
		if p.named = f.madeBy(object); p.named != nil {
			page, ok = f.calledPage(f.pageTexts(p.named.ChildByFieldName("arguments")))
		}
	}
	if name := texts[0]; len(name) == 1 && len(handed) == 1 && handed[0].Name == "" && (!ok || p.named != nil) {
		handed[0].Name = name[0] // set('q', q)
	}
	if key != "" {
		// The name of a value can be the name of a page too, so it is kept in both cases.
		for _, h := range handed {
			if h.Name != "" && len(h.Value.deps) > 0 {
				f.set.pageSets.Add(key, n.StartByte(), pageHanded{Name: h.Name, Value: f.transfer(h.Value, "call_argument_dependency", n)})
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
			if page, ok := f.calledPage(f.pageTexts(call.ChildByFieldName("arguments"))); ok {
				f.recordPage(pagePlace{at: expr, callee: call.ChildByFieldName("function"), named: d}, page, f.handedValue(expr, v), start)
				return
			}
		}
	}
}

// pagePlace is the code that can render a page.
type pagePlace struct {
	at     *sitter.Node // the code that hands the values over
	callee *sitter.Node // what is called
	named  *sitter.Node // the code that names the page, where that is other code
	known  bool         // a render that the reader knows
}

// recordPage records the values that reach the page and that no other record has.
func (f *flow) recordPage(p pagePlace, page parse.CalledPage, handed []pageHanded, start int) {
	if page.Page.Text == "" || !slices.ContainsFunc(handed, func(h pageHanded) bool { return len(h.Value.deps) > 0 }) {
		return
	}
	s, names := f.set, []string(nil)
	for _, h := range handed {
		if h.Name != "" {
			names = append(names, h.Name)
		}
	}
	extra, cut := s.pageEvidence(page.Search, page.Folder, page.Page, names)
	span := parse.Span(f.module.file, p.at)
	recorded, whole := parse.PageRecorded(f.uses[:start], f.uses[start:], span, extra, p.known)
	if whole {
		return
	}
	var all value
	for _, h := range handed {
		if h.Name != "" && !parse.PageUses(extra, h.Name) {
			continue // the page never names it
		}
		v := h.Value
		v.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d analysis.Dependency) bool {
			// Of a render that the reader knows, only a request value itself is recorded. The
			// result of a call that was not read, such as a query, is another value.
			return recorded.Has(d) || p.known && slices.ContainsFunc(d.Transfers, func(t analysis.Evidence) bool { return t.Kind == "call_argument_dependency" })
		})
		all = combine(all, v)
	}
	if !slices.ContainsFunc(all.deps, func(d analysis.Dependency) bool { return d.Source.Kind == "input_source" }) {
		return // what the database gives is no request value
	}
	if cut {
		all.gaps = append(slices.Clone(all.gaps), f.gap(analysis.PageSetupCut, "the page has more settings or helpers than a request shows", p.at))
	}
	extra = append(extra, f.module.evidence("render_binding", p.at))
	contentType := "text/html"
	if !p.known {
		contentType = "unknown" // only the answer establishes that the response is a page
		extra = append(extra, f.module.importLine(p.callee)...)
		if hm, helper := s.resolveBase(f.module, p.callee.Utf8Text(f.module.src)); hm != nil && helper != nil {
			extra = append(extra, hm.evidence("helper_definition", helper))
		}
		if p.named != nil {
			extra = append(extra, f.module.evidence(parse.PageCallKind, p.named))
		}
	}
	before := len(f.uses)
	f.recordXSS(f.module.evidence(analysis.TemplateRender, p.at), all, "unknown", contentType, false, extra)
	if len(f.uses) == before {
		return
	}
	u := &f.uses[before]
	u.ID += ":page" // another record can have the same place
	if !p.known {
		u.APIModel = analysispacks.XSSContract(analysispacks.PageCallContract, "")
		u.Gaps = append(u.Gaps, analysis.OperationFromNameGap(p.callee.Utf8Text(f.module.src), span))
	}
}

// pageTexts are the fixed texts of arguments that can name a page: first those of the call, then
// those of its options, as in show({ page: 'list', data }).
func (f *flow) pageTexts(args *sitter.Node) (out [2][]string) {
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if text, ok := stringLiteral(a, f.module.src); ok {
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

func (f *flow) calledPage(texts [2][]string) (parse.CalledPage, bool) {
	if !parse.CanNamePage(texts[0]) && !parse.CanNamePage(texts[1]) {
		return parse.CalledPage{}, false // the package of the file is not read for it
	}
	in := parse.PageSearch{From: f.module.file, Top: f.set.packageDir(f.module.file)}
	for _, list := range texts {
		if page, ok := f.set.pageFinder().Called(in, list); ok {
			return page, true
		}
	}
	return parse.CalledPage{}, false
}

// knownPage is the page of a render that the reader knows: the settings of its application count.
func (f *flow) knownPage(name string) parse.CalledPage {
	_, _, folder, config := f.renderSettings()
	in := parse.PageSearch{From: f.module.file, Top: f.set.packageDir(f.module.file), Root: f.pageRoot(name, folder, len(config) > 0)}
	page, at, _ := f.set.pageFinder().Page(in, name)
	return parse.CalledPage{Search: in, Page: page, Folder: at}
}

// pageObject is the object that a method is called on, and the key of what is set on it. An
// object that a call gives has no key.
func (f *flow) pageObject(fn *sitter.Node) (object *sitter.Node, key string) {
	if fn.Kind() != "member_expression" {
		return nil, ""
	}
	object = fn.ChildByFieldName("object")
	if object == nil || object.Kind() != "identifier" && object.Kind() != "member_expression" && object.Kind() != "this" {
		return object, ""
	}
	at := uint(0)
	if around := functionAround(object); around != nil {
		at = around.StartByte()
	}
	return object, fmt.Sprintf("%s\x00%s\x00%s:%d\x00%s", f.entry.ID, f.invocation.ID, f.module.file, at, object.Utf8Text(f.module.src))
}

// madeBy is the call that made an object: the object itself, or what its only declaration in the
// function gives it. In load('list').with('q', q) that is load('list').
func (f *flow) madeBy(object *sitter.Node) *sitter.Node {
	if object.Kind() == "identifier" {
		name, around := object.Utf8Text(f.module.src), functionAround(object)
		if around == nil {
			return nil
		}
		var given []*sitter.Node
		walkNodes(around, func(n *sitter.Node) {
			target, v := n.ChildByFieldName("name"), n.ChildByFieldName("value")
			if n.Kind() == "assignment_expression" {
				target, v = n.ChildByFieldName("left"), n.ChildByFieldName("right")
			} else if n.Kind() != "variable_declarator" {
				return
			}
			if target != nil && v != nil && target.Utf8Text(f.module.src) == name {
				given = append(given, v)
			}
		})
		if len(given) != 1 {
			return nil
		}
		object = given[0]
	}
	for object != nil {
		switch object.Kind() {
		case "await_expression", "parenthesized_expression":
			object = object.NamedChild(0)
		case "call_expression":
			fn := object.ChildByFieldName("function")
			if _, ok := f.calledPage(f.pageTexts(object.ChildByFieldName("arguments"))); ok || fn == nil || fn.Kind() != "member_expression" {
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
	if v.fields == nil {
		if text := a.Utf8Text(f.module.src); a.Kind() == "identifier" && !slices.ContainsFunc(v.deps, func(d analysis.Dependency) bool { return d.Source.Text != text }) {
			return nil
		}
		return []pageHanded{{Value: v}}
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
	rest := v // a spread object
	rest.deps = slices.DeleteFunc(slices.Clone(v.deps), func(d analysis.Dependency) bool { return named.Has(d) })
	if len(rest.deps) > 0 {
		out = append(out, pageHanded{Value: rest})
	}
	return out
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

// languageCallee reports a function of the language or of a module of Node itself.
func (f *flow) languageCallee(fn *sitter.Node) bool {
	root := fn
	for root.Kind() == "member_expression" && root.ChildByFieldName("object") != nil {
		root = root.ChildByFieldName("object")
	}
	standard := func(module string) bool {
		return nodeStandard[strings.Split(strings.TrimPrefix(module, "node:"), "/")[0]]
	}
	if root.Kind() == "call_expression" { // require('path').join(...)
		module, _ := stringLiteral(firstArg(root.ChildByFieldName("arguments")), f.module.src)
		return root.ChildByFieldName("function").Utf8Text(f.module.src) == "require" && standard(module)
	}
	if root.Kind() != "identifier" {
		return false
	}
	name := root.Utf8Text(f.module.src)
	if imp, ok := f.module.imports[name]; ok {
		return standard(imp.module)
	}
	return languageGlobals[name] && !shadowed(fn, name, f.module.src)
}
