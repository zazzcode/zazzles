package langpy

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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
