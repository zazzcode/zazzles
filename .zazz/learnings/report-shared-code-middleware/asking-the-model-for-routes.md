# Asking the model which routes a middleware runs for

[Middleware and shared code](README.md) · Before: [No route from a line](registration-gives-no-route.md) · Next: [The weak line](the-weak-line.md)

**Finding (2026-12-22).** The **judge** is the decision model that answers closed questions about a finding. It often knows when a middleware
runs, but not reliably enough to print a route. Two paid tests with marks set beforehand both failed. In the second, 2 wrong answers came back in
both orders of the options. They named 15 routes, and all 15 were wrong. A higher bar would have stopped them, but also many of the right ones.

## What we believed

Code cannot prove when `app.use(check)` runs `check`, because that is decided inside the framework. The model knows many
frameworks. So the scanner should state the lines, and the model should answer.

A first trial on 2026-12-21 looked good: of 12 functions placed beside routes, 11 were right. But the question had been shaped on
rows of the same applications. That is no evidence for new code.

## The design

A route would be shown only when four things agree:

1. The code shows which line hands the function over.
2. The code shows which function holds the weakness.
3. The model says when it runs: before the handler, after it, only at the start, and so on.
4. The model says for which group of routes.

Before paying for anything, a reviewer attacked the design on paper with 40 small programs. That found 2 severe faults and 13
others at no cost. One of the severe ones: routes registered *above* the line were counted too, but in Express an `app.use` does
not cover them.

The second test added a check: each question was asked again with the options in **reverse order**. An answer counted only when
both agreed.

## The two tests

The marks and results stand in the [record of both tests](../../evaluation/registration-question-results.md). Labels, pass marks and
the scoring program were frozen before the first paid request and not changed afterwards. The model was
`gemini-decision-1`.

| | First test | Second test |
|---|---|---|
| Rows | 54 | 100 new ones: 36 with a right route, 44 hard cases, 20 controls |
| Paid requests | 106 | 133 |
| Hard mark | No wrong placement, stable answers | No wrong route in both orders |
| Result | **Failed** | **Failed**: 2 wrong answers, both JavaScript, which named 15 wrong routes |
| Right routes found | Not the measure | 23 of 36 |

**First test.** A Symfony service that only runs inside handlers was read as middleware. One answer followed the position of the
option: when the order was reversed, the model chose the other one. Of four rows from Django settings lists,
only one was answered right with enough confidence. We had also built one mark badly. It stayed failed.

**Second test.** The two wrong answers:

- **A guard that is only listed.** In a NestJS application used in development, a guard class stands in a module's `providers`
  list. The model said that it runs before all 13 routes of the folder. The code uses it on one GraphQL query, which is not among
  the 13. So all 13 are wrong.
- **An error handler in the wrong place.** This program was written for the test:

  ```js
  shop.failed(showError)                                          // registered first
  shop.get("/lamps/broken", () => { throw new Error("broken") })
  ```

  The small framework behind `shop` goes through its list once, from the top. When the route fails, the loop has already passed
  `showError`. The model said that it runs after the handler, for both routes of
  the shop.

The model was sure *when* they run (0.91 to 0.97) and less sure about the rest (0.70 to 0.90). We counted again afterwards with a
bar of 0.74 instead of 0.6. Both wrong answers are gone then, but only 13 of the 36 right ones are left, and the mark asked for 22.

Both are sensible guesses from names and habits. The code says otherwise.

## Why there was no third wording

What happens after each result was written down before the test: any wrong route means no routes and no third wording. With each
new wording on the same rows, one will fit the rows by chance. It then fits the test, not the world.

Python and PHP had no wrong route in both orders. We saw that afterwards, on few rows, so it is **not a pass** for them. Even 0
wrong in 44 hard cases only shows that the true error rate is probably below about 7%.

## What a next attempt needs

None is planned: [even a right list would mislead](the-weak-line.md). If [that changes](tradeoffs.md#when-to-look-at-this-again), an attempt
needs:

- **New rows**, written by someone who has not seen these.
- **A better way to use the framework's code.** Sending it was not enough: the request with `showError` held the whole loop, and
  the answer was still wrong.
- **More rows without a route.** Their number decides how small an error rate the test can show.
- **The same bar:** no wrong route, marks written first.

The report says "whether it runs for them is not established".

## How firm it is

One model and 154 rows, some from real applications and some invented. The programs, the labels and the lead's decisions all came
from one model family, in separate agents, so they can share a blind spot. The result says that *this* question on *this* model
misses the bar. It does not say that no model can do it.

## Read more

- [PR 479](https://github.com/zazzcode/zazzles/pull/479): which lines a model could be asked about, and what is left out.
- [Contract 08](../../specifications/report-shared-code-middleware/08-registration-question.md): the question and the first trial
  of 2026-12-21. It does not have the two later tests.
- [Experiments and measurement](../../standards/scan-design.md#experiments-and-measurement) and
  [measuring a change to a question](../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question): the
  rules followed here.
- [What a middleware function does](../detection-generalization/middleware-behavior-questions.md): another question to the same
  model.
