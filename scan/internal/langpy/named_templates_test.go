package langpy

import (
	"fmt"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A template that a call names is read in any framework: the file is found in a folder
// named templates, and the values come from keywords or a dictionary.
func TestNamedTemplates(t *testing.T) {
	django := map[string]string{
		"shop/urls.py": "from django.urls import path\nfrom . import views\nurlpatterns = [path('a/', views.a), path('b/', views.b), path('c/', views.c), path('d/', views.d), path('e/', views.e)]\n",
		"shop/views.py": `from django.shortcuts import render
def a(request):
    return render(request, 'shop/plain.html', {'q': request.GET['q']})
def b(request):
    return render(request, 'shop/off.html', {'q': request.GET['q']})
def c(request):
    context = {'q': request.GET['q']}
    return render(request, 'shop/safe.html', context)
def d(request):
    return render(request, 'shop/child.html', {'q': request.GET['q']})
def e(request):
    return render(request, 'shop/script.html', {'q': request.GET['q']})
`,
		"shop/templates/shop/plain.html":  "<p>{{ q }}</p>",
		"shop/templates/shop/off.html":    "{% autoescape off %}<p>{{ q }}</p>{% endautoescape %}",
		"shop/templates/shop/safe.html":   "<p>{{ q|safe }}</p>",
		"templates/base.html":             "<main>{% block body %}{% endblock %}</main>",
		"shop/templates/shop/child.html":  "{% extends 'base.html' %}{% block body %}<p>{{ q }}</p><p>{{ q|safe }}</p>{% endblock %}",
		"shop/templates/shop/script.html": "<script>const q = '{{ q }}';</script>",
	}
	fastapi := map[string]string{
		"main.py": `from fastapi import FastAPI, Request
from fastapi.templating import Jinja2Templates
app = FastAPI()
templates = Jinja2Templates(directory="templates")
@app.get("/a")
def a(request: Request, q: str):
    return templates.TemplateResponse("off.html", {"request": request, "q": q})
`,
		"templates/off.html": "{% autoescape false %}<p>{{ q }}</p>{% endautoescape %}",
	}
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string // protection and context of each record, in order
	}{
		{"django", django, []string{"raw html_text", "raw html_text", "raw html_text", "unknown script"}},
		{"fastapi", fastapi, []string{"raw html_text"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Analyze(pythonFixture(t, tt.files), "")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, u := range pythonXSSOnly(r.Uses) {
				got = append(got, u.XSS.Protection+" "+u.XSS.OutputContext)
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("records %v, want %v", got, tt.want)
			}
		})
	}
}

