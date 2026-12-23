package langjs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// unreadFacts gives what the reader records about the last call with this text in a file, for
// an operation in the same file.
func unreadFacts(t *testing.T, files map[string]string, file, call, operation string) analysis.UnreadCall {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inv, err := testInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	set, selected, err := openJavaScriptSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer set.close()
	for _, name := range selected {
		if _, err := set.load(name); err != nil {
			t.Fatal(err)
		}
	}
	at := func(text string) analysis.Span {
		start := strings.LastIndex(files[file], text)
		return analysis.Span{File: file, StartByte: start, EndByte: start + len(text)}
	}
	u := analysis.CandidateUse{Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: analysis.UnreadCallGap, At: at(call)}}}}
	if operation != "" {
		u.Sink.Span = at(operation)
	}
	r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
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
	const check = "function check(v) {\n  return v; /*CHECK*/\n}\n"
	const strict = "function strict(v) {\n  throw 1; /*STRICT*/\n}\n"
	const ledger = "class Ledger {\n  touch(v) {\n    throw new Error(v); /*LEDGER*/\n  }\n}\n"
	long := strings.Repeat("  a() {}\n", 60)
	const exported = "module.exports = { Ledger };\n"
	const both = "module.exports = { check, strict };\n"
	for _, tt := range []struct {
		name, file, head, call string
		files                  map[string]string
		want                   string
	}{
		{"function of the file", "a.js", check, "check(name)", nil, "CHECK"},
		{"value of the file", "a.js", "const check = (v) => {\n  throw 1; /*VALUE*/\n};", "check(name)", nil, "const check = (v) => {\n  throw 1; /*VALUE*/"},
		{"imported function", "a.ts", "import { check } from './b';", "check(name)", map[string]string{"b.ts": "export " + check}, "CHECK"},
		{"renamed import", "a.js", "import { strict as check } from './b';", "check(name)", map[string]string{"b.js": "export " + check + "export " + strict}, "STRICT"},
		{"renamed require", "a.js", "const { strict: check } = require('./b');", "check(name)", map[string]string{"b.js": check + strict + both}, "STRICT"},
		{"member of exports", "a.js", "const { check } = require('./b');", "check(name)", map[string]string{"b.js": "exports.check = (v) => {\n  throw 1; /*MEMBER*/\n};\n"}, "MEMBER"},
		{"import from the folder of the file", "web/a.js", "const { check } = require('./b');", "check(name)", map[string]string{"admin/b.js": check + "module.exports = { check };\n", "web/b.js": strict + "exports.check = strict;\n"}, "STRICT"},
		{"whole module", "a.js", "const check = require('./lib/b');", "check(name)", map[string]string{"lib/b.js": check + "module.exports = check;\n"}, "CHECK"},
		{"function of an imported file", "a.js", "const links = require('./b');", "links.check(name)", map[string]string{"b.js": check + strict + both}, "CHECK"},
		{"object of the file", "a.js", "const { Ledger } = require('./b');\nconst ledger = new Ledger();", "ledger.touch(name)", map[string]string{"b.js": ledger + "module.exports = { Ledger };\n"}, "LEDGER"},
		{"object constructed in the call", "a.js", "const { Ledger } = require('./b');", "new Ledger(1).touch(name)", map[string]string{"b.js": ledger + "module.exports = { Ledger };\n"}, "LEDGER"},
		{"object of an imported file", "a.js", "const ledger = require('./b');", "ledger.touch(name)", map[string]string{"b.js": ledger + "module.exports = new Ledger();\n"}, "LEDGER"},

		{"late method of a long class", "a.js", "const { Ledger } = require('./b');\nconst ledger = new Ledger();", "ledger.touch(name)", map[string]string{"b.js": "class Ledger {\n" + long + "  touch(v) {\n    throw 1; /*LATE*/\n  }\n}\n" + exported}, "  touch(v) {\n    throw 1; /*LATE*/\n  }"},
		{"two exports", "a.js", "const { check } = require('./b');", "check(name)", map[string]string{"b.js": check + strict + "exports.check = check;\nmodule.exports.strict = strict;\n"}, "CHECK"},

		{"function over the limit", "a.js", "function check(v) {\n" + long + "}", "check(name)", nil, ""},
		{"object that is passed on", "a.js", ledger + "const ledger = new Ledger();\nObject.assign(ledger, { touch: strict });", "ledger.touch(name)", nil, ""},
		{"object with another name", "a.js", ledger + "const ledger = new Ledger();\nconst l = ledger;\nl.touch = strict;", "ledger.touch(name)", nil, ""},
		{"prototype that is passed on", "a.js", ledger + "Object.assign(Ledger.prototype, { touch: strict });\nconst ledger = new Ledger();", "ledger.touch(name)", nil, ""},
		{"imported prototype that is passed on", "a.js", "const b = require('./b');\nObject.assign(b.Ledger.prototype, { touch: strict });\nconst ledger = new b.Ledger();", "ledger.touch(name)", map[string]string{"b.js": ledger + exported}, ""},
		{"prototype that is passed on beside the class", "a.js", "const { Ledger } = require('./b');\nconst ledger = new Ledger();", "ledger.touch(name)", map[string]string{"b.js": ledger + "patch(Ledger.prototype);\n" + exported}, ""},
		{"class that is passed on", "a.js", "const { Ledger } = require('./b');\npatch(Ledger);\nconst ledger = new Ledger();", "ledger.touch(name)", map[string]string{"b.js": ledger + exported}, ""},
		{"exports that are passed on", "a.js", "const { check } = require('./b');", "check(name)", map[string]string{"b.js": check + "exports.check = check;\nObject.assign(exports, { check: strict });\n"}, ""},
		{"exports with another name", "a.js", "const { check } = require('./b');", "check(name)", map[string]string{"b.js": check + "exports.check = check;\nconst e = exports; e.check = strict;\n"}, ""},
		{"exports by their text", "a.js", "const { check } = require('./b');", "check(name)", map[string]string{"b.js": check + "exports.check = check;\nmodule['exports'].check = strict;\n"}, ""},
		{"package of the same name", "a.js", "const check = require('check');", "check(name)", map[string]string{"check.js": check + "module.exports = check;\n"}, ""},
		{"not exported", "a.js", "const { check } = require('./b');", "check(name)", map[string]string{"b.js": check + "module.exports = {};\n"}, ""},
		{"export that is written twice", "a.js", "const { check } = require('./b');", "check(name)", map[string]string{"b.js": check + "exports.check = check;\nif (process.env.OFF) { exports.check = other; }\n"}, ""},
		{"function that is assigned again", "a.js", "import { check } from './b';", "check(name)", map[string]string{"b.js": "export " + check + "check = other;\n"}, ""},
		{"parameter of the same name", "a.js", check + "function run(name, check) {", "check(name)", nil, ""},
		{"object with two assignments", "a.js", ledger + "let ledger = new Ledger();\nledger = other();", "ledger.touch(name)", nil, ""},
		{"object with a default", "a.js", ledger + "const { ledger = new Ledger() } = options;", "ledger.touch(name)", nil, ""},
		{"element of a list", "a.js", ledger + "const [ledger] = new Ledger();", "ledger.touch(name)", nil, ""},
		{"method of a parent class", "a.js", "class Ledger extends Base {}\nconst ledger = new Ledger();", "ledger.touch(name)", nil, ""},
		{"method that is replaced", "a.js", ledger + "const ledger = new Ledger();\nledger.touch = other;", "ledger.touch(name)", nil, ""},
		{"method of the class itself", "a.js", "class Ledger {\n  static touch(v) {\n    return v;\n  }\n}\nconst ledger = new Ledger();", "ledger.touch(name)", nil, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			end := ";\n"
			if strings.HasSuffix(tt.head, "{") {
				end = ";\n}\n"
			}
			files := map[string]string{tt.file: tt.head + "\n" + tt.call + end}
			for name, text := range tt.files {
				files[name] = text
			}
			got := unreadFacts(t, files, tt.file, tt.call, "")
			switch {
			case !got.ResultUnused:
				t.Error("the call is a statement of its own")
			case tt.want == "" && got.Definition != nil:
				t.Errorf("shows %q", got.Definition.Text)
			case tt.want != "" && (got.Definition == nil || !strings.Contains(got.Definition.Text, tt.want) || strings.Contains(got.Definition.ModelText, "/*")):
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
		src, call        string
		unused, receives bool
	}{
		{"check(x);", "check(x)", true, false},
		{"async () => { await check(x); }", "check(x)", true, false},
		{"if (a) { check(x) }", "check(x)", true, false},
		{"const p = `${check(x)}`;", "check(x)", false, false},
		{"const p = `a/${\ncheck(x)\n}/b`;", "check(x)", false, false},
		{"const f = x =>\n  check(x)\n", "check(x)", false, false},
		{"const s = a ||\n  check(x)\n", "check(x)", false, false},
		{"check(x)\n  .done()\n", "check(x)", false, false},
		{"check(run(x));", "check(run(x))", true, true},
		{"check({ a: ['a' + run(x)] });", "check({ a: ['a' + run(x)] })", true, true},
		{"run(x).check(x);", "run(x).check(x)", true, true},
		{"check(x, () => { run(x); });", "check(x, () => { run(x); })", true, false},
		{"check(x, () => run(x));", "check(x, () => run(x))", true, false},
		{"check(x, function () { return run(x); });", "check(x, function () { return run(x); })", true, false},
		{"check({ next() { run(x); } });", "check({ next() { run(x); } })", true, false},
	} {
		operation := ""
		if strings.Contains(tt.src, "run(x)") {
			operation = "run(x)"
		}
		got := unreadFacts(t, map[string]string{"a.js": tt.src}, "a.js", tt.call, operation)
		if got.ResultUnused != tt.unused || (len(got.Receives) == 1) != tt.receives {
			t.Errorf("%q: %+v", tt.src, got)
		}
	}
}
