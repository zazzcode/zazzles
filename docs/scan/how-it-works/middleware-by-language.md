# Middleware by language and by kind of entry

[How Code Scan works](../how-it-works.md) · [The routes of a middleware](middleware-routes.md) · Next: [Following values](following-values.md)

**In each language Code Scan saves lines that hand over a function of the project, but not every one. The form of such a line does not say when the function
runs.** This page lists the forms that are saved and those that are not. For JavaScript, TypeScript, Python and PHP the scan can look
inside a function even if it saves no such line, but [some HTML is missed](#html-that-is-missed).
[Java](#java) records a handoff separately from any call it can follow.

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

## HTML that is missed

We ran each form twice, as middleware and as the handler of a route, with a value `x` of the request:

| | Found in both | Found in the route, **missed in middleware** |
|---|---|---|
| JavaScript, TypeScript | Express `res.send(html)`, `res.write(html)`, `res.end(html)` | Next.js `middleware.ts`: `new Response(html, ...)`, `new NextResponse(html, ...)` |
| Python | FastAPI `HTMLResponse(html)`, Django `HttpResponse(html)` | Flask: a returned `'<b>' + x`, an f-string, `(html, 403)`, `Response(html)`, `make_response(html)`. Django: `HttpResponseForbidden(html)` |
| PHP | `echo $html`, `new Response($html)` | A returned `'<b>' . $x`, `"<b>$x</b>"` or `sprintf('<b>%s</b>', $x)` |

Also missed in PHP middleware: the request to another server in `file_get_contents($_GET['u'])`. Only its file path is recorded. With
`$_GET['url']`, or with `'http://' .` before the value, both are. Other forms were not run.

## Java

Suppose `Hooks` and `Bus` are top-level classes in the same file. In an instance method of `Hooks` you write

```java
final Bus bus = new Bus();
bus.install(this::observe);
```

Code Scan can save the call to `install`, the binding of `bus` and the definition of `observe`. The names can
change. The example requires one private instance method `observe` with no parameters, and an earlier
local `final` binding constructed directly as shown. The receiving object has no route in this example.
The saved line gives you a place to inspect. It does not say that the method runs before a handler or protects it.

The class containing the handoff must have no recorded handler, explicit superclass or implemented interface.
A separate call to `this.observe()` removes this untied registration from the list. An unknown receiver,
an overload or an assigned method reference cannot supply this proof. The reader can also omit a line
when another call with the same name and argument count could refer to the method. It follows a method body only through a
[supported Java entry or call](../running-scans.md#java-scan-scope-and-coverage).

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
  `show` returns is missed, as in middleware.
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