// TestNamedTemplatesEscaping: an output that the template escapes gets no record only when
// the value is not marked as markup, the templates it extends are read and do not change
// escaping, and no code of the project turns escaping off.
func TestNamedTemplatesEscaping(t *testing.T) {
	django := func(view string, extra map[string]string) map[string]string {
		files := map[string]string{
			"shop/urls.py":                   "from django.urls import path\nfrom . import views\nurlpatterns = [path('a/', views.a)]\n",
			"shop/views.py":                  "from django.shortcuts import render\nfrom django.utils.safestring import mark_safe, SafeString\n" + view,
			"shop/templates/shop/plain.html": "<p>{{ q }}</p>",
		}
		for k, v := range extra {
			files[k] = v
		}
		return files
	}
	const plain = "def a(request):\n    return render(request, 'shop/plain.html', {'q': request.GET['q']})\n"
	const child = "def a(request):\n    return render(request, 'shop/child.html', {'q': request.GET['q']})\n"
	chain := func(top string) map[string]string {
		return map[string]string{
			"templates/base0.html":           top,
			"templates/base.html":            "{% extends 'base0.html' %}{% block body %}<main>{% block content %}{% endblock %}</main>{% endblock %}",
			"shop/templates/shop/child.html": "{% extends 'base.html' %}{% block content %}<p>{{ q }}</p>{% endblock %}",
		}
	}
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"escaped", django(plain, nil), nil},
		{"mark_safe in the view", django("def a(request):\n    return render(request, 'shop/plain.html', {'q': mark_safe(request.GET['q'])})\n", nil), []string{"raw html_text"}},
		{"SafeString in the view", django("def a(request):\n    return render(request, 'shop/plain.html', {'q': SafeString(request.GET['q'])})\n", nil), []string{"raw html_text"}},
		{"mark_safe in a helper", django("def notes(x):\n    return mark_safe('<p>' + x + '</p>')\ndef a(request):\n    return render(request, 'shop/plain.html', {'q': notes(request.GET['q'])})\n", nil), []string{"raw html_text"}},
		{"two parents that escape", django(child, chain("<html>{% block body %}{% endblock %}</html>")), nil},
		{"grandparent turns escaping off", django(child, chain("{% autoescape off %}{% block body %}{% endblock %}{% endautoescape %}")), []string{"unknown html_text"}},
		{"grandparent not found", django(child, map[string]string{
			"templates/base.html":            "{% extends 'missing.html' %}{% block content %}{% endblock %}",
			"shop/templates/shop/child.html": "{% extends 'base.html' %}{% block content %}<p>{{ q }}</p>{% endblock %}",
		}), []string{"unknown html_text"}},
		{"settings turn escaping off", django(plain, map[string]string{
			"site/settings.py": "TEMPLATES = [{'BACKEND': 'django.template.backends.django.DjangoTemplates', 'APP_DIRS': True, 'OPTIONS': {'autoescape': False}}]\n",
		}), []string{"unknown html_text"}},
		{"Jinja environment without escaping", django(plain, map[string]string{"site/jinja.py": "import jinja2\nenv = jinja2.Environment(autoescape=False)\n"}), []string{"unknown html_text"}},
		// A wrapper under a name that another package gives it, and under an alias.
		{"mark_safe of django.utils.html", django("from django.utils.html import mark_safe as trusted\ndef a(request):\n    return render(request, 'shop/plain.html', {'q': trusted(request.GET['q'])})\n", nil), []string{"raw html_text"}},
		{"SafeText", django("from django.utils.safestring import SafeText\ndef a(request):\n    return render(request, 'shop/plain.html', {'q': SafeText(request.GET['q'])})\n", nil), []string{"raw html_text"}},
		{"safe filter as a function", django("from django.template.defaultfilters import safe\ndef a(request):\n    return render(request, 'shop/plain.html', {'q': safe(request.GET['q'])})\n", nil), []string{"raw html_text"}},
		// A helper past the limit can mark the value: its limit keeps the output.
		{"helper past the limit", django("def h1(x):\n    return h2(x)\ndef h2(x):\n    return h3(x)\ndef h3(x):\n    return h4(x)\ndef h4(x):\n    return mark_safe(x)\n"+
			"def a(request):\n    return render(request, 'shop/plain.html', {'q': h1(request.GET['q'])})\n", nil), []string{"unknown html_text"}},
		// The parent places the block of the output.
		{"parent places the block in a script", django(child, map[string]string{
			"templates/base.html":            "<html><script>{% block js %}{% endblock %}</script></html>",
			"shop/templates/shop/child.html": "{% extends 'base.html' %}{% block js %}var q = {{ q }};{% endblock %}",
		}), []string{"unknown script"}},
		{"parent places the block in an unquoted attribute", django(child, map[string]string{
			"templates/base.html":            "<html><body class={% block cls %}{% endblock %}></body></html>",
			"shop/templates/shop/child.html": "{% extends 'base.html' %}{% block cls %}{{ q }}{% endblock %}",
		}), []string{"unknown unquoted_attribute"}},
		{"parent places the block in a quoted attribute", django(child, map[string]string{
			"templates/base.html":            "<html><body class=\"{% block cls %}{% endblock %}\"></body></html>",
			"shop/templates/shop/child.html": "{% extends 'base.html' %}{% block cls %}{{ q }}{% endblock %}",
		}), nil},
		{"no parent places the block", django(child, map[string]string{
			"templates/base.html":            "<html>{% block body %}{% endblock %}</html>",
			"shop/templates/shop/child.html": "{% extends 'base.html' %}{% block other %}<p>{{ q }}</p>{% endblock %}",
		}), []string{"unknown html_text"}},
		// A name from a table of constants is any of its values: each template is read.
		{"table of template names", django("PAGES = {'a': 'shop/plain.html', 'b': 'shop/raw.html'}\ndef a(request):\n    name = PAGES.get(request.GET['p'], 'shop/plain.html')\n    return render(request, name, {'q': request.GET['q']})\n",
			map[string]string{"shop/templates/shop/raw.html": "<p>{{ q|safe }}</p>"}), []string{"raw html_text"}},
		{"table of template names in the call", django("PAGES = {'a': 'shop/plain.html', 'b': 'shop/raw.html'}\ndef a(request):\n    return render(request, PAGES[request.GET['p']], {'q': request.GET['q']})\n",
			map[string]string{"shop/templates/shop/raw.html": "<p>{{ q|safe }}</p>"}), []string{"raw html_text"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Analyze(pythonFixture(t, tt.files), "")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, u := range pythonXSSOnly(r.Uses) {
				got = append(got, u.XSS.Protection+" "+u.XSS.OutputContext)
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("records %v, want %v", got, tt.want)
			}
		})
	}
}

