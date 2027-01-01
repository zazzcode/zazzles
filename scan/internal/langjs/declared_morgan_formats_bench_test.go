package langjs

import "testing"

func BenchmarkMorganFormats(b *testing.B) {
	for _, tc := range []struct {
		name, registrations string
		want                bool
	}{
		{"hit", "app.use(access('combined'))", true},
		{"custom", "app.use(access(':method :url'))", true},
		{"miss", "app.use(access('plain'))", false},
		{"dynamic", "app.use(access(fmt))", false},
		{"later", "app.use(access('plain')); app.use(access('short'))", true},
		{"prefix", "app.use('/other', access('dev'))", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, route := logExample(b, morganApp+tc.registrations+";\n"+morganRoute, morganRoute)
			call, _, _, _ := f.set.requestLogger(f.module, route, "app", "/docs")
			if (call != nil) != tc.want {
				b.Fatalf("unexpected selection for %s", tc.registrations)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.set.requestLogger(f.module, route, "app", "/docs")
			}
		})
	}
}
