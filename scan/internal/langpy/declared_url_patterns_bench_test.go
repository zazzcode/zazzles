package langpy

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func BenchmarkPythonURLCalls(b *testing.B) {
	for _, tc := range []struct {
		name, source       string
		general, generated int
	}{
		{"pattern", urlReadingsSource, 2, 2},
		{"includes", urlMountSource, 2, 0},
		{"miss", "from other.urls import path\ndef view(request): pass\nurlpatterns = [path('news', view)]\n", 0, 0},
	} {
		b.Run("general/"+tc.name, func(b *testing.B) {
			s := pythonHTTPVerbSet(b, tc.source)
			g := s.generalRoutes(&analysis.AnalysisReport{}, nil, "")
			if got := len(g.routes) + len(g.unread); got != tc.general {
				b.Fatalf("got %d general routes, want %d", got, tc.general)
			}
			b.ReportAllocs()
			for b.Loop() {
				s.gaps = s.gaps[:0]
				s.generalRoutes(&analysis.AnalysisReport{}, nil, "")
			}
		})
		b.Run("generated/"+tc.name, func(b *testing.B) {
			s := pythonHTTPVerbSet(b, tc.source)
			if got := len(s.dynamicRouteEntries()); got != tc.generated {
				b.Fatalf("got %d generated routes, want %d", got, tc.generated)
			}
			b.ReportAllocs()
			for b.Loop() {
				s.gaps = s.gaps[:0]
				s.dynamicRouteEntries()
			}
		})
	}
}