// TestTemplateOutputWrappers: in Flask too, a wrapper that another package gives its own
// name passes the value unescaped, and a helper past the limit keeps the output unknown.
func TestTemplateOutputWrappers(t *testing.T) {
	flask := func(imports, helpers, expr string) map[string]string {
		return map[string]string{
			"app.py":               "from flask import Flask, request, render_template\n" + imports + "app = Flask(__name__)\n" + helpers + "@app.get('/a')\ndef a():\n    return render_template('plain.html', q=" + expr + ")\n",
			"templates/plain.html": "<p>{{ q }}</p>",
		}
	}
	const deep = "def h1(x):\n    return h2(x)\ndef h2(x):\n    return h3(x)\ndef h3(x):\n    return h4(x)\ndef h4(x):\n    return Markup(x)\n"
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"escaped", flask("", "", "request.args['q']"), "[encoded html_text]"},
		{"flask.Markup", flask("from flask import Markup\n", "", "Markup(request.args['q'])"), "[raw html_text]"},
		{"jinja2.Markup", flask("import jinja2\n", "", "jinja2.Markup(request.args['q'])"), "[raw html_text]"},
		{"helper past the limit", flask("from markupsafe import Markup\n", deep, "h1(request.args['q'])"), "[unknown html_text]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Analyze(pythonFixture(t, tt.files), "")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, u := range pythonXSSOnly(r.Uses) {
				got = append(got, u.XSS.Protection+" "+u.XSS.OutputContext)
			}
			if fmt.Sprint(got) != tt.want {
				t.Errorf("records %v, want %s", got, tt.want)
			}
		})
	}
}

// TestNamedTemplatesThroughProjectFunctions: a function of the project that gets a
// template name is followed, not read as a call that renders, so what it does keeps its
// records under the route, and the template it renders with that name is still read.
func TestNamedTemplatesThroughProjectFunctions(t *testing.T) {
	files := map[string]string{
		"shop/urls.py": "from django.urls import path\nfrom . import views\nurlpatterns = [path('a/', views.a)]\n",
		"shop/views.py": "from django.shortcuts import render\nfrom django.db import connection\n" +
			"def page(request, name, q):\n    connection.cursor().execute(\"SELECT * FROM t WHERE a = '%s'\" % q)\n    return render(request, name, {'q': q})\n" +
			"def a(request):\n    return page(request, 'shop/off.html', q=request.GET['q'])\n",
		"shop/templates/shop/off.html": "{% autoescape off %}<p>{{ q }}</p>{% endautoescape %}",
	}
	r, err := Analyze(pythonFixture(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	route := ""
	for _, e := range r.Entries {
		if e.Kind != "function" {
			route = e.ID
		}
	}
	var got []string
	for _, u := range r.Uses {
		if u.EntryID == route && (u.Kind == "sql_query_candidate" || u.Kind == "xss_candidate") {
			got = append(got, fmt.Sprintf("%s %d", u.Kind, u.Sink.Span.StartLine))
		}
	}
	if fmt.Sprint(got) != "[sql_query_candidate 4 xss_candidate 1]" {
		t.Errorf("records of the route %v", got)
	}
}

// TestNamedTemplatesHandedOver: a dictionary handed over by keyword gives its fields like
// one handed over by position, and a template named by keyword is read. When a value
// handed over is not a name, a literal or a dictionary (a call, dict(...), a splat), its
// fields are not known: the template is not read by name, and the call keeps the data on
// its way (a record at the call).
func TestNamedTemplatesHandedOver(t *testing.T) {
	django := func(view string) map[string]string {
		return map[string]string{
			"shop/urls.py":                 "from django.urls import path\nfrom . import views\nurlpatterns = [path('a/', views.a)]\n",
			"shop/views.py":                "from django.shortcuts import render\nfrom django.http import HttpResponse\nfrom django.template.loader import render_to_string\nimport pkgx\n" + view,
			"shop/templates/shop/raw.html": "<p>{{ q|safe }}</p>",
		}
	}
	fastapi := func(call, template string) map[string]string {
		return map[string]string{
			"main.py":          "from fastapi import FastAPI, Request\nfrom fastapi.templating import Jinja2Templates\napp = FastAPI()\ntemplates = Jinja2Templates(directory=\"templates\")\n@app.get(\"/a\")\ndef a(request: Request, q: str):\n    return " + call + "\n",
			"templates/t.html": template,
		}
	}
	const build = "def build(request):\n    return {'q': request.GET['q']}\n"
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string // protection, context and file of each record
	}{
		{"context by keyword", django("def a(request):\n    return render(request, 'shop/raw.html', context={'q': request.GET['q']})\n"), "[raw html_text shop/templates/shop/raw.html]"},
		{"template and context by keyword", django("def a(request):\n    return render(request, template_name='shop/raw.html', context={'q': request.GET['q']})\n"), "[raw html_text shop/templates/shop/raw.html]"},
		{"render_to_string with context by keyword", django("def a(request):\n    return HttpResponse(render_to_string('shop/raw.html', context={'q': request.GET['q']}))\n"), "[raw html_text shop/templates/shop/raw.html]"},
		{"fastapi, every value by keyword", fastapi("templates.TemplateResponse(request=request, name=\"t.html\", context={\"q\": q})", "{{ q|safe }}"), "[raw html_text templates/t.html]"},
		{"a call that builds the context", django(build + "def a(request):\n    return HttpResponse(render_to_string('shop/raw.html', build(request), request=request))\n"), "[unknown html_text shop/views.py]"},
		{"dict()", django("def a(request):\n    return HttpResponse(render_to_string('shop/raw.html', dict(q=request.GET['q']), request=request))\n"), "[unknown html_text shop/views.py]"},
		{"a splat in the dictionary", django("def a(request):\n    extra = {'q': request.GET['q']}\n    return HttpResponse(render_to_string('shop/raw.html', {**extra, 'a': 1}, request=request))\n"), "[unknown html_text shop/views.py]"},
		{"a name from a call of a package", django("def a(request):\n    ctx = pkgx.make(request.GET)\n    return HttpResponse(render_to_string('shop/raw.html', ctx, request=request))\n"), "[unknown html_text shop/views.py]"},
		// Jinja whitespace control is read in every tag.
		{"autoescape false with whitespace control", fastapi("templates.TemplateResponse(\"t.html\", {\"request\": request, \"q\": q})", "{%- autoescape false -%}<p>{{- q -}}</p>{%- endautoescape -%}"), "[raw html_text templates/t.html]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Analyze(pythonFixture(t, tt.files), "")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, u := range pythonXSSOnly(r.Uses) {
				got = append(got, u.XSS.Protection+" "+u.XSS.OutputContext+" "+u.Sink.Span.File)
			}
			if fmt.Sprint(got) != tt.want {
				t.Errorf("records %v, want %s", got, tt.want)
			}
		})
	}
}

