package parse

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A call that names exactly one page file of the project and hands request values to it is a
// possible render of that page. A list of the render calls of every framework would never end,
// and all of them name their page. This file is the part of the rule that every reader shares:
// which text can be the name of a page, which file it names, whether the page uses a name, and
// which values another record already has. It knows no language, framework or template engine.
//
// What the reader of a new language (Java and Go are planned) has to do:
//   - give Called the fixed texts of a call, of an annotation, or of a return that names the view;
//   - give the values with the names under which the page gets them: handed over by the call, set
//     earlier on the same object, handed later to the object that the call made, or returned by
//     the handler that the annotation is on;
//   - leave out functions of the language and of its standard library, methods of the objects that
//     they give, and the loading of a module, which has a path too: what they do is fixed;
//   - have NamesPage in the list of calls for which a function without a route is read, also for a
//     call without a value: the values can be set before it;
//   - mark a value that the call gets by itself with Alone, unless it is a whole part of the
//     request: set('user', name) hands one value to a key, and a page gets its values by names;
//   - in a language whose calls cannot print, leave out a call whose result nobody uses and that
//     gets nothing of the handler: it cannot reach the response;
//   - ask ScopeValues for what made an object. Keep in PageSets what each call on it and each write to one
//     of its fields can set, by SetBy, also for a call that names a page. Do not decide which value a page
//     gets: libraries differ;
//   - give a call that shows a page the values of Before too, and those of Elements for a map or an array
//     that was filled line by line, so that such a finding is in Review and not lost;
//   - write a MapCode (page_maps.go): what a variable, a function, a map, and an object with its fields look
//     like in the language, how the program goes through a statement (Step), and nothing about what another line does. Pass what a call hands over through Settle, and hold all of it when Last
//     says that something can follow. Both count mentions, so they need no list of functions or methods;
//   - split the values with PageRecords. Those that are not certain get a record of their own with the gap
//     analysis.PageValueGap: it stays in Review, and nothing is asked about it. One for each value of an earlier
//     line gets EarlierEvidence and the ID of the record. Use OperationKey where the records of a function
//     are compared, or the held record hides the asked one;
//   - when an object was made for a page, as in view('profile'), and a call on it has the name of
//     another page, as in with('user', user), ask CalledPage.Writes which of the two is meant;
//   - leave out with PageRecorded and ValueOrigins what another record has;
//   - give the result of the call a transfer with the place of the call: that links the call to the
//     output that writes its result;
//   - record an xss_candidate with the sink kind analysis.TemplateRender, the content type
//     "unknown", the contract analysispacks.PageCallContract, the gap
//     analysis.OperationFromNameGap, the evidence of Source, and the import or the code of what
//     is called. Where the name stands in other code than the sink, that code is PageCallKind. The
//     ID gets the suffix ":page", because another record can have the same place.
//
// AssembleXSSClaims then gives one record to a value whose page call ends in another output.
//
// The decision step asks whether the code renders the page (analysispacks/named_operation.go) and
// what the page does with the value (judge/render_output.go). Neither needs a change.

// PageCallKind is the kind of the evidence of the code that names the page, where that is not
// the code that hands the values over: a decorator or an attribute of the handler, or the call
// that made the object which gets the values.
const PageCallKind = "page_call"

// PageNameCallKind is the kind of the evidence of a call that gets the name of the page before the page call, as
// viewFile('list.html') does. It can give another name back, and the model is asked about that.
const PageNameCallKind = "page_name_call"

// maxValuesOfName bounds the values of one name that a record has.
const maxValuesOfName = 20

// maxEarlierValues bounds the values that earlier lines gave and that one page call asks about. Each one is a request.
const maxEarlierValues = 30

const maxPageName = 120

// pageNameText is a text that can name a page: a relative path of words, with folders by a
// slash or a dot. An address (it starts with a slash or has a scheme), a sentence and markup
// are no names.
var pageNameText = regexp.MustCompile(`^[\w@-][\w@.-]*(?:[/:][\w@.-]+)*$`)
var pageNameLetter = regexp.MustCompile(`[A-Za-z]`)

var pageMarkup = regexp.MustCompile(`<[A-Za-z!/][^<>]*>`)

