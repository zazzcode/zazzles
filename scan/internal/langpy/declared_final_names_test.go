package langpy

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Use the original final components, independently of the tables that supply them.
// Several unrelated qualified names end in open, redirect or RedirectResponse.
func TestPythonFinalNames(t *testing.T) {
	original := strings.Fields(`
		Popen call check_call check_output create_subprocess_exec create_subprocess_shell
		execl execle execlp execlpe execv execve execvp execvpe getoutput getstatusoutput
		popen run spawn spawnl spawnle spawnlp spawnlpe spawnv spawnve spawnvp spawnvpe system
		BZ2File GzipFile LZMAFile TarFile copytree listdir makedirs mkdir open removedirs
		rename replace rmdir rmtree scandir walk read_bytes read_text unlink write_bytes write_text
		FTP FTP_TLS IMAP4 IMAP4_SSL LMTP POP3 POP3_SSL RobotFileParser SMTP SMTP_SSL
		ServerProxy Telnet create_connection open_connection
		HTTPFound HTTPMovedPermanently HTTPSeeOther HttpResponsePermanentRedirect
		HttpResponseRedirect RedirectResponse redirect
		eval exec compile remove copy copy2 copyfile move extractall save send_file
		send_from_directory FileResponse load loads decode load_all unsafe_load
		unsafe_load_all full_load full_load_all execute executemany executescript sql
		Template from_string render render_template render_template_string
		HTMLResponse HttpResponse Response urlopen
	`)
	if len(original) != 104 || len(dangerousNames) != 104 {
		t.Fatalf("expected %d names, have %d", len(original), len(dangerousNames))
	}
	seen := map[string]bool{}
	for _, name := range original {
		if seen[name] || !dangerousNames[name] {
			t.Errorf("missing or repeated %q", name)
		}
		seen[name] = true
	}
	for _, name := range []string{"Server", "Render", "execute_many", "loadx", "flask.send_file", ""} {
		if dangerousNames[name] {
			t.Errorf("unexpected final name %q", name)
		}
	}
	if !maps.Equal(pyCodeBuiltins, map[string]bool{"eval": true, "exec": true, "compile": true}) {
		t.Errorf("builtin subset %v", pyCodeBuiltins)
	}
	if pos, ok := clientMethods["urlopen"]; !ok || pos != 0 {
		t.Errorf("urlopen position %d, found %v", pos, ok)
	}
}

func TestPythonFinalNameSites(t *testing.T) {
	for _, tc := range []struct {
		name, imports, body, resolved string
		hold, site                    bool
	}{
		{"local name only", "from kit import neutral as render", "render(x)", "kit.neutral", true, true},
		{"resolved name only", "from kit import render as draw", "draw(x)", "kit.render", true, true},
		{"neither name", "from kit import neutral as draw", "draw(x)", "kit.neutral", false, false},
		{"import only", "", "from kit import render as draw", "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, tc.imports+"\ndef f(x):\n    "+tc.body+"\n")
			fn := m.funcs["f"]
			key := pythonDefinition{m, fn}.key()
			holds, sites, _ := s.dangerousFunctions()
			if holds[key] != tc.hold || len(holds) > 1 {
				t.Errorf("functions %v, want %s present %t", holds, key, tc.hold)
			}
			if tc.resolved == "" {
				if len(sites) != 0 {
					t.Errorf("import alone gave sites %v", sites)
				}
				return
			}
			var call *sitter.Node
			pyWalk(fn, func(n *sitter.Node) {
				if n.Kind() == "call" {
					call = n
				}
			})
			if call == nil {
				t.Fatal("missing call")
			}
			name := pyText(m, calledFunction(call))
			if q := s.qualified(m, name); q != tc.resolved {
				t.Fatalf("resolved %s to %s", name, q)
			}
			if tc.site {
				if len(sites) != 1 || len(sites[key]) != 1 || sites[key][0] != parse.Span(m.file, call) {
					t.Errorf("sites %v, want only %s", sites, tc.body)
				}
			} else if len(sites) != 0 {
				t.Errorf("unrelated call gave sites %v", sites)
			}
		})
	}
}

func TestPythonFinalNameBindings(t *testing.T) {
	for _, tc := range []struct {
		name             string
		builtin, dynamic bool
	}{
		{"eval", true, true}, {"exec", true, true}, {"compile", true, false}, {"Template", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "items = []\ndef f(x):\n    "+tc.name+"(x)\n")
			idx := m.bindingIndex()
			if idx.dynamic != tc.dynamic || idx.list("items") == tc.dynamic {
				t.Errorf("dynamic %v, stable list %v", idx.dynamic, idx.list("items"))
			}
			work := 0
			f := pythonWitnessTestFlow(s, m, &work)
			if f.hidesKnown(tc.name) != tc.builtin {
				t.Errorf("builtin %v", f.hidesKnown(tc.name))
			}
			if m.unsafeWitnessBindings() != tc.dynamic || s.stableWitnessReference(m, tc.name) == tc.dynamic {
				t.Errorf("unsafe module %v, stable reference %v", m.unsafeWitnessBindings(), s.stableWitnessReference(m, tc.name))
			}
		})
	}
}

