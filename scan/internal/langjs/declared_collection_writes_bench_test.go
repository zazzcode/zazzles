package langjs

import "testing"

func BenchmarkJSCollectionWrite(b *testing.B) {
	for _, tc := range []struct {
		name, body string
		mutated    bool
	}{
		{"first", "items.push(1); items.keep(); items.pop()", true},
		{"late", "items.keep(); other.push(); items.pop()", true},
		{"miss", "items.keep(); items.sort(); items.includes('a')", false},
		{"other", "other.push(); other.pop()", false},
		{"assign", "Object.assign(items, other)", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			m := independentModule(b, "items.js", "const items=['a']; "+tc.body).module
			if jsCollectionMutated(m, "items") != tc.mutated {
				b.Fatal(tc.body)
			}
			b.ReportAllocs()
			for b.Loop() {
				jsCollectionMutated(m, "items")
			}
		})
	}
	for _, tc := range []struct {
		name, body string
		constant   bool
	}{
		{"constant", "items.includes('a')", true},
		{"changed", "items.includes('a'); items.clear()", false},
		{"shadow", "function f() {const items = other; return items}", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			m := independentModule(b, "items.ts", "const items=['a']; "+tc.body).module
			if constantCollection(m, "items") != tc.constant {
				b.Fatal(tc.body)
			}
			b.ReportAllocs()
			for b.Loop() {
				constantCollection(m, "items")
			}
		})
	}
}