// codeBlock is code inside a file that is also a page.
var codeBlock = regexp.MustCompile(`(?s)<\?(?:php|=)?.*?(?:\?>|$)`)

// PageNames returns the names that a text can mean as a page, the most literal one first:
// 'a/b.html', then 'pkg:a/b.pt' without its package, then 'a.b' with folders. A text with a colon
// and no extension is a key, such as 'user:profile'.
func PageNames(text string) []string {
	text = strings.TrimPrefix(strings.TrimSpace(text), "./")
	if len(text) < 2 || len(text) > maxPageName || !pageNameText.MatchString(text) || !pageNameLetter.MatchString(text) {
		return nil
	}
	name := text[strings.LastIndexByte(text, ':')+1:]
	if name != text && path.Ext(name) == "" {
		return nil
	}
	out := []string{name}
	if !strings.Contains(name, "/") && strings.Contains(name, ".") {
		out = append(out, strings.ReplaceAll(name, ".", "/"))
	}
	return out
}

// JoinedPage is the text of a path that code puts together, such as path.join(root, 'web', 'a.html')
// or __DIR__ . '/web/a.html', from its fixed parts in order. What stands before them is a folder. It
// is "" without the extension of a file: other joined texts are messages and keys.
func JoinedPage(parts []string) string {
	text := strings.Trim(path.Clean("/"+strings.Join(parts, "/")), "/")
	if path.Ext(text) == "" {
		return ""
	}
	return text
}

// CanNamePage reports a call for whose texts the project has a file of that name. It opens no file, so a reader can ask
// it before it looks for the folder of the application.
func (p *PageTemplates) CanNamePage(names CallNames) bool {
	lists := names.all()
	return slices.ContainsFunc(slices.Concat(lists[:]...), func(text string) bool {
		return slices.ContainsFunc(PageNames(text), func(name string) bool { return len(p.filesNamed(name)) > 0 })
	})
}

// CalledPage is the page that the texts of a call name.
type CalledPage struct {
	Search PageSearch
	Page   analysis.Evidence
	Folder string // the template folder in which the page has its name
	// Way leads from the call to the name, when that does not stand in the call (PageMaps.Follow). The model has to
	// see it: the values as PageCallKind, the calls as PageNameCallKind, and the functions of the project that are called.
	Way Way
}

// Writes reports a call whose one fixed text is a name that this page uses: with('user', user) on the
// object of a page that writes user sets a value, also when another page is called user.
func (p CalledPage) Writes(texts []string) bool {
	return len(texts) == 1 && ValueName(texts[0]) && (hasWord(p.Page.Text, texts[0]) || hasWord(p.Page.Text, "$"+texts[0]))
}

// NamesPage reports texts that name one page. It keeps no source, so a reader can ask it for
// every call of a project.
func (p *PageTemplates) NamesPage(in PageSearch, texts []string) bool {
	file, _ := p.calledFile(in, texts, nil, true)
	return file != ""
}

// InContext reports evidence that a record has already.
func InContext(context []analysis.Evidence, e analysis.Evidence) bool {
	return slices.ContainsFunc(context, func(o analysis.Evidence) bool { return o.Kind == e.Kind && o.Span == e.Span })
}

// CallNames are the texts that can name the page of a call. The first list with a page counts: a page that stands in
// the call is meant before one that a variable names, and the options come last ({ layout: 'main' }).
type CallNames struct {
	Texts    []string
	Followed []PageName
	Options  []string
}

func (n CallNames) all() (lists [3][]string) {
	lists[0], lists[2] = n.Texts, n.Options
	for _, f := range n.Followed {
		lists[1] = append(lists[1], f.Text)
	}
	return lists
}

