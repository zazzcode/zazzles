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
