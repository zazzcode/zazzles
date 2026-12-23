# Middleware and shared code

[How Code Scan works](../how-it-works.md) · [Other entries](other-entries.md) · Next: [Following values](following-values.md)

Some code runs for many entries. A **shared helper** is called by the project itself, so the scan follows the calls. **Middleware** is handed to
the server once, and the server runs it: a login check, a request logger, a guard named in a mark on a controller. No route calls it, so a
weakness inside it reaches every route without any of them showing it.

## How it works

**Shared helpers.** When two or more entries reach a function, the report shows that function once, with every weakness inside it and
each caller with its own result
([shared code](../interpreting-results.md#shared-code)).

**Middleware, in this build:**

1. A dangerous call inside middleware is found. Where it stands depends on how the function is handed over (the table below).
2. The line that hands the function over is recorded from the form of the code, with no list of frameworks.

<a id="where-a-weakness-in-middleware-stands"></a>

`audit` is a function with a dangerous call, and `show` is the handler of the route:

| How `audit` is handed over | Where its weakness stands | Row for the line in `findings.json` |
|---|---|---|
| With no path, `app.use(audit)`, in the options of a route, `{ preHandler: audit }`, or in a mark, `@UseGuards(AuthGuard)` | `function audit`, the function's own entry ([the function that nobody calls](other-entries.md#the-function-that-nobody-calls)) | Yes |
| In the route's own call, `app.get('/a', audit, show)`, in JavaScript and TypeScript | `GET /a`: a second entry with the name of the route, beside the one of `show` | No |
| With a path in Express, `app.use('/shop', audit)` | `USE /shop`, an entry of its own | No |
| The same line in an unknown framework, in JavaScript and TypeScript | `function audit` | Yes |
| Next.js `middleware.ts` | `function middleware` | Yes, tied to the routes that its matcher covers |

In the second and third form the scan reads `audit` as a handler. A function that is read as a handler gets no row, also not for another line
that hands it over. A login check without a dangerous call in the same place, `app.get('/a', check, show)`, does get its row.

**Python and PHP read a call with a path in another way:**

- **The route's own call.** Python reads the last function without a keyword as the handler, so `app.get('/a', audit, show)` and
  `app.get('/a', show, guard=audit)` give `function audit` and a row
  ([which function is the handler](../python-support.md#which-function-is-the-handler)). PHP reads the first function without a name as
  the handler: with `audit` before `show`, `audit` stands under `GET /a` with no row, and a command, SQL or a file path in `show` under
  `function show`. HTML that `show` returns is then not found.
- **A path and one function.** `app.use('/shop', audit)` is read as a route: `audit` stands under `ALL /shop` in Python and under `ANY /shop` in
  PHP, with no row.

What is recorded about a line that has a row:

- **It saves the hand-overs that the code proves, and nothing else.** A function named in a route's own registration is tied to that
  route. A function handed to the same object that routes are registered on is tied to that object and its routes. Each row is saved
  in `findings.json` under `shared_code.registrations` ([JSON reference](../findings-schema.md#registered-functions)).
- **It shows them nowhere yet and changes no result.** No page, text export, SARIF result or Agent packet shows a row, and no row
  changes the status of a finding. A judged scan asks the decision model nothing about them.

### One middleware function with two weaknesses

In the shop of the [introduction](introduction.md#one-example-a-small-shop), `shop.use(audit)` hands `audit` to the group `shop`. `audit` runs a
command with a value of the request, and inside of a small callback it writes a file's content to a response header. The file path contains a value of
the request too. A scan of this build gives:

| What | Where it stands |
|---|---|
| The command, line 5 of `audit.js` | Under `function audit (audit.js:4)`, a record of its own in Review |
| The file path, line 6 of `audit.js` | Under the same entry, a second record in Review |
| The line `shop.use(audit)` | In `findings.json` only: tied through `shop` to `GET /shop/orders` and `GET /shop/items`, with no `placement`. `GET /health` is not tied |
| The summary on the terminal | "middleware not listed" |

The lines are counted with the comment `// audit.js` as line 1. The result is the same when the framework is one that the scanner does not know
([side by side](static-analysis.md#the-same-shop-without-a-known-name)).

**A tie is not a call.** It says that `audit` is registered beside these routes, not that it runs for them.

<a id="one-example-for-each-kind-of-entry"></a>

### One example for each kind of entry

The same idea exists wherever data comes in. Each function `trace` below runs a command with a value from outside, and each is handed over once.

```js
// HTTP: runs for the routes of the group
shop.use(trace)

// GraphQL, Apollo Server: runs for the queries of the server
new ApolloServer({ typeDefs, resolvers, plugins: [{ requestDidStart: trace }] })

// GraphQL, another library: runs for the resolvers of the schema
applyMiddleware(createSchema({ typeDefs, resolvers }), trace)

// gRPC, @grpc/grpc-js: runs for the methods of the server
new grpc.Server({ interceptors: [trace] })

// Queue, an unknown library: runs for the message handlers
bus.use(trace)
bus.subscribe('resize', resize)
```

| Kind | The weakness inside `trace` | The hand-over line in the saved file | Still missing |
|---|---|---|---|
| HTTP | Found, under `function trace` | Tied to the routes of the group | Whether it runs for them |
| GraphQL, Apollo Server | Found, under `function trace` | Tied to the queries of the server. Their entries have the gap `graphql_config_unresolved` | Whether it runs for them |
| GraphQL, another library | Found, under `function trace` | Not saved, only counted: no object of the project shows a tie | The resolvers that it runs for |
| gRPC | Found, under `function trace` | Saved, but tied to no method. The methods have the gap `grpc_interceptor_unresolved` | The methods that it runs for |
| Queue | Found, under `function trace` | Saved, but tied to no handler: two entries of the kind `function` are never tied to each other | The handlers that it runs for |

So the weakness is found for each kind. Which entries stand behind it is known for some kinds only, and never proven by the tie alone.

## What it does well

- **A weakness in middleware does not disappear** because no route calls the function.
- **The form is enough.** A name as a value, the result of a factory, an inline function and a full name in a text are read, whatever the
  framework is called.
- **For some middleware the row says that it runs before the handler** (`placement`): a Next.js `middleware.ts`, and in Express a function that
  is recorded as an access check, such as a login that can stop the request. `audit` is no such check, so its row has none.
- **A record on an Express route shows the code of the middleware before it,** so the model sees a check there.

## Limits and nuances

- **Middleware that is handed over with no path is not on the routes that it runs for.** A clean route can still have a weakness in its
  middleware. Look at the entries of the kind `function`, and in Express at `USE`, too.
- **In JavaScript and TypeScript most records under `function audit` stay in Review** ([known
  limit](other-entries.md#review-in-javascript-functions)).
- **One function with several weaknesses is several records** under its entry today. When two or more entries reach the function, they
  stand together on its card.
- **A list in the settings ties nothing,** such as the `MIDDLEWARE` texts of Django ([supported
  scenarios, row 7](../detection-capabilities.md#supported-scenarios)).
- **Middleware is no protection of an unknown framework.** What it checks was not read, so its routes are never Protected.
- **Middleware of a package** is only counted on its object. Code inside packages is not read.

What is saved differs by language. In each one a row is a fact: it is found by the grammar, changes no status, and no page shows it yet.

<a id="registered-functions"></a>

### JavaScript and TypeScript

- **A name as a value**, `app.use(requireLogin)` or `router.get('/a', check, show)`, and a class or
  function named in a decorator, `@UseGuards(AuthGuard)` on a handler or on its class.
- **A called factory**, `app.use(isAuthorized())`: the row has `result_handed`, and its definition is the factory
  `isAuthorized` that the line calls, not the function that it returns.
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

A function without a name that another function returns, such as the middleware of `app.use(isAuthorized())`, is an entry `(no name)` with its
file and line. The report names its code `function returned by isAuthorized`.

### Python

- **A name as a value**, `app.before_request(check)`, and a decorator that hands the function to an
  object, `@bus.before` on `check_token`. A decorator of the project that wraps a function, such as
  `@login_required` defined in the project, gives a row of that decorator tied to the route it marks,
  when it is written below the decorator that registers the route. Python applies decorators from the
  nearest one upward, so `@login_required` written above `@app.route('/x')` wraps the function after
  it was registered and does not run for `/x`: it gets no tie by its own line. It can still be a row
  without a tie, or tied through its object.
- **A called factory**, `app.before_request(require_role('admin'))`: the row has `result_handed`, and its definition is the
  factory `require_role`.
- **An inline `lambda`**, `bus.use(lambda req: req)`.
- **A full dotted name in a text**, `MIDDLEWARE = ["accounts.middleware.Trace"]`: a row of the site kind
  `text`. Such a row is tied to no entry: it is saved, but no route list shows it.

A row is tied to the entries that have the line as their own, and else to the entries registered
on the same object, such as the routes of `app`. A tie is not a call: it says that the function is
registered beside the routes, not that it runs for them. A value under a keyword, `sender=Model`,
is no row of its own, and a decorator of a package gives none. A value that names no definition is
counted on the object (`unresolved_values`); a name that Python binds in every module, as `__name__`
in `Flask(__name__)`, is no such value.

### PHP

- **A name as a value**, `$app->add([Auth::class, 'check'])`, and a class named in an attribute,
  `#[UseGuard(AuthGuard::class)]` on a controller or on one of its routes. When a method of that class holds a dangerous call, its
  weakness stands under its own `function` entry: the row says which routes name the class, and gives them no weakness.
- **A called factory**, `$app->add(Auth::limit(10))`: the row has `result_handed`, and its definition is the factory `limit`.
- **An inline function**, `$app->add(function ($req, $next) { ... })`.
- **A namespaced name in a string or in a file that is no program**, `'App\Guard\AuthGuard'` in a list
  or a class under `services:` in `config/services.yaml`: a row of the site kind `text`. Such a row is
  tied to no entry: it is saved, but no route list shows it.

A row is tied to the entries that have the line as their own, such as the routes of a marked
controller, and else to the entries registered on the same object. A route that an attribute
registers is on no object: beside `$app->registerControllers([Shop::class])`, a line
`$app->add([Auth::class, 'check'])` is tied to no route of `Shop`. A tie is not a call: it says
that the function is registered beside the routes, not that it runs for them. A variable bound to a
closure, `$check = function (...) { ... }; $app->add($check)`, gives the row of that closure. A value
that names no definition, such as a parameter or an array element, is counted on the object
(`unresolved_values`), not saved. `$app->mount('/reports', Reports::class)` is no entry today, so
the rows beside it are tied to `function` entries or to none
([issue 271](https://github.com/zazzcode/zazzles/issues/271)).

## Planned work

This is not in this build:

- A later step shows a registered function beside a route, only when it is settled that the function runs for that route. Until then its
  routes are not established. A scan without a decision model will show the hand-overs that are not settled only as a count.
- A further step asks the decision model what the code cannot prove, such as a router mounted on another, a hook on a server, a list of
  providers or a list in the settings, at a high bar of confidence, so that its answer filters out code that does not run for requests.
- **The routes of a middleware function on its card.** A function that two or more entries reach already has one card with every weakness
  inside it. A function that is only handed over, such as `audit`, stands at its own entry until a later step establishes its routes. Then
  it gets one card with these routes listed once ("Runs for 2 routes") and both weaknesses below. Each weakness keeps its own status, line
  and evidence, and repairing one does not close the other.

## Known cases in the samples

- **juice-shop:** three routes whose middleware sets `UserId` from the token are no mass-assignment findings, because the middleware of an
  Express route is read ([sample notes](../../samples/juice-shop/README.md)).
- **juice-shop, `notify()`, and DVWA, `dvwaHtmlEcho()`:** two shared helpers, each shown once with all of its callers
  ([both examples](../interpreting-results.md#where-each-problem-is-shown)).
- No pinned sample row yet for a weakness inside middleware.
- Open cases are issues: [269](https://github.com/zazzcode/zazzles/issues/269) and [271](https://github.com/zazzcode/zazzles/issues/271) (routes
  that are no entry today, so nothing is tied to them).

## Read more

- [Registered functions](../findings-schema.md#registered-functions): every saved field, with an example.
- [Shared code and middleware](../interpreting-results.md#shared-code) in the report.
- [Supported scenarios](../detection-capabilities.md#supported-scenarios), rows 5 to 9: middleware, factories, lists and guards by language.
