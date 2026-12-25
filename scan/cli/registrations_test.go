package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/langjs"
	"github.com/zazzcode/zazzles/scan/internal/langphp"
	"github.com/zazzcode/zazzles/scan/internal/langpy"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// Step 06, registered functions (.zazz/specifications/report-shared-code-middleware/
// 06-middleware.md): the collector of registration rows. The rows are only listed for now
// (ZAZZLES_DEBUG_REGISTRATIONS); no report carries them.

// registrationRunners run one language with the collector.
var registrationRunners = map[string]func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error){
	"js": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langjs.RunWithRegistrations(inv, entry, nil, parse.Options{})
	},
	"py": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langpy.RunWithRegistrations(inv, entry, nil)
	},
	"php": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langphp.RunWithRegistrations(inv, entry, nil)
	},
}

// blindRow is a row as expected-rows.json of a blind fixture writes it, and as the test
// renders a row of the collector.
type blindRow struct {
	Line          string   `json:"line"`
	DefinedAt     string   `json:"defined_at"`
	Object        *string  `json:"object"`
	ObjectBoundAt *string  `json:"object_bound_at"`
	Tie           string   `json:"tie"`
	TiedEntries   []string `json:"tied_entries"`
	// TiedFunctionEntries are the tied function entries, matched by the place of their
	// definition (lead amendment C1).
	TiedFunctionEntries []struct {
		DefinedAt string `json:"defined_at"`
	} `json:"tied_function_entries,omitempty"`
	Limits []string `json:"limits"`
}

// blindObject is an object as expected-rows.json writes it.
type blindObject struct {
	Name          string  `json:"name"`
	Entries       int     `json:"entries"`
	HandedTo      *string `json:"handed_to"`
	PackageValues int     `json:"package_values"`
}

type blindExpected struct {
	Rows    []blindRow    `json:"rows"`
	NoRow   []blindRow    `json:"no_row"`
	Objects []blindObject `json:"objects"`
}

// renderBlindRow renders a row of the collector as a row of expected-rows.json. A line is
// the first line of the call or mark; a definition is its first line.
func renderBlindRow(r *analysis.AnalysisReport, row parse.RegistrationRow) string {
	at := func(s analysis.Span) string { return fmt.Sprintf("%s:%d", s.File, s.StartLine) }
	b := blindRow{Line: at(row.Line), Tie: row.Tie, Limits: slices.Clone(row.Limits), TiedEntries: []string{}}
	if row.Definition != nil {
		b.DefinedAt = at(*row.Definition)
	}
	if row.Object != "" {
		b.Object = &row.Object
		// object_bound_at is compared only for an object that the reader resolves.
		if row.ObjectAt != nil {
			s := at(*row.ObjectAt)
			b.ObjectBoundAt = &s
		}
	}
	for _, e := range row.Tied {
		b.TiedEntries = append(b.TiedEntries, blindEntryLabel(r, e))
	}
	return blindKey(b)
}

// blindEntryLabel names a tied entry as expected-rows.json does: a route by its path, a
// function entry as "function@<file>:<line>" of its definition.
func blindEntryLabel(r *analysis.AnalysisReport, e int) string {
	entry := r.Entries[e]
	if entry.Kind != analysis.FunctionEntryKind {
		return parse.EntryLabel(entry)
	}
	callables := map[string]analysis.Span{}
	for _, c := range r.Callables {
		callables[c.ID] = c.Definition.Span
	}
	for _, b := range r.DispatchBindings {
		if at, ok := callables[b.CallableID]; ok && b.EntryID == entry.ID {
			return fmt.Sprintf("function@%s:%d", at.File, at.StartLine)
		}
	}
	return "function@?"
}

func blindKey(b blindRow) string {
	b.TiedEntries = slices.Clone(b.TiedEntries)
	for _, f := range b.TiedFunctionEntries {
		b.TiedEntries = append(b.TiedEntries, "function@"+f.DefinedAt)
	}
	b.TiedFunctionEntries = nil
	if b.Limits == nil {
		b.Limits = []string{}
	}
	if slices.Contains(b.Limits, parse.LimitObjectUnresolved) {
		b.ObjectBoundAt = nil
	}
	slices.Sort(b.TiedEntries)
	slices.Sort(b.Limits)
	out, _ := json.Marshal(b)
	return string(out)
}

// knownDifferences is testdata/registrations/blind/known-differences.json: the
// differences between the expected rows and the collector, each with its clauses.
type knownDifferences struct {
	Clauses   map[string]string `json:"clauses"`
	Languages map[string]struct {
		Rows []struct {
			Difference string   `json:"difference"`
			Clauses    []string `json:"clauses"`
			Row        blindRow `json:"row"`
		} `json:"rows"`
		Objects []struct {
			Name            string `json:"name"`
			Entries         int    `json:"entries"`
			ExpectedEntries int    `json:"expected_entries"`
			// Difference, when set, is the whole difference of an object as the test writes
			// it ("extra object <name>", "object <name> handed_to <n>, package_values <n>").
			Difference string   `json:"difference"`
			Clauses    []string `json:"clauses"`
		} `json:"objects"`
	} `json:"languages"`
}

// TestRegistrationsBlindFixtures is 06.1: the three blind fixtures, written before the
// collector from section 0 alone and frozen, give their expected rows and objects. Each
// difference between them and the collector is listed, with the clause that explains it,
// in testdata/registrations/blind/known-differences.json; any other difference fails, and
// so does a listed one that no longer occurs.
func TestRegistrationsBlindFixtures(t *testing.T) {
	blind := filepath.Join("testdata", "registrations", "blind")
	var known knownDifferences
	data, err := os.ReadFile(filepath.Join(blind, "known-differences.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &known); err != nil {
		t.Fatal(err)
	}
	for _, language := range []string{"py", "js", "php"} {
		t.Run(language, func(t *testing.T) {
			dir := filepath.Join(blind, language)
			data, err := os.ReadFile(filepath.Join(dir, "expected-rows.json"))
			if err != nil {
				t.Fatal(err)
			}
			var want blindExpected
			if err := json.Unmarshal(data, &want); err != nil {
				t.Fatal(err)
			}
			r, got, err := registrationRunners[language](valueInventory(t, dir), "")
			if err != nil {
				t.Fatal(err)
			}
			var gotRows, wantRows []string
			for _, row := range got.Rows {
				gotRows = append(gotRows, renderBlindRow(r, row))
			}
			for _, row := range want.Rows {
				wantRows = append(wantRows, blindKey(row))
			}
			var differences []string
			for _, row := range wantRows {
				if !slices.Contains(gotRows, row) {
					differences = append(differences, "missing "+row)
				}
			}
			for _, row := range gotRows {
				if !slices.Contains(wantRows, row) {
					differences = append(differences, "extra "+row)
				}
			}
			gotObjects := map[string]parse.RegistrationObject{}
			for _, o := range got.Objects {
				gotObjects[o.Name] = o
			}
			for _, w := range want.Objects {
				o, ok := gotObjects[w.Name]
				switch {
				case !ok:
					differences = append(differences, "missing object "+w.Name)
				case len(o.Entries) != w.Entries:
					differences = append(differences, fmt.Sprintf("object %s entries %d, expected %d", w.Name, len(o.Entries), w.Entries))
				}
				if ok && ((len(o.HandedTo) > 0) != (w.HandedTo != nil) || o.PackageValues != w.PackageValues) {
					differences = append(differences, fmt.Sprintf("object %s handed_to %d, package_values %d", w.Name, len(o.HandedTo), o.PackageValues))
				}
				delete(gotObjects, w.Name)
			}
			for name := range gotObjects {
				differences = append(differences, "extra object "+name)
			}
			var listed []string
			for _, d := range known.Languages[language].Rows {
				for _, c := range d.Clauses {
					if known.Clauses[c] == "" {
						t.Errorf("%s: clause %s is not written", d.Row.Line, c)
					}
				}
				listed = append(listed, d.Difference+" "+blindKey(d.Row))
			}
			for _, d := range known.Languages[language].Objects {
				for _, c := range d.Clauses {
					if known.Clauses[c] == "" {
						t.Errorf("object %s: clause %s is not written", d.Name, c)
					}
				}
				if d.Difference != "" {
					listed = append(listed, d.Difference)
					continue
				}
				listed = append(listed, fmt.Sprintf("object %s entries %d, expected %d", d.Name, d.Entries, d.ExpectedEntries))
			}
			slices.Sort(differences)
			slices.Sort(listed)
			if !slices.Equal(differences, listed) {
				t.Errorf("differences that known-differences.json does not list:\n%s\nlisted that no longer occur:\n%s",
					strings.Join(without(differences, listed), "\n"), strings.Join(without(listed, differences), "\n"))
			}
			for _, w := range want.NoRow {
				for _, row := range got.Rows {
					if at := fmt.Sprintf("%s:%d", row.Line.File, row.Line.StartLine); at == w.Line && !slices.ContainsFunc(listed, func(l string) bool { return strings.Contains(l, `"line":"`+at+`"`) }) {
						t.Errorf("no row expected at %s", w.Line)
					}
				}
			}
		})
	}
}

// without returns the items of a that b does not hold.
func without(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}

// registrationsOf runs one language with the collector on files written to a new folder.
func registrationsOf(t *testing.T, language string, files map[string]string) (*analysis.AnalysisReport, parse.Registrations) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, g, err := registrationRunners[language](valueInventory(t, dir), "")
	if err != nil {
		t.Fatal(err)
	}
	return r, g
}

