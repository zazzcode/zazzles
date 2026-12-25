package langpy

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const relevantApp = "from flask import Flask, request\nfrom store import read\nimport unrelated\napp = Flask(__name__)\n\n@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'\n\n@app.get('/y')\ndef other_route():\n    return 'other'\n"

// bodyLeftOut follows the first lines of a statement that is cut.
const bodyLeftOut = " " + parse.SQLTextBodyLeftOut + "\n"

// padded makes a file larger than what is sent whole, with functions that nothing
// reads.
func padded(src string) string {
	for i := range 9 {
		src += fmt.Sprintf("\ndef padding_%d():\n    return '%s'\n", i, strings.Repeat("x", 2000))
	}
	return src
}

// inBothSizes runs a record of the files as they are, which are then sent whole,
// and with each of the files padded.
func inBothSizes(t *testing.T, files map[string]string, large func(t *testing.T, shown map[string]string)) {
	t.Helper()
	t.Run("small", func(t *testing.T) {
		u, shown := relevantRecord(t, files)
		for file := range shown {
			if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
				return e.Kind == parse.SQLTextSourceExcerptKind && e.Span.File == file && e.Text == files[file]
			}) {
				t.Errorf("%s is not sent whole:\n%s", file, shown[file])
			}
		}
		checkShown(t, fmt.Sprint(shown), nil, []string{parse.SQLTextBodyLeftOut})
	})
	t.Run("large", func(t *testing.T) {
		more := map[string]string{}
		for file, src := range files {
			more[file] = padded(src)
		}
		_, shown := relevantRecord(t, more)
		for file := range shown {
			checkShown(t, shown[file], []string{"def padding_8():" + bodyLeftOut}, []string{"xxx"})
		}
		large(t, shown)
	})
}

// notWhole lists the files whose source the record says was not sent whole.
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
	u := sqlTextSingle(t, files)
	return u, relevantShown(t, u, files)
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

func checkShown(t *testing.T, shown string, want, not []string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(shown, s) {
			t.Errorf("not shown: %q in\n%s", s, shown)
		}
	}
	for _, s := range not {
		if strings.Contains(shown, s) {
			t.Errorf("shown: %q in\n%s", s, shown)
		}
	}
}

