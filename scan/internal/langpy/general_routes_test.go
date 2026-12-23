package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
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

// Of several functions beside a path the handler is the one under the name handler, else
// the last one without a keyword, else the last one. The function that is not the handler
// has an entry of its own.
func TestTheHandlerOfACallWithNamedFunctions(t *testing.T) {
	const functions = "import os\nimport kit\nfrom kit import views\n" +
		"def show(request, a):\n    os.system(a)\n" +
		"def audit(request, b):\n    os.system(b)\n" +
		"class Item(kit.Model):\n    name = 'b'\n" +
		"class Plain:\n    name = 'b'\n" +
		"class Page(kit.View):\n    def get(self, request):\n        os.system(request.GET['a'])\n" +
		"class Edit(views.Update):\n    name = 'b'\n" +
		"VERBS = ['GET']\nNAME = 'b'\nopts = kit.options()\napp = kit.App()\n"
	const show, audit, page = "function show 5", "function audit 7", "function Page.get 14"
	for name, tt := range map[string]struct {
		call string
		want []string
	}{
		"a function and a guard":                                {"app.get('/a', show, guard=audit)", []string{"GET /a 5", audit, page}},
		"a function, a list of verbs and a guard":               {"app.add('/a', show, methods=['GET', 'POST'], guard=audit)", []string{"GET /a 5", "POST /a 5", audit, page}},
		"two functions and a guard":                             {"app.get('/a', audit, show, after=audit)", []string{"GET /a 5", audit, page}},
		"a wrapped function and a guard":                        {"app.get('/a', kit.wrap(show), guard=audit)", []string{"GET /a 5", audit, page}},
		"a function and a class for the answer":                 {"app.get('/a', show, model=Item)", []string{"GET /a 5", audit, page}},
		"a function and a handler of errors":                    {"app.get('/a', show, error_handler=audit)", []string{"GET /a 5", audit, page}},
		"a class and a guard":                                   {"app.add('/a', Page.as_view(), guard=audit)", []string{"GET /a 14", audit, show}},
		"only a keyword":                                        {"app.get('/a', run=show)", []string{"GET /a 5", audit, page}},
		"only a keyword that names the handler":                 {"app.get('/a', handler=show)", []string{"GET /a 5", audit, page}},
		"a guard and a named handler":                           {"app.get('/a', audit, handler=show)", []string{"GET /a 5", audit, page}},
		"a named handler before a named guard":                  {"app.get('/a', handler=show, guard=audit)", []string{"GET /a 5", audit, page}},
		"a named handler after a named guard":                   {"app.get(path='/a', guard=audit, handler=show)", []string{"GET /a 5", audit, page}},
		"a keyword of one framework":                            {"app.add_url_rule('/a', view_func=show)", []string{"ALL /a 5", audit, page}},
		"text, numbers, verbs and options that are no function": {"app.add('/a', 'name', 5, None, ['GET'], {'x': 1}, VERBS, NAME, run=show)", []string{"GET /a 5", audit, page}},

		"the last without a keyword before a keyword": {"app.add('/a', show, callback=audit)", []string{"ALL /a 5", audit, page}},
		"a function before the path and a guard":      {"app.add(show, '/a', guard=audit)", []string{"ALL /a 5", audit, page}},

		// A value that is not read, or that is no function, does not count.
		"the name of the route from the function": {"app.add_url_rule('/a', show.__name__, view_func=show)", []string{"ALL /a 5", audit, page}},
		"the name of the route from a parameter":  {"def reg(name):\n    app.add('/a', name, view_func=show)", []string{"ALL /a 5", audit, page}},
		"the application before the path":         {"kit.add_route(app, '/a', view_func=show)", []string{"ALL /a 5", audit, page}},
		"a module name before the path":           {"kit.register_page(__name__, path='/a', layout=show)", []string{"ALL /a 5", audit, page}},
		"a function and an unread view":           {"app.add('/a', show, view=opts)", []string{"ALL /a 5", audit, page}},
		"a function and an unread handler":        {"app.add('/a', show, handler=opts)", []string{"ALL /a 5", audit, page}},

		// Of several other keywords the last one counts.
		"two other keywords":           {"app.route('/a', apply=audit, callback=show)", []string{"ALL /a 5", audit, page}},
		"one function under two names": {"app.add('/a', run=show, doc=show)", []string{"ALL /a 5", audit, page}},

		// A class without a method for a request does not take the route of a function.
		"a class of data and a keyword":                      {"app.add('/a', Item, view_func=show)", []string{"ALL /a 5", audit, page}},
		"an object of a class of data and a keyword":         {"app.add('/a', Item(), view_func=show)", []string{"ALL /a 5", audit, page}},
		"a class without a base and a keyword":               {"app.add('/a', Plain, view_func=show)", []string{"ALL /a 5", audit, page}},
		"a function before a class with no method":           {"app.add('/a', audit, Edit.as_view())", []string{"ALL /a", audit, page, show}},
		"only a keyword, a class whose handler is inherited": {"app.add('/a', run=Edit)", []string{"ALL /a", audit, page, show}},

		// LIMIT: right without this rule, and the name does not say which one it is.
		"LIMIT: a guard and the handler under another word":   {"app.get('/a', audit, view=show)", []string{"GET /a 7", page, show}},
		"LIMIT: a function for errors under the name handler": {"app.get('/a', handler=audit, view=show)", []string{"GET /a 7", page, show}},

		// LIMIT: wrong without this rule too.
		"LIMIT: a view of a package and a guard":                     {"app.add('/a', views.login, guard=audit)", []string{"ALL /a 7", page, show}},
		"LIMIT: a named view of a package and a guard":               {"app.add('/a', handler=views.login, guard=audit)", []string{"ALL /a 7", page, show}},
		"LIMIT: a class whose handler is inherited, a guard":         {"app.add('/a', Edit.as_view(), guard=audit)", []string{"ALL /a 7", page, show}},
		"LIMIT: two other keywords, the guard last":                  {"app.get('/a', run=show, guard=audit)", []string{"GET /a 7", page, show}},
		"LIMIT: a function and a class of data under other keywords": {"app.add('/a', view_func=show, schema=Item)", []string{"ALL /a", audit, page, show}},
		"LIMIT: a function in a list":                                {"kit.Router(path='/a', route_handlers=[show], before_request=audit)", []string{"ALL /a 7", page, show}},
		"LIMIT: a function in parentheses":                           {"app.add('/a', (show), guard=audit)", []string{"ALL /a 7", page, show}},
	} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"main.py": functions + tt.call + "\n"})
			got := entryRecords(t, r)
			slices.Sort(got)
			slices.Sort(tt.want)
			if !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

