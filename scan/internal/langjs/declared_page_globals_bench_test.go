package langjs

import "testing"

func BenchmarkJSPageGlobal(b *testing.B) {
	for _, tc := range []struct {
		label, source string
		want          bool
	}{
		{"hit", "URL.join()", true},
		{"miss", "CustomView.join()", false},
		{"shadow", "function view(URL){URL.join()}", false},
		{"import", "import URL from 'other';URL.join()", false},
		{"made", "const path=new URL();path.join()", true},
		{"summary", "NaN.join()", false},
		{"builtin", "Math.pick()", true},
		{"nested", "URL.parts.join()", true},
	} {
		b.Run(tc.label, func(b *testing.B) {
			f, call := parsedReceiverCall(b, "view.js", tc.source)
			fn := calleeOf(call)
			if got := f.languageCallee(fn); got != tc.want {
				b.Fatalf("got %t, want %t", got, tc.want)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.languageCallee(fn)
			}
		})
	}
}
