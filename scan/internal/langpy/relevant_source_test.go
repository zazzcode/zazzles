package langpy

import (
	"fmt"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The programs of this file are synthetic, except that TestPythonRelevantSourcePrograms
// reads the A1a program of the invocation measurement.

const relevantApp = "from flask import Flask, request\nfrom store import read\nimport unrelated\napp = Flask(__name__)\n\n@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'\n\n@app.get('/y')\ndef other_route():\n    return 'other'\n"

// padded adds functions that nothing reads and that read nothing.
func padded(src string) string {
	for i := range 9 {
		src += fmt.Sprintf("\ndef padding_%d():\n    return '%s'\n", i, strings.Repeat("x", 2000))
	}
	return src
}

// noPadding takes the names of the padding out of the line of names.
func noPadding(shown string) string {
	shown = regexp.MustCompile(`, padding_\d+`).ReplaceAllString(shown, "")
	return strings.ReplaceAll(shown, parse.SQLTextNotShown+"padding_0]\n", "")
}

// inBothSizes runs a record of the files as they are, and with each of the files
// padded to more than 16,000 bytes. Both show the same source.
func inBothSizes(t *testing.T, files map[string]string, check func(t *testing.T, shown map[string]string)) {
	t.Helper()
	var small map[string]string
	for _, size := range []string{"small", "large"} {
		t.Run(size, func(t *testing.T) {
			more := maps.Clone(files)
			if size == "large" {
				for file, src := range files {
					more[file] = padded(src)
				}
			}
			u, shown := relevantRecord(t, more)
			check(t, shown)
			if got := notWhole(u); len(got) > 0 {
				t.Errorf("cut for size: %v", got)
			}
			for file, text := range shown {
				shown[file] = noPadding(text)
			}
			if size == "small" {
				small = shown
			} else if !reflect.DeepEqual(small, shown) {
				t.Errorf("the size of the files decides:\n%v\n%v", small, shown)
			}
		})
	}
}

// notWhole lists the files whose source the record says was cut to fit.
func notWhole(u analysis.CandidateUse) (files []string) {
	for _, g := range u.Completeness.Coverage {
		if g.Kind == "evidence_omitted_for_size" {
			files = append(files, g.At.File)
		}
	}
	return files
}

// relevantRecord returns the one SQL text record of the files and what the model
// gets of its excerpts, by file. Each excerpt is checked against its file, and one holds
// the operation.
func relevantRecord(t *testing.T, files map[string]string) (analysis.CandidateUse, map[string]string) {
	t.Helper()
	u := sqlTextOfRoute(t, files)
	return u, relevantShown(t, u, files)
}

// sqlTextOfRoute returns the one SQL text record of the files. Where a route reaches a
// method of a class there are two, and the record of the method read on its own is left out.
func sqlTextOfRoute(t *testing.T, files map[string]string) analysis.CandidateUse {
	t.Helper()
	var all, reached []analysis.CandidateUse
	for _, uses := range sqlTextAnalyze(t, pythonFixture(t, files)) {
		for _, u := range uses {
			all = append(all, u)
			if !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "function_origin_unread" }) {
				reached = append(reached, u)
			}
		}
	}
	if len(all) > 1 {
		all = reached
	}
	if len(all) != 1 {
		t.Fatalf("%d records, want 1", len(all))
	}
	return all[0]
}

func relevantShown(t *testing.T, u analysis.CandidateUse, files map[string]string) map[string]string {
	t.Helper()
	shown, seen, held := map[string]string{}, map[analysis.Span]bool{}, false
	for _, e := range u.Context {
		if e.Kind != parse.SQLTextSourceExcerptKind {
			continue
		}
		if src := files[e.Span.File]; e.Text != src[e.Span.StartByte:e.Span.EndByte] || e.Span.StartLine != 1+strings.Count(src[:e.Span.StartByte], "\n") {
			t.Errorf("excerpt %+v is not its source", e.Span)
		}
		if seen[e.Span] {
			t.Errorf("excerpt %+v twice", e.Span)
		}
		seen[e.Span] = true
		held = held || e.Span.File == u.Sink.Span.File && e.Span.StartByte <= u.Sink.Span.StartByte && u.Sink.Span.EndByte <= e.Span.EndByte
		text := e.Text
		if e.ModelText != "" {
			text = e.ModelText
		}
		shown[e.Span.File] += text + "\n"
	}
	if !held {
		t.Errorf("no excerpt holds the operation at %+v", u.Sink.Span)
	}
	return shown
}

