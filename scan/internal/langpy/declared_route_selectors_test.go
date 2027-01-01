package langpy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const selectorApp = "from flask import Flask\napp = Flask(__name__)\n"

// Registration and handler are each one source line in these examples.
func selectorSpan(source string, line int) analysis.Span {
	lines := strings.Split(source, "\n")
	end := len(strings.Join(lines[:line], "\n"))
	return analysis.Span{File: "app.py", StartLine: line, EndLine: line, StartByte: end - len(strings.TrimSpace(lines[line-1])), EndByte: end}
}

type selectorRoute struct {
	method, path, handler string
	site, line            int
	generated             bool
}

func checkSelectorRoutes(t *testing.T, source string, got []pythonRoute, want ...selectorRoute) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d routes, want %d", len(got), len(want))
	}
	for i, w := range want {
		r := got[i].route
		site, handler := selectorSpan(source, w.site), selectorSpan(source, w.line)
		id := fmt.Sprintf("route:app.py:%d:%s:%s", site.StartByte, w.method, w.path)
		if r.ID != id || r.Method != w.method || r.PathPattern != w.path || r.Framework != "flask" || got[i].generated != w.generated ||
			r.Registration != site || r.Handler.Name != w.handler || r.Handler.Span != handler || r.Handler.Kind != "function" ||
			len(got[i].gaps) != 0 || len(r.Steps) != 2 || r.Steps[0].Symbol.Span != site || r.Steps[1].Symbol.Span != handler {
			t.Errorf("route %d = %+v, generated %t, gaps %+v, want %+v", i, r, got[i].generated, got[i].gaps, w)
		}
	}
}

func selectorSource(name string) string {
	return selectorApp + "def setup():\n    @app." + name + "('/item')\n    def view(): pass\nsetup()\n"
}

func TestPythonRouteSelectorNames(t *testing.T) {
	for _, tc := range []struct{ name, method string }{
		{"get", "GET"}, {"post", "POST"}, {"put", "PUT"}, {"patch", "PATCH"},
		{"delete", "DELETE"}, {"options", "OPTIONS"}, {"head", "HEAD"}, {"route", "GET"},
		{"GET", ""}, {"trace", ""}, {"my_get", ""}, {"Route", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := selectorSource(tc.name)
			s := pythonHTTPVerbSet(t, src)
			placed, called := s.routeEntries(), s.dynamicRouteEntries()
			var static, generated []selectorRoute
			if tc.method != "" {
				static = []selectorRoute{{tc.method, "/item", "view", 4, 5, false}}
				generated = []selectorRoute{{tc.method, "/item", "view", 4, 5, true}}
			}
			checkSelectorRoutes(t, src, placed, static...)
			checkSelectorRoutes(t, src, called, generated...)
			checkSelectorRoutes(t, src, joinReadings(placed, called), static...)
			if len(s.gaps) != 0 {
				t.Fatal(s.gaps)
			}
		})
	}
}

const selectorMethods = selectorApp + `def setup():
    @app.route('/a', methods=['miX','GET','mix'])
    def first(): pass
    @app.post('/b', methods=['DELETE'])
    def second(): pass
    @app.route('/empty', methods=[])
    def empty(): pass
setup()
`

// The static walk uppercases both spellings of MIX. Only the generated
// GET and POST coincide with a placed route at the same site.
func TestPythonRouteSelectorMethods(t *testing.T) {
	s := pythonHTTPVerbSet(t, selectorMethods)
	placed, called := s.routeEntries(), s.dynamicRouteEntries()
	static := []selectorRoute{
		{"MIX", "/a", "first", 4, 5, false}, {"GET", "/a", "first", 4, 5, false},
		{"MIX", "/a", "first", 4, 5, false}, {"POST", "/b", "second", 6, 7, false},
	}
	generated := []selectorRoute{
		{"miX", "/a", "first", 4, 5, true}, {"GET", "/a", "first", 4, 5, true},
		{"mix", "/a", "first", 4, 5, true}, {"POST", "/b", "second", 6, 7, true},
	}
	checkSelectorRoutes(t, selectorMethods, placed, static...)
	checkSelectorRoutes(t, selectorMethods, called, generated...)
	checkSelectorRoutes(t, selectorMethods, joinReadings(placed, called), append(static, generated[0], generated[2])...)
	if len(s.gaps) != 0 {
		t.Fatal(s.gaps)
	}
}

