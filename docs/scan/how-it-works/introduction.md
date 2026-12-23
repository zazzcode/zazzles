# Introduction: the approach and its architecture

[How Code Scan works](../how-it-works.md) · Next: [Static analysis](static-analysis.md)

Code Scan divides one question, "is this code safe?", between two parts that are good at different things. The scanner shows **what the
code does**: which value reaches which operation, past which checks. A decision model says **what that code means**: does this check stop this
attack? The scanner then checks the answers and sets the result. This page shows the parts, one small example, the benefits and the price.

## The pipeline

```mermaid
flowchart LR
    source["Your source"] --> facts["Scanner:<br/>one operation, its values,<br/>checks and gaps"]
    facts --> model["Decision model:<br/>closed questions"]
    model --> rules["Scanner:<br/>answers checked<br/>against the code"]
    rules --> report["Result with<br/>its evidence"]
    facts -->|"no model needed,<br/>or no model set"| rules
```

1. **Read the code.** Each file is parsed. Nothing is run or installed. The scanner finds the dangerous calls and the entries, and follows
   the values between them.
2. **Record evidence for one question about one operation,** for example: can this caller change this database query? The record holds the
   code, the checks and the **gaps**, which are the places that the scanner could not read.
3. **Ask the decision model closed questions.** It picks each answer from a fixed list. It writes no text and names no result.
4. **Set the result by rules.** An answer that contradicts the code does not count, and a question that stays open becomes Review.

The inside view, with the packages, is in the [architecture](../../../.zazz/architecture/README.md#pipeline).

## What is different about it

Using a model together with static analysis is not new ([other work](../../technical-approach.md#relationship-to-established-sast)). The
difference is in how the work is divided:

- **The scanner proves what code can prove, and does not guess.** That a request value stands inside an SQL text is a fact. Whether a check
  that your team wrote stops an attack is not, so the scanner does not decide it.
- **The model settles what code alone cannot,** such as the effect of a home-made check, or who can set the values of a function that a
  package calls. It judges the code that it was given and adds no facts.
- **A gap is shown and never counts as protection.** Code that was not read can hold a check, or lack one. The result is then never
  Protected.
- **The form of the code comes first, not the name of the framework.** An unknown framework or database driver still gives a record
  ([static analysis](static-analysis.md#the-general-rule-first)).

## One example: a small shop

Two files. `audit` is middleware: a function that is handed to the server once and runs for each route of the group `/shop`. The route
`/health` is outside of that group.

```js
// audit.js
const { exec } = require('child_process')
const fs = require('fs')
function audit (req, res, next) {
  exec('echo ' + req.query.page + ' >> audit.log')
  fs.readFile('tenants/' + req.query.tenant, (error, data) => {
    if (error) return next()
    res.set('X-Tenant', String(data))
    next()
  })
}
module.exports = { audit }
```

```js
// app.js
const express = require('express')
const mysql = require('mysql2')
const { audit } = require('./audit')
const db = mysql.createConnection({ host: 'db' })
const app = express()
const shop = express.Router()
shop.use(audit)
shop.get('/orders', (req, res) => {
  db.query("SELECT * FROM orders WHERE state = '" + req.query.state + "'", (error, rows) => res.json(rows))
})
shop.get('/items', (req, res) => res.json([]))
app.use('/shop', shop)
app.get('/health', (req, res) => res.send('ok'))
```

There are three weaknesses: the SQL text in `/shop/orders`, and a command and a file path inside `audit`.

| Step | What this build does |
|---|---|
| Entries | It finds `GET /shop/orders`, `GET /shop/items` and `GET /health`, with the prefix of the mounted group, and `USE /shop` for the mounted router itself (gap `router_container`). No code of the project calls `audit`, so `audit` is an entry of its own, of the kind `function`, with the gap `function_origin_unread` |
| Records | It records the SQL query under `GET /shop/orders`, and the command and the file path under `function audit (audit.js:4)` |
| Result without a model | The query is a **Poor practice**: SQL text built from a request value is a weak construction by itself. The two records in `audit` stay in **Review** |
| Questions to a model | For the query: what can the request change in this statement? For `audit`: is the operation unsafe, and [who can set the values](following-values.md#who-can-set-the-values-of-a-function) that it receives? |
| Result with a model | An answer that the request changes the statement makes the query a **Confirmed vulnerability**. The two records in `audit` are never Protected, because how `audit` is called was not read. In JavaScript they also stay in Review after an unsafe answer ([known limit](other-entries.md#review-in-javascript-functions)) |
| Hand-over | `findings.json` holds the line `shop.use(audit)`, tied to the two routes of `shop` and not to `/health`. No page of the report shows it yet, and it changes no result |

**Planned, not in this build:** the decision model says for which routes a function such as `audit` runs, and the report shows `audit` once,
on one card, with its routes listed once and both weaknesses below it ([middleware and shared code](middleware-and-shared-code.md#planned-work)).

The same shop, written with a framework and a driver that the scanner does not know, is on the
[next page](static-analysis.md#the-same-shop-without-a-known-name).

## What it brings

- **It finds weaknesses in code that is on no list.** SQL text that reaches any call is recorded, whatever the driver
  ([why detection is general](../../technical-approach.md#generalize-detection)).
- **Each result can be checked.** It names the entry, the operation, the way between them, the questions and the answers
  ([read one result](../interpreting-results.md#read-one-result)).
- **It says what it does not know.** An open question is Review with a reason, not silence.
- **"Protected" is hard to get.** It needs an answer that names a protection, the scanner's own evidence for it, and code that was read
  completely.
- **The cost of one question has a limit.** An answer is a label and not a text, and a request has at most 64 KiB
  ([what is sent](../decision-models.md#scope-a-live-run)).

## What it costs

- **What is not recorded is never judged.** A dangerous call that the scanner does not recognize never reaches the model. Many operations
  other than SQL are still known by their library, and languages differ ([detection capabilities](../detection-capabilities.md)).
- **Review needs a person.** Real weaknesses can be in Review ([what Review means for
  you](../interpreting-results.md#what-review-means-for-you)).
- **A judged scan sends parts of your source to a provider and costs money.** Without a model you get the evidence and what the scanner's own
  rules settle.
- **A model can be wrong,** also when it is sure, and its answers can differ between runs. On one set of 602 requests two models gave the same
  result for five of six ([the comparison](../decision-models.md#credentials-and-local-environment)).
- **Accuracy on unseen applications is not established.** The measurements come from applications that were also used to develop the scanner
  ([what is known](../../technical-approach.md#what-is-known-and-what-remains-to-establish)).

## Read more

- [Technical approach](../../technical-approach.md): why it is built this way, its design choices and other tools.
- [Decision models](../decision-models.md): what such a model is, providers, keys and cost.
- [Remediation philosophy](../../philosophy.md): what a finding, a poor practice and a protection are worth.
- [Scanner comparison](../scanner-comparison.md): Code Scan, Semgrep CE and Bearer on four applications.
