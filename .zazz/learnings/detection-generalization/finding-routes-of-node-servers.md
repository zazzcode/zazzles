# Finding routes of Node servers

**Finding:** do not try to follow every way in which code hands a server on. Find a route by the form of its call, without asking what the object
is and without the name of a framework. Follow a server only to add what belongs to its framework. This was learned with Fastify and Hapi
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
| Follow the usual ways. For all others, leave a gap at each call that looks like a route on something unknown | Better. All examples of both reviews give their route or a gap. But the routes of Express, Koa and others were still missing |
| Read each call that looks like a route, for every framework. Each parameter of the handler can hold input. The model decides; the result is never Protected | **Accepted.** 36 of 37 forms of [issue 266](https://github.com/zazzcode/zazzles/issues/266) give their route, before that nearly none. The Fastify and Hapi reader keeps only prefix and hooks |

## What to keep in mind

1. **A list of ways never ends.** When a review finds one more way, ask which rule makes the list unnecessary. Do not add the way.
2. **Silence is the error, not the missing route.** A gap tells a person where to look.
3. **An HTTP client looks the same:** `api.post('/login', body)`. Two signs tell it apart without a list of packages: its last argument is no
   function of the project, and the code uses the result (`return`, `await`, `.then`). Nobody uses the result of a registration.
4. **A wrongly credited hook or login is worse than a missed one,** because it hides a missing check. Two results of one `build()` are two
   servers although one call makes them. So a hook counts only on the name that the route stands on. Under another name of the server it
   leaves a gap.
5. **"Read" must mean read.** In the guard rules of Express ([pull request 262](https://github.com/zazzcode/zazzles/pull/262)), a router that
   was passed to a function counted as read although nobody had looked into the function. A login was then credited to an open router. A
   shortcut of this kind is the same error as silence.

6. **A route is three values and a place.** Path, verb and handler are read by one function for values, wherever they stand, and the place is
   the way over the mounts. This replaced three special readers and took the forms of issue 271 from 36 to 88 of 102
   ([specification](../../specifications/scan/node-route-values.md)).
7. **Keep the row.** When a path and a handler come from one table, each must know its row. Two lists that are read alone give wrong pairs.
8. **A general reader asks more calls.** To look for a mount at every call doubled the time for an application with one bundled library. Files that load
   nothing of the project, are not loaded and register nothing are left out. Measure with a real application, not only with generated files.
9. **What is found newly must not be credited newly.** With the mounts, logins in more calls came into reach and were credited at first. A route
   that is found is a gain, a login that is credited is a claim.

## Other Node frameworks

Checked on 2026-12-16 with six small handlers each, two unsafe and four safe. Koa, Hono, Restify and Express were also judged by the model.

| Framework | How a route is made | Today | Does this learning apply? |
| --- | --- | --- | --- |
| Fastify, Hapi | a call on a server | read; prefix and hooks on the usual ways | Done |
| Express 4 and 5 | a call on an application or router | read, with the path of its mounts; logins when the variable is in the same file | Done. Both versions make and pass applications in the same way |
| Koa with `@koa/router`, Hono, Restify | a call on a router or server | read by the form of the route, without code for them | Done |
| NestJS and other frameworks with decorators | a decorator on a method, `@Get('/x')` | [issue 237](https://github.com/zazzcode/zazzles/issues/237) | No. The decorator stands at the handler, and no object has to be followed |
| Next.js | the place and the exports of a file | read | No, for the same reason |

## Must each framework have its own code?

No (owner's question, 2026-12-16). The shape of a route is the same in all frameworks of the second and third group above, so one rule can find it without
the name of the framework. This is the [goal of this series](README.md), and [handler
registration](../../specifications/scan/detection-parity/package-1-following-code/13-handler-registration.md) plans it. What differs between
frameworks falls into three questions:

| Question | Example | Who can answer it |
| --- | --- | --- |
| Where does user input come in? | `req.query.d`, `ctx.query.d`, `c.req.query('d')` | The decision model, from the code of the handler |
| Can an input change the dangerous call? | `exec('ls ' + d)` | The decision model, as today |
| Does a login or hook surely run before the handler? | the order of hooks and middleware | Only code that knows the framework. Without it the result says so and is never Protected |

So support for a framework adds precision, not reach.

**Result.** With `gpt-6-luna`, the unsafe command and SQL calls in Koa, Hono, Restify, an invented framework and Express in a class field are Confirmed, and the
safe ones are not. The model needs no name of a framework: it reads `ctx.query.d` and `c.req.query('d')` like `req.query.d`. One error came from Go, not
from the model: a method of the request counted twice, once as an unknown call, and that hid a check from the facts.

## Not measured

How often each form occurs in real applications. None of the 13 saved applications uses Fastify or Hapi, so those results come from tests and
small written examples.

The rules stand in [routes without the name of a framework](../../specifications/scan/general-node-routes.md) and the [Fastify and Hapi
specification](../../specifications/scan/fastify-hapi-plugins.md). The code is `general_routes.go` and `node_servers.go` in `scan/internal/langjs`.
