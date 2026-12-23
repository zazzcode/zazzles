# How the work was checked

**Finding (2026-12-23).** Tests written by the author passed almost every time. What found the faults was a reviewer who had not
written the code and who wrote new programs to break it. The lead's own instructions caused some of the faults.

Most of this work was done by AI coding agents. One agent led, others wrote code, and separate ones reviewed. The owner decided
the scope and merged.

## What we did

| Check | What it found |
|---|---|
| **A reviewer who did not write the code,** nearly always a new one for each pass | Nearly all wrong routes and false sentences on these pages. The authors had written down some limits themselves, and the paid tests found two more wrong routes |
| **Twin programs:** the same code once in a function and once in a route. The two must get the same answer, unless there is a reason | The gaps in [the rule for Confirmed](say-what-was-read.md#javascript-when-may-a-finding-be-confirmed) |
| **Reversed rules:** change one rule in a copy and see whether a test fails | Rules without a test. In the last pass of [PR 493](https://github.com/zazzcode/zazzles/pull/493#issuecomment-7978033479), 23 of 29 changes made a test fail |
| **19 applications, scanned free** before and after a change | That nothing else moved. This came before any paid request |
| **Paid requests, counted** | 453 in the night of 2026-12-22 to 23, all with `gemini-decision-1`: 239 for the [two tests](asking-the-model-for-routes.md#the-two-tests), 214 for PR 515, in three runs over the same three applications: before the change, its first version and a later one |

The number of passes that each change needed:

| Pull request | Passes | |
|---|---:|---|
| [493](https://github.com/zazzcode/zazzles/pull/493) | 4 | One card for each function |
| [510](https://github.com/zazzcode/zazzles/pull/510) | 1 | Parked after it |
| [513](https://github.com/zazzcode/zazzles/pull/513), [517](https://github.com/zazzcode/zazzles/pull/517), [518](https://github.com/zazzcode/zazzles/pull/518) | 3 each | For 513 and 518 no reviewer read the last commit, which changed only words |
| [515](https://github.com/zazzcode/zazzles/pull/515) | 4 so far | Still open |
| [516](https://github.com/zazzcode/zazzles/pull/516) | 1 | The lead alone checked its fixes |
| [519](https://github.com/zazzcode/zazzles/pull/519) | 2 | |

## What did not find the faults

- **Many generated programs.** 863 programs were clean, and the next reviewer found three more causes of wrong routes. A generator
  writes the forms its author thought of.
- **The 19 applications.** They show that nothing got lost. They seldom contain the odd form that breaks a new rule.
- **A passing test suite.** It was green before each review.

## The lead's own mistakes

- **A list of words.** The lead told the author to recognize handlers by words such as `view` and `endpoint`. That
  [lost Flask routes and gave a new wrong one in PHP](https://github.com/zazzcode/zazzles/pull/513#issuecomment-7978608274).
- **The first proposal, taken as it was.** A reviewer proposed the "same object" rule and the lead accepted it without asking for
  a smaller one. It took [another review](https://github.com/zazzcode/zazzles/pull/517#issuecomment-7985401160) to replace it.
- **"Not affected", without a run.** The lead wrote that a second test did not have the fault that PR 519 repaired. The
  [reviewer](https://github.com/zazzcode/zazzles/pull/519#issuecomment-7988045692) ran it 12,000 times, and it failed 10 times. It
  is repaired now.
- **A badly built pass mark.** One mark of the first paid test could only pass if the model said "cannot tell" with high
  confidence. It [stayed failed](asking-the-model-for-routes.md#the-two-tests), because changing it afterwards would have made all
  marks worthless.
- **One computer for everybody.** Several agents ran tests at once, and each test started small local servers. For a while the
  machine had no free network ports. The agents were told, and the largest set of programs then shared five servers.

## What it cost

- **Time and repetition.** PR 515 has had four passes and is not done.
- **Work thrown away.** PR 510 is parked, two paid tests led to no feature, and several rules were built and then replaced.

What came out of it is a smaller scanner that claims less. We think that is the better trade, but we have no measurement of what
the same effort would have given elsewhere.

## What we would do again

1. Ask for a program that breaks the rule, not for an opinion about the code.
2. Attack a design on paper before paying for a test.
3. Write the pass mark and what follows from each result before the first request.
4. When a pass finds one more form of the same fault, change the approach.
5. Before accepting a reviewer's fix, ask whether a smaller one exists.

The rules behind this are [review passes run in series](../../standards/pr-process.md#review-passes-run-in-series),
[experiments and measurement](../../standards/scan-design.md#experiments-and-measurement) and
[paid model calls](../../standards/project-preferences.md#paid-model-calls).

## How firm it is

One night, one project, one family of models as author, reviewer and lead. A fault that this family does not see would have been
missed by all of them.

## Read more

- [PR 493](https://github.com/zazzcode/zazzles/pull/493): the longest finished series of reviews, from the first wrong routes to
  none.
- [PR 517](https://github.com/zazzcode/zazzles/pull/517): a larger and a smaller rule, measured side by side.
- [PR 519](https://github.com/zazzcode/zazzles/pull/519): the two unstable tests, with the runs before and after.
- [Experiment method](../detection-generalization/experiment-method.md): the longer list of what counts as evidence.
