# Middleware by language and by kind of entry

[How Code Scan works](../how-it-works.md) · [The routes of a middleware](middleware-routes.md) · Next: [Following values](following-values.md)

**In each language Code Scan saves the lines that hand over a function of the project. The form of such a line does not say when the function
runs.** This page lists the forms that are saved and those that are not. The weakness inside the function is
[found either way](middleware.md); the one exception is under [PHP](#php).

A saved line can be **tied** to entries: to the route that it belongs to, as in `app.get('/a', check, show)`, or else to all routes on the same
object, as in `app.use(check)`. A tie is not a call. Express runs `app.use(check)` only for the routes after it, and the tie has the
earlier ones too.

| Form | JavaScript, TypeScript | Python | PHP |
|---|---|---|---|
| A name | `app.use(check)` | `app.before_request(check)` | `$app->add([Auth::class, 'check'])` |
| A mark, tied to its routes | `@UseGuards(AuthGuard)` | `@login_required`, defined in the project | `#[UseGuard(AuthGuard::class)]` |
| A function without a name | `app.use((req, res, next) => ...)` | `bus.use(lambda req: ...)` | `$app->add(function ($req) { ... })` |
| The result of a call. The line then names the function that is called, not the one it returns | `app.use(limit(10))` | `app.before_request(limit(10))` | `$app->add(Auth::limit(10))` |
| A full name in a text, tied to no route | Not saved | `MIDDLEWARE = ["accounts.middleware.Trace"]` | `'App\Guard\AuthGuard'`, in PHP, or in `config/services.yaml` when `composer.json` maps the namespace |

A value that leads to no function, such as a parameter, gives no line. On an object with routes it is counted.

## JavaScript and TypeScript

- **The order is read in two cases.** An Express function that is recorded as an access check, such as a login that can stop the request, and
  a Next.js `middleware.ts` get "Runs before the handler".
- **A record on an Express route shows the code of the middleware before it,** so the model sees a check there. In juice-shop, three routes whose
  middleware sets `UserId` from the token are no mass-assignment findings for this reason ([sample notes](../../samples/juice-shop/README.md)).
- **Not saved:** a class in a provider list, such as `{ provide: APP_GUARD, useClass: SessionGuard }`.
- **No route today:** `hub.route('/orders', list)`, so the lines beside it are tied to no route
  ([issue 269](https://github.com/zazzcode/zazzles/issues/269)).

## Python

- **The order of the marks counts.** Python applies the nearest one first. `@login_required` below `@app.route('/x')` is tied to `/x`. Written
  above, it does not run for that route and is not tied to it. A mark of a package gives no line.
- **A mark can also hand a function to an object:** `@bus.before` on `check_token` gives a line on `bus`.
- **In a call with a path, the last function without a keyword is the handler.** `app.get('/a', audit, show)` and
  `app.get('/a', show, guard=audit)` give `function audit` and a line tied to `GET /a`
  ([which function is the handler](../python-support.md#which-function-is-the-handler)).
- **`app.use('/shop', audit)` is read as a route.** The weakness stands under `ALL /shop`, and no line is saved.

## PHP

- **In a call with a path, the first function is the handler,** unless it stands under a named argument. With `$app->get('/a', 'audit', 'show')`
  the weakness of `audit` stands under `GET /a` with no line, and a command, SQL or a file path in `show` under `function show`. HTML that
  `show` returns is then **not found**.
- **`$app->use('/shop', 'audit')` is read as a route,** `ANY /shop`, and no line is saved.
- **A route that a mark registers is on no object.** `$app->add(...)` beside `$app->registerControllers([Shop::class])` is tied to no route of
  `Shop`.
- **A function without a name in a file that a visitor can open** has a [card](shared-code.md): the file's own entry, such as `/index.php`,
  is a second caller.
- **No route today:** `$app->mount('/reports', Reports::class)` ([issue 271](https://github.com/zazzcode/zazzles/issues/271)).

<a id="one-example-for-each-kind-of-entry"></a>

## HTTP, GraphQL, gRPC and queues

Each `trace` runs a command with a value from outside. The weakness is found each time, under `function trace`:

| Kind | The line | What the report says about it |
|---|---|---|
| HTTP | `shop.use(trace)` | The routes on `shop`, not whether it runs for them |
| GraphQL, Apollo Server | `new ApolloServer({ typeDefs, resolvers, plugins: [{ requestDidStart: trace }] })` | The queries of the server, not whether it runs for them |
| GraphQL, another library | `applyMiddleware(createSchema({ typeDefs, resolvers }), trace)` | The line is not saved, at most counted |
| gRPC, `@grpc/grpc-js` | `new grpc.Server({ interceptors: [trace] })` | The line, and "Routes: not established" |
| Queue, an unknown library | `bus.use(trace)` | The line, and "Routes: not established" |

The Apollo queries have the gap `graphql_config_unresolved` and the gRPC methods `grpc_interceptor_unresolved`: something runs around them that
was not read.

## Read more

- [Registered functions](../findings-schema.md#registered-functions): every saved field, with an example.
- [Supported scenarios](../detection-capabilities.md#supported-scenarios), rows 5 to 9: middleware, factories, lists and guards.