// Called returns the one page that a call names. The file of the call is no page of
// its own call, and a file without markup is none. Two texts of a list that each name a page give nothing:
// the source of the wrong page would answer the question about this one. values are the names of what the call
// hands over: a page with marks of its own is known by them (BetweenMarks).
//
// A page without tags or without known marks is a guess: a style sheet can look like one. So these count only when
// the call names no other page, and what was found without them stays found.
func (p *PageTemplates) Called(in PageSearch, names CallNames, values []string) (CalledPage, bool) {
	for _, guess := range []bool{false, true} {
		for i, texts := range names.all() {
			file, name := p.calledFile(in, texts, values, guess)
			if file == "" {
				continue
			}
			page, ok := p.texts.ReadBounded(file, maxPageTemplate)
			out := CalledPage{Search: in, Page: page, Folder: PageFolder(file, name)}
			if i == 1 {
				for _, f := range names.Followed {
					if at, _ := p.calledFile(in, []string{f.Text}, values, guess); at == file {
						out.Way.join(f.Way)
					}
				}
			}
			return out, ok
		}
	}
	return CalledPage{}, false
}

func (p *PageTemplates) calledFile(in PageSearch, texts, values []string, guess bool) (file, name string) {
	for _, text := range texts {
		for _, candidate := range PageNames(text) {
			files := slices.DeleteFunc(slices.Clone(p.calledFiles(in, candidate)), func(f string) bool {
				look := p.look(f)
				whole := strings.HasSuffix("/"+f, "/"+strings.TrimPrefix(path.Clean("/"+candidate), "/"))
				// A call that does not give the extension needs a page that writes a value: 'settings' is a key before it
				// is the file settings.xml.
				return f == in.From || look.indented && !guess || !whole && !look.sign && !(guess && p.hasMarks(f, values))
			})
			if len(files) == 0 {
				continue
			}
			one := p.single(files)
			if one == "" || file != "" && one != file {
				return "", ""
			}
			file, name = one, candidate
			break
		}
	}
	return file, name
}

// calledFiles lists the pages of the application that a name can mean. Only the text of the call
// says that it is a page, so the name counts with all extensions of the file (songs/show is
// songs/show.blade.php), and the file has to have the markup of a page.
func (p *PageTemplates) calledFiles(in PageSearch, name string) []string {
	key := pageKey{in.Top, "", name, TestFile(in.From)}
	if known, ok := p.called[key]; ok {
		return known
	}
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	var fits, pages []string
	for _, file := range p.filesNamed(name) {
		if in.Top != "" && in.Top != "." && !strings.HasPrefix(file, in.Top+"/") || !key.tests && TestFile(file) || pageStem(file, name) == "" {
			continue
		}
		fits = append(fits, file)
	}
	if len(fits) <= maxPageCandidates { // a name of so many files means no one of them
		for _, file := range fits {
			if p.look(file).markup {
				pages = append(pages, file)
			}
		}
	}
	if p.called == nil {
		p.called = map[pageKey][]string{}
	}
	p.called[key] = pages
	return pages
}

// filesNamed are the files whose own name fits. A reader asks for every call with a text, so the files have an index.
func (p *PageTemplates) filesNamed(name string) []string {
	if p.stems == nil {
		p.stems = map[string][]string{}
		for _, file := range p.list() {
			for base := path.Base(file); ; {
				p.stems[base] = append(p.stems[base], file)
				ext := path.Ext(base)
				if ext == "" || ext == base {
					break
				}
				base = strings.TrimSuffix(base, ext)
			}
		}
	}
	return p.stems[path.Base(name)]
}

// pageStem is the part of a path that ends with the name: the file with its extensions, with
// fewer, or without one. It is "" when the file has another name.
func pageStem(file, name string) string {
	for f := file; ; {
		if named(f, name) {
			return f
		}
		ext := path.Ext(f)
		if ext == "" || ext == path.Base(f) {
			return ""
		}
		f = strings.TrimSuffix(f, ext)
	}
}

// pageBlock is a style sheet or a script in a page. Its braces are no places of an engine.
var pageBlock = regexp.MustCompile(`(?is)<style\b.*?</style>|<script\b.*?</script>`)

// pageSign is a place where an engine writes a value: {x}, ${x}, #{x}, code in a page, or an
// attribute of an engine such as tal:content.
var pageSign = regexp.MustCompile(`\{[^\s{}][^{}\n]*\}|<\?|<[^<>]*\s[\w-]+:[\w-]+\s*=`)

