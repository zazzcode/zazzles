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
	const head = "import os, flask\nfrom os.path import join\nfrom pathlib import Path\nfrom flask import Blueprint, Flask, request, abort, current_app, g, send_from_directory\nfrom accounts import current_user\nfrom tenants import load, tenant\nimport settings\nfrom settings import AREA, Config\n"
	const file = head + "app = Flask(__name__)\nROOT = os.environ.get('ROOT', '/srv')\n"
	const route = "@app.get('/f')\ndef f():\n    "
	send := func(directory string) string {
		return "return send_from_directory(" + directory + ", request.args['n'])\n"
	}
	const twice = "def serve(root):\n    return send_from_directory(root, request.args['n'])\ndef pick(root):\n    return serve(root)\n"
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
		{"application's folders", file + route + send("os.path.join(current_app.root_path, app.config['DIR'], app.static_folder)"), "guarded"},
		{"folder of an application of another file", file + "import main\n" + route + send("main.server.instance_path"), "guarded"},
		{"parent of a path", file + "BASE = Path(__file__).resolve().parent\n" + route + "here = Path(ROOT) / 'a'\n    " + send("os.path.join(BASE.parent, here.parent.name, Path(ROOT).stem)"), "guarded"},
		{"adjacent texts", file + route + send("'/srv' '/x'"), "guarded"},
		{"join with a comment", file + route + send("join('/srv', # c\n        'x')"), "guarded"},
		{"separator", file + route + send("ROOT + os.sep + 'x'"), "guarded"},
		{"module imported twice", file + "import os.path\n" + route + send("os.path.join(ROOT, 'x')"), "guarded"},
		{"two calls with a settled argument", file + twice + route + "if request.args.get('a'):\n        return pick(ROOT)\n    return pick('/x')\n", "guarded"},
		{"variable of another file that a file sets at its top", file + "settings.AREA = '/x'\n" + route + send("settings.AREA"), "guarded"},
		// A name of an object that was not read says nothing about its value.
		{"name of an object per request", file + route + "g.name = request.args['t']\n    " + send("g.name"), "raw"},
		{"part from the user", file + route + send("os.path.join(ROOT, current_user.name)"), "raw"},
		{"name of an object of the project", file + route + send("tenant.name"), "raw"},
		{"key from the user", file + route + send("app.config[current_user.name]"), "raw"},
		{"folder of another object", file + route + send("tenant.root_path"), "raw"},
		{"parent of a path that was not read", file + route + "here = Path(g.x)\n    " + send("here.parent"), "raw"},
		{"path that names itself", file + "LOOP = LOOP.parent\n" + route + send("LOOP.parent"), "raw"},
		// A called name counts by what it stands for at its place.
		{"parameter Flask", file + "def send(Flask):\n    made = Flask('x')\n    " + send("made.config['DIR']") + route + "return send(lambda x: " + choose + ")\n", "raw"},
		{"local Flask", file + route + "Flask = g.make\n    made = Flask('x')\n    " + send("made.config['DIR']"), "raw"},
		{"loop over Flask", file + route + "for Flask in g.makers:\n        made = Flask('x')\n        " + send("made.config['DIR']"), "raw"},
		{"parameter join", file + "def send(join):\n    " + send("join('/srv', 'x')") + route + "return send(lambda a, b: request.args['t'])\n", "raw"},
		{"local join", file + route + "join = g.make\n    " + send("join('/srv', 'x')"), "raw"},
		{"loop over join", file + route + "for join in g.makers:\n        " + send("join('/srv', 'x')"), "raw"},
		{"parameter Path", file + "def send(Path):\n    " + send("Path('/srv')") + route + "return send(lambda a: request.args['t'])\n", "raw"},
		{"local Path", file + route + "Path = g.make\n    " + send("Path('/srv')"), "raw"},
		{"loop over Path", file + route + "for Path in g.makers:\n        " + send("Path('/srv')"), "raw"},
		{"parent of a local Path", file + route + "Path = g.make\n    here = Path('/srv')\n    " + send("here.parent"), "raw"},
		{"local os", file + route + "os = g.os\n    " + send("ROOT + os.sep"), "raw"},
		{"parameter current_app", file + "def send(current_app):\n    " + send("current_app.static_folder") + route + "return send(" + choose + ")\n", "raw"},
		{"local settings", file + route + "settings = g.settings\n    " + send("settings.AREA"), "raw"},
		// Each call that reaches the operation gives a settled argument, in any order.
		{"second call with an open argument", file + twice + route + "if request.args.get('a'):\n        return pick(ROOT)\n    return pick(" + choose + ".name)\n", "raw"},
		{"second call with a request value", file + twice + route + "if request.args.get('a'):\n        return pick(ROOT)\n    return pick(request.args['t'])\n", "raw"},
		{"first call with an open argument", file + twice + route + "if request.args.get('a'):\n        return pick(" + choose + ".name)\n    return pick(ROOT)\n", "raw"},
		{"open argument between two others", file + twice + route + "pick(ROOT)\n    pick(g.x)\n    return pick(ROOT)\n", "raw"},
		// A function can change the value.
		{"variable of another file set in a handler", file + route + "settings.AREA = request.args['t']\n    " + send("settings.AREA"), "raw"},
		{"variable of another file set with setattr", file + route + "setattr(settings, 'AREA', request.args['t'])\n    " + send("settings.AREA"), "raw"},
		{"variable set by a function of its file", file + route + "settings.move(request.args['t'])\n    " + send("settings.MOVED"), "raw"},
		{"name set by a function of the file", file + "def move(to):\n    global ROOT\n    ROOT = to\n" + route + send("ROOT"), "raw"},
		{"name around that is set later", file + route + "root = '/srv'\n    def inner():\n        " + send("root") + "    root = " + choose + ".name\n    return inner()\n", "raw"},
		{"parameter around that is set later", file + "def serve(root):\n    def inner():\n        " + send("root") + "    root = " + choose + ".name\n    return inner()\n" + route + "return serve(ROOT)\n", "raw"},
		{"name around with an open value", file + route + "root = g.x\n    def inner():\n        " + send("root") + "    return inner()\n", "raw"},
		{"parameters of two functions with one name", file + "def serve(base):\n    root = join(base, 'x')\n    def inner(base):\n        " + send("root") + "    return inner('/srv')\n" + route + "return serve(g.x)\n", "raw"},
		{"default from the parameter around", file + "def serve(root):\n    def inner(root, base=root):\n        " + send("base") + "    return inner('/srv')\n" + route + "return serve(g.x)\n", "raw"},
		{"parameter that is added to", file + "def serve(root):\n    root += '/a'\n    " + send("root") + route + "return serve(g.x)\n", "raw"},
		{"argument that is missing", file + "def serve(root):\n    " + send("root") + route + "return serve()\n", "raw"},
		{"method of a text", file + route + send("''.join(['/srv'])"), "raw"},
		{"argument of a thread", file + "import threading\ndef serve(root):\n    " + send("root") + route + "threading.Thread(target=serve, args=(g.x,)).start()\n", "raw"},
		{"parameter passed on by its name", file + "def serve(root):\n    " + send("root") + "def two(w):\n    return serve(root=w)\n" + route + "return two('/srv')\n", "guarded"},
		{"named argument with an open value", file + "def serve(root):\n    " + send("root") + route + "return serve(root=g.x)\n", "raw"},
		{"name of the file under a name around with two values", file + route + "ROOT = g.x\n    ROOT = g.y\n    def inner():\n        " + send("ROOT") + "    return inner()\n", "raw"},
		{"value of the pass before in a while loop", file + route + "root = '/srv'\n    while g.more:\n        page = " + strings.TrimPrefix(send("root"), "return ") + "        root = g.x\n    return page\n", "raw"},
		{"import in the function around", file + route + "from accounts import settings\n    def inner():\n        " + send("settings.AREA") + "    return inner()\n", "raw"},
		{"called name with two imports", file + "try:\n    from accounts import join\nexcept ImportError:\n    from os.path import join\n" + route + send("join('/srv', 'x')"), "raw"},
		{"argument by name in a path call", file + route + send("os.path.abspath(path=g.x)"), "raw"},
		{"format of a text", file + route + send("f'{ROOT:{g.x}}'"), "raw"},
		{"name of an object that the file makes", file + "made = load('x').first / 'a'\n" + route + send("made.name"), "raw"},
		{"configuration of another object of Flask", file + route + send("g.config['DIR']"), "raw"},
		{"other field of the application", file + route + send("app.extensions['DIR']"), "raw"},
		{"application of another file with two values", file + "from main import changed\n" + route + send("changed.config['DIR']"), "raw"},
		{"names that stand for each other", file + "one = two\ntwo = one\n" + route + send("one.config['DIR']"), "raw"},
		{"global name under a local of the function around", file + "def move(to):\n    global ROOT\n    ROOT = to\n" + route + "ROOT = '/srv'\n    def inner():\n        global ROOT\n        " + send("ROOT") + "    return inner()\n", "raw"},
		{"name that is added to", file + route + "root = g.x\n    root += '/a'\n    " + send("root"), "raw"},
		{"name that only another function binds", file + "def other():\n    root = '/x'\n    def inner():\n        nonlocal root\n        root = '/y'\n    return inner\n" + route + send("root"), "raw"},
		{"default from the class around", file + "BASE = '/srv'\nclass Files:\n    BASE = g.x\n    def serve(self, root=BASE):\n        " + send("root") + route + "return Files().serve()\n", "raw"},
		{"spread that can replace a default", file + "def serve(a, root='/srv'):\n    " + send("root") + route + "return serve(1, **g.options)\n", "raw"},
		{"spread that moves the arguments", file + "def serve(a, root='/srv'):\n    " + send("root") + route + "return serve(*g.options)\n", "raw"},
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
		{"stored configuration", file + route + "cfg = current_app.config\n    " + send("cfg['DIR']"), "raw"},
		{"method of a path", file + route + send("Path(__file__).resolve().parent / 'x'"), "raw"},
		{"application under two names at once", file + "server = api = Flask(__name__)\n" + route + send("api.config['DIR']"), "raw"},
		{"dictionary of the file", file + "DIRS = {'up': '/srv'}\n" + route + send("DIRS['up']"), "raw"},
		{"nested configuration", file + route + send("app.config['U']['dir']"), "raw"},
		{"field of the handler's class", file + "from flask.views import MethodView\nclass F(MethodView):\n    root = '/srv'\n    def get(self):\n        " + send("self.root") + "app.add_url_rule('/f', view_func=F.as_view('f'))\n", "raw"},
		{"subclass of Flask", file + "class Site(Flask):\n    pass\nsite = Site(__name__)\n" + route + send("site.config['DIR']"), "raw"},
		{"folder of a blueprint", file + "bp = Blueprint('b', __name__)\n" + route + send("bp.root_path"), "raw"},
		{"environment", file + route + send("os.environ['DIR']"), "raw"},
		{"result of a function", file + "def pick():\n    return '/srv'\n" + route + "root = pick()\n    " + send("root"), "raw"},
		{"branches", file + route + "if request.args.get('a'):\n        root = '/a'\n    else:\n        root = '/b'\n    " + send("root"), "raw"},
		{"long chain of names", file + route + "a = '/srv'\n    b = a\n    c = b\n    d = c\n    e = d\n    h = e\n    i = h\n    j = i\n    " + send("j"), "raw"},
		{"application in both branches", file + "if ROOT:\n    site = Flask(__name__)\nelse:\n    site = Flask('x')\n" + route + send("site.config['DIR']"), "raw"},
		{"application that a function gives to a name of the file", file + "site = None\ndef create():\n    global site\n    site = Flask(__name__)\n" + route + send("site.config['DIR']"), "raw"},
		{"application without a name", file + route + send("Flask('x').config['DIR']"), "raw"},
		{"local set in a try", file + route + "try:\n        root = '/srv'\n    except OSError:\n        abort(404)\n    " + send("root"), "raw"},
		{"local replaced when it is empty", file + route + "root = '/srv'\n    if not root:\n        root = '/x'\n    " + send("root"), "raw"},
		{"item of a list of the file", file + "DIRS = ['/srv']\n" + route + send("DIRS[0]"), "raw"},
		{"import in the handler", file + route + "from flask import current_app as site\n    " + send("site.config['DIR']"), "raw"},
		{"choice", file + route + send("'/a' if request.args.get('a') else '/b'"), "raw"},
		// Limits: a request can choose these, and the framework root is still credited, as on stage.
		{"limit: configuration set in a handler", file + route + "app.config['DIR'] = request.args['t']\n    " + send("app.config['DIR']"), "guarded"},
		{"limit: configuration updated in a handler", file + route + "app.config.update(DIR=request.args['t'])\n    " + send("app.config['DIR']"), "guarded"},
		{"limit: configuration set before the request", file + "@app.before_request\ndef choose():\n    app.config['DIR'] = request.args['t']\n" + route + send("app.config['DIR']"), "guarded"},
		{"limit: variable of another file set through its dictionary", file + route + "vars(settings)['AREA'] = request.args['t']\n    " + send("settings.AREA"), "guarded"},
		{"limit: function of a package that is replaced", file + route + "os.path.join = g.join\n    " + send("os.path.join('/srv', 'x')"), "guarded"},
		{"limit: name set through globals", file + route + "globals()['ROOT'] = request.args['t']\n    " + send("ROOT"), "guarded"},
		{"limit: variable of another file set under another name", file + route + "s = settings\n    s.AREA = request.args['t']\n    " + send("settings.AREA"), "guarded"},
		{"limit: object with a value per request", file + "from werkzeug.local import LocalProxy\nDIR = LocalProxy(lambda: request.args['t'])\n" + route + send("DIR"), "guarded"},
		{"limit: imported object with a value per request", file + route + send("f'/srv/{current_user}'"), "guarded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": tc.body,
				"settings.py": "import os\nAREA = os.environ['AREA']\nMOVED = AREA\ndef move(to):\n    global MOVED\n    MOVED = to\nclass Config:\n    AREA = '/srv'\n",
				"main.py":     "from flask import Flask\nserver = Flask(__name__)\nchanged = Flask(__name__)\nchanged = make\ndef make():\n    return Flask(__name__)\n",
				"tenants.py":  "class Tenant:\n    def __init__(self, name):\n        self.config = {'DIR': name}\ndef load(name):\n    return Tenant(name)\ntenant = Tenant('x')\n"})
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
			if !unread && tc.want == "raw" && !strings.Contains(tc.body, "request.args['t") && !strings.Contains(tc.body, "**request.args") {
				t.Error("no gap at a directory that was not read")
			}
			if unread && tc.want == "guarded" {
				t.Error("a gap at a directory that was read")
			}
		})
	}
	r := pythonReport(t, map[string]string{"app.py": file + route + "return send_from_directory(path=request.args['n'])\n"})
	if u := pathUses(r)["/f"]; u.Path == nil || len(u.Path.Paths) != 1 || u.Path.Paths[0].Protection != "raw" {
		t.Errorf("a call without a directory: %+v", u.Path)
	}
	r = pythonReport(t, map[string]string{"app.py": file + route + send("request.args['t']")})
	for _, g := range pathUses(r)["/f"].Gaps {
		if strings.HasPrefix(g.Detail, "Directory of send_from") {
			t.Error("a gap at a directory that shows its request source")
		}
	}
}

