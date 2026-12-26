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
	return "import logging\nimport os\nimport " + pkg + " as show\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.get('/s')\ndef s():\n    " + strings.ReplaceAll(strings.ReplaceAll(body, "ARG", pageArg), "; ", "\n    ") + "\n"
}

// TestPageCallForms: each form gives one record, whatever the package is called.
func TestPageCallForms(t *testing.T) {
	for name, tt := range map[string]struct{ body, want, sources string }{
		"a call":                      {"request.out = show.page('list', q=ARG); return ''", "show.page('list', q=ARG) | web/list.pt |", pageSource},
		"a dictionary":                {"request.out = show.page('list.pt', {'q': ARG}); return ''", "show.page('list.pt', {'q': ARG}) | web/list.pt |", pageSource},
		"values in a variable":        {"data = {'q': ARG}; request.out = show.page('list', data); return ''", "show.page('list', data) | web/list.pt |", pageSource},
		"a dictionary by keyword":     {"request.out = show.page(name='list', values={'q': ARG}); return ''", "show.page(name='list', values={'q': ARG}) | web/list.pt |", pageSource},
		"a value alone":               {"request.out = show.page('list', request.args); return ''", "show.page('list', request.args) | web/list.pt |", pageSource},
		"a computed key":              {"request.out = show.page('list', {k: ARG}); return ''", "show.page('list', {k: ARG}) | web/list.pt |", pageSource},
		"a page in the options":       {"request.out = show.page({'page': 'list', 'q': ARG}); return ''", "show.page({'page': 'list', 'q': ARG}) | web/list.pt |", pageSource},
		"values set first":            {"p = show.new(); p.put('q', ARG); p.put('n', 1); request.out = p.end('list'); return ''", "p.end('list') | web/list.pt |", pageSource},
		"set in a branch":             {"p = show.new()\n    if request.args.get('a'):\n        p.put('q', ARG)\n    request.out = p.end('list'); return ''", "p.end('list') | web/list.pt |", pageSource},
		"the page named first":        {"p = show.load('list.pt'); request.out = p.fill(q=ARG); return ''", "p.fill(q=ARG) | web/list.pt | app.py show.load('list.pt')", pageSource},
		"a chain":                     {"request.out = show.load('list').put('n', 1).put('q', ARG); return ''", "show.load('list').put('n', 1).put('q', ARG) | web/list.pt | app.py show.load('list')", pageSource},
		"two pages for one object":    {"p = show.load('list'); p = show.load('mail'); request.out = p.fill(q=ARG); return ''", "", ""},
		"set after the page":          {"p = show.new(); request.out = p.end('list'); p.put('q', ARG); return ''", "", ""},
		"set on another object":       {"p = show.new(); o = show.new(); o.put('q', ARG); request.out = p.end('list'); return ''", "", ""},
		"a name the page never has":   {"request.out = show.page('list', other=ARG); return ''", "", ""},
		"no request value":            {"request.out = show.page('list', q='fixed'); return ''", "", ""},
		"the request itself":          {"request.out = show.page('list', request); return ''", "", ""},
		"an address":                  {"request.out = show.page('/list', q=ARG); return ''", "", ""},
		"no page of the name":         {"request.out = show.page('missing', q=ARG); return ''", "", ""},
		"a function of Python":        {"request.out = os.path.join('list', {'q': ARG}); request.out = max('list', {'q': ARG}); return ''", "", ""},
		"the request handed over":     {"show.page(request, 'list', q=ARG); return ''", "", ""},
		"the object goes on":          {"p = show.load('list'); p = p.put('q', ARG); request.out = p; return ''", "p.put('q', ARG) | web/list.pt | app.py show.load('list')", pageSource},
		"a path beside the code":      {"request.out = show.page('./web/list.pt', q=ARG); return ''", "show.page('./web/list.pt', q=ARG) | web/list.pt |", pageSource},
		"a dict of names":             {"q = ARG; request.out = show.page('list', dict(q=q, o=request.args['o'])); return ''", "show.page('list', dict(q=q, o=request.args['o'])) | web/list.pt |", pageSource},
		"a dict with a fixed text":    {"request.out = show.page('list', dict(q='fixed', o=ARG)); return ''", "", ""},
		"a dict of other names":       {"request.out = show.page('list', dict(o=ARG)); return ''", "", ""},
		"a joined path":               {"request.out = show.page(os.path.join(BASE, 'web', 'list.pt'), q=ARG); return ''", "show.page(os.path.join(BASE, 'web', 'list.pt'), q=ARG) | web/list.pt |", pageSource},
		"a value named like the page": {"p = show.new(); p.put('q', ARG); p.put('list', ARG); request.out = p.end('list'); return ''", "p.end('list') | web/list.pt |", pageSource},
		"a new object":                {"p = show.new(); p.put('q', ARG); p = show.new(); request.out = p.end('list'); return ''", "", ""},
		"a log":                       {"show.info('list', q=ARG); return ''", "", ""},
		"a log of Python":             {"log = logging.getLogger('list'); request.out = log.info('list', {'q': ARG}); return ''", "", ""},
		"values by themselves":        {"request.out = show.page('list', ARG, request.args['n']); return ''", "", ""},
		"two pages of one object":     {"p = show.new(); request.a = p.end('mail', q=ARG); request.out = p.end('list', q='fixed'); return ''", "p.end('mail', q=ARG) | web/mail.pt |\np.end('list', q='fixed') | web/list.pt |", pageSource},
		"an error page before":        {"p = show.new(); request.a = p.end('mail', {'q': ARG}); request.out = p.end('list', n='fixed'); return ''", "p.end('mail', {'q': ARG}) | web/mail.pt |\np.end('list', n='fixed') | web/list.pt |", pageSource},
		"one page shown two times":    {"p = show.new(); request.a = p.end('list', q=ARG); request.out = p.end('list'); return ''", "p.end('list', q=ARG) | web/list.pt |", pageSource},
		"set on a page, then shown":   {"p = show.load('list'); p.put('q', ARG); request.out = p.end(); return ''", "p.end() | web/list.pt | app.py show.load('list')", pageSource},
		"a page that is a function":   {"request.out = show.load('list')(q=ARG); return ''", "show.load('list')(q=ARG) | web/list.pt | app.py show.load('list')", pageSource},
		"a dictionary made in steps":  {"data = {'n': 1}; data['q'] = ARG; request.out = show.page('list', data); return ''", "show.page('list', data) | web/list.pt |", pageSource},
		"steps from an empty one":     {"data = {}; data['q'] = ARG; request.out = show.page('list', values=data); return ''", "show.page('list', values=data) | web/list.pt |", pageSource},
		"steps after the page":        {"data = {}; request.out = show.page('list', data); data['q'] = ARG; return ''", "", ""},
		"steps of another dictionary": {"data = {}; data['q'] = ARG; data = {}; request.out = show.page('list', data); return ''", "", ""},
		"a cache":                     {"show.put('list', ARG); request.old = show.put('list', ARG); return ''", "", ""},
		"a key with a colon":          {"request.out = show.page('user:list', q=ARG); return ''", "", ""},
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
				if !strings.Contains(shownText(u, "package_import"), pkg) {
					t.Error("the import is not shown")
				}
			})
		}
	}
}

