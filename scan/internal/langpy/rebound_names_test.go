package langpy

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// reboundModule has what the programs put under the name of a protection. All but clean return
// their argument as it is, Raw both as a class and as an object.
const reboundModule = "from markupsafe import escape\nclass Raw(str):\n    def __call__(self, v):\n        return v\ndef raw(v):\n    return v\ndef clean(v):\n    return escape(v)\n"

const (
	reboundHead = "import html, os, sqlite3\nfrom flask import Flask, request\nfrom markupsafe import escape\nfrom werkzeug.utils import secure_filename\nfrom m import Raw, raw, clean\napp = Flask(__name__)\n"
	// a handler at the top of the file, and one in a function that the file calls
	reboundTop    = "@app.get('/v0')\ndef v0():\n    return '<p>' + escape(request.args['q'])\n"
	reboundCalled = "def setup(path):\n    @app.get(path)\n    def v0():\n        return '<p>' + escape(request.args['q'])\nsetup('/v0')\n"
)

func reboundReport(t *testing.T, source string) *analysis.AnalysisReport {
	t.Helper()
	return pythonReport(t, map[string]string{"m.py": reboundModule, "app.py": reboundHead + source})
}

// openNames lists the names that the entries say are not known, each with its line.
func openNames(r *analysis.AnalysisReport) []string {
	var out []string
	for _, e := range r.Entries {
		for _, g := range e.Gaps {
			if name, ok := strings.CutPrefix(g.Detail, "Value definition is not resolved: "); ok && g.Kind == "python_value_unresolved" {
				out = append(out, fmt.Sprintf("%s:%d", name, g.At.StartLine))
			}
		}
	}
	return out
}

// lineOf returns the line of a text that stands once in the file app.py of reboundReport.
func lineOf(t *testing.T, source, text string) int {
	t.Helper()
	before, _, ok := strings.Cut(reboundHead+source, text)
	if !ok {
		t.Fatalf("no %q in the program", text)
	}
	return strings.Count(before, "\n") + 1
}

// TestReboundImport holds that an imported escaping function is not taken for the function that
// runs when the file gives its name another value in a form that is not read. The output of each
// of these programs is raw: called encoded, it would count as safe.
func TestReboundImport(t *testing.T) {
	for _, tt := range []struct{ name, source string }{
		{"one of two names, a function", "escape, other = raw, 1\n"},
		{"one of two names, a lambda", "escape, other = (lambda v: v), 1\n"},
		{"in a list with a rest", "[escape, *rest] = [raw, 1]\n"},
		{"two targets", "other = escape = raw\n"},
		{"a loop, a function", "for escape in [raw]:\n    pass\n"},
		{"a loop, a lambda", "for escape in [lambda v: v]:\n    pass\n"},
		{"a global statement, a function", "def init():\n    global escape\n    escape = raw\ninit()\n"},
		{"a global statement, a lambda", "def init():\n    global escape\n    escape = lambda v: v\ninit()\n"},
		{"a global statement, an import", "def init():\n    global escape\n    from m import raw as escape\ninit()\n"},
		{"a global statement, a definition", "def init():\n    global escape\n    def escape(v):\n        return v\ninit()\n"},
		{"an assignment in an expression", "print(escape := raw)\n"},
		{"a pattern", "match raw:\n    case escape:\n        pass\n"},
		{"under a condition", "if os.environ.get('RAW'):\n    escape, other = raw, 1\n"},
		{"with", "from contextlib import nullcontext\nwith nullcontext(raw) as escape:\n    pass\n"},
	} {
		for place, handler := range map[string]string{"top": reboundTop, "called": reboundCalled} {
			t.Run(tt.name+"/"+place, func(t *testing.T) {
				source := tt.source + handler
				r := reboundReport(t, source)
				if got, want := readingEntries(t, r), []string{"GET /v0 xss=unknown"}; !slices.Equal(got, want) {
					t.Errorf("entries %q, want %q", got, want)
				}
				if got, want := openNames(r), []string{fmt.Sprintf("escape:%d", lineOf(t, source, "escape(request"))}; !slices.Equal(got, want) {
					t.Errorf("open names %q, want %q", got, want)
				}
			})
		}
	}
}

