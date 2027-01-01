package langpy

import (
	"fmt"
	"maps"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestPythonClientModuleCalls(t *testing.T) {
	for _, root := range []string{"requests", "httpx", "urllib", "urllib3"} {
		t.Run(root, func(t *testing.T) {
			src := fmt.Sprintf("import %s.session as transport\n%s.get('/')\ntransport.get('/')\n", root, root)
			s := pythonHTTPVerbSet(t, src)
			m := s.modules["app.py"]
			for _, call := range finalNameCalls(t, m.tree.RootNode(), 2) {
				if !s.noRouteCall(m, call) || m.clients != nil {
					t.Errorf("%s should stop before object lookup", pyText(m, call))
				}
			}
		})
	}
	for _, tc := range []struct {
		name, source string
		skip, cache  bool
	}{
		{"reverse", "import kit as requests\nrequests.get('/')", false, true},
		{"nested", "import kit.requests as transport\ntransport.get('/')", false, true},
		{"case", "Requests.get('/')", false, true},
		{"longer", "urllib30.get('/')", false, true},
		{"language", "os.path.join('/')", true, false},
		{"plain", "register('/')", false, false},
		{"local", "def register(path): pass\nregister('/')", true, false},
		{"decorator", "def register(path): pass\n@register('/')\ndef view(): pass", false, false},
		{"await", "async def start():\n    await kit.get('/')", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := pythonHTTPVerbSet(t, tc.source+"\n")
			m := s.modules["app.py"]
			call := finalNameCalls(t, m.tree.RootNode(), 1)[0]
			if got := s.noRouteCall(m, call); got != tc.skip || (m.clients != nil) != tc.cache {
				t.Errorf("skip %t, cache %t, want %t, %t", got, m.clients != nil, tc.skip, tc.cache)
			}
		})
	}
}

func TestPythonClientModuleObjects(t *testing.T) {
	for _, root := range []string{"requests", "httpx", "urllib", "urllib3", "os", "httpx2", "kit.urllib", "Requests"} {
		t.Run(root, func(t *testing.T) {
			src := fmt.Sprintf("from %s.pool import open as maker\nconn.get('/')\nconn = maker().client\nother = conn\nobj.link = maker\ndef setup():\n    local = maker()\n", root)
			s := pythonHTTPVerbSet(t, src)
			m := s.modules["app.py"]
			calls := finalNameCalls(t, m.tree.RootNode(), 3)
			hit := root == "requests" || root == "httpx" || root == "urllib" || root == "urllib3"
			want := map[string]bool{}
			if hit {
				want = map[string]bool{"conn": true, "obj.link": true, "local": true}
			}
			if got := s.noRouteCall(m, calls[0]); got != hit {
				t.Errorf("skip assigned object %t, want %t", got, hit)
			}
			got := m.clientObjects()
			if got == nil || !maps.Equal(got, want) {
				t.Fatalf("objects %v, want %v", got, want)
			}
			got["cached"] = true
			if !m.clientObjects()["cached"] {
				t.Error("second lookup lost the cached map")
			}
		})
	}
}

func TestPythonClientModuleRequest(t *testing.T) {
	for _, root := range []string{"requests", "httpx", "urllib", "urllib3"} {
		t.Run(root, func(t *testing.T) {
			for _, suffix := range []string{".request", ".request.args", ".pool.request.request.path"} {
				q := root + suffix
				if got := packageRequest(q); got != q {
					t.Errorf("%q became %q", q, got)
				}
			}
		})
	}
	for _, tc := range []struct{ q, want string }{
		{"kit.request", "flask.request"}, {"kit.requests", "kit.requests"},
		{"kit.request.request.path", "flask.request.request.path"},
		{"kit.urllib.request.x", "flask.request.x"}, {"HTTPX.request.x", "flask.request.x"},
		{"os.request", "os.request"}, {"urllib30.request", "flask.request"},
	} {
		if got := packageRequest(tc.q); got != tc.want {
			t.Errorf("%q became %q, want %q", tc.q, got, tc.want)
		}
	}
}

func TestPythonClientModuleAliases(t *testing.T) {
	s := pythonHTTPVerbSet(t, "import urllib.request as net\nfrom kit import request as req\nimport quart as proxy\n")
	f := pythonFlow{set: s, module: s.modules["app.py"]}
	for _, tc := range []struct{ name, known, general string }{
		{"net.open", "urllib.request.open", "urllib.request.open"},
		{"req.args", "kit.request.args", "flask.request.args"},
		{"proxy.request.data", "flask.request.data", "flask.request.data"},
	} {
		f.route.route.Framework = "known"
		known := f.qualified(tc.name)
		f.route.route.Framework = generalFramework
		if got := f.qualified(tc.name); got != tc.general || known != tc.known {
			t.Errorf("%s gave %q, %q, want %q, %q", tc.name, known, got, tc.known, tc.general)
		}
	}
}

func TestPythonClientModuleRoutes(t *testing.T) {
	const src = `import httpx as h
def show(): pass
kit.get('/first', show)
h.get('/ignore', show)
pool = h.Client()
pool.get('/ignored', show)
other.post('/last', wrap(show))
@h.get('/skip')
def unused(): pass
`
	s := pythonHTTPVerbSet(t, src)
	g := s.generalRoutes(&analysis.AnalysisReport{}, nil, "")
	if len(g.routes) != 2 || len(g.unread) != 0 {
		t.Fatalf("got %d routes and %d unread", len(g.routes), len(g.unread))
	}
	handler := selectorSpan(src, 2)
	for i, w := range []struct {
		line         int
		method, path string
	}{{3, "GET", "/first"}, {7, "POST", "/last"}} {
		got := g.routes[i]
		r := got.route
		site := selectorSpan(src, w.line)
		id := fmt.Sprintf("route:app.py:%d:%s:%s:app.py:%d", site.StartByte, w.method, w.path, handler.StartByte)
		if r.ID != id || r.Method != w.method || r.PathPattern != w.path || r.Framework != "unknown" || r.Registration != site || r.Handler.Name != "show" || r.Handler.Span != handler ||
			len(r.Steps) != 2 || r.Steps[0].Symbol.Span != site || r.Steps[1].Symbol.Span != handler ||
			len(got.gaps) != 1 || got.gaps[0].Kind != "framework_unknown" || got.gaps[0].At != site {
			t.Errorf("route %d = %+v with gaps %+v, want %s", i, r, got.gaps, id)
		}
	}
}

func TestPythonClientModuleWrappers(t *testing.T) {
	for _, tc := range []struct{ name, expr, want string }{
		{"client", "requests.wrap(show)", ""},
		{"inside", "outer(httpx.wrap(show))", ""},
		{"limit", "outer(mid(inner(show)))", "show"},
		{"beyond", "outer(mid(inner(wrap(show))))", ""},
		{"class", "urllib3.build(show)", "urllib3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := pythonHTTPVerbSet(t, "class urllib3: pass\ndef show(): pass\n"+tc.expr+"\n")
			m := s.modules["app.py"]
			g := generalReader{set: s}
			expr := m.tree.RootNode().NamedChild(2).NamedChild(0)
			got, ok := g.handed(m, expr, 0)
			if ok != (tc.want != "") || ok && functionName(got) != tc.want {
				t.Errorf("%s resolved to %+v, %t, want %q", tc.expr, got, ok, tc.want)
			}
		})
	}
}
