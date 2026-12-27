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
// binding never runs, the operation runs. The entry names the open name, and the record is limited.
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
		{"the request, by a loop", "for url, request in []:\n    pass\n", "    os.system(q)\n    return '<p>' + request.args['p']\n", []string{"command_execution raw", "xss raw"}, []string{"request"}},
		{"the request, by with", "with app.test_request_context() as request:\n    pass\n", "    os.system(q)\n    return '<p>' + request.args.get('p')\n", []string{"command_execution raw", "xss raw"}, []string{"request"}},
		{"an engine that does not escape", "from jinja2 import Template\nTemplate, o = raw, 1\n", "    page = Template('<p>{{ q }}</p>')\n    return page.render(q=q)\n", []string{"xss raw"}, []string{"Template"}},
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

// TestReboundProtection holds that an open name protects nothing, also where no call of an
// escaping function shows it. Each program has a control in which the file binds the name once.
func TestReboundProtection(t *testing.T) {
	const (
		imports = "import yaml, subprocess\nfrom pathlib import Path\nfrom yaml import SafeLoader, UnsafeLoader\nfrom flask import abort, jsonify, render_template, render_template_string, send_from_directory\nfrom jinja2 import Environment, FileSystemLoader, Template\n"
		file    = "    open('/data/' + q)\n    return 'x'\n"
	)
	for _, tt := range []struct {
		name, open, before, body string
		control, records         []string
	}{
		{"a check that ends the request", "abort", "", "    if '..' in q:\n        abort(400)\n" + file, []string{"path_traversal guarded"}, []string{"path_traversal raw"}},
		{"a folder that keeps the path inside", "send_from_directory", "", "    return send_from_directory('/data', q)\n", []string{"path_traversal guarded"}, []string{"path_traversal raw"}},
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
		{"a text that rules out a branch", "own", "def own():\n    return 'x'\n", "    mode = own()\n    if mode == 'y':\n        os.system(q)\n    return 'x'\n", nil, []string{"command_execution raw"}},
		{"a field of a result", "own", "def own(v):\n    return {'a': escape(v)}\n", "    return '<p>' + own(q)['a']\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"a function below the depth that is followed", "own", "def own(v):\n    return escape(v)\ndef c(v):\n    return own(v)\ndef b(v):\n    return c(v)\ndef a(v):\n    return b(v)\n", "    return '<p>' + a(q)\n", []string{"xss encoded"}, []string{"xss unknown"}},
		{"such a function without arguments", "own", "def own():\n    return 'x'\ndef d():\n    return own()\ndef c():\n    return d()\ndef b():\n    return c()\ndef a():\n    return b()\n", "    a()\n    os.system(q)\n    return 'x'\n", []string{"command_execution raw"}, []string{"command_execution raw"}},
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

// TestReboundType holds that FastAPI makes a number of a parameter only when its type is the one
// of the language.
func TestReboundType(t *testing.T) {
	for _, typ := range []string{"int", "float", "bool"} {
		for before, want := range map[string]string{"": "encoded", typ + ", other = str, 1\n": "raw limited", typ + " = str\n": "raw"} {
			r := pythonReport(t, map[string]string{"app.py": "from fastapi import FastAPI\nfrom fastapi.responses import HTMLResponse\nx = FastAPI()\n" + before +
				"@x.get('/v0', response_class=HTMLResponse)\ndef v0(q: " + typ + "):\n    return '<p>' + str(q)\n"})
			records, names := reboundRecords(r)
			if want := []string{"xss " + want}; !slices.Equal(records, want) || strings.HasSuffix(want[0], "limited") != slices.Contains(names, typ) {
				t.Errorf("%q: records %q, names %q, want %q", before, records, names, want)
			}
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
