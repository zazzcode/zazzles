package langpy

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Exercise the switch with the original spellings, independently of import resolution.
func declaredFrameworkResult(t *testing.T, name, args string, trusted bool) (pythonValue, []analysis.CandidateUse) {
	t.Helper()
	s, m, _, _ := pythonWitnessTestFixture(t, "def f(x):\n    "+name+"("+args+")\n")
	fn := m.funcs["f"]
	call := finalNameCalls(t, fn, 1)[0]
	f := pythonWitnessTestFlow(s, m, new(int))
	source := m.evidence("input_source", fn.ChildByFieldName("parameters").NamedChild(0))
	input := pythonValue{deps: []pythonDep{{dep: analysis.Dependency{Source: source}, protection: "raw"}}}
	if trusted {
		input = pyTransfer(input, m.evidence("trusted_html_wrapper", fn))
	}
	f.env["x"] = input
	nodes, values, all, _, _ := f.callArgumentsKW(call)
	got, ok := f.frameworkCall(call, name, nodes, values, all)
	if !ok {
		t.Fatalf("%s(%s) missed", name, args)
	}
	short := name[strings.LastIndexByte(name, '.')+1:]
	for _, miss := range []string{short, strings.ToUpper(name), name + "_extra"} {
		if _, ok := f.frameworkCall(call, miss, nodes, values, all); ok {
			t.Errorf("unexpected match for %q", miss)
		}
	}
	return got, f.report.Uses
}

func TestPythonFrameworkDeclaredInput(t *testing.T) {
	got, uses := declaredFrameworkResult(t, "flask.request.get_json", "", false)
	if len(uses) != 0 || len(got.deps) != 1 {
		t.Fatalf("got %d uses and %d dependencies", len(uses), len(got.deps))
	}
	d := got.deps[0]
	if d.container != "json" || d.key != "" || d.protection != "raw" || d.dep.Source.Kind != "input_source" || d.dep.Source.Text != "flask.request.get_json()" {
		t.Errorf("unexpected JSON source %+v", d)
	}
}

func TestPythonFrameworkDeclaredBindings(t *testing.T) {
	for _, tc := range []struct{ name, binding, driver string }{
		{"sqlite3.connect", "db_connection", "sqlite3"},
		{"psycopg.connect", "db_connection", "psycopg"},
		{"psycopg2.connect", "db_connection", "psycopg2"},
		{"pymysql.connect", "db_connection", "pymysql"},
		{"mysql.connector.connect", "db_connection", "mysql.connector"},
		{"jinja2.Environment", "jinja_environment", ""},
		{"jinja2.environment.Environment", "jinja_environment", ""},
		{"jinja2.sandbox.SandboxedEnvironment", "jinja_environment", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, uses := declaredFrameworkResult(t, tc.name, "x", false)
			if got.binding != tc.binding || got.driver != tc.driver || got.rendered || len(got.deps) != 0 || len(uses) != 0 {
				t.Errorf("got %q driver %q rendered %t, %d dependencies and %d uses", got.binding, got.driver, got.rendered, len(got.deps), len(uses))
			}
			if len(got.evidence) != 1 || got.evidence[0].Kind != "sink_binding" || got.evidence[0].Text != tc.name+"(x)" {
				t.Errorf("binding evidence %v", got.evidence)
			}
		})
	}
}

