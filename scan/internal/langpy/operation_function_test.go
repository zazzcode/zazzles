package langpy

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestOperationFunctionPython names the callable around the first sink() of
// each source by Python's syntax: the label and the exact bytes of the
// callable, or no function.
func TestOperationFunctionPython(t *testing.T) {
	parser, err := parse.OpenParser(python.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	cases := []struct {
		name, src, label, fn string
	}{
		{"function", "def top():\n    sink()\n", "top", "def top():\n    sink()"},
		{"async function", "async def top():\n    await sink()\n", "top", "async def top():\n    await sink()"},
		{"decorated function", "@app.get('/a')\ndef top():\n    sink()\n", "top", "def top():\n    sink()"},
		{"function under if", "if x:\n    def f():\n        sink()\n", "f", "def f():\n        sink()"},
		{"method", "class Svc:\n    def m(self):\n        sink()\n", "Svc.m", "def m(self):\n        sink()"},
		{"same method name on two classes", "class A:\n    def m(self):\n        pass\nclass B:\n    def m(self):\n        sink()\n", "B.m", "def m(self):\n        sink()"},
		{"nearest class", "class Outer:\n    class Inner:\n        def im(self):\n            sink()\n", "Inner.im", "def im(self):\n            sink()"},
		{"nested function", "def outer():\n    def inner():\n        sink()\n", "inner", "def inner():\n        sink()"},
		{"function in a method", "class C:\n    def m(self):\n        def inner():\n            sink()\n", "inner", "def inner():\n            sink()"},
		{"default value", "def f(x=sink()):\n    pass\n", "f", "def f(x=sink()):\n    pass"},
		{"comprehension", "def f(y):\n    return [sink() for i in y]\n", "f", "def f(y):\n    return [sink() for i in y]"},
		{"declared name of 120 characters", "def " + strings.Repeat("a", 120) + "():\n    sink()\n", strings.Repeat("a", 120), "def " + strings.Repeat("a", 120) + "():\n    sink()"},
		{"decorator argument in a function", "def run():\n    @deco(sink())\n    def f():\n        pass\n", "run", "def run():\n    @deco(sink())\n    def f():\n        pass"},
		{"assigned lambda", "handler = lambda e: sink()\n", "handler", "lambda e: sink()"},
		{"annotated lambda", "h: T = lambda: sink()\n", "h", "lambda: sink()"},
		{"parenthesized lambda", "w = (lambda: sink())\n", "w", "lambda: sink()"},
		{"lambda in a class body", "class C:\n    attr = lambda self: sink()\n", "C.attr", "lambda self: sink()"},
		{"lambda in a function", "def f():\n    g = lambda: sink()\n", "g", "lambda: sink()"},
		{"attribute target", "obj.cb = lambda: sink()\n", "obj.cb", "lambda: sink()"},
		{"attribute target on two lines", "obj \\\n    .cb = lambda: sink()\n", "obj.cb", "lambda: sink()"},
		{"annotated attribute target", "self.a.b: T = lambda: sink()\n", "self.a.b", "lambda: sink()"},
		{"attribute target in a class body", "class C:\n    obj.cb = lambda: sink()\n", "obj.cb", "lambda: sink()"},
		{"parenthesized target", "(obj.cb) = lambda: sink()\n", "", ""},
		{"lambda argument", "f(lambda: sink())\n", "", ""},
		{"lambda keyword argument", "f(key=lambda: sink())\n", "", ""},
		{"lambda in a named function's call", "def notify(items):\n    list(map(lambda i: sink(), items))\n", "", ""},
		{"lambda in a tuple", "t = (lambda: sink(), 1)\n", "", ""},
		{"walrus", "(g := lambda: sink())\n", "", ""},
		{"subscript target", "obj[k] = lambda: sink()\n", "", ""},
		{"lambda default of a lambda", "f = lambda x=lambda: sink(): x\n", "", ""},
		{"returned lambda", "def make():\n    return lambda: sink()\n", "", ""},
		{"module code", "sink()\n", "", ""},
		{"class body", "class C:\n    x = sink()\n", "", ""},
		{"decorator argument", "@deco(sink())\ndef f():\n    pass\n", "", ""},
		{"declared name of 121 characters", "def " + strings.Repeat("a", 121) + "():\n    sink()\n", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := []byte(c.src)
			tree := parser.Parse(src, nil)
			defer tree.Close()
			start := strings.Index(c.src, "sink()")
			fn, label, ok, _ := parse.EnclosingCallable(tree.RootNode(), uint(start), uint(start+len("sink()")), func(n *sitter.Node) (parse.Callable, bool) {
				return pyCallable(n, src)
			}, nil)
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
