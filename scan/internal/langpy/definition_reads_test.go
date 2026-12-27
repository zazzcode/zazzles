package langpy

import "testing"

func TestPythonDefinitionReads(t *testing.T) {
	for name, body := range map[string]string{
		"base":              "class A(thing):\n            pass\n        A().go(request.args['c'])",
		"exception":         "try:\n            os.stat('t')\n        except thing:\n            pass",
		"attribute":         "thing.x = request.args['c']",
		"subscript":         "d = {}\n        d[thing] = request.args['c']",
		"decorator":         "@thing\n        def inner():\n            return 1",
		"decorated class":   "@thing\n        class Other:\n            pass",
		"simple default":    "def inner(a=thing):\n            return a",
		"default call":      "def inner(a=thing(request.args['c'])):\n            return a",
		"multiple stores":   "thing.x, d[thing] = (1,2)",
		"exception alias":   "try:\n            os.stat('t')\n        except thing as exc:\n            pass",
		"computed key":      "def inner(a={thing: 1}):\n            pass",
		"dictionary spread": "def inner(a={**thing}):\n            pass",
		"control":           "thing.go(request.args['c'])",
	} {
		t.Run(name, func(t *testing.T) {
			r := checkEntries(t, around(aroundFlask, "thing", "", "        "+body+"\n        return 'x'\n", ""), "GET /v0")
			if routeGaps(r, "thing") == 0 {
				t.Error("missing gap for thing")
			}
		})
	}
	plain := checkEntries(t, around(aroundFlask, "thing", "", "        thing = 1\n        return 'x'\n", ""), "GET /v0")
	if routeGaps(plain, "thing") != 0 {
		t.Error("plain store read the enclosing value")
	}
	const head = aroundFlask + "@app.get('/v0')\ndef v0():\n"
	for _, tc := range []struct {
		expr, body, end string
		want            int
	}{
		{"{os.system(request.args['c']): 1}", "pass", "'ok'", 1},
		{"{**thing(os.system(request.args['c']))}", "pass", "'ok'", 1},
		{"lambda: os.system(request.args['c'])", "return cb()", "'ok'", 0},
		{"lambda: os.system(request.args['c'])", "return cb()", "str(inner())", 1},
		{"lambda x=os.system(request.args['c']): x", "pass", "'ok'", 1},
		{"(lambda: os.system(request.args['c']))()", "pass", "'ok'", 1},
		{"(os.system(request.args['c']) for x in xs)", "pass", "'ok'", 0},
		{"list(os.system(request.args['c']) for x in [1])", "pass", "'ok'", 1},
		{"list((os.system(request.args['c']) for x in [1]))", "pass", "'ok'", 1},
		{"(os.system(request.args['c']) for x in [1])", "return list(cb)", "str(inner())", 1},
		{"(os.system(request.args['c']) for x in [1])", "return str(cb)", "str(inner())", 0},
		{"lambda: lambda: os.system(request.args['c'])", "return cb()", "str(inner())", 0},
		{"lambda: lambda: os.system(request.args['c'])", "return cb()", "str(inner()())", 1},
		{"lambda: lambda: os.system(request.args['c'])", "return cb()()", "str(inner())", 1},
		{"(x for x in items(os.system(request.args['c'])))", "pass", "'ok'", 1},
	} {
		program := head + "    def inner(cb=" + tc.expr + "):\n        " + tc.body + "\n    return " + tc.end + "\n"
		r := pythonReport(t, map[string]string{"app.py": program})
		if got := len(commandRoutes(r)["/v0"]); got != tc.want {
			t.Errorf("%s, %s: %d commands, want %d", tc.expr, tc.end, got, tc.want)
		}
	}
	const inner = "    def inner(a: int=os.system(request.args['c'])):\n        return a\n"
	for _, end := range []string{"    return 'x'\n", "    return str(inner('ok'))\n", "    return str(inner())\n", "    inner('ok')\n    return str(inner())\n"} {
		r := pythonReport(t, map[string]string{"app.py": head + inner + end})
		if got := len(commandRoutes(r)["/v0"]); got != 1 {
			t.Errorf("%q has %d commands, want one", end, got)
		}
	}
	decorated := pythonReport(t, map[string]string{"app.py": head + "    @other\n" + inner + "    return 'ok'\n"})
	if got := len(commandRoutes(decorated)["/v0"]); got != 1 {
		t.Errorf("decorated function has %d commands, want one", got)
	}
	r := pythonReport(t, map[string]string{"app.py": head + "    def later():\n        os.system(request.args['c'])\n    return 'ok'\n"})
	if got := len(commandRoutes(r)["/v0"]); got != 0 {
		t.Error("read the dormant body")
	}
	checkEntries(t, head+"    name = request.args['q']\n    def inner(a=name):\n        return a\n    name = 'public'\n    return '<b>' + inner()\n", "GET /v0 xss=raw")
}
