# One card for each function

[Middleware and shared code](README.md) · Before: [Before and after](before-and-after.md) · Next: [No route from a line](registration-gives-no-route.md)

**Finding (2026-12-22).** The unit a person repairs is a function, not a line and not a route. A report that groups by function
shows each repair once. The grouping must not hide that each weak line in the function is its own problem.

## What we believed first

The first cards held a **line** that two or more entries reach. That seemed exact: the line is what is shared.

It split functions. Take `archive()` from the [example](before-and-after.md#a-small-program):

```js
function archive(name, note) {
  exec('tar cf /backup/files.tar ' + name)   // both routes get here
  if (note) exec('logger ' + note)           // only /orders passes a note
}
```

A build from between the two steps (commit `0a852977`, free scan) gives:

```text
Function    archive()     app.js:11    1 Review    2 routes
HTTP route  GET /orders   ...          Command Injection · review (1)     <- line 12 of archive()
```

One function, two places. Someone who opens the card repairs line 11 and does not learn about line 12.

## What we do now

When two or more entries reach a function, the function gets one card with **all** its weak lines, also a line that only one entry
reaches. Callbacks written inside the function belong to it. The rule is the same for JavaScript, TypeScript, Python and PHP.

**What a card promises**

- Each weakness is its own item, with its status, line and evidence.
- Repairing one does not close another.
- Every entry is listed once, with its own result for each line.

**What a card does not count**

- **Routes from a registration line.** In `app.use(audit)` the routes on `app` are not counted for `audit`
  ([why](registration-gives-no-route.md)). Only entries that the scan followed into the function count.
- **The function's own entry.** A function that the project never calls is an entry itself. It is no caller of itself.

With fewer than two entries there is no card. The weakness then stays at its entry. It is never dropped.

## What it cost

- **101 of 1,458 cards went away** when registrations stopped counting, measured on 331 folders of small test programs. Their 117
  findings each stand at their own entry instead. On the 19 applications that we scan for comparison, no card changed.
- **The code got smaller:** that step removed 636 lines of production code and added 107.
- **No result changed.** On the 331 folders, 15,825 findings and 10,927 requests to a stand-in for the model were the same before
  and after.

## What is still wrong

- **One middleware can stand in two places.** A callback that a middleware hands to an object with routes of its own, such as
  `bus.after_response(lambda res: ...)`, counts as a separate function.
- **The words were wrong at first.** The page said "reached by 2+ entries" of a line that one entry reaches. A
  [follow-up](https://github.com/zazzcode/zazzles/pull/516) now says who reaches the card and who reaches each line.

## How firm it is

Firm for "nothing got lost": folders and applications were compared record by record, and four review passes looked for a lost or
doubled problem. **Not measured:** whether people repair faster or more completely with it. No user study exists.

## Read more

- [PR 348](https://github.com/zazzcode/zazzles/pull/348): each problem shown once, with the rule for its place.
- [PR 493](https://github.com/zazzcode/zazzles/pull/493): cards by function, with four review passes in the comments.
- [PR 516](https://github.com/zazzcode/zazzles/pull/516): the corrected words on the card.
- [Contract 07, the block of a function](../../specifications/report-shared-code-middleware/07-middleware-report.md#the-block-of-a-function):
  which callback belongs to which function.
- [One function, one place to repair](../../../docs/scan/interpreting-results.md#one-function-one-place-to-repair): the user
  guide.