// TestReboundImportObject holds the same for an object and a class. In a function that the file
// calls, the handler already takes these along, so only the handler at the top is new.
func TestReboundImportObject(t *testing.T) {
	for _, value := range []string{"Raw()", "Raw"} {
		for _, form := range []string{"escape, other = %s, 1\n", "for escape in [%s]:\n    pass\n", "def init():\n    global escape\n    escape = %s\ninit()\n"} {
			source := fmt.Sprintf(form, value) + reboundTop
			t.Run(strings.SplitN(source, "\n", 2)[0]+" "+value, func(t *testing.T) {
				if got, want := readingEntries(t, reboundReport(t, source)), []string{"GET /v0 xss=unknown"}; !slices.Equal(got, want) {
					t.Errorf("entries %q, want %q", got, want)
				}
			})
		}
	}
}

// TestReboundControls holds what stays as it was: a name with one meaning keeps it, and a plain
// assignment is read.
func TestReboundControls(t *testing.T) {
	const encoded, unknown = "GET /v0 xss=encoded", "GET /v0 xss=unknown"
	for _, tt := range []struct{ name, source, want string }{
		{"bound once", "", encoded},
		{"a plain assignment", "escape = Raw()\n", unknown},
		{"a function that only reads the global name", "def init():\n    global escape\n    return escape('x')\n", encoded},
		{"a function that repeats the import", "def init():\n    global escape\n    from markupsafe import escape\n", encoded},
		{"a name of another function", "def other():\n    escape, x = raw, 1\n    return escape\n", encoded},
		{"a name of a function around another", "def other():\n    escape = 1\n    def inner():\n        nonlocal escape\n        escape = raw\n    return inner\n", encoded},
		{"a name of a class", "class Other:\n    escape, x = raw, 1\n", encoded},
		{"a name of a comprehension", "found = [escape for escape in range(3)]\n", encoded},
		{"a type without a value", "escape: object\n", encoded},
		{"handed to a call", "print(escape, [escape], {'e': escape})\n", encoded},
		{"another name", "other, x = raw, 1\n", encoded},
	} {
		for place, handler := range map[string]string{"top": reboundTop, "called": reboundCalled} {
			t.Run(tt.name+"/"+place, func(t *testing.T) {
				r := reboundReport(t, tt.source+handler)
				if got, want := readingEntries(t, r), []string{tt.want}; !slices.Equal(got, want) {
					t.Errorf("entries %q, want %q", got, want)
				}
				if got := openNames(r); len(got) > 0 {
					t.Errorf("open names %q, want none", got)
				}
			})
		}
	}
}

// TestReboundOwnName holds that a name of the handler, or of the function around it, is the one
// that counts, whatever the file does with the name.
func TestReboundOwnName(t *testing.T) {
	const local = "from markupsafe import escape\n"
	for _, tt := range []struct {
		name, handler, want string
		open                int // gaps: an import that hides a name of the file has one
	}{
		{"an import of the handler", strings.Replace(reboundTop, "    return", "    "+local+"    return", 1), "encoded", 0},
		{"an import of the function around", strings.Replace(reboundCalled, "    @app", "    "+local+"    @app", 1), "encoded", 1},
		{"a value of the handler", strings.Replace(reboundTop, "    return", "    escape = raw\n    return", 1), "unknown", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := reboundReport(t, "escape, other = raw, 1\n"+tt.handler)
			if got, want := readingEntries(t, r), []string{"GET /v0 xss=" + tt.want}; !slices.Equal(got, want) {
				t.Errorf("entries %q, want %q", got, want)
			}
			if got := openNames(r); len(got) != tt.open {
				t.Errorf("open names %q, want %d", got, tt.open)
			}
		})
	}
}

