# Why a registration gives no route

[Middleware and shared code](README.md) · Before: [One card for each function](one-card-per-function.md) · Next: [Asking the model](asking-the-model-for-routes.md)

**Finding (2026-12-22).** A line such as `app.get("/a", check, show)` proves that `check` is *named* there. It does not prove that
`check` *runs* for `/a`. Each attempt to close that gap with rules met one more form that broke it. So a registration line gives
no route.

A **card** is the one place in the report for a function that several routes reach. A **registration line** hands a function to the
framework.

## What we believed

A route's own line names its guards. So the guard runs for that route, and a weakness in the guard can list the route. For most
real code that is true.

## What happened

We collected about 15 kinds of wrong routes, from four reviews and from limits that we had written down ourselves. They have four
causes.

**1. "Written inside" was taken for "runs with".** Code inside a registered function got its routes, although it runs at another
time.

```python
def guard(req):
    def on_stop(*a): subprocess.run(...)   # runs when the process stops, not for a request
    signal.signal(signal.SIGTERM, on_stop)
```

**2. The same word was taken for the same thing.** The scanner asked whether a wrapper uses its parameter `view`. In
`return render("view")` the word is only a text.

**3. What stands between was not read, and that counted as harmless.** Here `once` may drop `check` and return something else:

```python
app.get("/a", before=[once(check)])
```

**4. "Handed over" was taken for "called for each request".** Here `make` runs once, at the start. Only `guard` runs for requests:

```js
function make() { exec(...); return guard }
app.get("/a", make(), show)
```

The causes have one root. The rule said **yes by default** and listed exceptions. In languages where any value can be replaced
while the program runs, that list has no end.

## The attempt to prove it

[PR 510](https://github.com/zazzcode/zazzles/pull/510) saved, for each registration, which function the line really runs. The
author generated 863 Python programs, and none got a wrong route. Two forms that were already
known as limits were left out. The
[next reviewer](https://github.com/zazzcode/zazzles/pull/510#issuecomment-7975448880) found three more forms of wrong routes. A
generator only writes the forms that its author thought of. The pull request was
[parked](https://github.com/zazzcode/zazzles/pull/510#issuecomment-7975953940) and later closed without a merge.

## What we do now

The owner set the bar: **a route that is named and wrong is an error; a route that is missing is only counted.** A wrong route
sends a person to code that is not affected. "Not established" sends them to the right line with an open question.

So no registration gives a card a route. The weakness in the middleware is still found, and the page shows
[the line as a fact](facts-not-promises.md).

**What it costs:** little on the 19 applications we compare. Their free reports have 87 cards, and each got its entries from
followed code. They also have 599 saved registration lines. 12 of those are over a function with a weakness. 6 of the 12 have routes
anyway, because the scan followed a call, and 4 are real middleware without routes ([the count](the-weak-line.md#how-large-the-problem-is),
[the price](tradeoffs.md#what-we-accepted)).

## An honest doubt

Handlers are held to a lower bar than middleware. In this program the scanner reports the command in `cart` at `GET /c`, although
`blind` drops `cart`:

```python
@app.route("/c")
@blind
def cart(): subprocess.run(...)
```

For a handler we accept "the line of the route names it". Nobody has decided whether that difference is right
([what speaks for it](tradeoffs.md#why-a-handler-is-held-to-a-lower-bar)).

## If you try again

The decision is to [build no route finder](how-we-chose.md#the-decision). If that changes, do not extend the list of exceptions. Start from
**no route**, and accept a few shapes of a line that each prove one plain fact.

This supports the standard [how far to trace](../../standards/tracing.md#how-far-to-trace), whose warning sign is a list that
grows with each review.

## How firm it is

That the rules were wrong is firm: each case is a small program that was run. The four causes are our reading of these cases. The
cost was counted on 19 applications, all used during development, and only for saved lines.

## Read more

- [PR 493](https://github.com/zazzcode/zazzles/pull/493): reviews 1 to 3 have most of the wrong routes; the final version gives
  none.
- [PR 510](https://github.com/zazzcode/zazzles/pull/510): the closed attempt, with the programs that broke it.
- [PR 450](https://github.com/zazzcode/zazzles/pull/450): how registration lines are collected without framework names.
- [Contract 07, who gets the
  entries](../../specifications/report-shared-code-middleware/07-middleware-report.md#who-gets-the-entries-of-a-registration): the
  rule that holds today.
