package langpy

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const wsgiJobs = `import os
import sqlite3
from urllib.parse import parse_qs

def files(environ, start_response):
    value = parse_qs(environ["QUERY_STRING"]).get("q", [""])[0]
    os.system("ls " + value)
    return done(start_response)

def rows(environ, start_response):
    value = parse_qs(environ.get("QUERY_STRING", "")).get("q", [""])[0]
    sqlite3.connect("a.db").execute("select * from t where n = '" + value + "'")
    return done(start_response)

def quiet(environ, start_response):
    return done(start_response)

def done(start_response):
    start_response("200 OK", [("Content-Type", "text/plain")])
    return [b"ok"]
`

const wsgiMissing = `
def missing(environ, start_response):
    start_response("404 NOT FOUND", [])
    return [b""]
`

// wsgiReport scans the sources and checks that every evidence text is the
// source at its position.
func wsgiReport(t *testing.T, files map[string]string) *analysis.AnalysisReport {
	t.Helper()
	r, err := Analyze(pythonFixture(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	withoutFunctionEntries(r)
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		t.Fatal(err)
	}
	var check func(any)
	check = func(v any) {
		switch v := v.(type) {
		case []any:
			for _, x := range v {
				check(x)
			}
		case map[string]any:
			for _, x := range v {
				check(x)
			}
			text, _ := v["text"].(string)
			span, _ := v["span"].(map[string]any)
			// A field projection names the field, not the source.
			if text == "" || span == nil || v["kind"] == "field_projection" {
				return
			}
			src := files[fmt.Sprint(span["file"])]
			start, _ := span["start_byte"].(float64)
			end, _ := span["end_byte"].(float64)
			if int(end) > len(src) || src[int(start):int(end)] != text {
				t.Errorf("evidence %v is not the source at %v: %q", v["kind"], span, text)
			}
		}
	}
	check(tree)
	return r
}

// wsgiSummary lists each entry with the operations recorded for it.
func wsgiSummary(r *analysis.AnalysisReport) []string {
	out := []string{}
	for _, e := range r.Entries {
		line := e.Name
		kinds := []string{}
		for _, u := range r.Uses {
			if u.EntryID != e.ID || u.Kind != "command_execution_candidate" && u.Kind != "sql_query_candidate" {
				continue
			}
			kind := strings.Split(u.Kind, "_")[0]
			if len(u.Dependencies) == 0 || !strings.Contains(u.Dependencies[0].Source.Text, "QUERY_STRING") {
				kind += " without the query string"
			}
			kinds = append(kinds, kind)
		}
		sort.Strings(kinds)
		for _, g := range e.Gaps {
			if strings.HasPrefix(g.Detail, "The call of the function") {
				kinds = append(kinds, "not followed")
			}
		}
		out = append(out, strings.Join(append([]string{line}, kinds...), " "))
	}
	sort.Strings(out)
	return out
}

// wsgiGaps counts the gaps of one kind in app.py.
func wsgiGaps(r *analysis.AnalysisReport, kind string) int {
	n := 0
	for _, g := range r.Gaps {
		if g.Kind == kind && g.At.File == "app.py" {
			n++
		}
	}
	return n
}

func TestWSGIPathTables(t *testing.T) {
	const table = `PAGES = {"/files": files, "/rows": rows, "/quiet": quiet}` + "\n"
	const imports = "from jobs import files, rows, quiet\n"
	const nested = `DESKS = {"tools": {"files": jobs.files, "rows": jobs.rows}, "other": {"quiet": jobs.quiet}}` + "\n"
	const app = wsgiMissing + "def application(environ, start_response):\n"
	one := []string{"GET /files command", "GET /quiet", "GET /rows sql"}
	two := []string{"GET /depot/other/quiet", "GET /depot/tools/files command", "GET /depot/tools/rows sql"}
	const parts = `    parts = [p for p in environ["PATH_INFO"].split("/") if p != ""]
    if parts[0] != "depot":
        return missing(environ, start_response)
`
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string
		gaps  int
	}{
		{"subscript", map[string]string{"app.py": imports + table + app + "    return PAGES[environ[\"PATH_INFO\"]](environ, start_response)\n"}, one, 0},
		{"get with a test for none", map[string]string{"app.py": imports + table + app + `    page = PAGES.get(environ.get("PATH_INFO", ""))
    if page is None:
        return missing(environ, start_response)
    return page(environ, start_response)
`}, one, 0},
		{"get with a default, imported table", map[string]string{"pages.py": imports + table, "app.py": "from pages import PAGES\n" + app + `    path = environ["PATH_INFO"].rstrip("/") or "/"
    page = PAGES.get(path, missing)
    return page(environ, start_response)
`}, one, 0},
		{"table of an imported module under a local name", map[string]string{"pages.py": imports + table, "app.py": "import pages\n" + app + `    known = pages.PAGES
    if environ["PATH_INFO"] in known:
        page = known[environ["PATH_INFO"]]
    else:
        page = missing
    return page(environ, start_response)
`}, one, 0},
		{"key through a parameter and a return", map[string]string{"app.py": imports + table + wsgiMissing + `
def path_of(env):
    return env.get("PATH_INFO", "/").rstrip("/")

def find(path):
    if path not in PAGES:
        return missing
    return PAGES[path]

def application(environ, start_response):
    page = find(path_of(environ))
    return page(environ, start_response)
`}, one, 0},
		{"loop over the items", map[string]string{"app.py": imports + table + app + `    for path, page in PAGES.items():
        if environ["PATH_INFO"].startswith(path):
            return page(environ, start_response)
    return missing(environ, start_response)
`}, one, 0},
		{"keys without a slash after a prefix", map[string]string{"app.py": imports + `PAGES = {"files": files, "rows": rows}` + "\n" + app + parts + "    return PAGES[parts[1]](environ, start_response)\n"},
			[]string{"GET /depot/files command", "GET /depot/rows sql"}, 0},
		{"keys after the start that a branch tests", map[string]string{"app.py": imports + `TOOLS = {"files": files, "tools/rows": rows}` + "\nPAGES = {\"quiet\": quiet}\n" + app + `    path = environ["PATH_INFO"]
    if path.startswith("/static/"):
        return missing(environ, start_response)
    elif path.startswith("/tools/"):
        return TOOLS[path[7:]](environ, start_response)
    return PAGES[path[1:]](environ, start_response)
`}, []string{"GET /quiet", "GET /tools/files command", "GET /tools/tools/rows sql"}, 1},
		{"a helper that reads a value by name is no application", map[string]string{"values.py": `from urllib.parse import parse_qs
def value(environ, name):
    return parse_qs(environ.get("QUERY_STRING", "")).get(name, [""])[0]
`}, []string{}, 0},
		{"two levels, direct reads", map[string]string{"app.py": "import jobs\n" + nested + app + parts + "    return DESKS[parts[1]][parts[2]](environ, start_response)\n"}, two, 0},
		{"two levels, get in steps", map[string]string{"app.py": "import jobs\n" + nested + app + parts + `    desk = DESKS.get(parts[1], {})
    if not desk:
        return missing(environ, start_response)
    job = desk.get(parts[2])
    return job(environ, start_response)
`}, two, 0},
		{"two levels, local selecting function", map[string]string{"app.py": "import jobs\n" + nested + "\ndef pick(desk, name):\n    return DESKS[desk][name]\n" + app + parts + `    job = pick(parts[1], parts[2])
    return job(environ, start_response)
`}, two, 0},
		{"two levels, imported selecting function", map[string]string{"desks.py": "import jobs\n" + nested + "\ndef pick(desk, name):\n    return DESKS[desk][name]\n", "app.py": "from desks import pick\n" + app + parts +
			"    return pick(parts[1], parts[2])(environ, start_response)\n"}, two, 0},
		{"two levels of names, reflective selecting function", map[string]string{
			"desks.py": "from importlib import import_module\nDESKS = {\"jobs\": [\"files\", \"rows\"]}\ndef pick(desk, name):\n    return getattr(import_module(desk), name)\n",
			"app.py":   "from desks import DESKS, pick\n" + app + "    parts = environ[\"PATH_INFO\"].split(\"/\")\n    if parts[0] not in DESKS:\n        return missing(environ, start_response)\n    job = pick(parts[0], parts[1])\n    return job(environ, start_response)\n"},
			[]string{"GET /jobs/files command", "GET /jobs/rows sql"}, 0},
		{"two levels, a list", map[string]string{"app.py": imports + "DESKS = {\"tools\": [files, rows]}\n" + app + parts + "    return DESKS[parts[1]][int(parts[2])](environ, start_response)\n"},
			[]string{"GET /depot/tools/0 command", "GET /depot/tools/1 sql"}, 0},
		{"two levels, compared with paths made of the keys", map[string]string{"app.py": "import jobs\n" + nested + app + `    known = ["/{}/{}".format(desk, name) for desk in DESKS for name in DESKS[desk]]
    if environ["PATH_INFO"] not in known:
        return missing(environ, start_response)
    parts = environ["PATH_INFO"].split("/")
    return DESKS[parts[1]][parts[2]](environ, start_response)
`}, []string{"GET /other/quiet", "GET /tools/files command", "GET /tools/rows sql"}, 0},
		{"two levels of names, key taken from the table", map[string]string{
			"desks.py": "from importlib import import_module\nDESKS = {\"jobs\": [\"files\", \"rows\"]}\ndef pick(desk, name):\n    return getattr(import_module(desk), name)\n",
			"app.py": "from desks import DESKS, pick\n" + wsgiMissing + `
def choose(environ):
    parts = [p for p in environ["PATH_INFO"].split("/") if p != ""]
    if parts[0] not in DESKS:
        return None
    desk = [d for d in DESKS.keys() if d == parts[0]][0]
    return guarded(desk, parts[1])

def guarded(desk, name):
    try:
        return pick(desk, name)
    except AttributeError:
        return None

def application(environ, start_response):
    job = choose(environ)
    if job:
        return job(environ, start_response)
    return missing(environ, start_response)
`}, []string{"GET /jobs/files command", "GET /jobs/rows sql"}, 0},
		{"two levels of functions, reflective selecting function", map[string]string{"app.py": "import jobs\n" + nested + "\ndef pick(desk, name):\n    return getattr(jobs, name)\n" + app + parts + `    if parts[2] not in DESKS[parts[1]]:
        return missing(environ, start_response)
    job = pick(parts[1], parts[2])
    return job(environ, start_response)
`}, two, 0},
		{"two tables keep their functions apart", map[string]string{"app.py": imports + "PAGES = {\"/a\": files}\nEXTRA = {\"/a\": rows, \"/b\": quiet}\n" + app + `    page = PAGES.get(environ["PATH_INFO"]) or EXTRA.get(environ["PATH_INFO"])
    return page(environ, start_response)
`}, []string{"GET /a command", "GET /a sql", "GET /b"}, 0},
		{"a key that is not known", map[string]string{"app.py": imports + "import names\nPAGES = {\"/files\": files, names.extra(): rows}\n" + app + "    return PAGES[environ[\"PATH_INFO\"]](environ, start_response)\n"},
			[]string{"GET /files command"}, 1},
		{"a value that is not known", map[string]string{"app.py": imports + "import other\nPAGES = {\"/files\": files, \"/other\": other.page}\n" + app + "    return PAGES[environ[\"PATH_INFO\"]](environ, start_response)\n"},
			[]string{"GET /files command"}, 1},
		{"an item added later", map[string]string{"app.py": imports + "PAGES = {\"/files\": files}\nPAGES[\"/rows\"] = rows\n" + app + "    return PAGES[environ[\"PATH_INFO\"]](environ, start_response)\n"},
			[]string{"GET /files command"}, 1},
		{"handlers that are no plain function", map[string]string{"app.py": imports + "import other\n@other.login\ndef wrapped(environ, start_response):\n    return []\nclass Page:\n    pass\nPAGES = {\"/files\": files, \"/a\": wrapped, \"/b\": Page, \"/c\": lambda e, s: []}\n" + app + "    return PAGES[environ[\"PATH_INFO\"]](environ, start_response)\n"},
			[]string{"GET /files command"}, 1},
		{"fixed second key", map[string]string{"app.py": imports + "PAGES = {\"/files\": {\"run\": files}}\n" + app + "    return PAGES[environ[\"PATH_INFO\"]][\"run\"](environ, start_response)\n"},
			[]string{}, 1},
		{"local table", map[string]string{"app.py": imports + app + "    pages = {\"/files\": files}\n    return pages[environ[\"PATH_INFO\"]](environ, start_response)\n"},
			[]string{}, 1},
		{"application class and inner function", map[string]string{"app.py": imports + table + "class App:\n    def __call__(self, environ, start_response):\n        return PAGES[environ[\"PATH_INFO\"]](environ, start_response)\ndef build():\n    def application(environ, start_response):\n        return PAGES[environ[\"PATH_INFO\"]](environ, start_response)\n    return application\n"},
			[]string{}, 0},
		{"tuple keys have no path", map[string]string{"app.py": imports + "PAGES = {(\"GET\", \"/files\"): files, (\"GET\", \"/rows\"): rows}\n" + app + "    return PAGES[(environ[\"REQUEST_METHOD\"], environ[\"PATH_INFO\"])](environ, start_response)\n"},
			[]string{}, 1},
		{"a wrapped function is not followed", map[string]string{"app.py": imports + "import other\n" + table + app + "    page = other.wrap(PAGES[environ[\"PATH_INFO\"]])\n    return page(environ, start_response)\n"},
			[]string{"GET /files not followed", "GET /quiet not followed", "GET /rows not followed"}, 0},
		{"a read by the query string selects nothing", map[string]string{"app.py": imports + table + app + `    if environ["PATH_INFO"] in PAGES:
        page = PAGES[environ["QUERY_STRING"]]
        return page(environ, start_response)
    return missing(environ, start_response)
`}, []string{"GET /files not followed", "GET /quiet not followed", "GET /rows not followed"}, 1},
		{"a table of titles beside the path table", map[string]string{"app.py": imports + table + "TITLES = {\"/files\": \"Files\"}\n" + app + `    title = TITLES.get(environ["PATH_INFO"])
    return PAGES[environ["PATH_INFO"]](environ, start_response)
`}, one, 0},
		{"a table that is filled in a loop", map[string]string{"app.py": "import plugins\nPAGES = {}\nfor plugin in plugins.load():\n    PAGES[plugin.path] = plugin.run\n" + app + "    return PAGES[environ[\"PATH_INFO\"]](environ, start_response)\n"},
			[]string{}, 1},
		{"conditions only", map[string]string{"app.py": imports + app + "    if environ[\"PATH_INFO\"] == \"/files\":\n        return files(environ, start_response)\n    return missing(environ, start_response)\n"},
			[]string{}, 1},
		{"query value", map[string]string{"app.py": imports + table + "def application(environ, start_response):\n    start_response(\"200 OK\", [])\n    return PAGES[environ[\"QUERY_STRING\"]](environ, start_response)\n"}, []string{}, 1},
		{"header", map[string]string{"app.py": imports + table + "def application(environ, start_response):\n    start_response(\"200 OK\", [])\n    return PAGES[environ.get(\"HTTP_X_PAGE\")](environ, start_response)\n"}, []string{}, 1},
		{"constant", map[string]string{"app.py": imports + table + "def application(environ, start_response):\n    start_response(environ[\"PATH_INFO\"], [])\n    return PAGES[\"/files\"](environ, start_response)\n"}, []string{}, 1},
		{"no callback", map[string]string{"app.py": table + "def apply(values, found):\n    found(values[\"name\"])\n"}, []string{}, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"jobs.py": wsgiJobs}
			for name, text := range tt.files {
				files[name] = text
			}
			r := wsgiReport(t, files)
			if got := wsgiSummary(r); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("entries:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
			if got := wsgiGaps(r, "python_wsgi_paths_unresolved"); got != tt.gaps {
				t.Errorf("path gaps=%d want %d: %+v", got, tt.gaps, r.Gaps)
			}
		})
	}
}