// TestPageCallThatHandsOn: a function of the project that hands the name and the value on to another
// call has the record of that call, and the value gets no second one.
func TestPageCallThatHandsOn(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": "def songs(name, q):\n    return show.page('list', q=q)\n\n" + pageApp("made_up_pages", "request.out = songs('list', ARG); return ''")})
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
		got, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "web/more.pt": "<p>${q}</p>",
			"app.py": "from " + pkg + " import shown\n\n@shown(route_name='s', renderer='web:list.pt')\ndef s(request):\n    q = request.GET.get('q', '')\n    return {'q': q, 'n': 1}\n\n@shown(renderer='web/more.pt')\ndef m(request):\n    return dict(q=request.GET['q'])\n\n@shown(route_name='d')\ndef d(request):\n    return {'q': request.GET.get('q', '')}\n"})
		if len(got) != 2 || !strings.HasPrefix(got[1], "dict(q=request.GET['q']) | web/more.pt | ") || !strings.HasPrefix(got[0], "{'q': q, 'n': 1} | web/list.pt | app.py @shown(") || !strings.Contains(shownText(uses[0], "package_import"), pkg) {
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
	got, _ = pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q} ${request}</p>", "app.py": "import made_up_pages\n\ndef handler(request):\n    request.answer(made_up_pages.show('list', request))\n"})
	if len(got) > 0 {
		t.Errorf("the request itself: %q", got)
	}
	// A parameter that is handed over by its name is a value, as in a dictionary.
	got, _ = pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": "import made_up_pages\n\ndef handler(q):\n    return made_up_pages.show('list', q=q)\n"})
	if len(got) != 1 {
		t.Errorf("a parameter by its name: %q", got)
	}
}

// TestPageCallWithoutAUsedResult: only a call that gets something of the handler can answer.
func TestPageCallWithoutAUsedResult(t *testing.T) {
	for call, want := range map[string]int{"made_up_pages.show(request, 'list', q=q)": 1, "made_up_pages.Page(request).show('list', q=q)": 1, "self.show('list', q=q)": 1,
		"p = made_up_pages.Page(request); p.put('q', q); p.put('list', q); p.end('list')": 1, "self.view.show('list', q=q)": 1, "out = request\n        made_up_pages.show(out, 'list', q=q)": 1, "made_up_pages.add('list', q=q)": 0} {
		got, _ := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": "import made_up_pages\n\nclass Songs(made_up_pages.Handler):\n    def get(self, request):\n        q = request.params['q']\n        " + call + "\n"})
		if len(got) != want {
			t.Errorf("%s: %q, want %d", call, got, want)
		}
	}
}

// TestPageCallAtItsOwnOutput: the reader takes the call itself for the output, and does not read the
// page. The one record gets the page.
func TestPageCallAtItsOwnOutput(t *testing.T) {
	uses := pageProject(t, map[string]string{"web/list.html": "<p>{{ q|safe }}</p>", "app.py": "from flask import Flask, request\nfrom jinja2 import Environment, FileSystemLoader\napp = Flask(__name__)\nenv = Environment(loader=FileSystemLoader('web'))\n@app.get('/s')\ndef s():\n    return env.get_template('list.html').render(q=request.args.get('q'))\n"})
	if len(uses) != 1 || !strings.HasPrefix(shownText(uses[0], analysis.TemplateSource), "web/list.html") {
		t.Errorf("%+v", uses)
	}
}

