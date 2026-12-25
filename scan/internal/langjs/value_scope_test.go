package langjs

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestValueUsesWithEntry checks that a scan of one entry collects the uses of every file
// of the project, as a whole scan does, and lists a file that it cannot read.
func TestValueUsesWithEntry(t *testing.T) {
	inv := valueFixture(t, map[string]string{
		"lib.js":  "export function helper(req) {}\n",
		"app.js":  "import { helper } from './lib';\nimport { bus } from 'hub';\nbus.use(helper);\n",
		"far.js":  "import { helper } from './lib';\nimport { queue } from 'hub';\nqueue.consume('jobs', helper);\n",
		"bad.js":  "function broken( {\n",
		"more.js": "const { helper } = require('./lib');\nconst hub = require('hub');\nhub.use(require('./lib').helper);\n",
	})
	_, whole, err := RunWithValueUses(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Run(inv, "app.js", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	report, one, err := RunWithValueUses(inv, "app.js", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"function@1 value 3 to call by bus?", "function@1 value 3 to call by hub", "function@1 value 3 to call by queue?"}
	if got := renderValueUses(one); !slices.Equal(got, want) || !slices.Equal(renderValueUses(whole), want) {
		t.Errorf("uses with the entry\n%s\nwhole\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(renderValueUses(whole), "\n"), strings.Join(want, "\n"))
	}
	if !slices.Equal(one.FilesUnread, []string{"bad.js"}) || one.UnreadWhy["bad.js"] != parse.UnreadSyntax {
		t.Errorf("files unread %v %v, want bad.js as %s", one.FilesUnread, one.UnreadWhy, parse.UnreadSyntax)
	}
	a, _ := json.Marshal(plain)
	b, _ := json.Marshal(report)
	if string(a) != string(b) {
		t.Errorf("the report of the entry changed with the collection")
	}
}

// TestValueUsesOutOfScope checks the one rule of the scope: the collection follows the
// report. A file of tests in which the report has no entry is not read and is listed with
// its own reason; the file that --entry names is read, also when its path is that of a
// test. A file that the configuration of its own project excludes is read by no reader:
// it is listed as out of scope, is not walked and gives no definition. Neither is a file
// in which a use may be hidden. A file that cannot be read keeps its own reason.
func TestValueUsesOutOfScope(t *testing.T) {
	root := nextRepo(t, map[string]string{
		"tsconfig.json":      `{"exclude": ["node_modules", "docs", "tests"]}`,
		"lib/hub.ts":         "export function helper(req) {}\nexport const bus = { use(f) {} };\n",
		"app/api/a/route.ts": "import { bus, helper } from '../../../lib/hub';\nimport { sample } from '../../../docs/sample';\nimport { fake } from '../../../lib/hub.test';\nbus.use(helper);\nbus.use(sample);\nbus.use(fake);\nexport async function GET() { return new Response('x'); }\n",
		"lib/far.ts":         "import { bus, helper } from './hub';\nbus.use(helper);\n",
		"docs/sample.ts":     "import { bus, helper } from '../lib/hub';\nexport function sample(req) {}\nbus.use(helper);\n",
		"tests/unit.ts":      "import { bus, helper } from '../lib/hub';\nbus.use(helper);\n",
		"lib/hub.test.ts":    "import { bus, helper } from './hub';\nexport function fake(req) {}\nbus.use(helper);\n",
		"lib/__mocks__/m.ts": "import { bus, helper } from '../hub';\nbus.use(helper);\n",
		"lib/bad.ts":         "function broken( {\n",
	})
	inv, err := testInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	render := func(uses parse.ValueUses) []string {
		out := []string{}
		for _, u := range uses.Uses {
			out = append(out, fmt.Sprintf("%s:%d at %s:%d", u.Definition.File, u.Definition.StartLine, u.Line.File, u.Line.StartLine))
		}
		for _, f := range uses.FilesUnread {
			out = append(out, "unread "+f+" "+uses.UnreadWhy[f])
		}
		slices.Sort(out)
		return out
	}
	// The report has no entry in a file of tests here, so none is read: their lines are
	// gone and each is listed. A line of the application still names the definition that a
	// test gives it. The files that the project excludes give no line and no definition; a
	// file that is both excluded and a test is out of scope.
	for _, tc := range []struct {
		entries []string
		want    []string
	}{
		{[]string{"", "app/api/a/route.ts"}, []string{
			"lib/hub.test.ts:2 at app/api/a/route.ts:6",
			"lib/hub.ts:1 at app/api/a/route.ts:4",
			"lib/hub.ts:1 at lib/far.ts:2",
			"lib/hub.ts:2 at lib/hub.ts:2", // the method written in the object literal
			"unread docs/sample.ts out_of_scope",
			"unread lib/__mocks__/m.ts test_without_entry",
			"unread lib/bad.ts syntax_error",
			"unread lib/hub.test.ts test_without_entry",
			"unread tests/unit.ts out_of_scope",
		}},
		// The file of tests that --entry names is read by the report, so the collection
		// reads it. The other file of tests stays unread.
		{[]string{"lib/hub.test.ts"}, []string{
			"lib/hub.test.ts:2 at app/api/a/route.ts:6",
			"lib/hub.ts:1 at app/api/a/route.ts:4",
			"lib/hub.ts:1 at lib/far.ts:2",
			"lib/hub.ts:1 at lib/hub.test.ts:3",
			"lib/hub.ts:2 at lib/hub.ts:2", // the method written in the object literal
			"unread docs/sample.ts out_of_scope",
			"unread lib/__mocks__/m.ts test_without_entry",
			"unread lib/bad.ts syntax_error",
			"unread tests/unit.ts out_of_scope",
		}},
		// The file that --entry names is read by the report, although the project excludes
		// it: the collection reads it too, with its definitions. Nothing else changes.
		{[]string{"docs/sample.ts"}, []string{
			"docs/sample.ts:2 at app/api/a/route.ts:5",
			"lib/hub.test.ts:2 at app/api/a/route.ts:6",
			"lib/hub.ts:1 at app/api/a/route.ts:4",
			"lib/hub.ts:1 at docs/sample.ts:3",
			"lib/hub.ts:1 at lib/far.ts:2",
			"lib/hub.ts:2 at lib/hub.ts:2", // the method written in the object literal
			"unread lib/__mocks__/m.ts test_without_entry",
			"unread lib/bad.ts syntax_error",
			"unread lib/hub.test.ts test_without_entry",
			"unread tests/unit.ts out_of_scope",
		}},
	} {
		for _, entry := range tc.entries {
			_, uses, err := RunWithValueUses(inv, entry, nil, parse.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got := render(uses); !slices.Equal(got, tc.want) {
				t.Errorf("entry %q:\n%s\nwant\n%s", entry, strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
			if got := uses.FilesHidingUsesOf("app/api/a/route.ts", "lib/hub.ts"); !slices.Equal(got, []string{"lib/bad.ts"}) {
				t.Errorf("entry %q: files hiding uses of the application %v, want [lib/bad.ts]", entry, got)
			}
		}
	}
}

// TestValueUsesFollowReport checks that a file in which the report has an entry is read
// by the collection, in a whole scan and in a scan of that file: a file of tests, and a
// file that the project excludes and --entry names. The report of a scan of another entry
// has no entry in the file of tests, so that scan does not read it.
func TestValueUsesFollowReport(t *testing.T) {
	app := "import express from 'express';\nconst app = express();\nfunction fake(req, res) {}\napp.get('/y', fake);\n"
	root := nextRepo(t, map[string]string{
		"tsconfig.json":      `{"exclude": ["node_modules", "docs"]}`,
		"app/api/a/route.ts": "export async function GET() { return new Response('x'); }\n",
		"lib/hub.test.ts":    app,
		"docs/sample.ts":     app,
	})
	inv, err := testInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		entry, file string
		unread, why string
	}{
		{"", "lib/hub.test.ts", "docs/sample.ts", parse.UnreadOutOfScope},
		{"lib/hub.test.ts", "lib/hub.test.ts", "docs/sample.ts", parse.UnreadOutOfScope},
		{"docs/sample.ts", "docs/sample.ts", "lib/hub.test.ts", parse.UnreadTestWithoutEntry},
	} {
		report, uses, err := RunWithValueUses(inv, tc.entry, nil, parse.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File == tc.file }) {
			t.Fatalf("entry %q: the report has no entry in %s", tc.entry, tc.file)
		}
		found := false
		for _, u := range uses.Uses {
			found = found || u.Line.File == tc.file && u.Line.StartLine == 4 && u.Definition.StartLine == 3 && u.Receiver == "app" && u.HandedTo == parse.HandedCall
		}
		if !found {
			t.Errorf("entry %q: no use of fake at %s:4 in %s", tc.entry, tc.file, strings.Join(renderValueUses(uses), ", "))
		}
		if !slices.Equal(uses.FilesUnread, []string{tc.unread}) || uses.UnreadWhy[tc.unread] != tc.why {
			t.Errorf("entry %q: files unread %v %v, want %s as %s", tc.entry, uses.FilesUnread, uses.UnreadWhy, tc.unread, tc.why)
		}
		// The unread file is of another kind than the file of the entry (an excluded file
		// beside an entry in a test, a test beside an entry in an excluded file), so it
		// hides nothing from that entry, and nothing from the application.
		if got := uses.FilesHidingUsesOf(tc.file); len(got) != 0 {
			t.Errorf("entry %q: files hiding uses of %s %v, want none", tc.entry, tc.file, got)
		}
		if got := uses.FilesHidingUsesOf("app/api/a/route.ts"); len(got) != 0 {
			t.Errorf("entry %q: files hiding uses of the application %v, want none", tc.entry, got)
		}
	}
}

// TestValueUsesEntryInExcludedFile checks the rule for a scan of one entry that lies in a
// folder that the project excludes. The report reads the entry and the handler's file
// beside it; the collection reads the entry alone, so the line in the handler's file that
// hands the handler on is not collected. For that entry and for a definition in that
// file, the excluded file is one that hides a use, as a test without an entry is for an
// entry in a file of tests. For the application it is not, and in a whole scan no record
// lies in such a file. The second row has the excluded folder be the folder of the tests.
func TestValueUsesEntryInExcludedFile(t *testing.T) {
	for _, dir := range []string{"legacy", "tests"} {
		root := nextRepo(t, map[string]string{
			"tsconfig.json":      `{"exclude": ["node_modules", "` + dir + `"]}`,
			"app/api/a/route.ts": "export async function GET() { return new Response('x'); }\n",
			"lib/wrap.ts":        "export function wrap(f) { return f; }\n",
			dir + "/server.ts":   "import express from 'express';\nimport { show } from './handlers';\nconst router = express.Router();\nrouter.get('/y', show);\n",
			dir + "/handlers.ts": "import { wrap } from '../lib/wrap';\nexport function show(req, res) {}\nexport const other = wrap(show);\n",
		})
		inv, err := testInventory(root)
		if err != nil {
			t.Fatal(err)
		}
		server, handlers := dir+"/server.ts", dir+"/handlers.ts"
		report, uses, err := RunWithValueUses(inv, server, nil, parse.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File == server }) {
			t.Fatalf("%s: the report has no entry in %s", dir, server)
		}
		if slices.ContainsFunc(uses.Uses, func(u parse.ValueUse) bool { return u.Line.File == handlers }) {
			t.Errorf("%s: uses %v, want no line of the excluded %s", dir, renderValueUses(uses), handlers)
		}
		if !slices.Equal(uses.FilesUnread, []string{handlers}) || uses.UnreadWhy[handlers] != parse.UnreadOutOfScope {
			t.Fatalf("%s: files unread %v %v, want %s as %s", dir, uses.FilesUnread, uses.UnreadWhy, handlers, parse.UnreadOutOfScope)
		}
		for _, file := range []string{server, handlers} {
			if got := uses.FilesHidingUsesOf(file); !slices.Equal(got, []string{handlers}) {
				t.Errorf("%s: files hiding uses of %s %v, want [%s]", dir, file, got, handlers)
			}
		}
		if got := uses.FilesHidingUsesOf("app/api/a/route.ts", "lib/wrap.ts"); len(got) != 0 {
			t.Errorf("%s: files hiding uses of the application %v, want none", dir, got)
		}
		_, whole, err := RunWithValueUses(inv, "", nil, parse.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if got := whole.FilesHidingUsesOf("app/api/a/route.ts", "lib/wrap.ts"); len(got) != 0 || whole.UnreadWhy[server] != parse.UnreadOutOfScope || whole.UnreadWhy[handlers] != parse.UnreadOutOfScope {
			t.Errorf("%s, whole scan: files hiding uses of the application %v, reasons %v, want none and both files out of scope", dir, got, whole.UnreadWhy)
		}
	}
}

// TestValueUsesTestWithoutEntry checks the limit of the scope: a route in a file of tests
// makes that file a part of the application for the report, and no other file of tests.
// A registration for that route in a second file of tests without an entry is not read.
// The file is listed with its reason. It hides no use of the application, and it does
// hide one of the route in the file of tests.
func TestValueUsesTestWithoutEntry(t *testing.T) {
	inv := valueFixture(t, map[string]string{
		"lib.ts":         "export function helper() {}\n",
		"tests/app.ts":   "import express from 'express';\nexport const app = express();\nexport function guard(req, res, next) {}\nfunction show(req, res) {}\napp.get('/y', show);\n",
		"tests/setup.ts": "import { app, guard } from './app';\napp.use(guard);\n",
	})
	report, uses, err := RunWithValueUses(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) == 0 || slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File != "tests/app.ts" }) {
		t.Fatalf("entries %+v, want those of tests/app.ts only", report.Entries)
	}
	if got, want := renderValueUses(uses), []string{"function@4 value 5 to call by app"}; !slices.Equal(got, want) {
		t.Errorf("uses %v, want %v: the registration of guard is in a test without an entry", got, want)
	}
	if !slices.Equal(uses.FilesUnread, []string{"tests/setup.ts"}) || uses.UnreadWhy["tests/setup.ts"] != parse.UnreadTestWithoutEntry {
		t.Errorf("files unread %v %v, want tests/setup.ts as %s", uses.FilesUnread, uses.UnreadWhy, parse.UnreadTestWithoutEntry)
	}
	if got := uses.FilesHidingUsesOf("lib.ts"); len(got) != 0 {
		t.Errorf("files hiding uses of the application %v, want none", got)
	}
	if got := uses.FilesHidingUsesOf("tests/app.ts"); !slices.Equal(got, []string{"tests/setup.ts"}) {
		t.Errorf("files hiding uses of the route in tests/app.ts %v, want [tests/setup.ts]", got)
	}
}

// TestValueUsesHandlerInUnreadTest checks the rule for a route in a file of tests whose
// handler is defined in a second file of tests. The report has its entry in the first
// file only, so the handler's own file is not read: the line there that hands the handler
// on is not collected. For that route, and for a definition in that file, the unread file
// is one that hides a use. For the application it is not.
func TestValueUsesHandlerInUnreadTest(t *testing.T) {
	inv := valueFixture(t, map[string]string{
		"lib.ts":            "export function wrap(f) { return f; }\n",
		"tests/routes.ts":   "import express from 'express';\nimport { show } from './handlers';\nconst router = express.Router();\nrouter.get('/y', show);\n",
		"tests/handlers.ts": "import { wrap } from '../lib';\nexport function show(req, res) {}\nexport const other = wrap(show);\n",
	})
	report, uses, err := RunWithValueUses(inv, "", nil, parse.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) == 0 || slices.ContainsFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Location.Span.File != "tests/routes.ts" }) {
		t.Fatalf("entries %+v, want those of tests/routes.ts only", report.Entries)
	}
	// The line of the route resolves to the handler in the unread file. The line there
	// that hands the handler on is not collected.
	if len(uses.Uses) != 1 || uses.Uses[0].Definition.File != "tests/handlers.ts" || uses.Uses[0].Definition.StartLine != 2 || uses.Uses[0].Line.File != "tests/routes.ts" || uses.Uses[0].Line.StartLine != 4 {
		t.Errorf("uses %v, want the one line of tests/routes.ts:4 for show of tests/handlers.ts:2", renderValueUses(uses))
	}
	if !slices.Equal(uses.FilesUnread, []string{"tests/handlers.ts"}) || uses.UnreadWhy["tests/handlers.ts"] != parse.UnreadTestWithoutEntry {
		t.Fatalf("files unread %v %v, want tests/handlers.ts as %s", uses.FilesUnread, uses.UnreadWhy, parse.UnreadTestWithoutEntry)
	}
	for _, file := range []string{"tests/routes.ts", "tests/handlers.ts"} {
		if got := uses.FilesHidingUsesOf(file); !slices.Equal(got, []string{"tests/handlers.ts"}) {
			t.Errorf("files hiding uses of %s %v, want [tests/handlers.ts]", file, got)
		}
	}
	if got := uses.FilesHidingUsesOf("lib.ts"); len(got) != 0 {
		t.Errorf("files hiding uses of the application %v, want none", got)
	}
}

