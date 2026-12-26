package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The programs below register a handler in a function. The file and the function have a name of
// the same spelling, so the handler reads the one of the function.
const (
	aroundFlask = "import os, sqlite3, subprocess, logging\nfrom flask import Flask, render_template_string, request, abort\nfrom markupsafe import escape\napp = Flask(__name__)\n"
	aroundFast  = "import os, sqlite3\nfrom fastapi import FastAPI\nfrom fastapi.responses import HTMLResponse\nfrom html import escape\napp = FastAPI()\n"
	aroundQuart = "import os, sqlite3\nfrom quart import Quart, request, render_template_string\nfrom markupsafe import escape\napp = Quart(__name__)\n"
	aroundCard  = "card = '<p>{{ q }}</p>'\n"
	aroundPage  = "        return render_template_string(card, q=request.args['q'])\n"
)

// around is a file whose function wire registers a handler: before is what the function does
// first, body what the handler does, after what the file does below.
func around(file, parameters, before, body, after string) string {
	return file + "def wire(" + parameters + "):\n" + before + "    @app.get('/v0')\n    def v0():\n" + body + after
}

// checkEntries compares the entries of a program (readingEntries), without those of functions.
func checkEntries(t *testing.T, source string, want ...string) *analysis.AnalysisReport {
	t.Helper()
	r := pythonReport(t, map[string]string{"app.py": source, "m.py": "def raw(v):\n    return v\n"})
	got := slices.DeleteFunc(readingEntries(t, r), func(e string) bool { return strings.HasPrefix(e, "function ") })
	if !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
	return r
}

// kindsOf counts the records of the routes by their kind.
func kindsOf(r *analysis.AnalysisReport) map[string]int {
	out := map[string]int{}
	for _, u := range r.Uses {
		for _, e := range r.Entries {
			if e.ID == u.EntryID && !strings.HasPrefix(e.Name, "function ") {
				out[u.Kind]++
			}
		}
	}
	return out
}

// TestEnclosingNames holds that a page which a function around the handler binds is not the page
// of the file, whatever form binds it and whether the function is called or not: the record is
// for review and names the page. The page of the file alone would be encoded.
func TestEnclosingNames(t *testing.T) {
	for _, tt := range []struct{ name, parameters, before string }{
		{"a parameter", "card", ""},
		{"a parameter with a default", "card='<p>{{ q }}</p>'", ""},
		{"a parameter with a type", "card: str", ""},
		{"a parameter that is given by name", "*, card=None", ""},
		{"the other arguments", "*card", ""},
		{"an assignment", "", "    card = os.environ['T']\n"},
		{"an assignment of two names", "", "    card, other = os.environ['T'], 1\n"},
		{"an assignment that adds", "", "    card += os.environ['T']\n"},
		{"a loop", "", "    for card in os.listdir('.'):\n        pass\n"},
		{"a with statement", "", "    with open('t') as card:\n        pass\n"},
		{"an assignment in a with statement", "", "    with open('t') as f:\n        card = f.read()\n"},
		{"an exception", "", "    try:\n        os.stat('t')\n    except OSError as card:\n        pass\n"},
		{"an assignment expression", "", "    if (card := os.environ['T']):\n        pass\n"},
		{"an assignment expression in a comprehension", "", "    all = [card := b for b in 'ab']\n"},
		{"a pattern", "", "    match os.environ['T']:\n        case card:\n            pass\n"},
		{"a class", "", "    class card:\n        pass\n"},
		{"a function", "", "    def card():\n        pass\n"},
		{"an import", "", "    from m import raw as card\n"},
		{"a type without a value", "", "    card: str\n"},
		{"a type, and a function inside that sets the name", "", "    card: str\n    def load():\n        nonlocal card\n        card = os.environ['T']\n    load()\n"},
		{"a function inside that says nonlocal", "", "    def load():\n        nonlocal card\n        card = os.environ['T']\n    load()\n"},
	} {
		for call, after := range map[string]string{"never called": "", "called": "wire()\n", "called with a value that is not known": "wire(os.environ['T'])\n"} {
			t.Run(tt.name+", "+call, func(t *testing.T) {
				r := checkEntries(t, around(aroundFlask+aroundCard, tt.parameters, tt.before, aroundPage, after), "GET /v0 xss=unknown")
				for _, u := range usesOf(r, "xss_candidate", "") {
					if u.XSS.Protection == "unknown" && (!gapKind(blockers(u), "render_protection_unresolved") || !namesValue(u, "card")) {
						t.Errorf("no blocker, or no gap that names the page: %v", u.Gaps)
					}
				}
			})
		}
	}
}

// namesValue reports a record with a gap for a value of that name.
func namesValue(u analysis.CandidateUse, name string) bool {
	return slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "python_value_unresolved" && strings.HasSuffix(g.Detail, ": "+name)
	})
}

