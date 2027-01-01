package langjs

import "testing"

// BenchmarkJSLogMethod measures the binding check and a caller on the
// same parsed call. Keep setup and result checks outside the timed loop.
func BenchmarkJSLogMethod(b *testing.B) {
	for _, tc := range []struct {
		name, call string
		want       bool
	}{
		{"console", "console.log()", true},
		{"winston", "w.http()", true},
		{"pino", "p.fatal()", true},
		{"fallback", "p.info()", true},
		{"miss", "p.unknown()", false},
		{"unbound", "other.warn()", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, call := logExample(b, logImports+tc.call, tc.call)
			fn := call.ChildByFieldName("function")
			c := jsWitnessCompiler{set: f.set, plan: &jsWitnessPlan{module: f.module}}
			b.Run("binding", func(b *testing.B) {
				if _, ok := f.logSink(call, fn); ok != tc.want {
					b.Fatalf("logSink = %t, want %t", ok, tc.want)
				}
				b.ReportAllocs()
				for b.Loop() {
					f.logSink(call, fn)
				}
			})
			b.Run("witness", func(b *testing.B) {
				if ok := c.nativeSink(call, fn); ok != tc.want {
					b.Fatalf("nativeSink = %t, want %t", ok, tc.want)
				}
				b.ReportAllocs()
				for b.Loop() {
					c.nativeSink(call, fn)
				}
			})
		})
	}
	b.Run("noSet", func(b *testing.B) {
		f, call := logExample(b, logImports+"p.info()", "p.info()")
		fn := call.ChildByFieldName("function")
		f.set = nil
		if _, ok := f.logSink(call, fn); ok {
			b.Fatal("accepted without a module set")
		}
		b.ReportAllocs()
		for b.Loop() {
			f.logSink(call, fn)
		}
	})
}
