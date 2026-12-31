package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// BenchmarkDoctrineFinderName isolates the folded key before storage.
func BenchmarkDoctrineFinderName(b *testing.B) {
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"find", true}, {"findby", true}, {"findbyx", true}, {"findonebyaddressandcode", true}, {"findallx", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			name := strings.Clone(tc.name)
			var ok bool
			b.ReportAllocs()
			for b.Loop() {
				ok = finderAccepted(name)
			}
			if ok != tc.want {
				b.Fatal("wrong finder result")
			}
		})
	}
}

// BenchmarkDoctrineFinderCall includes dispatch and result handling.
// Manager misses include an ineligible finder and a call without argument nodes.
func BenchmarkDoctrineFinderCall(b *testing.B) {
	for _, tc := range []struct {
		name, binding, class, method string
		handled, unknown             bool
	}{
		{"disabled", "doctrine_repository", "Page", "find", false, false},
		{"wrong", "doctrine_manager", doctrineManager, "findby", false, false},
		{"manager", "doctrine_manager", doctrineManager, "getrepository", false, false},
		{"identifier", "doctrine_manager", doctrineManager, "find", true, true},
		{"count", "doctrine_repository", "Page", "count", true, false},
		{"plain", "doctrine_repository", "Page", "findby", true, true},
		{"magic", "doctrine_repository", "Page", "findOneByAddressAndCode", true, true},
		{"miss", "doctrine_repository", "Page", "findallx", false, false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			p, err := parse.OpenParser(php.LanguagePHP())
			if err != nil {
				b.Fatal(err)
			}
			defer p.Close()
			src := []byte("<?php $v->" + tc.method + "();")
			tree := p.Parse(src, nil)
			defer tree.Close()
			var call *sitter.Node
			phpWalk(tree.RootNode(), func(n *sitter.Node) {
				if n.Kind() == "member_call_expression" {
					call = n
				}
			})
			if call == nil {
				b.Fatal("missing member call")
			}
			f := phpFlow{module: &phpModule{src: src, tree: tree}, symfony: &symfonyProject{}, set: &phpSet{}}
			if tc.name == "disabled" {
				f.symfony = nil
			}
			v := phpValue{binding: tc.binding, class: tc.class}
			name := strings.Clone(tc.method)
			var got phpValue
			var ok bool
			b.ReportAllocs()
			for b.Loop() {
				got, ok = f.doctrineSQLCall(call, v, name, nil, nil)
			}
			if ok != tc.handled || got.unknown != tc.unknown || len(f.gaps) != 0 {
				b.Fatal("wrong dispatch")
			}
		})
	}
}
