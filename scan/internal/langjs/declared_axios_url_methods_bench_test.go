package langjs

import "testing"

func BenchmarkJSAxiosURLMethod(b *testing.B) {
	for _, tc := range []struct{ name, source, want string }{
		{"alias", "import a from 'axios'; a.get('x')", "axios.get"},
		{"default", "import * as a from 'axios'; a.default.post('x', {})", "axios.post"},
		{"last", "import a from 'axios'; a.patch('x', {})", "axios.patch"},
		{"unknown", "import a from 'axios'; a.request('x')", ""},
		{"wrongCase", "import a from 'axios'; a.GET('x')", ""},
		{"bare", "import a from 'axios'; a('x')", "axios"},
		{"shadow", "import a from 'axios'; function f(a){ a.get('x') }", ""},
		{"unavailable", "import a from 'axios'; a.get()", ""},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, call := parsedReceiverCall(b, "calls.ts", tc.source)
			fn, args := calleeOf(call), call.ChildByFieldName("arguments")
			if op, _, _, _, ok := f.outboundOperation(call, fn, args); op != tc.want || ok != (tc.want != "") {
				b.Fatalf("operation = %q, %t, want %q", op, ok, tc.want)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.outboundOperation(call, fn, args)
			}
		})
	}
}