// TestEnclosingScopes holds which function a name belongs to.
func TestEnclosingScopes(t *testing.T) {
	const known, open = "GET /v0 xss=encoded", "GET /v0 xss=unknown"
	page := strings.ReplaceAll(aroundPage, "        return", "            return")
	inner := "    def inner():\n%        @app.get('/v0')\n        def v0():\n" + page + "    inner()\n"
	file := aroundFlask + aroundCard
	for _, tt := range []struct{ name, source, want string }{
		{"no function around binds it", around(file, "", "", aroundPage, ""), known},
		{"global in the function", around(file, "", "    global card\n    card = '<p>{{ q }}</p>'\n", aroundPage, ""), known},
		{"global in the handler", around(file, "card", "", "        global card\n"+aroundPage, ""), known},
		{"nonlocal in the handler", around(file, "card", "", "        nonlocal card\n"+aroundPage, ""), open},
		{"nonlocal and set in the handler", around(file, "card", "", "        nonlocal card\n        card = card + 'x'\n"+aroundPage, ""), open},
		{"set in the handler", around(file, "card", "", "        card = '<p>{{ q }}</p>'\n"+aroundPage, ""), known},
		{"two functions, the outer one binds it", file + "def outer(card):\n" + strings.Replace(inner, "%", "", 1), open},
		{"two functions, the inner one says global", file + "def outer(card):\n" + strings.Replace(inner, "%", "        global card\n", 1), known},
		{"two functions, the inner one says nonlocal", file + "def outer(card):\n" + strings.Replace(inner, "%", "        nonlocal card\n        card = 'x'\n", 1), open},
		{"nonlocal in a function that has the name itself", around(file, "", "    def other():\n        card = 'x'\n        def load():\n            nonlocal card\n            card = 'y'\n", aroundPage, ""), known},
		{"a type without a value in another function", around(file, "", "    def other():\n        card: str\n", aroundPage, ""), known},
		{"a type for a part of an object", around(file, "", "    app.card: str\n", aroundPage, ""), known},
		{"a name of the class around", aroundFlask + aroundCard + "def wire():\n    class V:\n        card = 'x'\n        @app.get('/v0')\n        def v0():\n" + page, known},
		{"a comprehension in the function", around(file, "", "    all = [card for card in 'ab']\n", aroundPage, ""), known},
		{"a comprehension with two names", around(file, "", "    all = {card: b for card, b in [('a', 'b')] if card}\n", aroundPage, ""), known},
		{"a comprehension in the handler", around(file, "card", "", "        all = [card for card in 'ab']\n"+aroundPage, ""), open},
		{"a function in the handler", around(file, "card", "", "        def show(q):\n            return render_template_string(card, q=q)\n        return show(request.args['q'])\n", ""), open},
		{"a function of the file that the handler calls", around(file+"def show(q):\n    return render_template_string(card, q=q)\n", "card", "", "        return show(request.args['q'])\n", ""), known},
		{"added by its name", file + "def wire(card):\n    def v0():\n" + aroundPage + "    app.add_url_rule('/v0', 'v0', v0)\nwire(os.environ['T'])\n", open},
	} {
		t.Run(tt.name, func(t *testing.T) { checkEntries(t, tt.source, tt.want) })
	}
	t.Run("a value set in one branch or in a loop", func(t *testing.T) {
		checkEntries(t, around(file, "card", "", "        nonlocal card\n        if request.args.get('x'):\n            card = request.args['q']\n        return '<p>' + card\n", ""), "GET /v0 xss=raw")
		checkEntries(t, around(file, "card", "", "        nonlocal card\n        for v in request.args.getlist('q'):\n            card = v\n        return '<p>' + card\n", ""), "GET /v0 xss=unknown")
	})
	t.Run("a lambda", func(t *testing.T) {
		checkEntries(t, file+"def wire(card):\n    app.add_url_rule('/v0', 'v0', lambda: render_template_string(card, q=request.args['q']))\n", "ALL /v0 xss=unknown")
	})
}

// TestEnclosingNameInCall holds that a followed call hands over what it knows, also when the
// file has a text of that name, and only that: a name that the function sets in a way the scan
// does not read has no text of the file in the entry of the call.
func TestEnclosingNameInCall(t *testing.T) {
	sql := "        sqlite3.connect('d').execute('SELECT * FROM ' + rel)\n"
	file := aroundFlask + "rel = 'users'\n"
	for _, tt := range []struct {
		name, source string
		entries      int
		open         []int // the lines of the gaps
	}{
		{"never called", around(file, "rel", "", sql, ""), 1, []int{9}},
		{"a value that is not known", around(file, "rel", "", sql, "wire(os.environ['T'])\n"), 1, []int{9}},
		{"a text", around(file, "rel", "", sql, "wire('users')\n"), 2, []int{9}},
		{"a with statement", around(file, "", "    with open('t') as rel:\n        pass\n", sql, "wire()\n"), 1, []int{11}},
		{"the name of the file", around(file, "", "", sql, ""), 1, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": tt.source})
			if got := unresolvedLines(r); len(r.Entries) != tt.entries || !slices.Equal(got, tt.open) {
				t.Errorf("%d entries, gaps in lines %v, want %d with %v", len(r.Entries), got, tt.entries, tt.open)
			}
			for _, u := range usesOf(r, "sql_query_candidate", "") {
				if gapKind(u.Gaps, "python_value_unresolved") != gapKind(blockers(u), "python_value_unresolved") {
					t.Error("the value that is not known is no blocker")
				}
			}
		})
	}
}

// TestEnclosingFrameworks shows the rule in FastAPI and Quart, with SQL and with a function that
// escapes.
func TestEnclosingFrameworks(t *testing.T) {
	sql := "sqlite3.connect('d').execute('SELECT * FROM ' + rel)\n"
	for _, tt := range []struct{ name, query, page string }{
		{"FastAPI", aroundFast + "rel = 'users'\ndef wire(rel):\n    @app.get('/v0')\n    def v0(q: str):\n        " + sql, aroundFast + "def wire(escape):\n    @app.get('/v0')\n    def v0(q: str):\n        return HTMLResponse('<p>' + escape(q))\nwire(os.environ['X'])\n"},
		{"Quart", aroundQuart + "rel = 'users'\ndef wire(rel):\n    @app.get('/v0')\n    async def v0():\n        " + sql, aroundQuart + "def wire(escape):\n    @app.get('/v0')\n    async def v0():\n        return '<p>' + escape(request.args['q'])\nwire(os.environ['X'])\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := unresolvedLines(checkEntries(t, tt.query, "GET /v0 sql")); len(got) != 1 {
				t.Errorf("gaps in lines %v, want one", got)
			}
			checkEntries(t, tt.page, "GET /v0 xss=unknown")
		})
	}
}

