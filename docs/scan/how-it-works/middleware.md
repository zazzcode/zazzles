# Middleware: a function that is handed over once

[How Code Scan works](../how-it-works.md) · [Shared code](shared-code.md) · Next: [The routes of a middleware](middleware-routes.md)

**Code Scan looks for weaknesses inside middleware too, although no code of the project calls the function.** Some HTML is missed
([limits](#limits)). A weakness usually stands under the function itself, not under a route. The report also names the line that hands the function
over, if it was saved.

Middleware is a function that one line gives to a server, and the server runs it: a login check, a request logger, a guard named in a
mark on a controller (a decorator such as `@UseGuards`, or an attribute in PHP).

## From the code to the report

In the shop of the [introduction](introduction.md#one-example-a-small-shop), line 8 of `app.js` is `shop.use(audit)`. `audit` puts a value of
the request into a command, and in a callback it reads a file whose path holds another one. A scan without a model gives:

| What | Where it stands |
|---|---|
| The command, line 5 of `audit.js` | In Review, under the entry `audit (audit.js)` |
| The file path, line 6 of `audit.js` | In Review, a second record under the same entry |
| The line `shop.use(audit)` | At both problems: "Registered function `audit()`, handed to `shop` at app.js:8. 2 routes are recorded on `shop`; whether it runs for them is not established." |
| `GET /shop/orders` and `GET /shop/items` | "Handed to `shop`, the object of this route: 1 function, whether it runs here is not established." |
| `GET /health` | Nothing about `audit`: this route is not on `shop` |

In the report, look at the entries of the kind **Function** and at the folded list **Registered functions, such as middleware**. It is the same
with a framework that the scanner does not know ([side by side](static-analysis.md#the-same-shop-without-a-known-name)).

**How it is found.** The scan starts at the dangerous call and goes up to a function that the project does not call
([the function that nobody calls](other-entries.md#the-function-that-nobody-calls)). The line is recognized by its form: it gives a function
to other code. No list of frameworks is needed.

**What the line means.** It is a fact about a line of code. It changes no status, count or order of repair, and the decision model is not
asked about it. "Recorded on `shop`" says that the function and the routes are on the same object, not that the function runs for them
([why the routes stay open](middleware-routes.md)).

<a id="where-a-weakness-in-middleware-stands"></a>

## Where the weakness stands

It depends on how the function is handed over. Here `audit` has the dangerous call and `show` is the handler:

| Form, in JavaScript and TypeScript | The weakness stands under | The line is saved |
|---|---|---|
| `app.use(audit)`, `{ preHandler: audit }` in the options of a route, or `@UseGuards(AuthGuard)` | The function | Yes |
| In the route's own call, `app.get('/a', audit, show)` | `GET /a`, in a second entry with the name of the route. With two such routes `audit` has a [card](shared-code.md) | No |
| With a path in Express, `app.use('/shop', audit)` | `USE /shop`, an entry of its own | No |
| With a path in an unknown framework | The function | Yes |
| Next.js `middleware.ts` | `middleware (middleware.ts)` | Yes, with the routes that its matcher covers |

In the second and third form the scan reads `audit` as a handler. It then saves no line for `audit` anywhere: with `app.use('/shop', audit)`
and `app.use(audit)` the report names only `USE /shop`. A login check without a dangerous call in the same place does get its line:
`app.get('/a', check, show)` is recorded for `GET /a`. [Python and PHP](middleware-by-language.md) read a call with a path in another way.

## Limits

- **A route without a finding can still have a weakness in its middleware.** Look at the entries of the kind **Function** too, and in
  Express at `USE`.
- **HTML that middleware returns can be missed,** although the same code in a route is found: a returned text in Python and PHP, and
  `new Response(html, ...)` in a Next.js `middleware.ts`. So is one form of a PHP request to another server. Read such functions yourself
  ([the forms that we ran](middleware-by-language.md#html-that-is-missed)).
- **Under the function itself a result is never Protected,** because how the function is called was not read. An unsafe call can be a Confirmed
  vulnerability when the model also says that its values [come from outside](following-values.md#who-can-set-the-values-of-a-function).
- **The code of a package is not read.** Middleware from a package, such as `app.use(cors())`, is not shown in the report.
  `findings.json` has a number for it when another line on the same object is saved.
- **The scan can miss lines and functions.** That no middleware is named proves nothing about a route, and a function that is listed without a
  problem is not shown to be safe.

## Read more

- [Registered functions](../interpreting-results.md#registered-functions): each sentence of the report, and what it means.
- [The saved rows](../findings-schema.md#registered-functions) in `findings.json`, and
  [the lines in the Agent's packet](../../agent/code-scan-evidence.md#registered-functions). SARIF has none.
- [Supported scenarios](../detection-capabilities.md#supported-scenarios), rows 5 to 9.
