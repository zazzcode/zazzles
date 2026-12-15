# Learnings: remediating Code Scan findings with agents

What the December 2026 pilots taught about turning a saved scan into verified repairs. These are learnings, not
specifications. Counts come from private run records of one Next.js lab unless a line says otherwise. The lab was read
during development, so its numbers show what was fixed, not what generalizes.

## Where things stand (2026-12-15)

| Approach | Accept | Why |
| --- | --- | --- |
| Agents triage judged Review items and decide whether code needs a change | **Yes** | Both vulnerable Review routes were found and repaired. 49 other triaged items had no wrong decision |
| A packet per item instead of joins made by hand | **Yes** | 136 items handed to five engineers without a manual join |
| Advice chosen by the decision model's own answer | **Yes** | Judged correct for 69 of 72 vulnerable routes, 29 before. One application, one language |
| Repair guidance alone to close record access gaps | **No** | 7 of 59 NoSQL repairs were incomplete in the first run, 9 of 65 in the second |
| New language-specific fact extractors as the way to better advice | **No** | Four slices used three review rounds each and were not accepted |
| Strategies selected by the model's answer, one card for each pattern | Specified | [Remediation strategies](../../specifications/scan/remediation-strategies/README.md). Not measured |

## Index

| Page | Read it for |
| --- | --- |
| [Repair outcomes](repair-outcomes-2026-12.md) | Results of both runs, why repairs stay incomplete, what engineers reported about the tools |
| [Working with agents](working-with-agents.md) | Reviews, stacks, isolation and unattended runs: what worked and the mistakes made |
| [Review workload](plan-review-gate-validation-2026-12-10.md) | Planning and review effort for dependency work |
| [False confirmations](../detection-generalization/false-confirmations.md) | Why the scan confirms safe code and what that means for a repair agent |