// Data handed to a named template that no read output writes goes on like the result of a
// call that is not read: an include, a parent's own output, a loop, a with, a dictionary
// built by dict() or with a key that is not a literal.
func TestNamedTemplatesDataNotWritten(t *testing.T) {
	django := func(view string, templates map[string]string) map[string]string {
		files := map[string]string{
			"shop/urls.py":                 "from django.urls import path\nfrom . import views\nurlpatterns = [path('a/', views.a)]\n",
			"shop/views.py":                "from django.http import HttpResponse\nfrom django.template.loader import render_to_string\n" + view,
			"shop/templates/shop/raw.html": "<p>{{ q|safe }}</p>",
		}
		for k, v := range templates {
			files[k] = v
		}
		return files
	}
	const unknown = "[unknown html_text shop/views.py]"
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"dict() in a name", django("def a(request):\n    ctx = dict(q=request.GET['q'])\n    return HttpResponse(render_to_string('shop/raw.html', ctx, request=request))\n", nil), unknown},
		{"a key that is not a literal", django("def a(request):\n    k = 'q'\n    return HttpResponse(render_to_string('shop/raw.html', {k: request.GET['q']}, request=request))\n", nil), unknown},
		{"an include", django("def a(request):\n    return HttpResponse(render_to_string('shop/inc.html', {'q': request.GET['q']}))\n", map[string]string{"shop/templates/shop/inc.html": "<div>{% include 'shop/raw.html' %}</div>"}), unknown},
		{"a loop", django("def a(request):\n    return HttpResponse(render_to_string('shop/l.html', {'tags': request.GET.getlist('t')}))\n", map[string]string{"shop/templates/shop/l.html": "{% for t in tags %}<li>{{ t|safe }}</li>{% endfor %}"}), unknown},
		{"a with", django("def a(request):\n    return HttpResponse(render_to_string('shop/w.html', {'q': request.GET['q']}))\n", map[string]string{"shop/templates/shop/w.html": "{% with x=q %}<p>{{ x|safe }}</p>{% endwith %}"}), unknown},
		{"a list of dictionaries in a loop", django("def a(request):\n    rows = [{'n': request.GET['q']}]\n    return HttpResponse(render_to_string('shop/l.html', {'rows': rows}))\n", map[string]string{"shop/templates/shop/l.html": "{% for r in rows %}{{ r.n|safe }}{% endfor %}"}), unknown},
		{"a nested dictionary written in an include", django("def a(request):\n    return HttpResponse(render_to_string('shop/inc.html', {'form': {'q': request.GET['q']}}))\n", map[string]string{"shop/templates/shop/inc.html": "{% include 'shop/p.html' %}", "shop/templates/shop/p.html": "{{ form.q|safe }}"}), unknown},
		{"escaped, then written again in an include", django("def a(request):\n    return HttpResponse(render_to_string('shop/e.html', {'q': request.GET['q']}))\n", map[string]string{"shop/templates/shop/e.html": "<h1>{{ q }}</h1>{% include 'shop/raw.html' %}"}), unknown},
		{"escaped, then written by the parent", django("def a(request):\n    return HttpResponse(render_to_string('shop/c.html', {'q': request.GET['q']}))\n", map[string]string{"shop/templates/base.html": "<title>{{ q|safe }}</title>{% block b %}{% endblock %}", "shop/templates/shop/c.html": "{% extends 'base.html' %}{% block b %}<h1>{{ q }}</h1>{% endblock %}"}), unknown},
		{"escaped, then a filter argument", django("def a(request):\n    return HttpResponse(render_to_string('shop/f.html', {'q': request.GET['q']}))\n", map[string]string{"shop/templates/shop/f.html": "<h1>{{ q }}</h1><p>{{ 'x'|add:q|safe }}</p>"}), unknown},
		{"escaped only, read whole", django("def a(request):\n    return HttpResponse(render_to_string('shop/p.html', {'q': request.GET['q']}))\n", map[string]string{"shop/templates/shop/p.html": "{% if q %}<h1>{{ q }}</h1>{% endif %}"}), "[]"},
		{"a tag inside a comment", django("def a(request):\n    return HttpResponse(render_to_string('shop/k.html', {'q': request.GET['q']}))\n", map[string]string{"shop/templates/shop/k.html": "{# {% if #}{% include 'shop/raw.html' %}<p>{{ q }}</p>"}), unknown},
		{"two extends", django("def a(request):\n    return HttpResponse(render_to_string('shop/x.html', {'q': request.GET['q']}))\n", map[string]string{"shop/templates/base.html": "{% block b %}{% endblock %}", "shop/templates/shop/x.html": "{% extends 'base.html' %}{% extends 'base.html' %}{% block b %}<h1>{{ q }}</h1>{% endblock %}"}), unknown},
		{"written by a read output", django("def a(request):\n    return HttpResponse(render_to_string('shop/raw.html', {'q': request.GET['q']}))\n", nil), "[raw html_text shop/templates/shop/raw.html]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Analyze(pythonFixture(t, tt.files), "")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, u := range pythonXSSOnly(r.Uses) {
				got = append(got, u.XSS.Protection+" "+u.XSS.OutputContext+" "+u.Sink.Span.File)
			}
			if fmt.Sprint(got) != tt.want {
				t.Errorf("records %v, want %s", got, tt.want)
			}
		})
	}
}

// TestNamedTemplateKeepsOneOrder: two runs give the same records, whatever the order of the map in which the values are.
func TestNamedTemplateKeepsOneOrder(t *testing.T) {
	files := map[string]string{"templates/list.html": "<p>{% include 'part.html' %}</p>",
		"app.py": "import flask\nimport made_up\n\napp = flask.Flask(__name__)\n\n@app.route('/s')\ndef run():\n    a = flask.request.args.get('a')\n    b = flask.request.args.get('b')\n    c = flask.request.args.get('c')\n    d = flask.request.args.get('d')\n    return made_up.show('list.html', {'a': a, 'b': b, 'c': c, 'd': d})\n"}
	inputs := func() (out []int) {
		for _, u := range pageProject(t, files) {
			for _, d := range u.Dependencies {
				for _, e := range append([]analysis.Evidence{d.Source}, d.Transfers...) {
					out = append(out, e.Span.StartByte)
				}
			}
		}
		return out
	}
	first := inputs()
	if len(first) < 4 {
		t.Fatalf("%d inputs", len(first))
	}
	for range 10 {
		if got := inputs(); !slices.Equal(got, first) {
			t.Fatalf("%v, and then %v", first, got)
		}
	}
}
