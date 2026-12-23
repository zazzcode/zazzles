package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func pageProject(t *testing.T, files map[string]string) []analysis.CandidateUse {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		writeSource(t, root, name, text)
	}
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return xssUses(r)
}

// pageCallTexts are the page calls of a project: the code, the page, and the code that names it.
func pageCallTexts(t *testing.T, files map[string]string) (out []string, uses []analysis.CandidateUse) {
	t.Helper()
	for _, u := range pageProject(t, files) {
		if u.APIModel == nil || u.APIModel.ID != analysispacks.PageCallContract {
			continue
		}
		page, _, _ := strings.Cut(shownText(u, analysis.TemplateSource), " ")
		out = append(out, strings.TrimSpace(u.Sink.Text+" | "+page+" | "+shownText(u, parse.PageCallKind)))
		uses = append(uses, u)
	}
	return out, uses
}

func pageSources(u analysis.CandidateUse) string {
	var out []string
	for _, d := range u.Dependencies {
		out = append(out, d.Source.Text)
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), "; ")
}

const pageArg = "request.args.get('q')"
const pageSource = "request.args"

func pageApp(pkg, body string) string {
	return "import os\nimport " + pkg + " as show\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.get('/s')\ndef s():\n    " + strings.ReplaceAll(strings.ReplaceAll(body, "ARG", pageArg), "; ", "\n    ") + "\n"
}

// TestPageCallForms: each form gives one record, whatever the package is called.
func TestPageCallForms(t *testing.T) {
	for name, tt := range map[string]struct{ body, want, sources string }{
		"a call":                    {"show.page('list', q=ARG); return ''", "show.page('list', q=ARG) | web/list.pt |", pageSource},
		"a dictionary":              {"show.page('list.pt', {'q': ARG}); return ''", "show.page('list.pt', {'q': ARG}) | web/list.pt |", pageSource},
		"values in a variable":      {"data = {'q': ARG}; show.page('list', data); return ''", "show.page('list', data) | web/list.pt |", pageSource},
		"a dictionary by keyword":   {"show.page(name='list', values={'q': ARG}); return ''", "show.page(name='list', values={'q': ARG}) | web/list.pt |", pageSource},
		"a value alone":             {"show.page('list', ARG); return ''", "show.page('list', ARG) | web/list.pt |", pageSource},
		"a computed key":            {"show.page('list', {k: ARG}); return ''", "show.page('list', {k: ARG}) | web/list.pt |", pageSource},
		"a page in the options":     {"show.page({'page': 'list', 'q': ARG}); return ''", "show.page({'page': 'list', 'q': ARG}) | web/list.pt |", pageSource},
		"values set first":          {"p = show.new(); p.put('q', ARG); p.put('n', 1); p.end('list'); return ''", "p.end('list') | web/list.pt |", pageSource},
		"set in a branch":           {"p = show.new()\n    if request.args.get('a'):\n        p.put('q', ARG)\n    p.end('list'); return ''", "p.end('list') | web/list.pt |", pageSource},
		"the page named first":      {"p = show.load('list.pt'); p.fill(q=ARG); return ''", "p.fill(q=ARG) | web/list.pt | app.py show.load('list.pt')", pageSource},
		"a chain":                   {"show.load('list').put('n', 1).put('q', ARG); return ''", "show.load('list').put('n', 1).put('q', ARG) | web/list.pt | app.py show.load('list')", pageSource},
		"two pages for one object":  {"p = show.load('list'); p = show.load('mail'); p.fill(q=ARG); return ''", "", ""},
		"set after the page":        {"p = show.new(); p.end('list'); p.put('q', ARG); return ''", "", ""},
		"set on another object":     {"p = show.new(); o = show.new(); o.put('q', ARG); p.end('list'); return ''", "", ""},
		"a name the page never has": {"show.page('list', other=ARG); return ''", "", ""},
		"no request value":          {"show.page('list', q='fixed'); return ''", "", ""},
		"the request itself":        {"show.page('list', request); return ''", "", ""},
		"an address":                {"show.page('/list', q=ARG); return ''", "", ""},
		"no page of the name":       {"show.page('missing', q=ARG); return ''", "", ""},
		"a function of Python":      {"os.path.join('list', ARG); max('list', ARG); return ''", "", ""},
	} {
		for _, pkg := range []string{"chevron", "bottle", "made_up_pages"} {
			t.Run(name+"/"+pkg, func(t *testing.T) {
				got, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q} ${n}</p>", "web/mail.pt": "<p>${q}</p>", "app.py": pageApp(pkg, tt.body)})
				if strings.Join(got, "\n") != strings.ReplaceAll(tt.want, "ARG", pageArg) {
					t.Fatalf("%q, want %q", got, tt.want)
				}
				if len(uses) == 0 {
					return
				}
				u := uses[0]
				if x := u.XSS; pageSources(u) != tt.sources || u.Sink.Kind != analysis.TemplateRender || x.ContentType != "unknown" || x.Protection != "unknown" || x.OutputContext != "unknown" {
					t.Errorf("%s %s %+v", pageSources(u), u.Sink.Kind, x)
				}
				if !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.OperationFromName }) {
					t.Error("the record does not say that the operation is known by its name")
				}
				if !strings.HasPrefix(u.Sink.Text, "p.end") && !strings.Contains(shownText(u, "package_import"), pkg) {
					t.Error("the import is not shown")
				}
			})
		}
	}
}

