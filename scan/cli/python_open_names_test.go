package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestPythonOpenNamesStatus runs a scan without a model, from the source to the status of the
// finding. A page whose escaping function has a name that a file binds again in a way that is not
// read needs a review; without that line it is protected. A plain assignment is read.
func TestPythonOpenNamesStatus(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	const (
		module  = "from markupsafe import escape\ndef raw(v):\n    return v\ndef clean(v):\n    return escape(v)\n"
		flask   = "from flask import Flask, request\nfrom jinja2 import Environment, FileSystemLoader\nfrom pathlib import Path\nfrom m import raw, clean\napp = Flask(__name__)\n"
		handler = "@app.get('/v0')\ndef v0():\n"
		fastapi = "from fastapi import FastAPI\nfrom fastapi.responses import HTMLResponse\napp = FastAPI()\n"
	)
	for _, tt := range []struct {
		name         string
		module, open string // the line that binds the name again, in m.py or in app.py
		before, app  string
		status       string // with that line
	}{
		{"an import in the handler", "clean, other = raw, 1\n", "", flask, handler + "    from m import clean\n    return '<p>' + clean(request.args['q'])\n", "needs_review"},
		{"an import in a followed function", "clean, other = raw, 1\n", "", flask, "def tidy(v):\n    from m import clean\n    return clean(v)\n" + handler + "    return '<p>' + tidy(request.args['q'])\n", "needs_review"},
		{"an argument of an object of the file", "", "FileSystemLoader, other = raw, 1\n", flask,
			"env = Environment(autoescape=True, loader=FileSystemLoader(Path(__file__).parent / 'templates'))\n" + handler + "    return env.get_template('a.html').render(q=request.args['q'])\n", "needs_review"},
		{"a type of a parameter", "", "int, other = str, 1\n", fastapi, "@app.get('/v0', response_class=HTMLResponse)\ndef v0(q: int):\n    return '<p>' + str(q)\n", "needs_evidence"},
		{"a type that is assigned", "", "int = str\n", fastapi, "@app.get('/v0', response_class=HTMLResponse)\ndef v0(q: int):\n    return '<p>' + str(q)\n", "poor_practice"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, again := range []bool{false, true} {
				files, want := map[string]string{"m.py": module, "app.py": tt.before + tt.app, "templates/a.html": "<p>{{ q }}</p>"}, "protected_for_claim"
				if again {
					files["m.py"], files["app.py"], want = module+tt.module, tt.before+tt.open+tt.app, tt.status
				}
				root := t.TempDir()
				for name, text := range files {
					path := filepath.Join(root, name)
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				var out, stderr bytes.Buffer
				if code := run([]string{"--analyze", "--json", root}, &out, &stderr); code != exitOK {
					t.Fatalf("code=%d stderr=%s", code, stderr.String())
				}
				var r analysis.AnalysisReport
				if err := json.Unmarshal(out.Bytes(), &r); err != nil {
					t.Fatal(err)
				}
				var got []string
				for i, u := range r.Uses {
					if u.XSS != nil {
						got = append(got, r.Findings[i].Status)
					}
				}
				if len(got) != 1 || got[0] != want {
					t.Errorf("bound again %t: statuses %q, want %q", again, got, want)
				}
			}
		})
	}
}
