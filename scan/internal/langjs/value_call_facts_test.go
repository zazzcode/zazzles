package langjs

import (
	"fmt"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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

// renderUseFacts writes each use as "<kind>@<line> <line> [cond] [package]".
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

// TestValueUsesForRegistrations checks the facts recorded for registrations:
// whether a line stands in a branch, a loop or an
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
// depend on what was asked before: each definition asked alone in a fresh scan, then all of them asked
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
