package langpy

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// unreadFacts gives what the reader records about the last call with this text in a.py, for an
// operation in the same file, or for the call itself when operation is empty.
func unreadFacts(t *testing.T, files map[string]string, call, operation string) analysis.UnreadCall {
	t.Helper()
	set, err := newPythonSet(pythonFixture(t, files))
	if err != nil {
		t.Fatal(err)
	}
	defer set.close()
	at := func(text string) analysis.Span {
		start := strings.LastIndex(files["a.py"], text)
		return analysis.Span{File: "a.py", StartByte: start, EndByte: start + len(text)}
	}
	u := analysis.CandidateUse{Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: analysis.UnreadCallGap, At: at(call)}}}}
	if operation != "" {
		u.Sink.Span = at(operation)
	}
	r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u, u}} // two entries reach it
	set.readUnreadCalls(r)
	facts, ok := r.UnreadCalls[at(call)]
	if !ok {
		t.Fatalf("no facts of %s", call)
	}
	return facts
}

// TestUnreadCallDefinition: the reader gives the code that a call runs only when the source
// establishes it, and never because a name is the same. want is a part of that code.
func TestUnreadCallDefinition(t *testing.T) {
	const ledger = "class Ledger:\n    def touch(self, value):\n        pass # LEDGER\n"
	const check = "def check(value):\n    raise ValueError(value) # CHECK\n"
	const other = "class Other:\n    def touch(self, value):\n        pass # OTHER\n"
	long := strings.Repeat("    x = 1\n", 60)
	for _, tt := range []struct {
		name, head, call string
		files            map[string]string
		want             string
	}{
		{"function of the file", check, "check(name)", nil, "CHECK"},
		{"imported function", "from b import check", "check(name)", map[string]string{"b.py": check}, "CHECK"},
		{"import of several names", "from lib.b import (\n    other,\n    check,\n)", "check(name)", map[string]string{"lib/b.py": check}, "CHECK"},
		{"relative import", "from .b import check", "check(name)", map[string]string{"b.py": check}, "CHECK"},
		{"renamed import", "from b import strict as check", "check(name)", map[string]string{"b.py": check + "def strict(v):\n    raise KeyError # STRICT\n"}, "STRICT"},
		{"import passed on", "from lib import check", "check(name)", map[string]string{"lib/__init__.py": "from .b import check\n", "lib/b.py": check}, "CHECK"},
		{"import under another name beside a local function", "from b import check as weak\n" + check, "check(name)", map[string]string{"b.py": "def check(value):\n    pass # WEAK\n"}, "CHECK"},
		{"import in the function", "def run(name):\n    from b import check", "    check(name)", map[string]string{"b.py": check}, "CHECK"},
		{"function of an imported file", "from lib import b", "b.check(name)", map[string]string{"lib/b.py": check, "c.py": "def check(value):\n    pass\n"}, "CHECK"},
		{"function of a renamed file", "import b as links", "links.check(name)", map[string]string{"b.py": check}, "CHECK"},
		{"file beside a name of it", "from . import b\nfrom .b import other", "b.check(name)", map[string]string{"b.py": check}, "CHECK"},
		{"file beside a name of it, not relative", "from lib import b\nfrom lib.b import other", "b.check(name)", map[string]string{"lib/b.py": check}, "CHECK"},
		{"file beside its dotted import", "from lib import b\nimport lib.b", "b.check(name)", map[string]string{"lib/b.py": check}, "CHECK"},
		{"function named as its file", "from .check import check", "check(name)", map[string]string{"check.py": check}, "CHECK"},
		{"object named as its file", "from .ledger import Ledger\nledger = Ledger()", "ledger.touch(name)", map[string]string{"ledger.py": ledger}, "LEDGER"},
		{"object in the file", "from b import Ledger\nledger = Ledger()", "ledger.touch(name)", map[string]string{"b.py": ledger, "c.py": other}, "LEDGER"},
		{"object of an imported file", "from b import ledger", "ledger.touch(name)", map[string]string{"b.py": ledger + "ledger = Ledger()\n"}, "LEDGER"},
		{"object constructed in the call", "from b import Ledger", "Ledger(open('x')).touch(name)", map[string]string{"b.py": ledger}, "LEDGER"},
		{"class of an imported file", "import b", "b.Ledger().touch(name)", map[string]string{"b.py": ledger}, "LEDGER"},
		{"same name in two handlers", "from b import Ledger\nfrom c import Other\ndef one(name):\n    item = Other()\n    item.touch(name)\ndef two(name):\n    item = Ledger()", "    item.touch(name)", map[string]string{"b.py": ledger, "c.py": other}, "LEDGER"},
		{"language mark", "import functools\n@functools.lru_cache\n" + check, "check(name)", nil, "CHECK"},
		{"data class", "from dataclasses import dataclass\n@dataclass(frozen=True)\n" + ledger, "Ledger().touch(name)", nil, "LEDGER"},

		{"late method of a long class", "from b import Ledger\nledger = Ledger()", "ledger.touch(name)", map[string]string{"b.py": "import functools\nclass Ledger:\n" + long + "    @functools.cache\n    def touch(self, value):\n        raise ValueError # LATE\n"}, "    @functools.cache\n    def touch(self, value):\n        raise ValueError # LATE"},
		{"function within the limit", "from b import check", "check(name)", map[string]string{"b.py": "def check(value):\n" + long[20:] + "    return value # LAST\n"}, "LAST"},

		{"function over the limit", "from b import check", "check(name)", map[string]string{"b.py": "def check(value):\n" + long + "    raise ValueError\n"}, ""},
		{"late method over the limit", "from b import Ledger\nledger = Ledger()", "ledger.touch(name)", map[string]string{"b.py": "class Ledger:\n    def touch(self, value):\n" + strings.ReplaceAll(long, "    x", "        x")}, ""},
		{"method replaced in a tuple", "from b import Ledger\nledger = Ledger()\n(ledger.touch, y) = (strict, 1)", "ledger.touch(name)", map[string]string{"b.py": ledger}, ""},
		{"method replaced by its text", "from b import Ledger\nledger = Ledger()\nsetattr(ledger, 'touch', strict)", "ledger.touch(name)", map[string]string{"b.py": ledger}, ""},
		{"method replaced beside its class", "from b import Ledger\nledger = Ledger()", "ledger.touch(name)", map[string]string{"b.py": ledger + "setattr(Ledger, 'touch', strict)\n"}, ""},
		{"function replaced by its text", check + "globals()['check'] = strict", "check(name)", nil, ""},
		{"function picked by its argument", "import functools\n@functools.singledispatch\n" + check, "check(name)", nil, ""},
		{"package of the same name", "from checks import check", "check(name)", map[string]string{"b.py": check}, ""},
		{"package with the tail of a project path", "from validators import url", "url(name)", map[string]string{"app/forms/validators.py": "def url(value):\n    pass\n"}, ""},
		{"not imported", "x = 1", "check(name)", map[string]string{"b.py": check}, ""},
		{"dotted import of the same first name", "from lib import b\nimport b.other", "b.check(name)", map[string]string{"lib/b.py": check}, ""},
		{"import of everything", "from b import *", "check(name)", map[string]string{"b.py": check}, ""},
		{"import of everything after the function", check + "from b import *", "check(name)", map[string]string{"b.py": "x = 1\n"}, ""},
		{"method of the same name", "from lib import *\nclass T:\n    def check(self, v):\n        pass\n", "check(name)", nil, ""},
		{"no definition", "from b import check", "check(name)", map[string]string{"b.py": "x = 1\n"}, ""},
		{"two definitions", check + check, "check(name)", nil, ""},
		{"marked function", "from pkg import safe\n@safe\n" + check, "check(name)", nil, ""},
		{"parameter of the same name", "from b import check\ndef two(name, check):", "    check(name)", map[string]string{"b.py": check}, ""},
		{"global statement", check + "def swap(f):\n    global check\n    check = f", "check(name)", nil, ""},
		{"method of a parent class", "from b import Ledger\nledger = Ledger()", "ledger.touch(name)", map[string]string{"b.py": "class Ledger(Base):\n    pass\n"}, ""},
		{"object with two assignments", "from b import Ledger\nledger = Ledger()\nledger = other()", "ledger.touch(name)", map[string]string{"b.py": ledger}, ""},
		{"object that is a parameter", "from b import Ledger\nledger = Ledger()\ndef run(ledger, name):", "    ledger.touch(name)", map[string]string{"b.py": ledger}, ""},
		{"parameter on a line of its own", "from b import Ledger\ndef one(n):\n    ledger = Ledger()\n    ledger.note(n)\ndef two(\n    ledger,\n    name,\n):", "    ledger.touch(name)", map[string]string{"b.py": ledger}, ""},
		{"typed parameter on a line of its own", "from b import Ledger\nledger = Ledger()\ndef two(\n    ledger: Safe,\n    name: str,\n):", "    ledger.touch(name)", map[string]string{"b.py": ledger}, ""},
		{"object of a tuple", "from b import Ledger\nledger = Ledger()\ndef two(name):\n    ledger, ok = make()", "    ledger.touch(name)", map[string]string{"b.py": ledger}, ""},
		{"imported object of another class", "from store import ledger", "ledger.save(name)", map[string]string{"store.py": "ledger = Ledger()\nclass Other:\n    def save(self, v):\n        pass\n"}, ""},
		{"result of a function", "from b import Ledger, make", "make(1).touch(name)", map[string]string{"b.py": ledger + "def make(x):\n    return other\n"}, ""},
		{"method that is replaced", "from b import Ledger\nledger = Ledger()\nledger.touch = strict", "ledger.touch(name)", map[string]string{"b.py": ledger}, ""},
		{"function of a file that is replaced", "import b\nb.check = strict", "b.check(name)", map[string]string{"b.py": check}, ""},
		{"method of an unknown object", "from b import mkdir", "folder.mkdir(name)", map[string]string{"b.py": "def mkdir(value):\n    pass\n"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"a.py": tt.head + "\n" + tt.call + "\n"}
			for name, text := range tt.files {
				files[name] = text
			}
			got := unreadFacts(t, files, strings.TrimSpace(tt.call), "")
			switch {
			case !got.ResultUnused:
				t.Error("the call is a statement of its own")
			case tt.want == "" && got.Definition != nil:
				t.Errorf("shows %q", got.Definition.Text)
			case tt.want != "" && (got.Definition == nil || !strings.Contains(got.Definition.Text, tt.want) || strings.Contains(got.Definition.ModelText, tt.want+"\n")):
				t.Errorf("want the code with %s, got %+v", tt.want, got.Definition)
			}
			if d := got.Definition; d != nil && files[d.Span.File][d.Span.StartByte:d.Span.EndByte] != d.Text {
				t.Errorf("the span %+v does not hold the text", d.Span)
			}
		})
	}
}

