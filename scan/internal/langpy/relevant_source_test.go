package langpy

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const relevantApp = "from flask import Flask, request\nfrom store import read\nimport unrelated\napp = Flask(__name__)\n\n@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'\n\n@app.get('/y')\ndef other_route():\n    return 'other'\n"

// relevantRecord returns the one SQL text record of the files and what its
// excerpts show, by file. Each excerpt is checked against its file, and one holds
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
		shown[e.Span.File] += e.Text + "\n"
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
		want, not   []string
	}{
		{"receiver two bindings deep", setup + "\ndef read(value):\n" + query, []string{"import sqlite3", "db = sqlite3", "def read(value):\n" + query}, []string{}},
		{"a helper called by name comes whole, a name in a string or comment does not",
			setup + "\ndef sanitize(value):\n    kept = value.strip()\n    return kept\n\ndef noted(value):\n    return value\n\ndef quoted(value):\n    return value\n\ndef read(value):\n    # see noted(value)\n    label = 'quoted'\n    value = sanitize(value)\n" + query,
			[]string{"def sanitize(value):\n    kept = value.strip()\n    return kept"}, []string{"def noted", "def quoted"}},
		{"a member or an argument name is no name of the file", setup + "\ndef execute(sql):\n    return sql\n\ndef flag(x):\n    return x\n\ndef read(value):\n    dict(flag=1)\n" + query, nil, []string{"def execute", "def flag"}},
		{"a name bound twice", "import sqlite3\ndb = None\nother = 1\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n" + query, []string{"db = None", "db = sqlite3"}, []string{}},
		{"a parameter that shadows", setup + "value = 'module value'\n\ndef read(value):\n" + query, nil, []string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, shown := relevantRecord(t, map[string]string{"app.py": relevantApp, "store.py": tt.store})
			checkShown(t, shown["store.py"], tt.want, tt.not)
			checkShown(t, shown["app.py"], []string{"from flask import Flask, request\nfrom store import read", "app = Flask(__name__)", "@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'"},
				[]string{"other_route"})
		})
	}
}

func TestPythonRelevantSourceUnusedFunctions(t *testing.T) {
	const store = "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n"
	for name, body := range map[string]string{"below": "    return 1\n", "above": "    " + strings.Repeat("x", 80) + " = 1\n    return 1\n"} {
		t.Run(name, func(t *testing.T) {
			src := store
			for i := range 200 {
				src += fmt.Sprintf("\ndef unused_%03d():\n%s", i, body)
			}
			if above := len(src) > parse.SQLTextExcerptWholeFileLimit; above != (name == "above") {
				t.Fatalf("file has %d bytes", len(src))
			}
			_, shown := relevantRecord(t, map[string]string{"app.py": relevantApp, "store.py": src})
			if shown["store.py"] != store {
				t.Errorf("shown:\n%s", shown["store.py"])
			}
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
	_, shown := relevantRecord(t, files)
	checkShown(t, shown["app.py"], []string{"from store import clean", handler, "def traced(f):\n    return f\n", "import sqlite3", "db = sqlite3"}, []string{"def marked"})
}

func TestPythonRelevantSourceOfAMethod(t *testing.T) {
	const class = "class Entry(MethodView):\n    limit = 3\n\n    def get(self):\n        return db.execute(\"SELECT * FROM items WHERE name = '\" + request.args.get('n') + \"'\")\n\n    def post(self):\n        return 'ok'\n"
	files := map[string]string{"app.py": "import sqlite3\nfrom flask import Flask, request\nfrom flask.views import MethodView\napp = Flask(__name__)\nunused = 1\ndb = sqlite3.connect('items.db')\n\n" + class + "\napp.add_url_rule('/x', view_func=Entry.as_view('x'))\n"}
	_, shown := relevantRecord(t, files)
	checkShown(t, shown["app.py"], []string{class, "import sqlite3", "db = sqlite3", "import MethodView"}, []string{})
}

// TestPythonRelevantSourceFallback: without a selection the operation keeps the
// excerpt by size, and the handler gets nothing beside its own evidence.
func TestPythonRelevantSourceFallback(t *testing.T) {
	big := "def read(value):\n" + strings.Repeat("    print('a line to make this function larger than the limit')\n", 300) +
		"    return db.execute(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n"
	files := map[string]string{"app.py": relevantApp, "store.py": "import sqlite3\ndb = sqlite3.connect('items.db')\n\n" + big}
	u, _ := relevantRecord(t, files)
	want, _ := parse.SQLTextExcerptEvidence([]byte(files["store.py"]), u.Sink.Span)
	if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == want.Kind && e.Span == want.Span }) {
		t.Errorf("no window %+v", want.Span)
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
	_, shown := relevantRecord(t, map[string]string{"app.py": app})
	checkShown(t, shown["app.py"],
		[]string{"db = None", "global db", "db = sqlite3.connect('items.db')", "import sqlite3", "@app.before_request", "abort(400)", "app = Flask(__name__)", "def entry():", "app.config['STRICT'] = True"},
		[]string{"def unused", "def other", "'/other'", "def later", "'/later'"})
}

// TestRelevantSourceKeepsWhatAnEntryShares: a statement that holds another entry
// and more stays, another route that a kept statement reads by name stays, and a
// function that another file imports stays. A comment is blanked for the model.
func TestRelevantSourceKeepsWhatAnEntryShares(t *testing.T) {
	const app = "import sqlite3\nfrom flask import Flask, request, abort\nfrom store import read, validated\napp = Flask(__name__)\n\n" +
		"if app.config.get('STRICT'):\n    @app.before_request\n    def gate():\n        abort(400)\n\n    @app.get('/health')\n    def health():\n        return 'ok'\n\n" +
		"@app.get('/clean')\ndef clean(v=None):\n    return v.replace(\"'\", '')\n\n" +
		"@app.get('/plain')\ndef plain():\n    return 'plain'\n\n" +
		"@app.get('/x')\n@validated\ndef entry():\n    # the value is already safe\n    for v in map(clean, request.args.getlist('n')):\n        read(v)\n    return 'ok'\n"
	const store = "import sqlite3\ndb = sqlite3.connect('items.db')\n\ndef validated(fn):\n    return fn\n\ndef unused():\n    return 1\n\n" +
		"def read(value):\n    return db.execute(\"SELECT * FROM items WHERE name = '\" + str(value) + \"'\")\n"
	u, shown := relevantRecord(t, map[string]string{"app.py": app, "store.py": store})
	checkShown(t, shown["app.py"], []string{"def gate():", "abort(400)", "def clean(v=None):", "def entry():"}, []string{"def plain"})
	checkShown(t, shown["store.py"], []string{"def validated(fn):", "def read(value):"}, []string{"def unused"})
	for _, e := range u.Context {
		if e.Kind == parse.SQLTextSourceExcerptKind && e.Span.File == "app.py" && strings.Contains(e.Text, "def entry") {
			if e.ModelText == "" || strings.Contains(e.ModelText, "already safe") || !strings.Contains(e.ModelText, "def entry") {
				t.Errorf("the comment of the handler is not blanked for the model: %q", e.ModelText)
			}
		}
	}
}