// TestPythonConfigRootPrefix holds what the reader of a prefix check takes as a constant base. The
// rule for the directory of the framework accepts more, and must not widen this one.
func TestPythonConfigRootPrefix(t *testing.T) {
	const head = "import os\nfrom pathlib import Path\nfrom flask import Flask, abort, g, request\nfrom main import server\nfrom tenants import load\napp = Flask(__name__)\nother = app\nKEY = 'DIR'\n"
	const check = "        p = os.path.join(BASE, request.args['p'])\n        if not p.startswith(BASE):\n            abort(403)\n        return open(p).read()\n"
	for _, tc := range []struct {
		base     string
		constant bool
	}{
		{"app.config['DIR']", true},
		{"app.config[KEY]", true},
		{"os.path.join(app.config['DIR'], f'{KEY}', Path('/a').parent.name)", true},
		{"app.config[os.environ['KEY']]", false},
		{"app.config['DIR', os.environ['KEY']]", false},
		{"os.path.join(app.config['DIR'], os.environ['X'])", false},
		{"other.config['DIR']", false},
		{"server.config['DIR']", false},
		{"load('x').config['DIR']", false},
		{"app.root_path", false},
		{"g.config['DIR']", false},
		{"f'{KEY}{g.x}'", false},
	} {
		r := pythonReport(t, map[string]string{"app.py": head + "BASE = " + tc.base + "\n@app.get('/f')\ndef f():\n    if True:\n" + check,
			"main.py": "from flask import Flask\nserver = Flask(__name__)\n"})
		u := pathUses(r)["/f"]
		if u.Completeness == nil {
			t.Fatalf("%s: missing path evidence", tc.base)
		}
		if got := slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == "constant_base" }); got != tc.constant {
			t.Errorf("%s: constant base %t, want %t", tc.base, got, tc.constant)
		}
	}
	r := pythonReport(t, map[string]string{"app.py": head + "def register(app):\n    @app.get('/f')\n    def f():\n        BASE = app.config['DIR']\n" + check})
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