const selectorRules = selectorApp + `def setup():
    @app.add_url_rule('/decorated', methods=['put','OTHER'])
    def show(): pass
    def direct(): pass
    app.add_url_rule('/direct', 'page', direct, methods=['delete','other'])
    app.add_url_rule('/default', 'page', direct)
    app.add_url_rule('/decorated-name', 'page', show)
    app.add_url_rule('/short', direct)
    app.add_url_rule('/wrong', direct, 'page')
    app.ADD_URL_RULE('/ignored', 'page', direct)
setup()
app.add_url_rule('/outside', 'page', setup)
`

// A decorator passes its definition directly. Looking up that same
// decorated name as a positional callback gives an unknown value.
func TestPythonRouteSelectorRules(t *testing.T) {
	s := pythonHTTPVerbSet(t, selectorRules)
	checkSelectorRoutes(t, selectorRules, s.routeEntries())
	sites := []int{4, 7, 8, 9, 10, 11, 14}
	if len(s.gaps) != len(sites) {
		t.Fatalf("static gaps %+v", s.gaps)
	}
	for i, line := range sites {
		at := selectorSpan(selectorRules, line)
		if line == 4 {
			at.StartByte++
		} // The call starts after @.
		if g := s.gaps[i]; g.Kind != "python_registration_unresolved" || g.At != at {
			t.Errorf("gap %d = %+v, want call at %+v", i, g, at)
		}
	}
	called := s.dynamicRouteEntries()
	checkSelectorRoutes(t, selectorRules, called,
		selectorRoute{"put", "/decorated", "show", 4, 5, true},
		selectorRoute{"OTHER", "/decorated", "show", 4, 5, true},
		selectorRoute{"delete", "/direct", "direct", 7, 6, true},
		selectorRoute{"other", "/direct", "direct", 7, 6, true},
		selectorRoute{"GET", "/default", "direct", 8, 6, true})
	if len(s.gaps) != len(sites) {
		t.Fatalf("generated gaps %+v", s.gaps)
	}
}

func TestPythonRouteSelectorPaths(t *testing.T) {
	const src = selectorApp + `def setup(path):
    @app.get(path)
    def by_name(): pass
    @app.head(rule='/rule')
    def rule(): pass
    @app.post(path='/path')
    def named(): pass
    @app.put('relative')
    def relative(): pass
    @missing.GET('/unknown')
    def missing_view(): pass
setup('/known')
`
	s := pythonHTTPVerbSet(t, src)
	placed := s.routeEntries()
	checkSelectorRoutes(t, src, placed, selectorRoute{"HEAD", "/rule", "rule", 6, 7, false}, selectorRoute{"PUT", "/relative", "relative", 10, 11, false})
	if len(s.gaps) != 2 {
		t.Fatalf("static gaps %+v", s.gaps)
	}
	for i, line := range []int{4, 8} {
		if g := s.gaps[i]; g.Kind != "dynamic_path" || g.At != selectorSpan(src, line) {
			t.Errorf("gap %d = %+v, want line %d", i, g, line)
		}
	}
	called := s.dynamicRouteEntries()
	checkSelectorRoutes(t, src, called, selectorRoute{"GET", "/known", "by_name", 4, 5, true}, selectorRoute{"POST", "/path", "named", 8, 9, true})
	if len(s.gaps) != 5 {
		t.Fatalf("all gaps %+v", s.gaps)
	}
	for i, line := range []int{6, 10, 12} {
		at := selectorSpan(src, line)
		at.StartByte++
		detail := "Generated registration path remains unresolved"
		if line == 12 {
			detail = "Generated registration receiver is shadowed, mutable or unbound"
		}
		if g := s.gaps[2+i]; g.Kind != "python_dynamic_unresolved" || g.At != at || g.Detail != detail {
			t.Errorf("gap %d = %+v, want %q at %+v", 2+i, g, detail, at)
		}
	}
}
