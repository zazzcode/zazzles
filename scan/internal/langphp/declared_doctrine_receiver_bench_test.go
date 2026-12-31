package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// BenchmarkDoctrineReceiverHandle checks both a folded key and input
// whose original case requires folding.
func BenchmarkDoctrineReceiverHandle(b *testing.B) {
	for _, ex := range []struct {
		name, class, handle string
	}{
		{"empty", "", ""},
		{"plain", "Order", ""},
		{"lower", strings.ToLower(receiverManager), "doctrine_manager"},
		{"mixed", receiverManager, "doctrine_manager"},
		{"opaque", receiverObject, "doctrine_manager"},
	} {
		b.Run(ex.name, func(b *testing.B) {
			key := strings.Clone(ex.class)
			var got string
			b.ReportAllocs()
			for b.Loop() {
				got = receiverHandle(key)
			}
			if got != ex.handle {
				b.Fatal("wrong handle")
			}
		})
	}
}

// Parse outside the timed loops and use one class index throughout.
func receiverBenchInputs(b *testing.B) (*phpFlow, map[string]*sitter.Node, *phpClassDecl) {
	b.Helper()
	parser, err := parse.OpenParser(php.LanguagePHP())
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(parser.Close)
	src := []byte(`<?php
 class Records extends \Doctrine\ORM\EntityRepository {
  public ?\Doctrine\DBAL\Connection $db;
  public function getEntityManager(){}
  public function read(){
   $this->_em; $this->db; $this->other;
   $this->getEntityManager(); $this->getConnection(); $this->persist(); $this->count();
  }
 }`)
	tree := parser.Parse(src, nil)
	b.Cleanup(tree.Close)
	module := &phpModule{file: "read.php", src: src, tree: tree}
	set := &phpSet{files: []string{module.file}, modules: map[string]*phpModule{module.file: module}}
	f := newPHPWitnessFlow(set, module)
	f.symfony = &symfonyProject{}
	set.doctrine = newDoctrineStorage()
	nodes := map[string]*sitter.Node{}
	phpWalk(tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "member_access_expression" || n.Kind() == "member_call_expression" {
			nodes[phpText(module, phpField(n, "name"))] = n
		}
	})
	decls := set.classIndex().byName["records"]
	if len(decls) != 1 || len(nodes) != 7 {
		b.Fatal("unexpected benchmark class")
	}
	return f, nodes, decls[0]
}

// BenchmarkDoctrineReceiverCall includes storage and then SQL on the
// original reader, and the same combined path on the submitted reader.
func BenchmarkDoctrineReceiverCall(b *testing.B) {
	for _, ex := range []struct {
		label, binding, class, method, target string
		ok                                    bool
	}{
		{"disabled", "symfony_opaque", receiverManager, "persist", "", false},
		{"empty", "other", "", "doWork", "", false},
		{"unrelated", "other", "Order", "doWork", "", false},
		{"storage", "other", receiverConcrete, "persist", "", true},
		{"mixed", "other", receiverManager, "Persist", "", false},
		{"manager", "doctrine_manager", "Other", "getConnection", receiverConnection, true},
		{"opaque", "symfony_opaque", receiverObject, "getConnection", receiverConnection, true},
		{"repository", "doctrine_repository", "Order", "getEntityManager", receiverManager, true},
		{"override", "symfony_opaque", "Records", "getEntityManager", "", false},
		{"count", "doctrine_repository", "Missing", "count", "", true},
		{"declared", "symfony_opaque", "Records", "count", "", true},
	} {
		b.Run(ex.label, func(b *testing.B) {
			f, nodes, decl := receiverBenchInputs(b)
			if ex.label == "disabled" {
				f.symfony = nil
			}
			v := phpValue{binding: ex.binding, class: ex.class}
			if ex.label == "declared" {
				v.classDecl = decl
				f.set.doctrine.repos[decl] = "Missing"
			}
			if ex.label == "override" {
				v.classDecl = decl
			}
			n := nodes[ex.method]
			name := strings.Clone(ex.method)
			var got phpValue
			var handled bool
			b.ReportAllocs()
			for b.Loop() {
				got, handled = receiverCall(f, n, v, name, nil, nil)
			}
			if handled != ex.ok || got.class != ex.target || len(f.gaps) != 0 {
				b.Fatal("unexpected dispatch")
			}
		})
	}
}

// BenchmarkDoctrineReceiverCaller exercises the earlier method checks too.
func BenchmarkDoctrineReceiverCaller(b *testing.B) {
	for _, ex := range []struct{ name, class, method, want string }{
		{"persist", receiverConcrete, "persist", ""},
		{"connection", receiverObject, "getConnection", receiverConnection},
	} {
		b.Run(ex.name, func(b *testing.B) {
			f, nodes, _ := receiverBenchInputs(b)
			f.env["this"] = phpValue{binding: "symfony_opaque", class: ex.class}
			n := nodes[ex.method]
			var got phpValue
			b.ReportAllocs()
			for b.Loop() {
				got = f.methodCall(n, nil, nil)
			}
			if got.class != ex.want || got.unknown || len(f.gaps) != 0 {
				b.Fatal("wrong receiver")
			}
		})
	}
}

// BenchmarkDoctrineReceiverProperty includes the property reader up to
// and through the repository or typed connection decision.
func BenchmarkDoctrineReceiverProperty(b *testing.B) {
	for _, ex := range []struct{ name, want string }{{"_em", receiverManager}, {"db", receiverConnection}, {"other", ""}} {
		b.Run(ex.name, func(b *testing.B) {
			f, nodes, decl := receiverBenchInputs(b)
			f.env["this"] = phpValue{classDecl: decl}
			n := nodes[ex.name]
			var got phpValue
			var handled bool
			b.ReportAllocs()
			for b.Loop() {
				got, handled = f.propertyRead(n)
			}
			if !handled || got.class != ex.want || got.unknown != (ex.want == "") {
				b.Fatal("wrong property")
			}
		})
	}
}
