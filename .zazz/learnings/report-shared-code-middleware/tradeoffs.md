# The tradeoffs: what we accepted and what we refused

[Middleware and shared code](README.md) · Before: [How we chose](how-we-chose.md) · Next: [Before and after](before-and-after.md)

**In short.** We accept that the report says less, and that a person or a coding agent does the last step. For middleware we refuse
a route that can be wrong, and a sentence that can make an open route look safe. For handlers we do accept wrong routes in unusual code.

## What we accepted

| We accept that | The price for a user |
|---|---|
| **A route is missing.** The report names a weak middleware without its routes | You cannot see how many routes are affected. Somebody who cleans up after a leak, accepts a risk, reviews the repair or makes a guard stricter needs that answer |
| **You do the last step by hand** | You open the weak line, read the conditions before it and find a request that runs it ([how](../../../docs/scan/how-it-works/middleware-routes.md#what-you-do-instead)) |
| **A weak middleware can stand low in the order of repairs** | It counts one affected entry, itself. In one application such a repair stood at place 14 by chance. Counted with the 4 entries that can reach its weak line, by our reading, it would have been first. Findings in Review have no count, and that was 3 of our 4 real functions. No repair is left out |
| **Lines and functions are missed,** and the report says so | You cannot take a page without middleware as proof that there is none |
| **A handler can get a wrong route** | In unusual code a finding stands at a route that does not run it ([below](#why-a-handler-is-held-to-a-lower-bar)) |
| **Harmless code can stay in Review** | A function that nobody calls is never Protected, and it is Confirmed only when each step of its value was read. Harmless code such as `new URL(m.url)` waits for a person ([why](say-what-was-read.md)) |

What makes these acceptable: the weakness is shown each time that the scan finds it, at the function where it is repaired. What is missing is
information about it, not the finding.

## Why a handler is held to a lower bar

In a framework that the scanner does not know, it can take a guard for the handler. The rule that we kept was wrong in 14 of 41 programs written to break
it. A larger rule was wrong in only 6, but 19 programs then had no route, against 1 with the rule that we kept ([the numbers](say-what-was-read.md#python-and-php-which-function-is-the-handler)).

- **For a handler, a lost route can lose the weakness.** When we chose, most HTML that a handler returns was [found only under a
  route](https://github.com/zazzcode/zazzles/pull/513). So fewer wrong routes did not win. Since 2026-12-23 HTML with a value read from the request
  is found without the route too. HTML with a plain parameter still needs it.
- **For a middleware, naming routes finds nothing more.** The function is read by itself. Some HTML that it returned was missed,
  and the repair for that was in [our own rule](../../../docs/scan/how-it-works/middleware-by-language.md#html-that-a-middleware-returns), not in a list of routes.

**Open:** this reason does not cover each case. The scanner reports the command of `cart` at `GET /c` although a decorator [drops
`cart`](registration-gives-no-route.md#an-honest-doubt), and a command would be found without the route too. Nobody has decided whether that is right.

## What we refused

**A wrong route for a middleware, also with the label "possible".**
It would have bought routes for many functions: 23 of 36 right ones in the second test of the model. But a wrong route sends a person to code that
is not affected, and a label does not change that. The [two wrong answers](asking-the-model-for-routes.md#the-two-tests) of that test would have put 15
wrong routes on the page.

**A sentence that a middleware protects a route.**
It would have answered what many readers ask first. If it is false, a missing login looks like a safe route. Two sentences of a draft could be read
that way, and [reviewers found ordinary programs](facts-not-promises.md) that made them false.

**Lists of framework names that decide what a line means.**
They would have bought better answers for the frameworks on the list. The next framework would need the next list, and code for one library after the other
never ends ([the rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first), owner, 2026-12-16). The scanner's own rules for
Express and Next.js stay. They add precision, such as the order of the functions.

**A pass rule that changes after the result.**
With a stricter limit, counted afterwards, both wrong answers of the test were gone. So were 10 of the 23 right ones. A limit chosen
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

Then start from [no route by default](registration-gives-no-route.md#if-you-try-again), with [new rows and the same
bar](asking-the-model-for-routes.md#what-a-next-attempt-needs).

## How firm it is

The refusals rest on programs and tests that were run. The prices are our own reading: no user has told us yet which of them hurts most. The place in
the order of repairs was seen in one application.
