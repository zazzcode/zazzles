package langphp

import (
	"os"
	"path/filepath"
	"testing"
)

// Parse once and warm the method index before measuring either path.
func BenchmarkInvocationMethod(b *testing.B) {
	for _, name := range []string{"__invoke", "handle", "process", "other"} {
		b.Run(name, func(b *testing.B) {
			root := b.TempDir()
			source := "<?php class Sample { function " + name + "() {} } new Sample();"
			if err := os.WriteFile(filepath.Join(root, "main.php"), []byte(source), 0600); err != nil {
				b.Fatal(err)
			}
			s, err := newPHPSet(root)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(s.close)
			d := s.classIndex().byName["sample"][0]
			tree := d.module.tree.RootNode()
			expr := tree.NamedChild(tree.NamedChildCount() - 1).NamedChild(0)
			check := func(b *testing.B, h *phpFunction) {
				b.Helper()
				if name == "other" {
					if h != nil {
						b.Fatal(h.name())
					}
					return
				}
				if h == nil || h.name() != "Sample::"+name {
					b.Fatal(h)
				}
			}
			check(b, s.invoked(d))
			check(b, s.functionOf(d.module, expr, 0))
			b.Run("direct", func(b *testing.B) {
				b.ReportAllocs()
				var got *phpFunction
				for b.Loop() {
					got = s.invoked(d)
				}
				check(b, got)
			})
			b.Run("object", func(b *testing.B) {
				b.ReportAllocs()
				var got *phpFunction
				for b.Loop() {
					got = s.functionOf(d.module, expr, 0)
				}
				check(b, got)
			})
		})
	}
}
