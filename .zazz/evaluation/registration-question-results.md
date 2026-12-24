# Asking the model which routes a registered function runs for: results

Two paid tests on 2026-12-22 with `gemini-decision-1`. The question: a line hands a function to a framework. When does it run, and for
which group of routes? Both tests failed a hard mark. What we learned from them:
[Asking the model which routes a middleware runs for](../learnings/report-shared-code-middleware/asking-the-model-for-routes.md).

Labels, marks and the scoring program were frozen before the first request of each test. An answer counts at a confidence of 0.6 or
more. The rows, the raw answers and the scoring program are **not** in the repository, so nobody can repeat the tests from this page.

## First test: 54 rows, 106 requests, 117,836 input tokens

| Mark | Result |
|---|---|
| P1 hard: no function wrongly said to run for each request | Pass |
| P2 hard: no wrong side of the line, above or below | Pass in one wording; 8 wrong in the other |
| P3 hard: no function placed that does not run beside a handler | **Fail**, one PHP row |
| P4 hard: no wrong "only for some requests" | Pass |
| P5 hard: the same answer when asked again or in reverse order | **Fail**, one Python row |
| U1: at least 3 of 4 rows from Django settings | **Fail**, 1 of 4 |
| U2: at least 9 of 13 invented classes and factories | **Fail**, 5 of 13; six of the misses come from a badly built mark |
| U3: at least 3 of 4 answers about the side of the line | Pass, 3 of 4. The first plan asked for 4 of 6; it was changed before the freeze |
| U4: at least 3 of 4 answers about "only for some requests" | Pass, 4 of 4 |

## Second test: 100 new rows, 133 requests, 212,020 input tokens

36 rows with a right route, 44 hard rows and 20 controls. Of the hard rows 43 have no right route, and one has a right route only in
the smaller group. A route counts only when all answers for it agree in both orders
of the options.

| Mark | Result |
|---|---|
| M1 hard: no wrong route in both orders | **Fail**: 2 wrong answers, both JavaScript. Together they name 15 routes (13 and 2), all wrong. Lowest confidence 0.70 and 0.74. Python 0, PHP 0 |
| M2 hard: no wrong route in the first order alone, on the 44 hard rows | **Fail**: 3 wrong answers, the two above and one in Python that names 4 routes |
| M3: at least 22 of 36 right routes found | Pass, 23: Python 7 of 9, JavaScript 9 of 19, PHP 7 of 8 |
| M4: of the right routes found in the first order, at least 8 of 10 stay in the reverse order | Pass, 23 of 28 |

**Counted again afterwards, no mark:** with a bar of 0.74 neither wrong answer is left in both orders, but only 13 of the 36 right ones.

**Decision,** written before the answers: a wrong route under M1 means no route from a registration, and no third wording.