// One handler on one path has a route for each method. The same method again is the same
// route, and so is a registration without a method beside one that has it.
func TestOneHandlerOnOnePathWithTwoMethods(t *testing.T) {
	const functions = "import os\nimport kit\ndef show(request, a):\n    os.system(a)\ndef audit(request, b):\n    os.system(b)\ndef third(request, c):\n    os.system(c)\n" +
		"class Item(kit.Model):\n    name = 'b'\nclass Set(kit.View):\n    def list(self, request):\n        os.system(request.GET['a'])\napp = kit.App()\n"
	const get, post, all, audit, set, third = "GET /a 4", "POST /a 4", "ALL /a 4", "function audit 6", "function Set.list 13", "function third 8"
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"two calls":                           {"app.get('/a', show)\napp.post('/a', show)", []string{get, post, audit, set, third}},
		"two calls with a guard":              {"app.get('/a', show, guard=audit)\napp.post('/a', show, guard=third)", []string{get, post, audit, set, third}},
		"two calls with a class of data":      {"app.get('/a', show, model=Item)\napp.post('/a', show, model=Item)", []string{get, post, audit, set, third}},
		"another function in the second call": {"app.get('/a', audit)\napp.post('/a', audit, view=show)", []string{"GET /a 6", "POST /a 6", set, "function show 4", third}},
		"two marks":                           {"@app.get('/a')\n@app.post('/a')\ndef page(d):\n    os.system(d)", []string{"GET /a 18", "POST /a 18", audit, set, "function show 4", third}},
		"two rows":                            {"ROUTES = [('GET', '/a', show), ('POST', '/a', show)]", []string{get, post, audit, set, third}},
		"a list of methods and one more":      {"app.add('/a', show, methods=['GET', 'POST'])\napp.put('/a', show)", []string{get, post, "PUT /a 4", audit, set, third}},
		"one method of a class for two verbs": {"app.add('/a', Set.as_view({'get': 'list', 'post': 'list'}))", []string{"GET /a 13", "POST /a 13", audit, "function show 4", third}},

		"the same method twice":                {"app.get('/a', show)\napp.get('/a', show)", []string{get, audit, set, third}},
		"the same method in two lists":         {"app.add('/a', show, methods=['GET', 'POST'])\napp.add('/a/', show, methods=['POST'])", []string{get, post, audit, set, third}},
		"the same method twice in one list":    {"app.add('/a', show, methods=['GET', 'get'])", []string{get, audit, set, third}},
		"the first method after a further one": {"app.get('/a', show)\napp.post('/a', show)\napp.get('/a', show)", []string{get, post, audit, set, third}},
		"two handlers on one path":             {"app.get('/a', show)\napp.get('/a', audit)", []string{get, "GET /a 6", set, third}},
		"no method and then one":               {"app.add('/a', show)\napp.post('/a', show)", []string{all, audit, set, third}},
		"one method and then none":             {"app.get('/a', show)\napp.add('/a', show)", []string{get, audit, set, third}},
		"a mark beside a route of Flask":       {"from flask import Flask\nweb = Flask(__name__)\n@web.get('/a')\n@kit.doc('/a', methods=['PUT'])\ndef page():\n    pass", []string{"GET /a", audit, set, "function show 4", third}},
		"a table of methods beside a guard":    {"app.add('/a', Set.as_view({'get': 'list'}), guard=audit)", []string{"GET /a 13", audit, "function show 4", third}},
		"a table of methods beside an item":    {"app.add('/a', Item, view=Set.as_view({'get': 'list'}))", []string{"GET /a 13", audit, "function show 4", third}},
	} {
		t.Run(name, func(t *testing.T) {
			got := entryRecords(t, pythonReport(t, map[string]string{"main.py": functions + tt.source + "\n"}))
			slices.Sort(tt.want)
			if !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

// A further method counts only with the same text before it, in the same block. A cache, a client or a
// check that gets the path and the handler too gives no method.
func TestAFurtherMethodStandsInTheSameBlock(t *testing.T) {
	const functions = "import os\nimport kit\nfrom kit import Route, web, get, post\ndef show(request, a):\n    os.system(a)\napp = kit.App()\n"
	const mark = "\ndef page(d):\n    os.system(d)"
	get, both := []string{"GET /a"}, []string{"GET /a", "POST /a"}
	for source, want := range map[string][]string{
		"app.get('/a', show)\npermissions.allow('/a', show, methods=['POST'])": get,
		"app.get('/a', show)\nacl.add('POST', '/a', show)":                     get,
		"app.get('/a', show)\ncache.delete('/a', show)":                        get,
		"app.get('/a', show)\nclient.post('/a', show)":                         get,
		"app.get('/a', show)\nqueue.put(('/a', show, 'DELETE'))":               get,
		"app.get('/a', show)\nCHECKED = [('/a', show, ['POST'])]":              get,
		"@app.get('/a')\n@kit.doc('/a', methods=['PUT'])" + mark:               get,
		"@app.get('/a')\n@limiter.limit('/a', methods=['POST'])" + mark:        get,
		"ROUTES = [('GET', '/a', show)]\nCHECKED = [('POST', '/a', show)]":     get,
		"queue.put(('/a', show, 'GET'))\nqueue.put(('/a', show, 'POST'))":      get,

		"@kit.get('/a')\n@kit.doc('/a', methods=['PUT'])" + mark:         get,
		"@kit.web.get('/a')\n@kit.web.doc('/a', methods=['PUT'])" + mark: get,

		// The same text before the method, in the same block.
		"@app.get('/a')\n@app.post('/a')" + mark:                                                                                          both,
		"app.get('/a', show)\n@app.post('/b')" + mark + "\napp.post('/a', show)":                                                          {"GET /a", "POST /a", "POST /b"},
		"app.router.add_get('/a', show)\napp.router.add_post('/a', show)":                                                                 both,
		"ROUTES = [kit.Route('/a', show, methods=['GET']), kit.Route('/a', show, methods=['POST'])]":                                      both,
		"ROUTES = [web.get('/a', show), web.post('/a', show)]":                                                                            both,
		"def setup(web):\n    web.get('/a', show)\n    web.post('/a', show)":                                                              both,
		"def setup(web):\n    def more():\n        web.post('/a', show)\n    web.get('/a', show)":                                         {"POST /a"},
		"class S:\n    def one(self):\n        self.app.get('/a', show)\n    def two(self):\n        self.app.post('/a', show)":           get,
		"ROUTES = [Route('/a', show, methods=['GET']), Route('/a', show, methods=['POST'])]":                                              both,
		"ROUTES = [('GET', '/a', show), ('POST', '/a', show)]":                                                                            both,
		"kit.App().add('/a', show, methods=['GET', 'POST'])":                                                                              both,
		"def one(web):\n    web.get('/a', show)\ndef two(web):\n    web.post('/a', show)":                                                 get,
		"def one(web):\n    web.get('/a', show)\nweb.post('/a', show)":                                                                    get,
		"class S:\n    def one(self):\n        self.app.get('/a', show)\nclass C:\n    def two(self):\n        self.app.post('/a', show)": get,
		"app.router.add_get('/a', show)\napp.cache.add_post('/a', show)":                                                                  get,
		"app.test().get('/a', show)\napp.test().post('/a', show)":                                                                         get,
		"RUN = lambda web: web.get('/a', show)\nweb.post('/a', show)":                                                                     get,

		// The same name for another object, in another block.
		"app.get('/a', show)\ndef f():\n    with kit.cache() as app:\n        app.delete('/a', show)":                     get,
		"app.get('/a', show)\nasync def f():\n    async with kit.cache() as app:\n        app.delete('/a', show)":         get,
		"app.get('/a', show)\ndef f():\n    try:\n        pass\n    except kit.E as app:\n        app.delete('/a', show)": get,
		"app.get('/a', show)\ndef f():\n    from kit.cache import app\n    app.delete('/a', show)":                        get,
		"app.get('/a', show)\ndef f():\n    import kit.cache as app\n    app.delete('/a', show)":                          get,
		"app.get('/a', show)\ndef f():\n    if (app := kit.Cache()):\n        app.delete('/a', show)":                     get,
		"app.get('/a', show)\ndef f(x):\n    match x:\n        case kit.C() as app:\n            app.delete('/a', show)":  get,
		"app.get('/a', show)\ndef f():\n    def app():\n        pass\n    app.delete('/a', show)":                         get,
		"app.get('/a', show)\nany(app.delete('/a', show) for app in kit.caches)":                                          get,
		"app.get('/a', show)\nALL = [app.delete('/a', show) for app in kit.caches]":                                       get,
		"app.get('/a', show)\nALL = {app.delete('/a', show) for app in kit.caches}":                                       get,
		"app.get('/a', show)\nALL = {app: app.delete('/a', show) for app in kit.caches}":                                  get,
		"app.get('/a', show)\nRUN = lambda app: app.delete('/a', show)":                                                   get,
		"app.get('/a', show)\nclass B:\n    app = kit.Cache()\n    app.delete('/a', show)":                                get,
		"class A:\n    r = kit.App()\n    r.get('/a', show)\nclass B:\n    r = kit.Cache()\n    r.delete('/a', show)":     get,
		"def one(self):\n    self.r.get('/a', show)\ndef two(self):\n    self.r.delete('/a', show)":                       get,
		"APPS['a'].get('/a', show)\nAPPS['a'].delete('/a', show)":                                                         get,

		// LIMIT: the same object in a block of its own, and functions as marks.
		"app.get('/a', show)\nif kit.debug:\n    app.post('/a', show)": get,
		"@get('/a')\n@post('/a')" + mark:                               get,

		// LIMIT: a new value for the name, and two lines of a cache before the route.
		"app.get('/a', show)\napp = kit.Cache()\napp.delete('/a', show)":       {"DELETE /a", "GET /a"},
		"cache.get('/a', show)\ncache.delete('/a', show)\napp.get('/a', show)": {"DELETE /a", "GET /a"},

		// LIMIT: a line of the same object that is no registration, and a second router.
		"app.get('/a', show)\napp.before_request('/a', show, methods=['POST'])": both,
		"kit.get('/a', show)\nkit.post('/a', show)":                             get,
		"router.get('/a', show)\napp.post('/a', show)":                          get,
		"client.get('/a', show)\napp.post('/a', show)":                          get,
	} {
		t.Run(source, func(t *testing.T) {
			if got := routeNames(pythonReport(t, map[string]string{"main.py": functions + source + "\n"})); !slices.Equal(got, want) {
				t.Errorf("routes %q, want %q", got, want)
			}
		})
	}
	const views = "import os\ndef show(request, a):\n    os.system(a)\n"
	const one, two = "from views import show\napp.get('/a', show)\n", "from views import show\napp.post('/a', show)\n"
	for name, files := range map[string]map[string]string{
		"LIMIT: the object of another file": {"main.py": "import kit\napp = kit.App()\n" + one, "more.py": "from main import app\n" + two},
		"two packages":                      {"s1/r.py": "from ext import app\n" + one, "s2/r.py": "from ext import app\n" + two},
		"two packages, relative":            {"s1/r.py": "from .ext import app\n" + one, "s2/r.py": "from .ext import app\n" + two},
		"lists of two files":                {"a.py": "from views import show\nROWS = [('GET', '/a', show)]\n", "b.py": "from views import show\nROWS = [('POST', '/a', show)]\n"},
	} {
		t.Run(name, func(t *testing.T) {
			files["views.py"] = views
			if got := routeNames(pythonReport(t, files)); !slices.Equal(got, get) {
				t.Errorf("routes %q, want %q", got, get)
			}
		})
	}
}

func routeNames(r *analysis.AnalysisReport) []string {
	var out []string
	for _, e := range r.Entries {
		if e.HTTP != nil {
			out = append(out, e.Name)
		}
	}
	slices.Sort(out)
	return out
}

// At the limit of routes a further method gives way to the first route of a handler.
func TestAFurtherMethodTakesNoPlaceAtTheLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString("import kit\napp = kit.App()\ndef show(request, a):\n    pass\ndef last(request, a):\n    pass\n")
	for i := range 1700 {
		fmt.Fprintf(&source, "app.get('/a%d', show)\napp.post('/a%d', show)\n", i, i)
	}
	source.WriteString("app.get('/last', last)\n")
	r := pythonReport(t, map[string]string{"main.py": source.String()})
	if got := routeNames(r); len(got) != 3333 || !slices.Contains(got, "GET /last") || !slices.Contains(got, "GET /a1699") || !gapKind(r.Gaps, "work_limit") {
		t.Errorf("%d routes, the last one: %t, the gap: %t", len(got), slices.Contains(got, "GET /last"), gapKind(r.Gaps, "work_limit"))
	}
}

// The last call that fits can have more methods than there is room for.
func TestACallWithSeveralMethodsAtTheLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString("import kit\napp = kit.App()\ndef show(request, a):\n    pass\n")
	for i := range 3332 {
		fmt.Fprintf(&source, "app.get('/a%d', show)\n", i)
	}
	source.WriteString("app.post('/a1', show)\napp.add('/last', show, methods=['GET', 'POST', 'PUT', 'DELETE'])\n")
	r := pythonReport(t, map[string]string{"main.py": source.String()})
	if got := routeNames(r); len(got) != 3336 || !slices.Contains(got, "DELETE /last") || slices.Contains(got, "POST /a1") || !gapKind(r.Gaps, "work_limit") {
		t.Errorf("%d routes, the last one: %t, the further one: %t", len(got), slices.Contains(got, "DELETE /last"), slices.Contains(got, "POST /a1"))
	}
}

// The line that hands the guard over is saved with the route that it belongs to.
func TestAGuardUnderAKeywordHasARegistrationRow(t *testing.T) {
	inv, err := testInventory(pythonFixture(t, map[string]string{"main.py": "import os\nimport kit\ndef show(request, a):\n    os.system(a)\ndef audit(request, b):\n    os.system(b)\napp = kit.App()\napp.get('/a', show, guard=audit)\n"}))
	if err != nil {
		t.Fatal(err)
	}
	r, g, err := RunWithRegistrations(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Rows) != 1 || g.Rows[0].Definition.StartLine != 5 || len(g.Rows[0].Tied) != 1 || r.Entries[g.Rows[0].Tied[0]].Name != "GET /a" {
		t.Errorf("rows %+v", g.Rows)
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
