package langpy

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkPythonLogMethod(b *testing.B) {
	root := b.TempDir()
	src := "from kit import logger\ndef f(body):\n    logger.warn(body)\n    logger.bind(body)\n    logger.trace(body)\n"
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(src), 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPythonSet(root)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(s.close)
	m := s.modules["app.py"]
	f := pythonWitnessTestFlow(s, m, new(int))
	calls := finalNameCalls(b, m.funcs["f"], 3)
	for _, tc := range []struct {
		label, qualified, binding, method string
		want                              bool
	}{
		{"direct", "", "logger", "info", true},
		{"warn", "logging.warn", "", "warn", true},
		{"fallback", "logging.info", "", "", true},
		{"excluded", "logging.warn", "", "", false},
		{"miss", "obj.other", "logger", "other", false},
		{"package", "", pyPackageLogger, "trace", true},
		{"packageMiss", "", pyPackageLogger, "bind", false},
		{"other", "obj.info", "", "info", false},
	} {
		b.Run(tc.label, func(b *testing.B) {
			receiver := pythonValue{binding: tc.binding}
			if got := f.logger(tc.qualified, "", receiver, tc.method); got != tc.want {
				b.Fatalf("matched %t", got)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.logger(tc.qualified, "", receiver, tc.method)
			}
		})
	}
	for i, method := range []string{"warn", "bind", "trace"} {
		call := calls[i]
		b.Run("attribute/"+method, func(b *testing.B) {
			if got := s.sensitiveLogCall(m, call); got != (method == "warn") {
				b.Fatalf("matched %t", got)
			}
			b.ReportAllocs()
			for b.Loop() {
				s.sensitiveLogCall(m, call)
			}
		})
		b.Run("chain/"+method, func(b *testing.B) {
			if got := f.packageLogger(call, 0); got != (method == "bind") {
				b.Fatalf("chained %t", got)
			}
			b.ReportAllocs()
			for b.Loop() {
				f.packageLogger(call, 0)
			}
		})
	}
}
