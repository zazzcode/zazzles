package langjs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// valueFixture writes files to a new directory and returns its inventory.
func valueFixture(t *testing.T, files map[string]string) parse.Inventory {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inv, err := testInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

// valueUsesOf scans files with the collection of value uses switched on.
func valueUsesOf(t *testing.T, files map[string]string) parse.ValueUses {
	t.Helper()
	_, uses, err := RunWithValueUses(valueFixture(t, files), "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return uses
}

// renderValueUses writes each use as "<kind>@<line> <site> <line> [to call|to mark]
// [by <receiver>[?]] [result]": a receiver with "?" has no binding that the reader resolves.
func renderValueUses(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		s := fmt.Sprintf("%s@%d %s %d", u.DefinitionKind, u.Definition.StartLine, u.Site, u.Line.StartLine)
		if u.HandedTo != "" {
			s += " to " + u.HandedTo
		}
		if u.Receiver != "" {
			s += " by " + u.Receiver
			if u.ReceiverAt == nil {
				s += "?"
			}
		}
		if u.ResultHanded {
			s += " result"
		}
		if slices.Contains(u.Limits, parse.LimitUnclear) {
			s += " unclear"
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestValueUses checks each row of the fixture table of the contract (section 7) for
// JavaScript and TypeScript.
func TestValueUses(t *testing.T) {
	for _, tc := range []struct {
		name, file, code string
		want             []string
	}{
		{"function as argument, in a list, in an object", "app.js", `import { Bus } from 'hub';
const bus = new Bus();
function show(req) {}
bus.before(show);
bus.attach([show], { h: show });
`, []string{"function@3 value 4 to call by bus", "function@3 value 5 to call by bus"}},
		{"method through its class, this and an instance", "app.js", `import { Bus } from 'hub';
const bus = new Bus();
class Auth {
  check(req) {}
  static verify(req) {}
  setup() { bus.before(this.check); }
}
const g = new Auth();
bus.before(Auth.verify);
bus.before(g.check);
`, []string{"method@4 value 10 to call by bus", "method@4 value 6 to call by bus", "method@5 value 9 to call by bus"}},
		{"class in a list, a decorator, a base list and implements", "app.ts", `import { Module, Bus } from 'hub';
const bus = new Bus();
class Guard {}
class Admin extends Guard {
  run(req) {}
}
class Impl implements Guard {}
@Module({ guards: [Guard] })
class Shop {}
bus.attach([Guard]);
`, []string{"class@3 value 10 to call by bus", "class@3 value 4", "class@3 value 7", "class@3 value 8 to mark by Module?", "class@4 base 4", "class@7 base 7", "class@8 mark 8 to mark by Module?", "method@5 base 4"}},
		{"called factory and a new object handed over", "app.js", `import { Bus } from 'hub';
const bus = new Bus();
function limit(n) { return n; }
class Guard {}
bus.use(limit(10));
bus.attach([new Guard()]);
const x = limit(5);
limit(3);
const g = new Guard();
`, []string{"class@4 value 6 to call by bus result", "function@3 value 5 to call by bus result"}},
		{"inline function", "app.js", `import { Bus } from 'hub';
const bus = new Bus();
bus.before((req) => req);
bus.after(function (req) { return req; });
const all = [1].map((x) => x);
const named = (req) => req;
setTimeout(() => {}, 10);
(() => 1)();
bus.later(named);
`, []string{"function@6 value 9 to call by bus", "inline@3 inline 3 to call by bus", "inline@4 inline 4 to call by bus"}},
		{"receivers: bound result, field, parameter", "app.js", `import { makeServer, Bus } from 'hub';
function audit(req) {}
const server = makeServer({ interceptors: [audit] });
class App {
  constructor() { this.bus = new Bus(); }
  setup() { this.bus.before(audit); }
}
function wire(b) { b.before(audit); }
`, []string{"function@2 value 3 to call by server", "function@2 value 6 to call by this.bus?", "function@2 value 8 to call by b"}}, // 06 revision V6: a parameter is one binding
		{"mark through an object", "app.ts", `import { Bus } from 'hub';
const bus = new Bus();
class Jobs {
  @bus.before
  check(req) {}
}
`, []string{"method@5 mark 4 to mark by bus"}},
		{"function of the project named in a mark", "app.ts", `function guard(target, key) {}
class Jobs {
  @guard
  run(req) {}
}
`, []string{"function@1 value 3 to mark", "method@4 mark 3 to mark by guard"}}, // 06 revision: the decorator's own name is a value the mark gets
		{"value in a statement", "app.js", `function show(req) {}
const handlers = [show];
function pick() { return show; }
`, []string{"function@1 value 2", "function@1 value 3"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{tc.file: tc.code})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesReceivingCall checks the one rule of the place: the nearest call around the
// value that holds it in its arguments gets it, whatever expression lies between, up to
// the next function body. Each row is one form on line 4; nothing in the reader names
// these forms. The rows with .call and .apply are readings of "a call" that the language
// has besides f(x) and new F(); <F /> in JSX is in TestValueUsesExclusions.
func TestValueUsesReceivingCall(t *testing.T) {
	const head = "import { Bus, makeServer, wrap } from 'hub';\nconst bus = new Bus();\nfunction helper(req) {}\n"
	for _, tc := range []struct {
		file, form string
		want       []string
	}{
		{"app.js", `bus.use(helper);`, []string{"function@3 value 4 to call by bus"}},
		{"app.js", `bus.use(cond ? helper : null);`, []string{"function@3 value 4 to call by bus"}},
		{"app.js", `bus.use(other || helper);`, []string{"function@3 value 4 to call by bus"}},
		{"app.js", `bus.use(other ?? helper);`, []string{"function@3 value 4 to call by bus"}},
		{"app.js", `bus.on(helper.bind(bus));`, []string{"function@3 value 4 to call by bus"}},
		{"app.js", `bus.before(...[helper]);`, []string{"function@3 value 4 to call by bus"}},
		{"app.ts", `bus.use(helper as any);`, []string{"function@3 value 4 to call by bus"}},
		{"app.js", `class K { list(req) {} setup() { bus.on(this.list.bind(this)); } }`, []string{"method@4 value 4 to call by bus"}},
		{"app.js", `bus.get('/w', wrap(helper));`, []string{"function@3 value 4 to call"}},
		{"app.js", `bus.use(helper(1));`, []string{"function@3 value 4 to call by bus result"}},
		{"app.js", `bus.use(helper(1) + 1);`, []string{"function@3 value 4 to call by bus result"}},
		{"app.js", `bus.use(helper.call(null, 1));`, []string{"function@3 value 4 to call by bus result"}},
		{"app.js", `helper.call(null, 1); helper.apply(null, [1]);`, []string{}},
		{"app.js", `const server = makeServer(helper);`, []string{"function@3 value 4 to call by server"}},
		{"app.js", `const server = await makeServer({ interceptors: [helper] });`, []string{"function@3 value 4 to call by server"}},
		{"app.js", `let server; server = (makeServer(helper));`, []string{"function@3 value 4 to call by server"}},
		{"app.js", `class App { setup() { this.srv = makeServer(helper); } }`, []string{"function@3 value 4 to call by this.srv?"}},
		{"app.js", `const servers = {}; servers.a = makeServer(helper);`, []string{"function@3 value 4 to call by servers.a?"}},
		{"app.js", `makeServer(helper);`, []string{"function@3 value 4 to call"}},
		{"app.js", `bus.route('/x').get(helper);`, []string{"function@3 value 4 to call by bus"}},
		{"app.js", `bus.route('/x').sub.get(helper);`, []string{"function@3 value 4 to call by bus"}},
		{"app.js", `class App { setup() { this.bus.route('/x').get(helper); } }`, []string{"function@3 value 4 to call by this.bus?"}},
		// A call on anything else has that object as its text, without a binding.
		{"app.js", `bus.items[0].use(helper);`, []string{"function@3 value 4 to call by bus.items[0]?"}},
		{"app.js", `(await makeServer()).use(helper);`, []string{"function@3 value 4 to call by await makeServer()?"}},
		{"app.js", `makeServer().use(helper);`, []string{"function@3 value 4 to call by makeServer()?"}},
		{"app.js", `makeServer().route('/x').get(helper);`, []string{"function@3 value 4 to call by makeServer().route('/x')?"}},
		{"app.js", `for (const b of [bus]) b.use(helper);`, []string{"function@3 value 4 to call by b?"}},
		{"app.js", `const { h = helper } = bus;`, []string{"function@3 value 4"}},
		{"app.js", `function setup(handler = helper) {}`, []string{"function@3 value 4"}},
		{"app.ts", `function setup(handler = helper) {}`, []string{"function@3 value 4"}},
		{"app.js", `bus.use((r) => helper);`, []string{"function@3 value 4", "inline@4 inline 4 to call by bus"}},
		{"app.js", `const x = cond ? helper : null;`, []string{"function@3 value 4"}},
		{"app.js", `const x = [helper];`, []string{"function@3 value 4"}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{tc.file: head + tc.form + "\n"})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesNotTheValue checks the one check of the walk up (D4): a call gets a value
// only when the value itself stands in its arguments. Where the code around takes
// something from it (a member, an element, a call of it), the name keeps its line without
// a call that gets it, and a call of the definition is only a call. f.bind(x) is the
// language's own way to bind a function, whose result is that function.
func TestValueUsesNotTheValue(t *testing.T) {
	const head = "import { Bus, render } from 'hub';\nconst bus = new Bus();\nfunction helper(req) {}\nclass Guard { check(req) {} static verify(req) {} }\n"
	for _, tc := range []struct {
		form string
		want []string
	}{
		// A part of the value, or the result of a call on it: the call and its receiver stay
		// on the line, under a state of their own.
		{`bus.use(Guard.prototype.check);`, []string{"class@4 value 5 to part by bus", "method@4 value 5 to call by bus"}},
		{`render(1, 't.html', { users: Guard.objects.all() });`, []string{"class@4 value 5 to part"}},
		{`bus.use(Guard['table']);`, []string{"class@4 value 5 to part by bus"}},
		{`bus.add('/u', Guard.asView());`, []string{"class@4 value 5 to part by bus"}},
		{`bus.use(Guard.forRoot({ a: 1 }));`, []string{"class@4 value 5 to part by bus"}},
		{`bus.use(wrap(Guard.asView()));`, []string{"class@4 value 5 to part"}},
		{`const v = Guard.asView();`, []string{"class@4 value 5"}},
		{`bus.use(new (function () {})());`, []string{"inline@5 inline 5 to part by bus"}},
		// The way to bind is read on the function itself, not on the result of a call, and
		// only as a member by its name.
		{`bus.use(new Guard().bind(bus));`, []string{}},
		{`bus.use(helper(1).bind(bus));`, []string{}},
		{`bus.use(helper['bind'](null));`, []string{"function@3 value 5 to part by bus"}},
		// A method through an object that is not known: each method of that name, unclear.
		{`function setup(g) { bus.use(g.check); }`, []string{"method@4 value 5 to call by bus unclear"}},
		{`function setup(g) { bus.use(g.other); }`, []string{}},
		{`class K { run() { bus.use(this.check); } }`, []string{}},
		{`bus.use(new Guard().check);`, []string{"method@4 value 5 to call by bus"}},
		{`bus.use(helper(10).x);`, []string{}},
		{`bus.use(helper(10)[0]);`, []string{}},
		{`bus.use(helper(10)(1));`, []string{}},
		{`bus.use(new Guard()(1));`, []string{}},
		{`bus.use(helper.name);`, []string{"function@3 value 5 to part by bus"}},
		{`bus.use(helper.bind(null));`, []string{"function@3 value 5 to call by bus"}},
		{`bus.use(helper.bind(null).name);`, []string{"function@3 value 5 to part by bus"}},
		{`bus.use(Guard);`, []string{"class@4 value 5 to call by bus"}},
		{`bus.use(new Guard());`, []string{"class@4 value 5 to call by bus result"}},
		{`bus.use(helper(10));`, []string{"function@3 value 5 to call by bus result"}},
		{`bus.use(Guard.verify);`, []string{"method@4 value 5 to call by bus"}},
		{`bus.use(render[Guard]);`, []string{"class@4 value 5 to call by bus"}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{"app.js": head + tc.form + "\n"})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesAssignedToField checks that a value assigned to a field of an object, or to
// an element of one, has that target as its receiver, without a call that gets it. A
// plain name only names the value.
func TestValueUsesAssignedToField(t *testing.T) {
	const head = "import { Bus } from 'hub';\nconst bus = new Bus();\nfunction helper(req) {}\n"
	for _, tc := range []struct {
		form string
		want []string
	}{
		{`bus.onError = helper;`, []string{"function@3 value 4 by bus.onError?"}},
		{`bus.handlers['x'] = helper;`, []string{"function@3 value 4 by bus.handlers['x']?"}},
		{`bus.hooks = cond ? [helper] : [];`, []string{"function@3 value 4 by bus.hooks?"}},
		{`class App { setup() { this.onError = helper; } }`, []string{"function@3 value 4 by this.onError?"}},
		{`bus.hooks = [(req) => req];`, []string{"inline@4 inline 4 by bus.hooks?"}},
		{`const handlers = [helper];`, []string{"function@3 value 4"}},
		{`const { a } = [helper];`, []string{"function@3 value 4"}},
		{`bus.name = helper.name;`, []string{"function@3 value 4"}},
		{`bus.h ||= helper;`, []string{"function@3 value 4 by bus.h?"}},
		{`bus.h ??= helper;`, []string{"function@3 value 4 by bus.h?"}},
		{`bus.list += [helper];`, []string{"function@3 value 4 by bus.list?"}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			uses := valueUsesOf(t, map[string]string{"app.js": head + tc.form + "\n"})
			if got := renderValueUses(uses); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
			for _, u := range uses.Uses {
				if u.HandedTo != "" {
					t.Errorf("handed to %q, want nothing: no call and no mark gets the value", u.HandedTo)
				}
			}
		})
	}
}

// TestValueUsesMarkHoldsValue checks that a class in the arguments of a decorator has the
// line and the receiver of the mark of the marked definition.
func TestValueUsesMarkHoldsValue(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"app.ts": `import { UseGuards } from 'hub';
class Guard {}
@UseGuards(Guard)
class Shop {}
`})
	var value, mark *parse.ValueUse
	for i, u := range uses.Uses {
		switch {
		case u.Definition.StartLine == 2 && u.Site == parse.SiteValue:
			value = &uses.Uses[i]
		case u.Definition.StartLine == 3 && u.Site == parse.SiteMark:
			mark = &uses.Uses[i]
		}
	}
	if value == nil || mark == nil {
		t.Fatalf("uses %v", renderValueUses(uses))
	}
	if value.Line != mark.Line || value.Receiver != "UseGuards" || mark.Receiver != "UseGuards" || value.HandedTo != parse.HandedMark || mark.HandedTo != parse.HandedMark {
		t.Errorf("value %+v\nmark %+v\nwant the same line, the receiver UseGuards and a mark that gets both", *value, *mark)
	}
}

// TestValueUsesWithEntry checks that a scan of one entry collects the uses of every file
// of the project, as a whole scan does, and lists a file that it cannot read.
func TestValueUsesWithEntry(t *testing.T) {
	inv := valueFixture(t, map[string]string{
		"lib.js":  "export function helper(req) {}\n",
		"app.js":  "import { helper } from './lib';\nimport { bus } from 'hub';\nbus.use(helper);\n",
		"far.js":  "import { helper } from './lib';\nimport { queue } from 'hub';\nqueue.consume('jobs', helper);\n",
		"bad.js":  "function broken( {\n",
		"more.js": "const { helper } = require('./lib');\nconst hub = require('hub');\nhub.use(require('./lib').helper);\n",
	})
	_, whole, err := RunWithValueUses(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Run(inv, "app.js", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	report, one, err := RunWithValueUses(inv, "app.js", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"function@1 value 3 to call by bus?", "function@1 value 3 to call by hub", "function@1 value 3 to call by queue?"}
	if got := renderValueUses(one); !slices.Equal(got, want) || !slices.Equal(renderValueUses(whole), want) {
		t.Errorf("uses with the entry\n%s\nwhole\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(renderValueUses(whole), "\n"), strings.Join(want, "\n"))
	}
	if !slices.Equal(one.FilesUnread, []string{"bad.js"}) || one.UnreadWhy["bad.js"] != parse.UnreadSyntax {
		t.Errorf("files unread %v %v, want bad.js as %s", one.FilesUnread, one.UnreadWhy, parse.UnreadSyntax)
	}
	a, _ := json.Marshal(plain)
	b, _ := json.Marshal(report)
	if string(a) != string(b) {
		t.Errorf("the report of the entry changed with the collection")
	}
}

// TestValueUsesOutOfScope checks the one rule of the scope: the collection follows the
// report. A file of tests in which the report has no entry is not read and is listed with
// its own reason; the file that --entry names is read, also when its path is that of a
// test. A file that the configuration of its own project excludes is read by no reader:
// it is listed as out of scope, is not walked and gives no definition. Neither is a file
// in which a use may be hidden. A file that cannot be read keeps its own reason.
func TestValueUsesOutOfScope(t *testing.T) {
	root := nextRepo(t, map[string]string{
		"tsconfig.json":      `{"exclude": ["node_modules", "docs", "tests"]}`,
		"lib/hub.ts":         "export function helper(req) {}\nexport const bus = { use(f) {} };\n",
		"app/api/a/route.ts": "import { bus, helper } from '../../../lib/hub';\nimport { sample } from '../../../docs/sample';\nimport { fake } from '../../../lib/hub.test';\nbus.use(helper);\nbus.use(sample);\nbus.use(fake);\nexport async function GET() { return new Response('x'); }\n",
		"lib/far.ts":         "import { bus, helper } from './hub';\nbus.use(helper);\n",
		"docs/sample.ts":     "import { bus, helper } from '../lib/hub';\nexport function sample(req) {}\nbus.use(helper);\n",
		"tests/unit.ts":      "import { bus, helper } from '../lib/hub';\nbus.use(helper);\n",
		"lib/hub.test.ts":    "import { bus, helper } from './hub';\nexport function fake(req) {}\nbus.use(helper);\n",
		"lib/__mocks__/m.ts": "import { bus, helper } from '../hub';\nbus.use(helper);\n",
		"lib/bad.ts":         "function broken( {\n",
	})
	inv, err := testInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	render := func(uses parse.ValueUses) []string {
		out := []string{}
		for _, u := range uses.Uses {
			out = append(out, fmt.Sprintf("%s:%d at %s:%d", u.Definition.File, u.Definition.StartLine, u.Line.File, u.Line.StartLine))
		}
		for _, f := range uses.FilesUnread {
			out = append(out, "unread "+f+" "+uses.UnreadWhy[f])
		}
		slices.Sort(out)
		return out
	}
	// The report has no entry in a file of tests here, so none is read: their lines are
	// gone and each is listed. A line of the application still names the definition that a
	// test gives it. The files that the project excludes give no line and no definition; a
	// file that is both excluded and a test is out of scope.
	for _, tc := range []struct {
		entries []string
		want    []string
	}{
		{[]string{"", "app/api/a/route.ts"}, []string{
			"lib/hub.test.ts:2 at app/api/a/route.ts:6",
			"lib/hub.ts:1 at app/api/a/route.ts:4",
			"lib/hub.ts:1 at lib/far.ts:2",
			"lib/hub.ts:2 at lib/hub.ts:2", // the method written in the object literal (06 revision F5)
			"unread docs/sample.ts out_of_scope",
			"unread lib/__mocks__/m.ts test_without_entry",
			"unread lib/bad.ts syntax_error",
			"unread lib/hub.test.ts test_without_entry",
			"unread tests/unit.ts out_of_scope",
		}},
		// The file of tests that --entry names is read by the report, so the collection
		// reads it. The other file of tests stays unread.
		{[]string{"lib/hub.test.ts"}, []string{
			"lib/hub.test.ts:2 at app/api/a/route.ts:6",
			"lib/hub.ts:1 at app/api/a/route.ts:4",
			"lib/hub.ts:1 at lib/far.ts:2",
			"lib/hub.ts:1 at lib/hub.test.ts:3",
			"lib/hub.ts:2 at lib/hub.ts:2", // the method written in the object literal (06 revision F5)
			"unread docs/sample.ts out_of_scope",
			"unread lib/__mocks__/m.ts test_without_entry",
			"unread lib/bad.ts syntax_error",
			"unread tests/unit.ts out_of_scope",
		}},
		// The file that --entry names is read by the report, although the project excludes
		// it: the collection reads it too, with its definitions. Nothing else changes.
		{[]string{"docs/sample.ts"}, []string{
			"docs/sample.ts:2 at app/api/a/route.ts:5",
			"lib/hub.test.ts:2 at app/api/a/route.ts:6",
			"lib/hub.ts:1 at app/api/a/route.ts:4",
			"lib/hub.ts:1 at docs/sample.ts:3",
			"lib/hub.ts:1 at lib/far.ts:2",
			"lib/hub.ts:2 at lib/hub.ts:2", // the method written in the object literal (06 revision F5)
			"unread lib/__mocks__/m.ts test_without_entry",
			"unread lib/bad.ts syntax_error",
			"unread lib/hub.test.ts test_without_entry",
			"unread tests/unit.ts out_of_scope",
		}},
	} {
		for _, entry := range tc.entries {
			_, uses, err := RunWithValueUses(inv, entry, nil, parse.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got := render(uses); !slices.Equal(got, tc.want) {
				t.Errorf("entry %q:\n%s\nwant\n%s", entry, strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
			if got := uses.FilesHidingUsesOf("app/api/a/route.ts", "lib/hub.ts"); !slices.Equal(got, []string{"lib/bad.ts"}) {
				t.Errorf("entry %q: files hiding uses of the application %v, want [lib/bad.ts]", entry, got)
			}
		}
	}
}

// TestValueUsesFollowReport checks that a file in which the report has an entry is read
// by the collection, in a whole scan and in a scan of that file: a file of tests, and a
// file that the project excludes and --entry names. The report of a scan of another entry
// has no entry in the file of tests, so that scan does not read it.
func TestValueUsesFollowReport(t *testing.T) {
	app := "import express from 'express';\nconst app = express();\nfunction fake(req, res) {}\napp.get('/y', fake);\n"
	root := nextRepo(t, map[string]string{
		"tsconfig.json":      `{"exclude": ["node_modules", "docs"]}`,
		"app/api/a/route.ts": "export async function GET() { return new Response('x'); }\n",
		"lib/hub.test.ts":    app,
		"docs/sample.ts":     app,
	})
	inv, err := testInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		entry, file string
		unread, why string
	}{
		{"", "lib/hub.test.ts", "docs/sample.ts", parse.UnreadOutOfScope},
		{"lib/hub.test.ts", "lib/hub.test.ts", "docs/sample.ts", parse.UnreadOutOfScope},
		{"docs/sample.ts", "docs/sample.ts", "lib/hub.test.ts", parse.UnreadTestWithoutEntry},
	} {
		report, uses, err := RunWithValueUses(inv, tc.entry, nil, parse.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File == tc.file }) {
			t.Fatalf("entry %q: the report has no entry in %s", tc.entry, tc.file)
		}
		found := false
		for _, u := range uses.Uses {
			found = found || u.Line.File == tc.file && u.Line.StartLine == 4 && u.Definition.StartLine == 3 && u.Receiver == "app" && u.HandedTo == parse.HandedCall
		}
		if !found {
			t.Errorf("entry %q: no use of fake at %s:4 in %s", tc.entry, tc.file, strings.Join(renderValueUses(uses), ", "))
		}
		if !slices.Equal(uses.FilesUnread, []string{tc.unread}) || uses.UnreadWhy[tc.unread] != tc.why {
			t.Errorf("entry %q: files unread %v %v, want %s as %s", tc.entry, uses.FilesUnread, uses.UnreadWhy, tc.unread, tc.why)
		}
		// The unread file is of another kind than the file of the entry (an excluded file
		// beside an entry in a test, a test beside an entry in an excluded file), so it
		// hides nothing from that entry, and nothing from the application.
		if got := uses.FilesHidingUsesOf(tc.file); len(got) != 0 {
			t.Errorf("entry %q: files hiding uses of %s %v, want none", tc.entry, tc.file, got)
		}
		if got := uses.FilesHidingUsesOf("app/api/a/route.ts"); len(got) != 0 {
			t.Errorf("entry %q: files hiding uses of the application %v, want none", tc.entry, got)
		}
	}
}

// TestValueUsesEntryInExcludedFile checks the rule for a scan of one entry that lies in a
// folder that the project excludes. The report reads the entry and the handler's file
// beside it; the collection reads the entry alone, so the line in the handler's file that
// hands the handler on is not collected. For that entry and for a definition in that
// file, the excluded file is one that hides a use, as a test without an entry is for an
// entry in a file of tests. For the application it is not, and in a whole scan no record
// lies in such a file. The second row has the excluded folder be the folder of the tests.
func TestValueUsesEntryInExcludedFile(t *testing.T) {
	for _, dir := range []string{"legacy", "tests"} {
		root := nextRepo(t, map[string]string{
			"tsconfig.json":      `{"exclude": ["node_modules", "` + dir + `"]}`,
			"app/api/a/route.ts": "export async function GET() { return new Response('x'); }\n",
			"lib/wrap.ts":        "export function wrap(f) { return f; }\n",
			dir + "/server.ts":   "import express from 'express';\nimport { show } from './handlers';\nconst router = express.Router();\nrouter.get('/y', show);\n",
			dir + "/handlers.ts": "import { wrap } from '../lib/wrap';\nexport function show(req, res) {}\nexport const other = wrap(show);\n",
		})
		inv, err := testInventory(root)
		if err != nil {
			t.Fatal(err)
		}
		server, handlers := dir+"/server.ts", dir+"/handlers.ts"
		report, uses, err := RunWithValueUses(inv, server, nil, parse.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File == server }) {
			t.Fatalf("%s: the report has no entry in %s", dir, server)
		}
		if slices.ContainsFunc(uses.Uses, func(u parse.ValueUse) bool { return u.Line.File == handlers }) {
			t.Errorf("%s: uses %v, want no line of the excluded %s", dir, renderValueUses(uses), handlers)
		}
		if !slices.Equal(uses.FilesUnread, []string{handlers}) || uses.UnreadWhy[handlers] != parse.UnreadOutOfScope {
			t.Fatalf("%s: files unread %v %v, want %s as %s", dir, uses.FilesUnread, uses.UnreadWhy, handlers, parse.UnreadOutOfScope)
		}
		for _, file := range []string{server, handlers} {
			if got := uses.FilesHidingUsesOf(file); !slices.Equal(got, []string{handlers}) {
				t.Errorf("%s: files hiding uses of %s %v, want [%s]", dir, file, got, handlers)
			}
		}
		if got := uses.FilesHidingUsesOf("app/api/a/route.ts", "lib/wrap.ts"); len(got) != 0 {
			t.Errorf("%s: files hiding uses of the application %v, want none", dir, got)
		}
		_, whole, err := RunWithValueUses(inv, "", nil, parse.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if got := whole.FilesHidingUsesOf("app/api/a/route.ts", "lib/wrap.ts"); len(got) != 0 || whole.UnreadWhy[server] != parse.UnreadOutOfScope || whole.UnreadWhy[handlers] != parse.UnreadOutOfScope {
			t.Errorf("%s, whole scan: files hiding uses of the application %v, reasons %v, want none and both files out of scope", dir, got, whole.UnreadWhy)
		}
	}
}

// TestValueUsesTestWithoutEntry checks the limit of the scope: a route in a file of tests
// makes that file a part of the application for the report, and no other file of tests.
// A registration for that route in a second file of tests without an entry is not read.
// The file is listed with its reason. It hides no use of the application, and it does
// hide one of the route in the file of tests.
func TestValueUsesTestWithoutEntry(t *testing.T) {
	inv := valueFixture(t, map[string]string{
		"lib.ts":         "export function helper() {}\n",
		"tests/app.ts":   "import express from 'express';\nexport const app = express();\nexport function guard(req, res, next) {}\nfunction show(req, res) {}\napp.get('/y', show);\n",
		"tests/setup.ts": "import { app, guard } from './app';\napp.use(guard);\n",
	})
	report, uses, err := RunWithValueUses(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) == 0 || slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File != "tests/app.ts" }) {
		t.Fatalf("entries %+v, want those of tests/app.ts only", report.Entries)
	}
	if got, want := renderValueUses(uses), []string{"function@4 value 5 to call by app"}; !slices.Equal(got, want) {
		t.Errorf("uses %v, want %v: the registration of guard is in a test without an entry", got, want)
	}
	if !slices.Equal(uses.FilesUnread, []string{"tests/setup.ts"}) || uses.UnreadWhy["tests/setup.ts"] != parse.UnreadTestWithoutEntry {
		t.Errorf("files unread %v %v, want tests/setup.ts as %s", uses.FilesUnread, uses.UnreadWhy, parse.UnreadTestWithoutEntry)
	}
	if got := uses.FilesHidingUsesOf("lib.ts"); len(got) != 0 {
		t.Errorf("files hiding uses of the application %v, want none", got)
	}
	if got := uses.FilesHidingUsesOf("tests/app.ts"); !slices.Equal(got, []string{"tests/setup.ts"}) {
		t.Errorf("files hiding uses of the route in tests/app.ts %v, want [tests/setup.ts]", got)
	}
}

// TestValueUsesHandlerInUnreadTest checks the rule for a route in a file of tests whose
// handler is defined in a second file of tests. The report has its entry in the first
// file only, so the handler's own file is not read: the line there that hands the handler
// on is not collected. For that route, and for a definition in that file, the unread file
// is one that hides a use. For the application it is not.
func TestValueUsesHandlerInUnreadTest(t *testing.T) {
	inv := valueFixture(t, map[string]string{
		"lib.ts":            "export function wrap(f) { return f; }\n",
		"tests/routes.ts":   "import express from 'express';\nimport { show } from './handlers';\nconst router = express.Router();\nrouter.get('/y', show);\n",
		"tests/handlers.ts": "import { wrap } from '../lib';\nexport function show(req, res) {}\nexport const other = wrap(show);\n",
	})
	report, uses, err := RunWithValueUses(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) == 0 || slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File != "tests/routes.ts" }) {
		t.Fatalf("entries %+v, want those of tests/routes.ts only", report.Entries)
	}
	// The line of the route resolves to the handler in the unread file. The line there
	// that hands the handler on is not collected.
	if len(uses.Uses) != 1 || uses.Uses[0].Definition.File != "tests/handlers.ts" || uses.Uses[0].Definition.StartLine != 2 || uses.Uses[0].Line.File != "tests/routes.ts" || uses.Uses[0].Line.StartLine != 4 {
		t.Errorf("uses %v, want the one line of tests/routes.ts:4 for show of tests/handlers.ts:2", renderValueUses(uses))
	}
	if !slices.Equal(uses.FilesUnread, []string{"tests/handlers.ts"}) || uses.UnreadWhy["tests/handlers.ts"] != parse.UnreadTestWithoutEntry {
		t.Fatalf("files unread %v %v, want tests/handlers.ts as %s", uses.FilesUnread, uses.UnreadWhy, parse.UnreadTestWithoutEntry)
	}
	for _, file := range []string{"tests/routes.ts", "tests/handlers.ts"} {
		if got := uses.FilesHidingUsesOf(file); !slices.Equal(got, []string{"tests/handlers.ts"}) {
			t.Errorf("files hiding uses of %s %v, want [tests/handlers.ts]", file, got)
		}
	}
	if got := uses.FilesHidingUsesOf("lib.ts"); len(got) != 0 {
		t.Errorf("files hiding uses of the application %v, want none", got)
	}
}

// TestValueUsesExports checks what an export is: the name that the module gives out, also
// as a direct member of the object that it exports. A function deeper in an exported
// value (a list of handlers) is handed over with that value and is a line.
func TestValueUsesExports(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"app.js": `function helper(req) {}
function auth(req) {}
export const routes = [helper];
export default { handlers: [auth], helper, check: auth };
module.exports = { handlers: [auth], list: [(req) => req] };
module.exports = { helper, check: auth };
module.exports.h = helper;
exports.a = auth;
export { helper };
const exportsTable = {};
exportsTable.h = helper;
const moduleXexports = {};
moduleXexports.h = auth;
exports['b'] = auth;
`, "plain.js": `function only(req) {}
export default only;
`})
	want := []string{"function@1 value 11 by exportsTable.h?", "function@1 value 3", "function@2 value 13 by moduleXexports.h?", "function@2 value 4", "function@2 value 5", "inline@5 inline 5"}
	if got := renderValueUses(uses); !slices.Equal(got, want) {
		t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestValueUsesHookFailure checks that a failure of the collection at a place leaves the
// file unread and does not stop the collection.
func TestValueUsesHookFailure(t *testing.T) {
	set, selected, err := openJavaScriptSet(valueFixture(t, map[string]string{"app.js": "function show(req) {}\nbus.use(show);\nclass A {}\n"}))
	if err != nil {
		t.Fatal(err)
	}
	defer set.close()
	set.valueUses = &jsValueUses{names: map[string]bool{}}
	m, err := set.load(selected[0])
	if err != nil {
		t.Fatal(err)
	}
	x := &rootSearch{set: set} // no tables: each reading fails
	x.noteValue(originRef{m: m, n: m.identifiers("show")[1]})
	x.noteClassMarks(m, nil)
	x.noteInline(m, nil)
	if uses := set.valueUses.uses; !slices.Equal(uses.FilesUnread, []string{"app.js"}) || uses.UnreadWhy["app.js"] != parse.UnreadFailed {
		t.Errorf("unread %v %v, want app.js as %s", uses.FilesUnread, uses.UnreadWhy, parse.UnreadFailed)
	}
}

// TestValueUsesExclusions checks that the three exclusions and the callbacks of the language
// give no line.
func TestValueUsesExclusions(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{
		"helpers.js": "export function show(req) {}\n",
		"app.js": `import { show } from './helpers';
function run(x) { return x; }
run(1);
const y = run(2);
[1].forEach(run);
setTimeout(run, 10);
export { run };
`,
		"c.js":  "function go(x) {}\nmodule.exports = { go };\nexports.again = go;\n",
		"d.js":  "import * as helpers from './helpers';\nconst mine = require('./helpers').show;\nconst { show: other } = require('./helpers');\nmine(1);\n",
		"e.jsx": "export function Panel() { return null; }\nfunction page() { return <Panel />; }\nfunction both() { return <Panel></Panel>; }\n",
	})
	if got := renderValueUses(uses); len(got) != 0 {
		t.Errorf("uses %v, want none: a definition, an import, an export, a call and a callback of the language are no value", got)
	}
}

// TestValueUsesFilesUnread checks that a file the walk does not read is counted.
func TestValueUsesFilesUnread(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"bad.js": "function (\n", "good.js": "function show(x) {}\n"})
	if !slices.Equal(uses.FilesUnread, []string{"bad.js"}) {
		t.Errorf("files unread %v, want [bad.js]", uses.FilesUnread)
	}
}

// TestValueUsesChangeNothing checks that the scan with the collection gives the same report.
func TestValueUsesChangeNothing(t *testing.T) {
	inv := valueFixture(t, map[string]string{"app.ts": `import { exec } from 'child_process';
import { Bus } from 'hub';
const bus = new Bus();
class Auth {
  check(req) { exec('ls ' + req); }
}
function process(path) { exec('gzip ' + path); }
bus.before(new Auth().check);
bus.use(process);
bus.later((d) => exec(d));
`})
	plain, err := Run(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	with, uses, err := RunWithValueUses(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(uses.Uses) == 0 {
		t.Fatal("no uses collected")
	}
	a, _ := json.Marshal(plain)
	b, _ := json.Marshal(with)
	if string(a) != string(b) {
		t.Errorf("the report changed with the collection:\n%s\n---\n%s", a, b)
	}
}

// registrationFactsOf scans files with the collection switched on and asks, while the files
// are open, whether the project calls each definition that has a use. called is keyed by
// "<file>:<line>" of the definition.
func registrationFactsOf(t *testing.T, files map[string]string) (parse.ValueUses, map[string]bool) {
	t.Helper()
	asked := map[string]bool{}
	_, uses, err := runValueUses(valueFixture(t, files), "", nil, parse.Options{}, func(_ *analysis.AnalysisReport, uses *parse.ValueUses, facts parse.RegistrationFacts) {
		for _, u := range uses.Uses {
			asked[fmt.Sprintf("%s:%d", u.Definition.File, u.Definition.StartLine)] = facts.Called(u.Definition, analysis.Span{})
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return uses, asked
}

// renderUseFacts writes each use that step 06 marks as "<kind>@<line> <line> [cond] [package]".
func renderUseFacts(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		s := fmt.Sprintf("%s@%d %d", u.DefinitionKind, u.Definition.StartLine, u.Line.StartLine)
		if u.Conditional {
			s += " cond"
		}
		if u.ReceiverPackage {
			s += " package"
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// renderCallValues writes each value as "<kind> <line> by <receiver> [of <file>:<line>]
// [cond]": "of" is the binding of an object handed over.
func renderCallValues(uses parse.ValueUses) []string {
	out := []string{}
	for _, v := range uses.Values {
		s := fmt.Sprintf("%s %s:%d by %s", v.Kind, v.Line.File, v.Line.StartLine, v.Receiver)
		if v.Object != nil {
			s += fmt.Sprintf(" of %s:%d", v.Object.File, v.Object.StartLine)
		}
		if v.Conditional {
			s += " cond"
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestValueUsesForRegistrations checks each fact that step 06 adds to the collection
// (06 section 2, step 0 of section 8): whether a line stands in a branch, a loop or an
// exception handler; a receiver that is a name of a package; the values on calls that name
// no definition; whether the project calls a definition; an object imported from another
// file as one object, with an ES export and with module.exports.
func TestValueUsesForRegistrations(t *testing.T) {
	t.Run("conditional", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"app.js": `import { Bus } from 'hub';
const bus = new Bus();
function a(req) {}
function b(req) {}
function c(req) {}
function d(req) {}
function e(req) {}
if (process.env.X) { bus.before(a); }
bus.before(b);
for (const x of [1]) { bus.before(c); }
try { run(); } catch (err) { bus.before(d); }
bus.before(process.env.X ? e : b);
function setup() {
  if (process.env.X) { run(); }
  bus.before(a);
}
const y = process.env.X ? bus.before(c) : null;
switch (process.env.X) { case 'a': bus.before(d); }
`})
		want := []string{"function@3 15", "function@3 8 cond", "function@4 12", "function@4 9", "function@5 10 cond", "function@5 17 cond", "function@6 11 cond", "function@6 18 cond", "function@7 12"}
		if got := renderUseFacts(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	})
	t.Run("receiver of a package", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"app.ts": `import { Guarded, Pipeline } from 'quillwire';
import { AdminGuard, h } from './auth';
const bus = new Pipeline();
bus.before(h);
@Guarded(AdminGuard)
export class Reports {}
export function install(app: any) {
  app.before(h);
}
`, "auth.ts": `export class AdminGuard {}
export function h(req: any) {}
`})
		want := []string{"class@1 5 package", "class@6 5 package", "function@2 4", "function@2 8"}
		if got := renderUseFacts(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	})
	t.Run("values that name no definition, and an imported object", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"app.js": `import { Bus, Other } from 'hub';
import cors from 'cors';
import { router } from './orders';
const sub = require('./sub');
const bus = new Bus();
function h(req) {}
bus.route('/x', h);
bus.use(cors());
bus.use(cors.allow);
const hooks = makeHooks();
bus.use(hooks);
bus.use(...hooks);
bus.mount('/o', router);
bus.run({ debug: true }, 8000);
bus.use(h);
bus.use((req) => req);
function setup(mw) {
  bus.use(mw);
}
const other = new Other();
other.attach(router);
bus.mount('/s', sub);
if (process.env.X) { bus.use(cors.strict()); }
`, "orders.js": `import { Router } from 'hub';
export const router = new Router();
function l(req) {}
router.get('/l', l);
`, "sub.js": `const { Router } = require('hub');
const s = new Router();
function m(req) {}
s.get('/m', m);
module.exports = s;
`})
		want := []string{"object app.js:13 by bus of orders.js:2", "object app.js:21 by other of orders.js:2", "object app.js:22 by bus of sub.js:2",
			"package app.js:23 by bus cond", "package app.js:8 by bus", "package app.js:9 by bus",
			"unresolved app.js:11 by bus", "unresolved app.js:12 by bus", "unresolved app.js:18 by bus"}
		if got := renderCallValues(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
		// The object handed over is the object that its own routes are registered on.
		receivers := map[string]*analysis.Span{}
		for _, u := range uses.Uses {
			if u.Definition.File != "app.js" && u.ReceiverAt != nil {
				receivers[u.Definition.File] = u.ReceiverAt
			}
		}
		for _, v := range uses.Values {
			if v.Kind != parse.CallValueObject {
				continue
			}
			if at := receivers[v.Object.File]; at == nil || *at != *v.Object {
				t.Errorf("object %v at line %d, want the receiver of its routes %v", v.Object, v.Line.StartLine, at)
			}
		}
	})
	t.Run("called or never called", func(t *testing.T) {
		_, called := registrationFactsOf(t, map[string]string{"app.js": `import { Bus } from 'hub';
const bus = new Bus();
function f() {}
function g() {}
class C {}
class D {}
class E {
  m() {}
}
class H {
  n() {}
}
function run(x) { x.m(); }
f();
new C();
bus.before(f, g, C, D, E.prototype.m, H.prototype.n);
`})
		want := map[string]bool{"app.js:3": true, "app.js:4": false, "app.js:5": true, "app.js:6": false, "app.js:8": true, "app.js:11": false}
		for at, w := range want {
			if got, ok := called[at]; !ok || got != w {
				t.Errorf("%s called %v (asked %v), want %v", at, got, ok, w)
			}
		}
	})
}

// TestCalledInProjectOrderFree checks that the answer of "the project calls it" does not
// depend on what was asked before (06.P keeps the call places and the default exports of
// a scan once): each definition asked alone in a fresh scan, then all of them asked
// forwards and backwards in one scan, give the same answers. Two definitions share the
// name check (one called through its import, one never); a default export is called by
// another name; a call at the row's own line is the registration, and a call inside the
// definition starts nothing.
func TestCalledInProjectOrderFree(t *testing.T) {
	files := map[string]string{
		"a.js": `export function check(req) { return req; }
`,
		"b.js": `export function check(req) { return check(req.next); }
`,
		"c.js": `export default function guard(req) { return req; }
`,
		"d.js": `function limit(n) { return (req) => n; }
function warm() { return 1; }
export { limit, warm };
`,
		"app.js": `import { Bus } from 'hub';
import { check } from './a.js';
import { check as other } from './b.js';
import shield from './c.js';
import { limit, warm } from './d.js';
const bus = new Bus();
bus.route('/x', (req) => req);
bus.before(check);
bus.before(other);
bus.before(shield);
bus.before(limit(10));
bus.before(warm);
check({});
shield({});
`,
	}
	type ask struct {
		def, line analysis.Span
		key       string
	}
	var asks []ask
	alone := map[string]bool{}
	_, _, err := runValueUses(valueFixture(t, files), "", nil, parse.Options{}, func(_ *analysis.AnalysisReport, uses *parse.ValueUses, facts parse.RegistrationFacts) {
		for _, u := range uses.Uses {
			asks = append(asks, ask{u.Definition, u.Line, fmt.Sprintf("%s:%d@%d", u.Definition.File, u.Definition.StartLine, u.Line.StartLine)})
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(asks) < 5 {
		t.Fatalf("%d uses, want one for each registration", len(asks))
	}
	for _, a := range asks {
		_, _, err := runValueUses(valueFixture(t, files), "", nil, parse.Options{}, func(_ *analysis.AnalysisReport, _ *parse.ValueUses, facts parse.RegistrationFacts) {
			alone[a.key] = facts.Called(a.def, a.line)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]bool{"a.js:1@8": true, "b.js:1@9": false, "c.js:1@10": true, "d.js:1@11": false, "d.js:2@12": false}
	for key, called := range want {
		if got, ok := alone[key]; !ok || got != called {
			t.Errorf("%s asked alone: called %v (asked %v), want %v", key, got, ok, called)
		}
	}
	_, _, err = runValueUses(valueFixture(t, files), "", nil, parse.Options{}, func(_ *analysis.AnalysisReport, _ *parse.ValueUses, facts parse.RegistrationFacts) {
		backward := slices.Clone(asks)
		slices.Reverse(backward)
		for pass, order := range [][]ask{asks, backward} {
			for _, a := range order {
				if got := facts.Called(a.def, a.line); got != alone[a.key] {
					t.Errorf("pass %d, %s: called %v, alone %v", pass, a.key, got, alone[a.key])
				}
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