// TestEnclosingEscaper holds that what a function around the handler has under the name of an
// escaping function of the file is not that function.
func TestEnclosingEscaper(t *testing.T) {
	const file = aroundFlask + "def clean(v):\n    return escape(v)\ndef ident(v):\n    return v\nclass Raw:\n    def __call__(self, v):\n        return v\n"
	body := "        return '<p>' + clean(request.args['q'])\n"
	const open = "GET /v0 xss=unknown"
	for _, tt := range []struct {
		name, parameters, before, after string
		want                            []string
	}{
		{"another function of the file", "clean", "", "wire(ident)\n", []string{open}},
		{"an object", "clean", "", "wire(Raw())\n", []string{open, open}},
		{"a class", "clean", "", "wire(Raw)\n", []string{open, open}},
		{"a function in the function", "", "    def clean(v):\n        return v\n", "wire()\n", []string{open}},
		{"a function with a decorator", "", "    @ident\n    def clean(v):\n        return v\n", "", []string{open}},
		{"a class in the function", "", "    class clean(str):\n        pass\n", "wire()\n", []string{open}},
		{"a lambda", "", "    clean = lambda v: v\n", "wire()\n", []string{open}},
		{"the import of another function", "", "    from m import raw as clean\n", "wire()\n", []string{open}},
		// The function of the file is handed over under its own name. That is not read.
		{"the function itself", "clean", "", "wire(clean)\n", []string{open}},
		{"nothing", "", "", "", []string{"GET /v0 xss=encoded"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkEntries(t, around(file, tt.parameters, tt.before, body, tt.after), tt.want...)
		})
	}
	t.Run("in a method that the handler calls", func(t *testing.T) {
		checkEntries(t, "import falcon\nfrom html import escape\napp = falcon.App()\ndef wire(escape):\n    class V:\n        def page(self, q):\n            return '<p>' + escape(q)\n        def on_get(self, req, resp):\n            resp.content_type = 'text/html'\n            resp.text = self.page(req.params['q'])\n    app.add_route('/v0', V())\nwire(print)\n", open)
	})
}

// TestEnclosingImports holds that an import in the function around is read as an import. It leaves
// a gap when it hides something that the scan knows, also when the import is read well.
func TestEnclosingImports(t *testing.T) {
	run := "        os.system(request.args['c'])\n        return 'x'\n"
	for _, tt := range []struct {
		name, source string
		commands     int
		gaps         int
	}{
		{"the import of the file again", around(aroundFlask, "", "    import os\n", run, ""), 1, 0},
		{"a part of the same package", around(aroundFlask, "", "    import os.path\n", run, ""), 1, 0},
		{"not in the file", around(strings.Replace(aroundFlask, "import os, ", "import ", 1), "", "    import os\n", run, ""), 1, 0},
		{"another package under the name", around(aroundFlask, "", "    import json as os\n", run, ""), 0, 1},
		{"over a text of the file", around(aroundFlask+"os = 'x'\n", "", "    import os\n", run, ""), 1, 1},
		{"over a function of the file", around(aroundFlask+"def run(c):\n    return c\n", "", "    from os import system as run\n", "        run(request.args['c'])\n        return 'x'\n", ""), 1, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": tt.source})
			if got := kindsOf(r)["command_execution_candidate"]; got != tt.commands {
				t.Errorf("%d commands, want %d", got, tt.commands)
			}
			if gaps := r.Entries[0].Gaps; len(gaps) != tt.gaps {
				t.Errorf("gaps %v, want %d", gaps, tt.gaps)
			}
		})
	}
	t.Run("a redirect", func(t *testing.T) {
		body := "        return redirect(request.args['u'])\n"
		if got := kindsOf(pythonReport(t, map[string]string{"app.py": around(aroundFlask, "", "    from flask import redirect\n", body, "")}))["open_redirect_candidate"]; got != 1 {
			t.Errorf("%d redirects, want 1", got)
		}
	})
	page := "        return '<p>' + escape(request.args['q'])\n"
	t.Run("the escaping function again", func(t *testing.T) {
		checkEntries(t, around(aroundFlask, "", "    from markupsafe import escape\n", page, ""), "GET /v0 xss=encoded")
	})
	t.Run("one of two functions", func(t *testing.T) {
		const escaping, other = "from markupsafe import escape", "from m import raw as escape"
		for _, two := range [][2]string{{escaping, other}, {other, escaping}} {
			checkEntries(t, around(aroundFlask, "", "    try:\n        "+two[0]+"\n    except ImportError:\n        "+two[1]+"\n", page, ""), "GET /v0 xss=unknown")
		}
	})
}

// TestEnclosingRequest pins that a parameter request hides the request of Flask: there is no
// record, also when a call hands over the request itself. TestEnclosingLoss holds the gap.
func TestEnclosingRequest(t *testing.T) {
	body := "        return '<p>' + request.args['q']\n"
	checkEntries(t, around(aroundFlask, "request", "", body, "wire(request)\n"), "GET /v0")
	checkEntries(t, around(aroundFlask, "", "", body, "wire()\n"), "GET /v0 xss=raw")
}

// TestEnclosingLogger holds that a log call stays one: the function around makes the logger or
// the application, or only the file shows what the name is. The last gives no known value.
func TestEnclosingLogger(t *testing.T) {
	const file = "log = logging.getLogger('x')\n"
	for _, tt := range []struct{ name, file, parameters, before, object string }{
		{"a logger as the parameter", file, "log", "", "log"},
		{"a logger of the function", file, "", "    log = logging.getLogger('y')\n", "log"},
		{"a logger that only the function has", "", "", "    log = logging.getLogger('y')\n", "log"},
		{"a logger by an import of the function", "", "", "    import logging as lg\n    log = lg.getLogger('y')\n", "log"},
		{"a logger that is set twice", file, "", "    log = None\n    log = logging.getLogger('y')\n", "log"},
		{"another object under the name", file, "", "    log = Quiet()\n", "log"},
		{"a logger of a package", "import structlog\nlog = structlog.get_logger()\n", "log", "", "log"},
		{"the application as the parameter", "", "app", "", "app.logger"},
		{"the application of the function", "", "", "    app = Flask(__name__)\n", "app.logger"},
		{"an application that only the function has", "", "", "    site = Flask(__name__)\n", "site.logger"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := "        " + tt.object + ".info('pw %s', request.form['password'])\n        return 'x'\n"
			if got := kindsOf(pythonReport(t, map[string]string{"app.py": around(aroundFlask+tt.file, tt.parameters, tt.before, body, "")}))["log_sink_candidate"]; got != 1 {
				t.Errorf("%d log records, want 1", got)
			}
		})
	}
	t.Run("in a statement", func(t *testing.T) {
		r := pythonReport(t, map[string]string{"app.py": around(aroundFlask+file, "log", "", "        sqlite3.connect('d').execute('SELECT * FROM ' + log)\n", "")})
		if got := unresolvedLines(r); !slices.Equal(got, []int{9}) {
			t.Errorf("gaps in lines %v, want 9", got)
		}
	})
}

