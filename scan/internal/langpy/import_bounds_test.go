package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const labelDefinition = "def label(text):\n    return text.strip()"

func TestPythonStaticImportBounds(t *testing.T) {
	const start = "from fastapi import FastAPI\napp = FastAPI()\n"
	const view = "@app.get('/view')\ndef view(item):\n    return label(item)\n"
	for _, tc := range []struct {
		name, statement, target string
		hops                    int
		flowOnly                bool   // the strict reader takes no name with two bindings
		last                    string // the file that is followed although another import can apply
	}{
		{"missing", "from missing import label", "", 0, false, ""},
		{"shadowed", "from labels import label\nlabel = other", "", 0, false, ""},
		{"one", "from labels import label", "labels.py", 0, false, ""},
		{"if and else", "if choice:\n    from labels import label\nelse:\n    from decoy import label", "", 0, false, "decoy.py"},
		{"else and if", "if choice:\n    from decoy import label\nelse:\n    from labels import label", "", 0, false, "labels.py"},
		{"try and except", "try:\n    from decoy import label\nexcept ImportError:\n    from labels import label", "", 0, false, "labels.py"},
		{"optional replacement", "from decoy import label\nif choice:\n    from labels import label", "", 0, false, "labels.py"},
		{"three branches", "if choice:\n    from decoy import label\nelif other:\n    from labels import label\nelse:\n    from missing import label\nif more:\n    from labels import label", "", 0, false, "labels.py"},
		{"branches of another file", "from either import label", "", 0, false, "labels.py"},
		{"later import", "if choice:\n    from decoy import label\nelse:\n    from missing import label\nfrom labels import label", "labels.py", 0, true, ""},
		{"later import in the branch", "if choice:\n    from decoy import label\n    from labels import label", "labels.py", 0, true, ""},
		{"one function in two ways", "try:\n    from .labels import label\nexcept ImportError:\n    from again import label", "labels.py", 0, true, ""},
		{"package, then file", "try:\n    from missing import label\nexcept ImportError:\n    from labels import label", "labels.py", 0, true, ""},
		{"file, then package", "try:\n    from labels import label\nexcept ImportError:\n    from missing import label", "", 0, false, ""},
		{"finally", "try:\n    from decoy import label\nfinally:\n    from labels import label", "labels.py", 0, true, ""},
		{"with, which can end early", "from decoy import label\nwith suppress(ImportError):\n    from labels import label", "", 0, false, "labels.py"},
		{"types last", "import typing\nfrom labels import label\nif typing.TYPE_CHECKING:\n    from decoy import label", "", 0, false, "decoy.py"},
		{"types only", "from typing import TYPE_CHECKING\nif (TYPE_CHECKING):\n    from labels import label", "labels.py", 0, false, ""},
		{"not for types, negated", "import typing\nif typing.TYPE_CHECKING or other:\n    from decoy import label\nif not typing.TYPE_CHECKING:\n    from labels import label", "", 0, false, "labels.py"},
		{"not for types", "from typing import TYPE_CHECKING\nif TYPE_CHECKING:\n    from decoy import label\nelse:\n    from labels import label", "labels.py", 0, true, ""},
		{"cycle", "from loop import label", "", 0, false, ""},
		{"seven", "from hop1 import label", "hop7.py", 7, false, ""},
		{"eight", "from hop1 import label", "hop8.py", 8, false, ""},
		{"nine", "from hop1 import label", "", 9, false, ""},
	} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reverse=%t", tc.name, reverse), func(t *testing.T) {
				files := map[string]string{
					"app.py":    start + tc.statement + "\n" + view,
					"labels.py": labelDefinition + "\n",
					"decoy.py":  "def label(text):\n    return 'other'\n",
					"loop.py":   "from app import label\n",
					"again.py":  "from labels import label\n",
					"either.py": "try:\n    from decoy import label\nexcept ImportError:\n    from labels import label\n",
				}
				for i := 1; i < tc.hops; i++ {
					files[fmt.Sprintf("hop%d.py", i)] = fmt.Sprintf("from hop%d import label\n", i+1)
				}
				if tc.hops > 0 {
					files[fmt.Sprintf("hop%d.py", tc.hops)] = labelDefinition + "\n"
				}
				set := orderedPythonSet(t, files, reverse)
				var want analysis.Span
				if tc.target != "" {
					want = fixtureSpan(t, tc.target, files[tc.target], labelDefinition)
				}
				var last analysis.Span
				if tc.last != "" {
					last = fixtureSpan(t, tc.last, files[tc.last], strings.TrimSuffix(files[tc.last], "\n"))
				}
				checkStaticImport(t, set, want, last, tc.flowOnly)
			})
		}
	}
}

