package langpy

import (
	"slices"
	"testing"
)

const handOverFile = "class Raw:\n    def __call__(self, v):\n        return v\n"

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
// around the handler binds the name, so openEnclosingNames does not take it. The object returns
// its argument as it is: called encoded, the output would count as safe.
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
