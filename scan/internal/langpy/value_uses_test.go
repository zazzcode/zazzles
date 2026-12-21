package langpy

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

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

// renderValueUses writes each use as "<kind>@<line> <site> <line> [by <receiver>[?]] [result]
// [unclear]": a receiver with "?" has no binding that the reader resolves.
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
`}, []string{"function@3 value 5 by bus", "function@3 value 6 by bus"}},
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
`}, []string{"method@4 value 10 by bus", "method@4 value 7 by bus", "method@4 value 9 by bus"}},
		{"method through an object that is not known", map[string]string{"app.py": `from hub import Bus, find
bus = Bus()
class Auth:
    def check(self, req):
        pass
class Other:
    def check(self, req):
        pass
bus.before(find().check)
`}, []string{"method@4 value 9 by bus unclear", "method@7 value 9 by bus unclear"}},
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
`}, []string{"class@3 value 11 by bus", "class@3 value 5", "class@3 value 8", "class@5 base 5", "function@9 mark 8 by Module?", "method@6 base 5"}},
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
`}, []string{"class@5 value 8 by bus result", "function@3 value 7 by bus result"}},
		{"lambda", map[string]string{"app.py": `from hub import Bus
bus = Bus()
bus.before(lambda req: req)
items = list(map(lambda x: x, [1]))
`}, []string{"inline@3 inline 3 by bus"}},
		{"lambda named by an assignment", map[string]string{"app.py": `from hub import Bus
bus = Bus()
handler = lambda req: req
bus.before(handler)
`}, []string{"function@3 value 4 by bus"}},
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
`}, []string{"function@2 value 11 by b?", "function@2 value 4 by server", "function@2 value 9 by self.bus?"}},
		{"mark through an object", map[string]string{"app.py": `from hub import Bus
bus = Bus()
@bus.before
def check_token(req):
    pass
`}, []string{"function@4 mark 3 by bus"}},
		{"function of the project named in a mark", map[string]string{"app.py": `REG = []
def register(f):
    REG.append(f)
    return f
@register
def task(x):
    pass
`}, []string{"function@2 value 5", "function@6 mark 5 by register"}},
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
