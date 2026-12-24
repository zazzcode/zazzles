# Facts on the page, not promises

[Middleware and shared code](README.md) · Before: [The weak line](the-weak-line.md) · Next: [Say what was read](say-what-was-read.md)

**Finding (2026-12-23).** A true record can become a false sentence. Three sentences on the new page were false for ordinary code,
though the saved data behind them was right. The repair was mostly to delete.

## What we believed

Once the scan had saved the registration lines, the page only had to put them into words. More words seemed more helpful.

## What happened

The [first](https://github.com/zazzcode/zazzles/pull/518#issuecomment-7983825209) and the
[second](https://github.com/zazzcode/zazzles/pull/518#issuecomment-7986023116) reviewer wrote small programs and read the page
beside them.

**1. "Similar routes without it … Their own lines do not name this function."**

```python
@app.get('/c')
def c(req, user=Depends(check)): return 'c'
```

The page listed `/c` as a route without `check`. The line names it. The scan had only not saved that form. "We have no record" had
become "it is not there", in a sentence that a reader would take for a missing login check.

**2. "Registered for this route: `Controller`, handed over at …"**

```php
class VulnController extends Controller
```

Nothing is registered or handed over here: `Controller` is a base class. In laravel-vuln-lab this was 26 of the 28 such lines, in
VulnerableApp-php all 9.

**3. "Runs before the handler."**

```js
app.get('/x', (req, res, next) => { exec(...); next() }, requireLogin, handler)
```

`requireLogin` runs before the last handler but after the `exec`. A reader would think that the `exec` is behind the login. The
saved record already said "cannot tell" for such lines; the page did not look at it. 12 lines in the juice-shop report were
affected.

## What we do now

- **The first sentence is gone,** with its code. Comparing routes is a question of its own, in a
  [later step](../../specifications/report-shared-code-middleware/11-route-checks.md).
- **The second is neutral:** "Recorded for this route: `x`, at file:line; whether it runs here is not established." That is true
  for a call, a decorator and a base class.
- **The third stands only where the saved record says so** for each entry of the line. 27 such lines are left in the reports of 19
  applications. The [third reviewer](https://github.com/zazzcode/zazzles/pull/518#issuecomment-7987988377) checked all 27 in the
  source, and all are right.
- **A warning stands once.** One caution was repeated 384 times on the juice-shop page. Nobody reads that.

The second round deleted a third of the file that writes these sentences: 1,034 lines became 717.

## What it costs

- Some routes lose a sentence that was true for them.
- "Not established" is less pleasant to read than an answer.
- One line still misleads. Laravel's `->withoutMiddleware(...)` *removes* a function from a route, but is recorded like a line
  that adds one. The [guide](../../../docs/scan/interpreting-results.md#registered-functions) tells the reader to open the line.

## The questions to ask of a new sentence

1. Which saved field makes this true? If there is none, delete the sentence.
2. Does the field have a "cannot tell"? Then the page must show it.
3. Does the sentence say that something is *missing*? The scan knows only what it recorded.
4. Would a reader take it as "this route is protected"? Then it does not belong there.

This supports the rules
[facts are true of the lines they cite](../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) and
[meaning and counts](../../standards/html-reports.md#meaning-and-counts).

## How firm it is

The three sentences are firm: each has a program that shows it. The third review pass found only smaller wording faults. No one
outside the project has read the new page yet.

## Read more

- [PR 518](https://github.com/zazzcode/zazzles/pull/518): the page, with the wording before and now, and three review passes.
- [Contract 07](../../specifications/report-shared-code-middleware/07-middleware-report.md): the table of every allowed sentence,
  in section 4.
- [Registered functions](../../../docs/scan/interpreting-results.md#registered-functions): how to read each sentence.