// TestPageCallNamedByADecorator: the output that a decorator gives a page shows the decorator as the
// code that names the page.
func TestPageCallNamedByADecorator(t *testing.T) {
	uses := pageProject(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": "import made_up_pages as show\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.get('/s')\n@show.shown('list.pt')\ndef s():\n    return {'q': request.args.get('q')}\n"})
	if len(uses) != 1 || !strings.Contains(shownText(uses[0], parse.PageCallKind), "@show.shown('list.pt')") || strings.Contains(shownText(uses[0], parse.PageCallKind), "return") || strings.Contains(shownText(uses[0], parse.PageCallKind), "{'q'") {
		t.Errorf("%+v", uses)
	}
}

// TestPageCallOfFlask: the render of Flask gets a record for a value that only an included page writes.
func TestPageCallOfFlask(t *testing.T) {
	for part, want := range map[string]int{"<b>{{ extra|safe }}</b>": 2, "<b>static</b>": 1} {
		uses := pageProject(t, map[string]string{"templates/list.html": "<p>{{ q|safe }}</p>{% include 'part.html' %}", "templates/part.html": part,
			"app.py": "from flask import Flask, request, render_template\napp = Flask(__name__)\n@app.get('/s')\ndef s():\n    return render_template('list.html', q=request.args.get('q'), extra=request.args.get('e'))\n"})
		if len(uses) != want {
			t.Errorf("%s: %+v", part, uses)
		}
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
	got, _ := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${rows}</p>", "app.py": pageApp("made_up_pages", "def shown(rows):\n        request.out = show.page('list', rows=rows)\n    some_db.each(shown); return ''")})
	if len(got) > 0 {
		t.Errorf("%q", got)
	}
}

// TestPageCallThatTheHandlerReturns: the text that a handler returns has the one record, with the page.
func TestPageCallThatTheHandlerReturns(t *testing.T) {
	uses := pageProject(t, map[string]string{"web/list.pt": "<p>${q}</p>", "app.py": pageApp("made_up_pages", "return show.page('list', q=ARG)")})
	if len(uses) != 1 || uses[0].Sink.Kind != "html_return" || !strings.HasPrefix(shownText(uses[0], analysis.TemplateSource), "web/list.pt") || !strings.Contains(shownText(uses[0], parse.PageCallKind), "show.page(") {
		t.Errorf("%+v", uses)
	}
}

// TestPageFunctionsAreReadLast: many functions that only name a page do not take the place of one
// with a dangerous call.
func TestPageFunctionsAreReadLast(t *testing.T) {
	var many strings.Builder
	for i := range analysis.MaxFunctionEntries + 3 {
		fmt.Fprintf(&many, "def a%d(pages, q):\n    return pages.show('list.pt', q=q)\n", i)
	}
	root := t.TempDir()
	writeSource(t, root, "web/list.pt", "<p>{{ q }}</p>")
	writeSource(t, root, "app.py", "import made_up\n"+many.String())
	writeSource(t, root, "z.py", "import os\ndef run(c):\n    os.system(c)\n")
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	for _, u := range r.Uses {
		kinds[u.Kind]++
	}
	if kinds["command_execution_candidate"] != 1 || kinds["xss_candidate"] != analysis.MaxFunctionEntries-1 {
		t.Errorf("%v", kinds)
	}
}

// TestValueNamedLikeAPage: a value can have the name of a page. The page that is shown later reaches it
// by that name: user and name are a record each. What another call hands to a page of its own stays there. The function
// has no route.
func TestValueNamedLikeAPage(t *testing.T) {
	for body, want := range map[string]string{
		"v.put('user', {'name': a})\n    return v.show('profile')":                                    "v.show('profile') | web/profile.pt |\nv.show('profile') | web/profile.pt |",
		"v.put('user', a)\n    return v.show('profile')":                                              "v.show('profile') | web/profile.pt |",
		"v.put('q', a)\n    return v.show('list')":                                                    "v.show('list') | web/list.pt |",
		"if not a:\n        return v.show('error', {'message': b})\n    return v.show('list', q='x')": "v.show('error', {'message': b}) | web/error.pt |\nv.show('list', q='x') | web/list.pt |", // the second one stays in Review
		"p = made_up.load('profile')\n    return p.fill('user', {'name': a})":                         "p.fill('user', {'name': a}) | web/profile.pt | app.py made_up.load('profile')",
		"p = made_up.load('profile')\n    return p.show('user.pt', {'name': a})":                      "p.show('user.pt', {'name': a}) | web/user.pt |",
	} {
		got, _ := pageCallTexts(t, map[string]string{"web/user.pt": "<p>${name}</p>", "web/profile.pt": "<p>${user.name}</p>", "web/list.pt": "<p>${q} ${message}</p>", "web/error.pt": "<p>${message}</p>",
			"app.py": "import made_up\n\ndef run(a, b):\n    v = made_up.pages()\n    " + body + "\n"})
		if strings.Join(got, "\n") != want {
			t.Errorf("%s: %q, want %q", body, got, want)
		}
	}
}

// recordTexts are the records of page calls: sure, held, or the name of the one value that an earlier line gave. q@error stands
// beside the text error. A star says that the code of the record does not go from the value to the page call.
func recordTexts(uses []analysis.CandidateUse) string {
	var out []string
	for _, u := range uses {
		name, _, earlier := analysis.EarlierValue(u)
		given, code := "", ""
		for _, e := range u.Context {
			switch e.Kind {
			case analysis.PageValueInside:
				name += "@" + e.Text
			case analysis.PageValueGiven:
				given = e.Text
			case analysis.PageValueCode:
				code = e.Text
			}
		}
		if earlier && (given == "" || !strings.HasPrefix(code, given) || !strings.HasSuffix(code, u.Sink.Text)) {
			name += "*"
		}
		switch {
		case earlier:
			out = append(out, name)
		case slices.ContainsFunc(u.Gaps, analysis.NothingToAsk):
			out = append(out, "held")
		default:
			out = append(out, "sure")
		}
	}
	return strings.Join(out, " ")
}

// TestValueSetEarlier: each value that an earlier line gave the object of a page has its own record. Where
// the request cannot show what happens to it, it is held.
func TestValueSetEarlier(t *testing.T) {
	for body, want := range map[string]string{
		"return v.show('list', q=a)":                                                             "sure",
		"v.put('n', 1)\n    return v.show('list', q=a)":                                          "sure",
		"v.put('other', a)\n    return v.show('list', q=a)":                                      "sure",
		"v.put('q', a)\n    return v.show('list')":                                               "q",
		"v.put('q', a)\n    v.put({'q': 'all', 'n': b})\n    return v.show('list')":              "q n",
		"p = made_up.load('list')\n    return p.put('q', a)":                                     "sure",
		"p = made_up.load('list')\n    p.put('q', a)\n    return p.put('q', 'all')":              "held",
		"d = {}\n    d['q'] = a\n    return v.show('list', d)":                                   "held",
		"d = {}\n    d['q'] = 'all'\n    d['q'] = a\n    return v.show('list', d)":               "held",
		"d = {}\n    d['q'] = a\n    d['q'] = 'all'\n    return v.show('list', d)":               "held",
		"d = {'q': a}\n    d['q'] = 'all'\n    return v.show('list', d)":                         "held",
		"d = {'q': a}\n    del d['q']\n    return v.show('list', d)":                             "held",
		"d = flask.request.args\n    d['n'] = 'all'\n    return v.show('list', d)":               "held",
		"return made_up.load('list').put('q', a).put('q', 'all')":                                "held",
		"return made_up.load('list').put(q=a).put(q='all')":                                      "held",
		"return made_up.load('list').put('q', a).put('n', 'all')":                                "held",
		"return made_up.load('list').put('q', 'all').put('q', a)":                                "sure",
		"d = {'q': 'x', 'n': b}\n    d['q'] = 'all'\n    return v.show('list', d)":               "held",
		"d = {'q': a}\n    d['other'] = 'all'\n    return v.show('list', d)":                     "held",
		"d = {}\n    d['q'] = 'all'\n    d = {'q': a}\n    return v.show('list', d)":             "held",
		"v.put('q', a)\n    v.put('n', b)\n    v.put('q', 'all')\n    return v.show('list')":     "q n",
		"v.put(q=a)\n    v.put(q='all')\n    return v.show('list')":                              "q",
		"v.q = a\n    return v.show('list')":                                                     "q",
		"v.data.q = a\n    v.data.q = 'all'\n    return v.show('list')":                          "q",
		"v.data['q'] = a\n    v.data = {}\n    return v.show('list')":                            "q",
		"v.data = {'q': a}\n    return v.show('list')":                                           "held",
		"v.put('user', {'q': a})\n    return v.show('list')":                                     "user held",
		"v.log.q = a\n    return v.data.show('list')":                                            "",
		"v.data.q = a\n    return v.data.show('list')":                                           "q",
		"v.put('q', a)\n    prepare(v)\n    return v.show('list')":                               "held",
		"v.put('q', a)\n    prepare(a)\n    return v.show('list')":                               "q",
		"w = v\n    v.put('q', a)\n    w.put('q', 'all')\n    return v.show('list')":             "q",
		"def fix():\n        v.clear()\n    v.put('q', a)\n    fix()\n    return v.show('list')": "q",
		"v.put('q', a).put('q', 'all')\n    return v.show('list')":                               "q",
		"v.put('q', a)\n    if b:\n        v.put('q', 'all')\n    return v.show('list')":         "q",
		"v.put('q', a)\n    v = made_up.pages()\n    return v.show('list')":                      "",
		"v.put('q', a)\n    v.vars = {'q': 'all'}\n    return v.show('list')":                    "q",
		"v.put('q', a)\n    v.put('q', b)\n    return v.show('list')":                            "q q",
		"v.put('q', a)\n    return v.show('list', q='all')":                                      "q",
		"v.put('q', a)\n    with v:\n        pass\n    return v.show('list')":                    "held",
		"v.put('q', a)\n    v.log(v.n)\n    return v.show('list')":                               "q",
		"v.put('error', {'q': a})\n    return v.show('list')":                                    "q@error",
		"v.put('q', a)\n    if not b:\n        return v\n    return v.show('list')":              "held",
		"w = [v]\n    v.put('q', a)\n    w[0].put('q', 'all')\n    return v.show('list')":        "q",
		"w = v.put('q', a)\n    w.put('q', 'all')\n    return v.show('list')":                    "q",
		"with v as w:\n        w.put('q', 'all')\n    v.put('q', a)\n    return v.show('list')":  "q",
		"prepare(v)\n    v.put('q', a)\n    return v.show('list')":                               "q",
		"d = made_up.data()\n    d.q = a\n    return v.show('list', d)":                          "",
		"v.data.q += a\n    return v.show('list')":                                               "q",
		"v.put('q', a)\n    prepare(view=v)\n    return v.show('list')":                          "held",
		"v.put('q', a)\n    w = v\n    return v.show('list')":                                    "held",
		"load().view.put('q', a)\n    return load().view.show('list')":                           "held",
		"load().put('q', a)\n    return load().show('list')":                                     "held",
		"load().view.put('q', a)\n    return load(b).view.show('list')":                          "",
		"d = {}\n    d['other'] = {'q': a}\n    return v.show('list', d)":                        "",
		"prepare(view=v)\n    v.put('q', a)\n    return v.show('list')":                          "q",

		// A line of a part that has ended before the page call cannot reach it.
		"if b:\n        v.put('q', a)\n        return\n    return v.show('list')":                                                                                                "held",
		"if b:\n        v.put('q', a)\n        raise b\n    return v.show('list')":                                                                                               "held",
		"if b:\n        v.put('q', a)\n    else:\n        return v.show('list')":                                                                                                 "held",
		"if b:\n        v.put('q', a)\n    elif a:\n        return v.show('list')":                                                                                               "held",
		"match b:\n        case 1:\n            v.put('q', a)\n        case _:\n            return v.show('list')":                                                               "held",
		"for x in b:\n        if x:\n            v.put('q', a)\n            break\n    return v.show('list')":                                                                    "q",
		"while b:\n        if b.x:\n            v.put('q', a)\n        else:\n            return v.show('list')":                                                                 "q",
		"for x in b:\n        if x:\n            v.put('q', a)\n            break\n        return b\n    return v.show('list')":                                                  "q",
		"try:\n        v.put('q', a)\n    except E:\n        b()\n    else:\n        return v.show('list')":                                                                      "q",
		"try:\n        v.put('q', a)\n        return b()\n    except E:\n        return v.show('list')":                                                                          "q",
		"if b:\n        b()\n    elif v.put('q', a):\n        b()\n    else:\n        return v.show('list')":                                                                     "q",
		"match b:\n        case 1 if v.put('q', a):\n            b()\n        case _:\n            return v.show('list')":                                                        "q",
		"if b:\n        match b:\n            case 1 if v.put('q', a):\n                b()\n        return\n    return v.show('list')":                                          "held",
		"for x in b:\n        v.put('q', a)\n        if x:\n            break\n        return ''\n    return v.show('list')":                                                     "q",
		"while b:\n        v.put('q', a)\n        if a:\n            continue\n        return ''\n    return v.show('list')":                                                     "q",
		"if b:\n        with b:\n            v.put('q', a)\n            return ''\n    return v.show('list')":                                                                    "q",
		"if b:\n        for x in b:\n            v.put('q', a)\n        else:\n            b()\n        return ''\n    return v.show('list')":                                    "held",
		"match b:\n        case 1:\n            v.put('q', a)\n            return ''\n    return v.show('list')":                                                                 "held",
		"v.put('q', a)\n    match b:\n        case 1:\n            return ''\n    return v.show('list')":                                                                         "q",
		"if b:\n        try:\n            b()\n        except E:\n            v.put('q', a)\n            return ''\n    return v.show('list')":                                   "held",
		"if b:\n        try:\n            v.put('q', a)\n            return ''\n        finally:\n            b()\n    return v.show('list')":                                    "held",
		"if b:\n        try:\n            v.put('q', a)\n            return ''\n        except* E:\n            b()\n    return v.show('list')":                                  "q",
		"for x in b:\n        if x:\n            v.put('q', a)\n            return ''\n        return v.show('list')":                                                            "held",
		"while b:\n        if b.x:\n            v.put('q', a)\n            return ''\n        return v.show('list')":                                                             "held",
		"if b:\n        try:\n            v.put('q', a)\n        except E:\n            raise b\n        else:\n            raise a\n    return v.show('list')":                  "held",
		"if b:\n        try:\n            v.put('q', a)\n        except E:\n            b()\n        else:\n            return ''\n        return ''\n    return v.show('list')": "held",
		"if b:\n        try:\n            return b()\n        except E:\n            v.put('q', a)\n    return v.show('list')":                                                   "q",
		"for y in b:\n        for x in y:\n            v.put('q', a)\n        else:\n            break\n        return ''\n    return v.show('list')":                            "q",
		"for y in b:\n        while y:\n            v.put('q', a)\n        else:\n            continue\n        return ''\n    return v.show('list')":                            "q",
		"if b:\n        v.put('q', a)\n        return v.show('error')\n    return v.show('list')":                                                                                "q held",
		"with b:\n        if a:\n            v.put('q', a)\n            return ''\n        return v.show('list')":                                                                "held",
		"with v.put('q', a):\n        return v.show('list')":                                                                                                                     "q",
		// A function inside another one can run again. The next run has the object only when it comes from outside.
		"def each(x):\n        if not x:\n            v.put('q', a)\n            return ''\n        return v.show('list')\n    return [each(x) for x in b]":                              "q",
		"def each(x):\n        w = made_up.pages()\n        if not x:\n            w.put('q', a)\n            return ''\n        return w.show('list')\n    return [each(x) for x in b]": "held",
	} {
		_, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q} ${n} ${user}</p>", "web/error.pt": "<p>${q}</p>",
			"app.py": "import flask\nimport made_up\n\ndef run(a, b):\n    v = made_up.pages()\n    " + body + "\n"})
		if got := recordTexts(uses); got != want {
			t.Errorf("%s: %s, want %s", body, got, want)
		}
	}
}