// TestPageCallThatHandsOn: a function of the project that hands the name and the value on to another
// call has the record of that call, and the value gets no second one.
func TestPageCallThatHandsOn(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": "def songs(name, q):\n    show.page('list', q=q)\n\n" + pageApp("made_up_pages", "songs('list', ARG); return ''")})
	if len(got) != 1 || !strings.HasPrefix(got[0], "show.page(") {
		t.Errorf("%q", got)
	}
}

// TestPageCallOfAnotherOperation: a call that the reader records as another operation is no page
// call, though a text of it is the name of a page.
func TestPageCallOfAnotherOperation(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>",
		"app.py": "import sqlite3\n" + pageApp("made_up_pages", "db = sqlite3.connect('x').cursor(); db.execute('SELECT ' + ARG, 'list'); return ''")})
	if len(got) > 0 {
		t.Errorf("%q", got)
	}
}

// TestPageCallByDecorator: a decorator names the page, and the handler returns the values.
func TestPageCallByDecorator(t *testing.T) {
	for _, pkg := range []string{"pyramid.view", "aiohttp_jinja2", "made_up.web"} {
		got, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>",
			"app.py": "from " + pkg + " import shown\n\n@shown(route_name='s', renderer='web:list.pt')\ndef s(request):\n    q = request.GET.get('q', '')\n    return {'q': q, 'n': 1}\n\n@shown(route_name='d')\ndef d(request):\n    return {'q': request.GET.get('q', '')}\n"})
		if len(got) != 1 || !strings.HasPrefix(got[0], "{'q': q, 'n': 1} | web/list.pt | app.py @shown(") || !strings.Contains(shownText(uses[0], "package_import"), pkg) {
			t.Errorf("%s: %q", pkg, got)
		}
	}
}

// TestPageCallOfAProjectFunction: the function of the project that gets the name is shown, and it
// can be reached from a function that nobody in the project calls.
func TestPageCallOfAProjectFunction(t *testing.T) {
	got, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>",
		"page.py": "import made_up_pages\ndef page(name, **values):\n    return made_up_pages.fill(open('web/' + name + '.pt').read(), values)\n",
		"app.py":  "from page import page\n\ndef handler(request):\n    request.answer(page('list', q=request.params['q']))\n"})
	if len(got) != 1 || !strings.Contains(shownText(uses[0], "helper_definition"), "made_up_pages.fill(") {
		t.Fatalf("%q", got)
	}
	// What the function gets as a whole is the request, and no value of the page.
	got, _ = pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": "import made_up_pages\n\ndef handler(request):\n    made_up_pages.show('list', request)\n"})
	if len(got) > 0 {
		t.Errorf("the request itself: %q", got)
	}
}

// TestPageCallAndOtherRecords: a value that has a record of the same output gets no second one, and
// a render that the reader knows keeps its contract for the values that no read output writes.
func TestPageCallAndOtherRecords(t *testing.T) {
	view := func(values string) string {
		return "from django.shortcuts import render\nfrom .find import find\n\ndef s(request):\n    q = request.GET.get('q')\n    r = request.GET.get('r')\n    return render(request, 'list.html', " + values + ")\n"
	}
	for name, tt := range map[string]struct {
		page, values string
		want         []string // value, sink kind
	}{
		"every value is read":     {"<p>{{ q|safe }}</p>", "{'q': q}", []string{"q template_output"}},
		"one value is not read":   {"<p>{{ q|safe }}</p>{% include 'part.html' with t=r %}", "{'q': q, 'r': r}", []string{"q template_output", "r template_render"}},
		"a value it never writes": {"<p>{{ q|safe }}</p>", "{'q': q, 'r': r}", []string{"q template_output"}},
		"the result of a call":    {"<p>{{ q|safe }}</p>{% include 'part.html' with t=r %}", "{'q': q, 'r': find(r)}", []string{"q template_output"}},
	} {
		var got []string
		for _, u := range pageProject(t, map[string]string{"shop/templates/list.html": tt.page, "shop/templates/part.html": "<b>{{ t|safe }}</b>", "shop/views.py": view(tt.values),
			"shop/find.py": "", "shop/urls.py": "from django.urls import path\nfrom . import views\nurlpatterns = [path('s', views.s)]\n"}) {
			field := "q"
			if strings.Contains(fmt.Sprint(u.Dependencies[0].Transfers), "get('r')") {
				field = "r"
			}
			got = append(got, field+" "+u.Sink.Kind)
			if u.APIModel.ID == analysispacks.PageCallContract || u.Sink.Kind == analysis.TemplateRender && u.XSS.ContentType != "text/html" {
				t.Errorf("%s: a known render is asked as an unknown one", name)
			}
		}
		if slices.Sort(got); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

// TestPageCallInACallbackOfAHandler: the callback of a query stands in the handler, and its rows are
// no request value.
func TestPageCallInACallbackOfAHandler(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${rows}</p>", "app.py": pageApp("made_up_pages", "def shown(rows):\n        show.page('list', rows=rows)\n    some_db.each(shown); return ''")})
	if len(got) > 0 {
		t.Errorf("%q", got)
	}
}

// TestPageCallThatTheHandlerReturns: the text that a handler returns has its record already.
func TestPageCallThatTheHandlerReturns(t *testing.T) {
	uses := pageProject(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": pageApp("made_up_pages", "return show.page('list', q=ARG)")})
	if len(uses) != 1 || uses[0].Sink.Kind != "html_return" {
		t.Errorf("%+v", uses)
	}
}