func TestPythonFinalNameSQLWords(t *testing.T) {
	for _, tc := range []struct {
		name  string
		match bool
	}{
		{"execute", true}, {"executemany", true}, {"executescript", true}, {"RawSQL", true}, {"sql", false}, {"execute_extra", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "def f(x):\n    db."+tc.name+"(x)\n")
			var call *sitter.Node
			pyWalk(m.funcs["f"], func(n *sitter.Node) {
				if n.Kind() == "call" {
					call = n
				}
			})
			if call == nil || len(pyArgs(call)) != 1 {
				t.Fatal("missing argument")
			}
			args := pyArgs(call)
			work := 0
			f := pythonWitnessTestFlow(s, m, &work)
			source := m.evidence("input_source", args[0])
			v := pythonValue{deps: []pythonDep{{dep: analysis.Dependency{Source: source}, protection: "raw"}}}
			i, operand, ok := f.sqlNamedArgument(calledFunction(call), args, []pythonValue{v}, nil, nil)
			if ok != tc.match || ok && (i != 0 || operand != args[0]) {
				t.Errorf("argument %d, operand %v, matched %v", i, operand, ok)
			}
		})
	}
}

// Test the result of executing a method independently of the words in its name.
// A cursor can stay a cursor even when the reader skips the operation.
func TestPythonFinalNameExecution(t *testing.T) {
	for _, tc := range []struct {
		method, driver, want string
	}{
		{"executescript", "sqlite3", "db_cursor"},
		{"executescript", "psycopg", "db_connection"},
		{"executescript", "psycopg2", "db_connection"},
		{"execute", "sqlite3", "db_cursor"},
		{"execute", "psycopg", "db_cursor"},
		{"executemany", "sqlite3", "db_cursor"},
		{"executemany", "psycopg", "db_cursor"},
		{"sql", "sqlite3", "db_connection"},
		{"sql", "psycopg", "db_connection"},
	} {
		t.Run(tc.method+"/"+tc.driver, func(t *testing.T) {
			s, m, _, _ := pythonWitnessTestFixture(t, "def f(x):\n    db."+tc.method+"('SELECT 1')\n")
			var call *sitter.Node
			pyWalk(m.funcs["f"], func(n *sitter.Node) {
				if n.Kind() == "call" {
					call = n
				}
			})
			if call == nil {
				t.Fatal("missing operation")
			}
			work := 0
			f := pythonWitnessTestFlow(s, m, &work)
			f.env["db"] = pythonValue{binding: "db_connection", driver: tc.driver}
			got := f.call(call)
			if got.binding != tc.want || got.driver != tc.driver {
				t.Errorf("got %s with %s, want %s with %s", got.binding, got.driver, tc.want, tc.driver)
			}
		})
	}
}

func TestPythonFinalNameKeywords(t *testing.T) {
	for _, tc := range []struct {
		expr           string
		code, template int
	}{
		{"compile(filename='file', source=value, mode='exec')", 1, 0},
		{"exec(source=value)", 0, 0},
		{"eval(source=value)", 0, 0},
		{"jinja2.Template(value)", 0, 1},
		{"Template(value)", 0, 0},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			src := "from flask import Flask, request\nimport jinja2\napp=Flask(__name__)\n@app.route('/example')\ndef example():\n    value=request.args.get('value')\n    " + tc.expr + "\n    return 'page'\n"
			report, err := Analyze(pythonFixture(t, map[string]string{"app.py": src}), "")
			if err != nil {
				t.Fatal(err)
			}
			code := len(usesOf(report, "code_execution_candidate", ""))
			template := len(usesOf(report, "template_injection_candidate", ""))
			if code != tc.code || template != tc.template {
				t.Errorf("code %d, template %d, want %d and %d", code, template, tc.code, tc.template)
			}
		})
	}
}

func BenchmarkPythonFinalIndex(b *testing.B) {
	names := []string{"render", "Render", "urlopen", "get_value"}
	want := []bool{true, false, true, false}
	for i, name := range names {
		if dangerousNames[name] != want[i] {
			b.Fatalf("unexpected lookup for %s", name)
		}
	}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		if dangerousNames[names[i]] != want[i] {
			b.Fatal("index changed")
		}
		i = (i + 1) % len(names)
	}
}

func BenchmarkPythonFinalSelection(b *testing.B) {
	root := b.TempDir()
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte("from kit import render as draw\ndef f(x):\n    draw(x)\n    other(x)\n"), 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPythonSet(root)
	if err != nil {
		b.Fatal(err)
	}
	defer s.close()
	m := s.modules["app.py"]
	var names []*sitter.Node
	pyWalk(m.funcs["f"], func(n *sitter.Node) {
		if n.Kind() == "call" {
			names = append(names, calledFunction(n))
		}
	})
	if len(names) != 2 || !s.dangerousName(m, names[0]) || s.dangerousName(m, names[1]) {
		b.Fatal("expected only the imported name")
	}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		s.dangerousName(m, names[i])
		i = 1 - i
	}
}
