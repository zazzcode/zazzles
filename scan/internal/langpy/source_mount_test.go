package langpy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestRelevantSourceOfTheMount: the file that mounts the router of the entry runs a hook
// first. The record has the mount as evidence when a call registers the route. For a
// decorated route it does not, and nothing of that file is sent: a known limit.
func TestRelevantSourceOfTheMount(t *testing.T) {
	const hook = "@app.before_request\ndef digits():\n    request.args = {'n': str(int(request.args['n']))}\n"
	const main = "from flask import Flask, request\nfrom items import bp\napp = Flask(__name__)\n\ndef unused():\n    pass\n\n" + hook + "\napp.register_blueprint(bp)\n"
	const view = "def view():\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n"
	const items = "import sqlite3\nfrom flask import Blueprint, request\nbp = Blueprint('b', __name__)\ndb = sqlite3.connect('items.db')\n\n"
	called := items + "def register(path):\n    @bp.get(path)\n    " + strings.ReplaceAll(strings.TrimSpace(view), "\n", "\n    ") + "\n\nregister('/x')\n"
	inBothSizes(t, map[string]string{"main.py": main, "items.py": called}, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["main.py"], []string{hook, "app.register_blueprint(bp)"}, []string{"def unused"})
		checkNamed(t, shown["main.py"], "unused")
	})
	if _, shown := relevantRecord(t, map[string]string{"main.py": main, "items.py": items + "@bp.get('/x')\n" + view}); shown["main.py"] != "" {
		t.Errorf("the known limit is gone; say so in the specification:\n%s", shown["main.py"])
	}
}

// TestRelevantSourceOfAMountInAFunction: of a function that mounts the router, the request
// has the first lines, what runs before the mount with what that reads, and the mount. The
// rest is named, and so is the function. A mount in a nested block leaves it whole.
// Synthetic. The scanner reads the mount of a file-level application only: for one that
// the function makes, see TestSourceOfAFactory.
func TestRelevantSourceOfAMountInAFunction(t *testing.T) {
	const imports = "from flask import Flask, request\nfrom items import bp\nfrom late import late\napp = Flask(__name__)\n\n" + factoryCheck
	const head = "def setup():\n"
	inBothSizes(t, map[string]string{"main.py": imports + head + factoryBefore + factoryUnused + factoryMount + factoryRest, "items.py": factoryItems}, func(t *testing.T, shown map[string]string) {
		checkFactory(t, shown["main.py"], head, "setup")
		checkShown(t, shown["main.py"], []string{"app = Flask(__name__)"}, nil)
	})
	nested := "    with app.app_context():\n    " + strings.ReplaceAll(strings.TrimSuffix(factoryMount, "\n"), "\n", "\n    ") + "\n"
	inBothSizes(t, map[string]string{"main.py": imports + head + factoryBefore + factoryUnused + nested + factoryRest, "items.py": factoryItems}, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["main.py"], []string{head + factoryBefore + factoryUnused + nested + factoryRest}, nil)
	})
}

// TestRelevantSourceOfAHookAfterTheMount pins a known limit: Flask runs a hook of the
// application for every request, also one that is registered after the mount, but of a
// function that mounts the router only what comes before the mount is sent. The request
// names the registration and the hook. Synthetic.
func TestRelevantSourceOfAHookAfterTheMount(t *testing.T) {
	const mount = "def setup():\n    app.register_blueprint(bp)\n"
	main := "from flask import Flask, request\nfrom items import bp\napp = Flask(__name__)\n\n" + factoryCheck + mount + "    app.before_request(check)\n"
	inBothSizes(t, map[string]string{"main.py": main, "items.py": factoryItems}, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["main.py"], []string{mount}, []string{"before_request", "def check", "raise ValueError()"})
		for _, name := range []string{"setup", "app.before_request(check)", "check"} {
			checkNamed(t, shown["main.py"], name)
		}
	})
}

// factoryItems is a blueprint whose route a call registers, so that the record has the
// mount as evidence.
const factoryItems = "import sqlite3\nfrom flask import Blueprint, request\nbp = Blueprint('b', __name__)\ndb = sqlite3.connect('items.db')\n\n" +
	"def register(path):\n    @bp.get(path)\n    def view():\n        db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n        return 'ok'\n\nregister('/x')\n"

const (
	factoryCheck  = "def check():\n    if not request.args.get('n'):\n        raise ValueError()\n\n"
	factoryBefore = "    def digits():\n        request.args = {'n': str(int(request.args['n']))}\n\n"
	factoryUnused = "    def unused():\n        return 1\n\n"
	factoryMount  = "    app.before_request(check)\n    app.before_request(digits)\n    app.register_blueprint(bp)\n"
	factoryRest   = "    app.after_request(late)\n    return app\n"
)

func checkFactory(t *testing.T, shown, head, name string) {
	t.Helper()
	checkShown(t, shown, []string{strings.TrimSpace(factoryCheck), head, strings.TrimSuffix(factoryBefore, "\n\n"), factoryMount},
		[]string{"unused", "return 1", "after_request", "return app", "import late", "A note"})
	for _, name := range []string{name, "unused", "app.after_request(late)", "return app", "late"} {
		checkNamed(t, shown, name)
	}
}