func checkStaticImport(t *testing.T, set *pythonSet, want, last analysis.Span, flowOnly bool) {
	t.Helper()
	routes := set.routeEntries()
	if len(routes) != 1 {
		t.Fatal("expected one handler")
	}
	route := routes[0]
	call := route.fn.ChildByFieldName("body").NamedChild(0).NamedChild(0)
	if call.Kind() != "call" || pyText(route.module, call) != "label(item)" {
		t.Fatal("missing call site")
	}
	m, defs := set.calledDefinition(route.module, call)
	var got analysis.Span
	if m != nil {
		if len(defs) != 1 {
			t.Fatalf("unexpected definitions: %v", defs)
		}
		got = parse.Span(m.file, defs[0])
	}
	if flowOnly {
		if got != (analysis.Span{}) {
			t.Errorf("definition %+v of a name with two bindings", got)
		}
	} else if got != want {
		t.Errorf("definition %+v, want %+v", got, want)
	}
	work := 0
	f := pythonWitnessTestFlow(set, route.module, &work)
	f.route = route
	f.parameters(route.fn)
	result := f.eval(call)
	if len(result.deps) != 1 {
		t.Fatalf("expected one input dependency, got %+v", result.deps)
	}
	app := string(route.module.src)
	source := fixtureSubspan(fixtureSpan(t, "app.py", app, "view(item)"), "view(", "item")
	argument := fixtureSubspan(fixtureSpan(t, "app.py", app, "label(item)"), "label(", "item")
	dep := result.deps[0].dep
	if dep.Source.Kind != "input_source" || dep.Source.Span != source ||
		len(dep.Transfers) == 0 || dep.Transfers[0].Kind != "value_reference" || dep.Transfers[0].Span != argument {
		t.Fatalf("expected input at %+v and argument at %+v, got %+v", source, argument, dep)
	}
	var definitions []analysis.Span
	for _, e := range f.context {
		if e.Kind == "helper_definition" {
			definitions = append(definitions, e.Span)
		}
	}
	if want == (analysis.Span{}) {
		var followed []analysis.Span
		if last != (analysis.Span{}) {
			followed = []analysis.Span{last}
		}
		if len(result.gaps) != 1 || result.gaps[0].Kind != "python_call_unresolved" ||
			result.gaps[0].At != parse.Span(route.module.file, call) || result.deps[0].protection != "unknown" ||
			!slices.Equal(definitions, followed) {
			t.Fatalf("expected unresolved call that follows %+v, got context %+v and result %+v", followed, f.context, result)
		}
		return
	}
	if len(result.gaps) != 0 || !slices.Equal(definitions, []analysis.Span{want}) {
		t.Fatalf("expected one expansion of %+v, got %+v with gaps %+v", want, definitions, result.gaps)
	}
}