// elementLine is a line of an indented page, which has no tags: its first word is an element of HTML, as in
// Pug, Slim and Haml (%p). The words are those of the HTML standard, so no engine is named.
var elementLine = regexp.MustCompile(`^%?(?:html|head|body|title|meta|link|base|main|header|footer|nav|section|article|aside|address|h[1-6]|p|div|span|a|ul|ol|li|dl|dt|dd|table|caption|thead|tbody|tfoot|tr|td|th|form|fieldset|legend|label|input|button|select|option|textarea|img|figure|figcaption|iframe|pre|blockquote|code|strong|em|b|i|small|br|hr|script|style)(?:[.#(=!].*|[ \t].*)?$`)

// elementLines reports an indented page: an element with another one inside of it, so directly below it and further
// in. A list of words and a file of settings have such words too, but not one inside of the other. A line that ends
// with { or a comma belongs to a style sheet.
func elementLines(text string) bool {
	above := -1 // how far in the element of the line above is, or -1
	for _, line := range strings.Split(text, "\n") {
		word := strings.TrimSpace(line)
		if word == "" {
			continue
		}
		in := len(line) - len(strings.TrimLeft(line, " \t"))
		if !elementLine.MatchString(word) || strings.HasSuffix(word, "{") || strings.HasSuffix(word, ",") {
			above = -1
			continue
		}
		if above >= 0 && in > above {
			return true
		}
		above = in
	}
	return false
}

type pageLook struct{ markup, indented, sign bool }

// look says whether a file has markup or a template tag outside of code, or is an indented page, and a sign, which is a place that
// writes a value. A file of code alone, a list of words and a file of data are no pages, whatever their names
// are. The file is read once and not kept.
func (p *PageTemplates) look(file string) pageLook {
	look, known := p.markup[file]
	if !known {
		if e, ok := p.texts.peekBounded(file, maxPageTemplate); ok {
			rest := codeBlock.ReplaceAllString(e.Text, "")
			tag := templateTag.MatchString(rest)
			look = pageLook{markup: tag || pageMarkup.MatchString(rest), sign: tag || pageSign.MatchString(pageBlock.ReplaceAllString(e.Text, ""))}
			if !look.markup && elementLines(rest) {
				look = pageLook{markup: true, indented: true, sign: look.sign || valueTag.MatchString(rest)}
			}
		}
		if p.markup == nil {
			p.markup = map[string]pageLook{}
		}
		p.markup[file] = look
	}
	return look
}

// hasMarks reports a page that has one of the values between marks of its own.
func (p *PageTemplates) hasMarks(file string, values []string) bool {
	return slices.ContainsFunc(values, func(name string) bool {
		key := file + "\x00" + name
		has, known := p.marks[key]
		if !known {
			if e, ok := p.texts.peekBounded(file, maxPageTemplate); ok && strings.Contains(e.Text, name) {
				has = BetweenMarks(pageBlock.ReplaceAllString(e.Text, ""), []string{name})
			}
			if p.marks == nil {
				p.marks = map[string]bool{}
			}
			p.marks[key] = has
		}
		return has
	})
}

// PageUses reports that a shown part of a page uses the name under which a value is handed over.
// A page that never names it does not write it. Some engines put a sign before the name.
func PageUses(templates []analysis.Evidence, name string) bool {
	return slices.ContainsFunc(templates, func(e analysis.Evidence) bool {
		return e.Kind == analysis.TemplateSource && (hasWord(e.ModelText, name) || hasWord(e.ModelText, "$"+name))
	})
}

// ValueOrigins is a set of request values.
type ValueOrigins map[string]bool

// Add puts the value of a dependency into the set.
func (o ValueOrigins) Add(d analysis.Dependency) { o[valueOrigin(d)] = true }

// Has reports a value that is in the set, whole or by a field of it: an output that writes
// post.body stands for the post that the call hands over.
func (o ValueOrigins) Has(d analysis.Dependency) bool {
	origin := valueOrigin(d)
	if o[origin] {
		return true
	}
	for other := range o {
		if strings.HasPrefix(other, origin+" ") {
			return true
		}
	}
	return false
}

