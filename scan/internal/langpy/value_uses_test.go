package langpy

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func reportJSON(t *testing.T, r *analysis.AnalysisReport) string {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// valueUsesOf scans files with the collection of value uses switched on.
func valueUsesOf(t *testing.T, files map[string]string) parse.ValueUses {
	t.Helper()
	inv, err := testInventory(pythonFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	_, uses, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return uses
}

// renderValueUses writes each use as "<kind>@<line> <site> <line> [to call|to mark]
// [by <receiver>[?]] [result] [unclear]": a receiver with "?" has no binding that the reader
// resolves.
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

// TestValueUses checks each row of the fixture table of the contract (section 7) for Python.
func TestValueUses(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"function as argument, in a list, in an object", map[string]string{"app.py": `from hub import Bus
bus = Bus()
def show(req):
    pass
bus.before(show)
bus.attach([show], {'h': show})
`}, []string{"function@3 value 5 to call by bus", "function@3 value 6 to call by bus"}},
		{"method through its class, self and an instance", map[string]string{"app.py": `from hub import Bus
bus = Bus()
class Auth:
    def check(self, req):
        pass
    def setup(self):
        bus.before(self.check)
g = Auth()
bus.before(Auth.check)
bus.before(g.check)
`}, []string{"method@4 value 10 to call by bus", "method@4 value 7 to call by bus", "method@4 value 9 to call by bus"}},
		{"method through an object that is not known", map[string]string{"app.py": `from hub import Bus, find
bus = Bus()
class Auth:
    def check(self, req):
        pass
class Other:
    def check(self, req):
        pass
bus.before(find().check)
`}, []string{"method@4 value 9 to call by bus unclear", "method@7 value 9 to call by bus unclear"}},
		{"class in a list, a decorator and a base list", map[string]string{"app.py": `from hub import Bus, Module
bus = Bus()
class Guard:
    pass
class Admin(Guard):
    def run(self, req):
        pass
@Module(guards=[Guard])
def view(req):
    pass
bus.attach([Guard])
`}, []string{"class@3 value 11 to call by bus", "class@3 value 5", "class@3 value 8 to mark by Module?", "class@5 base 5", "function@9 mark 8 to mark by Module?", "method@6 base 5"}},
		{"called factory and a new object handed over", map[string]string{"app.py": `from hub import Bus
bus = Bus()
def limit(n):
    return n
class Guard:
    pass
bus.use(limit(10))
bus.attach([Guard()])
x = limit(5)
limit(3)
`}, []string{"class@5 value 8 to call by bus result", "function@3 value 7 to call by bus result"}},
		{"method through an object made on the spot", map[string]string{"app.py": `from hub import Bus
bus = Bus()
class Auth:
    def check(self, req):
        pass
class Other:
    def check(self, req):
        pass
bus.before(Auth().check)
`}, []string{"method@4 value 9 to call by bus"}}, // the object is made, not handed over: no line for the class
		{"lambda", map[string]string{"app.py": `from hub import Bus
bus = Bus()
bus.before(lambda req: req)
items = list(map(lambda x: x, [1]))
`}, []string{"inline@3 inline 3 to call by bus"}},
		{"lambda named by an assignment", map[string]string{"app.py": `from hub import Bus
bus = Bus()
handler = lambda req: req
bus.before(handler)
`}, []string{"function@3 value 4 to call by bus"}},
		{"receivers: bound result, field, parameter", map[string]string{"app.py": `from hub import make_server, Bus
def audit(req):
    pass
server = make_server(interceptors=[audit])
class App:
    def __init__(self):
        self.bus = Bus()
    def setup(self):
        self.bus.before(audit)
def wire(b):
    b.before(audit)
`}, []string{"function@2 value 11 to call by b", "function@2 value 4 to call by server", "function@2 value 9 to call by self.bus?"}}, // 06 revision V6: a parameter is one binding
		{"mark through an object", map[string]string{"app.py": `from hub import Bus
bus = Bus()
@bus.before
def check_token(req):
    pass
`}, []string{"function@4 mark 3 to mark by bus"}},
		{"function of the project named in a mark", map[string]string{"app.py": `REG = []
def register(f):
    REG.append(f)
    return f
@register
def task(x):
    pass
`}, []string{"function@2 value 5 to mark", "function@6 mark 5 to mark by register"}}, // 06 revision: the decorator's own name is a value the mark gets
		{"value in a statement", map[string]string{"app.py": `def show(req):
    pass
HANDLERS = [show]
def pick():
    return show
`}, []string{"function@1 value 3", "function@1 value 5"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, tc.files)); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesReceivingCall checks the one rule of the place: the nearest call around the
// value that holds it in its arguments gets it, whatever expression lies between, up to
// the next function body; a decorator that holds it is the mark that gets it. Each row is
// one form, appended to the same four lines; nothing in the reader names these forms.
func TestValueUsesReceivingCall(t *testing.T) {
	const head = `from hub import Bus, make_server, wrap, ext
bus = Bus()
def helper(req):
    pass
`
	for _, tc := range []struct {
		form string
		want []string
	}{
		{"bus.use(helper)", []string{"function@3 value 5 to call by bus"}},
		{"bus.use(helper if bus else None)", []string{"function@3 value 5 to call by bus"}},
		{"bus.use(bus or helper)", []string{"function@3 value 5 to call by bus"}},
		{"bus.before(*[helper])", []string{"function@3 value 5 to call by bus"}},
		{"bus.before(**{'h': helper})", []string{"function@3 value 5 to call by bus"}},
		{"bus.on(helper.__get__(bus))", []string{"function@3 value 5 to call by bus"}},
		{"bus.on([h for h in (helper,)])", []string{"function@3 value 5 to call by bus"}},
		{"bus.get('/w', wrap(helper))", []string{"function@3 value 5 to call"}},
		{"bus.use(helper(1))", []string{"function@3 value 5 to call by bus result"}},
		{"bus.use(helper(1) + 1)", []string{"function@3 value 5 to call by bus result"}},
		{"server = make_server(helper)", []string{"function@3 value 5 to call by server"}},
		{"server = (make_server(interceptors=[helper]))", []string{"function@3 value 5 to call by server"}},
		{"async def main():\n    server = await make_server(helper)", []string{"function@3 value 6 to call by server"}},
		{"with make_server(helper) as srv:\n    pass", []string{"function@3 value 5 to call by srv"}},
		{"if (srv := make_server(helper)):\n    pass", []string{"function@3 value 5 to call by srv"}},
		{"class App:\n    def setup(self):\n        self.server = make_server(helper)", []string{"function@3 value 7 to call by self.server?"}},
		{"servers = {}\nservers['a'] = make_server(helper)", []string{"function@3 value 6 to call by servers['a']?"}},
		{"make_server(helper)", []string{"function@3 value 5 to call"}},
		{"bus.route('/x').get(helper)", []string{"function@3 value 5 to call by bus"}},
		{"bus.route('/x').sub.get(helper)", []string{"function@3 value 5 to call by bus"}},
		{"class App:\n    def setup(self):\n        self.bus.route('/x').get(helper)", []string{"function@3 value 7 to call by self.bus?"}},
		// A call on anything else has that object as its text, without a binding.
		{"make_server().get(helper)", []string{"function@3 value 5 to call by make_server()?"}},
		{"make_server().route('/x').get(helper)", []string{"function@3 value 5 to call by make_server().route('/x')?"}},
		{"bus.items[0].use(helper)", []string{"function@3 value 5 to call by bus.items[0]?"}},
		{"(bus).use(helper)", []string{"function@3 value 5 to call by bus"}},
		{"async def main():\n    (await make_server()).use(helper)", []string{"function@3 value 6 to call by await make_server()?"}},
		{"bus.before(h for h in [helper])", []string{"function@3 value 5 to call by bus"}},
		{"bus.use(lambda r: helper)", []string{"function@3 value 5", "inline@5 inline 5 to call by bus"}},
		{"x = helper if bus else None", []string{"function@3 value 5"}},
		{"x = [helper]", []string{"function@3 value 5"}},
		{"@ext(helper)\ndef view(req):\n    pass", []string{"function@3 value 5 to mark by ext?", "function@6 mark 5 to mark by ext?"}},
		{"@ext(guards=[helper] if bus else [])\nclass Shop:\n    def run(self):\n        pass",
			[]string{"class@6 mark 5 to mark by ext?", "function@3 value 5 to mark by ext?", "method@7 mark 5 to mark by ext?"}},
		{"@bus.guard(wrap(helper))\ndef view(req):\n    pass", []string{"function@3 value 5 to call", "function@6 mark 5 to mark by bus"}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			src := head + strings.ReplaceAll(tc.form, "\\n", "\n") + "\n"
			if got := renderValueUses(valueUsesOf(t, map[string]string{"app.py": src})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesNotTheValue checks the one check of the walk up (D4): a call gets a value
// only when the value itself stands in its arguments. Where the code around takes
// something from it (an attribute, an element, a call of it), the name keeps its line
// without a call that gets it, and a call of the definition is only a call.
func TestValueUsesNotTheValue(t *testing.T) {
	const head = `from hub import Bus, render
bus = Bus()
def helper(req):
    pass
class Guard:
    def check(self, req):
        pass
`
	for _, tc := range []struct {
		form string
		want []string
	}{
		// A part of the value, or the result of a call on it: the call and its receiver stay
		// on the line, under a state of their own.
		{"render(1, 't.html', {'users': Guard.objects.all()})", []string{"class@5 value 8 to part"}},
		{"bus.use(Guard.table['x'])", []string{"class@5 value 8 to part by bus"}},
		{"bus.use(Guard['x'])", []string{"class@5 value 8 to part by bus"}},
		{"bus.add('/u', Guard.as_view())", []string{"class@5 value 8 to part by bus"}},
		{"bus.add('/u', view_func=Guard.as_view('users'))", []string{"class@5 value 8 to part by bus"}},
		{"bus.add('/u', wrap(Guard.as_view()))", []string{"class@5 value 8 to part"}},
		{"v = Guard.as_view()", []string{"class@5 value 8"}},
		{"bus.use(Guard.table, Guard)", []string{"class@5 value 8 to call by bus", "class@5 value 8 to part by bus"}},
		{"@bus.route(Guard.table)\ndef view(req):\n    pass", []string{"class@5 value 8 to part by bus", "function@9 mark 8 to mark by bus"}},
		// The way to bind is read on the function itself, not on the result of a call.
		{"bus.before(Guard().__get__(bus))", nil},
		{"bus.before(helper(1).__get__(bus))", nil},
		{"bus.before(Guard().check)", []string{"method@6 value 8 to call by bus"}},
		{"bus.before(helper(10).x)", nil},
		{"bus.before(helper(10)[0])", nil},
		{"bus.before(helper(10)(1))", nil},
		{"bus.before(helper.__name__)", []string{"function@3 value 8 to part by bus"}},
		{"bus.before(helper.__get__(bus))", []string{"function@3 value 8 to call by bus"}},
		{"bus.before(Guard)", []string{"class@5 value 8 to call by bus"}},
		{"bus.before(helper(10))", []string{"function@3 value 8 to call by bus result"}},
		{"bus.before(Guard.check)", []string{"method@6 value 8 to call by bus"}},
		{"bus.before(render[Guard])", []string{"class@5 value 8 to call by bus"}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{"app.py": head + tc.form + "\n"})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestValueUsesAssignedToField checks that a value assigned to a field of an object, or to
// an element of one, has that target as its receiver, without a call that gets it. A
// plain name only names the value.
func TestValueUsesAssignedToField(t *testing.T) {
	const head = `from hub import Bus
bus = Bus()
def helper(req):
    pass
`
	for _, tc := range []struct {
		form string
		want []string
	}{
		{"bus.on_error = helper", []string{"function@3 value 5 by bus.on_error?"}},
		{"bus.handlers['x'] = helper", []string{"function@3 value 5 by bus.handlers['x']?"}},
		{"bus.hooks = [helper] if bus else []", []string{"function@3 value 5 by bus.hooks?"}},
		{"class App:\n    def setup(self):\n        self.on_error = helper", []string{"function@3 value 7 by self.on_error?"}},
		{"handlers = [helper]", []string{"function@3 value 5"}},
		{"bus.name = helper.__name__", []string{"function@3 value 5"}},
		{"bus.hooks += [helper]", []string{"function@3 value 5 by bus.hooks?"}},
		{"bus.hooks = [lambda req: req]", []string{"inline@5 inline 5 by bus.hooks?"}},
	} {
		t.Run(tc.form, func(t *testing.T) {
			if got := renderValueUses(valueUsesOf(t, map[string]string{"app.py": head + tc.form + "\n"})); !slices.Equal(got, tc.want) {
				t.Errorf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
			for _, u := range valueUsesOf(t, map[string]string{"app.py": head + tc.form + "\n"}).Uses {
				if u.HandedTo != "" {
					t.Errorf("handed to %q, want nothing: no call and no mark gets the value", u.HandedTo)
				}
			}
		})
	}
}

// TestValueUsesMarkHoldsValue checks that a class in the arguments of a mark has the line
// and the receiver of the mark of the marked definition, so that a consumer ties the two
// by equal lines.
func TestValueUsesMarkHoldsValue(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"app.py": `from hub import ext_guards
class Guard:
    pass
@ext_guards(Guard)
class Shop:
    pass
`})
	var value, mark *parse.ValueUse
	for i, u := range uses.Uses {
		switch {
		case u.Definition.StartLine == 2 && u.Site == parse.SiteValue:
			value = &uses.Uses[i]
		case u.Definition.StartLine == 5 && u.Site == parse.SiteMark:
			mark = &uses.Uses[i]
		}
	}
	if value == nil || mark == nil {
		t.Fatalf("uses %v", renderValueUses(uses))
	}
	if value.Line != mark.Line || value.Receiver != "ext_guards" || mark.Receiver != "ext_guards" || value.HandedTo != parse.HandedMark || mark.HandedTo != parse.HandedMark {
		t.Errorf("value %+v\nmark %+v\nwant the same line, the receiver ext_guards and a mark that gets both", *value, *mark)
	}
}

// TestValueUsesLocalReceiver checks that a receiver bound once in a function has that
// assignment as its binding; a parameter and a name bound twice have none. Only a target
// that is the plain name binds it: setting a part of the object (the usual body of a
// function that builds an application) leaves the one binding.
func TestValueUsesLocalReceiver(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"app.py": `from hub import Bus
def helper(req):
    pass
def create_app():
    app = Bus()
    app.before(helper)
    return app
def wire(b):
    b.before(helper)
def twice(flag):
    app = Bus()
    if flag:
        app = Bus()
    app.before(helper)
def looped(items):
    for app in items:
        app.before(helper)
class Auth:
    def check(self, req):
        pass
def make():
    g = Auth()
    bus = Bus()
    bus.before(g.check)
def factory():
    app = Bus()
    app.config['KEY'] = 'x'
    app.secret_key = 'y'
    app.state.total = 1
    app.before(helper)
def configured():
    g = Auth()
    g.name = 'x'
    bus = Bus()
    bus.before(g.check)
def unpacked():
    app, other = Bus(), Bus()
    app = Bus()
    app.before(helper)
def opened():
    app = Bus()
    with Bus() as app:
        app.before(helper)
def listed(pairs):
    app = Bus()
    [app, n] = pairs
    app.before(helper)
def inner():
    app = Bus()
    return lambda app: app.before(helper)
def matched(x):
    app = Bus()
    match x:
        case app:
            app.before(helper)
def kept():
    app = Bus()
    return lambda req: app.before(helper)
app = Bus()
g = lambda app: app.before(helper)
h = lambda req, app=None: app.before(helper)
`})
	// 06 revision V6: a parameter that its function does not bind again is one binding (lines
	// 9, 50, 60 and 61); a loop or case target is not a parameter (17, 55).
	want := []string{"function@2 value 14 to call by app?", "function@2 value 17 to call by app?", "function@2 value 30 to call by app",
		"function@2 value 39 to call by app?", "function@2 value 43 to call by app?", "function@2 value 47 to call by app?",
		"function@2 value 50 to call by app", "function@2 value 55 to call by app?", "function@2 value 58 to call by app",
		"function@2 value 6 to call by app", "function@2 value 60 to call by app", "function@2 value 61 to call by app",
		"function@2 value 9 to call by b", "inline@50 inline 50", "inline@58 inline 58", "method@19 value 24 to call by bus", "method@19 value 35 to call by bus"}
	if got := renderValueUses(uses); !slices.Equal(got, want) {
		t.Fatalf("uses\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, u := range uses.Uses {
		for line, bound := range map[int]int{6: 5, 30: 26} {
			if u.Line.StartLine == line && (u.ReceiverAt == nil || u.ReceiverAt.StartLine != bound) {
				t.Errorf("binding of app at line %d: %+v, want the assignment of line %d", line, u.ReceiverAt, bound)
			}
		}
	}
}

// TestValueUsesHookFailure checks that a failure of the collection in a file leaves that
// file unread and does not stop the walk that the hook runs in.
func TestValueUsesHookFailure(t *testing.T) {
	inv, err := testInventory(pythonFixture(t, map[string]string{"app.py": "class Auth:\n    def check(self, req):\n        pass\nbus.before(Auth.check)\n"}))
	if err != nil {
		t.Fatal(err)
	}
	py, err := openPythonSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer py.close()
	py.values = &pythonValues{} // no table of resolved names: the collection fails at a dotted name
	if py.functionUses() == nil {
		t.Fatal("the walk of the uses gave nothing")
	}
	if !slices.Equal(py.values.uses.FilesUnread, []string{"app.py"}) || py.values.uses.UnreadWhy["app.py"] != parse.UnreadFailed {
		t.Errorf("unread %v %v, want app.py as %s", py.values.uses.FilesUnread, py.values.uses.UnreadWhy, parse.UnreadFailed)
	}
}

// TestValueUsesWithEntry checks that a scan of one entry collects the uses of every file
// of the application, as a whole scan does. A file of tests in which the report has no
// entry is not read in either: it is listed with its own reason and hides no use.
func TestValueUsesWithEntry(t *testing.T) {
	inv, err := testInventory(pythonFixture(t, map[string]string{
		"lib.py":            "def helper(req):\n    pass\n",
		"app.py":            "from lib import helper\nfrom hub import bus\nbus.use(helper)\n",
		"far.py":            "from lib import helper\nfrom hub import queue\nqueue.consume('jobs', helper)\n",
		"bad.py":            "def broken(:\n",
		"tests/test_bus.py": "from lib import helper\nfrom hub import bus\n\n\nbus.use(helper)\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	_, whole, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, one, err := RunWithValueUses(inv, "app.py", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"function@1 value 3 to call by bus?", "function@1 value 3 to call by queue?"}
	if got := renderValueUses(one); !slices.Equal(got, want) || !slices.Equal(renderValueUses(whole), want) {
		t.Errorf("uses with the entry %v, whole %v, want %v", got, renderValueUses(whole), want)
	}
	for mode, uses := range map[string]parse.ValueUses{"entry": one, "whole": whole} {
		if !slices.Equal(uses.FilesUnread, []string{"bad.py", "tests/test_bus.py"}) || uses.UnreadWhy["bad.py"] != parse.UnreadSyntax || uses.UnreadWhy["tests/test_bus.py"] != parse.UnreadTestWithoutEntry {
			t.Errorf("%s: files unread %v %v, want bad.py with a syntax error and the test without an entry", mode, uses.FilesUnread, uses.UnreadWhy)
		}
		if got := uses.FilesHidingUsesOf("app.py"); !slices.Equal(got, []string{"bad.py"}) {
			t.Errorf("%s: files hiding uses %v, want [bad.py]", mode, got)
		}
	}
}

// TestValueUsesExclusions checks that the three exclusions and the callbacks of the language
// give no line.
func TestValueUsesExclusions(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{
		"helpers.py": `def show(req):
    pass
`,
		"app.py": `import threading
from .helpers import show
def run(x):
    return x
run(1)
y = run(2)
z = [1, 2]
z.sort(key=run)
s = sorted(z, key=run)
def job():
    threading.Thread(target=run).start()
    return list(map(run, z))
`,
	})
	if got := renderValueUses(uses); len(got) != 0 {
		t.Errorf("uses %v, want none: a definition, an import, a call and a callback of the language are no value", got)
	}
}

// TestValueUsesFilesUnread checks that a file the walk does not read is counted.
func TestValueUsesFilesUnread(t *testing.T) {
	uses := valueUsesOf(t, map[string]string{"bad.py": "def broken(:\n", "good.py": "def show(x):\n    pass\n"})
	if !slices.Equal(uses.FilesUnread, []string{"bad.py"}) {
		t.Errorf("files unread %v, want [bad.py]", uses.FilesUnread)
	}
}

// TestValueUsesChangeNothing checks that the scan with the collection gives the same report.
func TestValueUsesChangeNothing(t *testing.T) {
	files := map[string]string{"app.py": `import os
from hub import Bus
bus = Bus()
class Auth:
    def check(self, req):
        os.system('ls ' + req)
@bus.task
def process(path):
    os.system('gzip ' + path)
bus.before(Auth().check)
bus.use(process)
`}
	inv, err := testInventory(pythonFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Run(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	with, uses, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(uses.Uses) == 0 {
		t.Fatal("no uses collected")
	}
	if a, b := reportJSON(t, plain), reportJSON(t, with); a != b {
		t.Errorf("the report changed with the collection:\n%s\n---\n%s", a, b)
	}
}

// TestValueUsesFollowReport checks the one rule of the scope: a file in which the report
// has an entry is read by the collection, also when its path is that of a test, in a whole
// scan and in a scan of that file alike. The second row has a dangerous call in the
// project, as nearly every real scan has: the walk of the uses then runs inside the
// report, with the scope that generalEntries sets before it, and not after the report.
func TestValueUsesFollowReport(t *testing.T) {
	app := "from flask import Flask\napp = Flask(__name__)\ndef helper():\n    pass\napp.before_request(helper)\n@app.route('/x')\ndef show():\n    return 'x'\n"
	want := []string{"function@3 value 5 to call by app", "function@7 mark 6 to mark by app"}
	for name, files := range map[string]map[string]string{
		"the walk runs after the report":  {"tests/app.py": app},
		"the walk runs inside the report": {"tests/app.py": app, "jobs.py": "import os\ndef pack(path):\n    os.system('gzip ' + path)\n"},
	} {
		inv, err := testInventory(pythonFixture(t, files))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range []string{"", "tests/app.py"} {
			py, err := openPythonSet(inv)
			if err != nil {
				t.Fatal(err)
			}
			py.values = &pythonValues{resolved: map[uintptr]bool{}, local: map[localKey]*sitter.Node{}}
			if _, err := py.report(entry, nil); err != nil {
				t.Fatal(err)
			}
			if inside := len(files) > 1; py.values.read != inside {
				t.Errorf("%s, entry %q: the walk ran inside the report: %v, want %v", name, entry, py.values.read, inside)
			}
			py.close()
			report, uses, err := RunWithValueUses(inv, entry, nil)
			if err != nil {
				t.Fatal(err)
			}
			routes := 0
			for _, e := range report.Entries {
				if e.Location.Span.File == "tests/app.py" {
					routes++
				} else if _, ok := files[e.Location.Span.File]; !ok || len(files) == 1 {
					t.Errorf("%s, entry %q: an entry in %s", name, entry, e.Location.Span.File)
				}
			}
			if routes != 1 {
				t.Fatalf("%s, entry %q: entries %+v, want the one route of tests/app.py", name, entry, report.Entries)
			}
			if got := renderValueUses(uses); !slices.Equal(got, want) {
				t.Errorf("%s, entry %q: uses %v, want %v", name, entry, got, want)
			}
			if len(uses.FilesUnread) != 0 {
				t.Errorf("%s, entry %q: files unread %v %v, want none: the report reads the file", name, entry, uses.FilesUnread, uses.UnreadWhy)
			}
		}
	}
}

// TestValueUsesTestDefinitions checks that the collection has its own index of names for
// the files of tests that it reads, and that the uses keep theirs: a method that only a
// test with an entry defines can be the one behind an object that is not known, for the
// collection alone. A definition in a test without an entry is no candidate.
func TestValueUsesTestDefinitions(t *testing.T) {
	fakes := "from hub import bus\nclass Fake:\n    def check(self, req):\n        pass\ndef local(req):\n    pass\nbus.before(local)\n"
	files := map[string]string{
		"app.py":         "from hub import bus\ndef wire(g):\n    bus.before(g.check)\n",
		"tests/fakes.py": fakes + "from flask import Flask\napp = Flask(__name__)\n@app.route('/x')\ndef show():\n    return 'x'\n",
		"tests/other.py": "class Other:\n    def check(self, req):\n        pass\n",
	}
	want := []string{"function@11 mark 10 to mark by app", "function@5 value 7 to call by bus?", "method@3 value 3 to call by bus? unclear"}
	got := valueUsesOf(t, files)
	if got := renderValueUses(got); !slices.Equal(got, want) {
		t.Errorf("uses %v, want %v", got, want)
	}
	if !slices.Equal(got.FilesUnread, []string{"tests/other.py"}) || got.UnreadWhy["tests/other.py"] != parse.UnreadTestWithoutEntry {
		t.Errorf("files unread %v %v, want tests/other.py as %s", got.FilesUnread, got.UnreadWhy, parse.UnreadTestWithoutEntry)
	}
	inv, err := testInventory(pythonFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Run(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	with, _, err := RunWithValueUses(inv, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if reportJSON(t, plain) != reportJSON(t, with) {
		t.Error("the report changed with the collection")
	}
	// The walk of the uses keeps its own family of methods, without the files of tests.
	py, err := openPythonSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer py.close()
	py.values = &pythonValues{resolved: map[uintptr]bool{}, local: map[localKey]*sitter.Node{}, scope: parse.ScopeOfReport(with, "")}
	family, names := py.methodFamily()
	if len(family["check"]) != 0 || len(names.top["local"]) != 0 {
		t.Errorf("the uses got the definitions of a test: %d methods, %d functions", len(family["check"]), len(names.top["local"]))
	}
	if len(py.values.family["check"]) != 1 || len(py.values.names.top["local"]) != 1 {
		t.Errorf("the collection has %d methods and %d functions of the test with an entry, want 1 and 1", len(py.values.family["check"]), len(py.values.names.top["local"]))
	}
}

// TestValueUsesTestWithoutEntry checks the limit of the scope: a route in a file of tests
// makes that file a part of the application for the report, and no other file of tests.
// A registration for that route in a second file of tests without an entry is not read,
// in a whole scan and in a scan of the first file alike. The file is listed with its
// reason. It hides no use of the application, and it does hide one of the route in the
// file of tests.
func TestValueUsesTestWithoutEntry(t *testing.T) {
	inv, err := testInventory(pythonFixture(t, map[string]string{
		"tests/app.py":   "from flask import Flask\napp = Flask(__name__)\ndef helper():\n    pass\n@app.route('/x')\ndef show():\n    return 'x'\n",
		"tests/setup.py": "from tests.app import app, helper\napp.before_request(helper)\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"function@6 mark 5 to mark by app"}
	for _, entry := range []string{"", "tests/app.py"} {
		report, uses, err := RunWithValueUses(inv, entry, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Entries) != 1 || report.Entries[0].Location.Span.File != "tests/app.py" {
			t.Fatalf("entry %q: entries %+v, want the route of tests/app.py", entry, report.Entries)
		}
		if got := renderValueUses(uses); !slices.Equal(got, want) {
			t.Errorf("entry %q: uses %v, want %v: the registration of helper is in a test without an entry", entry, got, want)
		}
		if !slices.Equal(uses.FilesUnread, []string{"tests/setup.py"}) || uses.UnreadWhy["tests/setup.py"] != parse.UnreadTestWithoutEntry {
			t.Errorf("entry %q: files unread %v %v, want tests/setup.py as %s", entry, uses.FilesUnread, uses.UnreadWhy, parse.UnreadTestWithoutEntry)
		}
		if got := uses.FilesHidingUsesOf("lib.py"); len(got) != 0 {
			t.Errorf("entry %q: files hiding uses of the application %v, want none", entry, got)
		}
		if got := uses.FilesHidingUsesOf("tests/app.py"); !slices.Equal(got, []string{"tests/setup.py"}) {
			t.Errorf("entry %q: files hiding uses of the route in tests/app.py %v, want [tests/setup.py]", entry, got)
		}
	}
}

// TestValueUsesEntryInTestPath checks the rule for an entry in a file of tests whose other
// code is in files of tests without an entry: the start file that registers and mounts
// (whole scan), and the handler's own file with its mark (scan of one entry). Those files
// are not read. For the entry and for a definition in a file of tests they are files that
// hide a use; for the application they are not.
func TestValueUsesEntryInTestPath(t *testing.T) {
	for _, tc := range []struct {
		name, entry string
		files       map[string]string
		at          string   // the file of the report's entries; empty when it has none
		use         string   // a use that is collected
		record      []string // the files of the record: the entry and the definition
		unread      []string
	}{
		{"the file that mounts and registers", "", map[string]string{
			"lib.py":       "def helper():\n    pass\n",
			"tests/bp.py":  "from flask import Blueprint\nbp = Blueprint('bp', __name__)\n\n\n@bp.route('/x')\ndef show():\n    return 'x'\n",
			"tests/app.py": "from flask import Flask\nfrom lib import helper\nfrom tests.bp import bp\napp = Flask(__name__)\napp.before_request(helper)\napp.register_blueprint(bp)\n",
		}, "tests/bp.py", "function@6 mark 5 to mark by bp", []string{"tests/bp.py"}, []string{"tests/app.py"}},
		// The file that --entry names is read, and its line resolves to the handler in the
		// second file, whose mark is not collected.
		{"the handler's own file", "tests/urls.py", map[string]string{
			"lib.py":         "def helper():\n    pass\n",
			"tests/urls.py":  "from django.urls import path\nfrom . import views\nurlpatterns = [path('x/', views.show)]\n",
			"tests/views.py": "from tests.marks import guard\n@guard\ndef show(request):\n    return None\n",
			"tests/marks.py": "def guard(f):\n    return f\n",
		}, "", "function@3 value 3 to call by urlpatterns", []string{"tests/urls.py", "tests/views.py"}, []string{"tests/marks.py", "tests/views.py"}},
	} {
		inv, err := testInventory(pythonFixture(t, tc.files))
		if err != nil {
			t.Fatal(err)
		}
		report, uses, err := RunWithValueUses(inv, tc.entry, nil)
		if err != nil {
			t.Fatal(err)
		}
		if (len(report.Entries) == 0) != (tc.at == "") || slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File != tc.at }) {
			t.Fatalf("%s: entries %+v, want those of %q only", tc.name, report.Entries, tc.at)
		}
		if got := renderValueUses(uses); !slices.Equal(got, []string{tc.use}) {
			t.Errorf("%s: uses %v, want [%s]", tc.name, got, tc.use)
		}
		for _, u := range uses.Uses {
			if slices.Contains(tc.unread, u.Line.File) {
				t.Errorf("%s: a line of an unread file was collected: %+v", tc.name, u)
			}
		}
		if !slices.Equal(uses.FilesUnread, tc.unread) {
			t.Fatalf("%s: files unread %v %v, want %v", tc.name, uses.FilesUnread, uses.UnreadWhy, tc.unread)
		}
		for _, file := range tc.unread {
			if uses.UnreadWhy[file] != parse.UnreadTestWithoutEntry {
				t.Errorf("%s: %s unread as %s, want %s", tc.name, file, uses.UnreadWhy[file], parse.UnreadTestWithoutEntry)
			}
		}
		for _, file := range tc.record {
			if got := uses.FilesHidingUsesOf(file); !slices.Equal(got, tc.unread) {
				t.Errorf("%s: files hiding uses of %s %v, want %v", tc.name, file, got, tc.unread)
			}
		}
		if got := uses.FilesHidingUsesOf("lib.py"); len(got) != 0 {
			t.Errorf("%s: files hiding uses of the application %v, want none", tc.name, got)
		}
	}
}

// TestValueUsesEntryAfterWalk checks that a file of tests which gets an entry after the
// walk has run is never left out silently: it is a file in which a use is hidden.
func TestValueUsesEntryAfterWalk(t *testing.T) {
	entry := func(file string) analysis.EntryPoint {
		return analysis.EntryPoint{Location: analysis.Evidence{Span: analysis.Span{File: file}}}
	}
	early := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{entry("app.py"), entry("tests/app.py")}}
	v := &pythonValues{scope: parse.ScopeOfReport(early, "")}
	v.uses.Unread("tests/late.py", parse.UnreadTestWithoutEntry) // as the walk left it
	v.entriesAfterWalk(&analysis.AnalysisReport{Entries: append(early.Entries, entry("tests/late.py"), entry("late.py"))})
	if got := v.uses.FilesHidingUsesOf("app.py"); !slices.Equal(got, []string{"tests/late.py"}) || v.uses.UnreadWhy["tests/late.py"] != parse.UnreadFailed {
		t.Errorf("files hiding uses of the application %v %v, want tests/late.py as %s", got, v.uses.UnreadWhy, parse.UnreadFailed)
	}
}

// registrationFactsOf scans files with the collection switched on and asks, while the files
// are open, whether the project calls each definition that has a use. called is keyed by
// "<file>:<line>" of the definition.
func registrationFactsOf(t *testing.T, files map[string]string) (parse.ValueUses, map[string]bool) {
	t.Helper()
	inv, err := testInventory(pythonFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	asked := map[string]bool{}
	_, uses, err := runValueUses(inv, "", nil, func(_ *analysis.AnalysisReport, uses *parse.ValueUses, facts parse.RegistrationFacts) {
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

// TestScopedWalkMatchesClimb checks the walk that carries its place (06.P): each node gets
// the kind, the parent and the functions around it that climbing would find, and a name
// resolves in it as definition resolves it by climbing, also when the same name comes
// again in the same function and the answer is the one kept.
func TestScopedWalkMatchesClimb(t *testing.T) {
	inv, err := testInventory(pythonFixture(t, map[string]string{
		"lib.py": "def run(x):\n    return x\n\nclass Auth:\n    def check(self, req):\n        return run(req)\n\nhelper = lambda v: v\n",
		"app.py": "from lib import run, Auth, helper\nimport lib\n\n" +
			"def outer(run):\n    def inner():\n        return run(1) + lib.run(2)\n    def run2():\n        pass\n    bus.on(run2, inner, Auth.check)\n    return [run(i) for i in range(3)]\n\n" +
			"def plain():\n    def run(y):\n        return y\n    run(3)\n    helper(4)\n    f = lambda run: run(5)\n    return lib.Auth().check\n\n" +
			"class View:\n    def get(self):\n        return run(self) or helper\n\n" +
			"@bus.mark(run)\ndef marked():\n    run(6)\n\nrun(7)\nbus.use(run, lib.helper, Auth)\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	py, err := openPythonSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer py.close()
	py.defsIn = map[defInKey]defInResult{}
	type asked struct {
		m  *pythonModule
		n  *sitter.Node
		at pyPlace
	}
	var names []asked
	for _, file := range py.files {
		m := py.modules[file]
		pyWalkScoped(m.tree.RootNode(), func(n *sitter.Node, kind string, at pyPlace) {
			if kind != n.Kind() {
				t.Errorf("%s:%d: kind %q, want %q", file, n.StartPosition().Row+1, kind, n.Kind())
			}
			if p := n.Parent(); !sameNode(p, at.parent) && !(p == nil && at.parent == nil) {
				t.Errorf("%s:%d %s: parent differs", file, n.StartPosition().Row+1, kind)
			}
			var fns []*sitter.Node
			for p := n.Parent(); p != nil; p = p.Parent() {
				if p.Kind() == "function_definition" {
					fns = append([]*sitter.Node{p}, fns...)
				}
			}
			if !slices.EqualFunc(fns, at.fns, sameNode) {
				t.Errorf("%s:%d %s: %d functions around, want %d", file, n.StartPosition().Row+1, kind, len(at.fns), len(fns))
			}
			if kind == "identifier" || kind == "attribute" || kind == "lambda" {
				if useOfIn(n, at.parent) != useOf(n) {
					t.Errorf("%s:%d %s: use differs", file, n.StartPosition().Row+1, pyText(m, n))
				}
				names = append(names, asked{m, n, at})
			}
		})
	}
	same := func(a, b pythonDefinition) bool {
		return a.module == b.module && (a.node == nil) == (b.node == nil) && (a.node == nil || a.node.Id() == b.node.Id())
	}
	resolved := 0
	check := func(order []asked) {
		for _, q := range order {
			want, wantOK := py.definition(q.m, q.n)
			got, gotOK := py.definitionIn(q.m, q.n, q.at.fns)
			if gotOK != wantOK || !same(got, want) {
				t.Errorf("%s:%d %s: definitionIn %v %v, definition %v %v", q.m.file, q.n.StartPosition().Row+1, pyText(q.m, q.n), got.node != nil, gotOK, want.node != nil, wantOK)
			}
			if wantOK {
				resolved++
			}
		}
	}
	check(names)
	backward := slices.Clone(names)
	slices.Reverse(backward)
	check(backward) // the second time from the answers kept
	if resolved < 20 || len(py.defsIn) == 0 {
		t.Errorf("%d names resolved, %d answers kept: the fixture tests too little", resolved, len(py.defsIn))
	}
}
