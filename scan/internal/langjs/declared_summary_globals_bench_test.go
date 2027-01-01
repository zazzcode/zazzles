package langjs

import "testing"

func BenchmarkJSSummaryGlobal(b *testing.B) {
	for _, tc := range []struct{ label, source, key, want string }{
		{"hit", "Math.pick()", "Math", "constant"},
		{"miss", "Other.pick()", "Other", ""},
		{"shadow", "function f(Math){ Math.pick() }", "Math", ""},
		{"write", "Math.pick(); Math.other = 1", "Math", ""},
		{"import", "import Math from 'other'; Math.pick()", "Math", "imported"},
		{"declaration", "const Math = 1; check(Math + 1)", "Math", "constant"},
		{"summary", "NaN.pick()", "NaN", "constant"},
		{"page", "Promise.pick()", "Promise", ""},
	} {
		b.Run(tc.label, func(b *testing.B) {
			f, calls := independentCalls(b, tc.source)
			if got := moduleBindingClass(f.set, f.module, calls[0], tc.key); got != tc.want {
				b.Fatalf("got %q, want %q", got, tc.want)
			}
			b.ReportAllocs()
			for b.Loop() {
				moduleBindingClass(f.set, f.module, calls[0], tc.key)
			}
		})
	}
}