// renderRegistrationRows writes each row as "<file>:<line> <kind>@<file>:<line> [result]
// <object>|- <tie> [<entries>] [<limits>]".
func renderRegistrationRows(r *analysis.AnalysisReport, g parse.Registrations) []string {
	out := []string{}
	for _, row := range g.Rows {
		s := fmt.Sprintf("%s:%d ", row.Line.File, row.Line.StartLine)
		if row.Definition != nil {
			s += fmt.Sprintf("%s@%s:%d", row.DefinitionKind, row.Definition.File, row.Definition.StartLine)
		} else {
			s += "-"
		}
		if row.ResultHanded {
			s += " result"
		}
		object := "-"
		if row.Object != "" {
			object = row.Object
		}
		var labels []string
		for _, e := range row.Tied {
			labels = append(labels, parse.EntryLabel(r.Entries[e]))
		}
		slices.Sort(labels)
		s += fmt.Sprintf(" %s %s %v", object, row.Tie, labels)
		if len(row.Limits) > 0 {
			s += fmt.Sprintf(" %v", row.Limits)
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestRegistrationCollectorNamesNothing is 06.8: the collector and the files of the
// collection name no framework, queue or library. The list is the one of
// TestValueUsesNameNothing (328 A.4): the packages that the fixtures of the readers import
// and the frameworks that the readers record.
func TestRegistrationCollectorNamesNothing(t *testing.T) {
	files := []string{"../internal/parse/registrations.go", "../internal/parse/registration_candidates.go", "../internal/analysis/registration_candidates.go", "../internal/langjs/registrations.go", "../internal/langpy/registrations.go", "../internal/langphp/registrations.go",
		"../internal/parse/value_uses.go", "../internal/langjs/value_uses.go", "../internal/langpy/value_uses.go", "../internal/langphp/value_uses.go"}
	names := packageNamesOfFixtures(t)
	for name := range readerFrameworks(t) {
		names[name] = true
	}
	if len(names) < 20 {
		t.Fatalf("only %d names: the fixtures were not read", len(names))
	}
	word := regexp.MustCompile(`[A-Za-z][A-Za-z0-9_-]*`)
	for _, file := range collectorSources(t, files) {
		for _, text := range textsAndComments(t, file) {
			for _, w := range word.FindAllString(text, -1) {
				if names[strings.ToLower(w)] {
					t.Errorf("%s names %q: %q", file, w, text)
				}
			}
		}
	}
}

// registrationCase is one small application and the rows it gives, as
// renderRegistrationRows writes them.
type registrationCase struct {
	language string
	files    map[string]string
	want     []string
}

func checkRegistrationCases(t *testing.T, cases map[string]registrationCase) {
	t.Helper()
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, c.language, c.files)
			got := renderRegistrationRows(r, g)
			want := slices.Clone(c.want)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got\n%s\nwant\n%s\nmissing %q\nextra %q", strings.Join(got, "\n"), strings.Join(want, "\n"), without(want, got), without(got, want))
			}
		})
	}
}

