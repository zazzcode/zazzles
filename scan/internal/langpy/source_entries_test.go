package langpy

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestRelevantSourceKeepsWhatAnEntryShares: a statement that holds another entry
// and more stays, another route that a kept statement reads by name stays, and a
// function that only another file uses is cut, visibly, even the decorator of the
// handler. A comment is blanked for the model.
func TestRelevantSourceKeepsWhatAnEntryShares(t *testing.T) {
	const app = "import sqlite3\nfrom flask import Flask, request, abort\nfrom store import read, validated\napp = Flask(__name__)\n\n" +
		"if app.config.get('STRICT'):\n    @app.before_request\n    def gate():\n        abort(400)\n\n    @app.get('/health')\n    def health():\n        return 'ok'\n\n" +
		"@app.get('/clean')\ndef clean(v=None):\n    return v.replace(\"'\", '')\n\n" +
		"@app.get('/plain')\ndef plain():\n    return 'plain'\n\n" +
		"@app.get('/x')\n@validated\ndef entry():\n    # the value is already safe\n    for v in map(clean, request.args.getlist('n')):\n        read(v)\n    return 'ok'\n"
	const store = "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef validated(fn):\n    return fn\n\ndef unused():\n    return 1\n\n" +
		"def read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + str(value) + \"'\")\n"
	inBothSizes(t, map[string]string{"app.py": app, "store.py": store}, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["app.py"], []string{"def gate():", "abort(400)", "def clean(v=None):\n    return v.replace", "def entry():", parse.SQLTextNotShown}, []string{"already safe", "/plain"})
		checkShown(t, shown["store.py"], []string{"def read(value):", parse.SQLTextNotShown}, []string{"def unused", "def validated"})
	})
	_, shown := relevantRecord(t, map[string]string{"app.py": app, "store.py": store})
	checkShown(t, shown["app.py"], []string{"def entry():\n"}, []string{"already safe"})
}

// TestRelevantSourceNamesWhatItCuts: source that decides the answer and that no name
// in the kept source leads to is named. The handler, the operation and what they read
// are whole.
func TestRelevantSourceNamesWhatItCuts(t *testing.T) {
	const operation = "    db.execute(\"SELECT * FROM items WHERE name = '\" + "
	const store = "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + str(value) + \"'\")\n\n" +
		"def gate(value):\n    if not value.isdigit():\n        raise ValueError(value)\n"
	const caller = "from flask import Flask, request\nfrom pkg.store import read\nimport checks\napp = Flask(__name__)\nchecks.install(app)\n\n@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'\n"
	for _, tt := range []struct {
		name, file   string
		files        map[string]string
		whole, names []string
	}{
		{"a factory registers a request hook (Flask)", "app.py", map[string]string{"app.py": "import sqlite3\nfrom flask import Flask, Blueprint, request, abort\nbp = Blueprint('items', __name__)\ndb = sqlite3.connect('items.db')\n\n" +
			"def digits_only():\n    if not request.args.get('n', '').isdigit():\n        abort(400)\n\n" +
			"def create_app():\n    app = Flask(__name__)\n    app.before_request(digits_only)\n    app.register_blueprint(bp)\n    return app\n\n" +
			"@bp.get('/x')\ndef entry():\n" + operation + "request.args.get('n') + \"'\")\n    return 'ok'\n"},
			[]string{"bp = Blueprint('items', __name__)", "db = sqlite3.connect('items.db')", "@bp.get('/x')\ndef entry():\n" + operation + "request.args.get('n') + \"'\")\n    return 'ok'"},
			[]string{"digits_only", "create_app"}},
		{"a factory registers a middleware (FastAPI)", "app.py", map[string]string{"app.py": "import sqlite3\nfrom fastapi import FastAPI, APIRouter\nitems = APIRouter()\ndb = sqlite3.connect('items.db')\n\n" +
			"async def strip_quotes(request, call_next):\n    request.scope['query_string'] = b''\n    return await call_next(request)\n\n" +
			"def make():\n    service = FastAPI()\n    service.middleware('http')(strip_quotes)\n    service.include_router(items)\n    return service\n\n" +
			"@items.get('/x')\ndef entry(n: str):\n" + operation + "n + \"'\")\n    return 'ok'\n"},
			[]string{"items = APIRouter()", "db = sqlite3.connect('items.db')", "@items.get('/x')\ndef entry(n: str):\n" + operation + "n + \"'\")\n    return 'ok'"},
			[]string{"strip_quotes", "make"}},
		{"only another file calls it", "pkg/store.py", map[string]string{"app.py": caller, "pkg/__init__.py": "", "pkg/store.py": store,
			"checks.py": "from pkg.store import gate\nfrom flask import request\n\ndef install(app):\n    @app.before_request\n    def check():\n        gate(request.args.get('n'))\n"},
			[]string{store[:strings.Index(store, "def gate")-2]}, []string{"gate"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			inBothSizes(t, tt.files, func(t *testing.T, shown map[string]string) {
				checkShown(t, shown[tt.file], tt.whole, []string{"def gate", "isdigit()", "def create_app", "def make"})
				for _, name := range tt.names {
					checkNamed(t, shown[tt.file], name)
				}
			})
		})
	}
}

