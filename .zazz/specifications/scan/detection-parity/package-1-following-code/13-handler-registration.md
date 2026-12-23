# 13 Handlers, wherever they are registered

Two pull requests in package 1. **13a** `scan-handler-registration`, base `scan-work-budget`, wave 3, lane B: sections 4 and 5.
**13b** `scan-unknown-frameworks`, base `scan-fixed-choices`, wave 5, last of lane A: section 6. **13c** (section 7) is open after the
plan and waits for the owner's Django sample application. Patterns 12 to 14.
Parent: [package 1](README.md) · [shared contract](../contract.md)

## 1. Capability

An entry is found when the project registers a function or class for a path: by a decorator, by a call with a path and a callable, or
by a table of such pairs, also when the handler lives in another module, the application is built in a function, or a prefix is added
elsewhere. One rule does this for every framework. A framework only supplies what the code cannot show: what the request object is and
how path parts arrive. A framework that Code Scan does not know still gives entries, with a note, in Review.

## 2. Why

A Flask application created in a function, the form its documentation recommends, gives an empty and clean report. So does a Django
project whose views are in `views.py`, the usual place, and a Bottle application that uses decorators
([patterns 12 to 14](../01-patterns.md#12-registration-in-a-function-a-chain-or-a-table)). Today each framework has its own reader
for each form. No other analysis can make up for a missing entry.

## 3. Required reading

Related issues, out of scope here, that reuse this rule later:
[237](https://github.com/zazzcode/zazzles/issues/237) (decorators on classes and methods in TypeScript, as in NestJS),
[238](https://github.com/zazzcode/zazzles/issues/238) (PHP route tables, as in CodeIgniter),
[239](https://github.com/zazzcode/zazzles/issues/239) (GraphQL resolvers in Python).

[Shared contract](../contract.md) · [entry adapters](../../../../../docs/scan/analysis/README.md#entry-adapters) ·
[common entry dispatch](../../../../architecture/common-entry-dispatch.md) · the boundary on connectors in the
[learnings index](../../../../learnings/detection-generalization/README.md#boundary-owner-2026-11-25). Code: `langpy/routes.go:37-235`
(receivers by constructor name, decorators), `langpy/entry_adapters.go:77-280` (Django, Bottle, Falcon, Pyramid, aiohttp; the handler
must be in the same module: `args[1].module == m`, `r.fn.module != r.module`), `langpy/input_adapters.go:43-111` (which parameter is
the request), `langpy/values.go:237-340` (one request model shared by all Python frameworks), `langpy/dynamic_registrations.go`,
`langpy/dynamic_factories.go`; `langjs/analysis.go:105-133`, `langjs/modules.go:183-264`, `langjs/routes.go`,
`langjs/router_mounts.go`, `langjs/dynamic_registrations.go`, `langjs/express_passed_receiver.go`, `langjs/node_http.go`;
`langphp/entries.go`; `analysispacks/select.go:113-160`.

## 4. The general rule (13a)

### 4.1 A registration

A **registration** binds a function or class of the project to a path. It has one of three forms:

| Form | Python | JavaScript |
| --- | --- | --- |
| A decorator on the definition, whose call holds a literal path | `@app.route("/x")`, `@bp.get("/x")`, `@route("/x")` | does not exist in plain JavaScript; TypeScript decorators on class methods wait for issue 237 |
| A call that receives a literal path and then the callable, by position or keyword | `app.add_url_rule("/x", view_func=f)`, `path("x/", views.show)`, `app.route("/x", "GET", f)` | `app.get('/x', h)`, `router.post('/x', mw, h)` |
| A table: a module-level list, tuple or mapping literal whose items are calls into one package, each with a literal text and a project callable, or pairs of a literal text and a project callable; passed to a call, read by a loop that registers, or included under a prefix | `urlpatterns = [path(...), ...]`, `Application([(r"/", Main)])` | `ROUTES.forEach(r => app[r.method](r.path, r.handler))` |

- The callee, decorator or receiver must come from a **package**, traced to its import. Calls of the standard library and functions of
  the project are never registrations. A project function that passes its own parameters on to a registration is followed instead,
  and its call sites register.
- A registration inside a condition counts as well (`if DEBUG: urlpatterns += [...]`); the condition is not evaluated.
- A table may come from another module (`from .routes import ROUTES`); it is followed there.

### 4.2 The receiver

The receiver of a registration is followed as a value: created in a function, returned by it, passed to another function, held in a
field or a closure, or taken from a project module. This uses the binding of helper parameters that exists (`passReceivers`, `invoke`).
A function that builds an application is read once for each call site, and once alone if no call is found. Registrations inside are
entries either way. A loop over a literal table, also with a method name from the table, gives one entry for each item, up to the limits
of today.

### 4.3 The handler

- The handler is resolved as any function of the project: an imported name from another module, a module member, a static or instance
  method, `bind`, a closure.
- **A class.** When a class of the project is registered, or a call on it is registered whose method the class inherits from a package
  class (`View.as_view()`), each method named for an HTTP verb (GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS, as the HTTP standard
  names them, in any case) is the handler of that verb. A framework line may name a prefix for such methods (Falcon: `on_`). A verb
  method that the class inherits from the package gives an entry with the gap `handler_in_package` and no body.
- **More than one callable in a call** (Python and PHP, one order: `parse.HandlerRankOf`). The handler is the one whose argument name or
  array key is `handler`; else one by position (Python the last, PHP the first); else one under another name
  (Python the last, PHP the first). In PHP the name `handler` counts beside the path and in an array beside the path; deeper it is a
  name like any other. A callable in a nested array counts by the name or place of that array. No other word counts: `view` and `endpoint` mean a template or the name of a route as often. When this
  gives a Python class without a method for a request, the last callable of the call counts instead. A part that is not read does not
  count, so a guard can still take the route of a handler that is not read: a wrong route keeps more findings than no route, because returned
  HTML, and in PHP a request to an address from outside, are found only under a route.
- A wrapper or decorator from the project is followed. A wrapper or decorator from a package that receives the handler as its only
  function argument gives an entry with the handler's body and the gap `handler_wrapper_unknown`. Its records are never Protected
  because of the wrapper.

### 4.4 Path, prefix and verb

- **Path shape.** A literal counts as a path when it is empty, starts with `/` or `^`, contains `/`, or holds a placeholder. A text
  without that shape (Django `path('about', v)`) counts only inside a table of 4.1. This holds for every package, with or without a framework line (lead default, 2026-12-15, open to the
  owner's revision).
- **Prefix.** The path is joined with every prefix on the way: a literal path given to the receiver when it is built
  (`Blueprint(..., url_prefix="/api")`, `APIRouter(prefix="/api")`), or when it or a table is mounted into another
  (`register_blueprint(bp, url_prefix="/v1")`, `include_router(r, prefix="/v1")`, `app.use('/v1', router)`, `app.mount("/v1", sub)`,
  `path("api/", include(...))`). The keyword's name does not matter. Where the framework line says that a mount prefix **replaces** the
  build prefix (Flask `register_blueprint`; nested blueprints still join), the mount prefix replaces it.
- A literal text that names a module of the project, as the import system names it (`"blog.urls"`), where a table is expected, stands
  for that module's tables. A table that is included elsewhere gives only its prefixed entries.
- **Verb**: from a method or decorator name that is an HTTP verb; from a literal verb name or a list of them in an argument
  (`methods=[...]`, `method="POST"`); otherwise the line's verb for a registration that names none (Flask: GET); otherwise `*`, any
  verb. Today Bottle's `"POST"` as a text gives a `GET` entry (`langpy/entry_adapters.go:122-130`); 13a corrects it (4.7).
- **Path parts**: a handler parameter whose name stands inside a placeholder of the path (`<name>`, `<conv:name>`, `<name:filter>`,
  `{name}`, `{name:conv}`, `:name`, `(?P<name>...)`) is a request value from the path, of shape text. What a converter such as `int`
  means comes from the framework line.

What the path shape costs: a registration with a text of another shape outside a table gives no entry by the general rule, such as
Django `urlpatterns.append(path("about", v))`; no reader finds it today either. Today's readers keep their own forms (4.7), so nothing
is lost; the comparison lists such forms if they appear.

### 4.5 What a framework line supplies

One table in `langpy/framework_lines.go`, one line for each known Python framework. A line holds only what the code cannot show, and no
registration method names or receiver class names:

| Field | Example |
| --- | --- |
| Package | `flask` |
| Where the request object is | an imported name of the package (`flask.request`), or the n-th positional parameter of a function handler or a verb method (`django`: first; `falcon`: second, after `self`) |
| Its parts and their shapes | the shared request model of today (`langpy/values.go:237-260`), with the names this framework uses: `args`, `form`, `json`; `GET`, `POST`; `query`, `forms`, `params`. Not read today: Bottle `query`, `forms`, `params`; Pyramid `params`; aiohttp `query` |
| Path converters | `int` and `float` give a number; `path` gives text with `/` |
| Verb when the registration names none | Flask: GET (lead default, 2026-12-15) |
| Prefix of verb methods | Falcon: `on_` |
| Mount prefix replaces build prefix | Flask: yes |
| Parameters bound by the signature | FastAPI: by annotation and default, as today (`langpy/input_adapters.go:69-99`) |

**Test with an invented name**: a test adds a line for an invented package only inside the test (request object: first parameter;
converters: none) and scans a project that uses decorators, a call with a path and a callable, a table, a prefix and a handler in another
module. Pass: all entries come out, with no other code than the line.

### 4.6 Server callbacks

- A WSGI callable is defined by its standard: a function or a class's `__call__` of two parameters whose second is called with a status
  and a list of headers. An ASGI callable: three parameters, and the third is awaited with a message of type `http.response.start`.
  Such a callable is an entry `* <any path>` wherever it is defined; no name is needed. `environ`, its query string and body, and
  `scope` are sources. A callable that another such callable wraps (a middleware around the application) is followed from the outer one
  and is no entry of its own. The [registry expansion](../../wsgi-path-registry.md) of today stays for callables that pick a function by path
  (standalone fix S6, done).
- `http.createServer(f)`, `https.createServer(f)` and `server.on('request', f)` of Node give an entry with the request and response
  parameters of today's Node adapter.

### 4.7 Today's readers

- A registration that today's reader reads makes no second entry.
- **Path and verb.** Where today's reader gives a wrong path or verb, the general rule wins: Django `include("blog.urls")` gives `/x/`
  today without `blog/`; Bottle `app.route("/b", "POST", b)` gives `GET /b`. The entry's name and ID then change, and so do the
  requests of its records (`parse/entry_context.go:24`, `judge/entry_context.go:25-29`). This is a named loss of
  [contract, rule 1.2](../contract.md#1-invariants): `recorddiff` matches the renamed entry by its handler's position, and its records
  must be equal apart from IDs. Other facts of today's reader stay.
- Where the general rule gives the same entries as a reader on all saved applications and on the tests, that reader's form is removed in
  this pull request, and the register goes down. Where it does not, the reader stays and the pull request says why.

### 4.8 Flask, Django and Bottle: what is general and what stays specific

| Form | Today | General rule | Stays specific, and why |
| --- | --- | --- | --- |
| Flask application built in `create_app()` | none, no gap | entry | nothing: the receiver is followed as a value |
| Flask Blueprint in another module, with `url_prefix` at build or at `register_blueprint` | entry, correct | same entry | **Line**: in Flask the mount prefix replaces the blueprint's own |
| Flask `app.add_url_rule("/x", view_func=f)` | none; gap `python_registration_unresolved` | entry | nothing |
| Flask `MethodView` with `as_view("name")` | none | one entry for each verb method | nothing |
| Flask `request.args`, `request.json`, `request.form` | sources | unchanged | **Line**: the request is the package's `request` object, and which parts are text or any JSON value. The project's code does not say what a request can hold |
| Flask `<int:id>` | number for `int` | text from the path for any placeholder | **Line**: the meaning of the converter `int` |
| Flask `@app.route("/x")` without methods | GET | GET | **Line**: the verb when none is named |
| Django `path("x/", views.show)` with the view in another module | none, no gap | entry | nothing |
| Django `urlpatterns` read by its name | entry when the view is in the same module | any module-level table of registrations, whatever its name | nothing |
| Django `include("blog.urls")`, `include(module.urlpatterns)`, `include([...])` under `path("blog/", ...)` | entries without the prefix | entries with the prefix, renamed (4.7) | nothing: a dotted module name is defined by the language |
| Django `Edit.as_view()` | none | one entry for each verb method; a generic view whose verb method is in the package gets `handler_in_package` | nothing |
| Django request: the first parameter; `request.GET`, `request.POST`, `request.body`, `request.FILES`, `request.COOKIES`, `request.META` | first parameter is the request; parts in the shared model | unchanged | **Line**: which parameter is the request and what its parts hold. Checked in 13c |
| Django `<int:pk>`, `re_path` with named or unnamed groups | `path` without converters; a regular expression with groups leaves a gap | placeholders give text; named groups give keyword parameters | **Line**: converters `int`, `slug`, `uuid`, `path`; unnamed groups give positional parameters. In 13c |
| Bottle `app.route("/x", "GET", f)` | entry; `"POST"` as a text gives `GET` | entry with the named verb, renamed (4.7) | nothing |
| Bottle `@route("/x")`, `@get("/x")` imported from the package, and `@app.route`, `@app.get` on a `Bottle()` application | none | entry | nothing |
| Bottle `request.query`, `request.forms`, `request.params`, `request.json`, `request.files` | `query`, `forms`, `params` are not request parts today | sources | **Line**: the request is the package's `request` object, and these part names |
| Bottle `<id:int>`, `<name>` | none | text for any placeholder | **Line**: the filter `int` |

Django is general in 13a for the forms above, and its tests are synthetic. The Django line and the test on a real application wait for
the owner's sample: 13c, after this plan.

### 4.9 Avoiding false entries

An ordinary call with a text and a function is not a route. A registration needs all of these:

1. The callee, decorator or receiver comes from a package by its import. The standard library and the project are never registrations:
   `threading.Timer(1, f)`, `re.sub("/x", f, s)`, `atexit.register(f)`, `fs.watch('/tmp', f)` give nothing.
2. A literal with the path shape of 4.4, given before the callable or as the decorator's first argument. So the hooks and names of
   framework packages give nothing: Flask `@app.template_filter('rev')`, `@app.cli.command('init')`, `@app.template_global('x')`;
   FastAPI `@app.middleware("http")`, `@app.on_event("startup")`; Django `register.filter("cut", cut)`,
   `@register.simple_tag(name="x")`; Bottle `@app.hook('before_request')`.
3. The registered thing is a function or class of the project, or a call on such a class. A lambda that only returns a constant, a
   built-in function, or a value of a package (`app.mount("/static", StaticFiles(...))`) is not a handler.
4. For a package without a line (13b) also: the path starts with `/` or holds a placeholder; the project calls the function nowhere
   itself; and the package registers at least two different paths in the project, or the form is a decorator. One
   `cache.fetch("/key", helper)` gives nothing, and neither does rq `enqueue(f, "/path")` (callable first), watchdog
   `schedule(Handler(), "/var/log")` (callable first) or `@pytest.mark.parametrize("p", ["/a"])` (no path first).
5. For a package without a line, the records stay in Review and the report lists such entries apart (13b), so a false entry is visible
   and closes nothing. Known false entries that the rule still gives: a cache `get_or_set("/k1", f)` used with two path-shaped keys, and
   an event bus decorator `@bus.on("/topic")`, and a package that registers mock handlers for tests by path outside a test directory.
  They are tests that expect a Review entry, and the comparison lists any that appear.

Test directories are scanned, but no registration in them is an entry: the general rule skips the same paths in every language as the
Python reader does today (`tests`, `test`, `__tests__`, `test_*`, `*_test.py`; `langpy/entry_adapters.go:419-426`).

The offline comparison lists every new entry on all saved applications (AC-4).

### 4.10 JavaScript

The same rule. Express, Fastify, Next.js and the other connectors keep their readers and win. The rule adds: an application built in a
function (`async function main() { const app = express(); app.get(...) }`), tables read by a loop, handlers that are static methods or
live behind a wrapper from a package, and route chains through S3.

## 5. Cost and bounds (13a and 13b)

| Walk | Cost | Bound | At the bound |
| --- | --- | --- | --- |
| Functions that build an application | helper steps, once for each call site | 32 call sites, 8 levels, today's registration limits (10,000 steps for each module) | gap on the report |
| Candidate registrations | one look at each call or decorator with a literal text and a callable | 1,000 entries for each project | gap with the count |
| Tables and included modules | each table once; each module once | 8 levels of inclusion | gap `include_limit` |

More requests: records of known families in new entries. For a project that was empty before, this is the whole scan. The pull request
gives the count for each application.

## 6. 13b A framework nobody knows

For JavaScript and TypeScript this is done in [routes without the name of a framework](../../general-node-routes.md), with one difference: an unsafe
answer there is Confirmed, not at most Review. The owner decided on 2026-12-16 that this holds for the routes of every unknown framework, in each language.

A registration of 4.1 whose package has no framework line gives an entry with framework `unknown`, under the extra conditions of 4.9:

- The verb comes from 4.4; the path from 4.4.
- Every parameter of the handler, and every object imported from the same package and read inside the handler, is a source of the new
  kind `framework_value`: "may hold request data". Its shape is `any`. This kind is added to the value flow of the three languages,
  which is why 13b runs last in lane A.
- The entry has the gap `framework_unknown` with the package name. Every record of the entry carries it. It bars Protected, and the
  model is asked. An unsafe answer is Confirmed.
- The HTML report lists these entries apart with the note "Framework not known to Code Scan. Parameters of the handler are treated as
  request data."
- PHP: a call on an object from a Composer package with a literal path and a closure or `[Class::class, 'method']` gives such an entry.
  The file entry of today stays; a sink inside the closure can then have a record under both entries.

## 7. 13c Django

Open after the plan; it waits for the owner's Django sample application (owner, 2026-12-15) and is not counted in package 1. It touches `langpy/framework_lines.go`, `input_adapters.go`,
`values.go` and `entry_adapters.go`, so it runs when no open branch edits those files.

- The Django line of 4.5 is checked against the framework's documentation: request parts and their shapes, converters, unnamed groups
  of `re_path` as positional parameters.
- Django REST framework and other packages on top of Django are out of scope; they are unknown frameworks of 13b until the owner asks.
- Acceptance on the sample: the lead writes the expected entries from its URL modules before the scan. Pass: every view that a URL
  module reaches is an entry, with the right path and verb; no entry appears twice.

## 8. Tests

| Form | JavaScript/TypeScript | Python | PHP |
| --- | --- | --- | --- |
| Application built in a function, returned, passed to a module that registers | yes | yes, also Blueprint and APIRouter in the function | does not exist for files; Symfony routes are configuration |
| Table, loop, computed verb | yes | yes, also a list of `path()` calls under another name than `urlpatterns` | does not exist |
| Handler in another module, class method, static method, class with verb methods, `as_view()` | yes | yes, with the same-file view of today as control | Symfony today |
| Prefix at build, at mount, by an included table, by a dotted module name; a table included twice | yes | yes | does not exist |
| Wrapper from the project, from an invented package; two decorators | yes | yes | does not exist |
| Server callback | `http.createServer` | WSGI, ASGI, and a two-parameter function that is no server callback | every file is an entry |
| Each row of 4.8 | | yes | |
| Invented framework with a test-only line (4.5) | | yes | |
| Invented framework without a line (13b): method call, decorator, static call; a command, a query and an output in the handler | yes | yes | yes, with a closure and with `[Class::class, 'method']` |
| Conditional registration; a table imported from another module and read by a loop | yes | yes | does not exist |
| A renamed entry of 4.7 | | Django include, Bottle verb text | |
| Not a registration: each example of 4.9 rules 1 to 4, `fetch('/x').then(f)`, a test client, a project function with a path and a callback, a WSGI middleware around an application | no entry | no entry | no entry |
| Known false entries of 4.9 rule 5 | Review entry, listed apart | same | same |

## 9. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | 13a: rows of patterns 12 to 14 for known frameworks have no `now`. 13b: rows of the invented framework without a line have no `now` | `TestParity` |
| AC-2 | The invented framework with a test-only line gives every entry of its test with no other code | Package test |
| AC-3 | The invented framework without a line gives entries and Review records in three languages, with the note in JSON and HTML | Package and report tests |
| AC-4 | No entry or record is lost apart from the renamed entries of 4.7, and no entry appears twice. Every new entry on the saved applications is listed; the lead reads each one. Pass: each is a real registration; otherwise the rule of 4.9 is narrowed and this file corrected before merge | `recorddiff`, offline comparison |
| AC-5 | Each example of 4.9 rules 1 to 4 gives no entry; each example of rule 5 gives a Review entry listed apart | Package tests |
| AC-6 | A reader whose form the general rule covers is removed, or the pull request says why it stays; the register's number changes with it | `TestSpecificEntries` |
| AC-7 | Scan time within the contract for applications whose entries did not change; steps for each new entry reported | Offline comparison |
| AC-8 | 13c: the pass rule of section 7 on the owner's sample, written before the scan | Run log |

## 10. Measurement

- 13a: new records of known frameworks and the records of renamed entries (their requests change), at most 60 requests, standard pass
  rule.
- 13b: 30 requests on fixtures with invented names, to see that the model answers without the framework's name. Pass, written now: at
  most 3 of 30 answers on vulnerable forms are `unknown` or contradict the facts. The status stays Review whatever the result.
- 13c, after the plan: new records of the sample, at most 40 requests, standard pass rule.

## 11. Documents

Entry adapters in the [analysis guide](../../../../../docs/scan/analysis/README.md#entry-adapters),
[Python](../../../../../docs/scan/python-support.md) and [PHP support](../../../../../docs/scan/php-support.md),
[interpreting results](../../../../../docs/scan/interpreting-results.md): the unknown framework note. The detection capability page
stops saying that Django needs the view in the URL module, and lists Bottle decorators.

## 12. What stays specific, and why

The framework lines of 4.5: what the request object is, the names of its parts, converters and a default verb. Nothing in the project
shows them, and they decide what a request value can be. The connectors of JavaScript frameworks and of Symfony, which also say which
middleware ran. No new connector is added. The fixed registry name in WSGI is gone (S6).

## 13. Size

13a about 34 counted files, 13b about 16, 13c about 12.

## 14. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
- 2026-12-22 · 4.3 says which of several callables in one call is the handler: a guard under a name took the route.
- 2026-12-23 · 4.3: the smaller rule; a part that is not read no longer takes the route away, because that lost findings.
