package langpy

import "testing"

func TestPythonHandlerImportNestedInputs(t *testing.T) {
	const head = aroundFlask + "import fields\n" + `
def present(x):
    return escape(x)

@app.get('/card')
def card():
    from fields import original as present
    return '<p>' + `
	const value = "request.args['q']"
	const helpers = "def second(prefix='',x=''):\n    return x\ndef original(x):\n    return "
	for _, tc := range []struct{ name, call, expr, want string }{
		{"same helper as keyword", "present(x=fields.original(x=" + value + "))", "x", "raw"},
		{"forward keyword", "present(" + value + ")", "second(x=x)", "raw"},
		{"forward mapping", "present(" + value + ")", "second(**{'x':x})", "unknown"},
		{"forward list", "present(" + value + ")", "second(*['',x])", "unknown"},
		{"forward named and mapping", "present(" + value + ")", "second(prefix='',**{'x':x})", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": head + tc.call + "\n", "fields.py": helpers + tc.expr + "\n"})
			out := usesOf(r, "xss_candidate", "")
			if len(out) != 1 || out[0].XSS.Protection != tc.want || gapKind(out[0].Gaps, "work_limit") || tc.want == "unknown" && !gapKind(out[0].Gaps, "python_parameter_unresolved") {
				t.Errorf("expected %s with no work limit, got %v", tc.want, readingEntries(t, r))
			}
		})
	}
}