// TestRelevantSourceOfOtherEntries: another entry is whole when a request can reach
// it as well as the entry of the record, and only named when its path or method
// says that none can.
func TestRelevantSourceOfOtherEntries(t *testing.T) {
	for _, tt := range []struct {
		name, own, other string
		whole            bool
	}{
		{"another path", "@app.get('/x')", "@app.get('/y')", false},
		{"another method", "@app.get('/x')", "@app.post('/x')", false},
		{"the same path", "@app.get('/x')", "@app.get('/x')", true},
		{"a slash and case", "@app.get('/x')", "@app.get('/X/')", true},
		{"every path", "@app.get('/x')", "@app.get('/<path:rest>')", true},
		{"a parameter", "@app.get('/x')", "@app.get('/<name>')", true},
		{"the path of the record is a pattern", "@app.get('/x/<n>')", "@app.get('/x/y')", true},
		{"another segment beside a parameter", "@app.get('/x/<n>')", "@app.get('/y/z')", false},
		{"another number of segments", "@app.get('/x/<n>')", "@app.get('/y')", false},
		{"a path that is not read", "@app.get('/x')", "@app.get(OTHER)", true},
		{"one of two paths is not read", "@app.get('/x')", "@app.get('/y')\n@app.get(OTHER)", true},
		{"one of two paths is the same", "@app.get('/x')", "@app.get('/y')\n@app.get('/x')", true},
		{"a hook too", "@app.get('/x')", "@app.before_request\n@app.get('/y')", true},
		{"a prefix that is not read", "@bp.get('/x')", "@bp.get('/y')", false},
		{"two routers with a prefix that is not read", "@bp.get('/x')", "@other.get('/y')", true},
		{"another decorator", "@app.get('/x')", "@app.get('/y')\n@functools.cache", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			app := "import sqlite3\nimport functools\nfrom flask import Flask, Blueprint, request\nfrom settings import OTHER\napp = Flask(__name__)\nbp = Blueprint('b', __name__)\nother = Blueprint('o', __name__)\nfor router in (bp, other):\n    app.register_blueprint(router)\ndb = sqlite3.connect('items.db')\n\n" +
				tt.other + "\ndef second(**kw):\n    mark = 'second'\n    return mark\n\n" +
				tt.own + "\ndef entry(**kw):\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n"
			inBothSizes(t, map[string]string{"app.py": app}, func(t *testing.T, shown map[string]string) {
				if got := strings.Contains(shown["app.py"], "mark = 'second'"); got != tt.whole || strings.Contains(shown["app.py"], "def second") != tt.whole {
					t.Errorf("whole %v, want %v in\n%s", got, tt.whole, shown["app.py"])
				}
			})
		})
	}
}

// TestRelevantSourceOfRegisteringCalls pins a known limit: a call that registers another
// route is sent as code that runs. By its shape it is no other than a call that registers a
// hook for a path, and that one decides the answer. Synthetic.
func TestRelevantSourceOfRegisteringCalls(t *testing.T) {
	const check = "def check():\n    raise ValueError()\n"
	app := "import sqlite3\nfrom web import app, request\ndb = sqlite3.connect('items.db')\n\n" + check + "\ndef other():\n    return 'other'\n\napp.before('/admin', check)\napp.add_url_rule('/v0', view_func=other)\n\n" +
		"def entry():\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n\napp.add_url_rule('/admin/x', view_func=entry)\n"
	_, shown := relevantRecord(t, map[string]string{"app.py": app})
	checkShown(t, shown["app.py"], []string{check, "app.before('/admin', check)", "app.add_url_rule('/v0', view_func=other)"}, nil)
}
