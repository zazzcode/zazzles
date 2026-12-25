# Checks that read only a part of a text

[Learnings: general detection](README.md)

**Verdict (2026-12-24).** A command injection behind a check such as `line.startsWith('git ')` stays in Review. We built three ways to let it become
Confirmed, and dropped all three. Each could also confirm safe code. The first ignored protections, in the second the model overlooked them, and the
third took code that the scanner does not know for harmless. The owner closed
[PR 633](https://github.com/zazzcode/zazzles/pull/633) without merging.

**How firm it is.** One paid run of 12 small programs on `gemini-decision-1`, one attempt each, with the second way. The first and the third way were
never measured with a model. The errors of the third way were found by one reviewing agent, with small programs and the scanner's own rules.

## The problem

```js
const line = req.query.line;
if (!line.startsWith('git ')) return res.sendStatus(400);
exec(line);                      // git status; rm -rf /
```

The check reads only the beginning, and a shell reads the whole text. The same holds for "ends with" and "contains". In JavaScript, TypeScript and
Python the scanner records the check as a guard. A finding behind a guard is Confirmed only when the model names a way around it and the scanner has
a **guard contract**: a text that says what the guard accepts. There is none, so the finding
stays in Review whatever the model answers. Only `.includes()` in JavaScript and TypeScript gets one, and it is
[wrong](#open-a-search-in-a-text-is-called-an-allow-list). PHP records no guard here, and there the finding can be Confirmed.

## The three ways

| Way | Idea | Why it fell |
|---|---|---|
| 1. Ignore the check | Judge the command as if the check were not there | Safe code lost its protection: a full list in the `else` of the check, or a lookup or a helper that throws, which the scanner does not record as a guard. Then one wrong answer is enough |
| 2. Describe the check to the model | A contract says that the check tells nothing about the other characters, and that the model has to look for other protections | Five reviews asked for changes, to the wording and to which conditions get the contract. In the paid run all 6 weak programs were Confirmed, and **3 of 6 safe ones** too |
| 3. Prove that the check is the only one | The scanner follows the value from the command back to the request, and gives the contract only when nothing else reads or changes the value | Three reviews in a row found code that the scanner does not know and that the rule took for harmless |

**The three safe programs of way 2.** The model overlooked a value that cannot leave its single quotes, a check on the result of a lookup, and a
helper that raises for an unknown value.

**What the three reviews of way 3 found.** The forms of 1 and 2 were repaired before the next review:

1. a declared type, a dependency, a converter or a pattern in the route, and a check of the whole request;
2. a lookup in a map that looked like a test for a missing value, and dependencies on the route or on the application;
3. a decorator on a Django view or on a local helper, and a check where a router is mounted.

Three reviews in a row had found the same problem in another place. So the [stop
rule](../../standards/design-principles.md#4-nothing-fragile) applied, and the second paid run was not made.

## What it would have given

| Measured | Result |
|---|---|
| Commands in the 23 sample applications that the third way covers | 0 of 45 |
| The command in the sample application `capital`, where the work started | Stays in Review: its FastAPI handler has a body class and a dependency, and the scanner reads neither |
| Reports and command requests of the 23 applications, before and after | The same |
| New code for the walk | About 590 lines |
| Paid requests | 12 |

Much ordinary weak code would have stayed in Review as well, for example when a middleware of the route sets `req.user`.

## What we take from it

- **"Nothing else protects this value" cannot be read from the handler alone.** Each framework has its own places for code that runs first. A rule
  that needs this fact needs a reader for those places.
- **A warning in the request does not replace a fact.** The contract told the model to look for other protections, and it missed three of six.
- **Count the cases in real applications first.** The first free scan already showed that only one of 45 commands, the one
  in `capital`, was affected. That was a reason to stop before the paid run.

## When to look at it again

When both hold:

1. The scanner reads the code that runs before a handler: decorators, dependencies, middleware and declared types.
2. A free scan of real applications shows commands that such a rule would cover.

Then start from the third way, and measure it with safe programs that somebody else wrote.

## Open: a search in a text is called an allow-list

For `line.includes('df')` the request says that the check "accepts only values equal to a listed member". That is wrong when `line` is a text and
not a list. It is on `stage` and was not changed.

A correction alone has a cost. This wrong contract is what lets the finding become Confirmed today, so without it weak code moves to Review. With
it, the text argues that weak code is safe. How often either happens was not measured. A correction needs its own paid test, with weak and safe
programs.

## Record

- [PR 633](https://github.com/zazzcode/zazzles/pull/633), closed on 2026-12-24, has a summary of each review, the
  [paid run](https://github.com/zazzcode/zazzles/pull/633#issuecomment-8048055893) and the
  [last state](https://github.com/zazzcode/zazzles/pull/633#issuecomment-8048846524).
- The specification was never merged. It is on GitHub at the
  [last commit of the closed branch](https://github.com/zazzcode/zazzles/blob/709749c3c456ce64e33f6bbbc624e261e9414953/.zazz/specifications/scan/partial-text-checks.md),
  with the programs of both paid checks.
