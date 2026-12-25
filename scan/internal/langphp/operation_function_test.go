package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func enclosingPHPCallable(root *sitter.Node, src []byte, start, end uint) (*sitter.Node, string, bool) {
	fn, label, ok, _ := parse.EnclosingCallable(root, start, end, func(n *sitter.Node) (parse.Callable, bool) {
		return phpCallable(n, src)
	}, phpAttribute)
	return fn, label, ok
}

// TestOperationFunctionPHP names the callable around the first sink() of
// each source by PHP's syntax: the label and the exact bytes of the callable,
// or no function. A callable without a name has its bytes and no label; the
// walk never goes on to the one around it. A property hook is a callable without a name, and an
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
		{"property hook in a class", "<?php\nclass K { public string $x { get { sink(); return 'a'; } } }\n", "", "get { sink(); return 'a'; }"},
		{"property hook in an anonymous class in a method", "<?php\nclass K { function run() { return new class { public string $x { get { sink(); return 'a'; } } }; } }\n", "", "get { sink(); return 'a'; }"},
		{"property hook in a class inside a function", "<?php\nfunction f() { class C { public string $x { get => sink(); } } }\n", "", "get => sink();"},
		{"set hook in a class inside a function", "<?php\nfunction f() { class C { public string $x { set(string $v) { sink(); } } } }\n", "", "set(string $v) { sink(); }"},
		{"dynamic member target", "<?php\n$o->$p = function () { sink(); };\n", "", "function () { sink(); }"},
		{"variable variable target", "<?php\n$$v = function () { sink(); };\n", "", "function () { sink(); }"},
		{"compound assignment", "<?php\n$a ??= function () { sink(); };\n", "", "function () { sink(); }"},
		{"closure argument", "<?php\narray_map(function ($x) { sink(); }, $a);\n", "", "function ($x) { sink(); }"},
		{"closure in a named function's call", "<?php\nfunction run($a) { return array_map(fn($x) => sink(), $a); }\n", "", "fn($x) => sink()"},
		{"array element", "<?php\n$a = [function () { sink(); }];\n", "", "function () { sink(); }"},
		{"subscript target", "<?php\n$a['k'] = function () { sink(); };\n", "", "function () { sink(); }"},
		{"bare static arrow function", "<?php\nstatic fn() => sink();\n", "", "static fn() => sink()"},
		{"returned closure", "<?php\nfunction make() { return function () { sink(); }; }\n", "function returned by make", "function () { sink(); }"},
		// LIMIT: a file that returns a closure has no function with a name
		// around it, so neither that closure nor one it returns gets a label.
		{"returned by the file", "<?php\nreturn function ($app) { sink(); };\n", "", "function ($app) { sink(); }"},
		{"returned by a closure that the file returns", "<?php\nreturn function ($app) { return function () { sink(); }; };\n", "", "function () { sink(); }"},
		{"file-level code", "<?php\nsink();\n", "", ""},
		{"syntax error in a closure argument", "<?php\nfunction ok($app) { $app->add(function () { sink(); $a = ; }); }\n", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := []byte(c.src)
			tree := parser.Parse(src, nil)
			defer tree.Close()
			start := strings.Index(c.src, "sink()")
			fn, label, ok := enclosingPHPCallable(tree.RootNode(), src, uint(start), uint(start+len("sink()")))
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

// TestReturnedFunctionReference names a closure or arrow function that its
// factory returns (contract 06, 06.R): the operand of a return statement or
// the body of an arrow function, through parentheses, a branch of a
// conditional, the condition of a short conditional, an operand of ?? and the
// result of an arm of match, the places where the value can be the closure;
// || gives a boolean. It gets
// its own bytes and the label "function returned by" its nearest labelled
// factory, never the factory's bytes. A returned closure inside another one
// takes the nearest. An argument, an IIFE, the subject of
// match and the condition of an arm, a factory without a label and one with a
// syntax error give no label and the closure's own bytes, and so does a closure
// that the file itself returns, which has no factory. File-level code and a
// syntax error in the closure give no function.
func TestReturnedFunctionReference(t *testing.T) {
	parser, err := parse.OpenParser(php.LanguagePHP())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	cases := []struct {
		name, src, label, fn string
	}{
		{"middleware factory", "<?php\nfunction require_role($role) { return function ($request, $next) { sink(); }; }\n", "function returned by require_role", "function ($request, $next) { sink(); }"},
		{"returned arrow function", "<?php\nfunction make() { return fn($r) => sink(); }\n", "function returned by make", "fn($r) => sink()"},
		{"returned static closure", "<?php\nfunction make() { return static function () { sink(); }; }\n", "function returned by make", "static function () { sink(); }"},
		{"method factory", "<?php\nclass Auth { public function guard() { return function () { sink(); }; } }\n", "function returned by Auth::guard", "function () { sink(); }"},
		{"body of a bound arrow function", "<?php\n$make = fn() => fn($r) => sink();\n", "function returned by $make", "fn($r) => sink()"},
		{"returned in parentheses", "<?php\nfunction make() { return (function () { sink(); }); }\n", "function returned by make", "function () { sink(); }"},
		{"branch of a conditional", "<?php\nfunction make($c) { return $c ? function () { sink(); } : null; }\n", "function returned by make", "function () { sink(); }"},
		{"short conditional", "<?php\nfunction make($h) { return $h ?: function () { sink(); }; }\n", "function returned by make", "function () { sink(); }"},
		{"condition of a short conditional", "<?php\nfunction make($h) { return (function () { sink(); }) ?: $h; }\n", "function returned by make", "function () { sink(); }"},
		{"null fallback", "<?php\nfunction make($h) { return $h ?? function () { sink(); }; }\n", "function returned by make", "function () { sink(); }"},
		{"arm of a match", "<?php\nfunction make($x) { return match($x) { 1, 2 => function () { sink(); }, default => null }; }\n", "function returned by make", "function () { sink(); }"},
		{"default arm of a match", "<?php\nfunction make($x) { return match($x) { 1 => null, default => fn() => sink() }; }\n", "function returned by make", "fn() => sink()"},
		{"subject of a match", "<?php\nfunction make($x) { return match(function () { sink(); }) { default => $x }; }\n", "", "function () { sink(); }"},
		{"condition of a match arm", "<?php\nfunction make($x) { return match($x) { fn() => sink() => 1, default => 2 }; }\n", "", "fn() => sink()"},
		{"nested returns take the nearest", "<?php\nfunction make() { return function () { return fn($r) => sink(); }; }\n", "function returned by make", "fn($r) => sink()"},
		{"operation in the factory itself", "<?php\nfunction make() { sink(); return function () {}; }\n", "make", "function make() { sink(); return function () {}; }"},
		{"factory label of 99 characters", "<?php\nfunction " + strings.Repeat("a", 99) + "() { return function () { sink(); }; }\n", "function returned by " + strings.Repeat("a", 99), "function () { sink(); }"},
		{"factory label of 100 characters", "<?php\nfunction " + strings.Repeat("a", 100) + "() { return function () { sink(); }; }\n", "", "function () { sink(); }"},
		{"condition of a conditional", "<?php\nfunction make($a) { return (function () { sink(); }) ? $a : null; }\n", "", "function () { sink(); }"},
		{"or operand", "<?php\nfunction make($h) { return $h || function () { sink(); }; }\n", "", "function () { sink(); }"},
		{"argument of a returned call", "<?php\nfunction make() { return wrap(function () { sink(); }); }\n", "", "function () { sink(); }"},
		{"returned by an IIFE", "<?php\n$h = (function () { return function () { sink(); }; })();\n", "", "function () { sink(); }"},
		{"returned by an argument", "<?php\nuse_it(function () { return function () { sink(); }; });\n", "", "function () { sink(); }"},
		{"returned by a callback", "<?php\nfunction make($items) { return array_map(fn($i) => function () { sink(); }, $items); }\n", "", "function () { sink(); }"},
		{"factory with a syntax error", "<?php\nfunction make() { $a = ; return function () { sink(); }; }\n", "", "function () { sink(); }"},
		{"syntax error in the returned closure", "<?php\nfunction make() { return function () { $a = ; sink(); }; }\n", "", ""},
		// LIMIT: a file that returns a closure has no function with a name
		// around it, so neither that closure nor one it returns gets a label.
		{"returned by the file", "<?php\nreturn function ($app) { sink(); };\n", "", "function ($app) { sink(); }"},
		{"returned by a closure that the file returns", "<?php\nreturn function ($app) { return function () { sink(); }; };\n", "", "function () { sink(); }"},
		{"file-level code", "<?php\nsink();\n", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := []byte(c.src)
			tree := parser.Parse(src, nil)
			defer tree.Close()
			start := strings.Index(c.src, "sink()")
			fn, label, ok := enclosingPHPCallable(tree.RootNode(), src, uint(start), uint(start+len("sink()")))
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

// TestOperationFunctionParents is 07.16: the row of a callable without a name names the
// callable directly around it whose own code it is, that of a returned callable, also one
// with a name, names the one that returns it, and every other row names none. Each case
// lists the rows of the operation sink() outward, a returned one with "returned by".
func TestOperationFunctionParents(t *testing.T) {
	parser, err := parse.OpenParser(php.LanguagePHP())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	for _, c := range []struct{ name, src, want string }{
		{"closure in a function", "<?php function audit($r) { array_map(function ($x) { sink(); }, $r); }", "function (no name) (a.php:1) in audit"},
		{"arrow function in a method", "<?php class A { function open($r) { array_map(fn($x) => sink(), $r); } }", "function (no name) (a.php:1) in A::open"},
		{"closure of the file", "<?php $app->get('/a', function ($r) { sink(); });", "function (no name) (a.php:1)"},
		{"returned with a closure inside", "<?php function limiter($n) { return function ($r) { on(function () { sink(); }); }; }", "function (no name) (a.php:1) in function returned by limiter returned by limiter"},
		{"returned by its name", "<?php function limiter($n) { $hit = function ($r) { sink(); }; return $hit; }", "$hit returned by limiter"},
		{"bound twice", "<?php function limiter($n) { $hit = function ($r) { sink(); }; $hit = $n; return $hit; }", "$hit"},
		{"a parameter with its name", "<?php function limiter($hit) { $hit = function ($r) { sink(); }; return $hit; }", "$hit"},
		{"a member, its name returned", "<?php function limiter($o) { $o->hit = function ($r) { sink(); }; return $hit; }", "$o->hit"},
		{"a constant with its name returned", "<?php function limiter($o) { $hit = function ($r) { sink(); }; return hit; }", "$hit"},
		{"a member with its name returned", "<?php function limiter($o) { $hit = function ($r) { sink(); }; return $o->hit; }", "$hit"},
		{"taken by reference", "<?php function limiter($n) { $hit = function ($r) { sink(); }; on(function () use (&$hit) {}); return $hit; }", "$hit"},
		{"bound on a branch", "<?php function limiter($n) { if ($n) $hit = function ($r) { sink(); }; return $hit; }", "$hit"},
		{"bound in a block", "<?php function limiter($n) { { $hit = function ($r) { sink(); }; } return $hit; }", "$hit"},
		{"bound inside another value", "<?php function limiter($n) { $x = $hit = function ($r) { sink(); }; return $hit; }", "$hit"},
		{"returned by a closure inside", "<?php function limiter($n) { $hit = function ($r) { sink(); }; return function () use ($n) { return $hit; }; }", "$hit"},
		{"method of a class without a name", "<?php function a() { return new class { function b() { sink(); } }; }", "b"},
		{"function inside a function", "<?php function a() { function b() { sink(); } }", "b"},
	} {
		tree := parser.Parse([]byte(c.src), nil)
		root := tree.RootNode()
		start := strings.Index(c.src, "sink()")
		src := []byte(c.src)
		report := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{{Sink: analysis.Evidence{SHA256: "sha", Span: analysis.Span{File: "a.php", StartByte: start, EndByte: start + len("sink()")}}}}}
		if _, err := parse.AttachFunctions(report, 0, func(string) (parse.FunctionSource, bool) {
			return parse.FunctionSource{Root: root, Source: src, SHA256: "sha", Returns: phpReturnGrammar, Decorator: phpAttribute,
				Label: func(n *sitter.Node) (parse.Callable, bool) { return phpCallable(n, src) }}, true
		}); err != nil {
			t.Fatal(err)
		}
		tree.Close()
		rows := map[string]analysis.EnclosingFunction{}
		for _, f := range report.Functions {
			rows[f.ID] = f
		}
		got := ""
		for f, ok := rows[report.Uses[0].FunctionID]; ok; f, ok = rows[f.ParentID] {
			got += f.Name
			delete(rows, f.ID)
			if f.Returned {
				got += " returned by "
			} else if f.ParentID != "" {
				got += " in "
			}
		}
		if got != c.want || len(rows) != 0 {
			t.Errorf("%s: %q and %d other rows, want %q", c.name, got, len(rows), c.want)
		}
	}
}
