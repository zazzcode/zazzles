package langjs

import "testing"

func BenchmarkJSBuiltinObject(b *testing.B) {
	for _, tc := range []struct {
		label, source, key string
		hit                bool
	}{
		{"hit", "Math.max(1,2)", "Math", true},
		{"miss", "Other.max(1,2)", "Other", false},
		{"shadow", "function use(Math){ Math.max(1,2) }", "Math", false},
		{"write", "Math.max(1,2); Math.extra = 1", "Math", false},
	} {
		b.Run(tc.label, func(b *testing.B) {
			f, calls := independentCalls(b, tc.source)
			if f.set.unboundBuiltin(f.module, calls[0], tc.key) != tc.hit {
				b.Fatal(tc.source)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.set.unboundBuiltin(f.module, calls[0], tc.key)
			}
		})
	}
	for _, tc := range []struct {
		label, source, receiver string
	}{
		{"static", "Date.pick()", "builtin:Date"},
		{"instance", "new Date().pick()", "builtin:Date#instance"},
		{"unknown", "Other.pick()", ""},
		{"cached", "Date.pick()", "builtin:Date"},
	} {
		b.Run(tc.label, func(b *testing.B) {
			f, calls := independentCalls(b, tc.source)
			resolve := f.set.resolveCallSite
			if tc.label == "cached" {
				resolve = f.set.callResolution
			}
			if got := resolve(f.module, calls[0]); got.Receiver != tc.receiver {
				b.Fatalf("%s got %+v", tc.source, got)
			}
			b.ReportAllocs()
			for b.Loop() {
				resolve(f.module, calls[0])
			}
		})
	}
}
