package langpy

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestPythonURLPatterns(t *testing.T) {
	for _, tc := range []struct{ label, imp, name string }{
		{"path", "from django.urls import path as pattern", "django.urls.path"},
		{"re_path", "from django.urls import re_path as pattern", "django.urls.re_path"},
		{"url", "from django.conf.urls import url as pattern", "django.conf.urls.url"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s := pythonHTTPVerbSet(t, tc.imp+"\ndef view(request): pass\npattern('^news/?$', view, '/later')\n")
			m := s.modules["app.py"]
			call := finalNameCalls(t, m.tree.RootNode(), 1)[0]
			g := generalReader{set: s}
			if q := s.qualified(m, "pattern"); q != tc.name || !g.relativeCall(m, call) || g.mountCall(m, call) {
				t.Errorf("binding %q, want pattern %q", q, tc.name)
			}
			if paths := g.paths(m, call, callOperands(call)); !slices.Equal(paths, []string{"/news/?"}) {
				t.Errorf("general paths %q", paths)
			}
			f := pythonStatic{set: s, module: m, work: new(int)}
			v := f.call(call)
			if !v.known || v.route == nil || v.route.kind != "django" || v.route.path != "/news" ||
				!slices.Equal(v.route.verbs, []string{"GET", "POST"}) || v.route.fn == nil || !sameNode(v.route.fn.fn, m.funcs["view"]) || len(s.gaps) != 0 {
				t.Errorf("adapter route %+v, gaps %+v", v.route, s.gaps)
			}
			if got := s.dynamicRouteEntries(); len(got) != 0 {
				t.Errorf("unconsumed pattern registered %d routes", len(got))
			}
			// Only the generated walk checks this environment and invalidated root.
			f.env = map[string]*pythonStaticValue{"pattern": staticUnknown()}
			if f.call(call).route != nil {
				t.Error("local binding did not hide the pattern")
			}
			f.env = nil
			s.staticInvalid = map[string]bool{"app.py:pattern": true}
			if f.call(call).route != nil || !g.relativeCall(m, call) {
				t.Error("invalidation changed the wrong reading")
			}
		})
	}
}

func TestPythonURLIncludes(t *testing.T) {
	for _, mod := range []string{"django.urls", "django.conf.urls"} {
		t.Run(mod, func(t *testing.T) {
			source := "from " + mod + " import include as under\n" + `from django.urls import path
def page(request): pass
path('^one/$',under([path('x',page)]))
path('two/',under('absent'))
path('three/',other('absent'))
`
			s := pythonHTTPVerbSet(t, source)
			m := s.modules["app.py"]
			calls := finalNameCalls(t, m.tree.RootNode(), 7)
			g := s.generalRoutes(&analysis.AnalysisReport{}, nil, "")
			if !g.mountCall(m, calls[1]) || g.relativeCall(m, calls[1]) || g.mountCall(m, calls[6]) {
				t.Error("expected only the imported include to mount")
			}
			if len(g.routes) != 1 || g.routes[0].route.PathPattern != "/one/x" || g.routes[0].route.Handler.Name != "page" {
				t.Errorf("inline routes %+v", g.routes)
			}
			if len(g.later) != 1 || g.later[0].node.StartByte() != calls[5].StartByte() || len(g.unread) != 1 || g.unread[0].route.PathPattern != "/three/" {
				t.Errorf("deferred %v, unread %+v", g.later, g.unread)
			}
		})
	}
}

func TestPythonURLBindings(t *testing.T) {
	const src = `import django.urls as u
from django.urls import path as replaced
from other.urls import path
def replaced(): pass
u.path(unknown,'/later')
path('ignored','/later')
u.Path('ignored')
replaced('ignored')
u.path('first', '/later')
u.include([])
`
	s := pythonHTTPVerbSet(t, src)
	m := s.modules["app.py"]
	g := generalReader{set: s}
	root := m.tree.RootNode()
	if g.mountCall(m, nil) || g.mountCall(m, root) || g.relativeCall(m, root) {
		t.Fatal("non-call matched")
	}
	calls := finalNameCalls(t, root, 6)
	for i, want := range [][]string{nil, {"/later"}, nil, nil, {"/first"}, nil} {
		n := calls[i]
		if got := g.paths(m, n, callOperands(n)); !slices.Equal(got, want) || g.relativeCall(m, n) != (i == 0 || i == 4) || g.mountCall(m, n) != (i == 5) {
			t.Errorf("%s paths %q, want %q or wrong role", pyText(m, n), got, want)
		}
	}
}

