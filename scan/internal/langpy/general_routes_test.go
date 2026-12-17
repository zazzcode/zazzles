package langpy

import (
	"slices"
	"strings"
	"testing"
)

func TestRoutesKnownByTheirShape(t *testing.T) {
	const page = "def page(request, a):\n    os.system(a)\n"
	const view = "class Page(kit.View):\n    def get(self, request):\n        os.system(request.GET['a'])\n    def post(self, request):\n        pass\n"
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"decorator with a verb":            {"app = kit.App()\n@app.get('/a')\n" + page, []string{"GET /a 6"}},
		"decorator without a verb":         {"app = kit.App()\n@app.route('/a')\n" + page, []string{"ALL /a 6"}},
		"decorator with a list of verbs":   {"app = kit.App()\n@app.route('/a', methods=['GET', 'POST'])\n" + page, []string{"GET /a 6", "POST /a 6"}},
		"call with a function":             {page + "kit.add('/a', page)\n", []string{"ALL /a 4"}},
		"call with the verb first":         {page + "kit.add('POST', '/a', page)\n", []string{"POST /a 4"}},
		"the last function is the handler": {"def check(request):\n    pass\n" + page + "kit.add('/a', check, page)\n", []string{"ALL /a 6"}},
		"call with a class":                {view + "kit.add('/a', Page)\n", []string{"GET /a 5", "POST /a"}},
		"call with as_view":                {view + "kit.add('/a', Page.as_view())\n", []string{"GET /a 5", "POST /a"}},
		"row of a table":                   {page + "ROUTES = [('/a', page)]\n", []string{"ALL /a 4"}},
		"path in a constant":               {"START = '/v1'\n" + page + "kit.add(START + '/a', page)\n", []string{"ALL /v1/a 5"}},

		"client of a package":   {"import requests\n" + page + "requests.get('/a', page)\n", []string{"function page 5"}},
		"file path":             {page + "os.path.join('/a', page)\n", []string{"function page 4"}},
		"text that is no path":  {page + "kit.on('changed', page)\n", []string{"function page 4"}},
		"path without function": {page + "kit.add('/a', 'b')\n", []string{"function page 4"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"main.py": "import os\nimport kit\n" + tt.source})
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

// The handler of these routes is inherited. The methods that the class does have are
// called by the package, so a dangerous call in one belongs to the route.
func TestRoutesOfClassesWithoutAHandler(t *testing.T) {
	const imports = "import os\nfrom django.urls import path\nfrom kit import views\n"
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"class of a package":                  {"urlpatterns = [path('a/', views.Login.as_view())]\n", []string{"ALL /a/"}},
		"pages of a package":                  {"urlpatterns = [path('a/', views.site.urls)]\n", []string{"ALL /a/"}},
		"call that is used for another route": {"def page(request):\n    pass\nviews.add('/b', page)\nviews.add('/a', views.login)\nviews.other('/c', views.login)\n", []string{"ALL /a", "ALL /b"}},
		"own class with fields only":          {"class Edit(views.Update):\n    name = 'b'\nurlpatterns = [path('a/', Edit.as_view())]\n", []string{"ALL /a/"}},
		"own method that the package calls":   {"class Edit(views.Update):\n    def form_valid(self, form):\n        os.system(form.data['a'])\nurlpatterns = [path('a/', Edit.as_view())]\n", []string{"ALL /a/ 6"}},
		"names for the verbs": {"class Edit(views.Set):\n    def one(self, request):\n        os.system(request.data['a'])\nurlpatterns = [path('a/', Edit.as_view({'get': 'one', 'patch': 'partial_update'}))]\n",
			[]string{"GET /a/ 6", "PATCH /a/"}},
		"own class that answers nothing": {"class Edit:\n    name = 'b'\nurlpatterns = [path('a/', Edit.as_view())]\n", []string{"ALL /a/"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"main.py": imports + tt.source})
			if got := entryRecords(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
			for _, e := range r.Entries {
				if strings.Count(e.Name, " ") == 1 && !gapKind(e.Gaps, "framework_unknown") {
					t.Errorf("%s: gaps %+v", e.Name, e.Gaps)
				}
			}
		})
	}
}

func TestRoutesBelowAMountedPath(t *testing.T) {
	r := pythonReport(t, map[string]string{
		"site/__init__.py": "", "shop/__init__.py": "",
		"site/urls.py":  "from django.urls import include, path\nurlpatterns = [path('shop/', include('shop.urls')), path('old/', include('shop.urls'))]\n",
		"shop/urls.py":  "from django.urls import path\nfrom shop import views\nurlpatterns = [path('find/<str:name>/', views.find)]\n",
		"shop/views.py": "import os\ndef find(request, name):\n    os.system(name)\n",
	})
	want := []string{"ALL /old/find/<str:name>/ 3", "ALL /shop/find/<str:name>/ 3"}
	if got := entryRecords(t, r); !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
}

// The registration and the handler stand in two files. A place in one of them is not a
// place in the other, which can be shorter.
func TestAHandlerInAnotherFileThatAnswersHTML(t *testing.T) {
	for name, pad := range map[string][2]string{
		"long registration file": {strings.Repeat("# filler\n", 400), ""},
		"long handler file":      {"", strings.Repeat("# filler\n", 400)},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{
				"urls.py":  pad[0] + "from django.urls import path\nimport pages\nurlpatterns = [path('a/', pages.show)]\n",
				"pages.py": pad[1] + "from django.http import HttpResponse\ndef show(request):\n    return HttpResponse('<b>' + request.GET['q'] + '</b>')\n",
			})
			found := false
			for _, u := range r.Uses {
				for _, e := range u.Context {
					if u.Kind == "xss_candidate" && e.Kind == "render_binding" && e.Span.File == "urls.py" {
						found = e.Text == "path('a/', pages.show)"
					}
				}
			}
			if !found {
				t.Errorf("no record with the registration: %q", entryRecords(t, r))
			}
		})
	}
}

// A value that a class of a package gives its subclass comes from outside; one that the
// project sets does not.
func TestFieldsOfAClassOfAPackage(t *testing.T) {
	r := pythonReport(t, map[string]string{"main.py": "import os\nimport kit\nclass Jobs(kit.Base):\n    folder = 'b'\n    def outside(self):\n        os.system(self.request.data)\n    def own(self):\n        os.system(self.folder)\n"})
	if got, want := entryRecords(t, r), []string{"function Jobs.outside 6"}; !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
}

// A framework that the scanner knows has readers of the request that it does not know.
// Their values come from outside like the others.
func TestUnknownReadersOfAKnownRequest(t *testing.T) {
	for _, read := range []string{"request.query['a']", "request.match_info['a']", "request.match_info.get('a')", "(await request.post())['a']", "(await request.json())['a']", "request.path", "(await (await request.multipart()).next()).filename"} {
		for name, source := range map[string]string{
			"aiohttp": "import os\nfrom aiohttp import web\nasync def show(request):\n    os.system('ls ' + " + read + ")\napp = web.Application()\napp.add_routes([web.post('/a', show)])\n",
			"flask":   "import os\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.post('/a')\nasync def show():\n    os.system('ls ' + " + read + ")\n",
		} {
			r := pythonReport(t, map[string]string{"main.py": source})
			if got := entryRecords(t, r); len(got) != 1 || strings.Count(got[0], " ") != 2 {
				t.Errorf("%s, %s: entries %q", name, read, got)
			}
		}
	}
}