// checkNamed says that the line of names of a file has a name.
func checkNamed(t *testing.T, shown, name string) {
	t.Helper()
	_, names, _ := strings.Cut(shown, parse.SQLTextNotShown)
	if !slices.Contains(strings.Split(strings.TrimSuffix(names, "]\n"), ", "), name) {
		t.Errorf("%q is not named in\n%s", name, shown)
	}
}

// checkShown looks for want in all that is shown, and for not in the source only.
func checkShown(t *testing.T, shown string, want, not []string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(shown, s) {
			t.Errorf("not shown: %q in\n%s", s, shown)
		}
	}
	code, _, _ := strings.Cut(shown, parse.SQLTextNotShown)
	for _, s := range not {
		if strings.Contains(code, s) {
			t.Errorf("shown: %q in\n%s", s, shown)
		}
	}
}

func TestPythonRelevantSource(t *testing.T) {
	const query = "    return db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n"
	const setup = "import sqlite3\nimport json\ndb = sqlite3.connect('items.db')\n"
	for _, tt := range []struct {
		name, store string
		want, not   []string
	}{
		{"receiver two bindings deep", setup + "\ndef read(value):\n" + query, []string{"import sqlite3", "db = sqlite3", "def read(value):\n" + query}, nil},
		{"a helper called by name comes whole, a name in a string or comment does not",
			setup + "\ndef sanitize(value):\n    kept = value.strip()\n    return kept\n\ndef noted(value):\n    return value\n\ndef quoted(value):\n    return value\n\ndef read(value):\n    # see noted(value)\n    label = 'quoted'\n    value = sanitize(value)\n" + query,
			[]string{"def sanitize(value):\n    kept = value.strip()\n    return kept"}, []string{"def noted(value):", "def quoted(value):"}},
		{"a member or an argument name is no name of the file", setup + "\ndef execute(sql):\n    return sql\n\ndef flag(x):\n    return x\n\ndef read(value):\n    dict(flag=1)\n" + query, nil, []string{"def execute(sql):", "def flag(x):"}},
		{"a name bound twice", "import sqlite3\ndb = None\nother = 1\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n" + query, []string{"db = None", "db = sqlite3"}, nil},
		{"a parameter that shadows", setup + "value = 'module value'\n\ndef read(value):\n" + query, nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			inBothSizes(t, map[string]string{"app.py": relevantApp, "store.py": tt.store}, func(t *testing.T, shown map[string]string) {
				checkShown(t, shown["store.py"], tt.want, tt.not)
				checkShown(t, shown["app.py"], []string{"from flask import Flask, request\nfrom store import read", "app = Flask(__name__)", "@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'",
					parse.SQLTextNotShown}, []string{"other_route", "unrelated"})
			})
		})
	}
}

// TestPythonRelevantSourceOfTheHandler: the operation is in the handler. A name
// that the handler and the file import is shown twice, and a decorator that marks
// two handlers does not bring the other one.
func TestPythonRelevantSourceOfTheHandler(t *testing.T) {
	const handler = "@app.get('/x')\n@traced\ndef entry():\n    from other import clean\n    db.execute(\"SELECT * FROM items WHERE name = '\" + clean(request.args.get('n')) + \"'\")\n    return 'ok'\n"
	files := map[string]string{
		"app.py":   "import sqlite3\nfrom flask import Flask, request\nfrom store import clean\napp = Flask(__name__)\ndb = sqlite3.connect('items.db')\n\ndef traced(f):\n    return f\n\n@app.get('/y')\n@traced\ndef marked():\n    return 'other'\n\n" + handler,
		"store.py": "def clean(value):\n    return value\n", "other.py": "def clean(value):\n    return value\n"}
	inBothSizes(t, files, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["app.py"], []string{"from store import clean", handler, "def traced(f):\n    return f\n", "import sqlite3", "db = sqlite3", parse.SQLTextNotShown}, []string{"def marked"})
	})
}

