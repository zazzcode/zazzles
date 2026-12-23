# Before and after: what a report shows now

[Middleware and shared code](README.md) · Before: [The tradeoffs](tradeoffs.md) · Next: [One card for each function](one-card-per-function.md)

**In short.** Before, a weakness in shared code stood under one of the routes that reach it, and one function could stand in two places.
Now the function stands once, with all its weak lines and every route that the scan followed into it. A middleware is shown with the line that
hands it over.

An **entry** below is a place where data comes in: a route, a resolver, or a function that the project never calls itself. **Review** means that a
person has to look.

## A small program

```js
const express = require('express')
const { exec } = require('child_process')
const app = express()

function audit(req, res, next) {
  exec('logger ' + req.query.user)
  next()
}

function archive(name, note) {
  exec('tar cf /backup/files.tar ' + name)
  if (note) exec('logger ' + note)
}

app.use(audit)
app.get('/photos', (req, res) => { archive(req.query.name); res.end('ok') })
app.get('/orders', (req, res) => { archive(req.query.name, req.query.note); res.end('ok') })
app.get('/health', (req, res) => res.end('ok'))
app.listen(3000)
```

Lines 6, 11 and 12 each put a value from the request into a shell command. So there are three weaknesses to repair. Two are in a
helper, and one is in a middleware that runs for all three routes.

We scanned this program with two builds of the scanner, free, without a model. The quotes are shortened. Three smaller items about
input validation are left out.

**Before** (commit `94997322`, 2026-12-18). The report had a list of shared lines, and showed each problem
under one of the routes that reach it:

```text
Middleware is not listed in this report. That no middleware is listed proves nothing about an entry.
Operation at app.js:11, in function archive(name, note) { · reached by 2 entries · 0 findings · 2 to review

HTTP route  GET /orders        Command Injection · review (1)     <- line 12
HTTP route  GET /photos        Command Injection · review (1)     <- line 11, "stands for 2 records from 2 entries"
Function    audit (app.js)     Command Injection · review (1)     <- line 6
```

(The arrows are ours.) The two weak lines of `archive()` stood under two different routes. Line 11 also affects `/orders`, but its
evidence was under `/photos`. The weakness in `audit()` was found. The line `app.use(audit)` stood only among the quoted source,
with no word on what it does.

**Now** (commit `5832b1df`, 2026-12-23, [PR 518](https://github.com/zazzcode/zazzles/pull/518)):

```text
Function  archive()  app.js:11, 12    2 Review    2 routes
  2 problems at this place. Each needs its own repair and its own check.
  Line 11  Command Injection · affects 2 routes
  Line 12  Command Injection · affects 1 route · reached by 1 of the 2
  GET /orders   line 11: Review · line 12: Review
  GET /photos   line 11: Review

Function  audit (app.js)              Command Injection · review (1)
  Registered function audit(), handed to app at app.js:15. 3 routes are recorded on app;
  whether it runs for them is not established.
```

A reader sees one function to open, two lines to repair and two routes to check. For `audit()` the reader sees the line to open.
Whether it runs for the three routes is still the reader's question.

## A real application

`notify()` in [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) sends a webhook at line 18 of `lib/webhook.ts` and
writes a log line at line 40.

| | The function in the report |
|---|---|
| [Published report](https://github.com/zazzcode/zazzles/tree/94997322dac982f165ecc511279c5b7044983241/docs/samples/juice-shop) of 2026-12-03 | 112 records from 42 routes, folded into two rows. Both stood under `GET /.well-known/security.txt`, the route that happened to come first |
| Free scan with the build of PR 518 | One row, `notify()`, lines 18 and 40: 3 problems, 43 routes and 1 function entry behind it |

The scanner also changed in other ways between the two, so the number of routes is not the point. The place is: a webhook helper
was filed under a route for a text file.

## Why it was needed

- **The work was misplaced.** A weak helper was filed under one of the routes that reach it, also when that route has another job,
  such as serving a text file.
- **It was easy to repair half.** Two weak lines of one function stood in two places. Nothing said that they belong together.
- **The Agent repeated itself.** The Agent is the part of Zazzles that hands findings to a coding agent for repair. When forty
  routes called one function, it [saw forty tasks](https://github.com/zazzcode/zazzles/pull/361), each with a long copy of the
  same callers. It could not see that they are one repair, nor which repair to do first.
- **A clean route looked clean.** `GET /health` above has no problem of its own, yet `audit()` runs for it. Before, nothing on the
  page connected the two.

## What it gives now

- One place for each function, with every weak line that was found in it and every entry that the scan followed into it.
- A status for each weakness. Repairing one does not close the other, and each caller keeps its own result.
- An order of repair: the more serious results first, then the places that more entries reach.
- For a function handed over by a line that was saved: that line, the object it is handed to, and any problem inside.
- For the Agent: shared code once, with its callers. The lines that hand a function over come with
  [PR 591](https://github.com/zazzcode/zazzles/pull/591), an open draft.

What it does not give is on [the page about the tradeoffs](tradeoffs.md).
