package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func BenchmarkJSWebAwait(b *testing.B) {
	for _, c := range []struct {
		name, call string
		want       bool
		deps       int
	}{
		{"body", "req.json()", true, 1},
		{"form", "req.formData()", true, 0},
		{"file", "file.text()", true, 1},
		{"stream", "file.stream()", false, 1},
	} {
		b.Run("check_"+c.name, func(b *testing.B) {
			f, n := webAwaitCall(b, c.call)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if got := f.webAwaitable(n); got != c.want {
					b.Fatalf("awaitable %t", got)
				}
			}
		})
		b.Run("value_"+c.name, func(b *testing.B) {
			f, n := webAwaitCall(b, c.call)
			outer := n.Parent()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				f.work = 0
				if _, ok := f.webValue(outer); ok != c.want {
					b.Fatalf("handled %t", ok)
				}
			}
		})
		b.Run("transfer_"+c.name, func(b *testing.B) {
			f, n := webAwaitCall(b, c.call)
			seed := webCollectionEvidence(b, f, "input_source", "seed")
			input := value{deps: []analysis.Dependency{{Source: seed}}}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				v := f.awaited(n, input)
				if len(v.deps) != 1 || (len(v.gaps) == 0) != c.want {
					b.Fatalf("dependencies %d, gaps %d", len(v.deps), len(v.gaps))
				}
			}
		})
		b.Run("eval_"+c.name, func(b *testing.B) {
			f, n := webAwaitCall(b, c.call)
			outer := n.Parent()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				f.work = 0
				v := f.eval(outer)
				if f.work != 2 || len(v.deps) != c.deps || (len(v.gaps) == 0) != c.want {
					b.Fatalf("work %d, dependencies %d, gaps %d", f.work, len(v.deps), len(v.gaps))
				}
			}
		})
	}
}