func TestPythonRelevantSourceOfAMethod(t *testing.T) {
	const class = "class Entry(MethodView):\n    limit = 3\n\n    def get(self):\n        return db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n\n    def post(self):\n        return 'ok'\n"
	files := map[string]string{"app.py": "import sqlite3\nfrom flask import Flask, request\nfrom flask.views import MethodView\napp = Flask(__name__)\nunused = 1\ndb = sqlite3.connect('items.db')\n\n" + class + "\napp.add_url_rule('/x', view_func=Entry.as_view('x'))\n"}
	inBothSizes(t, files, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["app.py"], []string{class, "import sqlite3", "db = sqlite3", "import MethodView"}, nil)
	})
}

// TestPythonRelevantSourceFallback: without a selection the operation keeps the
// lines around it, with comments blanked, and the record says that the file was
// not sent whole. The operation is in a function and in a class statement.
func TestPythonRelevantSourceFallback(t *testing.T) {
	const pad, query = "    print('a line to make this statement larger than the limit')\n", "db.execute(\"SELECT * FROM items WHERE name = '\" + "
	app := "import sqlite3\nfrom flask import Flask, request\nfrom flask.views import MethodView\napp = Flask(__name__)\ndb = sqlite3.connect('items.db')\n\n"
	for name, files := range map[string]map[string]string{
		"store.py": {"app.py": relevantApp, "store.py": "import sqlite3\ndb = sqlite3.connect('items.db')\n\n# note one\ndef read(value):\n" + strings.Repeat(pad, 300) +
			"    # note two\n    return " + query + "value + \"'\")\n"},
		"app.py": {"app.py": app + "class Entry(MethodView):\n    def post(self):\n" + strings.Repeat("    "+pad, 300) +
			"        return 'ok'\n\n    # note one\n    def get(self):\n        # note two\n        return " + query + "request.args.get('n') + \"'\")\n\napp.add_url_rule('/x', view_func=Entry.as_view('x'))\n"},
	} {
		t.Run(name, func(t *testing.T) {
			u, shown := relevantRecord(t, files)
			want, _ := parse.SQLTextExcerptEvidence([]byte(files[name]), u.Sink.Span)
			if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
				return e.Kind == want.Kind && e.Span.File == name && e.Span.StartByte <= want.Span.StartByte && e.Span.EndByte >= want.Span.EndByte
			}) {
				t.Errorf("no window %+v", want.Span)
			}
			checkShown(t, shown[name], []string{"a line to make", query}, []string{"note one", "note two"})
			if got := notWhole(u); !slices.Equal(got, []string{name}) {
				t.Errorf("stated for %v", got)
			}
		})
	}
}

// TestPythonRelevantSourcePrograms: each record of the A1a program has the
// operation, the helper, the receiver setup and the driver import.
func TestPythonRelevantSourcePrograms(t *testing.T) {
	raw, err := os.ReadFile("../../cli/testdata/language-modules/A-py.txt")
	if err != nil {
		t.Fatal(err)
	}
	program, _, _ := strings.Cut(string(raw), "\n== A1b")
	_, program, _ = strings.Cut(program, "-- app.py --\n")
	app, store, ok := strings.Cut(program, "-- store.py --\n")
	if !ok {
		t.Fatal("unexpected program")
	}
	files := map[string]string{"app.py": app, "store.py": store + "\n"}
	records := 0
	for _, uses := range sqlTextAnalyze(t, pythonFixture(t, files)) {
		for _, u := range uses {
			if u.Sink.Span.File != "store.py" {
				continue
			}
			records++
			shown := relevantShown(t, u, files)
			checkShown(t, shown["store.py"], []string{"import sqlite3\ndb = sqlite3.connect('items.db')", "def read(value):\n    return db.execute("}, nil)
			checkShown(t, shown["app.py"], []string{"from store import read"}, nil)
		}
	}
	if records != 2 {
		t.Errorf("%d records, want 2", records)
	}
}

