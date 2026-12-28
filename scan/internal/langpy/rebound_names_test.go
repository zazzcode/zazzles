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
		{"a class", "class escape(Raw):\n    pass\n", unknown},
		{"a function that only reads the global name", "def init():\n    global escape\n    return escape('x')\n", encoded},
		{"a function that repeats the import", "def init():\n    global escape\n    from markupsafe import escape\n", encoded},
		{"a name of another function", "def other():\n    escape, x = raw, 1\n    return escape\n", encoded},
		{"a name of a function around another", "def other():\n    escape = 1\n    def inner():\n        nonlocal escape\n        escape = raw\n    return inner\n", encoded},
		{"a name of a class", "class Other:\n    escape, x = raw, 1\n", encoded},
		{"a name of a comprehension", "found = [escape for escape in range(3)]\n", encoded},
		{"a type without a value", "escape: object\n", encoded},
		{"handed to a call", "print(escape, [escape], {'e': escape})\n", encoded},
		{"another name", "other, x = raw, 1\n", encoded},
		{"a global statement of the file", "global escape\n", encoded},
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
// that counts, whatever the file does with the name. So the entry does not name it.
func TestReboundOwnName(t *testing.T) {
	const local = "from markupsafe import escape\n"
	for _, tt := range []struct{ name, handler, want string }{
		{"an import of the handler", strings.Replace(reboundTop, "    return", "    "+local+"    return", 1), "encoded"},
		{"an import of the function around", strings.Replace(reboundCalled, "    @app", "    "+local+"    @app", 1), "encoded"},
		{"a value of the handler", strings.Replace(reboundTop, "    return", "    escape = raw\n    return", 1), "unknown"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := reboundReport(t, "escape, other = raw, 1\n"+tt.handler)
			if got, want := readingEntries(t, r), []string{"GET /v0 xss=" + tt.want}; !slices.Equal(got, want) {
				t.Errorf("entries %q, want %q", got, want)
			}
			if got := openNames(r); len(got) > 0 {
				t.Errorf("open names %q, want none", got)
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
		{"float", "", "raw", "str(float(request.args['q']))"},
		{"bool", "", "raw", "str(bool(request.args['q']))"},
		{"len", "", "raw", "str(len(request.args['q']))"},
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

// TestReboundFilename holds the limit for the protection of a path. The record still says guarded.
func TestReboundFilename(t *testing.T) {
	const handler = "@app.get('/v0')\ndef v0():\n    open('/data/' + secure_filename(request.args['q']))\n    return 'x'\n"
	for source, want := range map[string]string{"": "path_traversal guarded", "for secure_filename in [raw]:\n    pass\n": "path_traversal guarded limited"} {
		if records, _ := reboundRecords(reboundReport(t, source+handler)); !slices.Equal(records, []string{want}) {
			t.Errorf("%q: records %q, want %q", source, records, want)
		}
	}
}

// TestReboundInAnotherFile holds that the rule applies in the file that binds the name, also when
// the handler imports it from there.
func TestReboundInAnotherFile(t *testing.T) {
	for source, want := range map[string]string{"": "xss encoded", "escape, other = (lambda v: v), 1\n": "xss unknown limited", "def init():\n    global escape\n    escape = str\ninit()\n": "xss unknown limited"} {
		for imported, call := range map[string]string{"from safe import escape\n": "escape(", "import safe\n": "safe.escape("} {
			r := pythonReport(t, map[string]string{
				"safe.py": "from markupsafe import escape\n" + source,
				"app.py":  "from flask import Flask, request\n" + imported + "app = Flask(__name__)\n" + strings.Replace(reboundTop, "escape(", call, 1),
			})
			if records, names := reboundRecords(r); !slices.Equal(records, []string{want}) || (source != "") != (len(names) == 1) {
				t.Errorf("%q, %q: records %q, names %q, want %q", source, imported, records, names, want)
			}
		}
	}
}

// reboundRecords lists the records of a report with what they say of the protection, and the names
// that the entries say are not known. A record with a limit of the entry ends in "limited": it is
// never Protected.
func reboundRecords(r *analysis.AnalysisReport) (records, names []string) {
	for _, u := range r.Uses {
		line := strings.TrimSuffix(u.Kind, "_candidate")
		switch {
		case u.Kind == "input_validation_candidate":
			continue
		case u.XSS != nil:
			line += " " + u.XSS.Protection
			for _, p := range u.XSS.Paths {
				if p.Protection != u.XSS.Protection {
					line += " with a path that is " + p.Protection
				}
			}
		case u.Path != nil:
			line += " " + u.Path.Paths[0].Protection
		case u.Command != nil:
			line += " " + u.Command.Paths[0].Protection
		case u.Deserialization != nil:
			line += " " + u.Deserialization.Capability
		}
		if len(analysis.UnreadAround(u)) > 0 {
			line += " limited"
		}
		records = append(records, line)
	}
	for _, name := range openNames(r) {
		name, _, _ = strings.Cut(name, ":")
		names = append(names, name)
	}
	slices.Sort(names)
	return records, slices.Compact(names)
}

// TestReboundOperation holds that an operation, a request object and a followed function keep the
// record that they have without the second binding. When the import works, or when the second
// binding never runs, the operation runs. The entry names the open name and what the handler makes
// with it, and the record is limited.
func TestReboundOperation(t *testing.T) {
	const command = "    subprocess.run(q, shell=True)\n    return 'x'\n"
	for _, tt := range []struct {
		name, before, body string
		records, names     []string
	}{
		{"a fallback of a command", "try:\n    import subprocess, yaml\nexcept ImportError:\n    yaml = subprocess = None\n", command, []string{"command_execution raw"}, []string{"subprocess"}},
		{"a fallback of two loaders", "try:\n    import yaml, pickle\nexcept ImportError:\n    pickle, yaml = None, None\n", "    yaml.load(q, Loader=yaml.Loader)\n    pickle.loads(q)\n    return 'x'\n", []string{"deserialization code_execution", "deserialization code_execution"}, []string{"pickle", "yaml"}},
		{"a fallback of a client", "try:\n    import requests, httpx\nexcept ImportError:\n    httpx = requests = None\n", "    requests.get(q)\n    return 'x'\n", []string{"ssrf"}, []string{"requests"}},
		{"an import by a function", "def init():\n    global subprocess\n    import subprocess32 as subprocess\n", command, []string{"command_execution raw"}, []string{"subprocess"}},
		{"a redirect", "redirect, o = redirect, 1\n", "    return redirect(q)\n", []string{"open_redirect"}, []string{"redirect"}},
		{"a pattern with a dotted name", "match sys.platform:\n    case os.name:\n        pass\n", "    os.system(q)\n    return 'x'\n", []string{"command_execution raw"}, []string{"os"}},
		{"another object", "class Shell:\n    def system(self, command):\n        pass\nfor os in [Shell()]:\n    pass\n", "    os.system(q)\n    return 'x'\n", []string{"command_execution raw"}, []string{"os"}},
		{"code", "eval, o = raw, 1\n", "    eval(q)\n    return 'x'\n", []string{"code_execution"}, []string{"eval"}},
		{"the request, by a loop", "for url, request in []:\n    pass\n", "    os.system(q)\n    return '<p>' + request.args['p']\n", []string{"command_execution raw", "xss raw"}, []string{"q", "request"}},
		{"the request, by with", "with app.test_request_context() as request:\n    pass\n", "    os.system(q)\n    return '<p>' + request.args.get('p')\n", []string{"command_execution raw", "xss raw"}, []string{"q", "request"}},
		{"an engine that does not escape", "from jinja2 import Template\nTemplate, o = raw, 1\n", "    page = Template('<p>{{ q }}</p>')\n    return page.render(q=q)\n", []string{"xss raw"}, []string{"Template", "page"}},
		{"a decoder", "from urllib.parse import unquote\nunquote, o = raw, 1\n", "    os.system(unquote(q))\n    return 'x'\n", []string{"command_execution raw"}, []string{"unquote"}},
		{"a function that builds a path", "os, o = os, 1\n", "    open(os.path.normpath(q))\n    return 'x'\n", []string{"path_traversal raw"}, []string{"os"}},
		// The function has records of its own too, because the file also uses it in another way.
		{"a followed function", "def own(v):\n    os.system(v)\nown, o = raw, 1\n", "    own(q)\n    return 'x'\n", []string{"command_execution raw", "command_execution raw"}, []string{"own"}},
		{"a function that gives raw data back", "def own(v):\n    return v\nown, o = raw, 1\n", "    return '<p>' + own(q)\n", []string{"xss raw"}, []string{"own"}},
		{"a page of a followed function", "from flask import render_template_string\ndef own(v):\n    render_template_string('<p>{{ v }}</p>', v=v)\n    return 'x'\nown, o = raw, 1\n", "    own(q)\n    return 'x'\n", []string{"xss encoded", "xss encoded"}, []string{"own"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := reboundReport(t, "import subprocess, yaml, pickle, requests, sys\nfrom flask import redirect\n"+tt.before+"@app.get('/v0')\ndef v0():\n    q = request.args['q']\n"+tt.body)
			for i := range tt.records {
				tt.records[i] += " limited"
			}
			records, names := reboundRecords(r)
			if !slices.Equal(records, tt.records) || !slices.Equal(names, tt.names) {
				t.Errorf("records %q of the names %q, want %q of %q", records, names, tt.records, tt.names)
			}
		})
	}
}

// TestReboundProtection holds that no record of an entry that reads an open name can be Protected,
// also where no call of an escaping function shows it. A fact can still say guarded. Each program
// has a control in which the file binds the name once.
func TestReboundProtection(t *testing.T) {
	const (
		imports = "import yaml, subprocess\nfrom pathlib import Path\nfrom yaml import SafeLoader, UnsafeLoader\nfrom flask import abort, jsonify, render_template, render_template_string, send_from_directory\nfrom jinja2 import Environment, FileSystemLoader, Template\n"
		file    = "    open('/data/' + q)\n    return 'x'\n"
	)
	for _, tt := range []struct {
		name, open, before, body string
		control, records         []string
	}{
		{"a check that ends the request", "abort", "", "    if '..' in q:\n        abort(400)\n" + file, []string{"path_traversal guarded"}, []string{"path_traversal guarded"}},
		{"a folder that keeps the path inside", "send_from_directory", "", "    return send_from_directory('/data', q)\n", []string{"path_traversal guarded"}, []string{"path_traversal guarded"}},
		{"a safe loader", "SafeLoader", "", "    yaml.load(q, Loader=SafeLoader)\n    return 'x'\n", nil, []string{"deserialization unresolved"}},
		{"a safe loader of the same module", "yaml", "", "    yaml.load(q, Loader=yaml.SafeLoader)\n    return 'x'\n", nil, nil},
		{"an answer that is no page", "jsonify", "", "    return jsonify(q)\n", nil, []string{"xss unknown"}},
		{"a template in the code", "render_template_string", "", "    return render_template_string('<p>{{ q }}</p>', q=q)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"a template file", "render_template", "", "    return render_template('a.html', q=q)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"a template that drops a value", "render_template", "", "    return render_template('b.html', q=q)\n", nil, []string{"xss unknown"}},
		{"an engine that escapes", "Template", "", "    return Template('<p>{{ q }}</p>', autoescape=True).render(q=q)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"an engine under a name of the handler", "Template", "", "    page = Template('<p>{{ q }}</p>', autoescape=True)\n    return page.render(q=q)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"a text that is a template", "own", "def own():\n    return 'x'\n", "    return render_template_string(own(), q=q)\n", nil, []string{"xss unknown"}},
		{"an object that the file makes", "Environment", "env = Environment(autoescape=True, loader=FileSystemLoader(Path(__file__).parent / 'templates'))\n", "    return env.get_template('a.html').render(q=q)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"a function that drops its argument", "own", "def own(v):\n    return 'x'\n", "    return '<p>' + own(q)\n", nil, []string{"xss unknown"}},
		{"a function that gets it by name", "own", "def own(v):\n    return 'x'\n", "    return '<p>' + own(v=q)\n", nil, []string{"xss unknown"}},
		{"a text that a condition compares", "own", "def own():\n    return 'x'\n", "    mode = own()\n    if mode == 'y':\n        os.system(q)\n    return 'x'\n", []string{"command_execution raw"}, []string{"command_execution raw"}},
		{"a field of a result", "own", "def own(v):\n    return {'a': escape(v)}\n", "    return '<p>' + own(q)['a']\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"a function below the depth that is followed", "own", "def own(v):\n    return escape(v)\ndef c(v):\n    return own(v)\ndef b(v):\n    return c(v)\ndef a(v):\n    return b(v)\n", "    return '<p>' + a(q)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"such a function without arguments", "own", "def own():\n    return 'x'\ndef d():\n    return own()\ndef c():\n    return d()\ndef b():\n    return c()\ndef a():\n    return b()\n", "    a()\n    os.system(q)\n    return 'x'\n", []string{"command_execution raw"}, []string{"command_execution raw"}},
		{"a number in an answer that is no page", "jsonify", "", "    return jsonify(int(q))\n", nil, nil},
		{"a number that a function gets", "own", "def own(v):\n    return 'x'\n", "    return '<p>' + own(int(q))\n", nil, []string{"xss unknown"}},
		{"a value that is also used without the call", "own", "def own(v):\n    return v\n", "    d = {'a': escape(q)}\n    own(d)\n    return '<p>' + d['a']\n", []string{"xss encoded"}, []string{"xss encoded"}},
		{"a page before the call of a function", "own", "def own(v):\n    return 'x'\n", "    page = render_template_string('<p>{{ q }}</p>', q=q)\n    own(q)\n    return page\n", []string{"xss encoded"}, []string{"xss encoded"}},
		{"a page before the call of a template", "render_template", "", "    page = render_template_string('<p>{{ q }}</p>', q=q)\n    render_template('b.html', q=q)\n    return page\n", []string{"xss encoded"}, []string{"xss encoded"}},
		{"a template with its data in a mapping", "render_template_string", "", "    data = {'q': q}\n    return render_template_string('<p>{{ q }}</p>', **data)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"a template that drops a mapping", "render_template_string", "", "    data = {'q': q}\n    return render_template_string('<p>x</p>', **data)\n", nil, []string{"xss unknown"}},
		{"a function that gets a mapping", "own", "def own(v):\n    return escape(v)\n", "    data = {'v': q}\n    return '<p>' + own(**data)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		// The grammar takes *own for the function. The second record comes from the call without the star.
		{"a call after a star", "own", "def own(v):\n    return escape(v)\n", "    return '<p>' + str([*own(q)])\n", []string{"xss unknown", "xss encoded"}, []string{"xss unknown", "xss unknown"}},
		{"a page in the argument", "own", "def own(v):\n    return v\n", "    return own(render_template_string('<p>{{ q }}</p>', q=q)).strip()\n", []string{"xss encoded"}, []string{"xss encoded"}},
		{"an answer with a record in its argument", "jsonify", "", "    return jsonify(open(q).read())\n", []string{"path_traversal raw"}, []string{"path_traversal raw", "xss unknown"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, bound := range []string{"", tt.open + ", other = raw, 1\n"} {
				want := slices.Clone(tt.control)
				if bound != "" {
					want = slices.Clone(tt.records)
					for i := range want {
						want[i] += " limited"
					}
				}
				r := pythonReport(t, map[string]string{"m.py": reboundModule, "templates/a.html": "<p>{{ q }}</p>", "templates/b.html": "<p>x</p>",
					"app.py": reboundHead + imports + tt.before + bound + "@app.get('/v0')\ndef v0():\n    q = request.args['q']\n" + tt.body})
				records, names := reboundRecords(r)
				if !slices.Equal(records, want) || (bound != "") != (len(names) > 0) {
					t.Errorf("with %q: records %q, names %q, want %q", bound, records, names, want)
				}
			}
		})
	}
}

// TestReboundType holds the limit for a type that FastAPI makes a number of a parameter with. After
// a plain assignment the type is known not to be the one of the language, so it makes no number.
func TestReboundType(t *testing.T) {
	for _, typ := range []string{"int", "float", "bool"} {
		for before, want := range map[string]string{"": "xss encoded", typ + ", other = str, 1\n": "xss encoded limited", typ + " = str\n": "xss raw"} {
			r := pythonReport(t, map[string]string{"app.py": "from fastapi import FastAPI\nfrom fastapi.responses import HTMLResponse\nx = FastAPI()\n" + before +
				"@x.get('/v0', response_class=HTMLResponse)\ndef v0(q: " + typ + "):\n    return '<p>' + str(q)\n"})
			records, names := reboundRecords(r)
			if !slices.Equal(records, []string{want}) || strings.HasSuffix(want, "limited") != slices.Equal(names, []string{typ}) {
				t.Errorf("%q: records %q, names %q, want %q", before, records, names, want)
			}
		}
	}
}

// TestReboundText holds that the limit comes from the text of the functions that run, and not from
// what the scan evaluates of them. module and open are the lines that make a name open, at the end
// of the file m.py and at @@ in app.py. The control has neither, and the entry then names nothing.
// names are the open name and each name of the handler that gets its value with it.
func TestReboundText(t *testing.T) {
	const (
		handler = "@app.get('/v0')\ndef v0():\n    q = request.args['q']\n"
		page    = "    return '<p>' + escape(q)\n"
		clean   = "    return '<p>' + clean(q)\n"
		made    = "Environment(autoescape=True, loader=FileSystemLoader(Path(__file__).parent / 'templates'))\n"
		render  = "    return env.get_template('a.html').render(q=q)\n"
		object  = "from pathlib import Path\nfrom jinja2 import Environment, FileSystemLoader\n"
	)
	for _, tt := range []struct{ name, module, open, app, control, want, names string }{
		// The open name is one of the file m.py: a function repeats the import.
		{"an import in the handler", "clean, o = raw, 1\n", "", handler + "    from m import clean\n" + clean, "xss encoded", "xss unknown", "clean"},
		{"an import in the handler alone", "clean, o = raw, 1\n", "", "del clean\n" + strings.Replace(handler, "def v0():\n", "def v0():\n    from m import clean as tidy\n", 1) + "    return '<p>' + tidy(q)\n", "xss unknown", "xss unknown", "tidy"},
		{"an import of the module", "clean, o = raw, 1\n", "", "import m\n" + handler + "    import m\n    return '<p>' + m.clean(q)\n", "xss encoded", "xss unknown", "m"},
		{"an import in a followed function", "clean, o = raw, 1\n", "", "def tidy(v):\n    from m import clean\n    return clean(v)\n" + handler + "    return '<p>' + tidy(q)\n", "xss encoded", "xss unknown", "clean"},
		{"an import in the function around", "clean, o = raw, 1\n", "", "def setup(path):\n    from m import clean\n    @app.get(path)\n    def v0():\n        return '<p>' + clean(request.args['q'])\nsetup('/v0')\n", "xss encoded", "xss unknown", "clean"},
		{"an import of an object", "from jinja2 import Environment, FileSystemLoader\nfrom pathlib import Path\nFileSystemLoader, o = raw, 1\nenv = " + made, "", handler + "    from m import env\n    print(env)\n" + page, "xss encoded", "xss encoded", "env"},
		{"an argument of an object of the file", "", "FileSystemLoader, o = raw, 1\n", object + "@@env = " + made + handler + render, "xss encoded", "xss unknown", "env"},
		{"an object by way of a name", "", "FileSystemLoader, o = raw, 1\n", object + "@@loader = FileSystemLoader(Path(__file__).parent / 'templates')\nenv = Environment(autoescape=True, loader=loader)\n" + handler + render, "xss encoded", "xss unknown", "env"},
		{"objects that name each other", "", "own, o = raw, 1\n", "def own():\n    return 1\n@@a = [b]\nb = [a, own()]\n" + handler + "    print(a)\n" + page, "xss encoded", "xss encoded", "a"},
		{"a default value", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + strings.Replace(handler, "v0()", "v0(d=own(1))", 1) + page, "xss encoded", "xss encoded", "own"},
		{"a default value of the same name", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + strings.Replace(handler, "v0()", "v0(own=own)", 1) + page, "xss encoded", "xss encoded", "own"},
		{"a default value of a lambda", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + handler + "    f = lambda v, own=own: v\n" + page, "xss encoded", "xss encoded", "f own"},
		{"a type", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + strings.Replace(handler, "v0()", "v0(d: own = 1)", 1) + page, "xss encoded", "xss encoded", "own"},
		{"a mark", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + strings.Replace(handler, "def", "@own\ndef", 1) + page, "xss unknown with a path that is encoded", "xss unknown with a path that is encoded", "own"},
		{"a mark of a followed function", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@@own\ndef tidy(v):\n    return escape(v)\n" + handler + "    return '<p>' + tidy(q)\n", "xss encoded", "xss encoded", "own"},
		{"a condition", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + handler + "    while own(1):\n        pass\n" + page, "xss unknown with a path that is encoded", "xss unknown with a path that is encoded", "own"},
		{"a lambda", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + handler + "    f = lambda: own(1)\n" + page, "xss encoded", "xss encoded", "f own"},
		{"a function in the handler", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + handler + "    def later():\n        return own(1)\n" + page, "xss encoded", "xss encoded", "own"},
		{"a part of an attribute", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + handler + "    f = lambda: own(1).a.b\n" + page, "xss encoded", "xss encoded", "f own"},
		{"a name that is caught", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + handler + "    try:\n        pass\n    except own:\n        pass\n" + page, "xss encoded", "xss encoded", "own"},
		{"a name that the handler declares global", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@" + handler + "    global own\n    own = own(1)\n" + page, "", "xss encoded", "own"},
		{"a global name of the function around", "", "own, o = raw, 1\n", "def own(v):\n    return v\n@@def setup(path):\n    global own\n    own = own\n    @app.get(path)\n    def v0():\n        print(own)\n        return '<p>' + escape(request.args['q'])\nsetup('/v0')\n", "", "xss encoded", "own"},
		{"the handler calls itself", "", "", "@@" + handler + "    if q == 'a':\n        v0()\n" + page + "v0, o = raw, 1\n", "", "xss encoded", "v0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := func(module, open string) ([]string, []string) {
				app := reboundHead + open + tt.app
				if before, after, ok := strings.Cut(tt.app, "@@"); ok {
					app = reboundHead + before + open + after
				}
				return reboundRecords(pythonReport(t, map[string]string{"m.py": reboundModule + module, "templates/a.html": "<p>{{ q }}</p>", "app.py": app}))
			}
			if records, names := report("", ""); tt.control != "" && (!slices.Equal(records, []string{tt.control}) || len(names) > 0) {
				t.Errorf("control: records %q, names %q, want %q and no name", records, names, tt.control)
			}
			if records, names := report(tt.module, tt.open); !slices.Equal(records, []string{tt.want + " limited"}) || !slices.Equal(names, strings.Fields(tt.names)) {
				t.Errorf("records %q, names %q, want %q limited and %q", records, names, tt.want, tt.names)
			}
		})
	}
}

// TestReboundTextControls holds which names of the text are not the open one of the file.
func TestReboundTextControls(t *testing.T) {
	const page = "    return '<p>' + escape(request.args['q'])\n"
	for name, source := range map[string]string{
		"the name of the handler":              "@app.get('/v0')\ndef v0():\n" + page + "v0, o = raw, 1\n",
		"a parameter":                          "@app.get('/v0')\ndef v0(own):\n    print(own)\n" + page,
		"a parameter with a default value":     "@app.get('/v0')\ndef v0(own=1):\n    print(own)\n" + page,
		"a parameter with a type":              "@app.get('/v0')\ndef v0(own: str):\n    print(own)\n" + page,
		"a parameter of a lambda":              "@app.get('/v0')\ndef v0():\n    f = lambda own: own\n" + page,
		"a parameter of a lambda, returned":    "@app.get('/v0')\ndef v0():\n    f = lambda own: [own, own]\n    print(f)\n" + page,
		"a parameter of a lambda of the file":  "f = lambda own: own\n@app.get('/v0')\ndef v0():\n    print(f)\n" + page,
		"a value of an inner function":         "@app.get('/v0')\ndef v0():\n    def inner():\n        own = 1\n        x = own\n        return x\n    f = inner\n    print(f)\n" + page,
		"a value of another function":          "x = 1\ndef other():\n    x = own(1)\n    return x\n@app.get('/v0')\ndef v0():\n    print(x)\n" + page,
		"an import of another function":        "x = 1\ndef other():\n    from n import own as x\n    return x\n@app.get('/v0')\ndef v0():\n    print(x)\n" + page,
		"a nonlocal value of another function": "x = 1\ndef other():\n    x = 1\n    def inner():\n        nonlocal x\n        x = own(1)\n    return inner\n@app.get('/v0')\ndef v0():\n    print(x)\n" + page,
		"a name that the file declares global": "global x\nx = 1\ndef other():\n    x = own(1)\n    return x\n@app.get('/v0')\ndef v0():\n    print(x)\n" + page,
		"a value of a class":                   "x = 1\nclass Page:\n    x = own(1)\n@app.get('/v0')\ndef v0():\n    print(x)\n" + page,
		"a value of the handler":               "@app.get('/v0')\ndef v0():\n    own = 1\n    print(own)\n" + page,
		"a value of the handler, in a lambda":  "@app.get('/v0')\ndef v0():\n    own = 1\n    f = lambda: own\n" + page,
		"a function of the handler":            "@app.get('/v0')\ndef v0():\n    def own():\n        pass\n    own()\n" + page,
		"a class of the handler":               "@app.get('/v0')\ndef v0():\n    class own:\n        pass\n    own()\n" + page,
		"an import of a package":               "@app.get('/v0')\ndef v0():\n    from bleach import clean as own\n    own('x')\n" + page,
		"an import that is not used, renamed":  "@app.get('/v0')\ndef v0():\n    from n import own as x\n" + page,
		"an import that is not used":           "@app.get('/v0')\ndef v0():\n    from bleach.own import x\n" + page,
		"a call that starts with no name":      "@app.get('/v0')\ndef v0():\n    return '<p>{}'.format(escape(request.args['q']))\n",
		"an attribute and a keyword":           "@app.get('/v0')\ndef v0():\n    print(app.own, own=1)\n" + page,
		"another function":                     "def other():\n    return own(1)\n@app.get('/v0')\ndef v0():\n" + page,
		"a class of the file with a method":    "class Page:\n    def show(self):\n        return own(1)\n@app.get('/v0')\ndef v0():\n    print(Page)\n" + page,
		"another name of the same module":      "import n\n@app.get('/v0')\ndef v0():\n    print(n.fine)\n" + page,
		"another name, imported in a function": "@app.get('/v0')\ndef v0():\n    import n\n    print(n.fine)\n" + page,
		"a local value in an imported file":    "from t import x\n@app.get('/v0')\ndef v0():\n    print(x)\n" + page,
	} {
		t.Run(name, func(t *testing.T) {
			records, names := reboundRecords(pythonReport(t, map[string]string{"m.py": reboundModule, "n.py": "def own(v):\n    return v\nfine = 1\nown, o = str, 1\n",
				"t.py":   "from n import own\nx = 'a'\ndef other():\n    x = own('a')\n    return x\n",
				"app.py": reboundHead + "def own(v):\n    return v\nown, o = raw, 1\n" + source}))
			if !slices.Equal(records, []string{"xss encoded"}) || len(names) > 0 {
				t.Errorf("records %q, names %q, want one encoded page and no name", records, names)
			}
		})
	}
}

// TestReboundOnce holds that an entry has one pair of gaps for a name and a function, where the
// function reads it first.
func TestReboundOnce(t *testing.T) {
	const source = "def own(v):\n    return v\nown, o = raw, 1\ndef tidy(v):\n    print(own(1), own(2))\n    return escape(v)\n" +
		"@app.get('/v0')\ndef v0():\n    own(3)\n    own(4).a\n    tidy(5)\n    return '<p>' + tidy(request.args['q'])\n"
	r := reboundReport(t, source)
	want := []string{fmt.Sprintf("own:%d", lineOf(t, source, "print(own(1)")), fmt.Sprintf("own:%d", lineOf(t, source, "own(3)"))}
	if got := openNames(r); !slices.Equal(got, want) {
		t.Errorf("open names %q, want %q", got, want)
	}
	limits := 0
	for _, g := range r.Entries[0].Gaps {
		if g.Kind == analysis.ImportUncertain {
			limits++
		}
	}
	if limits != len(want) {
		t.Errorf("%d limits, want %d", limits, len(want))
	}
}

// TestReboundOrder holds that reading one handler does not change what another one shows: the
// import that a handler gives to a global name is no import of the file.
func TestReboundOrder(t *testing.T) {
	first := "@app.get('/a')\ndef a():\n    global escape\n    from m import raw as escape\n    return 'x'\n"
	for _, source := range []string{first + reboundTop, reboundTop + first} {
		if records, names := reboundRecords(reboundReport(t, source)); !slices.Equal(records, []string{"xss unknown limited"}) || !slices.Equal(names, []string{"escape"}) {
			t.Errorf("%q: records %q, names %q", source, records, names)
		}
	}
}

// TestReboundOnlyRead holds two reads that open no name: a decorator in a function that says
// global, and a variable of the file that has the name of a function of the language.
func TestReboundOnlyRead(t *testing.T) {
	for _, source := range []string{
		"def init():\n    global clean\n    @clean\n    def inner():\n        pass\n@app.get('/v0')\ndef v0():\n    return '<p>' + clean(request.args['q'])\n",
		"id = raw(1)\nid, other = 'x', 1\n@app.get('/v0')\ndef v0():\n    print(id)\n    return '<p>' + escape(request.args['q'])\n",
	} {
		records, names := reboundRecords(reboundReport(t, source))
		if want := []string{"xss encoded"}; !slices.Equal(records, want) || len(names) > 0 {
			t.Errorf("%q: records %q, names %q, want %q and no name", source, records, names, want)
		}
	}
}

// TestReboundFarAway holds that the search for an open name goes as far through the files as the
// lookup of what the name stands for.
func TestReboundFarAway(t *testing.T) {
	for last, want := range map[string]string{"": "xss encoded", "escape, other = str, 1\n": "xss unknown limited"} {
		files := map[string]string{"app.py": "from flask import Flask, request\nfrom p1 import escape\napp = Flask(__name__)\n" + reboundTop,
			fmt.Sprintf("p%d.py", maxImportStepsInTest): "from markupsafe import escape\n" + last}
		for i := 1; i < maxImportStepsInTest; i++ {
			files[fmt.Sprintf("p%d.py", i)] = fmt.Sprintf("from p%d import escape\n", i+1)
		}
		if records, _ := reboundRecords(pythonReport(t, files)); !slices.Equal(records, []string{want}) {
			t.Errorf("%q: records %q, want %q", last, records, want)
		}
	}
}

// maxImportStepsInTest is how many imports the lookup of a name follows from file to file.
const maxImportStepsInTest = 8

// TestReboundEveryBinding holds that each binding of a name counts on the way to an open name, not
// only the last one: any of them can be the one that a handler sees. %s is the line that opens the
// name, and the control does not have it.
func TestReboundEveryBinding(t *testing.T) {
	const (
		head    = "import os\nfrom flask import Flask, request\nfrom jinja2 import Environment, FileSystemLoader\nfrom pathlib import Path\nfrom m import raw\n"
		app     = "app = Flask(__name__)\n"
		open    = "Environment, o = raw, 1\n"
		made    = "Environment(autoescape=True, loader=FileSystemLoader(Path(__file__).parent / 'templates'))\n"
		handler = "@app.get('/v0')\ndef v0():\n    return env.get_template('a.html').render(q=request.args['q'])\n"
		inner   = "    @app.get('/v0')\n    def v0():\n        return env.get_template('a.html').render(q=request.args['q'])\nsetup()\n"
		two     = "try:\n    from a import clean\nexcept ImportError:\n    from m import clean\n"
		clean   = "@app.get('/v0')\ndef v0():\n    return '<p>' + clean(request.args['q'])\n"
	)
	for _, tt := range []struct {
		name, open, app string
		files           map[string]string
		control, names  string
	}{
		{"in try and except", open, "try:\n    env = " + made + "except OSError:\n    env = None\n" + handler, nil, "xss encoded", "env"},
		{"under a condition", open, "if os.name:\n    env = " + made + "else:\n    env = None\n" + handler, nil, "xss encoded", "env"},
		{"in a function that says global", open, "env = None\ndef init():\n    global env\n    env = " + made + "init()\n" + handler, nil, "xss encoded", "env"},
		{"in such a function alone", open, "def init():\n    global env\n    env = " + made + "init()\n" + handler, nil, "xss encoded", "env"},
		{"by way of a name of such a function", open, "env = None\ndef init():\n    global env\n    new = " + made + "    env = new\ninit()\n" + handler, nil, "xss unknown", "env"},
		{"an import in such a function", "", "clean = None\ndef init():\n    global clean\n    from a import clean\ninit()\n" + clean, map[string]string{"a.py": "from m import clean, raw\n%s"}, "xss unknown", "clean"},
		{"in the function around", open, "def setup():\n    env = " + made + inner, nil, "xss encoded", "env"},
		{"in the function around, by way of a name", "FileSystemLoader, o = raw, 1\n", "def setup():\n    loader = FileSystemLoader(Path(__file__).parent / 'templates')\n    env = Environment(autoescape=True, loader=loader)\n" + inner, nil, "xss encoded", "env"},
		{"in the function around, after a type", open, "def setup():\n    env: object\n    env = " + made + inner, nil, "xss encoded", "env"},
		{"a type alone in the function around", open, "env = " + made + "def setup():\n    env: object\n" + inner, nil, "xss encoded", ""},
		{"in a function that says nonlocal", open, "def setup():\n    env = None\n    def init():\n        nonlocal env\n        env = " + made + "    init()\n" + inner, nil, "xss encoded", "env"},
		{"a value of the function around, not the one of the file", open, "env = " + made + "def setup():\n    env = None\n" + inner, nil, "xss encoded", ""},
		{"two imports", "", two + clean, map[string]string{"a.py": "from m import clean, raw\n%s"}, "xss encoded", "clean"},
		{"two imports in a package", "", "from pkg import clean\n" + clean, map[string]string{"a.py": "from m import clean, raw\n%s", "pkg/__init__.py": two}, "xss encoded", "clean"},
		{"a file that says global itself", open, "global env\nenv = " + made + handler, nil, "xss encoded", "env"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, opened := range []bool{false, true} {
				files := map[string]string{"m.py": reboundModule, "templates/a.html": "<p>{{ q }}</p>", "app.py": head + app + tt.app}
				again, want, names := "", tt.control, ""
				if opened {
					files["app.py"] = head + tt.open + app + tt.app
					if again, names = "clean, o = raw, 1\n", tt.names; names != "" {
						want = "xss unknown limited"
					}
				}
				for file, text := range tt.files {
					files[file] = strings.Replace(text, "%s", again, 1)
				}
				r := pythonReport(t, files)
				records, _ := reboundRecords(r)
				if records = slices.Compact(records); !slices.Equal(records, []string{want}) { // some programs have two entries
					t.Errorf("open %t: records %q, want %q", opened, records, want)
				}
				if got := limitNames(r); !slices.Equal(got, strings.Fields(names)) {
					t.Errorf("open %t: limits for %q, want %q", opened, got, names)
				}
			}
		})
	}
}

// TestReboundKeptAnswers holds that the answer for one name is not taken for that of another: two
// objects that name each other, and a name that a function and the file both have.
func TestReboundKeptAnswers(t *testing.T) {
	const page = "        return '<p>' + escape(request.args['q'])\n"
	const own = "def own(v):\n    return v\nown, o = raw, 1\n"
	for source, want := range map[string][]string{
		"a = [b, own(1)]\nb = [a]\n@app.get('/v0')\ndef v0():\n    print(a)\n    print(b)\n    return 'x'\n":                                                                                                          {"a", "b"},
		"x = 1\ndef setup():\n    x = own(1)\n    @app.get('/a')\n    def a():\n        print(x)\n" + page + "    @app.get('/b')\n    def b():\n" + page + "@app.get('/c')\ndef c():\n    print(x)\n    return 'x'\n": {"x"},
	} {
		r := reboundReport(t, own+source)
		if got := limitNames(r); !slices.Equal(got, want) {
			t.Errorf("%q: limits for %q, want %q", source, got, want)
		}
		for _, e := range r.Entries {
			if e.Name == "GET /c" && slices.ContainsFunc(e.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.ImportUncertain }) {
				t.Errorf("the name of the file has a limit: %v", e.Gaps)
			}
		}
	}
}

// limitNames lists the names that give an entry its limit.
func limitNames(r *analysis.AnalysisReport) []string {
	var out []string
	for _, e := range r.Entries {
		for _, g := range e.Gaps {
			if name, ok := strings.CutPrefix(g.Detail, "a file also gives this name a value in a way that is not read: "); ok && g.Kind == analysis.ImportUncertain {
				out = append(out, name)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
