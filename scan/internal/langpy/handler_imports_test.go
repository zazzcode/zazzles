package langpy

import (
	"slices"
	"testing"
)

func TestPythonHandlerImport(t *testing.T) {
	const file = aroundFlask + `
def format_name(x):
    return escape(x)
@app.get('/file')
def file_page():
    return '<p>' + format_name(request.args['q'])

@app.get('/local')
def local_page():
    `
	for _, tc := range []struct{ name, top, statement, call, want string }{
		{"from import", "", "from fields import original as format_name", "format_name", "raw"},
		{"module alias", "import views as helpers\n", "import fields as helpers", "helpers.original", "raw"},
		{"alternative imports", "", "if os.getenv('FORMAT'):\n        from views import original as format_name\n    else:\n        from fields import original as format_name", "format_name", "unknown"},
		{"conditional import", "", "if os.getenv('FORMAT'):\n        from views import original as format_name", "format_name", "unknown"},
		{"unresolved", "", "from missing import other as format_name", "format_name", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.top + file + tc.statement + "\n    return '<p>' + " + tc.call + "(request.args['q'])\n"
			r := pythonReport(t, map[string]string{
				"app.py":    source,
				"fields.py": "def original(v):\n    return v\n",
				"views.py":  "from markupsafe import escape\ndef original(v):\n    return escape(v)\n",
			})
			want := []string{"GET /file xss=encoded", "GET /local xss=" + tc.want}
			if got := readingEntries(t, r); !slices.Equal(got, want) {
				t.Errorf("entries %q, want %q", got, want)
			}
		})
	}
}
