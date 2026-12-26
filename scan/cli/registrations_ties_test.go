package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestRegistrationBoundResultObject: the name that the result of a call is bound to is one
// object with every later use of that name when the language reader resolves them
// to one binding, so a function handed to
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

// TestRegistrationBases: a class of the project named in the header of a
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

// TestRegistrationUnresolvedValues: a value handed to an object with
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

// TestRegistrationParameters: a parameter is one binding inside its
// function's body, and a call of that function that passes an object of the project hands
// the object over to it, one step (handed_to); a factory call at the row's own line is the
// registration, not a call that starts the definition; a method written in an object
// literal is a function written in place (JavaScript only: the other grammars have no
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
			// although that function is no definition that a row names.
			for _, row := range g.Rows {
				if inBody := row.Object == strings.Fields(c.handed)[2]; row.TopLevel == inBody {
					t.Errorf("%s:%d top level %v", row.Line.File, row.Line.StartLine, row.TopLevel)
				}
			}
		})
	}
}

// TestRegistrationPositiveSign: an untied row needs a positive sign,
// an object of the project (a parameter only when a call of the project hands it one) or a
// full name in text; the others are counted as untied_without_object. The name that the
// result of the call at the row's own line is bound to is no positive sign. An untied row in a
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

// TestRegistrationTies checks the two ties with
// entries that are not routes. The GraphQL and gRPC test applications of the JavaScript
// reader get a function on their server object, in a copy; G1 and G2 are the two small
// GraphQL servers whose library no reader names, with their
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
		// own line, handed to no object with entries: no positive sign, a count.
		"G2": {"js", map[string]string{"app.js": g2}, []string{}},
	})
	// True ties: a value ties by its own line only to the entries whose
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
