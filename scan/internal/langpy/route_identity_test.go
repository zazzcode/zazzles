package langpy

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A Blueprint and a router with one route each, in their own files.
const (
	identityBlueprint = "import os\nfrom flask import Blueprint, request\nbp = Blueprint('bp', __name__)\n@bp.get('/x')\ndef x():\n    os.system(request.args['c'])\n"
	identityRouter    = "import os\nfrom fastapi import APIRouter\nrouter = APIRouter(prefix='/r')\n@router.get('/x')\ndef x(c: str):\n    os.system(c)\n"
	identityFlask     = "import os\nfrom flask import Flask, Blueprint\nfrom bp import bp\napp = Flask(__name__)\n"
	// identityOptions is an application made with options.
	identityOptions = "import os\nfrom fastapi import FastAPI\ncfg = {'title': 'x'}\napp = FastAPI(**cfg)\n"
	// identityOpen is a Blueprint made with a prefix that is not literal text.
	identityOpen = "import os\nfrom flask import Blueprint, request\nbp = Blueprint('bp', __name__, url_prefix=os.environ['P'])\n@bp.get('/x')\ndef x():\n    os.system(request.args['c'])\n"
	// identityGenerated is a Blueprint whose route a function of the project adds.
	// identityDecorated is a generated route below a decorator that the scanner does not read.
	identityDecorated = "import os\nfrom flask import Blueprint, request\nfrom guards import guard\nbp = Blueprint('bp', __name__)\ndef add(rule):\n    @bp.route(rule)\n    @guard\n    def view():\n        os.system(request.args['c'])\nadd('/g')\n"
	identityGenerated = "import os\nfrom flask import Blueprint, request\nbp = Blueprint('bp', __name__)\ndef view():\n    os.system(request.args['c'])\ndef add(rule):\n    bp.add_url_rule(rule, rule, view)\nadd('/g')\n"
)

// identityEntries lists each entry with the lines of its records and the gaps that say
// that a part of its path is not read.
func identityEntries(t *testing.T, r *analysis.AnalysisReport) []string {
	t.Helper()
	out := entryRecords(t, r)
	for _, e := range r.Entries {
		for _, kind := range []string{"route_mount_unresolved", "dynamic_path", "python_decorator_unresolved"} {
			if gapKind(e.Gaps, kind) {
				out = append(out, e.Name+" "+kind)
			}
		}
	}
	slices.Sort(out)
	return out
}

