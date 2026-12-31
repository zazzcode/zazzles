# Static analysis: what the scanner proves

[How Code Scan works](../how-it-works.md) · [Introduction](introduction.md) · Next: [Entries](entries.md)

Static analysis means that the scanner reads your source and never runs it. This page shows the parts of that analysis, what each part
proves and where it stops. It then shows how the scanner finds routes and SQL
without needing the name of the framework or the database driver, and what it still knows by name.

## The parts

| Part | How it works | What it does well | Where it stops |
|---|---|---|---|
| **Parsing** | Readers for JavaScript and TypeScript, Python, PHP and Java write common records from syntax trees | [Java](../running-scans.md#java-scan-scope-and-coverage) can follow a named HTTP input to a logging call | [Coverage differs by language and operation](../detection-capabilities.md#vulnerability-families). Go files are listed only |
| **Entries** | A route is found by the form of the code. Without a route, the scan goes up from the dangerous call to the function that nobody calls | An unknown framework still gives entries | What runs before the handler is read for some frameworks only ([entries](entries.md)) |
| **Values** | A value is followed from the request through assignments, texts, conditions and helpers to the call | The record names each step with its line | Depth and number of calls have limits ([following values](following-values.md)) |
| **Dangerous operations** | SQL is recognized by its text in any call. Others are recognized by the language, a known library or a [name that says what the call does](following-values.md#operations-known-by-their-name) | A new SQL driver needs no change | Many operations are known only by their library, so another library can give no record |
| **Checks and protection** | The scanner records the check, where it stands and which value it covers. The model says what it stops | A home-made check can count. A function called `sanitize` proves nothing by its name | A check in code that was not read never counts |
| **Hand-overs** | A line that hands a function to other code is saved, with the object and the entries beside it | Found by the form of the code, with no list of frameworks | It does not say that the function runs for these entries ([the routes of a middleware](middleware-routes.md)) |
| **Bounds and gaps** | Work stops at fixed limits, and what was not read gets a gap | A limit is visible in the report | Some forms leave nothing in the report; the topic pages name the known ones ([bounds and gaps](bounds-and-gaps.md)) |

<a id="the-general-rule-first"></a>

## The general rule first

Rule-based scanners often grow by one rule for each framework, driver and version. Code that uses anything else is then missed. Code Scan asks
two questions before a name goes into its code:

1. **Which pattern is this, and which rule finds it without the name?** That rule comes first.
2. **What does the name add?** It may add precision, such as the order in which hooks run. It must not be needed to find an entry or a
   dangerous call.

This is the [rule for contributors](../../../.zazz/standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) and a
direction, not the state of every check ([where it stands](../../technical-approach.md#generalize-detection)).

| Supplied for each language | The same for all languages |
|---|---|
| Its grammar, imports and names | The records: entry, operation, value, check, gap |
| How a value moves in it, and what its own functions do | What counts as SQL text |
| The forms in which it writes a route or hands a function over | The questions to the model and the rules for a result |
| Known libraries and frameworks, where they add precision | The reports |

**What is general today.** Routes and hand-overs are found by the form of the code, in JavaScript, TypeScript, Python and PHP. SQL is recognized
by its text, whatever the driver. A page that a call shows is found [by the page file that the call names](#a-page-without-a-known-library).

**What still comes from a list.** Each language needs a reader of its own. Most other dangerous operations and many request inputs and
protections are recognized by a known library, framework or name, so code that uses another one can give no record.

**What does a recognized name tell me?** Code Scan keeps a
[built-in list of names and their roles](../../../.zazz/architecture/analysis-packs.md#declared-facts)
for each language reader. For example, in Python, after
`from flask import abort as stop`, the reader can recognize `stop(400)`
as a call that ends that path. If the program defines its own `stop`,
the same spelling alone tells you nothing about where execution continues.

These are assumptions the reader uses to follow the code. For example,
it currently treats a bare call to `fastapi.HTTPException` as ending
a path, even without `raise`. When checking a result, look at the
import and the statement in the source. A recognized name alone
cannot establish what happened at runtime. The lists are built into
Code Scan and require no settings.

**Why the name is not the starting point.** A reader for one framework has to follow its methods, options and versions, and the next framework
is missing again. Readers for some frameworks exist, for example Express, Next.js, Flask and Symfony. They add what the form cannot show, such
as a login before the route.

<a id="the-same-shop-without-a-known-name"></a>

## The same shop without a known name

This is `app.js` of the [introduction](introduction.md#one-example-a-small-shop), written with packages that Code Scan has never heard of.
The file `audit.js` is the same.

```js
const { createServer, createGroup } = require('housemade')
const store = require('housemade-store')
const { audit } = require('./audit')
const db = store.open('db')
const app = createServer()
const shop = createGroup()
shop.use(audit)
shop.get('/orders', (req, res) => {
  db.run("SELECT * FROM orders WHERE state = '" + req.query.state + "'", (error, rows) => res.json(rows))
})
shop.get('/items', (req, res) => res.json([]))
app.use('/shop', shop)
app.get('/health', (req, res) => res.send('ok'))
```

A scan of both versions without a model gives:

| | Express and `mysql2` | `housemade` and `housemade-store` |
|---|---|---|
| Routes | `GET /shop/orders`, `GET /shop/items`, `GET /health` | The same three, each with the gap `framework_unknown` |
| Mounted router | `USE /shop`, an entry with the gap `router_container` | No entry |
| SQL query | Poor practice under `GET /shop/orders` | The same |
| Command and file path in `audit` | Review, under `function audit (audit.js:4)` | The same |
| Hand-over `shop.use(audit)` | Saved, tied to the two routes of `shop` | The same |
| Code of `audit` beside the SQL query | In the record: the Express reader knows that `audit` stands before the handler | Not in the record |

The last row, the mounted router and the gap show **what the name adds**. The price of the unknown framework is that no record of these routes can be Protected,
because the code before the handler was not read. An unsafe answer of the model can still make a Confirmed vulnerability.

The driver makes no difference here. `db.query` of `mysql2` and `db.run` of `housemade-store` are recorded by the same rule: an argument is SQL
text and a request value reaches the call
([the rule](../analysis/database-injection.md#sql-calls-with-no-driver-contract)).

<a id="kinds-of-entries-not-providers"></a>

## Kinds of entries, not providers

Data comes in by different ways: an HTTP request, a GraphQL query, a gRPC call, a message of a queue. Code Scan may know such a **kind**, because
each brings its data in its own form. It should not need to know the library that provides it. That goal is reached to a different degree:

| Kind | Example | Entry with a known library | Entry with any other library |
|---|---|---|---|
| HTTP | `shop.get('/orders', list)` | `GET /shop/orders` | The same route, with the gap `framework_unknown` |
| GraphQL | A resolver `files` | `Query.files`, for Apollo Server | `function Query.files` |
| gRPC | A method `List` | `files.Files/List`, for `@grpc/grpc-js` | `function Files.List` |
| Queue | A handler `resize` | There is no kind for messages | `function resize` |

The code of the last three rows is in [other entries](other-entries.md#graphql). An entry of the kind `function` has the gap `function_origin_unread`. The dangerous call inside is recorded in each case. What is missing is the
name in the schema and which argument is data from outside, so each parameter counts as such ([other entries](other-entries.md)). One rule for
each kind and every library is planned ([issue 339](https://github.com/zazzcode/zazzles/issues/339)). How middleware of each kind is found is in
[middleware by language](middleware-by-language.md#one-example-for-each-kind-of-entry).

<a id="a-page-without-a-known-library"></a>

## A page without a known library

Many weaknesses of the kind cross-site scripting stand in a page and not in the code that shows it. This route uses a package that Code Scan has never heard of:

```js
const { show } = require('housemade-pages')
app.get('/find', async (req, res) => {
  await show(res, 'list', { q: req.query.q })
})
```

The page is the file `web/list.mst`:

```html
<p>Results for {{{ q }}}</p>
```

1. **The scanner finds the call by the page.** `'list'` names exactly one page file of the project, the call hands it a value of the request, and the page uses `q`. No name of a library is needed.
   When the name stands somewhere else, as in `const show = pug.compileFile('list.pug')` before `show({ q })`, the scanner follows it to the one place that gives it.
   When the name goes through a function on the way, as in `show(res, themed('list'), …)`, the scanner does not guess what comes out. The model gets the code of the function and is asked whether it is still the same page.
2. **It shows the model the code and the page, and asks two things:** does this code show that page, and what does the page do with the value? A log or a cache can use the name of a page too, so the first question is needed.
3. **Only a clear answer gives a Confirmed vulnerability:** the code shows the page, and the page writes the value raw or not escaped enough. No answer to these questions makes the finding Protected.

A value that may have been replaced before the page is shown stays in Review, and [nothing is asked](decision-model.md#when-nothing-is-asked).

**What is still missed or not connected to its page:**

- a page that a class names, such as `template_name` in Django;
- a page function that another file exports, or that is kept on an object, such as `this.show`;
- a page whose text the code changes itself, such as `html.replace('[[q]]', q)`.

Two sets of ten applications each, not used to build this, were judged once with `gemini-decision-1` (2026-12-24). In the first, 11 of 24 weak places and none of 32 safe ones were Confirmed. In the second, 14 of 24 weak and 6 of 31 safe ones, with somewhat wider rules for counting.
The goals are 60 % of the weak and at most 10 % of the safe places, so there is work left. Following a name to another place gave the model more to go by, and changed neither number in the second set. A finding on a call that shows a weak and a safe value counts as right.
The rule in full is in the [guide for cross-site scripting](../analysis/xss.md), and more missed forms are in [issue 544](https://github.com/zazzcode/zazzles/issues/544).

## The price of the general rule

- **Some precision moves to the model.** A call that only looks like a database call is recorded too, and the model has to say that it is none.
- **More results are Review or never Protected,** because the code around an unknown framework was not read.
- **Some checks need a framework with a reader:** a missing login, a missing check of the owner and field checks
  ([issue 269](https://github.com/zazzcode/zazzles/issues/269)).

## Read more

- [Technical approach](../../technical-approach.md#generalize-detection): why detection is general, and what is still known by name.
- [General detection](../../../.zazz/standards/general-detection.md), [tracing](../../../.zazz/standards/tracing.md) and
  [analyzers](../../../.zazz/standards/analyzers.md): the rules for whoever changes the scanner.
- [Architecture](../../../.zazz/architecture/README.md#language-adapters-and-the-shared-core): the readers and the shared core.