// TestRegistrationLines is 06.2 for the lines, in each language: a called factory (its
// result handed over) and a call whose result is not handed, an inline function, a mark
// through an object, a base class, a full name in a list of strings and an equal word that
// is no full name, a file that is no program (PHP), an entry's own handler at its
// registration (also with two registrations, and also handed to the object), an inline
// callback inside an inline handler, a value handed over inside a setup function and inside
// a function entry that is a setup function, a marked controller class with two routes and
// a guard named in its marks, and two function entries on one object beside a definition
// that is no entry. Each line that gives no row is in the sources and absent from want. The
// base class with no handler and the setup function that no call hands an object give no
// row since the 06 revision (V8: no positive sign; TestRegistrationPositiveSign counts them).
func TestRegistrationLines(t *testing.T) {
	checkRegistrationCases(t, map[string]registrationCase{
		"python": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline
from auth import check_token, limit, Base, audit, list_a, plain, fa, fb

bus = Pipeline()
events = Pipeline()


@bus.before
def check2(req):
    return req


bus.use(limit(10))
limit(5)
bus.use(lambda req: req)
bus.route("/a", list_a)
bus.route("/b", list_a)
bus.before(list_a)
bus.route("/c", lambda req: bus.use(lambda r: r))
MIDDLEWARE = ["auth.check_token", "check_token"]
events.on(fa)
events.on(fb)
events.on(plain)


class Custom(Base):
    pass


def setup(app):
    app.use(audit)


def make_app(cmd):
    app = Pipeline()
    app.use(check_token)
    app.route("/inner", list_a)
    os.system(cmd)
`,
			"auth.py": `import os


def check_token(req):
    return req


def limit(n):
    return lambda req: req


class Base:
    pass


def audit(req):
    return req


def list_a(req):
    os.system(req.args["x"])


def plain(e):
    return e


def fa(e):
    os.system(e.x)


def fb(e):
    os.system(e.y)
`,
		}, []string{
			"app.py:14 function@auth.py:8 result bus same object [/a /b /c]",
			"app.py:16 inline@app.py:16 bus same object [/a /b /c]",
			"app.py:21 function@auth.py:4 - none []",
			"app.py:22 function@auth.py:28 events none []",
			"app.py:23 function@auth.py:32 events none []",
			"app.py:24 function@auth.py:24 events same object [function fa (auth.py:28) function fb (auth.py:32)]",
			"app.py:37 function@auth.py:4 app same object [/inner]",
			"app.py:9 function@app.py:10 bus same object [/a /b /c]",
		}},
		"javascript": {"js", map[string]string{
			"app.js": `const express = require('express');
const { checkToken, limit, Base, audit, listA, plain, fa, fb } = require('./auth');
const app = express();
const events = new (require('events'))();

app.use(limit(10));
limit(5);
app.use((req, res, next) => next());
app.get('/a', listA);
app.get('/b', listA);
app.use(listA);
app.get('/c', (req, res) => { app.use((r, s, n) => n()); res.send('c'); });
events.on('x', fa);
events.on('y', fb);
events.on('z', plain);
app.use(checkToken);

class Custom extends Base {}

function setup(srv) {
  srv.use(audit);
}

module.exports = { Custom, setup };
`,
			"auth.js": `const { exec } = require('child_process');
function checkToken(req, res, next) { next(); }
function limit(n) { return (req, res, next) => next(); }
class Base {}
function audit(req, res, next) { next(); }
function listA(req, res) { exec(req.query.x); }
function plain(e) { return e; }
function fa(e) { exec(e.x); }
function fb(e) { exec(e.y); }
module.exports = { checkToken, limit, Base, audit, listA, plain, fa, fb };
`,
			"orders.controller.ts": `import { Controller, Get, UseGuards } from '@nestjs/common';
import { AuthGuard, RoleGuard } from './guards';

@Controller('orders')
@UseGuards(AuthGuard)
export class OrdersController {
  @Get('one')
  one() { return 1; }

  @Get('two')
  @UseGuards(RoleGuard)
  two() { return 2; }
}
`,
			"guards.ts": `export class AuthGuard { canActivate() { return true; } }
export class RoleGuard { canActivate() { return true; } }
`,
		}, []string{
			"app.js:13 function@auth.js:8 events none []",
			"app.js:14 function@auth.js:9 events none []",
			"app.js:15 function@auth.js:7 events same object [function fa (auth.js:8) function fb (auth.js:9)]",
			"app.js:16 function@auth.js:2 app same object [/a /b /c]",
			"app.js:6 function@auth.js:3 result app same object [/a /b /c]",
			"app.js:8 inline@app.js:8 app same object [/a /b /c]",
			"orders.controller.ts:11 class@guards.ts:2 - own line [/orders/two]",
			"orders.controller.ts:5 class@guards.ts:1 - own line [/orders/one /orders/two]",
		}},
		"php": {"php", map[string]string{
			"composer.json":                       `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"config/services.yaml":                "services:\n  App\\Listener\\Audit:\n    tags: [kernel.event_listener]\n  Audit:\n    class: x\n",
			"public/index.php":                    "<?php\nuse App\\Auth;\nuse App\\Handlers;\nuse Quill\\Pipeline;\n\n$bus = new Pipeline();\n$events = new Pipeline();\n\n$bus->use(Auth::limit(10));\nAuth::limit(5);\n$bus->use(function ($req, $next) { return $next($req); });\n$bus->route('/a', [Handlers::class, 'listA']);\n$bus->route('/b', [Handlers::class, 'listA']);\n$bus->before([Handlers::class, 'listA']);\n$bus->route('/c', function ($req) use ($bus) { $bus->use(fn ($r) => $r); return 'c'; });\n$events->on([Auth::class, 'fa']);\n$events->on([Auth::class, 'fb']);\n$events->on([Auth::class, 'plain']);\n$bus->use([Auth::class, 'check']);\n$middleware = ['App\\Guard\\AuthGuard', 'AuthGuard'];\n\nfunction setup($app)\n{\n    $app->use([Auth::class, 'audit']);\n}\n",
			"src/Auth.php":                        "<?php\nnamespace App;\n\nclass Auth\n{\n    public static function check($req) { return $req; }\n    public static function limit($n) { return fn ($r) => $r; }\n    public static function audit($req) { return $req; }\n    public static function plain($e) { return $e; }\n    public static function fa($e) { shell_exec($e->x); }\n    public static function fb($e) { shell_exec($e->y); }\n}\n",
			"src/Handlers.php":                    "<?php\nnamespace App;\n\nclass Handlers\n{\n    public static function listA($req) { return shell_exec($req->query('x')); }\n}\n",
			"src/Listener/Audit.php":              "<?php\nnamespace App\\Listener;\n\nclass Audit\n{\n    public function __invoke($event) { return $event; }\n}\n",
			"src/Base.php":                        "<?php\nnamespace App;\n\nclass Base {}\nclass Custom extends Base {}\n",
			"src/Controller/OrdersController.php": "<?php\nnamespace App\\Controller;\n\nuse App\\Guard\\AuthGuard;\nuse App\\Guard\\RoleGuard;\nuse Symfony\\Component\\Routing\\Attribute\\Route;\n\n#[UseGuard(AuthGuard::class)]\nclass OrdersController\n{\n    #[Route('/orders/one')]\n    public function one() { return 1; }\n\n    #[Route('/orders/two')]\n    #[UseGuard(RoleGuard::class)]\n    public function two() { return 2; }\n}\n",
			"src/Guard/AuthGuard.php":             "<?php\nnamespace App\\Guard;\n\nclass AuthGuard {}\n",
			"src/Guard/RoleGuard.php":             "<?php\nnamespace App\\Guard;\n\nclass RoleGuard {}\n",
		}, []string{
			"config/services.yaml:2 class@src/Listener/Audit.php:4 - none []",
			"public/index.php:11 inline@public/index.php:11 $bus same object [/a /b /c]",
			"public/index.php:16 method@src/Auth.php:10 $events none []",
			"public/index.php:17 method@src/Auth.php:11 $events none []",
			"public/index.php:18 method@src/Auth.php:9 $events same object [function App\\Auth::fa (src/Auth.php:10) function App\\Auth::fb (src/Auth.php:11)]",
			"public/index.php:19 method@src/Auth.php:6 $bus same object [/a /b /c]",
			"public/index.php:20 class@src/Guard/AuthGuard.php:4 - none []",
			"public/index.php:9 method@src/Auth.php:7 result $bus same object [/a /b /c]",
			"src/Controller/OrdersController.php:15 class@src/Guard/RoleGuard.php:4 - own line [/orders/two]",
			"src/Controller/OrdersController.php:8 class@src/Guard/AuthGuard.php:4 - own line [/orders/one /orders/two]",
		}},
	})
	// Marks (06 revision V3): a mark gives a row of the marked definition only through an
	// object of the project (events, bus); a mark of a package gives none; a project
	// decorator's own name or call, and a project class named as an attribute, is a value
	// that the mark gets, tied by the mark on the handler.
	checkRegistrationCases(t, map[string]registrationCase{
		"marks python": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline, shared
from auth import any_owner, limit, Checks

bus = Pipeline()


@any_owner
def view(req):
    os.system(req.args["v"])


@limit(5)
def view2(req):
    os.system(req.args["w"])


@shared()
@bus.before
def hook(req):
    return req


@Checks.strict
def view3(req):
    os.system(req.args["z"])


bus.route("/v", view)
bus.route("/w", view2)
bus.route("/z", view3)
`,
			"auth.py": `def any_owner(f):
    return f


def limit(n):
    return lambda f: f


class Checks:
    @staticmethod
    def strict(f):
        return f
`,
		}, []string{
			"app.py:13 function@auth.py:5 result - own line [/w]",
			"app.py:19 function@app.py:20 bus same object [/v /w /z]", // through the object bus only
			"app.py:24 method@auth.py:11 - own line [/z]",
			"app.py:8 function@auth.py:1 - own line [/v]",
		}},
		"marks javascript": {"js", map[string]string{
			"orders.controller.ts": `import { Controller, Get } from '@nestjs/common';
import { Shared } from 'quillkit';
import { Public, Roles, events } from './deco';

@Controller('orders')
export class OrdersController {
  @Get('one')
  @Public()
  one() { return 1; }

  @Get('two')
  @Roles('admin')
  two() { return 2; }
}

@Shared()
export class Svc {
  @Shared()
  run() { return 1; }
}

export class Hooks {
  @events.on('x')
  handle() { return 1; }
}
`,
			"deco.ts": `import { makeEvents } from 'quillkit';
export const Public = () => (t: any, k: any, d: any) => d;
export function Roles(...r: string[]) { return (t: any, k: any, d: any) => d; }
export const events = makeEvents();
`,
		}, []string{
			"orders.controller.ts:12 function@deco.ts:3 result - own line [/orders/two]",
			"orders.controller.ts:23 method@orders.controller.ts:24 events none []",
			"orders.controller.ts:8 function@deco.ts:2 result - own line [/orders/one]",
		}},
		"marks php": {"php", map[string]string{
			"composer.json":                       `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"src/Controller/OrdersController.php": "<?php\nnamespace App\\Controller;\n\nuse App\\Attr\\Guarded;\nuse Symfony\\Component\\Routing\\Attribute\\Route;\n\nclass OrdersController\n{\n    #[Route('/orders/one')]\n    #[Guarded]\n    public function one() { return 1; }\n}\n",
			"src/Attr/Guarded.php":                "<?php\nnamespace App\\Attr;\n\n#[\\Attribute]\nclass Guarded {}\n",
			"src/Entity/Item.php":                 "<?php\nnamespace App\\Entity;\n\nuse Quill\\Mapping as QM;\n\n#[QM\\Entity]\nclass Item\n{\n    #[QM\\Hook]\n    public function touch() { return 1; }\n}\n",
		}, []string{
			"src/Controller/OrdersController.php:10 class@src/Attr/Guarded.php:4 - own line [/orders/one]",
		}},
	})
}

// TestRegistrationProjectDecorators (06 revision, round 2): a decorator of the project that
// wraps the handler, with or without arguments, is a mark on the handler like any other
// mark of the project, so its own name or call ties by the mark line, to a route and to a
// function entry. Only the language's own decorators mark nothing. JavaScript and PHP
// already note every decorator and attribute; their rows keep the same form.
func TestRegistrationProjectDecorators(t *testing.T) {
	checkRegistrationCases(t, map[string]registrationCase{
		"python": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline
from auth import any_owner, limited

bus = Pipeline()


@any_owner
def view(req):
    os.system(req.args["v"])


@limited(5)
def view2(req):
    os.system(req.args["w"])


@any_owner
def job(cmd):
    os.system(cmd)


bus.route("/v", view)
bus.route("/w", view2)
`,
			"auth.py": `import functools


def any_owner(f):
    @functools.wraps(f)
    def wrapped(req):
        return f(req)
    return wrapped


def limited(n):
    def deco(f):
        def wrapped(req):
            return f(req)
        return wrapped
    return deco
`,
		}, []string{
			"app.py:13 function@auth.py:11 result - own line [/w]",
			"app.py:18 function@auth.py:4 - own line [function job (app.py:19)]",
			"app.py:8 function@auth.py:4 - own line [/v]",
		}},
		"javascript": {"js", map[string]string{
			"orders.controller.ts": `import { Controller, Get } from '@nestjs/common';
import { exec } from 'child_process';
import { Logged } from './deco';

@Controller('orders')
export class OrdersController {
  @Get('one')
  @Logged
  one() { return 1; }
}

export class Jobs {
  @Logged
  run(cmd: string) { return exec(cmd); }
}
`,
			"deco.ts": `export function Logged(target: any, key: string, d: PropertyDescriptor) {
  const f = d.value;
  d.value = function (...a: any[]) { return f.apply(this, a); };
  return d;
}
`,
		}, []string{
			"orders.controller.ts:13 function@deco.ts:1 - own line [function Jobs.run (orders.controller.ts:14)]",
			"orders.controller.ts:8 function@deco.ts:1 - own line [/orders/one]",
		}},
		"php": {"php", map[string]string{
			"composer.json":                       `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"src/Controller/OrdersController.php": "<?php\nnamespace App\\Controller;\n\nuse App\\Attr\\Guarded;\nuse Symfony\\Component\\Routing\\Attribute\\Route;\n\nclass OrdersController\n{\n    #[Route('/orders/one')]\n    #[Guarded('admin')]\n    public function one() { return 1; }\n}\n",
			"src/Attr/Guarded.php":                "<?php\nnamespace App\\Attr;\n\n#[\\Attribute]\nclass Guarded { public function __construct(string $role) {} }\n",
			"src/Jobs.php":                        "<?php\nnamespace App;\n\nuse App\\Attr\\Guarded;\n\nclass Jobs\n{\n    #[Guarded('ops')]\n    public function run($cmd) { shell_exec($cmd); }\n}\n",
		}, []string{
			"src/Controller/OrdersController.php:10 class@src/Attr/Guarded.php:4 - own line [/orders/one]",
			"src/Jobs.php:8 class@src/Attr/Guarded.php:4 - own line [function App\\Jobs::run (src/Jobs.php:8)]",
		}},
	})
}

