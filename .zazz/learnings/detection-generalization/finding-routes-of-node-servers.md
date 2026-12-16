# Finding routes of Node servers

**Finding:** do not try to follow every way in which code hands a server on. Follow the usual ways to read routes, and look from the other
end for everything else: a call that looks like a route, on something that is not known, leaves a gap. This was learned with Fastify and Hapi
in [pull request 263](https://github.com/zazzcode/zazzles/pull/263) on 2026-12-16 and holds for each framework in which a route is a call.

## The problem

In most Node frameworks a route is a call on an object: `app.get('/x', handler)`. The scanner has to know that `app` is a server, and code can
hand that object on in endless ways:

```js
this.app = app                                   // a field
module.exports = { app }                         // another file
const app = build()                              // the result of a function
require('./routes')(app)                         // an argument, under any name
build().then(app => { app.get('/y', handler) })  // a callback
```

A way that the scanner does not know costs the route. Worse, the report says nothing, so it looks clean.

## What was tried

| Approach | Result |
| --- | --- |
| Look for variables with the name `app`, `router` or `fastify` | Not used. A name proves nothing, and `function add(x)` is missed |
| Follow each known way, and keep a list of uses that add nothing (`listen`, `export`, `console`) | **Failed.** Review 1 found missing ways, they were added, and review 2 found six more serious errors. Each lost routes without a word. The time also grew with the square of the servers in a file: 500 servers took 50 s |
| Follow the usual ways. For all others, leave a gap at each call that looks like a route on something unknown | **Accepted.** All examples of both reviews give their route or a gap. 500 servers take 1.6 s |

## What to keep in mind

1. **A list of ways never ends.** When a review finds one more way, ask which rule makes the list unnecessary. Do not add the way.
2. **Silence is the error, not the missing route.** A gap tells a person where to look.
3. **An object that is surely something else must not give a gap.** An HTTP client looks the same: `api.post('/login', body)`. The rule leaves
   out what a package makes (`axios.create()`), an object or class of the project, and projects without the framework. A client whose
   origin is not visible, `constructor(private http: HttpClient)`, still gives a gap too many.
4. **A wrongly credited hook or login is worse than a missed one,** because it hides a missing check. Two results of one `build()` are two
   servers although one call makes them. So a hook counts only on the name that the route stands on. Under another name of the server it
   leaves a gap.
5. **"Read" must mean read.** In the guard rules of Express ([pull request 262](https://github.com/zazzcode/zazzles/pull/262)), a router that
   was passed to a function counted as read although nobody had looked into the function. A login was then credited to an open router. A
   shortcut of this kind is the same error as silence.

## Other Node frameworks

Checked offline on 2026-12-16 with one small unsafe handler each, with the code of pull request 263.

| Framework | How a route is made | Today | Does this learning apply? |
| --- | --- | --- | --- |
| Fastify, Hapi | a call on a server | usual ways read, all others leave a gap | Done |
| Express 4 and 5 | a call on an application or router | read when the variable is in the same file. An application in a field gave no route and no gap, in both versions | **Yes.** Both versions make and pass applications in the same way, so one rule fits both. Forms with examples: [issue 266](https://github.com/zazzcode/zazzles/issues/266) |
| Koa with `@koa/router`, Hono, Restify | a call on a router or server | not supported: no route and no gap | Yes, when support is added. Start with the gap, then read the usual ways |
| NestJS and other frameworks with decorators | a decorator on a method, `@Get('/x')` | [issue 237](https://github.com/zazzcode/zazzles/issues/237) | No. The decorator stands at the handler, and no object has to be followed |
| Next.js | the place and the exports of a file | read | No, for the same reason |

## Must each framework have its own code?

No (owner's question, 2026-12-16). The shape of a route is the same in all frameworks of the second and third group above, so one rule can find it without
the name of the framework. This is the [goal of this series](README.md), and [handler
registration](../../specifications/scan/detection-parity/package-1-following-code/13-handler-registration.md) plans it. What differs between
frameworks falls into three questions:

| Question | Example | Who can answer it |
| --- | --- | --- |
| Where does user input come in? | `req.query.d`, `ctx.query.d`, `c.req.query('d')` | The decision model, from the code of the handler. Not tested yet |
| Can an input change the dangerous call? | `exec('ls ' + d)` | The decision model, as today |
| Does a login or hook surely run before the handler? | the order of hooks and middleware | Only code that knows the framework. Without it the result says so and is never Protected |

So support for a framework should add precision, not reach: without it a route still gives an entry, in Review.

## Not measured

How often each form occurs in real applications. None of the 13 saved applications uses Fastify or Hapi, so those results come from tests and
small written examples.

The rules stand in the [Fastify and Hapi specification](../../specifications/scan/fastify-hapi-plugins.md), and the reason stands also at the top of
`scan/internal/langjs/node_servers.go`.
