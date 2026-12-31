package langphp

import (
	"strings"
	"testing"
)

// BenchmarkDoctrineSetterLookup compares the exact keys, including
// the adjacent singular and plural spellings.
func BenchmarkDoctrineSetterLookup(b *testing.B) {
	for _, key := range []string{"distinct", "resetdqlpart", "resetdqlparts", "setquerycachelifetime", "resetdqlpartx"} {
		b.Run(key, func(b *testing.B) {
			name := strings.Clone(key)
			var ok bool
			b.ReportAllocs()
			for b.Loop() {
				ok = doctrineFluent(name)
			}
			if ok != (name != "resetdqlpartx") {
				b.Fatal(name, ok)
			}
		})
	}
}

// BenchmarkDoctrineSetterCall includes receiver selection and case folding.
func BenchmarkDoctrineSetterCall(b *testing.B) {
	for _, binding := range []string{"doctrine_builder", "doctrine_query"} {
		b.Run(binding, func(b *testing.B) {
			for _, tc := range []struct {
				name, method string
				hit          bool
			}{
				{"key", "setmaxresults", true},
				{"mixed", "setMaxResults", true},
				{"miss", "setmaxresultsx", false},
				{"earlier", "setparameter", true},
			} {
				b.Run(tc.name, func(b *testing.B) {
					f := phpFlow{symfony: &symfonyProject{}}
					receiver := setterReceiver(binding, 3)
					name := strings.Clone(tc.method)
					var got phpValue
					var ok bool
					b.ReportAllocs()
					for b.Loop() {
						got, ok = f.doctrineSQLCall(nil, receiver, name, nil, nil)
					}
					if ok != tc.hit || got.binding != binding || got.objectID != 3 || got.sqlText != receiver.sqlText || len(got.sqlParams) != 2 {
						b.Fatal(got, ok)
					}
				})
			}
		})
	}
}