func TestWSGITableNameDoesNotMatter(t *testing.T) {
	var first []string
	for _, name := range []string{"TRIGGER_MAP", "DESKS", "by_path"} {
		r := wsgiReport(t, map[string]string{"jobs.py": wsgiJobs,
			"desks.py": "import jobs\n" + name + " = {\"tools\": {\"files\": jobs.files, \"rows\": jobs.rows}}\ndef pick(desk, name):\n    return " + name + "[desk][name]\n",
			"app.py":   "from desks import " + name + ", pick\ndef application(environ, start_response):\n    parts = environ[\"PATH_INFO\"].split(\"/\")\n    if parts[0] not in " + name + ":\n        start_response(\"404 NOT FOUND\", [])\n        return []\n    return pick(parts[0], parts[1])(environ, start_response)\n"})
		got := wsgiSummary(r)
		if len(got) != 2 || len(r.Gaps) != 0 {
			t.Fatalf("%s: %v %+v", name, got, r.Gaps)
		}
		if first == nil {
			first = got
		} else if !reflect.DeepEqual(got, first) {
			t.Errorf("%s: %v want %v", name, got, first)
		}
	}
}

// The function that selects is the recorded selector, not one that only passes
// both parts of the path on to it.
func TestWSGISelectorIsTheInnerFunction(t *testing.T) {
	r := wsgiReport(t, map[string]string{"jobs.py": wsgiJobs,
		"desks.py": "from importlib import import_module\nDESKS = {\"jobs\": [\"files\"]}\ndef pick(desk, name):\n    return getattr(import_module(desk), name)\n",
		"app.py":   "from desks import DESKS, pick\ndef guarded(desk, name):\n    try:\n        return pick(desk, name)\n    except AttributeError:\n        return None\ndef application(environ, start_response):\n    parts = environ[\"PATH_INFO\"].split(\"/\")\n    if parts[0] not in DESKS:\n        start_response(\"404 NOT FOUND\", [])\n        return []\n    return guarded(parts[0], parts[1])(environ, start_response)\n"})
	found := false
	for _, u := range r.Uses {
		for _, e := range u.Context {
			if e.Kind == "registry_selector" {
				found = true
				if !strings.HasPrefix(e.Text, "def pick(") {
					t.Errorf("selector: %s", e.Text)
				}
			}
		}
	}
	if !found {
		t.Error("no selector in the context of a record")
	}
}