func TestPythonFrameworkDeclaredResponses(t *testing.T) {
	for _, tc := range []struct {
		name, args, binding string
		deps                int
		sink                string
	}{
		{"flask.send_file", "x", "non_html", 0, ""},
		{"flask.send_from_directory", "'public', x", "non_html", 0, ""},
		{"fastapi.responses.FileResponse", "x", "non_html", 0, ""},
		{"starlette.responses.FileResponse", "x", "non_html", 0, ""},
		{"flask.jsonify", "x", "json", 1, ""},
		{"fastapi.responses.JSONResponse", "x", "json", 1, ""},
		{"starlette.responses.JSONResponse", "x", "json", 1, ""},
		{"fastapi.responses.HTMLResponse", "x", "", 1, "html_response"},
		{"starlette.responses.HTMLResponse", "x", "", 1, "html_response"},
		{"django.http.HttpResponse", "x", "", 1, "html_response"},
		{"pyramid.response.Response", "x", "", 1, "html_response"},
		{"aiohttp.web.Response", "x", "non_html", 1, ""},
		{"django.http.HttpResponse", "x, content_type='text/plain'", "non_html", 1, ""},
		{"pyramid.response.Response", "x, content_type='application/json'", "non_html", 1, ""},
		{"aiohttp.web.Response", "x, content_type='text/html; charset=utf-8'", "", 1, "html_response"},
		{"aiohttp.web.Response", "x, content_type=other", "non_html", 1, ""},
		{"flask.render_template", "'page.html', extra=x", "", 0, "template_render"},
	} {
		t.Run(tc.name+"("+tc.args+")", func(t *testing.T) {
			got, uses := declaredFrameworkResult(t, tc.name, tc.args, false)
			if !got.rendered || got.binding != tc.binding || len(got.deps) != tc.deps {
				t.Fatalf("got rendered %t, binding %q, %d dependencies", got.rendered, got.binding, len(got.deps))
			}
			if len(got.deps) == 1 && got.deps[0].dep.Source.Text != "x" {
				t.Errorf("unexpected response source %v", got.deps[0].dep.Source)
			}
			if tc.sink == "" {
				if len(uses) != 0 {
					t.Errorf("unexpected uses %v", uses)
				}
				return
			}
			if len(uses) != 1 || uses[0].Sink.Kind != tc.sink || len(uses[0].Dependencies) != 1 || uses[0].Dependencies[0].Source.Text != "x" {
				t.Fatalf("expected %s with x, got %v", tc.sink, uses)
			}
			if tc.sink == "html_response" && (uses[0].XSS == nil || uses[0].XSS.OutputContext != "html_text" || uses[0].XSS.ContentType != "text/html") {
				t.Errorf("HTML facts %v", uses[0].XSS)
			}
		})
	}
}

func TestPythonFrameworkDeclaredTransfers(t *testing.T) {
	for _, tc := range []struct {
		name, args, kind, protection string
		trusted                      bool
	}{
		{"markupsafe.Markup", "x", "trusted_html_wrapper", "raw", false},
		{"django.utils.safestring.mark_safe", "x", "trusted_html_wrapper", "raw", false},
		{"django.utils.safestring.SafeString", "x", "trusted_html_wrapper", "raw", false},
		{"django.template.defaultfilters.safe", "x", "trusted_html_wrapper", "raw", false},
		{"markupsafe.escape", "x", "html_encoder", "encoded", false},
		{"markupsafe.escape", "x, quote=False", "html_encoder", "encoded", false},
		{"markupsafe.escape", "x", "html_encoder", "raw", true},
		{"html.escape", "x", "html_encoder", "encoded", true},
		{"html.escape", "x, quote=True", "html_encoder", "encoded", false},
		{"html.escape", "x, quote=False", "html_encoder", "text_encoded", false},
		{"html.escape", "x, quote=flag", "html_encoder", "text_encoded", false},
	} {
		name := tc.name + "(" + tc.args + ")"
		if tc.trusted {
			name += "/trusted"
		}
		t.Run(name, func(t *testing.T) {
			got, uses := declaredFrameworkResult(t, tc.name, tc.args, tc.trusted)
			if len(uses) != 0 || got.rendered || len(got.deps) != 1 {
				t.Fatalf("got %d uses, rendered %t, %d dependencies", len(uses), got.rendered, len(got.deps))
			}
			d := got.deps[0]
			if d.protection != tc.protection || d.dep.Source.Text != "x" || len(d.dep.Transfers) == 0 || d.dep.Transfers[len(d.dep.Transfers)-1].Kind != tc.kind {
				t.Errorf("got %s with transfers %v", d.protection, d.dep.Transfers)
			}
		})
	}
}

