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
	identityGenerated = "import os\nfrom flask import Blueprint, request\nbp = Blueprint('bp', __name__)\ndef view():\n    os.system(request.args['c'])\ndef add(rule):\n    bp.add_url_rule(rule, rule, view)\nadd('/g')\n"
)

// identityEntries lists each entry with the lines of its records and the gaps that say
// that a part of its path is not read.
func identityEntries(t *testing.T, r *analysis.AnalysisReport) []string {
	t.Helper()
	out := entryRecords(t, r)
	for _, e := range r.Entries {
		for _, kind := range []string{"route_mount_unresolved", "dynamic_path"} {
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
		// Pins of today's behavior, for the follow-up.
		{"PIN: a Blueprint mounted on a Blueprint", map[string]string{"bp.py": identityBlueprint, "app.py": identityFlask + "parent = Blueprint('p', __name__)\nparent.register_blueprint(bp, url_prefix='/c')\napp.register_blueprint(parent, url_prefix='/p')\n"},
			[]string{"GET /c/x 6"}},
		{"PIN: an include below a path that is not text", map[string]string{
			"site/__init__.py": "", "shop/__init__.py": "",
			"site/urls.py":  "import os\nfrom django.urls import include, path\nurlpatterns = [path(os.environ['P'], include('shop.urls'))]\n",
			"shop/urls.py":  "from django.urls import path\nfrom shop import views\nurlpatterns = [path('find/<str:name>/', views.find)]\n",
			"shop/views.py": "import os\ndef find(request, name):\n    os.system(name)\n"},
			[]string{"ALL /find/<str:name>/ 3"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := identityEntries(t, pythonReport(t, tt.files))
			if !slices.Equal(got, tt.want) {
				t.Errorf("entries %q, want %q", got, tt.want)
			}
			if strings.HasPrefix(tt.name, "a ") && !strings.Contains(tt.name, "not text") && slices.ContainsFunc(got, func(e string) bool { return strings.HasPrefix(e, "GET /x ") }) != (tt.name == "a Blueprint mounted nowhere") {
				t.Errorf("an entry with the router's own path: %q", got)
			}
		})
	}
}
