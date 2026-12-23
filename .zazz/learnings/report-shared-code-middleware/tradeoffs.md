# The tradeoffs: what we accepted and what we refused

[Middleware and shared code](README.md) · Before: [How we chose](how-we-chose.md) · Next: [Before and after](before-and-after.md)

**In short.** We accept that the report says less, and that a person or a coding agent does the last step. We refuse everything that can send somebody
to the wrong place or make an open route look safe. "Not established" is an answer that one can work with. A wrong route is not.

## What we accepted

| We accept that | The price for a user |
|---|---|
| **A route is missing.** The report names a weak middleware without its routes | You cannot see how many routes are affected. Somebody who cleans up after a leak, accepts a risk or reviews the repair needs that answer |
| **You do the last step by hand** | You open the weak line, read the conditions before it and find a request that runs it ([how](../../../docs/scan/how-it-works/middleware-routes.md#what-you-do-instead)) |
| **A weak middleware can stand low in the order of repairs** | It counts one affected entry, itself. In one application such a repair stood at place 14, and places 3 to 57 had the same count, so its place was chance. No repair is left out |
| **Lines and functions are missed,** and the report says so | You cannot take a page without middleware as proof that there is none |
| **More findings stay in Review** | A function that nobody calls is never Protected, and it is Confirmed only when each step of its value was read. Harmless code such as `new URL(m.url)` waits for a person ([why](say-what-was-read.md)) |

What makes these acceptable: the weakness is shown each time that the scan finds it, at the function where it is repaired. What is missing is
information about it, not the finding.

## What we refused

**A wrong route, also with the label "possible".**
It would have bought routes for many functions: 23 of 36 right ones in the second test of the model. But a wrong route sends a person to code that
is not affected, and a label does not change that. For one [guard](asking-the-model-for-routes.md#the-two-tests) the page would have named 13
routes, and all 13 were wrong.

**A sentence that a middleware protects a route.**
It would have answered what many readers ask first. If it is false, a missing login looks like a safe route. We had such sentences on the page in a
draft, and [reviewers found ordinary programs](facts-not-promises.md) that made them false.

**Lists of framework names that decide what a line means.**
They would have bought better answers for the frameworks on the list. The next framework would need the next list, and code for one library after the other
never ends ([the rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first), owner, 2026-12-16). The scanner's own rules for
Express and Next.js stay. They add precision, such as the order of the functions.

**A pass rule that changes after the result.**
With a stricter limit, counted afterwards, both wrong routes of the test were gone. So were 10 of the 23 right ones. A limit chosen
after the answers fits those rows and says nothing about the next application ([the test](asking-the-model-for-routes.md#the-two-tests)).

**A promise that routes come later.**
It would have made "not established" easier to read. But we have no way that works, so the user guide says that there is none, and its section on
planned work [was removed](https://github.com/zazzcode/zazzles/pull/592).

**One more patch, when reviews keep finding new forms of the same error.**
Each patch would have kept the routes for a while. After three rounds on the rules and one on the saved fact we took the claim away instead. The same
lesson came back in [another part](say-what-was-read.md#javascript-when-may-a-finding-be-confirmed): there too, the last fix was to switch a rule off.

## When to look at this again

- **Repairs show that the last step fails:** a coding agent often finds no request that runs the weak line.
- **Most applications cannot be started,** so nobody can send that request.
- **Somebody shows a use for the list of a function** that the weak line and its conditions do not serve.

Then start from [no route by default](registration-gives-no-route.md#if-you-try-again), with [new rows and the same
bar](asking-the-model-for-routes.md#what-a-next-attempt-needs).

## How firm it is

The refusals rest on programs and tests that were run. The prices are our own reading: no user has told us yet which of them hurts most. The place in
the order of repairs was seen in one application.
