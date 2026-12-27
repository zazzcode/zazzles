package parse

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestPageNames: what can name a page, and what it can mean.
func TestPageNames(t *testing.T) {
	for text, want := range map[string]string{
		"show": "show", "a/b.html": "a/b.html", "pkg:a/b.pt": "a/b.pt", "list.tpl": "list.tpl list/tpl", "songs.show": "songs.show songs/show",
		"@Shop/a.twig": "@Shop/a.twig", " show ": "show", "_part": "_part", "user-list": "user-list",
		"/login": "", "https://a.example/x": "", "no page here": "", "<b>x</b>": "", "x": "", "": "", "12.50": "", "./a/b.html": "a/b.html", "user:profile": "", "pkg:a/b": "", "a?b=1": "", "../secret": "", "a/../b": "a/../b",
		strings.Repeat("a", maxPageName+1): "",
	} {
		if got := strings.Join(PageNames(text), " "); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// TestCalledPage: the one page that the texts of a call name, or none. A file is a page when it
// has markup or a tag outside of code.
func TestCalledPage(t *testing.T) {
	for name, tt := range map[string]struct{ files, from, top, texts, want string }{
		"a name":                       {files: "web/list.html", from: "app.x", texts: "list", want: "web/list.html web"},
		"a folder in the name":         {files: "web/a/list.html web/list.mst", from: "app.x", texts: "a/list.html", want: "web/a/list.html web"},
		"folders by dots":              {files: "web/songs/show.blade.php", from: "app.x", texts: "songs.show", want: "web/songs/show.blade.php web"},
		"the literal name is first":    {files: "web/songs.show web/songs/show.tpl", from: "app.x", texts: "songs.show", want: "web/songs.show web"},
		"a package before the name":    {files: "site/templates/slot.pt", from: "site/views.x", texts: "site:templates/slot.pt", want: "site/templates/slot.pt site"},
		"two extensions":               {files: "web/show.html.twig", from: "app.x", texts: "show", want: "web/show.html.twig web"},
		"a middle extension":           {files: "web/show.html.twig", from: "app.x", texts: "show.html", want: "web/show.html.twig web"},
		"another text is no name":      {files: "web/list.html", from: "app.x", texts: "list|Our list of things", want: "web/list.html web"},
		"another text names no file":   {files: "web/list.html", from: "app.x", texts: "title|list", want: "web/list.html web"},
		"the same page twice":          {files: "web/list.html", from: "app.x", texts: "list|list.html", want: "web/list.html web"},
		"two texts with a page":        {files: "web/list.html web/title.html", from: "app.x", texts: "title|list"},
		"two files of the name":        {files: "web/list.mst mail/list.mst", from: "app.x", texts: "list"},
		"plain HTML beside a page":     {files: "public/list.html=plain web/list.mst", from: "app.x", texts: "list", want: "web/list.mst web"},
		"a part of a name":             {files: "web/playlist.html", from: "app.x", texts: "list"},
		"the calling file":             {files: "list.php", from: "list.php", texts: "list"},
		"a page beside the caller":     {files: "list.php web/list.php", from: "list.php", texts: "list", want: "web/list.php web"},
		"another application":          {files: "other/web/list.html", from: "shop/app.x", top: "shop", texts: "list"},
		"a page of a test":             {files: "tests/web/list.html", from: "app.x", texts: "list"},
		"a page of a test from a test": {files: "tests/web/list.html", from: "tests/app.x", texts: "list", want: "tests/web/list.html tests/web"},
		"a list of words":              {files: "data/list.txt=words", from: "app.x", texts: "list"},
		"code alone":                   {files: "lib/list.php=code", from: "app.x", texts: "list"},
		"data under a key":             {files: "conf/settings.xml=data", from: "app.x", texts: "settings"},
		"a fixed page under a key":     {files: "public/help.html=plain", from: "app.x", texts: "help"},
		"a fixed page with a style":    {files: "public/help.html=style", from: "app.x", texts: "help"},
		"a fixed page by its file":     {files: "public/help.html=plain", from: "app.x", texts: "help.html", want: "public/help.html public"},
		"a page of attributes":         {files: "web/slot.pt=attribute", from: "app.x", texts: "slot", want: "web/slot.pt web"},
		"a page with code":             {files: "web/list.phtml=mixed", from: "app.x", texts: "list", want: "web/list.phtml web"},
		"a program with markup":        {files: "web/list.jsx", from: "app.x", texts: "list"},
		"a page and a program":         {files: "web/list.jsx web/list.html", from: "app.x", texts: "list"},
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{}
			for _, f := range strings.Fields(tt.files) {
				file, kind, _ := strings.Cut(f, "=")
				files[file] = map[string]string{"": "<p>{{ q }}</p>", "plain": "<p>Hello</p>", "style": "<style>p{color:red}</style><p>Hello</p><script>go({a:1})</script>", "words": "one\ntwo", "data": "<a><name>x</name></a>", "attribute": `<p tal:content="q">x</p>`, "mixed": "<p><?= $q ?></p>", "code": "<?php $a = '<p>' . f($q) . '</p>';"}[kind]
			}
			if tt.top == "" {
				tt.top = "."
			}
			pages, in, texts := pagesOf(t, files), PageSearch{From: tt.from, Top: tt.top}, strings.Split(tt.texts, "|")
			page, ok := pages.Called(in, CallNames{Texts: texts}, nil)
			got := strings.TrimSpace(page.Page.Span.File + " " + page.Folder)
			if got != tt.want || ok != (tt.want != "") || pages.NamesPage(in, texts) != ok {
				t.Errorf("%q %v, want %q", got, ok, tt.want)
			}
		})
	}
}

