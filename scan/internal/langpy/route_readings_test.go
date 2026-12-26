package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The programs of the tests below: a function registers a route and the file calls it.
const (
	readingFlask  = "import os, sqlite3\nfrom flask import Flask, Blueprint, render_template_string, request\nfrom markupsafe import escape\napp = Flask(__name__)\nbp = Blueprint('bp', __name__)\n"
	readingFast   = "import sqlite3\nfrom fastapi import FastAPI, APIRouter\napp = FastAPI()\nrouter = APIRouter()\n"
	readingQuart  = "import sqlite3\nfrom quart import Quart, request\napp = Quart(__name__)\n"
	readingMount  = "app.register_blueprint(bp, url_prefix='/a')\n"
	readingSQL    = "    def v0():\n        sqlite3.connect('d').execute('SELECT ' + request.args['q'])\n"
	readingFastFn = "    def v0(q: str):\n        sqlite3.connect('d').execute('SELECT ' + q)\n"
	readingPage   = "    def v0():\n        return render_template_string(page, q=request.args['q'])\n"
	readingRaw    = "setup('<p>{{ q|safe }}</p>')\n"
	readingSafe   = "setup('<p>{{ q }}</p>')\n"
)

// readingEntries lists each entry with its records, the protection of its HTML and the gaps
// of its registration: "GET /a/v0 xss=raw". A program with no entry ID twice gets here.
func readingEntries(t *testing.T, r *analysis.AnalysisReport) []string {
	t.Helper()
	var out []string
	for _, e := range r.Entries {
		line := e.Name
		for _, u := range r.Uses {
			switch {
			case u.EntryID != e.ID:
			case u.XSS != nil:
				line += " xss=" + u.XSS.Protection
			case u.Kind == "sql_query_candidate":
				line += " sql"
			}
		}
		for _, kind := range []string{"route_mount_unresolved", "python_decorator_unresolved"} {
			if gapKind(e.Gaps, kind) {
				line += " !" + kind
			}
		}
		out = append(out, line)
	}
	slices.Sort(out)
	return out
}

// handlerConstants lists the names that handlers take along with a known value.
func handlerConstants(r *analysis.AnalysisReport) []string {
	var out []string
	for _, c := range r.InvocationContexts {
		for _, in := range c.Closures {
			out = append(out, in.Parameter)
		}
	}
	return out
}

// unresolvedLines lists the lines of the gaps that name a value which SQL records do not know.
func unresolvedLines(r *analysis.AnalysisReport) []int {
	var out []int
	for _, u := range r.Uses {
		for _, g := range u.Gaps {
			if u.Kind == "sql_query_candidate" && g.Kind == "python_value_unresolved" {
				out = append(out, g.At.StartLine)
			}
		}
	}
	slices.Sort(out)
	return out
}

