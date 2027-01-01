package langpy

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func BenchmarkPythonClientModule(b *testing.B) {
	for _, tc := range []struct{ name, q, want string }{
		{"request_hit", "urllib.request.open", "urllib.request.open"},
		{"request_miss", "kit.request.path", "flask.request.path"},
		{"request_skip", "app.start", "app.start"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			if got := packageRequest(tc.q); got != tc.want {
				b.Fatal(got)
			}
			b.ReportAllocs()
			for b.Loop() {
				packageRequest(tc.q)
			}
		})
	}
	for _, tc := range []struct {
		name, src string
		skip      bool
	}{
		{"raw", "httpx.get('/')", true},
		{"qualified", "import requests as c\nc.get('/')", true},
		{"miss", "app.get('/')", false},
		{"language", "os.path.join('/')", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := pythonHTTPVerbSet(b, tc.src+"\n")
			m := s.modules["app.py"]
			call := finalNameCalls(b, m.tree.RootNode(), 1)[0]
			if s.noRouteCall(m, call) != tc.skip {
				b.Fatal(tc.src)
			}
			b.ReportAllocs()
			for b.Loop() {
				s.noRouteCall(m, call)
			}
		})
	}
	const src = "import requests as c\nsession = c.Session()\ndef show(): pass\nsession.get('/a', show)\nkit.post('/b', show)\n"
	for _, tc := range []struct {
		name, code string
		cold       bool
		want       int
	}{
		{"cold", src, true, 1}, {"cached", src, false, 1}, {"no_import", "session = other.Session()\n", true, 0},
	} {
		b.Run(tc.name, func(b *testing.B) {
			m := pythonHTTPVerbSet(b, tc.code).modules["app.py"]
			if got := m.clientObjects(); len(got) != tc.want || got["session"] != (tc.want == 1) {
				b.Fatal(got)
			}
			b.ReportAllocs()
			for b.Loop() {
				if tc.cold {
					m.clients = nil
				}
				m.clientObjects()
			}
		})
	}
	b.Run("routes", func(b *testing.B) {
		s := pythonHTTPVerbSet(b, src)
		if g := s.generalRoutes(&analysis.AnalysisReport{}, nil, ""); len(g.routes) != 1 || g.routes[0].route.PathPattern != "/b" {
			b.Fatal(g.routes)
		}
		b.ReportAllocs()
		for b.Loop() {
			s.generalRoutes(&analysis.AnalysisReport{}, nil, "")
		}
	})
}