// TestGuessedPage: a style sheet, a program and a text can look like a page without tags or with marks of its own. Such a
// file is a page only when the call names no other one, in any of its texts.
func TestGuessedPage(t *testing.T) {
	page, marks := "<p>{{ q }}</p>", "<p>[[q]]</p>"
	style, code := "gap = 10px\nul\n  li\n    margin gap\n", "main = ->\n  form = document.forms[0]\n  if form\n    a = 1\n"
	for name, tt := range map[string]struct {
		files map[string]string
		names CallNames
		want  string
	}{
		"beside a style sheet":    {map[string]string{"web/card.mst": page, "css/card.styl": style}, CallNames{Texts: []string{"card"}}, "web/card.mst"},
		"beside a program":        {map[string]string{"web/card.mst": page, "src/card.coffee": code}, CallNames{Texts: []string{"card"}}, "web/card.mst"},
		"beside marks":            {map[string]string{"web/card.mst": page, "docs/card.html": marks}, CallNames{Texts: []string{"card"}}, "web/card.mst"},
		"in another text":         {map[string]string{"web/card.mst": page, "css/main.styl": style}, CallNames{Texts: []string{"main", "card"}}, "web/card.mst"},
		"in the options":          {map[string]string{"web/card.mst": page, "css/main.styl": style}, CallNames{Texts: []string{"main"}, Options: []string{"card"}}, "web/card.mst"},
		"alone":                   {map[string]string{"web/card.pug": "ul\n  li= q\n"}, CallNames{Texts: []string{"card"}}, "web/card.pug"},
		"marks alone":             {map[string]string{"web/card.html": marks}, CallNames{Texts: []string{"card"}}, "web/card.html"},
		"two of them":             {map[string]string{"web/card.html": marks, "old/card.pug": "ul\n  li= q\n"}, CallNames{Texts: []string{"card"}}, ""},
		"followed before options": {map[string]string{"web/card.mst": page, "web/main.mst": page}, CallNames{Followed: []PageName{{Text: "card"}}, Options: []string{"main"}}, "web/card.mst"},
		"in the call before both": {map[string]string{"web/card.mst": page, "web/main.mst": page}, CallNames{Texts: []string{"main"}, Followed: []PageName{{Text: "card"}}}, "web/main.mst"},
	} {
		pages, in := pagesOf(t, tt.files), PageSearch{From: "a.x", Top: "."}
		if other, ok := pages.Called(in, tt.names, []string{"other"}); ok && other.Page.Text == marks {
			t.Errorf("%s: a page with marks for another value", name)
		}
		got, _ := pages.Called(in, tt.names, []string{"q"})
		if got.Page.Span.File != tt.want {
			t.Errorf("%s: %q, want %q", name, got.Page.Span.File, tt.want)
		}
	}
}

