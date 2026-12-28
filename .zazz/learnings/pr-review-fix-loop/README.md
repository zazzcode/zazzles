# What kept PR reviews going

Keep the independent reviewer. Give the fixer room to choose another solution.
A separate response makes that choice visible. It cannot by itself prevent a
fourth pass. In the [December 28 sample](../../evaluation/pr-review-passes.md),
six of the twelve merged PRs with separate first reviews and responses still
reached at least four. The sample gives no comparison of reviewer-written
fixes with author-written ones.

## What the handoff shows

| Question | Evidence | Takeaway |
| --- | --- | --- |
| Can the fixer do better than the suggested patch? | On [#781](https://github.com/zazzcode/zazzles/pull/781#issuecomment-8135208737) the reviewer preferred the simpler condition the fixer chose. The comparison covered 1,731 programs. | Test the result the reviewer wanted. Let the fixer choose how to get it. The same reviewer's confirmation has a narrower purpose than a fresh pass. |
| Does one combined comment mean the reviewer fixed the PR? | [#824](https://github.com/zazzcode/zazzles/pull/824#issuecomment-8128868623) names separate agents for review and repair. The first comment already contains both findings and completed fixes. [#771](https://github.com/zazzcode/zazzles/pull/771#issuecomment-8107610710) also puts repairs beside findings. | The public record cannot show what a fixer received before acting. Role separation and separate publication answer different questions. |
| Can a reader follow both decisions? | [#803's review](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8125807227) and [fixer's response](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8126184116) use finding numbers. The response connects each repair to a commit and a check that detects its absence. On [#853](https://github.com/zazzcode/zazzles/pull/853#issuecomment-8132395908) the author explicitly acted as fixer. | Both assignments work with a read-only reviewer. Keep the link from each claim to its disposition even when one fix covers several claims. |

## Why another pass happened

**A repair introduced a problem.** On #824 a [fourth-pass fix](https://github.com/zazzcode/zazzles/pull/824#issuecomment-8130794751)
removed a warning. The [next review](https://github.com/zazzcode/zazzles/pull/824#issuecomment-8131045930)
showed where the warning was still needed. The owner [chose to reverse the change](https://github.com/zazzcode/zazzles/pull/824#issuecomment-8132447977).
A useful question for the fixer is which nearby case still needs the old behavior.

**The examples passed but the rule kept failing.** On [#779](https://github.com/zazzcode/zazzles/pull/779#issuecomment-8129390349)
the ninth pass was the third in a row to expose a problem with escapes.
The team narrowed what it claimed to understand. [Pass 10](https://github.com/zazzcode/zazzles/pull/779#issuecomment-8129655298)
needed no change. On draft [#853](https://github.com/zazzcode/zazzles/pull/853#issuecomment-8133773686)
the lead named the failed assumption after three attempts. The owner asked
for [a new contract](https://github.com/zazzcode/zazzles/pull/853#issuecomment-8134576605).
Tracking the assumption across reviews would make the existing
[stop rule](../../standards/pr-process.md#review-passes-run-in-series) easier to apply.

**A fresh reviewer found a different problem.** On draft [#858](https://github.com/zazzcode/zazzles/pull/858#issuecomment-8136131575)
the third reviewer verified the earlier fixes and still reported two rocks
and a pebble. On [#777](https://github.com/zazzcode/zazzles/pull/777#issuecomment-8120736244),
[#775](https://github.com/zazzcode/zazzles/pull/775#issuecomment-8120367057) and
[#774](https://github.com/zazzcode/zazzles/pull/774#issuecomment-8120106189)
the sixth outcomes still list rocks despite passing local checks. A green
suite and a repeated review answer different questions.

**The agreement changed.** [#817](https://github.com/zazzcode/zazzles/pull/817#issuecomment-8127627281)
had a clean second review. Two clarifications changed the head, so a third
review followed. On draft [#834](https://github.com/zazzcode/zazzles/pull/834#issuecomment-8134788188)
the team narrowed a claim and left acceptance to the owner.

## What to measure next

These are selected examples from one repository. Reviewers describe their
own roles. The records include limited checks and owner-authorized extra work.
Neither the pass numbers nor the posting accounts establish actual independence,
elapsed effort or the effect of changing the workflow.

For the next comparable group, separate a failed repair from a new defect,
a recurring assumption and a changed requirement. Compare changes per PR and
defects found after merge alongside review counts. A quicker review that misses
a regression would be a poor trade.
