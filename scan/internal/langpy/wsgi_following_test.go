package langpy

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const (
	wsgiImports = "from jobs import files, rows, quiet\n"
	wsgiPages   = `PAGES = {"/files": files, "/quiet": quiet}` + "\n"
	wsgiNames   = `PAGES = {"files": files, "quiet": quiet}` + "\n"
	wsgiApp     = "def application(environ, start_response):\n"
	wsgiParts   = `    parts = environ["PATH_INFO"].strip("/").split("/")` + "\n"
	wsgiPath    = `    path = environ["PATH_INFO"]` + "\n"
	wsgiGive    = "(environ, start_response)\n"
	wsgiRefuse  = "        start_response(\"404 NOT FOUND\", [])\n        return []\n"
)

type wsgiCase struct {
	name, app string
	want      []string
	// gaps counts the report gaps about paths. One at a function of jobs.py counts
	// only when the application uses that function.
	gaps int
}

func wsgiCases(t *testing.T, cases []wsgiCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r := wsgiReport(t, map[string]string{"jobs.py": wsgiJobs, "app.py": tt.app})
			if got := wsgiSummary(r); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("entries:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
			var gaps []string
			for _, g := range r.Gaps {
				used := g.At.File == "app.py"
				if !used {
					handler, _, _ := strings.Cut(strings.TrimPrefix(wsgiJobs[g.At.StartByte:], "def "), "(")
					used = strings.Count(tt.app, handler) > 1
				}
				if g.Kind == "python_wsgi_paths_unresolved" && used {
					gaps = append(gaps, fmt.Sprintf("%s:%d %s", g.At.File, g.At.StartLine, g.Detail))
				}
			}
			if len(gaps) != tt.gaps {
				t.Errorf("path gaps=%d want %d: %v", len(gaps), tt.gaps, gaps)
			}
		})
	}
}

var wsgiBoth = []string{"GET /files command", "GET /quiet"}

// An item that a table holds twice is one entry; a path that two tables or two
// keys hold gives entries with different IDs.
func TestWSGIEqualItems(t *testing.T) {
	const pick = "from importlib import import_module\ndef pick(desk, name):\n    return getattr(import_module(desk), name)\n"
	const app = wsgiApp + wsgiParts + "    if parts[0] not in DESKS:\n" + wsgiRefuse + "    return pick(parts[0], parts[1])" + wsgiGive
	wsgiCases(t, []wsgiCase{
		{"the same name twice", pick + `DESKS = {"jobs": ["files", "files", "quiet"]}` + "\n" + app, []string{"GET /jobs/files command", "GET /jobs/quiet"}, 0},
		{"three tables", wsgiImports + "A = {\"/a\": files}\nB = {\"/a\": rows}\nC = {\"/a\": files}\n" + wsgiApp + wsgiPath + "    page = A.get(path) or B.get(path) or C.get(path)\n    return page" + wsgiGive,
			[]string{"GET /a command", "GET /a command", "GET /a sql"}, 0},
	})
}

