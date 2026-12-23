# 14 · What a middleware function does, asked in two steps

Shared code in Code Scan results · B · 2026-12-22. The project owner is the deliverable owner. One
tracked contract, one future draft from `report-middleware-behavior` to `stage`, human merge only.
**Owner, 2026-12-22: "add this to the plan as its own step after 08, with findings shown as Review
only."** The number 14 is the step's name; it is built right after
[08](08-registration-question.md). This is the plan. Sections 5 to 9 are completed before the build.

## 0. Capability

### Why we need this

The scanner starts at a dangerous call, such as SQL or a shell command. Many weaknesses of
middleware hold no such call: the function copies the caller's origin into the answer, or switches
debug mode on. Today they give no record, so nobody is asked about them.

```php
public function handle($request, Closure $next) {
    config(['app.debug' => true]);
    return $next($request);
}
```

**Owner's rules (2026-12-22, binding).**

- The weakness inside middleware is what must be found, so that it can be repaired. A missing route
  in its list matters less, because the repair is made once, in the function.
- No question may make the model guess. The first question asks what the code does. The second
  confirms whether that is weak or vulnerable.
- Findings are shown as **Review only**.

### What changes

Each function that 08 places around requests gets step 1. Step 2 is sent only for a behavior that
step 1 answered `does`.

```text
Step 1, one item for each behavior:  Does this function do the following? {behavior}
answer:  does | does_not | cannot_tell

Step 2:  With the whole function in view, what is this behavior here?
answer:  vulnerable | weak_practice | safe_here | not_done | cannot_tell
line:    the numbered line that decides it, or none
```

| Step 1 | Step 2 | Shown |
| --- | --- | --- |
| `does` | `vulnerable` or `weak_practice` | One Review item on the function's card, with the behavior and the line |
| `does` | `cannot_tell` | A stated limit on the card |
| `does` | `safe_here` or `not_done` | Nothing |
| `cannot_tell` | not sent | A stated limit: it depends on code that was not read |
| `does_not` | not sent | Nothing |

## 1. Required reading

[06c](06c-judge-candidates.md) once it is merged, [07 with its owner amendments](07-middleware-report.md#0-capability),
[08](08-registration-question.md), [requests to the decision model](../../standards/decision-model-requests.md)
and [the measurement](../../learnings/detection-generalization/middleware-behavior-questions.md).

## 2. Invariants

- **Review at most.** No answer gives Vulnerable, Exposed, Poor practice or Protected. A higher status
  needs a new measurement and the owner's word.
- **Silence is not protection.** No view says that a function is clean, safe or checked because this
  step reported nothing. The card may say which behaviors were asked.
- **It adds, it replaces nothing.** A record from a dangerous call keeps its own questions and status.
  When both name the same weakness at the same line, the existing record stays and this item is not shown.
- **One card per function.** Each behavior is its own item, with its own key.
- **Words.** Step 1 holds no word such as weak, vulnerable, unsafe or risk. No open question such as
  "anything else?" is asked. No behavior names a framework, a library or a provider.
- Request bytes of every existing question stay the same.

## 3. Scope

In: functions placed around requests, in Python, JavaScript, TypeScript and PHP, for every kind of entry.
That includes middleware of a GraphQL server that runs for each field or resolver, and code that runs
before every request.

Out, each a later decision: shared helpers that are not middleware; route handlers; a library call
with no project function behind it, such as `cors()`; a cookie written in a handler. The last two stay
in [issue 480](https://github.com/zazzcode/zazzles/issues/480). A check that is missing on a second way
to the same operations is no behavior of a function; it stays in
[issue 498](https://github.com/zazzcode/zazzles/issues/498).

## 4. What is known, and what comes first

The probe of 2026-12-22 found 19 of 21 held-out weaknesses and wrongly reported 2 of 20 safe
functions. It **failed** its third rule: 8 of 39 functions had a wrong claim, against a limit of 10%.
So these come before the build, in this order:

1. Reword the two behaviors behind 10 of the 17 wrong claims: request data kept in shared memory (b17)
   and another check switched off (b19).
   Two behaviors must not be two names for one line: overlap gave most wrong claims of the probe. Both
   are reworded with "changes a setting that holds for later requests of everyone" in mind.
2. Fill the gaps of the list. Missing or too narrow today:

   | Behavior, as step 1 would ask it | New or changed | Example rows |
   | --- | --- | --- |
   | Decides by words, spaces or signs in the raw text of the request, without parsing it | new | cost, depth and deny list |
   | Stops only requests that match a written list, and lets every other one go on | new | deny list, introspection |
   | Checks the first part of a request that can hold several, such as fields or operations | new | introspection, name and console checks |
   | Leaves the check out for some requests: also another form of the same body, such as an array | b11 widened | deny list |
   | Lets a request go on, or changes what is checked, because of a header, cookie, label or field that the caller writes | b06 widened, today only the caller's identity | security mode, name check, console |
   | Reads a token without naming the allowed algorithms | new, known from the probe | probe row |

3. The request shows the code that decides, not only the function. In 8 of the 11 rows behind this table
   that code stands in a project helper or in a wrapper around the function, such as a decorator that
   runs the check once. Send the project functions that the middleware calls, one level, and its project
   wrappers, by the [tracing rule](../../standards/tracing.md). Code that was not sent is a stated limit,
   and the answer is `cannot_tell`.
4. Measure on **new** rows, frozen with their expected answers before the first request. The old
   held-out rows are used up. PHP needs more real functions than the two of the probe. The rows of
   Damn-Vulnerable-GraphQL-Application are development rows, because the table above was written from
   them. They never count as held-out rows.

Questions for the detailed contract: the budget beside the two questions of 08, how the list grows and
who reviews it, and how an item is matched with an existing record.

## 6. Acceptance criteria (draft)

| ID | Observable result |
| --- | --- |
| 14.1 | On new held-out rows: at least 80% of the weaknesses are reported, at most 10% of the safe functions have a false report, and at most 10% of all functions have any wrong claim. Each language is reported on its own. |
| 14.2 | An item from this step is Review in HTML, text, the packet and SARIF. |
| 14.3 | Each row of the table in section 0 gives exactly what it says, on stubbed answers, in three languages. |
| 14.4 | Existing requests, findings and statuses do not change. |
| 14.5 | The run reports its requests and tokens for this step on their own. |

## 13. Change log

2026-12-22 · Owner's idea, probe and approval · New step, planned after 08, Review only.

2026-12-22 · Owner asked what a GraphQL sample adds · Sections 3 and 4: per-resolver middleware is in scope,
six behaviors are added or widened, and the request shows the code that decides.