// TestReboundNames holds that the rule is one of names, not of the function escape: a module, a
// function of the project, one of the file and one of the language lose their protection too.
func TestReboundNames(t *testing.T) {
	for _, tt := range []struct{ name, before, other, value string }{
		{"html", "class Page:\n    escape = staticmethod(raw)\n", "Page", "html.escape(request.args['q'])"},
		{"clean", "", "raw", "clean(request.args['q'])"},
		{"own", "def own(v):\n    return escape(v)\n", "raw", "own(request.args['q'])"},
		{"int", "", "raw", "str(int(request.args['q']))"},
		{"bool", "", "raw", "str(bool(request.args['q']))"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			handler := "@app.get('/v0')\ndef v0():\n    return '<p>' + " + tt.value + "\n"
			if got, want := readingEntries(t, reboundReport(t, tt.before+handler)), []string{"GET /v0 xss=encoded"}; !slices.Equal(got, want) {
				t.Errorf("control: entries %q, want %q", got, want)
			}
			source := tt.before + tt.name + ", other = " + tt.other + ", 1\n" + handler
			r := reboundReport(t, source)
			if got, want := readingEntries(t, r), []string{"GET /v0 xss=unknown"}; !slices.Equal(got, want) {
				t.Errorf("entries %q, want %q", got, want)
			}
			if got, want := openNames(r), []string{fmt.Sprintf("%s:%d", tt.name, lineOf(t, source, tt.value))}; !slices.Equal(got, want) {
				t.Errorf("open names %q, want %q", got, want)
			}
		})
	}
}

// TestReboundFilename holds the same for the protection of a path.
func TestReboundFilename(t *testing.T) {
	const handler = "@app.get('/v0')\ndef v0():\n    open('/data/' + secure_filename(request.args['q']))\n    return 'x'\n"
	for source, want := range map[string]string{"": "guarded", "for secure_filename in [raw]:\n    pass\n": "unknown"} {
		uses := usesOf(reboundReport(t, source+handler), "path_traversal_candidate", "")
		if len(uses) != 1 || uses[0].Path == nil || len(uses[0].Path.Paths) != 1 || uses[0].Path.Paths[0].Protection != want {
			t.Errorf("%q: records %+v, want one that is %s", source, uses, want)
		}
	}
}

// TestReboundInAnotherFile holds that the rule applies in the file that binds the name, also when
// the handler imports it from there.
func TestReboundInAnotherFile(t *testing.T) {
	for source, want := range map[string]string{"": "encoded", "escape, other = (lambda v: v), 1\n": "unknown", "def init():\n    global escape\n    escape = str\ninit()\n": "unknown"} {
		r := pythonReport(t, map[string]string{
			"safe.py": "from markupsafe import escape\n" + source,
			"app.py":  "from flask import Flask, request\nfrom safe import escape\napp = Flask(__name__)\n" + reboundTop,
		})
		if got, want := readingEntries(t, r), []string{"GET /v0 xss=" + want}; !slices.Equal(got, want) {
			t.Errorf("%q: entries %q, want %q", source, got, want)
		}
	}
}

// TestReboundOperation holds that an operation under such a name has no record, as with a plain
// assignment, and that the entry says which name is not known.
func TestReboundOperation(t *testing.T) {
	const handler = "@app.get('/v0')\ndef v0():\n    os.system('ls ' + request.args['q'])\n    return 'x'\n"
	source := "class Shell:\n    def system(self, command):\n        pass\nfor os in [Shell()]:\n    pass\n" + handler
	r := reboundReport(t, source)
	if uses := usesOf(r, "command_execution_candidate", ""); len(uses) != 0 {
		t.Errorf("%d records of a name that is not known, want 0", len(uses))
	}
	if got, want := openNames(r), []string{fmt.Sprintf("os:%d", lineOf(t, source, "os.system"))}; !slices.Equal(got, want) {
		t.Errorf("open names %q, want %q", got, want)
	}
	if uses := usesOf(reboundReport(t, handler), "command_execution_candidate", ""); len(uses) != 1 {
		t.Errorf("control: %d records, want 1", len(uses))
	}
}