func TestWSGIPathStart(t *testing.T) {
	const two = wsgiImports + "API = {\"files\": files}\nWEB = {\"quiet\": quiet}\n" + wsgiApp
	api := []string{"GET /api/files command", "GET /api/quiet"}
	wsgiCases(t, []wsgiCase{
		{"a start for each branch", two + wsgiParts + "    if parts[0] == \"api\":\n        return API[parts[1]]" + wsgiGive + "    if parts[0] == \"web\":\n        return WEB[parts[1]]" + wsgiGive + "    start_response(\"404 NOT FOUND\", [])\n    return []\n",
			[]string{"GET /api/files command", "GET /web/quiet"}, 0},
		{"another branch tells nothing", wsgiImports + wsgiNames + wsgiApp + wsgiParts + "    if parts[0] == \"static\":\n" + wsgiRefuse + "    return PAGES[parts[0]]" + wsgiGive, wsgiBoth, 1},
		{"else", two + wsgiParts + "    if parts[0] == \"api\":\n        page = API[parts[1]]\n    else:\n        page = WEB[parts[0]]\n    return page" + wsgiGive, []string{"GET /api/files command", "GET /quiet"}, 0},
		{"the code after a refused start", wsgiImports + wsgiNames + wsgiApp + wsgiParts + "    if not parts or parts[0] != \"api\":\n" + wsgiRefuse + "    return PAGES[parts[1]]" + wsgiGive, api, 0},
		{"not startswith, with a module constant", wsgiImports + wsgiNames + "ROOT = \"/api/\"\n" + wsgiApp + wsgiPath + "    if not path.startswith(ROOT):\n" + wsgiRefuse + "    return PAGES[path[len(ROOT):]]" + wsgiGive, api, 0},
		{"a key that equals the start", wsgiImports + `PAGES = {"api": files}` + "\n" + wsgiApp + wsgiPath + "    if path.startswith(\"/api/\"):\n        return PAGES[path[5:]]" + wsgiGive + "    start_response(\"404 NOT FOUND\", [])\n    return []\n", []string{"GET /api/api command"}, 0},
		{"keys with a slash after a cut start", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    if path.startswith(\"/api\"):\n        return PAGES[path[4:]]" + wsgiGive + "    return []\n", api, 0},
		{"the uncut path", wsgiImports + `PAGES = {"/api/files": files, "/api/quiet": quiet}` + "\n" + wsgiApp + wsgiPath + "    if path.startswith(\"/api/\"):\n        return PAGES[path]" + wsgiGive + "    return []\n", api, 0},
		{"a test and a read in one condition", two + wsgiPath + "    if path.startswith(\"/api/\") and path[5:] in API:\n        return API[path[5:]]" + wsgiGive + "    return WEB[path[1:]]" + wsgiGive, []string{"GET /api/files command", "GET /quiet"}, 0},
		{"two names for the parts", wsgiImports + wsgiNames + wsgiApp + "    head, rest = environ[\"PATH_INFO\"].strip(\"/\").split(\"/\", 1)\n    if head == \"api\":\n        return PAGES[rest]" + wsgiGive + "    return []\n", api, 0},
		{"match", two + wsgiParts + "    match parts[0]:\n        case \"api\":\n            return API[parts[1]]" + wsgiGive + "    return WEB[parts[0]]" + wsgiGive, []string{"GET /api/files command", "GET /quiet"}, 0},
		{"one table under two starts", wsgiImports + wsgiNames + wsgiApp + wsgiPath + "    if path.startswith(\"/api/\"):\n        return PAGES[path[5:]]" + wsgiGive + "    if path.startswith(\"/web/\"):\n        return PAGES[path[5:]]" + wsgiGive + "    return []\n", api, 1},
		{"a function called under two starts", wsgiImports + "API = {\"files\": files}\nWEB = {\"quiet\": quiet}\ndef find(table, name):\n    return table[name]\n" + wsgiApp + wsgiParts + "    if parts[0] == \"api\":\n        return find(API, parts[1])" + wsgiGive + "    if parts[0] == \"web\":\n        return find(WEB, parts[1])" + wsgiGive + "    return []\n",
			[]string{"GET /api/files command", "GET /web/quiet"}, 0},
	})
}

// A function that can replace the selected one is followed too. One that cannot be
// followed leaves a gap on the entry.
func TestWSGIOtherFunction(t *testing.T) {
	const run = "import os\nimport other\ndef run(environ, start_response):\n    os.system(\"run \" + environ[\"QUERY_STRING\"])\n    start_response(\"200 OK\", [])\n    return []\n" + wsgiImports + `PAGES = {"/quiet": quiet}` + "\n" + wsgiApp + wsgiPath
	const call = "    return page" + wsgiGive
	replaced := func(r *analysis.AnalysisReport) int {
		n := 0
		for _, g := range r.Entries[0].Gaps {
			if g.Kind == "python_dispatch_unresolved" && strings.HasPrefix(g.Detail, "Another function can replace") {
				n++
			}
		}
		return n
	}
	for _, tt := range []struct {
		name, body, want string
		gaps             int
	}{
		{"a branch", "    page = PAGES[path]\n    if environ[\"REQUEST_METHOD\"] == \"POST\":\n        page = run\n" + call, "GET /quiet command", 0},
		{"the default of get", "    page = PAGES.get(path, run)\n" + call, "GET /quiet command", 0},
		{"or", "    page = PAGES.get(path) or run\n" + call, "GET /quiet command", 0},
		{"or, called in place", "    return (PAGES.get(path) or run)" + wsgiGive, "GET /quiet command", 0},
		{"a conditional value", "    page = run if path == \"/\" else PAGES[path]\n" + call, "GET /quiet command", 0},
		{"no other function", "    page = PAGES.get(path, None)\n    if page is None:\n" + wsgiRefuse + call, "GET /quiet", 0},
		{"a function that is not known", "    page = PAGES.get(path) or other.page\n" + call, "GET /quiet", 1},
		{"a lambda", "    page = PAGES.get(path, lambda e, s: [])\n" + call, "GET /quiet", 1},
		{"a named expression", "    if (page := PAGES.get(path, run)):\n        return page" + wsgiGive + "    return []\n", "GET /quiet command", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := wsgiReport(t, map[string]string{"jobs.py": wsgiJobs, "app.py": run + tt.body})
			if got := wsgiSummary(r); len(got) != 1 || got[0] != tt.want {
				t.Fatalf("entries: %v want %s", got, tt.want)
			}
			if got := replaced(r); got != tt.gaps {
				t.Errorf("gaps=%d want %d: %+v", got, tt.gaps, r.Entries[0].Gaps)
			}
		})
	}
	t.Run("a selecting function", func(t *testing.T) {
		r := wsgiReport(t, map[string]string{"jobs.py": wsgiJobs, "app.py": "import os\nfrom importlib import import_module\nDESKS = {\"jobs\": [\"quiet\"]}\ndef pick(desk, name):\n    return getattr(import_module(desk), name)\n" +
			"def run(environ, start_response):\n    os.system(\"run \" + environ[\"QUERY_STRING\"])\n    return []\n" + wsgiApp + wsgiParts + "    page = run\n    if parts[0] in DESKS:\n        page = pick(parts[0], parts[1])\n" + call})
		if got := wsgiSummary(r); len(got) != 1 || got[0] != "GET /jobs/quiet command" {
			t.Errorf("entries: %v", got)
		}
	})
}