// TestValueSetEarlierForKnownRender: a call whose template the reader reads itself gets such a value too, beside the outputs of its page.
func TestValueSetEarlierForKnownRender(t *testing.T) {
	for body, want := range map[string]string{
		"v.put('q', a)\n    return v.show('list.html', n=1)":                                   "q",
		"v.put('q', a)\n    return v.show('list.html', n=a)":                                   "q",
		"v.put('q', a)\n    return v.show('list.html', {'n': a})":                              "q",
		"v.q = a\n    return v.show('list.html', n=made_up.find(a))":                           "q",
		"v.put('q', a)\n    v.put('q', 'all')\n    return v.show('list.html', n=1)":            "q",
		"page = 'list.html'\n    v.put('q', a)\n    return v.show(page, n=1)":                  "q",
		"v.put('q', a)\n    return v.show(PAGES[b], n=1)":                                      "",
		"v.put('q', a)\n    return v.show('list.html', q=a)":                                   "",
		"v.put('q', a)\n    return v.show('list.html', q='all')":                               "q",
		"v.put('q', a)\n    v = made_up.pages()\n    return v.show('list.html', n=1)":          "",
		"v.show('list.html', q=a)\n    return v.show('list.html', n=1)":                        "",
		"v.put('q', made_up.find(a))\n    return v.show('list.html', n=1)":                     "q",
		"if b:\n        v.put('q', a)\n        return ''\n    return v.show('list.html', n=1)": "",
		"w.put('q', a)\n    return v.show('list.html', n=1)":                                   "",
		"v.q = a\n    v.view.show('list.html', n=1)\n    return v.view.show('list.html', n=1)": "q q",
		"v.q = a\n    prepare(v.view)\n    return v.view.show('list.html', n=1)":               "",
		"v.put('q', a)\n    prepare(v)\n    return v.show('list.html', n=1)":                   "",
		"v.put('q', a)\n    return flask.render_template('list.html', n=1)":                    "",
	} {
		var uses []analysis.CandidateUse
		for _, u := range pageProject(t, map[string]string{"templates/list.html": "<p>{{ q|safe }}</p>\n{{ n|safe }}\n", "templates/other.html": "<p>none</p>",
			"app.py": "import flask\nimport made_up\n\napp = flask.Flask(__name__)\nPAGES = {'l': 'list.html', 'o': 'other.html'}\n\n@app.route('/s')\ndef run():\n    a, b = flask.request.args.get('q'), made_up.b()\n    v, w = made_up.pages(), made_up.pages()\n    " + body + "\n"}) {
			if _, _, earlier := analysis.EarlierValue(u); earlier {
				if u.APIModel.ID != analysispacks.PageCallContract || u.XSS.ContentType != "unknown" {
					t.Errorf("%s: the question depends on who shows the page", body)
				}
				uses = append(uses, u)
			}
		}
		if got := recordTexts(uses); got != want {
			t.Errorf("%s: %s, want %s", body, got, want)
		}
	}
}

