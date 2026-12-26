package langpy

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
	inv, err := testInventory(pythonFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	py, err := openPythonSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer py.close()
	_, uses, err := py.withValueUses("", nil)
	if err != nil {
		t.Fatal(err)
	}
	asked := map[string]bool{}
	for _, u := range uses.Uses {
		asked[fmt.Sprintf("%s:%d", u.Definition.File, u.Definition.StartLine)] = py.calledInProject(u.Definition, analysis.Span{})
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
// file as one object.
func TestValueUsesForRegistrations(t *testing.T) {
	t.Run("conditional", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"app.py": `import os
from hub import Bus
bus = Bus()
def a(req): pass
def b(req): pass
def c(req): pass
def d(req): pass
def e(req): pass
if os.environ.get("X"):
    bus.before(a)
bus.before(b)
for _ in range(2):
    bus.before(c)
try:
    pass
except Exception:
    bus.before(d)
bus.before(e if os.environ else b)
def setup():
    if os.environ:
        pass
    bus.before(a)
if os.environ:
    @bus.on
    def g(req): pass
x = bus.before(c) if os.environ else None
`})
		want := []string{"function@25 24 cond", "function@4 10 cond", "function@4 22", "function@5 11", "function@5 18", "function@6 13 cond", "function@6 26 cond", "function@7 17 cond", "function@8 18"}
		if got := renderUseFacts(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	})
	t.Run("receiver of a package", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"app.py": `from quillwire import guarded, Pipeline
from auth import AdminGuard, h
bus = Pipeline()
bus.before(h)
@guarded(AdminGuard)
class Reports:
    pass
def install(app):
    app.before(h)
`, "auth.py": `class AdminGuard:
    pass
def h(req):
    pass
`})
		want := []string{"class@1 5 package", "class@6 5 package", "function@3 4", "function@3 9"}
		if got := renderUseFacts(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	})
	t.Run("values that name no definition, and an imported object", func(t *testing.T) {
		uses, _ := registrationFactsOf(t, map[string]string{"app.py": `import os
from hub import Bus, Other
from corslib import cors
from orders import router
bus = Bus()
def h(req): pass
bus.route("/x", h)
bus.use(cors())
bus.use(cors.allow)
hooks = make_hooks()
bus.use(hooks)
bus.use(*hooks)
bus.mount("/o", router)
bus.run(debug=True, port=8000)
bus.use(h)
bus.use(lambda r: r)
def setup(mw):
    bus.use(mw)
other = Other()
other.attach(router)
if os.environ:
    bus.use(os.getenv("M"))
`, "orders.py": `from hub import Router
router = Router()
def l(req): pass
router.get("/l", l)
`})
		want := []string{"object app.py:13 by bus of orders.py:2", "object app.py:20 by other of orders.py:2", "package app.py:22 by bus cond",
			"package app.py:8 by bus", "package app.py:9 by bus", "unresolved app.py:11 by bus", "unresolved app.py:12 by bus", "unresolved app.py:18 by bus"}
		if got := renderCallValues(uses); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
		// The object handed over is the object that its own routes are registered on.
		var routerAt *analysis.Span
		for _, u := range uses.Uses {
			if u.Definition.File == "orders.py" && u.Line.StartLine == 4 {
				routerAt = u.ReceiverAt
			}
		}
		for _, v := range uses.Values {
			if v.Kind == parse.CallValueObject && (routerAt == nil || v.Object == nil || *v.Object != *routerAt) {
				t.Errorf("object %v at line %d, want the receiver of the routes %v", v.Object, v.Line.StartLine, routerAt)
			}
		}
	})
	t.Run("called or never called", func(t *testing.T) {
		_, called := registrationFactsOf(t, map[string]string{"app.py": `from hub import Bus
bus = Bus()
def f(): pass
def g(): pass
class C: pass
class D: pass
class E:
    def m(self): pass
class H:
    def n(self): pass
def run(x):
    x.m()
f()
C()
bus.before(f, g, C, D, E.m, H.n)
`})
		want := map[string]bool{"app.py:3": true, "app.py:4": false, "app.py:5": true, "app.py:6": false, "app.py:8": true, "app.py:10": false}
		for at, w := range want {
			if got, ok := called[at]; !ok || got != w {
				t.Errorf("%s called %v (asked %v), want %v", at, got, ok, w)
			}
		}
	})
}
