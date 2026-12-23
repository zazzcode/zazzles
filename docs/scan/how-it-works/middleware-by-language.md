# Middleware by language and by kind of entry

[How Code Scan works](../how-it-works.md) · [The routes of a middleware](middleware-routes.md) · Next: [Following values](following-values.md)

**In each language Code Scan saves lines that hand over a function of the project, but not every one. The form of such a line does not say when the function
runs.** This page lists the forms that are saved and those that are not. The scan looks for weaknesses inside the function whether its line is
saved or not. Of the HTML that it returns, [some forms are not found](#html-that-a-middleware-returns).

A saved line can be **tied** to entries: to the route that it belongs to, as in `app.get('/a', check, show)`, or else to all routes on the same
object, as in `app.use(check)`. A tie is not a call: Express runs `app.use(check)` only for later routes, the tie has all.

| Form | JavaScript, TypeScript | Python | PHP |
|---|---|---|---|
| A name | `app.use(check)` | `app.before_request(check)` | `$app->add([Auth::class, 'check'])` |
| A mark (a decorator, or an attribute in PHP), tied to its routes | `@UseGuards(AuthGuard)` | `@login_required`, defined in the project | `#[UseGuard(AuthGuard::class)]` |
| A function without a name | `app.use((req, res, next) => ...)` | `bus.use(lambda req: ...)` | `$app->add(function ($req) { ... })` |
| The result of a call | `app.use(limit(10))` | `app.before_request(limit(10))` | `$app->add(Auth::limit(10))` |
| A full name in a text, tied to no route | Not saved | `MIDDLEWARE = ["accounts.middleware.Trace"]` | `'App\Guard\AuthGuard'`, in PHP, or in `config/services.yaml` when `composer.json` maps the namespace |

**The result of a call:** a weakness in the returned function stands under its own entry, `(no name)` with file and line when it has no name.
The report says there: "Registered function `limit()`, its result handed to `app`".

**A line on a parameter,** as in `function init (app) { app.use(audit) }`, is saved when the project calls it directly by a plain name, as in `init(app)`, and this
`app` has a route or another saved line. The report then says "Routes: not established". Otherwise it names no line, as with `mw.init(app)`,
`require('./init')(app)` or a second function between the two. A command in `audit` is found in both cases.

**Only counted:** a value that leads to no function, such as `cors()`, is counted when another line on the object is saved.

<a id="html-that-is-missed"></a>

## HTML that a middleware returns

A middleware can answer the request itself, for example with an error page. In Python and PHP the scan finds the HTML in the text that it
returns when the text holds **markup and a value read from the request**: `return '<b>' + request.args['x']`. A plain parameter is not enough,
because `def badge(name): return '<b>' + name` is a helper. In JavaScript and TypeScript it finds a response that says it is HTML.

Whether the server sends a returned text was not read (gap `returned_text_unread`). So without a model the result is Review. With a model, the
scan asks whether the text is sent as HTML.

We ran each form twice, as middleware and as the handler of a route, with a value `x` of the request:

| | Found in both | Found in neither |
|---|---|---|
| JavaScript, TypeScript | `res.send(html)`, `res.write(html)`, `res.end(html)`; in a `middleware.ts`, `new Response(html, ...)` and `new NextResponse(html, ...)` with the type `text/html` | A returned text, `ctx.body = html` and `c.html(html)`, run with Fastify, Koa and Hono ([issue 269](https://github.com/zazzcode/zazzles/issues/269)) |
| Python | A returned `'<b>' + x`, an f-string, `(html, 403)`, `Response(html)`, `make_response(html)`, `HTMLResponse(html)`, `HttpResponse(html)`, `HttpResponseForbidden(html)` | `resp.set_data(html)`, `abort(403, html)`, a `lambda` that returns HTML |
| PHP | `echo $html`, `new Response($html)`, a returned `'<b>' . $x`, `"<b>$x</b>"` or `sprintf('<b>%s</b>', $x)` | The result of a helper that is returned as it is, `return page($x)` |

**Found only in a route,** in Python and PHP: a returned text whose value is a plain parameter, such as `name` in `def show(name)`. In a route it
comes from the address. Other forms were not run.

## JavaScript and TypeScript

- **The order is read in two cases.** An Express function that can end the request itself, such as a login check, and a Next.js
  `middleware.ts` get "Runs before the handler".
- **A record on an Express route shows the code of the middleware before it,** so the model sees a check there.
- **Not saved:** a class in a provider list, such as `{ provide: APP_GUARD, useClass: SessionGuard }`.
- **Not read as a route:** `hub.route('/orders', list)`, so the lines beside it are tied to no route
  ([issue 271](https://github.com/zazzcode/zazzles/issues/271)).

## Python

- **The order of the marks counts.** Python applies the nearest one first. `@login_required` below `@app.route('/x')` is tied to `/x`. Written
  above, it does not run for that route and is not tied to it. A mark of a package gives no line.
- **A mark can also hand a function to an object:** `@bus.before` on `check_token` gives a line on `bus`.
- **In a call with a path, the last function without a keyword is the handler.** `app.get('/a', audit, show)` and
  `app.get('/a', show, guard=audit)` give `audit` an entry of its own and a line tied to `GET /a`
  ([which function is the handler](../python-support.md#which-function-is-the-handler)).
- **`app.use('/shop', audit)` is read as a route,** in PHP too. The weakness stands under `/shop`, and no line is saved.

## PHP

- **In a call with a path, the first function is the handler,** unless it stands under a named argument. With `$app->get('/a', 'audit', 'show')`
  the weakness of `audit` stands under `GET /a` with no line, and a command, SQL or a file path in `show` under `show` itself. HTML that
  `show` returns is found there when it holds a value read from the request.
- **A route that a mark registers is on no object.** `$app->add(...)` beside `$app->registerControllers([Shop::class])` is tied to no route of
  `Shop`.
- **Not read as a route:** `$app->mount('/reports', Reports::class)` ([issue 272](https://github.com/zazzcode/zazzles/issues/272)).

In Python and PHP, a function without a name can stand under the code that it is written in: the file `/index.php`, or `create_app`. When it also
has an entry of its own, it has a [card](shared-code.md). The second entry holds the function; it does not have to call it.

<a id="one-example-for-each-kind-of-entry"></a>

## HTTP, GraphQL, gRPC and queues

Each `trace` runs a command with a value from outside. The weakness is found each time, under `trace` itself:

| Kind | The line | What the report says about it |
|---|---|---|
| HTTP | `shop.use(trace)` | The routes on `shop`, not whether it runs for them |
| GraphQL, Apollo Server | `new ApolloServer({ typeDefs, resolvers, plugins: [{ requestDidStart: trace }] })` | The queries of the server, not whether it runs for them |
| GraphQL, another library | `applyMiddleware(createSchema({ typeDefs, resolvers }), trace)` | The line is not saved, at most counted |
| gRPC, `@grpc/grpc-js` | `new grpc.Server({ interceptors: [trace] })` | The line, and "Routes: not established" |
| Queue, an unknown library | `bus.use(trace)` | The line, and "Routes: not established" |

## Read more

- [Registered functions](../findings-schema.md#registered-functions): every saved field, with an example.