// The position of a call in one module must not be read from the source of
// another one, whichever of the two is longer.
func TestWSGIModulesOfDifferentLength(t *testing.T) {
	long := "# " + strings.Repeat("padding ", 300) + "\n"
	for _, tt := range []struct{ name, app, desks string }{{"long callback module", long, ""}, {"long selecting module", "", long}} {
		t.Run(tt.name, func(t *testing.T) {
			r := wsgiReport(t, map[string]string{"jobs.py": wsgiJobs,
				"desks.py": tt.desks + "from importlib import import_module\nDESKS = {\"jobs\": [\"files\", \"rows\"]}\ndef pick(desk, name):\n    return getattr(import_module(desk), name)\n",
				"app.py":   tt.app + "from desks import DESKS, pick\ndef application(environ, start_response):\n    parts = environ[\"PATH_INFO\"].split(\"/\")\n    if parts[0] not in DESKS:\n        start_response(\"404 NOT FOUND\", [])\n        return []\n    job = pick(parts[0], parts[1])\n    return job(environ, start_response)\n"})
			if got := wsgiSummary(r); len(got) != 2 || wsgiGaps(r, "python_analysis_failed") != 0 {
				t.Errorf("%v %+v", got, r.Gaps)
			}
		})
	}
}

// failAt panics at the statements that start with this text.
func failAt(t *testing.T, text string, cause func()) {
	t.Helper()
	pythonStatementHook = func(m *pythonModule, n *sitter.Node) {
		if strings.HasPrefix(pyText(m, n), text) {
			cause()
		}
	}
	t.Cleanup(func() { pythonStatementHook = nil })
}

