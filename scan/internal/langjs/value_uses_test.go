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

// renderValueUses writes each use as "<kind>@<line> <site> <line> [by <receiver>[?]] [result]":
// a receiver with "?" has no binding that the reader resolves.
func renderValueUses(uses parse.ValueUses) []string {
	out := []string{}
	for _, u := range uses.Uses {
		s := fmt.Sprintf("%s@%d %s %d", u.DefinitionKind, u.Definition.StartLine, u.Site, u.Line.StartLine)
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
`, []string{"function@3 value 4 by bus", "function@3 value 5 by bus"}},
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
`, []string{"method@4 value 10 by bus", "method@4 value 6 by bus", "method@5 value 9 by bus"}},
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
`, []string{"class@3 value 10 by bus", "class@3 value 4", "class@3 value 7", "class@3 value 8", "class@4 base 4", "class@7 base 7", "class@8 mark 8 by Module?", "method@5 base 4"}},
		{"called factory and a new object handed over", "app.js", `import { Bus } from 'hub';
const bus = new Bus();
function limit(n) { return n; }
class Guard {}
bus.use(limit(10));
bus.attach([new Guard()]);
const x = limit(5);
limit(3);
const g = new Guard();
`, []string{"class@4 value 6 by bus result", "function@3 value 5 by bus result"}},
		{"inline function", "app.js", `import { Bus } from 'hub';
const bus = new Bus();
bus.before((req) => req);
bus.after(function (req) { return req; });
const all = [1].map((x) => x);
const named = (req) => req;
setTimeout(() => {}, 10);
(() => 1)();
bus.later(named);
`, []string{"function@6 value 9 by bus", "inline@3 inline 3 by bus", "inline@4 inline 4 by bus"}},
		{"receivers: bound result, field, parameter", "app.js", `import { makeServer, Bus } from 'hub';
function audit(req) {}
const server = makeServer({ interceptors: [audit] });
class App {
  constructor() { this.bus = new Bus(); }
  setup() { this.bus.before(audit); }
}
function wire(b) { b.before(audit); }
`, []string{"function@2 value 3 by server", "function@2 value 6 by this.bus?", "function@2 value 8 by b?"}},
		{"mark through an object", "app.ts", `import { Bus } from 'hub';
const bus = new Bus();
class Jobs {
  @bus.before
  check(req) {}
}
`, []string{"method@5 mark 4 by bus"}},
		{"function of the project named in a mark", "app.ts", `function guard(target, key) {}
class Jobs {
  @guard
  run(req) {}
}
`, []string{"function@1 value 3", "method@4 mark 3 by guard"}},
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
		"c.js": "function go(x) {}\nmodule.exports = { go };\nexports.again = go;\n",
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