// TestCalledPageOfManyFiles: a name of very many files means none of them, and they are not read.
func TestCalledPageOfManyFiles(t *testing.T) {
	files := map[string]string{}
	for i := range maxPageCandidates + 1 {
		files["d"+strings.Repeat("x", i)+"/index.html"] = "<p>Hello</p>"
	}
	files["web/index.mst"] = "<p>{{ q }}</p>"
	pages := pagesOf(t, files)
	if _, ok := pages.Called(PageSearch{From: "a.x", Top: "."}, CallNames{Texts: []string{"index"}}, nil); ok || len(pages.markup) > 0 {
		t.Errorf("%v, %d files read", ok, len(pages.markup))
	}
}

// TestPartWithFoldersByDots: a page shows the parts that it names in the way that calls do.
func TestPartWithFoldersByDots(t *testing.T) {
	pages := pagesOf(t, map[string]string{"web/songs/show.blade.php": "@extends('layouts.app')\n<p>{!! $q !!}</p>", "web/layouts/app.blade.php": "<body>{!! $title !!}</body>"})
	in := PageSearch{From: "app.x", Top: "."}
	page, ok := pages.Called(in, CallNames{Texts: []string{"songs.show"}}, nil)
	if !ok {
		t.Fatal("no page")
	}
	var files []string
	for _, e := range pages.Source(in, page.Folder, page.Page, []string{"q"}) {
		files = append(files, e.Span.File)
	}
	if !slices.Equal(files, []string{"web/songs/show.blade.php", "web/layouts/app.blade.php"}) {
		t.Error(files)
	}
}

func TestPageUses(t *testing.T) {
	part := func(kind, text string) analysis.Evidence { return analysis.Evidence{Kind: kind, ModelText: text} }
	shown := []analysis.Evidence{part(analysis.TemplateSource, "<p>{{ q }}</p>"), part(analysis.TemplateSource, "{$cake} ${beds}"), part(analysis.TemplateSetting, "autoescape")}
	for name, want := range map[string]bool{"q": true, "cake": true, "beds": true, "bed": false, "autoescape": false} {
		if PageUses(shown, name) != want {
			t.Errorf("%q: %v", name, !want)
		}
	}
}

// TestPageRecorded: the values of the records that the call made, and of the outputs of the page.
func TestPageRecorded(t *testing.T) {
	span := func(file string, line int) analysis.Span {
		return analysis.Span{File: file, StartLine: line, StartByte: line}
	}
	origin := func(line int) string {
		return valueOrigin(analysis.Dependency{Source: analysis.Evidence{Span: span("app.x", line)}})
	}
	use := func(kind, file string, line, source int) analysis.CandidateUse {
		return analysis.CandidateUse{Kind: kind, Sink: analysis.Evidence{Span: span(file, line)}, Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Span: span("app.x", source)}}}}
	}
	page := []analysis.Evidence{{Kind: analysis.TemplateSource, Span: span("p.html", 1)}, {Kind: analysis.TemplateSetting, Span: span("set.x", 1)}}
	before := []analysis.CandidateUse{use("xss_candidate", "p.html", 3, 1), use("xss_candidate", "other.html", 3, 2), use("xss_candidate", "set.x", 3, 3), use("sql_query_candidate", "p.html", 3, 4)}
	since := []analysis.CandidateUse{use("xss_candidate", "helper.x", 9, 5), use("sql_query_candidate", "app.x", 8, 6)}
	origins, whole := PageRecorded(before, since, span("app.x", 9), page, false)
	if len(origins) != 2 || !origins[origin(1)] || !origins[origin(5)] || whole {
		t.Errorf("%v %v", origins, whole)
	}
	if origins, whole = PageRecorded(nil, since, span("helper.x", 9), page, false); whole || len(origins) > 0 {
		t.Error("the output of an unknown call hides its page")
	}
	if _, whole = PageRecorded(before, since, span("helper.x", 9), page, true); !whole {
		t.Error("a record of the very call is not seen")
	}
	if _, whole = PageRecorded(nil, []analysis.CandidateUse{use("nosql_query_candidate", "app.x", 9, 1)}, span("app.x", 9), page, false); !whole {
		t.Error("a query is a page call too")
	}
	if _, whole = PageRecorded(nil, []analysis.CandidateUse{use("path_traversal_candidate", "app.x", 9, 1)}, span("app.x", 9), page, true); whole {
		t.Error("a known render that also reads a file is no render")
	}
	if _, whole = PageRecorded(nil, []analysis.CandidateUse{use("input_validation_candidate", "app.x", 9, 1)}, span("app.x", 9), page, false); whole {
		t.Error("a field without a check hides the page call")
	}
}

