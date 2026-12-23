# Learnings: weaknesses in middleware and shared code

**Verdict (2026-12-23).** Code Scan now shows a weakness in shared code once, at the function that holds it, with every route that
the scan followed into it. It also finds weaknesses inside middleware and names the line that hands the middleware over. It still
does **not** say which routes a middleware runs for: we tried to prove it from the code and to ask a model, and both gave wrong
routes. The registration lines on the page come with [PR 518](https://github.com/zazzcode/zazzles/pull/518).

Three words used on these pages:

- An **entry** is a place where data comes in: a route, a resolver, a queue handler. A **function entry** is a function that the
  project never calls itself. The scan starts there too, because something outside may call it.
- A **card** is one place in the report for one function that two or more entries reach.
- The **judge** is the decision model that answers closed questions about a finding. A **free scan** runs without it, and then
  every open question has the status **Review**: a person has to look.

## The problem

Much of a web application runs for many routes at once. There are two kinds:

- **Shared helpers.** Several routes call one function, such as a function that sends a webhook.
- **Middleware and guards.** A guard decides whether a request may go on. No route calls these functions. One line hands the
  function to the framework, such as `app.use(audit)`, and the framework runs it.

A scanner that follows one route at a time handles both badly. It meets a weakness in a helper again for each route. A middleware
is on no route's path at all: only a line elsewhere leads to it.

## How it showed up

### A small program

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

### A real application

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

## What it gives now, and what it does not

**It gives:**

- One place for each function, with every weak line in it and every entry that the scan followed into it.
- A status for each weakness. Repairing one does not close the other, and each caller keeps its own result.
- An order of repair: the more serious results first, then the places that more entries reach.
- For a function handed over by a line: that line, the object it is handed to, and any problem inside.
- For the Agent: shared code once, with its callers and the order of repair, instead of one long copy for each route. The
  registration lines are not in the Agent's packet yet.

**It does not give:**

- **The routes a middleware runs for.** The page says "not established". The reader opens the named line and decides.
- **Any promise of protection.** No sentence says that a middleware protects a route.
- **A complete list.** The scan can miss lines, functions and routes, and the page says so.

## Verdicts

| Idea | Verdict | Why |
|---|---|---|
| One card for each function, with all its weak lines | **Accepted** | [One card for each function](one-card-per-function.md) |
| Give a middleware the routes that its registration line names | **Rejected**: about 15 kinds of wrong routes from four causes | [Why a registration gives no route](registration-gives-no-route.md) |
| Ask the model which routes a middleware runs for | **Rejected for now**: two paid tests failed | [Asking the model](asking-the-model-for-routes.md) |
| Show the registration line as a fact, without a conclusion | **Accepted**, after three false sentences were removed or corrected | [Facts on the page, not promises](facts-not-promises.md) |
| Accept only the steps that were read, instead of listing dangerous forms | **Accepted as a direction**; the change for JavaScript is open | [Say what was read](say-what-was-read.md) |
| A new reviewer for each pass, reversed rules, free scans before paid ones | **Accepted** | [How the work was checked](how-it-was-checked.md) |
| Which routes a middleware runs for | **Open** | [What a next attempt needs](asking-the-model-for-routes.md#what-a-next-attempt-needs) |

## The pull requests, in the order of the story

State on 2026-12-23.

| Pull request | What it changed | State |
|---|---|---|
| [225](https://github.com/zazzcode/zazzles/pull/225) | First list of code that several entries share | Merged |
| [341](https://github.com/zazzcode/zazzles/pull/341) | Settings of the whole application get their own part | Merged |
| [346](https://github.com/zazzcode/zazzles/pull/346) | Saves which function holds each weak line | Merged |
| [348](https://github.com/zazzcode/zazzles/pull/348) | Each problem is shown once; routes link to it | Merged |
| [351](https://github.com/zazzcode/zazzles/pull/351) | Cards are saved; the export in SARIF, a standard file format for scan results, has one result for each problem | Merged |
| [361](https://github.com/zazzcode/zazzles/pull/361) | The Agent gets shared code once, with an order of repair | Merged |
| [450](https://github.com/zazzcode/zazzles/pull/450) | Collects lines that hand over a function, without framework names | Merged |
| [479](https://github.com/zazzcode/zazzles/pull/479) | Keeps the lines that a model could be asked about | Merged |
| [493](https://github.com/zazzcode/zazzles/pull/493) | One card for each function; no route from a registration | Merged |
| [510](https://github.com/zazzcode/zazzles/pull/510) | Tried to prove which function a registration runs | Open draft, parked |
| [513](https://github.com/zazzcode/zazzles/pull/513) | A guard no longer takes the route of the real handler | Merged |
| [515](https://github.com/zazzcode/zazzles/pull/515) | JavaScript function entries can be confirmed by the judge | Open draft |
| [516](https://github.com/zazzcode/zazzles/pull/516) | Says who reaches a card and who reaches each line on it | Merged |
| [517](https://github.com/zazzcode/zazzles/pull/517) | One Python handler on one path keeps a route for each method | Merged |
| [518](https://github.com/zazzcode/zazzles/pull/518) | Shows registration lines on the page, as facts | Open, ready for review |
| [519](https://github.com/zazzcode/zazzles/pull/519) | Two tests no longer fail now and then | Merged |

## Read more

- [Shared code](../../../docs/scan/how-it-works/shared-code.md), [middleware](../../../docs/scan/how-it-works/middleware.md) and
  [the routes of a middleware](../../../docs/scan/how-it-works/middleware-routes.md): how the scan works today, with its limits.
- [Where each problem is shown](../../../docs/scan/interpreting-results.md#where-each-problem-is-shown): how to read the report.
- [The specification series](../../specifications/report-shared-code-middleware/README.md): the plan and the owner's decisions.
- [What a middleware function does](../detection-generalization/middleware-behavior-questions.md): a different question to the
  model, about weak checks inside a middleware.