func TestPythonFrameworkDeclaredTemplate(t *testing.T) {
	for _, tc := range []struct {
		args, escape string
		deps         int
	}{
		{"x", "raw", 1},
		{"x, autoescape=True", "encoded", 1},
		{"x, autoescape=False", "raw", 1},
		{"x, autoescape=flag", "unknown", 1},
		{"source=x", "raw", 0},
	} {
		t.Run(tc.args, func(t *testing.T) {
			got, uses := declaredFrameworkResult(t, "jinja2.Template", tc.args, false)
			if len(uses) != 0 || got.rendered || got.binding != "jinja_template" || got.templateEscape != tc.escape || len(got.deps) != tc.deps {
				t.Fatalf("got %d uses, rendered %t, binding %q, escape %q and %d dependencies", len(uses), got.rendered, got.binding, got.templateEscape, len(got.deps))
			}
			if tc.deps == 1 {
				d := got.deps[0].dep
				if d.Source.Text != "x" || len(d.Transfers) != 2 || d.Transfers[0].Kind != "value_reference" || d.Transfers[1].Kind != "template_source_construction" {
					t.Errorf("template source %v with transfers %v", d.Source, d.Transfers)
				}
			}
		})
	}
}

func TestPythonFrameworkContextFlask(t *testing.T) {
	uses := pythonXSSOnly(analyzeFiles(t, map[string]string{"app.py": `from flask import Flask, request, render_template
app = Flask(__name__)
@app.get('/view')
def view():
    return render_template('view.html', extra=request.args.get('e'))
`, "templates/view.html": "{% include 'part.html' %}", "templates/part.html": "<p>{{ extra }}</p>"}).Uses)
	if len(uses) != 1 {
		t.Fatalf("renders %d", len(uses))
	}
	u := uses[0]
	hasExtra := func(e analysis.Evidence) bool { return e.Text == "request.args.get('e')" }
	if len(u.Dependencies) != 1 || !slices.ContainsFunc(u.Dependencies[0].Transfers, hasExtra) {
		t.Fatalf("extra dependency %+v", u.Dependencies)
	}
	if u.Sink.Kind != analysis.TemplateRender || pageSources(u) != "request.args" || u.Sink.Span.File != "app.py" ||
		u.XSS == nil || u.XSS.ContentType != "text/html" || u.APIModel == nil || u.APIModel.ID != "python-html-output-v1" {
		t.Fatalf("render %s %s %+v %+v", u.Sink.Kind, pageSources(u), u.XSS, u.APIModel)
	}
}

func TestPythonFrameworkContextRoute(t *testing.T) {
	for _, tt := range []struct {
		option string
		want   int
	}{
		{", response_class=fastapi.responses.HTMLResponse", 1},
		{", response_class=starlette.responses.HTMLResponse", 0},
		{"", 0},
	} {
		uses := pythonXSSOnly(analyzeFiles(t, map[string]string{"app.py": `import fastapi.responses
import starlette.responses
from fastapi import FastAPI
app = FastAPI()
@app.get('/view'` + tt.option + `)
def view(q: str):
    return q
`}).Uses)
		if len(uses) != tt.want || tt.want == 1 && (uses[0].XSS == nil || uses[0].XSS.ContentType != "text/html") {
			t.Errorf("%q: HTML uses %d, want %d", tt.option, len(uses), tt.want)
		}
	}
}

func TestPythonFrameworkContextForm(t *testing.T) {
	for _, tt := range []struct {
		call string
		want bool
	}{
		{"render_template", true},
		{"render_template_string", false},
	} {
		r := analyzeFiles(t, map[string]string{"app.py": `from flask import Flask, request, render_template, render_template_string
import sqlite3
app = Flask(__name__)
@app.post('/signup')
def signup():
    email = request.form.get('email')
    db = sqlite3.connect(':memory:')
    db.execute('INSERT INTO users (email) VALUES (?)', (email,))
    return ` + tt.call + `('signup.html')
`, "templates/signup.html": `<form method="POST" action="{{ url_for('signup') }}"><input name="email" required></form>`})
		u := kindUse(t, r, "sql_query_candidate")
		found := false
		for _, e := range u.Context {
			if e.Kind == "form_field_requirement" && e.Span.File == "templates/signup.html" {
				found = true
			}
		}
		if found != tt.want || !gapKind(u.Gaps, "input_validation_absent") {
			t.Errorf("%s: policy %v, gaps %+v", tt.call, found, u.Gaps)
		}
	}
}