// valueOrigin says which request value a dependency starts with: its source, and the fields that are
// read directly from it. A request that a handler gets as a parameter is the one source of all of
// its values, and only the fields tell them apart.
func valueOrigin(d analysis.Dependency) string {
	key := func(e analysis.Evidence) string {
		return fmt.Sprintf("%s:%d-%d", e.Span.File, e.Span.StartByte, e.Span.EndByte)
	}
	out := key(d.Source)
	for _, t := range d.Transfers {
		if t.Kind == "field_projection" {
			out += " " + key(t)
		} else if t.Kind != "value_reference" || out != key(d.Source) {
			break
		}
	}
	return out
}

// PageRecorded returns the origins of the values that another record already has: one of since,
// the records that the call itself made, or one of before for an output of the same page. A value
// gets no second record. An output that an unknown call has at its own place gets the page later
// (settlePageCalls). whole reports a record of this very code, which stands alone: a known render has
// its output already, or the call is another operation, as db.collection('songs').find(filter) is a query
// and no use of the page songs. A render that the reader knows is a render whatever else it does, such
// as reading a layout that the request names. A field without a check is no operation.
func PageRecorded(before, since []analysis.CandidateUse, at analysis.Span, templates []analysis.Evidence, known bool) (origins ValueOrigins, whole bool) {
	origins = ValueOrigins{}
	note := func(u analysis.CandidateUse) {
		for _, d := range u.Dependencies {
			origins.Add(d)
		}
	}
	for _, u := range before {
		if u.Kind == "xss_candidate" && slices.ContainsFunc(templates, func(e analysis.Evidence) bool {
			return e.Kind == analysis.TemplateSource && e.Span.File == u.Sink.Span.File
		}) {
			note(u)
		}
	}
	for _, u := range since {
		output := u.Kind == "xss_candidate"
		whole = whole || u.Sink.Span == at && output == known && u.Kind != "input_validation_candidate"
		// A page call in the arguments has a page of its own, and this one writes its result.
		argument := u.Sink.Kind == analysis.TemplateRender && u.Sink.Span != at && u.Sink.Span.File == at.File && at.StartByte <= u.Sink.Span.StartByte && u.Sink.Span.EndByte <= at.EndByte
		if output && !argument && (known || u.Sink.Span != at) {
			note(u)
		}
	}
	return origins, whole
}

// PageValue is a value on its way to a page, under the name that the page gets it, or "" when that
// is not known. Alone says that the call gets one value by itself, neither by a name nor as a whole
// part of the request: no page can name it. Page is the file that the call handed the value to, when it
// names one itself. Unsettled says that the page may have another value by now (page_maps.go):
// a record with such a value has the gap analysis.PageValueGap. Beside are the names that the code writes
// next to a value without a name, as n in { ...req.query, n }: that value is not certain either when the page
// uses one of them. V is the value of the reader.
type PageValue[V any] struct {
	Name  string
	Value V
	Alone bool
	Page  string

	Unsettled bool
	Beside    []string
	Read      bool // an output that was read writes the name: it has its record, or needs none

	// Of a value that an earlier line gave to the object of the page (Before): the call or the assignment, the
	// object, and the text next to which the name stands inside of other data (SetBy).
	Given  *sitter.Node
	Object PageObject
	Inside string
	// Element: the line writes a key of a map, data['q'] = q, which a call can hand over later (Elements).
	Element bool
}

// Skipped reports an input of the value that gets no record at a page call: another record has it, or the reader knows the render,
// has read its outputs, and the value is the result of a call that was not read, such as a query. No output was read for what an
// earlier line gave, so that is never skipped: view.q = q.trim(); render('list', { rows: find(q) }).
func (h PageValue[V]) Skipped(d analysis.Dependency, recorded ValueOrigins, known bool) bool {
	return h.Given == nil && (recorded.Has(d) || known && slices.ContainsFunc(d.Transfers, func(t analysis.Evidence) bool {
		return t.Kind == "call_argument_dependency"
	}))
}

// ValueNames are the names of values.
func ValueNames[V any](handed []PageValue[V]) (names []string) {
	for _, h := range handed {
		if h.Name != "" {
			names = append(names, h.Name)
		}
	}
	return names
}