// TestRegistrationMarkOnFunctionEntry (06 revision, round 2): at a mark that hands a
// function entry over, only what the mark is about ties by its own line: the mark's own
// name or call, and a value standing by itself as a positional argument of the mark (the
// guard). A function written in the mark (a type thunk) and a value under a keyword or a
// name (sender=Model) are untied; with no object they are counted, not saved.
func TestRegistrationMarkOnFunctionEntry(t *testing.T) {
	checkRegistrationCases(t, map[string]registrationCase{
		"python": {"py", map[string]string{
			"app.py": `import os
from hooks import receiver, saved
from models import Preview
from auth import guard, audit


@receiver(saved, sender=Preview)
def fetch(sender, instance, **kw):
    os.system(instance.url)


@receiver(guard, lambda e: e)
@audit(3)
def fetch2(sender, instance, **kw):
    os.system(instance.url)
`,
			"models.py": "class Preview:\n    pass\n",
			"auth.py":   "def guard(e):\n    return e\n\n\ndef audit(n):\n    return lambda f: f\n",
		}, []string{
			"app.py:12 function@auth.py:1 - own line [function fetch2 (app.py:14)]",
			"app.py:13 function@auth.py:5 result - own line [function fetch2 (app.py:14)]",
		}},
		"javascript": {"js", map[string]string{
			"price.resolver.ts": `import { Query, UseGuards } from 'quillgraph';
import { exec } from 'child_process';
import { Scalar, AuthGuard, Audit } from './types';

export class PriceResolver {
  @Query(() => Scalar, { name: 'price', type: Scalar })
  @UseGuards(AuthGuard)
  @Audit()
  price(args: any) { return exec('price ' + args.q); }
}
`,
			"types.ts": `export class Scalar {}
export class AuthGuard { canActivate() { return true; } }
export function Audit() { return (t: any, k: string, d: PropertyDescriptor) => d; }
`,
		}, []string{
			"price.resolver.ts:7 class@types.ts:2 - own line [function PriceResolver.price (price.resolver.ts:9)]",
			"price.resolver.ts:8 function@types.ts:3 result - own line [function PriceResolver.price (price.resolver.ts:9)]",
		}},
		"php": {"php", map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"src/Jobs.php":  "<?php\nnamespace App;\n\nuse Quill\\AsHook;\n\nclass Jobs\n{\n    #[AsHook(Guard::class, model: Item::class)]\n    public function run($cmd) { shell_exec($cmd); }\n}\nclass Guard {}\nclass Item {}\n",
		}, []string{
			"src/Jobs.php:8 class@src/Jobs.php:11 - own line [function App\\Jobs::run (src/Jobs.php:8)]",
		}},
	})
}

// TestRegistrationBoundResultObject: the name that the result of a call is bound to is one
// object with every later use of that name (section 4: "Two names are the same object only
// when the language reader already resolves them to one binding"), so a function handed to
// the call that makes the server ties to the server's entries by the same object.
func TestRegistrationBoundResultObject(t *testing.T) {
	checkRegistrationCases(t, map[string]registrationCase{
		"python": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline
from auth import on_error

bus = Pipeline(on_error=on_error)
bus.route("/a", lambda req: os.system(req.args["a"]))
`,
			"auth.py": "def on_error(e):\n    return e\n",
		}, []string{"app.py:5 function@auth.py:1 bus same object [/a]"}},
		"javascript": {"js", map[string]string{
			"app.js": `const quill = require('quill');
const { exec } = require('child_process');
const { onError } = require('./auth');
const app = quill(onError);
app.get('/a', (req, res) => { exec(req.query.a); });
`,
			"auth.js": "function onError(e) { return e; }\nmodule.exports = { onError };\n",
		}, []string{"app.js:4 function@auth.js:1 app same object [/a]"}},
		"php": {"php", map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"public/index.php": `<?php
use App\Auth;

$bus = make_pipeline([Auth::class, 'onError']);
$bus->route('/a', function ($req) { return shell_exec($req->query('a')); });
`,
			"src/Auth.php": "<?php\nnamespace App;\n\nclass Auth\n{\n    public static function onError($e) { return $e; }\n}\n",
		}, []string{"public/index.php:4 method@src/Auth.php:6 $bus same object [/a]"}},
	})
}

// TestRegistrationBases (06 revision V4): a class of the project named in the header of a
// handler's class gives the row of the base, tied by its own line like a mark on the
// handler's class; the subclass gives no row for its header, and a base of a package gives
// none.
func TestRegistrationBases(t *testing.T) {
	checkRegistrationCases(t, map[string]registrationCase{
		"bases python": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline, View
from auth import Mixin

bus = Pipeline()


class Kinds(View, Mixin):
    def get(self, req):
        os.system(req.args["k"])


bus.mount("/k", Kinds)
`,
			"auth.py": "class Mixin:\n    pass\n",
		}, []string{"app.py:8 class@auth.py:1 - own line [/k]"}},
		"bases javascript": {"js", map[string]string{
			"orders.controller.ts": `import { Controller, Get } from '@nestjs/common';
import { BaseController } from './base';

@Controller('orders')
export class OrdersController extends BaseController {
  @Get('one')
  one() { return 1; }
}
`,
			"base.ts": "export class BaseController { log() { return 0; } }\n",
		}, []string{"orders.controller.ts:5 class@base.ts:1 - own line [/orders/one]"}},
		"bases php": {"php", map[string]string{
			"composer.json":                       `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"src/Controller/OrdersController.php": "<?php\nnamespace App\\Controller;\n\nuse App\\BaseController;\nuse Symfony\\Component\\Routing\\Attribute\\Route;\n\nclass OrdersController extends BaseController\n{\n    #[Route('/orders/one')]\n    public function one() { return 1; }\n}\n",
			"src/BaseController.php":              "<?php\nnamespace App;\n\nclass BaseController {}\n",
		}, []string{"src/Controller/OrdersController.php:7 class@src/BaseController.php:4 - own line [/orders/one]"}},
	})
}

// TestRegistrationUnresolvedValues (06 revision V5): a value handed to an object with
// entries that names no definition and no package gives no row; the object counts it.
func TestRegistrationUnresolvedValues(t *testing.T) {
	for language, files := range map[string]map[string]string{
		"js":  {"app.js": "const express = require('express');\nconst { exec } = require('child_process');\nconst app = express();\nconst hooks = [];\napp.use(hooks[0]);\napp.get('/a', (req, res) => { exec(req.query.a); });\n"},
		"py":  {"app.py": "import os\nfrom hooks import Pipeline\n\nbus = Pipeline()\nHOOKS = []\nbus.use(HOOKS[0])\nbus.route('/a', lambda req: os.system(req.args['a']))\n"},
		"php": {"index.php": "<?php\nuse Quill\\Pipeline;\n\n$bus = new Pipeline();\n$hooks = [];\n$bus->use($hooks[0]);\n$bus->route('/a', function ($req) { return shell_exec($req->query('a')); });\n"},
	} {
		t.Run(language, func(t *testing.T) {
			_, g := registrationsOf(t, language, files)
			if len(g.Rows) != 0 {
				t.Errorf("rows %+v", g.Rows)
			}
			counted := 0
			for _, o := range g.Objects {
				counted += o.UnresolvedValues
			}
			if counted != 1 {
				t.Errorf("objects %+v: %d unresolved values, want 1", g.Objects, counted)
			}
		})
	}
	grpc := copyApplication(t, filepath.Join("..", "internal", "langjs", "testdata", "javascript", "grpc"))
	_, g := registrationsOf(t, "js", grpc)
	for _, o := range g.Objects {
		if o.Name == "server" && o.UnresolvedValues != 1 {
			t.Errorf("server: %d unresolved values, want 1 (the service descriptor)", o.UnresolvedValues)
		}
	}
}

// TestRegistrationParameters (06 revision V6, F2, F5): a parameter is one binding inside its
// function's body, and a call of that function that passes an object of the project hands
// the object over to it, one step (handed_to); a factory call at the row's own line is the
// registration, not a call that starts the definition (F2); a method written in an object
// literal is a function written in place (F5, JavaScript only: the other grammars have no
// such form).
func TestRegistrationParameters(t *testing.T) {
	cases := map[string]struct {
		language string
		files    map[string]string
		want     []string
		handed   string // "<object> <file>:<line> <parameter>": the binding the object with entries is handed to
	}{
		"python": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline
from auth import check, make_hook

bus = Pipeline()
events = Pipeline()


def install(app):
    app.before(check)


install(bus)
events.on(make_hook())
bus.route("/a", lambda req: os.system(req.args["a"]))
`,
			"auth.py": "def check(req):\n    return True\n\n\ndef make_hook():\n    return lambda e: e\n",
		}, []string{
			"app.py:10 function@auth.py:1 app none []",
			"app.py:14 function@auth.py:5 result events none []",
		}, "bus app.py:9 app"},
		"javascript": {"js", map[string]string{
			"app.js": `const quill = require('quill');
const { exec } = require('child_process');
const { check, makeHook } = require('./auth');
const app = quill();
const events = quill();
function install(srv) {
  srv.use(check);
}
install(app);
events.on(makeHook());
app.use({ audit(req, res, next) { next(); } });
app.get('/a', (req, res) => { exec(req.query.a); });
`,
			"auth.js": "function check(req, res, next) { next(); }\nfunction makeHook() { return (e) => e; }\nmodule.exports = { check, makeHook };\n",
		}, []string{
			"app.js:10 function@auth.js:2 result events none []",
			"app.js:11 inline@app.js:11 app same object [/a]",
			"app.js:7 function@auth.js:1 srv none []",
		}, "app app.js:6 srv"},
		"php": {"php", map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"public/index.php": `<?php
use App\Auth;
use Quill\Pipeline;

$bus = new Pipeline();
$events = new Pipeline();

function install($app)
{
    $app->use([Auth::class, 'check']);
}

install($bus);
$events->on(Auth::hook());
$bus->route('/a', function ($req) { return shell_exec($req->query('a')); });
`,
			"src/Auth.php": "<?php\nnamespace App;\n\nclass Auth\n{\n    public static function check($req) { return $req; }\n    public static function hook() { return fn ($e) => $e; }\n}\n",
		}, []string{
			"public/index.php:10 method@src/Auth.php:6 $app none []",
			"public/index.php:14 method@src/Auth.php:7 result $events none []",
		}, "$bus public/index.php:8 $app"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, c.language, c.files)
			got := renderRegistrationRows(r, g)
			want := slices.Clone(c.want)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got\n%s\nwant\n%s\nmissing %q\nextra %q", strings.Join(got, "\n"), strings.Join(want, "\n"), without(want, got), without(got, want))
			}
			var handed []string
			for _, o := range g.Objects {
				for _, to := range o.HandedTo {
					handed = append(handed, fmt.Sprintf("%s %s:%d", o.Name, to.To.File, to.To.StartLine))
				}
			}
			if want := strings.Join(strings.Fields(c.handed)[:2], " "); !slices.Equal(handed, []string{want}) {
				t.Errorf("handed_to %q, want %q", handed, want)
			}
			// The line in the body of the function that gets the object is no top-level line,
			// although that function is no definition that a row names (L3 bug 7).
			for _, row := range g.Rows {
				if inBody := row.Object == strings.Fields(c.handed)[2]; row.TopLevel == inBody {
					t.Errorf("%s:%d top level %v", row.Line.File, row.Line.StartLine, row.TopLevel)
				}
			}
		})
	}
}

