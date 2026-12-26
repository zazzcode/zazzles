package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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
