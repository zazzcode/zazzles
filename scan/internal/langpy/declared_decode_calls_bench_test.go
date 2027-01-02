package langpy

import "testing"

func BenchmarkPythonDecode(b *testing.B) {
	for _, tc := range []struct {
		name, key string
		hit       bool
	}{
		{"map_hit", "urllib.parse.unquote_to_bytes", true},
		{"map_miss", "urllib.parse.quote", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			if pyDecodeCalls[tc.key] != tc.hit {
				b.Fatal(tc.key)
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = pyDecodeCalls[tc.key]
			}
		})
	}
	for _, tc := range []struct {
		name, expr       string
		decode, transfer bool
	}{
		{"query", "u.parse_qs(part)", true, true},
		{"alias", "read(part)", true, true},
		{"neighbor", "u.quote(part)", false, false},
		{"stream", "io.BytesIO(part)", false, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, call := decoderCall(b, "import urllib.parse as u, io\nfrom urllib.parse import unquote as read", tc.expr)
			f.env["part"] = pythonValue{deps: []pythonDep{{protection: "raw"}}}
			fn := call.ChildByFieldName("function")
			b.Run("decode", func(b *testing.B) {
				if _, ok := f.decodeCall(call); ok != tc.decode {
					b.Fatal(tc.expr)
				}
				b.ReportAllocs()
				for b.Loop() {
					f.decodeCall(call)
				}
			})
			b.Run("transfer", func(b *testing.B) {
				if f.isDeserializationTransfer(f.module, fn) != tc.transfer {
					b.Fatal(tc.expr)
				}
				b.ReportAllocs()
				for b.Loop() {
					f.isDeserializationTransfer(f.module, fn)
				}
			})
		})
	}
}
