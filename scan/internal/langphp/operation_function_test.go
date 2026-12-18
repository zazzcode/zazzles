package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestOperationFunctionPHP names the callable around the first sink() of
// each source by PHP's syntax: the label and the exact bytes of the callable,
// or no function. A property hook is a callable without a name, and an
// attribute is not the code of the method or parameter it is attached to.
func TestOperationFunctionPHP(t *testing.T) {
	parser, err := parse.OpenParser(php.LanguagePHP())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	cases := []struct {
		name, src, label, fn string
	}{
		{"function", "<?php\nfunction top() { sink(); }\n", "top", "function top() { sink(); }"},
		{"nested function", "<?php\nfunction a() { function b() { sink(); } }\n", "b", "function b() { sink(); }"},
		{"method", "<?php\nclass Svc { public function m() { sink(); } }\n", "Svc::m", "public function m() { sink(); }"},
		{"same method name on two classes", "<?php\nclass A { function m() {} }\nclass B { function m() { sink(); } }\n", "B::m", "function m() { sink(); }"},
		{"method with an attribute", "<?php\nclass Svc {\n    #[Route('/a')]\n    public static function m() { sink(); }\n}\n", "Svc::m", "#[Route('/a')]\n    public static function m() { sink(); }"},
		{"namespaced class", "<?php\nnamespace App\\Service;\nclass UserPref { function get() { sink(); } }\n", "UserPref::get", "function get() { sink(); }"},
		{"trait method", "<?php\ntrait T { function m() { sink(); } }\n", "T::m", "function m() { sink(); }"},
		{"enum method", "<?php\nenum E { case A; public function m() { sink(); } }\n", "E::m", "public function m() { sink(); }"},
		{"anonymous class method", "<?php\n$o = new class { public function m() { sink(); } };\n", "m", "public function m() { sink(); }"},
		{"assigned closure", "<?php\n$h = function () { sink(); };\n", "$h", "function () { sink(); }"},
		{"assigned arrow function", "<?php\n$k = fn() => sink();\n", "$k", "fn() => sink()"},
		{"assigned static closure", "<?php\n$s = static function () { sink(); };\n", "$s", "static function () { sink(); }"},
		{"member target", "<?php\nclass C { function __construct() { $this->cb = function () { sink(); }; } }\n", "$this->cb", "function () { sink(); }"},
		{"member target on three lines with a comment", "<?php\nclass C { function __construct() {\n    $this\n        ->handlers /* c */\n        ->load = function () { sink(); };\n} }\n", "$this->handlers->load", "function () { sink(); }"},
		{"static member target", "<?php\nclass C { function boot() { self::$cb = function () { sink(); }; } }\n", "self::$cb", "function () { sink(); }"},
		{"qualified static member target", "<?php\n\\App\\Foo::$h = fn() => sink();\n", "\\App\\Foo::$h", "fn() => sink()"},
		{"declared name of 120 characters", "<?php\nfunction " + strings.Repeat("a", 120) + "() { sink(); }\n", strings.Repeat("a", 120), "function " + strings.Repeat("a", 120) + "() { sink(); }"},
		{"attribute argument in a function", "<?php\nfunction f() { class K { #[Route(sink())] function m() {} } }\n", "f", "function f() { class K { #[Route(sink())] function m() {} } }"},
		{"parameter attribute in a function", "<?php\nfunction f() { class K { function m(#[A(sink())] $p) {} } }\n", "f", "function f() { class K { function m(#[A(sink())] $p) {} } }"},
		{"parameter default", "<?php\nfunction f($p = sink()) {}\n", "f", "function f($p = sink()) {}"},
		{"declared name of 121 characters", "<?php\nfunction " + strings.Repeat("a", 121) + "() { sink(); }\n", "", ""},
		{"attribute argument", "<?php\nclass K { #[Route(sink())] function m() {} }\n", "", ""},
		{"parameter attribute", "<?php\nclass K { function m(#[A(sink())] $p) {} }\n", "", ""},
		{"property hook in a class", "<?php\nclass K { public string $x { get { sink(); return 'a'; } } }\n", "", ""},
		{"property hook in an anonymous class in a method", "<?php\nclass K { function run() { return new class { public string $x { get { sink(); return 'a'; } } }; } }\n", "", ""},
		{"property hook in a class inside a function", "<?php\nfunction f() { class C { public string $x { get => sink(); } } }\n", "", ""},
		{"set hook in a class inside a function", "<?php\nfunction f() { class C { public string $x { set(string $v) { sink(); } } } }\n", "", ""},
		{"dynamic member target", "<?php\n$o->$p = function () { sink(); };\n", "", ""},
		{"variable variable target", "<?php\n$$v = function () { sink(); };\n", "", ""},
		{"compound assignment", "<?php\n$a ??= function () { sink(); };\n", "", ""},
		{"closure argument", "<?php\narray_map(function ($x) { sink(); }, $a);\n", "", ""},
		{"closure in a named function's call", "<?php\nfunction run($a) { return array_map(fn($x) => sink(), $a); }\n", "", ""},
		{"array element", "<?php\n$a = [function () { sink(); }];\n", "", ""},
		{"subscript target", "<?php\n$a['k'] = function () { sink(); };\n", "", ""},
		{"bare static arrow function", "<?php\nstatic fn() => sink();\n", "", ""},
		{"returned closure", "<?php\nfunction make() { return function () { sink(); }; }\n", "", ""},
		{"file-level code", "<?php\nsink();\n", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := []byte(c.src)
			tree := parser.Parse(src, nil)
			defer tree.Close()
			start := strings.Index(c.src, "sink()")
			fn, label, ok, _ := parse.EnclosingCallable(tree.RootNode(), uint(start), uint(start+len("sink()")), func(n *sitter.Node) (parse.Callable, bool) {
				return phpCallable(n, src)
			}, phpAttribute)
			got := ""
			if ok {
				got = c.src[fn.StartByte():fn.EndByte()]
			}
			if label != c.label || got != c.fn {
				t.Fatalf("label %q bytes %q, want %q %q", label, got, c.label, c.fn)
			}
		})
	}
}