func TestPythonFrameworkContextFile(t *testing.T) {
	for _, tt := range []struct{ op, args, protection, contract string }{
		{"flask.send_file", "name", "raw", analysispacks.FlaskSendContract},
		{"flask.send_from_directory", "'/srv', name", "guarded", analysispacks.FlaskSendContract},
		{"flask.send_from_directory", "request.args.get('dir'), name", "raw", analysispacks.FlaskSendContract},
		{"fastapi.responses.FileResponse", "name", "raw", analysispacks.StarletteFileContract},
		{"starlette.responses.FileResponse", "name", "raw", analysispacks.StarletteFileContract},
	} {
		r := analyzeFiles(t, map[string]string{"app.py": `import flask
import fastapi.responses
import starlette.responses
from flask import Flask, request
app = Flask(__name__)
@app.get('/file')
def view():
    name = request.args.get('name')
    return ` + tt.op + "(" + tt.args + ")\n"})
		u := kindUse(t, r, "path_traversal_candidate")
		var guards []string
		if tt.protection == "guarded" {
			guards = []string{"framework_root"}
		}
		checkPathCase(t, tt.op, u, pathCase{operation: tt.op, role: "read", protection: tt.protection, guards: guards})
		if u.Path.ContractID != tt.contract || len(u.Path.Operands) != 1 || len(u.Dependencies) != 1 || pageSources(u) != "request.args" {
			t.Fatalf("%s: path %+v sources %s", tt.op, u.Path, pageSources(u))
		}
		operand := u.Path.Operands[0]
		if len(operand.Context) != 1 || u.Context[operand.Context[0]].Text != "name" {
			t.Errorf("%s: operand %+v", tt.op, operand)
		}
	}
}

func TestPythonFrameworkContextLoader(t *testing.T) {
	for _, tt := range []struct{ ctor, kind, file, protection string }{
		{"jinja2.Environment", "template_output", "views/item.html", "encoded"},
		{"jinja2.environment.Environment", "html_return", "app.py", "unknown"},
		{"jinja2.sandbox.SandboxedEnvironment", "html_return", "app.py", "unknown"},
	} {
		uses := pythonXSSOnly(analyzeFiles(t, map[string]string{"app.py": `from pathlib import Path
from flask import Flask, request
import jinja2
import jinja2.environment
import jinja2.sandbox
env = ` + tt.ctor + `(loader=jinja2.FileSystemLoader(Path(__file__).parent / 'views'), autoescape=True)
app = Flask(__name__)
@app.get('/view')
def view():
    return env.get_template('item.html').render(q=request.args.get('q'))
`, "views/item.html": "<p>{{ q }}</p>"}).Uses)
		if len(uses) != 1 {
			t.Fatalf("%s: outputs %d", tt.ctor, len(uses))
		}
		u := uses[0]
		if u.XSS == nil {
			t.Fatalf("%s: missing output facts", tt.ctor)
		}
		if u.Sink.Kind != tt.kind || u.Sink.Span.File != tt.file || u.XSS.Protection != tt.protection {
			t.Errorf("%s: %s %s %s", tt.ctor, u.Sink.Kind, u.Sink.Span.File, u.XSS.Protection)
		}
	}
}