// TestPythonOpenCall: a call with two possible functions follows the last import. The entry shows
// a gap at it, also when the call gets no input, no record is lost, and what the function hands
// back never counts as protected.
func TestPythonOpenCall(t *testing.T) {
	const run = "import os\ndef go(c):\n    os.system(c)\n"
	const app = "import os, threading\nfrom flask import Flask, request\napp = Flask(__name__)\n"
	const route = "@app.route('/x')\ndef view():\n    "
	branches := func(name string) string {
		return fmt.Sprintf("if choice:\n    from a import %[1]s\nelse:\n    from b import %[1]s\n", name)
	}
	for _, tc := range []struct {
		name, a, b, head, body string
		gap                    string   // the text of the call, "" for none
		want                   []string // the command records, by entry, file and source
	}{
		{"operation in the function", run, run, "", "go(request.args['c'])", "go(request.args['c'])", []string{"http b.py request.args"}},
		{"thread", run, run, "", "threading.Thread(target=go, args=(request.args['c'],)).start()", "go", []string{"http b.py request.args"}},
		{"source in the function", "def go():\n    return 'a'\n", "from flask import request\ndef go():\n    return request.form['c']\n", "", "os.system(go())", "go()", []string{"http main.py request.form"}},
		{"source in a field", "def go():\n    return {}\n", "from flask import request\ndef go():\n    return {'c': int(request.form['c'])}\n", "", "os.system(str(go()['c']))", "go()", []string{"http main.py request.form"}},
		{"no input", "def go():\n    return 'a'\n", "def go():\n    return 'b'\n", "", "os.system(go())", "go()", nil},
		{"safe in one of them", "def go(c):\n    return c\n", "import shlex\ndef go(c):\n    return shlex.quote(c)\n", "", "os.system('ls ' + go(request.args['c']))", "go(request.args['c'])", []string{"http main.py request.args"}},
		{"other one hands the argument back", "def go(c):\n    return c\n", "def go(c):\n    return 'b'\n", "", "os.system(go(request.args['c']))", "go(request.args['c'])", []string{"http main.py request.args"}},
		{"safe in a function that is handed back", "def go():\n    return str\n", "import shlex\ndef inner(c):\n    return shlex.quote(c)\ndef go():\n    return inner\n", "", "f = go()\n    os.system('ls ' + f(request.args['c']))", "go()", []string{"http main.py request.args"}},
		{"safe in a closure that is handed back", "def go():\n    return str\n", "import shlex\ndef go():\n    x = 1\n    def inner(c):\n        return shlex.quote(c)\n    return inner\n", "", "f = go()\n    os.system('ls ' + f(request.args['c']))", "go()", []string{"http main.py request.args"}},
		{"operation in a function that is handed back", "def go():\n    return str\n", "import os\ndef go():\n    def inner(c):\n        os.system(c)\n    return inner\n", "", "f = go()\n    f(request.args['c'])", "go()", []string{"http b.py request.args", "function b.py c"}},
		{"one import", run, run, "from b import go\n", "go(request.args['c'])", "", []string{"http b.py request.args"}},
	} {
		for _, reverse := range []bool{false, true} {
			head := tc.head
			if head == "" {
				head = branches("go")
			}
			main := app + head + route + tc.body + "\n    return 'ok'\n"
			set := orderedPythonSet(t, map[string]string{"a.py": tc.a, "b.py": tc.b, "main.py": main}, reverse)
			out, err := set.report("", nil)
			if err != nil {
				t.Fatal(err)
			}
			entries, gaps := map[string]string{}, []string{}
			for _, e := range out.Entries {
				entries[e.ID] = e.Kind
				for _, g := range e.Gaps {
					if g.Kind == "python_call_unresolved" {
						gaps = append(gaps, main[g.At.StartByte:g.At.EndByte])
					}
				}
			}
			var got []string
			for _, u := range out.Uses {
				if u.Kind != "command_execution_candidate" || u.Sink.Span.File == "a.py" {
					continue // nothing calls the function of a.py: it has a record of its own
				}
				got = append(got, entries[u.EntryID]+" "+u.Sink.Span.File+" "+u.Dependencies[0].Source.Text)
				if tc.gap != "" && u.Sink.Span.File == "main.py" && (u.Completeness == nil || !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == "python_call_unresolved" })) {
					t.Errorf("%s: the open call does not keep the record open: %+v", tc.name, u.Completeness)
				}
			}
			if !slices.Equal(got, tc.want) || tc.gap == "" && len(gaps) > 0 || tc.gap != "" && !slices.Equal(gaps, []string{tc.gap}) {
				t.Errorf("%s, reverse=%t: records %v, want %v; gaps %q", tc.name, reverse, got, tc.want, gaps)
			}
		}
	}
	set := orderedPythonSet(t, map[string]string{"a.py": app, "b.py": app, "main.py": "from flask import request\n" + branches("app") + route + "return 'x'\n"}, false)
	if routes := set.routeEntries(); len(routes) != 1 || routes[0].route.Method != "GET" {
		t.Errorf("application of two branches: %+v", routes)
	}
	// The readers of a proof enter a function too.
	set = orderedPythonSet(t, map[string]string{"a.py": "def go(c):\n    return c\n", "b.py": "def go(c):\n    return c\n", "main.py": branches("go") + "def outer(c):\n    return go(c)\n"}, false)
	m := set.modules["main.py"]
	if set.stableWitnessReference(m, "go") || set.callableSummary(m, m.funcs["outer"]).Closed() || set.witnessPlan(m, m.funcs["outer"]).reason == "" {
		t.Error("a proof uses a function that is not certain")
	}
}

