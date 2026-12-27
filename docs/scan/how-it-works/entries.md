# Entries: routes and frameworks

[How Code Scan works](../how-it-works.md) · [Static analysis](static-analysis.md) · Next: [Other entries](other-entries.md)

An entry is a place where data comes in from outside. This page is about routes: how the scanner finds them in any framework, with an example
for each well-known one, and which routes or parts of a path it does not see. Every example under "How it works" is scanned by a test of the
project.

## How it works

### How an entry is found

Frameworks write the same thing in many ways, and new ones appear every month. So Code Scan looks for the **form** of the code first, and
uses the name of a framework only to add what the form cannot show, such as a login that runs before the route. It knows four forms:

| Form | Example |
|---|---|
| A call that gets a path and a function | `app.get('/files', list)`, `Route::get('/files', ...)` |
| A mark on a function | `@app.get('/files')`, `@Get('list')`, `#[Route('/files')]` |
| A table, a list or a file name | `[path('files/', show)]`, `app/files/route.js` |
| A function that the project itself never calls | a resolver, a job, a message handler, a tool for an AI model |

The path, the method and the function do not have to stand in the call. In JavaScript they can come from a constant, a list, a loop or
another file ([values of a route](../analysis/node-inputs.md#values-of-a-route)), and in every language the function can stand in another file.

When no reader knows the framework, the entry has the gap `framework_unknown`. Each parameter of the function then counts as data from
outside, and the code that runs before the function, such as a login or a check of the body, was not read. Such a record is sent to the
model, an unsafe answer can be a Confirmed vulnerability, and the result is never Protected ([why](decision-model.md#why-a-gap-means-never-protected)).

### Web frameworks

Each example has the same weakness, a command that contains a value of the caller. The first comment line names the file and the entry that
the report shows.

### Express

```js
// app.js: GET /v1/files
const express = require('express')
const { exec } = require('child_process')
const files = express.Router()
files.get('/files', (req, res) => { exec('ls ' + req.query.folder) })
const app = express()
app.use('/v1', files)
```

A router gets the path of every place that mounts it. A login in front of a route is read and shown with the entry ([Node.js
servers](../analysis/node-inputs.md#supported-http-boundary)).

### Next.js

```js
// app/api/files/route.js: GET /api/files
import { exec } from 'node:child_process'
export async function GET (request) {
  exec('ls ' + request.nextUrl.searchParams.get('folder'))
}
```

```jsonc
// package.json
{ "dependencies": { "next": "15.1.0" } }
```

Next.js has its own reader, because the name of the file is the path. A project counts as Next.js when its `package.json` names `next` or it
has a `next.config` file. The reader also finds pages, Server Actions, rewrites and older `pages/` applications ([Next.js
support](../nextjs-support.md)). Without `next`, the same `GET` is found as a function that nobody calls.

### Fastify

```js
// app.js: GET /files
const fastify = require('fastify')()
const { exec } = require('child_process')
fastify.route({ method: 'GET', url: '/files', handler: async (request) => { exec('ls ' + request.query.folder) } })
```

Plugins, their `prefix` and the hooks that run before a route are read.

### Hapi

```js
// app.js: GET /files
const Hapi = require('@hapi/hapi')
const { exec } = require('child_process')
const server = Hapi.server({ port: 3000 })
server.route([{ method: 'GET', path: '/files', handler: (request) => { exec('ls ' + request.query.folder); return 'ok' } }])
```

Plugins, `request.payload` and the validation of a route are read.

### Koa

```js
// app.js: GET /v1/files
const Router = require('@koa/router')
const { exec } = require('child_process')
const router = new Router({ prefix: '/v1' })
router.get('/files', (ctx) => { exec('ls ' + ctx.query.folder) })
```

Koa, Hono, Restify and NestJS have no reader of their own. Their routes are found by their form, with the prefix of the router, and have the
gap `framework_unknown` ([routes of other frameworks](../analysis/node-inputs.md#routes-of-other-frameworks)). Each parameter of the handler
counts as data from outside, so `ctx.query` and `c.req.query('folder')` need no rule for Koa or Hono.

### Hono

```js
// app.js: GET /files
import { Hono } from 'hono'
import { exec } from 'node:child_process'
const app = new Hono()
app.get('/files', (c) => { exec('ls ' + c.req.query('folder')); return c.text('ok') })
```

### Restify

```js
// app.js: GET /files
const restify = require('restify')
const { exec } = require('child_process')
const server = restify.createServer()
server.get('/files', (req, res, next) => { exec('ls ' + req.query.folder); next() })
```

### NestJS

```ts
// files.controller.ts: GET /files/list
import { Controller, Get, Query } from '@nestjs/common'
import { exec } from 'node:child_process'
@Controller('files')
export class FilesController {
  @Get('list')
  list (@Query('folder') folder: string) { exec('ls ' + folder) }
}
```

A mark that names an HTTP method makes a route. The mark of the class adds the first part of the path.

### Flask

```python
# app.py: GET /v1/files
import os
from flask import Blueprint, Flask, request
files = Blueprint('files', __name__)
@files.route('/files')
def show():
    os.system('ls ' + request.args['folder'])
app = Flask(__name__)
app.register_blueprint(files, url_prefix='/v1')
```

Flask, FastAPI and the other frameworks in the [Python table](../python-support.md#entries-and-request-values) have readers of their own.

### FastAPI

```python
# app.py: GET /files
import os
from fastapi import FastAPI
app = FastAPI()
@app.get('/files')
def show(folder: str):
    os.system('ls ' + folder)
```

### Django

```python
# shop/urls.py: ALL /files/
from django.urls import path
from shop import views
urlpatterns = [path('files/', views.show)]
```

```python
# shop/views.py
import os
def show(request):
    os.system('ls ' + request.GET['folder'])
```

Paths in Django start without a slash, so `path`, `re_path`, `url` and `include` are known by name, with the prefixes of included files. A
view in another file, as here, is found by the form of the list and has the gap `framework_unknown`. `ALL` means that the list does not say
which methods the view answers. A class view belongs to its route with the methods of the project that Django calls, such as `form_valid`.

### Symfony

```php
<?php
// src/Controller/Files.php: GET /files
namespace App\Controller;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\Routing\Attribute\Route;
class Files {
  #[Route('/files', methods: ['GET'])]
  public function show(Request $request) { shell_exec('ls ' . $request->query->get('folder')); }
}
```

```jsonc
// composer.json
{ "require": { "symfony/framework-bundle": "^7.1" } }
```

A project counts as Symfony when its `composer.json` requires `symfony/framework-bundle`. Its reader adds the access that the security
configuration requires, services, Doctrine and Twig ([Symfony support](../symfony-support.md)). Without it, the same route is found by its mark
and has the gap `framework_unknown`.

### Laravel

```php
<?php
// routes/web.php: GET /files
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;
Route::get('/files', function (Request $request) { shell_exec('ls ' . $request->query('folder')); });
```

Laravel and Slim have no reader of their own. Their routes and groups are found by their form and have the gap `framework_unknown` ([PHP
routes of any framework](../php-support.md#routes-of-any-framework)).

### Slim

```php
<?php
// index.php: GET /files
use Slim\Factory\AppFactory;
$app = AppFactory::create();
$app->get('/files', function ($request, $response) {
  shell_exec('ls ' . $request->getQueryParams()['folder']);
  return $response;
});
```

### A framework that nobody knows

```python
# app.py: GET /files
import os
from housemade import server
@server.get('/files')
def show(call):
    os.system('ls ' + call.value('folder'))
```

Nothing in Code Scan names `housemade`. The mark has a path and a method, so this is a route with the gap `framework_unknown`.

## What it does well

- **It finds routes of a framework that it does not know,** in JavaScript, TypeScript, Python and PHP, as the last example shows.
- **It reads path, method and function where they stand:** in a constant, a list, a loop or another file in JavaScript
  ([values of a route](../analysis/node-inputs.md#values-of-a-route)).
- **It joins the prefix of a mounted router to the path,** also over several files, where the mount is read.
- **It reads a login before an Express route,** and says so when the login perhaps does not run
  ([details](../analysis/node-inputs.md#supported-http-boundary)).

<a id="python-generated-routes"></a>

**Python routes that code generates.** Flask `GET` and `POST` routes and FastAPI `GET` routes that a loop or a factory function registers
are found when the source lists their members: a fixed registry, a list of local modules or a
captured literal. Each route keeps its own values and conditions. A registry that changes at run
time, an unresolved callback or a member from another package leaves a gap.

A Flask, FastAPI or Quart decorator with a literal path inside a function can be read in two ways: where it stands, and
through a followed call. Not every decorator is read both ways
([issue 725](https://github.com/zazzcode/zazzles/issues/725)). When both ways give the same method and path, the entry read
where the decorator stands stays. The entry of the call is left out when the handler uses no name which the call hands over
and no mount is read through the call only. When only the call supplies the methods, the decorator keeps its own
`ALL` entry alongside the specific method. This keeps the handler’s other branches visible even when a second call is missed.

Taken along is only what the scan reads as a text, a whole number, `True`, `False` or `None`, or as an object or class of the
project. Any other value is not taken along, for example a function, a list, an object of a library or a setting from the
environment. The value of an object or a class is not known in the handler; a route definition of aiohttp or Django counts as
an object.

When a function around the handler has a name as a parameter, by an assignment, a loop, a `with` statement, a `def` or a `class`,
the handler does not get the value that the file has under that name; `global` gives the name back to the file. The value is
known when a followed call hands it over. A possible later write to the name leaves the captured value unknown.
A final direct assignment can still supply the text. The scan reads the registration path at the point of registration.

So with `page = '<p>{{ q }}</p>'` in the file and a handler inside `def setup(page):`, the entry read where the decorator stands
does not count the output of `render_template_string(page, q=request.args['q'])` as escaped. Its protection is not known, and
the record names `page`.

- An import in the function is read as an import. When it hides a name that the scan knows, such as a function of the file or
  `request`, the route has the gap below. A function of a project file that is imported there is not followed
  ([issue 758](https://github.com/zazzcode/zazzles/issues/758)).
- A text of the file that is handed over under its own name, as in `wire(card)` with `def wire(card)`, is not known in the handler
  when the handler gives `card` to a function of a package, such as `render_template_string`.
- A call on a logger, a Jinja environment, a path object or the application of the file is still recorded under a parameter of
  that name.
- A function of the file that is handed over under its own name, as in `setup(run)`, is not followed under the route. In the same
  way a parameter `request` hides the `request` of Flask.
- Where the handler calls, reads or hands on such a name in a statement that is read, and its value is not known, the route has
  the gap `python_value_unresolved` with the name. An object that the function gets from a package, as in `app = Flask(__name__)`,
  leaves no gap, unless its name is also one of the file or of the language, as in `print = functools.partial(print)`.

A call hands over its arguments, the names that the function assigns before the decorator, and those that the file assigns
above the function. With `DB = 'd'` above the function, a handler that runs `sqlite3.connect(DB)` can have two
entries with the same finding ([issue 702](https://github.com/zazzcode/zazzles/issues/702)).

## Limits and nuances

- **An unknown framework is never Protected,** and login, authorization and some field checks are missing for it
  ([issue 269](https://github.com/zazzcode/zazzles/issues/269)).
- **The form of a route can also hand a function to something that is no web server,** such as a pool or a queue. The model is then asked
  [who can set the values](following-values.md#routes-known-by-their-form).
- **A route that is not read** is usually still found under its function ([other entries](other-entries.md#limits-and-nuances)).
- **Next.js:** exports chosen at run time, parallel and intercepting routes, and wrappers around the Next.js configuration are not followed
  completely.
- **Plain PHP:** each `.php` and `.phtml` file that a web server can serve is an entry of its own, beside the routes that are found by their
  form ([PHP](../php-support.md#entries-and-request-values)).

### A path that can lack a prefix

This part is about JavaScript and TypeScript.

A prefix exists only where a router is hung on another object. So the scan looks for a call that it does
not read and that gets two objects of the project that hold routes: the router, wherever its name stands inside the arguments (in an object,
a list, a condition, a spread or another call, but not inside a function written there), and a second router or application, inside the
arguments too or as the object that the call is made on. `mount(app, r)` and `plugins.mount(app, r)` from a package are such calls, and so
is `app.register('admin', r)`. When no mount of the router is read, each of its routes then says “The path can lack a prefix: the router is
handed to code that was not read.” with the place of the first such call (`http.prefix_unread`). The sentence is shown, never sent to the
decision model. The routes of a router that is mounted on it say the same, and so do the routes of the second object when it stands inside
the arguments, because the scan cannot tell which of the two is hung on the other.

A name stands for the router as far as the scan reads the router of a mount that is written at the same place: one reader of values
serves both. A member counts as a name:
`mount(this.app, this.router)` in a server written as a class. So does the variable of a loop and the parameter of a function that a list
calls: `for (const r of routers) { mount(app, r); }` and `routers.forEach((r) => mount(app, r))`. And so does the parameter of a function
of the same file: with `function keep(r) { plugins.mount(app, r); }` and `keep(orders)`, the routes of `orders` say the sentence with the
place of `plugins.mount(app, r)`. A call that names the router itself comes before a call that names a parameter. What that reader does
not read shows no sentence, as a mount written there shows no prefix: another name for a parameter (`const t = r`), a rest parameter, a
list made inside the function or behind a call (`[a, b].filter(Boolean).forEach(...)`), a named function that a list calls
(`routers.forEach(keep)`), a function inside a loop that the list does not call itself, a parameter passed on through more than four
functions, and the routers past the first 128 elements of a list.

A call that gets one such object alone says nothing: `new http.Server(app)`, `http.createServer(app)` and `console.log(r)` hang the router
on nothing of the project. Three more calls do not count: a mount that the scan reads, a call that the scan reads as a route (the router is
then a handler of that route), and a call of a function of the project that only uses the parameter as the object of a member access, as
`s` in `s.get(path, handler)`. A function of the project that does anything else with the parameter, passing it on, storing it, returning
it or giving it another name, counts as a call that is not read. An object holds routes when a route is registered on it or a router with
routes is mounted on it. So does an object that is made by the package of such an object, under any name: an application without a route
of its own beside a router of its package, as `express()` beside `express.Router()` or two objects made with `new Site()`. The rule names
no framework. It is wide: every object of that package counts, also one that holds no routes, such as `express.json()` beside a
router, and the package is the text of the import, so `./lib` in two folders is one package. Both can only add the sentence. An application without a route of its own whose package differs from the package of its routers, as Koa and
`@koa/router`, is not known in this way, and its call shows no sentence. Two objects that are passed for one parameter by
two calls are never both in the call, so they are no two objects.

**Known limit: a package that owns the application and mounts the router itself.** In `plugins.register(orders)`, where `plugins` comes
from a package that the scan did not read and the package holds the application, the call gets one object of the project. The route is
shown as `/orders` while the real address can be `/api/orders`, and no sentence is shown. No finding and no status changes: only the path
that is printed for the route can lack its prefix. Compare the paths of such routers with your application
([issue 424](https://github.com/zazzcode/zazzles/issues/424)).

Two smaller limits show no sentence either:

- A router that one call stores in a member and another call hands over: `keep(r)` with `registry.r = r` inside, then
  `plugins.mount(app, registry.r)`.
- The object that the call is made on. It is the second object and never gets the sentence itself: after `r.attachTo('admin', app)` the
  routes of `app` say it and those of `r` do not. A call on a router that gets one object alone, `r.attachTo(app)`, is read as a mount
  of that object on the router without a path, whatever the method is called, and shows no sentence.

A router that a function of the same file gets as a parameter and mounts with a call that the scan reads does not get the prefix yet:
`function keep(r) { app.use('/v1', r); }` with `keep(orders)` shows `/list` and not `/v1/list`. Its routes say the sentence with the
place of `app.use('/v1', r)`. Without a path, `function keep(r) { app.use(r); }`, the call adds no prefix and no sentence is
shown. `/list` is then the whole path only when the object of the mount has no prefix itself. When it has one,
`function keep(r) { api.use(r); }` with `app.use('/api', api)`, the route shows `/list` while the real address is `/api/list`, and
nothing says so. The rule looks at the form of the call, so two calls that add no prefix still say the sentence: a function that
mounts one parameter on the other, `const add = (s, r) => { s.use(r); }` with `add(app, orders)`, and a mount with a middleware
before the parameter, `function keep(r) { app.use(auth, r); }`. All three end when a parameter is bound to the router in its own
file, which is a planned step of its own.
A function of another file gives the full path.

### Routes that are not read in JavaScript and TypeScript

| Form | In the report |
| --- | --- |
| A list or constant that the code changes, such as `LIST.push(x)`; a path from the environment | gap `dynamic_path`, `dynamic_registration_unresolved` or `node_route_unresolved` |
| A list that is changed under another name, `const k = LIST; k.pop()`, or by a function that gets it; a loop with `break` | **nothing:** each element counts as registered. A login in such a list is never credited |
| A table as an object, `Object.entries(ROUTES)`; a default value in the pattern of a loop; a row by its index, `ROWS[i].path` | a gap at the call |
| A router given, together with the application or another router of the project, to code that the scan does not read: a function of the same file that hands it on, `require('./mount')(app, r)`, a function or a method of a package. This holds for any framework. The second object has routes, or its package makes an object with routes | the path without the prefix, with the sentence that it can lack one. The routes of a router mounted on it say the same |
| A router given alone to a package that holds the application and mounts it, `plugins.register(r)` | **nothing:** the path is shown without the prefix ([known limit](https://github.com/zazzcode/zazzles/issues/424)) |
| A group with a function, `app.group('/v1', (g) => { g.get('/x', h) })` | **nothing:** the path is shown without the prefix |
| `app.on('GET', '/x', h)`, a name before the path, an object as the path, Hapi `options` as a function | Hapi `options`: a gap. The others: **nothing** |

<a id="python-mounts-and-prefixes"></a>

### Python: mounts and prefixes

A route of a Flask or Quart Blueprint, or of a FastAPI `APIRouter`, gets the prefix of the line that mounts it:
`app.register_blueprint(files, url_prefix='/v1')` or `app.include_router(router, prefix='/v1')`. As in the
frameworks, `url_prefix` takes the place of the Blueprint's own prefix, and `prefix` comes before the router's own.
Django `include` adds the prefix of the including file.

The prefix must be a literal text. A prefix that is not literal, at the mount or where the Blueprint or router is
made, such as `url_prefix=os.environ.get('API_PREFIX')`, is left out of the path, and the route has the gap
`route_mount_unresolved`: a part of the prefix is not read and the path is shown without it. On a Blueprint mount a
prefix that is not literal also takes away the Blueprint's own prefix, so `/own/list` is shown as `/list`. On
`include_router` the router's own prefix stays. Compare the paths of such routes with your application.

Options passed as `**options`, at the mount or where the Blueprint or router is made, can hold a prefix and give the
same gap, unless the call names the prefix itself: `app.include_router(router, prefix='/v1', **options)` is read as
`/v1` with no gap. With `**options` alone on a Blueprint mount the Blueprint's own prefix stays: `/own/list` with the
gap. Options of the application itself, `app = FastAPI(**settings)`, hold no prefix of its routes and give no gap.
`url_prefix=None` where a Blueprint is made is no prefix. `None` at a mount or as the `path` of a Flask-RESTX
namespace counts as not literal.

A Blueprint or router must be mounted exactly once. When it is mounted twice or more, or no mount is found, each of
its routes is listed once and has the gap `route_mount_unresolved`. A Blueprint mounted at `/v1` and at `/v2` gives
`/v2/list` only: the path has the prefix of the last mount that names one. One that is never mounted keeps its own
prefix: `Blueprint('files', __name__, url_prefix='/files')` gives `/files/list`. Compare such routes with your
application. One entry for each mount is planned as a step of its own, which follows each chain of mounts that is read
([issue 444](https://github.com/zazzcode/zazzles/issues/444)).

Four prefixes are still left out with nothing that says so: the prefix of a Blueprint mounted once on a Blueprint, the
path below which an application is mounted when its Blueprint or router is mounted once
(`sub.include_router(router)` and `app.mount('/v2', sub)` give `/list`, not `/v2/list`), the prefix of a
router of an unknown framework, `Router(prefix='/v1')` with `/files` gives `/files`, and that of a Django `include` below
a path that is not text. Routes that a function of your code adds to a Blueprint, `bp.add_url_rule(...)` in a
function, get one entry for each mount with a literal prefix on a name of the file as before, with nothing that says
whether that name is the outermost object. A mount of such a Blueprint that is not read gives one more entry with the
path that is known and the gap.

<a id="php-route-groups"></a>

### PHP: a closure that only registers routes

A closure that only registers routes is the body of a group, not the handler of a route, also when none of its
routes is found because their targets are names in text or arrays:
`$routes->scope('/', function ($r) { $r->connect('/a', ['controller' => 'Articles']); })` gives no route `ANY /`.
This is asked only when the call that gets the closure names no HTTP verb and no route (`get`, `'GET /a'`,
`route`, `any`, `match`, `addRoute`): such a call is always a route. The closure is a group body when every
statement of its body is one chain of calls on one of its own parameters, with nothing done with the result, and
one of these calls hands over a path with a slash and after it an array, a text that is no path, or a closure
that is a group body itself. Each call is made by a plain name, and each argument is a fixed value: a text
without a variable in it, a number, `true`, `false`, `null`, an array of these, a constant or class name, a class
constant, these joined or negated, a value the closure took with `use`, or a closure whose own `use` takes only
such values; a text with a variable is fixed only when the variable is such a value. Any other statement, and
any other argument (`$req->id`, `$_GET['d']`, `exec(...)`, `include`, `yield`, an arrow function), makes it a
handler: an assignment, a condition, a loop, a `return`, an `echo`, a call of a function, or a call on anything that is no parameter of the closure (`$this`, a
field, a class, a variable it takes over with `use`). The dangerous calls of a closure handed over in a group body
are found under the function.

Limits of this rule:

- A handler is taken for a group body, and its dangerous calls are then found under the function and not under
  the route, when the call that gets it names no verb the reader can read and no route (a verb given by a
  constant, `$app->map([Request::METHOD_GET], '/a', ...)`, counts as none) and its body is made only of calls on its own
  parameters, one of them with a path and after it an array or a text that is no path:
  `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); })`. The parameter can be any
  object the closure gets, such as a logger (`function ($log) { $log->info('/a', ['ip' => 1]); }`) or a validator,
  and the call around it can be a function or `new`. Inside a group, such a handler makes the group a group too,
  so neither gives a route. A value the closure took with `use` may stand whole in the
  arguments (`function ($res) use ($d) { $res->render('/a.html', ['d' => $d]); }` is taken for a group body). One
  more statement of another kind (`$id = $req->id;`, `exec(...)`, `return`) or an argument that is no fixed value
  keeps the route.
- A group body stays the handler of a route `ANY <path>` when it is an arrow function, when its routes have no
  slash before the path or a path or target that is built (`'/' . $name`), when it holds any other statement (a
  kept result `$x = $r->connect(...)`, a condition, a loop, `more_routes($r);`), when an argument in it is no fixed
  value (`new Csrf([...])`, `self::T`, a heredoc, a cast, `$this`), when it registers on something
  that is no parameter of its own (the object of the call around it taken over with `use ($app)`, `$this`, a field
  such as `$this->router` or `$app->router`, a class), when its only registration is a group whose call has no
  path (`$r->resources('articles', function ($r) { ... })`), or when the call around it names a route
  (`$app->route('/v1', function ($r) { ... })`).

## Known cases in the samples

No pinned sample row yet for a missed route or a wrong path. The known cases are issues:
[266](https://github.com/zazzcode/zazzles/issues/266) (an Express application under another name),
[271](https://github.com/zazzcode/zazzles/issues/271) (more ways to register a route),
[424](https://github.com/zazzcode/zazzles/issues/424) (a package that mounts the router itself) and
[444](https://github.com/zazzcode/zazzles/issues/444) (one entry for each chain of mounts, planned).

## Read more

- What each language reads: [Node.js](../analysis/node-inputs.md), [Next.js](../nextjs-support.md#entries),
  [Python](../python-support.md#entries-and-request-values), [PHP](../php-support.md#entries-and-request-values) and
  [Symfony](../symfony-support.md).
- [Supported scenarios](../detection-capabilities.md#supported-scenarios): each way to build an application, by language.
- [Entries in the saved file](../findings-schema.md#a-route-whose-path-can-lack-a-prefix) and [the path for
  `--route`](../running-scans.md#route-paths).
- [Mounted routers, the planned model](../../technical-approach.md#mount-chains).
