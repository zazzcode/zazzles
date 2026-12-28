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

// The programs of TestPythonConfigRootNames are the product of receivers and lookups, and for the
// receivers of rootWide also of the operations and of a second name for FILE. FILE is the name of
// the application of the file, LOOKUP the statements and SINK the last statement of the reader.
// RECV in them is the receiver of the row. A name app that is written out is another binding.
var (
	rootReceivers = []struct {
		name, recv, body string
		app              bool // the receiver is certainly an application that the files make
		open             bool // a request can choose its folders
	}{
		{"file", "FILE", "@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, false},
		{"class", "FILE", "from flask.views import MethodView\nclass PATH(MethodView):\n    def get(self):\n        LOOKUP\n        SINK\nFILE.add_url_rule('/PATH', view_func=PATH.as_view('PATH'))\n", true, false},
		{"file alias", "other", "other = FILE\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, false},
		{"file alias chain", "last", "other = FILE\nlast = (other)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, false},
		{"file alias replaced", "other", "other = FILE\nother = load('x')\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", false, false},
		{"hidden file alias", "other", "other = FILE\n@FILE.get('/PATH')\ndef PATH():\n    other = load(request.args['t'])\n    LOOKUP\n    SINK\n", false, false},
		{"grouped constructor", "other", "other = (Flask(__name__))\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, false},
		{"unrelated file comprehension", "FILE", "[app for app in ()]\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, false},
		{"unrelated comprehension", "FILE", "@FILE.get('/PATH')\ndef PATH():\n    seen = [app for app in ()]\n    LOOKUP\n    SINK\n", true, false},
		{"unrelated functions", "FILE", "def one(app):\n    return app\ndef two():\n    global FILE\n    return FILE\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, false},
		{"file walrus", "FILE", "[(FILE := v) for v in ()]\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", false, false},
		{"parameter", "app", "def send(app):\n    LOOKUP\n    SINK\n@FILE.get('/PATH')\ndef PATH():\n    return send(load(request.args['t']))\n", false, false},
		{"alias of a parameter", "other", "def send(app):\n    other = app\n    LOOKUP\n    SINK\n@FILE.get('/PATH')\ndef PATH():\n    return send(load(request.args['t']))\n", false, false},
		{"parameter of a lambda", "app", "@FILE.get('/PATH')\ndef PATH():\n    pick = lambda app: app.config['DIR']\n    root = pick(load(request.args['t']))\n    return send_from_directory(root, request.args['n'])\n", false, false},
		{"local", "app", "@FILE.get('/PATH')\ndef PATH():\n    app = load(request.args['t'])\n    LOOKUP\n    SINK\n", false, false},
		{"local import", "app", "@FILE.get('/PATH')\ndef PATH():\n    from tenants import other as app\n    LOOKUP\n    SINK\n", false, false},
		{"local alias", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    LOOKUP\n    SINK\n", true, false},
		{"local alias chain", "last", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    last = (other)\n    LOOKUP\n    SINK\n", true, false},
		{"rebound before", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    other = load(request.args['t'])\n    LOOKUP\n    SINK\n", false, false},
		{"rebound in a branch", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    if request.args.get('t'):\n        other = load(request.args['t'])\n    LOOKUP\n    SINK\n", false, false},
		{"rebound in a case", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    match request.args.get('t'):\n        case 'a':\n            other = load(request.args['t'])\n        case _:\n            other = FILE\n    LOOKUP\n    SINK\n", false, false},
		{"rebound after", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    LOOKUP\n    p = send_from_directory(EXPR, request.args['n'])\n    other = load(request.args['t'])\n    return p\n", true, false},
		{"rebound in a loop", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    for i in range(2):\n        LOOKUP\n        p = send_from_directory(EXPR, request.args['n'])\n        other = load(request.args['t'])\n    return p\n", false, false},
		{"rebound by a function inside", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    def change():\n        nonlocal other\n        other = load(request.args['t'])\n    change()\n    LOOKUP\n    SINK\n", false, false},
		{"loop", "app", "@FILE.get('/PATH')\ndef PATH():\n    for app in load(request.args['t']):\n        LOOKUP\n        SINK\n", false, false},
		{"loop over an unread value", "app", "@FILE.get('/PATH')\ndef PATH():\n    for app in tenants():\n        LOOKUP\n        SINK\n", false, false},
		{"comprehension", "app", "@FILE.get('/PATH')\ndef PATH():\n    return [send_from_directory(app.config['DIR'], request.args['n']) for app in tenants()]\n", false, false},
		{"walrus", "app", "@FILE.get('/PATH')\ndef PATH():\n    (app := load(request.args['t']))\n    LOOKUP\n    SINK\n", false, false},
		{"with", "app", "@FILE.get('/PATH')\ndef PATH():\n    with load(request.args['t']) as app:\n        LOOKUP\n        SINK\n", false, false},
		{"global read", "FILE", "@FILE.get('/PATH')\ndef PATH():\n    global FILE\n    LOOKUP\n    SINK\n", true, false},
		{"global write", "FILE", "@FILE.get('/PATH')\ndef PATH():\n    global FILE\n    FILE = load(request.args['t'])\n    LOOKUP\n    SINK\n", false, false},
		{"global write elsewhere", "FILE", "def change(t):\n    global FILE\n    FILE = load(t)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", false, false},
		{"parameter around", "app", "def register(app):\n    @FILE.get('/PATH')\n    def PATH():\n        LOOKUP\n        SINK\n", false, false},
		{"local around", "app", "def register(t):\n    app = load(t)\n    @FILE.get('/PATH')\n    def PATH():\n        LOOKUP\n        SINK\n", false, false},
		{"current application", "current_app", "@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, false},
		{"hidden constructor", "made", "def send(Flask):\n    made = Flask('x')\n    LOOKUP\n    SINK\n@FILE.get('/PATH')\ndef PATH():\n    return send(lambda x: load(request.args['t']))\n", false, false},
		{"loop over constructors", "made", "@FILE.get('/PATH')\ndef PATH():\n    for Flask in tenants():\n        made = Flask('x')\n        LOOKUP\n        SINK\n", false, false},
		{"rebound after a function inside", "other", "@FILE.get('/PATH')\ndef PATH():\n    other = FILE\n    def inner():\n        LOOKUP\n        SINK\n    other = load(request.args['t'])\n    return inner()\n", false, false},
		{"first of two calls", "FILE", "def send(root):\n    return send_from_directory(root, request.args['n'])\ndef pick(root):\n    return send(root)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    if request.args.get('a'):\n        return pick(EXPR)\n    return pick(load(request.args['t']).name)\n", false, false},
		{"last of two calls", "FILE", "def send(root):\n    return send_from_directory(root, request.args['n'])\ndef pick(root):\n    return send(root)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    if request.args.get('a'):\n        return pick(load(request.args['t']).name)\n    return pick(EXPR)\n", false, false},
		{"alias around", "other", "def register():\n    other = FILE\n    @FILE.get('/PATH')\n    def PATH():\n        LOOKUP\n        SINK\n", true, false},
		{"application without a name", "Flask('x')", "@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", false, false},
		{"application without a name, open argument", "Flask('x', static_folder=g.x, root_path=g.x)", "@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", false, false},
		{"application of the handler", "made", "@FILE.get('/PATH')\ndef PATH():\n    made = Flask(__name__, static_folder=os.path.join('/srv', 'x'), instance_relative_config=True)\n    LOOKUP\n    SINK\n", true, false},
		{"application of the handler, open argument", "made", "@FILE.get('/PATH')\ndef PATH():\n    made = Flask('x', static_folder=g.x)\n    LOOKUP\n    SINK\n", true, true},
		{"application of the file, open argument", "made", "made = Flask('x', **load('x').options)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, true},
		{"folder that a function sets", "FILE", "def move(to):\n    FILE.root_path, FILE.static_folder = to\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, true},
		{"folder that a function sets with setattr", "FILE", "def move(to):\n    setattr(current_app, 'root_path', to)\n    setattr(current_app, 'static_folder', to)\n@FILE.get('/PATH')\ndef PATH():\n    LOOKUP\n    SINK\n", true, true},
		{"default in a class", "FILE", "from flask.views import MethodView\nclass PATH(MethodView):\n    LOOKUP\n    def send(self, root=EXPR):\n        return send_from_directory(root, request.args['n'])\n    def get(self):\n        return self.send()\nFILE.add_url_rule('/PATH', view_func=PATH.as_view('PATH'))\n", true, false},
	}
	rootLookups = []struct {
		name, before, expr string
		fixed              bool // the files decide what is read from the application
		folder             bool // it is a folder of the application
	}{
		{"index", "", "RECV.config['DIR']", true, false},
		{"grouped", "", "((RECV).config)['DIR']", true, false},
		{"wrapped", "", "(RECV.config['DIR'])", true, false},
		{"get", "", "RECV.config.get('DIR')", false, false},
		{"local key", "key = 'DIR'", "RECV.config[key]", true, false},
		{"formatted key", "key = 'DIR'", "RECV.config[f'{key}']", true, false},
		{"key replaced before", "key = 'DIR'; key = request.args['t']", "RECV.config[key]", false, false},
		{"stored", "base = RECV.config['DIR']", "base", true, false},
		{"key replaced after", "key = 'DIR'; base = RECV.config[key]; key = request.args['t']", "base", true, false},
		{"key certified after", "key = request.args['t']; base = RECV.config[key]; key = 'DIR'", "base", false, false},
		{"request key", "", "RECV.config[request.args['t']]", false, false},
		{"grouped request key", "", "(RECV.config)[request.args.get('t')]", false, false},
		{"formatted request key", "", "RECV.config[f\"DIR_{request.args['t']}\"]", false, false},
		{"pair of keys", "", "(RECV.config)['DIR', request.args.get('t')]", false, false},
		{"grouped pair of keys", "", "RECV.config[('DIR', request.args.get('t'))]", false, false},
		{"walrus key", "key = 'DIR'; (key := request.args['t'])", "RECV.config[key]", false, false},
		{"folder", "", "RECV.root_path", true, true},
		{"joined folder", "", "os.path.join(RECV.static_folder, 'x')", true, true},
		{"key of an unread object", "", "RECV.config[g.name]", false, false},
		{"unread object", "g.name = request.args['t']", "g.name", false, false},
		{"stored request key", "base = RECV.config[request.args['t']]", "base", false, false},
	}
	rootWide  = []string{"file", "class", "parameter", "local", "local alias", "parameter around", "current application", "application of the handler, open argument"}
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
// another name every entry, record, protection and gap is the same (rootWide). The framework's root counts
// exactly where the receiver is that application and the files decide what is read from it, so never
// where a request chooses the directory, and each record keeps the source of the path.
func TestPythonConfigRootNames(t *testing.T) {
	for _, recv := range rootReceivers {
		t.Run(recv.name, func(t *testing.T) {
			t.Parallel()
			wide, sinks := slices.Contains(rootWide, recv.name), rootSinks[:1]
			if wide {
				sinks = rootSinks
			}
			app, other := map[string]string{}, map[string]string{}
			want, title := map[string]string{}, map[string]string{}
			for j, lookup := range rootLookups {
				for k, sink := range sinks {
					path := fmt.Sprintf("p%d_%d", j, k)
					file, body := path+".py", strings.ReplaceAll(recv.body, "PATH", path)
					app[file] = rootProgram("app", body, recv.recv, lookup.before, lookup.expr, sink.text)
					other[file] = rootProgram("zzz", body, recv.recv, lookup.before, lookup.expr, sink.text)
					title[file] = lookup.name + "/" + sink.name
					want[file] = "raw"
					if recv.app && lookup.fixed && !(recv.open && lookup.folder) && (recv.name != "default in a class" || lookup.before == "") && (sink.name != "prefix" || strings.Contains(body, "send_from_directory(EXPR") || strings.Contains(body, "root=EXPR")) {
						want[file] = "guarded"
					}
				}
			}
			r, appRecords := rootReport(t, app)
			otherRecords := appRecords
			if wide {
				_, otherRecords = rootReport(t, other)
			}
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
