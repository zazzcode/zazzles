package cli

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestRegistrationProjectDecorators: a decorator of the project that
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

// TestRegistrationMarkOnFunctionEntry: at a mark that hands a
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

// TestRegistrationResultHandedApart: a line that hands a function over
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

// TestRegistrationDecoratorOrder: in Python a decorator applies to what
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
		// under the span rule. The guard of a method that is no route ties
		// to no route.
		"the body and the handler": {"php", map[string]string{
			"index.php": "<?php\nuse Quill\\Get;\nuse Quill\\Bus;\nuse Quill\\UseGuard;\n\nclass Shop\n{\n    #[Get('/one')]\n    public function one($req) { $bus = new Bus(); $bus->add([Shop::class, 'late']); return 1; }\n\n" +
				"    #[UseGuard(AuthGuard::class)]\n    public static function late($cmd) { return 1; }\n}\n\nclass AuthGuard { public function check($cmd) { return shell_exec($cmd); } }\n\n$app = new Bus();\n$app->add([Shop::class, 'one']);\n",
		}, []string{}},
	})
}

// TestRegistrationWrappedInAMark: a guard wrapped in a call that stands in a mark is the
// mark's, never code of the handler or of its class,
// whether or not the text of a definition holds its marks. In the mark that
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
