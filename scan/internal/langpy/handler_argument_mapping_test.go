package langpy

import "testing"

func TestPythonHandlerImportMapping(t *testing.T) {
	const head = aroundFlask + "\ndef present(prefix='', x=''):\n    return escape(x)\n@app.get('/card')\ndef card():\n    from fields import original as present\n    return '<p>' + present("
	const value = "request.args['name']"
	for _, tc := range []struct{ name, params, args, want string }{
		{"comment before keyword", "x", "# display name\n        x=" + value, "raw"},
		{"comment before positional", "x", "# display name\n        " + value, "raw"},
		{"line continuation", "x", "\\\n        x=" + value, "raw"},
		{"typed default", "prefix: str='', # name\n        x: str=''", "'a', # display\n        x=" + value, "raw"},
		{"positional only", "prefix, /, x", "'a', # display\n        " + value, "raw"},
		{"trailing comment", "x", value + ", # ok\n    ", "raw"},
		{"duplicate", "x", "'a', x=" + value, "unknown"},
		{"unmatched keyword", "x=''", "other=" + value, "unknown"},
		{"excess positional", "x", "'a', " + value, "unknown"},
		{"missing required", "x,y", value, "unknown"},
		{"positional only by name", "x, /", "x=" + value, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": head + tc.args + ")\n", "fields.py": "def original(" + tc.params + "):\n    return x\n"})
			out := usesOf(r, "xss_candidate", "")
			if len(out) != 1 || out[0].XSS.Protection != tc.want || tc.want == "unknown" && !gapKind(out[0].Gaps, "python_parameter_unresolved") {
				t.Errorf("expected %s with binding evidence, got %v", tc.want, readingEntries(t, r))
			}
		})
	}
}

func TestPythonHandlerImportKeywordReadOnce(t *testing.T) {
	const app = aroundFlask + `
def present(x):
    return escape(x)
@app.get('/card')
def card():
    from fields import original as present
    return str(present(x=os.system(request.args['name'])))
`
	r := pythonReport(t, map[string]string{"app.py": app, "fields.py": "def original(x):\n    return x\n"})
	if got := len(commandRoutes(r)["/card"]); got != 1 {
		t.Errorf("got %d commands, want one", got)
	}
}