func TestPythonRelevantSource(t *testing.T) {
	const query = "    return db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n"
	const setup = "import sqlite3\nimport json\ndb = sqlite3.connect('items.db')\n"
	for _, tt := range []struct {
		name, store string
		want, cut   []string
	}{
		{"receiver two bindings deep", setup + "\ndef read(value):\n" + query, []string{"import sqlite3", "db = sqlite3", "def read(value):\n" + query}, []string{}},
		{"a helper called by name comes whole, a name in a string or comment does not",
			setup + "\ndef sanitize(value):\n    kept = value.strip()\n    return kept\n\ndef noted(value):\n    return value\n\ndef quoted(value):\n    return value\n\ndef read(value):\n    # see noted(value)\n    label = 'quoted'\n    value = sanitize(value)\n" + query,
			[]string{"def sanitize(value):\n    kept = value.strip()\n    return kept"}, []string{"def noted(value):", "def quoted(value):"}},
		{"a member or an argument name is no name of the file", setup + "\ndef execute(sql):\n    return sql\n\ndef flag(x):\n    return x\n\ndef read(value):\n    dict(flag=1)\n" + query, nil, []string{"def execute(sql):", "def flag(x):"}},
		{"a name bound twice", "import sqlite3\ndb = None\nother = 1\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n" + query, []string{"db = None", "db = sqlite3"}, []string{}},
		{"a parameter that shadows", setup + "value = 'module value'\n\ndef read(value):\n" + query, nil, []string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			inBothSizes(t, map[string]string{"app.py": relevantApp, "store.py": tt.store}, func(t *testing.T, shown map[string]string) {
				want := slices.Clone(tt.want)
				for _, first := range tt.cut {
					want = append(want, first+bodyLeftOut)
				}
				checkShown(t, shown["store.py"], want, nil)
				checkShown(t, shown["app.py"], []string{"from flask import Flask, request\nfrom store import read", "app = Flask(__name__)", "@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'",
					"@app.get('/y')\ndef other_route():" + bodyLeftOut}, []string{"return 'other'"})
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
		checkShown(t, shown["app.py"], []string{"from store import clean", handler, "def traced(f):\n    return f\n", "import sqlite3", "db = sqlite3", "@app.get('/y')\n@traced\ndef marked():" + bodyLeftOut}, nil)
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
			[]string{"db = None", "global db", "db = sqlite3.connect('items.db')", "import sqlite3", "@app.before_request", "abort(400)", "app = Flask(__name__)", "def entry():", "app.config['STRICT'] = True",
				"def unused():" + bodyLeftOut, "@app.get('/other')\ndef other():" + bodyLeftOut, "@app.get('/later')\ndef later():" + bodyLeftOut},
			nil)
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
		checkShown(t, shown["app.py"], []string{"def gate():", "abort(400)", "def clean(v=None):\n    return v.replace", "def entry():", "@app.get('/plain')\ndef plain():" + bodyLeftOut}, []string{"already safe"})
		checkShown(t, shown["store.py"], []string{"def read(value):", "def unused():" + bodyLeftOut, "def validated(fn):" + bodyLeftOut}, nil)
	})
	_, shown := relevantRecord(t, map[string]string{"app.py": app, "store.py": store})
	checkShown(t, shown["app.py"], []string{"def entry():\n"}, []string{"already safe"})
}

// TestRelevantSourceShowsWhatItCuts: source that decides the answer and that no
// name in the file leads to. A small file shows it. A large one shows that it is
// there. The handler, the operation and what they read are whole in both.
func TestRelevantSourceShowsWhatItCuts(t *testing.T) {
	const operation = "    db.execute(\"SELECT * FROM items WHERE name = '\" + "
	const store = "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + str(value) + \"'\")\n\n" +
		"def gate(value):\n    if not value.isdigit():\n        raise ValueError(value)\n"
	const caller = "from flask import Flask, request\nfrom pkg.store import read\nimport checks\napp = Flask(__name__)\nchecks.install(app)\n\n@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'\n"
	called := func(imports, call string) map[string]string {
		return map[string]string{"app.py": caller, "pkg/__init__.py": "", "pkg/store.py": store,
			"checks.py": imports + "from flask import request\n\ndef install(app):\n    @app.before_request\n    def check():\n        " + call + "(request.args.get('n'))\n"}
	}
	local := called("", "    gate")
	local["checks.py"] = "from flask import request\n\ndef install(app):\n    @app.before_request\n    def check():\n        from pkg.store import gate\n        gate(request.args.get('n'))\n"
	for _, tt := range []struct {
		name, file string
		files      map[string]string
		whole, cut []string
	}{
		{"a factory registers a request hook (Flask)", "app.py", map[string]string{"app.py": "import sqlite3\nfrom flask import Flask, Blueprint, request, abort\nbp = Blueprint('items', __name__)\ndb = sqlite3.connect('items.db')\n\n" +
			"def digits_only():\n    if not request.args.get('n', '').isdigit():\n        abort(400)\n\n" +
			"def create_app():\n    app = Flask(__name__)\n    app.before_request(digits_only)\n    app.register_blueprint(bp)\n    return app\n\n" +
			"@bp.get('/x')\ndef entry():\n" + operation + "request.args.get('n') + \"'\")\n    return 'ok'\n"},
			[]string{"bp = Blueprint('items', __name__)", "db = sqlite3.connect('items.db')", "@bp.get('/x')\ndef entry():\n" + operation + "request.args.get('n') + \"'\")\n    return 'ok'"},
			[]string{"def digits_only():", "def create_app():"}},
		{"a factory registers a middleware (FastAPI)", "app.py", map[string]string{"app.py": "import sqlite3\nfrom fastapi import FastAPI, APIRouter\nitems = APIRouter()\ndb = sqlite3.connect('items.db')\n\n" +
			"async def strip_quotes(request, call_next):\n    request.scope['query_string'] = b''\n    return await call_next(request)\n\n" +
			"def make():\n    service = FastAPI()\n    service.middleware('http')(strip_quotes)\n    service.include_router(items)\n    return service\n\n" +
			"@items.get('/x')\ndef entry(n: str):\n" + operation + "n + \"'\")\n    return 'ok'\n"},
			[]string{"items = APIRouter()", "db = sqlite3.connect('items.db')", "@items.get('/x')\ndef entry(n: str):\n" + operation + "n + \"'\")\n    return 'ok'"},
			[]string{"async def strip_quotes(request, call_next):", "def make():"}},
		{"from pkg import store", "pkg/store.py", called("from pkg import store\n", "store.gate"), []string{store[:strings.Index(store, "def gate")-2]}, []string{"def gate(value):"}},
		{"import pkg.store", "pkg/store.py", called("import pkg.store\n", "pkg.store.gate"), []string{store[:strings.Index(store, "def gate")-2]}, []string{"def gate(value):"}},
		{"from pkg.store import *", "pkg/store.py", called("from pkg.store import *\n", "gate"), []string{store[:strings.Index(store, "def gate")-2]}, []string{"def gate(value):"}},
		{"an import in a function", "pkg/store.py", local, []string{store[:strings.Index(store, "def gate")-2]}, []string{"def gate(value):"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			inBothSizes(t, tt.files, func(t *testing.T, shown map[string]string) {
				want := slices.Clone(tt.whole)
				for _, first := range tt.cut {
					want = append(want, first+bodyLeftOut)
				}
				checkShown(t, shown[tt.file], want, nil)
			})
		})
	}
}

// TestPythonSourceLimit: the files beside that of the operation share one limit.
// The record says which of them was not sent whole.
func TestPythonSourceLimit(t *testing.T) {
	middle := "from store import read\n\ndef find(value):\n    return read(value)\n"
	app := strings.Replace(relevantApp, "from store import read", "from middle import find as read", 1)
	for i := range 5 {
		pad := fmt.Sprintf("\ndef extra_%d():\n    return '%s'\n", i, strings.Repeat("x", 1900))
		app, middle = app+pad, middle+pad
	}
	files := map[string]string{"app.py": app, "middle.py": middle,
		"store.py": "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n"}
	u, shown := relevantRecord(t, files)
	if shown["app.py"] != app+"\n" || shown["store.py"] != files["store.py"]+"\n" {
		t.Errorf("the handler's file and the operation's file are not whole:\n%s\n%s", shown["app.py"], shown["store.py"])
	}
	checkShown(t, shown["middle.py"], []string{"def find(value):\n    return read(value)", "def extra_4():" + bodyLeftOut}, []string{"xxx"})
	if got := notWhole(u); !slices.Equal(got, []string{"middle.py"}) {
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