// TestUnreadCallPlace: whether a statement uses the result, and whether the call only gets the
// result of the operation run(x). An operation that the call can leave out is not such a one.
func TestUnreadCallPlace(t *testing.T) {
	for _, tt := range []struct {
		src              string
		unused, receives bool
	}{
		{"check(x)\n", true, false},
		{"async def f(x):\n    await check(x)\n", true, false},
		{"ok = (a and\n  check(x)\n  and b)\n", false, false},
		{"ok = (a if\n  check(x)\n  else b)\n", false, false},
		{"p = f\"{check(x)}\"\n", false, false},
		{"p = f\"a/{check(x)}/b\"\n", false, false},
		{"s = {check(x)}\n", false, false},
		{"check(x).done()\n", false, false},
		{"check(run(x))\n", true, true},
		{"def f(x):\n    return check(x, 'a' + run(x))\n", false, true},
		{"check([run(y) for y in x])\n", true, true},
		{"run(x).check(x)\n", true, true},
		{"check(x, lambda: run(x))\n", true, false},
		{"check(x, a or (lambda: 'a' + run(x)))\n", true, false},
		{"check(run(y) for y in x)\n", true, false},
	} {
		start := strings.Index(tt.src, "check(")
		if i := strings.Index(tt.src, "run(x).check"); i >= 0 {
			start = i
		}
		end := strings.LastIndex(tt.src, ")") + 1
		if !tt.receives && !strings.Contains(tt.src, "run(") {
			end = strings.Index(tt.src, "check(x)") + len("check(x)")
		}
		operation := ""
		for _, op := range []string{"run(x)", "run(y)"} {
			if strings.Contains(tt.src, op) {
				operation = op
			}
		}
		got := unreadFacts(t, map[string]string{"a.py": tt.src}, tt.src[start:end], operation)
		if got.ResultUnused != tt.unused || (len(got.Receives) == 1) != tt.receives {
			t.Errorf("%q: %+v", tt.src, got)
		}
	}
}