// TestRelevantSourceOutsideTheCalls: code that no call of the record leads to
// and that still decides what the operation gets. A receiver that a function
// assigns under a global statement, and a function that the application runs
// before every request, registered on the object of the route. Another route of
// the same object stays out.
func TestRelevantSourceOutsideTheCalls(t *testing.T) {
	const app = "import sqlite3\nfrom flask import Flask, request, abort\napp = Flask(__name__)\ndb = None\n\n" +
		"def unused():\n    return 1\n\n" +
		"def init():\n    global db\n    db = sqlite3.connect('items.db')\n\n" +
		"@app.before_request\ndef check():\n    if not request.args.get('n', '').isdigit():\n        abort(400)\n\n" +
		"@app.get('/other')\ndef other():\n    return 'other'\n\n" +
		"@app.get('/x')\ndef entry():\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n\n" +
		"@app.get('/later')\ndef later():\n    return 'later'\n\n" +
		"app.config['STRICT'] = True\n"
	inBothSizes(t, map[string]string{"app.py": app}, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["app.py"],
			[]string{"db = None", "global db", "db = sqlite3.connect('items.db')", "import sqlite3", "@app.before_request", "abort(400)", "app = Flask(__name__)", "def entry():", "app.config['STRICT'] = True", parse.SQLTextNotShown},
			[]string{"def unused", "/other", "/later"})
	})
}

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

// TestRelevantSourceQuotedType: a type in quotes brings its class as one without does.
func TestRelevantSourceQuotedType(t *testing.T) {
	const model = "class Item(BaseModel):\n    name: str\n\n    @validator('name')\n    def digits(cls, v):\n        return str(int(v))\n"
	for _, annotation := range []string{"Item", "'Item'", "\"Item\"", "Optional['Item']", "'Optional[Item]'"} {
		t.Run(annotation, func(t *testing.T) {
			app := "import sqlite3\nfrom typing import Optional\nfrom fastapi import FastAPI\nfrom pydantic import BaseModel, validator\napp = FastAPI()\ndb = sqlite3.connect('items.db')\n\n" +
				"class Other(BaseModel):\n    name: str\n\n" + model + "\n@app.post('/x')\ndef entry(name: str, item: " + annotation + " = None):\n    db.execute(\"SELECT * FROM items WHERE name = '\" + name + \"'\")\n    return 'ok'\n"
			inBothSizes(t, map[string]string{"app.py": app}, func(t *testing.T, shown map[string]string) {
				checkShown(t, shown["app.py"], []string{model}, []string{"class Other"})
				checkNamed(t, shown["app.py"], "Other")
			})
		})
	}
}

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

// TestRelevantSourceClassMembers: classes that share the names of their members, and
// nothing else, do not bring each other. The class of a method on the path and its base
// class are whole.
func TestRelevantSourceClassMembers(t *testing.T) {
	const base = "class Base:\n    def __init__(self):\n        self.kind = 'base'\n\n    def clean(self, value):\n        return value\n"
	const dao = "class Dao(Base):\n    limit = 3\n\n    def __init__(self):\n        self.kind = 'dao'\n\n    def read(self, value):\n        return db.execute(\"SELECT * FROM items WHERE name = '\" + self.clean(value) + \"'\")\n"
	store := "import sqlite3\ndb = sqlite3.connect('items.db')\n\n" + base + "\n" + dao + "\nclass Strict(Dao):\n    def clean(self, value):\n        return str(int(value))\n"
	for i := range 20 {
		store += fmt.Sprintf("\nclass Other%d:\n    limit = %d\n\n    def __init__(self):\n        self.kind = %d\n\n    def read(self, value):\n        return value\n", i, i, i)
	}
	app := strings.NewReplacer("import read", "import Dao", "    read(", "    Dao().read(").Replace(relevantApp)
	inBothSizes(t, map[string]string{"app.py": app, "store.py": store}, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["store.py"], []string{base, dao}, []string{"class Other", "class Strict"})
		checkNamed(t, shown["store.py"], "Strict")
		checkNamed(t, shown["store.py"], "Other19")
	})
	// The file that makes the object names the class, and so brings it.
	one := strings.Replace(store, "import sqlite3\n", "import sqlite3\nfrom flask import Flask, request\napp = Flask(__name__)\n", 1) +
		"\n@app.get('/x')\ndef entry():\n    Strict().read(request.args.get('n'))\n    return 'ok'\n"
	inBothSizes(t, map[string]string{"app.py": one}, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["app.py"], []string{base, dao, "class Strict(Dao):\n    def clean(self, value):\n        return str(int(value))"}, []string{"class Other"})
	})
}

