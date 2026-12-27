package langpy

import "testing"

func TestPythonDecoratorPaths(t *testing.T) {
	const file = aroundFlask + "P = '/file'\n"
	const page = "    def show():\n        return '<p>' + request.args['q']\n"
	for _, tc := range []struct{ name, params, before, path, after string }{
		{"parameter", "P", "", "P + '/x'", ""},
		{"environment", "P", "", "P + '/x'", "wire(os.environ['P'])\n"},
		{"direct", "P", "", "P", ""},
		{"formatted", "P", "", "f'{P}/x'", ""},
		{"local", "", "    P = read()\n", "P + '/x'", ""},
		{"import", "", "    from m import P\n", "P + '/x'", ""},
		{"annotation", "", "    P: str\n", "P + '/x'", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := file + "def wire(" + tc.params + "):\n" + tc.before + "    @app.get(" + tc.path + ")\n" + page + tc.after
			r := checkEntries(t, source)
			if !gapKind(r.Gaps, "dynamic_path") {
				t.Error("missing dynamic path gap")
			}
		})
	}
	nested := "def outer(P):\n    def wire():\n        @app.get(P + '/x')\n        def show():\n            return '<p>' + request.args['q']\n"
	if r := checkEntries(t, file+nested); !gapKind(r.Gaps, "dynamic_path") {
		t.Error("outer binding lacks path gap")
	}
	checkEntries(t, file+"def wire():\n    @app.get(P + '/x')\n    def show(P):\n        return '<p>' + request.args['q']\n", "GET /file/x xss=raw")
	const wire = "def wire(P):\n    @app.get(P + '/x')\n" + page
	if r := checkEntries(t, file+wire+"wire('/actual')\n", "GET /actual/x xss=raw"); gapKind(r.Gaps, "dynamic_path") {
		t.Error("known path retained an unresolved gap")
	}
	checkEntries(t, file+"def wire():\n    @app.get(P + '/x')\n"+page, "GET /file/x xss=raw")
	checkEntries(t, file+"def wire():\n    global P\n    @app.get(P + '/x')\n"+page, "GET /file/x xss=raw")
	checkEntries(t, file+"def wire(P):\n    @app.get('/fixed')\n"+page, "GET /fixed xss=raw")

	// A class does not supply unqualified names in the body of a method.
	const method = "    def wire(self):\n        @app.get(P + '/x')\n        def show():\n            return '<p>' + request.args['q']\n"
	checkEntries(t, file+"class Service:\n    def P(self): pass\n"+method, "GET /file/x xss=raw")
	// As on stage, a class assignment makes the static value uncertain.
	if r := checkEntries(t, file+"class Service:\n    P = '/other'\n"+method); !gapKind(r.Gaps, "dynamic_path") {
		t.Error("missing gap for uncertain class assignment")
	}
	r := checkEntries(t, file+"def wire(P):\n    @custom.get(P + '/x')\n"+page)
	if !gapKind(r.Gaps, "dynamic_path") {
		t.Error("unrecognized registration lost its path without a gap")
	}
}

func TestPythonDecoratorPathsClass(t *testing.T) {
	const head = aroundFlask + "P = '/file'\nclass Service:\n"
	const show = "    @custom.get(P + '/x')\n    def show(self):\n        return '<p>' + request.args['q']\n"
	const other = "    def P(self): pass\n"
	checkEntries(t, head+show+other, "GET /file/x xss=raw")
	checkEntries(t, head+"    P: str\n"+show, "GET /file/x xss=raw")
	if r := checkEntries(t, head+other+show); !gapKind(r.Gaps, "dynamic_path") {
		t.Error("a method already bound in the class did not hide the file")
	}
}
