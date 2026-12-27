package langpy

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The programs of TestPythonConfigRootNames are the product of three tables. FILE is the name of
// the application of the file, LOOKUP the statements and SINK the last statement of the reader.
// RECV in them is the receiver of the row. A name app that is written out is another binding.
var (
	rootReceivers = []struct {
		name, recv, body string
		app              bool // the receiver is certainly the application of the file
	}{
		{"file", "FILE", "@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true},
		{"class", "FILE", "from flask.views import MethodView\nclass PATH(MethodView):\n    def get(self):\n        LOOKUP\n        SINK\nFILE.add_url_rule('/PATH', view_func=PATH.as_view('PATH'))\n", true},
		{"file alias", "other", "other = FILE\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true},
		{"file alias chain", "last", "other = FILE\nlast = (other)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true},
		{"file alias replaced", "other", "other = FILE\nother = load('x')\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", false},
		{"hidden file alias", "other", "other = FILE\n@FILE.get('/PATH')\ndef PATH():\n    other = load(request.args['t'])\n    LOOKUP\n    SINK\n", false},
		{"grouped constructor", "other", "other = (Flask(__name__))\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true},
		{"unrelated file comprehension", "FILE", "[app for app in ()]\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true},
		{"unrelated comprehension", "FILE", "@FILE.get('/PATH')\ndef PATH():\n    seen = [app for app in ()]\n    LOOKUP\n    SINK\n", true},
		{"unrelated functions", "FILE", "def one(app):\n    return app\ndef two():\n    global FILE\n    return FILE\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true},
		{"file walrus", "FILE", "[(FILE := v) for v in ()]\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", false},
		{"parameter", "app", "def send(app):\n    LOOKUP\n    SINK\n@FILE.get('/PATH')\ndef PATH():\n    return send(load(request.args['t']))\n", false},
		{"alias of a parameter", "other", "def send(app):\n    other = app\n    LOOKUP\n    SINK\n@FILE.get('/PATH')\ndef PATH():\n    return send(load(request.args['t']))\n", false},
		{"parameter of a lambda", "app", "@FILE.get('/PATH')\ndef PATH():\n    pick = lambda app: app.config['DIR']\n    root = pick(load(request.args['t']))\n    return send_from_directory(root, request.args['n'])\n", false},
		{"local", "app", "@FILE.get('/PATH')\ndef PATH():\n    app = load(request.args['t'])\n    LOOKUP\n    SINK\n", false},
		{"local import", "app", "@FILE.get('/PATH')\ndef PATH():\n    from tenants import other as app\n    LOOKUP\n    SINK\n", false},
		{"local alias", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    LOOKUP\n    SINK\n", true},
		{"local alias chain", "last", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    last = (other)\n    LOOKUP\n    SINK\n", true},
		{"rebound before", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    other = load(request.args['t'])\n    LOOKUP\n    SINK\n", false},
		{"rebound in a branch", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    if request.args.get('t'):\n        other = load(request.args['t'])\n    LOOKUP\n    SINK\n", false},
		{"rebound in a case", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    match request.args.get('t'):\n        case 'a':\n            other = load(request.args['t'])\n        case _:\n            other = FILE\n    LOOKUP\n    SINK\n", false},
		{"rebound after", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    LOOKUP\n    p = send_from_directory(EXPR, request.args['n'])\n    other = load(request.args['t'])\n    return p\n", true},
		{"rebound in a loop", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    for i in range(2):\n        LOOKUP\n        p = send_from_directory(EXPR, request.args['n'])\n        other = load(request.args['t'])\n    return p\n", false},
		{"rebound by a function inside", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    def change():\n        nonlocal other\n        other = load(request.args['t'])\n    change()\n    LOOKUP\n    SINK\n", false},
		{"loop", "app", "@FILE.get('/PATH')\ndef PATH():\n    for app in load(request.args['t']):\n        LOOKUP\n        SINK\n", false},
		{"loop over an unread value", "app", "@FILE.get('/PATH')\ndef PATH():\n    for app in tenants():\n        LOOKUP\n        SINK\n", false},
		{"comprehension", "app", "@FILE.get('/PATH')\ndef PATH():\n    return [send_from_directory(app.config['DIR'], request.args['n']) for app in tenants()]\n", false},
		{"walrus", "app", "@FILE.get('/PATH')\ndef PATH():\n    (app := load(request.args['t']))\n    LOOKUP\n    SINK\n", false},
		{"with", "app", "@FILE.get('/PATH')\ndef PATH():\n    with load(request.args['t']) as app:\n        LOOKUP\n        SINK\n", false},
		{"global read", "FILE", "@FILE.get('/PATH')\ndef PATH():\n    global FILE\n    LOOKUP\n    SINK\n", true},
		{"global write", "FILE", "@FILE.get('/PATH')\ndef PATH():\n    global FILE\n    FILE = load(request.args['t'])\n    LOOKUP\n    SINK\n", false},
		{"global write elsewhere", "FILE", "def change(t):\n    global FILE\n    FILE = load(t)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", false},
		{"parameter around", "app", "def register(app):\n    @FILE.get('/PATH')\n    def PATH():\n        LOOKUP\n        SINK\n", false},
		{"local around", "app", "def register(t):\n    app = load(t)\n    @FILE.get('/PATH')\n    def PATH():\n        LOOKUP\n        SINK\n", false},
		{"current application", "current_app", "@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true},
		{"hidden constructor", "Flask('x')", "def send(Flask):\n    LOOKUP\n    SINK\n@FILE.get('/PATH')\ndef PATH():\n    return send(lambda x: load(request.args['t']))\n", false},
		{"loop over constructors", "Flask('x')", "@FILE.get('/PATH')\ndef PATH():\n    for Flask in tenants():\n        LOOKUP\n        SINK\n", false},
		{"rebound after a function inside", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    def inner():\n        LOOKUP\n        SINK\n    other = load(request.args['t'])\n    return inner()\n", false},
		{"first of two calls", "FILE", "def send(root):\n    return send_from_directory(root, request.args['n'])\ndef pick(root):\n    return send(root)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    if request.args.get('a'):\n        return pick(EXPR)\n    return pick(load(request.args['t']).name)\n", false},
		{"last of two calls", "FILE", "def send(root):\n    return send_from_directory(root, request.args['n'])\ndef pick(root):\n    return send(root)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    if request.args.get('a'):\n        return pick(load(request.args['t']).name)\n    return pick(EXPR)\n", false},
		{"alias around", "other", "def register():\n    other = FILE\n    @FILE.get('/PATH')\n    def PATH():\n        LOOKUP\n        SINK\n", true},
	}
	rootLookups = []struct {
		name, before, expr string
		fixed              bool // the files decide what is read from the application
	}{
		{"index", "", "RECV.config['DIR']", true},
		{"grouped", "", "((RECV).config)['DIR']", true},
		{"wrapped", "", "(RECV.config['DIR'])", true},
		{"get", "", "RECV.config.get('DIR')", false},
		{"local key", "key = 'DIR'", "RECV.config[key]", true},
		{"formatted key", "key = 'DIR'", "RECV.config[f'{key}']", true},
		{"key replaced before", "key = 'DIR'; key = request.args['t']", "RECV.config[key]", false},
		{"stored", "base = RECV.config['DIR']", "base", true},
		{"key replaced after", "key = 'DIR'; base = RECV.config[key]; key = request.args['t']", "base", true},
		{"key certified after", "key = request.args['t']; base = RECV.config[key]; key = 'DIR'", "base", false},
		{"request key", "", "RECV.config[request.args['t']]", false},
		{"grouped request key", "", "(RECV.config)[request.args.get('t')]", false},
		{"formatted request key", "", "RECV.config[f\"DIR_{request.args['t']}\"]", false},
		{"pair of keys", "", "(RECV.config)['DIR', request.args.get('t')]", false},
		{"grouped pair of keys", "", "RECV.config[('DIR', request.args.get('t'))]", false},
		{"walrus key", "key = 'DIR'; (key := request.args['t'])", "RECV.config[key]", false},
		{"folder", "", "RECV.root_path", true},
		{"joined folder", "", "os.path.join(RECV.static_folder, 'x')", true},
		{"key of an unread object", "", "RECV.config[g.name]", false},
		{"unread object", "g.name = request.args['t']", "g.name", false},
		{"stored request key", "base = RECV.config[request.args['t']]", "base", false},
	}
	rootSinks = []struct{ name, text string }{
		{"send", "return send_from_directory(EXPR, request.args['n'])"},
		{"send by name", "return send_from_directory(directory=EXPR, path=request.args['n'])"},
		{"prefix", "p = os.path.join(EXPR, request.args['n'])\nif not p.startswith(EXPR):\n    abort(403)\nreturn open(p).read()"},
	}
)

const rootHead = "import os\nfrom flask import Flask, abort, current_app, g, request, send_from_directory\nfrom tenants import load, tenants\nFILE = Flask(__name__)\n"

var (
	rootOther = regexp.MustCompile(`\bzzz\b`)
	rootHash  = regexp.MustCompile(`[0-9a-f]{64}`)
)

// rootProgram fills one row of each table in, with the indentation of the place.
func rootProgram(file, body, recv, before, expr, sink string) string {
	var out []string
	for _, line := range strings.Split(body, "\n") {
		text := strings.TrimLeft(line, " ")
		indent := line[:len(line)-len(text)]
		switch text {
		case "LOOKUP":
			for _, s := range strings.Split(before, "; ") {
				if s != "" {
					out = append(out, indent+s)
				}
			}
			continue
		case "SINK":
			for _, s := range strings.Split(sink, "\n") {
				out = append(out, indent+s)
			}
			continue
		}
		out = append(out, line)
	}
	program := rootHead + strings.Join(out, "\n")
	for _, name := range [][2]string{{"EXPR", expr}, {"RECV", recv}, {"FILE", file}} {
		program = strings.ReplaceAll(program, name[0], name[1])
	}
	return program
}

// rootReport analyzes all programs as the files of one project and gives the entries, records and
// gaps of each file as text, with the name of the application and the hashes left out.
func rootReport(t *testing.T, files map[string]string) (*analysis.AnalysisReport, map[string]string) {
	t.Helper()
	files["tenants.py"] = "class Tenant:\n    def __init__(self, name):\n        self.config = {'DIR': name}\ndef load(name):\n    return Tenant(name)\ndef tenants():\n    return []\n"
	r := pythonReport(t, files)
	out := map[string]string{}
	add := func(file string, record any) {
		text, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		out[file] += rootHash.ReplaceAllString(rootOther.ReplaceAllString(string(text), "app"), "") + "\n"
	}
	for _, e := range r.Entries {
		add(e.HTTPRoute().Registration.File, e)
	}
	for _, u := range r.Uses {
		add(u.Sink.Span.File, u)
	}
	for _, g := range r.Gaps {
		add(g.At.File, g)
	}
	return r, out
}

// TestPythonConfigRootNames holds that the name of the file's application decides nothing: with
// another name every entry, record, protection and gap is the same. The framework's root counts
// exactly where the receiver is that application and the files decide what is read from it, so never
// where a request chooses the directory, and each record keeps the source of the path.
func TestPythonConfigRootNames(t *testing.T) {
	for _, recv := range rootReceivers {
		t.Run(recv.name, func(t *testing.T) {
			t.Parallel()
			app, other := map[string]string{}, map[string]string{}
			want, title := map[string]string{}, map[string]string{}
			for j, lookup := range rootLookups {
				for k, sink := range rootSinks {
					path := fmt.Sprintf("p%d_%d", j, k)
					file, body := path+".py", strings.ReplaceAll(recv.body, "PATH", path)
					app[file] = rootProgram("app", body, recv.recv, lookup.before, lookup.expr, sink.text)
					other[file] = rootProgram("zzz", body, recv.recv, lookup.before, lookup.expr, sink.text)
					title[file] = lookup.name + "/" + sink.name
					want[file] = "raw"
					if recv.app && lookup.fixed && (sink.name != "prefix" || strings.Contains(body, "send_from_directory(EXPR")) {
						want[file] = "guarded"
					}
				}
			}
			r, appRecords := rootReport(t, app)
			_, otherRecords := rootReport(t, other)
			seen := map[string]bool{}
			for _, u := range r.Uses {
				file := u.Sink.Span.File
				if u.Kind != "path_traversal_candidate" || want[file] == "" {
					continue
				}
				seen[file] = true
				if !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return strings.Contains(d.Source.Text, "request.args") }) {
					t.Errorf("%s: the record lost its request source", title[file])
				}
				root := slices.Contains(guardKinds(u), analysis.PathGuardFrameworkRoot)
				if root != (want[file] == "guarded") {
					t.Errorf("%s: framework root %t, want a path that is %s", title[file], root, want[file])
				}
				if u.Path.Operation == "flask.send_from_directory" && !root && len(u.Gaps) == 0 && !strings.Contains(recv.body, "load(request") {
					t.Errorf("%s: no gap shows that the directory was not read", title[file])
				}
			}
			for file := range want {
				if !seen[file] {
					t.Errorf("%s: no path record", title[file])
				}
				if appRecords[file] != otherRecords[file] {
					t.Errorf("%s: another name of the application changes the records", title[file])
				}
			}
		})
	}
}