// TestRelevantSourceThatRuns: a statement that calls something when the file is loaded
// is whole, also when it gives the result a name. One that only defines is named.
func TestRelevantSourceThatRuns(t *testing.T) {
	const digits = "def digits():\n    request.args = {'n': str(int(request.args['n']))}\n"
	for _, tt := range []struct {
		statement, name string // name: the statement is not shown
	}{
		{"hooked = app.before_request(digits)", ""},
		{"HOOKS = [app.before_request(digits)]", ""},
		{"class Setup:\n    app.before_request(digits)", ""},
		{"class Setup:\n    if app.debug:\n        hook = app.before_request(digits)", ""},
		{"hooks = app.before_request_funcs = {None: [digits]}", ""},
		{"HOOKS = [digits]", "HOOKS"},
		{"later = lambda: app.before_request(digits)", "later"},
		{"class Setup:\n    'a note'\n    count: int\n    hook = make(digits)\n\n    def run(self):\n        app.before_request(digits)", "Setup"},
	} {
		t.Run(tt.statement, func(t *testing.T) {
			app := "\"\"\"A note on the module.\"\"\"\nimport sqlite3\nfrom flask import Flask, request\napp = Flask(__name__)\ndb = sqlite3.connect('items.db')\n\n" + digits + "\n" + tt.statement + "\n\n" +
				"@app.get('/x')\ndef entry():\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n"
			inBothSizes(t, map[string]string{"app.py": app}, func(t *testing.T, shown map[string]string) {
				if strings.HasPrefix(shown["app.py"], " ") {
					t.Errorf("a blanked docstring is sent:\n%s", shown["app.py"])
				}
				if tt.name == "" {
					checkShown(t, shown["app.py"], []string{digits, tt.statement}, nil)
					return
				}
				checkShown(t, shown["app.py"], nil, []string{"def digits", tt.statement})
				checkNamed(t, shown["app.py"], "digits")
				checkNamed(t, shown["app.py"], tt.name)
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

// TestRelevantSourceLazyReceiver: functions that set the receiver when it is first
// used, one that the operation calls and one that nothing here calls.
func TestRelevantSourceLazyReceiver(t *testing.T) {
	const store = "import sqlite3\n_conn = None\n\ndef conn():\n    global _conn\n    if _conn is None:\n        _conn = sqlite3.connect('items.db')\n    return _conn\n\n" +
		"def start(path):\n    global _conn\n    _conn = sqlite3.connect(path)\n\ndef unused():\n    return 1\n\n" +
		"def read(value):\n    return conn().execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n"
	inBothSizes(t, map[string]string{"app.py": relevantApp, "store.py": store}, func(t *testing.T, shown map[string]string) {
		checkShown(t, shown["store.py"], []string{"_conn = None", "        _conn = sqlite3.connect('items.db')\n    return _conn", "    _conn = sqlite3.connect(path)"}, []string{"def unused"})
	})
}

// TestPythonSourceLimit: a file whose slice is too large loses the last of the other
// entries that the request can reach. The record says that it was cut.
func TestPythonSourceLimit(t *testing.T) {
	app := relevantApp
	for i := range 9 {
		app += fmt.Sprintf("\n@app.get('/<path:name>/%d')\ndef wide_%d(name):\n    # a note\n    return '%s'\n", i, i, strings.Repeat("x", 2000))
	}
	files := map[string]string{"app.py": app, "store.py": "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n"}
	u, shown := relevantRecord(t, files)
	checkShown(t, shown["app.py"], []string{"    read(request.args.get('n'))\n    return 'ok'", "def wide_0(name):\n"}, []string{"def wide_8", "a note"})
	checkNamed(t, shown["app.py"], "wide_8")
	if got := notWhole(u); !slices.Equal(got, []string{"app.py"}) {
		t.Errorf("stated for %v", got)
	}
}

// TestRelevantSourceCost: the source of a record costs no more than its own files.
// The bound is far above what it takes, so that a slow machine passes and a cost
// that grows with records, functions and files together does not.
func TestRelevantSourceCost(t *testing.T) {
	var app, store strings.Builder
	app.WriteString("import sqlite3\nfrom flask import Flask, request\nimport store\napp = Flask(__name__)\n")
	store.WriteString("import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n")
	for i := range 250 {
		fmt.Fprintf(&store, "\ndef other_%d(value):\n    kept = value.strip()\n    return other_%d(kept)\n", i, i+1)
	}
	for i := range 120 {
		fmt.Fprintf(&app, "\n@app.get('/r%d')\ndef route_%d():\n    store.read(request.args.get('n'))\n    return 'ok'\n", i, i)
	}
	files := map[string]string{"app.py": app.String(), "store.py": store.String()}
	for i := range 200 {
		files[fmt.Sprintf("other_%d.py", i)] = "import os\nimport store\nfrom store import read\n\ndef f(value):\n    return os.path.join(value)\n"
	}
	root := pythonFixture(t, files)
	start := time.Now()
	records := 0
	for _, uses := range sqlTextAnalyze(t, root) {
		records += len(uses)
	}
	took := time.Since(start)
	t.Logf("%d records of a store file with %d bytes in %v", records, store.Len(), took)
	if records != 120 || took > 20*time.Second {
		t.Errorf("%d records in %v", records, took)
	}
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

// TestRelevantSourceKeepsTheBodyOfAHook: when the limit cuts the file, what a request
// hook reads goes after the statements that follow the hook. Synthetic.
func TestRelevantSourceKeepsTheBodyOfAHook(t *testing.T) {
	const clean = "def clean(value):\n    return str(int(value))\n"
	const hook = "@app.before_request\ndef digits():\n    request.args = {'n': clean(request.args['n'])}\n"
	app := "import logging\nimport sqlite3\nfrom flask import Flask, request\napp = Flask(__name__)\nlog = logging.getLogger()\ndb = sqlite3.connect('items.db')\n\n" + clean + "\n" + hook + "\n"
	for i := range 300 {
		app += fmt.Sprintf("log.info('the value %d is a line that runs when the file is loaded')\n", i)
	}
	app += "\n@app.get('/x')\ndef entry():\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n"
	_, shown := relevantRecord(t, map[string]string{"app.py": app})
	checkShown(t, shown["app.py"], []string{clean, hook, "'the value 0 is"}, []string{"'the value 299 is"})
}

// TestRelevantSourceOfLargeEvidence: a function that is evidence of its own is in the
// request in any case, so it is not named as left out. It counts for the limit. This pins
// a known limit: with 17,000 bytes of functions on the path a request hook of the same file
// is cut. It is named, and the record has the gap. Synthetic.
func TestRelevantSourceOfLargeEvidence(t *testing.T) {
	const hook = "@app.before_request\ndef digits():\n    request.args = {'n': str(int(request.args['n']))}\n"
	for size, kept := range map[int]bool{15000: true, 17000: false} {
		body := "    '" + strings.Repeat("x", size/2) + "'\n"
		u, shown := relevantRecord(t, map[string]string{
			"app.py": "from flask import Flask, request\nfrom one import first\napp = Flask(__name__)\n\n" + hook + "\ndef middle(value):\n" + body + "    first(value)\n\n@app.get('/x')\ndef entry():\n" + body + "    middle(request.args.get('n'))\n    return 'ok'\n",
			"one.py": "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef unused():\n    pass\n\ndef first(value):\n" + strings.Repeat("    print('a line of a function that is larger than the limit')\n", 300) + "    db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n",
		})
		_, names, _ := strings.Cut(shown["app.py"], parse.SQLTextNotShown)
		if strings.Contains(shown["app.py"], hook) != kept || strings.Contains(names, "digits") == kept || slices.Contains(notWhole(u), "app.py") == kept {
			t.Errorf("%d bytes: the hook is not shown %v, or named wrong: %s; cut: %v", size, kept, names, notWhole(u))
		}
		if strings.Contains(names, "middle") {
			t.Errorf("%d bytes: named, although the request has it: %s", size, names)
		}
		// first is too large for the limit, and is evidence too.
		if _, names, _ := strings.Cut(shown["one.py"], parse.SQLTextNotShown); !strings.Contains(names, "unused") || strings.Contains(names, "first") || !slices.Contains(notWhole(u), "one.py") {
			t.Errorf("%d bytes: names of one.py: %s; cut: %v", size, names, notWhole(u))
		}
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

// TestRelevantSourceSentTwice pins a known limit: the lines around the operation of a file
// that is not sliced can overlap its function, which is evidence of its own. The part is in
// the request twice, and it is counted. Synthetic.
func TestRelevantSourceSentTwice(t *testing.T) {
	app := "import sqlite3\nfrom flask import Flask, request\nfrom flask.views import MethodView\napp = Flask(__name__)\ndb = sqlite3.connect('items.db')\n\nclass Entry(MethodView):\n    def get(self):\n" +
		strings.Repeat("        print('a line of the method')\n", 100) + "        return db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n\n    def post(self):\n" +
		strings.Repeat("        print('a line to make this statement larger than the limit')\n", 300) + "\napp.add_url_rule('/x', view_func=Entry.as_view('x'))\n"
	u, shown := relevantRecord(t, map[string]string{"app.py": app})
	if got := strings.Count(shown["app.py"], "a line of the method"); got != 60 {
		t.Errorf("%d lines of the method are around the operation", got)
	}
	if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
		return parse.SQLTextEvidenceKinds[e.Kind] && e.Kind != parse.SQLTextSourceExcerptKind && strings.Count(e.Text, "a line of the method") == 100
	}) {
		t.Error("the method is no evidence")
	}
}

// TestRelevantSourceOfALateHook pins a known limit: about 16,000 bytes of other code that
// runs before a hook are enough to cut it, at file level and in an opened function. The hook
// is named, and the record has the gap. Synthetic.
func TestRelevantSourceOfALateHook(t *testing.T) {
	const view = "import sqlite3\nfrom flask import request\ndb = sqlite3.connect('items.db')\n\ndef entry():\n    db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n    return 'ok'\n"
	const imports = "from flask import Flask, request\nfrom view import entry\n"
	for name, form := range map[string][3]string{
		"file level":  {imports + "app = Flask(__name__)\n", "", ""},
		"in function": {imports + "def make():\n    app = Flask(__name__)\n", "    ", "    return app\n"},
	} {
		for n, kept := range map[int]bool{17: true, 20: false} {
			t.Run(fmt.Sprintf("%s-%d", name, n), func(t *testing.T) {
				main, in := form[0], form[1]
				for i := range n {
					main += fmt.Sprintf("%sapp.add_template_filter('%s', 's%d')\n", in, strings.Repeat("x", 760), i)
				}
				main += in + "@app.before_request\n" + in + "def digits():\n" + in + "    request.args = {'n': str(int(request.args['n']))}\n" + in + "app.add_url_rule('/x', view_func=entry)\n" + form[2]
				u, shown := relevantRecord(t, map[string]string{"view.py": view, "main.py": main})
				if strings.Contains(shown["main.py"], "str(int(") != kept || len(notWhole(u)) == 0 != kept {
					t.Errorf("the hook is not shown %v; cut: %v", kept, notWhole(u))
				}
				if !kept {
					checkNamed(t, shown["main.py"], "digits")
				}
			})
		}
	}
}
