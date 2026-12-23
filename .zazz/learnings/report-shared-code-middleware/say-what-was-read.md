# Say what was read, not what was missed

[Middleware and shared code](README.md) · Before: [Facts, not promises](facts-not-promises.md) · Next: [How the work was checked](how-it-was-checked.md)

**Finding (2026-12-23).** A rule that lists dangerous forms is wrong for the form that is not on the list. A rule that lists what
was read is careful for everything else. The second kind is better, but it is not finished by being written: its own list must be
complete about what it lets through.

This came up three times in one night, in three languages.

**Confirmed** means that the report calls it a real weakness. **Review** means that a person has to look. A **function entry** is a
function that the project never calls itself.

## JavaScript: when may a finding be Confirmed?

**The problem.** In JavaScript, a weakness under a function entry stayed in Review even when the judge said that it was unsafe.
The scan could not tell whether it had read everything between the input and the dangerous call. So real findings looked like open
questions, such as the one in [`audit()`](before-and-after.md#a-small-program), which is a function entry.

**First idea.** Allow Confirmed, except when a known kind of unread code stands between. Three reviews in a row found one more
kind:

| Review | Unread code that still led to Confirmed |
|---|---|
| [1](https://github.com/zazzcode/zazzles/pull/515#issuecomment-7981067923) | A callback, `pkg.validate(m.a, cb)`; a check before a helper is called; a nested `switch` |
| [2](https://github.com/zazzcode/zazzles/pull/515#issuecomment-7982990369) | A method that came with the value: `exec('ls ' + m.a.clean())` |
| [3](https://github.com/zazzcode/zazzles/pull/515#issuecomment-7985515922) | The same under its own name: `const { load } = m; exec('ls ' + load('x'))` |

`clean()` may well make the value safe. The scan had not read it, so it must not say Confirmed.

**Second idea.** Turn the rule round: Confirmed only when *each step* of the value is on a short, closed list of steps that the
scan reads, such as an assignment or joining two texts. All else stays Review.

**That was better, and still not the end.** The
[fourth review](https://github.com/zazzcode/zazzles/pull/515#issuecomment-7988061061) found two more gaps:

```js
const p = await ctx.download(url); fs.readFile(p, () => {})       // unread, but named like a known method
m['a-b'] = clean(m['a-b']); exec('ls ' + m['a-b'])                // the value is replaced through an index
```

The closed list allowed calls and trusted another part of the scanner to report each unread one. That part left some out. A closed
list is only as good as what feeds it.

**How it ended: the same lesson once more.** The scan did not follow a value into a helper when it was read as `job.payload.x`. So a check
inside the helper was not shown to the judge, nothing said so, and the finding could be Confirmed. Each fix met the next form:

| Review | Form | Answer |
|---|---|---|
| [5](https://github.com/zazzcode/zazzles/pull/515#issuecomment-7990453200) | `handle(job.payload.x)` | A list of field names |
| [Check of that fix](https://github.com/zazzcode/zazzles/pull/515#issuecomment-7992493252) | `handle(job)`, the whole message | The list did not help |
| A wider test of our own | `const { name } = job.payload` inside the helper | [The rule was switched off](https://github.com/zazzcode/zazzles/pull/515#issuecomment-7992879270) for function entries, and the list is gone |

The cause was one rule made for routes: it treats `body`, `query` and `payload` as separate parts of a request. A function entry has no
request. The [closing check](https://github.com/zazzcode/zazzles/pull/515#issuecomment-7993649023) found one trifle, and the change was merged.

**What it costs.** Harmless code stays in Review too, such as `m.content.toString()` and `new URL(m.url)`.

**What it gave.** On three applications, judged by `gemini-decision-1`, three records became Confirmed. Two are planted
weaknesses in vulnerable-node. The third is a helper for tests, and whether it is a real problem is doubtful. This was measured
after the first review; the later versions had only free scans.

## Python and PHP: which function is the handler?

A list of words for "handler" lost real routes, and the smallest rule won.

**The problem.** In a framework that the scanner does not know, `app.get('/a', show, guard=audit)` gave the route the code of
`audit`. The last function won.

**First idea,** proposed by the lead: a list of words that mean "handler", such as `view` and `endpoint`. The
[review](https://github.com/zazzcode/zazzles/pull/513#issuecomment-7978608274) showed that the list did harm. In normal Flask code
`endpoint` is the *name* of the route, so routes were lost:

```python
app.add_url_rule('/a', endpoint=show.__name__, view_func=show)
```

In PHP the list gave a new wrong route. **Second idea:** a larger rule with more cases. It lost findings together with their
routes.

**What we kept** is the smallest rule: the name `handler`, else the position, else as before. On the reviewer's
[41 programs](https://github.com/zazzcode/zazzles/pull/513#issuecomment-7979549221):

| | Right | No route | Wrong |
|---|---:|---:|---:|
| Before | 22 | 1 | 18 |
| The larger rule | 16 | 19 | 6 |
| **The smallest rule** | **26** | 1 | 14 |

It is still wrong in 14, and 13 of those were wrong before too. The programs were written to break the rule, so this is no error
rate for real code. Note the choice: here a lost route can lose the weakness behind it, such as HTML that the handler returns from a plain parameter, so fewer
wrong routes did not win. For [middleware](registration-gives-no-route.md) a named route finds nothing more, and there the wrong route decides
([the tradeoff](tradeoffs.md#why-a-handler-is-held-to-a-lower-bar)).

## Python: one handler, two methods

Comparing the text stopped the wrong methods that working out the object still let through. A few calls on the same object stay
wrong with both.

**The problem.** `app.get('/a', show)` and `app.post('/a', show)` gave only one route.

**First idea:** count each such line. But `cache.delete('/a', show)` looks the same and is no route. In the
[review](https://github.com/zazzcode/zazzles/pull/517#issuecomment-7983001899), 31 of 36 such calls, written after the right line,
added a wrong method.

**Second idea:** count a line only when it is on the *same object* as the first. To know that, the code had to work out what each
name means at each line. It was [still wrong](https://github.com/zazzcode/zazzles/pull/517#issuecomment-7985401160) for
`with kit.cache() as app:`.

**What we kept:** the same *text* before the call, in the same block. That is less clever and shorter. On 2,973 generated programs it
found 737 further routes instead of 946. In the reviewer's programs against the second idea, that idea gave all the wrong methods and
this one none.

It finds less, and what it leaves out is counted. It is still wrong for `app.before_request('/a', show, methods=['POST'])`, which
is on the same object and is no route.

## What it teaches

- **Turn the rule round early.** After the second new form, stop adding exceptions and look for the rule that makes them necessary.
- **Then ask what the closed list trusts.** If it relies on another part to report what was not read, test that part.
- **Try the smaller rule first.** Twice a smaller rule beat a larger one that we had already built.
- **A list of words is a list of frameworks in disguise.** `endpoint` means one thing in one package and another in the next.

These support the standards [how far to trace](../../standards/tracing.md#how-far-to-trace) and
[frameworks and libraries](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first), and match an
earlier [learning about following calls](../detection-generalization/following-calls.md).

## How firm it is

The Python and PHP results rest on programs that reviewers wrote to break the rules, and on 19 applications where nothing was
lost. The JavaScript part was read by a reviewer to its last commit. The programs were written to break it, so this is no error rate.

## Read more

- [PR 515](https://github.com/zazzcode/zazzles/pull/515): JavaScript function entries, with all reviews.
- [PR 513](https://github.com/zazzcode/zazzles/pull/513): which function is the handler, with the limits that stay.
- [PR 517](https://github.com/zazzcode/zazzles/pull/517): one handler with several methods, with both rules compared.
- [Other entries, JavaScript and TypeScript](../../../docs/scan/how-it-works/other-entries.md#javascript-and-typescript): the limits
  for users.
