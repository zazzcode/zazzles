package langphp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// BenchmarkPHPTransferNames parses once and warms lazy bindings to isolate the helper cost.
func BenchmarkPHPTransferNames(b *testing.B) {
	for _, tc := range []struct {
		name, before, expression string
		hit                      bool
	}{
		{"first", "", "base64_decode($v)", true},
		{"last", "", "trim($v)", true},
		{"rooted", "", "\\GZDecode($v)", true},
		{"local", "namespace N; function trim() {}", "trim($v)", false},
		{"miss", "", "trimmed($v)", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			root := b.TempDir()
			src := "<?php " + tc.before + "\n" + tc.expression + ";"
			if err := os.WriteFile(filepath.Join(root, "main.php"), []byte(src), 0o600); err != nil {
				b.Fatal(err)
			}
			s, err := newPHPSet(root)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(s.close)
			m := s.modules["main.php"]
			n := transferExpression(b, m, tc.expression)
			gap := analysis.Gap{At: m.evidence("call", n).Span}
			flow := &phpFlow{set: s}
			if _, hit := flow.phpDeserializationTransfer(gap); hit != tc.hit {
				b.Fatalf("hit = %t, want %t", hit, tc.hit)
			}
			b.ReportAllocs()
			for b.Loop() {
				flow.phpDeserializationTransfer(gap)
			}
		})
	}
}
