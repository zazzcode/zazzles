# Which routes does a middleware run for?

[How Code Scan works](../how-it-works.md) · [Middleware](middleware.md) · Next: [Middleware by language](middleware-by-language.md)

**For most middleware the report does not say.** It says "Routes: not established", or "2 routes are recorded on `app`; whether it runs for
them is not established". It names the line that hands the function over, and you decide with the code. We looked for a reliable way to name
the routes and found none, so Code Scan has no route finder.

Two cases say more. When the scan [followed a route into the function](middleware.md#where-the-weakness-stands), the weakness stands at that
route. And where the reader for Express or Next.js read the order, the line says "Runs before the handler (read by the scan)".

## Why a list of routes would not help

```js
// server.js
const express = require('express')
const app = express()
function trace (req, res, next) {
  if (req.path.startsWith('/admin/')) console.log(req.headers.authorization)
  next()
}
app.use(trace)
app.get('/orders', (req, res) => res.send('ok'))
app.get('/admin/users', (req, res) => res.send('ok'))
```

Express runs `trace` for both routes. The weak line, which writes a credential to the log, runs only for `/admin/users`. A correct list for the
**function** would name `/orders` too, where nothing is wrong.

Real code looks like this. In one Django application that we use in development, four middleware functions have a weakness. By our reading of the
code, each function runs for nearly every request, and its weak line for only 2 to 4 of the 287 entries. We did not start the application.

**A wrong list does harm.** It sends you to routes that are not affected, and a route that is missing from it looks clean.

## What we tried

- **Rules over the code.** A line can name a function that a wrapper drops, or that runs only once at the start. Each new rule met another form
  that broke it ([why a line gives no route](../../../.zazz/learnings/report-shared-code-middleware/registration-gives-no-route.md)).
- **A saved fact: which function does the line really run?** The next review found more causes of wrong routes, and the work was stopped.
- **Asking the decision model.** Two paid tests failed. In the second one, with 100 new cases, two wrong routes passed, although an answer counted only
  when the model gave it again with the options in reverse order ([both
  tests](../../../.zazz/learnings/report-shared-code-middleware/asking-the-model-for-routes.md)).

The code that decides is inside the framework, and Code Scan does not read packages.

## What you do instead

**You read the report.** Open the weak line and read the conditions before it, such as the path, the method or a header. Then read the line that
hands the function over. In the example, `/admin/` answers the question.

**You repair, as a person or with a coding agent.** The repair is made once, in the function. To test it:

1. Find a request that runs the weak **line**, not only the function. Here it is `GET /admin/users` with an `Authorization` header.
2. Send the same request before and after the repair, and compare the effect: the credential is in the log, then it is not.
3. This proves the repair for that request only. Check the other conditions, the other lines that hand the function over, and its callers.

If you find no such request, that does not show that the line is unreachable. The [Agent's
packet](../../agent/code-scan-evidence.md#registered-functions) gives a coding agent the lines and the same advice.

**You judge the risk,** for a finding in Review, for a repair that somebody else made, or after a leak. You may need every route and every condition,
and the report does not have them. Take the weak line, its conditions and the words "not established" as the open question, and answer it in
the code of your framework and your application.

## What it costs

- **A weak middleware can stand too low in the order of repairs.** Repairs with the same result are ordered by the entries that they affect. Here
  the report says "1 affected entry", which is the function itself, however many routes run it. Findings in Review have no such count at all.
  No repair is left out.
- **You do the last step by hand,** for each such function.

## No promise of protection

No sentence says that a middleware protects a route, also not "Runs before the handler". A login check that the scan read can count in the
result of one finding, [for its own claim only](../interpreting-results.md#status-and-check-answer). On a route of an unknown framework, what
runs before the handler was not read, so its records are never Protected.
