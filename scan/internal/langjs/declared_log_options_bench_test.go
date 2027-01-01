package langjs

import "testing"

func BenchmarkJSLogOptions(b *testing.B) {
	for _, tc := range []struct {
		label, text string
		want        bool
	}{
		{"options", "{level:x, silent:y, transport:z}", true},
		{"literal", "{name:'logging'}", true},
		{"first", "{name:x, format:y}", false},
		{"last", "{format:y, name:x}", false},
		{"member", "out.transport(x)", true},
		{"destination", "out.destination(x)", true},
	} {
		b.Run(tc.label, func(b *testing.B) {
			m, n := logOptionArgument(b, "options.js", tc.text)
			if m.harmlessLoggerOptions(n) != tc.want {
				b.Fatalf("unexpected result for %s", tc.text)
			}
			b.ReportAllocs()
			for b.Loop() {
				m.harmlessLoggerOptions(n)
			}
		})
	}
}