// TestValueSetEarlierForGuessedPage: a page whose name comes from a function that another import can
// replace still gives the value a question, and the record has the limit that keeps it from Protected.
func TestValueSetEarlierForGuessedPage(t *testing.T) {
	uses := pageProject(t, map[string]string{"templates/list.html": "<p>{{ q|safe }}</p>\n{{ n }}\n", "templates/other.html": "<p>none</p>",
		"a.py": "def go():\n    return 'other.html'\n", "b.py": "def go():\n    return 'list.html'\n",
		"app.py": "import flask\nimport made_up\ntry:\n    from a import go\nexcept ImportError:\n    from b import go\n\napp = flask.Flask(__name__)\n\n@app.route('/s')\ndef run():\n    a, v = flask.request.args.get('q'), made_up.pages()\n    v.put('q', a)\n    name = go()\n    return v.show(name, n=1)\n"})
	if got := recordTexts(uses); got != "q" {
		t.Fatalf("%s, want q", got)
	}
	if !slices.ContainsFunc(uses[0].Gaps, uncertainImport) {
		t.Errorf("%+v, want the limit of the import", uses[0].Gaps)
	}
}

// TestKnownRenderGuessedValue: what a function gives that another import can replace has its record at a
// known render, as with one import. The result of a call that was not read has none.
func TestKnownRenderGuessedValue(t *testing.T) {
	const one, two = "from b import go\n", "try:\n    from a import go\nexcept ImportError:\n    from b import go\n"
	for _, tt := range []struct {
		imports, value string
		want           int
		limit          bool
	}{
		{one, "go(a)", 1, false},
		{two, "go(a)", 1, true},
		{two, "int(go(a))", 1, true},
		{two, "made_up.find(a)", 0, false},
	} {
		got, limit := 0, false
		for _, u := range pageProject(t, map[string]string{"templates/list.html": "{% include 'part.html' %}\n", "templates/part.html": "<b>{{ extra|safe }}</b>\n",
			"a.py": "def go(t):\n    return 'x'\n", "b.py": "def go(t):\n    return t\n",
			"app.py": "import flask\nimport made_up\n" + tt.imports + "\napp = flask.Flask(__name__)\n\n@app.route('/s')\ndef run():\n    a = flask.request.args.get('e')\n    return flask.render_template('list.html', extra=" + tt.value + ")\n"}) {
			got, limit = got+1, limit || slices.ContainsFunc(u.Gaps, uncertainImport)
		}
		if got != tt.want || limit != tt.limit {
			t.Errorf("%s%s: %d records, limit %t; want %d, %t", tt.imports, tt.value, got, limit, tt.want, tt.limit)
		}
	}
}

