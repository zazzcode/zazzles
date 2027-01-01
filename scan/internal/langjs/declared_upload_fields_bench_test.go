package langjs

import "testing"

func BenchmarkJSUploadFields(b *testing.B) {
	for _, c := range []struct {
		name, body string
		count      int
	}{
		{"name", "done(null, part.originalname);", 1},
		{"both", "const title = part.originalname; done(null, title + part.mimetype);", 2},
		{"other", "done(null, other.originalname);", 0},
	} {
		b.Run("callback_"+c.name, func(b *testing.B) {
			f, binding := uploadFieldExample(b, "", "(req, part, done) => { "+c.body+" }")
			m := f.module
			fn := property(binding.options, "filename", m.src)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if cb := uploadCallbackOf(m, fn); cb == nil || len(cb.derived) != 2 {
					b.Fatal("missing callback fields")
				}
			}
		})
		b.Run("disk_"+c.name, func(b *testing.B) {
			f, binding := uploadFieldExample(b, "", "(req, part, done) => { "+c.body+" }")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if got := f.set.multerDisk(f.module, binding, nil); len(got.deps) != c.count {
					b.Fatalf("dependencies = %d, want %d", len(got.deps), c.count)
				}
			}
		})
	}
	for _, c := range []struct{ key, want string }{
		{"originalname", "http.upload_filename"},
		{"mimetype", "http.upload"},
	} {
		b.Run("origin_"+c.key, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if got := nodeURLUploadOrigin("file", c.key); got != c.want {
					b.Fatalf("origin = %q", got)
				}
			}
		})
	}
}