// TestRouteIdentity holds rule M in Python: one entry for each way that is read and none
// with the router's own path, and the existing gap when the way is not read. The last
// cases pin prefixes that are left out with nothing that says so today; a follow-up pull
// request gives them the saved fact of 350 M.
func TestRouteIdentity(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"a Blueprint mounted once", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /v1/x 6"}},
		{"a router mounted once, with its own prefix", map[string]string{"routes.py": identityRouter, "main.py": "from fastapi import FastAPI\nfrom routes import router\napp = FastAPI()\napp.include_router(router, prefix='/v1')\n"},
			[]string{"GET /v1/r/x 6"}},
		{"a Blueprint mounted nowhere", map[string]string{"bp.py": identityBlueprint},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		// A prefix that is not literal text (pull request 412): the path that is known, with the gap.
		{"a Blueprint mounted once at a prefix that is not text", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix=os.environ['P'])\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"a Blueprint made with a prefix that is not text, mounted without one", map[string]string{"bp.py": identityOpen, "app.py": identityFlask + "app.register_blueprint(bp)\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"a Blueprint made with a prefix that is not text, mounted at a text one", map[string]string{"bp.py": identityOpen, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /v1/x 6"}},
		{"a router included at a prefix that is not text", map[string]string{"routes.py": identityRouter, "main.py": "import os\nfrom fastapi import FastAPI\nfrom routes import router\napp = FastAPI()\napp.include_router(router, prefix=os.environ['P'])\n"},
			[]string{"GET /r/x 6", "GET /r/x route_mount_unresolved"}},
		{"a generated route mounted at a prefix that is not text", map[string]string{"bp.py": identityGenerated, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix=os.environ['P'])\n"},
			[]string{"GET /g 5", "GET /g route_mount_unresolved"}},
		{"a generated route of a Blueprint made with a prefix that is not text", map[string]string{"bp.py": strings.Replace(identityGenerated, "__name__)", "__name__, url_prefix=os.environ['P'])", 1), "app.py": identityFlask + "app.register_blueprint(bp)\n"},
			[]string{"GET /g 5", "GET /g route_mount_unresolved"}},
		{"a generated route mounted once", map[string]string{"bp.py": identityGenerated, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /v1/g 5"}},
		// A dictionary splat can hold the prefix: the mount is not read.
		{"a Blueprint mounted once with options that are not read", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "opts = {'url_prefix': os.environ['P']}\napp.register_blueprint(bp, **opts)\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"a Blueprint made with options that are not read", map[string]string{"bp.py": strings.Replace(identityBlueprint, "__name__)", "__name__, **opts)", 1), "app.py": identityFlask + "app.register_blueprint(bp)\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"a namespace at a path that is not text", map[string]string{"app.py": "import os\nfrom flask import Flask, request\nfrom flask_restx import Api, Resource\napp = Flask(__name__)\napi = Api(app)\nns = api.namespace('n', path=os.environ['P'])\n@ns.route('/x')\nclass X(Resource):\n    def get(self):\n        os.system(request.args['c'])\n"},
			[]string{"GET /x 10", "GET /x route_mount_unresolved"}},
		// Only an object that holds routes below an application can have a prefix that is not
		// read. The options of an application hold no prefix of its routes (review pass 5).
		{"an application made with options: no gap", map[string]string{"main.py": identityOptions + "@app.get('/x')\ndef x(c: str):\n    os.system(c)\n"},
			[]string{"GET /x 7"}},
		{"an application made with options and an argument that is not text: no gap", map[string]string{"main.py": strings.Replace(identityOptions, "**cfg", "prefix=os.environ['P'], **cfg", 1) + "@app.get('/x')\ndef x(c: str):\n    os.system(c)\n"},
			[]string{"GET /x 7"}},
		{"an application made with options, a generated route: no gap", map[string]string{"main.py": identityOptions + "def add(rule):\n    @app.get(rule)\n    def view(c: str):\n        os.system(c)\nadd('/g')\n"},
			[]string{"GET /g 8"}},
		{"an application made with options, a router included once: no gap", map[string]string{"routes.py": identityRouter, "main.py": identityOptions + "from routes import router\napp.include_router(router, prefix='/v1')\n"},
			[]string{"GET /v1/r/x 6"}},
		// Python refuses a keyword that is given twice, so options beside a prefix that the call
		// names cannot hold another one (review pass 6).
		{"a router included with a text prefix and options: no gap", map[string]string{"routes.py": identityRouter, "main.py": "from fastapi import FastAPI\nfrom routes import router\napp = FastAPI()\nkw = {'tags': ['t']}\napp.include_router(router, prefix='/v1', **kw)\n"},
			[]string{"GET /v1/r/x 6"}},
		{"a Blueprint mounted with a text prefix and options: no gap", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "kw = {'name': 'b'}\napp.register_blueprint(bp, url_prefix='/v1', **kw)\n"},
			[]string{"GET /v1/x 6"}},
		{"a generated route mounted with a text prefix and options: no gap", map[string]string{"bp.py": identityGenerated, "app.py": identityFlask + "kw = {'name': 'b'}\napp.register_blueprint(bp, url_prefix='/v1', **kw)\n"},
			[]string{"GET /v1/g 5"}},
		// Where a Blueprint or a router is made, the value None is the literal "no prefix"
		// (review pass 6).
		{"the prefix None where a Blueprint is made, mounted without one: no gap", map[string]string{"bp.py": strings.Replace(identityBlueprint, "__name__)", "__name__, url_prefix=None)", 1), "app.py": identityFlask + "app.register_blueprint(bp)\n"},
			[]string{"GET /x 6"}},
		// PIN (review pass 6), for the follow-up of the silent prefixes: None at a mount keeps
		// the Blueprint's own prefix, and None as the path of a namespace gives the path of its
		// name. Both are read as a prefix that is not text: the path lacks that part, as before
		// this step, and the gap says so now. The right path moves the ID of the entry.
		{"PIN: a mount with the prefix None", map[string]string{"bp.py": strings.Replace(identityBlueprint, "__name__)", "__name__, url_prefix='/own')", 1), "app.py": identityFlask + "app.register_blueprint(bp, url_prefix=None)\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"PIN: a namespace with the path None", map[string]string{"app.py": "import os\nfrom flask import Flask, request\nfrom flask_restx import Api, Resource\napp = Flask(__name__)\napi = Api(app)\nns = api.namespace('n', path=None)\n@ns.route('/x')\nclass X(Resource):\n    def get(self):\n        os.system(request.args['c'])\n"},
			[]string{"GET /x 10", "GET /x route_mount_unresolved"}},
		// PIN (review pass 6): a text prefix among the options of an application is joined, as
		// before this step. FastAPI takes and ignores such an option.
		{"PIN: an application made with a text prefix", map[string]string{"main.py": strings.Replace(identityOptions, "**cfg", "prefix='/api'", 1) + "@app.get('/x')\ndef x(c: str):\n    os.system(c)\n"},
			[]string{"GET /api/x 7"}},
		// A mount on an object that is no application of the receiver's kind gives no copy.
		{"a generated route mounted on an object that is not read", map[string]string{"bp.py": identityGenerated, "app.py": "from bp import bp\nfrom other import site\nsite.register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /v1/g 5"}},
		// Pins of today's behavior, for the follow-up.
		{"PIN: a Blueprint mounted on a Blueprint", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "parent = Blueprint('p', __name__)\nparent.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(parent, url_prefix='/p')\n"},
			[]string{"GET /c/x 6"}},
		// PIN, for the follow-up of the silent prefixes: generated routes of a router that is
		// mounted on routers get a copy for each of them, with nothing that says that the
		// outer prefix is not joined. A decorated route of the same Blueprint keeps one entry
		// with the gap (TestPythonRouterTwoMounts, mounted on two routers).
		{"PIN: a generated route of a Blueprint mounted on two routers", map[string]string{"bp.py": identityGenerated, "app.py": identityFlask + "p1 = Blueprint('p1', __name__)\np2 = Blueprint('p2', __name__)\np1.register_blueprint(bp, url_prefix='/c')\np2.register_blueprint(bp, url_prefix='/d')\napp.register_blueprint(p1, url_prefix='/p1')\napp.register_blueprint(p2, url_prefix='/p2')\n"},
			[]string{"GET /c/g 5", "GET /d/g 5"}},
		// PIN, for the same follow-up (review pass 3): the path below which an application is
		// mounted is not joined. A router mounted once on it keeps its path with nothing that
		// says so, and generated routes get a copy for each mount on it.
		{"PIN: a router included once on an application that another one mounts", map[string]string{"routes.py": identityRouter, "main.py": "from fastapi import FastAPI\nfrom routes import router\napp = FastAPI()\nsub = FastAPI()\nsub.include_router(router, prefix='/a')\napp.mount('/v2', sub)\n"},
			[]string{"GET /a/r/x 6"}},
		{"PIN: a generated route of a Blueprint mounted twice on an application that another one mounts", map[string]string{"bp.py": identityGenerated, "app.py": identityFlask + "from werkzeug.middleware.dispatcher import DispatcherMiddleware\nfront = Flask(__name__)\napp.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(bp, url_prefix='/d')\nboth = DispatcherMiddleware(front, {'/in': app})\n"},
			[]string{"GET /c/g 5", "GET /d/g 5"}},
		{"PIN: an include below a path that is not text", map[string]string{
			"site/__init__.py": "", "shop/__init__.py": "",
			"site/urls.py":  "import os\nfrom django.urls import include, path\nurlpatterns = [path(os.environ['P'], include('shop.urls'))]\n",
			"shop/urls.py":  "from django.urls import path\nfrom shop import views\nurlpatterns = [path('find/<str:name>/', views.find)]\n",
			"shop/views.py": "import os\ndef find(request, name):\n    os.system(name)\n"},
			[]string{"ALL /find/<str:name>/ 3"}},
		// PIN (review pass 5): two forms that no code of the samples has read differently from
		// before this step, because decorated and generated routes share one collector of mounts
		// now. The mount call is found by its method, so a space after the dot is a mount (before:
		// no mount for a decorated route, the own path with the gap). A call that names both
		// keywords joins them (before: prefix alone for a decorated route).
		{"PIN: a mount written with a space after the dot", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app. register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /v1/x 6"}},
		{"PIN: a mount that names url_prefix and prefix", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/u', prefix='/p')\n"},
			[]string{"GET /p/u/x 6"}},
		// PIN, for its own follow-up pull request: the copy of a generated route for a mount loses
		// the gaps of its registration, here the decorator that was not read. Not mounted, the
		// entry carries python_decorator_unresolved.
		{"PIN: a generated route with a decorator that is not read, mounted", map[string]string{"bp.py": identityDecorated, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /v1/g 9"}},
		{"a generated route with a decorator that is not read, mounted nowhere", map[string]string{"bp.py": identityDecorated},
			[]string{"GET /g 9", "GET /g python_decorator_unresolved", "GET /g route_mount_unresolved"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := identityEntries(t, pythonReport(t, tt.files))
			if !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
			for _, e := range pythonReport(t, tt.files).Entries {
				if strings.HasSuffix(e.InstanceID, ":site") {
					t.Errorf("%s is an instance of %s, an object that is no application of its kind", e.Name, e.InstanceID)
				}
			}
			if strings.HasPrefix(tt.name, "a ") && !strings.Contains(tt.name, "not text") && !strings.Contains(tt.name, "not read") && slices.ContainsFunc(got, func(e string) bool { return strings.HasPrefix(e, "GET /x ") }) != (tt.name == "a Blueprint mounted nowhere") {
				t.Errorf("an entry with the router's own path: %q", got)
			}
		})
	}
}

// TestPythonRouterTwoMounts holds what a router with two or more mounts gives, as before
// this step: its decorated routes keep one entry with the prefix of the last mount that
// names one and the gap route_mount_unresolved, whatever the mounts are made on. One entry
// per chain of read mounts is a follow-up of its own. Generated routes keep a copy for each
// mount with a text prefix, and get one more entry with the gap for a mount that is not read.
func TestPythonRouterTwoMounts(t *testing.T) {
	twoApps := "import os\nfrom flask import Flask\nfrom bp import bp\nfirst = Flask(__name__)\nsecond = Flask(__name__)\nfirst.register_blueprint(bp, url_prefix='/v1')\nsecond.register_blueprint(bp, url_prefix='/v1')\n"
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"a Blueprint mounted twice", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v2')\n"},
			[]string{"GET /v2/x 6", "GET /v2/x route_mount_unresolved"}},
		{"a router included twice", map[string]string{"routes.py": identityRouter, "main.py": "from fastapi import FastAPI\nfrom routes import router\napp = FastAPI()\napp.include_router(router, prefix='/v1')\napp.include_router(router)\n"},
			[]string{"GET /v1/r/x 6", "GET /v1/r/x route_mount_unresolved"}},
		{"two applications that mount it at one path", map[string]string{"bp.py": identityBlueprint, "app.py": twoApps},
			[]string{"GET /v1/x 6", "GET /v1/x route_mount_unresolved"}},
		{"a mount that is read and one that is not", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix=os.environ['P'])\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"two mounts that are not read", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix=os.environ['P'])\napp.register_blueprint(bp, url_prefix=os.environ['Q'])\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"mounted on two routers", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "p1 = Blueprint('p1', __name__)\np2 = Blueprint('p2', __name__)\np1.register_blueprint(bp, url_prefix='/c')\np2.register_blueprint(bp, url_prefix='/d')\napp.register_blueprint(p1, url_prefix='/p1')\napp.register_blueprint(p2, url_prefix='/p2')\n"},
			[]string{"GET /d/x 6", "GET /d/x route_mount_unresolved"}},
		{"mounted on a router and on the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "p1 = Blueprint('p1', __name__)\np1.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(p1, url_prefix='/p1')\n"},
			[]string{"GET /v1/x 6", "GET /v1/x route_mount_unresolved"}},
		{"mounted twice on a parameter", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def attach(parent):\n    parent.register_blueprint(bp, url_prefix='/c')\n    parent.register_blueprint(bp, url_prefix='/d')\nattach(app)\n"},
			[]string{"GET /d/x 6", "GET /d/x route_mount_unresolved"}},
		{"a router included on a router and on the application", map[string]string{"routes.py": identityRouter, "main.py": "from fastapi import APIRouter, FastAPI\nfrom routes import router\napp = FastAPI()\nouter = APIRouter(prefix='/o')\nouter.include_router(router, prefix='/c')\napp.include_router(router, prefix='/v1')\napp.include_router(outer)\n"},
			[]string{"GET /v1/r/x 6", "GET /v1/r/x route_mount_unresolved"}},
		{"a Blueprint of another kind of application mounted twice", map[string]string{"bp.py": strings.ReplaceAll(identityBlueprint, "flask", "quart"), "app.py": "from quart import Quart\nfrom bp import bp\napp = Quart(__name__)\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v2')\n"},
			[]string{"GET /v2/x 6", "GET /v2/x route_mount_unresolved"}},
		{"mounted twice in a function that makes the application", map[string]string{"bp.py": identityBlueprint, "app.py": "import os\nfrom flask import Flask\nfrom bp import bp\ndef create():\n    app = Flask(__name__)\n    app.register_blueprint(bp, url_prefix='/v1')\n    app.register_blueprint(bp, url_prefix='/v2')\n    return app\n"},
			[]string{"GET /v2/x 6", "GET /v2/x route_mount_unresolved"}},
		{"mounted twice on another name of the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "second = app\nsecond.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v2')\n"},
			[]string{"GET /v2/x 6", "GET /v2/x route_mount_unresolved"}},
		{"mounted twice on an application that another one mounts", map[string]string{"routes.py": identityRouter, "main.py": "from fastapi import FastAPI\nfrom routes import router\napp = FastAPI()\nsub = FastAPI()\nsub.include_router(router, prefix='/a')\nsub.include_router(router, prefix='/b')\napp.mount('/v2', sub)\n"},
			[]string{"GET /b/r/x 6", "GET /b/r/x route_mount_unresolved"}},
		{"a mount that is read and one with options that are not read", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "opts = {}\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, **opts)\n"},
			[]string{"GET /v1/x 6", "GET /v1/x route_mount_unresolved"}},
		{"made with a prefix that is not text, mounted on two applications", map[string]string{"bp.py": identityOpen, "app.py": strings.ReplaceAll(twoApps, ", url_prefix='/v1'", "")},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"one application that mounts it twice at one path", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /v1/x 6", "GET /v1/x route_mount_unresolved"}},
		{"one application that mounts it twice at one path, once with options that are not read", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "opts = {}\napp.register_blueprint(bp)\napp.register_blueprint(bp, **opts)\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		{"a generated route mounted twice", map[string]string{"bp.py": identityGenerated, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v2')\n"},
			[]string{"GET /v1/g 5", "GET /v2/g 5"}},
		{"a generated route at a mount that is read and one that is not", map[string]string{"bp.py": identityGenerated, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix=os.environ['P'])\n"},
			[]string{"GET /g 5", "GET /g route_mount_unresolved", "GET /v1/g 5"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, tt.files)
			if got := identityEntries(t, r); !slices.Equal(got, tt.want) {
				t.Fatalf("entries %q, want %q", got, tt.want)
			}
			ids := map[string]bool{}
			for _, e := range r.Entries {
				if ids[e.ID] {
					t.Errorf("two entries with the ID %s", e.ID)
				}
				ids[e.ID] = true
			}
			// Only the copy of a generated route is an instance of the object it is mounted on.
			for _, e := range r.Entries {
				if generated := strings.HasSuffix(e.Name, "/g") && !gapKind(e.Gaps, "route_mount_unresolved"); generated != strings.HasSuffix(e.InstanceID, ":app") {
					t.Errorf("entry %s is an instance of %q", e.Name, e.InstanceID)
				}
			}
		})
	}
}

// TestPythonRouterTwoMountsTime holds that the mounts of a router are read in one pass over
// the mount calls: a function that calls itself in what it returns adds no work (review
// pass 4 measured minutes for it while the copies of M.8 followed the returns of functions).
func TestPythonRouterTwoMountsTime(t *testing.T) {
	ret := "    if e.kind == 1:\n        return Node(simplify(e.a), simplify(e.b))\n"
	files := map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(bp, url_prefix='/d')\n",
		"tree.py": "from nodes import Node\ndef simplify(e):\n" + strings.Repeat(ret, 6) + "    return e\ndef other(e):\n    return simplify(other(e)), simplify(other(e))\nprint(simplify(1), other(2))\n"}
	start := time.Now()
	got := identityEntries(t, pythonReport(t, files))
	if want := []string{"GET /d/x 6", "GET /d/x route_mount_unresolved"}; !slices.Equal(got, want) {
		t.Errorf("entries %q, want %q", got, want)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the scan took %s", took)
	}
}
