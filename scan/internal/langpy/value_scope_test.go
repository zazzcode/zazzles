package langpy

import (
	"slices"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestValueUsesHookFailure checks that a failure of the collection in a file leaves that
// file unread and does not stop the walk that the hook runs in.
func TestValueUsesHookFailure(t *testing.T) {
	inv, err := testInventory(pythonFixture(t, map[string]string{"app.py": "class Auth:\n    def check(self, req):\n        pass\nbus.before(Auth.check)\n"}))
	if err != nil {
		t.Fatal(err)
	}
	py, err := openPythonSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer py.close()
	py.values = &pythonValues{} // no table of resolved names: the collection fails at a dotted name
	if py.functionUses() == nil {
		t.Fatal("the walk of the uses gave nothing")
	}
	if !slices.Equal(py.values.uses.FilesUnread, []string{"app.py"}) || py.values.uses.UnreadWhy["app.py"] != parse.UnreadFailed {
		t.Errorf("unread %v %v, want app.py as %s", py.values.uses.FilesUnread, py.values.uses.UnreadWhy, parse.UnreadFailed)
	}
}

// TestValueUsesWithEntry checks that a scan of one entry collects the uses of every file
// of the application, as a whole scan does. A file of tests in which the report has no
// entry is not read in either: it is listed with its own reason and hides no use.
func TestValueUsesWithEntry(t *testing.T) {
	inv, err := testInventory(pythonFixture(t, map[string]string{
		"lib.py":            "def helper(req):\n    pass\n",
		"app.py":            "from lib import helper\nfrom hub import bus\nbus.use(helper)\n",
		"far.py":            "from lib import helper\nfrom hub import queue\nqueue.consume('jobs', helper)\n",
		"bad.py":            "def broken(:\n",
		"tests/test_bus.py": "from lib import helper\nfrom hub import bus\n\n\nbus.use(helper)\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	_, whole, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, one, err := RunWithValueUses(inv, "app.py", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"function@1 value 3 to call by bus?", "function@1 value 3 to call by queue?"}
	if got := renderValueUses(one); !slices.Equal(got, want) || !slices.Equal(renderValueUses(whole), want) {
		t.Errorf("uses with the entry %v, whole %v, want %v", got, renderValueUses(whole), want)
	}
	for mode, uses := range map[string]parse.ValueUses{"entry": one, "whole": whole} {
		if !slices.Equal(uses.FilesUnread, []string{"bad.py", "tests/test_bus.py"}) || uses.UnreadWhy["bad.py"] != parse.UnreadSyntax || uses.UnreadWhy["tests/test_bus.py"] != parse.UnreadTestWithoutEntry {
			t.Errorf("%s: files unread %v %v, want bad.py with a syntax error and the test without an entry", mode, uses.FilesUnread, uses.UnreadWhy)
		}
		if got := uses.FilesHidingUsesOf("app.py"); !slices.Equal(got, []string{"bad.py"}) {
			t.Errorf("%s: files hiding uses %v, want [bad.py]", mode, got)
		}
	}
}

// TestValueUsesExclusions checks that the three exclusions and the callbacks of the language
// give no line.
func TestValueUsesExclusions(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{
		"helpers.py": `def show(req):
    pass
`,
		"app.py": `import threading
from .helpers import show
def run(x):
    return x
run(1)
y = run(2)
z = [1, 2]
z.sort(key=run)
s = sorted(z, key=run)
def job():
    threading.Thread(target=run).start()
    return list(map(run, z))
`,
	})
	if got := renderValueUses(uses); len(got) != 0 {
		t.Errorf("uses %v, want none: a definition, an import, a call and a callback of the language are no value", got)
	}
}

// TestValueUsesFilesUnread checks that a file the walk does not read is counted.
func TestValueUsesFilesUnread(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"bad.py": "def broken(:\n", "good.py": "def show(x):\n    pass\n"})
	if !slices.Equal(uses.FilesUnread, []string{"bad.py"}) {
		t.Errorf("files unread %v, want [bad.py]", uses.FilesUnread)
	}
}

// TestValueUsesFollowReport checks the one rule of the scope: a file in which the report
// has an entry is read by the collection, also when its path is that of a test, in a whole
// scan and in a scan of that file alike. The second row has a dangerous call in the
// project, as nearly every real scan has: the walk of the uses then runs inside the
// report, with the scope that generalEntries sets before it, and not after the report.
func TestValueUsesFollowReport(t *testing.T) {
	app := "from flask import Flask\napp = Flask(__name__)\ndef helper():\n    pass\napp.before_request(helper)\n@app.route('/x')\ndef show():\n    return 'x'\n"
	want := []string{"function@3 value 5 to call by app", "function@7 mark 6 to mark by app"}
	for name, files := range map[string]map[string]string{
		"the walk runs after the report":  {"tests/app.py": app},
		"the walk runs inside the report": {"tests/app.py": app, "jobs.py": "import os\ndef pack(path):\n    os.system('gzip ' + path)\n"},
	} {
		inv, err := testInventory(pythonFixture(t, files))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range []string{"", "tests/app.py"} {
			py, err := openPythonSet(inv)
			if err != nil {
				t.Fatal(err)
			}
			py.values = &pythonValues{resolved: map[uintptr]bool{}, local: map[localKey]*sitter.Node{}}
			if _, err := py.report(entry, nil); err != nil {
				t.Fatal(err)
			}
			if inside := len(files) > 1; py.values.read != inside {
				t.Errorf("%s, entry %q: the walk ran inside the report: %v, want %v", name, entry, py.values.read, inside)
			}
			py.close()
			report, uses, err := RunWithValueUses(inv, entry, nil)
			if err != nil {
				t.Fatal(err)
			}
			routes := 0
			for _, e := range report.Entries {
				if e.Location.Span.File == "tests/app.py" {
					routes++
				} else if _, ok := files[e.Location.Span.File]; !ok || len(files) == 1 {
					t.Errorf("%s, entry %q: an entry in %s", name, entry, e.Location.Span.File)
				}
			}
			if routes != 1 {
				t.Fatalf("%s, entry %q: entries %+v, want the one route of tests/app.py", name, entry, report.Entries)
			}
			if got := renderValueUses(uses); !slices.Equal(got, want) {
				t.Errorf("%s, entry %q: uses %v, want %v", name, entry, got, want)
			}
			if len(uses.FilesUnread) != 0 {
				t.Errorf("%s, entry %q: files unread %v %v, want none: the report reads the file", name, entry, uses.FilesUnread, uses.UnreadWhy)
			}
		}
	}
}

// TestValueUsesTestDefinitions checks that the collection has its own index of names for
// the files of tests that it reads, and that the uses keep theirs: a method that only a
// test with an entry defines can be the one behind an object that is not known, for the
// collection alone. A definition in a test without an entry is no candidate.
func TestValueUsesTestDefinitions(t *testing.T) {
	fakes := "from hub import bus\nclass Fake:\n    def check(self, req):\n        pass\ndef local(req):\n    pass\nbus.before(local)\n"
	files := map[string]string{
		"app.py":         "from hub import bus\ndef wire(g):\n    bus.before(g.check)\n",
		"tests/fakes.py": fakes + "from flask import Flask\napp = Flask(__name__)\n@app.route('/x')\ndef show():\n    return 'x'\n",
		"tests/other.py": "class Other:\n    def check(self, req):\n        pass\n",
	}
	want := []string{"function@11 mark 10 to mark by app", "function@5 value 7 to call by bus?", "method@3 value 3 to call by bus? unclear"}
	got := valueUsesOf(t, files)
	if got := renderValueUses(got); !slices.Equal(got, want) {
		t.Errorf("uses %v, want %v", got, want)
	}
	if !slices.Equal(got.FilesUnread, []string{"tests/other.py"}) || got.UnreadWhy["tests/other.py"] != parse.UnreadTestWithoutEntry {
		t.Errorf("files unread %v %v, want tests/other.py as %s", got.FilesUnread, got.UnreadWhy, parse.UnreadTestWithoutEntry)
	}
	inv, err := testInventory(pythonFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Run(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	with, _, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if reportJSON(t, plain) != reportJSON(t, with) {
		t.Error("the report changed with the collection")
	}
	// The walk of the uses keeps its own family of methods, without the files of tests.
	py, err := openPythonSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer py.close()
	py.values = &pythonValues{resolved: map[uintptr]bool{}, local: map[localKey]*sitter.Node{}, scope: parse.ScopeOfReport(with, "")}
	family, names := py.methodFamily()
	if len(family["check"]) != 0 || len(names.top["local"]) != 0 {
		t.Errorf("the uses got the definitions of a test: %d methods, %d functions", len(family["check"]), len(names.top["local"]))
	}
	if len(py.values.family["check"]) != 1 || len(py.values.names.top["local"]) != 1 {
		t.Errorf("the collection has %d methods and %d functions of the test with an entry, want 1 and 1", len(py.values.family["check"]), len(py.values.names.top["local"]))
	}
}

// TestValueUsesTestWithoutEntry checks the limit of the scope: a route in a file of tests
// makes that file a part of the application for the report, and no other file of tests.
// A registration for that route in a second file of tests without an entry is not read,
// in a whole scan and in a scan of the first file alike. The file is listed with its
// reason. It hides no use of the application, and it does hide one of the route in the
// file of tests.
func TestValueUsesTestWithoutEntry(t *testing.T) {
	inv, err := testInventory(pythonFixture(t, map[string]string{
		"tests/app.py":   "from flask import Flask\napp = Flask(__name__)\ndef helper():\n    pass\n@app.route('/x')\ndef show():\n    return 'x'\n",
		"tests/setup.py": "from tests.app import app, helper\napp.before_request(helper)\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"function@6 mark 5 to mark by app"}
	for _, entry := range []string{"", "tests/app.py"} {
		report, uses, err := RunWithValueUses(inv, entry, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Entries) != 1 || report.Entries[0].Location.Span.File != "tests/app.py" {
			t.Fatalf("entry %q: entries %+v, want the route of tests/app.py", entry, report.Entries)
		}
		if got := renderValueUses(uses); !slices.Equal(got, want) {
			t.Errorf("entry %q: uses %v, want %v: the registration of helper is in a test without an entry", entry, got, want)
		}
		if !slices.Equal(uses.FilesUnread, []string{"tests/setup.py"}) || uses.UnreadWhy["tests/setup.py"] != parse.UnreadTestWithoutEntry {
			t.Errorf("entry %q: files unread %v %v, want tests/setup.py as %s", entry, uses.FilesUnread, uses.UnreadWhy, parse.UnreadTestWithoutEntry)
		}
		if got := uses.FilesHidingUsesOf("lib.py"); len(got) != 0 {
			t.Errorf("entry %q: files hiding uses of the application %v, want none", entry, got)
		}
		if got := uses.FilesHidingUsesOf("tests/app.py"); !slices.Equal(got, []string{"tests/setup.py"}) {
			t.Errorf("entry %q: files hiding uses of the route in tests/app.py %v, want [tests/setup.py]", entry, got)
		}
	}
}

// TestValueUsesEntryInTestPath checks the rule for an entry in a file of tests whose other
// code is in files of tests without an entry: the start file that registers and mounts
// (whole scan), and the handler's own file with its mark (scan of one entry). Those files
// are not read. For the entry and for a definition in a file of tests they are files that
// hide a use; for the application they are not.
func TestValueUsesEntryInTestPath(t *testing.T) {
	for _, tc := range []struct {
		name, entry string
		files       map[string]string
		at          string   // the file of the report's entries; empty when it has none
		use         string   // a use that is collected
		record      []string // the files of the record: the entry and the definition
		unread      []string
	}{
		{"the file that mounts and registers", "", map[string]string{
			"lib.py":       "def helper():\n    pass\n",
			"tests/bp.py":  "from flask import Blueprint\nbp = Blueprint('bp', __name__)\n\n\n@bp.route('/x')\ndef show():\n    return 'x'\n",
			"tests/app.py": "from flask import Flask\nfrom lib import helper\nfrom tests.bp import bp\napp = Flask(__name__)\napp.before_request(helper)\napp.register_blueprint(bp)\n",
		}, "tests/bp.py", "function@6 mark 5 to mark by bp", []string{"tests/bp.py"}, []string{"tests/app.py"}},
		// The file that --entry names is read, and its line resolves to the handler in the
		// second file, whose mark is not collected.
		{"the handler's own file", "tests/urls.py", map[string]string{
			"lib.py":         "def helper():\n    pass\n",
			"tests/urls.py":  "from django.urls import path\nfrom . import views\nurlpatterns = [path('x/', views.show)]\n",
			"tests/views.py": "from tests.marks import guard\n@guard\ndef show(request):\n    return None\n",
			"tests/marks.py": "def guard(f):\n    return f\n",
		}, "", "function@3 value 3 to call by urlpatterns", []string{"tests/urls.py", "tests/views.py"}, []string{"tests/marks.py", "tests/views.py"}},
	} {
		inv, err := testInventory(pythonFixture(t, tc.files))
		if err != nil {
			t.Fatal(err)
		}
		report, uses, err := RunWithValueUses(inv, tc.entry, nil)
		if err != nil {
			t.Fatal(err)
		}
		if (len(report.Entries) == 0) != (tc.at == "") || slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File != tc.at }) {
			t.Fatalf("%s: entries %+v, want those of %q only", tc.name, report.Entries, tc.at)
		}
		if got := renderValueUses(uses); !slices.Equal(got, []string{tc.use}) {
			t.Errorf("%s: uses %v, want [%s]", tc.name, got, tc.use)
		}
		for _, u := range uses.Uses {
			if slices.Contains(tc.unread, u.Line.File) {
				t.Errorf("%s: a line of an unread file was collected: %+v", tc.name, u)
			}
		}
		if !slices.Equal(uses.FilesUnread, tc.unread) {
			t.Fatalf("%s: files unread %v %v, want %v", tc.name, uses.FilesUnread, uses.UnreadWhy, tc.unread)
		}
		for _, file := range tc.unread {
			if uses.UnreadWhy[file] != parse.UnreadTestWithoutEntry {
				t.Errorf("%s: %s unread as %s, want %s", tc.name, file, uses.UnreadWhy[file], parse.UnreadTestWithoutEntry)
			}
		}
		for _, file := range tc.record {
			if got := uses.FilesHidingUsesOf(file); !slices.Equal(got, tc.unread) {
				t.Errorf("%s: files hiding uses of %s %v, want %v", tc.name, file, got, tc.unread)
			}
		}
		if got := uses.FilesHidingUsesOf("lib.py"); len(got) != 0 {
			t.Errorf("%s: files hiding uses of the application %v, want none", tc.name, got)
		}
	}
}

// TestValueUsesEntryAfterWalk checks that a file of tests which gets an entry after the
// walk has run is never left out silently: it is a file in which a use is hidden.
func TestValueUsesEntryAfterWalk(t *testing.T) {
	entry := func(file string) analysis.EntryPoint {
		return analysis.EntryPoint{Location: analysis.Evidence{Span: analysis.Span{File: file}}}
	}
	early := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{entry("app.py"), entry("tests/app.py")}}
	v := &pythonValues{scope: parse.ScopeOfReport(early, "")}
	v.uses.Unread("tests/late.py", parse.UnreadTestWithoutEntry) // as the walk left it
	v.entriesAfterWalk(&analysis.AnalysisReport{Entries: append(early.Entries, entry("tests/late.py"), entry("late.py"))})
	if got := v.uses.FilesHidingUsesOf("app.py"); !slices.Equal(got, []string{"tests/late.py"}) || v.uses.UnreadWhy["tests/late.py"] != parse.UnreadFailed {
		t.Errorf("files hiding uses of the application %v %v, want tests/late.py as %s", got, v.uses.UnreadWhy, parse.UnreadFailed)
	}
}