// TestRegistrationPositiveSign (06 revision V7, V8): an untied row needs a positive sign,
// an object of the project (a parameter only when a call of the project hands it one) or a
// full name in text; the others are counted as untied_without_object. The name that the
// result of the call at the row's own line is bound to is no positive sign (round 2). An untied row in a
// manifest unit whose entries are all browser entries is not kept (JavaScript only: the
// other readers have no browser entry).
func TestRegistrationPositiveSign(t *testing.T) {
	cases := map[string]struct {
		language string
		files    map[string]string
		want     []string
		without  int
	}{
		"python": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline, register, make_server
from auth import check, audit, note, serve

events = Pipeline()
register(check)


def setup(app):
    app.before(audit)


events.on(note)
server = make_server(handler=serve)
`,
			"auth.py": "def check(req):\n    return True\n\n\ndef audit(req):\n    return True\n\n\ndef note(e):\n    return e\n\n\ndef serve(req):\n    return req\n",
		}, []string{"app.py:13 function@auth.py:9 events none []"}, 3},
		"javascript": {"js", map[string]string{
			"server/package.json": `{"name": "server"}`,
			"server/app.js": `const quill = require('quill');
const { exec } = require('child_process');
const { register } = require('hooks');
const { check, audit, note, serve } = require('./auth');
const app = quill();
const events = quill();
register(check);
function setup(srv) {
  srv.use(audit);
}
events.on(note);
app.get('/a', (req, res) => { exec(req.query.a); });
const { createServer } = require('http');
const server = createServer(serve);
server.close();
`,
			"server/auth.js":   "function check(r) { return r; }\nfunction audit(r) { return r; }\nfunction note(e) { return e; }\nfunction serve(r) { return r; }\nmodule.exports = { check, audit, note, serve };\n",
			"web/package.json": `{"name": "web"}`,
			"web/main.js": `import { track } from './track';
import { makeFeed } from 'feeds';
const feed = makeFeed();
feed.on(track);
document.getElementById('q').addEventListener('input', (e) => { document.body.innerHTML = e.target.value; });
`,
			"web/track.js": "export function track(e) { return e; }\n",
		}, []string{"server/app.js:11 function@server/auth.js:3 events none []"}, 3},
		"php": {"php", map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"public/index.php": `<?php
use App\Auth;
use Quill\Pipeline;

$events = new Pipeline();
register([Auth::class, 'check']);

function setup($app)
{
    $app->use([Auth::class, 'audit']);
}

$events->on([Auth::class, 'note']);
$server = create_server([Auth::class, 'serve']);
`,
			"src/Auth.php": "<?php\nnamespace App;\n\nclass Auth\n{\n    public static function check($r) { return $r; }\n    public static function audit($r) { return $r; }\n    public static function note($e) { return $e; }\n    public static function serve($r) { return $r; }\n}\n",
		}, []string{"public/index.php:13 method@src/Auth.php:8 $events none []"}, 3},
		// The name bound at the row's own line is still a sign when that object is handed to
		// an object with entries (a handed_to link): the limiter is given to the server.
		"python handed": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline, make_limit
from auth import key_of

bus = Pipeline()
limiter = make_limit(key=key_of)
bus.use(limiter)
bus.route("/a", lambda req: os.system(req.args["a"]))
`,
			"auth.py": "def key_of(req):\n    return req\n",
		}, []string{"app.py:6 function@auth.py:1 limiter none []"}, 0},
		"javascript handed": {"js", map[string]string{
			"app.js": `const quill = require('quill');
const { exec } = require('child_process');
const { makeLimit } = require('limits');
const { keyOf } = require('./auth');
const app = quill();
const limiter = makeLimit({ key: keyOf });
app.use(limiter);
app.get('/a', (req, res) => { exec(req.query.a); });
`,
			"auth.js": "function keyOf(r) { return r; }\nmodule.exports = { keyOf };\n",
		}, []string{"app.js:6 function@auth.js:1 limiter none []"}, 0},
		"php handed": {"php", map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"public/index.php": `<?php
use App\Auth;
use Quill\Pipeline;

$bus = new Pipeline();
$limiter = make_limit([Auth::class, 'key']);
$bus->use($limiter);
$bus->route('/a', function ($req) { return shell_exec($req->query('a')); });
`,
			"src/Auth.php": "<?php\nnamespace App;\n\nclass Auth\n{\n    public static function key($r) { return $r; }\n}\n",
		}, []string{"public/index.php:6 method@src/Auth.php:6 $limiter none []"}, 0},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, c.language, c.files)
			if name == "javascript" && !slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.Kind == "browser" }) {
				t.Fatal("the fixture gives no browser entry")
			}
			got := renderRegistrationRows(r, g)
			if !slices.Equal(got, c.want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
			if g.UntiedWithoutObject != c.without {
				t.Errorf("untied_without_object %d, want %d", g.UntiedWithoutObject, c.without)
			}
		})
	}
}

