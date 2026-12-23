package parse

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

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
//   - ask ScopeValues for what made an object. Keep in PageSets what each call on it can set, by
//     SetBy, and Note the call, also one that names a page or hands over no request value. Do not
//     decide which value a page gets: libraries differ, and the decision step is asked;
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

// PageSetKind and PageSetOtherKind are the kinds of the evidence of the calls on the object of a page
// before the call that shows it, in the order of the code. The first hands over a request value, the
// other none. They say what the lines hold, and not which value the page gets.
const (
	PageSetKind      = "page_value_set"
	PageSetOtherKind = "page_value_other"
	// PageNameKind is a name that the page writes and that a call gives a request value. Its text is
	// the name, and its place is the call that shows the page.
	PageNameKind = "page_value_name"
)

// The last calls decide what a page gets, so of each name only the last ones count. A page can have
// many names, each set once.
const (
	maxCallsOfName  = 5  // the calls of one name that a request lists
	maxPageCalls    = 60 // all calls that a request lists
	maxValuesOfName = 20 // the request values of one name that a record has
)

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

// CanNamePage reports a text that can be the name of a page. It reads nothing.
func CanNamePage(texts []string) bool {
	return slices.ContainsFunc(texts, func(text string) bool { return PageNames(text) != nil })
}

// CalledPage is the page that the texts of a call name.
type CalledPage struct {
	Search PageSearch
	Page   analysis.Evidence
	Folder string // the template folder in which the page has its name
}

// Writes reports a call whose one fixed text is a name that this page uses: with('user', user) on the
// object of a page that writes user sets a value, also when another page is called user.
func (p CalledPage) Writes(texts []string) bool {
	return len(texts) == 1 && ValueName(texts[0]) && (hasWord(p.Page.Text, texts[0]) || hasWord(p.Page.Text, "$"+texts[0]))
}

// NamesPage reports texts that name one page. It keeps no source, so a reader can ask it for
// every call of a project.
func (p *PageTemplates) NamesPage(in PageSearch, texts []string) bool {
	file, _ := p.calledFile(in, texts)
	return file != ""
}

// Called returns the one page that the texts of a call name. The file of the call is no page of
// its own call, and a file without markup is none. Two texts that each name a page give nothing:
// the source of the wrong page would answer the question about this one.
func (p *PageTemplates) Called(in PageSearch, texts []string) (CalledPage, bool) {
	file, name := p.calledFile(in, texts)
	if file == "" {
		return CalledPage{}, false
	}
	page, ok := p.texts.ReadBounded(file, maxPageTemplate)
	return CalledPage{Search: in, Page: page, Folder: PageFolder(file, name)}, ok
}