// TestPythonOpenResult: what the function of the last import gives finds an operation and proves
// nothing: no escape, check, text or template of it counts as protection. want is the protection
// of each record of an HTML output, or the kind of another record.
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
	fallback := strings.Replace(wsgi, "ROUTES[environ['PATH_INFO']]", "ROUTES.get(environ['PATH_INFO'], go)", 1)
	fallback = strings.Replace(fallback, "    if h is b.go:\n        out", "    out", 1)
	selecting := "from p2 import DESKS\n" + strings.Replace(wsgi, "h = ROUTES[environ['PATH_INFO']]", "h = None\n    if parts[0] in DESKS:\n        h = pick(parts[0], parts[1])", 1)
	for _, tc := range []struct {
		name, a, b, main string
		more             map[string]string
		want             []string
		gap              bool
	}{
		{"escape", pass, escape, flask + uncertain + view + "    return '<b>' + go(w)\n", nil, []string{"unknown"}, true},
		{"escape, one import", pass, escape, flask + "from b import go\n" + view + "    return '<b>' + go(w)\n", nil, []string{"encoded"}, false},
		{"certain factory", pass, escape, flask + "from fac import make\n" + view + "    f = make()\n    return '<b>' + f(w)\n", map[string]string{"fac.py": uncertain + "def make():\n    return go\n"}, []string{"unknown"}, true},
		{"certain factory, one import", pass, escape, flask + "from fac import make\n" + view + "    f = make()\n    return '<b>' + f(w)\n", map[string]string{"fac.py": "from b import go\ndef make():\n    return go\n"}, []string{"encoded"}, false},
		{"table of an uncertain module", pass, escape + "TABLE = {'k': go}\n", flask + "try:\n    import a as im\nexcept ImportError:\n    import b as im\ndef make():\n    return im.TABLE['k']\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"unknown"}, true},
		{"uncertain key", "def go():\n    return 'raw'\n", "def go():\n    return 'esc'\n", flask + uncertain + "from fns import esc, raw\nTABLE = {'esc': esc, 'raw': raw}\ndef make(k):\n    return TABLE[k]\n" + view + "    k = go()\n    f = make(k)\n    return '<b>' + f(w)\n", map[string]string{"fns.py": "from markupsafe import escape\ndef esc(t):\n    return escape(t)\ndef raw(t):\n    return t\n"}, []string{"unknown"}, true},
		{"check", "import re\ndef go(t):\n    return re.match('.*', t)\n", "import re\ndef go(t):\n    return re.fullmatch('[a-z]+', t)\n", flask + uncertain + view + "    m = go(w)\n    return '<b>' + m.group(0)\n", nil, []string{"unknown"}, true},
		{"captured text", pass, "import re\ndef go(t):\n    m = re.match(r'(\\d+)$', t)\n    return m.group(1)\n", flask + uncertain + view + "    os.system('ls ' + go(w))\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"captured text of a match", pass, "import re\ndef go(t):\n    return re.match(r'(\\d+)$', t)\n", flask + uncertain + view + "    m = go(w)\n    os.system('ls ' + m.group(1))\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"closure", "def go():\n    return str\n", "from markupsafe import escape\ndef go(k=1):\n    def inner(t):\n        return escape(t)\n    return inner\n", flask + uncertain + view + "    f = go()\n    return '<b>' + f(w)\n", nil, []string{"unknown"}, true},
		{"uncertain factory", "def go():\n    return str\n", escape + "def inner(t):\n    return escape(t)\ndef go():\n    return inner\n", flask + uncertain + view + "    f = go()\n    return '<b>' + f(w)\n", nil, []string{"unknown"}, true},
		{"uncertain factory below a certain one", "def go():\n    return str\n", "from markupsafe import escape\ndef inner(t):\n    return escape(t)\ndef go():\n    return inner\n", flask + uncertain + "def make():\n    return go()\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"unknown"}, true},
		{"uncertain table", "TABLE = {'k': str}\n", escape + "TABLE = {'k': go}\n", flask + strings.ReplaceAll(uncertain, "import go", "import TABLE") + "def make():\n    return TABLE['k']\n" + view + "    f = make()\n    return '<b>' + f(w)\n", nil, []string{"unknown"}, true},
		{"settings of a template", "from jinja2 import Template\ndef go():\n    return Template('{{ a }}')\n", "from jinja2 import Template\ndef go():\n    return Template('{{ a }}', autoescape=True)\n", flask + uncertain + view + "    t = go()\n    return t.render(a=w)\n", nil, []string{"unknown"}, true},
		{"configuration in a log", pass, "def go(t):\n    return '***'\n", "import requests\n" + flask + uncertain + view + "    t = os.environ['CHANNEL']\n    requests.post(url=t)\n    logging.error('to %s', go(t))\n    return 'ok'\n", nil, []string{"log_sink_candidate"}, true},
		{"branch, same text on another way", "def go():\n    return 'x'\n", "def go():\n    return 'y'\n", flask + uncertain + view + "    k = go()\n    if w:\n        k = 'y'\n    if k == 'x':\n        os.system(w)\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"text of a template", "def go():\n    return '{{ a|safe }}'\n", "def go():\n    return '{{ a }}'\n", flask + uncertain + view + "    return render_template_string(go(), a=w)\n", nil, []string{"unknown"}, true},
		{"name of a template", "def go():\n    return 'raw.html'\n", "def go():\n    return 'esc.html'\n", "from starlette.templating import Jinja2Templates\n" + flask + uncertain + "from pages import show\n" + view + "    name = go()\n    return show(name, a=w)\n", map[string]string{"templates/esc.html": "<b>{{ a }}</b>", "templates/raw.html": "<b>{{ a|safe }}</b>"}, []string{"unknown"}, true},
		{"branch", "def go():\n    return 'x'\n", "def go():\n    return 'y'\n", flask + uncertain + view + "    k = go()\n    if k == 'x':\n        os.system(w)\n    return 'ok'\n", nil, []string{"command_execution_candidate"}, true},
		{"address in a log", "def go():\n    return ''\n", "def go():\n    return 'joe@corp.org'\n", flask + uncertain + view + "    logging.info('u %s', go())\n    return 'ok'\n", nil, []string{"log_sink_candidate"}, true},
		{"handler of a path table", raw, page, uncertain + "ROUTES = {'/x': go}\n" + wsgi, nil, []string{"unknown"}, true},
		{"handler of a path table, one import", raw, page, "from b import go\nROUTES = {'/x': go}\n" + wsgi, nil, []string{"encoded"}, false},
		{"handler of an uncertain module", raw, page, "try:\n    import a as im\nexcept ImportError:\n    import b as im\nROUTES = {'/x': im.go}\n" + wsgi, nil, []string{"unknown"}, true},
		{"uncertain path table", raw + "ROUTES = {'/x': go}\n", page + "ROUTES = {'/x': go}\n", strings.ReplaceAll(uncertain, "import go", "import ROUTES") + wsgi, nil, []string{"unknown"}, true},
		{"two path tables, one uncertain", raw + "OTHER = {'/y': go}\n", page + "OTHER = {'/y': go}\n", strings.ReplaceAll(uncertain, "import go", "import OTHER") + "from b import go\nROUTES = {'/x': go}\n" + strings.Replace(wsgi, "    h = ", "    o = OTHER[environ['PATH_INFO']]\n    o(environ, sr)\n    h = ", 1), nil, []string{"encoded"}, true},
		{"fallback of a path table", raw, page, uncertain + "from sure import other\nROUTES = {'/x': other}\n" + fallback, map[string]string{"sure.py": "def other(environ, sr):\n    return 'ok'\n"}, nil, true},
		{"uncertain selecting function", raw, page, "try:\n    from p1 import pick\nexcept ImportError:\n    from p2 import pick\n" + selecting, map[string]string{"p1.py": pick, "p2.py": pick}, []string{"unknown"}, true},
		{"selecting function, one import", raw, page, "from p2 import pick\n" + selecting, map[string]string{"p2.py": pick}, []string{"encoded"}, false},
	} {
		files := map[string]string{"a.py": tc.a, "b.py": tc.b, "main.py": tc.main}
		for name, text := range tc.more {
			files[name] = text
		}
		out := pythonReport(t, files)
		gap, http := false, map[string]bool{}
		for _, e := range out.Entries {
			if http[e.ID] = e.Kind == "http"; http[e.ID] {
				gap = gap || slices.ContainsFunc(e.Gaps, func(g analysis.Gap) bool {
					return g.Kind == "python_call_unresolved" && strings.HasPrefix(g.Detail, openDetail)
				})
			}
		}
		var got []string
		for _, u := range out.Uses {
			if !http[u.EntryID] || u.Kind == "input_validation_candidate" {
				continue
			}
			if tc.gap && slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return len(d.Transforms) > 0 }) {
				t.Errorf("%s: a pattern of the function counts", tc.name)
			}
			if u.XSS != nil {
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
	v = openValue(v, &analysis.Gap{Kind: "python_call_unresolved"}, analysis.Evidence{})
	for range 40 {
		v = v.fields["b"]
	}
	if !v.guessed || v.literal != "x" || len(v.gaps) != 1 {
		t.Errorf("shared value: %+v", v)
	}
}
