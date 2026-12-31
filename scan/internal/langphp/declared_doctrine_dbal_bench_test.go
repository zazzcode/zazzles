package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// BenchmarkDoctrineDBALEligibility measures the predicate used for
// the unresolved receiver, independent of the receiver guard.
func BenchmarkDoctrineDBALEligibility(b *testing.B) {
	for _, ex := range []struct {
		key string
		hit bool
	}{
		{"executequery", true}, {"fetchone", true}, {"prepare", false}, {"fetchonx", false},
	} {
		b.Run(ex.key, func(b *testing.B) {
			key := strings.Clone(ex.key)
			var ok bool
			b.ReportAllocs()
			for b.Loop() {
				ok = doctrineDBALConnectionOperation(doctrineDBALOperation(key))
			}
			if ok != ex.hit {
				b.Fatal("unexpected connection predicate")
			}
		})
	}
}

// BenchmarkDoctrineDBALCall measures receiver gates, unresolved misses
// and successful calls without parsing or recording timings from traces.
func BenchmarkDoctrineDBALCall(b *testing.B) {
	for _, tc := range []struct {
		name, key, binding, class string
		n                         int
		ok                        bool
		result                    string
	}{
		{"disabled", "fetchone", "", "", 0, false, ""},
		{"class", "fetchone", "", "Other", 0, false, ""},
		{"unknown", "fetchonx", "", "", 0, false, ""},
		{"empty", "fetchone", "doctrine_connection", "", 0, false, ""},
		{"prepare", "prepare", "doctrine_connection", "", 1, true, "doctrine_statement"},
		{"query", "executeQuery", "doctrine_statement", "", 0, true, "doctrine_result"},
		{"bind", "bindparam", "doctrine_statement", "", 1, false, ""},
		{"fetch", "fetchnumeric", "doctrine_result", "", 0, true, "db_row"},
		{"orm", "setMaxResults", "doctrine_builder", "", 0, true, "doctrine_builder"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f := phpFlow{set: &phpSet{}, module: &phpModule{}, symfony: &symfonyProject{}}
			if tc.name == "disabled" {
				f.symfony = nil
			}
			v := phpValue{binding: tc.binding, class: tc.class}
			values := make([]phpValue, tc.n)
			nodes := make([]*sitter.Node, tc.n)
			op := strings.Clone(tc.key)
			var got phpValue
			var ok bool
			b.ReportAllocs()
			for b.Loop() {
				f.set.objects = 0
				got, ok = f.doctrineSQLCall(nil, v, op, nodes, values)
			}
			if ok != tc.ok || got.binding != tc.result || len(f.gaps) != 0 {
				b.Fatal("unexpected dispatch")
			}
		})
	}
}