// PageSets keeps the values that lines give an object, for a later call that shows the page with it:
// view.assign('q', q), then view.display('list.tpl'), or ctx.state.q = q, then ctx.render('list').
type PageSets[V any] struct{ sets map[string]*objectSets[V] }

type objectSets[V any] struct { // of all objects with the same variable
	list  []pageSet[V]
	index map[setPlace]int // where the list has the value that a line sets under a name
}

type setPlace struct {
	at           uint
	object, name string
}

type pageSet[V any] struct {
	at uint
	PageValue[V]
}

// Add keeps a value that a line gives to an object. h.Given is the call or the assignment. A line that is read again
// replaces its value.
func (s *PageSets[V]) Add(object PageObject, h PageValue[V]) {
	if len(object.Path) == 0 || h.Name == "" {
		return
	}
	if s.sets == nil {
		s.sets = map[string]*objectSets[V]{}
	}
	o := s.sets[object.variable()]
	if o == nil {
		o = &objectSets[V]{index: map[setPlace]int{}}
		s.sets[object.variable()] = o
	}
	h.Object = object
	// view.set('a', a).set('b', b): both calls start at the same place.
	place := setPlace{h.Given.EndByte(), strings.Join(object.Path, "\x00"), h.Name}
	if i, known := o.index[place]; known {
		o.list[i].PageValue = h
		return
	}
	o.index[place] = len(o.list)
	o.list = append(o.list, pageSet[V]{h.Given.StartByte(), h})
}

func (s *PageSets[V]) of(object PageObject) []pageSet[V] {
	if len(object.Path) == 0 || s.sets[object.variable()] == nil {
		return nil
	}
	return s.sets[object.variable()].list
}

// Any reports that Before has a value. Every call on an object asks this, and only the one that
// names a page needs the values, so it looks at the last ones first and makes no list.
func (s *PageSets[V]) Any(object PageObject, since, at uint) bool {
	for _, h := range slices.Backward(s.of(object)) {
		if since <= h.at && h.at < at && object.Near(h.Object.Path) {
			return true
		}
	}
	return false
}

// Has reports that a value was set under one of these names before this place.
func (s *PageSets[V]) Has(object PageObject, since, at uint, names []string) bool {
	return slices.ContainsFunc(s.Before(object, since, at, ""), func(h PageValue[V]) bool { return slices.Contains(names, h.Name) })
}

// SetBy returns the values that a call gives to its object, under every name that the call can mean.
// texts are the fixed texts of the call, handed is what it hands over, and given has for each argument
// its value as it is. page is the file that the call names itself, or "".
//
// assign('user', { name }) and show('error', { message }) look the same, and every library has its own
// rule for them: the first gives its object the value user, the second hands message to a page. A rule
// that chose one of the two lost real pages or mixed two pages, whichever it chose. So both names count,
// and the page keeps the names that it writes. A name inside of the data gets the text in Inside. When that names no
// page, nobody can see whether a later page gets this name, so Before holds the value. A write to a field is
// the same: ctx.state = { q } has the text state.
func SetBy[V any](texts []string, handed []PageValue[V], given [][]PageValue[V], page string) []PageValue[V] {
	out := slices.DeleteFunc(slices.Clone(handed), func(h PageValue[V]) bool { return h.Name == "" })
	one := len(texts) == 1 && len(given) == 1 && ValueName(texts[0])
	for i := range out {
		if out[i].Page = page; one {
			out[i].Inside = texts[0]
		}
	}
	if one {
		for _, h := range given[0] {
			h.Name = texts[0]
			out = append(out, h)
		}
	}
	return out
}

// PageRecord are the values of one record.
type PageRecord[V any] struct {
	Values []PageValue[V]
	Held   bool // the page may have other values by now, and nothing is asked
	// Earlier says that the record is about one value that an earlier line gave. It has no other.
	Earlier bool
}