// TestValueSetEarlierLeavesOtherRecords: the record of a value changes nothing on the way of the values that the call hands over.
func TestValueSetEarlierLeavesOtherRecords(t *testing.T) {
	for _, given := range []string{"pass", "v.put('q', a)", "v.put('q', a)\n    prepare(v)"} {
		others := 0
		for _, u := range pageProject(t, map[string]string{"templates/list.html": "<p>{{ q|safe }}</p>",
			"app.py": "import flask\nimport made_up\n\napp = flask.Flask(__name__)\n\n@app.route('/s')\ndef run():\n    a, v = flask.request.args.get('q'), made_up.pages()\n    " + given + "\n    return v.show('list.html', {'other': a})\n"}) {
			if _, _, earlier := analysis.EarlierValue(u); earlier {
				continue
			}
			others++
			if slices.ContainsFunc(u.Dependencies[0].Transfers, func(e analysis.Evidence) bool { return e.Kind == "call_argument_dependency" }) {
				t.Errorf("%s: %+v", given, u.Dependencies[0].Transfers)
			}
		}
		if others != 1 {
			t.Errorf("%s: %d other records", given, others)
		}
	}
}

// TestValueSetEarlierInAnotherFunction: one object in two functions is not connected. Nobody can say which one runs first.
func TestValueSetEarlierInAnotherFunction(t *testing.T) {
	if got, _ := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q}</p>",
		"app.py": "import made_up\nfrom flask import Flask, request\n\napp = Flask(__name__)\nkept = made_up.pages()\n\n@app.route('/one')\ndef one():\n    kept.put('q', request.args['q'])\n    return ''\n\n@app.route('/two')\ndef two():\n    return kept.show('list')\n"}); len(got) != 0 {
		t.Errorf("%q", got)
	}
}