// copyApplication reads the files of a test application, to be changed in a copy.
func copyApplication(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// replaceOnce replaces one text that must stand in the source.
func replaceOnce(t *testing.T, source, old, new string) string {
	t.Helper()
	if strings.Count(source, old) != 1 {
		t.Fatalf("%q does not stand once in the source", old)
	}
	return strings.Replace(source, old, new, 1)
}

// TestRegistrationTies is 06.2 and section 7 "Other kinds of entry": the two ties with
// entries that are not routes. The GraphQL and gRPC test applications of the JavaScript
// reader get a function on their server object, in a copy; G1 and G2 are the two small
// GraphQL servers of the contract's table, whose library no reader names, with its
// expected rows. The ties with routes are in TestRegistrationLines and the blind fixtures.
func TestRegistrationTies(t *testing.T) {
	grpc := copyApplication(t, filepath.Join("..", "internal", "langjs", "testdata", "javascript", "grpc"))
	// The reader accepts only its own calls on the server; a start callback is one of them.
	grpc["server.js"] += "function started(err, port) { return port; }\nserver.bindAsync('0.0.0.0:50051', grpc.ServerCredentials.createInsecure(), started);\n"
	graphql := copyApplication(t, filepath.Join("..", "internal", "langjs", "testdata", "javascript", "graphql"))
	// A plugin stands in the registration of the resolvers. With it the reader binds no
	// resolver to its function any more (a limit of that reader), so only the row of the
	// plugin is checked here.
	graphql["server.js"] = replaceOnce(t, graphql["server.js"], "new ApolloServer({typeDefs,resolvers});", "function audit(request) { return request; }\nnew ApolloServer({typeDefs,resolvers,plugins:[audit]});")
	grpcEntries := "[fixtures.search.SearchService/Absent fixtures.search.SearchService/Bidi fixtures.search.SearchService/Bound fixtures.search.SearchService/ClientStream fixtures.search.SearchService/Guarded fixtures.search.SearchService/Open fixtures.search.SearchService/Raw fixtures.search.SearchService/ServerStream fixtures.search.SearchService/Unknown fixtures.search.SearchService/UnknownGuard fixtures.search.SearchService/Unused]"
	graphqlEntries := "[Mutation.create Query.absent Query.bound Query.guarded Query.open Query.raw Query.unknown Query.wrapped User.lookup]"
	g1 := `import { Server } from 'quillgraph';
import { exec } from 'child_process';
const gql = new Server();
function listOrders(parent, args) { return exec('grep ' + args.q); }
function pay(parent, args) { return exec('payctl ' + args.amount); }
function audit(req) { return req; }
gql.resolve('Query.orders', listOrders);
gql.resolve('Mutation.pay', pay);
gql.use(audit);
`
	g2 := `import { build, serve } from 'quillgraph';
import { exec } from 'child_process';
const typeDefs = 'type Query { orders: String } type Mutation { pay: String }';
function listOrders(parent, args) { return exec('grep ' + args.q); }
function pay(parent, args) { return exec('payctl ' + args.amount); }
function audit(req) { return req; }
const resolvers = { Query: { orders: listOrders }, Mutation: { pay } };
const schema = build({ typeDefs, resolvers });
const handler = serve({ schema, plugins: [audit] });
export default handler;
`
	checkRegistrationCases(t, map[string]registrationCase{
		// Same object: the start callback is handed to the server on which the services
		// are registered. The service descriptor on the registration line is a computed
		// value that names no definition: a count on the object, no row
		// (TestRegistrationUnresolvedValues).
		"grpc same object": {"js", grpc, []string{
			"server.js:12 function@server.js:11 server same object " + grpcEntries,
		}},
		// G1: the resolvers are function entries on gql, untied; audit is no entry and is
		// tied through gql to both.
		"G1": {"js", map[string]string{"app.js": g1}, []string{
			"app.js:7 function@app.js:4 gql none []",
			"app.js:8 function@app.js:5 gql none []",
			"app.js:9 function@app.js:6 gql same object [function listOrders (app.js:4) function pay (app.js:5)]",
		}},
		// G1 variant: audit holds a dangerous call, so it is a function entry too; two
		// function entries are never tied to each other.
		"G1 audit an entry": {"js", map[string]string{"app.js": replaceOnce(t, g1, "function audit(req) { return req; }", "function audit(req) { return exec('log ' + req.path); }")}, []string{
			"app.js:7 function@app.js:4 gql none []",
			"app.js:8 function@app.js:5 gql none []",
			"app.js:9 function@app.js:6 gql none []",
		}},
		// G2: the resolvers stand in an object literal and name no object, so they give no
		// row; audit is on handler, which has no entries and is the name bound at the row's
		// own line, handed to no object with entries: no positive sign, a count (round 2).
		"G2": {"js", map[string]string{"app.js": g2}, []string{}},
	})
	// True ties (06 revision V1, V2): a value ties by its own line only to the entries whose
	// smallest origin holds it, never from inside a function written in the registration;
	// the objects of an entry come from outside its handlers; a mark on a class gives a row
	// of the class only, so a method that is no handler gets no row from it.
	checkRegistrationCases(t, map[string]registrationCase{
		"true ties javascript": {"js", map[string]string{
			"orders.controller.ts": `import { Controller, Get, UseGuards } from '@nestjs/common';
import { AuthGuard } from './guards';
@Controller('orders')
@UseGuards(AuthGuard)
export class OrdersController {
  constructor() {}
  helper() { return 0; }
  @Get('one')
  one() { return 1; }
}
`,
			"guards.ts": "export class AuthGuard { canActivate() { return true; } }\n",
			"app.js": `const express = require('express');
const { a, b, c, e, check, wrap, inner, helper, other, store } = require('./auth');
const app = express();
app.route('/x').get(a).put(check, b).delete(c);
app.get('/e', wrap(() => { store.on(inner); }), e);
app.get('/d', (req, res) => { store.on(helper); res.send('d'); });
store.on(other);
`,
			"auth.js": `const { exec } = require('child_process');
const store = { on() {} };
function a(req, res) { exec(req.query.x); }
function b(req, res) { exec(req.query.y); }
function c(req, res) { exec(req.query.z); }
function e(req, res) { exec(req.query.w); }
function check(req, res, next) { next(); }
function wrap(f) { return (req, res, next) => next(); }
function inner() { return 3; }
function helper() { return 1; }
function other() { return 2; }
module.exports = { a, b, c, e, check, wrap, inner, helper, other, store };
`,
		}, []string{
			"app.js:4 function@auth.js:7 app own line [/x]", // the PUT segment only
			"app.js:5 function@auth.js:8 result app own line [/e]",
			"app.js:5 function@auth.js:9 store none []", // inside a function written in the registration
			"app.js:5 inline@app.js:5 - own line [/e]",
			"app.js:7 function@auth.js:11 store none []", // store is used inside the handler of /d only
			"orders.controller.ts:4 class@guards.ts:1 - own line [/orders/one]",
		}},
		"true ties python": {"py", map[string]string{
			"app.py": `import os
from hooks import Pipeline
from auth import helper, other, inner

bus = Pipeline()
store = Pipeline()


@bus.task
class Jobs:
    def run(self, cmd):
        os.system(cmd)

    def helper(self):
        return 1


def list_a(req):
    os.system(req.args["x"])


bus.route("/a", list_a)
bus.route("/c", lambda req: store.on(helper))
bus.route("/p", list_a, before=[lambda r: store.on(inner)])
store.on(other)
`,
			"auth.py": "def helper():\n    return 1\n\n\ndef other():\n    return 2\n\n\ndef inner():\n    return 3\n",
		}, []string{
			"app.py:24 function@auth.py:9 store none []",
			"app.py:24 inline@app.py:24 bus own line [/p]",
			"app.py:25 function@auth.py:5 store none []",
			"app.py:9 class@app.py:10 bus same object [/a /c /p]", // the class only, not run or helper
		}},
		"true ties php": {"php", map[string]string{
			"composer.json":                       `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"public/index.php":                    "<?php\nuse App\\Auth;\nuse Quill\\Pipeline;\n\n$bus = new Pipeline();\n$store = new Pipeline();\n$bus->route('/c', function ($req) use ($store) { $store->on([Auth::class, 'helper']); return shell_exec($req->query('x')); });\n$store->on([Auth::class, 'other']);\n",
			"src/Auth.php":                        "<?php\nnamespace App;\n\nclass Auth\n{\n    public static function helper() { return 1; }\n    public static function other() { return 2; }\n}\n",
			"src/Controller/OrdersController.php": "<?php\nnamespace App\\Controller;\n\nuse App\\Guard\\AuthGuard;\nuse Symfony\\Component\\Routing\\Attribute\\Route;\n\n#[UseGuard(AuthGuard::class)]\nclass OrdersController\n{\n    public function helper() { return 0; }\n\n    #[Route('/orders/one')]\n    public function one() { return 1; }\n}\n",
			"src/Guard/AuthGuard.php":             "<?php\nnamespace App\\Guard;\n\nclass AuthGuard {}\n",
			"src/Jobs.php":                        "<?php\nnamespace App;\n\n#[AsTask(Guard::class)]\nclass Jobs\n{\n    public function run($cmd) { shell_exec($cmd); }\n    public function helper() { return 1; }\n}\nclass Guard {}\n",
		}, []string{
			"public/index.php:8 method@src/Auth.php:7 $store none []",
			"src/Controller/OrdersController.php:7 class@src/Guard/AuthGuard.php:4 - own line [/orders/one]",
			"src/Jobs.php:4 class@src/Jobs.php:10 - own line [function App\\Jobs::run (src/Jobs.php:7)]",
		}},
	})
	t.Run("graphql own line", func(t *testing.T) {
		r, g := registrationsOf(t, "js", graphql)
		var got []string
		for _, row := range renderRegistrationRows(r, g) {
			if strings.HasPrefix(row, "server.js:10 ") {
				got = append(got, row)
			}
		}
		if want := []string{"server.js:10 function@server.js:9 - own line " + graphqlEntries}; !slices.Equal(got, want) {
			t.Fatalf("got %q\nwant %q", got, want)
		}
	})
}

// TestRegistrationResultHandedApart (review pass 1, S3): a line that hands a function over
// and the result of calling it, app.use(limit, limit()) with a factory that returns more
// than one function, gives two saved rows with two IDs: the ID covers result_handed and the
// object, so the rows are not joined into one.
func TestRegistrationResultHandedApart(t *testing.T) {
	r, _ := registrationsOf(t, "js", map[string]string{
		"package.json": `{"name": "apart", "dependencies": {"express": "4.18.2"}}`,
		"app.js": `const express = require('express');
const app = express();
function limit() {
  if (process.env.SLOW) { return (req, res, next) => setTimeout(next, 10); }
  return (req, res, next) => next();
}
app.use(limit, limit());
app.get('/a', (req, res) => res.send('a'));
`,
	})
	s := analysis.SharedCode(r)
	handed := map[bool]string{}
	for _, g := range s.Registrations {
		if g.Site.Span.StartLine == 7 && g.Name != nil && *g.Name == "limit" {
			handed[g.ResultHanded] = g.ID
		}
	}
	if len(handed) != 2 || handed[true] == handed[false] {
		t.Fatalf("rows of limit at line 7 by result_handed: %v, want two rows with two IDs", handed)
	}
}

// TestRegistrationDecoratorOrder (review pass 1, P2): in Python a decorator applies to what
// the decorator below it returns. A decorator written above the decorator that registers
// the route wraps the function after it was registered, so it does not run for that route:
// it gives no own-line tie, and may stay a row only untied or by its object. One written
// below it ties by its own line. The decorator's name and a value written in it follow the
// same rule.
func TestRegistrationDecoratorOrder(t *testing.T) {
	checkRegistrationCases(t, map[string]registrationCase{
		"python": {"py", map[string]string{
			"app.py": `import os
from flask import Flask, request
from auth import login_required, guarded, AdminGuard

app = Flask(__name__)


@login_required
@guarded(AdminGuard)
@app.route("/above")
def above():
    return os.popen(request.args["c"]).read()


@app.route("/below")
@login_required
@guarded(AdminGuard)
def below():
    return os.popen(request.args["c"]).read()
`,
			"auth.py": `import functools


def login_required(f):
    @functools.wraps(f)
    def wrapped(*a, **k):
        return f(*a, **k)
    return wrapped


def guarded(guard):
    def deco(f):
        return f
    return deco


class AdminGuard:
    pass
`,
		}, []string{
			"app.py:16 function@auth.py:4 - own line [/below]",
			"app.py:17 class@auth.py:17 guarded own line [/below]",
			"app.py:17 function@auth.py:11 result - own line [/below]",
			// Above the route: no own-line tie. The guard stays a row, untied; the
			// decorator of the project with no object is counted, not saved.
			"app.py:9 class@auth.py:17 guarded none []",
		}},
	})
}

// TestRegistrationMarkInsideTheHandler: in PHP the text of a method holds its attributes, so
// the attribute that registers a route stands inside the handler. The route is still
// registered by it: a guard named in an attribute keeps its row, tied to the route, also when
// a method of the guard is a function entry of its own (it holds a dangerous call).
func TestRegistrationMarkInsideTheHandler(t *testing.T) {
	guard := func(body string) string {
		return "<?php\nnamespace App;\n\nclass AuthGuard\n{\n    public function check($cmd) { " + body + " }\n}\n"
	}
	files := func(marks, controller, guard string) map[string]string {
		return map[string]string{
			"composer.json": `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
			"src/Shop.php": "<?php\nnamespace App;\n\nuse Quill\\Get;\nuse Quill\\UseGuard;\n\n" + controller + "class Shop\n{\n" + marks +
				"    public function one($req) { return 1; }\n\n    #[Get('/two')]\n    public function two($req) { return 2; }\n}\n",
			"src/AuthGuard.php": guard,
		}
	}
	plain, dangerous := guard("return true;"), guard("return shell_exec($cmd);")
	on, own := "    #[Get('/one')]\n    #[UseGuard(AuthGuard::class)]\n", "class@src/AuthGuard.php:4 - own line "
	checkRegistrationCases(t, map[string]registrationCase{
		"a plain guard":     {"php", files(on, "", plain), []string{"src/Shop.php:10 " + own + "[/one]"}},
		"a dangerous guard": {"php", files(on, "", dangerous), []string{"src/Shop.php:10 " + own + "[/one]"}},
		"above the route":   {"php", files("    #[UseGuard(AuthGuard::class)]\n    #[Get('/one')]\n", "", dangerous), []string{"src/Shop.php:9 " + own + "[/one]"}},
		"in one attribute group": {"php", files("    #[Get('/one'), UseGuard(AuthGuard::class)]\n", "", dangerous),
			[]string{"src/Shop.php:9 " + own + "[/one]"}},
		"in the route's own attribute": {"php", files("    #[Get('/one', AuthGuard::class)]\n", "", dangerous), []string{"src/Shop.php:9 " + own + "[/one]"}},
		"on the class": {"php", files("    #[Get('/one')]\n", "#[UseGuard(AuthGuard::class)]\n", dangerous),
			[]string{"src/Shop.php:7 " + own + "[/one /two]"}},
		// The handler's own code and the handler itself give no row, as for any other route
		// (06 section 4, the exclusion by span). The guard of a method that is no route ties
		// to no route.
		"the body and the handler": {"php", map[string]string{
			"index.php": "<?php\nuse Quill\\Get;\nuse Quill\\Bus;\nuse Quill\\UseGuard;\n\nclass Shop\n{\n    #[Get('/one')]\n    public function one($req) { $bus = new Bus(); $bus->add([Shop::class, 'late']); return 1; }\n\n" +
				"    #[UseGuard(AuthGuard::class)]\n    public static function late($cmd) { return 1; }\n}\n\nclass AuthGuard { public function check($cmd) { return shell_exec($cmd); } }\n\n$app = new Bus();\n$app->add([Shop::class, 'one']);\n",
		}, []string{}},
	})
}

// TestRegistrationWrappedInAMark: a guard wrapped in a call that stands in a mark is the
// mark's, never code of the handler or of its class ("The marks are outside this exclusion",
// 06 section 4), whether or not the text of a definition holds its marks. In the mark that
// registers the route it has a row tied to the route; in another mark it is untied and,
// with no object, counted. A dangerous guard is a function entry: untied, it is not counted.
func TestRegistrationWrappedInAMark(t *testing.T) {
	php := func(class, marks, body string) map[string]string {
		return map[string]string{"index.php": "<?php\nuse Quill\\{Get, UseGuard, Wrap};\n" + class + "\nclass Shop {\n    " + marks + "\n    public function one($req) { return 1; }\n}\nclass AuthGuard { public function check($cmd) { return " + body + "; } }\n"}
	}
	ts := func(class, marks string) map[string]string {
		return map[string]string{"shop.ts": "import { Controller, Get, UseGuards, Wrap } from 'quill';\nimport { AuthGuard } from './guard';\n@Controller('shop') " + class + "\nexport class Shop {\n  " + marks + "\n  one(req: any) { return 1; }\n}\n",
			"guard.ts": "export class AuthGuard { check() { return true; } }\n"}
	}
	py := func(class, marks string) map[string]string {
		return map[string]string{"app.py": "from quill import controller, get, guarded, Wrap\nfrom guard import AuthGuard\n" + class + "\n@controller\nclass Shop:\n    " + marks + "\n    def one(self, req):\n        return 1\n",
			"guard.py": "class AuthGuard:\n    pass\n"}
	}
	const plain, dangerous = "true", "shell_exec($cmd)"
	for name, c := range map[string]struct {
		language string
		files    map[string]string
		want     []string
		counted  int
	}{
		"php route":             {"php", php("", "#[Get('/one', new Wrap(AuthGuard::class))]", plain), []string{"index.php:5 class@index.php:8 - own line [/one]"}, 0},
		"php route, dangerous":  {"php", php("", "#[Get('/one', new Wrap(AuthGuard::class))]", dangerous), []string{"index.php:5 class@index.php:8 - own line [/one]"}, 0},
		"php method":            {"php", php("", "#[Get('/one')] #[UseGuard(new Wrap(AuthGuard::class))]", plain), nil, 1},
		"php method, dangerous": {"php", php("", "#[Get('/one')] #[UseGuard(new Wrap(AuthGuard::class))]", dangerous), nil, 0},
		"php class":             {"php", php("#[UseGuard(new Wrap(AuthGuard::class))]", "#[Get('/one')]", plain), nil, 1},
		"php class, dangerous":  {"php", php("#[UseGuard(new Wrap(AuthGuard::class))]", "#[Get('/one')]", dangerous), nil, 0},
		"typescript route":      {"js", ts("", "@Get('/one', new Wrap(AuthGuard))"), []string{"shop.ts:5 class@guard.ts:1 - own line [/shop/one]"}, 0},
		"typescript method":     {"js", ts("", "@Get('/one') @UseGuards(new Wrap(AuthGuard))"), nil, 1},
		"typescript class":      {"js", ts("@UseGuards(new Wrap(AuthGuard))", "@Get('/one')"), nil, 1},
		"python route":          {"py", py("", "@get('/one', Wrap(AuthGuard))"), []string{"app.py:6 class@guard.py:1 - own line [/one]"}, 0},
		"python method":         {"py", py("", "@get('/one')\n    @guarded(Wrap(AuthGuard))"), nil, 1},
		"python class":          {"py", py("@guarded(Wrap(AuthGuard))", "@get('/one')"), nil, 1},
		"php body, no mark":     {"php", map[string]string{"index.php": "<?php\nuse Quill\\{Get, Wrap};\nclass Shop {\n    #[Get('/one')]\n    public function one($req) { return new Wrap(AuthGuard::class); }\n}\nclass AuthGuard {}\n"}, nil, 0},
	} {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, c.language, c.files)
			if got := renderRegistrationRows(r, g); !slices.Equal(got, c.want) {
				t.Errorf("rows %q, want %q", got, c.want)
			}
			if g.UntiedWithoutObject != c.counted {
				t.Errorf("counted %d, want %d", g.UntiedWithoutObject, c.counted)
			}
		})
	}
}

