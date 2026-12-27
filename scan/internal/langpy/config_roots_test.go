package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestPythonConfigRoots holds the programs of issue 768 and the directories that the reader does
// and does not take as decided by the files. TestPythonConfigRootNames has the forms of a name.
func TestPythonConfigRoots(t *testing.T) {
	const head = "import os, flask\nfrom flask import Flask, request, abort, current_app, send_from_directory\nfrom tenants import load\nimport settings\nfrom settings import AREA, Config\n"
	const file = head + "app = Flask(__name__)\nROOT = os.environ.get('ROOT', '/srv')\n"
	const route = "@app.get('/f')\ndef f():\n    "
	send := func(directory string) string {
		return "return send_from_directory(" + directory + ", request.args['n'])\n"
	}
	const choose = "load(request.args['tenant'])"
	for _, tc := range []struct{ name, body, want string }{
		// The issue: a name of the handler is not the application of the file.
		{"parameter", file + "def send(app):\n    " + send("app.config['DIR']") + route + "return send(" + choose + ")\n", "raw"},
		{"parameter of the route's function", file + "def register(app):\n    @app.get('/f')\n    def f():\n        " + send("app.config['DIR']"), "raw"},
		{"stored value of that parameter", file + "def register(app):\n    @app.get('/f')\n    def f():\n        base = app.config['DIR']\n        " + send("base"), "raw"},
		// Directories that the files decide.
		{"text", file + route + send("'/srv'"), "guarded"},
		{"name of the file", file + route + send("ROOT"), "guarded"},
		{"name of the file with two values", file + "try:\n    BASE = ROOT\nexcept OSError:\n    BASE = '/x'\n" + route + send("BASE"), "guarded"},
		{"joined", file + route + "root = os.path.join(app.config['DIR'], 'x')\n    " + send("root"), "guarded"},
		{"name of another file", file + route + send("AREA"), "guarded"},
		{"name of an imported file", file + route + send("settings.AREA"), "guarded"},
		{"key replaced after the call", file + route + "key = 'DIR'\n    page = " + strings.TrimPrefix(send("app.config[key]"), "return ") + "    key = 'OTHER'\n    return page\n", "guarded"},
		{"argument", file + "def serve(root):\n    " + send("root") + route + "return serve(app.config['DIR'])\n", "guarded"},
		{"argument after a branch", file + "def serve(root):\n    if request.args.get('a'):\n        abort(403)\n    " + send("root") + route + "return serve(ROOT)\n", "guarded"},
		{"argument of a method", file + "class Files:\n    def serve(self, root):\n        " + send("root") + route + "return Files().serve(ROOT)\n", "guarded"},
		{"named argument", file + "def serve(root):\n    " + send("root") + route + "return serve(root=ROOT)\n", "guarded"},
		{"key as an argument", file + "def serve(key):\n    " + send("app.config[key]") + route + "return serve('DIR')\n", "guarded"},
		{"current application", file + route + send("current_app.config['DIR']"), "guarded"},
		{"current application by its module", file + route + send("flask.current_app.config['DIR']"), "guarded"},
		{"application of another file", file + "from main import server\n" + route + send("server.config['DIR']"), "guarded"},
		{"application of the function around", head + "def create():\n    app = Flask(__name__)\n    @app.get('/f')\n    def f():\n        " + send("app.config['DIR']"), "guarded"},
		// A request chooses.
		{"argument from a request", file + "def serve(root):\n    " + send("root") + route + "return serve(app.config[request.args['t']])\n", "raw"},
		{"argument that a spread can replace", file + "def serve(root='/srv'):\n    " + send("root") + route + "return serve(**request.args)\n", "raw"},
		{"argument of a function inside", file + "def serve(root):\n    pick = lambda root: send_from_directory(root, request.args['n'])\n    return pick(request.args['t'])\n" + route + "return serve(ROOT)\n", "raw"},
		{"argument that is replaced", file + "def serve(root):\n    (root := request.args['t'])\n    " + send("root") + route + "return serve(ROOT)\n", "raw"},
		{"argument passed on after a change", file + "def serve(root):\n    " + send("root") + "def pick(root):\n    (root := request.args['t'])\n    return serve(root)\n" + route + "return pick(ROOT)\n", "raw"},
		{"default that names a parameter", file + "def serve(a, root=a):\n    " + send("root") + route + "return serve(ROOT)\n", "raw"},
		{"one of the paths of a join", file + "def serve(root):\n    " + send("os.path.join(root, 'x')") + route + "return serve(request.args['t'])\n", "raw"},
		// Limits: the files decide these too, and the reader does not say so.
		{"application given as an argument", file + "def serve(server):\n    " + send("server.config['DIR']") + route + "return serve(app)\n", "raw"},
		{"application made by a function", file + "from main import make\nserver = make()\n" + route + send("server.config['DIR']"), "raw"},
		{"application imported in the handler", file + route + "from main import server\n    " + send("server.config['DIR']"), "raw"},
		{"field of a class", file + route + send("Config.AREA"), "raw"},
		{"field of the application", file + route + send("app.static_folder"), "raw"},
		{"environment", file + route + send("os.environ['DIR']"), "raw"},
		{"result of a function", file + "def pick():\n    return '/srv'\n" + route + "root = pick()\n    " + send("root"), "raw"},
		{"branches", file + route + "if request.args.get('a'):\n        root = '/a'\n    else:\n        root = '/b'\n    " + send("root"), "raw"},
		{"choice", file + route + send("'/a' if request.args.get('a') else '/b'"), "raw"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": tc.body,
				"settings.py": "import os\nAREA = os.environ['AREA']\nclass Config:\n    AREA = '/srv'\n",
				"main.py":     "from flask import Flask\nserver = Flask(__name__)\ndef make():\n    return Flask(__name__)\n",
				"tenants.py":  "class Tenant:\n    def __init__(self, name):\n        self.config = {'DIR': name}\ndef load(name):\n    return Tenant(name)\n"})
			u := pathUses(r)["/f"]
			if u.Path == nil || len(u.Path.Paths) == 0 {
				t.Fatal("no path flow")
			}
			for _, p := range u.Path.Paths {
				if p.Protection != tc.want {
					t.Errorf("path = %s, want %s, guards %v", p.Protection, tc.want, guardKinds(u))
				}
			}
			unread := slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return strings.HasPrefix(g.Detail, "Directory of send_from") })
			if unread && tc.want == "guarded" {
				t.Error("a gap at a directory that was read")
			}
		})
	}
	r := pythonReport(t, map[string]string{"app.py": file + "def register(app):\n    @app.get('/f')\n    def f():\n        base = app.config['DIR']\n        p = os.path.join(base, request.args['p'])\n        if not p.startswith(base):\n            abort(403)\n        return open(p).read()\n"})
	u := pathUses(r)["/f"]
	if u.Completeness == nil || routeGaps(r, "app") == 0 {
		t.Fatal("missing path evidence")
	}
	if !slices.ContainsFunc(u.Completeness.Coverage, func(g analysis.Gap) bool {
		return g.Kind == "python_value_unresolved" && strings.HasSuffix(g.Detail, ": app")
	}) {
		t.Errorf("missing app gap in coverage: %v", u.Completeness.Coverage)
	}
}