// TestCertainValues: the forms in which the value that the page gets is certain, and forms in which another line can
// have replaced it. The model is asked about the first ones only. The second list can never be complete: a form
// that the rule does not know has to stay in Review too.
func TestCertainValues(t *testing.T) {
	const before = "from flask import Flask, request\nimport made_up as pages\napp = Flask(__name__)\ndef build(q):\n    return {'q': q}\ndef late(q):\n    d = {'q': q}\n    d['q'] = 'x'\n    return d\ndef reset():\n    global kept\n    kept = {'q': 'x'}\ndef shared(q):\n    global kept\n    kept = {'q': q}\n    reset()\n    return pages.show('list.pt', kept)\ndef either(q):\n    if not q:\n        return {'q': q}\n    return {'q': 'x'}\n@app.route('/s')\ndef s():\n    q = request.args.get('q'); "
	for asked, bodies := range map[bool][]string{
		true: {
			`user={'q':q}; return pages.show('user.pt',user=user)`,
			`d={'q':q}; return pages.show('list.pt',d)`,
			`t=q.strip(); log(t); return pages.show('list.pt',q=t)`,
			`u={'q':q}; return pages.show('user.pt',user=u)`,
			`v=pages.open('list.pt').put('q',q); return v.html()`,
			`return pages.show('list.pt',q=q)`,
			`t=q or 'all'; return pages.show('list.pt',q=t)`,
		},
		false: {
			// The value arrives here, and the rule does not see it: a finding in Review.
			`return pages.show('list.pt',build(q))`,
			`d={}; d['q']=q; return pages.show('list.pt',d)`,
			`d={'q':'x'}; d['q']=q; return pages.show('list.pt',d)`,
			`d={'q':q}; d['title']='x'; return pages.show('list.pt',**d)`,
			`d={'q':q}; print(d); return pages.show('list.pt',d)`,
			`d={'q':q}; return pages.show('list.pt',dict(d,title='x'))`,
			// Another line replaces the value, or can.
			`return shared(q)`,
			`return pages.show('list.pt',either(q))`,
			`return pages.show('list.pt',late(q))`,
			`d={'q':q}; e=d; e['q']='x'; return pages.show('list.pt',d)`,
			`d={'q':q}; d.update(q='x'); return pages.show('list.pt',d)`,
			`d={'q':q}; d.update({'q':'x'}); return pages.show('list.pt',**d)`,
			`d={'q':q}; d.pop('q'); return pages.show('list.pt',d)`,
			`d={'q':q}; d |= {'q':'x'}; return pages.show('list.pt',d)`,
			`d={'q':q}; clean(d); return pages.show('list.pt',d)`,
			`d={'q':q}; d['q'],n='x',1; return pages.show('list.pt',d)`,
			`d={'q':q}; k='q'; d[k]='x'; return pages.show('list.pt',d)`,
			`d={'q':q}; del d['q']; return pages.show('list.pt',d)`,
			`d={'q':q}; d=dict(d,q='x'); return pages.show('list.pt',d)`,
			`d={'q':q}; return pages.show('list.pt',dict(d,q='x'))`,
			`u={'q':q}; u['q']='x'; return pages.show('user.pt',user=u)`,
			`u={'q':q}; u.update(q='x'); return pages.show('user.pt',user=u)`,
			`v=pages.Bag(); v.set('q',q); v.set('q','x'); return pages.show('list.pt',v)`,
			`v=pages.open('list.pt').put('q',q); v.put('q','x'); return v.html()`,
			`v=pages.open('list.pt').put('q',q); w=v; w.put('q','x'); return v.html()`,
			`v=pages.open('list.pt'); v.put('q',q); v.put(q='x'); return v`,
			`d={'q':q}; setattr(d,'q','x'); return pages.show('list.pt',d)`,
			`v=pages.open('list.pt').put('q',q); v.reset(); return v.html()`,
		},
	} {
		for _, body := range bodies {
			shown := false // with its page: an output of the route that is asked without one is no page call
			for _, u := range pageProject(t, map[string]string{"v/list.pt": "<p>${q}</p>", "v/user.pt": "<p>${user.q}</p>", "app.py": before + body + "\n"}) {
				shown = shown || shownText(u, analysis.TemplateSource) != "" && !slices.ContainsFunc(u.Gaps, analysis.NothingToAsk)
			}
			if shown != asked {
				t.Errorf("%s: asked %v, want %v", body, shown, asked)
			}
		}
	}
}

