package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// BenchmarkDoctrineBuilderRange measures the range decision alone.
// The original root checks are included only in the complete call.
func BenchmarkDoctrineBuilderRange(b *testing.B) {
	for _, tc := range []struct {
		name       string
		first, end int
		hit        bool
	}{
		{"where", 0, 5, true}, {"from", 0, 5, true}, {"add", 1, 2, true},
		{"innerjoin", 3, 4, true}, {"other", 0, 0, false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			key := strings.Clone(tc.name)
			var first, end int
			var hit bool
			b.ReportAllocs()
			for b.Loop() {
				first, end, _, hit = doctrineBuilderText(key, 5)
			}
			if first != tc.first || end != tc.end || hit != tc.hit {
				b.Fatal(first, end, hit)
			}
		})
	}
}

// BenchmarkDoctrineBuilderCall includes the real receiver dispatch,
// root filtering and argument handling. No syntax tree is timed.
func BenchmarkDoctrineBuilderCall(b *testing.B) {
	for _, tc := range []struct {
		name      string
		n         int
		hit, text bool
	}{
		{"where", 5, true, true}, {"from", 5, true, false}, {"add", 5, true, true},
		{"innerJoin", 5, true, true}, {"join", 1, true, false}, {"other", 5, false, false},
		{"setMaxResults", 5, true, false}, {"getQuery", 0, true, false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f := phpFlow{symfony: &symfonyProject{}, module: &phpModule{}, set: &phpSet{}}
			v := phpValue{binding: "doctrine_builder", objectID: 3}
			args := make([]phpValue, tc.n)
			nodes := make([]*sitter.Node, tc.n)
			key := strings.Clone(tc.name)
			var got phpValue
			var ok bool
			b.ReportAllocs()
			for b.Loop() {
				got, ok = f.doctrineSQLCall(nil, v, key, nodes, args)
			}
			if ok != tc.hit || (got.sqlText != nil) != tc.text {
				b.Fatal(tc.name, ok, got.sqlText != nil)
			}
		})
	}
}