func TestPythonFailureKeepsTheRest(t *testing.T) {
	outOfRange := func() { _ = []int{}[len(wsgiJobs)] }
	app := `from flask import Flask, request
import os
app = Flask(__name__)
@app.get("/one")
def one():
    os.system("one " + request.args.get("q"))
    broken = 1
    os.system("later " + request.args.get("q"))
@app.get("/two")
def two():
    os.system("two " + request.args.get("q"))
`
	commands := func(r *analysis.AnalysisReport) string {
		var out []string
		for _, e := range r.Entries {
			for _, u := range r.Uses {
				if u.EntryID == e.ID && u.Kind == "command_execution_candidate" {
					out = append(out, e.Name+" "+strings.Split(u.Sink.Text, `"`)[1])
				}
			}
		}
		sort.Strings(out)
		return strings.Join(out, ", ")
	}
	t.Run("entry", func(t *testing.T) {
		failAt(t, "broken = 1", outOfRange)
		r := wsgiReport(t, map[string]string{"app.py": app})
		if got := commands(r); got != "GET /one one , GET /two two " {
			t.Errorf("records: %s", got)
		}
		for _, e := range r.Entries {
			if gapKind(e.Gaps, "python_analysis_failed") != (e.Name == "GET /one") {
				t.Errorf("%s: %+v", e.Name, e.Gaps)
			}
		}
		// app.py is also interpreted as a module, but not the body of one().
		if len(r.Gaps) != 1 || r.Gaps[0].At.StartLine != 4 || !strings.Contains(r.Gaps[0].Detail, "index out of range") {
			t.Errorf("report gaps: %+v", r.Gaps)
		}
	})
	t.Run("module", func(t *testing.T) {
		failAt(t, "broken = 2", func() { panic("broken = 2 in the source") })
		r := wsgiReport(t, map[string]string{"app.py": app, "other.py": "broken = 2\n"})
		if got := commands(r); got != "GET /one later , GET /one one , GET /two two " {
			t.Errorf("records: %s", got)
		}
		if len(r.Gaps) != 1 || r.Gaps[0].Kind != "python_analysis_failed" || r.Gaps[0].At.File != "other.py" || strings.Contains(r.Gaps[0].Detail, "source") {
			t.Errorf("report gaps: %+v", r.Gaps)
		}
	})
}
