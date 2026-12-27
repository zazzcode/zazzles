package langpy

import (
	"fmt"
	"strings"
	"testing"
)

// Only a value that is surely known leaves a branch out.
func TestKnownValuesDecideABranch(t *testing.T) {
	const read, leftOut = "request.args", "none"
	const before = read // decided now, but the first walk has the record, and it stays
	run := func(value, test string) string { return "m = " + value + "\nif " + test + ":\n    os.system(w)" }
	for _, c := range []struct{ name, lines, want string }{
		{"text", run("'a'", "m == 'b'"), leftOut},
		{"text through a name", run("p", "m == 'b'"), leftOut},
		{"same text", run("'a'", "m == 'a'"), read},
		{"not equal", run("'a'", "m != 'a'"), leftOut},
		{"number", run("1", "m == 2"), leftOut},
		{"same number in another form", run("1", "m == 0o1"), read},
		{"number and true", run("1", "m == True"), read},
		{"number and text", run("1", "m == '1'"), before},
		{"false", run("False", "m"), leftOut},
		{"none", run("None", "m"), leftOut},
		{"zero", run("0", "m"), before},
		{"empty text", run("''", "m"), leftOut},
		{"text False", run("'False'", "m"), read},
		{"and", run("'a'", "m == 'a' and m == 'b'"), leftOut},
		{"or", run("'a'", "m == 'b' or m == 'a'"), read},
		{"not", run("'a'", "not m == 'a'"), leftOut},
		{"both branches set the same", "if w:\n    m = 'a'\nelse:\n    m = 'a'\nif m == 'b':\n    os.system(w)", leftOut},

		{"one of a table", run("table[w]", "m == 'x'"), read},
		{"one of a table with get", run("table.get(w)", "m == 'x'"), read},
		{"truth of one of a table", run("table[w]", "m"), read},
		{"result of a call", run("'x'.upper()", "m == 'X'"), read},
		{"result of an unknown call", run("thing('x')", "m == 'y'"), read},
		{"joined", run("p + 'b'", "m == 'ab'"), read},
		{"calculated", run("3 - 2", "m == 1"), read},
		{"negative", run("-1", "m < 0"), read},
		{"inserted", run("f'{p}b'", "m == 'ab'"), read},
		{"part of a text", run("p[0]", "m == 'a'"), read},
		{"one of two", run("'x' if w else 'y'", "m == 'y'"), read},
		{"compared", run("p == 'a'", "m"), read},
		{"two branches", "m = 'a'\nif w:\n    m = 'b'\nif m == 'b':\n    os.system(w)", read},
		{"set in a loop", "m = False\nfor c in w:\n    if m:\n        os.system(w)\n    m = True", read},
		{"counted in a loop", "m = 0\nwhile m < 3:\n    if m == 1:\n        os.system(w)\n    m += 1", read},
		{"loop variable", "m = 'a'\nfor m in ['b', 'c']:\n    if m == 'b':\n        os.system(w)", read},
		{"set in a function", "m = 'a'\ndef h():\n    nonlocal m\n    m = 'b'\nh()\nif m == 'b':\n    os.system(w)", read},
		{"set after the function that reads it", "m = 'a'\ndef h():\n    if m == 'b':\n        os.system(w)\nm = 'b'\nh()", read},
		{"set in an expression", "m = 'a'\nthing(m := 'b')\nif m == 'b':\n    os.system(w)", read},
		{"imported", "m = 'a'\nfrom elsewhere import m\nif m == 'b':\n    os.system(w)", read},
		{"set in a try that returns", "m = 'a'\ntry:\n    m = 'b'\n    return thing()\nfinally:\n    if m == 'b':\n        os.system(w)", read},
		{"set in a match", "m = 'a'\nmatch w:\n    case 'q':\n        m = 'b'\n    case _:\n        m = 'c'\nif m == 'b':\n    os.system(w)", read},
		{"set in a with", "m = 'a'\nwith thing():\n    m = 'b'\n    thing()\n    m = 'c'\nif m == 'b':\n    os.system(w)", read},
		{"copied in a loop", "m = 'a'\nfor c in w:\n    k = m\n    m = 'b'\nif k == 'b':\n    os.system(w)", read},
		{"handed on in a loop", "def h(v, n):\n    if n:\n        os.system(v)\nn = 0\nfor c in w:\n    h(w, n)\n    n += 1", read},
		{"handed on", "def h(v, n):\n    if n == 'b':\n        os.system(v)\nh(w, 'a')", leftOut},
		{"set in a loop of another function", "def h(v):\n    m = 'a'\n    for c in v:\n        thing(m)\n        m = 'b'\nh(w)\nm = 'a'\nif m == 'b':\n    os.system(w)", leftOut},
		{"default value", "def h(v, n='a'):\n    if n == 'b':\n        os.system(v)\nh(w)", leftOut},
		{"default value beside a star", "def h(v, n='a'):\n    if n == 'b':\n        os.system(v)\nh(w, *thing())", read},
		{"default value beside named values", "def h(v, n='a'):\n    if n == 'b':\n        os.system(v)\nh(w, **thing())", read},
		{"after a star", "def h(v, n, k):\n    if n:\n        os.system(v)\nq = (w, 1)\nh(*q, 0)", read},
		{"name of a lambda", "def h(v, n):\n    if n:\n        os.system(v)\nn = 0\nsorted(w, key=lambda n: h(w, n))", read},
		{"set after a lambda", "def h(v, n):\n    if n:\n        os.system(v)\nn = 0\nk = lambda: h(w, n)\nn = 1\nk()", read},
		{"set after a generator", "def h(v, n):\n    if n:\n        os.system(v)\nn = 0\nk = (h(w, n) for c in w)\nn = 1\nlist(k)", read},
		{"set once around a lambda", "def h(v, n):\n    if n:\n        os.system(v)\nn = 0\nsorted(w, key=lambda c: h(w, n))", before},
		{"handed on in a function that calls itself", "def h(v, n):\n    if n == 'b':\n        os.system(v)\n    else:\n        h(v, 'b')\nh(w, 'a')", read},
		{"unpacked around a function", "m, k = 'ab'\ndef h():\n    if m == 'a':\n        os.system(w)\nh()", read},
		{"escape", "m = '\\x62'\nif m == 'b':\n    os.system(w)", read},
		{"bytes", "m = b'a'\nif m != 'a':\n    os.system(w)", read},
		{"unpacked", "m = 'a'\nm, *k = 'bc'\nif m == 'b':\n    os.system(w)", read},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got, _ := routeCommands(t, inView(c.lines)); got != c.want {
				t.Errorf("%s\na command gets %s, want %s", c.lines, got, c.want)
			}
		})
	}
}