const urlMountSource = `from django.urls import path, include
from django.conf.urls import include as legacy
def page(request): pass
routes = [path('^leaf/$', page)]
path('z/', legacy((routes, 'name')))
path('a/', include(routes))
path('z/', include(routes))
`

func TestPythonURLMountOrder(t *testing.T) {
	s := pythonHTTPVerbSet(t, urlMountSource)
	m := s.modules["app.py"]
	g := generalReader{set: s}
	call := finalNameCalls(t, m.tree.RootNode(), 7)[0]
	for range 2 {
		got := g.paths(m, call, callOperands(call))
		if !slices.Equal(got, []string{"/z/leaf/", "/a/leaf/", "/z/leaf/"}) || !g.mountsSet || len(g.mounts) != 3 {
			t.Fatalf("paths before deduplication %q, mounts %+v", got, g.mounts)
		}
	}
	if a, b := g.prefixesAt(m, call, 4), g.prefixesAt(m, call, 5); !slices.Equal(a, []string{"z/", "a/", "z/"}) || !slices.Equal(b, []string{""}) {
		t.Errorf("prefixes at depth four %q and five %q", a, b)
	}
}

func TestPythonURLFiles(t *testing.T) {
	root := t.TempDir()
	for name, source := range map[string]string{
		"app.py": `from django.urls import path, include
from django.conf.urls import include as old
from pages import selected
path('whole/',old('pages'))
path('only/',include(selected))
`,
		"pages.py": `from django.urls import path
def view(request): pass
selected = [path('first',view)]
more = [path('second',view)]
`,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := newPythonSet(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	g := s.generalRoutes(&analysis.AnalysisReport{}, nil, "pages.py")
	if len(g.mounts) != 2 || g.mounts[0].list != "" || g.mounts[1].list != "selected" || len(g.routes) != 2 || len(g.unread) != 0 {
		t.Fatalf("mounts %+v, routes %+v, unread %+v", g.mounts, g.routes, g.unread)
	}
	for i, want := range []string{"/only/first", "/whole/second"} {
		r := g.routes[i].route
		if r.PathPattern != want || r.Handler.Name != "view" || r.Handler.Span.File != "pages.py" || r.Registration.StartLine != i+3 {
			t.Errorf("route %d = %+v", i, r)
		}
	}
}

func TestPythonURLAdapterBounds(t *testing.T) {
	const src = "def handler(request): pass\nmake('x', handler)\n"
	s := pythonHTTPVerbSet(t, src)
	m := s.modules["app.py"]
	call := finalNameCalls(t, m.tree.RootNode(), 1)[0]
	f := pythonStatic{module: m, set: s}
	fn := &pythonStaticValue{module: m, fn: m.funcs["handler"]}
	foreign := &pythonStaticValue{module: &pythonModule{}, fn: fn.fn}
	name := "django.urls.path"
	for _, args := range [][]*pythonStaticValue{nil, {staticText("news")}, {staticUnknown(), fn}, {staticText("news"), staticUnknown(), fn}, {staticText("news"), foreign}} {
		if v, ok := f.adapterCall(call, name, nil, args); !ok || v == nil || v.known || v.route != nil || len(s.gaps) != 0 {
			t.Errorf("arguments %v gave %+v, handled %t, gaps %+v", args, v, ok, s.gaps)
		}
	}
	for _, miss := range []string{"django.urls.include", "django.conf.urls.include", "other.urls.path", "django.urls.Path", "path", "django.urls.path.extra", ""} {
		if v, ok := f.adapterCall(call, miss, nil, nil); ok || v != nil {
			t.Errorf("%q handled as %+v", miss, v)
		}
	}
	for _, pattern := range []string{"(x)", "[0]", "a|b", "x*", "y+"} {
		s.gaps = nil
		v, ok := f.adapterCall(call, name, nil, []*pythonStaticValue{staticText(pattern), fn})
		if !ok || v.known || v.route != nil || len(s.gaps) != 1 || s.gaps[0].Kind != "python_dynamic_unresolved" ||
			s.gaps[0].At != selectorSpan(src, 2) || s.gaps[0].Detail != "Django URL pattern has groups or alternation; route left unexpanded" {
			t.Errorf("pattern %q gave %+v, handled %t, gaps %+v", pattern, v, ok, s.gaps)
		}
	}
	v, ok := f.adapterCall(call, "aiohttp.web.post", nil, []*pythonStaticValue{staticText("/item"), fn})
	if !ok || v.route == nil || v.route.kind != "aiohttp" || !slices.Equal(v.route.verbs, []string{"POST"}) {
		t.Errorf("neighbor %+v", v)
	}
}

const urlReadingsSource = `from django.urls import path
from django.conf.urls import url
def view(request): pass
item = path('news', view)
urlpatterns = [item, item]
url('missing', external)
`

func TestPythonURLReadings(t *testing.T) {
	s := pythonHTTPVerbSet(t, urlReadingsSource)
	placed, called := s.routeEntries(), s.dynamicRouteEntries()
	joined := joinReadings(placed, called)
	if len(placed) != 0 || len(called) != 2 || len(joined) != 2 || len(s.gaps) != 0 {
		t.Fatalf("placed %d, called %d, joined %d, gaps %+v", len(placed), len(called), len(joined), s.gaps)
	}
	site := selectorSpan(urlReadingsSource, 4)
	site.StartByte += len("item = ")
	handler := selectorSpan(urlReadingsSource, 3)
	consumer := selectorSpan(urlReadingsSource, 5)
	for i, verb := range []string{"GET", "POST"} {
		id := fmt.Sprintf("route:app.py:%d:%s:/news", site.StartByte, verb)
		for _, pr := range []pythonRoute{called[i], joined[i]} {
			r := pr.route
			if r.ID != id || r.Method != verb || r.Framework != "django" || !pr.generated || r.PathPattern != "/news" ||
				r.Registration != site || r.Handler.Name != "view" || r.Handler.Span != handler || len(pr.gaps) != 0 ||
				len(pr.provenance) != 1 || pr.provenance[0].Kind != "route_consumer" || pr.provenance[0].Span != consumer ||
				len(r.Steps) != 2 || r.Steps[0].Symbol.Span != site || r.Steps[1].Symbol.Span != handler ||
				pr.instance != fmt.Sprintf("app.py:%s:django:%d", s.modules["app.py"].hash, consumer.StartByte) {
				t.Errorf("route %d = %+v, provenance %+v, instance %q", i, r, pr.provenance, pr.instance)
			}
		}
	}
	for _, known := range [][]pythonRoute{nil, joined} {
		g := s.generalRoutes(&analysis.AnalysisReport{}, known, "")
		if len(g.unread) != 1 || len(g.later) != 1 || len(g.further) != 0 {
			t.Fatalf("pending %v, unread %+v, further %d", g.later, g.unread, len(g.further))
		}
		u := g.unread[0]
		at := selectorSpan(urlReadingsSource, 6)
		if u.route.ID != fmt.Sprintf("route:app.py:%d:ALL:/missing", at.StartByte) || u.route.Registration != at ||
			len(u.gaps) != 2 || u.gaps[0].Kind != "framework_unknown" || u.gaps[1].Kind != "unresolved_handler" || u.gaps[0].At != at || u.gaps[1].At != at {
			t.Errorf("unread %+v gaps %+v", u.route, u.gaps)
		}
		if known != nil {
			if len(g.routes) != 0 {
				t.Errorf("known site repeated %+v", g.routes)
			}
			continue
		}
		if len(g.routes) != 1 {
			t.Fatalf("general routes %+v", g.routes)
		}
		p := g.routes[0]
		if p.route.ID != fmt.Sprintf("route:app.py:%d:ALL:/news:app.py:%d", site.StartByte, handler.StartByte) ||
			p.route.Registration != site || p.route.Handler.Span != handler || len(p.gaps) != 1 || p.gaps[0].Kind != "framework_unknown" || p.gaps[0].At != site {
			t.Errorf("general route %+v gaps %+v", p.route, p.gaps)
		}
	}
}
