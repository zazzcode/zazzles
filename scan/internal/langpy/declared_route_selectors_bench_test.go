package langpy

import "testing"

func BenchmarkPythonRouteSelector(b *testing.B) {
	for _, tc := range []struct {
		name, source   string
		placed, called int
	}{
		{"route", selectorSource("route"), 1, 1},
		{"get", selectorSource("get"), 1, 1},
		{"head", selectorSource("head"), 1, 1},
		{"miss", selectorSource("trace"), 0, 0},
		{"methods", selectorMethods, 4, 4},
		{"rules", selectorRules, 0, 5},
	} {
		for _, walk := range []struct {
			name string
			read func(*pythonSet) []pythonRoute
			want int
		}{
			{"placed", (*pythonSet).routeEntries, tc.placed},
			{"called", (*pythonSet).dynamicRouteEntries, tc.called},
		} {
			b.Run(walk.name+"/"+tc.name, func(b *testing.B) {
				s := pythonHTTPVerbSet(b, tc.source)
				if got := len(walk.read(s)); got != walk.want {
					b.Fatalf("got %d routes, want %d", got, walk.want)
				}
				b.ReportAllocs()
				for b.Loop() {
					s.gaps = s.gaps[:0]
					walk.read(s)
				}
			})
		}
	}
}
