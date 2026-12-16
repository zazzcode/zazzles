# Routes of Node servers without the name of a framework

## Capability and authorization

A route is found by the form of the call, in every Node framework in which a route is a call. Ordered by the owner on 2026-12-16: one
general solution, Express first, and the Fastify and Hapi reader moved onto it once the solution is confirmed. It brings the JavaScript part of
[handler registration](detection-parity/package-1-following-code/13-handler-registration.md#6-13b-a-framework-nobody-knows) (13b) forward and does most
of [issue 266](https://github.com/zazzcode/zazzles/issues/266). Same branch and pull request as the [Fastify and Hapi plugins](fastify-hapi-plugins.md).

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [general detection](../../standards/general-detection.md),
[tracing](../../standards/tracing.md), [testing](../../standards/testing.md), and what was tried before:
[routes of Node servers](../../learnings/detection-generalization/finding-routes-of-node-servers.md).

## Problem

The scanner knew a server only when it could prove which package made it. These common forms gave no entry and no gap:

```js
module.exports = (app) => { app.get('/a', handler) }                 // a route file
class Server { constructor() { this.app = express(); this.app.get('/a', this.show) } }
const router = new Router(); router.get('/a', async (ctx) => {})     // Koa, Hono, Restify
```

And `app.get('/a', asyncHandler(async (req, res) => {}))` gave an entry whose handler was not read.

## Behavior

1. **The form of a route is read in one place,** `readRouteShape`, for every framework: `x.get('/path', handler)` with any verb or `all`,
   `x.route('/path').get(handler)`, and `x.route({ method, url, handler })`, also with `path`. A path can come from a constant.
2. **The readers that know a framework run first.** The general reader takes the calls that they left, and tells the framework as
   `unknown`. So a name adds precision (prefix, hooks, logins, parts of the request), not reach.
3. **What `x` is, is not asked,** only whether it can be no server: what a package itself is (`axios.get`, `$.get`), a name that the code does
   not define, an object or class of the project. Files of tests are left out.
4. **Each parameter of the handler can hold input,** and so can what a method of it returns, `c.req.query('f')`. The second parameter is also the
   response, so that `res.send(html)` is checked.
5. **Each such record has the gap `framework_unknown`.** What runs before the handler is not read, so the result is never Protected and never Not
   Applicable because of a safe answer. An unsafe answer stands: the model saw the handler.
6. **A handler inside a function that is not read** is read, for Express too: `asyncHandler(fn)`, `validate(schema, fn)`. The gap
   `unresolved_wrapper` follows the same rule as in 5. A handler can also be a method, `this.show` or `this.show.bind(this)`.
7. **A handler, path or verb that is not read** leaves the gap `node_route_unresolved`. A path that does not show a `/` counts only when the same object
   has a route that is read. A call whose result is used, `return api.post('/login', body)`, is a request and not a route.

Both gaps no longer stop the question to the model. That changes the older rule that an unread wrapper alone gives Review, and follows the
tracing standard: the model decides, and unread code is a limit.

**Different from 13b:** the plan has "at most Review" for an unknown framework. Here an unsafe answer is Confirmed, because most of these entries are
ordinary Express code under another name. The owner can still choose the stricter rule; it is one condition in `applyPolicy`.

No question, answer choice, protocol or saved field changes.

## Out of scope

- Paths from a loop or a table on an unknown object, `for (const p of PATHS) x.get(p, handler)`: nothing is shown. Package 1 owns loops.
- The prefix of a router that is not followed: the path is shown without it.
- Responses of other frameworks, such as `ctx.body = html` or `c.html(html)`: no record for XSS.
- Login, authorization and field validation of an entry with framework `unknown`.
- Frameworks with decorators ([issue 237](https://github.com/zazzcode/zazzles/issues/237)), and other languages.

## Tests

`general_routes_test.go` in `scan/internal/langjs`: five frameworks and an invented one, the forms above, calls that look the same and are no route, twelve
dangerous calls that all carry the limit, wrapped handlers, files of tests. `unread_around_test.go` and the policy tables in `scan/internal/judge`: no
Protected with either gap. The tests of Fastify, Hapi and Express pass; where one expected a gap at a route that is now read, it expects the route.

## Results

- The pass rule stood before the first paid request. 44 requests with `gpt-6-luna` on small examples: Koa, Hono, Restify, an invented framework, Express in a
  class field, plain Express and a wrapped handler. With the final rules, all 13 judged unsafe calls (command and SQL) are Confirmed, and none of the safe ones (a
  program without a shell, a query with a parameter, a checked value) is.
- One early build confirmed a checked value, because a method of the request counted twice. That is fixed, and the repeated check passed.
- The 37 forms that were taken from issue 266: 36 give the route with its record; only the loop gives nothing.
- 13 saved applications: no entry, record or gap changed.
- Generated files: 1,000 routes in one file 4.3 s and 190 MB, 300 route files with 5 routes each 1 s and 420 MB.
