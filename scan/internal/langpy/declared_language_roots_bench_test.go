package langpy

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func BenchmarkPythonLanguageRoot(b *testing.B) {
	for _, tc := range []struct{ name, q, want string }{
		{"request", "logging.request.info", "logging.request.info"},
		{"client", "urllib.request", "urllib.request"},
		{"unknown", "kit.request.path", "flask.request.path"},
		{"absent", "kit.serve", "kit.serve"},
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
		{"builtin", "print('/')", true},
		{"qualified", "import pathlib as lib\nlib.get('/')", true},
		{"other", "kit.open('/')", false},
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
	b.Run("routes", func(b *testing.B) {
		s := pythonHTTPVerbSet(b, "import os as lib\ndef show(): pass\nlib.get('/a', show)\nkit.post('/b', show)\n")
		if g := s.generalRoutes(&analysis.AnalysisReport{}, nil, ""); len(g.routes) != 1 || g.routes[0].route.PathPattern != "/b" {
			b.Fatal(g.routes)
		}
		b.ReportAllocs()
		for b.Loop() {
			s.generalRoutes(&analysis.AnalysisReport{}, nil, "")
		}
	})
}