// TestSourceOfAFactory: the same for a factory that makes its application, the common form
// in Flask. The scanner does not keep the mount in it as evidence yet, so this test names
// the place.
func TestSourceOfAFactory(t *testing.T) {
	const head = "def create_app():\n"
	const made = "    app = Flask(__name__)\n"
	src := "from flask import Flask, request\nfrom items import bp\nfrom late import late\n\n" + factoryCheck + head + "    \"\"\"A note.\"\"\"\n" + made + factoryBefore + factoryUnused + factoryMount + factoryRest +
		"\ndef read(value):\n    db.execute(value)\n"
	set, err := newPythonSet(pythonFixture(t, map[string]string{"main.py": src}))
	if err != nil {
		t.Fatal(err)
	}
	defer set.close()
	at := func(text string) analysis.Span {
		from := strings.LastIndex(src, text)
		return analysis.Span{File: "main.py", StartByte: from, EndByte: from + len(text)}
	}
	use := analysis.CandidateUse{Sink: analysis.Evidence{Span: at("db.execute(value)")}, Context: []analysis.Evidence{{Kind: "mount_binding", Span: at("app.register_blueprint(bp)")}}}
	parse.AttachSQLTextSource(&use, nil, parse.EntryRoute{}, func(name string) (parse.SourceFile, bool) { return set.modules[name].sourceFile(), true })
	shown := relevantShown(t, use, map[string]string{"main.py": src})["main.py"]
	checkFactory(t, shown, head, "create_app")
	checkShown(t, shown, []string{made}, nil)
}

// TestRelevantSourceOfTheRegistration: the file that registers the route is sent when the
// handler is in another file, and a function around the registration is opened. A file
// that does not register the route is not sent. Synthetic.
func TestRelevantSourceOfTheRegistration(t *testing.T) {
	const flask = "import sqlite3\nfrom flask import request\ndb = sqlite3.connect('items.db')\n\ndef entry():\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n"
	const django = "from django.db import connection\n\ndef entry(request):\n    connection.cursor().execute(\"SELECT * FROM items WHERE name = '\" + request.GET.get('n') + \"'\")\n    return 'ok'\n"
	const hook = "@app.before_request\ndef digits():\n    request.args = {'n': str(int(request.args['n']))}\n"
	const unused = "\ndef unused():\n    return 1\n"
	for _, tt := range []struct {
		name, routes, view string
		want, not          []string
	}{
		{"a call at file level", "from flask import Flask, request\nfrom view import entry\napp = Flask(__name__)\n" + unused + "\n" + hook + "\napp.add_url_rule('/x', view_func=entry)\n", flask,
			[]string{hook, "app.add_url_rule('/x', view_func=entry)", "from view import entry"}, []string{"return 1"}},
		{"a call in a function", "from flask import Flask, request\nfrom view import entry\n\ndef make():\n    app = Flask(__name__)\n    app.before_request(digits)\n    app.add_url_rule('/x', view_func=entry)\n    return app\n\ndef digits():\n    request.args = {}\n" + unused, flask,
			[]string{"def make():\n    app = Flask(__name__)\n    app.before_request(digits)\n    app.add_url_rule('/x', view_func=entry)\n", "    request.args = {}"}, []string{"return 1", "return app"}},
		{"a wrapped view", "from django.urls import path\nfrom view import entry\nfrom checks import digits\n" + unused + "\nurlpatterns = [path('x/', digits(entry))]\n", django,
			[]string{"from checks import digits", "urlpatterns = [path('x/', digits(entry))]"}, []string{"return 1"}},
		{"a registration that is not read", "from registry import registry\nfrom view import entry\nregistry.before(check)\nregistry.add('x', entry)\n", flask,
			[]string{"registry.before(check)\nregistry.add('x', entry)"}, nil},
	} {
		inBothSizes(t, map[string]string{"routes.py": tt.routes, "view.py": tt.view, "other.py": "from flask import Flask\napp = Flask(__name__)\napp.before_request(print)\n"}, func(t *testing.T, shown map[string]string) {
			checkShown(t, shown["routes.py"], tt.want, tt.not)
			if shown["other.py"] != "" {
				t.Errorf("%s: a file that does not register the route:\n%s", tt.name, shown["other.py"])
			}
		})
	}
}

// TestRelevantSourceOfRoutesInAFunction: another route in an opened function is another
// entry, as at file level. It is named, so a request hook behind many of them stays, and
// one that the request can reach is sent. Synthetic.
func TestRelevantSourceOfRoutesInAFunction(t *testing.T) {
	const view = "import sqlite3\nfrom flask import request\ndb = sqlite3.connect('items.db')\n\ndef entry():\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n"
	const hook = "    @app.before_request\n    def digits():\n        request.args = {'n': str(int(request.args['n']))}\n"
	const wide, own = "    @app.get('/<path:rest>')\n    def wide(rest):\n        return 'wide'\n", "    app.add_url_rule('/x', view_func=entry)\n"
	const late = "    @app.get('/<any>')\n    def late(any):\n        return 'late'\n"
	routes := ""
	for i := range 20 {
		routes += fmt.Sprintf("    @app.get('/v%d')\n    def v%d():\n        return '%s'\n", i, i, strings.Repeat("x", 850))
	}
	u, shown := relevantRecord(t, map[string]string{"view.py": view, "main.py": "from flask import Flask, request\nfrom view import entry\n\ndef make():\n    app = Flask(__name__)\n" + routes + wide + hook + own + late + "    return app\n"})
	checkShown(t, shown["main.py"], []string{wide, hook, own}, []string{"xxx", "'late'"})
	for _, name := range []string{"v0", "v19", "late"} {
		checkNamed(t, shown["main.py"], name)
	}
	if got := notWhole(u); len(got) > 0 {
		t.Errorf("cut for size: %v", got)
	}
}