// PageRecords parts what a page gets into records: one for the values that are certain to arrive, one for each value
// that an earlier line gave, about which the model is asked whether it arrives, and one for the others, which stay in
// Review. An uncertain value once held back a real finding next to it, and an answer about one name once confirmed
// another. A value that is also certain under the same name is left out. asked reports an earlier
// value about which the model can be asked (PageMaps.Asked).
func PageRecords[V any](handed []PageValue[V], templates []analysis.Evidence, deps func(V) []analysis.Dependency, with func(V, func(analysis.Dependency) bool) V, asked func(PageValue[V]) bool) (out []PageRecord[V]) {
	sure, held := PageRecord[V]{}, PageRecord[V]{Held: true}
	certain := map[string]ValueOrigins{}
	var rest []PageValue[V]
	for _, h := range handed {
		h.Unsettled = h.Unsettled || h.Name == "" && slices.ContainsFunc(h.Beside, func(name string) bool { return PageUses(templates, name) })
		if h.Unsettled || h.Given != nil {
			rest = append(rest, h)
			continue
		}
		if !h.Read {
			sure.Values = append(sure.Values, h)
		}
		if certain[h.Name] == nil {
			certain[h.Name] = ValueOrigins{}
		}
		for _, d := range deps(h.Value) {
			certain[h.Name].Add(d)
		}
	}
	var earlier []PageRecord[V] // of too many values the last ones, which are the nearest to the call
	for _, h := range slices.Backward(rest) {
		h.Value = with(h.Value, func(d analysis.Dependency) bool { return !certain[h.Name].Has(d) })
		switch {
		case !h.Unsettled && (!PageUses(templates, h.Name) || len(deps(h.Value)) == 0):
		case h.Unsettled || len(earlier) == maxEarlierValues || !asked(h):
			held.Values = append(held.Values, h)
		default:
			earlier = append(earlier, PageRecord[V]{Values: []PageValue[V]{h}, Earlier: true})
		}
	}
	slices.Reverse(earlier)
	slices.Reverse(held.Values)
	return append(append([]PageRecord[V]{sure}, earlier...), held)
}

// OperationKey names the operation of a record. A function without a route keeps one record for each, and the
// values that a page call is held back for are another question than the ones that are asked: when the answer
// about those is safe, the others still need their record.
func OperationKey(u analysis.CandidateUse) string {
	key := fmt.Sprintf("%s@%s:%d", u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte)
	if slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageValueUnresolved }) {
		key += " held"
	}
	if name, at, ok := analysis.EarlierValue(u); ok {
		key += fmt.Sprintf(" %s@%d-%d", name, at.StartByte, at.EndByte)
	}
	return key
}

// ValueName reports a text that can be the name of a value: user, and not the file user.tpl.
func ValueName(text string) bool { return text != "" && !strings.ContainsAny(text, "./") }

// Before returns the values that lines gave to the object, or to a part of it, before this place and after since, where its
// variable got the object. One that a branch sets counts too: it can reach the page. What an earlier call
// handed to the same page is left out: that call shows the page with the value and has the record. PageRecords gives
// each of them a record of its own.
func (s *PageSets[V]) Before(object PageObject, since, at uint, page string) (out []PageValue[V]) {
	return s.last(object, since, at, func(h PageValue[V]) (PageValue[V], bool) {
		h.Unsettled = h.Unsettled || h.Inside != "" && h.Page == ""
		return h, object.Near(h.Object.Path) && (page == "" || h.Page != page)
	})
}

// Elements returns the values that were written into a map or an array before this place, as data['q'] = q
// does, for the call that hands it over. Settle holds them back: the code mentions the map more than twice.
func (s *PageSets[V]) Elements(object PageObject, since, at uint) (out []PageValue[V]) {
	return s.last(object, since, at, func(h PageValue[V]) (PageValue[V], bool) {
		ok := h.Element && slices.Equal(h.Object.Path, object.Path)
		h.Given = nil // the call hands the map over now
		return h, ok
	})
}

func (s *PageSets[V]) last(object PageObject, since, at uint, keep func(PageValue[V]) (PageValue[V], bool)) (out []PageValue[V]) {
	count := map[string]int{}
	for _, set := range slices.Backward(s.of(object)) {
		if since > set.at || set.at >= at || count[set.Name] == maxValuesOfName {
			continue
		}
		if h, ok := keep(set.PageValue); ok {
			count[h.Name]++
			out = append(out, h)
		}
	}
	slices.Reverse(out)
	return out
}
