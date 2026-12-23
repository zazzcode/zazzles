package langpy

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// plainAssignment is a statement that gives a name or a field of self a value.
var plainAssignment = regexp.MustCompile(`(?m)^([ \t]*)((?:self\.)?[A-Za-z_]\w*) = `)

// evidenceKind is the kind of a step, a check or a limit in a saved record.
var evidenceKind = regexp.MustCompile(`"(?:kind|protection)":"[^"]*"`)

// recordPlaces are the records of a report by kind and line, with the kinds of everything that
// is saved with them: steps, checks, protections and limits.
func recordPlaces(r *analysis.AnalysisReport) []string {
	out := []string{}
	for _, u := range r.Uses {
		saved, err := json.Marshal(u)
		if err != nil {
			panic(err)
		}
		kinds := evidenceKind.FindAllString(string(saved), -1)
		slices.Sort(kinds)
		out = append(out, fmt.Sprintf("%s %s:%d %s", u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine, kinds))
	}
	slices.Sort(out)
	return out
}

// TestDeclarationWithoutAValueChangesNoRecord puts a type without a value (x: object) before
// each plain assignment of the Python programs of testdata, on the same line. Python binds
// nothing there, so each program has the same records with it.
func TestDeclarationWithoutAValueChangesNoRecord(t *testing.T) {
	programs, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	declared, records := 0, 0
	for _, program := range programs {
		if !program.IsDir() {
			continue
		}
		plain, changed := map[string]string{}, map[string]string{}
		root := filepath.Join("testdata", program.Name())
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			name, _ := filepath.Rel(root, path)
			plain[name], changed[name] = string(src), string(src)
			if strings.HasSuffix(name, ".py") {
				declared += len(plainAssignment.FindAllString(plain[name], -1))
				changed[name] = plainAssignment.ReplaceAllString(plain[name], "$1$2: object; $2 = ")
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		want, got := recordPlaces(pythonReport(t, plain)), recordPlaces(pythonReport(t, changed))
		records += len(want)
		if !slices.Equal(want, got) {
			t.Errorf("%s:\nwithout %q\nwith    %q", program.Name(), want, got)
		}
	}
	if declared < 100 || records < 100 {
		t.Fatalf("the programs have only %d assignments and %d records", declared, records)
	}
}

// TestDeclarationWithoutAValueIsNoWrite has the forms that the programs of testdata lack. DECL
// is the declaration, which the second scan of each program leaves out.
func TestDeclarationWithoutAValueIsNoWrite(t *testing.T) {
	const flask = "import os\nfrom flask import Flask, request\napp = Flask(__name__)\n"
	for name, c := range map[string]struct {
		program, declaration string
		records              int
	}{
		"a field before its value": {"import os\nclass S:\n    def __init__(self, c):\n        DECL\n        self.cmd = c\n    def go(self):\n        os.system('ls ' + self.cmd)\n", "self.cmd: str", 1},
		"a name after its value":   {flask + "@app.get('/a')\ndef a():\n    cmd = request.args['q']\n    DECL\n    os.system('ls ' + cmd)\n    return ''\n", "cmd: str", 1},
		"an alias":                 {flask + "import subprocess\nrun = subprocess.run\nDECL\n@app.get('/a')\ndef a():\n    run('ls ' + request.args['q'], shell=True)\n    return ''\n", "run: object", 1},
		"a function of a module":   {flask + "DECL\n@app.get('/a')\ndef a():\n    os.system('ls ' + request.args['q'])\n    return ''\n", "os.system: object", 1},
		"a decoder":                {flask + "import pickle\nDECL\n@app.get('/a')\ndef a():\n    pickle.loads(request.data)\n    return ''\n", "pickle.loads: object", 1},
		"a table of constants":     {flask + "import sqlite3\nDECL\nCOLS = {'a': 'id', 'b': 'name'}\n@app.get('/a')\ndef a():\n    col = COLS.get(request.args['q'], 'id')\n    sqlite3.connect('x').cursor().execute('SELECT * FROM t ORDER BY ' + col)\n    return ''\n", "COLS: dict[str, str]", 0},
		"an entry of a table":      {flask + "import sqlite3\nCOLS = {'a': 'id', 'b': 'name'}\nDECL\n@app.get('/a')\ndef a():\n    col = COLS.get(request.args['q'], 'id')\n    sqlite3.connect('x').cursor().execute('SELECT * FROM t ORDER BY ' + col)\n    return ''\n", "COLS['a']: str", 0},
		"a client":                 {flask + "import httpx\n@app.get('/a')\ndef a():\n    c = httpx.Client()\n    DECL\n    c.get(request.args['u'])\n    return ''\n", "c: object", 1},
		"a guarded name":           {flask + "import requests\n@app.get('/a')\ndef a():\n    u = request.args['u']\n    if u not in ('http://a.test', 'http://b.test'):\n        return ''\n    DECL\n    requests.get(u)\n    return ''\n", "u: str", 1},
		"an application that is wrapped later": {"import os\nfrom bottle import Bottle, request\nPATHS = ['/a', '/b']\ndef view(path):\n    def show():\n        os.system('ls ' + request.GET.get('q', ''))\n        return ''\n    return show\n" +
			"def add(app):\n    for path in PATHS:\n        app.route(path, ['GET'], callback=view(path))\nDECL\napp = Bottle()\nadd(app)\nif os.environ.get('P'):\n    app = wrap(app)\n", "app: Bottle", 1},
		"routes added in a loop": {"import os\nfrom bottle import Bottle, request\ndef show():\n    os.system('ls ' + request.GET.get('q', ''))\n    return ''\napp = Bottle()\nDECL\nfor path in ['/a', '/b']:\n    app.route(path, ['GET'], callback=show)\n", "app: Bottle", 1},
		"a table of WSGI pages":  {"import os\nfrom urllib.parse import parse_qs\ndef show(environ, start_response):\n    os.system('ls ' + parse_qs(environ['QUERY_STRING'])['q'][0])\n    start_response('200 OK', [])\n    return [b'']\nPAGES = {'/a': show}\ndef application(environ, start_response):\n    path = environ['PATH_INFO']\n    DECL\n    return PAGES[path](environ, start_response)\n", "path: str", 1},
		"a check before it":      {flask + "from flask import abort\n@app.get('/a')\ndef a():\n    u = request.args['u']\n    if not u.isdigit():\n        abort(400)\n    DECL\n    return str(eval(u))\n", "u: str", 1},
		"a client in a field":    {flask + "import httpx\nclass Web:\n    def __init__(self):\n        self.web = httpx.Client()\n        DECL\n    def read(self, u):\n        return self.web.get(u)\n@app.get('/a')\ndef a():\n    Web().read(request.args['u'])\n    return ''\n", "self.web: httpx.Client", 1},
		"a signature":            {flask + "import pickle\nfrom flask import abort\nfrom itsdangerous import Signer\nKEY = 'fixture-key'\n@app.post('/a')\ndef a():\n    DECL\n    signer = Signer(KEY)\n    data = request.data\n    if not signer.unsign(data):\n        abort(403)\n    return pickle.loads(data)\n", "signer: Signer", 1},
		"a module that decodes":  {flask + "import pickle\nDECL\ndef other():\n    pickle = 1\n    return pickle\n@app.post('/a')\ndef a():\n    pickle.loads(request.data)\n    return ''\n", "pickle: object", 1},
		"a line of a log":        {flask + "import logging\nimport requests\nDECL\nVERSION = '1'\n@app.get('/a')\ndef a():\n    key = os.environ['API_KEY']\n    requests.get('https://h.io', headers={'Authorization': key})\n    logging.info('version %s, key length %s', VERSION, len(key))\n    return ''\n", "VERSION: str", 1},
		"a command after a loop": {flask + "@app.get('/a')\ndef a():\n    ids = request.args.getlist('i')\n    q = 'ls ' + request.args['q']\n    for i in ids:\n        DECL\n        print(i)\n    os.system(q)\n    return ''\n", "q: str", 1},
	} {
		t.Run(name, func(t *testing.T) {
			with := pythonReport(t, map[string]string{"app.py": strings.Replace(c.program, "DECL", c.declaration, 1)})
			without := pythonReport(t, map[string]string{"app.py": strings.Replace(c.program, "DECL", "pass", 1)})
			got, want := recordPlaces(with), recordPlaces(without)
			if !slices.Equal(got, want) || len(got) < c.records {
				t.Errorf("without %q\nwith    %q", want, got)
			}
			if a, b := len(with.Entries), len(without.Entries); a != b {
				t.Errorf("%d entries with the declaration, %d without", a, b)
			}
		})
	}
}

// TestDeclarationWithoutAValueInAnotherFile has the values that are read from an imported file.
func TestDeclarationWithoutAValueInAnotherFile(t *testing.T) {
	for name, c := range map[string]struct{ app, other, declaration string }{
		"a query of a class": {"import duckdb\nfrom flask import Flask, request\nfrom other import Queries\napp = Flask(__name__)\n@app.get('/a')\ndef a():\n    duckdb.connect().execute(Queries.BOUND, [request.args['q']])\n    return ''\n",
			"class Queries:\n    DECL\n    BOUND = 'SELECT * FROM t WHERE a = ?'\n", "BOUND: str"},
		"a folder of templates": {"from pathlib import Path\nfrom flask import Flask, request\nimport jinja2\napp = Flask(__name__)\nloader = jinja2.FileSystemLoader(Path(__file__).parent / 'templates')\nDECL\nenv = jinja2.Environment(loader=loader)\n@app.get('/a')\ndef a():\n    return env.get_template('a.html').render(name=request.args['q'])\n",
			"", "loader: object"},
	} {
		t.Run(name, func(t *testing.T) {
			records := func(line string) []string {
				return recordPlaces(pythonReport(t, map[string]string{
					"app.py": strings.Replace(c.app, "DECL", line, 1), "other.py": strings.Replace(c.other, "DECL", line, 1), "templates/a.html": "<b>{{ name }}</b>\n",
				}))
			}
			if got, want := records(c.declaration), records("pass"); !slices.Equal(got, want) || len(got) == 0 {
				t.Errorf("without %q\nwith    %q", want, got)
			}
		})
	}
}

// TestDeclarationWithoutAValueKeepsTheObject has a function handed to an object that a
// declaration names again: it stays one object.
func TestDeclarationWithoutAValueKeepsTheObject(t *testing.T) {
	const program = "def check(r):\n    return r\ndef make():\n    bus = Bus()\n    DECL\n    bus.before(check)\n    return bus\n"
	facts := func(declaration string) []string {
		out := []string{}
		for _, u := range valueUsesOf(t, map[string]string{"app.py": strings.Replace(program, "DECL", declaration, 1)}).Uses {
			out = append(out, fmt.Sprintf("%d %v", u.Line.StartLine, u.ReceiverAt))
		}
		return out
	}
	if with, without := facts("bus: Bus"), facts("pass    "); !slices.Equal(with, without) || len(with) == 0 {
		t.Errorf("without %q\nwith    %q", without, with)
	}
}
