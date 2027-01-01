package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func BenchmarkNextMethodRank(b *testing.B) {
	for _, tc := range []struct {
		name string
		rank int
	}{
		{"GET", 0}, {"PUT", 3}, {"OPTIONS", 6}, {"default", 7},
	} {
		b.Run(tc.name, func(b *testing.B) {
			if got := methodOrder(tc.name); got != tc.rank {
				b.Fatalf("rank of %q = %d", tc.name, got)
			}
			b.ReportAllocs()
			for b.Loop() {
				methodOrder(tc.name)
			}
		})
	}
}

// Entries reuse a parsed module. Inventory opens the files on each call.
func BenchmarkNextMethodReaders(b *testing.B) {
	s, m, p := nextMethodProject(b)
	b.Run("entries", func(b *testing.B) {
		out := new(analysis.AnalysisReport)
		s.nextRouteEntries(out, m, p)
		if len(out.Entries) != 8 || out.Entries[0].Name != "GET /books" || len(out.Gaps) != 1 {
			b.Fatal("unexpected entries or gaps")
		}
		b.ReportAllocs()
		for b.Loop() {
			s.nextRouteEntries(new(analysis.AnalysisReport), m, p)
		}
	})
	b.Run("inventory", func(b *testing.B) {
		files := []string{nextMethodFile}
		routes, gaps, err := nextRouteInventory(s.root, files)
		if err != nil || len(routes) != 8 || routes[0].Method != "OPTIONS" || len(gaps) != 0 {
			b.Fatalf("got %d routes, %d gaps and %v", len(routes), len(gaps), err)
		}
		b.ReportAllocs()
		for b.Loop() {
			if _, _, err := nextRouteInventory(s.root, files); err != nil {
				b.Fatal(err)
			}
		}
	})
}
