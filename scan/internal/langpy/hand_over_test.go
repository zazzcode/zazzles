package langpy

import (
	"fmt"
	"slices"
	"testing"
)

// handOverFile has a class that returns its argument as it is, both as Raw(v) and as Raw()(v).
const handOverFile = "class Raw(str):\n    def __call__(self, v):\n        return v\n"

// TestHandOverModule holds that a module of the project is no text for the handler. As an empty
// text it would make the condition false, and the raw output behind it would have no record. The
// path comes from the call, so no other entry has that output.
func TestHandOverModule(t *testing.T) {
	const handler = "    @app.get(path)\n    def v0():\n        if mod:\n            return '<p>' + request.args['q']\n        return 'x'\n"
	for _, tt := range []struct{ name, source string }{
		{"as an argument", "def setup(path, mod):\n" + handler + "setup('/v0', m)\n"},
		{"under a name of the function", "def setup(path):\n    mod = m\n" + handler + "setup('/v0')\n"},
		{"under a name of the file", "mod = m\ndef setup(path):\n" + handler + "setup('/v0')\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": handOverFile, "app.py": readingFlask + "import m\n" + tt.source})
			if got, want := readingEntries(t, r), []string{"GET /v0 xss=raw"}; !slices.Equal(got, want) {
				t.Errorf("entries %q, want %q", got, want)
			}
			if slices.Contains(handlerConstants(r), "mod") {
				t.Error("the module is a constant of the handler")
			}
		})
	}
}

// TestHandOverFileObject holds that an object which the file has under the name of an imported
// escaping function hides that function, in forms that only the followed call reads. No function
// around the handler binds the name, so openEnclosingNames does not take it. The object and
// its class return the argument as it is: called encoded, the output would count as safe.
func TestHandOverFileObject(t *testing.T) {
	const handler = "    @app.get(path)\n    def v0():\n        return '<p>' + escape(request.args['q'])\nsetup('/v0')\n"
	for _, tt := range []struct{ name, source, want string }{
		{"control: the imported function", "def setup(path):\n" + handler, "GET /v0 xss=encoded"},
		{"one of two names", "escape, other = Raw(), 1\ndef setup(path):\n" + handler, "GET /v0 xss=unknown"},
		{"a class, one of two names", "escape, other = Raw, 1\ndef setup(path):\n" + handler, "GET /v0 xss=unknown"},
		{"the name of a loop", "for escape in [Raw()]:\n    pass\ndef setup(path):\n" + handler, "GET /v0 xss=unknown"},
		{"a global statement", "def setup(path):\n    global escape\n    escape = Raw()\n" + handler, "GET /v0 xss=unknown"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": handOverFile, "app.py": readingFlask + "from m import Raw\n" + tt.source})
			if got, want := readingEntries(t, r), []string{tt.want}; !slices.Equal(got, want) {
				t.Errorf("entries %q, want %q", got, want)
			}
		})
	}
}

// TestHandOverObjectGap holds that a record which uses such an object says which value is not
// known and where the file sets it. An unknown value without the gap would not name the cause.
func TestHandOverObjectGap(t *testing.T) {
	const sql = "    @app.get(path)\n    def v0():\n        sqlite3.connect('d').execute('SELECT ' + thing)\nsetup('/v0')\n"
	const page = "    @app.get(path)\n    def v0():\n        return '<p>' + str(thing) + request.args['q']\nsetup('/v0')\n"
	const two, global = "thing, other = Raw(), 1\ndef setup(path):\n", "def setup(path):\n    global thing\n    thing = Raw()\n"
	for _, tt := range []struct {
		name, source, kind string
		line               int // of the assignment
	}{
		{"SQL, one of two names", two + sql, "sql_query_candidate", 7},
		{"SQL, a global statement", global + sql, "sql_query_candidate", 9},
		{"a page, one of two names", two + page, "xss_candidate", 7},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"m.py": handOverFile, "app.py": readingFlask + "from m import Raw\n" + tt.source})
			uses := usesOf(r, tt.kind, "")
			if len(uses) != 1 {
				t.Fatalf("%d records, want 1", len(uses))
			}
			var got []string
			for _, g := range uses[0].Gaps {
				if g.Kind == "python_value_unresolved" {
					got = append(got, fmt.Sprintf("%s:%d %s", g.At.File, g.At.StartLine, g.Detail))
				}
			}
			if want := []string{fmt.Sprintf("app.py:%d Value definition is not resolved: thing", tt.line)}; !slices.Equal(got, want) {
				t.Errorf("gaps %q, want %q", got, want)
			}
		})
	}
}
