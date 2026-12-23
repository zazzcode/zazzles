# Shared code: one function that several entries reach

[How Code Scan works](../how-it-works.md) · [Other entries](other-entries.md) · Next: [Middleware](middleware.md)

**When the scan follows two or more entries into one function, the report shows that function once, as a card.** The card holds each weakness
that was found in the function, and each caller that was followed with its own result. So you open one place to repair, not one for each route.

A function that is handed to a server, and that no code of yours calls, is another case: [middleware](middleware.md).

## An example

```js
// server.js
const express = require('express')
const { exec } = require('child_process')
const app = express()
function archive (name, note) {
  exec('tar cf files.tar ' + name, () => {
    if (note) exec('logger ' + note)
  })
}
app.get('/photos', (req, res) => { archive(req.query.name); res.end() })
app.get('/orders', (req, res) => { archive(req.query.name, req.query.note); res.end() })
```

A scan without a model gives one card, `archive()`, `server.js:6, 7`, with 2 routes behind it. In the report it is a row of the part
**Shared code and middleware**. The routes' own records about input validation are left out here:

| Weakness | Affects | `GET /photos` | `GET /orders` |
|---|---|---|---|
| Line 6, command injection | 2 routes | Review | Review |
| Line 7, command injection | 1 route | No result | Review |

## What a card says

- **Each weakness has its own status, line and evidence.** Repairing line 6 does not close line 7.
- **A callback belongs to the function that it is written in.** Line 7 stands in a callback and is on the card of `archive()`. Line 7 is there
  although only one route reaches it.
- **Each caller is listed once, with its own result for each weakness.** One caller can check the value and another one not.
- **Only entries that the scan followed into the function count.** A route that only names a function, in its own line or in a decorator, does not.
- **With fewer than two entries there is no card.** The weakness then stands at its entry.

It works the same in JavaScript, TypeScript, Python and PHP. The exact rule, with the functions that keep a row of their own, is in
[where each problem is shown](../interpreting-results.md#where-each-problem-is-shown).

## Limits

- **The list of callers can be incomplete.** Search the code before you change a shared function.
- **One repair is not always enough.** Callers can need different repairs, so check each one.
- **One function can stand in two places.** A callback that it hands to an object with routes of its own has its own row, as in Python
  `bus.after_response(lambda res: ...)`.

## In the samples

`notify()` in juice-shop and `dvwaHtmlEcho()` in DVWA are each shown once with all of their callers
([both examples](../interpreting-results.md#one-function-one-place-to-repair)).

## Read more

- [Shared code and middleware](../interpreting-results.md#shared-code): how to read a card in the report.
- [The saved cards](../findings-schema.md#shared-code) in `findings.json`.
