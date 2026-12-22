package langjs

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestOperationFunctionJS names the callable around the first sink() of each
// source, by the syntax of JavaScript, TypeScript and TSX: the label and the
// exact bytes of the callable, or no function. A callable without a name has
// its bytes and no label; the walk never goes on to the one around it. A key names a callable only
// when it is a name, as an assignment target does, and a decorator, a
// parameter decorator or a computed key is not the code of the callable it
// is attached to. The forms include those that
// give no use today, so naming is tested on the parsed span itself.
func TestOperationFunctionJS(t *testing.T) {
	parsers, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	defer parsers.close()
	cases := []struct {
		name, file, src, label, fn string
	}{
		{"declaration", "a.js", "function send() { sink(); }", "send", "function send() { sink(); }"},
		{"async generator", "a.js", "async function* gen() { sink(); }", "gen", "async function* gen() { sink(); }"},
		{"exported declaration", "a.ts", "export function f(): void { sink(); }", "f", "function f(): void { sink(); }"},
		{"inside a namespace", "a.ts", "namespace N { function f() { sink(); } }", "f", "function f() { sink(); }"},
		{"nested declaration", "a.js", "function outer() { function inner() { sink(); } }", "inner", "function inner() { sink(); }"},
		{"method", "a.js", "class A { m() { sink(); } }", "A.m", "m() { sink(); }"},
		{"static getter", "a.ts", "class A { static get g() { sink(); return 1; } }", "A.g", "static get g() { sink(); return 1; }"},
		{"private method", "a.js", "class A { #p() { sink(); } }", "A.#p", "#p() { sink(); }"},
		{"constructor", "a.ts", "export class A { constructor() { sink(); } }", "A.constructor", "constructor() { sink(); }"},
		{"two classes, one method name", "a.js", "class A { open() {} }\nclass B { open() { sink(); } }", "B.open", "open() { sink(); }"},
		{"bound class expression", "a.js", "const B = class { m() { sink(); } };", "B.m", "m() { sink(); }"},
		{"object literal method", "a.js", "const o = { short() { sink(); } };", "short", "short() { sink(); }"},
		{"bound arrow", "a.ts", "const send = async (url: string): Promise<void> => { sink(); };", "send", "async (url: string): Promise<void> => { sink(); }"},
		{"bound function expression", "a.js", "var f = function () { sink(); };", "f", "function () { sink(); }"},
		{"exported bound arrow", "a.ts", "export const f = () => { sink(); };", "f", "() => { sink(); }"},
		{"assigned identifier", "a.js", "let f;\nf = () => { sink(); };", "f", "() => { sink(); }"},
		{"identifier key", "a.js", "const o = { key: () => { sink(); } };", "key", "() => { sink(); }"},
		{"class field", "a.js", "class A { field = () => { sink(); }; }", "A.field", "() => { sink(); }"},
		{"typed class field", "a.ts", "class A { private field = (): void => { sink(); }; }", "A.field", "(): void => { sink(); }"},
		{"parameter default", "a.js", "function f(x = sink()) {}", "f", "function f(x = sink()) {}"},
		{"declared name of 120 characters", "a.js", "function " + strings.Repeat("a", 120) + "() { sink(); }", strings.Repeat("a", 120), "function " + strings.Repeat("a", 120) + "() { sink(); }"},
		{"class decorator in a method", "a.ts", "class B { run() { @Mark(sink()) class A {} } }", "B.run", "run() { @Mark(sink()) class A {} }"},
		{"method decorator in a method", "a.js", "class B { run() { class A { @Use(sink()) m() {} } } }", "B.run", "run() { class A { @Use(sink()) m() {} } }"},
		{"typescript method decorator in a method", "a.ts", "class B { run() { class A { @Use(sink()) m() {} } } }", "B.run", "run() { class A { @Use(sink()) m() {} } }"},
		{"parameter decorator in a method", "a.ts", "class B { run() { class A { m(@Body(sink()) b: string) {} } } }", "B.run", "run() { class A { m(@Body(sink()) b: string) {} } }"},
		{"computed method key in a method", "a.js", "class B { run() { class A { [sink()]() {} } } }", "B.run", "run() { class A { [sink()]() {} } }"},
		{"default function", "a.js", "export default function () { sink(); }", "default", "function () { sink(); }"},
		{"default arrow", "a.ts", "export default async (req: Request) => { sink(); };", "default", "async (req: Request) => { sink(); }"},
		{"as wrapper", "a.ts", "const f = (() => { sink(); }) as Handler;", "f", "() => { sink(); }"},
		{"satisfies wrapper", "a.ts", "const g = (async () => { sink(); }) satisfies H;", "g", "async () => { sink(); }"},
		{"non-null wrapper", "a.ts", "const h = (() => { sink(); })!;", "h", "() => { sink(); }"},
		{"type assertion", "a.ts", "const k = <Handler>(() => { sink(); });", "k", "() => { sink(); }"},
		{"named function expression", "a.js", "(function iife() { sink(); })();", "iife", "function iife() { sink(); }"},
		{"binding before own name", "a.js", "const named = function inner() { sink(); };", "named", "function inner() { sink(); }"},
		{"exports member", "a.js", "exports.send = () => { sink(); };", "exports.send", "() => { sink(); }"},
		{"this member", "a.js", "function S() { this.x = function () { sink(); }; }", "this.x", "function () { sink(); }"},
		{"prototype member", "a.js", "A.prototype.m = function () { sink(); };", "A.prototype.m", "function () { sink(); }"},
		{"member across lines", "a.js", "module\n  .exports.run = () => { sink(); };", "module.exports.run", "() => { sink(); }"},
		{"comment inside the target", "a.js", "exports /* c */ .send = () => { sink(); };", "exports.send", "() => { sink(); }"},
		{"private member target", "a.js", "class A { constructor() { this.#p = () => { sink(); }; } #p; }", "this.#p", "() => { sink(); }"},
		{"named argument callback", "a.js", "app.get('/named', function namedHandler(req, res) { sink(); });", "namedHandler", "function namedHandler(req, res) { sink(); }"},
		{"named returned function", "a.js", "function make() { return function madeHandler(req, res) { sink(); }; }", "madeHandler", "function madeHandler(req, res) { sink(); }"},
		{"tsx component", "a.tsx", "export const View = () => { sink(); return <div />; };", "View", "() => { sink(); return <div />; }"},
		{"argument", "a.js", "app.get('/a', (req, res) => { sink(); });", "", "(req, res) => { sink(); }"},
		{"callback in a named function", "a.js", "function notify(items) { items.forEach((i) => { sink(); }); }", "", "(i) => { sink(); }"},
		{"returned function", "a.ts", "export function login() { return (req, res) => { sink(); }; }", "function returned by login", "(req, res) => { sink(); }"},
		{"arrow returned by an arrow", "a.js", "const make = () => () => { sink(); };", "function returned by make", "() => { sink(); }"},
		{"computed key", "a.js", "const o = { [k]: () => { sink(); } };", "", "() => { sink(); }"},
		{"string key", "a.js", "const o = { 'q-r': function () { sink(); } };", "", "function () { sink(); }"},
		{"number key", "a.js", "const o = { 1: () => { sink(); } };", "", "() => { sink(); }"},
		{"string method key", "a.js", "class A { 'q-r'() { sink(); } }", "", "'q-r'() { sink(); }"},
		{"string field key", "a.ts", "class A { 'q-r' = () => { sink(); }; }", "", "() => { sink(); }"},
		{"declared name of 121 characters", "a.js", "function " + strings.Repeat("a", 121) + "() { sink(); }", "", ""},
		{"name target of 121 characters", "a.js", "exports." + strings.Repeat("a", 113) + " = () => { sink(); };", "", "() => { sink(); }"},
		{"method decorator", "a.js", "class A { @Use(sink()) m() {} }", "", ""},
		{"typescript method decorator", "a.ts", "class A { @Use(sink()) m() {} }", "", ""},
		{"parameter decorator", "a.ts", "class A { m(@Body(sink()) b: string) {} }", "", ""},
		{"javascript parameter decorator", "a.js", "class A { m(@Body(sink()) b) {} }", "", ""},
		{"computed method", "a.js", "class A { [k]() { sink(); } }", "", "[k]() { sink(); }"},
		{"computed member target", "a.js", "obj[k] = () => { sink(); };", "", "() => { sink(); }"},
		{"empty method key", "a.js", "class A { ''() { sink(); } }", "", "''() { sink(); }"},
		{"empty key", "a.js", "const o = { '': () => { sink(); } };", "", "() => { sink(); }"},
		{"logical assignment", "a.js", "x ||= () => { sink(); };", "", "() => { sink(); }"},
		{"export assignment", "a.ts", "export = function () { sink(); };", "", "function () { sink(); }"},
		{"destructuring target", "a.js", "const { a } = () => { sink(); };", "", "() => { sink(); }"},
		{"called member target", "a.js", "get().x = () => { sink(); };", "", "() => { sink(); }"},
		{"array element", "a.js", "const a = [() => { sink(); }];", "", "() => { sink(); }"},
		{"destructuring default", "a.js", "const { a = () => { sink(); } } = o;", "", "() => { sink(); }"},
		{"conditional", "a.js", "const t = c ? () => { sink(); } : null;", "", "() => { sink(); }"},
		{"fallback", "a.js", "const u = a || (() => { sink(); });", "", "() => { sink(); }"},
		{"unnamed IIFE", "a.js", "(() => { sink(); })();", "", "() => { sink(); }"},
		{"top level", "a.js", "sink();", "", ""},
		{"class field value", "a.js", "class A { x = sink(); }", "", ""},
		{"static block", "a.js", "class A { static { sink(); } }", "", ""},
		{"syntax error", "a.js", "function bad() { sink(); let = ; }", "", ""},
		{"syntax error in a callback", "a.js", "function ok(app) { app.use((req) => { sink(); let = ; }); }", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := []byte(c.src)
			tree := parsers.forPath(c.file).Parse(src, nil)
			defer tree.Close()
			start := strings.Index(c.src, "sink()")
			fn, label, ok, _ := parse.EnclosingCallable(tree.RootNode(), uint(start), uint(start+len("sink()")), func(n *sitter.Node) (parse.Callable, bool) {
				return jsCallable(n, src)
			}, jsDecorator)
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

// TestReturnedFunctionReference names a callable without a name of its own
// that its factory returns (contract 06, 06.R): the operand of a return
// statement or the body of an arrow function, through parentheses, type
// wrappers, a branch of a conditional, the last operand of the comma
// operator, an operand of || and ?? and the right operand of &&, the places
// where the value can be the function. It gets its own bytes and the label "function returned by" its nearest labelled
// factory, never the factory's bytes. A returned callable inside another one
// takes the nearest. An argument, an IIFE, the left operand
// of &&, a factory without a label and one with a syntax error give no label
// and the callable's own bytes. Top-level code and a syntax error in
// the returned function give no function.
func TestReturnedFunctionReference(t *testing.T) {
	parsers, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	defer parsers.close()
	cases := []struct {
		name, file, src, label, fn string
	}{
		{"middleware factory", "a.js", "function isAuthorized() { return (req, res, next) => { sink(); next(); }; }", "function returned by isAuthorized", "(req, res, next) => { sink(); next(); }"},
		{"returned function expression", "a.js", "function make() { return function (req, res) { sink(); }; }", "function returned by make", "function (req, res) { sink(); }"},
		{"returned async arrow", "a.ts", "export const limit = (n: number) => { return async (req: Req) => { sink(); }; };", "function returned by limit", "async (req: Req) => { sink(); }"},
		{"arrow body of a bound arrow", "a.js", "const make = (opts) => (req, res) => { sink(); };", "function returned by make", "(req, res) => { sink(); }"},
		{"arrow body in parentheses", "a.js", "const make = () => ((req) => { sink(); });", "function returned by make", "(req) => { sink(); }"},
		{"returned in parentheses", "a.js", "function make() { return ((req) => { sink(); }); }", "function returned by make", "(req) => { sink(); }"},
		{"returned through a type wrapper", "a.ts", "function make(): H { return ((req) => { sink(); }) as H; }", "function returned by make", "(req) => { sink(); }"},
		{"returned through a type assertion", "a.ts", "function make() { return <H>((req) => { sink(); }); }", "function returned by make", "(req) => { sink(); }"},
		{"branch of a conditional", "a.js", "function make(c) { return c ? (req) => { sink(); } : null; }", "function returned by make", "(req) => { sink(); }"},
		{"other branch of a conditional", "a.js", "function make(c) { return c ? null : function () { sink(); }; }", "function returned by make", "function () { sink(); }"},
		{"fallback", "a.js", "function make(h) { return h || ((req) => { sink(); }); }", "function returned by make", "(req) => { sink(); }"},
		{"nullish fallback", "a.ts", "function make(h?: H) { return h ?? ((req) => { sink(); }); }", "function returned by make", "(req) => { sink(); }"},
		{"method factory", "a.js", "class Auth { guard(role) { return (req, res, next) => { sink(); }; } }", "function returned by Auth.guard", "(req, res, next) => { sink(); }"},
		{"member factory", "a.js", "exports.guard = function () { return (req) => { sink(); }; };", "function returned by exports.guard", "(req) => { sink(); }"},
		{"default export factory", "a.js", "export default function () { return (req) => { sink(); }; }", "function returned by default", "(req) => { sink(); }"},
		{"nested returns take the nearest", "a.js", "function make() { return () => (req) => { sink(); }; }", "function returned by make", "(req) => { sink(); }"},
		{"returned by a named returned function", "a.js", "function make() { return function made() { return (req) => { sink(); }; }; }", "function returned by made", "(req) => { sink(); }"},
		{"returned by a bound inner arrow", "a.js", "function make() { const inner = () => () => { sink(); }; return inner; }", "function returned by inner", "() => { sink(); }"},
		{"operation in the factory itself", "a.js", "function make() { sink(); return (req) => {}; }", "make", "function make() { sink(); return (req) => {}; }"},
		{"factory label of 99 characters", "a.js", "function " + strings.Repeat("a", 99) + "() { return () => { sink(); }; }", "function returned by " + strings.Repeat("a", 99), "() => { sink(); }"},
		{"factory label of 100 characters", "a.js", "function " + strings.Repeat("a", 100) + "() { return () => { sink(); }; }", "", "() => { sink(); }"},
		{"argument of a returned call", "a.js", "function make() { return wrap((req) => { sink(); }); }", "", "(req) => { sink(); }"},
		{"condition of a conditional", "a.js", "function make() { return (() => { sink(); }) ? a : b; }", "", "() => { sink(); }"},
		{"and operand", "a.js", "function make(c) { return c && (() => { sink(); }); }", "function returned by make", "() => { sink(); }"},
		{"left operand of and", "a.js", "function make(x) { return (() => { sink(); }) && x; }", "", "() => { sink(); }"},
		{"comma operator, last operand", "a.js", "function make() { return (0, (req) => { sink(); }); }", "function returned by make", "(req) => { sink(); }"},
		{"comma operator, last operand before a comment", "a.js", "function make() { return (0, (req) => { sink(); } /* last */); }", "function returned by make", "(req) => { sink(); }"},
		{"comma operator, earlier operand", "a.js", "function make() { return ((req) => { sink(); }), 0; }", "", "(req) => { sink(); }"},
		{"comparison operand", "a.js", "function make() { return (() => { sink(); }) === f; }", "", "() => { sink(); }"},
		{"returned IIFE", "a.js", "function make() { return (() => { sink(); })(); }", "", "() => { sink(); }"},
		{"returned by an IIFE", "a.js", "const h = (function () { return (req) => { sink(); }; })();", "", "(req) => { sink(); }"},
		{"returned by a callback", "a.js", "function make(items) { return items.map((i) => () => { sink(); }); }", "", "() => { sink(); }"},
		{"returned by an argument", "a.js", "app.use(() => (req, res) => { sink(); });", "", "(req, res) => { sink(); }"},
		{"top level", "a.js", "sink();", "", ""},
		{"factory with a syntax error", "a.js", "function make() { let = ; return () => { sink(); }; }", "", "() => { sink(); }"},
		{"syntax error in the returned function", "a.js", "function make() { return () => { let = ; sink(); }; }", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := []byte(c.src)
			tree := parsers.forPath(c.file).Parse(src, nil)
			defer tree.Close()
			start := strings.Index(c.src, "sink()")
			fn, label, ok, _ := parse.EnclosingCallable(tree.RootNode(), uint(start), uint(start+len("sink()")), func(n *sitter.Node) (parse.Callable, bool) {
				return jsCallable(n, src)
			}, jsDecorator)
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
	parsers, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	defer parsers.close()
	for _, c := range []struct{ name, src, want string }{
		{"callback in a middleware", "function audit(req) { q().then((rows) => { sink(); }); }", "function (no name) (a.ts:1) in audit"},
		{"callback of a callback", "function audit(req) { q().then((rows) => { rows.forEach((r) => { sink(); }); }); }", "function (no name) (a.ts:1) in function (no name) (a.ts:1) in audit"},
		{"callback in a method", "class A { open(req) { q().then(() => { sink(); }); } }", "function (no name) (a.ts:1) in A.open"},
		{"callback at file level", "q().then(() => { sink(); });", "function (no name) (a.ts:1)"},
		{"returned with a callback inside", "function limiter(n) { return (req) => { q().then(() => { sink(); }); }; }", "function (no name) (a.ts:1) in function returned by limiter returned by limiter"},
		{"returned with a name", "function limiter(n) { return function hit(req) { sink(); }; }", "hit returned by limiter"},
		{"returned by its name", "function limiter(n) { const hit = (req) => { sink(); }; return hit; }", "hit returned by limiter"},
		{"declared and returned by its name", "function limiter(n) { function hit(req) { sink(); } return hit; }", "hit returned by limiter"},
		{"bound twice", "function limiter(n) { let hit = (req) => { sink(); }; hit = other; return hit; }", "hit"},
		{"called, not returned", "function limiter(n) { const hit = (req) => { sink(); }; return hit(); }", "hit"},
		{"handed on, not returned", "function limiter(n) { function stop(req) { sink(); } on(stop); return n; }", "stop"},
		{"returned by a callback", "function limiter(n) { function stop(req) { sink(); } on(() => { return stop; }); }", "stop"},
		// The callable itself must bind the name, and the name stands on two tokens only: the
		// binding and the return, both statements of the function's own body.
		{"a parameter returned, a key with its name", "function limiter(hit) { const o = { hit: (m) => { sink(); } }; on(o.hit); return hit; }", "hit"},
		{"a key, nothing else named so", "function limiter(o) { set(o, { hit: (m) => { sink(); } }); return hit; }", "hit"},
		{"a member, nothing else named so", "function limiter(o) { o.hit = (m) => { sink(); }; return hit; }", "o.hit"},
		{"the own name of an expression", "function limiter(bus) { bus.on('stop', function hit(s) { sink(); }); return hit; }", "hit"},
		{"the name of a pattern returned", "function limiter(o) { if (o) { const hit = (req) => { sink(); }; o.put({ hit }); } const { hit } = guards; return hit; }", "hit"},
		{"bound in an inner block", "function limiter(o) { if (o) { const hit = (req) => { sink(); }; } return hit; }", "hit"},
		{"declared in an inner block", "function limiter(o) { { function hit(req) { sink(); } } return hit; }", "hit"},
		{"declared under a label", "function limiter(o) { a: function hit(req) { sink(); } return hit; }", "hit"},
		{"declared as the branch of an if", "function limiter(o) { if (o) function hit(req) { sink(); } return hit; }", "hit"},
		{"bound with var", "function limiter(o) { var hit = (req) => { sink(); }; return hit; }", "hit returned by limiter"},
		{"assigned without a declaration", "function limiter(o) { hit = (req) => { sink(); }; return hit; }", "hit returned by limiter"},
		{"bound in a static block of a class", "function limiter(o) { class A { static { const hit = (req) => { sink(); }; } } return hit; }", "hit"},
		{"returned by a function inside", "function limiter(o) { const hit = (req) => { sink(); }; return () => { return hit; }; }", "hit"},
		{"bound in the head of a loop", "function limiter(o) { for (; o.next; hit = (req) => { sink(); }) {} return hit; }", "hit"},
		{"one of two in a declaration", "function limiter(o) { const n = 1, hit = (req) => { sink(); }; return hit; }", "hit returned by limiter"},
		{"bound on a branch", "function limiter(o) { if (o) hit = (req) => { sink(); }; return hit; }", "hit"},
		{"returned before it is bound", "function limiter(o) { if (o) return hit; hit = (req) => { sink(); }; }", "hit"},
		{"bound after the return", "function limiter(o) { return hit; hit = (req) => { sink(); }; }", "hit"},
		{"a member with its name returned", "function limiter(o) { const hit = (req) => { sink(); }; return o.hit; }", "hit"},
		{"returned from a block", "function limiter(o) { const hit = (req) => { sink(); }; with (o) { return hit; } }", "hit"},
		{"a parameter with its name", "function limiter(hit) { hit = (req) => { sink(); }; return hit; }", "hit"},
		{"a nested function with its name", "function limiter(o) { const hit = (req) => { sink(); }; on(() => { function hit() {} }); return hit; }", "hit"},
		{"a text with its name", "function limiter(o) { const hit = (req) => { sink(); }; o.put('hit'); return hit; }", "hit"},
		{"bound through a call", "function limiter(o) { const hit = once((req) => { sink(); }); return hit; }", "function (no name) (a.ts:1) in limiter"},
		{"named inside another", "function a() { function b() { sink(); } b(); }", "b"},
		{"method under a string key", "function a() { return { 'x-y'() { sink(); } }; }", "function (no name) (a.ts:1)"},
		{"default value", "function a(x = () => { sink(); }) { }", "function (no name) (a.ts:1) in a"},
		{"computed key", "function a() { class B { [(() => { sink(); })()]() {} } }", "function (no name) (a.ts:1)"},
		{"syntax error around it", "function a() { q(() => { sink(); }); let = ; }", "function (no name) (a.ts:1)"},
	} {
		tree := parsers.forPath("a.ts").Parse([]byte(c.src), nil)
		root := tree.RootNode()
		start := strings.Index(c.src, "sink()")
		src := []byte(c.src)
		report := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{{Sink: analysis.Evidence{SHA256: "sha", Span: analysis.Span{File: "a.ts", StartByte: start, EndByte: start + len("sink()")}}}}}
		if _, err := parse.AttachFunctions(report, 0, func(string) (parse.FunctionSource, bool) {
			return parse.FunctionSource{Root: root, Source: src, SHA256: "sha", Returns: jsReturnGrammar, Decorator: jsDecorator,
				Label: func(n *sitter.Node) (parse.Callable, bool) { return jsCallable(n, src) }}, true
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
