package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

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
	// definition.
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

// TestRegistrationsBlindFixtures compares three blind fixtures, written before the
// collector, with their expected rows and objects. Each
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

// TestRegistrationLines checks the lines in each language: a called factory (its
// result handed over) and a call whose result is not handed, an inline function, a mark
// through an object, a base class, a full name in a list of strings and an equal word that
// is no full name, a file that is no program (PHP), an entry's own handler at its
// registration (also with two registrations, and also handed to the object), an inline
// callback inside an inline handler, a value handed over inside a setup function and inside
// a function entry that is a setup function, a marked controller class with two routes and
// a guard named in its marks, and two function entries on one object beside a definition
// that is no entry. Each line that gives no row is in the sources and absent from want. The
// base class with no handler and the setup function that no call hands an object give no
// row without a positive sign. TestRegistrationPositiveSign counts them.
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
	// Marks: a mark gives a row of the marked definition only through an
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
