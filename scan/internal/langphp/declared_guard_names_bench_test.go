package langphp

import "testing"

// BenchmarkPHPGuardNames warms the binding index before measuring the reader.
func BenchmarkPHPGuardNames(b *testing.B) {
	for _, tc := range []struct {
		name, before, expression, want string
	}{
		{"first", "", "hash_hmac($v)", "integrity_check"},
		{"last", "", "crc32($v)", "unkeyed_hash"},
		{"rooted", "", "\\Md5($v)", "unkeyed_hash"},
		{"local", "namespace N; function md5() {}", "md5($v)", "format_check"},
		{"miss", "", "hash_equal($v)", "format_check"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, e := guardExpression(b, tc.before, tc.expression, "")
			if got := f.phpDeserializationGuard(e); got != tc.want {
				b.Fatalf("got %q, want %q", got, tc.want)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.phpDeserializationGuard(e)
			}
		})
	}
}