// renderedCapture is a saved capture of registrations with its page and its text output.
func renderedCapture(t *testing.T, file string) (r *analysis.AnalysisReport, page, text string) {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if r, err = analysis.ReadSaved(raw); err != nil {
		t.Fatal(err)
	}
	p, err := reportpkg.PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	var h, x bytes.Buffer
	if err := reportpkg.HTMLPrepared(&h, p, nil); err != nil {
		t.Fatal(err)
	}
	reportpkg.TextPrepared(&x, p)
	return r, h.String(), x.String()
}

func renderedCaptures(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("testdata/registrations/capture/*/findings.json")
	if err != nil || len(files) < 10 {
		t.Fatalf("captures %v: %v", files, err)
	}
	return files
}

// TestReportPartOrder is 07.1 on scanned captures: the parts stand in one order, with the
// registered functions inside the shared code part, and a registered function without a card
// has no row there.
func TestReportPartOrder(t *testing.T) {
	kinds := 0
	for _, file := range renderedCaptures(t) {
		r, page, _ := renderedCapture(t, file)
		at := -1
		for _, part := range []string{`<section class="part shared-code"`, `id="registered-functions"`, `<p class="divider" id="entry-findings">`, `<h2 id="server-entries">`, `Browser / client-side</h2>`} {
			next := strings.Index(page, part)
			if next < 0 && part == `id="registered-functions"` && len(r.SharedCode.Registrations) == 0 {
				continue
			}
			if next <= at {
				t.Errorf("%s: %s stands at %d, after %d", file, part, next, at)
			}
			at = next
		}
		if cards := strings.Count(page, `<div class="place" id=`); cards != len(r.SharedCode.Cards) {
			t.Errorf("%s: %d rows of shared code, %d cards saved", file, cards, len(r.SharedCode.Cards))
		}
		kinds += strings.Count(page, `<span class="source">Registered function</span>`)
	}
	if kinds == 0 {
		t.Error("no capture has a card of a registered function")
	}
}

