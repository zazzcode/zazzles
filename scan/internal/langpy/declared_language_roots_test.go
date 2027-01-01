package langpy

import (
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Keep the expected spellings independent of the registered rows and the live index.
const languageRootCases = "os io shutil pathlib posixpath glob subprocess re functools threading logging tempfile open print"

func TestPythonLanguageRootIndex(t *testing.T) {
	want := map[string]bool{}
	for _, name := range strings.Fields(languageRootCases) {
		want[name] = true
	}
	if len(want) != 14 || !maps.Equal(languageModules, want) {
		t.Errorf("language roots %v, want %v", languageModules, want)
	}
	if !pyBuiltinNames["print"] || !pyBuiltinNames["open"] || pyBuiltinNames["os"] {
		t.Error("builtin names must remain independent of language roots")
	}
}

func TestPythonLanguageRootCalls(t *testing.T) {
	for _, name := range strings.Fields(languageRootCases) {
		t.Run(name, func(t *testing.T) {
			src := fmt.Sprintf("import %[1]s.tools as lib\n%[1]s('/')\n%[1]s.get('/')\nlib.get('/')\n", name)
			s := pythonHTTPVerbSet(t, src)
			m := s.modules["app.py"]
			for _, call := range finalNameCalls(t, m.tree.RootNode(), 3) {
				if !s.noRouteCall(m, call) || m.clients != nil {
					t.Errorf("%s should stop before consulting assigned clients", pyText(m, call))
				}
			}
		})
	}
}

func TestPythonLanguageRootAssignments(t *testing.T) {
	for _, name := range strings.Fields(languageRootCases) {
		t.Run(name, func(t *testing.T) {
			src := fmt.Sprintf("import %s as lib\nimport httpx as net\na.get('/')\nb.get('/')\na = lib.make()\nb = net.make()\n", name)
			s := pythonHTTPVerbSet(t, src)
			m := s.modules["app.py"]
			calls := finalNameCalls(t, m.tree.RootNode(), 4)
			if s.noRouteCall(m, calls[0]) || !maps.Equal(m.clients, map[string]bool{"b": true}) {
				t.Fatalf("%s seeded the client index or hid b, got %v", name, m.clients)
			}
			if !s.noRouteCall(m, calls[1]) {
				t.Error("cached client b should be excluded")
			}
		})
	}
}

func TestPythonLanguageRootRequest(t *testing.T) {
	for _, name := range strings.Fields(languageRootCases) {
		t.Run(name, func(t *testing.T) {
			for _, suffix := range []string{".request", ".request.path", ".tools.request.request.key"} {
				q := name + suffix
				if got := packageRequest(q); got != q {
					t.Errorf("%q became %q", q, got)
				}
			}
		})
	}
	for _, tc := range []struct{ q, want string }{
		{"OS.request", "flask.request"}, {"openly.request.path", "flask.request.path"},
		{"kit.io.request.request", "flask.request.request"}, {"kit.requests", "kit.requests"},
		{"request.path", "request.path"}, {"sys.request", "flask.request"},
	} {
		if got := packageRequest(tc.q); got != tc.want {
			t.Errorf("%q became %q, want %q", tc.q, got, tc.want)
		}
	}
}

func TestPythonLanguageRootBinding(t *testing.T) {
	s := pythonHTTPVerbSet(t, "import os.tools as lib\nimport kit as io\nfrom re import request as req\nimport bottle as proxy\n")
	f := pythonFlow{set: s, module: s.modules["app.py"]}
	for _, tc := range []struct{ name, known, general string }{
		{"lib.request.x", "os.tools.request.x", "os.tools.request.x"},
		{"io.request.x", "kit.request.x", "flask.request.x"},
		{"req.args", "re.request.args", "re.request.args"},
		{"proxy.request", "flask.request", "flask.request"},
		{"unbound.request", "", ""},
	} {
		f.route.route.Framework = "known"
		known := f.qualified(tc.name)
		f.route.route.Framework = generalFramework
		if got := f.qualified(tc.name); known != tc.known || got != tc.general {
			t.Errorf("%s gave %q, %q, want %q, %q", tc.name, known, got, tc.known, tc.general)
		}
	}
	f.env = map[string]pythonValue{"lib": {}, "req": {binding: "flask_request"}}
	if got := f.qualified("lib.request.x"); got != "" {
		t.Errorf("shadowed import still qualified as %q", got)
	}
	if got := f.qualified("req.args"); got != "flask.request.args" {
		t.Errorf("lost local binding, got %q", got)
	}
}

func TestPythonLanguageRootRoutes(t *testing.T) {
	const src = `import logging as log
import kit as os
def show(): pass
os.get('/first', show)
log.get('/skip', show)
@log.post('/skip-too')
def other(): pass
kit.get('/wrapped', print(show))
kit.post('/last', wrap(show))
`
	s := pythonHTTPVerbSet(t, src)
	g := s.generalRoutes(&analysis.AnalysisReport{}, nil, "")
	if len(g.routes) != 2 || len(g.unread) != 0 {
		t.Fatalf("got %d routes and %d unread", len(g.routes), len(g.unread))
	}
	for i, tc := range []struct {
		line         int
		method, path string
	}{{4, "GET", "/first"}, {9, "POST", "/last"}} {
		got := g.routes[i]
		r := got.route
		site, handler := selectorSpan(src, tc.line), selectorSpan(src, 3)
		id := fmt.Sprintf("route:app.py:%d:%s:%s:app.py:%d", site.StartByte, tc.method, tc.path, handler.StartByte)
		if r.ID != id || r.PathPattern != tc.path || r.Method != tc.method || r.Registration != site ||
			r.Handler.Name != "show" || r.Handler.Span != handler || len(got.gaps) != 1 ||
			got.gaps[0].Kind != "framework_unknown" || got.gaps[0].At != site {
			t.Errorf("route %d = %+v, gaps %+v, want %s", i, r, got.gaps, id)
		}
	}
}

func TestPythonLanguageRootNearMiss(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"nested", "import toolkit.os as lib\nlib.get('/')"},
		{"reverse", "import toolkit as open\nopen.get('/')"},
		{"case", "OS.get('/')"}, {"longer", "printable.get('/')"},
		{"standard", "sys.get('/')"}, {"member", "lib.open('/')"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := pythonHTTPVerbSet(t, tc.src+"\n")
			m := s.modules["app.py"]
			call := finalNameCalls(t, m.tree.RootNode(), 1)[0]
			if s.noRouteCall(m, call) || m.clients == nil {
				t.Errorf("%s should consult the client index and remain available", tc.src)
			}
		})
	}
}
