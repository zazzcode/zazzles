package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A Blueprint and a router with one route each, in their own files.
const (
	identityBlueprint = "import os\nfrom flask import Blueprint, request\nbp = Blueprint('bp', __name__)\n@bp.get('/x')\ndef x():\n    os.system(request.args['c'])\n"
	identityRouter    = "import os\nfrom fastapi import APIRouter\nrouter = APIRouter(prefix='/r')\n@router.get('/x')\ndef x(c: str):\n    os.system(c)\n"
	identityFlask     = "import os\nfrom flask import Flask, Blueprint\nfrom bp import bp\napp = Flask(__name__)\n"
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

// TestPythonRouterTwoMounts holds M.8: a router with two or more mounts whose prefix is read
// gives one entry per mount, each with the records of its handler and none with the gap; a
// mount that is not read still gives the gap, on one more entry with the path that is known.
// Each copy has the instance and ID suffix of the object it is mounted on, as generated
// routes have, so two applications that mount it at one path give two entries.
func TestPythonRouterTwoMounts(t *testing.T) {
	twoApps := "import os\nfrom flask import Flask\nfrom bp import bp\nfirst = Flask(__name__)\nsecond = Flask(__name__)\nfirst.register_blueprint(bp, url_prefix='/v1')\nsecond.register_blueprint(bp, url_prefix='/v1')\n"
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"a Blueprint mounted twice", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v2')\n"},
			[]string{"GET /v1/x 6", "GET /v2/x 6"}},
		{"a router included twice", map[string]string{"routes.py": identityRouter, "main.py": "from fastapi import FastAPI\nfrom routes import router\napp = FastAPI()\napp.include_router(router, prefix='/v1')\napp.include_router(router)\n"},
			[]string{"GET /r/x 6", "GET /v1/r/x 6"}},
		{"two applications that mount it at one path", map[string]string{"bp.py": identityBlueprint, "app.py": twoApps},
			[]string{"GET /v1/x 6", "GET /v1/x 6"}},
		{"a mount that is read and one that is not", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix=os.environ['P'])\n"},
			[]string{"GET /v1/x 6", "GET /x 6", "GET /x route_mount_unresolved"}},
		{"two mounts that are not read", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix=os.environ['P'])\napp.register_blueprint(bp, url_prefix=os.environ['Q'])\n"},
			[]string{"GET /x 6", "GET /x route_mount_unresolved"}},
		// A mount on a router is not wholly read: the outer prefix is not joined, so it keeps the gap.
		{"mounted on two routers", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "p1 = Blueprint('p1', __name__)\np2 = Blueprint('p2', __name__)\np1.register_blueprint(bp, url_prefix='/c')\np2.register_blueprint(bp, url_prefix='/d')\napp.register_blueprint(p1, url_prefix='/p1')\napp.register_blueprint(p2, url_prefix='/p2')\n"},
			[]string{"GET /d/x 6", "GET /d/x route_mount_unresolved"}},
		{"mounted on a router and on the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "p1 = Blueprint('p1', __name__)\np1.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(p1, url_prefix='/p1')\n"},
			[]string{"GET /c/x 6", "GET /c/x route_mount_unresolved", "GET /v1/x 6"}},
		// Only a mount on an object that is known as an application gives a copy without the
		// gap. Any other object can be a router with a prefix of its own, however it is made.
		{"mounted on a router of a class of the project and on the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "class Mine(Blueprint):\n    pass\nparent = Mine('p', __name__)\nparent.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(parent, url_prefix='/p')\n"},
			[]string{"GET /c/x 6", "GET /c/x route_mount_unresolved", "GET /v1/x 6"}},
		{"mounted on a router that a function returns and on the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def make():\n    return Blueprint('p', __name__)\nparent = make()\nparent.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(parent, url_prefix='/p')\n"},
			[]string{"GET /c/x 6", "GET /c/x route_mount_unresolved", "GET /v1/x 6"}},
		{"mounted on a router that a class holds and on the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "class Site:\n    parent = Blueprint('p', __name__)\nSite.parent.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(Site.parent, url_prefix='/p')\n"},
			[]string{"GET /c/x 6", "GET /c/x route_mount_unresolved", "GET /v1/x 6"}},
		{"mounted on a router that an object of another package holds and on the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "from other import site\nsite.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /c/x 6", "GET /c/x route_mount_unresolved", "GET /v1/x 6"}},
		{"mounted twice on a parameter", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def attach(parent):\n    parent.register_blueprint(bp, url_prefix='/c')\n    parent.register_blueprint(bp, url_prefix='/d')\nattach(app)\n"},
			[]string{"GET /d/x 6", "GET /d/x route_mount_unresolved"}},
		{"a router included on a router and on the application", map[string]string{"routes.py": identityRouter, "main.py": "from fastapi import APIRouter, FastAPI\nfrom routes import router\napp = FastAPI()\nouter = APIRouter(prefix='/o')\nouter.include_router(router, prefix='/c')\napp.include_router(router, prefix='/v1')\napp.include_router(outer)\n"},
			[]string{"GET /c/r/x 6", "GET /c/r/x route_mount_unresolved", "GET /v1/r/x 6"}},
		{"a Blueprint of another kind of application mounted twice", map[string]string{"bp.py": strings.ReplaceAll(identityBlueprint, "flask", "quart"), "app.py": "from quart import Quart\nfrom bp import bp\napp = Quart(__name__)\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v2')\n"},
			[]string{"GET /v1/x 6", "GET /v2/x 6"}},
		// An application that a function makes is known in that function: the object of a
		// mount is read where the mount stands (TestPythonMountOwner).
		{"mounted twice in a function that makes the application", map[string]string{"bp.py": identityBlueprint, "app.py": "import os\nfrom flask import Flask\nfrom bp import bp\ndef create():\n    app = Flask(__name__)\n    app.register_blueprint(bp, url_prefix='/v1')\n    app.register_blueprint(bp, url_prefix='/v2')\n    return app\n"},
			[]string{"GET /v1/x 6", "GET /v2/x 6"}},
		{"mounted twice on another name of the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "second = app\nsecond.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v2')\n"},
			[]string{"GET /v1/x 6", "GET /v2/x 6"}},
		{"a mount that is read and one with options that are not read", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "opts = {}\napp.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, **opts)\n"},
			[]string{"GET /v1/x 6", "GET /x 6", "GET /x route_mount_unresolved"}},
		{"made with a prefix that is not text, mounted on two applications", map[string]string{"bp.py": identityOpen, "app.py": strings.ReplaceAll(twoApps, ", url_prefix='/v1'", "")},
			[]string{"GET /x 6", "GET /x 6", "GET /x route_mount_unresolved", "GET /x route_mount_unresolved"}},
		{"one application that mounts it twice at one path", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "app.register_blueprint(bp, url_prefix='/v1')\napp.register_blueprint(bp, url_prefix='/v1')\n"},
			[]string{"GET /v1/x 6"}},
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
			// Each entry of a mount that is read is an instance of the object it is mounted on.
			for _, e := range r.Entries {
				// A name of a function has the place where the object is made behind it.
				instance, _, _ := strings.Cut(e.InstanceID, "@")
				if !gapKind(e.Gaps, "route_mount_unresolved") && !strings.HasSuffix(instance, ":app") && !strings.HasSuffix(instance, ":first") && !strings.HasSuffix(instance, ":second") {
					t.Errorf("entry %s is an instance of %s", e.Name, e.InstanceID)
				}
			}
		})
	}
}

