# How we chose: from a list of routes to the weak line

[Middleware and shared code](README.md) · Next: [The tradeoffs](tradeoffs.md)

**In short.** We wanted the report to say which routes a weak middleware runs for. Rules over the code, a saved fact and a decision model each
named wrong routes. Then we asked what the list was for, and found that even a right one would mislead. So the report names the weak function, shows
the line that hands it over if it was saved, and says that its routes are not established.

## The problem in one program

```js
function trace(req, res, next) {
  if (req.path.startsWith('/admin/')) console.log(req.headers.authorization)   // the weak line
  next()
}
app.use(trace)                        // the only line that names the function
app.get('/orders', listOrders)
app.get('/admin/users', listUsers)
```

`trace` is a **middleware**: a function that the project hands to a framework and never calls. The weak line writes a credential to a log.
Whoever reads the report wants to know which routes are affected.

`app.use(trace)` does not tell. It proves that `trace` was given to `app`. When `app` runs it, for which requests, and whether it runs at all, is
decided in the framework's code, which our scanner does not read.

## 1. Shared code: follow the call

**We believed** that the unit to show is the *line* that several routes reach.

**What broke it:** a helper with two weak lines, one of them reached by one route only. It stood in two places of the report, and a reader who
repaired the first did not learn about the second.

**We learned** that people repair functions. And it works because the project makes the call itself: the scanner can follow it.

**We decided** (2026-12-22): [one card for each function](one-card-per-function.md), with all its weak lines and every route that was followed into it.

## 2. Routes from the line itself, by rules

**We believed** that a route's own line names its guards, so a guard runs for that route. For most real code this is true.

**What broke it:** each review found another form in which the named function does not run.

```python
app.get("/a", before=[once(check)])   # once may drop check and return something else
```

**We learned** that our rule said yes by default and listed exceptions. In languages where any value can be replaced while the program runs, that list
has no end.

## 3. A saved fact: which function does the line really run?

**We believed** that two parts of our program were each guessing, and that one saved answer would end it.

**What we built:** [PR 510](https://github.com/zazzcode/zazzles/pull/510). 863 generated programs gave no wrong route; two forms that we knew as
limits were left out. Then a [reviewer](https://github.com/zazzcode/zazzles/pull/510#issuecomment-7975448880) found three more forms, among them
this one:

```python
beta = feature("beta")   # a decorator of the project that replaces the function
@bus.get("/c")
@beta
@audited                 # its wrapper never runs, and still got the route
def cart(req): ...
```

**We learned** that a generator writes only the forms that its author thought of, and that the claim itself was wrong. "It runs for this route" is a
statement about a running program, and the text of the line cannot prove it. By now we had about 15 kinds of wrong routes, from [four
causes](registration-gives-no-route.md#what-happened).

**We decided** (the owner, 2026-12-22) to stop all repairs of this kind, also those already found, and to give no function a route because of such a line.
[The bar](registration-gives-no-route.md#what-we-do-now): a wrong route is an error, a missing one is only counted. On the 19 applications we compare,
no card changed.

## 4. Asking the decision model

**We believed** that a model knows many frameworks and can answer what the code cannot. A first trial had 11 of 12 right, on rows that had shaped the
question.

**What we tested:** two paid tests, with the rule for passing written down before. The second had 100 new
cases, and an answer counted only when the model gave it again with the possible answers listed in reverse order.

**What broke it:** both tests failed. In the first, a service that only runs inside handlers was taken for middleware, and one answer followed the
order of the possible answers. In the second, two wrong answers came back in both orders. They named 15 routes, and all 15 were wrong: 13 for a guard
that is only listed, and 2 for an error handler that a small framework had already passed:

```js
shop.failed(showError)                                          // registered first
shop.get("/lamps/broken", () => { throw new Error("broken") })  // showError does not run for it
```

**We learned** that the answers were sensible guesses from names and habits, and that the code said otherwise, also when the request held that code.

**We decided** to keep the rule: any wrong route means no routes, and not to try a third wording of the question. [Both
tests](asking-the-model-for-routes.md) have their marks and numbers on a page of their own.

## 5. The question behind the question

**We asked** what the list of routes is for. One agent studied that on paper and said: nothing, because whoever repairs the function only has to
find one route for which it runs. A second agent, who had not worked on the study, attacked it.

**What broke that reason:** functions like the one at the top of this page. `trace` runs for `/orders`, and nothing is wrong there. In the four real middleware
functions with a weakness that we have, the function runs for nearly every request by our reading, and its weak line can run for
[2 to 4 of 287 entries](the-weak-line.md), the places where a request comes in.

**We learned** that we had asked for the wrong thing. A perfect list for the *function* would name nearly all 287 where at most 4 matter.

## The decision

The owner decided on 2026-12-23: **no route finder.** Name the function, show the line, say "not established", and test the repair with a request that runs
the weak line. What we gave up for it, and what we would not give up, is on the [next page](tradeoffs.md).

## What it cost, and what is open

- **Work thrown away.** PR 510 was closed without a merge, and several rules were built and removed. The two tests took 239 paid requests and led to no
  feature.
- **We looked at routes and overlooked a weakness.** HTML that a middleware returned was missed. The gap was older than this work, and a
  reviewer who read the new user guide like a newcomer found it on 2026-12-23. It was fixed the same day
  ([what is found now, and what is not](../../../docs/scan/how-it-works/middleware-by-language.md#html-that-a-middleware-returns)).
- **Little real material.** Of 19 applications, one has real middleware with a weakness on a saved line. The other evidence is small programs.
- **Not solved:** checks that are missing on a route. [Later steps](the-weak-line.md#what-this-means-for-later-work) need lines that the scan
  does not save today.
