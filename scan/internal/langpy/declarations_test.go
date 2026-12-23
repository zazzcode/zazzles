package langpy

import (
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

// recordPlaces are the records of a report by kind and line, with their limits.
func recordPlaces(r *analysis.AnalysisReport) []string {
	out := []string{}
	for _, u := range r.Uses {
		gaps := []string{}
		for _, g := range u.Gaps {
			gaps = append(gaps, g.Kind)
		}
		slices.Sort(gaps)
		out = append(out, fmt.Sprintf("%s %s:%d %q", u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine, slices.Compact(gaps)))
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