// TestEnclosingObjects holds that a Jinja environment, a path, a client and a database
// connection of the file stay recognized under a parameter of that name.
func TestEnclosingObjects(t *testing.T) {
	for _, tt := range []struct{ name, file, body, kind string }{
		{"a Jinja environment", "import jinja2\nthing = jinja2.Environment()\n", "        return thing.from_string(request.args['q']).render()\n", "template_injection_candidate"},
		{"a path", "from pathlib import Path\nthing = Path('/srv')\n", "        return (thing / request.args['q']).read_text()\n", "path_traversal_candidate"},
		{"a client", "import httpx\nthing = httpx.Client()\n", "        return thing.get(request.args['q']).text\n", "ssrf_candidate"},
		{"a connection", "thing = sqlite3.connect('d')\n", "        thing.execute('SELECT * FROM t WHERE a = ' + request.args['q'])\n        return 'x'\n", "sql_query_candidate"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := kindsOf(pythonReport(t, map[string]string{"app.py": around(aroundFlask+tt.file, "thing", "", tt.body, "")}))[tt.kind]; got != 1 {
				t.Errorf("%d records of %s, want 1", got, tt.kind)
			}
		})
	}
}

// TestEnclosingInner holds what is left in a function of the handler when a name that the handler
// sets below hides one of the file.
func TestEnclosingInner(t *testing.T) {
	for _, tt := range []struct {
		name, below string
		want        int
	}{
		{"a value", "        os = other\n", 1},
		{"a function, which is known", "        def os():\n            pass\n", 0},
	} {
		r := pythonReport(t, map[string]string{"app.py": aroundFlask + "@app.get('/v0')\ndef v0():\n        def one():\n            os.system(request.args['c'])\n" + tt.below + "        one()\n"})
		if got := routeGaps(r, "os"); got != tt.want || kindsOf(r)["command_execution_candidate"] != 0 {
			t.Errorf("%s: %d gaps and %v, want %d and no command", tt.name, got, kindsOf(r), tt.want)
		}
	}
}

// TestEnclosingOtherFile holds that a function of another file is read in its own file: its inner
// function is known, wherever the two stand, and its constant is not the name of the handler.
func TestEnclosingOtherFile(t *testing.T) {
	const head = "import os\nfrom flask import Flask, abort, request\nimport lib\napp = Flask(__name__)\n@app.get('/v0')\ndef v0():\n"
	padding := strings.Repeat("    # a line\n", 100)
	r := pythonReport(t, map[string]string{"app.py": head + "    return str(lib.show([]))\n", "lib.py": "def show(n):\n" + padding + "    def walk(c):\n        return [walk(d) for d in c]\n    return walk(n)\n"})
	if got := routeGaps(r, "walk"); got != 0 {
		t.Errorf("%d gaps for the inner function of another file, want none", got)
	}
	r = pythonReport(t, map[string]string{"app.py": head + "    ROOT = request.args['r']\n    p = lib.place(request.args['q'])\n    if not p.startswith('/srv/files/'):\n        abort(400)\n    return open(p).read()\n", "lib.py": "import os\nROOT = os.path.join('/srv', 'files')\ndef place(name):\n    return os.path.join(ROOT, name)\n"})
	for _, u := range usesOf(r, "path_traversal_candidate", "") {
		if got := u.Completeness.Evidence["constant_base"]; !slices.ContainsFunc(got, func(e analysis.Evidence) bool { return strings.HasPrefix(e.Text, "ROOT = ") }) {
			t.Errorf("the constant of the other file is not shown: %v", got)
		}
	}
	if len(usesOf(r, "path_traversal_candidate", "")) != 1 {
		t.Error("no record for the path")
	}
}

// TestEnclosingGuard holds that a parameter with the name of a constant list or path of the file
// is not that constant: the request does not show the list as what limits the command.
func TestEnclosingGuard(t *testing.T) {
	evidence := func(file, parameters, body, after, kind string) (shown int) {
		for _, u := range pythonReport(t, map[string]string{"app.py": around(aroundFlask+file, parameters, "", body, after)}).Uses {
			for _, e := range u.Context {
				if e.Kind == kind {
					shown++
				}
			}
		}
		return shown
	}
	listed := "        c = request.args['c']\n        if c not in ALLOWED:\n            abort(400)\n"
	command := listed + "        os.system(c)\n        return 'x'\n"
	file := "        p = os.path.realpath(os.path.join(ROOT, request.args['c']))\n        if not p.startswith(ROOT):\n            abort(400)\n        return open(p).read()\n"
	for _, tt := range []struct{ name, file, parameter, body, kind string }{
		{"a list", "ALLOWED = ['ls', 'id']\n", "ALLOWED", command, "allowlist_definition"},
		{"a list of addresses", "import requests\nALLOWED = ['https://a.example', 'https://b.example']\n", "ALLOWED", listed + "        return requests.get(c).text\n", "allowlist_definition"},
		{"a list of files", "ALLOWED = ['a.txt', 'b.txt']\n", "ALLOWED", listed + "        return open(c).read()\n", "allowlist_definition"},
		{"a list of targets", "from flask import redirect\nALLOWED = ['/a', '/b']\n", "ALLOWED", listed + "        return redirect(c)\n", "allowlist_definition"},
		{"a path", "ROOT = '/srv/files/'\n", "ROOT", file, "constant_base"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if evidence(tt.file, "", tt.body, "", tt.kind) == 0 {
				t.Error("the constant of the file is not shown")
			}
			for _, after := range []string{"", "wire(os.environ['X'])\n", "wire('/')\n"} {
				if got := evidence(tt.file, tt.parameter, tt.body, after, tt.kind); got != 0 {
					t.Errorf("%q: the constant of the file is shown %d times for the parameter", after, got)
				}
			}
		})
	}
	t.Run("a text of the file beside a followed call", func(t *testing.T) {
		one, two := evidence("ROOT = '/srv/files/'\n", "", file, "", "constant_base"), evidence("ROOT = '/srv/files/'\n", "", file, "wire()\n", "constant_base")
		if one == 0 || two != 2*one {
			t.Errorf("the constant is shown %d times without the call and %d times with it, want twice as often", one, two)
		}
	})
	t.Run("a value made with a text of the file", func(t *testing.T) {
		inner := strings.Replace(strings.ReplaceAll(file, "        ", "            "), "            p =", "        def load(ROOT):\n            p =", 1)
		for argument, want := range map[string]bool{"ROOT": true, "ROOT + os.environ['R']": false, "abort(ROOT)": false} {
			if got := evidence("ROOT = '/srv/files/'\n", "", inner+"        return load("+argument+")\n", "wire()\n", "constant_base"); got > 0 != want {
				t.Errorf("load(%s): the constant of the file is shown %d times", argument, got)
			}
		}
	})
	t.Run("a parameter of the handler", func(t *testing.T) {
		source := strings.Replace(aroundFast, "import FastAPI", "import FastAPI, Query, HTTPException", 1) + "ALLOWED = ['ls', 'id']\n@app.get('/v0')\ndef v0(c: str, %):\n    if c not in ALLOWED:\n        raise HTTPException(400)\n    os.system(c)\n    return 'x'\n"
		for parameter, want := range map[string]int{"n: int = 1": 1, "ALLOWED: list[str] = Query()": 0} {
			shown := 0
			for _, u := range usesOf(pythonReport(t, map[string]string{"app.py": strings.Replace(source, "%", parameter, 1)}), "command_execution_candidate", "") {
				for _, e := range u.Context {
					if e.Kind == "allowlist_definition" {
						shown++
					}
				}
			}
			if shown != want {
				t.Errorf("%s: the list of the file is shown %d times, want %d", parameter, shown, want)
			}
		}
	})
}