// TestPythonMountOwner holds the one rule of review pass 3 for the copies of M.8: the object
// that a mount is made on is read in the scope of the mount, and an application counts as
// the outermost object only when no call that is not read has it together with a second
// object that holds routes. Every other mount keeps the base's one entry with the gap.
func TestPythonMountOwner(t *testing.T) {
	const twice = "    app.register_blueprint(bp, url_prefix='/c')\n    app.register_blueprint(bp, url_prefix='/d')\n"
	const fast = "from fastapi import FastAPI\nfrom routes import router\napp = FastAPI()\n"
	const dispatcher = "from werkzeug.middleware.dispatcher import DispatcherMiddleware\n"
	gap := []string{"GET /d/x 6", "GET /d/x route_mount_unresolved"}
	copies := []string{"GET /c/x 6", "GET /d/x 6"}
	top := strings.ReplaceAll(twice, "    ", "")
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		// The scope of the mount.
		{"on a parameter with the name of an application of the file", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def attach(app):\n" + twice + "parent = Blueprint('p', __name__)\nattach(parent)\napp.register_blueprint(parent, url_prefix='/p')\n"}, gap},
		{"on a parameter of a function around the function of the mount", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def outer(app):\n    def attach():\n    " + strings.ReplaceAll(twice, "\n    ", "\n        ") + "\n    attach()\nouter(Blueprint('p', __name__))\n"}, gap},
		{"on a parameter of a lambda", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "attach = lambda app: (app.register_blueprint(bp, url_prefix='/c'), app.register_blueprint(bp, url_prefix='/d'))\nattach(Blueprint('p', __name__))\n"}, gap},
		{"on a local name made as a router, with the name of an application of the file", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def build():\n    app = Blueprint('p', __name__)\n" + twice + "    return app\n"}, gap},
		{"on a local name that is assigned twice", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def build(other):\n    app = Flask(__name__)\n    app = other\n" + twice}, gap},
		{"on a local name that a loop gives its value", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def build(parents):\n    for app in parents:\n    " + strings.ReplaceAll(twice, "\n    ", "\n        ") + "\n"}, gap},
		{"on a local name that a with statement gives its value", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def build(make):\n    with make() as app:\n    " + strings.ReplaceAll(twice, "\n    ", "\n        ") + "\n"}, gap},
		{"on a member of a parameter", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "class Site:\n    def build(self):\n" + strings.ReplaceAll(twice, "app.", "self.app.")}, gap},
		{"on a member of a local name that is made as an application", map[string]string{"bp.py": identityBlueprint, "app.py": "from flask import Flask\nfrom bp import bp\ndef build():\n    app = Flask(__name__)\n" + strings.ReplaceAll(twice, "app.", "app.inner.")}, gap},
		{"on a name of a class body, with the name of an application of the file", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "class Site:\n    app = Blueprint('p', __name__)\n" + twice}, gap},
		{"on an application of the file, inside a function", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def build():\n" + twice}, copies},
		{"on an imported application, inside a function", map[string]string{"bp.py": identityBlueprint, "core.py": "from flask import Flask\napp = Flask(__name__)\n", "app.py": "from core import app\nfrom bp import bp\ndef build():\n" + twice}, copies},
		// An application that a function makes is known where it is made.
		{"on an application that the function makes", map[string]string{"bp.py": identityBlueprint, "app.py": "from flask import Flask\nfrom bp import bp\ndef create_app():\n    app = Flask(__name__)\n" + twice + "    return app\n"}, copies},
		{"on an application that the function makes, beside an application of the file with that name", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "def create_app():\n    app = Flask(__name__)\n" + twice + "    return app\n"}, copies},
		{"on an application that the function makes, by another local name", map[string]string{"bp.py": identityBlueprint, "app.py": "from flask import Flask\nfrom bp import bp\ndef create_app():\n    made = Flask(__name__)\n    app = made\n" + twice + "    return app\n"}, copies},
		{"on an application of the function around the function of the mount", map[string]string{"bp.py": identityBlueprint, "app.py": "from flask import Flask\nfrom bp import bp\ndef create_app():\n    app = Flask(__name__)\n    def attach():\n    " + strings.ReplaceAll(twice, "\n    ", "\n        ") + "\n    attach()\n    return app\n"}, copies},
		{"two functions that each make an application and mount it at one path", map[string]string{"bp.py": identityBlueprint, "app.py": "from flask import Flask\nfrom bp import bp\ndef one():\n    app = Flask(__name__)\n" + twice + "    return app\ndef two():\n    app = Flask(__name__)\n" + twice + "    return app\n"},
			[]string{"GET /c/x 6", "GET /c/x 6", "GET /d/x 6", "GET /d/x 6"}},
		// An application that a call which is not read has together with a second object
		// that holds routes can be hung on it: its mounts keep the gap.
		{"on two applications that a third one mounts", map[string]string{"routes.py": identityRouter, "main.py": fast + "v1 = FastAPI()\nv2 = FastAPI()\nv1.include_router(router)\nv2.include_router(router)\napp.mount('/v1', v1)\napp.mount('/v2', v2)\n"},
			[]string{"GET /r/x 6", "GET /r/x route_mount_unresolved"}},
		{"on an application and on one that it mounts", map[string]string{"routes.py": identityRouter, "main.py": fast + "sub = FastAPI()\nsub.include_router(router, prefix='/a')\napp.include_router(router, prefix='/b')\napp.mount('/v2', sub)\n"},
			[]string{"GET /b/r/x 6", "GET /b/r/x route_mount_unresolved"}},
		{"on an application that a call of a package gets with a table of applications", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + dispatcher + "admin = Flask(__name__)\nadmin.register_blueprint(bp, url_prefix='/c')\nadmin.register_blueprint(bp, url_prefix='/d')\napp.wsgi_app = DispatcherMiddleware(app.wsgi_app, {'/admin': admin})\n"}, gap},
		{"on an application wrapped in a call inside the arguments", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "from fastapi import FastAPI\nfrom wrap import Wrapped\n" + top + "site = FastAPI()\nsite.mount('/old', Wrapped(app))\n"}, gap},
		{"on an application that is the object the call is made on", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + top + "front = Flask(__name__)\napp.attach_to(front)\n"}, gap},
		{"on an application handed over by another name", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + dispatcher + top + "front = Flask(__name__)\ninner = app\nboth = DispatcherMiddleware(front, {'/in': inner})\n"}, gap},
		{"on an application handed over in another file", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + top, "wsgi.py": dispatcher + "from flask import Flask\nfrom app import app\nfront = Flask(__name__)\nboth = DispatcherMiddleware(front, {'/in': app})\n"}, gap},
		{"on an application that a function makes and another call hangs below a path", map[string]string{"bp.py": identityBlueprint, "app.py": dispatcher + "from flask import Flask\nfrom bp import bp\ndef create_api():\n    app = Flask(__name__)\n" + twice + "    return app\nfront = Flask(__name__)\nboth = DispatcherMiddleware(front, {'/api': create_api()})\n"}, gap},
		{"on an application that a function makes and a name for its result is handed over", map[string]string{"bp.py": identityBlueprint, "app.py": dispatcher + "from flask import Flask\nfrom bp import bp\ndef create_api():\n    app = Flask(__name__)\n" + twice + "    return app\nfront = Flask(__name__)\napi = create_api()\nboth = DispatcherMiddleware(front, {'/api': api})\n"}, gap},
		{"on an application handed over inside the function that makes it", map[string]string{"bp.py": identityBlueprint, "app.py": dispatcher + "from flask import Flask\nfrom bp import bp\ndef create(front):\n    app = Flask(__name__)\n" + twice + "    admin = Flask(__name__)\n    return DispatcherMiddleware(app, {'/admin': admin})\n"}, gap},
		{"on an application in a table that a name stands for", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + dispatcher + top + "front = Flask(__name__)\nmounts = {'/a': app}\nboth = DispatcherMiddleware(front, mounts)\n"}, gap},
		{"on an application that a function returns beside another value", map[string]string{"bp.py": identityBlueprint, "app.py": dispatcher + "from flask import Flask\nfrom bp import bp\ndef create():\n    app = Flask(__name__)\n" + twice + "    return app, 1\nfront = Flask(__name__)\nboth = DispatcherMiddleware(front, create())\n"}, gap},
		{"on an application handed over in a method of a class that has a name like it", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + dispatcher + top + "front = Flask(__name__)\nclass Site:\n    app = Blueprint('p', __name__)\n    def both(self):\n        return DispatcherMiddleware(front, {'/a': app})\n"}, gap},
		// No method name says which object is hung on which: an object with routes of its own
		// that is set up with the application counts too, and a function of the project.
		{"on an application that an object with routes of its own is set up with", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "from flask_restx import Api\napi = Api()\n" + top + "api.init_app(app)\n"}, gap},
		{"on an application that a function of the project gets with a router", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + top + "def reg(a, b):\n    a.register_blueprint(b)\nother = Blueprint('o', __name__)\nreg(app, other)\n"}, gap},
		{"on a name that the function takes from the file with global", map[string]string{"bp.py": identityBlueprint, "app.py": "from flask import Flask\nfrom bp import bp\ndef create():\n    global app\n    app = Flask(__name__)\n" + twice}, gap},
		// One object alone hangs the application on nothing of the project.
		{"an application that a function makes and a file of its own runs", map[string]string{"bp.py": identityBlueprint, "app.py": "from flask import Flask\nfrom bp import bp\ndef create_app():\n    app: Flask = Flask(__name__)\n" + twice + "    app.config['X'] = 1\n    return app\n", "wsgi.py": "from app import create_app\napp = create_app()\napp.run()\n"}, copies},
		{"an application that an object without routes of its own is made with", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "from flask_restx import Api\n" + top + "api = Api(app)\n"}, copies},
		{"an application handed alone to calls of packages", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "import uvicorn\nfrom flask_cors import CORS\nfrom flask_migrate import Migrate\nfrom models import db\n" + top + "CORS(app)\nMigrate(app, db)\nuvicorn.run(app)\napp.run()\n"}, copies},
		{"an application handed with an object that is not made as one that holds routes", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "from other import site, mount\n" + top + "mount(site, app)\n"}, copies},
		{"a keyword that has the name of the application", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "from other import configure\n" + top + "front = Flask(__name__)\nconfigure(front, app='x')\n"}, copies},
		{"an application that stands only inside a function in the arguments", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "from other import later\n" + top + "front = Flask(__name__)\nlater(front, lambda: app)\n"}, copies},
		{"an application that a second application of the file never meets", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + top + "other = Flask(__name__)\nother.run()\napp.run()\n"}, copies},
		{"the read mounts of the application itself", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + top + "extra = Blueprint('e', __name__)\napp.register_blueprint(extra, url_prefix='/e')\n"}, copies},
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
		})
	}
}
