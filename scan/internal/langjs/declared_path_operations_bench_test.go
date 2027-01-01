package langjs

import "testing"

func BenchmarkJSPathOperation(b *testing.B) {
	for _, tc := range []struct{ name, source, want string }{
		{"alias", "import {join as use} from 'path'; use('x')", "join"},
		{"aliasMiss", "import {format as use} from 'path'; use('x')", ""},
		{"member", "import p from 'node:path'; p.resolve('x')", "resolve"},
		{"memberMiss", "import p from 'node:path'; p.format('x')", ""},
		{"posix", "import p from 'path'; p.posix.isAbsolute('x')", "isAbsolute"},
		{"shadow", "import p from 'path'; function f(p){p.join('x')}", ""},
		{"other", "import {join as use} from 'other'; use('x')", ""},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, call := parsedReceiverCall(b, "calls.ts", tc.source)
			if op, ok := nodePathModuleOp(f.module, call); op != tc.want || ok != (tc.want != "") {
				b.Fatalf("got %q, %t", op, ok)
			}
			b.ReportAllocs()
			for b.Loop() {
				nodePathModuleOp(f.module, call)
			}
		})
	}
}
