# Node.js input acquisition and shared value facts

[Analysis index](README.md) · [Database analysis](database-injection.md) · [Running scans](../running-scans.md) · [Next.js](../nextjs-support.md)

This page covers how Code Scan finds entries and request values in JavaScript and TypeScript
servers: [Express, Fastify and Hapi](#supported-http-boundary),
[GraphQL](#bounded-apollo-graphql-analysis) and [gRPC](#bounded-nodejs-unary-grpc-analysis). Browser
entries are in the [XSS guide](xss.md#stored-and-browser-analysis).

**Before you add support for a framework or library,** read [the general rule first](../../../.zazz/standards/general-detection.md#frameworks-and-libraries-the-general-rule-first):
find the pattern without the name, and let the name only add precision.

Node acquisition adapters identify registrations, handlers and request fields. Shared `input_facts`
version 1 separates origin, initial type, type at the actual sink, transformations, lifecycle
stages, source-present controls and gaps. `acquisition` identifies the entry/input boundary; actual
network transports remain on the existing entry transport associations, independently of framework
metadata. The facts are transport-neutral: HTTP, GraphQL and unary gRPC can feed the same sink
contracts and judgment policy. Queue acquisition is not implemented. Python keeps its existing
behavior; migration to the shared input-fact model remains deferred.

Next.js App Router, Server Action and page entries use the same facts through a separate adapter
([what is read](../nextjs-support.md), [rules](nextjs.md)).

Destructuring binds shorthand properties, including a shorthand default (`const { page = 1 } =
req.query`, `const { path = [] } = await params`). The local keeps the dependencies of both the
projected property and the fallback. An aliased default such as `{ page: p = 1 }` is still reported
as an `unsupported_binding` gap.

## Supported HTTP boundary

- Express retains its existing bounded direct/mounted/finite-registration analysis and middleware
  context. A handler may destructure its request parameter: `({ params })` binds `params` to the
  request's `params`, `({ body: b })` binds `b` to its `body`, and a nested pattern such as `({
  query: { page } })` binds one level further. The read keeps the origin of the member it names. A
  rest element, a computed key, a default value or deeper nesting keeps the
  `request_projection_unresolved` blocker. Routes are found for
  `get`, `post`, `put`, `patch`, `delete`, `head`, `options`, `all` and `use` with a path that starts with `/`, `'*'`, a regular
  expression, or a list of them. Path, verb and handler are read [as values](#values-of-a-route).
  A chain such as `app.route('/x').get(a).put(b)` gives the same entries and records as `app.get('/x', a)` and
  `app.put('/x', b)`. Before a handler of one verb run the applicable `use` calls, then the earlier `all`
  calls and earlier calls of the same verb in the chain, then the earlier arguments of its own call. A
  later call and a call of another verb do not count as a guard. The evidence shows the `route()` call and
  the one verb. In a chain, a path that is not read gives the report gap `dynamic_path`. A route object that is
  stored, passed or returned gives `route_object_unresolved`: handlers added to it later are not read.
  A chain that stands before a direct registration of the same path is not shown as an earlier stage of
  that registration.
  A registration can also stand behind others: `app.use(check).get('/x', a).post('/y', b)`. A guard counts for a handler only when
  it runs before it: an earlier handler of the same registration, or an earlier `use` call on the same application or router, or on one
  that mounts this router in the same file, when every mount of the router that the scan knows is one that it guards there; an exported router
  can be mounted elsewhere without it. Such a `use` counts only for a router made in its own file: a router that arrives as a parameter or an
  import perhaps has the login, so `setup(app, router)` gives `unresolved`, also when nothing else mounts the router. Such a `use`
  call also loses its middleware records: a body parser or an input check of `app.use` before an exported router is not shown with the
  route's records, and a check of the input then reads as `input_validation_unresolved`. The path of that `use` call has to be absent or read: in `app.use(config.adminPath, login)` the
  path is not read, so no route is credited with `login`. A `use` call with a path is credited only to a route whose path the registering call
  writes as text, `app.get('/admin/x', a)`; before `app.get(PATHS.x, a)` it perhaps runs. The `use` call also has to run for sure: it is a plain statement before the route, or
  before the mount, in the same block or in a function that such a statement calls. In a condition, a loop, a `try` block or a callback, or behind an
  early `return`, it perhaps does not run; the access is then `unresolved` and the gap `access_guard_uncertain` says why. The same holds when the
  router has a use that is not read and can be one more mount, such as `http.createServer(router)`, `router.listen(80)` or a setting, `router.set(name, value)`. A guard in a mount call,
  `app.use('/v1', login, router)`, is credited for the routers behind it when such a router is named by a default (or namespace) import of
  another file, `const router = require('./r')` or `import router from './r'`, and only in the innermost mount. A guard behind the router, or
  behind a spread or a call that is not read, `app.use('/v1', ...list(), login, router)`, or one of a mount that hands on a router of the same
  file, a router of a named import, `const { router } = require('./r')`, `require('./r')` or a router chosen by a condition, perhaps runs: the access is `unresolved` with the gap `access_guard_uncertain`. In outer mounts it is not credited. Parentheses and TypeScript assertions around a handler are read through. A handler that is not
  read gives the entry with the gap `unresolved_handler`.
  On an application or router of Express, a registration that is not read leaves a gap in the report:
  `dynamic_path` for a path that is not read, or one without `/` at its start;
  `dynamic_registration_unresolved` for a loop or a computed verb whose values are not read. A registration behind another call of the application, such as
  `app.disable('etag').get('/x', a)`, and one on a router without a name, `express.Router().get('/x', a)`, get the same gap. Register the route with `app.get('/path', handler)`, or review such handlers
  by hand. A route on an application that code knows under another name is read [without the name of the framework](#routes-of-other-frameworks)
  ([issue 266](https://github.com/zazzcode/zazzles/issues/266)). On a route registration, a verified `multer` middleware call without
  a custom `fileFilter` and a call of a listed authentication middleware are middleware with known
  behavior and record no `unresolved_factory` gap; any other call with arguments does. A handler that a function gets and gives back,
  `asyncHandler(async (req, res) => {})`, is read. When that function is not read, the entry has the gap `unresolved_wrapper` and is never Protected. A function a
  scanned module exports, called through its module object, is a known callee: the helper flow
  follows it under its usual limits. The module object is a namespace import (`import * as ns`) or a
  `require` binding, and the export is `export { name }`, an exported function, `exports.name`, or
  an object literal assigned to `module.exports` whose member is a function, a method or the name of
  a top-level function. For such an object literal reached through `require`, the call's value keeps
  the `unknown_value` and `unknown_transfer` gaps of a call that is not followed. A module outside
  the scan keeps both gaps. A module that replaces a member after it was exported is not followed
  reliably: the scanner can follow the function that was replaced, without a gap. A class instance,
  or a member the scanner cannot read, is treated like a module outside the scan. Check the
  functions of such a module by hand. A handler reference `ns.obj.method` resolves when `obj` is an
  exported object literal and `method` is a shorthand method, a function-valued property or an arrow
  function of it. A computed key, a spread in the literal, a duplicate key or an accessor stays an
  `unresolved_handler` gap, and so does a later `exports.obj.method =` or `module.exports.obj =`
  assignment.
- Fastify recognizes immutable direct imported/required factories, direct shorthand registrations and
  literal full `route` objects with a direct or statically resolved handler.
- Hapi recognizes direct imported `server()` factories and literal `route` objects; `request.payload`
  maps to body origin. Plain named `{id}` path captures are distinct from body/query objects.
- Earlier same-instance Fastify request hooks, route/instance schema options and source-present
  custom validators are supplied to the judge. Known stages retain lifecycle ordering and scope;
  instance and route configuration may override one another rather than run as sequential
  validators. Hapi default/route validation source is supplied; GET/HEAD do not invent parsed
  payload inputs; advanced extensions remain gaps.

A Fastify or Hapi server is followed from the call that makes it, `Fastify()` or `Hapi.server()`, at the top level of a file or
inside a function. Its routes are read

- on the name of the server, also when another file of the project imports it or gets it from a function, `const app = build()`;
- in a plugin: a function of the project that `register` gets, written there or in another file, also behind `fastify-plugin`, and for
  Hapi an object with `register`, with `plugin`, or a list of plugins;
- in a function of the project that gets the server as an argument, `routes(app)`.

The `prefix` option is joined to the path: `app.register(routes, { prefix: '/v1' })` with `f.get('/x', h)` gives `GET /v1/x`. A plugin
that is registered twice, for example by a test as well, gives its entries twice. The evidence shows each `register` call on the way.

A route has the hooks of its own plugin and those of the servers above it. Fastify keeps the hooks of a plugin inside that plugin, so
the hooks of a neighbor do not count, unless `fastify-plugin` wraps the neighbor. Plugins of Hapi share the extensions of the server.
A hook counts only when it surely runs, as a guard in Express does: it is a plain statement before the route or before the `register` call that
leads to it.

A hook counts on the name that the route stands on. When the same server has a hook under another name, the record says that a hook can be missing.

Not every way to hand a server on is followed. A route on a server that is not followed, `this.app.get('/x', h)`, is read [without the name of
the framework](#routes-of-other-frameworks):

| Form | Entry | In the report |
| --- | --- | --- |
| A server in a class field, assigned later, or out of an object; plugins for `fastify-cli`; a scan of one plugin file alone | yes, without prefix and hooks | gap `framework_unknown` on the entry |
| A route object, list or verb whose values are not read | no | gap `node_route_unresolved` |
| A plugin that is not read: one of a package (also one that loads files, such as `@fastify/autoload`), from a loop, or from a missing file; the server given to a package | no | gap `node_route_unresolved` at that call, and `http_hook_unresolved` on the entries of that server |
| A plugin behind a function that is not `fastify-plugin`, such as `once(routes)`, and a name with two definitions | yes | `http_hook_unresolved`, and for the function also `node_route_unresolved` |
| A `prefix` that is not a literal with a `/` at its start | yes, with the path without it | gap `dynamic_path` on the entry |
| A hook in a condition, behind an early `return`, or under another name of the server; a custom compiler | yes | gap `http_hook_unresolved` on the entry |
| The handlers of `setNotFoundHandler` and `setErrorHandler` | no | **nothing** |

## Values of a route

Path, verb and handler of a route are read wherever they stand. This holds for every framework on this page:

| Form | Example |
| --- | --- |
| Constant, member, joined text, import | `app.get(PATHS.user, h)`, `` app.get(`${V1}/user`, h) `` |
| Verb as a value | `app[row.verb](row.path, row.handler)` |
| Handler as a member, also of an instance; a list of handlers; a condition, with both sides | `app.get('/a', users.show)`, `app.get('/a', [check, show])` |
| List or table, in the call or with `for...of`, `forEach` and `map` | `ROUTES.forEach((r) => app.get(r.path, r.handler))` |
| Mounted router, in the same or another file, nested, at a list of paths | `app.use('/v1', r)`, `app.use(r.routes())`, `new Router({ prefix: '/v1' })` |

Path, verb and handler of one route always come from the same row. A router with two mounts gives each route twice, and one that is mounted
nowhere keeps its own path. Limits are 128 routes for one call, 128 mounts for one router, 32 levels of mounts, 64 handlers in one argument and 2,000 routes in one scan
beyond the first one of each call, made by rows, lists or mounts. The first 128 such routes of each file do not count toward the 2,000, so a
file that is read first does not take all the routes of another one; no scan makes more than 3,300 such routes in all, however many files
make them. A gap tells when one is reached; the mounts that are not followed get one
note for each file, with their number. When a limit stops the routes of an Express call, or a limit of the scan those of any call, each route that the call already made carries
that gap, and its login is not credited: a route that was not made, perhaps one without the login, is gone, so the access is `unresolved`
with `access_guard_uncertain`. The same holds for each route of a router when a limit leaves one of its mounts out, with the gap
`router_mount_limit`, whichever file is read first and also for the routers mounted below it. The way that is not followed still reaches the
router through one of its mounts, so a login in the route's own call, `r.post('/x', login, show)`, in the router's own `r.use(login)`, or
in a `use` call before every mount of the router stays `required`; the login of a mount call is not credited.
A login is credited to a route only when it is written in the call that registers the route, such as
`app.get('/a', login, show)` or `app.get('/a', [login, show])`, and stands before any part of the call that is not read, or when a `use` call
without a path, `app.use(login)`, surely runs before the route. A `use` call with a path, `app.use('/admin', login)`, counts only for a route
whose path the registering call writes as text, `app.post('/admin/find', show)`. A login that the call
reaches through a name, a list in a constant, a member, an import or a row, `app.get('/a', ...AUTH, show)`, perhaps runs: the code can change
what the name holds. So does one behind a spread that is not read, and one of a `use` call with a path before a route whose path is a pattern
or is not written in the call, such as `app.post(PATHS.find, show)`, a row or `app.route(PATHS.find)`. Behind the `use` path the route text
has to be plain: letters, digits, `/ - _ . ~ %`, `:name` (with `?` only at the end) and `*`, as in `/admin/:id` or `/admin/*`. Express reads
anything else perhaps as a pattern: `/admin/?x` also matches `/adminx`. The cost is that an Express 5 optional part, `/admin/x{/:id}`, is not
credited either. The access is then `unresolved`
with the gap `access_guard_uncertain`.

**A path that can lack a prefix.** A prefix exists only where a router is hung on another object. So the scan looks for a call that it does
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

What is **not** read:

| Form | In the report |
| --- | --- |
| A list or constant that the code changes, such as `LIST.push(x)`; a path from the environment | gap `dynamic_path`, `dynamic_registration_unresolved` or `node_route_unresolved` |
| A list that is changed under another name, `const k = LIST; k.pop()`, or by a function that gets it; a loop with `break` | **nothing:** each element counts as registered. A login in such a list is never credited |
| A table as an object, `Object.entries(ROUTES)`; a default value in the pattern of a loop; a row by its index, `ROWS[i].path` | a gap at the call |
| A router given, together with the application or another router of the project, to code that the scan does not read: a function of the same file that hands it on, `require('./mount')(app, r)`, a function or a method of a package. This holds for any framework. The second object has routes, or its package makes an object with routes | the path without the prefix, with the sentence that it can lack one. The routes of a router mounted on it say the same |
| A router given alone to a package that holds the application and mounts it, `plugins.register(r)` | **nothing:** the path is shown without the prefix ([known limit](https://github.com/zazzcode/zazzles/issues/424)) |
| A group with a function, `app.group('/v1', (g) => { g.get('/x', h) })` | **nothing:** the path is shown without the prefix |
| `app.on('GET', '/x', h)`, a name before the path, an object as the path, Hapi `options` as a function | Hapi `options`: a gap. The others: **nothing** |

## Routes of other frameworks

A call that has the form of a route is read in every framework, such as Koa, Hono and Restify, and on an Express application under any name:

```js
router.get('/files', async (ctx) => { exec('cat ' + ctx.query.name) })   // also post, put, patch, delete, head, options, all
x.route('/files').get(show)
x.route({ method: 'GET', url: '/files', handler: show })
```

The framework of the entry is `unknown`, and the entry has the gap `framework_unknown`:

- **Each parameter of the handler counts as request data,** also what its methods return.
- **The result is never Protected,** because logins, hooks and validation before the handler are not read. An unsafe call can be a Confirmed vulnerability.
- **The decision model is asked who can set the values** of each record, as for a function that the project does not call: the same form can hand a
  function to something that is no web server. It sees the handler's whole function and the name by which the code knows it (`show`, `ctrl.show`,
  `Ctl.run`, `exports.ping`; none for a function written in the call), the registration as the line that hands it over, and
  that the scanner took it for a route only by that form. With `outside` the record keeps its status, with `cannot_tell` it is Review. `operator` and
  `project_code_only` do not close the record, because it shows the registration only (the limit below): an injection stays in Review.
  A handler that a route of a known framework, such as Express, shares is sent with its body only, without its name line.
- **Known limit: the record shows the registration only,** not the other lines that hand the handler over: a queue, a pool or a second registration. With
  `store.get('/data/in.csv', processJob)` beside `ch.consume('jobs', processJob)`, the model sees the fixed path and not the message. So an answer
  that nobody outside sets the values does not close such a record; it stays in Review ([issue 328](https://github.com/zazzcode/zazzles/issues/328)).
- **The path has the prefix** of each [mount that is read](#values-of-a-route).
- **Some checks are missing** for such an entry ([issue 269](https://github.com/zazzcode/zazzles/issues/269)): login, authorization, field validation, a whole
  body that is stored, redirects with `ctx.redirect`, and a page that is written with `ctx.body` or `c.html()`. A password in a log is found: the field
  is read after the parameter, as in `ctx.query.password` or `c.req.query('password')`.

The gap `node_route_unresolved` says that a call looks like a route, but its handler, path or verb is not read. Review that handler by hand. These forms
on such an object leave **nothing**: a name before the path (`router.get('user', '/users/:id', show)`), and an object of a project class that
extends a server.

Objects and classes of the project, files of tests, and calls whose result is used, `await api.get('/x')`, are left out. An HTTP client that gets a
callback, `client.get('/x', (error, data) => {})`, looks like a server and gives an entry. That is an entry too many, not a finding.

**Routes by marks.** A method of a class is a route when a mark names an HTTP verb, `@Get('list')`, and the mark of the class with a text gives the
first part of the path, `@Controller('files')`. NestJS is read this way, and every library that writes routes so. A login or check before it is not
read, so the entry has the gap `framework_unknown` too.

## Functions without a route

Each dangerous call is a starting point, also one that a route already records. The scan goes up from it to the functions that the project does
not call itself: a GraphQL resolver, a gRPC method, a job, a message handler, a tool for an AI model. Each such function that reaches the call gets
its own record there, with the entry kind `function`, for example `function ping (grpc/handlers.js:2)`, and the gap `function_origin_unread`.
The decision model is asked who can set the values that the dangerous call receives
([functions called from outside](../../../.zazz/specifications/scan/functions-called-from-outside.md)).

A function without a name that another function returns, such as the middleware of `app.use(isAuthorized())` in
`function isAuthorized() { return (req, res, next) => { ... } }`, is such an entry, `(no name)` with its file and line. Its code is
a function of its own: [Shared code and middleware](../interpreting-results.md#shared-code) and the
[JSON reference](../findings-schema.md#function-around-an-operation) name it `function returned by isAuthorized`, with its own lines,
never those of `isAuthorized`. Nothing links it to `app.use(...)` or to the routes yet.

- **One record carries the others** when the values of one function pass through the parameter of another and take the same way after it.
  A route that reaches the call keeps its record, and a function gets no second one there for the same values.
- **At most 4 functions** get a record at one call. A `work_limit` gap says how many others reach it, how many callers on the way up were
  not read (more than 32 callers of one function), and how many routes or functions keep a record there. The record under the call's own
  function that says why its way was not read ("has 40 callers") stays outside the 4 and is not counted with the others.
- **A function handed to the language** (`items.forEach(handle)`, `setTimeout(later, 10, file)`, `p.then(done)`, `process.nextTick(run, pid)`)
  is read as a call of the function around that place, also when another caller passes fixed text. Its parameters get what the call works on
  and the other arguments, whether it is handed by its name or written in place: `f` in `setTimeout((f) => exec(f), 10, file)` gets `file`.
  A method with such a name (`forEach`, `map`, `filter`, `find`, `every`, `then`, `catch`, `replace` and the others of the list) is taken as
  the language's first, whatever it is called on. A package can name its methods so: `stream.forEach(f)` of kafka-streams, `bot.catch(f)` of
  telegraf, `agenda.every('5 minutes', f)`, `client.get('k').then(f)` of redis.
- **A callback whose call has no record** after the way up is read in its own function, with the gap `function_origin_unread` only: a
  dangerous call that takes a parameter does not end without a record. A call in a helper below a callback is read from each callback on its
  way, one or more helpers down: `stream.forEach((msg) => run(msg.value))` with `function run(c) { exec(c) }` gives the record under the
  callback. A helper that `['status', 'uptime'].forEach(...)` and `stream.forEach(...)` both call has a record under each, at most 4 with the
  gap of the cap. When the helper also has a caller that no callback leads to (a plain function that startup code calls), its own record
  with all its calls stays beside the callback records, inside the cap. A call that one callback's read does not come to (`shared.call(null, m.cmd)`) is read in its own helper, for that call
  only, and keeps that record also when another callback gave the call one. Its record shows the statement that hands the function
  (`stream.forEach(`), and the decision model decides who sets its values. A call that has a record, also one through the function around the
  callback (`exports.c = (job) => job.items.forEach((k) => exec(k))`) or through a callback around it, which is read first,
  gets no second one.
- **Node's own modules** count as the language only for a completion callback whose parameters carry the result of the project's own call:
  - a one-shot call of `fs`, `zlib` or `crypto`, with or without `node:`, that names the function of the module (`fs.readFile`,
    `require('fs').readFile`, `readFile` of `import { readFile } from 'fs'`), stands alone (a statement of its own, awaited or not) and gets
    the callback as its last argument. `fs.watch` and `fs.watchFile` are not one-shot. The first parameter is the error and gets none of the
    values: `fs.writeFile(p, d, (err) => res.json({ ok: !err }))` in a route is read as part of the route and sends neither `p` nor `d`;
  - `setTimeout`, `setInterval` and `setImmediate` of `timers`.

  Every other callback of Node stays a root, and the decision model decides who sets its values: `http.createServer((req, res) => ...)`, a
  socket's `on('message', f)`, a handler of `bus.on('job', f)` on a `new EventEmitter()`, `parentPort.on('message', f)`,
  `process.on('message', f)` (also of `require('process')`), `rl.on('line', f)` of `readline`, a stream's `on('data', f)`, also one that
  `req.pipe(stream)` feeds, `fs.createReadStream(p).on('data', f)`, `fs.watch(dir, f)`, `dns.lookup(host, f)`, `util.deprecate(f)`,
  `promisify(f)` and `AsyncResource.bind(f)`. What the project emits (`bus.emit('job', req.body)`) is not followed to the handler.
- **A function handed to a package**, or to a value of the project such as a subclass of `EventEmitter` or an emitter that another file
  exports, is a root wherever it stands, also in the handler of a route, a resolver or a gRPC method:
  `app.get('/watch', (req, res) => { bus.on('job', (msg) => exec('run ' + msg.cmd)) })`, or a tool of an AI model in a route. The route keeps
  its own records there; the function gets one only for the values of its own parameters.
- **Code for the browser** is a `'use client'` file, a plain script of the browser (a file that uses `window` or `document`, loads no
  module, names no `module` or `exports` of Node outside of its functions, and that no file of the project loads), or a function that only code
  for the browser uses: a shared `lib/api.ts` wrapper of `fetch` that only `'use client'` files call gives no SSRF record. A file that loads
  modules runs on the server too, so it keeps its records when it checks for a window (`typeof window === 'undefined'`), imports `react` or
  `next/navigation` (`cache` of React in a server file, a component of the pages router), or hands a function to a headless browser
  (`page.evaluate(() => document.title)` of puppeteer). So does a helper without imports that the server loads, or that exports with
  `exports.find = ...`, also when it names `window`. A service worker that nothing loads stays code for the browser, also with
  `export default`. In code for the browser only commands, file paths, SQL and NoSQL give a record. A function that nothing in the project
  uses keeps the rule of its file, and a server action stays a route.
  A call from code for the browser to a function that other code uses too counts as a call from outside.
- **A way that is not read** still gives a record, under the function that holds the call, with `work_limit`: a way up longer than 8
  functions, more than 32 callers (the gap says how many), `run.call(...)` and `run.apply(...)`, and a private method that its class names but
  whose call is not resolved to it (`other.#run(job)`). `this.#run(job)` is resolved like `this.run(job)`.
- **A value that the flow cannot read** keeps the call's own record too. When a route or a function reaches the call but gives it no record,
  and passes its function, at a parameter the call depends on, only a value without outside data and with a limit of its own (a stored
  row, the result of a call that is not read, a parameter that is not bound), the call is read in its own function with
  `function_origin_unread` and `work_limit`: `evaluate(await latest())` with `function evaluate(row) { return eval(row.expression) }`. Such a
  record is never Protected and is Review at most. When the decision model is asked about it, the question of who sets the function's
  values can close it (`operator`, `project_code_only`); a limit that fixes the outcome of its family keeps it at Review without a request.
  The response of the route, also under another name (`const out = res`), is not such a value, and neither is a value at a parameter the
  call does not use (`evaluate('1+1', await latest())` with `eval(expr)`). The cost is a Review record for a call that only start-up code
  feeds, such as a check of a configured address.
- **A function handed by its name to a one-shot `fs` call** (`fs.readFile(req.query.p, after)`) is read under the route or function around
  the call, with the other arguments, also where the call itself is read as a file read: `data` of `after(err, data)` gets `p`.
- **Read:** every kind of record except a field without a check, and a log line without a secret. The second parameter can be the response, as in
  a route known by its shape, so a page or a redirect is found too.
- **A method found by its name only** gives its record the gap `callee_by_name`.
- **Not found:**
  - a dangerous call at the top of a file, outside of all functions, in a file that no route uses: `exec('ls ' + process.argv[2])` in a script;
  - a function that only code at the top of a file calls, with a value from outside: `run(process.argv[2])` after
    `function run(c) { exec(c) }` ([issue 317](https://github.com/zazzcode/zazzles/issues/317));
  - what reaches a getter only through a property read: `job.cmd = req.query.c; res.send(job.output)` with
    `get output() { return exec('run ' + this.cmd) }`. The route does not follow the read into the getter, and a getter has no parameter;
    it gets a record of its own only when its class takes values in its constructor;
  - a handler of `window` messages is no root: the browser calls it, as it calls other handlers of `window` and `document`. The entry
    `message on window` reads it as code for the browser, so a page that it writes gives a record, a `fetch` does not. Outside code for the
    browser, a dangerous call in it that has no record gets one under the handler, as in a callback of the language;
  - a value of a `for…of` variable or array pattern: `for (const j of req.body.items) exec(j)` gives `j` no value, in a route as in a
    function ([issue 307](https://github.com/zazzcode/zazzles/issues/307)).
- **Records too many, which the decision model sorts out:**
  - tests in folders that are not named as tests, such as `cypress/` and `e2e/`: their functions are read as code of the project. Only
    `test`, `tests`, `__tests__` and `__mocks__` folders and `.test.` and `.spec.` files are tests;
  - a file of snippets that nothing loads still gives its functions records, as the spec accepts: whether it runs is not read;
  - in such a function, any method called on a value that holds outside data returns that value, whatever the method does
    (`user.getName()`);
  - a `.query(...)` of an object that is no database gives an SQL record (`tree.inventory.query('packageName', arg)` in the npm package);
    the model's question about the family of the call decides whether it is SQL;
  - a callback of a fixed list or of a folder that `fs` lists gives a record under the callback when its call has no other:
    `[1, 2].forEach((n) => exec('x' + n))`, `languageFiles.forEach((fileName) => fs.readFile('i18n/' + fileName))` after
    `readdir('i18n')` in juice-shop's `routes/languages.ts`. The record shows the statement that hands the callback, and the model answers
    who sets its values;
  - a prototype write in a callback of a helper (`Object.keys(source).forEach((key) => { target[key] = source[key] })`) gets such a record
    beside the route's record, which stands at the call of the helper.
- **Limits:** 2,000 function entries for a scan, and 1 MiB of evidence text for the records of one function and 16 MiB for a scan. A gap
  says how many dangerous calls stayed without a record, and how many records of functions were left out and why, when one is reached: one
  exported function with 2,100 dangerous calls gave 2,100 records that each carried the function whole (4.7 GB), and gives 9 records and the
  gap. Only records of functions that can be kept are charged; a route's records are not. A record of a function shows that function whole.
  The code around it shares 40 lines and 4 KB, whatever its kind: the heads of the functions and statements that enclose it (a head over
  several lines up to its body), the statement that hands it, the statements of the functions around it that write a name that it uses
  (`let mode; mode = startMode;`, `const { only } = opts`, `function setMode(m) { mode = m; }`), the nearest first, then the other statements that use such a name, but not the
  statements that hand other functions, and what the flow around it gave. A name that no function around writes (`exec`, `logger`) needs no
  statement. A part that encloses the function is cut to its head; another one is shown whole when
  it fits, else its first line, and a `work_limit` gap names what is cut or not shown. 2,100 handlers in one `try` of one function gave
  563 MB of findings and 3.6 GB of memory when each record carried the `try` whole, and give 57 MB and 0.5 GB.
- **Time:** Juice Shop takes about 15% longer than without this step. A library takes longer: `lodash.js` alone takes about 1.4 s, where
  it took 0.2 s without this step, the whole lodash package 3.3 s instead of 1 s, the npm package 1.8 s instead of 0.9 s, and
  `corepack.cjs` 3.2 s instead of 2.2 s. The work is bounded by the limits above, not by a clock.

## Registered functions

The saved file lists each line that hands a function of the project to other code under
`shared_code.registrations`, with the object it is handed to and the entries tied to it
([JSON reference](../findings-schema.md#registered-functions)). A row is a fact: it changes no
status and no page shows it yet. The rows are found by the grammar, with no list of frameworks:

- **A name as a value**, `app.use(requireLogin)` or `router.get('/a', check, show)`, and a class or
  function named in a decorator, `@UseGuards(AuthGuard)` on a handler or on its class.
- **A called factory**, `app.use(isAuthorized())`: the row has `result_handed`, and its definition is
  `isAuthorized`, the function that the line calls.
- **An inline function**, `app.use((req, res, next) => { ... })`.

A row is tied to the entries that have the line as their own, such as the route of
`app.get('/a', check, show)` or the routes of a decorated class, and else to the entries
registered on the same object. A tie is not a call: `app.use(audit)` written after a route is
tied to it through `app`, though Express runs it only for later routes. Two more facts come from
the existing readers: an Express route gives the middleware that its access evidence records a
`placement` with the source `reader` and its order in the chain, also through a mounted router,
and a Next.js `middleware.ts` gives one row of the site kind `reader`, tied to the routes that
its matcher covers.

Not covered: JavaScript has no full name of a function in text, so a name in a list of strings or
in a configuration file gives no row. A class handed with no object, such as
`{ provide: APP_GUARD, useClass: SessionGuard }`, is counted in `untied_without_object`, not
saved. A route registered by a call that is not named after an HTTP method, such as
`hub.route('/orders', list)`, is no entry today, so the rows beside it are tied to `function`
entries or to none ([issue 269](https://github.com/zazzcode/zazzles/issues/269)).

## Type facts and semantic judgment

A raw named URL parameter can start as a string. Hooks, validation/coercion, JSON decoding, assignments
and helper calls can change it before a sink. Initial type never automatically becomes sink type.
Native Number/String conversions supply a bounded output fact; unknown transformations remain unknown.
The model sees exact source references, supplied controls and schema configuration and assesses their
actual effects. A schema's presence or a validator's name never makes a claim Protected.

The generic pinned Mongoose default-ObjectId `findById` contract describes casting and query behavior,
without referencing a framework or URL syntax. Separate type/control evidence and the ordinary NoSQL
questions determine protection. Body/query objects do not inherit raw path-string protection. Missing
bodies and contradictory model answers remain Review. Authorization and field policy remain separate.

## Bounded Apollo GraphQL analysis

`--analyze` discovers verified named `ApolloServer` imports from `@apollo/server` in JS/TS,
with immutable literal `typeDefs`/`resolvers` options and inline, local named or relative-imported
named resolver functions. Query, Mutation and explicitly bound object-field resolvers have separate
entries and invocation contexts. Use `--entry-kind graphql`, `--entry-id <snapshot-id>` or a typed
check selector such as `{"kind":"graphql","type":"Query","field":"search"}`. `--entry` scopes
registration files; `--route` remains HTTP-only. Reports label fields such as `Query.search`, with
schema, registration, callable and sink source locations, rather than inventing HTTP routes.

The SDL reader accepts object/input fields, arguments, list/non-null types, scalars, enums and
comments in unescaped literal strings/templates, or a default import of a local literal `.graphql`
file. Local SDL imports are read as source bytes inside the selected root, including symlink checks;
loaders and target code are never executed. Fixtures pin Apollo Server 4, GraphQL 16 and Sequelize 6;
other versions are unverified compatibility assumptions. No package installation is needed for scans.

Only declared argument projections have external input provenance. Parent, context and info remain
independent unknown origins; a schema edge does not prove a parent-result transfer. Existing SQL
library contracts, actual value transfers and completeness establish the evidence for each claim.
The judge assesses that evidence, and scanner policy validates the answers. SDL
type/scalar/directive names establish neither SQL protection nor business validation.

Unsupported composition, SDL extensions/directives/default values/descriptions/custom roots,
subscriptions, federation, executable custom scalars, arbitrary wrappers/loaders, destructured/default
resolver parameters, additional Apollo options and default resolvers retain explicit gaps. Literal
maps with mutation, aliases escaping their construction or unresolved calls cannot establish binding.
Parent-result transitions are not modeled. Limits are 128 schema fields per constructor and a
conservative 10,000 derived-record budget per scan (five reserved records per field); SDL additionally
has 32,768 tokens, 4,096 object fields, 16 nested type levels and a 2 MiB source limit. Reached limits
retain located gaps and unexpanded remainder counts. Existing helper/value-flow limits still apply.

## Bounded Node.js unary gRPC analysis

`--analyze` discovers verified `@grpc/grpc-js` Server construction and `addService` calls in
JS/TS, joined to `@grpc/proto-loader` literal `loadSync` and `loadPackageDefinition` service
projections. Namespace/default/named imports and literal CommonJS namespace requires are supported.
Literal maps bind inline, local named or relative-imported named handlers. Original proto method
keys take precedence; ordinary lower/UpperCamel and snake_case names also support the loader's
lowerCamel alias. Acronym fallback names remain unresolved; their exact proto spelling is supported.
Each server instance and registration retains its own invocation context, even with a shared callable.

Use `--entry-kind grpc`, `--entry-id <snapshot-id>` or a tagged check selector such as
`{"kind":"grpc","service":"fixtures.search.SearchService","method":"Raw"}`. Reports label
`fixtures.search.SearchService/Raw` with registration, proto, callable and actual sink locations.
Zero-use and unsupported streaming methods remain visible; HTTP method/path values are not invented.

Proto paths are literal `.proto` paths under the selected root, assuming the application's process
working directory is that root. Absolute paths, root escapes and escaping symlinks are rejected.
The bounded syntax reader accepts proto3 packages, services, RPCs, local messages and ordinary
scalar/message fields, including optional/repeated fields and comments. `keepCase` may be a literal
boolean; default field projections use protobufjs 7's underscore/lowercase conversion, preserving the first
character. Colliding converted field names retain an unresolved-message gap. Types and
decoding establish neither application validation policy nor SQL protection. Only request fields
have request-data provenance; metadata, context and callback roles remain independent unknowns.
Supported aliases/helper transfers reuse existing SQL analysis and claim-completeness gates.

Imports/include paths, nested/enum/map/oneof declarations, options, generated stubs, dynamic
composition, interceptors, arbitrary wrappers and streaming execution retain explicit gaps. Unknown
mutation/escapes cannot establish immutable descriptor or handler bindings. Limits are 2 MiB/proto,
32,768 tokens, 4,096 parsed methods, 128 derived methods per registration and a conservative 10,000
derived records per scan (five reserved per method, including prior GraphQL records in either
discovery order). Descriptor/alias expansion stops at 16; reached bounds retain located gaps and
remainder details. Existing helper depth/count and transfer limits also apply.

The [gRPC Node tutorial](https://grpc.io/docs/languages/node/basics/) describes the underlying API.
Source-only fixtures declare grpc-js 1.14.0, proto-loader 0.8.0, protobufjs 7.5.3 and Sequelize
6.37.7; installed target versions remain unverified assumptions. Scanning never installs
dependencies, executes handlers or runs generators. The analysis was tested on these fixtures only,
not on a real gRPC application.

## Opt-in model-assisted discovery

```bash
./bin/scan --analyze --json --judge gemini --judge-model gemini-decision-1 \
  --discover-routes --discovery-limit 3 --trace-dir /external/traces /path/to/app
```

`--discovery-limit` bounds additional discovery attempts independently of security judgments.
Discovery is off by default and uses the selected provider and model. Transient failures are retried
up to 3 times. Use `--entry` to restrict registration files; route/kind/ID/check filters are not
combined with discovery.

The scanner inventories at most 1,000 syntactic registration/handler alternatives from selected Node
sources. The model chooses a proposed relationship from exact source-backed alternatives; it cannot
return arbitrary file paths or invent snippets. The engine rechecks the selected manifest, source
spans/hashes and comment-masked projection. Already verified dispatch is reused without a model call.
Unknown frameworks/wrappers remain provisional even when the model proposes a route. They are separate
coverage records, never trusted entries, new flow edges or vulnerability findings.

Provisional, failed, rejected-but-unverified or budget-limited alternatives leave the requested run
incomplete. JSON, HTML and SARIF expose the proposals and coverage limitations. This bounded inventory
is not complete application discovery. Saved discovery traces support exact-request offline replay.

## Official semantics

The bounded adapters follow [Fastify routes](https://fastify.dev/docs/latest/Reference/Routes/),
[Fastify hooks](https://fastify.dev/docs/latest/Reference/Hooks/),
[Fastify validation](https://fastify.dev/docs/latest/Reference/Validation-and-Serialization/),
[Hapi routing](https://hapi.dev/tutorials/en_us/routing) and
[Hapi validation](https://hapi.dev/tutorials/en_us/validation). Target versions and supplied overrides
remain relevant; moving documentation is not evidence of an installed target runtime.