// TestHeldNextToAsked: a value that was set earlier has a record of its own next to the one that the call hands over.
func TestHeldNextToAsked(t *testing.T) {
	_, uses := pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q} ${n}</p>",
		"app.py": "import made_up\n\ndef run(a, b):\n    v = made_up.pages()\n    v.put('n', b)\n    return v.show('list', q=a)\n"})
	held := func(u analysis.CandidateUse) bool { return slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) }
	if len(uses) != 2 || recordTexts(uses) != "sure n" || uses[0].ID == uses[1].ID || uses[0].Dependencies[0].Source.Span == uses[1].Dependencies[0].Source.Span {
		t.Errorf("%d records: %+v", len(uses), uses)
	} // Two values that start with the same part of the request: the one that is certain does not take the place of the other.
	_, uses = pageCallTexts(t, map[string]string{"web/list.pt": "<p>${q} ${rows}</p>",
		"app.py": "import made_up\n\ndef run(a):\n    d = {'n': a}\n    made_up.fill(d)\n    return made_up.show('list', q=a, rows=d)\n"})
	if len(uses) != 2 || held(uses[0]) == held(uses[1]) {
		t.Errorf("one source: %d records: %+v", len(uses), uses)
	}

}

// TestEveryChange puts each way to replace a value together with each way to hand it over. No pair may be asked about.
func TestEveryChange(t *testing.T) {
	changes := []string{"d['q']='x'", "d[k]='x'", "del d['q']", "d.update(q='x')", "d.pop('q')", "d.clear()", "d |= {'q':'x'}", "e=d; e['q']='x'", "d['q'],n='x',1", "clean(d)", "pages.clean(d)", "[d.pop(n) for n in list(d)]", "f=lambda: d.clear(); f()", "d={**d,'q':'x'}", "d=dict(d,q='x')"}
	maps := []string{"{'q':q}", "{'q':q,'name':name}", "dict(q=q,name=name)", "{**pages.more(),'q':q}"}
	hands := []string{"d", "**d", "{**d}", "dict(d)", "{'q':d['q'],'name':name}", "q=d['q'],name=name"}
	outs := []string{"return pages.show('list.pt',%s)", "html=pages.show('list.pt',%s); return html", "return pages.open('list.pt').fill(%s)", "v=pages.open('list.pt'); return v.fill(%s)"}
	var code []string
	add := func(line string) { code = append(code, line) }
	for _, m := range maps {
		for _, hand := range hands {
			for o, out := range outs {
				if o > 0 && hand != hands[0] {
					continue // each change with each hand-over, and with each output
				}
				show := fmt.Sprintf(out, hand)
				for _, change := range changes {
					add("d=" + m + "; " + change + "; " + show)
				}
				if hand == "d" && !strings.HasPrefix(m, "dict") { // the control: the same code without a change is asked about
					add("d=" + m + "; " + show + " # weak")
				}
			}
		}
	}
	for _, change := range []string{"v.put('q','x')", "v.put(q='x')", "v.clear()", "v.vars={}", "w=v; w.put('q','x')", "clean(v)"} {
		add("v=pages.open('list.pt',q=q,name=name); " + change + "; return v.html()")
		add("v=pages.open('list.pt').fill(q=q,name=name); " + change + "; return v.html()")
	}
	add("app.v=pages.open('list.pt',q=q,name=name); app.v.put('q','x'); return app.v.html()")
	add("return pages.open('list.pt',q=q,name=name).put('q','x').html()")
	for _, change := range []string{"request.args['q']='x'", "del request.args['q']", "request.args.update(q='x')", "clean(request.args)", "b=request.args; b['q']='x'"} {
		for _, out := range []string{"return pages.show('list.pt',%s)", "f=lambda: pages.show('list.pt',%s); return f()", "return db.find(lambda rows: pages.show('list.pt',%s))"} {
			add(change + "; " + fmt.Sprintf(out, "request.args"))
			add(change + "; " + fmt.Sprintf(out, "**request.args"))
			add(change + "; " + fmt.Sprintf(out, "rows=request.args"))
		}
	}
	add("b=request.args; b['q']='x'; f=lambda: pages.show('list.pt',b); return f()")
	add("return pages.show('list.pt',request.args) # weak")
	add("f=lambda: pages.show('list.pt',request.args); return f() # weak")
	// Two calls for one output: the certain one does not bring the held value of the other one back.
	add("return pages.open('list.pt').put('q',q).put('q','x').put('name',name).html()")
	add("d={'q':q}; d['q']='x'; return pages.show('list.pt',d)+pages.show('list.pt',{'name':name})")
	add("return pages.open('list.pt').fill(q=q,name=name).put(name='x').html()")
	const imports = "from flask import Flask, request\nimport made_up as pages\napp = Flask(__name__)\n"
	files := map[string]string{"v/list.pt": "<p>${q} ${name} ${rows}</p>", "app.py": imports}
	for i, line := range code {
		file, start := "app.py", "q=request.args.get('q'); name=request.form.get('name'); k='q'; "
		if strings.Contains(line, "request.args") { // the file owns request, so another route in it counts too
			file, start = fmt.Sprintf("r%d.py", i), ""
			files[file] = imports
		}
		files[file] += fmt.Sprintf("@app.route('/%d')\ndef f%d(): %s%s\n", i, i, start, line)
	}
	asked := map[int]bool{}
	for _, u := range pageProject(t, files) {
		if shownText(u, analysis.TemplateSource) != "" && !slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) && slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return d.Source.Text == "request.args" }) {
			var i int
			line := strings.Split(files[u.Sink.Span.File], "\n")[u.Sink.Span.StartLine-1]
			if _, err := fmt.Sscanf(line, "def f%d()", &i); err != nil {
				t.Fatal(err)
			}
			asked[i] = true
		}
	}
	for i, line := range code {
		if want := strings.HasSuffix(line, "# weak"); asked[i] != want {
			t.Errorf("%s: asked %v, want %v", line, asked[i], want)
		}
	}
}