// routeGaps counts the gaps of the route entries that name a value which is not known.
func routeGaps(r *analysis.AnalysisReport, name string) (gaps int) {
	for _, e := range r.Entries {
		for _, g := range e.Gaps {
			if e.HTTP != nil && g.Kind == "python_value_unresolved" && strings.HasSuffix(g.Detail, ": "+name) {
				gaps++
			}
		}
	}
	return gaps
}

// TestEnclosingLoss holds the programs in which the handler uses what the file has under the
// name of a parameter or a local of the function around, or what the language has under it: no
// record stands under the route, and the entry has a gap at the name. Without the function's own
// name there is a record.
func TestEnclosingLoss(t *testing.T) {
	const (
		run    = "import threading\ndef run(c):\n    os.system(c)\n"
		shell  = "shell = subprocess.run\n"
		inside = 1 // the record under the function run
	)
	for _, tt := range []struct {
		name, file, hidden, before, after, body, kind string
		under                                         int // the records under a function
	}{
		{"a function", run, "run", "", "wire(run)\n", "run(request.args['c'])", "command_execution_candidate", inside},
		{"another name for a function", shell, "shell", "", "wire(shell)\n", "shell(request.args['c'], shell=True)", "command_execution_candidate", 0},
		{"a function that a thread runs", run, "run", "", "wire(run)\n", "threading.Thread(target=run, args=(request.args['c'],)).start()", "command_execution_candidate", inside},
		{"a module", "", "os", "", "wire(os)\n", "os.system(request.args['c'])", "command_execution_candidate", 0},
		{"the request", "", "request", "", "wire(request)\n", "return '<p>' + request.args['q']", "xss_candidate", 0},
		{"a function of the language", "", "print", "", "wire(print)\n", "print(request.form['password'])", "log_sink_candidate", 0},
		{"the request by a call of a package", "", "request", "    import flask\n    request = flask.request._get_current_object()\n", "", "return '<p>' + request.args['q']", "xss_candidate", 0},
		{"a module by a call of a package", "", "subprocess", "    import importlib\n    subprocess = importlib.import_module('subprocess')\n", "", "subprocess.run(request.args['c'], shell=True)", "command_execution_candidate", 0},
		{"a function of the language by a call of a package", "", "print", "    import builtins, functools\n    print = functools.partial(builtins.print, flush=True)\n", "", "print(request.form['password'])", "log_sink_candidate", 0},
		{"a function of the file by a call of a package", run, "run", "    import functools\n    run = functools.partial(str)\n", "", "run(request.args['c'])", "command_execution_candidate", inside},
		{"a variable of the file by a call of a package", shell, "shell", "    import functools\n    shell = functools.partial(str)\n", "", "shell(request.args['c'], shell=True)", "command_execution_candidate", 0},
		{"a function that runs code", "", "eval", "    import functools\n    eval = functools.partial(str)\n", "", "eval(request.args['c'])", "code_execution_candidate", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := "        " + tt.body + "\n"
			if r := pythonReport(t, map[string]string{"app.py": around(aroundFlask+tt.file, "", "", body, "")}); kindsOf(r)[tt.kind] != 1 || len(r.Entries[0].Gaps) != 0 {
				t.Errorf("without the name: %d records, gaps %v", kindsOf(r)[tt.kind], r.Entries[0].Gaps)
			}
			parameters := ""
			if tt.before == "" {
				parameters = tt.hidden
			}
			r := pythonReport(t, map[string]string{"app.py": around(aroundFlask+tt.file, parameters, tt.before, body, tt.after)})
			under := kindsOf(r)[tt.kind]
			if all := len(usesOf(r, tt.kind, "")); under != 0 || all != tt.under || routeGaps(r, tt.hidden) != 1 {
				t.Errorf("%d records under the route and %d in all, %d gaps, want 0, %d and 1", under, all, routeGaps(r, tt.hidden), tt.under)
			}
		})
	}
}