func TestWSGICallableForms(t *testing.T) {
	const read = "    return PAGES[environ[\"PATH_INFO\"]]" + wsgiGive
	const run = "import os\ndef run(q):\n    os.system(\"run \" + q)\n    return []\n"
	query := []string{"GET /run command"}
	wsgiCases(t, []wsgiCase{
		{"annotations", "from typing import Callable\n" + wsgiImports + wsgiPages + "def application(environ: dict, start_response: Callable) -> list:\n" + read, wsgiBoth, 0},
		{"keyword arguments", wsgiImports + wsgiPages + wsgiApp + "    return PAGES[environ[\"PATH_INFO\"]](environ=environ, start_response=start_response)\n", wsgiBoth, 0},
		{"a third parameter with a default", wsgiImports + wsgiPages + "def application(environ, start_response, config={}, *, debug=False):\n" + read, wsgiBoth, 0},
		{"a third parameter without a default", wsgiImports + wsgiPages + "def application(environ, start_response, config):\n" + read, []string{}, 1},
		{"the callback after other arguments", "import os\ndef run(q, reply):\n    os.system(\"run \" + q)\n    return []\nPAGES = {\"/run\": run}\n" + wsgiApp + "    return PAGES[environ[\"PATH_INFO\"]](environ[\"QUERY_STRING\"], start_response)\n", query, 0},
		{"another name for the callback", run + "PAGES = {\"/run\": run}\n" + wsgiApp + "    reply = start_response\n    reply(\"200 OK\", [])\n    return PAGES[environ[\"PATH_INFO\"]](environ[\"QUERY_STRING\"])\n", query, 0},
		{"an inner function that stands for the callback", run + "PAGES = {\"/run\": run}\n" + wsgiApp + "    def reply(status, headers):\n        return start_response(status, headers)\n    reply(\"200 OK\", [])\n    return PAGES[environ[\"PATH_INFO\"]](environ[\"QUERY_STRING\"])\n", query, 0},
		{"no table, status and headers in variables", run + wsgiApp + "    status, headers = \"200 OK\", [(\"Content-Type\", \"text/plain\")]\n    start_response(status, headers)\n    return run(environ[\"QUERY_STRING\"])\n", []string{}, 1},
		{"request and response objects of a library", "from lib import Request, Response\n" + wsgiApp + "    request = Request(environ)\n    return Response(request.args[\"q\"])" + wsgiGive, []string{}, 1},
		{"a response of a library under a name", "from lib import Request, answer\n" + wsgiApp + "    response = answer(Request(environ))\n    return response" + wsgiGive, []string{}, 1},
		{"an answer of a library", "from lib import Request, work\n" + wsgiApp + "    answer = work(Request(environ))\n    start_response(answer.status, answer.headers)\n    return [answer.body]\n", []string{}, 1},
		{"a library that takes the path off", "from lib import first\n" + wsgiImports + wsgiNames + wsgiApp + "    return PAGES[first(environ)]" + wsgiGive, []string{}, 1},
		{"code around an application of a library", "from lib import site\ndef timed(environ, start_response):\n    print(environ[\"REQUEST_METHOD\"])\n    return site" + wsgiGive, []string{}, 1},
		{"a function that writes values", "def audit(meta, write):\n    write(meta[\"REMOTE_ADDR\"])\n    write(\"host\", meta[\"HTTP_HOST\"])\n", []string{}, 0},
		{"a function of an event and a context", "def handler(event, context):\n    note(event, context)\n    return event[\"REQUEST_METHOD\"]\ndef note(event, context):\n    print(event, context)\n", []string{}, 0},
		{"a program that prints its answer", "import os\ndef main(env, out):\n    out(\"Content-Type: text/plain\")\n    os.system(env[\"QUERY_STRING\"])\nmain(os.environ, print)\n", []string{}, 0},
		{"two parameters in one value", "import os\nREALM = \"HTTP_REALM\"\ndef basic(name, word):\n    print(type(name))\n    return encode((name, word))\n", []string{}, 0},
		{"two parameters for a copy", "def copy(value, seen):\n    make = kinds.get(type(value))\n    return make(value, seen)\n", []string{}, 0},
	})
}

