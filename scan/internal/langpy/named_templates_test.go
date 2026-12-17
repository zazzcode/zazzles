package langpy

import (
	"fmt"
	"testing"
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
