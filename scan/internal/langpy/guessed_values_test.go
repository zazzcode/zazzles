package langpy

import (
	"maps"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestPythonOpenResult: an entry that runs a function which another import can replace has a limit,
// and so has each of its records: none is Protected. want is the protection of each record of an
// HTML output, "open" with the limit or without a known protection, or the kind of another record.
func TestPythonOpenResult(t *testing.T) {
	const flask = "import logging, os, re, sqlite3\nfrom flask import Flask, render_template, render_template_string, request\napp = Flask(__name__)\n"
	const uncertain = "try:\n    from a import go\nexcept ImportError:\n    from b import go\n"
	const view = "@app.route('/x')\ndef view():\n    w = request.args['w']\n"
	const escape = "from markupsafe import escape\ndef go(t):\n    return escape(t)\n"
	const pass = "def go(t):\n    return t\n"
	const page = "from markupsafe import escape\ndef go(environ, sr):\n    return '<b>' + escape(environ['QUERY_STRING'])\n"
	const raw = "def go(environ, sr):\n    return '<b>' + environ['QUERY_STRING']\n"
	const wsgi = "import b\ndef main(environ, sr):\n    sr('200 OK', [('Content-Type', 'text/html')])\n    parts = environ['PATH_INFO'].split('/')\n    out = []\n    h = ROUTES[environ['PATH_INFO']]\n    if h is b.go:\n        out.append(h(environ, sr))\n    return out\n"
	const pick = "from importlib import import_module\nDESKS = {'b': ['go']}\ndef pick(desk, name):\n    return getattr(import_module(desk), name)\n"
	const store = "import sqlite3\nfrom markupsafe import escape\ndef go(t):\n    db = sqlite3.connect('n.db')\n    db.execute('INSERT INTO notes (body) VALUES (?)', "
	const stored = "@app.route('/y')\ndef notes():\n    db = sqlite3.connect('n.db')\n    row = db.execute('SELECT body FROM notes').fetchone()\n    return '<b>' + row['body']\n"
	const row = "import sqlite3\ndef go():\n    db = sqlite3.connect('n.db')\n    return db.execute('SELECT body FROM "
	const inner = "def inner(environ):\n"
	const thread = "import threading\ndef go(t):\n    return threading.Thread(target=put, args=(t,))\n"
	const twoTables = "from markupsafe import escape\n" + view + "    db = sqlite3.connect('n.db')\n    db.execute('INSERT INTO notes (body) VALUES (?)', (escape(w),))\n    db.execute('INSERT INTO drafts (body) VALUES (?)', (w,))\n    return 'ok'\n@app.route('/y')\ndef notes():\n"
	fallback := strings.Replace(wsgi, "ROUTES[environ['PATH_INFO']]", "ROUTES.get(environ['PATH_INFO'], go)", 1)
	fallback = strings.Replace(fallback, "    if h is b.go:\n        out", "    out", 1)
	selecting := "from p2 import DESKS\n" + strings.Replace(wsgi, "h = ROUTES[environ['PATH_INFO']]", "h = None\n    if parts[0] in DESKS:\n        h = pick(parts[0], parts[1])", 1)
	for _, tc := range []struct {
		name, a, b, main string
		more             map[string]string
		want             []string
		gap              bool
	}{
		{"escape", pass, escape, flask + uncertain + view + "    return '<b>' + go(w)\n", nil, []string{"open"}, true},
		{"escape, one import", pass, escape, flask + "from b import go\n" + view + "    return '<b>' + go(w)\n", nil, []string{"encoded"}, false},
		{"certain factory", pass, escape, flask + "from fac import make\n" + view + "    f = make()\n    return '<b>' + f(w)\n", map[string]string{"fac.py": uncertain + "def make():\n    return go\n"}, []string{"open"}, true},
		{"certain factory, one import", pass, escape, flask + "from fac import make\n" + view + "    f = make()\n    return '<b>' + f(w)\n", map[string]string{"fac.py": "from b import go\ndef make():\n    return go\n"}, []string{"encoded"}, false},
		{"table of an uncertain module", pass, escape + "TABLE = {'k': go}\n", flask + "try:\n    import a as im\nexcept ImportError:\n    import b as im\ndef make():\n    return im.TABLE['k']\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"open"}, true},
		{"uncertain key", "def go():\n    return 'raw'\n", "def go():\n    return 'esc'\n", flask + uncertain + "from fns import esc, raw\nTABLE = {'esc': esc, 'raw': raw}\ndef make(k):\n    return TABLE[k]\n" + view + "    k = go()\n    f = make(k)\n    return '<b>' + f(w)\n", map[string]string{"fns.py": "from markupsafe import escape\ndef esc(t):\n    return escape(t)\ndef raw(t):\n    return t\n"}, []string{"open"}, true},
		{"check", "import re\ndef go(t):\n    return re.match('.*', t)\n", "import re\ndef go(t):\n    return re.fullmatch('[a-z]+', t)\n", flask + uncertain + view + "    m = go(w)\n    return '<b>' + m.group(0)\n", nil, []string{"open"}, true},
		{"captured text", pass, "import re\ndef go(t):\n    m = re.match(r'(\\d+)$', t)\n    return m.group(1)\n", flask + uncertain + view + "    os.system('ls ' + go(w))\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"captured text of a match", pass, "import re\ndef go(t):\n    return re.match(r'(\\d+)$', t)\n", flask + uncertain + view + "    m = go(w)\n    os.system('ls ' + m.group(1))\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"closure", "def go():\n    return str\n", "from markupsafe import escape\ndef go(k=1):\n    def inner(t):\n        return escape(t)\n    return inner\n", flask + uncertain + view + "    f = go()\n    return '<b>' + f(w)\n", nil, []string{"open"}, true},
		{"uncertain factory", "def go():\n    return str\n", escape + "def inner(t):\n    return escape(t)\ndef go():\n    return inner\n", flask + uncertain + view + "    f = go()\n    return '<b>' + f(w)\n", nil, []string{"open"}, true},
		{"uncertain factory below a certain one", "def go():\n    return str\n", "from markupsafe import escape\ndef inner(t):\n    return escape(t)\ndef go():\n    return inner\n", flask + uncertain + "def make():\n    return go()\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"open"}, true},
		{"uncertain table", "TABLE = {'k': str}\n", escape + "TABLE = {'k': go}\n", flask + strings.ReplaceAll(uncertain, "import go", "import TABLE") + "def make():\n    return TABLE['k']\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"open"}, true},
		{"getattr on an uncertain module", pass, escape, flask + "try:\n    import a as im\nexcept ImportError:\n    import b as im\ndef make():\n    return getattr(im, 'go')\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"open"}, true},
		{"getattr on a module, one import", pass, escape, flask + "import b as im\ndef make():\n    return getattr(im, 'go')\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"encoded"}, false},
		{"members of an uncertain module", pass, escape, "import inspect\n" + flask + "try:\n    import a as im\nexcept ImportError:\n    import b as im\ndef make():\n    for name, fn in inspect.getmembers(im):\n        if name == 'go':\n            return fn\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"open"}, true},
		{"getattr in a path table", raw, page, "try:\n    import a as im\nexcept ImportError:\n    import b as im\nROUTES = {'/x': getattr(im, 'go')}\n" + wsgi, nil, []string{"open"}, true},
		{"stored value", store + "(t,))\n", store + "(escape(t),))\n", flask + uncertain + view + "    go(w)\n    return 'ok'\n" + stored, nil, []string{"sql_query_candidate", "open"}, true},
		{"stored value, one import", store + "(t,))\n", store + "(escape(t),))\n", flask + "from b import go\n" + view + "    go(w)\n    return 'ok'\n" + stored, nil, []string{"sql_query_candidate", "encoded"}, false},
		{"stored after the uncertain call", pass, pass, flask + uncertain + "from sure import put\n" + view + "    go('a')\n    put(w)\n    return 'ok'\n" + stored, map[string]string{"sure.py": strings.Replace(store, "def go", "def put", 1) + "(escape(t),))\n"}, []string{"sql_query_candidate", "open"}, true},
		{"raw value stored after the uncertain call", pass, pass, flask + uncertain + "from sure import put\n" + view + "    go('a')\n    put(w)\n    return 'ok'\n" + stored, map[string]string{"sure.py": strings.Replace(store, "def go", "def put", 1) + "(t,))\n"}, []string{"sql_query_candidate", "raw"}, true},
		{"stored beside a method with the uncertain call", pass, pass, flask + "from sure import put, S\n" + view + "    S().run()\n    put(w)\n    return 'ok'\n" + stored, map[string]string{"sure.py": uncertain + strings.Replace(store, "def go", "def put", 1) + "(escape(t),))\nclass S:\n    def run(self):\n        go('a')\n"}, []string{"sql_query_candidate", "open"}, true},
		{"function with a bare star", pass, pass, flask + "from markupsafe import escape\nfrom sure import put\n" + view + "    put(t=w)\n    return '<b>' + escape(w)\n", map[string]string{"sure.py": uncertain + "def put(*, t):\n    go(t)\n"}, []string{"open"}, true},
		{"stored by another entry", pass, pass, flask + uncertain + "from sure import put\n@app.route('/z')\ndef save():\n    put(request.args['w'])\n    return 'ok'\n" + view + "    go('a')\n    return 'ok'\n" + stored, map[string]string{"sure.py": strings.Replace(store, "def go", "def put", 1) + "(escape(t),))\n"}, []string{"sql_query_candidate", "encoded"}, true},
		{"argument of a function that is handed back", "def go():\n    return str\n", "def inner(t):\n    return 'y'\ndef go():\n    return inner\n", flask + uncertain + view + "    f = go()\n    os.system(f(w))\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"certain escape in the same entry", pass, pass, flask + uncertain + "from markupsafe import escape\n" + view + "    go('a')\n    return '<b>' + escape(w)\n", nil, []string{"open"}, true},
		{"certain escape in another entry", pass, pass, flask + uncertain + "from markupsafe import escape\n" + view + "    go('a')\n    return 'ok'\n@app.route('/y')\ndef other():\n    return '<b>' + escape(request.args['v'])\n", nil, []string{"encoded"}, true},
		{"row of the database", row + "drafts').fetchone()\n", row + "notes').fetchone()\n", flask + uncertain + twoTables + "    row = go()\n    return '<b>' + row['body']\n", nil, []string{"sql_query_candidate", "sql_query_candidate", "open"}, true},
		{"text of a query", "def go():\n    return 'SELECT body FROM drafts'\n", "def go():\n    return 'SELECT body FROM notes'\n", flask + uncertain + twoTables + "    db = sqlite3.connect('n.db')\n    row = db.execute(go()).fetchone()\n    return '<b>' + row['body']\n", nil, []string{"sql_query_candidate", "sql_query_candidate", "open"}, true},
		{"thread that is handed back", strings.Replace(store, "def go", "def put", 1) + "(t,))\n" + thread, strings.Replace(store, "def go", "def put", 1) + "(escape(t),))\n" + thread, flask + uncertain + view + "    j = go(w)\n    j.start()\n    return 'ok'\n" + stored, nil, []string{"sql_query_candidate", "open"}, true},
		{"member that setattr registers", "import sys\nfrom fns import raw\ndef go(t):\n    return t\nsetattr(sys.modules[__name__], 'go', raw)\n", "import sys\nfrom fns import esc\ndef go(t):\n    return t\nsetattr(sys.modules[__name__], 'go', esc)\n", "import inspect\n" + flask + "try:\n    import a as im\nexcept ImportError:\n    import b as im\ndef make():\n    for name, fn in inspect.getmembers(im):\n        if name == 'go':\n            return fn\n" + view + "    f = make()\n    return '<b>' + f(w)\n", map[string]string{"fns.py": "from markupsafe import escape\ndef esc(t):\n    return escape(t)\ndef raw(t):\n    return t\n"}, []string{"open"}, true},
		{"function in a dictionary of a path table", inner + "    return '<b>' + environ['QUERY_STRING']\ndef go():\n    return {'k': inner}\n", "from markupsafe import escape\n" + inner + "    return '<b>' + escape(environ['QUERY_STRING'])\ndef go():\n    return {'k': inner}\n", "import s\n" + uncertain + "ROUTES = {'/x': s.show}\ndef main(environ, sr):\n    sr('200 OK', [('Content-Type', 'text/html')])\n    out = []\n    h = ROUTES[environ['PATH_INFO']]\n    if h is s.show:\n        g = go()['k']\n        out.append(g(environ))\n    return out\n", map[string]string{"s.py": "def show(environ, sr):\n    return 'x'\n"}, []string{"open"}, true},
		{"settings of a template", "from jinja2 import Template\ndef go():\n    return Template('{{ a }}')\n", "from jinja2 import Template\ndef go():\n    return Template('{{ a }}', autoescape=True)\n", flask + uncertain + view + "    t = go()\n    return t.render(a=w)\n", nil, []string{"open"}, true},
		{"configuration in a log", pass, "def go(t):\n    return '***'\n", "import requests\n" + flask + uncertain + view + "    t = os.environ['CHANNEL']\n    requests.post(url=t)\n    logging.error('to %s', go(t))\n    return 'ok'\n", nil, []string{"log_sink_candidate"}, true},
		{"branch, same text on another way", "def go():\n    return 'x'\n", "def go():\n    return 'y'\n", flask + uncertain + view + "    k = go()\n    if w:\n        k = 'y'\n    if k == 'x':\n        os.system(w)\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"text of a template", "def go():\n    return '{{ a|safe }}'\n", "def go():\n    return '{{ a }}'\n", flask + uncertain + view + "    return render_template_string(go(), a=w)\n", nil, []string{"open"}, true},
		{"name of a template", "def go():\n    return 'raw.html'\n", "def go():\n    return 'esc.html'\n", "from starlette.templating import Jinja2Templates\n" + flask + uncertain + "from pages import show\n" + view + "    name = go()\n    return show(name, a=w)\n", map[string]string{"templates/esc.html": "<b>{{ a }}</b>", "templates/raw.html": "<b>{{ a|safe }}</b>"}, []string{"open"}, true},
		{"branch", "def go():\n    return 'x'\n", "def go():\n    return 'y'\n", flask + uncertain + view + "    k = go()\n    if k == 'x':\n        os.system(w)\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"address in a log", "def go():\n    return ''\n", "def go():\n    return 'joe@corp.org'\n", flask + uncertain + view + "    logging.info('u %s', go())\n    return 'ok'\n", nil, []string{"log_sink_candidate"}, true},
		{"handler of a path table", raw, page, uncertain + "ROUTES = {'/x': go}\n" + wsgi, nil, []string{"open"}, true},
		{"handler of a path table, fixed text", "def go(q, sr):\n    return '<b>' + q\n", "def go(q, sr):\n    return 'ok'\n", uncertain + "ROUTES = {'/x': go}\n" + strings.Replace(wsgi, "h(environ,", "h(environ['QUERY_STRING'],", 1), nil, []string{"open"}, true},
		{"handler of a path table, one import", raw, page, "from b import go\nROUTES = {'/x': go}\n" + wsgi, nil, []string{"encoded"}, false},
		{"handler of an uncertain module", raw, page, "try:\n    import a as im\nexcept ImportError:\n    import b as im\nROUTES = {'/x': im.go}\n" + wsgi, nil, []string{"open"}, true},
		{"uncertain path table", raw + "ROUTES = {'/x': go}\n", page + "ROUTES = {'/x': go}\n", strings.ReplaceAll(uncertain, "import go", "import ROUTES") + wsgi, nil, []string{"open"}, true},
		{"two path tables, one uncertain", raw + "OTHER = {'/y': go}\n", page + "OTHER = {'/y': go}\n", strings.ReplaceAll(uncertain, "import go", "import OTHER") + "from b import go\nROUTES = {'/x': go}\n" + strings.Replace(wsgi, "    h = ", "    o = OTHER[environ['PATH_INFO']]\n    o(environ, sr)\n    h = ", 1), nil, []string{"encoded"}, true},
		{"fallback of a path table", raw, page, uncertain + "from sure import other\nROUTES = {'/x': other}\n" + fallback, map[string]string{"sure.py": "def other(environ, sr):\n    return 'ok'\n"}, nil, true},
		{"uncertain selecting function", raw, page, "try:\n    from p1 import pick\nexcept ImportError:\n    from p2 import pick\n" + selecting, map[string]string{"p1.py": pick, "p2.py": pick}, []string{"open"}, true},
		{"selecting function, one import", raw, page, "from p2 import pick\n" + selecting, map[string]string{"p2.py": pick}, []string{"encoded"}, false},
	} {
		files := map[string]string{"a.py": tc.a, "b.py": tc.b, "main.py": tc.main}
		for name, text := range tc.more {
			files[name] = text
		}
		out := pythonReport(t, files)
		gap, http, gaps := false, map[string]bool{}, map[string][]analysis.Gap{}
		for _, e := range out.Entries {
			gaps[e.ID] = e.Gaps
			if http[e.ID] = e.Kind == "http"; http[e.ID] {
				gap = gap || slices.ContainsFunc(e.Gaps, uncertainImport)
			}
		}
		var got []string
		for _, u := range out.Uses {
			if !http[u.EntryID] || u.Kind == "input_validation_candidate" {
				continue
			}
			limited := slices.ContainsFunc(u.Gaps, uncertainImport)
			from := slices.Clone(gaps[u.EntryID])
			if u.XSS != nil {
				for _, entry := range u.XSS.RelatedEntries {
					from = append(from, gaps[entry]...)
				}
			}
			if limited != slices.ContainsFunc(from, uncertainImport) {
				t.Errorf("%s: limit of the record %t, not that of its entry or of one that stored its value", tc.name, limited)
			}
			if u.XSS != nil && u.XSS.Protection != "raw" && (limited || u.XSS.Protection == "unknown") {
				got = append(got, "open")
			} else if u.XSS != nil {
				got = append(got, u.XSS.Protection)
			} else {
				got = append(got, u.Kind)
			}
		}
		if !slices.Equal(got, tc.want) || gap != tc.gap {
			t.Errorf("%s: records %v, want %v; gap %t, want %t", tc.name, got, tc.want, gap, tc.gap)
		}
	}
}

// TestPythonOpenShared: dictionaries that share a value are marked once, not once for each path.
func TestPythonOpenShared(t *testing.T) {
	v := pythonValue{constant: true, literal: "x"}
	for range 40 {
		v = pythonValue{fields: map[string]pythonValue{"a": v, "b": v}}
	}
	v = guessedValue(v, analysis.Evidence{})
	for range 40 {
		v = v.fields["b"]
	}
	if !v.guessed || v.literal != "x" {
		t.Errorf("shared value: %+v", v)
	}
}

// TestPythonOpenPartly: the limit is also on the records that a failed reading keeps, and on those
// that a followed method adds. When the uncertain call is in that method, the records of the entry
// have it too.
func TestPythonOpenPartly(t *testing.T) {
	const head = "import os\nfrom flask import Flask, request\napp = Flask(__name__)\n"
	const uncertain = "try:\n    from a import go\nexcept ImportError:\n    from b import go\n"
	const view = "@app.route('/x')\ndef view():\n    w = request.args['w']\n"
	pythonStatementHook = func(m *pythonModule, n *sitter.Node) {
		if pyText(m, n) == "BOOM" {
			panic("boom")
		}
	}
	defer func() { pythonStatementHook = nil }()
	for _, tc := range []struct {
		name, app, store string
		want             map[string]bool // by the text of the command: has the limit
	}{
		{"entry that fails", head + uncertain + view + "    go(w)\n    os.system('one' + w)\n    BOOM\n", "", map[string]bool{"one": true}},
		{"method", head + "from store import Store\n" + view + "    os.system('one' + w)\n    Store().run(w)\n    return 'ok'\n",
			"import os\n" + uncertain + "class Store:\n    def run(self, w):\n        go(w)\n        os.system('two' + w)\n", map[string]bool{"one": true, "two": true}},
		{"method that fails", head + "from store import Store\n" + view + "    os.system('one' + w)\n    Store().run(w)\n    return 'ok'\n",
			"import os\n" + uncertain + "class Store:\n    def run(self, w):\n        go(w)\n        os.system('two' + w)\n        BOOM\n", map[string]bool{"one": true, "two": true}},
	} {
		out, err := Analyze(pythonFixture(t, map[string]string{"app.py": tc.app, "store.py": tc.store, "a.py": "def go(t):\n    return t\n", "b.py": "def go(t):\n    return 'x'\n"}), "")
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, u := range out.Uses {
			if _, text, ok := strings.Cut(u.Sink.Text, "os.system('"); ok && u.EntryFacts.HTTP != nil {
				got[text[:3]] = slices.ContainsFunc(u.Gaps, uncertainImport)
			}
		}
		if !maps.Equal(got, tc.want) {
			t.Errorf("%s: limits %v, want %v", tc.name, got, tc.want)
		}
	}
}

// Only an uncertain import in a followed method limits the entry. Another limit of the method
// stays with the method: the old records of the entry and their entry do not change.
func TestPythonOpenOnlyByImports(t *testing.T) {
	calls := strings.Repeat("            same(w)\n", 100)
	out, err := Analyze(pythonFixture(t, map[string]string{
		"app.py":   "from flask import Flask, request\nfrom store import Store\napp = Flask(__name__)\n@app.route('/x')\ndef view():\n    w = request.args['w']\n    Store().run(w)\n    return 'ok'\n",
		"store.py": "import os\ndef same(t):\n    return os.getenv(t)\nclass Store:\n    def run(self, w):\n        if w == 'a':\n            pass\n        elif w == 'b':\n            pass\n        elif w == 'c':\n" + calls + "        os.system(w)\n",
	}), "")
	if err != nil {
		t.Fatal(err)
	}
	followed := slices.ContainsFunc(out.Uses, func(u analysis.CandidateUse) bool { return u.Added && u.Sink.Text == "os.system(w)" })
	for _, e := range out.Entries {
		if e.HTTP != nil && (!followed || len(e.Gaps) != 0) {
			t.Errorf("followed %t, gaps of the entry %+v", followed, e.Gaps)
		}
	}
}