func TestWSGICommentsInTables(t *testing.T) {
	const app = wsgiApp + wsgiParts + "    return PAGES[parts[0]][int(parts[1])]" + wsgiGive
	wsgiCases(t, []wsgiCase{
		{"one level", wsgiImports + "PAGES = {\n    # pages\n    \"/files\": files,  # lists\n    \"/quiet\": quiet,\n}\n" + wsgiApp + "    return PAGES[environ[\"PATH_INFO\"]]" + wsgiGive, wsgiBoth, 0},
		{"an inner dictionary", wsgiImports + "PAGES = {\"a\": {\n    # pages\n    \"files\": files,\n    \"quiet\": quiet,  # nothing\n}}\n" + wsgiApp + wsgiParts + "    return PAGES[parts[0]][parts[1]]" + wsgiGive, []string{"GET /a/files command", "GET /a/quiet"}, 0},
		{"an inner list", wsgiImports + "PAGES = {\"a\": [\n    # pages\n    files,  # lists\n    quiet,\n]}\n" + app, []string{"GET /a/0 command", "GET /a/1"}, 0},
	})
}

// One application gives each path once and has one gap, also when other functions
// with the same two parameters belong to it.
func TestWSGIOneApplication(t *testing.T) {
	const read = "    return PAGES[environ[\"PATH_INFO\"]]" + wsgiGive
	wsgiCases(t, []wsgiCase{
		{"a function around it", wsgiImports + wsgiPages + wsgiApp + read + "def logged(environ, start_response):\n    print(environ[\"REMOTE_ADDR\"])\n    return application" + wsgiGive, wsgiBoth, 0},
		{"a handler that calls it again", wsgiImports + "def again(environ, start_response):\n    environ[\"PATH_INFO\"] = \"/files\"\n    return application" + wsgiGive + "PAGES = {\"/files\": files, \"/again\": again}\n" + wsgiApp + read, []string{"GET /again", "GET /files command"}, 0},
		{"handlers in a table that is not read", wsgiImports + "PAGES = [(\"/files\", files), (\"/rows\", rows)]\n" + wsgiApp + "    for path, page in PAGES:\n        if path == environ[\"PATH_INFO\"]:\n            return page" + wsgiGive + "    return []\n", []string{}, 1},
		{"handlers that a branch calls", wsgiImports + wsgiApp + wsgiPath + "    if path == \"/files\":\n        return files" + wsgiGive + "    return rows" + wsgiGive, []string{}, 1},
		{"handlers in a table that is filled later", wsgiImports + "PAGES = {}\nPAGES[\"/files\"] = files\nPAGES.update({\"/rows\": rows})\n" + wsgiApp + read, []string{}, 1},
	})
}

