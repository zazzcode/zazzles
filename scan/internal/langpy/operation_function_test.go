package langpy

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func enclosingPythonCallable(root *sitter.Node, src []byte, start, end uint) (*sitter.Node, string) {
	fn, label, ok, _ := parse.EnclosingCallable(root, start, end, func(n *sitter.Node) (parse.Callable, bool) {
		return pyCallable(n, src)
	}, nil)
	if !ok {
		return nil, label
	}
	return fn, label
}

// TestOperationFunctionPython names the callable around the first sink() of
// each source by Python's syntax: the label and the exact bytes of the
// callable, or no function. A lambda without a name has its bytes and no
// label; the walk never goes on to the function around it.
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
		{"parenthesized target", "(obj.cb) = lambda: sink()\n", "", "lambda: sink()"},
		{"lambda argument", "f(lambda: sink())\n", "", "lambda: sink()"},
		{"lambda keyword argument", "f(key=lambda: sink())\n", "", "lambda: sink()"},
		{"lambda in a named function's call", "def notify(items):\n    list(map(lambda i: sink(), items))\n", "", "lambda i: sink()"},
		{"lambda in a tuple", "t = (lambda: sink(), 1)\n", "", "lambda: sink()"},
		{"walrus", "(g := lambda: sink())\n", "", "lambda: sink()"},
		{"subscript target", "obj[k] = lambda: sink()\n", "", "lambda: sink()"},
		{"lambda default of a lambda", "f = lambda x=lambda: sink(): x\n", "", "lambda: sink()"},
		{"returned lambda", "def make():\n    return lambda: sink()\n", "function returned by make", "lambda: sink()"},
		{"syntax error in a lambda", "def ok(app):\n    app.use(lambda: [sink(), = 1])\n", "", ""},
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
			fn, label := enclosingPythonCallable(tree.RootNode(), src, uint(start), uint(start+len("sink()")))
			got := ""
			if fn != nil {
				got = c.src[fn.StartByte():fn.EndByte()]
			}
			if label != c.label || got != c.fn {
				t.Fatalf("label %q bytes %q, want %q %q", label, got, c.label, c.fn)
			}
		})
	}
}