// TestValueOrigin: two fields of one request are two values, and one value stays the same on its way.
func TestValueOrigin(t *testing.T) {
	step := func(kind string, at int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Span: analysis.Span{File: "a.x", StartByte: at, EndByte: at + 1}}
	}
	value := func(source int, steps ...analysis.Evidence) string {
		return valueOrigin(analysis.Dependency{Source: step("input_source", source), Transfers: steps})
	}
	q := value(1, step("value_reference", 10), step("field_projection", 11))
	if q == value(1, step("value_reference", 20), step("field_projection", 21)) {
		t.Error("two fields are one value")
	}
	if q != value(1, step("value_reference", 10), step("field_projection", 11), step("assignment", 30), step("field_projection", 31)) || q != value(1, step("field_projection", 11), step("value_reference", 40), step("field_projection", 41)) {
		t.Error("a later use is another value")
	}
	if value(1) != value(1, step("assignment", 5)) || value(1) == value(2) {
		t.Error("a source without a field is not itself")
	}
	post, body := analysis.Dependency{Source: step("db", 1)}, analysis.Dependency{Source: step("db", 1), Transfers: []analysis.Evidence{step("field_projection", 50)}}
	field, whole := ValueOrigins{}, ValueOrigins{}
	field.Add(body)
	whole.Add(post)
	if !field.Has(post) || !field.Has(body) || field.Has(analysis.Dependency{Source: step("db", 9)}) {
		t.Error("an output of a field does not stand for its value")
	}
	if whole.Has(body) {
		t.Error("a whole object stands for a field that the call hands over by itself")
	}
}

// TestPageSets: what was set before a place, on one object or a part of it. A call that is read twice counts once.
func TestPageSets(t *testing.T) {
	var s PageSets[string]
	object := func(path string) PageObject { return PageObject{Path: strings.Split(path, ".")} }
	add := func(path string, at int, h PageValue[string]) {
		h.Given = aCallAt(t, at)
		s.Add(object(path), h)
	}
	names := func(path string, since, at uint, page string) (out string) {
		for _, h := range s.Before(object(path), since, at, page) {
			out += h.Name + "=" + h.Value
			if h.Unsettled {
				out += "?"
			}
			out += " "
		}
		if s.Any(object(path), since, at) != (len(s.Before(object(path), since, at, "")) > 0) {
			t.Errorf("Any and Before differ for %s before %d", path, at)
		}
		return strings.TrimSpace(out)
	}
	add("a.state", 10, PageValue[string]{Name: "q", Value: "old"})
	add("a.state", 10, PageValue[string]{Name: "q", Value: "new"})
	add("a.log", 12, PageValue[string]{Name: "l", Value: "log"})
	add("a", 20, PageValue[string]{Name: "r", Value: "late", Inside: "user"})
	add("b", 5, PageValue[string]{Name: "q", Value: "other"})
	add("d", 5, PageValue[string]{Name: "q", Value: "shown", Page: "web/list.tpl", Inside: "list"})
	for i, tt := range []struct {
		path      string
		since, at uint
		page      string
		want      string
	}{
		{"a", 0, 15, "", "q=new l=log"}, {"a.state", 0, 15, "", "q=new"}, {"a.state.more", 0, 15, "", "q=new"}, {"a.view", 0, 15, "", ""},
		{"a.state", 0, 30, "", "q=new r=late?"}, {"a", 0, 10, "", ""}, {"a", 15, 30, "", "r=late?"}, {"a", 21, 30, "", ""}, {"c", 0, 30, "", ""},
		{"d", 0, 10, "web/list.tpl", ""}, {"d", 0, 10, "web/form.tpl", "q=shown"},
	} {
		if got := names(tt.path, tt.since, tt.at, tt.page); got != tt.want {
			t.Errorf("%d %s: %q, want %q", i, tt.path, got, tt.want)
		}
	}
	add("m", 5, PageValue[string]{Name: "q", Value: "key", Element: true})
	add("m", 6, PageValue[string]{Name: "r", Value: "field"})
	if got := s.Elements(object("m"), 0, 10); len(got) != 1 || got[0].Name != "q" || got[0].Given != nil || len(s.Elements(object("m.q"), 0, 10)) != 0 {
		t.Errorf("elements of a map: %v", got)
	}
}

