# The weak line, not the function

[Middleware and shared code](README.md) · Before: [Asking the model](asking-the-model-for-routes.md) · Next: [Facts, not promises](facts-not-promises.md)

**Finding (2026-12-23).** Even a perfect list of the routes that a middleware runs for would mislead. In the four real cases that we have, the
function runs for nearly every request and its weak line only behind a condition, by our reading of the code. This closed the question of a route
finder ([how we chose](how-we-chose.md)).

One agent studied whether a new approach was needed. A second one, which had not worked on it, attacked the study. It agreed with the
result and showed that part of the reasoning was wrong. Where they differ, this page has the corrected version. Both were done on paper with a
few invented programs. No application was started and nothing was paid.

## The function runs, the weak line does not

The study first said: to test a repair, find one route for which the function runs. That is the wrong thing to look at. In one Django
application, four real middleware functions have a weakness. All four run for about every request, but a condition on the path, the method or
a header stands before the weak line. By reading, that line can run for 2 to 4 of the 287 entries, the places
where a request comes in.

- **The proof is the weak line and its effect:** the same request before and after the repair, and the effect is gone.
- **It proves the repair for that request only.** The other conditions, the other lines that hand the function over, and its callers still need
  their check. A repair that is right for a text can fail for a list on the next route.
- **A request that is not found proves nothing.** The line can still be reachable.
- **The conditions are in the project's own code,** and the scan saves those that it read. They say more than a list of routes.

## How large the problem is

On the 19 applications, 12 saved lines stand over a function with a weakness:

| Lines | |
|---:|---|
| 6 | Have routes already, because the scan followed a call into the function |
| 4 | Real middleware without routes, all in the Django application |
| 2 | A method of a service and a script for the browser |

This is the least it can be. It counts saved lines, and more lines were only counted.

## Other ways that were rejected

- **Follow the code of the framework.** It needs the installed packages, and none of our samples has them.
- **Show possible routes, marked as unproven.** For the [guard that is only listed](asking-the-model-for-routes.md#the-two-tests) the page would
  name 13 routes, and all 13 are wrong.
- **Let the project state the routes in a file.** That is a saved format to keep for good, for very few lines.

## What this means for later work

These steps of [the plan](../../specifications/report-shared-code-middleware/README.md) are not built. Correct their contracts first:

- **Steps 11 to 13, missing checks:** a check for the whole application can be missing from the saved lines. In one NestJS application no saved
  line names its three guards. A route could then be called unprotected, which would be wrong.
- **Step 14, what a middleware does:** it asks about the functions that an earlier step gives routes. That step gives none. It should start
  from the functions kept as [possible questions](https://github.com/zazzcode/zazzles/pull/479), with a limit on their number.