// TestEnclosingProjectImport holds that an import in the function which is not followed leaves the
// gap when it hides something that the scan knows, whether it names a file of the project, a file
// that the scan does not find or a package.
func TestEnclosingProjectImport(t *testing.T) {
	const run = "def run(c):\n    os.system(c)\n"
	files := map[string]string{
		"tools.py": "import os\n" + run, "compat.py": "import os, subprocess\nfrom flask import request\n",
		"pkg/run.py": "x = 1\n",
	}
	for _, tt := range []struct {
		name, file, load, hidden, body string
		gaps                           int
	}{
		{"a function", run, "from tools import run", "run", "run(request.args['c'])", 1},
		{"a file of a folder", run, "from pkg import run", "run", "run(request.args['c'])", 1},
		{"the request", "", "from compat import request", "request", "return '<p>' + request.args['q']", 1},
		{"os", "", "from compat import os", "os", "os.system(request.args['c'])", 1},
		{"subprocess", "", "from compat import subprocess", "subprocess", "subprocess.run(request.args['c'], shell=True)", 1},
		{"a project file that hides nothing", "", "from tools import run", "run", "run(request.args['c'])", 0},
		{"the import of the file again", "from tools import run\n", "from tools import run", "run", "run(request.args['c'])", 0},
		{"a package that hides nothing", "", "from vendor import run", "run", "run(request.args['c'])", 0},
		{"the same thing of a package by another path", "", "from flask.globals import request", "request", "return '<p>' + request.args['q']", 1},
		{"a module of a package by another path", "", "import posix as os", "os", "os.system(request.args['c'])", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			all := map[string]string{"app.py": around(aroundFlask+tt.file, "", "    "+tt.load+"\n", "        "+tt.body+"\n", "")}
			for name, text := range files {
				all[name] = text
			}
			if got := routeGaps(pythonReport(t, all), tt.hidden); got != tt.gaps {
				t.Errorf("%d gaps, want %d", got, tt.gaps)
			}
		})
	}
	t.Run("a file beside one of a folder", func(t *testing.T) {
		// The scan looks for tools at the root of the project, not beside web/app.py.
		r := pythonReport(t, map[string]string{"web/app.py": around(aroundFlask+run, "", "    from tools import run\n", "        run(request.args['c'])\n", ""), "web/tools.py": "import os\n" + run})
		if got := routeGaps(r, "run"); got != 1 {
			t.Errorf("%d gaps, want 1", got)
		}
	})
}

// TestEnclosingPath pins that a route has no entry when its path uses a name which the followed
// function sets by a statement that is not read. The report has a gap at the registration.
func TestEnclosingPath(t *testing.T) {
	const page = "def page():\n    return '<p>' + request.args['q']\nwire()\n"
	register := "    for start in ['/a']:\n        app.add_url_rule(start + P, 'x', page)\n"
	checkEntries(t, aroundFlask+"P = '/file'\ndef wire():\n"+register+page, "GET /a/file xss=raw")
	r := checkEntries(t, aroundFlask+"P = '/file'\ndef wire():\n    with open('p') as P:\n        pass\n"+register+page)
	if !gapKind(r.Gaps, "python_dynamic_unresolved") {
		t.Errorf("no gap for the path: %v", r.Gaps)
	}
}

// TestEnclosingUse holds the forms of a use that leave the gap, and that a name which the
// function around gives an object of a package leaves none.
func TestEnclosingUse(t *testing.T) {
	for _, use := range []string{
		"thing()", "thing(request.args['q'])", "thing.go()", "thing.a.b(1)", "thing['a']()", "x = thing", "x = thing.a", "x = thing['a']",
		"str(thing)", "app.go(x=thing)", "app.go([thing])", "x = f'{thing}'", "x = [y for y in thing]", "x = [thing(y) for y in 'ab']",
		"x = lambda: 1 if thing else 2", "with thing() as x: pass", "for x in thing: pass", "render_template('a.html', x=thing)", "return thing",
		"if thing: pass", "assert thing", "raise thing", "del thing.a", "x = (thing)()", "x = [*thing]", "app.go(**thing)",
	} {
		t.Run(use, func(t *testing.T) {
			if got := routeGaps(pythonReport(t, map[string]string{"app.py": around(aroundFlask, "thing", "", "        "+use+"\n", "")}), "thing"); got == 0 {
				t.Error("no gap")
			}
		})
	}
	body := "        thing.go(request.args['q'])\n"
	inner := "        def show():\n            thing.go()\n        show()\n"
	for _, tt := range []struct {
		name, parameters, before, body string
		want                           int
	}{
		{"an application that the function makes", "", "    thing = Flask(__name__)\n", body, 0},
		{"a result of another function", "", "    thing = os.environ.get('X')()\n", body, 1},
		{"an import", "", "    import thing\n", body, 0},
		{"a function of the function around", "", "    def thing(c):\n        pass\n", "        thing(request.args['q'])\n", 1},
		{"set in the handler", "thing", "", "        thing = 1\n" + body, 0},
		{"in a function of the handler", "thing", "", inner, 1},
		{"no name of a function around", "", "", body, 0},
		{"a function of the handler that calls itself", "", "", "        def thing(n):\n            return [thing(c) for c in n]\n        return str(thing([]))\n", 0},
		{"a function of the handler that calls one below", "", "", "        def one(n):\n            return thing(n)\n        def thing(n):\n            return n\n        return str(one(1))\n", 0},
		{"a function of the handler that reads a name set below", "", "", "        def one():\n            return thing\n        thing = 1\n        return str(one())\n", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := routeGaps(pythonReport(t, map[string]string{"app.py": around(aroundFlask, tt.parameters, tt.before, tt.body, "")}), "thing"); got != tt.want {
				t.Errorf("%d gaps, want %d", got, tt.want)
			}
		})
	}
}

// TestEnclosingList shows a list of the function around that gets request data in the handler.
func TestEnclosingList(t *testing.T) {
	checkEntries(t, around(aroundFlask, "", "    rows = []\n", "        rows.append(request.args['q'])\n        return '<p>' + ''.join(rows)\n", ""), "GET /v0 xss=raw")
}