func TestWSGIPathsBesideATable(t *testing.T) {
	const deep = "def a(path, e, s):\n    return b(path, e, s)\ndef b(path, e, s):\n    return c(path, e, s)\ndef c(path, e, s):\n    return d(path, e, s)\ndef d(path, e, s):\n    return found(path, e, s)\ndef found(path, e, s):\n    return EXTRA[path](e, s)\n"
	const last = "    return PAGES[path]" + wsgiGive
	wsgiCases(t, []wsgiCase{
		{"a path in a condition", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    if path == \"/rows\":\n        return rows" + wsgiGive + last, []string{"GET /files command sql", "GET /quiet sql"}, 1},
		{"paths in a condition", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    if path in (\"/a\", \"/b\"):\n        return quiet" + wsgiGive + last, wsgiBoth, 1},
		{"a path with a method", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    if environ[\"REQUEST_METHOD\"] == \"POST\" and path == \"/a\":\n        return quiet" + wsgiGive + last, wsgiBoth, 1},
		{"a path that gets another value", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    if path == \"/\":\n        path = \"/quiet\"\n" + last, wsgiBoth, 0},
		{"a local table", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    extra = {\"/more\": quiet}\n    if path in extra:\n        return extra[path]" + wsgiGive + last, wsgiBoth, 1},
		{"the rest of the function for one path", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    if path != \"/more\":\n    " + last + "    return quiet" + wsgiGive, wsgiBoth, 1},
		{"a helper that names the first page", wsgiImports + wsgiPages + "def clean(path):\n    if path == \"/\":\n        return \"/quiet\"\n    return path\n" + wsgiApp + "    path = clean(environ[\"PATH_INFO\"])\n" + last, wsgiBoth, 0},
		{"pairs in a local list", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    for start, page in [(\"/more\", quiet)]:\n        if path.startswith(start):\n            return page" + wsgiGive + last, wsgiBoth, 1},
		{"a function by its name", "import views\n" + wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    if path not in PAGES:\n        return getattr(views, path[1:])" + wsgiGive + last, wsgiBoth, 1},
		{"a local value for the path", wsgiImports + wsgiPages + wsgiApp + wsgiPath + "    title = {\"/files\": \"Files\"}.get(path)\n" + last, wsgiBoth, 0},
		{"a table that is read too deep", wsgiImports + wsgiPages + "EXTRA = {\"/rows\": rows}\n" + deep + wsgiApp + wsgiPath + "    if path in PAGES:\n        return PAGES[path]" + wsgiGive + "    return a(path, environ, start_response)\n", wsgiBoth, 2},
		{"a deep call first, then a shorter way", wsgiImports + wsgiPages + "EXTRA = {\"/rows\": rows}\n" + deep + wsgiApp + wsgiPath + "    if environ[\"REQUEST_METHOD\"] == \"POST\":\n        return a(path, environ, start_response)\n    if path in PAGES:\n        return PAGES[path]" + wsgiGive + "    return b(path, environ, start_response)\n",
			[]string{"GET /files command", "GET /quiet", "GET /rows not followed"}, 1},
	})
}

// A table that changes after its definition can hold another function for a path,
// which its gap says, in the report and on the entry.
func TestWSGIChangedTable(t *testing.T) {
	for name, change := range map[string]string{"an item": `PAGES["/quiet"] = files`, "update": `PAGES.update({"/quiet": files})`} {
		t.Run(name, func(t *testing.T) {
			r := wsgiReport(t, map[string]string{"jobs.py": wsgiJobs, "app.py": wsgiImports + `PAGES = {"/quiet": quiet}` + "\n" + change + "\n" + wsgiApp + "    return PAGES[environ[\"PATH_INFO\"]]" + wsgiGive})
			if len(r.Entries) != 1 || wsgiGaps(r, "python_wsgi_paths_unresolved") != 1 || !gapKind(r.Entries[0].Gaps, "python_wsgi_paths_unresolved") {
				t.Fatalf("%+v %+v", r.Entries, r.Gaps)
			}
			for _, g := range r.Entries[0].Gaps {
				if g.Kind == "python_wsgi_paths_unresolved" && !strings.Contains(g.Detail, "a listed path can have another function") {
					t.Errorf("gap: %s", g.Detail)
				}
			}
		})
	}
}