// Read the module assignment directly. A previously bound env would skip the lookup.
func TestPythonFrameworkMaker(t *testing.T) {
	for _, name := range []string{"jinja2.Environment", "jinja2.environment.Environment", "jinja2.sandbox.SandboxedEnvironment", "jinja2.Template"} {
		t.Run(name, func(t *testing.T) {
			src := "import jinja2\nenv = " + name + "()\ndef f(x):\n    return env.from_string(x)\n"
			s, m, _, _ := pythonWitnessTestFixture(t, src)
			f := pythonWitnessTestFlow(s, m, new(int))
			v, found := f.madeObject(m.funcs["f"], "env")
			if name == "jinja2.Template" {
				if found {
					t.Errorf("unexpected binding %q for a template", v.binding)
				}
				return
			}
			if !found || v.binding != "jinja_environment" || len(v.evidence) != 1 || v.evidence[0].Kind != "sink_binding" || v.evidence[0].Text != name+"()" {
				t.Errorf("environment at %s() = %t, %q, %v", name, found, v.binding, v.evidence)
			}
		})
	}
}

func TestPythonFrameworkSummary(t *testing.T) {
	for _, module := range []string{"html", "markupsafe", "other"} {
		t.Run(module, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "import "+module+" as enc\ndef f(x):\n    return enc.escape(x)\n")
			call := finalNameCalls(t, m.funcs["f"], 1)[0]
			c := pythonWitnessCompiler{set: s, plan: &pythonWitnessPlan{module: m}}
			if got, want := c.nativeCall(call), module != "other"; got != want {
				t.Errorf("imported escape = %t, want %t", got, want)
			}
			c.defined = map[string]bool{"enc": true}
			if c.nativeCall(call) {
				t.Error("accepted a locally bound root")
			}
		})
	}
}

func TestPythonFrameworkTemplateSource(t *testing.T) {
	for _, tc := range []struct {
		args string
		want int
	}{{"value", 1}, {"source=value", 0}} {
		t.Run(tc.args, func(t *testing.T) {
			src := "import jinja2\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.route('/view')\ndef view():\n    value = request.args.get('v')\n    return jinja2.Template(" + tc.args + ")\n"
			report, err := Analyze(pythonFixture(t, map[string]string{"app.py": src}), "")
			if err != nil {
				t.Fatal(err)
			}
			uses := usesOf(report, "template_injection_candidate", "")
			if len(uses) != tc.want {
				t.Fatalf("got %d template records, want %d", len(uses), tc.want)
			}
			for _, u := range uses {
				if u.Code == nil || u.Code.Operation != "jinja2.Template" || u.Code.ContractID != "python-template-source-v1" || len(u.Dependencies) != 1 {
					t.Errorf("template source = %+v, dependencies %v", u.Code, u.Dependencies)
				}
			}
		})
	}
}

func declaredFrameworkBenchmark(b *testing.B) (*pythonFlow, []*sitter.Node, []string) {
	b.Helper()
	names := []string{"flask.send_file", "fastapi.responses.JSONResponse", "sqlite3.connect", "jinja2.Environment", "html.escape", "flask.other"}
	root := b.TempDir()
	src := "import flask, fastapi, sqlite3, jinja2, html\ndef f(x):\n"
	for _, name := range names {
		src += "    " + name + "(x)\n"
	}
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(src), 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPythonSet(root)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(s.close)
	m := s.modules["app.py"]
	calls := finalNameCalls(b, m.funcs["f"], len(names))
	f := pythonWitnessTestFlow(s, m, new(int))
	f.env["x"] = pythonValue{deps: []pythonDep{{dep: analysis.Dependency{Source: m.evidence("input_source", pyArgs(calls[0])[0])}, protection: "raw"}}}
	for i, call := range calls {
		if q := f.qualified(pyText(m, calledFunction(call))); q != names[i] {
			b.Fatalf("got %q, want %q", q, names[i])
		}
	}
	return f, calls, names
}

func BenchmarkPythonFrameworkDispatch(b *testing.B) {
	f, calls, names := declaredFrameworkBenchmark(b)
	input := f.env["x"]
	values := []pythonValue{input}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		f.frameworkCall(calls[i], names[i], nil, values, input)
		i = (i + 1) % len(calls)
	}
}

func BenchmarkPythonFrameworkCall(b *testing.B) {
	f, calls, _ := declaredFrameworkBenchmark(b)
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		f.call(calls[i])
		i = (i + 1) % len(calls)
	}
}