// TestReturnedFunctionReference names a lambda that its factory returns
// (contract 06, 06.R): the operand of a return statement or the body of a
// lambda, through parentheses, a branch of a conditional expression, the
// value of an assignment expression (:=), an operand of or and the right
// operand of and, the places where the value can be the lambda.
// It gets its own bytes and the label "function returned by" its nearest
// labelled factory, never the factory's bytes. A returned inner def keeps its
// own name. A returned lambda inside another one takes the nearest. An
// argument, a tuple, the left operand of and, a factory without
// a label and one with a syntax error give no label and the lambda's own bytes.
// Module code and a syntax error in the lambda give no function.
func TestReturnedFunctionReference(t *testing.T) {
	parser, err := parse.OpenParser(python.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	cases := []struct {
		name, src, label, fn string
	}{
		{"middleware factory", "def require_role(role):\n    return lambda request: sink()\n", "function returned by require_role", "lambda request: sink()"},
		{"method factory", "class Auth:\n    def guard(self):\n        return lambda r: sink()\n", "function returned by Auth.guard", "lambda r: sink()"},
		{"body of a bound lambda", "make = lambda: lambda e: sink()\n", "function returned by make", "lambda e: sink()"},
		{"returned in parentheses", "def make():\n    return (lambda: sink())\n", "function returned by make", "lambda: sink()"},
		{"branch of a conditional", "def make(c):\n    return (lambda: sink()) if c else None\n", "function returned by make", "lambda: sink()"},
		{"other branch of a conditional", "def make(c):\n    return None if c else lambda: sink()\n", "function returned by make", "lambda: sink()"},
		{"or operand", "def make(h):\n    return h or (lambda: sink())\n", "function returned by make", "lambda: sink()"},
		{"and operand", "def make(c):\n    return c and (lambda: sink())\n", "function returned by make", "lambda: sink()"},
		{"left operand of and", "def make(x):\n    return (lambda: sink()) and x\n", "", "lambda: sink()"},
		{"assignment expression", "def make():\n    return (f := lambda: sink())\n", "function returned by make", "lambda: sink()"},
		{"nested returns take the nearest", "def make():\n    return lambda: lambda e: sink()\n", "function returned by make", "lambda e: sink()"},
		{"returned by a nested def", "def make():\n    def inner():\n        return lambda: sink()\n    return inner\n", "function returned by inner", "lambda: sink()"},
		{"returned inner def keeps its name", "def make():\n    def inner():\n        sink()\n    return inner\n", "inner", "def inner():\n        sink()"},
		{"operation in the factory itself", "def make():\n    sink()\n    return lambda: None\n", "make", "def make():\n    sink()\n    return lambda: None"},
		{"factory label of 99 characters", "def " + strings.Repeat("a", 99) + "():\n    return lambda: sink()\n", "function returned by " + strings.Repeat("a", 99), "lambda: sink()"},
		{"factory label of 100 characters", "def " + strings.Repeat("a", 100) + "():\n    return lambda: sink()\n", "", "lambda: sink()"},
		{"condition of a conditional", "def make(h):\n    return h if (lambda: sink()) else None\n", "", "lambda: sink()"},
		{"comparison operand", "def make(h):\n    return (lambda: sink()) == h\n", "", "lambda: sink()"},
		{"tuple", "def make():\n    return (lambda: sink()), 1\n", "", "lambda: sink()"},
		{"argument of a returned call", "def make():\n    return wrap(lambda: sink())\n", "", "lambda: sink()"},
		{"returned by an argument", "f(lambda: lambda: sink())\n", "", "lambda: sink()"},
		{"returned by a callback", "def make(items):\n    return map(lambda i: lambda: sink(), items)\n", "", "lambda: sink()"},
		{"factory with a syntax error", "def make():\n    x = = 1\n    return lambda: sink()\n", "", "lambda: sink()"},
		{"syntax error in the returned lambda", "def make():\n    return lambda: [sink(), = 1]\n", "", ""},
		{"module code", "sink()\n", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := []byte(c.src)
			tree := parser.Parse(src, nil)
			defer tree.Close()
			start := strings.Index(c.src, "sink()")
			fn, label := enclosingPythonCallable(tree.RootNode(), src, uint(start), uint(start+len("sink()")))
			got := ""
			if fn != nil {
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
	parser, err := parse.OpenParser(python.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	for _, c := range []struct{ name, src, want string }{
		{"lambda in a function", "def audit(req):\n    return list(map(lambda r: sink(), req))\n", "function (no name) (a.py:2) in audit"},
		{"lambda in a method", "class A:\n    def open(self):\n        on(lambda: sink())\n", "function (no name) (a.py:3) in A.open"},
		{"lambda in a lambda", "def audit(req):\n    on(lambda: on(lambda: sink()))\n", "function (no name) (a.py:2) in function (no name) (a.py:2) in audit"},
		{"lambda of the module", "on(lambda: sink())\n", "function (no name) (a.py:1)"},
		{"returned by its name", "def limiter(n):\n    def hit(req):\n        sink()\n    return hit\n", "hit returned by limiter"},
		{"returned on a branch", "def limiter(n):\n    def hit(req):\n        sink()\n    if n:\n        return None\n    return hit\n", "hit returned by limiter"},
		{"defined twice", "def limiter(n):\n    def hit(req):\n        sink()\n    def hit(req):\n        pass\n    return hit\n", "hit"},
		{"a wrapper with a mark", "def limiter(f):\n    @wraps(f)\n    def hit(req):\n        sink()\n    return hit\n", "hit returned by limiter"},
		{"a lambda returned by its name", "def limiter(n):\n    hit = lambda req: sink()\n    return hit\n", "hit returned by limiter"},
		{"a method, its name returned", "def limiter(n):\n    class A:\n        def hit(self):\n            sink()\n    return hit\n", "A.hit"},
		{"a member, its name returned", "def limiter(o):\n    o.hit = lambda req: sink()\n    return hit\n", "o.hit"},
		{"a parameter with its name", "def limiter(hit):\n    def hit(req):\n        sink()\n    return hit\n", "hit"},
		{"a nested function with its name", "def limiter(n):\n    def hit(req):\n        sink()\n    def other():\n        def hit():\n            pass\n    return hit\n", "hit"},
		{"defined on a branch", "def limiter(n):\n    if n:\n        def hit(req):\n            sink()\n    return hit\n", "hit"},
		{"defined in a with block", "def limiter(n):\n    with n:\n        def hit(req):\n            sink()\n    return hit\n", "hit"},
		{"returned by a function inside", "def limiter(n):\n    def hit(req):\n        sink()\n    def other():\n        return hit\n", "hit"},
		{"bound beside another name", "def limiter(n):\n    x = hit = lambda req: sink()\n    return hit\n", "hit"},
		{"a member with its name returned", "def limiter(o):\n    def hit(req):\n        sink()\n    return o.hit\n", "hit"},
		{"imported again", "def limiter(n):\n    def hit(req):\n        sink()\n    from guards import hit\n    return hit\n", "hit"},
		{"handed on, not returned", "def limiter(n):\n    def stop(req):\n        sink()\n    on(stop)\n    return n\n", "stop"},
		{"the result returned", "def limiter(n):\n    def hit(req):\n        sink()\n    return wrap(hit)\n", "hit"},
		{"lambda in a decorator", "def a():\n    @on(lambda: sink())\n    def b():\n        pass\n", "function (no name) (a.py:2) in a"},
		{"lambda in a default", "def a(x=lambda: sink()):\n    pass\n", "function (no name) (a.py:1) in a"},
		{"returned lambda", "def limiter(n):\n    return lambda req: sink()\n", "function returned by limiter returned by limiter"},
	} {
		tree := parser.Parse([]byte(c.src), nil)
		root := tree.RootNode()
		start := strings.Index(c.src, "sink()")
		src := []byte(c.src)
		report := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{{Sink: analysis.Evidence{SHA256: "sha", Span: analysis.Span{File: "a.py", StartByte: start, EndByte: start + len("sink()")}}}}}
		if _, err := parse.AttachFunctions(report, 0, func(string) (parse.FunctionSource, bool) {
			return parse.FunctionSource{Root: root, Source: src, SHA256: "sha", Returns: pyReturnGrammar, Decorator: nil,
				Label: func(n *sitter.Node) (parse.Callable, bool) { return pyCallable(n, src) }}, true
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
