package langjs

import "testing"

func BenchmarkJSWebCollection(b *testing.B) {
	for _, c := range []struct {
		name, call string
		handled    bool
		deps       int
	}{
		{"get", "req.headers.get('MiX')", true, 1},
		{"all", "req.cookies.getAll('MiX')", true, 1},
		{"dynamic", "req.nextUrl.searchParams.get(key)", true, 1},
		{"has", "req.headers.has('MiX')", true, 0},
		{"iterable", "req.headers.getSetCookie()", true, 1},
		{"miss", "req.headers.other('MiX')", false, 0},
		{"body", "req.text()", true, 1},
	} {
		b.Run("reader_"+c.name, func(b *testing.B) {
			f, n := webCollectionCall(b, c.call, c.call)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				v, ok := f.webValue(n)
				if ok != c.handled || len(v.deps) != c.deps {
					b.Fatalf("handled %t, dependencies %d", ok, len(v.deps))
				}
			}
		})
		if !c.handled {
			continue
		}
		b.Run("eval_"+c.name, func(b *testing.B) {
			f, n := webCollectionCall(b, c.call, c.call)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				f.work = 0
				if v := f.eval(n); len(v.deps) != c.deps || f.work != 1 {
					b.Fatalf("work %d, dependencies %d", f.work, len(v.deps))
				}
			}
		})
	}
}