// TestUnreadCallValue holds values that go through a call which is not read, in handlers without
// a function around them: they are read as before.
func TestUnreadCallValue(t *testing.T) {
	t.Run("a query that a call returns", func(t *testing.T) {
		checkEntries(t, "import sqlite3\nfrom textwrap import dedent\nfrom flask import Flask\napp = Flask(__name__)\n@app.get('/v0')\ndef v0():\n    row = sqlite3.connect('d').execute(dedent('SELECT bio FROM users')).fetchone()\n    return '<p>' + row[0]\n", "GET /v0 xss=raw")
	})
	t.Run("a translated title beside a raw value", func(t *testing.T) {
		r := pythonReport(t, map[string]string{
			"app.py":           "from django.shortcuts import render\nfrom django.urls import path\nfrom django.utils.translation import gettext as _\ndef v(request):\n    ctx = {'title': _('Hello'), 'q': request.GET['q']}\n    return render(request, 'a.html', ctx)\nurlpatterns = [path('v', v)]\n",
			"templates/a.html": "<h1>{{ title }}</h1><p>{{ q|safe }}</p>\n",
		})
		uses := usesOf(r, "xss_candidate", "templates/a.html")
		if len(uses) == 0 || len(uses) != len(usesOf(r, "xss_candidate", "")) {
			t.Errorf("%d records in the template of %d", len(uses), len(usesOf(r, "xss_candidate", "")))
		}
		for _, u := range uses {
			if u.XSS.Protection != "raw" {
				t.Errorf("the output is %s, want raw", u.XSS.Protection)
			}
		}
	})
	t.Run("an address in a safe page", func(t *testing.T) {
		checkEntries(t, "from flask import Flask, request, url_for\nfrom markupsafe import escape\napp = Flask(__name__)\n@app.get('/v0')\ndef v0():\n    return f\"<a href='{url_for('v0')}'>x</a><p>{escape(request.args['q'])}</p>\"\n", "GET /v0 xss=encoded")
	})
	t.Run("a translated text for a command", func(t *testing.T) {
		r := pythonReport(t, map[string]string{"app.py": "import os\nfrom flask import Flask\nfrom flask_babel import gettext as _\napp = Flask(__name__)\ndef show(t):\n    os.system('x ' + t)\n@app.get('/v0')\ndef v0():\n    show(_('Hello'))\n    return 'x'\n"})
		if len(r.Entries) != 1 || len(usesOf(r, "command_execution_candidate", "")) != 0 {
			t.Errorf("%d entries and %d commands, want 1 and 0", len(r.Entries), len(usesOf(r, "command_execution_candidate", "")))
		}
	})
	t.Run("an address of a person in a log", func(t *testing.T) {
		r := pythonReport(t, map[string]string{"app.py": "import logging\nfrom flask import Flask\nfrom flask_babel import gettext as _\napp = Flask(__name__)\n@app.get('/v0')\ndef v0():\n    logging.info(_('write to ann@example.com'))\n    return 'x'\n"})
		if got := kindsOf(r)["log_sink_candidate"]; got != 1 {
			t.Errorf("%d log records, want 1", got)
		}
	})
}

// TestEnclosingTemplate holds that a template which comes from a name of the function around whose
// value is not known is a record for review: as a part of the text, or by a call that names it.
func TestEnclosingTemplate(t *testing.T) {
	const functions = "def same(v):\n    return v\ndef page(name):\n    return '<p>{{ q|safe }}</p>'\n"
	const open, data = "GET /v0 xss=unknown", ", q=request.args['q']"
	for _, tt := range []struct{ template, handed, want string }{
		{"card", data, open},
		{"card + '<b>'", data, open},
		{"'<b>' + card", data, open},
		{"f'<b>{card}</b>'", data, open},
		{"card.strip()", data, open},
		{"card.unread('<p>{{ q }}</p>')", data, open},
		{"card('<p>{{ q }}</p>')", data, open},
		{"card['a']('<p>{{ q }}</p>')", data, open},
		{"{'a': card}['a']", data, open},
		{"card if request.args.get('x') else '<p>{{ q }}</p>'", data, open},
		{"'<p>{{ q }}</p>' if request.args.get('x') else card", data, open},
		{"same(card)", data, open},
		{"'<p>{{ q }}</p>' + card()", data, open},
		{"card", ", q=escape(request.args['q'])", open},
		{"card", ", q=int(request.args['q'])", "GET /v0"},
		{"card", ", q=len(request.args['q'])", "GET /v0"},
		{"card", ", q=len(request.args['q']), z=request.args['z']", open},
		{"card", "", "GET /v0"},
		{"page('card')", data, "GET /v0 xss=raw"},
	} {
		t.Run(tt.template+tt.handed, func(t *testing.T) {
			r := checkEntries(t, around(aroundFlask+aroundCard+functions, "card", "", "        return render_template_string("+tt.template+tt.handed+")\n", ""), tt.want)
			for _, u := range usesOf(r, "xss_candidate", "") {
				if u.XSS.Protection == "unknown" && !namesValue(u, "card") {
					t.Errorf("no gap names the value: %v", u.Gaps)
				}
			}
		})
	}
	t.Run("a path of the file under the name", func(t *testing.T) {
		checkEntries(t, around(aroundFlask+"from pathlib import Path\ncard = Path('t.html')\n", "card", "", "        return render_template_string(str(card)"+data+")\n", ""), open)
	})
	t.Run("an import that hides nothing", func(t *testing.T) {
		checkEntries(t, around(aroundFlask, "", "    from m import raw as card\n", aroundPage, ""), "GET /v0")
	})
	t.Run("a call of a function that is hidden", func(t *testing.T) {
		r := checkEntries(t, around(aroundFlask+functions, "page", "", "        return render_template_string(page('card')"+data+")\n", ""), open)
		if got := routeGaps(r, "page"); got != 1 {
			t.Errorf("%d gaps for the function, want 1", got)
		}
	})
	t.Run("a function with a part of the name", func(t *testing.T) {
		// The question whether the template is code from outside stays with the function show.
		r := pythonReport(t, map[string]string{"app.py": around(aroundFlask+"def show(page):\n    return render_template_string(page"+data+")\n", "page", "    pages = {'a': page}\n", "        return show(pages['a'])\n", "")})
		if got := kindsOf(r)["xss_candidate"]; got != 1 {
			t.Errorf("%d records under the route, want 1", got)
		}
		if got := len(usesOf(r, "template_injection_candidate", "")); got != 1 {
			t.Errorf("%d records of the template, want 1", got)
		}
	})
}

