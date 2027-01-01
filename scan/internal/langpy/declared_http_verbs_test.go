package langpy

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func pythonHTTPVerbSet(t testing.TB, source string) *pythonSet {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := newPythonSet(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	if m := s.modules["app.py"]; m == nil || m.tree.RootNode().HasError() {
		t.Fatal("expected a valid module")
	}
	return s
}

func TestPythonHTTPVerbCalls(t *testing.T) {
	cases := []struct{ name, call, want string }{
		{"suffix", "kit.add_hEaD('post', methods=['patch'])", "HEAD"},
		{"attribute", "api.get('options')", "GET"},
		{"decorator", "@kit.route('/a', endpoint='put', methods=['options','get','GET','TRACE'])\ndef page(): pass", "OPTIONS GET GET"},
		{"decoratorMiss", "@kit.route('/b', endpoint='post', methods=unknown)\ndef other(): pass", ""},
		{"decoratorSuffix", "@kit.post('/c', methods=['get'])\ndef last(): pass", "POST"},
		{"decoratorFallback", "@kit.route('/d', endpoint='get')\ndef bare(): pass", "GET"},
		{"operands", "kit.route('patch', 'PUT', method='delete', endpoint='HEAD')", "PATCH PUT DELETE HEAD"},
		{"collections", "kit.route(['get','post','GET'], ('put','patch'), {'delete','head','options'}, [' GET','put ',['post'],name])", "GET POST GET PUT PATCH DELETE HEAD OPTIONS"},
		{"unknown", "kit.forget('GET ', 'putx', 'trace', 'DEL', name)", ""},
	}
	var src strings.Builder
	for _, tc := range cases {
		src.WriteString(tc.call + "\n")
	}
	m := pythonHTTPVerbSet(t, src.String()).modules["app.py"]
	calls := finalNameCalls(t, m.tree.RootNode(), len(cases))
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := methodsOfCall(m, calls[i])
			if !slices.Equal(got, strings.Fields(tc.want)) || (tc.want == "" && got != nil) {
				t.Errorf("%s gave %q, want %q", tc.call, got, tc.want)
			}
		})
	}
}

func TestPythonHTTPVerbTable(t *testing.T) {
	const src = `bind({'get':'old', 'GeT':'last', 'POST':'', key:'other',
      'patch':'write', 'delete':'remove', 'head':'peek', 'OPTIONS':'help',
      'Head':dynamic, ' POST':'space', 'trace':'unknown', 'inner':{'put':'nested'}})
`
	m := pythonHTTPVerbSet(t, src).modules["app.py"]
	got := verbTable(m, finalNameCalls(t, m.tree.RootNode(), 1)[0])
	want := map[string]string{"GET": "last", "POST": "", "PUT": "nested", "PATCH": "write", "DELETE": "remove", "HEAD": "peek", "OPTIONS": "help"}
	if !maps.Equal(got, want) {
		t.Errorf("verb table %v, want %v", got, want)
	}
}

// Declaration order deliberately disagrees with verb, prefix and case order.
const httpVerbClass = `class View:
    def OPTIONS(self): pass
    def on_head(self): pass
    def delete(self): pass
    def do_PATCH(self): pass
    def put(self): pass
    def POST(self): pass
    def do_GET(self): pass
    def do_get(self): pass
    def on_GET(self): pass
    def on_get(self): pass
    def GET(self): pass
    def get(self): pass
    def Get(self): pass
    def trace(self): pass
    def __call__(self): pass
`

