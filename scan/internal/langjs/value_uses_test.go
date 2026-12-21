package langjs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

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
`, []string{"function@2 value 3 to call by server", "function@2 value 6 to call by this.bus?", "function@2 value 8 to call by b?"}},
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
`, []string{"function@1 value 3", "method@4 mark 3 to mark by guard"}},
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
`, "plain.js": `function only(req) {}
export default only;
`})
	want := []string{"function@1 value 3", "function@2 value 4", "function@2 value 5", "inline@5 inline 5"}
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