// aCallAt is a statement that starts at a place.
func aCallAt(t *testing.T, at int) *sitter.Node {
	t.Helper()
	parser, err := OpenParser(js.Language())
	if err != nil {
		t.Fatal(err)
	}
	tree := parser.Parse([]byte(strings.Repeat(" ", at)+"set();"), nil)
	parser.Close()
	t.Cleanup(tree.Close)
	return tree.RootNode().NamedChild(0)
}

// TestJoinedPage: the fixed parts of a path that code puts together. A message or a key is no path.
func TestJoinedPage(t *testing.T) {
	for parts, want := range map[string]string{"web|list.ejs": "web/list.ejs", "/web/list.ejs": "web/list.ejs", "..|web/list.ejs": "web/list.ejs", "list": "", "": ""} {
		if got := JoinedPage(strings.Split(parts, "|")); got != want {
			t.Errorf("%q: %q, want %q", parts, got, want)
		}
	}
}

// TestSettlePageCalls: a value whose page call ends in another output has one record, that of the
// output, with the page. The page call keeps what no output has.
func TestSettlePageCalls(t *testing.T) {
	at := func(kind string, line int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Span: analysis.Span{File: "app.x", StartLine: line, StartByte: line, EndByte: line + 1}}
	}
	value := func(source int, through ...int) analysis.Dependency {
		d := analysis.Dependency{Source: at("input_source", source)}
		for _, line := range through {
			d.Transfers = append(d.Transfers, at("call_argument_dependency", line))
		}
		return d
	}
	page := analysis.Evidence{Kind: analysis.TemplateSource, Span: analysis.Span{File: "list.html"}}
	call := func(values ...analysis.Dependency) analysis.CandidateUse {
		return analysis.CandidateUse{ID: "call", Kind: "xss_candidate", EntryID: "e", Sink: at(analysis.TemplateRender, 9), Dependencies: values, XSS: &analysis.XSSFacts{ContentType: "unknown", Protection: "unknown"}, Context: []analysis.Evidence{page, at("handler", 1)}}
	}
	output := func(entry, content, protection string, values ...analysis.Dependency) analysis.CandidateUse {
		return analysis.CandidateUse{ID: "output", Kind: "xss_candidate", EntryID: entry, Sink: at("html_response", 10), Dependencies: values, XSS: &analysis.XSSFacts{ContentType: content, Protection: protection}}
	}
	second := call(value(2))
	second.Sink, second.Context = at(analysis.TemplateRender, 8), []analysis.Evidence{{Kind: analysis.TemplateSource, Span: analysis.Span{File: "head.html"}}, at(PageCallKind, 7)}
	shows := call(value(1, 9))
	shows.ID, shows.Sink = "shows", at(analysis.TemplateRender, 12)
	other := shows
	other.Context = second.Context
	known := call(value(1))
	known.XSS = &analysis.XSSFacts{ContentType: "text/html", Protection: "unknown"}
	cut := call(value(1))
	cut.Gaps = []analysis.Gap{{Kind: analysis.PageSetupCut}}
	earlier := call(value(1), value(2))
	earlier.Gaps = []analysis.Gap{analysis.PageValueGap(analysis.Span{})}
	one := call(value(1))
	one.Context = append(one.Context, analysis.Evidence{Kind: analysis.PageValueName, Text: "q"})
	own := output("e", "text/html", "unknown", value(1, 9))
	own.Context = []analysis.Evidence{{Kind: analysis.TemplateSource, Span: analysis.Span{File: "layout.html"}}}
	for name, tt := range map[string]struct {
		uses []analysis.CandidateUse
		want string // the records, with the number of values and of pages
	}{
		"one value":                    {[]analysis.CandidateUse{call(value(1)), output("e", "text/html", "unknown", value(1, 9))}, "output 1 1"},
		"a known render":               {[]analysis.CandidateUse{known, output("e", "text/html", "unknown", value(1, 9))}, "output 1 1"},
		"a value of its own":           {[]analysis.CandidateUse{call(value(1), value(2)), output("e", "text/html", "unknown", value(1, 9))}, "call 1 1, output 1 1"},
		"past the call":                {[]analysis.CandidateUse{call(value(1)), output("e", "text/html", "unknown", value(1, 5))}, "call 1 1, output 1 0"},
		"another entry":                {[]analysis.CandidateUse{call(value(1)), output("f", "text/html", "unknown", value(1, 9))}, "call 1 1, output 1 0"},
		"an unknown content type":      {[]analysis.CandidateUse{call(value(1)), output("e", "unknown", "unknown", value(1, 9))}, "call 1 1, output 1 0"},
		"an output that escapes it":    {[]analysis.CandidateUse{call(value(1)), output("e", "text/html", "encoded", value(1, 9))}, "output 1 0"},
		"a page in a page":             {[]analysis.CandidateUse{call(value(1)), own}, "call 1 1, output 1 1"},
		"two calls, one output":        {[]analysis.CandidateUse{second, call(value(1)), output("e", "text/html", "unknown", value(1, 9), value(2, 8))}, "output 2 2"},
		"set, then shown":              {[]analysis.CandidateUse{call(value(1)), shows}, "shows 1 1"},
		"into another page":            {[]analysis.CandidateUse{call(value(1)), other}, "call 1 1, shows 1 1"},
		"a value set earlier":          {[]analysis.CandidateUse{earlier, output("e", "text/html", "unknown", value(1, 9))}, "call 1 1, output 1 0"},
		"one value set earlier":        {[]analysis.CandidateUse{one, output("e", "text/html", "unknown", value(1, 9))}, "call 1 1, output 1 0"},
		"set earlier, and handed over": {[]analysis.CandidateUse{one, call(value(2)), output("e", "text/html", "unknown", value(1, 9), value(2, 9))}, "call 1 1, call 1 1, output 2 0"},
		"a page that was cut":          {[]analysis.CandidateUse{cut, output("e", "text/html", "unknown", value(1, 9))}, "output 1 0"},
	} {
		report := &analysis.AnalysisReport{Uses: tt.uses}
		settlePageCalls(report)
		var got []string
		for _, u := range report.Uses {
			pages := 0
			if name == "set, then shown" && len(u.Context) != 2 {
				t.Errorf("the later call got evidence of the first: %+v", u.Context)
			}
			if name == "two calls, one output" {
				var by []int
				for _, e := range u.Context {
					if e.Kind == PageCallKind {
						by = append(by, e.Span.StartLine)
					}
				}
				if !slices.Equal(by, []int{7, 9}) {
					t.Errorf("the code that names the pages: %v", by)
				}
			}
			for _, e := range u.Context {
				if name == "a known render" && e.Kind == PageCallKind {
					t.Error("a known render is asked whether it is one")
				}
				if e.Kind == analysis.TemplateSource {
					pages++
				}
				if u.ID == "output" && e.Kind == "handler" {
					t.Errorf("%s: the output got evidence that is not about the page", name)
				}
			}
			got = append(got, fmt.Sprintf("%s %d %d", u.ID, len(u.Dependencies), pages))
		}
		if strings.Join(got, ", ") != tt.want {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

// TestSetBy: a call gives its object a value under the name in its text and under the names inside.
// Both count, also when the call names a page: the rule does not choose.
func TestSetBy(t *testing.T) {
	inside := []PageValue[string]{{Name: "name", Value: "n"}}
	for name, tt := range map[string]struct {
		texts  []string
		handed []PageValue[string]
		given  []string
		want   string
	}{
		"a value with its name":     {[]string{"q"}, []PageValue[string]{{Value: "v", Alone: true}}, []string{"v"}, "q=v"},
		"a parameter with its name": {[]string{"q"}, nil, []string{"v"}, "q=v"},
		"a name and data":           {[]string{"user"}, inside, []string{"all"}, "name=n user=all"},
		"a file and data":           {[]string{"user.tpl"}, inside, []string{"all"}, "name=n"},
		"a path and data":           {[]string{"a/user"}, inside, []string{"all"}, "name=n"},
		"a name and two values":     {[]string{"user"}, inside, []string{"all", "more"}, "name=n"},
		"two texts":                 {[]string{"user", "html"}, inside, []string{"all"}, "name=n"},
		"data without a text":       {nil, inside, []string{"all"}, "name=n"},
	} {
		var got []string
		var given [][]PageValue[string]
		for _, v := range tt.given {
			given = append(given, []PageValue[string]{{Value: v}})
		}
		for _, h := range SetBy(tt.texts, tt.handed, given, "web/x.tpl") {
			got = append(got, h.Name+"="+h.Value)
			if (h.Page == "") != (h.Value == "all" || h.Value == "v") {
				t.Errorf("%s: %s is handed to %q", name, h.Name, h.Page) // the value of the name goes to no page yet
			}
		}
		if strings.Join(got, " ") != tt.want {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

// TestElements: a map hands over the last values that lines wrote under each name. Settle says which are certain.
func TestElements(t *testing.T) {
	var s PageSets[string]
	many := PageObject{Path: []string{"many"}}
	s.Add(many, PageValue[string]{Name: "n", Value: "n", Given: aCallAt(t, 5), Element: true})
	for i := range maxValuesOfName + 5 {
		s.Add(many, PageValue[string]{Name: "q", Value: fmt.Sprint(i), Given: aCallAt(t, i+10), Element: true})
	}
	got := s.Elements(many, 0, 99)
	if len(got) != maxValuesOfName+1 || got[len(got)-1].Value != fmt.Sprint(maxValuesOfName+4) || got[0].Unsettled {
		t.Errorf("%v", got)
	}
	if s.Elements(PageObject{Path: []string{"other"}}, 0, 50) != nil || len(s.Elements(many, 30, 32)) != 2 {
		t.Error("another map, or lines outside of the range")
	}
}

// TestPageRecords: an uncertain value does not hold back a certain one next to it, one that is certain under the same
// name gets no second record, and each value of an earlier line has a record of its own.
func TestPageRecords(t *testing.T) {
	at := func(line int) analysis.Dependency {
		return analysis.Dependency{Source: analysis.Evidence{Span: analysis.Span{File: "a", StartByte: line, EndByte: line + 1}}}
	}
	type list = []analysis.Dependency
	given := aCallAt(t, 3)
	page := []analysis.Evidence{{Kind: analysis.TemplateSource, ModelText: "<p>{{ q }} {{ n }}</p>", Span: analysis.Span{File: "list.html"}}}
	var many []PageValue[list]
	all := ""
	for i := range maxEarlierValues + 2 {
		name := fmt.Sprintf("n%d", i)
		all += "{{ " + name + " }}"
		many = append(many, PageValue[list]{Name: name, Value: list{at(1 + i/maxEarlierValues)}, Given: given})
	}
	page[0].ModelText += all
	for name, tt := range map[string]struct {
		handed []PageValue[list]
		want   string // the lines of the certain values | those of each earlier value | those of the held ones
	}{
		"two names":                   {[]PageValue[list]{{Name: "q", Value: list{at(1)}}, {Name: "n", Value: list{at(2)}, Unsettled: true}}, "1|2"},
		"the same value again":        {[]PageValue[list]{{Name: "q", Value: list{at(1), at(3)}, Unsettled: true}, {Name: "q", Value: list{at(1)}}}, "1|3"},
		"the same value, other names": {[]PageValue[list]{{Name: "q", Value: list{at(1)}}, {Name: "n", Value: list{at(1)}, Unsettled: true}}, "1|1"},
		"beside a name of the page":   {[]PageValue[list]{{Value: list{at(1)}, Beside: []string{"n"}}}, "|1"},
		"beside another name":         {[]PageValue[list]{{Value: list{at(1)}, Beside: []string{"title"}}}, "1|"},
		"two earlier values":          {[]PageValue[list]{{Name: "q", Value: list{at(1)}, Given: given}, {Name: "n", Value: list{at(2)}, Given: given}, {Name: "n", Value: list{at(3)}}}, "3|1|2|"},
		"earlier, and certain now":    {[]PageValue[list]{{Name: "q", Value: list{at(1)}, Given: given}, {Name: "q", Value: list{at(1)}}}, "1|"},
		"earlier, not in the page":    {[]PageValue[list]{{Name: "title", Value: list{at(1)}, Given: given}}, "|"},
		"held values in their order":  {[]PageValue[list]{{Name: "q", Value: list{at(1)}, Unsettled: true}, {Name: "n", Value: list{at(2)}, Unsettled: true}}, "|12"},
		"earlier and held":            {[]PageValue[list]{{Name: "q", Value: list{at(1)}, Given: given, Unsettled: true}}, "|1"},
		"code that cannot be shown":   {[]PageValue[list]{{Name: "q", Value: list{at(9)}, Given: given}}, "|9"},
		"more than the limit":         {many, strings.Repeat("|1", maxEarlierValues-2) + "|2|2|11"}, // the last ones are asked about
	} {
		records := PageRecords(tt.handed, page, func(v list) []analysis.Dependency { return v }, func(v list, keep func(analysis.Dependency) bool) list {
			return slices.DeleteFunc(slices.Clone(v), func(d analysis.Dependency) bool { return !keep(d) })
		}, func(h PageValue[list]) bool { return h.Value[0].Source.Span.StartByte != 9 })
		var got []string
		for i, r := range records {
			text := ""
			for _, h := range r.Values {
				for _, d := range h.Value {
					text += fmt.Sprint(d.Source.Span.StartByte)
				}
			}
			got = append(got, text)
			if r.Held != (i == len(records)-1) || r.Earlier != (i > 0 && i < len(records)-1) {
				t.Errorf("%s: record %d: held %v, earlier %v", name, i, r.Held, r.Earlier)
			}
		}
		if strings.Join(got, "|") != tt.want {
			t.Errorf("%s: %q, want %s", name, got, tt.want)
		}
	}
}

// TestOperationKey: a function without a route keeps one record for each key, and the held values of a page
// call are not covered by the asked ones.
func TestOperationKey(t *testing.T) {
	asked := analysis.CandidateUse{Kind: "xss_candidate", Sink: analysis.Evidence{Span: analysis.Span{File: "a", StartByte: 3}}}
	held := asked
	held.Gaps = []analysis.Gap{analysis.PageValueGap(analysis.Span{})}
	if OperationKey(asked) == OperationKey(held) || OperationKey(asked) != "xss_candidate@a:3" {
		t.Error(OperationKey(asked), OperationKey(held))
	}
	earlier := func(name string, at int) analysis.CandidateUse {
		u := asked
		u.Context = []analysis.Evidence{{Kind: analysis.PageValueName, Text: name, Span: analysis.Span{StartByte: at, EndByte: at + 1}}}
		return u
	}
	if keys := []string{OperationKey(asked), OperationKey(earlier("q", 1)), OperationKey(earlier("n", 1)), OperationKey(earlier("q", 2))}; len(slices.Compact(slices.Sorted(slices.Values(keys)))) != 4 {
		t.Error(keys)
	}
}

// TestPageWrites: which of two pages with('user', user) means on the object of a page.
func TestPageWrites(t *testing.T) {
	page := CalledPage{Page: analysis.Evidence{Text: "<p>{$user.name} {{ title }}</p> {include file='top.tpl'}"}}
	for text, want := range map[string]bool{"user": true, "title": true, "use": false, "top.tpl": false, "": false} {
		if page.Writes([]string{text}) != want {
			t.Errorf("%q: want %v", text, want)
		}
	}
	if page.Writes(nil) || page.Writes([]string{"user", "title"}) {
		t.Error("only one text can be the name of a value")
	}
}