func TestPythonHTTPVerbHandlers(t *testing.T) {
	s := pythonHTTPVerbSet(t, httpVerbClass)
	m := s.modules["app.py"]
	d := pythonDefinition{m, m.tree.RootNode().NamedChild(0)}
	g := generalReader{set: s}
	for _, tc := range []struct {
		name    string
		mapping map[string]string
		want    string
	}{
		{"conventions", nil, "GET:get GET:GET GET:on_get GET:on_GET GET:do_get GET:do_GET POST:POST PUT:put PATCH:do_PATCH DELETE:delete HEAD:on_head OPTIONS:OPTIONS"},
		{"mapped", map[string]string{"DELETE": "GET", "POST": "trace", "GET": "absent", "HEAD": "", "PATCH": "Get"}, "GET:- POST:trace PATCH:Get DELETE:GET"},
		{"emptyTarget", map[string]string{"GET": ""}, ":__call__"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, h := range g.handlers(d, tc.mapping) {
				if h.owner != s.ownerOf(d) {
					t.Fatal("lost handler owner")
				}
				name := "-"
				if h.node != nil {
					name = functionName(h.pythonDefinition)
				}
				got = append(got, h.verb+":"+name)
			}
			if !slices.Equal(got, strings.Fields(tc.want)) {
				t.Errorf("handlers %q, want %q", got, tc.want)
			}
		})
	}
}

const httpVerbResources = `from flask import Flask
from flask_restx import Api, Resource as Base
app = Flask(__name__)
api = Api(app)
ns = api.namespace('api')
@ns.route('/item')
class Item(Base):
    def OPTIONS(self): pass
    @decorate
    def pAtCh(self): pass
    def POST(self): pass
    def Trace(self): pass
    def on_get(self): pass
    def HeAd(self): pass
    def delete(self): pass
    def get(self): pass
    def PUT(self): pass
    def GET(self): pass
@ns.route('/other')
class Other:
    def get(self): pass
@app.route('/default')
def fallback(): pass
@app.route('/free', methods=['trace','Get','trace'])
def free(): pass
`

// Check before the pipeline sorts the inventory. The two resource GET methods
// share an ID but their handlers and source spans differ.
func TestPythonHTTPVerbRoutes(t *testing.T) {
	s := pythonHTTPVerbSet(t, httpVerbResources)
	got := s.routeEntries()
	want := []struct {
		method, path, handler string
		reg, line             int
	}{
		{"OPTIONS", "/api/item", "OPTIONS", 6, 8},
		{"PATCH", "/api/item", "pAtCh", 6, 10},
		{"POST", "/api/item", "POST", 6, 11},
		{"HEAD", "/api/item", "HeAd", 6, 14},
		{"DELETE", "/api/item", "delete", 6, 15},
		{"GET", "/api/item", "get", 6, 16},
		{"PUT", "/api/item", "PUT", 6, 17},
		{"GET", "/api/item", "GET", 6, 18},
		{"GET", "/default", "fallback", 22, 23},
		{"TRACE", "/free", "free", 24, 25},
		{"GET", "/free", "free", 24, 25},
		{"TRACE", "/free", "free", 24, 25},
	}
	if len(got) != len(want) || len(s.gaps) != 0 {
		t.Fatalf("%d routes, want %d, gaps %+v", len(got), len(want), s.gaps)
	}
	lines := strings.Split(httpVerbResources, "\n")
	span := func(line int) analysis.Span {
		text := lines[line-1]
		end := len(strings.Join(lines[:line], "\n"))
		return analysis.Span{File: "app.py", StartLine: line, EndLine: line, StartByte: end - len(strings.TrimSpace(text)), EndByte: end}
	}
	for i, w := range want {
		r := got[i].route
		framework := "flask_restx"
		if w.reg != 6 {
			framework = "flask"
		}
		id := fmt.Sprintf("route:app.py:%d:%s:%s", span(w.reg).StartByte, w.method, w.path)
		if r.Method != w.method || r.PathPattern != w.path || r.ID != id || r.Framework != framework ||
			len(got[i].gaps) != 0 || r.Handler.Kind != "function" ||
			r.Registration != span(w.reg) || r.Handler.Name != w.handler || r.Handler.Span != span(w.line) ||
			len(r.Steps) != 2 || r.Steps[0].Kind != "registration" || r.Steps[1].Kind != "handler" ||
			r.Steps[0].Symbol.Span != r.Registration || r.Steps[1].Symbol.Span != r.Handler.Span {
			t.Errorf("route %d = %+v, gaps %+v, want %+v", i, r, got[i].gaps, w)
		}
	}
}
