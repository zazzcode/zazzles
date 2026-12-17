# Express: no route is dropped without a word, and a guard counts only where it runs

## Capability and authorization

Fixes S13 and S14 of the [standalone fixes](detection-parity/standalone-fixes.md#s13-express-routes-that-are-dropped-without-a-word),
ordered by the owner on 2026-12-16, under the [shared contract](detection-parity/contract.md). Branch
`scan-express-dropped-routes`, one draft pull request to `stage`. It follows the [route chains](express-route-chains.md) and uses
their one reader of a registration.

Both fixes are one change because S13 alone makes S14 worse: it reads more `use` calls, and before S14 each of them is credited to the
routes of every router in the file.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [scan design](../../standards/scan-design.md),
[testing](../../standards/testing.md) and the [HTTP input guide](../../../docs/scan/analysis/node-inputs.md#supported-http-boundary).

## Problem

On a verified application or router these forms gave no entry, no record and no gap, so a report could look clean:

```js
app.options('/x', h)
app.get(`/x`, h); app.get('/x', (h)); app.get('/x', h /* note */)
app.use(check).get('/x', h)
app.get(PATH, h); app.get(/^\/x/, h)
ROUTES.forEach(r => app.get(r.path, r.handler))
```

In these forms `login` was credited to the handler `h`, although it does not run before it. That hides a missing check:

```js
app.post('/x', h, login, done)
office.use(login); app.get('/x', h)           // office is another router
app.use(`/admin`, login); app.get('/x', h)
```

## Behavior: routes

1. **Read as the ordinary form.** The verbs `options` and `head`; a template string without a value; the path `'*'`, also in a list; a
   handler or receiver in parentheses or under a TypeScript assertion. A comment is never a path or a handler.
2. **A registration behind others.** `app.use(a).get('/x', h)` has the receiver `app`, because a registration returns it, and
   `const r = express.Router().use(a)` is the router. `app.get('name')` with one argument reads a setting and returns something else. The
   evidence and the place of such a registration start at the name of its verb. Mounted routers, request logging, cookie settings and
   directory listings are read there too.
3. **A handler that is not read** (`on ? a : b`, `...handlers`, `handlers[0]`) gives the entry with the gap `unresolved_handler`.
4. **One gap for each other form,** at its call, also when its file is selected and mounted. `dynamic_path` when the path is not read, also
   for `use` with a path. `dynamic_registration_unresolved` in a loop, in the function of `forEach` and `map`, for a computed verb
   `app[verb](path, h)`, and when the calls in front of it start at the application but are not all registrations, such as
   `app.disable(name).get('/x', h)`. There is no list of such calls.
5. **Silent as before:** a setting, plain middleware outside a loop, and each object that is not a verified receiver.
6. **`--routes`** checks no receiver, so it does not list `head` and `options`: such calls belong more often to a client.

## Behavior: guards

7. **A handler is credited only with what runs before it:** the earlier handlers of its own registration, also in the direct form, and the
   `use` calls of rule 8. The same holds for the middleware that a request to the model shows.
8. **A `use` call counts when it is on the receiver of the route and runs before the route, or on a receiver that mounts this router in
   the same file and runs before the mount, when the router is also made in that file.** A router that arrives as a parameter
   or an import perhaps has the login (review 3 of PR 311, see [node route values](node-route-values.md)). With two mounts it has to run before both. A mount counts in each form: `(router)`,
   `[router]`, and a function that calls the router. Any other use of the router by name, such as `http.createServer(router)` or
   `server.use('/open', router)` on a server that is not read, can be one more mount, so the guard is then not sure. What is read are
   registrations on the router, its declaration, and a function that gets it when each use in that function is read too. An export is
   not read: another file can mount the router (review 1 of PR 311, see [node route values](node-route-values.md)).
   `router.listen(80)` is no registration, and a chain of registrations whose result is used, `router.get('/a', h).listen(80)`, is not read. A name means the receiver that its nearest definition
   gives. A parameter stands for the receiver that the calls of its function pass, at the place of that call, also from another module. A call that
   passes something that is not read counts as one more receiver. The `use` calls in the declaration of a router, `const r = express.Router().use(login)`, are its own.
9. **The path of the `use` call has to be absent or read.** In front of other arguments, the first one is a path, unless it is known to be
   middleware: a function of the project, what a call of one returns, or middleware of a package that the scanner knows. So
   `app.use(config.adminPath, login)` is credited to no route and leaves the gap `dynamic_path`. There is no list of the ways to write a
   path. Through a mount with a path, only a `use` call without a path counts.
   **A `use` call is credited only when it surely runs.** There is one accepted shape, and no list of the ways to skip a call: the call is a
   plain statement, and a later statement of the same block holds the route or the mount. A function that a plain statement calls by its name
   stands for that call, when no `return` stands before the `use` call in it. An async function counts only for a caller that waits for it. A
   function with the route can run from each place that uses its name, such as `run(add)`.
   Everything else on the same application or router, such as `if (on) app.use(login)`, gives the access `unresolved` with the gap
   `access_guard_uncertain`. An account lookup behind such a login keeps its enumeration record. Behind a login of the project that surely
   runs there is none, as before.
10. **A generated endpoint** has the guards of the application that `initialize({ app })` names.
11. **Records move only away from Protected.** A guard that was not credited before is not credited now, although it can be right: the
    guards in a mount call, `app.use('/v1', login, router)` in the same file, a login behind middleware of a package that the scanner does not
   know, `app.use(passport.initialize(), login)`, and a `use` call that stands after the route and before the mount.

No question, choice, protocol, saved field or status rule changes. A new `dynamic_path` gap keeps a logging check of the same file from
being called complete, as that gap does everywhere.

## Out of scope

Reading the loops and tables, and an application that is created in a function: [handler
registration](detection-parity/package-1-following-code/13-handler-registration.md).

Known gaps, in [issue 266](https://github.com/zazzcode/zazzles/issues/266) with checked examples:

- **An application or router under another name gives no entry and no gap:** `function add(x) { x.get('/a', h) } add(app)`, one that another file
  imports, `require('./routes')(app)`, `const api = app`, a field, and what a function returns.
- **A router that two files mount, once behind a login and once without,** can show the login for both ways. The same holds when its own
  file mounts it and another file does too.
- **A function with routes that another file calls with its own application** can show the login of the first application for both, when the other
  file reaches it through `require('./r').routes(app)`, `routes.call(null, app)`, a `require` inside a function, or when the parameter has the
  name of a variable of its file. The usual forms, a named or namespace import and a `require` at the top, are read.

Accepted, because it reports too much and never too little: a use of a mounted application or router that is no registration makes its login unsure, also
a setting such as `admin.set('views', dir)` or `admin.disable('x-powered-by')`, a mount in a helper that gets both, `mount(app, router)`, and a test that passes a
mock. The application that listens itself is not affected. There is no list of settings.

## Tests

`express_dropped_routes_test.go` and `account_express_test.go` in `scan/internal/langjs`: each form with its records and gaps; handlers that are not read; the order of
guards for one statement, paths, other routers, mounts and functions; a guard that perhaps runs; a first argument that is middleware or a path; two functions of another module;
a handler before the last one; generated endpoints; the evidence of one
registration; a file that is selected and mounted twice.

## Results

- 13 saved applications against `stage`: no record lost, none new. One new entry, `OPTIONS *` with `cors()`.
- 8 records changed, all for the same reason: the record is about code in a middleware, and that middleware was credited as its own
  earlier check. Six are in the token check of vulnerable-node (`GET /me`, `/orders`, `/products`), two in the first of two handlers of Juice
  Shop's `POST /api/BasketItems`. The access of those three vulnerable-node entries changed from `unresolved` to none.
- 3,000 random programs with conditions, functions, parameters, mounts and early returns were compared with their real order in Node. Two
  routes were credited wrongly; both programs mount an application on itself. After the last review 1,339 more, also with arrow functions,
  `async`, `try` and names taken out of objects: no route was credited wrongly.
- Scan time of Juice Shop, the largest: 30 s before, 17 s after, because the `use` calls of a file are now read once.
- Paid, 12 requests with `gpt-6-luna` on synthetic files. The pass rule stood before the first request. Behind the new forms both judged
  injections are Confirmed, the query with a parameter and the program call without a shell are not. A command call on the application and
  one on a router whose check does stand before it are Confirmed before and after the change. The changed records of the saved applications
  are not sent to the model, so they needed no request.
