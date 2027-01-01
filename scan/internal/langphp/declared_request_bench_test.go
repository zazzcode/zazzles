package langphp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Keep parsing, receiver setup and result checks outside the timed reads.
func BenchmarkRequestProperty(b *testing.B) {
	for _, tc := range []struct {
		label, name, binding string
		hit                  bool
	}{
		{"first", "query", "symfony_request", true},
		{"last", "server", "symfony_request", true},
		{"miss", "other", "symfony_request", false},
		{"unbound", "headers", "", false},
	} {
		b.Run(tc.label, func(b *testing.B) {
			root := b.TempDir()
			if err := os.WriteFile(filepath.Join(root, "sample.php"), []byte("<?php $r->"+tc.name+";"), 0600); err != nil {
				b.Fatal(err)
			}
			s, err := newPHPSet(root)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(s.close)
			m := s.modules["sample.php"]
			n := m.tree.RootNode().NamedChild(1).NamedChild(0)
			if n.Kind() != "member_access_expression" || phpText(m, n) != "$r->"+tc.name {
				b.Fatal(phpText(m, n))
			}
			f := newPHPWitnessFlow(s, m)
			v := phpValue{binding: tc.binding}
			f.env["r"] = v
			scope := twigScope{flow: f, call: n}
			want := ""
			if tc.hit {
				want = tc.name
			}
			check := func(got phpValue, ok bool) {
				b.Helper()
				if ok != tc.hit || got.driver != want || (got.binding == "symfony_bag") != tc.hit {
					b.Fatalf("hit %v and driver %q", ok, got.driver)
				}
			}
			b.Run("direct", func(b *testing.B) {
				b.ReportAllocs()
				var got phpValue
				var ok bool
				for b.Loop() {
					got, ok = symfonyRequestProperty(v, tc.name)
				}
				check(got, ok)
			})
			b.Run("read", func(b *testing.B) {
				b.ReportAllocs()
				var got phpValue
				var ok bool
				for b.Loop() {
					got, ok = f.propertyRead(n)
				}
				check(got, ok)
			})
			b.Run("twig", func(b *testing.B) {
				b.ReportAllocs()
				var got phpValue
				for b.Loop() {
					got = scope.property(v, tc.name, nil, false, analysis.Evidence{})
				}
				check(got, !got.unknown)
			})
		})
	}
}