// TestValueUsesHookFailure checks that a failure of the collection at a place leaves the
// file unread and does not stop the collection.
func TestValueUsesHookFailure(t *testing.T) {
	set, selected, err := openJavaScriptSet(valueFixture(t, map[string]string{"app.js": "function show(req) {}\nbus.use(show);\nclass A {}\n"}))
	if err != nil {
		t.Fatal(err)
	}
	defer set.close()
	set.valueUses = &jsValueUses{names: map[string]bool{}}
	m, err := set.load(selected[0])
	if err != nil {
		t.Fatal(err)
	}
	x := &rootSearch{set: set} // no tables: each reading fails
	x.noteValue(originRef{m: m, n: m.identifiers("show")[1]})
	x.noteClassMarks(m, nil)
	x.noteInline(m, nil)
	if uses := set.valueUses.uses; !slices.Equal(uses.FilesUnread, []string{"app.js"}) || uses.UnreadWhy["app.js"] != parse.UnreadFailed {
		t.Errorf("unread %v %v, want app.js as %s", uses.FilesUnread, uses.UnreadWhy, parse.UnreadFailed)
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
		"c.js":  "function go(x) {}\nmodule.exports = { go };\nexports.again = go;\n",
		"d.js":  "import * as helpers from './helpers';\nconst mine = require('./helpers').show;\nconst { show: other } = require('./helpers');\nmine(1);\n",
		"e.jsx": "export function Panel() { return null; }\nfunction page() { return <Panel />; }\nfunction both() { return <Panel></Panel>; }\n",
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
