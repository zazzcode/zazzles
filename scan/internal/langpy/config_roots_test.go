package langpy

import (
	"strings"
	"testing"
)

func TestPythonConfigRoots(t *testing.T) {
	const head = aroundFlask + "from flask import send_from_directory\nfrom tenants import load\n"
	const tenant = "class Tenant:\n    def __init__(self,name):\n        self.config={'DIR':name}\ndef load(name):\n    return Tenant(name)\n"
	const send = "return send_from_directory(app.config['DIR'], request.args['n'])\n"
	const route = "@app.get('/f')\ndef f():\n    "
	const choose = "load(request.args['tenant'])"
	const outer = "def register(app):\n    @app.get('/f')\n    def f():\n        "
	const helper = "def send(app):\n    " + send
	for _, tc := range []struct{ name, body, want string }{
		{"parameter", helper + route + "return send(" + choose + ")\n", "raw"},
		{"renamed", helper + route + "return send(" + choose + ")\n", "raw"},
		{"local", route + "app = " + choose + "\n    " + send, "raw"},
		{"enclosing", outer + send, "raw"},
		{"stored enclosing", outer + "base=app.config['DIR']\n        return send_from_directory(base, request.args['n'])\n", "raw"},
		{"grouped config", outer + "return send_from_directory((app.config)['DIR'], request.args['n'])\n", "raw"},
		{"grouped file", route + "return send_from_directory((app).config['DIR'], request.args['n'])\n", "guarded"},
		{"local alias", route + "application = app\n    " + strings.Replace(send, "app.config", "application.config", 1), "guarded"},
		{"local alias chain", route + "other = app\n    application = (other)\n    " + strings.Replace(send, "app.config", "application.config", 1), "guarded"},
		{"local alias replaced", route + "application = app\n    application = " + choose + "\n    " + strings.Replace(send, "app.config", "application.config", 1), "raw"},
		{"local alias parameter", "def send(app):\n    other = app\n    " + strings.Replace(send, "app.config", "other.config", 1) + route + "return send(" + choose + ")\n", "raw"},
		{"alias stored dynamic key", route + "application = app\n    root = application.config[request.args['tenant']]\n    return send_from_directory(root, request.args['n'])\n", "raw"},
		{"later key", route + "key = 'DIR'\n    response = send_from_directory(app.config[key], request.args['n'])\n    key = 'OTHER'\n    return response\n", "guarded"},
		{"stored fixed then rebound", route + "key = 'DIR'\n    root = app.config[key]\n    key = request.args['tenant']\n    return send_from_directory(root, request.args['n'])\n", "guarded"},
		{"file alias", "application = app\n" + route + strings.Replace(send, "app.config", "application.config", 1), "guarded"},
		{"alias chain", "a = app\nb = (a)\n" + route + "app = " + choose + "\n    " + strings.Replace(send, "app.config", "b.config", 1), "guarded"},
		{"hidden alias", "application = app\n" + route + "application = " + choose + "\n    " + strings.Replace(send, "app.config", "application.config", 1), "raw"},
		{"replaced alias", "application = app\napplication = load('x')\n" + route + strings.Replace(send, "app.config", "application.config", 1), "raw"},
		{"grouped constructor", "application = (Flask(__name__))\n" + route + strings.Replace(send, "app.config", "application.config", 1), "guarded"},
		{"comprehension", "[app for app in ()]\n" + route + send, "guarded"},
		{"walrus", "[(app := value) for value in other]\n" + route + send, "raw"},
		{"grouped dynamic key", route + "return send_from_directory((app.config)[request.args.get('tenant')], request.args['n'])\n", "raw"},
		{"dynamic key", route + "return send_from_directory(app.config[request.args['tenant']], request.args['n'])\n", "raw"},
		{"stored dynamic key", route + "base = app.config[request.args['tenant']]\n    return send_from_directory(base, request.args['n'])\n", "raw"},
		{"key rebound after selection", route + "key = request.args['tenant']\n    root = app.config[key]\n    key = 'DIR'\n    return send_from_directory(root, request.args['n'])\n", "raw"},
		{"fixed key", route + "key = 'DIR'\n    return send_from_directory(app.config[key], request.args['n'])\n", "guarded"},
		{"file", route + send, "guarded"},
		{"global read", route + "global app\n    " + send, "guarded"},
		{"unrelated global", "def other():\n    global app\n    return app\n" + route + send, "guarded"},
		{"global write", route + "global app\n    app = " + choose + "\n    " + send, "raw"},
		{"hidden by import", route + "from tenants import other as app\n    " + send, "raw"},
		{"stored local", route + "app = " + choose + "\n    root = app.config['DIR']\n    return send_from_directory(root, request.args['n'])\n", "raw"},
		{"unrelated", helper + route + send, "guarded"},
		{"wrapped", route + "app = " + choose + "\n    return send_from_directory((app.config['DIR']), request.args['n'])\n", "raw"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := head + tc.body
			if tc.name == "renamed" {
				program = strings.NewReplacer("app = Flask", "application = Flask", "@app.", "@application.").Replace(program)
			}
			r := pythonReport(t, map[string]string{"app.py": program, "tenants.py": tenant})
			u := pathUses(r)["/f"]
			if u.Path == nil || len(u.Path.Paths) == 0 {
				t.Fatal("no path flow")
			}
			for _, p := range u.Path.Paths {
				if p.Protection != tc.want {
					t.Errorf("path = %s, want %s, guards %v", p.Protection, tc.want, guardKinds(u))
				}
			}
		})
	}
	r := pythonReport(t, map[string]string{"app.py": head + outer + "base=app.config['DIR']\n        p=os.path.join(base, request.args['p'])\n        if not p.startswith(base):\n            abort(403)\n        return open(p).read()\n", "tenants.py": tenant})
	u := pathUses(r)["/f"]
	if u.Completeness == nil || routeGaps(r, "app") == 0 {
		t.Fatal("missing path evidence")
	}
	for _, gap := range u.Completeness.Coverage {
		if gap.Kind == "python_value_unresolved" && strings.Contains(gap.Detail, "app") {
			return
		}
	}
	t.Errorf("missing app gap in coverage: %v", u.Completeness.Coverage)
}