// The static reader that chooses a function gets each constant, as before.
func TestAConstantChoosesAFunction(t *testing.T) {
	files := inView("k = 'a' + 'b'\nf = pick(k)\nf(w)")
	files["main.py"] += "\ndef other(v):\n    os.popen(v)\ndef pick(k):\n    if k == 'ab':\n        return go\n    return other\n"
	_, r := routeCommands(t, files)
	for _, e := range r.Entries {
		for _, u := range r.Uses {
			if e.HTTP != nil && u.EntryID == e.ID && strings.HasPrefix(u.Sink.Text, "os.popen") {
				t.Error("the function that is not chosen has a record under the route")
			}
		}
	}
}

// More texts than a table is read for are no single text either.
func TestALargeTableDecidesNoBranch(t *testing.T) {
	files := inView("m = big[w]\nif m == 'v3':\n    os.system(w)")
	files["main.py"] += "\nbig = {"
	for i := range pyTableChoices + 5 {
		files["main.py"] += fmt.Sprintf("'k%d': 'v%d', ", i, i)
	}
	files["main.py"] += "}\n"
	if got, _ := routeCommands(t, files); got != "request.args" {
		t.Errorf("a command gets %s", got)
	}
}

// A value of the static reader keeps its kind: False is not the text 'False'.
func TestKnownValueOfTheStaticReader(t *testing.T) {
	number := staticText("0")
	number.proofString = false
	for _, c := range []struct {
		name  string
		value *pythonStaticValue
		truth bool
	}{{"False", staticBool(false), false}, {"True", staticBool(true), true}, {"text False", staticText("False"), true}, {"empty text", staticText(""), false}, {"0", number, false}, {"text 0", staticText("0"), true}} {
		if truth, ok := c.value.value().truth(); truth != c.truth || !ok {
			t.Errorf("%s: %v, known %v", c.name, truth, ok)
		}
	}
}

// A name of the file, or of a function around the handler, is known when it is set once.
func TestKnownValuesAroundAHandler(t *testing.T) {
	const top = "import os\nfrom flask import Flask, request\nfrom elsewhere import thing\nsite = Flask(__name__)\n"
	view := "        if m == 'b':\n            os.system(request.args['w'])\n        return 'x'\n"
	inFile := func(after string) string {
		return top + "m = 'a'\ndef make(name):\n    def view():\n" + view + "    site.add_url_rule('/' + name, name, view)\nmake('x')\n" + after
	}
	inFactory := func(after string) string {
		return top + "def make(name, m):\n    def view():\n" + view + "    site.add_url_rule('/' + name, name, view)\n" + after + "make('x', 'a')\n"
	}
	for _, c := range []struct {
		name, source string
		want         bool
	}{
		{"file, set once", inFile(""), false},
		{"file, set again", inFile("m = 'b'\n"), true},
		{"file, set when it starts", inFile("if __name__ == '__main__':\n    m = 'b'\n    site.run()\n"), true},
		{"file, set in a loop", inFile("for q in thing():\n    m = q\n"), true},
		{"file, imported in a try", inFile("try:\n    from settings import m\nexcept ImportError:\n    pass\n"), true},
		{"file, set in a function", inFile("def change():\n    global m\n    m = 'b'\n"), true},
		{"factory, set again", inFactory("    m = 'b'\n"), true},
		{"factory, set in a loop", inFactory("    for q in thing():\n        m = q\n"), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got, _ := routeCommands(t, map[string]string{"main.py": c.source}); strings.Contains(got, "request.args") != c.want {
				t.Errorf("%s\na command gets %s", c.source, got)
			}
		})
	}
}

// Code that the scan does not read can call a marked function, or one of a thread, with another
// value than the default.
func TestDefaultValueThatOtherCodeCanSet(t *testing.T) {
	for _, c := range []struct {
		mark, call string
		want       bool
	}{
		{"", "job(w)", false},
		{"@staticmethod\n", "job(w)", false},
		{"@thing\n", "job(w)", true},
		{"", "threading.Thread(target=job, args=(w,), kwargs=thing()).start()", true},
	} {
		files := inView(c.call)
		files["main.py"] = "import threading\n" + files["main.py"] + "\n" + c.mark + "def job(v, n='a'):\n    if n == 'b':\n        os.system(v)\n"
		if got, _ := routeCommands(t, files); strings.Contains(got, "request.args") != c.want {
			t.Errorf("%s%s: a command gets %s", c.mark, c.call, got)
		}
	}
}