func (p *PageTemplates) calledFile(in PageSearch, texts []string) (file, name string) {
	for _, text := range texts {
		for _, candidate := range PageNames(text) {
			files := slices.DeleteFunc(slices.Clone(p.calledFiles(in, candidate)), func(f string) bool { return f == in.From })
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
// songs/show.blade.php), and the file has to look like a page.
func (p *PageTemplates) calledFiles(in PageSearch, name string) []string {
	key := pageKey{in.Top, "", name, TestFile(in.From)}
	if known, ok := p.called[key]; ok {
		return known
	}
	if p.stems == nil { // a reader asks for every call with a text, so the files have an index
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
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	var fits, pages []string
	for _, file := range p.stems[path.Base(name)] {
		if in.Top != "" && in.Top != "." && !strings.HasPrefix(file, in.Top+"/") || !key.tests && TestFile(file) || pageStem(file, name) == "" {
			continue
		}
		fits = append(fits, file)
	}
	if len(fits) <= maxPageCandidates { // a name of so many files means no one of them
		for _, file := range fits {
			if p.isPage(file, strings.HasSuffix("/"+file, "/"+name)) {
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

type pageLook struct{ markup, sign bool }

// isPage reports a file with markup or a template tag outside of code. A file of code alone, a
// list of words and a file of data are no pages, whatever their names are. When the call does not
// give the extension (whole), the file also needs a place that writes a value: 'settings' is a key
// before it is the file settings.xml. The file is read once and not kept.
func (p *PageTemplates) isPage(file string, whole bool) bool {
	look, known := p.markup[file]
	if !known {
		if e, ok := p.texts.peekBounded(file, maxPageTemplate); ok {
			rest := codeBlock.ReplaceAllString(e.Text, "")
			tag := templateTag.MatchString(rest)
			look = pageLook{markup: tag || pageMarkup.MatchString(rest), sign: tag || pageSign.MatchString(pageBlock.ReplaceAllString(e.Text, ""))}
		}
		if p.markup == nil {
			p.markup = map[string]pageLook{}
		}
		p.markup[file] = look
	}
	return look.markup && (whole || look.sign)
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
// names one itself. V is the value of the reader.
type PageValue[V any] struct {
	Name  string
	Value V
	Alone bool
	Page  string
}

// PageSets keeps the values that calls set on an object, for a later call on the same object that
// names the page: view.assign('q', q), then view.display('list.tpl').
type PageSets[V any] struct{ sets map[string]*objectSets[V] }

type objectSets[V any] struct {
	calls []pageNote
	list  []pageSet[V]
	index map[setPlace]int // where the list has the value that a call sets under a name
}

type pageNote struct {
	at   uint
	code analysis.Evidence
}

type setPlace struct {
	at   uint
	name string
}

type pageSet[V any] struct {
	at uint
	PageValue[V]
}

// Add keeps a value that the call at this place sets. object says which object it is, and in which
// function and entry. A call that is read again replaces its value.
func (s *PageSets[V]) Add(object string, at uint, h PageValue[V]) {
	if s.sets == nil {
		s.sets = map[string]*objectSets[V]{}
	}
	o := s.sets[object]
	if o == nil {
		o = &objectSets[V]{index: map[setPlace]int{}}
		s.sets[object] = o
	}
	place := setPlace{at, h.Name}
	if i, known := o.index[place]; known {
		o.list[i].Value = h.Value
		return
	}
	o.index[place] = len(o.list)
	o.list = append(o.list, pageSet[V]{at, h})
}

// Any reports that Before has a value. Every call on an object asks this, and only the one that
// names a page needs the values, so it looks at the last ones first and makes no list.
func (s *PageSets[V]) Any(object string, since, at uint) bool {
	if o := s.sets[object]; o != nil {
		for _, h := range slices.Backward(o.list) {
			if since <= h.at && h.at < at {
				return true
			}
		}
	}
	return false
}

// SetBy returns the values that a call gives to its object, under every name that the call can mean.
// texts are the fixed texts of the call, handed is what it hands over, and given are the same values
// with their arguments as they are. page is the file that the call names itself, or "".
//
// assign('user', { name }) and show('error', { message }) look the same, and every library has its own
// rule for them: the first gives its object the value user, the second hands message to a page. A rule
// that chose one of the two lost real pages or mixed two pages, whichever it chose. So both names count,
// the page keeps the names that it writes, and the decision step is asked which value the page has: it
// gets the calls in their order (Note) and the source.
func SetBy[V any](texts []string, handed []PageValue[V], given []V, page string) []PageValue[V] {
	out := slices.DeleteFunc(slices.Clone(handed), func(h PageValue[V]) bool { return h.Name == "" })
	for i := range out {
		out[i].Page = page
	}
	if len(texts) == 1 && len(given) == 1 && ValueName(texts[0]) {
		out = append(out, PageValue[V]{Name: texts[0], Value: given[0]})
	}
	return out
}

// ValueName reports a text that can be the name of a value: user, and not the file user.tpl.
func ValueName(text string) bool { return text != "" && !strings.ContainsAny(text, "./") }

// Note keeps the code of a call on an object, for the decision step: PageSetKind when the call hands
// over a request value, else PageSetOtherKind. The calls before the first request value are left out,
// because nothing that they give can replace one.
func (s *PageSets[V]) Note(object string, at uint, code analysis.Evidence) {
	o := s.sets[object]
	if o == nil {
		return
	}
	note := pageNote{at, code}
	for i, c := range slices.Backward(o.calls) { // a call that is read again is one of the last
		if c.at == at {
			o.calls[i] = note
			return
		}
	}
	o.calls = append(o.calls, note)
}

// Calls returns the noted calls between since and at whose code has one of the names, in the order of
// the code, and then the names. Of each name it has the last calls and the last one that hands over a
// request value. It is empty when no call hands one over. show is the call that shows the page.
func (s *PageSets[V]) Calls(object string, since, at uint, names []string, show analysis.Evidence) (out []analysis.Evidence) {
	if s.sets[object] == nil {
		return nil
	}
	names = slices.Compact(slices.Sorted(slices.Values(names)))
	listed, given := map[string]int{}, map[string]bool{}
	for _, c := range slices.Backward(s.sets[object].calls) {
		if c.at < since || c.at >= at || len(out) == maxPageCalls {
			continue
		}
		wanted := false
		for _, n := range names {
			if !hasWord(c.code.Text, n) && !hasWord(c.code.Text, "$"+n) {
				continue
			}
			first := c.code.Kind == PageSetKind && !given[n]
			if first || listed[n] < maxCallsOfName {
				listed[n]++
				if first {
					given[n] = true
				}
				wanted = true
			}
		}
		if wanted {
			out = append(out, c.code)
		}
	}
	if len(given) == 0 {
		return nil
	}
	slices.Reverse(out)
	for _, name := range names {
		show.Kind, show.Text, show.ModelText = PageNameKind, name, name
		out = append(out, show)
	}
	return out
}

// Before returns the values that were set on the object before this place and after since, where its
// variable got the object. One that a branch sets counts too: it can reach the page. What an earlier call
// handed to the same page is left out: that call shows the page with the value and has the record.
func (s *PageSets[V]) Before(object string, since, at uint, page string) (out []PageValue[V]) {
	if s.sets[object] == nil {
		return nil
	}
	count := map[string]int{}
	for _, h := range slices.Backward(s.sets[object].list) {
		if since <= h.at && h.at < at && (page == "" || h.Page != page) && count[h.Name] < maxValuesOfName {
			count[h.Name]++
			out = append(out, h.PageValue)
		}
	}
	slices.Reverse(out)
	return out
}
