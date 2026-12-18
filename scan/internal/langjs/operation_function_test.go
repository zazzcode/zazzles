package langjs

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestOperationFunctionJS names the callable around the first sink() of each
// source, by the syntax of JavaScript, TypeScript and TSX: the label and the
// exact bytes of the callable, or no function. A key names a callable only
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
		{"argument", "a.js", "app.get('/a', (req, res) => { sink(); });", "", ""},
		{"callback in a named function", "a.js", "function notify(items) { items.forEach((i) => { sink(); }); }", "", ""},
		{"returned function", "a.ts", "export function login() { return (req, res) => { sink(); }; }", "", ""},
		{"arrow returned by an arrow", "a.js", "const make = () => () => { sink(); };", "", ""},
		{"computed key", "a.js", "const o = { [k]: () => { sink(); } };", "", ""},
		{"string key", "a.js", "const o = { 'q-r': function () { sink(); } };", "", ""},
		{"number key", "a.js", "const o = { 1: () => { sink(); } };", "", ""},
		{"string method key", "a.js", "class A { 'q-r'() { sink(); } }", "", ""},
		{"string field key", "a.ts", "class A { 'q-r' = () => { sink(); }; }", "", ""},
		{"declared name of 121 characters", "a.js", "function " + strings.Repeat("a", 121) + "() { sink(); }", "", ""},
		{"name target of 121 characters", "a.js", "exports." + strings.Repeat("a", 113) + " = () => { sink(); };", "", ""},
		{"method decorator", "a.js", "class A { @Use(sink()) m() {} }", "", ""},
		{"typescript method decorator", "a.ts", "class A { @Use(sink()) m() {} }", "", ""},
		{"parameter decorator", "a.ts", "class A { m(@Body(sink()) b: string) {} }", "", ""},
		{"javascript parameter decorator", "a.js", "class A { m(@Body(sink()) b) {} }", "", ""},
		{"computed method", "a.js", "class A { [k]() { sink(); } }", "", ""},
		{"computed member target", "a.js", "obj[k] = () => { sink(); };", "", ""},
		{"empty method key", "a.js", "class A { ''() { sink(); } }", "", ""},
		{"empty key", "a.js", "const o = { '': () => { sink(); } };", "", ""},
		{"logical assignment", "a.js", "x ||= () => { sink(); };", "", ""},
		{"export assignment", "a.ts", "export = function () { sink(); };", "", ""},
		{"destructuring target", "a.js", "const { a } = () => { sink(); };", "", ""},
		{"called member target", "a.js", "get().x = () => { sink(); };", "", ""},
		{"array element", "a.js", "const a = [() => { sink(); }];", "", ""},
		{"destructuring default", "a.js", "const { a = () => { sink(); } } = o;", "", ""},
		{"conditional", "a.js", "const t = c ? () => { sink(); } : null;", "", ""},
		{"fallback", "a.js", "const u = a || (() => { sink(); });", "", ""},
		{"unnamed IIFE", "a.js", "(() => { sink(); })();", "", ""},
		{"top level", "a.js", "sink();", "", ""},
		{"class field value", "a.js", "class A { x = sink(); }", "", ""},
		{"static block", "a.js", "class A { static { sink(); } }", "", ""},
		{"syntax error", "a.js", "function bad() { sink(); let = ; }", "", ""},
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