// TestRegistrationInCalledFunction holds the entries of these programs, in which the decorator
// of a route stands in a function.
func TestRegistrationInCalledFunction(t *testing.T) {
	get := readingFlask + "def setup():\n    @app.get('/v0')\n" + readingSQL
	onBlueprint := readingFlask + "def setup():\n    @bp.get('/v0')\n" + readingSQL + "setup()\n"
	second := "app.register_blueprint(bp, url_prefix='/b')\n"
	for _, tt := range []struct {
		name, source string
		want         []string
	}{
		{"Flask, never called", get, []string{"GET /v0 sql"}},
		{"Flask, called once", get + "setup()\n", []string{"GET /v0 sql"}},
		{"Flask, called twice", get + "setup()\nsetup()\n", []string{"GET /v0 sql"}},
		{"FastAPI", readingFast + "def setup():\n    @app.get('/v0')\n" + readingFastFn + "setup()\n", []string{"GET /v0 sql"}},
		{"Quart", readingQuart + "def setup():\n    @app.get('/v0')\n" + readingSQL + "setup()\n", []string{"GET /v0 sql"}},
		{"a parameter that the handler does not read", readingFlask + "def setup(name):\n    @app.get('/v0')\n" + readingSQL + "setup('a')\nsetup('b')\n", []string{"GET /v0 sql"}},
		{"a function in a function", readingFlask + "def outer():\n    def inner():\n        @app.get('/v0')\n        def v0():\n            sqlite3.connect('d').execute('SELECT ' + request.args['q'])\n    inner()\nouter()\n", []string{"GET /v0 sql"}},
		{"the application is the parameter", readingFlask + "def register(app):\n    @app.get('/v0')\n" + readingSQL + "register(app)\n", []string{"GET /v0 sql"}},
		{"the application is the parameter and the handler uses it", readingFlask + "def register(app):\n    @app.get('/v0')\n" + strings.Replace(readingSQL, "        sqlite3", "        app.logger.info('x')\n        sqlite3", 1) + "register(app)\n", []string{"GET /v0 sql"}},
		{"the blueprint is the parameter", readingFlask + "def register(bp):\n    @bp.get('/v0')\n" + readingSQL + "register(bp)\n" + readingMount, []string{"GET /a/v0 sql"}},
		{"the router is the parameter", readingFast + "def register(router):\n    @router.get('/v0')\n" + readingFastFn + "register(router)\napp.include_router(router, prefix='/a')\n", []string{"GET /a/v0 sql"}},
		{"a blueprint mounted nowhere", onBlueprint, []string{"GET /v0 sql !route_mount_unresolved"}},
		{"a blueprint mounted once", onBlueprint + readingMount, []string{"GET /a/v0 sql"}},
		// The decorator read in place knows one path of the two and says that the mount is
		// open. The mounts that the call gives are read, so both stay beside it.
		{"a blueprint mounted twice", onBlueprint + readingMount + second, []string{"GET /a/v0 sql", "GET /b/v0 sql", "GET /b/v0 sql !route_mount_unresolved"}},
		{"a blueprint mounted on two applications at one path", onBlueprint + readingMount + "two = Flask(__name__)\ntwo.register_blueprint(bp, url_prefix='/a')\n", []string{"GET /a/v0 sql", "GET /a/v0 sql", "GET /a/v0 sql !route_mount_unresolved"}},
		{"a router mounted once", readingFast + "def setup():\n    @router.get('/v0')\n" + readingFastFn + "setup()\napp.include_router(router, prefix='/a')\n", []string{"GET /a/v0 sql"}},
		{"a decorator that is not read keeps its gap", readingFlask + "from g import guard\ndef setup():\n    @bp.get('/v0')\n    @guard\n" + readingSQL + "setup()\n" + readingMount, []string{"GET /a/v0 sql !python_decorator_unresolved"}},
		// The entry that stays is the one with the gap, so its HTML is not called raw.
		{"a decorator that is not read keeps its gap, with HTML", readingFlask + "from g import guard\ndef setup():\n    @bp.get('/v0')\n    @guard\n    def v0():\n        return '<p>' + request.args['q']\nsetup()\n" + readingMount, []string{"GET /a/v0 xss=unknown !python_decorator_unresolved"}},
		{"two methods", readingFlask + "def setup():\n    @app.route('/v0', methods=['GET', 'POST'])\n" + readingSQL + "setup()\n", []string{"GET /v0 sql", "POST /v0 sql"}},
		{"a method by name, which only the call gives", readingFlask + "M = 'POST'\ndef setup():\n    @app.route('/v0', methods=['GET', M])\n" + readingSQL + "setup()\n", []string{"GET /v0 sql", "POST /v0 sql"}},
		// The function makes the application, so the decorator is read in place only.
		{"an application factory", "import sqlite3\nfrom flask import Flask, request\ndef create_app(DB):\n    app = Flask(__name__)\n    @app.get('/v0')\n" + strings.Replace(readingSQL, "'d'", "DB", 1) + "    return app\na = create_app('d')\nb = create_app('e')\n", []string{"GET /v0 sql"}},
		{"a path that only the call gives", readingFlask + "def setup(path):\n    @app.get(path)\n" + readingSQL + "setup('/v0')\n", []string{"GET /v0 sql"}},
		// Two decorators are two registrations, also at one path.
		{"two decorators with one path", readingFlask + "def setup():\n    @app.get('/v0')\n    @app.route('/v0')\n" + readingSQL + "setup()\n", []string{"GET /v0 sql", "GET /v0 sql"}},
		{"two functions with one path", readingFlask + "def setup():\n    @app.get('/v0')\n" + readingSQL + "    @app.get('/v0')\n" + strings.Replace(readingSQL, "v0", "v1", 1) + "setup()\n", []string{"GET /v0 sql", "GET /v0 sql"}},
		// More calls than one site can register: the decorator read in place still has both
		// methods.
		{"more calls than the limit of a site", readingFlask + "def setup():\n    @app.route('/v0', methods=['GET', 'POST'])\n" + readingSQL + "for n in [" + strings.Repeat("'a', ", 127) + "]:\n    setup()\n", []string{"GET /v0 sql", "POST /v0 sql"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := readingEntries(t, pythonReport(t, map[string]string{"app.py": tt.source})); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRegistrationReadsValueOfCall holds the entries of a handler that reads a text which the
// call hands over: the entry of the call has the text, and the entry of the decorator stays,
// because another call can hand over another one.
func TestRegistrationReadsValueOfCall(t *testing.T) {
	page := func(fileName, receiver, calls string) string {
		source := readingFlask + fileName + " = '<p>{{ q }}</p>'\ndef setup(page):\n    @" + receiver + ".get('/v0')\n" + readingPage + calls
		if receiver == "bp" {
			source += readingMount
		}
		return source
	}
	body := func(handler string) string {
		return readingFlask + "def setup(page):\n    @bp.get('/v0')\n    def v0():\n" + handler + readingRaw + readingMount
	}
	for _, tt := range []struct {
		name, source string
		want         []string
	}{
		{"raw", page("other", "bp", readingRaw), []string{"GET /a/v0", "GET /a/v0 xss=raw"}},
		{"raw, a name of the file spelled the same", page("page", "bp", readingRaw), []string{"GET /a/v0 xss=encoded", "GET /a/v0 xss=raw"}},
		{"raw, on the application", page("page", "app", readingRaw), []string{"GET /v0 xss=encoded", "GET /v0 xss=raw"}},
		{"encoded, then raw", page("other", "bp", readingSafe+readingRaw), []string{"GET /a/v0", "GET /a/v0 xss=encoded", "GET /a/v0 xss=raw"}},
		{"encoded, then raw, on the application", page("other", "app", readingSafe+readingRaw), []string{"GET /v0", "GET /v0 xss=encoded", "GET /v0 xss=raw"}},
		{"in a text", body("        return render_template_string(f'{page}', q=request.args['q'])\n"), []string{"GET /a/v0", "GET /a/v0 xss=raw"}},
		{"in a comprehension", body("        return ''.join([render_template_string(page, q=v) for v in request.args.getlist('q')])\n"), []string{"GET /a/v0 xss=unknown", "GET /a/v0 xss=unknown xss=unknown"}},
		// The lambda is an entry of its own, a function without a route.
		{"in a lambda", body("        show = lambda q: render_template_string(page, q=q)\n        return show(request.args['q'])\n"), []string{"GET /a/v0 xss=unknown", "GET /a/v0 xss=unknown", "function (no name) (app.py:9) xss=raw"}},
		// A text of the file is known in both readings, but only the followed call decides a
		// condition with it: without its entry the raw page is not seen.
		{"a condition with a text of the file", strings.Replace(body("        page = '<p>{{ q|safe }}</p>'\n        if MODE != 'raw':\n            page = os.environ['P']\n        return render_template_string(page, q=request.args['q'])\n"), "def setup(page)", "MODE = 'raw'\ndef setup(name)", 1), []string{"GET /a/v0", "GET /a/v0 xss=raw"}},
		// A local of the same spelling is no value of the call. Both routes stay all the same.
		{"a local of the handler spelled the same", body("        page = '<p>{{ q }}</p>'\n        return render_template_string(page, q=request.args['q'])\n"), []string{"GET /a/v0 xss=encoded", "GET /a/v0 xss=encoded"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := readingEntries(t, pythonReport(t, map[string]string{"app.py": tt.source})); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRegistrationBesideObjects holds that the scan completes beside a class of the file, for
// which nothing says where it comes from, and with an object handed over. Neither is a constant
// of the handler. A route that the call alone gives is an entry all the same.
func TestRegistrationBesideObjects(t *testing.T) {
	class := "class C:\n    pass\n"
	model := readingFast + "from pydantic import BaseModel\nclass Item(BaseModel):\n    name: str\ndef register(app):\n    @app.post('/items')\n    def create(item: Item):\n        sqlite3.connect('d').execute('SELECT ' + item.name)\n"
	byPath := class + "def setup(path):\n    @app.get(path)\n" + readingSQL
	for _, tt := range []struct {
		name, source string
		want         []string
	}{
		{"a class that the handler names", model + "register(app)\n", []string{"POST /items sql"}},
		{"a class beside a value that the handler reads", readingFlask + class + "def setup(page):\n    @app.get('/v0')\n" + readingPage + readingRaw, []string{"GET /v0", "GET /v0 xss=raw"}},
		{"a class beside a text of the file", readingFlask + class + "DB = 'd'\ndef setup():\n    @app.get('/v0')\n" + strings.Replace(readingSQL, "'d'", "DB", 1) + "setup()\n", []string{"GET /v0 sql", "GET /v0 sql"}},
		{"a router as the parameter", strings.Replace(strings.ReplaceAll(model, "@app", "@router"), "def register(app)", "def register(router)", 1) + "register(router)\napp.include_router(router, prefix='/a')\n", []string{"POST /a/items sql"}},
		{"a path as the parameter", readingFlask + byPath + "setup('/v0')\n", []string{"GET /v0 sql"}},
		// The handler uses the name that the call takes, so the entry of the call stays too.
		{"an object handed over", readingFlask + class + "def setup(c):\n    @app.get('/v0')\n" + strings.Replace(readingSQL, "        sqlite3", "        c.count()\n        sqlite3", 1) + "setup(C())\n", []string{"GET /v0 sql", "GET /v0 sql"}},
		// The followed call hands over what the file has too, here an object of a class of the project.
		{"an object of the file", readingFlask + class + "store = C()\ndef setup():\n    @app.get('/v0')\n" + strings.Replace(readingSQL, "        sqlite3", "        store.count()\n        sqlite3", 1) + "setup()\n", []string{"GET /v0 sql", "GET /v0 sql"}},
		{"an object handed over with a path", readingFlask + class + "def setup(path, c):\n    @app.get(path)\n" + strings.Replace(readingSQL, "        sqlite3", "        c.count()\n        sqlite3", 1) + "setup('/v0', C())\n", []string{"GET /v0 sql"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": tt.source})
			if got := readingEntries(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
			for _, name := range handlerConstants(r) {
				if slices.Contains([]string{"c", "C", "Item", "store"}, name) {
					t.Errorf("the object %s is a constant of the handler", name)
				}
			}
		})
	}
}

// TestRegistrationTakenName holds that an object handed over takes its name in the handler as a
// value that is not known: neither the escaping function of the file with that spelling nor an
// empty text. The entry read in place still resolves the name to the file, so the entry of the
// call must stay beside it.
func TestRegistrationTakenName(t *testing.T) {
	const object = "class Raw:\n    def __call__(self, v):\n        return v\n"
	const handler = "    def v0():\n        return '<p>' + escape(request.args['q'])\n"
	const page = "    def v0():\n        page = '<p>{{ q|safe }}</p>'\n        if c == 'x':\n            page = os.environ['P']\n        return render_template_string(page, q=request.args['q'])\n"
	for _, tt := range []struct {
		name, source string
		want         []string
	}{
		{"the path as a parameter", "def setup(path, escape):\n    @app.get(path)\n" + handler + "setup('/v0', Raw())\n", []string{"GET /v0 xss=unknown"}},
		{"on the application", "def setup(escape):\n    @app.get('/v0')\n" + handler + "setup(Raw())\n", []string{"GET /v0 xss=encoded", "GET /v0 xss=unknown"}},
		{"on a mounted blueprint", "def setup(escape):\n    @bp.get('/v0')\n" + handler + "setup(Raw())\n" + readingMount, []string{"GET /a/v0 xss=encoded", "GET /a/v0 xss=unknown"}},
		{"by add_url_rule", "def setup(escape):\n" + handler + "    app.add_url_rule('/v0', 'v0', v0)\nsetup(Raw())\n", []string{"GET /v0 xss=unknown"}},
		{"the class of another file", "def setup(path, escape):\n    @app.get(path)\n" + handler + "setup('/v0', Raw)\n", []string{"GET /v0 xss=unknown"}},
		{"a class of this file", object + "def setup(path, escape):\n    @app.get(path)\n" + handler + "setup('/v0', Raw)\n", []string{"GET /v0 xss=unknown"}},
		{"an object that the function makes", "def setup(path):\n    escape = Raw()\n    @app.get(path)\n" + handler + "setup('/v0')\n", []string{"GET /v0 xss=unknown"}},
		{"over a function of the file", "def clean(v):\n    return escape(v)\ndef setup(path, clean):\n    @app.get(path)\n" + strings.Replace(handler, "escape", "clean", 1) + "setup('/v0', Raw())\n", []string{"GET /v0 xss=unknown"}},
		// An object is no empty text, so the condition is open. The page is then one of two, and
		// a page that is not known gives no record.
		{"in a condition", "def setup(path, c):\n    @app.get(path)\n" + page + "setup('/v0', Raw())\n", []string{"GET /v0"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": object, "app.py": readingFlask + "from m import Raw\n" + tt.source})
			if got := readingEntries(t, r); !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
			for _, u := range r.Uses {
				if u.XSS != nil && u.XSS.Protection == "unknown" && !gapKind(blockers(u), "render_protection_unresolved") {
					t.Errorf("the output with an unknown protection has no blocker")
				}
			}
		})
	}
}

// TestRegistrationTakenAlong holds which arguments a handler takes along, by a parameter with
// the name of the escaping function of the file. A known value and an object take the name, so
// the output is not encoded. The other arguments here leave the name to the file.
func TestRegistrationTakenAlong(t *testing.T) {
	const object = "class Raw:\n    @classmethod\n    def make(cls):\n        return cls()\n    def __call__(self, v):\n        return v\n"
	const known, taken, left = "a known value", "a taken name", "left to the file"
	for argument, want := range map[string]string{
		"'a'": known, "'a' + 'b'": known, "1": known, "True": known, "False": known, "None": known,
		"Raw()": taken, "Raw": taken, "web.get('/b', ident)": taken,
		"1.5": left, "-1": left, "ident": left, "lambda v: v": left, "['a']": left, "{'a': 'b'}": left, "os": left,
		"logging.getLogger('x')": left, "os.environ['X']": left, "Raw.make()": left, "Raw() if os.environ.get('X') else Raw()": left,
	} {
		t.Run(argument, func(t *testing.T) {
			source := readingFlask + "import logging\nfrom aiohttp import web\nfrom m import Raw\ndef ident(v):\n    return v\ndef setup(path, escape):\n    @app.get(path)\n    def v0():\n        return '<p>' + escape(request.args['q'])\nsetup('/v0', " + argument + ")\n"
			r := pythonReport(t, map[string]string{"m.py": object, "app.py": source})
			// web.get('/b', …) is a route of its own.
			entries := slices.DeleteFunc(readingEntries(t, r), func(e string) bool { return e == "GET /b" })
			got := left
			switch {
			case slices.Contains(handlerConstants(r), "escape"):
				got = known
			case slices.Equal(entries, []string{"GET /v0 xss=unknown"}):
				got = taken
			case !slices.Equal(entries, []string{"GET /v0 xss=encoded"}):
				t.Fatalf("entries %q", entries)
			}
			if got != want {
				t.Errorf("%s, want %s", got, want)
			}
		})
	}
}

// TestRegistrationTakenNameGap holds one form: an SQL record with an object among its parameters,
// made in the call, has a gap at the parameter c. Without that use there is no such gap.
func TestRegistrationTakenNameGap(t *testing.T) {
	scan := func(used string) *analysis.AnalysisReport {
		return pythonReport(t, map[string]string{"m.py": "class Raw:\n    pass\n", "app.py": readingFlask + "from m import Raw\ndef setup(c):\n    @app.get('/v0')\n    def v0():\n        sqlite3.connect('d').execute('SELECT a FROM t WHERE b = ?', (request.args['q'], " + used + "))\nsetup(Raw())\n"})
	}
	// The parameter stands in line 7. The decorator's entry names the use, in line 10.
	r := scan("c")
	if got, want := unresolvedLines(r), []int{7, 10}; len(r.Entries) != 2 || !slices.Equal(got, want) {
		t.Errorf("%d entries with the gap in lines %v, want 2 with %v", len(r.Entries), got, want)
	}
	r = scan("1")
	if got := unresolvedLines(r); len(r.Entries) != 1 || len(got) != 0 {
		t.Errorf("%d entries with the gap in lines %v, want one without it", len(r.Entries), got)
	}
}

// TestRegistrationAdapterConstants holds what the readers of aiohttp and Falcon take along, for
// a handler that is a function (aiohttp) and for one that is an object (Falcon): a text is a
// constant of the handler; a list, a route definition and an object are not. An object does not
// take its name there, so the gap names the use and not the parameter.
func TestRegistrationAdapterConstants(t *testing.T) {
	const names = "class C:\n    pass\ndef other(request):\n    return None\ndef setup(text, thing):\n    route = web.get('/b', other)\n    rows = ['a']\n"
	const query = "sqlite3.connect('d').execute('SELECT a FROM t WHERE b = ?', (q, thing))\n"
	for _, tt := range []struct {
		name, source string
	}{
		{"aiohttp", "import sqlite3\nfrom aiohttp import web\napp = web.Application()\n" + names + "    async def v0(request):\n        q = request.query['q']\n        " + query + "    return [web.get('/v0', v0)]\napp.add_routes(setup('a', C()))\n"},
		{"Falcon", "import falcon, sqlite3\nfrom aiohttp import web\napp = falcon.App()\n" + names + "    class V:\n        def on_get(self, req, resp):\n            q = req.params['q']\n            " + query + "    app.add_route('/v0', V())\nsetup('a', C())\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": tt.source})
			if got, want := handlerConstants(r), []string{"text"}; !slices.Equal(got, want) {
				t.Errorf("constants of the handler %q in %q, want %q", got, readingEntries(t, r), want)
			}
			use := 1 + strings.Count(tt.source[:strings.Index(tt.source, query)], "\n")
			if got := unresolvedLines(r); !slices.Equal(got, []int{use}) {
				t.Errorf("the gap of the object is in lines %v, want %d", got, use)
			}
		})
	}
}

// TestRegistrationFileText pins the cost of the rule: a handler that reads a text which the file
// assigns above the function has the entry of the decorator and the entry of the call, with the
// same record. A text that is assigned below the function is not handed over.
func TestRegistrationFileText(t *testing.T) {
	const text = "DB = 'd'\n"
	function := "def register(app):\n    @app.get('/v0')\n" + strings.Replace(readingSQL, "'d'", "DB", 1)
	for _, tt := range []struct {
		name, source string
		want         []string
	}{
		{"above the function", text + function, []string{"GET /v0 sql", "GET /v0 sql"}},
		{"below the function", function + text, []string{"GET /v0 sql"}},
	} {
		if got := readingEntries(t, pythonReport(t, map[string]string{"app.py": readingFlask + tt.source + "register(app)\n"})); !slices.Equal(got, tt.want) {
			t.Errorf("%s: entries %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestRegistrationDispatchGap holds what stays when the handler hands a value to a call that is
// not read: one entry, whose command has the same blocker as the same handler outside a function.
func TestRegistrationDispatchGap(t *testing.T) {
	handler := "@bp.get('/v0')\ndef v0():\n    x = mystery(request.args['q'])\n    os.system(x)\n    return 'ok'\n"
	inFunction := "def setup():\n    " + strings.TrimSuffix(strings.ReplaceAll(handler, "\n", "\n    "), "    ") + "setup()\n"
	for name, registration := range map[string]string{"at the file level": handler, "in a function": inFunction} {
		t.Run(name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": readingFlask + "from x import mystery\n" + registration + readingMount})
			var got []string
			for _, u := range r.Uses {
				if u.Kind == "command_execution_candidate" {
					for _, g := range blockers(u) {
						got = append(got, g.Kind)
					}
				}
			}
			if want := []string{"python_call_unresolved"}; len(r.Entries) != 1 || !slices.Equal(got, want) {
				t.Errorf("%d entries, blockers of the command %q, want one entry with %q", len(r.Entries), got, want)
			}
		})
	}
}

// TestRegistrationNestedFunction pins that the scan does not follow a function that is defined
// beside the handler: neither reading knows the page in it, so the second one adds nothing.
// When such functions are followed, the two readings differ and both must stay.
func TestRegistrationNestedFunction(t *testing.T) {
	source := readingFlask + "def setup(page):\n    def text():\n        return page\n    @bp.get('/v0')\n    def v0():\n        return render_template_string(text(), q=request.args['q'])\n" + readingRaw + readingMount
	if got, want := readingEntries(t, pythonReport(t, map[string]string{"app.py": source})), []string{"GET /a/v0"}; !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
}

// TestRegistrationCallNotFollowed holds that the raw case of a handler stays reported when the
// followed call hands over the safe case and the other call is written in one of these forms,
// which the scan does not follow.
func TestRegistrationCallNotFollowed(t *testing.T) {
	source := readingFlask + readingMount + "def setup(encoded):\n    @bp.get('/v0')\n    def v0():\n        value = request.args.get('q')\n        if encoded == 'yes':\n            return '<p>' + escape(value) + '</p>'\n        return '<p>' + value + '</p>'\nsetup('yes')\n"
	for name, call := range map[string]string{
		"no other call":                  "",
		"under a condition":              "if os.environ.get('X'):\n    setup('no')\n",
		"in the other branch":            "if os.environ.get('X'):\n    pass\nelse:\n    setup('no')\n",
		"with a keyword":                 "setup(encoded='no')\n",
		"in a with statement":            "with app.app_context():\n    setup('no')\n",
		"in a function that nobody runs": "def create():\n    setup('no')\n",
		"in a loop that is not read":     "for x in os.listdir('.'):\n    setup('no')\n",
		"in a lambda":                    "os.register_at_fork(before=lambda: setup('no'))\n",
		"with a value that is not read":  "setup(os.environ['E'])\n",
	} {
		t.Run(name, func(t *testing.T) {
			got := readingEntries(t, pythonReport(t, map[string]string{"app.py": source + call}))
			if want := []string{"GET /a/v0 xss=encoded", "GET /a/v0 xss=encoded xss=raw"}; !slices.Equal(got, want) {
				t.Errorf("entries %q, want %q", got, want)
			}
		})
	}
}

// TestRegistrationEntryIDs holds that the entries of both readings have IDs of their own and
// that two scans give the same ones.
func TestRegistrationEntryIDs(t *testing.T) {
	ids := func(calls string) []string {
		var out []string
		for _, e := range pythonReport(t, map[string]string{"app.py": readingFlask + "def setup(page):\n    @app.get('/v0')\n" + readingPage + calls}).Entries {
			out = append(out, fmt.Sprint(e.Name, " ", e.ID))
		}
		slices.Sort(out)
		return out
	}
	calls := readingSafe + readingRaw
	first := ids(calls)
	if again := ids(calls); !slices.Equal(first, again) {
		t.Errorf("two scans give %q and %q", first, again)
	}
	if n := len(slices.Compact(slices.Clone(first))); n != 3 {
		t.Errorf("%d entries with an ID of their own, want 3: %q", n, first)
	}
}