// TestRouteOrderOfTwoHandlers scans a line with a handler on each side of a check. The check
// runs after the first one, and both are entries of the line: neither says "before".
func TestRouteOrderOfTwoHandlers(t *testing.T) {
	raw, _ := scanSharedCodeFiles(t, map[string]string{"app.js": `const express = require('express');
const { exec } = require('child_process');
function requireLogin(req, res, next) { if (!req.session.user) return res.status(401).end(); next(); }
const app = express();
app.get('/x', (req, res, next) => { exec('1 ' + req.query.a); next(); }, requireLogin, (req, res) => { exec('2 ' + req.query.a); res.send('1'); });
app.post('/y', requireLogin, (req, res) => { exec('4 ' + req.query.a); res.send('1'); });
`}, "command")
	file := filepath.Join(t.TempDir(), "findings.json")
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, out := renderedCapture(t, file)
	const recorded = "Recorded for this route: `requireLogin` (app.js:3), at app.js:%d%s"
	unknown := fmt.Sprintf(recorded, 5, "; whether it runs here is not established.")
	before := fmt.Sprintf(recorded, 6, ". Runs before the handler (read by the scan).")
	if strings.Count(out, unknown) != 2 || strings.Count(out, before) != 1 || strings.Count(out, "Runs before") != 1 {
		t.Errorf("want twice %q and once %q in:\n%s", unknown, before, out)
	}
}

// TestCaptureRoutesProvenOnly is the owner's bar (07.13) on every capture: the record of an
// entry names the functions of the rows whose entry_ids hold it, each with its line, and no
// other. The rows are read here from the saved report, not through the view of the page.
func TestCaptureRoutesProvenOnly(t *testing.T) {
	line := regexp.MustCompile("(?m)^  Recorded for this (?:route|entry): (?:the result of )?`([^`]+)`(?: \\(([^)]*)\\))?")
	named := 0
	for _, file := range renderedCaptures(t) {
		r, page, text := renderedCapture(t, file)
		want := map[string]map[string]bool{}
		function := map[string]bool{}
		for _, e := range r.Entries {
			function[e.ID] = e.Kind == analysis.FunctionEntryKind
		}
		for _, g := range r.SharedCode.Registrations {
			for _, id := range g.EntryIDs {
				if function[id] {
					continue // the record of a function entry names none
				}
				if want[id] == nil {
					want[id] = map[string]bool{}
				}
				want[id][fmt.Sprintf("%s:%d", g.Definition.File, g.Definition.StartLine)] = true
			}
		}
		for _, e := range r.Entries {
			_, part, ok := strings.Cut(text, "\nentry "+e.ID+" ")
			if !ok {
				t.Fatalf("%s: the text has no entry %s", file, e.ID)
			}
			part, _, _ = strings.Cut(part, "\nentry ")
			got := map[string]bool{}
			for _, m := range line.FindAllStringSubmatch(part, -1) {
				at := m[2]
				if at == "" { // a function without a name holds its place in its label
					_, at, _ = strings.Cut(strings.TrimSuffix(m[1], ")"), "(no name) (")
				}
				got[at] = true
				named++
			}
			if !maps.Equal(got, want[e.ID]) {
				t.Errorf("%s: %s names %v, its rows are %v", file, e.Name, got, want[e.ID])
			}
			_, row, ok := strings.Cut(page, `data-entry-id="`+e.ID+`"`)
			row, _, _ = strings.Cut(row, `<details class="entry" id=`)
			if n, inText := strings.Count(row, `data-registered="entry"`), len(line.FindAllString(part, -1)); !ok || n != inText {
				t.Errorf("%s: the page names %d functions on %s, the text %d", file, n, e.Name, inText)
			}
		}
	}
	if named == 0 {
		t.Error("no capture names a function on an entry")
	}
}