// TestEnclosingFileText pins that a text of the file which a call hands over under its own name is
// not known in the handler. In the first cases the call in the handler that gets the parameter
// counts as one that can change the name of the file, so the text is not taken along.
func TestEnclosingFileText(t *testing.T) {
	const raw = "card = '<p>{{ q|safe }}</p>'\n"
	for _, tt := range []struct {
		name, file, after string
		want              []string
	}{
		{"raw", raw, "wire(card)\n", []string{"GET /v0 xss=unknown"}},
		{"encoded", aroundCard, "wire(card)\n", []string{"GET /v0 xss=unknown"}},
		{"raw, and another text", raw, "wire(card)\nwire('<p>{{ q }}</p>')\n", []string{"GET /v0 xss=encoded", "GET /v0 xss=unknown"}},
		{"raw, after a call that is not read", raw, "from m import other\nother(card)\nwire(card)\n", []string{"GET /v0 xss=unknown"}},
		{"set again under a condition", aroundCard + "if os.environ.get('RAW'):\n    " + raw, "wire(card)\n", []string{"GET /v0 xss=unknown"}},
		{"raw, by a list of arguments", raw, "wire(*[card])\n", []string{"GET /v0 xss=unknown"}},
		{"raw, by keyword", raw, "wire(card=card)\n", []string{"GET /v0 xss=unknown"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := checkEntries(t, around(aroundFlask+tt.file, "card", "", aroundPage, tt.after), tt.want...)
			if got := routeGaps(r, "card"); got != 1 {
				t.Errorf("%d gaps for the text, want 1", got)
			}
		})
	}
	t.Run("a text that decides a branch", func(t *testing.T) {
		// As before: a text that a call which is not read gets decides no branch.
		const wire = "def wire(prefix, mode):\n    @app.get(prefix + '/v0')\n    def v0():\n        if mode == 'on':\n            %s\n        return 'x'\n"
		const command, both = "os.system(request.args['c'])", "return '<p>' + request.args['q']\n        return '<p>' + str(escape(request.args['q']))"
		for _, tt := range []struct {
			name, change, other string // other is the text of a second file
			known               bool
		}{
			{"no call gets it", "", "", true},
			{"a call gets it", "announce(MODE)\n", "", false},
			{"global", "def configure():\n    global MODE\n    MODE = read(MODE)\nconfigure()\n", "", false},
			{"global, and another call", "def configure():\n    global MODE\n    MODE = 'on'\nconfigure()\nannounce(MODE)\n", "", false},
			{"with", "with read(MODE) as MODE:\n    pass\n", "", false},
			{"for", "for MODE in read(MODE):\n    pass\n", "", false},
			{"an assignment expression", "if (MODE := read(MODE)):\n    pass\n", "", false},
			{"match", "match read(MODE):\n    case MODE:\n        pass\n", "", false},
			{"globals", "globals()['MODE'] = read(MODE)\n", "", false},
			{"setattr", "setattr(sys.modules[__name__], 'MODE', read(MODE))\n", "", false},
			{"a second assignment", "MODE = read(MODE)\n", "", false},
			{"another file, by an attribute", "import conf\nannounce(MODE)\n", "def go():\n    import app\n    app.MODE = 'on'\ngo()\n", false},
			{"another file, by setattr", "import conf\nannounce(MODE)\n", "import app\nsetattr(app, 'MODE', 'on')\n", false},
			{"another file, by its dictionary", "import conf\nannounce(MODE)\n", "import app\napp.__dict__.update(MODE='on')\n", false},
		} {
			for kind, body := range map[string]string{"command_execution_candidate": command, "xss_candidate": both} {
				r := pythonReport(t, map[string]string{"app.py": aroundFlask + "import sys\nfrom settings import announce, read\nMODE = 'off'\n" + tt.change + strings.Replace(wire, "%s", body, 1) + "wire('/a', MODE)\n", "conf.py": tt.other})
				weak := kindsOf(r)["command_execution_candidate"] > 0 || slices.ContainsFunc(usesOf(r, "xss_candidate", ""), func(u analysis.CandidateUse) bool { return u.XSS.Protection == "raw" })
				if len(r.Entries) != 1 || weak == tt.known {
					t.Errorf("%s, %s: %d entries, weak %v, want one with %v", tt.name, kind, len(r.Entries), weak, !tt.known)
				}
			}
		}
	})
	t.Run("a list that a call gets", func(t *testing.T) {
		// The call can change the list, so its paths are not known.
		const wire = "def wire(paths):\n    for path in paths:\n        @app.get(path)\n        def v0():\n            return '<p>' + request.args['q']\nwire(PATHS)\n"
		checkEntries(t, aroundFlask+"PATHS = ['/v0']\n"+wire, "GET /v0 xss=raw")
		checkEntries(t, aroundFlask+"from settings import announce\nPATHS = ['/v0']\nannounce(PATHS)\n"+wire)
	})
	t.Run("a start of a path that a call gets", func(t *testing.T) {
		// As before: the route has no entry.
		checkEntries(t, aroundFlask+"from setup import announce\nPREFIX = '/api'\nannounce(PREFIX)\n@app.get(PREFIX + '/v0')\ndef v0():\n    return '<p>' + request.args['q']\n")
	})
}

// TestOrdinaryTemplate pins that a handler without a function around it reads its template as
// before. It does not say that each of these results is right.
func TestOrdinaryTemplate(t *testing.T) {
	const texts = "from textwrap import dedent\nA = '<p>{{ q }}</p>'\nB = '<b>{{ q }}</b>'\nRAW = '<p>{{ q|safe }}</p>'\nPAGES = {'a': RAW, 'b': A}\n"
	for template, want := range map[string]string{
		"A": "GET /v0 xss=encoded", "RAW": "GET /v0 xss=raw", "A + B": "GET /v0", "A if request.args.get('x') else B": "GET /v0",
		"open('card.html').read()": "GET /v0", "os.environ['T']": "GET /v0", "PAGES['a']": "GET /v0",
		"dedent(A)": "GET /v0 xss=encoded", "dedent(RAW)": "GET /v0 xss=raw",
	} {
		t.Run(template, func(t *testing.T) {
			checkEntries(t, aroundFlask+texts+"@app.get('/v0')\ndef v0():\n    return render_template_string("+template+", q=request.args['q'])\n", want)
		})
	}
	t.Run("a page in a page", func(t *testing.T) {
		checkEntries(t, aroundFlask+"def page(text):\n    return text.replace('q', 'q|safe')\n@app.get('/v0')\ndef v0():\n    return render_template_string(page('<p>{{ q }}</p>{{ body|safe }}'), body=render_template_string('<b>{{ z }}</b>', z=request.args['z']), q=request.args['q'])\n", "GET /v0 xss=encoded")
	})
}
